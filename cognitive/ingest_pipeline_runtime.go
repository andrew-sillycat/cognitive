package cognitive

import (
	"dintal.io/harvest/foundry/factingestion"
	"dintal.io/harvest/foundry/pipeline"
)

// 结构化管线生产适配器（写闸 + provenance）已迁入 foundry/pipeline。本文件仅保留
// 单行委托：IngestTaskStore 经 factingestion.PipelineSourceTaskStore 适配为 pipeline
// 运行时的窄 SourceTaskStore 边界（保持 foundry 层间单向）。确认无消费者后随兼容层删除。
func NewStructuredPipelineRuntimeAdapters(store PipelineRowArtifactStore, tasks IngestTaskStore, snapshot SnapshotProvider, gateway *ObjectGateway, maxRows int) (pipeline.RuntimeAdapterRegistry, error) {
	return pipeline.NewStructuredPipelineRuntimeAdapters(store, factingestion.PipelineSourceTaskStore(tasks), snapshot, gateway, maxRows)
}
