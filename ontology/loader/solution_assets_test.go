package loader

import "testing"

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
