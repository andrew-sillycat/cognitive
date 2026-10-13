package logic_test

import (
	"dintal.io/harvest/aip/logic"
	"math"
	"testing"
)

func TestEvalExpression_Arithmetic(t *testing.T) {
	cases := []struct {
		expr string
		want float64
	}{
		{"1 + 2 * 3", 7},
		{"(1 + 2) * 3", 9},
		{"10 - 4 - 3", 3},
		{"10 / 4", 2.5},
		{"10 % 3", 1},
		{"-5 + 8", 3},
		{"2 * -3", -6},
	}
	for _, c := range cases {
		got, err := logic.EvalExpression(c.expr, nil)
		if err != nil {
			t.Fatalf("%q: unexpected error: %v", c.expr, err)
		}
		f, ok := got.(float64)
		if !ok || f != c.want {
			t.Errorf("%q = %v, want %v", c.expr, got, c.want)
		}
	}
}

func TestEvalExpression_FieldRef(t *testing.T) {
	facts := map[string]any{
		"Equipment.rated_life": 10000,
		"Equipment.used_hours": 3200.0,
	}
	got, err := logic.EvalExpression("Equipment.rated_life - Equipment.used_hours", facts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.(float64) != 6800 {
		t.Errorf("got %v, want 6800", got)
	}
}

func TestEvalExpression_MissingFieldIsError(t *testing.T) {
	_, err := logic.EvalExpression("nonexistent_field + 1", map[string]any{})
	if err == nil {
		t.Fatal("expected error for missing field, got nil")
	}
}

func TestEvalExpression_Comparison(t *testing.T) {
	cases := []struct {
		expr string
		want bool
	}{
		{"5 > 3", true},
		{"3 >= 3", true},
		{"2 < 1", false},
		{"'abc' == 'abc'", true},
		{"'abc' != 'xyz'", true},
		{"true == true", true},
	}
	for _, c := range cases {
		got, err := logic.EvalExpression(c.expr, nil)
		if err != nil {
			t.Fatalf("%q: unexpected error: %v", c.expr, err)
		}
		if got.(bool) != c.want {
			t.Errorf("%q = %v, want %v", c.expr, got, c.want)
		}
	}
}

func TestEvalExpression_Logical(t *testing.T) {
	cases := []struct {
		expr string
		want bool
	}{
		{"true && false", false},
		{"true || false", true},
		{"!false", true},
		{"5 > 3 && 2 < 4", true},
		{"5 < 3 || 2 < 4", true},
	}
	for _, c := range cases {
		got, err := logic.EvalExpression(c.expr, nil)
		if err != nil {
			t.Fatalf("%q: unexpected error: %v", c.expr, err)
		}
		if got.(bool) != c.want {
			t.Errorf("%q = %v, want %v", c.expr, got, c.want)
		}
	}
}

func TestEvalExpression_WhitelistFns(t *testing.T) {
	cases := []struct {
		expr string
		want float64
	}{
		{"min(3, 1, 2)", 1},
		{"max(3, 1, 2)", 3},
		{"abs(-7)", 7},
		{"round(3.14159, 2)", 3.14},
		{"round(3.7)", 4},
		{"len('hello')", 5},
		{"date_diff('2026-01-10', '2026-01-01')", 9},
	}
	for _, c := range cases {
		got, err := logic.EvalExpression(c.expr, nil)
		if err != nil {
			t.Fatalf("%q: unexpected error: %v", c.expr, err)
		}
		if math.Abs(got.(float64)-c.want) > 1e-9 {
			t.Errorf("%q = %v, want %v", c.expr, got, c.want)
		}
	}
}

func TestEvalExpression_StringConcat(t *testing.T) {
	got, err := logic.EvalExpression("'a' + 'b' + 'c'", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.(string) != "abc" {
		t.Errorf("got %v, want abc", got)
	}
}

func TestEvalExpression_Rejects(t *testing.T) {
	// 不允许的函数、非法语法、除零一律报错，不静默返回。
	bad := []string{
		"exec('rm -rf')", // 非白名单函数
		"1 +",            // 语法不完整
		"1 / 0",          // 除零
		"1 % 0",          // 模零
		"5 > 3 extra",    // 多余记号
		"foo bar",        // 缺失字段 + 多余记号
		"@#$",            // 无法识别字符
	}
	for _, expr := range bad {
		if _, err := logic.EvalExpression(expr, map[string]any{}); err == nil {
			t.Errorf("%q: expected error, got nil", expr)
		}
	}
}

func TestEvalExpression_CalcRepairCostScenario(t *testing.T) {
	// 对应 Palantir 场景：基于本体字段算维修成本。
	facts := map[string]any{
		"Equipment.base_cost":     5000.0,
		"Equipment.labor_hours":   8.0,
		"Equipment.hourly_rate":   150.0,
		"Equipment.parts_premium": 1.2,
	}
	expr := "(Equipment.base_cost + Equipment.labor_hours * Equipment.hourly_rate) * Equipment.parts_premium"
	got, err := logic.EvalExpression(expr, facts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := (5000.0 + 8.0*150.0) * 1.2 // 7440
	if math.Abs(got.(float64)-want) > 1e-9 {
		t.Errorf("got %v, want %v", got, want)
	}
}
