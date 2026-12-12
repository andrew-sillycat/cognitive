package pipeline

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefinitionTemplate is the runtime projection of a solution-owned pipeline
// design. The solution YAML remains the authority; instantiation only binds a
// concrete task resource and locked ontology snapshot.
type DefinitionTemplate struct {
	ID         string
	Name       string
	Version    string
	SourcePath string
	Definition Definition
}

type DefinitionTemplateContext struct {
	TaskID       string
	TaskName     string
	Domain       string
	ModelVersion string
	MediaType    string
}

type solutionTemplateManifest struct {
	Kind string `yaml:"kind"`
	Spec struct {
		Components struct {
			Pipelines []string `yaml:"pipelines"`
		} `yaml:"components"`
	} `yaml:"spec"`
}

type solutionPipelineTemplateDocument struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		ID      string `yaml:"id"`
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
	} `yaml:"metadata"`
	Spec struct {
		RuntimeDefinition *Definition `yaml:"runtime_definition"`
	} `yaml:"spec"`
}

// LoadSolutionDefinitionTemplates discovers only paths explicitly declared by
// solution.yaml. Parent traversal and absolute paths are rejected; executable
// code is never loaded from a solution package.
func LoadSolutionDefinitionTemplates(rootPath string) ([]DefinitionTemplate, error) {
	root, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}
	if info, statErr := os.Stat(root); statErr == nil && !info.IsDir() {
		root = filepath.Dir(root)
	}
	manifestPath := filepath.Join(root, "solution.yaml")
	manifestBytes, err := os.ReadFile(manifestPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read solution template manifest: %w", err)
	}
	var manifest solutionTemplateManifest
	if err := yaml.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, fmt.Errorf("parse solution template manifest: %w", err)
	}
	if manifest.Kind != "Solution" {
		return nil, fmt.Errorf("%s is not a Solution manifest", manifestPath)
	}
	templates := make([]DefinitionTemplate, 0, len(manifest.Spec.Components.Pipelines))
	for _, relative := range manifest.Spec.Components.Pipelines {
		path, err := resolveSolutionTemplatePath(root, relative)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read solution pipeline %s: %w", path, err)
		}
		var document solutionPipelineTemplateDocument
		if err := yaml.Unmarshal(data, &document); err != nil {
			return nil, fmt.Errorf("parse solution pipeline %s: %w", path, err)
		}
		if document.Kind != "PipelineDefinition" || document.Metadata.ID == "" {
			return nil, fmt.Errorf("solution pipeline %s must declare kind PipelineDefinition and metadata.id", path)
		}
		if document.Spec.RuntimeDefinition == nil {
			continue // design-only solution pipeline; not advertised as runnable.
		}
		definition, err := cloneDefinitionForTemplate(*document.Spec.RuntimeDefinition)
		if err != nil {
			return nil, err
		}
		if definition.APIVersion != DefinitionAPIVersion || definition.Kind != DefinitionKind || len(EffectiveDefinitionTargets(definition)) == 0 {
			return nil, fmt.Errorf("solution pipeline %s has an invalid runtime_definition header or target scope", path)
		}
		templates = append(templates, DefinitionTemplate{
			ID: document.Metadata.ID, Name: firstTemplateValue(document.Metadata.Name, definition.Metadata.Name, document.Metadata.ID),
			Version: document.Metadata.Version, SourcePath: path, Definition: definition,
		})
	}
	sort.Slice(templates, func(i, j int) bool { return templates[i].ID < templates[j].ID })
	return templates, nil
}

func MatchDefinitionTemplate(templates []DefinitionTemplate, profile string, targets []OntologyTarget) (*DefinitionTemplate, bool) {
	wanted := targetKeySet(targets)
	for index := range templates {
		definition := templates[index].Definition
		if definition.Spec.Profile != profile {
			continue
		}
		candidate := targetKeySet(BusinessDefinitionTargets(definition))
		if len(candidate) != len(wanted) {
			continue
		}
		matched := true
		for key := range wanted {
			if !candidate[key] {
				matched = false
				break
			}
		}
		if matched {
			return &templates[index], true
		}
	}
	return nil, false
}

func InstantiateDefinitionTemplate(template DefinitionTemplate, context DefinitionTemplateContext) (Definition, error) {
	definition, err := cloneDefinitionForTemplate(template.Definition)
	if err != nil {
		return Definition{}, err
	}
	definition.Metadata.ID = "pipeline://ingest/" + context.TaskID
	definition.Metadata.Name = context.TaskName + " · " + template.Name
	definition.Metadata.Revision = 1
	definition.Metadata.Status = "draft"
	targets := BusinessDefinitionTargets(definition)
	for index := range targets {
		targets[index].Domain = context.Domain
		targets[index].ModelVersion = context.ModelVersion
	}
	definition.Spec.Targets = targets
	definition.Spec.Target = targets[0]
	for index := range definition.Spec.SupportingTargets {
		definition.Spec.SupportingTargets[index].Domain = context.Domain
		definition.Spec.SupportingTargets[index].ModelVersion = context.ModelVersion
	}
	replacements := map[string]string{
		"${task_id}": context.TaskID, "${task_name}": context.TaskName,
		"${media_type}": context.MediaType, "${ontology_domain}": context.Domain, "${model_version}": context.ModelVersion,
	}
	for nodeIndex := range definition.Spec.Nodes {
		definition.Spec.Nodes[nodeIndex].Config = instantiateTemplateConfig(definition.Spec.Nodes[nodeIndex].Config, replacements)
	}
	return definition, nil
}

func instantiateTemplateConfig(config map[string]any, replacements map[string]string) map[string]any {
	result := make(map[string]any, len(config))
	for key, value := range config {
		switch typed := value.(type) {
		case string:
			for token, replacement := range replacements {
				typed = strings.ReplaceAll(typed, token, replacement)
			}
			result[key] = typed
		case map[string]any:
			result[key] = instantiateTemplateConfig(typed, replacements)
		default:
			result[key] = typed
		}
	}
	return result
}

func resolveSolutionTemplatePath(root, relative string) (string, error) {
	if filepath.IsAbs(relative) {
		return "", fmt.Errorf("absolute solution pipeline path is forbidden: %s", relative)
	}
	path := filepath.Clean(filepath.Join(root, relative))
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("solution pipeline path escapes solution root: %s", relative)
	}
	return path, nil
}

func cloneDefinitionForTemplate(definition Definition) (Definition, error) {
	data, err := json.Marshal(definition)
	if err != nil {
		return Definition{}, err
	}
	var clone Definition
	if err := json.Unmarshal(data, &clone); err != nil {
		return Definition{}, err
	}
	return clone, nil
}

func targetKeySet(targets []OntologyTarget) map[string]bool {
	result := make(map[string]bool, len(targets))
	for _, target := range targets {
		result[ontologyTargetKey(target)] = true
	}
	return result
}

func firstTemplateValue(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
