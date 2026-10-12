package cognitive

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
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
			"_media_type":              normalizePipelineDocumentMediaType(strings.TrimSpace(fmt.Sprint(node.Config["media_type"])), s.task.SourcePath),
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
		return readCSVSample(file, s.task.SourcePath, limit)
	case "jsonl":
		return readJSONLSample(file, s.task.SourcePath, limit)
	default:
		return nil, fmt.Errorf("sample parser for %q is not available; use csv or jsonl", format)
	}
}

// readCSVSample 与 foundry/pipeline 的同源（自 cognitive 迁出时分别拷贝，改动需同步）：
// 同时供本包样本源与管线生产 source-file 适配器读取。
func readCSVSample(reader io.Reader, sourcePath string, limit int) ([]pipeline.Row, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	headers, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("read csv header: %w", err)
	}
	seen := map[string]bool{}
	for i, header := range headers {
		headers[i] = strings.TrimSpace(header)
		if headers[i] == "" || seen[headers[i]] {
			return nil, fmt.Errorf("csv header is empty or duplicated at column %d", i+1)
		}
		seen[headers[i]] = true
	}
	rows := make([]pipeline.Row, 0, limit)
	for len(rows) < limit {
		values, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv row %d: %w", len(rows)+2, err)
		}
		row := pipeline.Row{"_source_path": sourcePath, "_source_row": len(rows) + 2}
		for i, header := range headers {
			row[header] = values[i]
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// readJSONLSample 与 foundry/pipeline 的同源（自 cognitive 迁出时分别拷贝，改动需同步）。
func readJSONLSample(reader io.Reader, sourcePath string, limit int) ([]pipeline.Row, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	rows := make([]pipeline.Row, 0, limit)
	line := 0
	for scanner.Scan() && len(rows) < limit {
		line++
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		row := pipeline.Row{}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("decode jsonl line %d: %w", line, err)
		}
		row["_source_path"] = sourcePath
		row["_source_row"] = line
		rows = append(rows, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return rows, nil
}
