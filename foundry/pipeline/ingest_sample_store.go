package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

// 样本试跑契约与内存存储自 cognitive/ingest_pipeline_sample.go 迁入 foundry/pipeline。
// 样本读取与 IngestService 编排留在 foundry/factingestion / 运行时适配层。

type PipelineSampleRun struct {
	ID       string          `json:"id"`
	TaskID   string          `json:"task_id"`
	Revision int             `json:"revision"`
	Result   SampleRunResult `json:"result"`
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
	Validation ValidationResult   `json:"validation"`
	Run        *PipelineSampleRun `json:"run,omitempty"`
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
