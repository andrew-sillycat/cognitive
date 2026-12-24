package catalog

import (
	"context"
	"reflect"
	"testing"
	"time"

	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestBusinessResourceCatalogMergesRealRegistriesByResourceRef(t *testing.T) {
	updated := time.Date(2026, 7, 21, 9, 30, 0, 0, time.UTC)
	data := datasupply.NewEmptyMemDataSupplyStore()
	if err := data.Create(context.Background(), &datasupply.DataSourceRecord{
		ID: "orders", Name: "订单库", Category: "db", Type: "Supabase", Level: "read",
		Status: "ok", ConnectorRef: "connector.orders", Connection: map[string]any{"host": "orders.internal", "port": 5432},
		Objects: []datasupply.DataSourceObject{{Name: "orders", Fields: []datasupply.DataSourceObjField{{Name: "id"}, {Name: "amount"}}}}, UpdatedAt: updated,
	}); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{BusinessResources: []schema.BusinessResourceDef{{
		ID: "risk-skill", Name: "风险评估", Type: schema.BusinessResourceTypeSkill,
		ResourceRef: "skill://risk@1", Version: "1", Status: schema.BusinessResourceStatusActive,
		LifecycleStage: schema.BusinessResourceStageSupply, OwnerRef: "team://risk",
		Access: schema.BusinessResourceAccessDef{Mode: schema.BusinessResourceAccessRestricted, Roles: []string{"reviewer"}},
	}}}
	runtime := NewRuntimeBusinessResourceRegistry()
	runtime.Upsert(RuntimeBusinessResource{
		ID: "runtime-risk", Name: "风险评估", Type: schema.BusinessResourceTypeSkill,
		ResourceRef: "skill://risk@1", Version: "1", Status: BusinessResourceReady,
		ImplementationRef: "skill://risk@1", LifecycleStage: schema.BusinessResourceStageSupply,
	})

	service := NewBusinessResourceService(data, snapshot.Static{Model: model}, runtime)
	response, err := service.List(context.Background(), BusinessResourceListRequest{})
	if err != nil {
		t.Fatalf("list resources: %v", err)
	}
	if response.Total != 2 || response.TypeCounts["data"] != 1 || response.TypeCounts["skill"] != 1 {
		t.Fatalf("catalog summary = %#v", response)
	}
	var skill, datasource *BusinessResourceCatalogItem
	for index := range response.Items {
		switch response.Items[index].Type {
		case "skill":
			skill = &response.Items[index]
		case "data":
			datasource = &response.Items[index]
		}
	}
	if skill == nil || skill.Status != BusinessResourceReady || !reflect.DeepEqual(skill.Sources, []string{"ontology", "runtime"}) || skill.OwnerRef != "team://risk" {
		t.Fatalf("merged skill = %#v", skill)
	}
	if datasource == nil || datasource.DataSourceID != "orders" || datasource.ObjectCount != 1 || datasource.FieldCount != 2 || datasource.Version != updated.Format(time.RFC3339Nano) {
		t.Fatalf("data source projection = %#v", datasource)
	}
}

func TestBusinessResourceCatalogFiltersWithoutChangingTypeCounts(t *testing.T) {
	runtime := NewRuntimeBusinessResourceRegistry()
	runtime.Upsert(RuntimeBusinessResource{ID: "api", Name: "Catalog API", Type: "api", ResourceRef: "api://catalog@1", Status: BusinessResourceReady})
	runtime.Upsert(RuntimeBusinessResource{ID: "tool", Name: "Search Tool", Type: "tool", ResourceRef: "tool://search@1", Status: BusinessResourceUnavailable})
	service := NewBusinessResourceService(nil, snapshot.Static{Model: &schema.OntologyModel{}}, runtime)

	response, err := service.List(context.Background(), BusinessResourceListRequest{Type: "tool", Status: BusinessResourceUnavailable, Query: "search"})
	if err != nil {
		t.Fatal(err)
	}
	if response.Total != 1 || response.Items[0].ResourceRef != "tool://search@1" || response.TypeCounts["api"] != 1 || response.TypeCounts["tool"] != 1 {
		t.Fatalf("filtered response = %#v", response)
	}
}
