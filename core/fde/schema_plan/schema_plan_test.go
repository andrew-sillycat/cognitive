package schema_plan_test

import (
	"context"
	"dintal.io/harvest/fde/review/reviewtest"
	"testing"

	"dintal.io/harvest/fde/review"
	"dintal.io/harvest/fde/schema_plan"
	"github.com/andrew-sillycat/cognitive/core/ontology/runtime"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func testModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0",
		Domain:  "auto_retail",
		EntityTypes: map[string]schema.EntityTypeDef{
			"VehicleTrim": {
				Description:    "车型配置",
				IdentityFields: []string{"brand", "model_series"},
				Properties: map[string]schema.PropertyDef{
					"brand":        {Type: "string", Required: true},
					"model_series": {Type: "string", Required: true},
					"guide_price":  {Type: "float", Required: true},
				},
			},
		},
	}
}

type mockAccessor struct{ model *schema.OntologyModel }

func (m *mockAccessor) GetEntityType(name string) *schema.EntityTypeDef {
	et, ok := m.model.EntityTypes[name]
	if !ok {
		return nil
	}
	return &et
}

type mockConnector struct{}

func (m *mockConnector) Match(dataSource, _ string) (string, bool) {
	if dataSource == "汽车之家" {
		return "autohome-trim", true
	}
	return "", false
}

func TestPlanner_Plan(t *testing.T) {
	accessor := &mockAccessor{model: testModel()}
	planner := schema_plan.NewSchemaPlanner(accessor, &mockConnector{})

	plan, err := planner.Plan(&schema_plan.AddPropertyRequest{
		EntityType:   "VehicleTrim",
		PropertyName: "dealer_count",
		DataSource:   "汽车之家",
		Schedule:     "24小时一次",
	})
	if err != nil {
		t.Fatalf("plan: %v", err)
	}

	if len(plan.Steps) != 5 {
		t.Fatalf("expected 5 steps, got %d", len(plan.Steps))
	}
	if plan.Steps[0].Detail["type"] != "integer" {
		t.Fatalf("expected integer type inference, got %v", plan.Steps[0].Detail["type"])
	}
	if plan.Steps[1].Detail["action"] != "复用" {
		t.Fatalf("expected connector reuse, got %v", plan.Steps[1].Detail["action"])
	}
	if plan.Steps[3].Detail["cron"] != "0 3 * * *" {
		t.Fatalf("expected daily cron, got %v", plan.Steps[3].Detail["cron"])
	}
}

func TestPlanner_EntityNotFound(t *testing.T) {
	accessor := &mockAccessor{model: testModel()}
	planner := schema_plan.NewSchemaPlanner(accessor, nil)

	_, err := planner.Plan(&schema_plan.AddPropertyRequest{
		EntityType:   "NonExistent",
		PropertyName: "foo",
		DataSource:   "test",
		Schedule:     "每天",
	})
	if err == nil {
		t.Fatal("expected error for non-existent entity type")
	}
}

func TestPlanner_PropertyExists(t *testing.T) {
	accessor := &mockAccessor{model: testModel()}
	planner := schema_plan.NewSchemaPlanner(accessor, nil)

	_, err := planner.Plan(&schema_plan.AddPropertyRequest{
		EntityType:   "VehicleTrim",
		PropertyName: "brand",
		DataSource:   "test",
		Schedule:     "每天",
	})
	if err == nil {
		t.Fatal("expected error for existing property")
	}
}

func TestExecutor_Execute(t *testing.T) {
	model := testModel()
	kernel := runtime.NewKernel(model)
	executor := schema_plan.NewExecutor(kernel)

	plan := &schema_plan.SchemaPlan{
		ID:     "test-plan",
		Status: schema_plan.PlanApproved,
		Request: &schema_plan.AddPropertyRequest{
			EntityType:   "VehicleTrim",
			PropertyName: "dealer_count",
			DataSource:   "汽车之家",
			Schedule:     "每天",
		},
		Steps: []schema_plan.PlanStep{
			{Order: 1, Category: "ontology", Title: "本体变更", Detail: map[string]any{}},
			{Order: 2, Category: "connector", Title: "连接器", Detail: map[string]any{}},
			{Order: 3, Category: "routing", Title: "路由", Detail: map[string]any{"storage": "registry"}},
			{Order: 4, Category: "schedule", Title: "调度", Detail: map[string]any{"cron": "0 3 * * *"}},
		},
	}

	logs, err := executor.Execute(context.Background(), plan)
	if err == nil || len(logs) != 0 || plan.Status != schema_plan.PlanApproved {
		t.Fatal("unsupported steps must fail before mutation")
	}
	if _, ok := kernel.Current().Model.EntityTypes["VehicleTrim"].Properties["dealer_count"]; ok {
		t.Fatal("partial change")
	}
	plan.Steps = plan.Steps[:1]
	logs, err = executor.Execute(context.Background(), plan)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(logs))
	}
	if plan.Status != schema_plan.PlanDone {
		t.Fatalf("expected done, got %s", plan.Status)
	}

	// Verify ontology was updated
	snap := kernel.Current()
	et := snap.Model.EntityTypes["VehicleTrim"]
	if _, ok := et.Properties["dealer_count"]; !ok {
		t.Fatal("dealer_count not found in ontology after execution")
	}
}

func TestSubmitForReview(t *testing.T) {
	queue := review.NewQueue()
	identity := reviewtest.NewMockIdentityProvider()
	assigner := review.NewAssigner(identity, queue)

	plan := &schema_plan.SchemaPlan{ID: "plan-001", Status: schema_plan.PlanDraft}
	err := schema_plan.SubmitForReview(plan, queue, assigner)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if plan.Status != schema_plan.PlanPendingReview {
		t.Fatalf("expected pending_review, got %s", plan.Status)
	}

	task := queue.Get("review-plan-001")
	if task == nil {
		t.Fatal("review task not found in queue")
	}
	if task.SkillTag != "data-architect" {
		t.Fatalf("expected data-architect, got %s", task.SkillTag)
	}
}
