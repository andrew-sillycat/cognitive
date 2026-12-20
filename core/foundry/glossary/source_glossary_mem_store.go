package glossary

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// MemSourceTermStore 内存实现。
type MemSourceTermStore struct {
	mu    sync.RWMutex
	items []SourceTerm
	seq   int
}

func NewMemSourceTermStore() *MemSourceTermStore {
	return &MemSourceTermStore{}
}

func (s *MemSourceTermStore) Count(_ context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items), nil
}

func (s *MemSourceTermStore) List(_ context.Context, filter SourceTermFilter) ([]SourceTerm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]SourceTerm, 0, len(s.items))
	for _, t := range s.items {
		if filter.Category != "" && !strings.HasPrefix(t.Category, filter.Category) {
			continue
		}
		if filter.Query != "" && !termMatches(t, filter.Query) {
			continue
		}
		result = append(result, t)
	}
	return result, nil
}

func (s *MemSourceTermStore) GetByID(_ context.Context, id string) (*SourceTerm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for i := range s.items {
		if s.items[i].ID == id {
			t := s.items[i]
			return &t, nil
		}
	}
	return nil, nil
}

func (s *MemSourceTermStore) Create(_ context.Context, t *SourceTerm) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	t.ID = fmt.Sprintf("sterm-%03d", s.seq)
	t.UpdatedAt = time.Now()
	s.items = append(s.items, *t)
	return nil
}

func (s *MemSourceTermStore) Update(_ context.Context, t *SourceTerm) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == t.ID {
			t.UpdatedAt = time.Now()
			s.items[i] = *t
			return nil
		}
	}
	return ErrTermNotFound
}

func (s *MemSourceTermStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return nil
		}
	}
	return ErrTermNotFound
}

// termMatches 在标准词 / 同义词别名 / 释义 / 备注 / 标准编号 中大小写不敏感匹配关键词。
func termMatches(t SourceTerm, q string) bool {
	needle := strings.ToLower(strings.TrimSpace(q))
	if needle == "" {
		return true
	}
	if strings.Contains(strings.ToLower(t.Term), needle) ||
		strings.Contains(strings.ToLower(t.Definition), needle) ||
		strings.Contains(strings.ToLower(t.Note), needle) ||
		strings.Contains(strings.ToLower(t.StandardCode), needle) {
		return true
	}
	for _, a := range t.Aliases {
		if strings.Contains(strings.ToLower(a), needle) {
			return true
		}
	}
	return false
}
