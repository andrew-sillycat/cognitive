package modelcheck

import (
	"testing"

	"dintal.io/ontology/schema"
)

func TestValidateModelChecksFinalSolutionAssetReferences(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Logic:           []schema.LogicDef{{ID: "risk", Intent: "判断风险", AppliesTo: "Contract", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Expression: "true"}},
		Actions:         []schema.ActionDef{{ID: "notify", TargetEntity: "Contract"}},
		MetricSpecs:     []schema.MetricSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "amount"}}},
		AnalysisMethods: []schema.AnalysisMethodSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "ranking"}}},
		AnalysisSpecs: []schema.AnalysisSpec{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "risk_analysis"},
			MetricRefs:         []string{"amount"},
			MethodRefs:         []string{"ranking"},
			LogicRefs:          []string{"risk"},
		}},
		ReportSections: []schema.ReportSectionSpec{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "risk_section"},
			AnalysisRefs:       []string{"risk_analysis"},
			MetricRefs:         []string{"amount"},
			MethodRefs:         []string{"ranking"},
		}},
		Workflows: []schema.WorkflowDefinition{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "risk_workflow"},
			Steps:              []schema.WorkflowStep{{ID: "s1", Action: "notify"}},
		}},
	}

	report := ValidateModel(m)
	if !report.OK {
		t.Fatalf("valid solution assets rejected: %+v", report.Issues)
	}
}

func TestValidateModelRejectsDanglingAnalysisAndWorkflowReferences(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		AnalysisSpecs: []schema.AnalysisSpec{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "analysis"},
			MetricRefs:         []string{"missing_metric"},
		}},
		Workflows: []schema.WorkflowDefinition{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "workflow"},
			Steps:              []schema.WorkflowStep{{ID: "s1", Action: "missing_action"}},
		}},
	}

	report := ValidateModel(m)
	if report.OK {
		t.Fatal("dangling final-model references unexpectedly accepted")
	}
}

func TestValidateModelJourneyUsesTrackedObjectAndMemoryContract(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract":   {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
			"ReviewCase": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Journeys: []schema.JourneyDef{{
			ID:                "contract_review",
			SubjectType:       "Contract",
			TrackedObjectType: "ReviewCase",
			MemoryContract: &schema.JourneyMemoryContract{Writes: []schema.MemoryWrite{{
				When: "review.completed", Target: "tracked_object", SchemaRef: "ReviewCase.outcome",
			}}},
		}},
	}

	report := ValidateModel(m)
	if !report.OK {
		t.Fatalf("valid Journey contract rejected: %+v", report.Issues)
	}
}

func TestValidateModelChecksJourneyEvaluationSuiteReferences(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Journeys: []schema.JourneyDef{{
			ID:                "review",
			Name:              "合同评审",
			TrackedObjectType: "Contract",
			Stages:            []schema.JourneyStageDef{{ID: "s1", Name: "受理"}},
			EvaluationContract: &schema.JourneyEvaluationContract{
				SuiteRefs: []string{"missing_suite"},
			},
		}},
	}

	report := ValidateModel(m)
	found := false
	for _, issue := range report.Issues {
		if issue.Code == "journey.evaluation_suite_dangling" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected journey.evaluation_suite_dangling issue, got %+v", report.Issues)
	}
}

func TestValidateModelAcceptsDeclaredEvaluationSuite(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Journeys: []schema.JourneyDef{{
			ID:                "review",
			Name:              "合同评审",
			TrackedObjectType: "Contract",
			Stages:            []schema.JourneyStageDef{{ID: "s1", Name: "受理"}},
			EvaluationContract: &schema.JourneyEvaluationContract{
				SuiteRefs: []string{"review_acceptance"},
			},
		}},
		EvaluationSuites: []schema.EvaluationSuite{{
			DefinitionEnvelope: schema.DefinitionEnvelope{ID: "review_acceptance"},
		}},
	}

	report := ValidateModel(m)
	if !report.OK {
		t.Fatalf("declared evaluation suite rejected: %+v", report.Issues)
	}
}
