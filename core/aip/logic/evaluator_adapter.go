package logic

import (
	"context"
	"fmt"

	"dintal.io/harvest/aip/skill"
)

// logic_evaluator_adapter.go —— 把 LogicDryRunService 适配为 skill.LogicEvaluator。
//
// 这是 skill/engine.go 里 logic_eval 步骤缺的那个实现：skill 声明「这一步调 logicRef」，
// 引擎通过本适配器落到本体 Logic 的确定性求值上——让 Skill 步骤能调用本体函数（Logic），
// 而不是各写一份计算。求值经 LogicDryRunService，复用 deterministic/reasoning/hybrid 的统一口径。
type LogicEvaluatorAdapter struct {
	dry *LogicDryRunService
}

// NewLogicEvaluatorAdapter 构造适配器。dry 为空时调用会返回错误（诚实，不静默）。
func NewLogicEvaluatorAdapter(dry *LogicDryRunService) *LogicEvaluatorAdapter {
	return &LogicEvaluatorAdapter{dry: dry}
}

// 编译期断言：确保实现了 skill.LogicEvaluator 接口。
var _ skill.LogicEvaluator = (*LogicEvaluatorAdapter)(nil)

// Eval 执行一条 Logic，把 inputs 展平成事实上下文，返回 Writes 结果 + 元信息。
//
// 返回 map 约定：
//   - Writes 的每个键 → 计算/推导出的值
//   - _matched     → 是否命中/计算成功
//   - _confidence  → 置信度
//   - _resolution  → 实际裁决路径（deterministic/reasoning/hybrid）
//   - _explanation → 命中/未命中/计算的解释（可审计）
func (a *LogicEvaluatorAdapter) Eval(ctx context.Context, logicRef string, inputs map[string]any) (map[string]any, error) {
	if a == nil || a.dry == nil {
		return nil, fmt.Errorf("logic evaluator: dry-run service 未配置")
	}

	// 展平 inputs → Context(map[string]string)。
	// 顶层值直接收；值本身是 map 时把内层键值一并并入（skill 步骤结果常是 map）。
	facts := make(map[string]string)
	for k, v := range inputs {
		if m, ok := v.(map[string]any); ok {
			for ik, iv := range m {
				facts[ik] = toStr(iv)
			}
			continue
		}
		facts[k] = toStr(v)
	}

	resp, err := a.dry.Run(ctx, DryRunRequest{LogicID: logicRef, Context: facts})
	if err != nil {
		return nil, fmt.Errorf("logic evaluator: %w", err)
	}

	out := make(map[string]any, len(resp.Result)+5)
	for k, v := range resp.Result {
		out[k] = v
	}
	out["_matched"] = resp.Matched
	out["_confidence"] = resp.Confidence
	out["_resolution"] = resp.Resolution
	out["_intent_revision"] = resp.IntentRevision
	out["_explanation"] = resp.Explanation
	return out, nil
}
