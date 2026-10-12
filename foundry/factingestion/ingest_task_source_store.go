package factingestion

import (
	"context"

	"dintal.io/harvest/foundry/pipeline"
)

// PipelineSourceTaskStore 把 IngestTaskStore 适配到 foundry/pipeline 运行时的窄
// SourceTaskStore 边界。这样 pipeline 的生产 source 适配器只读 SourcePath/TenantID
// 投影，无需 import fact-ingestion 的任务领域（保持 foundry 层间单向）。
func PipelineSourceTaskStore(tasks IngestTaskStore) pipeline.SourceTaskStore {
	return ingestTaskSourceStore{tasks: tasks}
}

type ingestTaskSourceStore struct{ tasks IngestTaskStore }

func (a ingestTaskSourceStore) SourceTask(ctx context.Context, taskID string) (*pipeline.SourceTask, error) {
	if a.tasks == nil {
		return nil, nil
	}
	task, err := a.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, nil
	}
	return &pipeline.SourceTask{SourcePath: task.SourcePath, TenantID: task.TenantID}, nil
}
