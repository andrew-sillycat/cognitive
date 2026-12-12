package changeflow

import "testing"

func TestStateMachineHappyPath(t *testing.T) {
	machine := NewStateMachine()
	steps := []struct {
		from  ChangeFlowStatus
		event ChangeFlowEvent
		to    ChangeFlowStatus
	}{
		{StatusDraftCreated, EventGeneratePlan, StatusPlanning},
		{StatusPlanning, EventPlanGenerated, StatusPlanReady},
		{StatusPlanReady, EventSubmitOntologyReview, StatusOntologyReviewPending},
		{StatusOntologyReviewPending, EventApproveOntologyChange, StatusOntologyReviewApproved},
		{StatusOntologyReviewApproved, EventApplyOntologyChange, StatusOntologyApplying},
		{StatusOntologyApplying, EventOntologyChangeApplied, StatusOntologyApplied},
		{StatusOntologyApplied, EventGenerateCollectionTasks, StatusCollectionPlanning},
		{StatusCollectionPlanning, EventCollectionTasksGenerated, StatusCollectionReady},
		{StatusCollectionReady, EventStartCollection, StatusCollectionRunning},
		{StatusCollectionRunning, EventCollectionSucceeded, StatusCollectionSucceeded},
		{StatusCollectionSucceeded, EventCreateDataReviewTasks, StatusDataReviewPending},
		{StatusDataReviewPending, EventApproveOrCorrectData, StatusDataVerified},
		{StatusDataVerified, EventCloseFlow, StatusClosed},
	}

	for _, step := range steps {
		got, err := machine.Next(step.from, step.event)
		if err != nil {
			t.Fatalf("Next(%s, %s): %v", step.from, step.event, err)
		}
		if got != step.to {
			t.Fatalf("Next(%s, %s) = %s, want %s", step.from, step.event, got, step.to)
		}
	}
}

func TestStateMachineFailureCompensationPath(t *testing.T) {
	machine := NewStateMachine()
	steps := []struct {
		from  ChangeFlowStatus
		event ChangeFlowEvent
		to    ChangeFlowStatus
	}{
		{StatusCollectionRunning, EventCollectionFailed, StatusCollectionFailed},
		{StatusCollectionFailed, EventRetryCollection, StatusCollectionReady},
		{StatusCollectionFailed, EventReviseCollectionPlan, StatusCollectionPlanning},
		{StatusCollectionFailed, EventMarkDataIncomplete, StatusOntologyAppliedDataIncomplete},
		{StatusOntologyAppliedDataIncomplete, EventRetryCollection, StatusCollectionReady},
		{StatusOntologyAppliedDataIncomplete, EventReviseCollectionPlan, StatusCollectionPlanning},
		{StatusOntologyAppliedDataIncomplete, EventCloseWithKnownGap, StatusClosed},
	}

	for _, step := range steps {
		got, err := machine.Next(step.from, step.event)
		if err != nil {
			t.Fatalf("Next(%s, %s): %v", step.from, step.event, err)
		}
		if got != step.to {
			t.Fatalf("Next(%s, %s) = %s, want %s", step.from, step.event, got, step.to)
		}
	}
}

func TestStateMachineRejectsInvalidTransitions(t *testing.T) {
	machine := NewStateMachine()
	if machine.CanTransition(StatusDraftCreated, EventApplyOntologyChange) {
		t.Fatal("draft must not apply ontology change directly")
	}
	if _, err := machine.Next(StatusDraftCreated, EventApplyOntologyChange); err == nil {
		t.Fatal("expected invalid transition error")
	}
	if machine.CanTransition(StatusClosed, EventRetryCollection) {
		t.Fatal("closed flow must not retry collection")
	}
}
