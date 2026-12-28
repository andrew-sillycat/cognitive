package logic

import "github.com/andrew-sillycat/cognitive/core/ontology/eval"

// Keep the AIP API while sharing the interpreter with standalone hosts.
func EvalExpression(expr string, facts map[string]any) (any, error) {
	return eval.EvalExpression(expr, facts)
}

func EvalExactExpression(expr string, facts map[string]any) (any, error) {
	return eval.EvalExactExpression(expr, facts)
}

func AnalyzeExpression(expr string) ([]string, error) { return eval.AnalyzeExpression(expr) }
func ToString(v any) string                           { return eval.ToString(v) }
func toStr(v any) string                              { return eval.ToString(v) }
