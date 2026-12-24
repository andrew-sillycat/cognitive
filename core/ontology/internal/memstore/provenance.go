package memstore

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
)

// ProvenanceStore 内存实现
type ProvenanceStore struct {
	mu          sync.RWMutex
	provenances []*provenance.Provenance
	mutations   []*provenance.Mutation
	nextID      atomic.Int64
}

func NewProvenanceStore() *ProvenanceStore {
	return &ProvenanceStore{}
}

func (s *ProvenanceStore) Record(_ context.Context, p *provenance.Provenance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = s.nextID.Add(1)
	s.provenances = append(s.provenances, p)
	return nil
}

func (s *ProvenanceStore) RecordMutation(_ context.Context, m *provenance.Mutation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m.ID = s.nextID.Add(1)
	s.mutations = append(s.mutations, m)
	return nil
}

func (s *ProvenanceStore) GetByEntity(_ context.Context, entityID string) ([]*provenance.Provenance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*provenance.Provenance
	for _, p := range s.provenances {
		if p.EntityID == entityID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (s *ProvenanceStore) GetByProperty(_ context.Context, entityID, propertyName string) (*provenance.Provenance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.provenances {
		if p.EntityID == entityID && p.PropertyName == propertyName {
			return p, nil
		}
	}
	return nil, nil
}

func (s *ProvenanceStore) ListMutations(_ context.Context, provenanceID int64) ([]*provenance.Mutation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*provenance.Mutation
	for _, m := range s.mutations {
		if m.ProvenanceID == provenanceID {
			result = append(result, m)
		}
	}
	return result, nil
}
