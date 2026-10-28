package action

import (
	"context"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

// fakeBlockChat 回声式 LLM：返回固定 JSON，便于断言 llm block 结构化输出。
type fakeBlockChat struct {
	reply  string
	called bool
}

func (f *fakeBlockChat) Chat(_ context.Context, _ string) (string, error) {
	f.called = true
	if f.reply == "" {
		return `{"title":"测试标题","unit":"某单位"}`, nil
	}
	return f.reply, nil
}

func blockModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Actions: []schema.ActionDef{
			{
				ID: "understand", Name: "来文理解", Instruction: "抽取标题与单位。",
				IO: &schema.ActionIODef{
					Input:    &schema.ActionIOPort{Type: "object", SchemaRef: "IncomingDocument"},
					Output:   &schema.ActionIOPort{Type: "object", SchemaRef: "DocumentUnderstanding"},
					EvalKind: schema.ActionEvalLLM,
				},
			},
			{
				ID: "plan_route", Name: "路由规划",
				IO: &schema.ActionIODef{
					Input:    &schema.ActionIOPort{Type: "object", SchemaRef: "DocumentUnderstanding"},
					Output:   &schema.ActionIOPort{Type: "object", SchemaRef: "RoutingPlan"},
					EvalKind: schema.ActionEvalDeterministic,
				},
			},
			{
				// 缺 IO → NormalizeEvalKind 归 deterministic（最保守）。
				ID: "legacy", Name: "遗留动作",
			},
		},
	}
}

func TestActionBlock_LLMBlockProducesStructuredOutput(t *testing.T) {
	chat := &fakeBlockChat{}
	x := NewActionBlockExecutor(snapshot.Static{Model: blockModel()}, chat)
	res, err := x.ExecuteBlock(context.Background(), "understand", map[string]any{"raw": "来文正文"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !chat.called {
		t.Error("llm block should call ChatClient")
	}
	if res.EvalKind != schema.ActionEvalLLM {
		t.Errorf("eval_kind = %q, want llm", res.EvalKind)
	}
	if res.Output["title"] != "测试标题" {
		t.Errorf("output not parsed: %v", res.Output)
	}
}

func TestActionBlock_DeterministicRejectsLLM(t *testing.T) {
	// deterministic 动作没注册处理器 → 报错，绝不用 LLM 兜底。
	chat := &fakeBlockChat{}
	x := NewActionBlockExecutor(snapshot.Static{Model: blockModel()}, chat)
	_, err := x.ExecuteBlock(context.Background(), "plan_route", map[string]any{})
	if err == nil {
		t.Fatal("deterministic block without handler should error")
	}
	if chat.called {
		t.Error("deterministic block must NOT call LLM")
	}
}

func TestActionBlock_DeterministicWithHandler(t *testing.T) {
	x := NewActionBlockExecutor(snapshot.Static{Model: blockModel()}, nil)
	if err := x.RegisterDeterministic("plan_route", func(_ context.Context, in map[string]any) (map[string]any, error) {
		return map[string]any{"route": "A->B", "from": in["title"]}, nil
	}); err != nil {
		t.Fatalf("register: %v", err)
	}
	res, err := x.ExecuteBlock(context.Background(), "plan_route", map[string]any{"title": "T"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Output["route"] != "A->B" || res.Output["from"] != "T" {
		t.Errorf("deterministic output wrong: %v", res.Output)
	}
}

func TestActionBlock_LegacyNormalizesToDeterministic(t *testing.T) {
	// 无 IO 的动作按 deterministic 处理：无处理器即报错（不碰 LLM）。
	chat := &fakeBlockChat{}
	x := NewActionBlockExecutor(snapshot.Static{Model: blockModel()}, chat)
	_, err := x.ExecuteBlock(context.Background(), "legacy", map[string]any{})
	if err == nil {
		t.Fatal("legacy (no io) should be deterministic and error without handler")
	}
	if chat.called {
		t.Error("legacy block must NOT call LLM")
	}
}

func TestActionBlock_ChainThreadsOutputToInput(t *testing.T) {
	chat := &fakeBlockChat{reply: `{"title":"财政简报","unit":"财政局"}`}
	x := NewActionBlockExecutor(snapshot.Static{Model: blockModel()}, chat)
	// plan_route 确定性处理器消费上一 block 的 output（title/unit）。
	_ = x.RegisterDeterministic("plan_route", func(_ context.Context, in map[string]any) (map[string]any, error) {
		return map[string]any{"route_for": in["unit"], "based_on": in["title"]}, nil
	})
	chain := x.ExecuteChain(context.Background(), []string{"understand", "plan_route"}, map[string]any{"raw": "来文"})
	if !chain.Completed {
		t.Fatalf("chain should complete, stopped at %q", chain.StoppedAt)
	}
	if len(chain.Blocks) != 2 {
		t.Fatalf("got %d blocks, want 2", len(chain.Blocks))
	}
	// 串接：understand 的 unit=财政局 应流入 plan_route 的 route_for。
	if chain.FinalOutput["route_for"] != "财政局" || chain.FinalOutput["based_on"] != "财政简报" {
		t.Errorf("output not threaded through chain: %v", chain.FinalOutput)
	}
}

func TestActionBlock_ChainStopsOnError(t *testing.T) {
	chat := &fakeBlockChat{}
	x := NewActionBlockExecutor(snapshot.Static{Model: blockModel()}, chat)
	// plan_route 无处理器 → 第二步失败，链在此停止。
	chain := x.ExecuteChain(context.Background(), []string{"understand", "plan_route"}, nil)
	if chain.Completed {
		t.Error("chain should not complete when a block errors")
	}
	if chain.StoppedAt != "plan_route" {
		t.Errorf("stopped_at = %q, want plan_route", chain.StoppedAt)
	}
}
