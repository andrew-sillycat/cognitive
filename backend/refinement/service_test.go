package refinement

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestStageConstants(t *testing.T) {
	if StageDraft != "draft" {
		t.Fatalf("StageDraft = %s", StageDraft)
	}
	if StageOntologyApplied != "ontology_applied" {
		t.Fatalf("StageOntologyApplied = %s", StageOntologyApplied)
	}
	if StageClosed != "closed" {
		t.Fatalf("StageClosed = %s", StageClosed)
	}
	if DataIncomplete != "incomplete" {
		t.Fatalf("DataIncomplete = %s", DataIncomplete)
	}
}

func TestMemoryStoreRoundTrip(t *testing.T) {
	store := NewMemoryStore()
	flow := Flow{ID: "flow-001", Stage: StageDraft}
	if err := store.Save(flow); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := store.Get("flow-001")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != flow.ID || got.Stage != StageDraft {
		t.Fatalf("got %#v", got)
	}
	got.Stage = StageClosed
	again, err := store.Get("flow-001")
	if err != nil {
		t.Fatalf("get again: %v", err)
	}
	if again.Stage != StageDraft {
		t.Fatalf("store leaked mutable flow: %s", again.Stage)
	}
}

func TestServiceHappyPath(t *testing.T) {
	svc := NewService(NewMemoryStore(), fixedNow)
	flow, err := svc.CreateDraft(CreateDraftRequest{
		Actor:       "mentor-001",
		EntityType:  "VehicleRecall",
		Field:       "affected_count",
		FieldType:   "int",
		Description: "召回影响数量",
		Reason:      "历史问题频繁询问召回数量",
		Source:      DraftSource{Type: "question", ID: "qt-001", Title: "宝马X3召回数量是多少？"},
	})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	flow, err = svc.GeneratePlan(flow.ID, "system")
	if err != nil {
		t.Fatalf("generate plan: %v", err)
	}
	flow, err = svc.SubmitOntologyReview(flow.ID, "mentor-001")
	if err != nil {
		t.Fatalf("submit review: %v", err)
	}
	flow, err = svc.RecordOntologyVerdict(flow.ID, "data-architect-001", "DataArchitect", ReviewApproved, "合理")
	if err != nil {
		t.Fatalf("ontology verdict: %v", err)
	}
	flow, err = svc.ApplyApprovedChange(flow.ID, "system")
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	flow, err = svc.GenerateCollectionTasks(flow.ID, "system")
	if err != nil {
		t.Fatalf("collection tasks: %v", err)
	}
	flow, err = svc.RecordCollectionResult(flow.ID, flow.CollectionTasks[0].ID, "collector", true, "")
	if err != nil {
		t.Fatalf("collection result: %v", err)
	}
	flow, err = svc.CreateDataReviewTasks(flow.ID, "system", []string{"rc-001", "rc-002"})
	if err != nil {
		t.Fatalf("data reviews: %v", err)
	}
	flow, err = svc.RecordDataVerdict(flow.ID, "reviewer-001", "Reviewer", ReviewApproved, "一致")
	if err != nil {
		t.Fatalf("data verdict: %v", err)
	}
	flow, err = svc.Close(flow.ID, "system", "闭环完成")
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	if flow.Stage != StageClosed {
		t.Fatalf("stage = %s", flow.Stage)
	}
	if flow.DataResolution != DataVerified {
		t.Fatalf("data resolution = %s", flow.DataResolution)
	}
	if flow.AppliedChangeID == "" {
		t.Fatal("expected applied change id")
	}
	if len(flow.Transitions) == 0 {
		t.Fatal("expected transitions")
	}
	if len(flow.CollectionTasks) != 1 || len(flow.DataReviews) != 2 {
		t.Fatalf("tasks=%d reviews=%d", len(flow.CollectionTasks), len(flow.DataReviews))
	}
	for _, review := range flow.DataReviews {
		if review.CollectionTaskID != flow.CollectionTasks[0].ID {
			t.Fatalf("review collection link = %s", review.CollectionTaskID)
		}
		if review.AppliedChangeID != flow.AppliedChangeID {
			t.Fatalf("review change link = %s", review.AppliedChangeID)
		}
	}
}

func TestServiceRejectsApplyBeforeOntologyApproval(t *testing.T) {
	svc := NewService(NewMemoryStore(), fixedNow)
	flow, err := svc.CreateDraft(CreateDraftRequest{Actor: "mentor-001", EntityType: "VehicleRecall", Field: "affected_count", FieldType: "int"})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	flow, err = svc.GeneratePlan(flow.ID, "system")
	if err != nil {
		t.Fatalf("generate plan: %v", err)
	}
	if _, err := svc.ApplyApprovedChange(flow.ID, "system"); err == nil {
		t.Fatal("expected apply before ontology approval to fail")
	}
}

func TestServiceRejectsReviewerOntologyVerdict(t *testing.T) {
	svc := NewService(NewMemoryStore(), fixedNow)
	flow := mustDraftPlanAndSubmit(t, svc)
	if _, err := svc.RecordOntologyVerdict(flow.ID, "reviewer-001", "Reviewer", ReviewApproved, "越权"); err == nil {
		t.Fatal("expected reviewer ontology verdict to fail")
	}
}

func TestCollectionFailureDoesNotRollbackOntology(t *testing.T) {
	svc := NewService(NewMemoryStore(), fixedNow)
	flow := mustAppliedWithCollectionTask(t, svc)
	flow, err := svc.RecordCollectionResult(flow.ID, flow.CollectionTasks[0].ID, "collector", false, "source changed")
	if err != nil {
		t.Fatalf("collection failed: %v", err)
	}
	if flow.Stage != StageBlocked {
		t.Fatalf("stage = %s", flow.Stage)
	}
	if flow.AppliedChangeID == "" {
		t.Fatal("applied change id was rolled back")
	}
	if flow.DataResolution != DataIncomplete {
		t.Fatalf("data resolution = %s", flow.DataResolution)
	}
}

func TestKnownGapCanCloseFlow(t *testing.T) {
	svc := NewService(NewMemoryStore(), fixedNow)
	flow := mustAppliedWithCollectionTask(t, svc)
	flow, err := svc.RecordCollectionResult(flow.ID, flow.CollectionTasks[0].ID, "collector", false, "source changed")
	if err != nil {
		t.Fatalf("collection failed: %v", err)
	}
	flow, err = svc.MarkKnownGap(flow.ID, "operator", "长期无法补齐")
	if err != nil {
		t.Fatalf("mark known gap: %v", err)
	}
	flow, err = svc.Close(flow.ID, "operator", "带已知缺口关闭")
	if err != nil {
		t.Fatalf("close: %v", err)
	}
	if flow.Stage != StageClosed {
		t.Fatalf("stage = %s", flow.Stage)
	}
}

func TestMockDispatcherMarksCollectionSucceeded(t *testing.T) {
	svc := NewService(NewMemoryStore(), fixedNow)
	svc.SetCollectionDispatcher(mockCollectionDispatcher{})
	flow := mustAppliedWithCollectionTask(t, svc)
	flow, err := svc.DispatchCollectionTask(context.Background(), flow.ID, flow.CollectionTasks[0].ID, "scheduler")
	if err != nil {
		t.Fatalf("dispatch collection: %v", err)
	}
	if flow.CollectionTasks[0].Status != CollectionSucceeded {
		t.Fatalf("collection status = %s", flow.CollectionTasks[0].Status)
	}
	if flow.DataResolution != DataPending {
		t.Fatalf("data resolution = %s", flow.DataResolution)
	}
	if len(flow.Transitions) == 0 || flow.Transitions[len(flow.Transitions)-1].Action != "record_collection_result" {
		t.Fatalf("expected result transition, got %#v", flow.Transitions)
	}
}

func TestMockDispatcherFailureBlocksWithoutRollback(t *testing.T) {
	svc := NewService(NewMemoryStore(), fixedNow)
	svc.SetCollectionDispatcher(mockCollectionDispatcher{err: fmt.Errorf("source timeout")})
	flow := mustAppliedWithCollectionTask(t, svc)
	flow, err := svc.DispatchCollectionTask(context.Background(), flow.ID, flow.CollectionTasks[0].ID, "scheduler")
	if err != nil {
		t.Fatalf("dispatch collection failure: %v", err)
	}
	if flow.Stage != StageBlocked {
		t.Fatalf("stage = %s", flow.Stage)
	}
	if flow.CollectionTasks[0].Status != CollectionFailed {
		t.Fatalf("collection status = %s", flow.CollectionTasks[0].Status)
	}
	if flow.AppliedChangeID == "" {
		t.Fatal("applied change id was rolled back")
	}
	if flow.CollectionTasks[0].LastError != "source timeout" {
		t.Fatalf("last error = %s", flow.CollectionTasks[0].LastError)
	}
}

func TestDispatchCollectionTaskRequiresDispatcher(t *testing.T) {
	svc := NewService(NewMemoryStore(), fixedNow)
	flow := mustAppliedWithCollectionTask(t, svc)
	if _, err := svc.DispatchCollectionTask(context.Background(), flow.ID, flow.CollectionTasks[0].ID, "scheduler"); err == nil {
		t.Fatal("expected missing dispatcher to fail")
	}
}

func fixedNow() time.Time {
	return time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)
}

type mockCollectionDispatcher struct {
	err error
}

func (d mockCollectionDispatcher) DispatchCollection(_ context.Context, _ CollectionTask) error {
	return d.err
}

func mustDraftPlanAndSubmit(t *testing.T, svc *Service) Flow {
	t.Helper()
	flow, err := svc.CreateDraft(CreateDraftRequest{Actor: "mentor-001", EntityType: "VehicleRecall", Field: "affected_count", FieldType: "int"})
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	flow, err = svc.GeneratePlan(flow.ID, "system")
	if err != nil {
		t.Fatalf("generate plan: %v", err)
	}
	flow, err = svc.SubmitOntologyReview(flow.ID, "mentor-001")
	if err != nil {
		t.Fatalf("submit review: %v", err)
	}
	return flow
}

func mustAppliedWithCollectionTask(t *testing.T, svc *Service) Flow {
	t.Helper()
	flow := mustDraftPlanAndSubmit(t, svc)
	flow, err := svc.RecordOntologyVerdict(flow.ID, "data-architect-001", "DataArchitect", ReviewApproved, "合理")
	if err != nil {
		t.Fatalf("ontology verdict: %v", err)
	}
	flow, err = svc.ApplyApprovedChange(flow.ID, "system")
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	flow, err = svc.GenerateCollectionTasks(flow.ID, "system")
	if err != nil {
		t.Fatalf("collection tasks: %v", err)
	}
	return flow
}
