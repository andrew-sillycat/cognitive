package engine

import (
	"context"
	"testing"

	"dintal.io/harvest/aip/kmclient/kmtest"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func testModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0",
		Domain:  "automotive",
		EntityTypes: map[string]schema.EntityTypeDef{
			"VehicleRecall": {
				Description:    "汽车召回",
				IdentityFields: []string{"brand", "model", "recall_date"},
				Properties: map[string]schema.PropertyDef{
					"brand":       {Type: "string", Required: true, Description: "品牌"},
					"model":       {Type: "string", Required: true, Description: "车型"},
					"recall_date": {Type: "date", Required: true, Description: "召回日期"},
				},
			},
		},
	}
}

type memStore struct {
	entities []*registry.Entity
}

func (m *memStore) Put(_ context.Context, e *registry.Entity) error {
	m.entities = append(m.entities, e)
	return nil
}

func (m *memStore) Query(_ context.Context, f registry.EntityFilter) ([]*registry.Entity, error) {
	var out []*registry.Entity
	for _, e := range m.entities {
		if f.EntityType != "" && e.EntityType != f.EntityType {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

func TestQueryEvolveCompare(t *testing.T) {
	store := &memStore{}
	store.entities = append(store.entities, &registry.Entity{
		ID: "rc-001", EntityType: "VehicleRecall",
		Props:          map[string]any{"brand": "宝马", "model": "X3", "recall_date": "2025-01-15"},
		LifecycleState: registry.LifecycleActive,
	})

	eng := New(Config{
		Model:   testModel(),
		Store:   store,
		KM:      kmtest.NewMockClient(),
		RagKBID: "test-kb",
	})

	ctx := context.Background()

	// T1: 查询 — 本体没有 affected_count
	t1 := eng.Query(ctx, "宝马有哪些召回？")
	if t1 == nil {
		t.Fatal("T1 query returned nil")
	}
	if t1.ID != "qt-001" {
		t.Errorf("expected qt-001, got %s", t1.ID)
	}

	// T2: 演化 — 增加 affected_count 属性
	err := eng.Evolve(ctx, EvolveRequest{
		EntityType: "VehicleRecall",
		Field:      "affected_count",
		FieldType:  "integer",
		FieldDesc:  "影响数量",
		Reason:     "用户查询需要影响数量信息",
		Actor:      "agent:导师",
	})
	if err != nil {
		t.Fatalf("evolve failed: %v", err)
	}

	// 验证本体已变更
	snap := eng.Kernel().Current()
	et := snap.Model.EntityTypes["VehicleRecall"]
	if _, ok := et.Properties["affected_count"]; !ok {
		t.Fatal("affected_count not added to ontology")
	}

	// 补充数据
	store.entities[0].Props["affected_count"] = 31524

	// T3: 再次查询 — 应命中新属性
	t3 := eng.Query(ctx, "宝马有哪些召回？")
	if t3 == nil {
		t.Fatal("T3 query returned nil")
	}

	// 对比
	diff := eng.Compare(t1.ID, t3.ID)
	if diff == nil {
		t.Fatal("compare returned nil")
	}
	if len(diff.OntologyDiff) == 0 {
		t.Error("expected ontology diff between T1 and T3")
	}

	// 验证溯源记录
	changes := eng.OntologyTracer().List()
	if len(changes) != 1 {
		t.Errorf("expected 1 ontology change, got %d", len(changes))
	}
	if changes[0].Field != "affected_count" {
		t.Errorf("expected field affected_count, got %s", changes[0].Field)
	}

	traces := eng.QueryTracer().List()
	if len(traces) != 2 {
		t.Errorf("expected 2 query traces, got %d", len(traces))
	}
}
