package graph

import (
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"testing"
)

func TestInlineGraphProjection(t *testing.T) {
	entity := &registry.Entity{
		ID: "sensor:one", EntityType: "Sensor", TenantID: "tenant-a",
		IdentityFields: map[string]any{"id": "one"},
		InlineValues: map[string]registry.FeatureValue{
			"status": {Value: "online"},
			"notes":  {Value: "do not project"},
		},
		LifecycleState: registry.LifecycleActive,
	}
	model := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{
		"Sensor": {
			Features: map[string]schema.FeatureDef{
				"id":     {Type: "string", Required: true},
				"status": {Type: "string"},
				"notes":  {Type: "string"},
				"series": {Type: "number", Carrier: schema.CarrierQuery, BindingRef: "series-binding"},
			},
			Projections: []schema.ProjectionDef{{
				Target: schema.ProjectionGraph, Mode: schema.ProjectionSummary,
				Fields: []string{"status", "series"},
			}},
		},
	}}
	node := ProjectNode(model, entity)
	if node == nil || node.Props["id"] != "one" || node.Props["status"] != "online" {
		t.Fatalf("projected node = %#v", node)
	}
	if _, leaked := node.Props["notes"]; leaked {
		t.Fatalf("undeclared property leaked into explicit projection: %#v", node.Props)
	}
	if _, external := node.Props["series"]; external {
		t.Fatalf("graph sync must not dereference external features: %#v", node.Props)
	}
}
