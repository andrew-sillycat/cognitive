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
	"sort"
	"strings"
	"sync"
	"time"

	"dintal.io/harvest/foundry/pipeline"
)

type PipelineSampleRun struct {
	ID       string                   `json:"id"`
	TaskID   string                   `json:"task_id"`
	Revision int                      `json:"revision"`
	Result   pipeline.SampleRunResult `json:"result"`
}

type PipelineSampleRunStore interface {
	CreateSampleRun(ctx context.Context, run PipelineSampleRun) error
	GetSampleRun(ctx context.Context, runID string) (*PipelineSampleRun, error)
	ListSampleRuns(ctx context.Context, taskID string) ([]PipelineSampleRun, error)
}

type MemPipelineSampleRunStore struct {
	mu   sync.RWMutex
	data map[string]PipelineSampleRun
}

func NewMemPipelineSampleRunStore() *MemPipelineSampleRunStore {
	return &MemPipelineSampleRunStore{data: make(map[string]PipelineSampleRun)}
}

func (s *MemPipelineSampleRunStore) CreateSampleRun(_ context.Context, run PipelineSampleRun) error {
	clone, err := clonePipelineSampleRun(run)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[run.ID]; exists {
		return fmt.Errorf("pipeline sample run already exists: %s", run.ID)
	}
	s.data[run.ID] = clone
	return nil
}

func (s *MemPipelineSampleRunStore) GetSampleRun(_ context.Context, runID string) (*PipelineSampleRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	run, ok := s.data[runID]
	if !ok {
		return nil, nil
	}
	clone, err := clonePipelineSampleRun(run)
	return &clone, err
}

func (s *MemPipelineSampleRunStore) ListSampleRuns(_ context.Context, taskID string) ([]PipelineSampleRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	runs := make([]PipelineSampleRun, 0)
	for _, run := range s.data {
		if run.TaskID != taskID {
			continue
		}
		clone, err := clonePipelineSampleRun(run)
		if err != nil {
			return nil, err
		}
		runs = append(runs, clone)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].Result.StartedAt > runs[j].Result.StartedAt })
	return runs, nil
}

type PipelineSampleRunResponse struct {
	Validation pipeline.ValidationResult `json:"validation"`
	Run        *PipelineSampleRun        `json:"run,omitempty"`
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

func clonePipelineSampleRun(run PipelineSampleRun) (PipelineSampleRun, error) {
	data, err := json.Marshal(run)
	if err != nil {
		return PipelineSampleRun{}, err
	}
	var clone PipelineSampleRun
	if err := json.Unmarshal(data, &clone); err != nil {
		return PipelineSampleRun{}, err
	}
	return clone, nil
}
