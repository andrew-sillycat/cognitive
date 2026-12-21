package supabase

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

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

type ActionEffectRow struct {
	EffectType string `json:"effect_type"`
	Target     string `json:"target"`
	Expression string `json:"expression,omitempty"`
}

type RuleTraceStore struct {
	db *sql.DB
}

func NewRuleTraceStore(db *sql.DB) *RuleTraceStore {
	return &RuleTraceStore{db: db}
}

func (s *RuleTraceStore) Append(ctx context.Context, traces []RuleTraceRow) error {
	if len(traces) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, sqlutil.RebindPostgres(
		`INSERT INTO rule_trace (trace_id,rule_id,rule_name,capability_id,capability_run_id,matched,status,resolution_kind,reason,"reads",read_values,written_values,action_ref,evidence_refs,priority,strength,confidence,overridden_by,review_flags,occurred_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`))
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

func (s *RuleTraceStore) ListByRun(ctx context.Context, capabilityRunID string) ([]RuleTraceRow, error) {
	rows, err := pgQuery(ctx, s.db,
		`SELECT trace_id,rule_id,rule_name,capability_id,capability_run_id,matched,status,resolution_kind,COALESCE(reason,''),"reads",read_values,written_values,action_ref,evidence_refs,priority,strength,confidence,overridden_by,review_flags,occurred_at FROM rule_trace WHERE capability_run_id=? ORDER BY occurred_at ASC`,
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
		_ = json.Unmarshal(reads, &t.Reads)
		_ = json.Unmarshal(readVals, &t.ReadValues)
		_ = json.Unmarshal(writtenVals, &t.WrittenValues)
		_ = json.Unmarshal(evidence, &t.EvidenceRefs)
		_ = json.Unmarshal(reviewFlags, &t.ReviewFlags)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *RuleTraceStore) Get(ctx context.Context, traceID string) (*RuleTraceRow, error) {
	row := pgQueryRow(ctx, s.db,
		`SELECT trace_id,rule_id,rule_name,capability_id,capability_run_id,matched,status,resolution_kind,COALESCE(reason,''),"reads",read_values,written_values,action_ref,evidence_refs,priority,strength,confidence,overridden_by,review_flags,occurred_at FROM rule_trace WHERE trace_id=?`,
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
	_ = json.Unmarshal(reads, &t.Reads)
	_ = json.Unmarshal(readVals, &t.ReadValues)
	_ = json.Unmarshal(writtenVals, &t.WrittenValues)
	_ = json.Unmarshal(evidence, &t.EvidenceRefs)
	_ = json.Unmarshal(reviewFlags, &t.ReviewFlags)
	return &t, nil
}

type ActionLogStore struct {
	db *sql.DB
}

func NewActionLogStore(db *sql.DB) *ActionLogStore {
	return &ActionLogStore{db: db}
}

func (s *ActionLogStore) Append(ctx context.Context, logs []ActionLogRow) error {
	if len(logs) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, sqlutil.RebindPostgres(
		`INSERT INTO action_log (log_id,action_id,action_name,capability_id,capability_run_id,triggered_by_rule,status,verdict,reason,approver,effects_intent,evidence_refs,occurred_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`))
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

func (s *ActionLogStore) ListByRun(ctx context.Context, capabilityRunID string) ([]ActionLogRow, error) {
	rows, err := pgQuery(ctx, s.db,
		`SELECT log_id,action_id,action_name,capability_id,capability_run_id,triggered_by_rule,status,verdict,COALESCE(reason,''),approver,effects_intent,evidence_refs,occurred_at FROM action_log WHERE capability_run_id=? ORDER BY occurred_at ASC`,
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
		_ = json.Unmarshal(effects, &l.EffectsIntent)
		_ = json.Unmarshal(evidence, &l.EvidenceRefs)
		out = append(out, l)
	}
	return out, rows.Err()
}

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
