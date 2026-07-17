package quality

import "fmt"

// Transition 状态转换规则
type Transition struct {
	From    string
	To      string
	Trigger string
}

var lifecycleTransitions = []Transition{
	{From: "experimental", To: "active", Trigger: "activate"},
	{From: "active", To: "deprecated", Trigger: "deprecate"},
	{From: "deprecated", To: "active", Trigger: "reactivate"},
}

// CanTransition 检查生命周期状态转换是否合法
func CanTransition(from, to string) bool {
	for _, t := range lifecycleTransitions {
		if t.From == from && t.To == to {
			return true
		}
	}
	return false
}

// TransitionLifecycle 执行生命周期状态转换，非法转换返回错误
func TransitionLifecycle(current, target string) error {
	if !CanTransition(current, target) {
		return fmt.Errorf("invalid lifecycle transition: %s -> %s", current, target)
	}
	return nil
}

// TransitionQuality is deprecated alias for TransitionLifecycle.
func TransitionQuality(current, target string) error {
	return TransitionLifecycle(current, target)
}
