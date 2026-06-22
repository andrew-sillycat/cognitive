package main

import (
	"context"

	"dintal.io/harvest/cognitive"
	mysqlstore "dintal.io/ontology/store/mysql"
)

// 运行时留痕的 cmd 适配器（T-020 Phase 2）：把 cognitive.RuleTrace/ActionLog 与 ontology
// mysqlstore 的 row 类型互译，满足 cognitive.RuleTraceStore / ActionLogStore 接口。
// harvest 不直接持有 *sql.DB；DB 归 ontology store 管，cmd 只做装配 + 翻译（照 timeline_store.go）。

// --- RuleTraceStore 适配 ---

type ruleTraceStoreAdapter struct {
	store *mysqlstore.RuleTraceStore
}

func (a ruleTraceStoreAdapter) Append(ctx context.Context, traces []cognitive.RuleTrace) error {
	rows := make([]mysqlstore.RuleTraceRow, 0, len(traces))
	for _, t := range traces {
		rows = append(rows, mysqlstore.RuleTraceRow{
			TraceID:         t.TraceID,
			RuleID:          t.RuleID,
			RuleName:        t.RuleName,
			CapabilityID:    t.CapabilityID,
			CapabilityRunID: t.CapabilityRunID,
			Matched:         t.Matched,
			Status:          t.Status,
			ResolutionKind:  t.ResolutionKind,
			Reason:          t.Reason,
			Reads:           t.Reads,
			ReadValues:      t.ReadValues,
			WrittenValues:   t.WrittenValues,
			ActionRef:       t.ActionRef,
			EvidenceRefs:    t.EvidenceRefs,
			Priority:        t.Priority,
			Strength:        t.Strength,
			Confidence:      t.Confidence,
			OverriddenBy:    t.OverriddenBy,
			ReviewFlags:     t.ReviewFlags,
			OccurredAt:      t.OccurredAt,
		})
	}
	return a.store.Append(ctx, rows)
}

func (a ruleTraceStoreAdapter) ListByRun(ctx context.Context, capabilityRunID string) ([]cognitive.RuleTrace, error) {
	rows, err := a.store.ListByRun(ctx, capabilityRunID)
	if err != nil {
		return nil, err
	}
	out := make([]cognitive.RuleTrace, 0, len(rows))
	for _, r := range rows {
		out = append(out, ruleTraceFromRow(r))
	}
	return out, nil
}

func (a ruleTraceStoreAdapter) Get(ctx context.Context, traceID string) (*cognitive.RuleTrace, error) {
	r, err := a.store.Get(ctx, traceID)
	if err != nil || r == nil {
		return nil, err
	}
	t := ruleTraceFromRow(*r)
	return &t, nil
}

func ruleTraceFromRow(r mysqlstore.RuleTraceRow) cognitive.RuleTrace {
	return cognitive.RuleTrace{
		TraceID:         r.TraceID,
		RuleID:          r.RuleID,
		RuleName:        r.RuleName,
		CapabilityID:    r.CapabilityID,
		CapabilityRunID: r.CapabilityRunID,
		Matched:         r.Matched,
		Status:          r.Status,
		ResolutionKind:  r.ResolutionKind,
		Reason:          r.Reason,
		Reads:           r.Reads,
		ReadValues:      r.ReadValues,
		WrittenValues:   r.WrittenValues,
		ActionRef:       r.ActionRef,
		EvidenceRefs:    r.EvidenceRefs,
		Priority:        r.Priority,
		Strength:        r.Strength,
		Confidence:      r.Confidence,
		OverriddenBy:    r.OverriddenBy,
		ReviewFlags:     r.ReviewFlags,
		OccurredAt:      r.OccurredAt,
	}
}

// --- ActionLogStore 适配 ---

type actionLogStoreAdapter struct {
	store *mysqlstore.ActionLogStore
}

func (a actionLogStoreAdapter) Append(ctx context.Context, logs []cognitive.ActionLog) error {
	rows := make([]mysqlstore.ActionLogRow, 0, len(logs))
	for _, l := range logs {
		effects := make([]mysqlstore.ActionEffectRow, 0, len(l.EffectsIntent))
		for _, e := range l.EffectsIntent {
			effects = append(effects, mysqlstore.ActionEffectRow{
				EffectType: e.EffectType, Target: e.Target, Expression: e.Expression,
			})
		}
		rows = append(rows, mysqlstore.ActionLogRow{
			LogID:           l.LogID,
			ActionID:        l.ActionID,
			ActionName:      l.ActionName,
			CapabilityID:    l.CapabilityID,
			CapabilityRunID: l.CapabilityRunID,
			TriggeredByRule: l.TriggeredByRule,
			Status:          l.Status,
			Verdict:         l.Verdict,
			Reason:          l.Reason,
			Approver:        l.Approver,
			EffectsIntent:   effects,
			EvidenceRefs:    l.EvidenceRefs,
			OccurredAt:      l.OccurredAt,
		})
	}
	return a.store.Append(ctx, rows)
}

func (a actionLogStoreAdapter) ListByRun(ctx context.Context, capabilityRunID string) ([]cognitive.ActionLog, error) {
	rows, err := a.store.ListByRun(ctx, capabilityRunID)
	if err != nil {
		return nil, err
	}
	out := make([]cognitive.ActionLog, 0, len(rows))
	for _, r := range rows {
		effects := make([]cognitive.ActionEffect, 0, len(r.EffectsIntent))
		for _, e := range r.EffectsIntent {
			effects = append(effects, cognitive.ActionEffect{
				EffectType: e.EffectType, Target: e.Target, Expression: e.Expression,
			})
		}
		out = append(out, cognitive.ActionLog{
			LogID:           r.LogID,
			ActionID:        r.ActionID,
			ActionName:      r.ActionName,
			CapabilityID:    r.CapabilityID,
			CapabilityRunID: r.CapabilityRunID,
			TriggeredByRule: r.TriggeredByRule,
			Status:          r.Status,
			Verdict:         r.Verdict,
			Reason:          r.Reason,
			Approver:        r.Approver,
			EffectsIntent:   effects,
			EvidenceRefs:    r.EvidenceRefs,
			OccurredAt:      r.OccurredAt,
		})
	}
	return out, nil
}
