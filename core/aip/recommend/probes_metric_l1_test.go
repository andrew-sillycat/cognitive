package recommend

import (
	"context"
	"testing"
)

// stubVocab 测试用术语库：返回预设指标名。
type stubVocab struct {
	metrics []string
	err     error
}

func (v stubVocab) ExistingMetrics(ctx context.Context) ([]string, error) {
	return v.metrics, v.err
}

func TestAnalogyProbeSuggestsRelatedExistingMetric(t *testing.T) {
	rc := &RecommendContext{
		Model:     l0Model(),
		EntityIDs: []string{"Task"},
		Vocab:     stubVocab{metrics: []string{"任务逾期数", "客户满意度"}}, // "任务逾期数" 含实体别名"任务"
	}
	cands := runProbe(t, &analogyMetricProbe{}, rc)

	// 只有提及"任务"的指标被类比推荐；"客户满意度"不相关，应排除
	if len(cands) != 1 {
		t.Fatalf("analogy candidates = %d, want 1 (只 任务逾期数 相关)", len(cands))
	}
	c := cands[0]
	if str(c.Payload["name"]) != "任务逾期数" {
		t.Errorf("name = %q, want 任务逾期数", c.Payload["name"])
	}
	if c.ResolvedBy != ResolvedByAnalogy {
		t.Errorf("resolved_by = %q, want analogy", c.ResolvedBy)
	}
	if c.Confidence != 0.7 {
		t.Errorf("confidence = %v, want 0.7 (类比低于结构)", c.Confidence)
	}
	if str(c.Payload["based_on"]) != "任务逾期数" {
		t.Errorf("based_on = %q, want 任务逾期数 (可追溯类比来源)", c.Payload["based_on"])
	}
}

func TestAnalogyProbeDegradesWithoutVocab(t *testing.T) {
	rc := &RecommendContext{Model: l0Model(), EntityIDs: []string{"Task"}} // Vocab=nil
	cands := runProbe(t, &analogyMetricProbe{}, rc)
	if len(cands) != 0 {
		t.Errorf("no vocab → analogy should yield 0 candidates, got %d", len(cands))
	}
}

func TestAnalogyMatchesByPropertyLabel(t *testing.T) {
	// "完成数" 提及属性 completed_count（无中文别名，匹配字段名）
	rc := &RecommendContext{
		Model:     l0Model(),
		EntityIDs: []string{"Task"},
		Vocab:     stubVocab{metrics: []string{"completed_count月报"}},
	}
	cands := runProbe(t, &analogyMetricProbe{}, rc)
	if len(cands) != 1 {
		t.Fatalf("want 1 analogy by property label, got %d", len(cands))
	}
}

// TestEngineDedupL0BeatsL1 同名候选 L0(结构,高置信) 应压过 L1(类比,低置信)。
func TestEngineDedupL0BeatsL1(t *testing.T) {
	eng := NewEngine(nil)
	eng.Register(NewMetricRecommender())
	// Task.completed_count 数值列 → L0 产 "任务completed_count数"(0.75)；
	// 术语库给同名 → L1 产同名(0.7)。引擎去重保留 L0。
	rc := &RecommendContext{
		Model:     l0Model(),
		EntityIDs: []string{"Task"},
		Vocab:     stubVocab{metrics: []string{"任务completed_count数"}},
	}
	res, err := eng.Recommend(context.Background(), MetricCapabilityID, rc)
	if err != nil {
		t.Fatalf("Recommend: %v", err)
	}
	for _, c := range res.Candidates {
		if str(c.Payload["name"]) == "任务completed_count数" {
			if c.ResolvedBy != ResolvedByStructural {
				t.Errorf("同名候选 resolved_by = %q, want structural (L0 压过 L1)", c.ResolvedBy)
			}
			return
		}
	}
}
