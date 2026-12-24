package modelcheck

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestValidateModelFederatedFeatureAndBindingClosure(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0",
		Domain:  "telemetry",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {
				IdentityFields: []string{"id"},
				Features: map[string]schema.FeatureDef{
					"id": {Type: "string", Required: true},
					"temperature": {
						Type: "number", Modality: schema.ModalityTimeSeries,
						Carrier: schema.CarrierQuery, Cardinality: schema.CardinalityMany,
						Temporality: schema.TemporalityDef{Mode: schema.TemporalEventStream},
						BindingRef:  "sensor-temperature",
					},
				},
				ObjectViews: []schema.ObjectViewDef{{Name: "monitoring", Features: []string{"id", "temperature"}}},
			},
		},
		StorageBindings: []schema.StorageBindingDef{{
			Ref: "sensor-temperature", EntityType: "Sensor", Feature: "temperature",
			ConnectorRef: "connector.telemetry", Consistency: schema.ConsistencySnapshot,
		}},
	}

	report := ValidateModel(model)
	if !report.OK {
		t.Fatalf("valid federated model should pass: %+v", report.Issues)
	}
}

func TestValidateModelRejectsBindingAndProjectionBreaks(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0",
		Domain:  "telemetry",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {
				IdentityFields: []string{"id"},
				Properties: map[string]schema.PropertyDef{
					"id":          {Type: "string", Required: true},
					"temperature": {Type: "number", Carrier: schema.CarrierQuery},
				},
				ObjectViews: []schema.ObjectViewDef{
					{Name: "empty"},
					{Name: "empty", Features: []string{"missing"}},
				},
				Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionNone, Fields: []string{"id"}}},
			},
		},
		StorageBindings: []schema.StorageBindingDef{
			{Ref: "first", EntityType: "Sensor", Feature: "temperature", ConnectorRef: "connector.one"},
			{Ref: "second", EntityType: "Sensor", Feature: "temperature", ConnectorRef: "connector.two"},
		},
	}

	c := codes(ValidateModel(model))
	for _, code := range []string{
		"storage_binding.target_unreferenced",
		"storage_binding.target_duplicate",
		"object_view.features_missing",
		"object_view.name_duplicate",
		"object_view.feature_dangling",
		"projection.none_has_fields",
	} {
		if c[code] == 0 {
			t.Errorf("expected %s, got %+v", code, c)
		}
	}
}

func TestValidateModelWarnsWhenGraphProjectionReadsExternalFeature(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0",
		Domain:  "telemetry",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {
				IdentityFields: []string{"id"},
				Properties: map[string]schema.PropertyDef{
					"id": {Type: "string", Required: true},
					"temperature": {
						Type: "number", Carrier: schema.CarrierQuery, BindingRef: "sensor-temperature",
					},
				},
				Projections: []schema.ProjectionDef{{Target: schema.ProjectionGraph, Mode: schema.ProjectionSummary, Fields: []string{"temperature"}}},
			},
		},
		StorageBindings: []schema.StorageBindingDef{{
			Ref: "sensor-temperature", EntityType: "Sensor", Feature: "temperature", ConnectorRef: "connector.telemetry",
		}},
	}

	report := ValidateModel(model)
	if report.Errors != 0 || codes(report)["projection.graph_external_feature"] != 1 {
		t.Fatalf("expected one external graph warning and no errors: %+v", report.Issues)
	}
}
