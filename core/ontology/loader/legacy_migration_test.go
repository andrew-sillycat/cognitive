package loader

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestMigrateLegacyAssetsOnlyConvertsOrchestration(t *testing.T) {
	model := &schema.OntologyModel{
		Orchestrations: []schema.OrchestrationDef{{ID: "legacy_flow", Name: "旧流程", Pipeline: []schema.PipelineStep{{Block: "notify"}}}},
	}
	migrated, report, err := MigrateLegacyAssets(model)
	if err != nil {
		t.Fatalf("MigrateLegacyAssets: %v", err)
	}
	if len(migrated.Workflows) != 1 || migrated.Workflows[0].Steps[0].Action != "notify" {
		t.Fatalf("workflow migration = %+v", migrated.Workflows)
	}
	if len(report.MigratedOrchestrations) != 1 {
		t.Fatalf("migration report = %+v", report)
	}
	if len(model.Workflows) != 0 {
		t.Fatal("source model was mutated")
	}
}
