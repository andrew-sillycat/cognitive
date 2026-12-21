package memstore

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

// RegistryStore 内存实现 — 用于测试和 Phase 1 闭环验证
type RegistryStore struct {
	mu        sync.RWMutex
	entities  map[string]*registry.Entity
	relations map[string]*registry.RelationInstance
}

func NewRegistryStore() *RegistryStore {
	return &RegistryStore{
		entities:  make(map[string]*registry.Entity),
		relations: make(map[string]*registry.RelationInstance),
	}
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
	entity.NormalizeFeatureStorage()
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
		if filter.LifecycleState != nil && e.LifecycleState != *filter.LifecycleState {
			continue
		}
		if filter.AfterID != nil && e.ID <= *filter.AfterID {
			continue
		}
		result = append(result, e)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	if filter.Limit > 0 && len(result) > filter.Limit {
		result = result[:filter.Limit]
	}
	return result, nil
}

func (s *RegistryStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entities, id)
	return nil
}

func (s *RegistryStore) GetRelation(_ context.Context, id string) (*registry.RelationInstance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	relation, ok := s.relations[id]
	if !ok {
		return nil, fmt.Errorf("relation not found: %s", id)
	}
	return relation, nil
}

func (s *RegistryStore) PutRelation(_ context.Context, relation *registry.RelationInstance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if relation.ID == "" {
		relation.ID = registry.ComputeScopedRelationID(relation.RelationType, relation.FromEntityID, relation.ToEntityID, relation.IdentityProps, relation.Props)
	}
	s.relations[relation.ID] = relation
	return nil
}

func (s *RegistryStore) QueryRelations(_ context.Context, filter registry.RelationFilter) ([]*registry.RelationInstance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*registry.RelationInstance
	for _, relation := range s.relations {
		if filter.TenantID != "" && relation.TenantID != filter.TenantID {
			continue
		}
		if filter.RelationType != "" && relation.RelationType != filter.RelationType {
			continue
		}
		if filter.FromEntityID != "" && relation.FromEntityID != filter.FromEntityID {
			continue
		}
		if filter.ToEntityID != "" && relation.ToEntityID != filter.ToEntityID {
			continue
		}
		if filter.LifecycleState != nil && relation.LifecycleState != *filter.LifecycleState {
			continue
		}
		result = append(result, relation)
	}
	return result, nil
}
