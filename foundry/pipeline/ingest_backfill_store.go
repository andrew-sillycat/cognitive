package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

// 回填契约与内存存储自 cognitive/ingest_pipeline_backfill.go 迁入 foundry/pipeline。
// 这里承载 PipelineBackfill 领域类型、状态/失败策略常量与持久化契约；回填状态机
// 编排（IngestService 方法）留在 foundry/factingestion。

const (
	PipelineBackfillPlanning       = "planning"
	PipelineBackfillPipelineDesign = "pipeline_design"
	PipelineBackfillReady          = "ready"
	PipelineBackfillRunning        = "running"
	PipelineBackfillAwaitingReview = "awaiting_review"
	PipelineBackfillCompleted      = "completed"
	PipelineBackfillFailed         = "failed"
	PipelineBackfillCancelled      = "cancelled"

	PipelineBackfillFailureHalt     = "halt"
	PipelineBackfillFailureContinue = "continue"
)

type PipelineBackfillSourceInput struct {
	PeriodCode string `json:"period_code"`
	SourcePath string `json:"source_path"`
}

type CreatePipelineBackfillRequest struct {
	Name            string                        `json:"name"`
	Sources         []PipelineBackfillSourceInput `json:"sources"`
	TargetTypes     []string                      `json:"target_types,omitempty"`
	TargetRelations []string                      `json:"target_relations,omitempty"`
	OntologyDomain  string                        `json:"ontology_domain,omitempty"`
	OntologyVersion string                        `json:"ontology_version,omitempty"`
	FailurePolicy   string                        `json:"failure_policy,omitempty"`
}

type PipelineBackfillPolicy struct {
	Ordering         string `json:"ordering"`
	MaxInFlight      int    `json:"max_in_flight"`
	ReviewMode       string `json:"review_mode"`
	FailurePolicy    string `json:"failure_policy"`
	ResumeCheckpoint bool   `json:"resume_from_checkpoint"`
}

type PipelineBackfillItem struct {
	ID                   string `json:"id"`
	Sequence             int    `json:"sequence"`
	PeriodCode           string `json:"period_code"`
	SourcePath           string `json:"source_path"`
	TaskID               string `json:"task_id,omitempty"`
	Revision             int    `json:"revision,omitempty"`
	RunID                string `json:"run_id,omitempty"`
	State                string `json:"state"`
	NextAction           string `json:"next_action,omitempty"`
	Failure              string `json:"failure,omitempty"`
	DesignSourceItemID   string `json:"design_source_item_id,omitempty"`
	DesignSourceRevision int    `json:"design_source_revision,omitempty"`
	DesignSourceDigest   string `json:"design_source_digest,omitempty"`
	DesignReusedBy       string `json:"design_reused_by,omitempty"`
	DesignReusedAt       string `json:"design_reused_at,omitempty"`
	UpdatedAt            string `json:"updated_at"`
}

type ReusePipelineBackfillDesignRequest struct {
	SourceItemID   string `json:"source_item_id"`
	SourceRevision int    `json:"source_revision,omitempty"`
}

type PipelineBackfillDesignReuseResult struct {
	Backfill       *PipelineBackfill `json:"backfill"`
	SourceItemID   string            `json:"source_item_id"`
	SourceRevision int               `json:"source_revision"`
	TargetItemID   string            `json:"target_item_id"`
	TargetRevision int               `json:"target_revision"`
}

type PipelineBackfill struct {
	ID              string                 `json:"id"`
	TenantID        string                 `json:"tenant_id"`
	Name            string                 `json:"name"`
	Status          string                 `json:"status"`
	NextAction      string                 `json:"next_action,omitempty"`
	Revision        int                    `json:"revision"`
	OntologyDomain  string                 `json:"ontology_domain"`
	OntologyVersion string                 `json:"ontology_version"`
	TargetTypes     []string               `json:"target_types,omitempty"`
	TargetRelations []string               `json:"target_relations,omitempty"`
	Policy          PipelineBackfillPolicy `json:"policy"`
	Items           []PipelineBackfillItem `json:"items"`
	CreatedBy       string                 `json:"created_by"`
	CreatedAt       string                 `json:"created_at"`
	UpdatedAt       string                 `json:"updated_at"`
}

type PipelineBackfillStore interface {
	CreatePipelineBackfill(ctx context.Context, backfill PipelineBackfill) error
	GetPipelineBackfill(ctx context.Context, id string) (*PipelineBackfill, error)
	ListPipelineBackfills(ctx context.Context, tenantID string) ([]PipelineBackfill, error)
	SavePipelineBackfillIfRevision(ctx context.Context, backfill PipelineBackfill, expectedRevision int) (bool, error)
}

type MemPipelineBackfillStore struct {
	mu   sync.RWMutex
	data map[string]PipelineBackfill
}

func NewMemPipelineBackfillStore() *MemPipelineBackfillStore {
	return &MemPipelineBackfillStore{data: map[string]PipelineBackfill{}}
}

func (s *MemPipelineBackfillStore) CreatePipelineBackfill(_ context.Context, backfill PipelineBackfill) error {
	clone, err := clonePipelineBackfill(backfill)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[backfill.ID]; exists {
		return fmt.Errorf("pipeline backfill already exists: %s", backfill.ID)
	}
	s.data[backfill.ID] = clone
	return nil
}

func (s *MemPipelineBackfillStore) GetPipelineBackfill(_ context.Context, id string) (*PipelineBackfill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	backfill, exists := s.data[id]
	if !exists {
		return nil, nil
	}
	clone, err := clonePipelineBackfill(backfill)
	return &clone, err
}

func (s *MemPipelineBackfillStore) ListPipelineBackfills(_ context.Context, tenantID string) ([]PipelineBackfill, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]PipelineBackfill, 0)
	for _, backfill := range s.data {
		if backfill.TenantID != tenantID {
			continue
		}
		clone, err := clonePipelineBackfill(backfill)
		if err != nil {
			return nil, err
		}
		items = append(items, clone)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt > items[j].CreatedAt })
	return items, nil
}

func (s *MemPipelineBackfillStore) SavePipelineBackfillIfRevision(_ context.Context, backfill PipelineBackfill, expectedRevision int) (bool, error) {
	clone, err := clonePipelineBackfill(backfill)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, exists := s.data[backfill.ID]
	if !exists || current.Revision != expectedRevision {
		return false, nil
	}
	s.data[backfill.ID] = clone
	return true, nil
}

// clonePipelineBackfill 与 foundry/factingestion 的同源（自 cognitive 迁出时分别拷贝，
// 改动需同步）：经 JSON 往返深拷贝回填聚合，供存储层与编排投影各自隔离使用。
func clonePipelineBackfill(backfill PipelineBackfill) (PipelineBackfill, error) {
	raw, err := json.Marshal(backfill)
	if err != nil {
		return PipelineBackfill{}, err
	}
	var clone PipelineBackfill
	if err := json.Unmarshal(raw, &clone); err != nil {
		return PipelineBackfill{}, err
	}
	return clone, nil
}
