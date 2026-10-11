package trace

import (
	"context"
	"sort"
	"sync"
)

// RuleTrace 是一次 Logic/Action 运行中单条规则的可回放留痕。
// 它属于 AIP 运行态，不是 ontology schema 声明。
type RuleTrace struct {
	TraceID         string            `json:"trace_id"`
	RuleID          string            `json:"rule_id"`
	RuleName        string            `json:"rule_name"`
	CapabilityID    string            `json:"capability_id"`
	CapabilityRunID string            `json:"capability_run_id"`
	Matched         bool              `json:"matched"`
	Status          string            `json:"status"`
	ResolutionKind  string            `json:"resolution_kind"`
	Reason          string            `json:"reason,omitempty"`
	Reads           []string          `json:"reads,omitempty"`
	ReadValues      map[string]string `json:"read_values,omitempty"`
	WrittenValues   map[string]string `json:"written_values,omitempty"`
	ActionRef       string            `json:"action_ref,omitempty"`
	EvidenceRefs    []string          `json:"evidence_refs,omitempty"`
	Priority        int               `json:"priority"`
	Strength        string            `json:"strength"`
	Confidence      float64           `json:"confidence"`
	OverriddenBy    string            `json:"overridden_by,omitempty"`
	ReviewFlags     []string          `json:"review_flags,omitempty"`
	OccurredAt      string            `json:"occurred_at"`
}

const (
	RuleTraceMatched   = "matched"
	RuleTraceUnmatched = "unmatched"
	RuleTraceReview    = "review"
	RuleTraceSkipped   = "skipped"
)

// RuleTraceStore 持久化一次运行的规则链。
type RuleTraceStore interface {
	Append(ctx context.Context, traces []RuleTrace) error
	ListByRun(ctx context.Context, capabilityRunID string) ([]RuleTrace, error)
	Get(ctx context.Context, traceID string) (*RuleTrace, error)
}

// MemRuleTraceStore 是开发和评测用的内存实现。
type MemRuleTraceStore struct {
	mu    sync.RWMutex
	byID  map[string]RuleTrace
	byRun map[string][]string
}

func NewMemRuleTraceStore() *MemRuleTraceStore {
	return &MemRuleTraceStore{byID: make(map[string]RuleTrace), byRun: make(map[string][]string)}
}

func (s *MemRuleTraceStore) Append(_ context.Context, traces []RuleTrace) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range traces {
		s.byID[t.TraceID] = t
		s.byRun[t.CapabilityRunID] = append(s.byRun[t.CapabilityRunID], t.TraceID)
	}
	return nil
}

func (s *MemRuleTraceStore) ListByRun(_ context.Context, capabilityRunID string) ([]RuleTrace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := s.byRun[capabilityRunID]
	out := make([]RuleTrace, 0, len(ids))
	for _, id := range ids {
		out = append(out, s.byID[id])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].OccurredAt < out[j].OccurredAt })
	return out, nil
}

func (s *MemRuleTraceStore) Get(_ context.Context, traceID string) (*RuleTrace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.byID[traceID]
	if !ok {
		return nil, nil
	}
	return &t, nil
}
