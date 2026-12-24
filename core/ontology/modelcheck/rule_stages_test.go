package modelcheck

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func modelWithRuleSet(rs *schema.RuleSetDef) *schema.OntologyModel {
	m := modelWithLogic(cardLogic())
	m.LegacyScenarioPolicies = []schema.LegacyScenarioPolicyDef{{ID: "cap_routing", Name: "责任归属", RuleSet: rs}}
	return m
}

func TestRuleStagesReferenceIntegrity(t *testing.T) {
	ok := modelWithRuleSet(&schema.RuleSetDef{
		Rules: []string{"a", "b"},
		Stages: []schema.RuleStageDef{
			{Stage: 1, Name: "预处理", Rules: []string{"a"}},
			{Stage: 2, Name: "职责绑定", Rules: []string{"b"}},
		},
	})
	c := codes(ValidateModel(ok))
	for _, code := range []string{"cap.rule_stage_dangling", "cap.rule_unstaged", "cap.rule_stage_duplicate"} {
		if c[code] != 0 {
			t.Errorf("well-formed stages must not report %s", code)
		}
	}
}

// 段内引用了 rule_set.rules 之外的规则 → error。
func TestRuleStageDanglingRule(t *testing.T) {
	m := modelWithRuleSet(&schema.RuleSetDef{
		Rules:  []string{"a"},
		Stages: []schema.RuleStageDef{{Stage: 1, Name: "预处理", Rules: []string{"a", "ghost"}}},
	})
	if n := codes(ValidateModel(m))["cap.rule_stage_dangling"]; n != 1 {
		t.Errorf("cap.rule_stage_dangling = %d, want 1", n)
	}
}

// 声明了 stages 却漏掉某条规则 → 该规则永不被裁决，属于静默失效，必须告警。
func TestUnstagedRuleWarns(t *testing.T) {
	m := modelWithRuleSet(&schema.RuleSetDef{
		Rules:  []string{"a", "forgotten"},
		Stages: []schema.RuleStageDef{{Stage: 1, Name: "预处理", Rules: []string{"a"}}},
	})
	if n := codes(ValidateModel(m))["cap.rule_unstaged"]; n != 1 {
		t.Errorf("cap.rule_unstaged = %d, want 1", n)
	}
}

func TestRuleStageNumberChecks(t *testing.T) {
	dup := modelWithRuleSet(&schema.RuleSetDef{
		Rules: []string{"a", "b"},
		Stages: []schema.RuleStageDef{
			{Stage: 1, Name: "一", Rules: []string{"a"}},
			{Stage: 1, Name: "又一", Rules: []string{"b"}},
		},
	})
	if n := codes(ValidateModel(dup))["cap.rule_stage_duplicate"]; n != 1 {
		t.Errorf("cap.rule_stage_duplicate = %d, want 1", n)
	}

	zero := modelWithRuleSet(&schema.RuleSetDef{
		Rules:  []string{"a"},
		Stages: []schema.RuleStageDef{{Stage: 0, Name: "零", Rules: []string{"a"}}},
	})
	if n := codes(ValidateModel(zero))["cap.rule_stage_number_invalid"]; n != 1 {
		t.Errorf("cap.rule_stage_number_invalid = %d, want 1", n)
	}
}

// 不声明 stages 的既有 rule_set 不受影响 —— 分段是可选增量。
func TestNoStagesIsFine(t *testing.T) {
	m := modelWithRuleSet(&schema.RuleSetDef{Rules: []string{"a", "b"}})
	c := codes(ValidateModel(m))
	for code, n := range c {
		if n > 0 && len(code) > 9 && code[:9] == "cap.rule_" {
			t.Errorf("rule_set without stages must not report %s", code)
		}
	}
}
