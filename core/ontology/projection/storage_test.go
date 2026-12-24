package projection

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestStorageViewRoutesCanonicalFeatures(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {
				Features: map[string]schema.FeatureDef{
					"id": {Type: "string", Required: true},
					"manual": {
						Type: "asset_set", Modality: schema.ModalityText, Carrier: schema.CarrierRef,
					},
					"temperature": {
						Type: "number", Modality: schema.ModalityTimeSeries, Carrier: schema.CarrierQuery,
						BindingRef: "sensor-temperature",
					},
				},
			},
		},
		StorageBindings: []schema.StorageBindingDef{{
			Ref: "sensor-temperature", EntityType: "Sensor", Feature: "temperature",
			ConnectorRef: "connector.telemetry", Locator: map[string]string{"measurement": "temperature"},
			Freshness: "5m", Consistency: schema.ConsistencySnapshot,
		}},
	}

	view := NewProjector(model).StorageView("Sensor")
	if view == nil || len(view.FeatureRoutes) != 3 {
		t.Fatalf("storage view = %#v", view)
	}
	routes := map[string]FeatureStorageRoute{}
	for _, route := range view.FeatureRoutes {
		routes[route.Feature] = route
	}
	if route := routes["id"]; route.Status != "inline" || route.ConnectorRef != "registry://inline" {
		t.Fatalf("inline route = %#v", route)
	}
	if route := routes["manual"]; route.Status != "unbound" {
		t.Fatalf("unbound route = %#v", route)
	}
	if route := routes["temperature"]; route.Status != "bound" || route.ConnectorRef != "connector.telemetry" || route.Locator["measurement"] != "temperature" {
		t.Fatalf("bound route = %#v", route)
	}
}
