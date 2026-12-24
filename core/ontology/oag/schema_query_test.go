package oag

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/internal/memstore"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestSchemaLookupExposesFederatedFeatureSemantics(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0", Domain: "telemetry",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {
				Alias: "传感器",
				Features: map[string]schema.FeatureDef{
					"z_temperature": {
						Type: "number", Modality: schema.ModalityTimeSeries, Carrier: schema.CarrierQuery,
						BindingRef: "sensor-temperature", Temporality: schema.TemporalityDef{Mode: schema.TemporalEventStream},
					},
					"a_id": {Type: "string", Required: true},
				},
			},
		},
	}
	store := memstore.NewRegistryStore()
	result, err := NewService(model, store, store).Query(context.Background(), QueryRequest{
		QueryType: QuerySchemaLookup, Target: Target{EntityTypes: []string{"Sensor"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Schema == nil || result.Schema.Concept != "Features" || len(result.Schema.Items) != 2 {
		t.Fatalf("schema lookup = %#v", result.Schema)
	}
	if result.Schema.Items[0].Name != "a_id" || result.Schema.Items[1].Name != "z_temperature" {
		t.Fatalf("features are not deterministically ordered: %#v", result.Schema.Items)
	}
	extra := result.Schema.Items[1].Extra
	if extra["modality"] != schema.ModalityTimeSeries || extra["carrier"] != schema.CarrierQuery || extra["binding_ref"] != "sensor-temperature" {
		t.Fatalf("federated semantics missing from schema item: %#v", extra)
	}
}

func TestSchemaMetaListsStorageBindings(t *testing.T) {
	model := federatedTestModel()
	store := memstore.NewRegistryStore()
	result, err := NewService(model, store, store).Query(context.Background(), QueryRequest{
		QueryType: QuerySchemaMeta, Target: Target{MetaConcept: "StorageBindings"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Schema == nil || len(result.Schema.Items) != 1 {
		t.Fatalf("storage bindings schema = %#v", result.Schema)
	}
	item := result.Schema.Items[0]
	if item.Name != "sensor-temperature" || item.Extra["connector_ref"] != "connector.telemetry" {
		t.Fatalf("storage binding item = %#v", item)
	}
}
