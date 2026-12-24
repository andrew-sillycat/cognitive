package capability

import (
	"context"
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// CapabilityRuntime 能力运行时编排器 —— 串起一次完整的能力执行闭环。
//
// 链路（spec T-020 §溯源视图 4 阶段）：
//
//	事件 → CapabilityEngine.RouteEvent（建 CapabilityRun）
//	     → LogicEngine.Execute（跑 rule_set，落 RuleTrace，收集 action_ref）
//	     → ActionExecutor.Execute（门禁裁决 action_ref，落 ActionLog）
//	     → 更新 run 状态为 completed
//
// 编排器只组合三个已有引擎，不持有业务语义；各引擎的边界各自守。
// Trace() 是溯源读侧：按 run 聚合 RuleTrace + ActionLog，供时间线展示。
type CapabilityRuntime struct {
	router   *CapabilityEngine
	logic    *LogicEngine
	executor *ActionExecutor
	runs     CapabilityRunStore
	traces   RuleTraceStore
	logs     ActionLogStore
}

func NewCapabilityRuntime(
	router *CapabilityEngine,
	logic *LogicEngine,
	executor *ActionExecutor,
	runs CapabilityRunStore,
	traces RuleTraceStore,
	logs ActionLogStore,
) *CapabilityRuntime {
	return &CapabilityRuntime{
		router: router, logic: logic, executor: executor,
		runs: runs, traces: traces, logs: logs,
	}
}

// CapabilityExecuteRequest 能力执行请求（POST /api/capabilities/{id}/execute 的输入）。
type CapabilityExecuteRequest struct {
	Event CapabilityEvent   `json:"event"`           // 触发事件
	Input string            `json:"input"`           // 主文本（来文正文等）
	Facts map[string]string `json:"facts,omitempty"` // 事实快照（EntityType.Property → value）
}

// CapabilityExecution 一次能力执行的完整结果。
type CapabilityExecution struct {
	RunID        string                 `json:"run_id"`
	CapabilityID string                 `json:"capability_id"`
	Matched      bool                   `json:"matched"`
	Status       schema.CapRunStatus    `json:"status"`
	ContextView  *CapabilityContextView `json:"context_view,omitempty"`
	RuleTraces   []RuleTrace            `json:"rule_traces"`
	ActionLogs   []ActionLog            `json:"action_logs"`
	ReviewFlags  []string               `json:"review_flags,omitempty"`
}

// Execute 跑完一次能力：路由 → 规则 → 动作 → 更新状态。
func (rt *CapabilityRuntime) Execute(ctx context.Context, req CapabilityExecuteRequest) (*CapabilityExecution, error) {
	// 1. 路由：事件 → 能力 → 建 run
	route, err := rt.router.RouteEvent(ctx, req.Event)
	if err != nil {
		return nil, fmt.Errorf("capability_runtime: route: %w", err)
	}
	if !route.Matched {
		return &CapabilityExecution{
			Matched:     false,
			Status:      schema.CapRunCancelled,
			RuleTraces:  []RuleTrace{},
			ActionLogs:  []ActionLog{},
			ReviewFlags: []string{"no_capability_matched"},
		}, nil
	}

	run, err := rt.runs.Get(ctx, route.RunID)
	if err != nil {
		return nil, fmt.Errorf("capability_runtime: get run: %w", err)
	}
	if run == nil {
		return nil, fmt.Errorf("capability_runtime: run %q not found after route", route.RunID)
	}

	exec := &CapabilityExecution{
		RunID:        run.ID,
		CapabilityID: run.CapabilityID,
		Matched:      true,
		ContextView:  route.ContextView,
		RuleTraces:   []RuleTrace{},
		ActionLogs:   []ActionLog{},
		ReviewFlags:  []string{},
	}

	// 2. 规则：跑 rule_set，落 RuleTrace，收集 action_ref
	logicRes, err := rt.logic.Execute(ctx, run, LogicExecuteInput{Input: req.Input, Facts: req.Facts})
	if err != nil {
		_ = rt.runs.UpdateStatus(ctx, run.ID, schema.CapRunFailed)
		exec.Status = schema.CapRunFailed
		return exec, fmt.Errorf("capability_runtime: logic execute: %w", err)
	}
	exec.RuleTraces = logicRes.Traces
	exec.ReviewFlags = appendAllUnique(exec.ReviewFlags, logicRes.ReviewFlags)

	// 3. 动作：门禁裁决命中规则的 action_ref，落 ActionLog
	actionRes, err := rt.executor.Execute(ctx, run, ActionExecuteInput{
		ActionRefs:   logicRes.ActionRefs,
		RuleByAction: ruleByAction(logicRes.Traces),
		GateContext:  factsToAny(req.Facts),
	})
	if err != nil {
		_ = rt.runs.UpdateStatus(ctx, run.ID, schema.CapRunFailed)
		exec.Status = schema.CapRunFailed
		return exec, fmt.Errorf("capability_runtime: action execute: %w", err)
	}
	exec.ActionLogs = actionRes.Logs

	// 4. 更新状态
	if err := rt.runs.UpdateStatus(ctx, run.ID, schema.CapRunCompleted); err != nil {
		return exec, fmt.Errorf("capability_runtime: update status: %w", err)
	}
	exec.Status = schema.CapRunCompleted
	return exec, nil
}

// Trace 溯源读侧：按 run 聚合规则链 + 动作链。
func (rt *CapabilityRuntime) Trace(ctx context.Context, runID string) (*CapabilityExecution, error) {
	run, err := rt.runs.Get(ctx, runID)
	if err != nil {
		return nil, err
	}
	if run == nil {
		return nil, fmt.Errorf("capability_runtime: run %q not found", runID)
	}
	traces, err := rt.traces.ListByRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	logs, err := rt.logs.ListByRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	matched := false
	for _, t := range traces {
		if t.Status == RuleTraceMatched {
			matched = true
			break
		}
	}
	return &CapabilityExecution{
		RunID:        run.ID,
		CapabilityID: run.CapabilityID,
		Matched:      matched,
		Status:       run.Status,
		RuleTraces:   traces,
		ActionLogs:   logs,
	}, nil
}

// ruleByAction 反查 action_ref → 触发它的命中规则 ID（取首个命中且声明该 action_ref 的规则）。
func ruleByAction(traces []RuleTrace) map[string]string {
	out := map[string]string{}
	for _, t := range traces {
		if t.Status == RuleTraceMatched && t.ActionRef != "" && t.OverriddenBy == "" {
			if _, exists := out[t.ActionRef]; !exists {
				out[t.ActionRef] = t.RuleID
			}
		}
	}
	return out
}

// factsToAny 把 string 事实快照转成 ActionGate precondition 评估用的 map[string]any。
func factsToAny(facts map[string]string) map[string]any {
	if len(facts) == 0 {
		return nil
	}
	out := make(map[string]any, len(facts))
	for k, v := range facts {
		out[k] = v
	}
	return out
}

// appendAllUnique 批量去重追加。
func appendAllUnique(dst, src []string) []string {
	for _, v := range src {
		dst = appendUnique(dst, v)
	}
	return dst
}
