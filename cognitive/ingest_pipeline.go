package cognitive

import (
	"dintal.io/harvest/foundry/pipeline"
)

// 管线定义/版本存储契约与 DTO 已迁入 foundry/pipeline，此处保留恒等别名与单行委托。
// IngestService 的管线定义编排方法已迁入 foundry/factingestion。

type PipelineDefinitionStore = pipeline.PipelineDefinitionStore

type MemPipelineDefinitionStore = pipeline.MemPipelineDefinitionStore

type PipelineVersion = pipeline.PipelineVersion

type PipelineVersionStore = pipeline.PipelineVersionStore

type MemPipelineVersionStore = pipeline.MemPipelineVersionStore

type PipelineSaveResult = pipeline.PipelineSaveResult

type PipelinePublishResult = pipeline.PipelinePublishResult

type PipelineRunSummary = pipeline.PipelineRunSummary

type PipelineOperatorAvailability = pipeline.PipelineOperatorAvailability

func NewMemPipelineVersionStore() *MemPipelineVersionStore {
	return pipeline.NewMemPipelineVersionStore()
}

func NewMemPipelineDefinitionStore() *MemPipelineDefinitionStore {
	return pipeline.NewMemPipelineDefinitionStore()
}
