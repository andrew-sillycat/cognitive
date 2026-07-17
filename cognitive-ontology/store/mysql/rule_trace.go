package mysql

import (
	"context"
	"database/sql"
	"encoding/json"
)

// 运行时执行留痕存储（T-020 Phase 2）：rule_trace + action_log。
//
// 边界：ontology 不能 import harvest，所以这里用自有 row 类型（RuleTraceRow / ActionLogRow），
// 由 cmd 层的薄适配器在 cognitive.RuleTrace/ActionLog 与这些 row 之间翻译（照 EventStore 模式）。
// JSON 列统一用 []byte 编解码，nil map/slice 存 NULL。

// RuleTraceRow rule_trace 表一行（与 cognitive.RuleTrace 字段对应，但不依赖 harvest）。
type RuleTraceRow struct {
	TraceID         string
	RuleID          string
	RuleName        string
	CapabilityID    string
	CapabilityRunID string
	Matched         bool
	Status          string
	ResolutionKind  string
	Reason          string
	Reads           []string
	ReadValues      map[string]string
	WrittenValues   map[string]string
	ActionRef       string
	EvidenceRefs    []string
	Priority        int
	Strength        string
	Confidence      float64
	OverriddenBy    string
	ReviewFlags     []string
	OccurredAt      string
}

// ActionLogRow action_log 表一行。
type ActionLogRow struct {
	LogID           string
	ActionID        string
	ActionName      string
	CapabilityID    string
	CapabilityRunID string
	TriggeredByRule string
	Status          string
	Verdict         string
	Reason          string
	Approver        string
	EffectsIntent   []ActionEffectRow
	EvidenceRefs    []string
	OccurredAt      string
}

// ActionEffectRow 声明态 effect 意图（嵌 action_log.effects_intent JSON）。
type ActionEffectRow struct {
	EffectType string `json:"effect_type"`
	Target     string `json:"target"`
	Expression string `json:"expression,omitempty"`
}

// RuleTraceStore rule_trace 表读写。
type RuleTraceStore struct {
	db *sql.DB
}

func NewRuleTraceStore(db *sql.DB) *RuleTraceStore {
	return &RuleTraceStore{db: db}
}

// Append 批量追加规则留痕（一次执行的全部）。
func (s *RuleTraceStore) Append(ctx context.Context, traces []RuleTraceRow) error {
	if len(traces) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck — 提交成功后 rollback 为 no-op
	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO rule_trace (trace_id,rule_id,rule_name,capability_id,capability_run_id,matched,status,resolution_kind,reason,`+"`reads`"+`,read_values,written_values,action_ref,evidence_refs,priority,strength,confidence,overridden_by,review_flags,occurred_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, t := range traces {
		if _, err := stmt.ExecContext(ctx,
			t.TraceID, t.RuleID, t.RuleName, t.CapabilityID, t.CapabilityRunID,
			t.Matched, t.Status, t.ResolutionKind, t.Reason,
			marshalJSON(t.Reads), marshalJSON(t.ReadValues), marshalJSON(t.WrittenValues),
			t.ActionRef, marshalJSON(t.EvidenceRefs),
			t.Priority, t.Strength, t.Confidence, t.OverriddenBy, marshalJSON(t.ReviewFlags),
			t.OccurredAt,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListByRun 按 capability_run_id 取规则链，occurred_at 升序。
func (s *RuleTraceStore) ListByRun(ctx context.Context, capabilityRunID string) ([]RuleTraceRow, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT trace_id,rule_id,rule_name,capability_id,capability_run_id,matched,status,resolution_kind,reason,`+"`reads`"+`,read_values,written_values,action_ref,evidence_refs,priority,strength,confidence,overridden_by,review_flags,occurred_at FROM rule_trace WHERE capability_run_id=? ORDER BY occurred_at ASC`,
		capabilityRunID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RuleTraceRow
	for rows.Next() {
		var t RuleTraceRow
		var reads, readVals, writtenVals, evidence, reviewFlags []byte
		if err := rows.Scan(
			&t.TraceID, &t.RuleID, &t.RuleName, &t.CapabilityID, &t.CapabilityRunID,
			&t.Matched, &t.Status, &t.ResolutionKind, &t.Reason,
			&reads, &readVals, &writtenVals, &t.ActionRef, &evidence,
			&t.Priority, &t.Strength, &t.Confidence, &t.OverriddenBy, &reviewFlags,
			&t.OccurredAt,
		); err != nil {
			return nil, err
		}
		json.Unmarshal(reads, &t.Reads)
		json.Unmarshal(readVals, &t.ReadValues)
		json.Unmarshal(writtenVals, &t.WrittenValues)
		json.Unmarshal(evidence, &t.EvidenceRefs)
		json.Unmarshal(reviewFlags, &t.ReviewFlags)
		out = append(out, t)
	}
	return out, rows.Err()
}

// Get 按 trace_id 取单条，不存在返回 nil。
func (s *RuleTraceStore) Get(ctx context.Context, traceID string) (*RuleTraceRow, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT trace_id,rule_id,rule_name,capability_id,capability_run_id,matched,status,resolution_kind,reason,`+"`reads`"+`,read_values,written_values,action_ref,evidence_refs,priority,strength,confidence,overridden_by,review_flags,occurred_at FROM rule_trace WHERE trace_id=?`,
		traceID)
	var t RuleTraceRow
	var reads, readVals, writtenVals, evidence, reviewFlags []byte
	if err := row.Scan(
		&t.TraceID, &t.RuleID, &t.RuleName, &t.CapabilityID, &t.CapabilityRunID,
		&t.Matched, &t.Status, &t.ResolutionKind, &t.Reason,
		&reads, &readVals, &writtenVals, &t.ActionRef, &evidence,
		&t.Priority, &t.Strength, &t.Confidence, &t.OverriddenBy, &reviewFlags,
		&t.OccurredAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	json.Unmarshal(reads, &t.Reads)
	json.Unmarshal(readVals, &t.ReadValues)
	json.Unmarshal(writtenVals, &t.WrittenValues)
	json.Unmarshal(evidence, &t.EvidenceRefs)
	json.Unmarshal(reviewFlags, &t.ReviewFlags)
	return &t, nil
}

// ActionLogStore action_log 表读写。
type ActionLogStore struct {
	db *sql.DB
}

func NewActionLogStore(db *sql.DB) *ActionLogStore {
	return &ActionLogStore{db: db}
}

// Append 批量追加动作留痕。
func (s *ActionLogStore) Append(ctx context.Context, logs []ActionLogRow) error {
	if len(logs) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO action_log (log_id,action_id,action_name,capability_id,capability_run_id,triggered_by_rule,status,verdict,reason,approver,effects_intent,evidence_refs,occurred_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, l := range logs {
		if _, err := stmt.ExecContext(ctx,
			l.LogID, l.ActionID, l.ActionName, l.CapabilityID, l.CapabilityRunID,
			l.TriggeredByRule, l.Status, l.Verdict, l.Reason, l.Approver,
			marshalJSON(l.EffectsIntent), marshalJSON(l.EvidenceRefs), l.OccurredAt,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListByRun 按 capability_run_id 取动作链，occurred_at 升序。
func (s *ActionLogStore) ListByRun(ctx context.Context, capabilityRunID string) ([]ActionLogRow, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT log_id,action_id,action_name,capability_id,capability_run_id,triggered_by_rule,status,verdict,reason,approver,effects_intent,evidence_refs,occurred_at FROM action_log WHERE capability_run_id=? ORDER BY occurred_at ASC`,
		capabilityRunID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActionLogRow
	for rows.Next() {
		var l ActionLogRow
		var effects, evidence []byte
		if err := rows.Scan(
			&l.LogID, &l.ActionID, &l.ActionName, &l.CapabilityID, &l.CapabilityRunID,
			&l.TriggeredByRule, &l.Status, &l.Verdict, &l.Reason, &l.Approver,
			&effects, &evidence, &l.OccurredAt,
		); err != nil {
			return nil, err
		}
		json.Unmarshal(effects, &l.EffectsIntent)
		json.Unmarshal(evidence, &l.EvidenceRefs)
		out = append(out, l)
	}
	return out, rows.Err()
}

// marshalJSON 把任意值编成 JSON []byte；nil / 空容器存 NULL（让列保持可空）。
func marshalJSON(v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case []string:
		if len(val) == 0 {
			return nil
		}
	case map[string]string:
		if len(val) == 0 {
			return nil
		}
	case map[string]any:
		if len(val) == 0 {
			return nil
		}
	case []ActionEffectRow:
		if len(val) == 0 {
			return nil
		}
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}
