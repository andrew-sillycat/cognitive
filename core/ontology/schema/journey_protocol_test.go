package schema

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestParseJourneyRef(t *testing.T) {
	tests := []struct {
		name      string
		blockType string
		raw       string
		wantID    string
		wantVer   string
		wantErr   bool
	}{
		{name: "policy", blockType: "policy", raw: "rule://RULE_FACILITY_COLLATERAL_LTV@1.0.0", wantID: "RULE_FACILITY_COLLATERAL_LTV", wantVer: "1.0.0"},
		{name: "function tool", blockType: "tool", raw: "function://credit/calc_ltv@1.1.0", wantID: "credit/calc_ltv", wantVer: "1.1.0"},
		{name: "action tool", blockType: "tool", raw: "action://confirm_collateral_ltv_margin", wantID: "confirm_collateral_ltv_margin"},
		{name: "skill", blockType: "skill", raw: "skill://skill_collateral_ltv@1.0.0", wantID: "skill_collateral_ltv", wantVer: "1.0.0"},
		{name: "response", blockType: "response", raw: "skill://credit.reviewer-language@1.0.0", wantID: "credit.reviewer-language", wantVer: "1.0.0"},
		{name: "oag scope", blockType: "oag_scope", raw: "oag_scope://credit/collateral", wantID: "credit/collateral"},
		{name: "glossary", blockType: "glossary", raw: "glossary://credit/core-terms", wantID: "credit/core-terms"},
		{name: "workflow", blockType: "workflow", raw: "workflow://credit/evidence-intake@1.4.0", wantID: "credit/evidence-intake", wantVer: "1.4.0"},
		{name: "memory", blockType: "memory", raw: "memory://credit/matter-memory@1.0.0", wantID: "credit/matter-memory", wantVer: "1.0.0"},
		{name: "knowledge", blockType: "knowledge", raw: "knowledge://credit/guideline@3.0.0", wantID: "credit/guideline", wantVer: "3.0.0"},
		{name: "floating policy rejected", blockType: "policy", raw: "rule://RULE_LTV", wantErr: true},
		{name: "action version rejected", blockType: "tool", raw: "action://confirm_ltv@1.0.0", wantErr: true},
		{name: "wrong tool scheme", blockType: "tool", raw: "skill://skill_ltv@1.0.0", wantErr: true},
		{name: "response cannot masquerade as skill", blockType: "skill", raw: "response://reviewer-language@1.0.0", wantErr: true},
		{name: "leading slash rejected", blockType: "oag_scope", raw: "oag_scope:///credit", wantErr: true},
		{name: "trailing slash rejected", blockType: "oag_scope", raw: "oag_scope://credit/", wantErr: true},
		{name: "double slash rejected", blockType: "oag_scope", raw: "oag_scope://credit//collateral", wantErr: true},
		{name: "empty version rejected", blockType: "skill", raw: "skill://skill_ltv@", wantErr: true},
		{name: "duplicate version separator rejected", blockType: "skill", raw: "skill://skill_ltv@1.0.0@2.0.0", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseJourneyRef(tc.blockType, tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseJourneyRef(%q, %q) unexpectedly succeeded: %+v", tc.blockType, tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseJourneyRef(%q, %q): %v", tc.blockType, tc.raw, err)
			}
			if got.ID != tc.wantID || got.Version != tc.wantVer {
				t.Fatalf("ParseJourneyRef = %+v, want id=%q version=%q", got, tc.wantID, tc.wantVer)
			}
		})
	}
}

func TestParseActionRefRejectsMalformedPaths(t *testing.T) {
	for _, raw := range []string{
		"", "action://", "action:///confirm_ltv", "action://confirm_ltv/",
		"action://credit//confirm_ltv", "action://confirm_ltv@1.0.0",
		"function://confirm_ltv", "action://confirm ltv",
	} {
		if id, err := ParseActionRef(raw); err == nil {
			t.Fatalf("ParseActionRef(%q) = %q, want error", raw, id)
		}
	}
	if id, err := ParseActionRef("action://confirm_collateral_ltv_margin"); err != nil || id != "confirm_collateral_ltv_margin" {
		t.Fatalf("ParseActionRef valid = %q, %v", id, err)
	}
}

func TestConditionExprDepthAndThreeValuedMissingFacts(t *testing.T) {
	expr := ConditionExpr{Fact: &FactComparePredicate{PropertyRef: "lien_rank", Operator: "exists"}}
	for i := 0; i < MaxConditionDepth+1; i++ {
		child := expr
		expr = ConditionExpr{Not: &child}
	}
	if err := expr.ValidateShape(); err == nil || !strings.Contains(err.Error(), "nesting") {
		t.Fatalf("deep condition should be rejected, got %v", err)
	}

	missingCtx := ConditionEvaluationContext{Facts: map[string]any{}}
	for _, op := range []string{"exists", "not_null", "is_null", "eq", "ne"} {
		condition := &ConditionExpr{Fact: &FactComparePredicate{PropertyRef: "missing", Operator: op, Value: "x"}}
		if got := EvaluateCondition(condition, missingCtx); got != TruthUnknown {
			t.Fatalf("missing fact with %s = %s, want unknown", op, got)
		}
	}

	presentNil := ConditionEvaluationContext{Facts: map[string]any{"missing": nil}}
	if got := EvaluateCondition(&ConditionExpr{Fact: &FactComparePredicate{PropertyRef: "missing", Operator: "is_null"}}, presentNil); got != TruthTrue {
		t.Fatalf("present null fact is_null = %s, want true", got)
	}
	if got := EvaluateCondition(&ConditionExpr{Fact: &FactComparePredicate{PropertyRef: "missing", Operator: "exists"}}, presentNil); got != TruthTrue {
		t.Fatalf("present null fact exists = %s, want true", got)
	}
	if got := EvaluateCondition(&ConditionExpr{Fact: &FactComparePredicate{PropertyRef: "missing", Operator: "not_null"}}, presentNil); got != TruthFalse {
		t.Fatalf("present null fact not_null = %s, want false", got)
	}
}

func TestEvaluateConditionTruthTables(t *testing.T) {
	if got := TruthAll(TruthTrue, TruthUnknown); got != TruthUnknown {
		t.Fatalf("true AND unknown = %s", got)
	}
	if got := TruthAll(TruthUnknown, TruthFalse); got != TruthFalse {
		t.Fatalf("unknown AND false = %s", got)
	}
	if got := TruthAny(TruthUnknown, TruthTrue); got != TruthTrue {
		t.Fatalf("unknown OR true = %s", got)
	}
	if got := TruthNot(TruthUnknown); got != TruthUnknown {
		t.Fatalf("NOT unknown = %s", got)
	}
	expr := ConditionExpr{Evidence: &EvidencePresentPredicate{MaterialCode: "M56"}}
	for _, state := range []EvidenceAvailability{EvidenceMissing, EvidenceExpired, EvidenceUnverified, EvidenceConflict, EvidenceUnknown} {
		if got := EvaluateCondition(&expr, ConditionEvaluationContext{Evidence: map[string]EvidenceAvailability{"M56": state}}); got != TruthUnknown {
			t.Fatalf("evidence %s = %s, want unknown", state, got)
		}
	}
	if got := EvaluateCondition(&expr, ConditionEvaluationContext{Evidence: map[string]EvidenceAvailability{"M56": EvidenceInvalid}}); got != TruthFalse {
		t.Fatalf("invalid evidence = %s, want false", got)
	}
	if got := EvaluateCondition(&expr, ConditionEvaluationContext{Evidence: map[string]EvidenceAvailability{"M56": EvidenceValid}}); got != TruthTrue {
		t.Fatalf("valid evidence = %s, want true", got)
	}
}

func TestJourneyExactAmounts(t *testing.T) {
	ctx := ConditionEvaluationContext{Facts: map[string]any{"fen": int64(9007199254740993)}}
	p := &FactComparePredicate{PropertyRef: "fen", Operator: "gt", Value: int64(9007199254740992)}
	expr := &ConditionExpr{Fact: p}
	if EvaluateCondition(expr, ctx) != TruthTrue {
		t.Fatal("adjacent money_fen amounts were rounded together")
	}
	p.Operator = "eq"
	if EvaluateCondition(expr, ctx) != TruthFalse {
		t.Fatal("inexact equality")
	}
	p.Operator = "ne"
	p.Value = nil
	if EvaluateCondition(expr, ctx) != TruthUnknown {
		t.Fatal("missing comparison value granted a transition")
	}
	for _, op := range []string{"eq", "in"} {
		p.Operator, p.Value = op, int64(9007199254740993)
		if op == "in" {
			p.Value = []any{p.Value}
		}
		raw, err := json.Marshal(expr)
		if err != nil {
			t.Fatal(err)
		}
		var stored, published ConditionExpr
		if err = json.Unmarshal(raw, &stored); err != nil || EvaluateCondition(&stored, ctx) != TruthTrue {
			t.Fatalf("%s lost a fen on JSON readback: %s, %v", op, raw, err)
		}
		doc, err := yaml.Marshal(stored)
		if err != nil {
			t.Fatal(err)
		}
		if err = yaml.Unmarshal(doc, &published); err != nil || EvaluateCondition(&published, ctx) != TruthTrue {
			t.Fatalf("%s lost a fen at publish: %s, %v", op, doc, err)
		}
		again, err := json.Marshal(published)
		if err != nil || string(again) != string(raw) {
			t.Fatalf("changed contract: %s -> %s", raw, again)
		}
	}
}
