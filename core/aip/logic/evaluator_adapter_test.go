package logic

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLogicEvaluatorAdapter_Calculation(t *testing.T) {
	model := &schema.OntologyModel{
		Logic: []schema.LogicDef{
			{
				ID:         "calc_remaining_life",
				Name:       "剩余寿命计算",
				Intent:     "计算设备剩余可用小时",
				LogicType:  "calculation",
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic},
				Expression: "Equipment.rated_life - Equipment.used_hours",
				Reads:      []string{"Equipment.rated_life", "Equipment.used_hours"},
				Writes:     []string{"Equipment.remaining_life"},
			},
		},
	}
	dry := NewLogicDryRunService(StaticSnapshot{Model: model}, nil)
	adapter := NewLogicEvaluatorAdapter(dry)

	out, err := adapter.Eval(context.Background(), "calc_remaining_life", map[string]any{
		"Equipment.rated_life": 10000,
		"Equipment.used_hours": 3200,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["_matched"] != true {
		t.Errorf("_matched = %v, want true", out["_matched"])
	}
	if got := out["Equipment.remaining_life"]; got != "6800" {
		t.Errorf("remaining_life = %v, want 6800", got)
	}
	if got, want := out["_intent_revision"], schema.LogicIntentRevision("计算设备剩余可用小时"); got != want {
		t.Errorf("_intent_revision = %v, want %q", got, want)
	}
}

func TestLogicEvaluatorAdapter_CalculationGated(t *testing.T) {
	// calculation + condition 门：条件不满足则不计算。
	model := &schema.OntologyModel{
		Logic: []schema.LogicDef{
			{
				ID:         "calc_gated",
				Name:       "带门计算",
				Intent:     "仅在状态为 active 时计算",
				LogicType:  "calculation",
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic},
				Expression: "base * 2",
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "status", Operator: "equals", Value: "active"},
					},
				},
				Writes: []string{"doubled"},
			},
		},
	}
	dry := NewLogicDryRunService(StaticSnapshot{Model: model}, nil)
	adapter := NewLogicEvaluatorAdapter(dry)

	// 门不通过
	out, err := adapter.Eval(context.Background(), "calc_gated", map[string]any{
		"status": "inactive", "base": 5,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out["_matched"] != false {
		t.Errorf("gated-off: _matched = %v, want false", out["_matched"])
	}

	// 门通过
	out2, err := adapter.Eval(context.Background(), "calc_gated", map[string]any{
		"status": "active", "base": 5,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out2["_matched"] != true || out2["doubled"] != "10" {
		t.Errorf("gated-on: got matched=%v doubled=%v, want true/10", out2["_matched"], out2["doubled"])
	}
}

func TestLogicEvaluatorAdapter_NilService(t *testing.T) {
	adapter := NewLogicEvaluatorAdapter(nil)
	_, err := adapter.Eval(context.Background(), "x", nil)
	if err == nil {
		t.Fatal("expected error for nil dry-run service")
	}
}

func TestLogicEvaluatorAdapter_UnknownLogic(t *testing.T) {
	dry := NewLogicDryRunService(StaticSnapshot{Model: &schema.OntologyModel{}}, nil)
	adapter := NewLogicEvaluatorAdapter(dry)
	_, err := adapter.Eval(context.Background(), "nope", nil)
	if err == nil {
		t.Fatal("expected error for unknown logic id")
	}
}
