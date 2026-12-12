package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

// 管线定义/版本持久化契约自 cognitive/ingest_pipeline.go 迁入 foundry/pipeline。
// 这里只承载与 IngestService 编排解耦的纯存储契约、DTO 与内存实现。

// PipelineDefinitionStore 保存可变草稿；发布版持久化会在 PipelineVersion 仓中独立实现。
type PipelineDefinitionStore interface {
	Get(ctx context.Context, taskID string) (*Definition, error)
	Save(ctx context.Context, taskID string, definition Definition) error
	SaveIfRevision(ctx context.Context, taskID string, definition Definition, expectedRevision int) (bool, error)
}

type MemPipelineDefinitionStore struct {
	mu   sync.RWMutex
	data map[string]Definition
}

type PipelineVersion struct {
	ID          string        `json:"id"`
	TaskID      string        `json:"task_id"`
	Revision    int           `json:"revision"`
	Definition  Definition    `json:"definition"`
	Plan        ExecutionPlan `json:"plan"`
	Digest      string        `json:"digest"`
	PublishedAt string        `json:"published_at"`
	PublishedBy string        `json:"published_by,omitempty"`
}

type PipelineVersionStore interface {
	GetVersion(ctx context.Context, taskID string, revision int) (*PipelineVersion, error)
	ListVersions(ctx context.Context, taskID string) ([]PipelineVersion, error)
	CreateVersion(ctx context.Context, version PipelineVersion) error
}

type MemPipelineVersionStore struct {
	mu   sync.RWMutex
	data map[string]map[int]PipelineVersion
}

func NewMemPipelineVersionStore() *MemPipelineVersionStore {
	return &MemPipelineVersionStore{data: make(map[string]map[int]PipelineVersion)}
}

func (s *MemPipelineVersionStore) GetVersion(_ context.Context, taskID string, revision int) (*PipelineVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	version, ok := s.data[taskID][revision]
	if !ok {
		return nil, nil
	}
	clone, err := clonePipelineVersion(version)
	return &clone, err
}

func (s *MemPipelineVersionStore) ListVersions(_ context.Context, taskID string) ([]PipelineVersion, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	versions := make([]PipelineVersion, 0, len(s.data[taskID]))
	for _, version := range s.data[taskID] {
		clone, err := clonePipelineVersion(version)
		if err != nil {
			return nil, err
		}
		versions = append(versions, clone)
	}
	sortPipelineVersions(versions)
	return versions, nil
}

func (s *MemPipelineVersionStore) CreateVersion(_ context.Context, version PipelineVersion) error {
	clone, err := clonePipelineVersion(version)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data[version.TaskID] == nil {
		s.data[version.TaskID] = make(map[int]PipelineVersion)
	}
	if _, exists := s.data[version.TaskID][version.Revision]; exists {
		return fmt.Errorf("pipeline version already exists: task=%s revision=%d", version.TaskID, version.Revision)
	}
	s.data[version.TaskID][version.Revision] = clone
	return nil
}

func NewMemPipelineDefinitionStore() *MemPipelineDefinitionStore {
	return &MemPipelineDefinitionStore{data: make(map[string]Definition)}
}

func (s *MemPipelineDefinitionStore) Get(_ context.Context, taskID string) (*Definition, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	definition, ok := s.data[taskID]
	if !ok {
		return nil, nil
	}
	clone, err := clonePipelineDefinition(definition)
	return &clone, err
}

func (s *MemPipelineDefinitionStore) Save(_ context.Context, taskID string, definition Definition) error {
	clone, err := clonePipelineDefinition(definition)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[taskID] = clone
	return nil
}

func (s *MemPipelineDefinitionStore) SaveIfRevision(_ context.Context, taskID string, definition Definition, expectedRevision int) (bool, error) {
	clone, err := clonePipelineDefinition(definition)
	if err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.data[taskID]
	if !ok || current.Metadata.Revision != expectedRevision {
		return false, nil
	}
	s.data[taskID] = clone
	return true, nil
}

type PipelineSaveResult struct {
	Definition Definition       `json:"definition"`
	Validation ValidationResult `json:"validation"`
}

type PipelinePublishResult struct {
	Definition Definition       `json:"definition"`
	Validation ValidationResult `json:"validation"`
	Version    *PipelineVersion `json:"version,omitempty"`
}

type PipelineRunSummary struct {
	ID          string `json:"id"`
	StartedAt   string `json:"started_at"`
	Status      string `json:"status"`
	Description string `json:"description"`
	DurationMS  int64  `json:"duration_ms"`
}

type PipelineOperatorAvailability struct {
	State            string `json:"state"` // ready | conditional | unavailable
	RuntimeAvailable bool   `json:"runtime_available"`
	SampleAvailable  bool   `json:"sample_available"`
	Note             string `json:"note,omitempty"`
}

// clonePipelineDefinition 与 foundry/factingestion 的同源（自 cognitive 迁出时分别拷贝，
// 改动需同步）：经 JSON 往返深拷贝 Definition，供草稿仓与发布/回填各自隔离使用。
func clonePipelineDefinition(definition Definition) (Definition, error) {
	data, err := json.Marshal(definition)
	if err != nil {
		return Definition{}, err
	}
	var clone Definition
	if err := json.Unmarshal(data, &clone); err != nil {
		return Definition{}, err
	}
	return clone, nil
}

func clonePipelineVersion(version PipelineVersion) (PipelineVersion, error) {
	data, err := json.Marshal(version)
	if err != nil {
		return PipelineVersion{}, err
	}
	var clone PipelineVersion
	if err := json.Unmarshal(data, &clone); err != nil {
		return PipelineVersion{}, err
	}
	return clone, nil
}

func sortPipelineVersions(versions []PipelineVersion) {
	sort.Slice(versions, func(i, j int) bool { return versions[i].Revision > versions[j].Revision })
}
