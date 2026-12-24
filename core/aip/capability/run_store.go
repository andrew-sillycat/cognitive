package capability

import (
	"context"
	"fmt"
	"sync"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// MemCapabilityRunStore 内存能力运行实例存储（Phase 1 开发用）。
type MemCapabilityRunStore struct {
	mu   sync.RWMutex
	runs map[string]*schema.CapabilityRun
}

func NewMemCapabilityRunStore() *MemCapabilityRunStore {
	return &MemCapabilityRunStore{runs: make(map[string]*schema.CapabilityRun)}
}

func (s *MemCapabilityRunStore) Create(_ context.Context, run *schema.CapabilityRun) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.runs[run.ID]; exists {
		return fmt.Errorf("capability run %q already exists", run.ID)
	}
	s.runs[run.ID] = run
	return nil
}

func (s *MemCapabilityRunStore) Get(_ context.Context, id string) (*schema.CapabilityRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.runs[id], nil
}

func (s *MemCapabilityRunStore) UpdateStatus(_ context.Context, id string, status schema.CapRunStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if run, ok := s.runs[id]; ok {
		run.Status = status
	}
	return nil
}

func (s *MemCapabilityRunStore) ListActive(_ context.Context) ([]*schema.CapabilityRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*schema.CapabilityRun
	for _, run := range s.runs {
		if run.Status == schema.CapRunActive {
			out = append(out, run)
		}
	}
	return out, nil
}
