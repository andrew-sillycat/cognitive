package memstore

import (
	"context"
	"fmt"
	"sync"

	"dintal.io/ontology/registry"
)

// RegistryStore 内存实现 — 用于测试和 Phase 1 闭环验证
type RegistryStore struct {
	mu       sync.RWMutex
	entities map[string]*registry.Entity
}

func NewRegistryStore() *RegistryStore {
	return &RegistryStore{entities: make(map[string]*registry.Entity)}
}

func (s *RegistryStore) Get(_ context.Context, id string) (*registry.Entity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.entities[id]
	if !ok {
		return nil, fmt.Errorf("entity not found: %s", id)
	}
	return e, nil
}

func (s *RegistryStore) Put(_ context.Context, entity *registry.Entity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entities[entity.ID] = entity
	return nil
}

func (s *RegistryStore) FindByIdentity(_ context.Context, entityType string, identity map[string]any) (*registry.Entity, error) {
	id := registry.ComputeEntityID(entityType, identity)
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.entities[id]
	if !ok {
		return nil, nil
	}
	return e, nil
}

func (s *RegistryStore) Query(_ context.Context, filter registry.EntityFilter) ([]*registry.Entity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*registry.Entity
	for _, e := range s.entities {
		if filter.EntityType != "" && e.EntityType != filter.EntityType {
			continue
		}
		if filter.TenantID != "" && e.TenantID != filter.TenantID {
			continue
		}
		if filter.QualityState != nil && e.QualityState != *filter.QualityState {
			continue
		}
		result = append(result, e)
	}
	return result, nil
}

func (s *RegistryStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entities, id)
	return nil
}
