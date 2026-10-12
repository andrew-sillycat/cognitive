package cognitive

import (
	"dintal.io/harvest/foundry/pipeline"
)

// 回填领域类型、状态/失败策略常量与存储已迁入 foundry/pipeline，此处保留恒等别名与单行委托。
// 回填状态机编排（IngestService 方法 + 投影/校验 helper）已迁入 foundry/factingestion。

const (
	PipelineBackfillPlanning       = pipeline.PipelineBackfillPlanning
	PipelineBackfillPipelineDesign = pipeline.PipelineBackfillPipelineDesign
	PipelineBackfillReady          = pipeline.PipelineBackfillReady
	PipelineBackfillRunning        = pipeline.PipelineBackfillRunning
	PipelineBackfillAwaitingReview = pipeline.PipelineBackfillAwaitingReview
	PipelineBackfillCompleted      = pipeline.PipelineBackfillCompleted
	PipelineBackfillFailed         = pipeline.PipelineBackfillFailed
	PipelineBackfillCancelled      = pipeline.PipelineBackfillCancelled

	PipelineBackfillFailureHalt     = pipeline.PipelineBackfillFailureHalt
	PipelineBackfillFailureContinue = pipeline.PipelineBackfillFailureContinue
)

type PipelineBackfillSourceInput = pipeline.PipelineBackfillSourceInput

type CreatePipelineBackfillRequest = pipeline.CreatePipelineBackfillRequest

type PipelineBackfillPolicy = pipeline.PipelineBackfillPolicy

type PipelineBackfillItem = pipeline.PipelineBackfillItem

type ReusePipelineBackfillDesignRequest = pipeline.ReusePipelineBackfillDesignRequest

type PipelineBackfillDesignReuseResult = pipeline.PipelineBackfillDesignReuseResult

type PipelineBackfill = pipeline.PipelineBackfill

type PipelineBackfillStore = pipeline.PipelineBackfillStore

type MemPipelineBackfillStore = pipeline.MemPipelineBackfillStore

func NewMemPipelineBackfillStore() *MemPipelineBackfillStore {
	return pipeline.NewMemPipelineBackfillStore()
}
