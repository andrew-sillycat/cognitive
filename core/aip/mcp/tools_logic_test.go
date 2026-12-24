package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// fakeLogicEval 实现 LogicToolEvaluator，回声入参 + 固定输出，便于断言。
type fakeLogicEval struct {
	lastRef    string
	lastInputs map[string]any
}

func (f *fakeLogicEval) Eval(_ context.Context, logicRef string, inputs map[string]any) (map[string]any, error) {
	f.lastRef = logicRef
	f.lastInputs = inputs
	return map[string]any{"result": "42", "_matched": true}, nil
}

func sampleModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Logic: []schema.LogicDef{
			{
				ID: "calc_cost", Name: "成本计算", Intent: "计算维修成本", LogicType: "calculation",
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic},
				Reads:      []string{"Equipment.base_cost", "Equipment.hours"},
			},
			{
				ID: "validate_state", Name: "状态校验", Intent: "校验设备合规", LogicType: "validation",
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionHybrid},
				Reads:      []string{"Equipment.state"},
			},
			{
				ID: "assess_risk", Name: "风险研判", Intent: "判断风险等级", LogicType: "inference",
				Resolution: schema.ResolutionDef{Kind: schema.ResolutionReasoning},
			},
		},
	}
}

func TestBuildLogicTools_FiltersReasoningOnly(t *testing.T) {
	tools, handlers := BuildLogicTools(sampleModel(), &fakeLogicEval{})
	if len(tools) != 2 {
		t.Fatalf("got %d tools, want 2 (reasoning-only excluded)", len(tools))
	}
	names := map[string]bool{}
	for _, tl := range tools {
		names[tl.Name] = true
	}
	if !names["logic_calc_cost"] || !names["logic_validate_state"] {
		t.Errorf("missing expected tools: %v", names)
	}
	if names["logic_assess_risk"] {
		t.Error("reasoning-only logic must not be exposed as a function tool")
	}
	if _, ok := handlers["logic_calc_cost"]; !ok {
		t.Error("handler missing for logic_calc_cost")
	}
}

func TestBuildLogicTools_DescriptionUsesIntent(t *testing.T) {
	model := sampleModel()
	const (
		intent            = "INTENT-ONLY: calculate the audited maintenance cost"
		legacyDescription = "LEGACY-DESCRIPTION: do not expose this as the tool contract"
	)
	model.Logic[0].Intent = intent
	model.Logic[0].Description = legacyDescription

	tools, _ := BuildLogicTools(model, &fakeLogicEval{})
	for _, tool := range tools {
		if tool.Name != "logic_calc_cost" {
			continue
		}
		if tool.Description != intent {
			t.Fatalf("tool description = %q, want LogicDef.Intent %q (legacy Description was %q)", tool.Description, intent, legacyDescription)
		}
		if got := tool.Annotations["intentRevision"]; got != schema.LogicIntentRevision(intent) {
			t.Fatalf("tool intentRevision = %v, want %q", got, schema.LogicIntentRevision(intent))
		}
		return
	}
	t.Fatal("logic_calc_cost tool not built")
}

func TestBuildLogicTools_MissingIntentIsNotExposed(t *testing.T) {
	model := sampleModel()
	model.Logic[0].Intent = "   "
	model.Logic[0].Description = "legacy description must not become the tool contract"
	tools, handlers := BuildLogicTools(model, &fakeLogicEval{})
	for _, tool := range tools {
		if tool.Name == "logic_calc_cost" {
			t.Fatal("Logic without Intent must not be exposed as a tool")
		}
	}
	if _, ok := handlers["logic_calc_cost"]; ok {
		t.Fatal("Logic without Intent must not have a handler")
	}
}

func TestBuildLogicTools_SchemaNoTenant(t *testing.T) {
	model := sampleModel()
	model.Logic[0].Reads = append(model.Logic[0].Reads, "tenant_id")
	tools, _ := BuildLogicTools(model, &fakeLogicEval{})
	for _, tl := range tools {
		if strings.Contains(string(tl.InputSchema), "tenant_id") {
			t.Errorf("tool %s inputSchema must not contain tenant_id: %s", tl.Name, tl.InputSchema)
		}
		// inputSchema 必须是合法 JSON object
		var m map[string]any
		if err := json.Unmarshal(tl.InputSchema, &m); err != nil {
			t.Errorf("tool %s inputSchema invalid json: %v", tl.Name, err)
		}
	}
}

func TestLogicToolHandler_RequiresAuth(t *testing.T) {
	_, handlers := BuildLogicTools(sampleModel(), &fakeLogicEval{})
	h := handlers["logic_calc_cost"]
	// 无 auth 上下文 → 拒绝
	res := h(context.Background(), json.RawMessage(`{}`))
	if !res.IsError {
		t.Error("expected unauthenticated error without AuthContext")
	}
}

func TestLogicToolHandler_Executes(t *testing.T) {
	fake := &fakeLogicEval{}
	_, handlers := BuildLogicTools(sampleModel(), fake)
	h := handlers["logic_calc_cost"]
	ctx := WithAuth(context.Background(), AuthContext{Subject: "u1", TenantID: "t1"})
	res := h(ctx, json.RawMessage(`{"Equipment.base_cost":"5000","tenant_id":"evil"}`))
	if res.IsError {
		t.Fatalf("unexpected error result: %v", res.Content)
	}
	if fake.lastRef != "calc_cost" {
		t.Errorf("eval called with ref %q, want calc_cost", fake.lastRef)
	}
	// tenant_id 必须被剔除，绝不透传给求值。
	if _, leaked := fake.lastInputs["tenant_id"]; leaked {
		t.Error("tenant_id must be stripped before eval")
	}
	if fake.lastInputs["Equipment.base_cost"] != "5000" {
		t.Errorf("input not passed through: %v", fake.lastInputs)
	}
	var output map[string]any
	if len(res.Content) != 1 || json.Unmarshal([]byte(res.Content[0].Text), &output) != nil {
		t.Fatalf("unexpected tool output: %#v", res.Content)
	}
	if got := output["_intent_revision"]; got != schema.LogicIntentRevision("计算维修成本") {
		t.Errorf("tool output intent revision = %v, want %q", got, schema.LogicIntentRevision("计算维修成本"))
	}
}

func TestBuildLogicTools_NilGuards(t *testing.T) {
	if tools, h := BuildLogicTools(nil, &fakeLogicEval{}); tools != nil || h != nil {
		t.Error("nil model should yield nil")
	}
	if tools, h := BuildLogicTools(sampleModel(), nil); tools != nil || h != nil {
		t.Error("nil evaluator should yield nil")
	}
}

// 负向下界属于 tool 契约：只发 Intent 等于给 LLM 一个没有下界的函数。
func TestBuildLogicTools_DescriptionCarriesNegativeBounds(t *testing.T) {
	model := sampleModel()
	model.Logic[0].Prohibitions = []string{"不得把预估值当审定值"}
	model.Logic[0].Boundaries = []string{"未完成审计的期间"}
	model.Logic[0].ReviewWhen = []string{"审定口径缺失"}

	tools, _ := BuildLogicTools(model, &fakeLogicEval{})
	for _, tool := range tools {
		if tool.Name != "logic_calc_cost" {
			continue
		}
		for _, want := range []string{
			model.Logic[0].Intent,
			"禁止推理", "不得把预估值当审定值",
			"不适用范围", "未完成审计的期间",
			"转人工", "审定口径缺失",
		} {
			if !strings.Contains(tool.Description, want) {
				t.Errorf("tool description missing %q:\n%s", want, tool.Description)
			}
		}
		return
	}
	t.Fatal("logic_calc_cost tool not built")
}
