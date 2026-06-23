package cognitive

import (
	"context"
	"fmt"

	"dintal.io/ontology/schema"
)

// --- 能力编排引擎（仿 Palantir AIP block 串接，线性管道）---
//
// 声明驱动：编排住在行业包 orchestrations.yaml，引擎按声明顺序执行 block。
// 防幻觉是结构性保证：
//   - deterministic/validate block 路由到确定性 executor，引擎不传 LLM 通路；
//   - llm block 才拿到 LLM 通路，且上下文只含本 block 的 input + context_view，
//     物理上看不到原始输入、别的 block 中间态、对话历史。

// BlockInput 一个 block 的输入 — 上游 block 的 output（或编排初始输入）。
type BlockInput struct {
	Data        map[string]any // 数据载荷
	ContextView map[string]any // 本 block 可见的上下文投影（来自 CapContextViewDef）
}

// BlockOutput 一个 block 的产出。
type BlockOutput struct {
	Data       map[string]any // 数据载荷 → 喂下一个 block 的 Data
	ResolvedBy string         // deterministic/llm/validate — 可追溯本步怎么算出来的
	Evidence   []string       // 证据引用
}

// BlockExecutor 执行单个 block 的能力。按 eval_kind 注册不同实现。
//   - deterministic/validate 实现：规则/schema 校验，禁止碰 LLM。
//   - llm 实现：可调框架 LLM，但只能看到传入的 BlockInput（已隔离）。
type BlockExecutor interface {
	Execute(ctx context.Context, action schema.ActionDef, in BlockInput) (BlockOutput, error)
}

// OrchestrationEngine 线性管道执行引擎，领域无关。
type OrchestrationEngine struct {
	snapshot  SnapshotProvider
	executors map[string]BlockExecutor // eval_kind → executor
}

// NewOrchestrationEngine 创建引擎。executors 按 eval_kind 注册：
// deterministic/validate 必须是确定性实现；llm 才允许持 LLM 通路。
func NewOrchestrationEngine(snapshot SnapshotProvider, executors map[string]BlockExecutor) *OrchestrationEngine {
	return &OrchestrationEngine{snapshot: snapshot, executors: executors}
}

// StepResult 单步执行结果（落运行记录 + 供回退/审计）。
type StepResult struct {
	Block      string      `json:"block"`
	Label      string      `json:"label,omitempty"`
	EvalKind   string      `json:"eval_kind"`
	ResolvedBy string      `json:"resolved_by"`
	Output     BlockOutput `json:"-"`
	Status     string      `json:"status"` // done/failed/skipped
	Error      string      `json:"error,omitempty"`
}

// RunResult 一次编排运行的完整结果。
type RunResult struct {
	OrchestrationID string       `json:"orchestration_id"`
	Steps           []StepResult `json:"steps"`
	Status          string       `json:"status"` // completed/halted/failed
	FinalOutput     BlockOutput  `json:"-"`
}

// Run 按 pipeline 顺序执行编排。每 block 独立上下文；前一 block 的 output.Data 喂下一 block 的 input。
// on_block_fail=halt 时失败即停并保留已完成 step 产出（不丢数据、不让错误产出往下游传）。
func (e *OrchestrationEngine) Run(ctx context.Context, orchestrationID string, initialInput map[string]any) (*RunResult, error) {
	model := e.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("orchestration: ontology snapshot is nil")
	}

	orch := findOrchestration(model, orchestrationID)
	if orch == nil {
		return nil, fmt.Errorf("orchestration %q not found", orchestrationID)
	}
	actionByID := indexActions(model)

	result := &RunResult{OrchestrationID: orchestrationID, Status: "completed"}
	carry := initialInput // 上游 output → 下游 input 的数据流

	for _, step := range orch.Pipeline {
		action, ok := actionByID[step.Block]
		if !ok {
			// 加载期已闭合校验，运行期再兜底
			result.Status = "failed"
			result.Steps = append(result.Steps, StepResult{Block: step.Block, Label: step.Label, Status: "failed", Error: "block not declared as action"})
			return result, fmt.Errorf("orchestration %q: block %q not found", orchestrationID, step.Block)
		}

		evalKind := blockEvalKind(action)
		executor, ok := e.executors[evalKind]
		if !ok {
			result.Status = "failed"
			result.Steps = append(result.Steps, StepResult{Block: step.Block, Label: step.Label, EvalKind: evalKind, Status: "failed", Error: "no executor for eval_kind " + evalKind})
			return result, fmt.Errorf("orchestration %q: no executor for eval_kind %q", orchestrationID, evalKind)
		}

		// 构造隔离上下文：只含本 block 的 input + context_view 投影。
		in := BlockInput{
			Data:        carry,
			ContextView: projectBlockContext(action, model),
		}

		out, err := executor.Execute(ctx, action, in)
		sr := StepResult{Block: step.Block, Label: step.Label, EvalKind: evalKind}
		if err != nil {
			sr.Status = "failed"
			sr.Error = err.Error()
			result.Steps = append(result.Steps, sr)
			if orch.OnBlockFail == schema.OrchestrationFailContinue {
				continue // 跳过失败 block，carry 不变
			}
			result.Status = "halted"
			return result, nil // halt：保留已完成 step 产出，不报硬错
		}

		sr.Status = "done"
		sr.ResolvedBy = out.ResolvedBy
		sr.Output = out
		result.Steps = append(result.Steps, sr)
		carry = out.Data // output → 下一 block 的 input
		result.FinalOutput = out
	}

	return result, nil
}

// --- helpers ---

// Pipeline 返回某编排的步骤列表（供 service 驱动逐步执行 + 持久化）。
func (e *OrchestrationEngine) Pipeline(orchestrationID string) ([]schema.PipelineStep, error) {
	model := e.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("orchestration: ontology snapshot is nil")
	}
	orch := findOrchestration(model, orchestrationID)
	if orch == nil {
		return nil, fmt.Errorf("orchestration %q not found", orchestrationID)
	}
	return orch.Pipeline, nil
}

// OnBlockFail 返回某编排的失败策略（halt/continue）。
func (e *OrchestrationEngine) OnBlockFail(orchestrationID string) string {
	model := e.snapshot.CurrentModel()
	if model == nil {
		return schema.OrchestrationFailHalt
	}
	if orch := findOrchestration(model, orchestrationID); orch != nil {
		return orch.OnBlockFail
	}
	return schema.OrchestrationFailHalt
}

// ExecuteStep 执行单个 block（供 service 逐步驱动 + RerunStep 复跑）。
// carry 是上一 block 的 output.Data（或初始输入）；返回本步产出。
// 上下文隔离在此保证：executor 只拿到 carry + context_view 投影，看不到全量。
func (e *OrchestrationEngine) ExecuteStep(ctx context.Context, orchestrationID, blockID string, carry map[string]any) (BlockOutput, string, error) {
	model := e.snapshot.CurrentModel()
	if model == nil {
		return BlockOutput{}, "", fmt.Errorf("orchestration: ontology snapshot is nil")
	}
	action, ok := indexActions(model)[blockID]
	if !ok {
		return BlockOutput{}, "", fmt.Errorf("orchestration %q: block %q not declared as action", orchestrationID, blockID)
	}
	evalKind := blockEvalKind(action)
	executor, ok := e.executors[evalKind]
	if !ok {
		return BlockOutput{}, evalKind, fmt.Errorf("orchestration %q: no executor for eval_kind %q", orchestrationID, evalKind)
	}
	in := BlockInput{Data: carry, ContextView: projectBlockContext(action, model)}
	out, err := executor.Execute(ctx, action, in)
	return out, evalKind, err
}

func findOrchestration(m *schema.OntologyModel, id string) *schema.OrchestrationDef {
	for i := range m.Orchestrations {
		if m.Orchestrations[i].ID == id {
			return &m.Orchestrations[i]
		}
	}
	return nil
}

func indexActions(m *schema.OntologyModel) map[string]schema.ActionDef {
	out := make(map[string]schema.ActionDef, len(m.Actions))
	for _, a := range m.Actions {
		out[a.ID] = a
	}
	return out
}

// blockEvalKind 取 block 的执行定性；无 IO 声明默认 deterministic（保守，不许碰 LLM）。
func blockEvalKind(a schema.ActionDef) string {
	if a.IO != nil && a.IO.EvalKind != "" {
		return a.IO.EvalKind
	}
	return schema.ActionEvalDeterministic
}

// projectBlockContext 投影本 block 可见的上下文 — 占位：本轮返回空 map。
// 真实投影（按 context_view 拉对象/字段）待接 OAG，本轮引擎只保证"不泄漏全量"。
func projectBlockContext(_ schema.ActionDef, _ *schema.OntologyModel) map[string]any {
	return map[string]any{}
}
