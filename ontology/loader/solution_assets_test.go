package loader

import (
	"testing"

	"dintal.io/ontology/schema"
)

func TestParseFinalSolutionAssetsAndJourneyContract(t *testing.T) {
	model, err := Parse([]byte(`
version: "1"
domain: "test"
entity_types:
  Contract:
    identity_fields: [id]
    properties:
      id: {type: string}
analysis_specs:
  - id: risk_analysis
    kind: ad_hoc
    metric_refs: [amount]
    method_refs: [ranking]
metric_specs:
  - id: amount
    kind: measure
    grain: Contract
analysis_methods:
  - id: ranking
    kind: ranking
journeys:
  - id: contract_review
    subject_type: Contract
    tracked_object_type: Contract
    stages:
      - id: review
        action_refs: [notify]
actions:
  - id: notify
    name: Notify
    target_entity: Contract
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(model.AnalysisSpecs) != 1 || len(model.MetricSpecs) != 1 || len(model.AnalysisMethods) != 1 || len(model.Journeys) != 1 {
		t.Fatalf("final assets not parsed: %+v", model)
	}
}

func TestParseCanonicalSolutionAssetVocabulary(t *testing.T) {
	model, err := Parse([]byte(`
version: "1"
domain: "test"
entity_types:
  Contract:
    identity_fields: [id]
    properties:
      id: {type: string}
analysis_specs:
  - id: risk_analysis
    analysis_kind: risk
    evidence_requirements: [contract_pdf]
    trigger_conditions: [contract.updated]
metric_specs:
  - id: amount
    metric_kind: derived
    grain: Contract
analysis_methods:
  - id: ranking
    method_kind: ranking
report_sections:
  - id: risk_section
    mode: required
    analysis_refs: [risk_analysis]
report_templates:
  - id: contract_report
    section_order: [risk_section]
resource_bindings:
  - id: contract_api
    resource_kind: api
    endpoint_or_ref: api://contracts
harness_bindings:
  - id: default_harness
    harness_type: workflow_runner
delivery_manifests:
  - id: contract_release
    release_ref: release:contract-v1
    workflow_refs: []
    resource_refs: [contract_api]
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if model.AnalysisSpecs[0].AnalysisKind != "risk" || model.MetricSpecs[0].MetricKind != "derived" || model.AnalysisMethods[0].MethodKind != "ranking" {
		t.Fatalf("canonical fields not parsed: %+v %+v %+v", model.AnalysisSpecs[0], model.MetricSpecs[0], model.AnalysisMethods[0])
	}
	if len(model.ReportTemplates) != 1 || model.ReportTemplates[0].SectionOrder[0] != "risk_section" {
		t.Fatalf("report template not parsed: %+v", model.ReportTemplates)
	}
	if len(model.ResourceBindings) != 1 || len(model.HarnessBindings) != 1 || len(model.DeliveryManifests) != 1 {
		t.Fatalf("delivery contracts not parsed: resources=%d harnesses=%d manifests=%d", len(model.ResourceBindings), len(model.HarnessBindings), len(model.DeliveryManifests))
	}
}

func TestParseEvaluationSuiteAndJourneyReference(t *testing.T) {
	model, err := Parse([]byte(`
version: "1"
domain: "test"
entity_types:
  Contract:
    identity_fields: [id]
    properties:
      id: {type: string}
evaluation_suites:
  - id: review_acceptance
    dataset_refs: [golden_contracts]
    eval_cases:
      - id: case_1
        given: ["合同金额 > 100万"]
        expect: ["触发评审"]
    pass_thresholds:
      - metric: accuracy
        operator: ">="
        value: 0.9
journeys:
  - id: contract_review
    subject_type: Contract
    tracked_object_type: Contract
    stages:
      - id: review
    evaluation_contract:
      suite_refs: [review_acceptance]
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(model.EvaluationSuites) != 1 {
		t.Fatalf("evaluation suites not parsed: %+v", model.EvaluationSuites)
	}
	suite := model.EvaluationSuites[0]
	if suite.ID != "review_acceptance" || len(suite.EvalCases) != 1 || len(suite.PassThresholds) != 1 {
		t.Fatalf("suite content wrong: %+v", suite)
	}
	if suite.PassThresholds[0].Metric != "accuracy" || suite.PassThresholds[0].Value != 0.9 {
		t.Fatalf("threshold wrong: %+v", suite.PassThresholds[0])
	}
}

func TestCheckSolutionAssetRefsRejectsDanglingJourneySuite(t *testing.T) {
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
			EvaluationContract: &schema.JourneyEvaluationContract{
				SuiteRefs: []string{"missing_suite"},
			},
		}},
	}
	if err := checkSolutionAssetRefs(m); err == nil {
		t.Fatal("expected dangling journey evaluation suite to be rejected")
	}

	m.EvaluationSuites = []schema.EvaluationSuite{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "missing_suite"}}}
	if err := checkSolutionAssetRefs(m); err != nil {
		t.Fatalf("declared suite should pass: %v", err)
	}
}

func TestCheckSolutionAssetRefsRejectsJourneyActionContractGaps(t *testing.T) {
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
			ActionContract: &schema.JourneyActionContract{
				AllowedActionRefs: []string{"missing_action"},
				StageConstraints: []schema.StageActionConstraint{
					{Stage: "s1", ActionRefs: []string{"missing_action"}},
				},
			},
		}},
	}
	if err := checkSolutionAssetRefs(m); err == nil {
		t.Fatal("expected dangling allowed action to be rejected by pack gate")
	}

	m.Actions = []schema.ActionDef{{ID: "missing_action", TargetEntity: "Contract"}}
	if err := checkSolutionAssetRefs(m); err != nil {
		t.Fatalf("declared action should pass: %v", err)
	}

	m.Journeys[0].ActionContract.StageConstraints[0].Stage = "missing_stage"
	if err := checkSolutionAssetRefs(m); err == nil {
		t.Fatal("expected dangling stage constraint to be rejected by pack gate")
	}
}

func TestParseNormalizesJourneyGuardChecksToBooleans(t *testing.T) {
	model, err := Parse([]byte(`
version: "1"
domain: "test"
entity_types:
  Contract:
    identity_fields: [id]
    properties:
      id: {type: string}
journeys:
  - id: review
    tracked_object_type: Contract
    stages:
      - id: s1
    guard_contract:
      checks: [identity, evidence, freshness]
      fail_closed: true
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	guard := model.Journeys[0].GuardContract
	if guard == nil || !guard.IdentityCheck || !guard.EvidenceCheck || !guard.FreshnessCheck || !guard.FailClosed {
		t.Fatalf("guard checks not normalized: %+v", guard)
	}
	if guard.PermissionCheck || guard.LogicCheck || guard.StateCheck || guard.ApprovalCheck || guard.IdempotencyCheck {
		t.Fatalf("unrelated checks should stay off: %+v", guard)
	}
}

func TestCheckSolutionAssetRefsRejectsJourneyInternalGaps(t *testing.T) {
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
				{ID: "s1", Name: "受理", Transitions: []schema.JourneyTransition{{NextStage: "missing"}}},
			},
			Branches: []schema.JourneyBranchDef{
				{ID: "b1", Name: "b", Stages: []string{"missing_stage"}},
			},
			Timeouts: []schema.JourneyTimeout{
				{ID: "t1", Stage: "missing_stage", Duration: "P2D", Action: "escalate"},
			},
		}},
	}
	if err := checkSolutionAssetRefs(m); err == nil {
		t.Fatal("expected journey internal gaps to be rejected by pack gate")
	}
}
