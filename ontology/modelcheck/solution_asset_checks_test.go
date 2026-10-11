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

func TestValidateModelChecksJourneyActionContract(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Actions: []schema.ActionDef{{ID: "notify", TargetEntity: "Contract"}},
		Journeys: []schema.JourneyDef{{
			ID:                "review",
			Name:              "合同评审",
			TrackedObjectType: "Contract",
			Stages:            []schema.JourneyStageDef{{ID: "s1", Name: "受理"}},
			ActionContract: &schema.JourneyActionContract{
				AllowedActionRefs: []string{"missing_action"},
				StageConstraints: []schema.StageActionConstraint{
					{Stage: "missing_stage", ActionRefs: []string{"notify"}},
				},
			},
		}},
	}

	report := ValidateModel(m)
	var danglingAction, danglingStage bool
	for _, issue := range report.Issues {
		if issue.Code == "journey.allowed_action_dangling" {
			danglingAction = true
		}
		if issue.Code == "journey.stage_constraint_stage_dangling" {
			danglingStage = true
		}
	}
	if !danglingAction || !danglingStage {
		t.Fatalf("expected action and stage constraint issues, got %+v", report.Issues)
	}
}

func TestValidateModelAcceptsCompleteJourneyActionContract(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Actions: []schema.ActionDef{{ID: "notify", TargetEntity: "Contract"}},
		Journeys: []schema.JourneyDef{{
			ID:                "review",
			Name:              "合同评审",
			TrackedObjectType: "Contract",
			Stages:            []schema.JourneyStageDef{{ID: "s1", Name: "受理"}},
			ActionContract: &schema.JourneyActionContract{
				AllowedActionRefs: []string{"notify"},
				StageConstraints: []schema.StageActionConstraint{
					{Stage: "s1", ActionRefs: []string{"notify"}},
				},
			},
		}},
	}

	report := ValidateModel(m)
	if !report.OK {
		t.Fatalf("complete action contract rejected: %+v", report.Issues)
	}
}

func TestValidateModelRejectsUnknownGuardCheckName(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Journeys: []schema.JourneyDef{{
			ID:                "review",
			TrackedObjectType: "Contract",
			Stages:            []schema.JourneyStageDef{{ID: "s1", Name: "受理"}},
			GuardContract: &schema.JourneyGuardContract{
				Checks: []string{"identity", "permission", "typo_check"},
			},
		}},
	}

	report := ValidateModel(m)
	found := false
	for _, issue := range report.Issues {
		if issue.Code == "journey.guard_check_unknown" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected guard_check_unknown issue, got %+v", report.Issues)
	}
}

func TestValidateModelAcceptsNamedGuardContract(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Journeys: []schema.JourneyDef{{
			ID:                "review",
			TrackedObjectType: "Contract",
			Stages:            []schema.JourneyStageDef{{ID: "s1", Name: "受理"}},
			GuardContract: &schema.JourneyGuardContract{
				IdentityCheck:    true,
				PermissionCheck:  true,
				LogicCheck:       true,
				EvidenceCheck:    true,
				StateCheck:       true,
				ApprovalCheck:    true,
				IdempotencyCheck: true,
				FreshnessCheck:   true,
				FailClosed:       true,
			},
		}},
	}

	report := ValidateModel(m)
	if !report.OK {
		t.Fatalf("named guard contract rejected: %+v", report.Issues)
	}
}

func TestValidateModelChecksJourneyInternalReferences(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Journeys: []schema.JourneyDef{{
			ID:                "review",
			TrackedObjectType: "Contract",
			Stages: []schema.JourneyStageDef{
				{ID: "s1", Name: "受理"},
			},
			Branches: []schema.JourneyBranchDef{
				{ID: "b1", Name: "大额", Stages: []string{"missing_branch_stage"}},
			},
			Timeouts: []schema.JourneyTimeout{
				{ID: "t1", Stage: "missing_timeout_stage", Duration: "P2D", Action: "escalate"},
			},
		}},
	}

	report := ValidateModel(m)
	var branchDangling, timeoutDangling bool
	for _, issue := range report.Issues {
		if issue.Code == "journey.branch_stage_dangling" {
			branchDangling = true
		}
		if issue.Code == "journey.timeout_stage_dangling" {
			timeoutDangling = true
		}
	}
	if !branchDangling || !timeoutDangling {
		t.Fatalf("expected branch and timeout dangling issues, got %+v", report.Issues)
	}
}

func TestValidateModelChecksJourneyTransitionAndWaitReferences(t *testing.T) {
	m := &schema.OntologyModel{
		Version: "1",
		Domain:  "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Contract": {IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}},
		},
		Journeys: []schema.JourneyDef{{
			ID:                "review",
			TrackedObjectType: "Contract",
			Stages: []schema.JourneyStageDef{
				{ID: "s1", Name: "受理", Transitions: []schema.JourneyTransition{
					{NextStage: "missing_next_stage"},
				}},
				{ID: "s2", Name: "评审", NextStages: []string{"missing_legacy_next"}, WaitFor: &schema.JourneyWaitDef{WaitType: "event", TimeoutRef: "missing_timeout"}},
			},
		}},
	}

	report := ValidateModel(m)
	var transitionDangling, nextStageDangling, waitTimeoutDangling bool
	for _, issue := range report.Issues {
		if issue.Code == "journey.transition_stage_dangling" {
			transitionDangling = true
		}
		if issue.Code == "journey.next_stage_dangling" {
			nextStageDangling = true
		}
		if issue.Code == "journey.wait_timeout_dangling" {
			waitTimeoutDangling = true
		}
	}
	if !transitionDangling || !nextStageDangling || !waitTimeoutDangling {
		t.Fatalf("expected transition/next/wait issues, got %+v", report.Issues)
	}
}
