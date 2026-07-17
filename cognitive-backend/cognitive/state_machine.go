package cognitive

import "fmt"

// 声明式状态机引擎（架构纲领 §0.2：状态机是声明数据，不是写死的 Go 逻辑）。
//
// StateMachineDef 是一份声明（states + transitions + effects），通用引擎 Apply 解释它。
// 拟办、督查、整改各声明各的状态机，引擎一行不改——这是纲领 §0.1「命令式只活在
// 通用解释器里」的唯一落点：引擎本身是命令式，但它不认任何具体业务，只认声明。

// StateMachineDef 状态机声明。
type StateMachineDef struct {
	ID          string          `json:"id" yaml:"id"`
	Initial     string          `json:"initial" yaml:"initial"`
	States      []string        `json:"states" yaml:"states"`
	Transitions []TransitionDef `json:"transitions" yaml:"transitions"`
	Terminal    []string        `json:"terminal,omitempty" yaml:"terminal,omitempty"`
}

// TransitionDef 一条迁移规则：from 态 + 触发事件 on → to 态，可带命名副作用 effect。
type TransitionDef struct {
	From   string `json:"from" yaml:"from"`
	On     string `json:"on" yaml:"on"` // 触发事件；特殊值 "auto" 表示瞬时态自动迁移
	To     string `json:"to" yaml:"to"`
	Effect string `json:"effect,omitempty" yaml:"effect,omitempty"` // 命名副作用，引擎按名查算子
}

// EventAuto 瞬时态自动迁移的保留事件名。
const EventAuto = "auto"

// EffectFunc 命名副作用算子。引擎只按名调用，逻辑在算子里（命令式只在引擎层，纲领 §0.1）。
// ctx 是业务传入的上下文（如 *DraftingTask），算子按需断言使用。
type EffectFunc func(payload any) error

// StateMachineEngine 通用状态机解释器。
type StateMachineEngine struct {
	effects map[string]EffectFunc
}

func NewStateMachineEngine() *StateMachineEngine {
	return &StateMachineEngine{effects: make(map[string]EffectFunc)}
}

// RegisterEffect 注册命名副作用算子（如 "reset_all"）。
func (e *StateMachineEngine) RegisterEffect(name string, fn EffectFunc) {
	e.effects[name] = fn
}

// TransitionResult 一次迁移的结果。
type TransitionResult struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Event   string `json:"event"`
	Effect  string `json:"effect,omitempty"`
	Chained bool   `json:"chained,omitempty"` // 是否触发了瞬时态(auto)续跳
}

// Apply 在 sm 上，对 current 态施加 event，返回新态。
//  1. 找 (from=current, on=event) 的迁移；找不到 → 非法迁移报错
//  2. 有 effect → 按名执行算子（算子失败则整个迁移失败，状态不变）
//  3. 落到 to 态；若 to 态有 on=auto 的出边 → 立即再 Apply 一次（瞬时态续跳）
func (e *StateMachineEngine) Apply(sm *StateMachineDef, current, event string, payload any) (*TransitionResult, error) {
	if sm == nil {
		return nil, fmt.Errorf("state_machine: nil definition")
	}
	tr := findTransition(sm, current, event)
	if tr == nil {
		return nil, fmt.Errorf("state_machine %q: illegal transition from %q on %q", sm.ID, current, event)
	}

	if tr.Effect != "" {
		fn, ok := e.effects[tr.Effect]
		if !ok {
			return nil, fmt.Errorf("state_machine %q: effect %q not registered", sm.ID, tr.Effect)
		}
		if err := fn(payload); err != nil {
			return nil, fmt.Errorf("state_machine %q: effect %q failed: %w", sm.ID, tr.Effect, err)
		}
	}

	result := &TransitionResult{From: current, To: tr.To, Event: event, Effect: tr.Effect}

	// 瞬时态：to 态若有 auto 出边，立即续跳（如 returned --auto--> pending）。
	if auto := findTransition(sm, tr.To, EventAuto); auto != nil {
		chained, err := e.Apply(sm, tr.To, EventAuto, payload)
		if err != nil {
			return nil, err
		}
		result.To = chained.To
		result.Chained = true
	}
	return result, nil
}

// IsTerminal 报告某态是否为终态。
func (sm *StateMachineDef) IsTerminal(state string) bool {
	for _, t := range sm.Terminal {
		if t == state {
			return true
		}
	}
	return false
}

// findTransition 找 (from, on) 匹配的迁移，无则 nil。
func findTransition(sm *StateMachineDef, from, on string) *TransitionDef {
	for i := range sm.Transitions {
		if sm.Transitions[i].From == from && sm.Transitions[i].On == on {
			return &sm.Transitions[i]
		}
	}
	return nil
}
