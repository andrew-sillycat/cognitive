package logic

import (
	"reflect"
	"testing"
)

func TestExpressionAnalysisUsesExecutionGrammar(t *testing.T) {
	refs, err := AnalyzeExpression(`max(0, amount / denominator) + len('中文')`)
	if err != nil || !reflect.DeepEqual(refs, []string{"amount", "denominator"}) {
		t.Fatal(refs, err)
	}
	for _, expression := range []string{`min()`, `unknown(1)`, `amount +`, `(1 + 2`, `1 2`, `round(1,2,3)`, `date_diff('2026-01-01')`, `!`, `1 < 2 < 3`} {
		if _, err := AnalyzeExpression(expression); err == nil {
			t.Fatalf("accepted invalid expression %s", expression)
		}
	}
	for _, expression := range []string{`a / 0`, `!flag && (a > b || false)`, `'a' + 'b'`, `date_diff(start, end)`, `abs(-a) % 2`} {
		if _, err := AnalyzeExpression(expression); err != nil {
			t.Fatalf("rejected syntax %s: %v", expression, err)
		}
	}
	if _, err = EvalExpression("1 / 0", nil); err == nil {
		t.Fatal("analysis mode changed evaluation")
	}
	if got, err := EvalExpression("max(1, 2) + 3", nil); err != nil || got != float64(5) {
		t.Fatal(got, err)
	}
}
