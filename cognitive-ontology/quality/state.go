package quality

import "fmt"

// Transition 状态转换规则
type Transition struct {
	From    string
	To      string
	Trigger string
}

var qualityTransitions = []Transition{
	{From: "unverified", To: "verified", Trigger: "verify"},
	{From: "unverified", To: "rejected", Trigger: "reject"},
	{From: "verified", To: "unverified", Trigger: "invalidate"},
	{From: "unverified", To: "conflict", Trigger: "conflict"},
	{From: "verified", To: "conflict", Trigger: "conflict"},
}

// CanTransition 检查状态转换是否合法
func CanTransition(from, to string) bool {
	for _, t := range qualityTransitions {
		if t.From == from && t.To == to {
			return true
		}
	}
	return false
}

// TransitionQuality 执行状态转换，非法转换返回错误
func TransitionQuality(current, target string) error {
	if !CanTransition(current, target) {
		return fmt.Errorf("invalid quality transition: %s -> %s", current, target)
	}
	return nil
}
