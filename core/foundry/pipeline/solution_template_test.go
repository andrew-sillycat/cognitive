//go:build industry

package pipeline

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
)

func TestSolutionPipelineTemplateLoadsInstantiatesAndValidates(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "..", "..", "solutions", "solutions", "futian-economic-analysis"))
	templates, err := LoadSolutionDefinitionTemplates(root)
	if err != nil {
		t.Fatalf("load solution templates: %v", err)
	}
	if len(templates) != 1 || templates[0].ID != "futian-report-to-economic-facts" {
		t.Fatalf("unexpected solution templates: %#v", templates)
	}
	loadedSolution, err := loader.LoadSolution(root)
	if err != nil {
		t.Fatalf("load solution ontology: %v", err)
	}
	targets := []OntologyTarget{
		{Kind: "entity", Ref: "analysis-claim"},
		{Kind: "entity", Ref: "evidence"},
		{Kind: "entity", Ref: "indicator-fact"},
		{Kind: "entity", Ref: "industry-performance"},
	}
	template, ok := MatchDefinitionTemplate(templates, "document", targets)
	if !ok {
		t.Fatal("report target set did not match the solution template")
	}
	definition, err := InstantiateDefinitionTemplate(*template, DefinitionTemplateContext{
		TaskID: "ingest-economic-1", TaskName: "月度经济报告", Domain: loadedSolution.Model.Domain,
		ModelVersion: loadedSolution.Model.Version, MediaType: "pdf",
	})
	if err != nil {
		t.Fatal(err)
	}
	if definition.Metadata.Revision != 1 || !strings.Contains(definition.Metadata.Name, "统计内参到经济分析事实") || len(definition.Spec.Targets) != 4 || len(definition.Spec.SupportingTargets) != 12 || len(EffectiveDefinitionTargets(definition)) != 16 {
		t.Fatalf("instantiated template metadata mismatch: %#v", definition.Metadata)
	}
	var sourceRef string
	for _, node := range definition.Spec.Nodes {
		if node.ID == "document-source" {
			sourceRef, _ = node.Config["resource_ref"].(string)
		}
	}
	if sourceRef != "resource://ingest-file/ingest-economic-1" {
		t.Fatalf("task placeholder was not bound: %q", sourceRef)
	}
	validation := ValidateDefinition(definition, BuiltinOperatorRegistry(), loadedSolution.Model)
	if !validation.Valid {
		t.Fatalf("solution runtime definition is invalid: %#v", validation.Issues)
	}
}
