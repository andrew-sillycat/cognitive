package logic

import (
	"context"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 决策知识卡的语义完整性依赖负向下界：prohibitions / boundaries / review_when。
// 这一组测试锁住「元模型有字段 → prompt 真的发出去 → 三态真的回来」的全链路，
// 防止字段加了但 reasoning prompt 不发（那等于没加）。

func cardStyleLogic() schema.LogicDef {
	return schema.LogicDef{
		ID:         "card_co_territory",
		Name:       "属地实施协办资格",
		Intent:     "识别当前事项是否存在实质性属地落地执行义务，并生成层级相对的协办角色槽",
		LogicType:  "inference",
		Resolution: schema.ResolutionDef{Kind: schema.ResolutionReasoning},
		AppliesTo:  "WorkItem",
		Priority:   40,
		Strength:   schema.StrengthFirm,
		OnConflict: schema.ConflictRequireHumanReview,
		Reads:      []string{"WorkItem.action", "WorkItem.jurisdiction"},
		Output:     &schema.LogicPortDef{Name: "territory_role_slot", Type: "RoleSlot"},
		Prohibitions: []string{
			"知识卡不得直接指定具体单位",
			"仅因事项发生在某地、出现收件名单或机制成员身份不得生成属地执行角色",
		},
		Boundaries: []string{
			"全域统一政策但没有末端执行动作",
			"地点只是背景、抄送、参会或列席信息",
		},
		ReviewWhen: []string{"只有属地弱线索，无法确认独立落地任务"},
		Retrieval: &schema.LogicRetrievalDef{
			SurfaceCues: []string{"排查", "巡查", "整治", "现场处置"},
		},
		Evidence: &schema.LogicEvidenceDef{Required: true, SourceSpanRequired: true},
	}
}

func cardModel() *schema.OntologyModel {
	return &schema.OntologyModel{Logic: []schema.LogicDef{cardStyleLogic()}}
}

// 负向约束必须进 reasoning prompt —— 这是卡片全部价值所在。
func TestReasoningPromptCarriesNegativeBounds(t *testing.T) {
	chat := &mockChat{response: "1. 命中\n2. 原因：原文要求街道办现场排查"}
	svc := NewLogicDryRunService(&mockLogicSnapshot{model: cardModel()}, chat)

	if _, err := svc.Run(context.Background(), DryRunRequest{
		LogicID: "card_co_territory",
		Input:   "请各街道办对辖区内老旧管线开展现场排查并反馈进展。",
	}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	for _, want := range []string{
		"【禁止推理】",
		"知识卡不得直接指定具体单位",
		"【边界与反例】",
		"地点只是背景、抄送、参会或列席信息",
		"【转人工条件】",
		"只有属地弱线索，无法确认独立落地任务",
		"命中/未命中/转人工",
	} {
		if !strings.Contains(chat.query, want) {
			t.Errorf("reasoning prompt missing %q\nprompt:\n%s", want, chat.query)
		}
	}
}

// LLM 回答转人工 → status=review，且不能被当成 unmatched。
func TestReasoningReviewVerdictYieldsReviewStatus(t *testing.T) {
	chat := &mockChat{response: "1. 转人工\n2. 原因：只有属地弱线索，无法确认独立落地任务"}
	svc := NewLogicDryRunService(&mockLogicSnapshot{model: cardModel()}, chat)

	resp, err := svc.Run(context.Background(), DryRunRequest{
		LogicID: "card_co_territory",
		Input:   "该项工作在福田区范围内推进。",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if resp.Status != DryRunStatusReview {
		t.Errorf("Status = %q, want review", resp.Status)
	}
	if resp.Matched {
		t.Error("review must not be reported as matched")
	}
	if resp.ReviewReason == "" {
		t.Error("review must carry a reason")
	}
}

// 语义 operator 无法确定性求值 → 必须 review，绝不能静默判未命中。
func TestSemanticOperatorGoesToReviewNotUnmatched(t *testing.T) {
	logic := cardStyleLogic()
	logic.Resolution = schema.ResolutionDef{Kind: schema.ResolutionDeterministic}
	logic.Condition = &schema.LogicConditionDef{
		All: []schema.LogicPredicateDef{
			{Fact: "WorkItem.action", Operator: "non_empty"},
			{Fact: "WorkItem.jurisdiction", Operator: "specific_or_level_relative_territory"},
		},
	}
	model := &schema.OntologyModel{Logic: []schema.LogicDef{logic}}
	svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, nil)

	resp, err := svc.Run(context.Background(), DryRunRequest{
		LogicID: "card_co_territory",
		Input:   "请各街道办开展现场排查。",
		Context: map[string]string{"WorkItem.action": "排查", "WorkItem.jurisdiction": "辖区"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if resp.Status != DryRunStatusReview {
		t.Fatalf("Status = %q, want review (semantic operator is undecidable)", resp.Status)
	}
	if !containsStr(resp.ReviewFlags, "undecidable_predicate") {
		t.Errorf("ReviewFlags = %v, want undecidable_predicate", resp.ReviewFlags)
	}
}

// 未知 operator 同样转 review —— 拼错的 operator 不能表现为"规则未命中"。
func TestUnknownOperatorGoesToReview(t *testing.T) {
	logic := cardStyleLogic()
	logic.Resolution = schema.ResolutionDef{Kind: schema.ResolutionDeterministic}
	logic.Condition = &schema.LogicConditionDef{
		All: []schema.LogicPredicateDef{{Fact: "WorkItem.action", Operator: "totally_made_up_op"}},
	}
	model := &schema.OntologyModel{Logic: []schema.LogicDef{logic}}
	svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, nil)

	resp, err := svc.Run(context.Background(), DryRunRequest{LogicID: "card_co_territory", Input: "任意"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if resp.Status != DryRunStatusReview {
		t.Errorf("Status = %q, want review for unknown operator", resp.Status)
	}
}

// 卡片新增的 12 个 operator 全量覆盖（语义类除外，它们走 review）。
func TestCardOperatorsAreEvaluable(t *testing.T) {
	facts := map[string]string{
		"f.multi":  "排查、巡查、整治",
		"f.single": "current_required",
		"f.blank":  "",
	}
	cases := []struct {
		name string
		p    schema.LogicPredicateDef
		want bool
	}{
		{"in 命中", schema.LogicPredicateDef{Fact: "f.single", Operator: "in", Value: []interface{}{"current_required", "current_conditional"}}, true},
		{"in 未命中", schema.LogicPredicateDef{Fact: "f.single", Operator: "in", Value: []interface{}{"historical"}}, false},
		{"intersects 命中", schema.LogicPredicateDef{Fact: "f.multi", Operator: "intersects", Value: []interface{}{"整治", "审批"}}, true},
		{"intersects 未命中", schema.LogicPredicateDef{Fact: "f.multi", Operator: "intersects", Value: []interface{}{"审批"}}, false},
		{"non_empty", schema.LogicPredicateDef{Fact: "f.multi", Operator: "non_empty"}, true},
		{"non_empty 空", schema.LogicPredicateDef{Fact: "f.blank", Operator: "non_empty"}, false},
		{"empty", schema.LogicPredicateDef{Fact: "f.blank", Operator: "empty"}, true},
		{"missing_or_unbound", schema.LogicPredicateDef{Fact: "f.blank", Operator: "missing_or_unbound"}, true},
		{"count_gte 命中", schema.LogicPredicateDef{Fact: "f.multi", Operator: "count_gte", Value: 3}, true},
		{"count_gte 未命中", schema.LogicPredicateDef{Fact: "f.multi", Operator: "count_gte", Value: 4}, false},
		{"contains", schema.LogicPredicateDef{Fact: "f.multi", Operator: "contains", Value: []interface{}{"巡查"}}, true},
	}
	for _, c := range cases {
		got, undec := evalPredicate(c.p, facts, "")
		if undec {
			t.Errorf("%s: operator %q reported undecidable, want evaluable", c.name, c.p.Operator)
			continue
		}
		if got != c.want {
			t.Errorf("%s: evalPredicate = %v, want %v", c.name, got, c.want)
		}
	}
	for op := range semanticOperators {
		if _, undec := evalPredicate(schema.LogicPredicateDef{Fact: "f.multi", Operator: op}, facts, ""); !undec {
			t.Errorf("semantic operator %q must be undecidable", op)
		}
	}
}

// 目录页要能看出治理缺口，且缺负向下界的 reasoning 不得显示为"就绪"。
func TestGovernanceGapAndStatusForReasoningWithoutProhibitions(t *testing.T) {
	bare := cardStyleLogic()
	bare.ID = "card_bare"
	bare.Prohibitions = nil
	bare.ReviewWhen = nil
	model := &schema.OntologyModel{Logic: []schema.LogicDef{cardStyleLogic(), bare}}
	svc := NewLogicListService(&mockLogicSnapshot{model: model})

	resp, err := svc.ListLogics(context.Background(), LogicListParams{})
	if err != nil {
		t.Fatalf("ListLogics: %v", err)
	}
	byID := map[string]LogicListItem{}
	for _, it := range resp.Items {
		byID[it.ID] = it
	}
	full, lean := byID["card_co_territory"], byID["card_bare"]

	if full.Status != "ready" {
		t.Errorf("complete card Status = %q, want ready", full.Status)
	}
	if len(full.Prohibitions) != 2 || len(full.ReviewWhen) != 1 {
		t.Errorf("negative bounds not projected: prohibitions=%v review_when=%v", full.Prohibitions, full.ReviewWhen)
	}
	if full.Retrieval == nil || len(full.Retrieval.SurfaceCues) != 4 {
		t.Errorf("retrieval profile not projected: %+v", full.Retrieval)
	}
	if full.ResolutionLabel != "智能裁决" {
		t.Errorf("ResolutionLabel = %q", full.ResolutionLabel)
	}
	if lean.Status != "review" {
		t.Errorf("reasoning without prohibitions Status = %q, want review", lean.Status)
	}
	if len(lean.GovernanceGap) < 2 {
		t.Errorf("GovernanceGap = %v, want gaps for prohibitions and review_when", lean.GovernanceGap)
	}
}
