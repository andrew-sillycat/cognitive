package projection

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestMetaModelCountsFeaturesAndStorageBindings(t *testing.T) {
	model := &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Sensor": {Features: map[string]schema.FeatureDef{"id": {Type: "string"}, "series": {Type: "number"}}},
		},
		StorageBindings: []schema.StorageBindingDef{{Ref: "series", ConnectorRef: "connector.telemetry"}},
	}
	projector := NewProjector(model)
	if detail := projector.GetMetaModelDetail("feature"); detail == nil || detail.InstanceCount != 2 {
		t.Fatalf("feature detail = %#v", detail)
	}
	if detail := projector.GetMetaModelDetail("storage_binding"); detail == nil || detail.InstanceCount != 1 || detail.Statistics.ByCategory["connector.telemetry"] != 1 {
		t.Fatalf("storage binding detail = %#v", detail)
	}
}

func TestMetaModelCountsBusinessResourcesByType(t *testing.T) {
	model := &schema.OntologyModel{BusinessResources: []schema.BusinessResourceDef{
		{ID: "api", Type: schema.BusinessResourceTypeAPI},
		{ID: "skill", Type: schema.BusinessResourceTypeSkill},
	}}
	detail := NewProjector(model).GetMetaModelDetail("business_resource")
	if detail == nil || detail.InstanceCount != 2 || detail.Statistics.ByCategory["api"] != 1 || detail.Statistics.ByCategory["skill"] != 1 {
		t.Fatalf("business resource detail = %#v", detail)
	}
}
