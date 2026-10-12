package cognitive

import (
	"dintal.io/harvest/foundry/pipeline"
)

// 生产 Run 契约与内存存储已迁入 foundry/pipeline，此处保留恒等别名与单行委托。
// IngestService 的运行编排方法已迁入 foundry/factingestion。

type PipelineProductionRun = pipeline.PipelineProductionRun

type PipelineProductionRunStore = pipeline.PipelineProductionRunStore

type MemPipelineProductionRunStore = pipeline.MemPipelineProductionRunStore

type StartPipelineProductionRunRequest = pipeline.StartPipelineProductionRunRequest

type ResumePipelineProductionRunRequest = pipeline.ResumePipelineProductionRunRequest

func NewMemPipelineProductionRunStore() *MemPipelineProductionRunStore {
	return pipeline.NewMemPipelineProductionRunStore()
}
