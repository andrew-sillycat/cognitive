package cognitive

import (
	"dintal.io/harvest/foundry/pipeline"
)

// 样本试跑契约与内存存储已迁入 foundry/pipeline，此处保留恒等别名与单行委托。
// IngestService 的样本编排与样本源实现已迁入 foundry/factingestion。

type PipelineSampleRun = pipeline.PipelineSampleRun

type PipelineSampleRunStore = pipeline.PipelineSampleRunStore

type MemPipelineSampleRunStore = pipeline.MemPipelineSampleRunStore

type PipelineSampleRunResponse = pipeline.PipelineSampleRunResponse

func NewMemPipelineSampleRunStore() *MemPipelineSampleRunStore {
	return pipeline.NewMemPipelineSampleRunStore()
}
