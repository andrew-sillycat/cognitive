package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

// 生产 Run 契约与内存存储自 cognitive/ingest_pipeline_run.go 迁入 foundry/pipeline。
// 只承载与 IngestService 编排解耦的纯契约、DTO 与内存实现；编排方法留在
// foundry/factingestion（IngestService 所在包）。

type PipelineProductionRun struct {
	ID              string                               `json:"id"`
	TaskID          string                               `json:"task_id"`
	TenantID        string                               `json:"tenant_id"`
	VersionID       string                               `json:"version_id"`
	Revision        int                                  `json:"revision"`
	VersionDigest   string                               `json:"version_digest"`
	TriggeredBy     string                               `json:"triggered_by,omitempty"`
	Attempts        int                                  `json:"attempts"`
	Status          string                               `json:"status"`
	WriteGrant      *WriteGrant                          `json:"write_grant,omitempty"`
	ReviewDecisions map[string]PipelineCandidateDecision `json:"review_decisions,omitempty"`
	ReviewHistory   []PipelineCandidateDecisionEvent     `json:"review_history,omitempty"`
	ReviewSource    *PipelineReviewSource                `json:"review_source,omitempty"`
	Result          ProductionRunResult                  `json:"result"`
	CreatedAt       string                               `json:"created_at"`
	UpdatedAt       string                               `json:"updated_at"`
}

type PipelineProductionRunStore interface {
	CreateProductionRun(ctx context.Context, run PipelineProductionRun) error
	SaveProductionRun(ctx context.Context, run PipelineProductionRun) error
	GetProductionRun(ctx context.Context, runID string) (*PipelineProductionRun, error)
	ListProductionRuns(ctx context.Context, taskID string) ([]PipelineProductionRun, error)
	ListRecoverableProductionRuns(ctx context.Context) ([]PipelineProductionRun, error)
}

type MemPipelineProductionRunStore struct {
	mu   sync.RWMutex
	data map[string]PipelineProductionRun
}

func NewMemPipelineProductionRunStore() *MemPipelineProductionRunStore {
	return &MemPipelineProductionRunStore{data: map[string]PipelineProductionRun{}}
}

func (s *MemPipelineProductionRunStore) CreateProductionRun(_ context.Context, run PipelineProductionRun) error {
	clone, err := clonePipelineProductionRun(run)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[run.ID]; exists {
		return fmt.Errorf("pipeline production run already exists: %s", run.ID)
	}
	s.data[run.ID] = clone
	return nil
}

func (s *MemPipelineProductionRunStore) SaveProductionRun(_ context.Context, run PipelineProductionRun) error {
	clone, err := clonePipelineProductionRun(run)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[run.ID]; !exists {
		return fmt.Errorf("pipeline production run not found: %s", run.ID)
	}
	s.data[run.ID] = clone
	return nil
}

func (s *MemPipelineProductionRunStore) GetProductionRun(_ context.Context, runID string) (*PipelineProductionRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	run, exists := s.data[runID]
	if !exists {
		return nil, nil
	}
	clone, err := clonePipelineProductionRun(run)
	return &clone, err
}

func (s *MemPipelineProductionRunStore) ListProductionRuns(_ context.Context, taskID string) ([]PipelineProductionRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	runs := make([]PipelineProductionRun, 0)
	for _, run := range s.data {
		if run.TaskID != taskID {
			continue
		}
		clone, err := clonePipelineProductionRun(run)
		if err != nil {
			return nil, err
		}
		runs = append(runs, clone)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].CreatedAt > runs[j].CreatedAt })
	return runs, nil
}

func (s *MemPipelineProductionRunStore) ListRecoverableProductionRuns(_ context.Context) ([]PipelineProductionRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	runs := make([]PipelineProductionRun, 0)
	for _, run := range s.data {
		if run.Status != ProductionRunPending && run.Status != ProductionRunRunning {
			continue
		}
		clone, err := clonePipelineProductionRun(run)
		if err != nil {
			return nil, err
		}
		runs = append(runs, clone)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].CreatedAt < runs[j].CreatedAt })
	return runs, nil
}

type StartPipelineProductionRunRequest struct {
	Revision     int  `json:"revision"`
	ApproveWrite bool `json:"approve_write"`
}

type ResumePipelineProductionRunRequest struct {
	ApproveWrite bool `json:"approve_write"`
}

func clonePipelineProductionRun(run PipelineProductionRun) (PipelineProductionRun, error) {
	raw, err := json.Marshal(run)
	if err != nil {
		return PipelineProductionRun{}, err
	}
	var clone PipelineProductionRun
	if err := json.Unmarshal(raw, &clone); err != nil {
		return PipelineProductionRun{}, err
	}
	return clone, nil
}
