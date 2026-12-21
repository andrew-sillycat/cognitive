package loader

import (
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const baseOntology = `
version: "1.0"
domain: test
entity_types:
  Brand:
    identity_fields: [name]
    properties:
      name:
        type: string
        required: true
`

func TestParseRequiresDeclaredModelVersion(t *testing.T) {
	const declaration = `
model_versions:
  - id: approved-v1
    alias: current
    provider: example
    model_type: llm
`
	const rule = `
logic:
  - id: classify
    applies_to: Brand
    logic_type: inference
    intent: Classify this brand
    resolution: {kind: model}
    model_ref: `
	for _, tc := range []struct{ ref, extra, code string }{
		{"approved-v1", "", ""},
		{"'  '", "", "logic.model_ref_missing"},
		{"never-registered", "", "logic.model_ref_not_found"},
		{"current", "", "logic.model_ref_not_found"},
		{"approved-v1", "  - id: approved-v1\n", "model_version.id_duplicate"},
	} {
		t.Run(tc.ref+tc.code, func(t *testing.T) {
			_, err := Parse([]byte(baseOntology + declaration + tc.extra + rule + tc.ref))
			if tc.code == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "["+tc.code+"]") {
				t.Fatalf("want %s, got %v", tc.code, err)
			}
		})
	}
}

func TestParseAcceptsValidCognitiveDomain(t *testing.T) {
	cases := []string{
		"management_architecture",
		"business_operation",
		"shared_foundation",
		"custom_domain", // 任何非空值都应该被 parse 接受，合法性由 loader 对照 manifest 校验
	}
	for _, domain := range cases {
		t.Run(domain, func(t *testing.T) {
			yaml := strings.Replace(baseOntology, "    identity_fields:", "    cognitive_domain: "+domain+"\n    identity_fields:", 1)
			model, err := Parse([]byte(yaml))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := model.EntityTypes["Brand"].CognitiveDomain; got != domain {
				t.Fatalf("cognitive_domain = %q, want %q", got, domain)
			}
		})
	}
}

func TestParseMigratesLegacyCalculationToFunctionForDerivedProperty(t *testing.T) {
	model, err := Parse([]byte(`
version: "1.0"
domain: test
logic:
  - id: achievement-rate
    name: 达成率
    intent: 计算达成率
    logic_type: calculation
    applies_to: Brand
    resolution: {kind: deterministic}
    inputs:
      - {name: actual, type: decimal, required: true}
      - {name: target, type: decimal, required: true}
    output: {name: rate, type: decimal}
    expression: actual / target
entity_types:
  Brand:
    identity_fields: [name]
    properties:
      name: {type: string, required: true}
      rate:
        type: decimal
        supply: {kind: derived, descriptor: {logic_ref: achievement-rate}}
`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(model.Functions) != 1 || model.Functions[0].ID != "achievement-rate" {
		t.Fatalf("functions = %#v", model.Functions)
	}
	if got := model.EntityTypes["Brand"].Properties["rate"].Supply.Descriptor; got["function_ref"] != "achievement-rate" || got["logic_ref"] != "" {
		t.Fatalf("derived descriptor = %#v", got)
	}
}

func TestParseNormalizesFeaturesVocabulary(t *testing.T) {
	model, err := Parse([]byte(`
version: "1.0"
domain: telemetry
entity_types:
  Sensor:
    identity_fields: [id]
    features:
      id:
        type: string
        required: true
      temperature:
        type: number
        modality: timeseries
        carrier: query
        temporality:
          mode: event_stream
        binding_ref: sensor-temperature
storage_bindings:
  - ref: sensor-temperature
    entity_type: Sensor
    feature: temperature
    connector_ref: connector.telemetry
    locator:
      measurement: sensor_temperature
`))
	if err != nil {
		t.Fatalf("parse features: %v", err)
	}
	entity := model.EntityTypes["Sensor"]
	if entity.Features != nil {
		t.Fatalf("source-level features should be cleared after normalization: %#v", entity.Features)
	}
	feature, ok := entity.Properties["temperature"]
	if !ok {
		t.Fatal("normalized properties does not contain temperature")
	}
	if feature.Modality != schema.ModalityTimeSeries || feature.Carrier != schema.CarrierQuery || feature.Temporality.Mode != schema.TemporalEventStream {
		t.Fatalf("multimodal feature fields were not preserved: %#v", feature)
	}
	if id := entity.Properties["id"]; id.Cardinality != schema.CardinalityOne || id.Carrier != schema.CarrierInline {
		t.Fatalf("identity defaults were not normalized: %#v", id)
	}
}

func TestParseBusinessResourceDeclaration(t *testing.T) {
	model, err := Parse([]byte(`
version: "1.0"
domain: operations
entity_types:
  Task:
    identity_fields: [id]
    properties:
      id: {type: string, required: true}
actions:
  - id: task-review
    name: Task review
business_resources:
  - id: task-review-skill
    name: Task review Skill
    type: skill
    resource_ref: skill://task-review@1.2.0
    version: 1.2.0
    status: active
    lifecycle_stage: supply
    owner_ref: team://operations
    access:
      mode: restricted
      roles: [reviewer]
    implementation_ref: skill://task-review@1.2.0
    action_refs: [task-review]
`))
	if err != nil {
		t.Fatalf("parse business resource: %v", err)
	}
	if len(model.BusinessResources) != 1 || model.BusinessResources[0].ResourceRef != "skill://task-review@1.2.0" {
		t.Fatalf("business resources = %#v", model.BusinessResources)
	}
}

func TestParseRejectsInvalidBusinessResourceDeclarations(t *testing.T) {
	valid := `
  - id: catalog-api
    name: Catalog API
    type: api
    resource_ref: api://catalog@1
    version: "1"
    status: active
    lifecycle_stage: supply
    owner_ref: team://catalog
    access: {mode: internal}
`
	cases := map[string]struct {
		resources string
		want      string
	}{
		"duplicate ref": {
			resources: valid + strings.Replace(valid, "catalog-api", "catalog-api-copy", 1),
			want:      "duplicate resource_ref",
		},
		"runtime endpoint": {
			resources: strings.Replace(valid, "api://catalog@1", "https://catalog.internal/v1", 1),
			want:      "runtime endpoint",
		},
		"credential metadata": {
			resources: valid + "    metadata:\n      api_token: secret\n",
			want:      "credential material",
		},
		"restricted without roles": {
			resources: strings.Replace(valid, "access: {mode: internal}", "access: {mode: restricted}", 1),
			want:      "restricted access requires roles",
		},
		"unknown capability": {
			resources: valid + "    action_refs: [missing]\n",
			want:      `action_ref "missing" not found`,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			yaml := baseOntology + "business_resources:\n" + tc.resources
			_, err := Parse([]byte(yaml))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestParseRejectsDuplicateFeatureVocabulary(t *testing.T) {
	_, err := Parse([]byte(`
version: "1.0"
domain: d
entity_types:
  Sensor:
    identity_fields: [id]
    properties:
      id: {type: string}
    features:
      id: {type: string}
`))
	if err == nil || !strings.Contains(err.Error(), `declared in both features and properties`) {
		t.Fatalf("expected vocabulary conflict, got %v", err)
	}
}

func TestParseRejectsStorageBindingWithoutFeatureBackReference(t *testing.T) {
	_, err := Parse([]byte(`
version: "1.0"
domain: d
entity_types:
  Sensor:
    identity_fields: [id]
    features:
      id: {type: string, required: true}
      temperature: {type: number, carrier: query}
storage_bindings:
  - ref: sensor-temperature
    entity_type: Sensor
    feature: temperature
    connector_ref: connector.telemetry
`))
	if err == nil || !strings.Contains(err.Error(), `declares binding_ref ""`) {
		t.Fatalf("expected bidirectional binding closure error, got %v", err)
	}
}

func TestParseAcceptsUnknownCognitiveDomain(t *testing.T) {
	// cognitive_domain 合法性不再由 parser 校验，由 loader 对照 manifest 校验
	yaml := strings.Replace(baseOntology, "    identity_fields:", "    cognitive_domain: unknown\n    identity_fields:", 1)
	model, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("parse should accept any non-empty cognitive_domain: %v", err)
	}
	if got := model.EntityTypes["Brand"].CognitiveDomain; got != "unknown" {
		t.Fatalf("cognitive_domain = %q, want %q", got, "unknown")
	}
}

func TestParseAllowsEmptyCognitiveDomain(t *testing.T) {
	model, err := Parse([]byte(baseOntology))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := model.EntityTypes["Brand"].CognitiveDomain; got != "" {
		t.Fatalf("cognitive_domain = %q, want empty", got)
	}
}

func TestRejectRetiredDeclarations(t *testing.T) {
	for _, input := range []string{"metrics_file: metrics.yaml", "metric_specs: []", "analysis_specs: [{metric_refs: [a]}]", "report_sections: [{metric_refs: [b]}]"} {
		if _, err := Parse([]byte(input)); err == nil || !strings.Contains(err.Error(), "已停用") {
			t.Errorf("%q: %v", input, err)
		}
	}
	if err := rejectRetiredFields([]byte("evaluation_suites: [{metrics: [accuracy]}]\nentity_types: {A: {properties: {metric_refs: {type: string}}}}")); err != nil {
		t.Fatal(err)
	}
}
