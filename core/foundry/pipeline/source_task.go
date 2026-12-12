package pipeline

import "context"

// SourceTask 是管线 source-file / source-document 生产适配器对“被绑定入图任务”
// 所需的最小投影：要打开哪个源文件、归属哪个租户。把它定义在 foundry/pipeline，
// 使管线运行时不反向依赖 fact-ingestion 的 IngestTask 领域（保持 foundry 层间
// 单向：factingestion → pipeline）。
type SourceTask struct {
	SourcePath string
	TenantID   string
}

// SourceTaskStore 解析生产 Run 节点所绑定的源任务。factingestion 在装配期用
// 适配器把 IngestTaskStore 接到这个窄边界上，pipeline 因而无需 import factingestion。
type SourceTaskStore interface {
	SourceTask(ctx context.Context, taskID string) (*SourceTask, error)
}
