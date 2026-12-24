//go:build industry

package factingestion

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
)

func TestIngestPipelineDefinition_UsesMatchingSolutionRuntimeTemplate(t *testing.T) {
	ctx := context.Background()
	root := filepath.Clean(filepath.Join("..", "..", "..", "solutions", "solutions", "futian-economic-analysis"))
	loaded, err := loader.LoadSolution(root)
	if err != nil {
		t.Fatal(err)
	}
	templates, err := pipeline.LoadSolutionDefinitionTemplates(root)
	if err != nil {
		t.Fatal(err)
	}
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{
		ID: "ingest-solution-template", TenantID: "tenant-test", Name: "经济运行报告", SourcePath: "/tmp/economic-report.pdf",
		TargetTypes:    []string{"analysis-claim", "evidence", "indicator-fact", "industry-performance"},
		OntologyDomain: loaded.Model.Domain, OntologyVersion: loaded.Model.Version,
	}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(foundrysnapshot.Static{Model: loaded.Model}, tasks, "").WithPipelineDefinitionTemplates(templates)
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(definition.Metadata.Name, "统计内参到经济分析事实") || definition.Spec.Target.Ref != "indicator-fact" || len(definition.Spec.Targets) != 4 || len(definition.Spec.SupportingTargets) != 12 || len(definition.Spec.Nodes) != 24 || len(definition.Spec.Edges) != 38 {
		t.Fatalf("solution template was not instantiated: %#v", definition.Metadata)
	}
	configByNode := map[string]map[string]any{}
	for _, node := range definition.Spec.Nodes {
		configByNode[node.ID] = node.Config
	}
	if configByNode["document-source"]["resource_ref"] != "resource://ingest-file/"+task.ID || configByNode["document-layout"]["strategy"] != "table-first" || configByNode["quality"]["policy_ref"] != "policy://analysis-evidence-required@1.0.0" {
		t.Fatalf("solution template parameters were not preserved: %#v", configByNode)
	}
}
