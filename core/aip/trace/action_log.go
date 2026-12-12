package trace

import (
	"context"
	"sort"
	"sync"
)

// ActionLog records the gate decision and declared effect intent for one
// action. It does not claim that an external tool has already executed.
type ActionLog struct {
	LogID           string         `json:"log_id"`
	ActionID        string         `json:"action_id"`
	ActionName      string         `json:"action_name"`
	CapabilityID    string         `json:"capability_id"`
	CapabilityRunID string         `json:"capability_run_id"`
	TriggeredByRule string         `json:"triggered_by_rule,omitempty"`
	Status          string         `json:"status"`
	Verdict         string         `json:"verdict"`
	Reason          string         `json:"reason,omitempty"`
	Approver        string         `json:"approver,omitempty"`
	EffectsIntent   []ActionEffect `json:"effects_intent,omitempty"`
	EvidenceRefs    []string       `json:"evidence_refs,omitempty"`
	OccurredAt      string         `json:"occurred_at"`
}

type ActionEffect struct {
	EffectType string `json:"effect_type"`
	Target     string `json:"target"`
	Expression string `json:"expression,omitempty"`
}

const (
	ActionIntentRecorded = "intent_recorded"
	ActionGated          = "gated"
	ActionSkipped        = "skipped"
)

type ActionLogStore interface {
	Append(ctx context.Context, logs []ActionLog) error
	ListByRun(ctx context.Context, capabilityRunID string) ([]ActionLog, error)
}

type MemActionLogStore struct {
	mu    sync.RWMutex
	byID  map[string]ActionLog
	byRun map[string][]string
}

func NewMemActionLogStore() *MemActionLogStore {
	return &MemActionLogStore{byID: make(map[string]ActionLog), byRun: make(map[string][]string)}
}

func (s *MemActionLogStore) Append(_ context.Context, logs []ActionLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range logs {
		s.byID[l.LogID] = l
		s.byRun[l.CapabilityRunID] = append(s.byRun[l.CapabilityRunID], l.LogID)
	}
	return nil
}

func (s *MemActionLogStore) ListByRun(_ context.Context, capabilityRunID string) ([]ActionLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.byRun[capabilityRunID]
	out := make([]ActionLog, 0, len(ids))
	for _, id := range ids {
		out = append(out, s.byID[id])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].OccurredAt < out[j].OccurredAt })
	return out, nil
}
