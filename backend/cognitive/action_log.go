package cognitive

import (
	"context"
	"sort"
	"sync"
)

// ActionLog 一个动作在一次能力运行中的执行留痕（运行时产物）。
//
// 边界（CLAUDE.md）：ActionDef 只表达本体语义下的「改进意图」；Skill 运行时 / prompt /
// tool chain / model routing 归 DinTalClaw 外部 runtime。harvest 也不直接写库。所以
// ActionLog 如实记录引擎这一层真正做了什么：动作被门禁裁决成什么、声明态 effect 意图是什么，
// 而不是伪装「已经执行完了 LLM 动作 / 已经把 effect 写回了事实存储」。
//
// status 语义：
//
//	intent_recorded —— 门禁放行，动作意图(含声明 effects)已记录，待 DinTalClaw runtime 执行 skill。
//	gated           —— 被 ActionGate 拦下(hard_block/approval_required/precondition_unmet)，未执行。
//	skipped         —— 动作未在模型中定义等，跳过。
type ActionLog struct {
	LogID           string         `json:"log_id"`
	ActionID        string         `json:"action_id"`
	ActionName      string         `json:"action_name"`
	CapabilityID    string         `json:"capability_id"`
	CapabilityRunID string         `json:"capability_run_id"`
	TriggeredByRule string         `json:"triggered_by_rule,omitempty"` // 触发此动作的命中规则 ID
	Status          string         `json:"status"`                      // intent_recorded/gated/skipped
	Verdict         string         `json:"verdict"`                     // 来自 ActionGate: allowed/hard_block/...
	Reason          string         `json:"reason,omitempty"`
	Approver        string         `json:"approver,omitempty"`
	EffectsIntent   []ActionEffect `json:"effects_intent,omitempty"` // 声明态 effect 意图（不代表已落库）
	EvidenceRefs    []string       `json:"evidence_refs,omitempty"`
	OccurredAt      string         `json:"occurred_at"`
}

// ActionEffect 一条声明态 effect 意图（从 ActionDef.Effects 投影，运行时未执行）。
type ActionEffect struct {
	EffectType string `json:"effect_type"`
	Target     string `json:"target"`
	Expression string `json:"expression,omitempty"`
}

// ActionLog.Status 常量。
const (
	ActionIntentRecorded = "intent_recorded"
	ActionGated          = "gated"
	ActionSkipped        = "skipped"
)

// ActionLogStore 动作执行留痕的读写接口。
type ActionLogStore interface {
	// Append 追加一批留痕（一次能力执行触发的全部动作）。
	Append(ctx context.Context, logs []ActionLog) error
	// ListByRun 按 capability_run_id 取该次运行的全部动作留痕，按 OccurredAt 升序。
	ListByRun(ctx context.Context, capabilityRunID string) ([]ActionLog, error)
}

// MemActionLogStore 内存动作留痕存储（Phase 1/2 开发用）。
type MemActionLogStore struct {
	mu    sync.RWMutex
	byID  map[string]ActionLog
	byRun map[string][]string // capability_run_id → log_id 列表（保序）
}

func NewMemActionLogStore() *MemActionLogStore {
	return &MemActionLogStore{
		byID:  make(map[string]ActionLog),
		byRun: make(map[string][]string),
	}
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
