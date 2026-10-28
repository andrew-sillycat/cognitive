package recommend

import (
	"context"
	"testing"

	"dintal.io/ontology/schema"
)

func l0Model() *schema.OntologyModel {
	return &schema.OntologyModel{
		Domain: "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task": {
				Alias:          "任务",
				IdentityFields: []string{"task_id"},
				PrimaryDisplay: "title",
				Properties: map[string]schema.PropertyDef{
					"completed_count": {Type: "int"},
					"overdue_rate":    {Type: "float"},
					"sla_score":       {Type: "int", Supply: schema.SupplyDef{Kind: schema.SupplyDerived, Descriptor: map[string]string{"logic_ref": "logic_sla"}}},
					"title":           {Type: "string"},
					"daily_trend":     {Type: "int", Shape: "windowed"},
				},
			},
		},
		Relations: []schema.RelationDef{
			{Type: "belongs_to", Alias: "归属", SourceEntity: "Task", TargetEntity: "Unit"},
		},
	}
}

func runProbe(t *testing.T, p Probe, rc *RecommendContext) []Candidate {
	t.Helper()
	cands, err := p.Run(context.Background(), rc)
	if err != nil {
		t.Fatalf("%s.Run: %v", p.ID(), err)
	}
	return cands
}

// str 安全取 payload string 字段（测试本地 helper）。
func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func TestDerivedAdoptProbe(t *testing.T) {
	rc := &RecommendContext{Model: l0Model(), EntityIDs: []string{"Task"}}
	cands := runProbe(t, &derivedAdoptProbe{}, rc)
	if len(cands) != 1 {
		t.Fatalf("derived candidates = %d, want 1 (sla_score)", len(cands))
	}
	if cands[0].Confidence != 0.95 {
		t.Errorf("derived confidence = %v, want 0.95", cands[0].Confidence)
	}
	if cands[0].ResolvedBy != ResolvedByStructural {
		t.Errorf("resolved_by = %q", cands[0].ResolvedBy)
	}
}

func TestNumericAggregateProbe(t *testing.T) {
	rc := &RecommendContext{Model: l0Model(), EntityIDs: []string{"Task"}}
	cands := runProbe(t, &numericAggregateProbe{}, rc)
	// completed_count(int) + overdue_rate(float) + daily_trend(int) 数值且非 derived；title(string) 排除；sla_score(derived) 排除
	got := map[string]string{}
	for _, c := range cands {
		got[str(c.Payload["calculation"])] = str(c.Payload["aggregation"])
	}
	if got["COUNT(Task.completed_count)"] != "COUNT" {
		t.Errorf("completed_count agg = %q, want COUNT", got["COUNT(Task.completed_count)"])
	}
	if got["AVG(Task.overdue_rate)"] != "AVG" {
		t.Errorf("overdue_rate (含 rate) agg should be AVG, got %v", got)
	}
	// 无主实体+无时间维基线 0.6 + 主实体 0.15 = 0.75
	for _, c := range cands {
		if c.Confidence < 0.74 || c.Confidence > 0.76 {
			t.Errorf("confidence = %v, want 0.75 (host, no time)", c.Confidence)
		}
	}
}

func TestRelationDimensionProbe(t *testing.T) {
	rc := &RecommendContext{Model: l0Model(), EntityIDs: []string{"Task"}}
	cands := runProbe(t, &relationDimensionProbe{}, rc)
	if len(cands) != 1 {
		t.Fatalf("relation dims = %d, want 1 (Unit)", len(cands))
	}
	if cands[0].Kind != "dimension" || str(cands[0].Payload["kind"]) != "relation" {
		t.Errorf("dim = %+v, want relation dimension", cands[0].Payload)
	}
	if str(cands[0].Payload["path"]) != "Task → 归属 → Unit" {
		t.Errorf("path = %q", cands[0].Payload["path"])
	}
}

func TestTimeseriesProbe(t *testing.T) {
	rc := &RecommendContext{Model: l0Model(), EntityIDs: []string{"Task"}}
	cands := runProbe(t, &timeseriesProbe{}, rc)
	if len(cands) != 1 {
		t.Fatalf("timeseries candidates = %d, want 1 (daily_trend windowed)", len(cands))
	}
	if str(cands[0].Payload["layer"]) != "comparison" {
		t.Errorf("layer = %q, want comparison", cands[0].Payload["layer"])
	}
}

func TestDocumentColumnProbe(t *testing.T) {
	rc := &RecommendContext{
		Model:     l0Model(),
		EntityIDs: []string{"Task"},
		Documents: []DocumentSignal{{
			Filename: "task.csv", RowCount: 10,
			Columns: []ColumnSignal{
				{Name: "completed_count", SuggestedRole: "measure_basis"},
				{Name: "deadline", SuggestedRole: "dimension_time"},
			},
		}},
	}
	cands := runProbe(t, &documentColumnProbe{}, rc)
	var measure, timeDim *Candidate
	for i := range cands {
		switch cands[i].Kind {
		case "metric":
			measure = &cands[i]
		case "dimension":
			timeDim = &cands[i]
		}
	}
	if measure == nil || timeDim == nil {
		t.Fatalf("want both measure & time dimension, got %+v", cands)
	}
	// 有主实体 + 有时间维 → 0.6+0.15+0.1 = 0.85
	if measure.Confidence < 0.84 {
		t.Errorf("measure confidence = %v, want ~0.85", measure.Confidence)
	}
	if src, ok := measure.Payload["source"].(map[string]any); !ok || src["table"] != "task.csv" {
		t.Errorf("measure source = %v, want table task.csv", measure.Payload["source"])
	}
}

// TestMetricRecommenderEndToEnd 整能力跑通：注册 → Recommend → 合并多探针候选。
func TestMetricRecommenderEndToEnd(t *testing.T) {
	eng := NewEngine(nil)
	eng.Register(NewMetricRecommender())
	rc := &RecommendContext{
		Model:     l0Model(),
		EntityIDs: []string{"Task"},
		Documents: []DocumentSignal{{Filename: "t.csv", Columns: []ColumnSignal{{Name: "amount", SuggestedRole: "measure_basis"}}}},
	}
	res, err := eng.Recommend(context.Background(), MetricCapabilityID, rc)
	if err != nil {
		t.Fatalf("Recommend: %v", err)
	}
	if len(res.Candidates) == 0 {
		t.Fatal("expected candidates from L0 probes")
	}
	// 派生指标(0.95)应排第一（confidence 降序）
	if res.Candidates[0].Confidence != 0.95 {
		t.Errorf("top confidence = %v, want 0.95 (derived first)", res.Candidates[0].Confidence)
	}
	if res.WriteTarget != "term_registry" {
		t.Errorf("write_target = %q", res.WriteTarget)
	}
}
