package factingestion

import (
	"context"
	"sync"

	foundrygateway "dintal.io/harvest/foundry/gateway"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

type pipelineRuntimeGatewayStore struct {
	mu        sync.RWMutex
	entities  map[string]*registry.Entity
	relations map[string]*registry.RelationInstance
}

type pipelineRuntimeProvenanceStore struct {
	mu    sync.Mutex
	items []*provenance.Provenance
}

func (s *pipelineRuntimeProvenanceStore) Record(_ context.Context, item *provenance.Provenance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	copyOfItem := *item
	copyOfItem.ID = int64(len(s.items) + 1)
	item.ID = copyOfItem.ID
	s.items = append(s.items, &copyOfItem)
	return nil
}

func (s *pipelineRuntimeProvenanceStore) all() []*provenance.Provenance {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*provenance.Provenance{}, s.items...)
}

func newPipelineRuntimeGatewayStore() *pipelineRuntimeGatewayStore {
	return &pipelineRuntimeGatewayStore{entities: map[string]*registry.Entity{}, relations: map[string]*registry.RelationInstance{}}
}

func (s *pipelineRuntimeGatewayStore) GetEntity(_ context.Context, id string) (*registry.Entity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entity := s.entities[id]
	if entity == nil {
		return nil, nil
	}
	clone := *entity
	clone.IdentityFields = cloneAnyMap(entity.IdentityFields)
	clone.Props = cloneAnyMap(entity.Props)
	return &clone, nil
}

func (s *pipelineRuntimeGatewayStore) UpsertEntity(_ context.Context, entity *registry.Entity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *entity
	clone.IdentityFields = cloneAnyMap(entity.IdentityFields)
	clone.Props = cloneAnyMap(entity.Props)
	s.entities[entity.ID] = &clone
	return nil
}

func (s *pipelineRuntimeGatewayStore) DeleteEntity(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entities, id)
	return nil
}

func (s *pipelineRuntimeGatewayStore) UpsertRelation(_ context.Context, relation *registry.RelationInstance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	clone := *relation
	clone.Props = cloneAnyMap(relation.Props)
	s.relations[relation.ID] = &clone
	return nil
}

func (s *pipelineRuntimeGatewayStore) entityCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.entities)
}

func (s *pipelineRuntimeGatewayStore) entityByIdentity(entityType string, identity map[string]any) *registry.Entity {
	id := foundrygateway.GenerateEntityID(entityType, identity)
	entity, _ := s.GetEntity(context.Background(), id)
	return entity
}

func cloneAnyMap(input map[string]any) map[string]any {
	result := make(map[string]any, len(input))
	for key, value := range input {
		result[key] = value
	}
	return result
}
