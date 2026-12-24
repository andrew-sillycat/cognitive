package loader

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

// LoadedSolution projects a declarative solution into an immutable ontology.
// The solutions directory remains the source of truth.
type LoadedSolution struct {
	RootPath    string
	SolutionID  string
	Version     string
	Model       *schema.OntologyModel
	ContentHash string
	Files       []string
}

type solutionManifestDocument struct {
	APIVersion string `yaml:"api_version"`
	Kind       string `yaml:"kind"`
	Metadata   struct {
		ID      string `yaml:"id"`
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
		Status  string `yaml:"status"`
		Summary string `yaml:"summary"`
	} `yaml:"metadata"`
	Spec struct {
		Domains []struct {
			Ref      string `yaml:"ref"`
			Version  string `yaml:"version"`
			Contract string `yaml:"contract"`
			Required bool   `yaml:"required"`
		} `yaml:"domains"`
		Local struct {
			Ontology string `yaml:"ontology"`
		} `yaml:"local"`
		Components struct {
			Skills []solutionComponentRef `yaml:"skills"`
			MCPs   []solutionComponentRef `yaml:"mcps"`
			Tools  []solutionComponentRef `yaml:"tools"`
		} `yaml:"components"`
	} `yaml:"spec"`
}

type solutionComponentRef struct {
	Ref      string `yaml:"ref"`
	Version  string `yaml:"version"`
	Required *bool  `yaml:"required"`
}

type solutionLockDocument struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		Solution        string `yaml:"solution"`
		SolutionVersion string `yaml:"solution_version"`
	} `yaml:"metadata"`
	Resolved struct {
		Domains []solutionLockedDomain `yaml:"domains"`
	} `yaml:"resolved"`
}

type solutionLockedDomain struct {
	Ref      string `yaml:"ref"`
	Version  string `yaml:"version"`
	Contract string `yaml:"contract"`
	Source   string `yaml:"source"`
	Digest   string `yaml:"digest"`
}

type solutionDomainRelease struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		DomainRef string `yaml:"domain_ref"`
		Version   string `yaml:"version"`
		Status    string `yaml:"status"`
	} `yaml:"metadata"`
	Spec struct {
		Includes []string `yaml:"includes"`
	} `yaml:"spec"`
}

type solutionAssetEnvelope struct {
	Kind string `yaml:"kind"`
}

type solutionSemanticContract struct {
	Metadata struct {
		ID      string `yaml:"id"`
		Version string `yaml:"version"`
	} `yaml:"metadata"`
	Spec struct {
		Exports schema.DomainExportsDef `yaml:"exports"`
	} `yaml:"spec"`
}

type solutionObjectCatalog struct {
	Spec struct {
		Definitions []solutionObjectDefinition `yaml:"definitions"`
	} `yaml:"spec"`
}

type solutionObjectDefinition struct {
	ID            string                 `yaml:"id"`
	Name          string                 `yaml:"name"`
	AggregateRole string                 `yaml:"aggregate_role"`
	Description   string                 `yaml:"description"`
	Identity      []string               `yaml:"identity"`
	Attributes    []solutionAttribute    `yaml:"attributes"`
	Invariants    []string               `yaml:"invariants"`
	ObjectViews   []schema.ObjectViewDef `yaml:"object_views,omitempty"`
	Projections   []schema.ProjectionDef `yaml:"projections,omitempty"`
}

type solutionAttribute struct {
	Name        string                 `yaml:"name"`
	Type        string                 `yaml:"type"`
	Required    bool                   `yaml:"required"`
	Description string                 `yaml:"description"`
	Carrier     string                 `yaml:"carrier,omitempty"`
	Shape       string                 `yaml:"shape,omitempty"`
	Modality    string                 `yaml:"modality,omitempty"`
	Cardinality string                 `yaml:"cardinality,omitempty"`
	Temporality schema.TemporalityDef  `yaml:"temporality,omitempty"`
	BindingRef  string                 `yaml:"binding_ref,omitempty"`
	Projections []schema.ProjectionDef `yaml:"projections,omitempty"`
}

type solutionStorageBindingCatalog struct {
	Spec struct {
		Definitions []schema.StorageBindingDef `yaml:"definitions"`
	} `yaml:"spec"`
}

type solutionRelationCatalog struct {
	Spec struct {
		Definitions []solutionRelationDefinition `yaml:"definitions"`
	} `yaml:"spec"`
}

type solutionRelationDefinition struct {
	Direction     string                 `yaml:"direction"`
	ForwardLabel  string                 `yaml:"forward_label"`
	ReverseLabel  string                 `yaml:"reverse_label"`
	ID            string                 `yaml:"id"`
	Name          string                 `yaml:"name"`
	From          string                 `yaml:"from"`
	To            string                 `yaml:"to"`
	Cardinality   string                 `yaml:"cardinality"`
	Semantics     string                 `yaml:"semantics"`
	RelationType  string                 `yaml:"relation_type"`
	RelationTypes []string               `yaml:"relation_types"`
	Invariants    []string               `yaml:"invariants"`
	Projections   []schema.ProjectionDef `yaml:"projections,omitempty"`
}

type solutionLogicCatalog struct {
	Spec struct {
		Definitions []solutionLogicDefinition `yaml:"definitions"`
	} `yaml:"spec"`
}

type solutionLogicDefinition struct {
	ID             string              `yaml:"id"`
	Name           string              `yaml:"name"`
	Version        string              `yaml:"version"`
	Status         string              `yaml:"status"`
	Implementation string              `yaml:"implementation"`
	Expression     string              `yaml:"expression"`
	Inputs         []solutionLogicPort `yaml:"inputs"`
	Input          any                 `yaml:"input"`
	Output         map[string]any      `yaml:"output"`
	Outputs        []any               `yaml:"outputs"`
	Outcomes       []map[string]any    `yaml:"outcomes"`
	Guards         []string            `yaml:"guards"`
}

type solutionLogicPort struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Unit        string `yaml:"unit"`
	Required    *bool  `yaml:"required"`
	Description string `yaml:"description"`
}

type solutionPolicyCatalog struct {
	Spec struct {
		Definitions []solutionPolicyDefinition `yaml:"definitions"`
	} `yaml:"spec"`
}

type solutionPolicyDefinition struct {
	ID      string   `yaml:"id"`
	Name    string   `yaml:"name"`
	Version string   `yaml:"version"`
	Status  string   `yaml:"status"`
	Rules   []string `yaml:"rules"`
}

type solutionActionCatalog struct {
	Spec struct {
		Definitions []solutionActionDefinition `yaml:"definitions"`
	} `yaml:"spec"`
}

type solutionActionDefinition struct {
	ID            string   `yaml:"id"`
	Name          string   `yaml:"name"`
	Version       string   `yaml:"version"`
	Input         string   `yaml:"input"`
	Preconditions []string `yaml:"preconditions"`
	Effects       []string `yaml:"effects"`
	Forbidden     []string `yaml:"forbidden"`
}

type solutionOntologyProjection struct {
	Spec struct {
		ObjectDefaults struct {
			StoragePrimary   string `yaml:"storage_primary"`
			Attachments      string `yaml:"attachments"`
			ConflictStrategy string `yaml:"conflict_strategy"`
			LifecycleState   string `yaml:"lifecycle_state"`
		} `yaml:"object_defaults"`
		ObjectBindings   []solutionObjectBinding   `yaml:"object_bindings"`
		LogicBindings    []solutionLogicBinding    `yaml:"logic_bindings"`
		ActionBindings   []solutionActionBinding   `yaml:"action_bindings"`
		RelationBindings []solutionRelationBinding `yaml:"relation_bindings"`
	} `yaml:"spec"`
}

type solutionObjectBinding struct {
	ID                 string   `yaml:"id"`
	PrimaryDisplay     string   `yaml:"primary_display"`
	IntentVisibility   string   `yaml:"intent_visibility"`
	SemanticProperties []string `yaml:"semantic_properties"`
}

type solutionLogicBinding struct {
	ID         string `yaml:"id"`
	AppliesTo  string `yaml:"applies_to"`
	LogicType  string `yaml:"logic_type"`
	Intent     string `yaml:"intent"`
	Resolution string `yaml:"resolution"`
}

type solutionActionBinding struct {
	ID           string `yaml:"id"`
	TargetEntity string `yaml:"target_entity"`
	RuntimeOwner string `yaml:"runtime_owner"`
}

type solutionRelationBinding struct {
	ID    string `yaml:"id"`
	Alias string `yaml:"alias"`
}

type loadedSolutionAsset struct {
	Path string
	Kind string
	Data []byte
}

// LoadSolution loads a solution repository. A solution can either lock shared
// DomainReleases with domains.lock.yaml or carry one local ontology.yaml. The
// resulting model is an immutable runtime projection; source files remain the
// repository of record.
func LoadSolution(rootPath string) (*LoadedSolution, error) {
	root, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, fmt.Errorf("resolve solution root: %w", err)
	}
	if info, statErr := os.Stat(root); statErr == nil && !info.IsDir() {
		root = filepath.Dir(root)
	}
	catalogRoot, err := findSolutionCatalogRoot(root)
	if err != nil {
		return nil, err
	}
	manifestPath := filepath.Join(root, "solution.yaml")
	lockPath := filepath.Join(root, "domains.lock.yaml")
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("read solution manifest: %w", err)
	}
	lockBytes, lockErr := os.ReadFile(lockPath)
	var manifest solutionManifestDocument
	if err := yaml.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, fmt.Errorf("parse solution manifest: %w", err)
	}
	var lock solutionLockDocument
	if lockErr == nil {
		if err := yaml.Unmarshal(lockBytes, &lock); err != nil {
			return nil, fmt.Errorf("parse solution lock: %w", err)
		}
	} else if len(manifest.Spec.Domains) > 0 {
		return nil, fmt.Errorf("read solution lock: %w", lockErr)
	}
	if err := validateSolutionHeader(&manifest, &lock); err != nil {
		return nil, err
	}

	if len(manifest.Spec.Domains) > 0 && manifest.Spec.Local.Ontology != "" {
		return nil, fmt.Errorf("solution cannot combine spec.domains with spec.local.ontology")
	}
	model := &schema.OntologyModel{
		Version: manifest.Metadata.Version, Domain: slugify(manifest.Metadata.ID), Description: manifest.Metadata.Summary,
		EntityTypes: map[string]schema.EntityTypeDef{},
		Source: &schema.ModelSourceDef{
			Kind: "solution", SolutionID: manifest.Metadata.ID, SolutionName: manifest.Metadata.Name,
			SolutionVersion: manifest.Metadata.Version, SolutionStatus: manifest.Metadata.Status,
		},
	}
	tracked := []string{manifestPath, lockPath}
	hash := sha256.New()
	hash.Write(manifestBytes)
	hash.Write([]byte{0})
	if lockErr == nil {
		tracked = []string{manifestPath, lockPath}
		hash.Write(lockBytes)
		hash.Write([]byte{0})
	} else {
		tracked = []string{manifestPath}
	}
	if manifest.Spec.Local.Ontology != "" {
		ontologyPath, err := resolveSolutionPath(catalogRoot, root, manifest.Spec.Local.Ontology)
		if err != nil {
			return nil, fmt.Errorf("local ontology: %w", err)
		}
		localModel, err := LoadYAML(ontologyPath)
		if err != nil {
			return nil, fmt.Errorf("load local ontology %s: %w", ontologyPath, err)
		}
		model = localModel
		model.Version = manifest.Metadata.Version
		model.Source = &schema.ModelSourceDef{
			Kind: "solution", SolutionID: manifest.Metadata.ID, SolutionName: manifest.Metadata.Name,
			SolutionVersion: manifest.Metadata.Version, SolutionStatus: manifest.Metadata.Status,
		}
		localBytes, err := os.ReadFile(ontologyPath)
		if err != nil {
			return nil, fmt.Errorf("read local ontology %s: %w", ontologyPath, err)
		}
		tracked = append(tracked, ontologyPath)
		hash.Write([]byte(filepath.ToSlash(manifest.Spec.Local.Ontology)))
		hash.Write([]byte{0})
		hash.Write(localBytes)
		hash.Write([]byte{0})
	}
	for _, declared := range manifest.Spec.Domains {
		locked, ok := findLockedSolutionDomain(lock.Resolved.Domains, declared.Ref, declared.Version)
		if !ok {
			return nil, fmt.Errorf("solution domain %s@%s is not resolved in domains.lock.yaml", declared.Ref, declared.Version)
		}
		releasePath, err := resolveSolutionPath(catalogRoot, root, locked.Source)
		if err != nil {
			return nil, fmt.Errorf("domain %s: %w", declared.Ref, err)
		}
		releaseBytes, err := os.ReadFile(releasePath)
		if err != nil {
			return nil, fmt.Errorf("read domain release %s: %w", releasePath, err)
		}
		var release solutionDomainRelease
		if err := yaml.Unmarshal(releaseBytes, &release); err != nil {
			return nil, fmt.Errorf("parse domain release %s: %w", releasePath, err)
		}
		if release.Kind != "DomainRelease" || release.Metadata.DomainRef != declared.Ref || release.Metadata.Version != declared.Version {
			return nil, fmt.Errorf("domain release %s does not match %s@%s", releasePath, declared.Ref, declared.Version)
		}
		digest, releaseFiles, err := solutionDomainReleaseDigest(catalogRoot, releasePath, release)
		if err != nil {
			return nil, err
		}
		if digest != locked.Digest {
			return nil, fmt.Errorf("domain release digest mismatch for %s: lock=%s actual=%s", declared.Ref, locked.Digest, digest)
		}
		assets, err := readSolutionReleaseAssets(catalogRoot, releasePath, release)
		if err != nil {
			return nil, err
		}
		contract, err := readSolutionSemanticContract(assets)
		if err != nil {
			return nil, fmt.Errorf("domain %s: %w", declared.Ref, err)
		}
		if contract.Metadata.Version != release.Metadata.Version {
			return nil, fmt.Errorf("domain %s contract version %s does not match release %s", declared.Ref, contract.Metadata.Version, release.Metadata.Version)
		}
		domainKey := slugify(strings.TrimPrefix(declared.Ref, "domain://"))
		domainLabel := readSolutionDomainLabel(releasePath, domainKey)
		model.CognitiveDomains = append(model.CognitiveDomains, schema.CognitiveDomainDef{Key: domainKey, Label: domainLabel})
		model.Source.DomainReleases = append(model.Source.DomainReleases, schema.DomainReleaseDef{
			Ref: declared.Ref, Domain: domainKey, Version: release.Metadata.Version, Status: release.Metadata.Status,
			Contract: contract.Metadata.ID, Digest: digest, Exports: contract.Spec.Exports,
		})
		if err := compileSolutionDomain(model, domainKey, assets); err != nil {
			return nil, fmt.Errorf("compile %s@%s: %w", declared.Ref, declared.Version, err)
		}
		tracked = append(tracked, releaseFiles...)
		hash.Write([]byte(digest))
		hash.Write([]byte{0})
	}
	if err := compileSolutionBusinessResources(model, &manifest); err != nil {
		return nil, err
	}
	if err := validate(model); err != nil {
		return nil, err
	}
	if err := checkCrossRefs(model); err != nil {
		return nil, err
	}
	if err := checkBusinessStates(model); err != nil {
		return nil, err
	}
	if err := checkRelationProperties(model); err != nil {
		return nil, err
	}
	if err := validateSolutionActionTargets(model); err != nil {
		return nil, err
	}
	normalizeGovernanceAndOperational(model)
	if err := enforceModelCheck(model); err != nil {
		return nil, err
	}
	sort.Strings(tracked)
	tracked = uniqueSolutionPaths(catalogRoot, tracked)
	model.Source.ContentHash = hex.EncodeToString(hash.Sum(nil))
	return &LoadedSolution{
		RootPath: root, SolutionID: manifest.Metadata.ID, Version: manifest.Metadata.Version, Model: model,
		ContentHash: model.Source.ContentHash, Files: tracked,
	}, nil
}

func compileSolutionBusinessResources(model *schema.OntologyModel, manifest *solutionManifestDocument) error {
	if model == nil || manifest == nil {
		return nil
	}
	status := schema.BusinessResourceStatusActive
	switch manifest.Metadata.Status {
	case "draft":
		status = schema.BusinessResourceStatusDraft
	case "deprecated":
		status = schema.BusinessResourceStatusDeprecated
	}
	owner := fmt.Sprintf("solution://%s@%s", manifest.Metadata.ID, manifest.Metadata.Version)
	groups := []struct {
		resourceType string
		scheme       string
		items        []solutionComponentRef
	}{
		{resourceType: schema.BusinessResourceTypeSkill, scheme: "skill://", items: manifest.Spec.Components.Skills},
		{resourceType: schema.BusinessResourceTypeMCP, scheme: "mcp://", items: manifest.Spec.Components.MCPs},
		{resourceType: schema.BusinessResourceTypeTool, scheme: "tool://", items: manifest.Spec.Components.Tools},
	}
	seen := map[string]bool{}
	for _, group := range groups {
		for _, component := range group.items {
			if component.Ref == "" || component.Version == "" {
				return fmt.Errorf("solution component %s requires ref and version", group.resourceType)
			}
			if !strings.HasPrefix(component.Ref, group.scheme) {
				return fmt.Errorf("solution component %q must use %s", component.Ref, group.scheme)
			}
			resourceRef := component.Ref
			if !strings.Contains(strings.TrimPrefix(resourceRef, group.scheme), "@") {
				resourceRef += "@" + component.Version
			}
			if seen[resourceRef] {
				return fmt.Errorf("solution component resource_ref %q is duplicated", resourceRef)
			}
			seen[resourceRef] = true
			required := true
			if component.Required != nil {
				required = *component.Required
			}
			name := strings.TrimPrefix(component.Ref, group.scheme)
			model.BusinessResources = append(model.BusinessResources, schema.BusinessResourceDef{
				ID:   fmt.Sprintf("solution-%s-%s", group.resourceType, strings.ReplaceAll(slugify(name), "_", "-")),
				Name: name, Description: fmt.Sprintf("%s runtime component declared by solution %s@%s.", group.resourceType, manifest.Metadata.Name, manifest.Metadata.Version),
				Type: group.resourceType, ResourceRef: resourceRef, Version: component.Version, Status: status,
				LifecycleStage: schema.BusinessResourceStageSupply, OwnerRef: owner,
				Access:            schema.BusinessResourceAccessDef{Mode: schema.BusinessResourceAccessInternal},
				ImplementationRef: resourceRef,
				Metadata:          map[string]string{"solution_id": manifest.Metadata.ID, "required": fmt.Sprint(required)},
			})
		}
	}
	return nil
}

func validateSolutionHeader(manifest *solutionManifestDocument, lock *solutionLockDocument) error {
	if manifest.Kind != "Solution" || manifest.APIVersion != "cognitive.io/v1alpha1" {
		return fmt.Errorf("unsupported solution manifest %s/%s", manifest.APIVersion, manifest.Kind)
	}
	if manifest.Metadata.ID == "" || manifest.Metadata.Version == "" {
		return fmt.Errorf("solution metadata.id and metadata.version are required")
	}
	if len(manifest.Spec.Domains) == 0 {
		if manifest.Spec.Local.Ontology == "" {
			return fmt.Errorf("solution requires spec.domains or spec.local.ontology")
		}
		return nil
	}
	if lock == nil {
		return fmt.Errorf("solution domains require domains.lock.yaml")
	}
	if lock.Kind != "SolutionLock" || lock.Metadata.Solution != manifest.Metadata.ID || lock.Metadata.SolutionVersion != manifest.Metadata.Version {
		return fmt.Errorf("domains.lock.yaml does not match solution %s@%s", manifest.Metadata.ID, manifest.Metadata.Version)
	}
	return nil
}

func findLockedSolutionDomain(items []solutionLockedDomain, ref, version string) (solutionLockedDomain, bool) {
	for _, item := range items {
		if item.Ref == ref && item.Version == version {
			return item, true
		}
	}
	return solutionLockedDomain{}, false
}

func compileSolutionDomain(model *schema.OntologyModel, domainKey string, assets []loadedSolutionAsset) error {
	var projection solutionOntologyProjection
	projectionCount := 0
	for _, asset := range assets {
		if asset.Kind == "OntologyProjection" {
			if err := yaml.Unmarshal(asset.Data, &projection); err != nil {
				return fmt.Errorf("parse %s: %w", asset.Path, err)
			}
			projectionCount++
		}
	}
	if projectionCount != 1 {
		return fmt.Errorf("exactly one OntologyProjection is required, found %d", projectionCount)
	}
	objectBindings := map[string]solutionObjectBinding{}
	for _, binding := range projection.Spec.ObjectBindings {
		objectBindings[binding.ID] = binding
	}
	logicBindings := map[string]solutionLogicBinding{}
	for _, binding := range projection.Spec.LogicBindings {
		logicBindings[binding.ID] = binding
	}
	actionBindings := map[string]solutionActionBinding{}
	for _, binding := range projection.Spec.ActionBindings {
		actionBindings[binding.ID] = binding
	}
	relationBindings := map[string]solutionRelationBinding{}
	for _, binding := range projection.Spec.RelationBindings {
		relationBindings[binding.ID] = binding
	}

	for _, asset := range assets {
		switch asset.Kind {
		case "ObjectCatalog":
			var catalog solutionObjectCatalog
			if err := yaml.Unmarshal(asset.Data, &catalog); err != nil {
				return fmt.Errorf("parse %s: %w", asset.Path, err)
			}
			for _, object := range catalog.Spec.Definitions {
				if err := compileSolutionObject(model, domainKey, object, objectBindings[object.ID], projection); err != nil {
					return fmt.Errorf("%s: %w", asset.Path, err)
				}
			}
		}
	}
	for _, asset := range assets {
		switch asset.Kind {
		case "RelationCatalog":
			var catalog solutionRelationCatalog
			if err := yaml.Unmarshal(asset.Data, &catalog); err != nil {
				return fmt.Errorf("parse %s: %w", asset.Path, err)
			}
			for _, relation := range catalog.Spec.Definitions {
				binding := relationBindings[relation.ID]
				alias := firstNonEmptySolution(binding.Alias, relation.Name)
				if alias == "" {
					return fmt.Errorf("%s: relation %q lacks a display name", asset.Path, relation.ID)
				}
				description := relation.Semantics
				if len(relation.RelationTypes) > 0 {
					description += "；允许语义：" + strings.Join(relation.RelationTypes, "、")
				} else if relation.RelationType != "" {
					description += "；关系语义：" + relation.RelationType
				}
				if len(relation.Invariants) > 0 {
					description += "；约束：" + strings.Join(relation.Invariants, "；")
				}
				model.Relations = append(model.Relations, schema.RelationDef{
					Type: relation.ID, Alias: alias, Description: description,
					SourceEntity: relation.From, TargetEntity: relation.To,
					Cardinality: relation.Cardinality, Direction: relation.Direction,
					ForwardLabel: relation.ForwardLabel, ReverseLabel: relation.ReverseLabel,
					Discovery: schema.RelationDiscovery{Mode: "explicit"}, Projections: relation.Projections,
				})
			}
		case "StorageBindingCatalog":
			var catalog solutionStorageBindingCatalog
			if err := yaml.Unmarshal(asset.Data, &catalog); err != nil {
				return fmt.Errorf("parse %s: %w", asset.Path, err)
			}
			model.StorageBindings = append(model.StorageBindings, catalog.Spec.Definitions...)
		case "LogicCatalog":
			var catalog solutionLogicCatalog
			if err := yaml.Unmarshal(asset.Data, &catalog); err != nil {
				return fmt.Errorf("parse %s: %w", asset.Path, err)
			}
			for _, logic := range catalog.Spec.Definitions {
				binding, ok := logicBindings[logic.ID]
				if !ok || binding.AppliesTo == "" || binding.Intent == "" || binding.LogicType == "" || binding.Resolution == "" {
					return fmt.Errorf("logic %q lacks a complete OntologyProjection binding", logic.ID)
				}
				inputs := compileSolutionLogicInputs(logic)
				output := compileSolutionLogicOutput(logic)
				reads := make([]string, 0, len(inputs))
				for _, input := range inputs {
					reads = append(reads, input.Name)
				}
				writes := []string{}
				if output != nil && output.Name != "" {
					writes = append(writes, output.Name)
				}
				model.Logic = append(model.Logic, schema.LogicDef{
					ID: logic.ID, Name: logic.Name, Version: logic.Version, Status: logic.Status, Description: strings.Join(logic.Guards, "；"), Intent: binding.Intent, LogicType: binding.LogicType,
					Supply:     schema.SupplyDef{Kind: schema.SupplyDeclared, Descriptor: map[string]string{"domain": domainKey, "version": logic.Version, "status": logic.Status}},
					Resolution: schema.ResolutionDef{Kind: binding.Resolution}, Expression: logic.Expression, AppliesTo: binding.AppliesTo,
					Implementation: logic.Implementation, Inputs: inputs, Output: output, Reads: reads, Writes: writes,
					Scope: &schema.LogicScopeDef{Domain: domainKey}, Strength: schema.StrengthFirm, OnConflict: schema.ConflictRequireHumanReview,
					Evidence: &schema.LogicEvidenceDef{Required: true, SourceSpanRequired: true},
				})
			}
		case "PolicyCatalog":
			var catalog solutionPolicyCatalog
			if err := yaml.Unmarshal(asset.Data, &catalog); err != nil {
				return fmt.Errorf("parse %s: %w", asset.Path, err)
			}
			for _, policy := range catalog.Spec.Definitions {
				if policy.ID == "" || policy.Name == "" || len(policy.Rules) == 0 {
					return fmt.Errorf("policy requires id, name and rules")
				}
				// 每条自然语言条款编译成一条 constraint Logic,Policy 只保留成员清单。
				pack := schema.PolicyPack{ID: policy.ID, Name: policy.Name, Version: policy.Version, Status: policy.Status, Domain: domainKey}
				for index, rule := range policy.Rules {
					logicID := fmt.Sprintf("%s.rule-%d", policy.ID, index+1)
					model.Logic = append(model.Logic, schema.LogicDef{
						ID: logicID, Name: policy.Name, Version: policy.Version, Status: policy.Status, Intent: rule, LogicType: schema.LogicTypeConstraint,
						Supply:     schema.SupplyDef{Kind: schema.SupplyDeclared, Descriptor: map[string]string{"domain": domainKey, "version": policy.Version, "status": policy.Status, "policy_pack": policy.ID}},
						Resolution: schema.ResolutionDef{Kind: schema.ResolutionReasoning},
						Scope:      &schema.LogicScopeDef{Domain: domainKey}, Strength: schema.StrengthFirm, OnConflict: schema.ConflictRequireHumanReview,
					})
					pack.LogicRefs = append(pack.LogicRefs, logicID)
				}
				model.PolicyPacks = append(model.PolicyPacks, pack)
			}
		case "ActionCatalog":
			var catalog solutionActionCatalog
			if err := yaml.Unmarshal(asset.Data, &catalog); err != nil {
				return fmt.Errorf("parse %s: %w", asset.Path, err)
			}
			for _, action := range catalog.Spec.Definitions {
				binding, ok := actionBindings[action.ID]
				if !ok || binding.TargetEntity == "" || binding.RuntimeOwner == "" {
					return fmt.Errorf("action %q lacks a complete OntologyProjection binding", action.ID)
				}
				effects := make([]schema.ActionEffectDef, 0, len(action.Effects))
				for _, effect := range action.Effects {
					effects = append(effects, schema.ActionEffectDef{EffectType: "declared", Target: binding.TargetEntity, Expression: effect})
				}
				io := &schema.ActionIODef{EvalKind: schema.ActionEvalDeterministic}
				if action.Input != "" {
					io.Input = &schema.ActionIOPort{Type: "object", SchemaRef: action.Input}
				}
				model.Actions = append(model.Actions, schema.ActionDef{
					ID: action.ID, Name: action.Name, Version: action.Version, Status: "active", Domain: domainKey, Alias: action.Name, Description: strings.Join(action.Forbidden, "；"),
					SkillRef: schema.SkillRefDef{SkillID: action.ID, RuntimeOwner: binding.RuntimeOwner}, TargetEntity: binding.TargetEntity,
					Preconditions: action.Preconditions, Effects: effects, Governance: schema.ActionGovernance{RequiresApproval: true, AuditLevel: "full"},
					Instruction: strings.Join(action.Effects, "\n"), IO: io,
				})
			}
		case "ObjectCatalog", "SemanticContract", "IndicatorSet", "IndicatorSetEdition", "OntologyProjection":
			// These assets remain first-class solution content. They either govern
			// the projection or are consumed by solution/runtime services rather
			// than OntologyModel itself.
		default:
			return fmt.Errorf("unsupported domain release asset kind %q in %s", asset.Kind, asset.Path)
		}
	}
	return nil
}

func compileSolutionLogicInputs(logic solutionLogicDefinition) []schema.LogicPortDef {
	inputs := make([]schema.LogicPortDef, 0, len(logic.Inputs))
	for _, input := range logic.Inputs {
		if input.Name == "" {
			continue
		}
		required := true
		if input.Required != nil {
			required = *input.Required
		}
		inputs = append(inputs, schema.LogicPortDef{
			Name: input.Name, Type: solutionPortType(input.Type, input.Unit), Unit: input.Unit,
			Required: required, Description: input.Description,
		})
	}
	if len(inputs) > 0 || logic.Input == nil {
		return inputs
	}
	return compileLegacySolutionLogicInputs(logic.Input)
}

func compileLegacySolutionLogicInputs(value any) []schema.LogicPortDef {
	switch typed := value.(type) {
	case string:
		return []schema.LogicPortDef{{Name: "input", Type: typed, Required: true}}
	case []any:
		ports := make([]schema.LogicPortDef, 0, len(typed))
		for _, item := range typed {
			if name, ok := item.(string); ok && name != "" {
				ports = append(ports, schema.LogicPortDef{Name: name, Type: "string", Required: true})
			}
		}
		return ports
	default:
		return []schema.LogicPortDef{}
	}
}

func compileSolutionLogicOutput(logic solutionLogicDefinition) *schema.LogicPortDef {
	if len(logic.Output) > 0 {
		name, _ := logic.Output["name"].(string)
		typeName, _ := logic.Output["type"].(string)
		unit, _ := logic.Output["unit"].(string)
		description, _ := logic.Output["description"].(string)
		if name != "" {
			return &schema.LogicPortDef{Name: name, Type: solutionPortType(typeName, unit), Unit: unit, Required: true, Description: description}
		}
	}
	for _, output := range logic.Outputs {
		if name, ok := output.(string); ok && name != "" {
			return &schema.LogicPortDef{Name: name, Type: "string", Required: true}
		}
	}
	return nil
}

func solutionPortType(typeName, unit string) string {
	if typeName != "" {
		return typeName
	}
	if unit != "" {
		return "number"
	}
	return "string"
}

func compileSolutionObject(model *schema.OntologyModel, domainKey string, object solutionObjectDefinition, binding solutionObjectBinding, projection solutionOntologyProjection) error {
	if object.ID == "" || object.Name == "" || len(object.Identity) == 0 {
		return fmt.Errorf("object id, name and identity are required")
	}
	if _, exists := model.EntityTypes[object.ID]; exists {
		return fmt.Errorf("object %q declared more than once", object.ID)
	}
	semanticProperties := map[string]struct{}{}
	for _, name := range binding.SemanticProperties {
		semanticProperties[name] = struct{}{}
	}
	properties := make(map[string]schema.PropertyDef, len(object.Attributes))
	for _, attribute := range object.Attributes {
		if attribute.Name == "" || attribute.Type == "" {
			return fmt.Errorf("object %q has an attribute without name or type", object.ID)
		}
		property := schema.PropertyDef{
			Type: attribute.Type, Required: attribute.Required, Description: attribute.Description, DisplayLabel: attribute.Name,
			Supply: schema.SupplyDef{Kind: schema.SupplyDeclared}, SemanticRole: schema.SemanticRoleNone,
			Carrier: attribute.Carrier, Shape: attribute.Shape, Modality: attribute.Modality,
			Cardinality: attribute.Cardinality, Temporality: attribute.Temporality,
			BindingRef: attribute.BindingRef, Projections: attribute.Projections,
		}
		if strings.HasPrefix(attribute.Type, "enum:") {
			property.Type = "string"
			property.Validation = &schema.ValidationDef{Enum: strings.Split(strings.TrimPrefix(attribute.Type, "enum:"), "|")}
		}
		if strings.Contains(attribute.Type, "ref:") {
			property.Carrier = "ref"
			property.Shape = "object_ref"
		}
		if _, semantic := semanticProperties[attribute.Name]; semantic {
			property.SemanticRole = schema.SemanticRoleLexical + "+" + schema.SemanticRoleEmbedding
		}
		property.NormalizeSemanticRole()
		property.NormalizeFederatedFeature()
		properties[attribute.Name] = property
	}
	description := object.Description
	if len(object.Invariants) > 0 {
		description += " 约束：" + strings.Join(object.Invariants, "；")
	}
	defaults := projection.Spec.ObjectDefaults
	lifecycle := firstNonEmptySolution(defaults.LifecycleState, schema.EntityLifecycleExperimental)
	entity := schema.EntityTypeDef{
		ObjectKind: schema.ObjectKindEntity, Alias: object.Name, NLDefinition: object.Description, Description: description,
		IdentityFields: object.Identity, PrimaryDisplay: binding.PrimaryDisplay, Properties: properties,
		Storage:          schema.StorageDef{Primary: firstNonEmptySolution(defaults.StoragePrimary, "registry"), Attachments: defaults.Attachments},
		ConflictStrategy: firstNonEmptySolution(defaults.ConflictStrategy, "human_review"), CognitiveDomain: domainKey,
		LifecycleState: lifecycle, IntentVisibility: firstNonEmptySolution(binding.IntentVisibility, schema.IntentVisibilitySupporting),
		ObjectViews: object.ObjectViews, Projections: object.Projections,
	}
	entity.NormalizeLifecycleState()
	model.EntityTypes[object.ID] = entity
	return nil
}

func validateSolutionActionTargets(model *schema.OntologyModel) error {
	seen := map[string]struct{}{}
	for _, action := range model.Actions {
		if _, duplicate := seen[action.ID]; duplicate {
			return fmt.Errorf("action %q declared more than once", action.ID)
		}
		seen[action.ID] = struct{}{}
		if !model.IsEntityOrInterface(action.TargetEntity) {
			return fmt.Errorf("action %q: target_entity %q not declared", action.ID, action.TargetEntity)
		}
	}
	return nil
}

func readSolutionReleaseAssets(catalogRoot, releasePath string, release solutionDomainRelease) ([]loadedSolutionAsset, error) {
	assets := make([]loadedSolutionAsset, 0, len(release.Spec.Includes))
	for _, relative := range release.Spec.Includes {
		path, err := resolveSolutionPath(catalogRoot, filepath.Dir(releasePath), relative)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read domain asset %s: %w", path, err)
		}
		var envelope solutionAssetEnvelope
		if err := yaml.Unmarshal(data, &envelope); err != nil {
			return nil, fmt.Errorf("parse domain asset %s: %w", path, err)
		}
		assets = append(assets, loadedSolutionAsset{Path: path, Kind: envelope.Kind, Data: data})
	}
	return assets, nil
}

func readSolutionSemanticContract(assets []loadedSolutionAsset) (*solutionSemanticContract, error) {
	var contract *solutionSemanticContract
	for _, asset := range assets {
		if asset.Kind != "SemanticContract" {
			continue
		}
		if contract != nil {
			return nil, fmt.Errorf("exactly one SemanticContract is required")
		}
		var parsed solutionSemanticContract
		if err := yaml.Unmarshal(asset.Data, &parsed); err != nil {
			return nil, fmt.Errorf("parse %s: %w", asset.Path, err)
		}
		if parsed.Metadata.ID == "" || parsed.Metadata.Version == "" {
			return nil, fmt.Errorf("SemanticContract id and version are required")
		}
		contract = &parsed
	}
	if contract == nil {
		return nil, fmt.Errorf("exactly one SemanticContract is required")
	}
	return contract, nil
}

func solutionDomainReleaseDigest(catalogRoot, releasePath string, release solutionDomainRelease) (string, []string, error) {
	paths := []string{releasePath}
	for _, relative := range release.Spec.Includes {
		path, err := resolveSolutionPath(catalogRoot, filepath.Dir(releasePath), relative)
		if err != nil {
			return "", nil, err
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)
	hash := sha256.New()
	base := filepath.Dir(releasePath)
	for _, path := range paths {
		relative, err := filepath.Rel(base, path)
		if err != nil {
			return "", nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", nil, err
		}
		hash.Write([]byte(filepath.ToSlash(relative)))
		hash.Write([]byte{0})
		hash.Write(data)
		hash.Write([]byte{0})
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil)), paths, nil
}

func findSolutionCatalogRoot(solutionRoot string) (string, error) {
	current := solutionRoot
	for {
		if _, err := os.Stat(filepath.Join(current, "catalog.yaml")); err == nil {
			return current, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	// A standalone solution is a valid repository by itself. Catalog discovery
	// remains available for shared domain releases, but it is not a prerequisite
	// for a solution that carries its own ontology.
	return solutionRoot, nil
}

func resolveSolutionPath(catalogRoot, base, relative string) (string, error) {
	if filepath.IsAbs(relative) {
		return "", fmt.Errorf("absolute solution path is forbidden: %s", relative)
	}
	path := filepath.Clean(filepath.Join(base, relative))
	rel, err := filepath.Rel(catalogRoot, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("solution path escapes catalog root: %s", relative)
	}
	return path, nil
}

func readSolutionDomainLabel(releasePath, fallback string) string {
	path := filepath.Clean(filepath.Join(filepath.Dir(releasePath), "..", "..", "domain.yaml"))
	data, err := os.ReadFile(path)
	if err != nil {
		return fallback
	}
	var document struct {
		Metadata struct {
			Name string `yaml:"name"`
		} `yaml:"metadata"`
	}
	if yaml.Unmarshal(data, &document) != nil || document.Metadata.Name == "" {
		return fallback
	}
	return document.Metadata.Name
}

func uniqueSolutionPaths(root string, paths []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(paths))
	for _, path := range paths {
		relative, err := filepath.Rel(root, path)
		if err != nil {
			continue
		}
		relative = filepath.ToSlash(relative)
		if _, ok := seen[relative]; ok {
			continue
		}
		seen[relative] = struct{}{}
		result = append(result, relative)
	}
	sort.Strings(result)
	return result
}

func firstNonEmptySolution(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
