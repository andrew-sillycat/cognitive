package loader

import (
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// LegacyMigrationReport records what can be migrated mechanically and what
// still needs domain review. It only converts deterministic orchestration structure.
type LegacyMigrationReport struct {
	MigratedOrchestrations []string `json:"migrated_orchestrations"`
	Warnings               []string `json:"warnings,omitempty"`
}

// MigrateLegacyAssets copies a model and converts deterministic legacy
// OrchestrationDef pipelines into WorkflowDefinition steps.
func MigrateLegacyAssets(source *schema.OntologyModel) (*schema.OntologyModel, *LegacyMigrationReport, error) {
	if source == nil {
		return nil, nil, fmt.Errorf("migrate legacy assets: model is nil")
	}
	model := schema.CloneOntologyModel(source)
	report := &LegacyMigrationReport{}
	workflowIDs := make(map[string]struct{}, len(model.Workflows))
	for _, workflow := range model.Workflows {
		workflowIDs[workflow.ID] = struct{}{}
	}
	for _, orchestration := range model.Orchestrations {
		if orchestration.ID == "" {
			continue
		}
		if _, exists := workflowIDs[orchestration.ID]; exists {
			report.Warnings = append(report.Warnings, fmt.Sprintf("orchestration %q skipped: workflow with same id already exists", orchestration.ID))
			continue
		}
		workflow := schema.WorkflowDefinition{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: orchestration.ID, Name: orchestration.Name, Description: "migrated from OrchestrationDef"},
			Trigger:            orchestration.Trigger,
			FailurePolicy:      orchestration.OnBlockFail,
		}
		for index, step := range orchestration.Pipeline {
			workflow.Steps = append(workflow.Steps, schema.WorkflowStep{ID: fmt.Sprintf("step_%d", index+1), Action: step.Block})
		}
		model.Workflows = append(model.Workflows, workflow)
		workflowIDs[workflow.ID] = struct{}{}
		report.MigratedOrchestrations = append(report.MigratedOrchestrations, orchestration.ID)
	}
	return model, report, nil
}
