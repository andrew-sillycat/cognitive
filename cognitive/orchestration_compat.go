package cognitive

import (
	"context"
	"dintal.io/harvest/aip/action"
	"dintal.io/harvest/foundry/snapshot"
)

// The orchestration control service now lives in AIP action. The adapter
// below keeps the legacy Cognitive proposal store contract source-compatible.
type OrchestrationService struct {
	*action.OrchestrationService
	drafts OrchestrationDraftStore
}
type OrchestrationRunStore = action.OrchestrationRunStore
type MemOrchestrationRunStore = action.MemOrchestrationRunStore
type OrchestrationListItem = action.OrchestrationListItem
type OrchestrationListResponse = action.OrchestrationListResponse
type OrchestrationStatsResponse = action.OrchestrationStatsResponse
type OrchestrationBlockView = action.OrchestrationBlockView
type OrchestrationDetailResponse = action.OrchestrationDetailResponse
type RunStepState = action.RunStepState

type orchestrationProposalAdapter struct{ store CognitionProposalStore }

func (a orchestrationProposalAdapter) Create(ctx context.Context, target string, p *action.Proposal) (string, error) {
	if a.store == nil {
		return "", nil
	}
	return a.store.Create(ctx, target, &CognitionProposal{Key: p.Key, Label: p.Label, Type: p.Type, Description: p.Description})
}

func NewOrchestrationService(snap snapshot.Provider, engine *action.OrchestrationEngine, drafts action.OrchestrationDraftStore, runs action.OrchestrationRunStore, proposals CognitionProposalStore) *OrchestrationService {
	var adapted action.ProposalStore
	if proposals != nil {
		adapted = orchestrationProposalAdapter{store: proposals}
	}
	return &OrchestrationService{
		OrchestrationService: action.NewOrchestrationService(snap, engine, drafts, runs, adapted),
		drafts:               drafts,
	}
}

// 编排运行时的实现位于 aip/action；这些别名只为旧服务和旧调用方保留编译兼容。
type BlockInput = action.BlockInput
type BlockOutput = action.BlockOutput
type BlockExecutor = action.BlockExecutor
type OrchestrationEngine = action.OrchestrationEngine
type StepResult = action.StepResult
type RunResult = action.RunResult

type OrchestrationChatClient = action.OrchestrationChatClient
type DeterministicExecutor = action.DeterministicExecutor
type ValidateExecutor = action.ValidateExecutor
type LLMExecutor = action.LLMExecutor

func NewOrchestrationEngine(snap snapshot.Provider, executors map[string]action.BlockExecutor) *action.OrchestrationEngine {
	return action.NewOrchestrationEngine(snap, executors)
}
func NewDeterministicExecutor() *action.DeterministicExecutor {
	return action.NewDeterministicExecutor()
}
func NewValidateExecutor() *action.ValidateExecutor { return action.NewValidateExecutor() }
func NewLLMExecutor(chat action.OrchestrationChatClient, snap snapshot.Provider) *action.LLMExecutor {
	return action.NewLLMExecutor(chat, snap)
}
func ParseCSVColumns(content string) ([]string, []string, error) {
	return action.ParseCSVColumns(content)
}

type OrchestrationDraft = action.OrchestrationDraft
type OrchestrationDraftStore = action.OrchestrationDraftStore
type MemOrchestrationDraftStore = action.MemOrchestrationDraftStore

const (
	OrchestrationDraftStatusDraft     = action.OrchestrationDraftStatusDraft
	OrchestrationDraftStatusPublished = action.OrchestrationDraftStatusPublished
)

func NewMemOrchestrationDraftStore() *action.MemOrchestrationDraftStore {
	return action.NewMemOrchestrationDraftStore()
}

func NewMemOrchestrationRunStore() *action.MemOrchestrationRunStore {
	return action.NewMemOrchestrationRunStore()
}
