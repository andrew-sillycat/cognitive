package cognitive

// AI Workbench（熔炉坊设计态应用服务）兼容层。
// 真实实现已迁入 fde/factory；此处只留恒等别名与单行委托，cognitive API 面不变。
// 确认仓内外无消费者后可整体删除（随 cognitive 兼容层退役）。

import (
	capabilityruntime "dintal.io/harvest/aip/capability"
	factory "dintal.io/harvest/fde/factory"
	"dintal.io/harvest/foundry/snapshot"
)

type AIWorkbenchService = factory.AIWorkbenchService
type MemAIWorkbenchStore = factory.MemAIWorkbenchStore
type CardIntentRouter = factory.CardIntentRouter
type CardRouteResult = factory.CardRouteResult

type Scenario = factory.Scenario

const (
	ScenarioOntologyModeling = factory.ScenarioOntologyModeling
	ScenarioMetricDesign     = factory.ScenarioMetricDesign
	ScenarioAppConfig        = factory.ScenarioAppConfig
	ScenarioExploration      = factory.ScenarioExploration
)

type WorkbenchSession = factory.WorkbenchSession
type WorkbenchModelPack = factory.WorkbenchModelPack
type WorkbenchSessionCtx = factory.WorkbenchSessionCtx
type WorkbenchCtxSummary = factory.WorkbenchCtxSummary
type WorkbenchStats = factory.WorkbenchStats

type CreateSessionRequest = factory.CreateSessionRequest
type PostMessageRequest = factory.PostMessageRequest
type PostMessageResponse = factory.PostMessageResponse
type WorkbenchMessage = factory.WorkbenchMessage
type WorkbenchIntent = factory.WorkbenchIntent
type WorkbenchEntity = factory.WorkbenchEntity

type ConfirmProposalRequest = factory.ConfirmProposalRequest
type ConfirmProposalResponse = factory.ConfirmProposalResponse
type WorkbenchChangeRecord = factory.WorkbenchChangeRecord
type WorkbenchWrittenTerm = factory.WorkbenchWrittenTerm
type WorkbenchValidationResult = factory.WorkbenchValidationResult

type WorkbenchContextResponse = factory.WorkbenchContextResponse
type ContextCategory = factory.ContextCategory
type ContextLoadItem = factory.ContextLoadItem

type GenerateCardsRequest = factory.GenerateCardsRequest
type GenerateCardsResponse = factory.GenerateCardsResponse

type WorkbenchDocument = factory.WorkbenchDocument
type DocColumn = factory.DocColumn
type MetricCandidate = factory.MetricCandidate
type DiscoverMetricsRequest = factory.DiscoverMetricsRequest
type DiscoverMetricsResponse = factory.DiscoverMetricsResponse
type MetricCardPayload = factory.MetricCardPayload
type MetricSource = factory.MetricSource
type MetricDimension = factory.MetricDimension
type MetricEvidence = factory.MetricEvidence

// 哨兵错误按指针重导出，errors.Is 行为与 factory 侧完全一致。
var (
	ErrWorkbenchNotFound      = factory.ErrWorkbenchNotFound
	ErrWorkbenchConflict      = factory.ErrWorkbenchConflict
	ErrWorkbenchBadRequest    = factory.ErrWorkbenchBadRequest
	ErrWorkbenchUnprocessable = factory.ErrWorkbenchUnprocessable
)

func NewAIWorkbenchService(snap snapshot.Provider, store *MemAIWorkbenchStore, router CardIntentRouter, dryRun *capabilityruntime.CapabilityDryRunService) *AIWorkbenchService {
	return factory.NewAIWorkbenchService(snap, store, router, dryRun)
}

func NewMemAIWorkbenchStore() *MemAIWorkbenchStore { return factory.NewMemAIWorkbenchStore() }
