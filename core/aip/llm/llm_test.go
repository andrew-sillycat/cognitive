package llm_test

import (
	"encoding/json"
	"strings"
	"testing"

	aipllm "dintal.io/harvest/aip/llm"
)

func TestPrepareToolSchemaForWireSanitizesAndPreservesOrder(t *testing.T) {
	raw := json.RawMessage(`{"type":"object","description":null,"properties":{"subject_id":{"type":"string","default":null},"as_of":{"type":"string","enum":["2026-12-25",null]}},"required":["subject_id"]}`)
	wire, err := aipllm.PrepareToolSchemaForWire(aipllm.ToolDefinition{
		Name:          "query_guarantee_review",
		RawParameters: raw,
	})
	if err != nil {
		t.Fatalf("PrepareToolSchemaForWire unexpected error: %v", err)
	}
	wireStr := string(wire)
	if strings.Contains(wireStr, `"description":null`) {
		t.Fatalf("expected nil optional description stripped, got %s", wireStr)
	}
	// Null instance values in default and enum must be preserved!
	if !strings.Contains(wireStr, `"default":null`) || !strings.Contains(wireStr, `"enum":["2026-12-25",null]`) {
		t.Fatalf("expected null instance data in default/enum preserved, got %s", wireStr)
	}
	// Source field order subject_id -> as_of must be preserved!
	if strings.Index(wireStr, `"subject_id"`) > strings.Index(wireStr, `"as_of"`) {
		t.Fatalf("expected raw property order preserved, got %s", wireStr)
	}
}

func TestPrepareToolSchemaForWireRejectsRootCombinatorsAndUndeclaredRequired(t *testing.T) {
	for _, kw := range []string{"oneOf", "anyOf", "allOf"} {
		_, err := aipllm.PrepareToolSchemaForWire(aipllm.ToolDefinition{
			Name: "bad_" + kw,
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{"id": map[string]any{"type": "string"}},
				kw:           []any{map[string]any{"required": []any{"id"}}},
			},
		})
		if err == nil || !aipllm.IsToolSchemaError(err) || !strings.Contains(err.Error(), kw) {
			t.Fatalf("expected root %s to fail closed with ToolSchemaError, got %v", kw, err)
		}
	}

	_, err := aipllm.PrepareToolSchemaForWire(aipllm.ToolDefinition{
		Name: "undeclared_req",
		Parameters: map[string]any{
			"type":       "object",
			"properties": map[string]any{"subject_id": map[string]any{"type": "string"}},
			"required":   []any{"subject_id", "ghost_field"},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "ghost_field") {
		t.Fatalf("expected undeclared required field error, got %v", err)
	}
}

func TestNormalizeDeferredSurfacePreventsAllDeferredRejection(t *testing.T) {
	allDeferred := []aipllm.ToolDefinition{
		{Name: "query_guarantee_review", DeferLoading: true},
		{Name: "query_collateral_ltv", DeferLoading: true},
	}
	norm := aipllm.NormalizeDeferredSurface(allDeferred)
	for _, d := range norm {
		if d.DeferLoading {
			t.Fatalf("expected DeferLoading cleared when all tools were deferred, got %+v", norm)
		}
	}
	// Original slice must remain unmutated
	if !allDeferred[0].DeferLoading {
		t.Fatal("NormalizeDeferredSurface must not mutate caller slice")
	}

	mixed := []aipllm.ToolDefinition{
		{Name: "ask_user", DeferLoading: false},
		{Name: "query_guarantee_review", DeferLoading: true},
	}
	normMixed := aipllm.NormalizeDeferredSurface(mixed)
	if !normMixed[1].DeferLoading {
		t.Fatal("expected DeferLoading retained when at least one non-deferred tool exists")
	}
}

func TestTokenUsageCanonicalTotalAndBudget(t *testing.T) {
	// ReasoningTokens is inside CompletionTokens and must NOT be double-counted.
	u1 := aipllm.TokenUsage{
		PromptTokens:        400,
		CacheReadTokens:     1600,
		CacheCreationTokens: 200,
		CompletionTokens:    500,
		ReasoningTokens:     320,
	}.WithCanonicalTotal()
	if u1.TotalTokens != 2700 {
		t.Fatalf("expected canonical total 2700, got %d", u1.TotalTokens)
	}
	if rate := u1.CacheHitRate(); rate < 0.72 || rate > 0.73 {
		t.Fatalf("expected cache hit rate ~0.727, got %f", rate)
	}

	// Larger provider-reported total is preserved.
	u2 := aipllm.TokenUsage{
		PromptTokens:     100,
		CompletionTokens: 50,
		TotalTokens:      180,
	}.WithCanonicalTotal()
	if u2.TotalTokens != 180 {
		t.Fatalf("expected larger provider total 180 preserved, got %d", u2.TotalTokens)
	}

	sum := u1.Add(u2)
	if sum.TotalTokens != 2880 {
		t.Fatalf("expected accumulated total 2880, got %d", sum.TotalTokens)
	}
	if err := sum.CheckBudget(3000); err != nil {
		t.Fatalf("expected within budget 3000, got %v", err)
	}
	if err := sum.CheckBudget(2800); err == nil {
		t.Fatal("expected CheckBudget(2800) to reject 2880 tokens")
	}
}

func TestHasTextualToolAttemptDistinguishesHallucinationFromCodeFence(t *testing.T) {
	hallucinated := "我将为您核查担保敞口：\n<tool_call name=\"guarantee_review\">{\"subject_id\":\"ORG-A\"}</tool_call>"
	if !aipllm.HasTextualToolAttempt(hallucinated) {
		t.Fatal("expected standalone <tool_call name=...> to be flagged")
	}

	fencedDoc := "工具调用示例：\n```xml\n<tool_call name=\"guarantee_review\">{\"subject_id\":\"ORG-A\"}</tool_call>\n```\n以上仅作语法说明。"
	if aipllm.HasTextualToolAttempt(fencedDoc) {
		t.Fatal("expected fenced markdown example NOT to be flagged as textual tool attempt")
	}
}
