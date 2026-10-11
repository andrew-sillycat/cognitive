package cognitive

import (
	"context"
	"net/http"

	aipruntime "dintal.io/harvest/aip/runtime"
)

// Runtime execution belongs to AIP or an external Harness. These aliases and
// the thin wrapper preserve the old cognitive API for embedders while keeping
// the implementation out of the CognitiveFactory design-time package.
type FactoryRuntimeRunRequest = aipruntime.FactoryRuntimeRunRequest
type FactoryRuntimeEvidence = aipruntime.FactoryRuntimeEvidence
type FactoryRuntimeActionProposal = aipruntime.FactoryRuntimeActionProposal
type FactoryRuntimeActionDecisionRequest = aipruntime.FactoryRuntimeActionDecisionRequest
type FactoryRuntimeActionReceipt = aipruntime.FactoryRuntimeActionReceipt
type FactoryRuntimeExecutionReceipt = aipruntime.FactoryRuntimeExecutionReceipt
type FactoryResourceBindingExecutor = aipruntime.FactoryResourceBindingExecutor
type FactoryRuntimeActionAuthorizer = aipruntime.FactoryRuntimeActionAuthorizer
type FactoryRuntimeActionAuthorizerFunc = aipruntime.FactoryRuntimeActionAuthorizerFunc
type FactoryRuntimeRunEvent = aipruntime.FactoryRuntimeRunEvent
type FactoryRuntimeRunRecord = aipruntime.FactoryRuntimeRunRecord
type FactoryShadowRunRequest = aipruntime.FactoryShadowRunRequest
type FactoryShadowRunBatchRequest = aipruntime.FactoryShadowRunBatchRequest
type FactoryShadowSample = aipruntime.FactoryShadowSample
type FactoryShadowBatchRecord = aipruntime.FactoryShadowBatchRecord
type FactoryShadowBatchAssessmentRequest = aipruntime.FactoryShadowBatchAssessmentRequest
type FactoryShadowBatchAssessment = aipruntime.FactoryShadowBatchAssessment
type FactoryShadowDifference = aipruntime.FactoryShadowDifference
type FactoryShadowRunRecord = aipruntime.FactoryShadowRunRecord
type FactoryHTTPActionBinding = aipruntime.FactoryHTTPActionBinding
type FactoryHTTPResourceBindingExecutor = aipruntime.FactoryHTTPResourceBindingExecutor
type FactoryResourceBindingRetryPolicy = aipruntime.FactoryResourceBindingRetryPolicy

// The wrapper keeps workspace visible to old package-local integrations. New
// callers should use aip/runtime directly or connect an external Harness.
type FactoryRuntimeRunService struct {
	workspace *WorkspaceService
	inner     *aipruntime.FactoryRuntimeRunService
}

func NewFactoryRuntimeRunService(workspace *WorkspaceService) *FactoryRuntimeRunService {
	return &FactoryRuntimeRunService{workspace: workspace, inner: aipruntime.NewFactoryRuntimeRunService(workspace)}
}

func (s *FactoryRuntimeRunService) WithResourceBindingExecutor(executor FactoryResourceBindingExecutor) *FactoryRuntimeRunService {
	if s != nil && s.inner != nil {
		s.inner.WithResourceBindingExecutor(executor)
	}
	return s
}

func (s *FactoryRuntimeRunService) WithActionAuthorizer(authorizer FactoryRuntimeActionAuthorizer) *FactoryRuntimeRunService {
	if s != nil && s.inner != nil {
		s.inner.WithActionAuthorizer(authorizer)
	}
	return s
}

func (s *FactoryRuntimeRunService) WithFeedbackService(feedback *FactoryFeedbackService) *FactoryRuntimeRunService {
	if s != nil && s.inner != nil {
		s.inner.WithFeedbackService(feedback)
	}
	return s
}

func (s *FactoryRuntimeRunService) WithLogicGuard(guard *LogicGuard) *FactoryRuntimeRunService {
	if s != nil && s.inner != nil {
		s.inner.WithLogicGuard(guard)
	}
	return s
}

func (s *FactoryRuntimeRunService) Run(ctx context.Context, workspaceID string, req FactoryRuntimeRunRequest) (*FactoryRuntimeRunRecord, error) {
	return s.inner.Run(ctx, workspaceID, req)
}

func (s *FactoryRuntimeRunService) Get(ctx context.Context, workspaceID, runID string) (*FactoryRuntimeRunRecord, error) {
	return s.inner.Get(ctx, workspaceID, runID)
}

func (s *FactoryRuntimeRunService) List(ctx context.Context, workspaceID string) ([]FactoryRuntimeRunRecord, error) {
	return s.inner.List(ctx, workspaceID)
}

func (s *FactoryRuntimeRunService) DecideAction(ctx context.Context, workspaceID, runID, actionID string, req FactoryRuntimeActionDecisionRequest) (*FactoryRuntimeRunRecord, error) {
	return s.inner.DecideAction(ctx, workspaceID, runID, actionID, req)
}

func (s *FactoryRuntimeRunService) ExecuteApprovedAction(ctx context.Context, workspaceID, runID, actionID string) (*FactoryRuntimeRunRecord, error) {
	return s.inner.ExecuteApprovedAction(ctx, workspaceID, runID, actionID)
}

func (s *FactoryRuntimeRunService) FactoryRuntimeReportHTML(ctx context.Context, workspaceID, runID string) (string, error) {
	return s.inner.FactoryRuntimeReportHTML(ctx, workspaceID, runID)
}

func (s *FactoryRuntimeRunService) RunShadow(ctx context.Context, workspaceID string, req FactoryShadowRunRequest) (*FactoryShadowRunRecord, error) {
	return s.inner.RunShadow(ctx, workspaceID, req)
}

func (s *FactoryRuntimeRunService) GetShadowRun(ctx context.Context, workspaceID, shadowID string) (*FactoryShadowRunRecord, error) {
	return s.inner.GetShadowRun(ctx, workspaceID, shadowID)
}

func (s *FactoryRuntimeRunService) ListShadowRuns(ctx context.Context, workspaceID string) ([]FactoryShadowRunRecord, error) {
	return s.inner.ListShadowRuns(ctx, workspaceID)
}

func (s *FactoryRuntimeRunService) RunShadowBatch(ctx context.Context, workspaceID string, req FactoryShadowRunBatchRequest) (*FactoryShadowBatchRecord, error) {
	return s.inner.RunShadowBatch(ctx, workspaceID, req)
}

func (s *FactoryRuntimeRunService) ListShadowBatches(ctx context.Context, workspaceID string) ([]FactoryShadowBatchRecord, error) {
	return s.inner.ListShadowBatches(ctx, workspaceID)
}

func (s *FactoryRuntimeRunService) AssessShadowBatch(ctx context.Context, workspaceID, batchID string, req FactoryShadowBatchAssessmentRequest) (*FactoryShadowBatchAssessment, error) {
	return s.inner.AssessShadowBatch(ctx, workspaceID, batchID, req)
}

func NewFactoryHTTPResourceBindingExecutor(client *http.Client, bindings map[string]FactoryHTTPActionBinding) *FactoryHTTPResourceBindingExecutor {
	return aipruntime.NewFactoryHTTPResourceBindingExecutor(client, bindings)
}

func NewRetryingFactoryResourceBindingExecutor(inner FactoryResourceBindingExecutor, policy FactoryResourceBindingRetryPolicy) FactoryResourceBindingExecutor {
	return aipruntime.NewRetryingFactoryResourceBindingExecutor(inner, policy)
}
