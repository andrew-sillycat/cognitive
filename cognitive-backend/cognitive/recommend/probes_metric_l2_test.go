package recommend

import (
	"context"
	"strconv"
	"testing"

	"dintal.io/ontology/schema"
)

// stubQuery 测试用只读数据访问：按 entity.property 返回预设样本。
type stubQuery struct {
	cols map[string][]string // "entity.prop" → samples
	err  error
}

func (q stubQuery) SampleColumn(ctx context.Context, entityType, property string, limit int) ([]string, error) {
	if q.err != nil {
		return nil, q.err
	}
	return q.cols[entityType+"."+property], nil
}

func l2Model() *schema.OntologyModel {
	return &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task": {
				Alias: "任务",
				Properties: map[string]schema.PropertyDef{
					"amount": {Type: "float"},  // 高基数数值 → measure
					"status": {Type: "string"}, // 低基数 → dimension
				},
			},
		},
	}
}

func TestProfileColumnCardinalityAndRole(t *testing.T) {
	// 高基数数值列
	nums := make([]string, 100)
	for i := range nums {
		nums[i] = strconv.Itoa(i * 7)
	}
	p := profileColumn(nums)
	if !p.numeric {
		t.Error("应判定为数值列")
	}
	if !p.cardinalityHi {
		t.Error("100 个不同值应判高基数")
	}
	if p.roleHint != "measure" {
		t.Errorf("role_hint = %q, want measure (高基数数值)", p.roleHint)
	}

	// 低基数枚举列
	enum := []string{}
	for i := 0; i < 100; i++ {
		enum = append(enum, []string{"done", "open", "pending"}[i%3])
	}
	pe := profileColumn(enum)
	if pe.cardinalityHi {
		t.Error("3 个枚举值不应判高基数")
	}
	if pe.roleHint != "dimension" {
		t.Errorf("role_hint = %q, want dimension (低基数)", pe.roleHint)
	}
}

func TestProfileColumnNullRate(t *testing.T) {
	samples := []string{"1", "", "3", "null", "5"} // 2/5 空
	p := profileColumn(samples)
	if p.nonNull != 3 {
		t.Errorf("nonNull = %d, want 3", p.nonNull)
	}
	if round2(p.nullRate) != 0.4 {
		t.Errorf("null_rate = %v, want 0.4", p.nullRate)
	}
}

func TestProfileProbeProducesCandidatesWithSamplingMeta(t *testing.T) {
	rc := &RecommendContext{
		Model:     l2Model(),
		EntityIDs: []string{"Task"},
		Query: stubQuery{cols: map[string][]string{
			"Task.amount": func() []string {
				s := make([]string, 50)
				for i := range s {
					s[i] = strconv.Itoa(i * 3)
				}
				return s
			}(),
			"Task.status": {"done", "open", "done", "open"},
		}},
	}
	cands, err := (&MetricProfileProbe{}).Run(context.Background(), rc)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(cands) != 2 {
		t.Fatalf("candidates = %d, want 2 (amount/status)", len(cands))
	}
	for _, c := range cands {
		if c.ResolvedBy != ResolvedByData {
			t.Errorf("resolved_by = %q, want data", c.ResolvedBy)
		}
		// 诚实标采样
		if c.Payload["sampled"] != true {
			t.Errorf("%v sampled flag missing", c.Payload["name"])
		}
		if _, ok := c.Payload["sample_size"]; !ok {
			t.Error("sample_size missing")
		}
	}
}

func TestProfileProbeDegradesWithoutQuery(t *testing.T) {
	rc := &RecommendContext{Model: l2Model(), EntityIDs: []string{"Task"}} // Query=nil
	cands, _ := (&MetricProfileProbe{}).Run(context.Background(), rc)
	if len(cands) != 0 {
		t.Errorf("no query → 0 candidates, got %d", len(cands))
	}
}

// TestProfileProbeIsBatch L2 必须是 batch（输入是跨会话稳定实例总体）。
func TestProfileProbeIsBatch(t *testing.T) {
	if (&MetricProfileProbe{}).Kind() != ProbeBatch {
		t.Error("MetricProfileProbe should be ProbeBatch")
	}
}
