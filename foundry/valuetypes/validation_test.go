package valuetypes

import "testing"

func TestSharedValueConstraints(t *testing.T) {
	text := ValueType{ID: "Name", Version: "1.0.0", BaseType: "string", Constraints: map[string]any{"regex": "^[甲乙]+$", "min_length": float64(2), "max_length": float64(2), "enum": []any{"甲乙", "乙甲"}}}
	if err := ValidateValue(text, "甲乙"); err != nil {
		t.Fatal(err)
	}
	for _, value := range []any{"甲", "丙甲", "甲甲", float64(2)} {
		if err := ValidateValue(text, value); err == nil {
			t.Fatal("invalid text accepted", value)
		}
	}
	number := ValueType{BaseType: "integer", Constraints: map[string]any{"min": float64(1), "max": float64(10)}}
	for _, value := range []any{float64(0), float64(11), float64(1.2), float64(9007199254740992), "3"} {
		if err := ValidateValue(number, value); err == nil {
			t.Fatal("invalid number accepted", value)
		}
	}
	if err := ValidateValue(number, float64(3)); err != nil {
		t.Fatal(err)
	}
	for _, constraints := range []map[string]any{{"min": "1"}, {"unknown": true}, {"min": float64(10), "max": float64(1)}, {"enum": []any{}}, {"regex": "["}} {
		if err := ValidateDefinition(ValueType{BaseType: "integer", Constraints: constraints}); err == nil {
			t.Fatal("unsupported definition accepted", constraints)
		}
	}
	date := ValueType{BaseType: "date"}
	if ValidateValue(date, "2026-02-30") == nil || ValidateValue(date, "2026-10-25") != nil {
		t.Fatal("date semantics lost")
	}
}
