package action

import (
	"context"
	"errors"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

// recordingExecutor 记录被调用时拿到的 input，用于断言上下文隔离。
type recordingExecutor struct {
	resolvedBy string
	gotData    map[string]any
	gotContext map[string]any
	out        map[string]any
	failWith   error
}

func (e *recordingExecutor) Execute(_ context.Context, _ schema.ActionDef, in BlockInput) (BlockOutput, error) {
	e.gotData = in.Data
	e.gotContext = in.ContextView
	if e.failWith != nil {
		return BlockOutput{}, e.failWith
	}
	return BlockOutput{Data: e.out, ResolvedBy: e.resolvedBy}, nil
}

func orchTestModel(onFail string) *schema.OntologyModel {
	return &schema.OntologyModel{
		Actions: []schema.ActionDef{
			{ID: "s1_parse", IO: &schema.ActionIODef{EvalKind: schema.ActionEvalDeterministic}},
			{ID: "s3_identify", IO: &schema.ActionIODef{EvalKind: schema.ActionEvalLLM}},
			{ID: "s5_validate", IO: &schema.ActionIODef{EvalKind: schema.ActionEvalValidate}},
		},
		Orchestrations: []schema.OrchestrationDef{
			{
				ID:          "ingest",
				Pipeline:    []schema.PipelineStep{{Block: "s1_parse"}, {Block: "s3_identify"}, {Block: "s5_validate"}},
				OnBlockFail: onFail,
			},
		},
	}
}

func TestOrchestrationPipesOutputToNextInput(t *testing.T) {
	det := &recordingExecutor{resolvedBy: "deterministic", out: map[string]any{"parsed": true}}
	llm := &recordingExecutor{resolvedBy: "llm", out: map[string]any{"entities": 3}}
	val := &recordingExecutor{resolvedBy: "validate", out: map[string]any{"ok": true}}

	eng := NewOrchestrationEngine(snapshot.Static{Model: orchTestModel(schema.OrchestrationFailHalt)}, map[string]BlockExecutor{
		schema.ActionEvalDeterministic: det,
		schema.ActionEvalLLM:           llm,
		schema.ActionEvalValidate:      val,
	})

	res, err := eng.Run(context.Background(), "ingest", map[string]any{"file": "raw.csv"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Status != "completed" || len(res.Steps) != 3 {
		t.Fatalf("status=%s steps=%d", res.Status, len(res.Steps))
	}
	// S1 拿到初始输入
	if det.gotData["file"] != "raw.csv" {
		t.Errorf("S1 input = %v, want file=raw.csv", det.gotData)
	}
	// S3 拿到 S1 的 output（output→input 串接）
	if llm.gotData["parsed"] != true {
		t.Errorf("S3 input = %v, want parsed=true (来自 S1 output)", llm.gotData)
	}
	// S5 拿到 S3 的 output
	if val.gotData["entities"] != 3 {
		t.Errorf("S5 input = %v, want entities=3 (来自 S3 output)", val.gotData)
	}
	// resolved_by 标注
	if res.Steps[1].ResolvedBy != "llm" {
		t.Errorf("S3 resolved_by = %q, want llm", res.Steps[1].ResolvedBy)
	}
}

// TestOrchestrationLLMContextIsolation 核心红线：llm block 看不到原始文件/上游中间态，
// 只拿到上一 block 的 output + context_view。
func TestOrchestrationLLMContextIsolation(t *testing.T) {
	det := &recordingExecutor{resolvedBy: "deterministic", out: map[string]any{"clean_struct": "fields"}}
	llm := &recordingExecutor{resolvedBy: "llm", out: map[string]any{"entities": 1}}
	val := &recordingExecutor{resolvedBy: "validate", out: map[string]any{}}

	eng := NewOrchestrationEngine(snapshot.Static{Model: orchTestModel(schema.OrchestrationFailHalt)}, map[string]BlockExecutor{
		schema.ActionEvalDeterministic: det,
		schema.ActionEvalLLM:           llm,
		schema.ActionEvalValidate:      val,
	})

	_, err := eng.Run(context.Background(), "ingest", map[string]any{"raw_file_blob": "<整个原始文件内容>"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	// llm block 的输入里不应含原始文件 blob（它只在 S1 的输入里）
	if _, leaked := llm.gotData["raw_file_blob"]; leaked {
		t.Error("LLM block 泄漏了原始文件 raw_file_blob —— 上下文隔离失效")
	}
	// llm block 只应看到 S1 产出的干净结构
	if llm.gotData["clean_struct"] != "fields" {
		t.Errorf("LLM block input = %v, want 仅 S1 干净 output", llm.gotData)
	}
}

// TestOrchestrationDeterministicGetsNoLLMExecutor 验证按 eval_kind 路由：
// deterministic block 走确定性 executor，不会被路由到 llm executor。
func TestOrchestrationEvalKindRouting(t *testing.T) {
	var llmCalledFor []string
	det := &recordingExecutor{resolvedBy: "deterministic", out: map[string]any{}}
	// llm executor 记录它被哪些 block 调用
	llm := &spyExecutor{onExec: func(a schema.ActionDef) { llmCalledFor = append(llmCalledFor, a.ID) }, resolvedBy: "llm"}
	val := &recordingExecutor{resolvedBy: "validate", out: map[string]any{}}

	eng := NewOrchestrationEngine(snapshot.Static{Model: orchTestModel(schema.OrchestrationFailHalt)}, map[string]BlockExecutor{
		schema.ActionEvalDeterministic: det,
		schema.ActionEvalLLM:           llm,
		schema.ActionEvalValidate:      val,
	})
	if _, err := eng.Run(context.Background(), "ingest", nil); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// 只有 s3_identify(eval_kind=llm) 该走 llm executor
	if len(llmCalledFor) != 1 || llmCalledFor[0] != "s3_identify" {
		t.Errorf("llm executor called for %v, want only [s3_identify]", llmCalledFor)
	}
}

// TestOrchestrationHaltPreservesOutput 失败 halt 时保留已完成 step 产出。
func TestOrchestrationHaltPreservesOutput(t *testing.T) {
	det := &recordingExecutor{resolvedBy: "deterministic", out: map[string]any{"parsed": true}}
	llm := &recordingExecutor{resolvedBy: "llm", failWith: errors.New("llm timeout")}
	val := &recordingExecutor{resolvedBy: "validate", out: map[string]any{}}

	eng := NewOrchestrationEngine(snapshot.Static{Model: orchTestModel(schema.OrchestrationFailHalt)}, map[string]BlockExecutor{
		schema.ActionEvalDeterministic: det,
		schema.ActionEvalLLM:           llm,
		schema.ActionEvalValidate:      val,
	})

	res, err := eng.Run(context.Background(), "ingest", nil)
	if err != nil {
		t.Fatalf("Run should not hard-error on halt: %v", err)
	}
	if res.Status != "halted" {
		t.Errorf("status = %q, want halted", res.Status)
	}
	// S1 产出保留，S3 标 failed，S5 未执行
	if len(res.Steps) != 2 {
		t.Fatalf("steps = %d, want 2 (S1 done + S3 failed, S5 未跑)", len(res.Steps))
	}
	if res.Steps[0].Status != "done" || res.Steps[1].Status != "failed" {
		t.Errorf("steps status = %s/%s, want done/failed", res.Steps[0].Status, res.Steps[1].Status)
	}
}

func TestOrchestrationNotFound(t *testing.T) {
	eng := NewOrchestrationEngine(snapshot.Static{Model: &schema.OntologyModel{}}, map[string]BlockExecutor{})
	if _, err := eng.Run(context.Background(), "nope", nil); err == nil {
		t.Fatal("expected error for unknown orchestration")
	}
}

// spyExecutor 仅记录被调用的 action。
type spyExecutor struct {
	onExec     func(schema.ActionDef)
	resolvedBy string
}

func (e *spyExecutor) Execute(_ context.Context, a schema.ActionDef, _ BlockInput) (BlockOutput, error) {
	if e.onExec != nil {
		e.onExec(a)
	}
	return BlockOutput{Data: map[string]any{}, ResolvedBy: e.resolvedBy}, nil
}
