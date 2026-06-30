package infrastructure

import (
	"context"
	"sort"
	"sync"

	"dintal.io/harvest/cognitive/datasupply/domain"
	"dintal.io/harvest/cognitive/datasupply/ports"
)

// MemDatasetRepo 是 IDatasetRepository 的内存实现。
// 用于测试与未接 MySQL 的本地运行；MySQL/SQLite 适配器后续按 spec §11 D1 排期
// （含破坏性 migration，属 PLM 待拍板，本期不做）。
type MemDatasetRepo struct {
	mu sync.RWMutex
	m  map[string]*domain.Dataset
}

// NewMemDatasetRepo 构造内存仓储。
func NewMemDatasetRepo() *MemDatasetRepo {
	return &MemDatasetRepo{m: map[string]*domain.Dataset{}}
}

func (r *MemDatasetRepo) Save(_ context.Context, ds *domain.Dataset) error {
	if err := ds.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	clone := *ds
	r.m[ds.ID] = &clone
	return nil
}

func (r *MemDatasetRepo) Get(_ context.Context, id string) (*domain.Dataset, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ds, ok := r.m[id]
	if !ok {
		return nil, nil
	}
	clone := *ds
	return &clone, nil
}

func (r *MemDatasetRepo) List(_ context.Context, q ports.DatasetQuery) ([]*domain.Dataset, int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var all []*domain.Dataset
	for _, ds := range r.m {
		if q.DataSourceID != "" && ds.DataSourceID != q.DataSourceID {
			continue
		}
		if q.Kind != "" && ds.Kind != q.Kind {
			continue
		}
		if q.Status != "" && ds.Status != q.Status {
			continue
		}
		clone := *ds
		all = append(all, &clone)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	total := len(all)
	// 分页
	if q.PageSize > 0 {
		start := (q.Page - 1) * q.PageSize
		if q.Page < 1 {
			start = 0
		}
		if start >= total {
			return nil, total, nil
		}
		end := start + q.PageSize
		if end > total {
			end = total
		}
		all = all[start:end]
	}
	return all, total, nil
}
