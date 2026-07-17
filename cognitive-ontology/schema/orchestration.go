package schema

// OrchestrationDef 能力编排 — 仿 Palantir AIP，把 action（block）串成线性管道。
// 声明驱动：编排住在行业包 orchestrations.yaml，引擎按声明执行，不硬编码领域逻辑。
//
// block 之间 output→input 对接；每个 block 独立上下文（LLM block 只见自己的 input + context_view），
// 防幻觉是结构性保证而非约定。
type OrchestrationDef struct {
	ID          string                   `yaml:"id"`
	Name        string                   `yaml:"name"`
	Alias       string                   `yaml:"alias,omitempty"`
	Trigger     string                   `yaml:"trigger,omitempty"`       // 触发事件标识（对应 EventTypeDef.Name）
	Pipeline    []PipelineStep           `yaml:"pipeline"`                // 线性步骤，按序执行
	OnBlockFail string                   `yaml:"on_block_fail,omitempty"` // halt（默认）/continue
	Governance  *OrchestrationGovernance `yaml:"governance,omitempty"`
}

// PipelineStep 管道中的一个 block 引用。
type PipelineStep struct {
	Block string `yaml:"block"`           // 引用 ActionDef.ID
	Label string `yaml:"label,omitempty"` // 步骤展示名（如 S1 解析）
}

// OrchestrationGovernance 编排级治理约束。
type OrchestrationGovernance struct {
	WriteGate string `yaml:"write_gate,omitempty"` // change_proposal（经确认入库，红线）/ none
}

// on_block_fail 常量。
const (
	OrchestrationFailHalt     = "halt"     // 失败即停，保留已完成 block 产出（默认）
	OrchestrationFailContinue = "continue" // 跳过失败 block 继续
)

// write_gate 常量。
const (
	OrchestrationWriteGateChangeProposal = "change_proposal" // 写操作经 ChangeProposal 确认
	OrchestrationWriteGateNone           = "none"            // 无写入（纯读/预览编排）
)

// Normalize 归一编排声明的默认值。
//   - on_block_fail 空/非法 → halt（最保守：失败即停，不让错误产出往下游传）
func (o *OrchestrationDef) Normalize() {
	switch o.OnBlockFail {
	case OrchestrationFailHalt, OrchestrationFailContinue:
		// 合法值保留
	default:
		o.OnBlockFail = OrchestrationFailHalt
	}
}

// BlockIDs 返回管道引用的所有 block（ActionDef.ID）列表，供加载期闭合校验。
func (o OrchestrationDef) BlockIDs() []string {
	ids := make([]string, 0, len(o.Pipeline))
	for _, s := range o.Pipeline {
		ids = append(ids, s.Block)
	}
	return ids
}
