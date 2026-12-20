package assets

import (
	"context"
	"sync"
)

// MemAssetStore 仅保存当前进程登记的资产。
type MemAssetStore struct {
	mu      sync.RWMutex
	records []*AssetRecord
}

func NewMemAssetStore() *MemAssetStore {
	return &MemAssetStore{}
}

func (s *MemAssetStore) ListByEntity(_ context.Context, entityType, entityID, propertyName string) ([]*AssetRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*AssetRecord
	for _, r := range s.records {
		if r.EntityType == entityType && r.EntityID == entityID && r.PropertyName == propertyName {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *MemAssetStore) Create(_ context.Context, rec *AssetRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, rec)
	return nil
}
