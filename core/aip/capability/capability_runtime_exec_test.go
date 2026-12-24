package capability

import (
	"context"
	"testing"

	"dintal.io/harvest/aip/logic"
	"dintal.io/harvest/aip/trace"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// runtimeModel 在 logicEngineModel 基础上加 activation（可被事件路由）+ ActionDef + action_contracts。
func runtimeModel() *schema.OntologyModel {
	m := logicEngineModel()
	cap := &m.LegacyScenarioPolicies[0]
	cap.Activation = schema.CapActivationDef{
		TriggerEvent:    "document_received",
		RoutingPriority: 10,
		Conditions: []schema.CapCondition{
			{Entity: "Task"},
		},
	}
	// 两条规则的 action_ref：action_plan_route 放行，action_match_responsibility 硬阻断。
	cap.Actions = []schema.CapActionContract{
		{Action: "action_plan_route", Verdict: schema.VerdictAllowed},
		{Action: "action_match_responsibility", Verdict: schema.VerdictHardBlock, Reason: "未确认承办主体前禁止匹配"},
	}
	m.Actions = []schema.ActionDef{
		{
			ID:   "action_plan_route",
			Name: "规划路由",
			Effects: []schema.ActionEffectDef{
				{EffectType: "set", Target: "RoutingPlan.departments", Expression: "matched_departments"},
			},
		},
		{ID: "action_match_responsibility", Name: "匹配责任"},
	}
	return m
}

func runtimeEvent() CapabilityEvent {
	return CapabilityEvent{
		EventID:    "evt_1",
		EventType:  "document_received",
		EntityType: "Task",
		EntityID:   "task_1",
	}
}

func newRuntime(model *schema.OntologyModel) (*CapabilityRuntime, *trace.MemRuleTraceStore, *trace.MemActionLogStore, *MemCapabilityRunStore) {
	snap := &mockLogicSnapshot{model: model}
	runs := NewMemCapabilityRunStore()
	traces := trace.NewMemRuleTraceStore()
	logs := trace.NewMemActionLogStore()
	capEngine := NewCapabilityEngine(snap, nil, runs)
	logicEngine := logic.NewLogicEngine(snap, logic.NewLogicDryRunService(snap, nil), traces)
	executor := NewActionExecutor(snap, capEngine, logs)
	rt := NewCapabilityRuntime(capEngine, logicEngine, executor, runs, traces, logs)
	return rt, traces, logs, runs
}

// TestRuntimeEndToEnd：事件 → 路由建 run → 规则命中落 trace → 动作门禁落 log → run completed。
func TestRuntimeEndToEnd(t *testing.T) {
	rt, _, _, runs := newRuntime(runtimeModel())

	exec, err := rt.Execute(context.Background(), CapabilityExecuteRequest{
		Event: runtimeEvent(),
		Input: "大力发展电子信息产业，推动全区工业投资。",
		Facts: map[string]string{"Task.content": "大力发展电子信息产业，推动全区工业投资。"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !exec.Matched {
		t.Fatal("expected matched")
	}
	if exec.Status != schema.CapRunCompleted {
		t.Errorf("status=%s, want completed", exec.Status)
	}
	if len(exec.RuleTraces) != 2 {
		t.Fatalf("want 2 rule traces, got %d", len(exec.RuleTraces))
	}
	// run 状态确实落库为 completed。
	run, _ := runs.Get(context.Background(), exec.RunID)
	if run == nil || run.Status != schema.CapRunCompleted {
		t.Errorf("persisted run status wrong: %+v", run)
	}
}

// TestRuntimeActionGating：胜出规则 action_plan_route 放行→intent_recorded（带 effects 意图）。
func TestRuntimeActionGating(t *testing.T) {
	rt, _, _, _ := newRuntime(runtimeModel())

	exec, err := rt.Execute(context.Background(), CapabilityExecuteRequest{
		Event: runtimeEvent(),
		Input: "大力发展电子信息产业，推动全区工业投资。",
		Facts: map[string]string{"Task.content": "大力发展电子信息产业，推动全区工业投资。"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	// global(P95) 覆盖 keyword(P80)，只有 action_plan_route 进入执行器。
	if len(exec.ActionLogs) != 1 {
		t.Fatalf("want 1 action log (only winner's action_ref), got %d", len(exec.ActionLogs))
	}
	log := exec.ActionLogs[0]
	if log.ActionID != "action_plan_route" {
		t.Errorf("action=%s, want action_plan_route", log.ActionID)
	}
	if log.Status != ActionIntentRecorded {
		t.Errorf("status=%s, want intent_recorded", log.Status)
	}
	if len(log.EffectsIntent) == 0 {
		t.Error("expected effects_intent recorded for allowed action")
	}
	if log.TriggeredByRule != "rule_global_priority" {
		t.Errorf("triggered_by_rule=%s, want rule_global_priority", log.TriggeredByRule)
	}
}

// TestRuntimeGatedAction：硬阻断动作 → gated（用 merge_outputs 模型让两条都存活）。
func TestRuntimeGatedAction(t *testing.T) {
	model := runtimeModel()
	// 让 keyword 规则的 action 也进执行器：改 global 为 merge_outputs（不覆盖）。
	for i := range model.Logic {
		if model.Logic[i].ID == "rule_global_priority" {
			model.Logic[i].OnConflict = schema.ConflictMergeOutputs
		}
	}
	rt, _, _, _ := newRuntime(model)

	exec, err := rt.Execute(context.Background(), CapabilityExecuteRequest{
		Event: runtimeEvent(),
		Input: "大力发展电子信息产业，推动全区工业投资。",
		Facts: map[string]string{"Task.content": "大力发展电子信息产业，推动全区工业投资。"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(exec.ActionLogs) != 2 {
		t.Fatalf("want 2 action logs (merge_outputs keeps both), got %d", len(exec.ActionLogs))
	}
	var gated, recorded bool
	for _, l := range exec.ActionLogs {
		if l.ActionID == "action_match_responsibility" && l.Status == ActionGated {
			gated = true
		}
		if l.ActionID == "action_plan_route" && l.Status == ActionIntentRecorded {
			recorded = true
		}
	}
	if !gated {
		t.Error("expected action_match_responsibility gated (hard_block)")
	}
	if !recorded {
		t.Error("expected action_plan_route intent_recorded")
	}
}

// TestRuntimeTraceAggregation：执行后 Trace(runID) 按 run 聚合规则链 + 动作链。
func TestRuntimeTraceAggregation(t *testing.T) {
	rt, _, _, _ := newRuntime(runtimeModel())

	exec, err := rt.Execute(context.Background(), CapabilityExecuteRequest{
		Event: runtimeEvent(),
		Input: "大力发展电子信息产业，推动全区工业投资。",
		Facts: map[string]string{"Task.content": "大力发展电子信息产业，推动全区工业投资。"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	tr, err := rt.Trace(context.Background(), exec.RunID)
	if err != nil {
		t.Fatalf("trace: %v", err)
	}
	if len(tr.RuleTraces) != 2 {
		t.Errorf("trace rule_traces=%d, want 2", len(tr.RuleTraces))
	}
	if len(tr.ActionLogs) != 1 {
		t.Errorf("trace action_logs=%d, want 1", len(tr.ActionLogs))
	}
	if tr.Status != schema.CapRunCompleted {
		t.Errorf("trace status=%s, want completed", tr.Status)
	}
}

// TestRuntimeNoCapabilityMatched：事件不匹配任何能力 → cancelled，不建留痕。
func TestRuntimeNoCapabilityMatched(t *testing.T) {
	rt, _, _, _ := newRuntime(runtimeModel())

	exec, err := rt.Execute(context.Background(), CapabilityExecuteRequest{
		Event: CapabilityEvent{EventType: "unknown_event", EntityType: "Nothing"},
		Input: "x",
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if exec.Matched {
		t.Error("expected no match")
	}
	if exec.Status != schema.CapRunCancelled {
		t.Errorf("status=%s, want cancelled", exec.Status)
	}
}

// TestActionExecutorSkipsUndeclared：action_ref 未在模型定义 → skipped。
func TestActionExecutorSkipsUndeclared(t *testing.T) {
	model := runtimeModel()
	snap := &mockLogicSnapshot{model: model}
	runs := NewMemCapabilityRunStore()
	run := activeRun()
	_ = runs.Create(context.Background(), run)
	executor := NewActionExecutor(snap, NewCapabilityEngine(snap, nil, runs), trace.NewMemActionLogStore())

	res, err := executor.Execute(context.Background(), run, ActionExecuteInput{
		ActionRefs: []string{"action_does_not_exist"},
	})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(res.Logs) != 1 || res.Logs[0].Status != ActionSkipped {
		t.Errorf("want 1 skipped log, got %+v", res.Logs)
	}
}
