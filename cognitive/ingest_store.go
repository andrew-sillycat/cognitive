package cognitive

import "dintal.io/harvest/foundry/factingestion"

// IngestTask 领域根（S0-S5 入图任务模型 + 存储）已迁入 foundry/factingestion。
// 本文件仅保留恒等别名与单行委托兼容；确认仓内外无消费者后随 cognitive 兼容层整体删除。

type IngestTask = factingestion.IngestTask

type IngestStep = factingestion.IngestStep

type IngestCounts = factingestion.IngestCounts

type IngestEntity = factingestion.IngestEntity

type IngestMapping = factingestion.IngestMapping

const (
	IngestStatusDraft          = factingestion.IngestStatusDraft
	IngestStatusParsing        = factingestion.IngestStatusParsing
	IngestStatusExtracting     = factingestion.IngestStatusExtracting
	IngestStatusRecognizing    = factingestion.IngestStatusRecognizing
	IngestStatusMappingPreview = factingestion.IngestStatusMappingPreview
	IngestStatusAwaitingCommit = factingestion.IngestStatusAwaitingCommit
	IngestStatusCompleted      = factingestion.IngestStatusCompleted
	IngestStatusFailed         = factingestion.IngestStatusFailed
)

const (
	IngestTriageHit      = factingestion.IngestTriageHit
	IngestTriageReview   = factingestion.IngestTriageReview
	IngestTriageConflict = factingestion.IngestTriageConflict
)

const (
	IngestStepPending = factingestion.IngestStepPending
	IngestStepRunning = factingestion.IngestStepRunning
	IngestStepDone    = factingestion.IngestStepDone
	IngestStepFailed  = factingestion.IngestStepFailed
)

const (
	IngestModeSimple   = factingestion.IngestModeSimple
	IngestModeModeling = factingestion.IngestModeModeling
)

type IngestTaskStore = factingestion.IngestTaskStore

type MemIngestTaskStore = factingestion.MemIngestTaskStore

func NewMemIngestTaskStore() *MemIngestTaskStore {
	return factingestion.NewMemIngestTaskStore()
}
