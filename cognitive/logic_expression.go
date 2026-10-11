package cognitive

import (
	"dintal.io/harvest/aip/logic"
)

// EvalExpression 保留旧 cognitive 包的兼容入口；实现归 AIP Logic 原语所有。
func EvalExpression(expr string, facts map[string]any) (any, error) {
	return logic.EvalExpression(expr, facts)
}

func toStr(v any) string { return logic.ToString(v) }
