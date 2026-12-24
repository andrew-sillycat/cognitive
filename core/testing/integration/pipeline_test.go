package integration_test

import (
	"context"
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/factingestion"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
)

func TestReferenceCSVPreview(t *testing.T) {
	ctx := context.Background()
	model, err := loader.LoadYAML("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	path, err := filepath.Abs("../fixtures/organizations.csv")
	if err != nil {
		t.Fatal(err)
	}
	tasks := factingestion.NewMemIngestTaskStore()
	task := &factingestion.IngestTask{ID: "reference-preview", TenantID: "test", Name: "合成企业", SourcePath: path, TargetTypes: []string{"Organization"}, OntologyDomain: model.Domain, OntologyVersion: model.Version}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	svc := factingestion.NewIngestService(snapshot.Static{Model: model}, tasks, "")
	def, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	mapping := model.EntityTypes["Organization"].BoundMappings[0].FieldMap
	for i, n := range def.Spec.Nodes {
		if n.ID == "mapping" {
			def.Spec.Nodes[i].Config["field_map"] = "org_code -> " + mapping["org_code"] + "\nname -> " + mapping["name"]
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *def, def.Metadata.Revision)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save: %v %+v", err, saved)
	}
	resp, err := svc.RunPipelineSample(ctx, task.ID, saved.Definition.Metadata.Revision, 2)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Run == nil || resp.Run.Result.Status != "success" {
		t.Fatalf("preview failed: %+v", resp.Run)
	}
	mapped, receipt := false, false
	for _, n := range resp.Run.Result.Nodes {
		if n.NodeID == "mapping" && len(n.Preview) == 2 {
			mapped = n.Preview[0]["code"] == "ORG-001" && n.Preview[1]["name"] == "示例企业乙"
		}
		if n.NodeID == "upsert" && len(n.Preview) == 1 {
			receipt = n.Preview[0]["sample_only"] == true && n.InputRows == 2 && (n.Preview[0]["would_upsert"] == 2 || n.Preview[0]["would_upsert"] == float64(2))
		}
	}
	if !mapped || !receipt {
		t.Fatalf("expected two mapped rows and dry-run receipt: %+v", resp.Run.Result.Nodes)
	}
}
