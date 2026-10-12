package cognitive

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"dintal.io/harvest/foundry/pipeline"
)

// 样本试跑契约与内存存储已迁入 foundry/pipeline，此处保留恒等别名与单行委托。
// IngestService 的样本编排与样本源实现随主服务在 Slice 3 一并迁入 foundry/factingestion。

type PipelineSampleRun = pipeline.PipelineSampleRun

type PipelineSampleRunStore = pipeline.PipelineSampleRunStore

type MemPipelineSampleRunStore = pipeline.MemPipelineSampleRunStore

type PipelineSampleRunResponse = pipeline.PipelineSampleRunResponse

func NewMemPipelineSampleRunStore() *MemPipelineSampleRunStore {
	return pipeline.NewMemPipelineSampleRunStore()
}

func (s *IngestService) WithPipelineSampleRunStore(store PipelineSampleRunStore) *IngestService {
	if store != nil {
		s.sampleRuns = store
	}
	return s
}

// WithPipelineSampleExecutors 注入扩展算子的样本适配器。未注入的 API/MCP/Skill
// 契约仍可被设计和校验，但试跑会明确失败，不会退化成假成功或透传。
func (s *IngestService) WithPipelineSampleExecutors(executors pipeline.SampleExecutorRegistry) *IngestService {
	s.executors = executors
	return s
}

// RunPipelineSample 只执行当前已保存 revision，读取最多 500 行真实样本；任何 sink
// 都运行在 sample-only 模式，不写 L1。
func (s *IngestService) RunPipelineSample(ctx context.Context, taskID string, revision, limit int) (*PipelineSampleRunResponse, error) {
	definition, err := s.GetPipelineDefinition(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if definition.Metadata.Revision != revision {
		return nil, fmt.Errorf("pipeline revision conflict: expected %d, current %d", revision, definition.Metadata.Revision)
	}
	plan, validation := pipeline.CompileDefinition(*definition, s.pipelineOperatorRegistry(), s.currentPipelineOntology())
	response := &PipelineSampleRunResponse{Validation: validation}
	if !validation.Valid || plan == nil {
		return response, nil
	}
	task, err := s.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	runResult := pipeline.RunSampleWithExecutors(ctx, *definition, *plan, ingestTaskSampleSource{task: task}, s.executors, limit)
	run := PipelineSampleRun{
		ID:       fmt.Sprintf("sample-%s-r%d-%d", taskID, revision, time.Now().UnixNano()),
		TaskID:   taskID,
		Revision: revision,
		Result:   runResult,
	}
	if err := s.sampleRuns.CreateSampleRun(ctx, run); err != nil {
		return nil, err
	}
	response.Run = &run
	return response, nil
}

func (s *IngestService) ListPipelineSampleRuns(ctx context.Context, taskID string) ([]PipelineSampleRun, error) {
	return s.sampleRuns.ListSampleRuns(ctx, taskID)
}

func (s *IngestService) GetPipelineSampleRun(ctx context.Context, runID string) (*PipelineSampleRun, error) {
	run, err := s.sampleRuns.GetSampleRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, fmt.Errorf("pipeline sample run %q not found", runID)
	}
	return run, nil
}

type ingestTaskSampleSource struct{ task *IngestTask }

func (s ingestTaskSampleSource) LoadSample(_ context.Context, node pipeline.DefinitionNode, _ pipeline.OperatorDescriptor, limit int) ([]pipeline.Row, error) {
	if node.OperatorRef == "source.table@1" {
		return nil, fmt.Errorf("database sample adapter is not configured for this ingest task")
	}
	if s.task == nil || strings.TrimSpace(s.task.SourcePath) == "" {
		return nil, fmt.Errorf("ingest task source path is unavailable")
	}
	resourceRef := strings.TrimSpace(fmt.Sprint(node.Config["resource_ref"]))
	expectedRef := "resource://ingest-file/" + s.task.ID
	if resourceRef != expectedRef {
		return nil, fmt.Errorf("sample source %q is not bound to task resource %q", resourceRef, expectedRef)
	}
	if node.OperatorRef == "source.document@1" {
		file, err := os.Open(s.task.SourcePath)
		if err != nil {
			return nil, fmt.Errorf("open document sample source: %w", err)
		}
		defer file.Close()
		const sampleDocumentLimit = 8 * 1024 * 1024
		content, err := io.ReadAll(io.LimitReader(file, sampleDocumentLimit+1))
		if err != nil {
			return nil, fmt.Errorf("read document sample source: %w", err)
		}
		if len(content) > sampleDocumentLimit {
			return nil, fmt.Errorf("document sample exceeds %d byte limit", sampleDocumentLimit)
		}
		return []pipeline.Row{{
			"_document_content_base64": base64.StdEncoding.EncodeToString(content),
			"_source_path":             s.task.SourcePath,
			"_media_type":              pipeline.NormalizePipelineDocumentMediaType(strings.TrimSpace(fmt.Sprint(node.Config["media_type"])), s.task.SourcePath),
		}}, nil
	}
	format := strings.ToLower(strings.TrimSpace(fmt.Sprint(node.Config["format"])))
	if format == "" || format == "auto" {
		format = strings.TrimPrefix(strings.ToLower(filepath.Ext(s.task.SourcePath)), ".")
	}
	file, err := os.Open(s.task.SourcePath)
	if err != nil {
		return nil, fmt.Errorf("open sample source: %w", err)
	}
	defer file.Close()
	switch format {
	case "csv":
		return pipeline.ReadCSVSample(file, s.task.SourcePath, limit)
	case "jsonl":
		return pipeline.ReadJSONLSample(file, s.task.SourcePath, limit)
	default:
		return nil, fmt.Errorf("sample parser for %q is not available; use csv or jsonl", format)
	}
}
