package recommend

import (
	"context"
	"sync"
)

// RecommendationStore 缓存 batch 探针的预计算结果（规格 §5）。
//
// batch 探针（L2 数据画像）由调度器周期跑、写入缓存；实时 Recommend() 读缓存取用。
// key 约定：probeID + ":" + entityType（+ ":" + property 视探针而定）。
// 当前内存实现（演示态）；中大规格可换持久化 adapter，接口不变。
type RecommendationStore interface {
	Get(key string) ([]Candidate, bool)
	Put(key string, cands []Candidate)
}

// MemRecommendationStore 内存实现，并发安全。
type MemRecommendationStore struct {
	mu   sync.RWMutex
	data map[string][]Candidate
}

func NewMemRecommendationStore() *MemRecommendationStore {
	return &MemRecommendationStore{data: map[string][]Candidate{}}
}

func (s *MemRecommendationStore) Get(key string) ([]Candidate, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	if !ok {
		return nil, false
	}
	out := make([]Candidate, len(v))
	copy(out, v)
	return out, true
}

func (s *MemRecommendationStore) Put(key string, cands []Candidate) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make([]Candidate, len(cands))
	copy(cp, cands)
	s.data[key] = cp
}

// Refiner 是 L3 语义精修接口（规格 §3/§7）。
//
// 实现在 DinTalClaw 框架侧（调 LLM）；本包只定义接口、不 import LLM SDK。
// 引擎的 Refiner 为 nil 时退化到 L0/L1/L2 纯确定性结果。
type Refiner interface {
	Refine(ctx context.Context, cands []Candidate, rc *RecommendContext) ([]Candidate, error)
}
