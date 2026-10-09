package cognitive

import (
	"context"
	"sort"
	"sync"
)

// RuleTrace 一条规则在一次能力运行中的执行留痕（运行时产物，非 schema 声明）。
//
// 它是「推理追溯」的最小持久化单元：每次 LogicEngine.Execute 对 rule_set 里的每条规则
// 产出一条 RuleTrace，按 capability_run_id 串成一次完整执行的规则链。和设计态的
// CapabilityTrace（dry-run，不落库）区分：RuleTrace 是真实运行落库的留痕。
//
// 对应元模型 LogicTraceDef（声明「要不要留痕、进不进 timeline」），RuleTrace 是其运行实例。
type RuleTrace struct {
	TraceID         string            `json:"trace_id"`
	RuleID          string            `json:"rule_id"`
	RuleName        string            `json:"rule_name"`
	CapabilityID    string            `json:"capability_id"`
	CapabilityRunID string            `json:"capability_run_id"`
	Matched         bool              `json:"matched"`
	Status          string            `json:"status"`          // matched/unmatched/review/skipped
	ResolutionKind  string            `json:"resolution_kind"` // deterministic/reasoning/hybrid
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

// RuleTrace.Status 常量。
const (
	RuleTraceMatched   = "matched"
	RuleTraceUnmatched = "unmatched"
	// RuleTraceReview 不可自动裁定 —— 证据不足、触及 review_when、或谓词需语义能力。
	// 区别于 skipped(规则未定义/评估出错，压根没跑)：review 是跑了但拒绝下结论。
	RuleTraceReview  = "review"
	RuleTraceSkipped = "skipped"
)

// RuleTraceStore 规则执行留痕的读写接口。
// 写入由 LogicEngine 负责；读取供溯源视图按 run 拉取规则链。
type RuleTraceStore interface {
	// Append 追加一批留痕（一次 Execute 产出的全部 RuleTrace）。
	Append(ctx context.Context, traces []RuleTrace) error
	// ListByRun 按 capability_run_id 取该次运行的全部留痕，按 OccurredAt 升序。
	ListByRun(ctx context.Context, capabilityRunID string) ([]RuleTrace, error)
	// Get 按 trace_id 取单条留痕，不存在返回 nil。
	Get(ctx context.Context, traceID string) (*RuleTrace, error)
}

// MemRuleTraceStore 内存留痕存储（Phase 1 开发用，Phase 2 由 MySQL 实现替换）。
type MemRuleTraceStore struct {
	mu    sync.RWMutex
	byID  map[string]RuleTrace
	byRun map[string][]string // capability_run_id → trace_id 列表（保序）
}

func NewMemRuleTraceStore() *MemRuleTraceStore {
	return &MemRuleTraceStore{
		byID:  make(map[string]RuleTrace),
		byRun: make(map[string][]string),
	}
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
