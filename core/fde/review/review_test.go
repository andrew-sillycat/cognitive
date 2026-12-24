package review_test

import (
	"context"
	"dintal.io/harvest/fde/review/reviewtest"
	"testing"

	"dintal.io/harvest/fde/review"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

type mockStore struct {
	entities map[string]*registry.Entity
}

func (m *mockStore) Get(_ context.Context, id string) (*registry.Entity, error) {
	return m.entities[id], nil
}
func (m *mockStore) Put(_ context.Context, e *registry.Entity) error {
	m.entities[e.ID] = e
	return nil
}
func (m *mockStore) FindByIdentity(_ context.Context, _ string, _ map[string]any) (*registry.Entity, error) {
	return nil, nil
}
func (m *mockStore) Query(_ context.Context, _ registry.EntityFilter) ([]*registry.Entity, error) {
	return nil, nil
}
func (m *mockStore) Delete(_ context.Context, _ string) error { return nil }

type mockTracker struct {
	mutations []*provenance.Mutation
}

func (m *mockTracker) Record(_ context.Context, _ *provenance.Provenance) error { return nil }
func (m *mockTracker) RecordMutation(_ context.Context, mut *provenance.Mutation) error {
	m.mutations = append(m.mutations, mut)
	return nil
}
func (m *mockTracker) GetByEntity(_ context.Context, _ string) ([]*provenance.Provenance, error) {
	return nil, nil
}
func (m *mockTracker) GetByProperty(_ context.Context, _, _ string) (*provenance.Provenance, error) {
	return nil, nil
}
func (m *mockTracker) ListMutations(_ context.Context, _ int64) ([]*provenance.Mutation, error) {
	return nil, nil
}

func TestTrigger_AutoVerify(t *testing.T) {
	rules := []*review.ReviewRule{
		{EntityType: "VehicleRecall", AutoVerify: []review.AutoVerifyCondition{{TrustLevel: "official", MinConfidence: 0.9}}, SkillTag: "recall-domain", SLAHours: 2, Priority: review.PriorityHigh},
	}
	queue := review.NewQueue()
	identity := reviewtest.NewMockIdentityProvider()
	assigner := review.NewAssigner(identity, queue)
	trigger := review.NewTrigger(rules, queue, assigner)

	if !trigger.ShouldAutoVerify("VehicleRecall", "official", 0.95) {
		t.Fatal("should auto verify: official + 0.95")
	}
	if trigger.ShouldAutoVerify("VehicleRecall", "official", 0.8) {
		t.Fatal("should NOT auto verify: official + 0.8")
	}
	if trigger.ShouldAutoVerify("VehicleRecall", "industry", 0.95) {
		t.Fatal("should NOT auto verify: industry trust")
	}
}

func TestTrigger_Submit(t *testing.T) {
	rules := []*review.ReviewRule{
		{EntityType: "VehicleRecall", AutoVerify: []review.AutoVerifyCondition{{TrustLevel: "official", MinConfidence: 0.9}}, SkillTag: "recall-domain", SLAHours: 2, Priority: review.PriorityHigh},
	}
	queue := review.NewQueue()
	identity := reviewtest.NewMockIdentityProvider()
	assigner := review.NewAssigner(identity, queue)
	trigger := review.NewTrigger(rules, queue, assigner)

	err := trigger.Submit("entity-001", "VehicleRecall", "task-001")
	if err != nil {
		t.Fatalf("submit: %v", err)
	}

	task := queue.Get("task-001")
	if task == nil {
		t.Fatal("task not found in queue")
	}
	if task.Status != review.StatusAssigned {
		t.Fatalf("expected assigned, got %s", task.Status)
	}
	if task.Assignee == "" {
		t.Fatal("assignee should not be empty")
	}
	if task.SkillTag != "recall-domain" {
		t.Fatalf("expected recall-domain, got %s", task.SkillTag)
	}
}

func TestVerdictProcessor_Approve(t *testing.T) {
	store := &mockStore{entities: map[string]*registry.Entity{
		"entity-001": {ID: "entity-001", EntityType: "VehicleRecall", LifecycleState: registry.LifecycleExperimental, Props: map[string]any{"brand": "比亚迪"}},
	}}
	tracker := &mockTracker{}
	queue := review.NewQueue()

	queue.Enqueue(&review.ReviewTask{ID: "task-001", EntityID: "entity-001", EntityType: "VehicleRecall", SkillTag: "recall-domain"})
	queue.Assign("task-001", "reviewer-001")

	vp := review.NewVerdictProcessor(store, tracker, queue)
	err := vp.Process(context.Background(), &review.Verdict{
		TaskID: "task-001",
		Action: review.ActionApprove,
		Actor:  "reviewer-001",
		Reason: "数据准确",
	})
	if err != nil {
		t.Fatalf("process: %v", err)
	}

	entity := store.entities["entity-001"]
	if entity.LifecycleState != registry.LifecycleActive {
		t.Fatalf("expected verified, got %s", entity.LifecycleState)
	}
	if len(tracker.mutations) != 1 {
		t.Fatalf("expected 1 mutation, got %d", len(tracker.mutations))
	}
	if tracker.mutations[0].Actor != "user:reviewer-001" {
		t.Fatalf("expected user:reviewer-001, got %s", tracker.mutations[0].Actor)
	}
}

func TestVerdictProcessor_Correct(t *testing.T) {
	store := &mockStore{entities: map[string]*registry.Entity{
		"entity-002": {ID: "entity-002", EntityType: "VehicleTrim", LifecycleState: registry.LifecycleExperimental, Props: map[string]any{"guide_price": 24.98}},
	}}
	tracker := &mockTracker{}
	queue := review.NewQueue()

	queue.Enqueue(&review.ReviewTask{ID: "task-002", EntityID: "entity-002", EntityType: "VehicleTrim", SkillTag: "price-domain"})
	queue.Assign("task-002", "reviewer-003")

	vp := review.NewVerdictProcessor(store, tracker, queue)
	err := vp.Process(context.Background(), &review.Verdict{
		TaskID:         "task-002",
		Action:         review.ActionCorrect,
		CorrectedProps: map[string]any{"guide_price": 25.98},
		Actor:          "reviewer-003",
		Reason:         "价格已更新",
	})
	if err != nil {
		t.Fatalf("process: %v", err)
	}

	entity := store.entities["entity-002"]
	if entity.LifecycleState != registry.LifecycleActive {
		t.Fatalf("expected verified, got %s", entity.LifecycleState)
	}
	if entity.Props["guide_price"] != 25.98 {
		t.Fatalf("expected 25.98, got %v", entity.Props["guide_price"])
	}
}

func TestAssigner_LoadBalance(t *testing.T) {
	queue := review.NewQueue()
	identity := reviewtest.NewMockIdentityProvider()
	assigner := review.NewAssigner(identity, queue)

	// 给 reviewer-001 先分配一个任务
	queue.Enqueue(&review.ReviewTask{ID: "existing-1", EntityID: "e1", EntityType: "VehicleRecall", SkillTag: "recall-domain"})
	queue.Assign("existing-1", "reviewer-001")

	// 新任务应该分配给 reviewer-002（负载更低）
	queue.Enqueue(&review.ReviewTask{ID: "new-1", EntityID: "e2", EntityType: "VehicleRecall", SkillTag: "recall-domain"})
	err := assigner.Assign("new-1")
	if err != nil {
		t.Fatalf("assign: %v", err)
	}

	task := queue.Get("new-1")
	if task.Assignee != "reviewer-002" {
		t.Fatalf("expected reviewer-002 (lower load), got %s", task.Assignee)
	}
}
