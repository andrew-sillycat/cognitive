package capability

import (
	"context"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// ActionExecutor 动作执行器 —— 串行消费 LogicEngine 吐出的 action_ref。
//
// 边界（CLAUDE.md「Action 只表达本体语义意图；Skill 运行时归外部 runtime」+「harvest 不直接写库」）：
// 执行器这一层真正做的是「裁决 + 记录意图」，不是「跑 skill / 写事实回库」。具体：
//  1. 按 action_ref 查 ActionDef（找不到 → skipped 留痕）
//  2. 经 CapabilityEngine.EvaluateAction 走 ActionGate 裁决
//  3. 放行 → intent_recorded（连同声明态 effects 意图落 ActionLog，待 DinTalClaw runtime 执行 skill）
//     拦下 → gated（hard_block/approval_required/precondition_unmet）
//
// 真正的 skill 调用、LLM、effect 写回事实存储，是 DinTalClaw runtime + ontology Registry 的接缝，
// 不在本执行器；ActionLog 的 status 如实反映这一点，不伪装已执行。
type ActionExecutor struct {
	snapshot snapshot.Provider
	gate     *CapabilityEngine
	logs     ActionLogStore
}

func NewActionExecutor(snapshot snapshot.Provider, gate *CapabilityEngine, logs ActionLogStore) *ActionExecutor {
	return &ActionExecutor{snapshot: snapshot, gate: gate, logs: logs}
}

// ActionExecuteInput 动作执行输入。
type ActionExecuteInput struct {
	ActionRefs   []string          // LogicEngine 命中规则收集的 action_ref（按 priority 序）
	RuleByAction map[string]string // action_ref → 触发它的命中规则 ID（留痕用，可空）
	GateContext  map[string]any    // 传给 ActionGate 评估 precondition 的上下文
}

// ActionExecuteResult 动作执行结果。
type ActionExecuteResult struct {
	CapabilityRunID string      `json:"capability_run_id"`
	Logs            []ActionLog `json:"logs"`
	IntentRecorded  int         `json:"intent_recorded"` // 放行并记录意图的动作数
	Gated           int         `json:"gated"`           // 被门禁拦下的动作数
}

// Execute 串行消费 action_ref，逐个门禁裁决并落 ActionLog。
func (x *ActionExecutor) Execute(ctx context.Context, run *schema.CapabilityRun, in ActionExecuteInput) (*ActionExecuteResult, error) {
	model := x.snapshot.CurrentModel()
	actionByID := make(map[string]schema.ActionDef, len(model.Actions))
	for _, a := range model.Actions {
		actionByID[a.ID] = a
	}

	result := &ActionExecuteResult{
		CapabilityRunID: run.ID,
		Logs:            make([]ActionLog, 0, len(in.ActionRefs)),
	}
	now := time.Now().Format(time.RFC3339Nano)

	for _, ref := range in.ActionRefs {
		log := ActionLog{
			LogID:           "al_" + randHex(8),
			ActionID:        ref,
			CapabilityID:    run.CapabilityID,
			CapabilityRunID: run.ID,
			OccurredAt:      now,
		}
		if in.RuleByAction != nil {
			log.TriggeredByRule = in.RuleByAction[ref]
		}

		def, ok := actionByID[ref]
		if !ok {
			log.Status = ActionSkipped
			log.Reason = "动作未在模型中定义"
			result.Logs = append(result.Logs, log)
			continue
		}
		log.ActionName = firstNonEmpty(def.Alias, def.Name)

		// 经 ActionGate 裁决（复用 CapabilityEngine，单一裁决真相）。
		verdict, err := x.gate.EvaluateAction(ctx, ActionRequest{
			RunID:   run.ID,
			Action:  ref,
			Context: in.GateContext,
		})
		if err != nil {
			log.Status = ActionSkipped
			log.Reason = err.Error()
			result.Logs = append(result.Logs, log)
			continue
		}

		log.Verdict = verdict.Verdict
		log.Reason = verdict.Reason
		log.Approver = verdict.Approver
		log.EvidenceRefs = nonNilSlice(verdict.EvidenceRequired)

		if verdict.Allowed {
			log.Status = ActionIntentRecorded
			log.EffectsIntent = projectEffects(def)
			result.IntentRecorded++
		} else {
			log.Status = ActionGated
			result.Gated++
		}
		result.Logs = append(result.Logs, log)
	}

	if err := x.logs.Append(ctx, result.Logs); err != nil {
		return nil, err
	}
	return result, nil
}

// projectEffects 把 ActionDef 声明的 effects 投影成声明态意图（运行时未执行）。
func projectEffects(def schema.ActionDef) []ActionEffect {
	if len(def.Effects) == 0 {
		return nil
	}
	out := make([]ActionEffect, 0, len(def.Effects))
	for _, e := range def.Effects {
		out = append(out, ActionEffect{
			EffectType: e.EffectType,
			Target:     e.Target,
			Expression: e.Expression,
		})
	}
	return out
}
