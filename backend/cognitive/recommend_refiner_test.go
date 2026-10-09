package cognitive

import (
	"context"
	"errors"
	"testing"

	"dintal.io/harvest/cognitive/recommend"
)

// fakeRefinerChat 按预设回复模拟框架 LLM。
type fakeRefinerChat struct {
	reply string
	err   error
	gotQ  string
}

func (f *fakeRefinerChat) Chat(_ context.Context, query string) (string, error) {
	f.gotQ = query
	return f.reply, f.err
}

func metricCand(name string, conf float64, resolvedBy string) recommend.Candidate {
	return recommend.Candidate{
		Kind:       "metric",
		Payload:    map[string]any{"name": name},
		Confidence: conf,
		ResolvedBy: resolvedBy,
	}
}

// TestMetricRefinerNilChatDegrades nil chat → 构造返回 nil，引擎收到 nil refiner 即退化。
func TestMetricRefinerNilChatDegrades(t *testing.T) {
	if r := NewMetricRefiner(nil); r != nil {
		t.Fatal("NewMetricRefiner(nil) should return nil so engine degrades")
	}
}

// TestMetricRefinerReordersAndAdjusts LLM 重排 + 微调置信度，并标 llm 来源。
func TestMetricRefinerReordersAndAdjusts(t *testing.T) {
	chat := &fakeRefinerChat{reply: `[
		{"name":"逾期任务数","confidence":0.95,"reason":"核心考核指标"},
		{"name":"任务总数","confidence":0.6}
	]`}
	r := NewMetricRefiner(chat)

	in := []recommend.Candidate{
		metricCand("任务总数", 0.8, recommend.ResolvedByStructural),
		metricCand("逾期任务数", 0.5, recommend.ResolvedByData),
	}
	out, err := r.Refine(context.Background(), in, &recommend.RecommendContext{EntityIDs: []string{"SupervisionTask"}})
	if err != nil {
		t.Fatalf("Refine error = %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("len(out) = %d, want 2 (不增不减)", len(out))
	}
	// LLM 把逾期任务数排第一
	if got := candidatePayloadName(out[0]); got != "逾期任务数" {
		t.Errorf("out[0] = %q, want 逾期任务数 (LLM 重排)", got)
	}
	if out[0].Confidence != 0.95 {
		t.Errorf("out[0].Confidence = %v, want 0.95 (LLM 微调)", out[0].Confidence)
	}
	// 来源标注追加 llm，保留原 data
	if out[0].ResolvedBy != "data+llm" {
		t.Errorf("out[0].ResolvedBy = %q, want data+llm (可追溯)", out[0].ResolvedBy)
	}
	// prompt 带上目标实体
	if chat.gotQ == "" {
		t.Error("prompt should be sent to chat")
	}
}

// TestMetricRefinerNeverFabricates LLM 返回不存在的候选名 → 丢弃，绝不新增（红线）。
func TestMetricRefinerNeverFabricates(t *testing.T) {
	chat := &fakeRefinerChat{reply: `[
		{"name":"凭空捏造的指标","confidence":0.99},
		{"name":"任务总数","confidence":0.7}
	]`}
	r := NewMetricRefiner(chat)

	in := []recommend.Candidate{metricCand("任务总数", 0.8, recommend.ResolvedByStructural)}
	out, err := r.Refine(context.Background(), in, nil)
	if err != nil {
		t.Fatalf("Refine error = %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("len(out) = %d, want 1 (捏造候选必须被丢弃)", len(out))
	}
	if got := candidatePayloadName(out[0]); got != "任务总数" {
		t.Errorf("out[0] = %q, want 任务总数", got)
	}
	if out[0].Confidence != 0.7 {
		t.Errorf("out[0].Confidence = %v, want 0.7", out[0].Confidence)
	}
}

// TestMetricRefinerLLMErrorDegrades LLM 报错 → 原确定性结果原样返回。
func TestMetricRefinerLLMErrorDegrades(t *testing.T) {
	chat := &fakeRefinerChat{err: errors.New("llm unavailable")}
	r := NewMetricRefiner(chat)

	in := []recommend.Candidate{
		metricCand("任务总数", 0.8, recommend.ResolvedByStructural),
		metricCand("逾期任务数", 0.5, recommend.ResolvedByData),
	}
	out, err := r.Refine(context.Background(), in, nil)
	if err != nil {
		t.Fatalf("Refine should not error on llm failure, got %v", err)
	}
	if len(out) != 2 || candidatePayloadName(out[0]) != "任务总数" {
		t.Fatal("llm error should degrade to original deterministic candidates unchanged")
	}
	if out[0].ResolvedBy != recommend.ResolvedByStructural {
		t.Errorf("degraded out[0].ResolvedBy = %q, want unchanged structural", out[0].ResolvedBy)
	}
}

// TestMetricRefinerGarbageResponseDegrades LLM 返回非 JSON → 退化。
func TestMetricRefinerGarbageResponseDegrades(t *testing.T) {
	chat := &fakeRefinerChat{reply: "抱歉我无法处理这个请求"}
	r := NewMetricRefiner(chat)

	in := []recommend.Candidate{metricCand("任务总数", 0.8, recommend.ResolvedByStructural)}
	out, err := r.Refine(context.Background(), in, nil)
	if err != nil {
		t.Fatalf("Refine error = %v", err)
	}
	if len(out) != 1 || out[0].Confidence != 0.8 {
		t.Fatal("garbage response should degrade to original")
	}
}

// TestMetricRefinerUnmentionedKept LLM 只提部分候选 → 未提及的保留在后（不丢确定性产出）。
func TestMetricRefinerUnmentionedKept(t *testing.T) {
	chat := &fakeRefinerChat{reply: `[{"name":"逾期任务数","confidence":0.9}]`}
	r := NewMetricRefiner(chat)

	in := []recommend.Candidate{
		metricCand("任务总数", 0.8, recommend.ResolvedByStructural),
		metricCand("逾期任务数", 0.5, recommend.ResolvedByData),
		metricCand("完成率", 0.6, recommend.ResolvedByData),
	}
	out, err := r.Refine(context.Background(), in, nil)
	if err != nil {
		t.Fatalf("Refine error = %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("len(out) = %d, want 3 (未提及的也保留)", len(out))
	}
	// LLM 提及的排最前
	if candidatePayloadName(out[0]) != "逾期任务数" {
		t.Errorf("out[0] = %q, want 逾期任务数", candidatePayloadName(out[0]))
	}
	// 未提及的两个保留原序、原置信度
	rest := map[string]float64{
		candidatePayloadName(out[1]): out[1].Confidence,
		candidatePayloadName(out[2]): out[2].Confidence,
	}
	if rest["任务总数"] != 0.8 || rest["完成率"] != 0.6 {
		t.Errorf("unmentioned candidates should keep original confidence, got %v", rest)
	}
}
