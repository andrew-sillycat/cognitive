package collector

import (
	"context"
	"sync"
)

// CollectorStore 采集任务持久化（横切，与文件处理无关）。
type CollectorStore interface {
	Save(ctx context.Context, c Collector) error
	Get(ctx context.Context, id string) (*Collector, error)
	List(ctx context.Context) ([]Collector, error)
}

// MemCollectorStore 内存实现。MySQL/SQLite 适配器后续排期。
type MemCollectorStore struct {
	mu sync.RWMutex
	m  map[string]Collector
}

func NewMemCollectorStore() *MemCollectorStore {
	return &MemCollectorStore{m: map[string]Collector{}}
}

func (s *MemCollectorStore) Save(_ context.Context, c Collector) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[c.ID] = c
	return nil
}

func (s *MemCollectorStore) Get(_ context.Context, id string) (*Collector, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.m[id]
	if !ok {
		return nil, nil
	}
	return &c, nil
}

func (s *MemCollectorStore) List(_ context.Context) ([]Collector, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Collector, 0, len(s.m))
	for _, c := range s.m {
		out = append(out, c)
	}
	return out, nil
}
