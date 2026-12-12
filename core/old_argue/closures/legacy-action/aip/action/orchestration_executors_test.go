package action

import (
	"context"
	"errors"
	"testing"

	"dintal.io/harvest/aip/recall"
	"dintal.io/ontology/schema"
)

func TestDeterministicExecutorRegisteredHandler(t *testing.T) {
	ex := NewDeterministicExecutor()
	ex.Register("parse_csv", func(_ context.Context, in BlockInput) (map[string]any, error) {
		cols, sample, err := ParseCSVColumns(in.Data["content"].(string))
		if err != nil {
			return nil, err
		}
		return map[string]any{"columns": cols, "sample": sample}, nil
	})

	out, err := ex.Execute(context.Background(), schema.ActionDef{ID: "parse_csv"},
		BlockInput{Data: map[string]any{"content": "name,age\n张三,30"}})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	cols := out.Data["columns"].([]string)
	if len(cols) != 2 || cols[0] != "name" || cols[1] != "age" {
		t.Errorf("columns = %v, want [name age]", cols)
	}
	if out.ResolvedBy != recall.RecallResolvedLexical {
		t.Errorf("ResolvedBy = %q", out.ResolvedBy)
	}
}

func TestDeterministicExecutorPassthrough(t *testing.T) {
	ex := NewDeterministicExecutor()
	in := BlockInput{Data: map[string]any{"x": 1}}
	out, err := ex.Execute(context.Background(), schema.ActionDef{ID: "no_handler"}, in)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	// 未注册 handler → 透传 + 标 gap 证据
	if out.Data["x"] != 1 {
		t.Errorf("passthrough lost data: %v", out.Data)
	}
	if len(out.Evidence) == 0 || out.Evidence[0] == "" {
		t.Error("expected passthrough evidence marker")
	}
}

func TestValidateExecutorRejectsEmpty(t *testing.T) {
	ex := NewValidateExecutor()
	_, err := ex.Execute(context.Background(), schema.ActionDef{ID: "v"}, BlockInput{Data: map[string]any{}})
	if err == nil {
		t.Fatal("validate should reject empty upstream output")
	}
}

// fakeChat 框架 LLM 桩（不 import LLM SDK，验证隔离与产出挂载）。
type fakeChat struct {
	lastPrompt string
	resp       string
	err        error
}

func (c *fakeChat) Chat(_ context.Context, prompt string) (string, error) {
	c.lastPrompt = prompt
	return c.resp, c.err
}

func TestLLMExecutorChatAndContextIsolation(t *testing.T) {
	chat := &fakeChat{resp: "分类:全局性工作"}
	ex := NewLLMExecutor(chat, nil)

	in := BlockInput{
		Data:        map[string]any{"clean_struct": "标题+正文"},
		ContextView: map[string]any{"allowed_entities": "Department"},
	}
	out, err := ex.Execute(context.Background(), schema.ActionDef{ID: "classify", Name: "来文分类"}, in)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Data["result"] != "分类:全局性工作" {
		t.Errorf("result = %v", out.Data["result"])
	}
	if out.ResolvedBy != "llm" {
		t.Errorf("ResolvedBy = %q, want llm", out.ResolvedBy)
	}
	// prompt 只含 block input + context_view，不含外部全量（隔离边界）
	if chat.lastPrompt == "" || !contains(chat.lastPrompt, "来文分类") {
		t.Errorf("prompt missing block context: %q", chat.lastPrompt)
	}
}

func TestLLMExecutorNilChat(t *testing.T) {
	ex := NewLLMExecutor(nil, nil)
	_, err := ex.Execute(context.Background(), schema.ActionDef{ID: "x"}, BlockInput{Data: map[string]any{"a": 1}})
	if err == nil {
		t.Fatal("expected error when chat client nil")
	}
}

func TestLLMExecutorChatError(t *testing.T) {
	ex := NewLLMExecutor(&fakeChat{err: errors.New("timeout")}, nil)
	_, err := ex.Execute(context.Background(), schema.ActionDef{ID: "x"}, BlockInput{Data: map[string]any{"a": 1}})
	if err == nil {
		t.Fatal("expected chat error propagated")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// --- llm block 输出结构化解析（Phase: structured output）---

func TestLLMExecutorParsesJSONToFields(t *testing.T) {
	chat := &fakeChat{resp: `{"department":"政数局","confidence":0.9}`}
	ex := NewLLMExecutor(chat, nil)
	out, err := ex.Execute(context.Background(), schema.ActionDef{ID: "match"},
		BlockInput{Data: map[string]any{"upstream": "x"}})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	// 结构化字段平铺进 out；上游数据保留
	if out.Data["department"] != "政数局" {
		t.Errorf("department = %v, want 政数局", out.Data["department"])
	}
	if out.Data["upstream"] != "x" {
		t.Errorf("upstream data lost: %v", out.Data)
	}
	if _, hasResult := out.Data["result"]; hasResult {
		t.Error("parsed output should not carry raw result blob")
	}
}

func TestLLMExecutorStripsCodeFence(t *testing.T) {
	chat := &fakeChat{resp: "```json\n{\"k\":\"v\"}\n```"}
	ex := NewLLMExecutor(chat, nil)
	out, _ := ex.Execute(context.Background(), schema.ActionDef{ID: "x"}, BlockInput{Data: map[string]any{}})
	if out.Data["k"] != "v" {
		t.Errorf("fence not stripped/parsed: %v", out.Data)
	}
}

func TestLLMExecutorExtractsJSONAmidProse(t *testing.T) {
	chat := &fakeChat{resp: "好的，结果如下：{\"a\":1} 以上。"}
	ex := NewLLMExecutor(chat, nil)
	out, _ := ex.Execute(context.Background(), schema.ActionDef{ID: "x"}, BlockInput{Data: map[string]any{}})
	if out.Data["a"] != float64(1) {
		t.Errorf("should extract json from prose: %v", out.Data)
	}
}

func TestLLMExecutorParseFailFallback(t *testing.T) {
	chat := &fakeChat{resp: "完全没有 JSON 的一段话"}
	ex := NewLLMExecutor(chat, nil)
	out, err := ex.Execute(context.Background(), schema.ActionDef{ID: "x"}, BlockInput{Data: map[string]any{}})
	if err != nil {
		t.Fatalf("parse fail should degrade, not error: %v", err)
	}
	// 降级：保留 raw + 标 parse_failed，run 不崩
	if out.Data["result"] != "完全没有 JSON 的一段话" {
		t.Errorf("raw text not preserved on parse fail: %v", out.Data)
	}
	if out.Data["_parse_error"] == nil {
		t.Error("expected _parse_error marker")
	}
	hasFlag := false
	for _, e := range out.Evidence {
		if e == "parse_failed" {
			hasFlag = true
		}
	}
	if !hasFlag {
		t.Errorf("expected parse_failed evidence, got %v", out.Evidence)
	}
}
