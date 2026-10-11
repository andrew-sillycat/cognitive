package cognitive

import aiplogic "dintal.io/harvest/aip/logic"

// Compatibility aliases. Logic evaluation belongs to AIP; this file keeps
// the old cognitive package source-compatible while HTTP wiring is migrated.
type LogicDryRunService = aiplogic.LogicDryRunService
type DryRunChatClient = aiplogic.DryRunChatClient
type DryRunRequest = aiplogic.DryRunRequest
type DryRunResponse = aiplogic.DryRunResponse
type DryRunSource = aiplogic.DryRunSource
type DryRunInputError = aiplogic.DryRunInputError

const (
	DryRunStatusMatched   = aiplogic.DryRunStatusMatched
	DryRunStatusUnmatched = aiplogic.DryRunStatusUnmatched
	DryRunStatusReview    = aiplogic.DryRunStatusReview
)

func NewLogicDryRunService(snapshot SnapshotProvider, chat DryRunChatClient) *LogicDryRunService {
	return aiplogic.NewLogicDryRunService(snapshot, chat)
}

type LogicEngine = aiplogic.LogicEngine
type LogicExecuteInput = aiplogic.LogicExecuteInput
type LogicExecuteResult = aiplogic.LogicExecuteResult

func NewLogicEngine(snapshot SnapshotProvider, service *LogicDryRunService, traces RuleTraceStore) *LogicEngine {
	return aiplogic.NewLogicEngine(snapshot, service, traces)
}

type LogicGuard = aiplogic.LogicGuard
type GuardInput = aiplogic.GuardInput

func NewLogicGuard(snapshot SnapshotProvider, dryRun *LogicDryRunService) *LogicGuard {
	return aiplogic.NewLogicGuard(snapshot, dryRun)
}

type LogicListService = aiplogic.LogicListService
type LogicListParams = aiplogic.LogicListParams
type CognitiveLogicListResponse = aiplogic.CognitiveLogicListResponse
type LogicListSummary = aiplogic.LogicListSummary
type LogicListItem = aiplogic.LogicListItem
type LogicRetrievalDTO = aiplogic.LogicRetrievalDTO
type LogicAbilityRef = aiplogic.LogicAbilityRef
type LogicAppliesEntry = aiplogic.LogicAppliesEntry
type LogicSupplyInfo = aiplogic.LogicSupplyInfo
type LogicDetailResponse = aiplogic.LogicDetailResponse

func NewLogicListService(snapshot SnapshotProvider) *LogicListService {
	return aiplogic.NewLogicListService(snapshot)
}

type LogicEvaluatorAdapter = aiplogic.LogicEvaluatorAdapter

func NewLogicEvaluatorAdapter(dryRun *LogicDryRunService) *LogicEvaluatorAdapter {
	return aiplogic.NewLogicEvaluatorAdapter(dryRun)
}
