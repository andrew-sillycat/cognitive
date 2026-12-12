package glossary

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// MemTermStore 内存实现的 TermStore（测试/降级用，生产走 PostgreSQL/SQLite）
type MemTermStore struct {
	mu    sync.RWMutex
	items []GlossaryTerm
	seq   int
}

func NewMemTermStore() *MemTermStore { return &MemTermStore{} }

func (s *MemTermStore) Count(_ context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items), nil
}

func (s *MemTermStore) List(_ context.Context, filter TermFilter) ([]GlossaryTerm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []GlossaryTerm
	for _, t := range s.items {
		if filter.Status != "" && t.Status != filter.Status {
			continue
		}
		if filter.Query != "" && !strings.Contains(t.Term, filter.Query) && !strings.Contains(t.Definition, filter.Query) {
			continue
		}
		result = append(result, t)
	}
	return result, nil
}

func (s *MemTermStore) Create(_ context.Context, t *GlossaryTerm) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	t.ID = fmt.Sprintf("term-%03d", s.seq)
	t.UpdatedAt = time.Now()
	s.items = append(s.items, *t)
	return nil
}

func (s *MemTermStore) Update(_ context.Context, t *GlossaryTerm) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == t.ID {
			t.UpdatedAt = time.Now()
			s.items[i] = *t
			return nil
		}
	}
	return fmt.Errorf("term %s not found", t.ID)
}

// MemBusinessDomainStore 内存实现的 BusinessDomainStore
type MemBusinessDomainStore struct {
	mu    sync.RWMutex
	items []BusinessDomain
	seq   int
}

func NewMemBusinessDomainStore() *MemBusinessDomainStore { return &MemBusinessDomainStore{} }

func (s *MemBusinessDomainStore) Count(_ context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items), nil
}

func (s *MemBusinessDomainStore) List(_ context.Context) ([]BusinessDomain, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]BusinessDomain, len(s.items))
	copy(result, s.items)
	return result, nil
}

func (s *MemBusinessDomainStore) Create(_ context.Context, d *BusinessDomain) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	d.ID = fmt.Sprintf("domain-%03d", s.seq)
	d.UpdatedAt = time.Now()
	s.items = append(s.items, *d)
	return nil
}
