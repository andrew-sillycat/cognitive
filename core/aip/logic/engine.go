package logic

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// LogicEngine 事理引擎 —— 一次能力运行的规则批量执行器。
//
// 边界（元模型评审锁定）：引擎只管「执行你给我的规则」，不管业务语义。
//
//	做：    读 capability.rule_set → 逐条评估(deterministic/reasoning/hybrid) →
//	        按 priority 排序 → on_conflict 裁决 → 每条写 RuleTrace → 返回命中 action_ref。
//	不做：  哪个能力被激活(CapabilityEngine.RouteEvent 管)、动作能否执行(ActionGate 管)、
//	        投递/拟办合成(Action 执行器管)、人确认(HumanReview 管)。
//
// 与 CapabilityDryRunService 的区分：dry-run 是设计态模拟(不落库、还顺手合成投递)；
// LogicEngine 是运行态(绑定 CapabilityRun、RuleTrace 落库、止于命中结果)。两者复用
// 同一个 LogicDryRunService.Run 作为单条规则的评估真相，确保 deterministic/reasoning/hybrid
// 的判定口径一致。
//
// 事实只读：facts 是本次执行的事实快照(what-if 推演时调用方在作用域内替换事实)，
// 引擎绝不把 WrittenValues 回写事实存储 —— 写回是 Action 执行器经 ontology 接口的职责。
type LogicEngine struct {
	snapshot SnapshotProvider
	logic    *LogicDryRunService
	traces   RuleTraceStore
}

func NewLogicEngine(snapshot SnapshotProvider, logic *LogicDryRunService, traces RuleTraceStore) *LogicEngine {
	return &LogicEngine{snapshot: snapshot, logic: logic, traces: traces}
}

// LogicExecuteInput 一次执行的输入：哪个 run、主文本、事实快照。
type LogicExecuteInput struct {
	Input string            // 主文本（来文正文等），喂给规则评估
	Facts map[string]string // 事实快照(EntityType.Property → value)，只读；what-if 时调用方替换
}

// LogicExecuteResult 一次执行的结果：完整规则链 + 命中动作引用。
type LogicExecuteResult struct {
	CapabilityRunID string      `json:"capability_run_id"`
	CapabilityID    string      `json:"capability_id"`
	Matched         bool        `json:"matched"`      // 是否有任意规则命中
	Traces          []RuleTrace `json:"traces"`       // 全部规则的留痕（命中/未命中/跳过都在）
	ActionRefs      []string    `json:"action_refs"`  // 命中规则触发的 action_ref（去重，按 priority 序）
	ReviewFlags     []string    `json:"review_flags"` // 执行级复核标记
}

// Execute 跑完一个 CapabilityRun 关联能力的 rule_set，落库 RuleTrace，返回命中动作。
func (e *LogicEngine) Execute(ctx context.Context, run *schema.CapabilityRun, in LogicExecuteInput) (*LogicExecuteResult, error) {
	if run == nil {
		return nil, fmt.Errorf("logic_engine: run is nil")
	}
	model := e.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("logic_engine: ontology snapshot is nil")
	}

	cap := findCapability(model, run.CapabilityID)
	if cap == nil {
		return nil, fmt.Errorf("logic_engine: capability %q not found in model", run.CapabilityID)
	}
	if cap.RuleSet == nil || len(cap.RuleSet.Rules) == 0 {
		return nil, fmt.Errorf("logic_engine: capability %q has no rule_set", run.CapabilityID)
	}

	logicByID := make(map[string]schema.LogicDef, len(model.Logic))
	for _, l := range model.Logic {
		logicByID[l.ID] = l
	}

	result := &LogicExecuteResult{
		CapabilityRunID: run.ID,
		CapabilityID:    cap.ID,
		Traces:          make([]RuleTrace, 0, len(cap.RuleSet.Rules)),
		ActionRefs:      []string{},
		ReviewFlags:     []string{},
	}

	now := time.Now().Format(time.RFC3339Nano)

	// 逐条评估 rule_set。复用 LogicDryRunService.Run（单条规则评估真相）。
	for _, ruleID := range cap.RuleSet.Rules {
		def, ok := logicByID[ruleID]
		if !ok {
			result.Traces = append(result.Traces, RuleTrace{
				TraceID:         "rt_" + randHex(8),
				RuleID:          ruleID,
				CapabilityID:    cap.ID,
				CapabilityRunID: run.ID,
				Status:          RuleTraceSkipped,
				Reason:          "规则未在模型中定义",
				OccurredAt:      now,
			})
			continue
		}

		resp, err := e.logic.Run(ctx, DryRunRequest{
			LogicID: ruleID,
			Input:   in.Input,
			Context: in.Facts,
		})

		trace := RuleTrace{
			TraceID:         "rt_" + randHex(8),
			RuleID:          ruleID,
			RuleName:        def.Name,
			CapabilityID:    cap.ID,
			CapabilityRunID: run.ID,
			Reads:           nonNilSlice(def.Reads),
			ReadValues:      collectReadValues(def, in),
			Priority:        def.Priority,
			Strength:        defaultStr2(def.Strength, "soft"),
			ActionRef:       def.ActionRef,
			OccurredAt:      now,
		}
		if err != nil {
			trace.Status = RuleTraceSkipped
			trace.Reason = err.Error()
			result.Traces = append(result.Traces, trace)
			continue
		}

		trace.Matched = resp.Matched
		trace.ResolutionKind = resp.Resolution
		trace.Reason = resp.Explanation
		trace.WrittenValues = resp.Result
		trace.EvidenceRefs = nonNilSlice(resp.EvidenceRefs)
		trace.Confidence = resp.Confidence
		trace.ReviewFlags = nonNilSlice(resp.ReviewFlags)
		switch {
		case resp.Status == DryRunStatusReview:
			// 拒绝下结论 ≠ 未命中。review 不贡献 action_ref，但要冒泡到执行级。
			trace.Status = RuleTraceReview
			trace.Matched = false
			if resp.ReviewReason != "" {
				trace.Reason = resp.ReviewReason
			}
			result.ReviewFlags = appendUnique(result.ReviewFlags, "logic_review:"+ruleID)
		case resp.Matched:
			trace.Status = RuleTraceMatched
		default:
			trace.Status = RuleTraceUnmatched
		}
		result.Traces = append(result.Traces, trace)
	}

	// 冲突裁决：按 priority 标记被覆盖的命中规则；收集胜出规则的 action_ref。
	e.resolveConflicts(result)

	// 落库（一次执行的全部留痕原子追加）。
	if err := e.traces.Append(ctx, result.Traces); err != nil {
		return nil, fmt.Errorf("logic_engine: persist rule traces: %w", err)
	}

	return result, nil
}

// resolveConflicts 对命中规则按 priority 裁决，标记 OverriddenBy，收集存活规则的 action_ref。
//
// 最小实现：取命中规则里 priority 最高者为 winner；写同一目标(Writes 交集)且 priority 更低的
// 命中规则被标记为 winner 覆盖。被覆盖的规则不贡献 action_ref。on_conflict 语义按 winner 的声明：
// higher_priority_wins(默认) → 低优先级覆盖；merge_outputs → 不覆盖(都保留 action_ref)；
// require_human_review → 不覆盖但打复核标记。
func (e *LogicEngine) resolveConflicts(result *LogicExecuteResult) {
	model := e.snapshot.CurrentModel()
	logicByID := make(map[string]schema.LogicDef, len(model.Logic))
	for _, l := range model.Logic {
		logicByID[l.ID] = l
	}

	// 命中规则索引（指向 result.Traces 元素，便于回写 OverriddenBy）。
	matched := make([]*RuleTrace, 0)
	for i := range result.Traces {
		if result.Traces[i].Status == RuleTraceMatched {
			matched = append(matched, &result.Traces[i])
		}
	}
	if len(matched) == 0 {
		result.Matched = false
		result.ReviewFlags = appendUnique(result.ReviewFlags, "no_rule_matched")
		return
	}
	result.Matched = true

	// 按 priority 降序（稳定）。
	sort.SliceStable(matched, func(i, j int) bool { return matched[i].Priority > matched[j].Priority })

	// 两两检查写目标冲突，低优先级被高优先级覆盖（除非 winner 声明 merge_outputs）。
	for i := 0; i < len(matched); i++ {
		hi := matched[i]
		hiDef := logicByID[hi.RuleID]
		for j := i + 1; j < len(matched); j++ {
			lo := matched[j]
			if lo.OverriddenBy != "" {
				continue
			}
			if hi.Priority <= lo.Priority {
				continue
			}
			if !writesOverlap(hiDef, logicByID[lo.RuleID]) {
				continue
			}
			switch hiDef.OnConflict {
			case schema.ConflictMergeOutputs:
				// 不覆盖：两条都保留。
			case schema.ConflictRequireHumanReview:
				result.ReviewFlags = appendUnique(result.ReviewFlags, "conflict_requires_human_review")
			default: // higher_priority_wins / block_output / 空
				lo.OverriddenBy = hi.RuleID
			}
		}
	}

	// 收集存活(未被覆盖)命中规则的 action_ref，按 priority 序去重。
	for _, m := range matched {
		if m.OverriddenBy != "" || m.ActionRef == "" {
			continue
		}
		result.ActionRefs = appendUnique(result.ActionRefs, m.ActionRef)
	}
}

// collectReadValues 把规则 Reads 声明的字段从事实快照取值，留痕「这条规则实际读到了什么」。
// 查不到的字段不编值（诚实），留空即不收录。
func collectReadValues(def schema.LogicDef, in LogicExecuteInput) map[string]string {
	if len(def.Reads) == 0 {
		return nil
	}
	out := make(map[string]string)
	for _, r := range def.Reads {
		if v, ok := in.Facts[r]; ok {
			out[r] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// writesOverlap 判断两条规则是否写同一目标（冲突的前提）。
func writesOverlap(a, b schema.LogicDef) bool {
	if len(a.Writes) == 0 || len(b.Writes) == 0 {
		return false
	}
	set := make(map[string]bool, len(a.Writes))
	for _, w := range a.Writes {
		set[w] = true
	}
	for _, w := range b.Writes {
		if set[w] {
			return true
		}
	}
	return false
}

// findCapability 按 ID 在模型里找能力定义，找不到返回 nil。
func findCapability(model *schema.OntologyModel, id string) *schema.LegacyScenarioPolicyDef {
	for i := range model.LegacyScenarioPolicies {
		if model.LegacyScenarioPolicies[i].ID == id {
			return &model.LegacyScenarioPolicies[i]
		}
	}
	return nil
}

// appendUnique 向 slice 追加一个不重复的字符串。
func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}
