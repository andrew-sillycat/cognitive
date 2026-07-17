package refinement

import "fmt"

type Store interface {
	Save(flow Flow) error
	Get(id string) (Flow, error)
}

type MemoryStore struct {
	flows map[string]Flow
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{flows: map[string]Flow{}}
}

func (s *MemoryStore) Save(flow Flow) error {
	if flow.ID == "" {
		return fmt.Errorf("flow id is required")
	}
	s.flows[flow.ID] = cloneFlow(flow)
	return nil
}

func (s *MemoryStore) Get(id string) (Flow, error) {
	flow, ok := s.flows[id]
	if !ok {
		return Flow{}, fmt.Errorf("refinement flow not found: %s", id)
	}
	return cloneFlow(flow), nil
}

func cloneFlow(flow Flow) Flow {
	if flow.Plan != nil {
		plan := *flow.Plan
		plan.AffectedQueries = append([]string(nil), flow.Plan.AffectedQueries...)
		flow.Plan = &plan
	}
	flow.OntologyReviews = append([]OntologyReview(nil), flow.OntologyReviews...)
	flow.CollectionTasks = append([]CollectionTask(nil), flow.CollectionTasks...)
	flow.DataReviews = append([]DataReview(nil), flow.DataReviews...)
	flow.Transitions = append([]Transition(nil), flow.Transitions...)
	return flow
}
