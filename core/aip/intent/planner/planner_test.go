package planner_test

import (
	"context"
	"testing"

	"dintal.io/harvest/aip/intent"
	"dintal.io/harvest/aip/intent/planner"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// mockOntology 模拟本体访问
type mockOntology struct{}

func (m *mockOntology) GetEntityType(name string) *schema.EntityTypeDef {
	if name == "VehicleTrim" {
		return &schema.EntityTypeDef{Description: "车型配置"}
	}
	return nil
}

func (m *mockOntology) GetProperty(entityType, propName string) *schema.PropertyDef {
	switch propName {
	case "guide_price":
		return &schema.PropertyDef{Supply: schema.SupplyDef{Kind: schema.SupplyStateful}, Shape: "point"}
	case "wheelbase":
		return &schema.PropertyDef{Supply: schema.SupplyDef{Kind: schema.SupplyDeclared}, Shape: "point"}
	case "user_reviews":
		return &schema.PropertyDef{Supply: schema.SupplyDef{Kind: schema.SupplySourced}, Shape: "point"}
	case "brand_ref":
		return &schema.PropertyDef{Supply: schema.SupplyDef{Kind: schema.SupplyRelational}}
	}
	return &schema.PropertyDef{}
}

func (m *mockOntology) GetRelation(relType string) *schema.RelationDef {
	if relType == "competes_with" {
		return &schema.RelationDef{Type: "competes_with", SourceEntity: "VehicleTrim", TargetEntity: "VehicleTrim"}
	}
	if relType == "belongs_to" {
		return &schema.RelationDef{Type: "belongs_to", SourceEntity: "VehicleTrim", TargetEntity: "Brand"}
	}
	return nil
}

func newPlanner() *planner.Planner {
	return planner.NewPlanner(&mockOntology{})
}

func TestPlan_Lookup_SingleStorage(t *testing.T) {
	p := newPlanner()
	plan := p.Plan(&intent.Intent{
		Entities:   []intent.EntityRef{{Type: "VehicleTrim", ID: "byd-han"}},
		Operation:  "lookup",
		Properties: []string{"guide_price"},
	})
	if len(plan.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(plan.Steps))
	}
	if plan.Steps[0].Storage != "registry" {
		t.Fatalf("expected registry, got %s", plan.Steps[0].Storage)
	}
	if plan.Steps[0].CacheTTL != 300 {
		t.Fatalf("expected 300 cache TTL for stateful, got %d", plan.Steps[0].CacheTTL)
	}
}

func TestPlan_Lookup_RelationalProperty(t *testing.T) {
	p := newPlanner()
	plan := p.Plan(&intent.Intent{
		Entities:   []intent.EntityRef{{Type: "VehicleTrim", ID: "byd-han"}},
		Operation:  "lookup",
		Properties: []string{"brand_ref"},
	})
	if len(plan.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(plan.Steps))
	}
	if plan.Steps[0].Storage != "graphstore" {
		t.Fatalf("relational property should route to graphstore, got %s", plan.Steps[0].Storage)
	}
}

func TestPlan_Traverse(t *testing.T) {
	p := newPlanner()
	plan := p.Plan(&intent.Intent{
		Entities:  []intent.EntityRef{{Type: "VehicleTrim", ID: "byd-han"}},
		Operation: "traverse",
		Relation:  "competes_with",
	})
	if len(plan.Steps) != 2 {
		t.Fatalf("expected 2 steps (traverse + hydrate), got %d", len(plan.Steps))
	}
	if plan.Steps[0].Storage != "graphstore" {
		t.Fatalf("step 1 should be graphstore, got %s", plan.Steps[0].Storage)
	}
	if plan.Steps[1].Operation != "hydrate" {
		t.Fatalf("step 2 should be hydrate, got %s", plan.Steps[1].Operation)
	}
	if len(plan.Steps[1].DependsOn) == 0 || plan.Steps[1].DependsOn[0] != plan.Steps[0].ID {
		t.Fatal("hydrate should depend on traverse")
	}
}

func TestPlan_Compare(t *testing.T) {
	p := newPlanner()
	plan := p.Plan(&intent.Intent{
		Entities: []intent.EntityRef{
			{Type: "VehicleTrim", ID: "byd-han"},
			{Type: "VehicleTrim", ID: "tesla-m3"},
		},
		Operation:  "compare",
		Properties: []string{"guide_price", "wheelbase"},
	})
	// 2 get steps + 1 compare step
	if len(plan.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(plan.Steps))
	}
	last := plan.Steps[2]
	if last.Storage != "rule_engine" || last.Operation != "compare" {
		t.Fatalf("last step should be rule_engine compare, got %s/%s", last.Storage, last.Operation)
	}
	if len(last.DependsOn) != 2 {
		t.Fatalf("compare should depend on 2 get steps, got %d", len(last.DependsOn))
	}
}

func TestPlan_Search(t *testing.T) {
	p := newPlanner()
	plan := p.Plan(&intent.Intent{
		Entities:        []intent.EntityRef{{Type: "VehicleTrim"}},
		Operation:       "search",
		UnresolvedSpans: []string{"广东补贴申请流程"},
	})
	if len(plan.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(plan.Steps))
	}
	if plan.Steps[0].Storage != "ragflow" {
		t.Fatalf("search should route to ragflow, got %s", plan.Steps[0].Storage)
	}
	if plan.Steps[0].TopK != 5 {
		t.Fatalf("expected top_k=5, got %d", plan.Steps[0].TopK)
	}
}

func TestPlan_Trace(t *testing.T) {
	p := newPlanner()
	plan := p.Plan(&intent.Intent{
		Entities:   []intent.EntityRef{{Type: "VehicleTrim", ID: "byd-han"}},
		Operation:  "trace",
		Properties: []string{"guide_price"},
	})
	if len(plan.Steps) != 2 {
		t.Fatalf("expected 2 steps (provenance + obs), got %d", len(plan.Steps))
	}
	if plan.Steps[0].Operation != "get_provenance" {
		t.Fatalf("step 1 should be get_provenance, got %s", plan.Steps[0].Operation)
	}
	if plan.Steps[1].Storage != "obs" {
		t.Fatalf("step 2 should be obs, got %s", plan.Steps[1].Storage)
	}
}

func TestPlan_Batches_Parallel(t *testing.T) {
	p := newPlanner()
	plan := p.Plan(&intent.Intent{
		Entities: []intent.EntityRef{
			{Type: "VehicleTrim", ID: "a"},
			{Type: "VehicleTrim", ID: "b"},
		},
		Operation:  "compare",
		Properties: []string{"guide_price"},
	})
	batches := plan.Batches()
	if len(batches) != 2 {
		t.Fatalf("expected 2 batches (parallel gets + compare), got %d", len(batches))
	}
	if len(batches[0]) != 2 {
		t.Fatalf("first batch should have 2 parallel steps, got %d", len(batches[0]))
	}
	if len(batches[1]) != 1 {
		t.Fatalf("second batch should have 1 step (compare), got %d", len(batches[1]))
	}
}

// mockAdapter 模拟存储适配器
type mockAdapter struct {
	result *planner.StepResult
}

func (m *mockAdapter) Execute(ctx context.Context, step planner.QueryStep) (*planner.StepResult, error) {
	return m.result, nil
}

func TestExecutor_MergeResults(t *testing.T) {
	reg := planner.NewStorageRegistry()
	reg.Register("registry", &mockAdapter{result: &planner.StepResult{
		Properties: map[string]any{"guide_price": 25.98},
	}})
	reg.Register("graphstore", &mockAdapter{result: &planner.StepResult{
		Entities: []planner.RelatedEntity{{ID: "tesla-m3", EntityType: "VehicleTrim", Name: "Model 3"}},
	}})

	exec := planner.NewExecutor(reg)
	plan := &planner.ExecutionPlan{Steps: []planner.QueryStep{
		{ID: "s1", Storage: "registry", Operation: "get"},
		{ID: "s2", Storage: "graphstore", Operation: "traverse"},
	}}

	result, err := exec.Execute(context.Background(), plan)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if result.Properties["guide_price"] != 25.98 {
		t.Fatal("expected guide_price in merged result")
	}
	if len(result.Related) != 1 {
		t.Fatal("expected 1 related entity")
	}
}
