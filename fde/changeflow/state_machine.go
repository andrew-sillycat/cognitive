package changeflow

import "fmt"

type StateMachine struct {
	transitions map[ChangeFlowStatus]map[ChangeFlowEvent]ChangeFlowStatus
}

func NewStateMachine() *StateMachine {
	return &StateMachine{transitions: map[ChangeFlowStatus]map[ChangeFlowEvent]ChangeFlowStatus{
		StatusDraftCreated: {
			EventGeneratePlan: StatusPlanning,
		},
		StatusPlanning: {
			EventPlanGenerated: StatusPlanReady,
			EventPlanFailed:    StatusDraftCreated,
		},
		StatusPlanReady: {
			EventSubmitOntologyReview: StatusOntologyReviewPending,
		},
		StatusOntologyReviewPending: {
			EventRejectOntologyChange:  StatusOntologyReviewRejected,
			EventApproveOntologyChange: StatusOntologyReviewApproved,
		},
		StatusOntologyReviewRejected: {
			EventReviseDraft: StatusDraftCreated,
		},
		StatusOntologyReviewApproved: {
			EventApplyOntologyChange: StatusOntologyApplying,
		},
		StatusOntologyApplying: {
			EventOntologyChangeApplied: StatusOntologyApplied,
			EventApplyFailed:           StatusOntologyApplyFailed,
		},
		StatusOntologyApplyFailed: {
			EventRevisePlan: StatusPlanReady,
		},
		StatusOntologyApplied: {
			EventGenerateCollectionTasks: StatusCollectionPlanning,
		},
		StatusCollectionPlanning: {
			EventCollectionTasksGenerated: StatusCollectionReady,
		},
		StatusCollectionReady: {
			EventStartCollection: StatusCollectionRunning,
		},
		StatusCollectionRunning: {
			EventCollectionSucceeded: StatusCollectionSucceeded,
			EventCollectionFailed:    StatusCollectionFailed,
		},
		StatusCollectionFailed: {
			EventRetryCollection:      StatusCollectionReady,
			EventReviseCollectionPlan: StatusCollectionPlanning,
			EventMarkDataIncomplete:   StatusOntologyAppliedDataIncomplete,
		},
		StatusOntologyAppliedDataIncomplete: {
			EventRetryCollection:      StatusCollectionReady,
			EventReviseCollectionPlan: StatusCollectionPlanning,
			EventCloseWithKnownGap:    StatusClosed,
		},
		StatusCollectionSucceeded: {
			EventCreateDataReviewTasks: StatusDataReviewPending,
			EventAutoVerifyData:        StatusDataVerified,
		},
		StatusDataReviewPending: {
			EventApproveOrCorrectData: StatusDataVerified,
			EventRejectData:           StatusDataRejected,
		},
		StatusDataRejected: {
			EventReviseAndRetryCollection: StatusCollectionReady,
		},
		StatusDataVerified: {
			EventCloseFlow: StatusClosed,
		},
	}}
}

func (m *StateMachine) Next(from ChangeFlowStatus, event ChangeFlowEvent) (ChangeFlowStatus, error) {
	if next, ok := m.transitions[from][event]; ok {
		return next, nil
	}
	return "", fmt.Errorf("invalid changeflow transition: %s + %s", from, event)
}

func (m *StateMachine) CanTransition(from ChangeFlowStatus, event ChangeFlowEvent) bool {
	_, ok := m.transitions[from][event]
	return ok
}
