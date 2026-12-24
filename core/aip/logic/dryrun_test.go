package logic

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type mockChat struct {
	response string
	query    string
	calls    int
}

func (m *mockChat) Chat(ctx context.Context, query string) (string, error) {
	m.calls++
	m.query = query
	return m.response, nil
}

func assertReasoningPromptUsesIntent(t *testing.T, chat *mockChat, intent, legacyDescription string) {
	t.Helper()
	want := "规则 Intent: " + intent
	if !strings.Contains(chat.query, want) {
		t.Fatalf("reasoning prompt does not contain exact LogicDef.Intent %q:\n%s", want, chat.query)
	}
	if legacyDescription != "" && strings.Contains(chat.query, legacyDescription) {
		t.Fatalf("reasoning prompt unexpectedly contains legacy Description %q:\n%s", legacyDescription, chat.query)
	}
}

func assertIntentRevision(t *testing.T, resp *DryRunResponse, intent string) {
	t.Helper()
	if got, want := resp.IntentRevision, schema.LogicIntentRevision(intent); got != want {
		t.Fatalf("IntentRevision = %q, want %q", got, want)
	}
}

func TestDryRunDeterministicMatched(t *testing.T) {
	model := &schema.OntologyModel{
		Logic: []schema.LogicDef{
			{
				ID:         "rule_deadline",
				Name:       "明确反馈日期生成时限",
				Intent:     "来文明确要求按日历日期反馈时，生成办理时限",
				LogicType:  "calculation",
				Resolution: schema.ResolutionDef{Kind: "deterministic"},
				AppliesTo:  "IncomingDocument",
				Reads:      []string{"IncomingDocument.body"},
				Writes:     []string{"DraftingOpinion.deadline"},
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "IncomingDocument.body", Operator: "contains_any", Value: []interface{}{"反馈", "报送"}},
						{Fact: "IncomingDocument.body", Operator: "has_explicit_calendar_date", Value: true},
					},
				},
				Evidence: &schema.LogicEvidenceDef{Required: true, SourceSpanRequired: true},
			},
		},
	}

	svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, nil)

	resp, err := svc.Run(context.Background(), DryRunRequest{
		LogicID: "rule_deadline",
		Input:   "请各单位于2026年6月20日前将反馈意见报送至办公室汇总。",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !resp.Matched {
		t.Errorf("expected matched, got not matched. Explanation: %s", resp.Explanation)
	}
	if resp.Resolution != "deterministic" {
		t.Errorf("Resolution = %q", resp.Resolution)
	}
	if resp.Confidence != 1.0 {
		t.Errorf("Confidence = %f", resp.Confidence)
	}
	if len(resp.EvidenceRefs) == 0 {
		t.Error("expected evidence refs")
	}
	if _, ok := resp.Result["DraftingOpinion.deadline"]; ok {
		t.Error("predicate supplied no deadline value")
	}
}

func TestDryRunDeterministicNotMatched(t *testing.T) {
	model := &schema.OntologyModel{
		Logic: []schema.LogicDef{
			{
				ID:         "rule_deadline",
				Name:       "明确反馈日期生成时限",
				Intent:     "只有明确日期的来文才生成办理时限",
				LogicType:  "calculation",
				Resolution: schema.ResolutionDef{Kind: "deterministic"},
				AppliesTo:  "IncomingDocument",
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "IncomingDocument.body", Operator: "contains_any", Value: []interface{}{"反馈", "报送"}},
						{Fact: "IncomingDocument.body", Operator: "has_explicit_calendar_date", Value: true},
					},
				},
			},
		},
	}

	svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, nil)

	// 有"反馈"但没有明确日期
	resp, err := svc.Run(context.Background(), DryRunRequest{
		LogicID: "rule_deadline",
		Input:   "请各单位收到后三日内反馈。",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if resp.Matched {
		t.Errorf("expected not matched, got matched. Explanation: %s", resp.Explanation)
	}
}

func TestDryRunModelNeverFallsBackToDefaultChat(t *testing.T) {
	for _, tc := range []struct {
		ref, flag string
	}{
		{"never-registered", "model_ref_not_found"},
		{"  ", "model_ref_missing"},
		{"model-v1", "model_executor_unavailable"},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			model := &schema.OntologyModel{
				ModelVersions: []schema.ModelVersionDef{{ID: "model-v1"}},
				Logic: []schema.LogicDef{{
					ID: "extract", Intent: "从报告中提取营业收入",
					Resolution: schema.ResolutionDef{Kind: schema.ResolutionModel},
					ModelRef:   tc.ref,
				}},
			}
			chat := &mockChat{response: "命中。"}
			svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, chat)
			resp, err := svc.Run(context.Background(), DryRunRequest{LogicID: "extract", Input: "合成报告"})
			if err != nil {
				t.Fatal(err)
			}
			if chat.calls != 0 {
				t.Errorf("default Chat called %d times, want zero", chat.calls)
			}
			if resp.Resolution != schema.ResolutionModel || resp.Status != DryRunStatusReview || resp.Matched ||
				resp.ReviewReason == "" || !slices.Contains(resp.ReviewFlags, tc.flag) {
				t.Fatalf("want model review with flag %q, got %+v", tc.flag, resp)
			}
		})
	}
}

func TestDryRunReasoningWithLLM(t *testing.T) {
	const (
		intent            = "INTENT-REASONING-EXACT: 判断来文是否涉及本单位职责"
		legacyDescription = "LEGACY-REASONING-DESCRIPTION"
	)
	model := &schema.OntologyModel{
		Logic: []schema.LogicDef{
			{
				ID:          "rule_inference",
				Name:        "职责匹配推理",
				Intent:      intent,
				Description: legacyDescription,
				LogicType:   "inference",
				Resolution:  schema.ResolutionDef{Kind: "reasoning"},
				AppliesTo:   "Task",
				Reads:       []string{"IncomingDocument.body"},
				Writes:      []string{"RoutingPlan.departments"},
			},
		},
	}

	chat := &mockChat{response: "命中。来文明确提到传染病防控工作，属于疾控科职责范围。证据片段：'加强传染病防控工作'"}
	svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, chat)

	resp, err := svc.Run(context.Background(), DryRunRequest{
		LogicID: "rule_inference",
		Input:   "关于加强传染病防控工作的通知",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !resp.Matched {
		t.Errorf("expected matched via LLM")
	}
	if resp.Resolution != "reasoning" {
		t.Errorf("Resolution = %q", resp.Resolution)
	}
	if resp.Confidence != 0 || len(resp.Result) != 0 {
		t.Errorf("reasoning must not invent writes or confidence, got %f", resp.Confidence)
	}
	assertIntentRevision(t, resp, intent)
	assertReasoningPromptUsesIntent(t, chat, intent, legacyDescription)
}

func TestDryRunReasoningNoLLM(t *testing.T) {
	model := &schema.OntologyModel{
		Logic: []schema.LogicDef{
			{
				ID:         "rule_inference",
				Name:       "推理规则",
				Intent:     "判断输入是否满足推理规则",
				LogicType:  "inference",
				Resolution: schema.ResolutionDef{Kind: "reasoning"},
				AppliesTo:  "Task",
			},
		},
	}

	// 不配置 LLM
	svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, nil)

	resp, err := svc.Run(context.Background(), DryRunRequest{
		LogicID: "rule_inference",
		Input:   "测试输入",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if resp.Matched {
		t.Error("should not match without LLM")
	}
	if len(resp.ReviewFlags) == 0 || resp.ReviewFlags[0] != "no_llm_configured" {
		t.Errorf("ReviewFlags = %v, want [no_llm_configured]", resp.ReviewFlags)
	}
	assertIntentRevision(t, resp, "判断输入是否满足推理规则")
}

func TestDryRunRejectsMissingIntent(t *testing.T) {
	model := &schema.OntologyModel{Logic: []schema.LogicDef{{
		ID: "missing_intent", Name: "缺失 Intent", Intent: "   ", LogicType: "inference",
		Resolution: schema.ResolutionDef{Kind: schema.ResolutionReasoning},
	}}}
	svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, &mockChat{response: `{}`})
	if _, err := svc.Run(context.Background(), DryRunRequest{LogicID: "missing_intent", Input: "test"}); err == nil || !strings.Contains(err.Error(), "intent is required") {
		t.Fatalf("Run error = %v, want missing Intent rejection", err)
	}
}

func TestDryRunHybridFallsBackToReasoning(t *testing.T) {
	const (
		intent            = "INTENT-HYBRID-EXACT: 条件失败后执行受约束的推理兜底"
		legacyDescription = "LEGACY-HYBRID-DESCRIPTION"
	)
	model := &schema.OntologyModel{
		Logic: []schema.LogicDef{
			{
				ID:          "rule_hybrid",
				Name:        "混合规则",
				Intent:      intent,
				Description: legacyDescription,
				LogicType:   "inference",
				Resolution:  schema.ResolutionDef{Kind: "hybrid"},
				AppliesTo:   "Task",
				Reads:       []string{"Task.content"},
				Writes:      []string{"RoutingPlan.departments"},
				Condition: &schema.LogicConditionDef{
					All: []schema.LogicPredicateDef{
						{Fact: "Task.content", Operator: "contains_any", Value: []interface{}{"绝对不会出现的词"}},
					},
				},
			},
		},
	}

	chat := &mockChat{response: "命中。虽然条件未满足，但根据 intent 判断该规则应该命中。"}
	svc := NewLogicDryRunService(&mockLogicSnapshot{model: model}, chat)

	resp, err := svc.Run(context.Background(), DryRunRequest{
		LogicID: "rule_hybrid",
		Input:   "关于加强基层治理的通知",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !resp.Matched {
		t.Error("hybrid should fallback to reasoning and match")
	}
	if resp.Resolution != "hybrid" {
		t.Errorf("Resolution = %q", resp.Resolution)
	}
	assertIntentRevision(t, resp, intent)
	assertReasoningPromptUsesIntent(t, chat, intent, legacyDescription)
}

func TestParseReasoningVerdict(t *testing.T) {
	cases := []struct {
		answer string
		want   bool
	}{
		{"1. 命中\n2. 原因：涉及电子信息产业", true},
		{"1. 未命中\n2. 原因：来文未涉及本单位职责", false},
		{"1. 不命中", false},
		{"未命中。理由是没有明确日期。", false},
		{"matched", true},
		{"not matched", false},
		{"命中。虽然条件未满足，但根据 intent 判断该规则应该命中。", true},
	}
	for _, c := range cases {
		if got := parseReasoningVerdict(c.answer); got != c.want {
			t.Errorf("parseReasoningVerdict(%q) = %v, want %v", c.answer, got, c.want)
		}
	}
}
