package factingestion

import (
	"context"
	"fmt"
	"sync"
)

type CandidateLedger interface {
	Save(ctx context.Context, entry CandidateLedgerEntry) error
	Get(ctx context.Context, candidateID string) (CandidateLedgerEntry, error)
	ListByHandoff(ctx context.Context, handoffID string) ([]CandidateLedgerEntry, error)
}

type EvaluationTraceStore interface {
	Save(ctx context.Context, trace EvaluationTrace) error
	ListByHandoff(ctx context.Context, handoffID string) ([]EvaluationTrace, error)
}

type ReviewQueue interface {
	Enqueue(ctx context.Context, task ReviewTask) error
}

type RelationStore interface {
	Upsert(ctx context.Context, rel RelationInstance) error
	Get(ctx context.Context, relationID string) (RelationInstance, error)
}

type ObservationStore interface {
	Append(ctx context.Context, obs FieldObservation, policy FieldPolicy) error
	ListByEntity(ctx context.Context, entityID, fieldPath string) ([]FieldObservation, error)
}

type MemoryCandidateLedger struct {
	mu        sync.RWMutex
	entries   map[string]CandidateLedgerEntry
	byHandoff map[string][]string
}

func NewMemoryCandidateLedger() *MemoryCandidateLedger {
	return &MemoryCandidateLedger{entries: map[string]CandidateLedgerEntry{}, byHandoff: map[string][]string{}}
}

func (s *MemoryCandidateLedger) Save(_ context.Context, entry CandidateLedgerEntry) error {
	if entry.CandidateID == "" {
		return fmt.Errorf("candidate_id is required")
	}
	if entry.HandoffID == "" {
		return fmt.Errorf("handoff_id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.entries[entry.CandidateID]; !exists {
		s.byHandoff[entry.HandoffID] = append(s.byHandoff[entry.HandoffID], entry.CandidateID)
	}
	s.entries[entry.CandidateID] = entry
	return nil
}

func (s *MemoryCandidateLedger) Get(_ context.Context, candidateID string) (CandidateLedgerEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[candidateID]
	if !ok {
		return CandidateLedgerEntry{}, fmt.Errorf("candidate ledger entry not found: %s", candidateID)
	}
	return entry, nil
}

func (s *MemoryCandidateLedger) ListByHandoff(_ context.Context, handoffID string) ([]CandidateLedgerEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.byHandoff[handoffID]
	out := make([]CandidateLedgerEntry, 0, len(ids))
	for _, id := range ids {
		out = append(out, s.entries[id])
	}
	return out, nil
}

type MemoryEvaluationTraceStore struct {
	mu        sync.RWMutex
	byHandoff map[string][]EvaluationTrace
}

func NewMemoryEvaluationTraceStore() *MemoryEvaluationTraceStore {
	return &MemoryEvaluationTraceStore{byHandoff: map[string][]EvaluationTrace{}}
}

func (s *MemoryEvaluationTraceStore) Save(_ context.Context, trace EvaluationTrace) error {
	if trace.TraceID == "" {
		return fmt.Errorf("trace_id is required")
	}
	if trace.HandoffID == "" {
		return fmt.Errorf("handoff_id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byHandoff[trace.HandoffID] = append(s.byHandoff[trace.HandoffID], trace)
	return nil
}

func (s *MemoryEvaluationTraceStore) ListByHandoff(_ context.Context, handoffID string) ([]EvaluationTrace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]EvaluationTrace(nil), s.byHandoff[handoffID]...), nil
}

type MemoryReviewQueue struct {
	mu    sync.RWMutex
	Tasks []ReviewTask
}

func NewMemoryReviewQueue() *MemoryReviewQueue {
	return &MemoryReviewQueue{}
}

func (q *MemoryReviewQueue) Enqueue(_ context.Context, task ReviewTask) error {
	if task.TaskID == "" {
		return fmt.Errorf("review task_id is required")
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Tasks = append(q.Tasks, task)
	return nil
}

type MemoryObservationStore struct {
	mu    sync.RWMutex
	byKey map[string][]FieldObservation
}

func NewMemoryObservationStore() *MemoryObservationStore {
	return &MemoryObservationStore{byKey: map[string][]FieldObservation{}}
}

func (s *MemoryObservationStore) Append(_ context.Context, obs FieldObservation, policy FieldPolicy) error {
	if obs.EntityID == "" {
		return fmt.Errorf("entity_id is required")
	}
	if obs.FieldPath == "" {
		return fmt.Errorf("field_path is required")
	}
	if policy.MaxObservations <= 0 {
		policy.MaxObservations = 5
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := observationKey(obs.EntityID, obs.FieldPath)
	items := s.byKey[key]
	for i, existing := range items {
		if existing.SourceID == obs.SourceID {
			items[i] = obs
			s.byKey[key] = items
			return nil
		}
	}
	items = append(items, obs)
	for len(items) > policy.MaxObservations {
		remove := 0
		for i := 1; i < len(items); i++ {
			if items[i].TrustScore < items[remove].TrustScore || items[i].TrustScore == items[remove].TrustScore && items[i].CreatedAt.Before(items[remove].CreatedAt) {
				remove = i
			}
		}
		items = append(items[:remove], items[remove+1:]...)
	}
	s.byKey[key] = items
	return nil
}

func (s *MemoryObservationStore) ListByEntity(_ context.Context, entityID, fieldPath string) ([]FieldObservation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]FieldObservation(nil), s.byKey[observationKey(entityID, fieldPath)]...), nil
}

func observationKey(entityID, fieldPath string) string {
	return entityID + "\x00" + fieldPath
}

type MemoryRelationStore struct {
	mu        sync.RWMutex
	relations map[string]RelationInstance
}

func NewMemoryRelationStore() *MemoryRelationStore {
	return &MemoryRelationStore{relations: map[string]RelationInstance{}}
}

func (s *MemoryRelationStore) Upsert(_ context.Context, rel RelationInstance) error {
	if rel.InstanceID == "" {
		return fmt.Errorf("relation instance_id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.relations[rel.InstanceID] = cloneRelation(rel)
	return nil
}

func (s *MemoryRelationStore) Get(_ context.Context, relationID string) (RelationInstance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rel, ok := s.relations[relationID]
	if !ok {
		return RelationInstance{}, fmt.Errorf("relation instance not found: %s", relationID)
	}
	return cloneRelation(rel), nil
}

func cloneRelation(rel RelationInstance) RelationInstance {
	if rel.Props != nil {
		props := make(map[string]any, len(rel.Props))
		for k, v := range rel.Props {
			props[k] = v
		}
		rel.Props = props
	}
	return rel
}
