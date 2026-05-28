package intent_test

import (
	"testing"

	"dintal.io/harvest/intent"
	"dintal.io/ontology/schema"
)

func buildTestIndex() *intent.MatchIndex {
	model := &schema.OntologyModel{
		IntentHints: &schema.IntentHintsDef{
			OperationKeys: map[string]string{
				"多少钱": "lookup", "价格": "lookup", "售价": "lookup",
				"刷新": "invoke",
				"增加": "evolve", "新增": "evolve",
			},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"VehicleTrim": {
				Description: "车型配置",
				Properties: map[string]schema.PropertyDef{
					"guide_price": {Description: "指导价 官方售价"},
					"wheelbase":   {Description: "轴距"},
				},
			},
			"Brand": {
				Description: "汽车品牌",
				Properties:  map[string]schema.PropertyDef{},
			},
		},
		Relations: []schema.RelationDef{
			{Type: "belongs_to", Alias: "属于", SourceEntity: "VehicleTrim", TargetEntity: "Brand"},
		},
		Capabilities: []schema.CapabilityDef{
			{ID: "cap_refresh_price", Name: "刷新价格", Alias: "价格采集"},
		},
	}
	return intent.BuildMatchIndex(model)
}

func TestRuleMatch_PriceQuery(t *testing.T) {
	idx := buildTestIndex()
	result := intent.RuleMatch("比亚迪汉多少钱", idx)
	if result == nil {
		t.Fatal("expected match")
	}
	if result.Operation != "lookup" {
		t.Fatalf("expected lookup, got %s", result.Operation)
	}
}

func TestRuleMatch_CompareQuery(t *testing.T) {
	idx := buildTestIndex()
	result := intent.RuleMatch("车型配置对比", idx)
	if result == nil {
		t.Fatal("expected match")
	}
	if result.Operation != "compare" {
		t.Fatalf("expected compare, got %s", result.Operation)
	}
	if len(result.Entities) == 0 {
		t.Fatal("expected entity match via keyword '车型配置'")
	}
}

func TestRuleMatch_ConstraintExtraction(t *testing.T) {
	idx := buildTestIndex()
	result := intent.RuleMatch("20万以内有哪些车型", idx)
	if result == nil {
		t.Fatal("expected match")
	}
	if len(result.Constraints) == 0 {
		t.Fatal("expected constraint extraction")
	}
	if result.Operation != "list" {
		t.Fatalf("expected list, got %s", result.Operation)
	}
}

func TestRuleMatch_NoMatch(t *testing.T) {
	idx := buildTestIndex()
	result := intent.RuleMatch("今天天气怎么样", idx)
	if result != nil {
		t.Fatalf("expected nil for unrelated query, got %+v", result)
	}
}

func TestRuleMatch_CapabilityMatch(t *testing.T) {
	idx := buildTestIndex()
	result := intent.RuleMatch("刷新价格", idx)
	if result == nil {
		t.Fatal("expected match")
	}
	if result.CapabilityID != "cap_refresh_price" {
		t.Fatalf("expected cap_refresh_price, got %s", result.CapabilityID)
	}
}

func TestRouter_L1Complete(t *testing.T) {
	idx := buildTestIndex()
	router := intent.NewRouter(idx, nil, nil)
	result := router.Route("车型配置有哪些")
	if result.ResolvedBy != "rule" {
		t.Fatalf("expected rule, got %s", result.ResolvedBy)
	}
	if !result.IsComplete() {
		t.Fatal("expected complete intent")
	}
}

// mock embedding encoder
type mockEncoder struct{}

func (m *mockEncoder) Encode(text string) ([]float64, error) {
	// 返回固定向量用于测试
	return []float64{0.5, 0.5, 0.5}, nil
}

func (m *mockEncoder) EncodeBatch(texts []string) ([][]float64, error) {
	vecs := make([][]float64, len(texts))
	for i := range texts {
		vecs[i] = []float64{0.5, 0.5, 0.5}
	}
	return vecs, nil
}

// mock LLM
type mockLLM struct{}

func (m *mockLLM) Resolve(query string, ctx string) (*intent.Intent, error) {
	return &intent.Intent{
		Entities:   []intent.EntityRef{{Type: "VehicleTrim", Name: "unknown", Confidence: 0.7}},
		Operation:  "lookup",
		Confidence: 0.75,
		Trace:      []string{"L3:mock"},
	}, nil
}

func TestRouter_L2SemanticMatch(t *testing.T) {
	idx := buildTestIndex()
	si := intent.NewSemanticIndex(&mockEncoder{}, intent.SemanticIndexConfig{
		ThresholdHigh: 0.4, // 低阈值让 mock 向量能命中
		ThresholdLow:  0.2,
	})
	si.Load(
		[]intent.EntityEntry{
			{ID: "VehicleTrim", Text: "车型配置", Vec: []float64{0.5, 0.5, 0.5}},
		},
		[]intent.PropertyEntry{
			{EntityType: "VehicleTrim", Name: "guide_price", Text: "指导价", Vec: []float64{0.5, 0.5, 0.5}},
		},
		[]intent.RelationEntry{
			{Type: "belongs_to", Text: "属于", Vec: []float64{0.5, 0.5, 0.5}},
		},
	)
	router := intent.NewRouter(idx, si, nil)
	// "帮我列出所有的" — L1 有操作词但无实体 → L2 补全
	result := router.Route("帮我列出所有的")
	if result == nil {
		t.Fatal("expected result from L2")
	}
	if result.ResolvedBy != "embedding" {
		t.Fatalf("expected embedding, got %s", result.ResolvedBy)
	}
	if len(result.Entities) == 0 {
		t.Fatal("expected entity from semantic match")
	}
}

func TestRouter_L3LLMFallback(t *testing.T) {
	idx := buildTestIndex()
	router := intent.NewRouter(idx, nil, &mockLLM{})
	result := router.Route("这辆车的保养周期是多久")
	if result == nil {
		t.Fatal("expected result from L3")
	}
	if result.ResolvedBy != "llm" {
		t.Fatalf("expected llm, got %s", result.ResolvedBy)
	}
}

func TestRouter_AllMiss(t *testing.T) {
	idx := buildTestIndex()
	router := intent.NewRouter(idx, nil, nil)
	result := router.Route("今天天气怎么样")
	if len(result.UnresolvedSpans) == 0 {
		t.Fatal("expected unresolved spans")
	}
}

func TestRouter_CacheHit(t *testing.T) {
	idx := buildTestIndex()
	router := intent.NewRouter(idx, nil, nil)
	// 第一次调用
	router.Route("车型配置有哪些")
	// 第二次应该命中缓存
	result := router.Route("车型配置有哪些")
	found := false
	for _, t2 := range result.Trace {
		if t2 == "cache:hit" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected cache hit")
	}
}

func TestSemanticIndex_CosineSimilarity(t *testing.T) {
	enc := &mockEncoder{}
	si := intent.NewSemanticIndex(enc, intent.SemanticIndexConfig{
		ThresholdHigh: 0.9,
		ThresholdLow:  0.5,
	})
	// 加载一个实体，向量 = [1, 0, 0]
	si.Load(
		[]intent.EntityEntry{{ID: "car", Text: "汽车", Vec: []float64{1, 0, 0}}},
		nil, nil,
	)
	// mock encoder 返回 [0.5, 0.5, 0.5]，与 [1,0,0] 的 cosine = 0.577
	partial := &intent.Intent{Constraints: map[string]any{}}
	result, _ := si.Match("汽车", partial)
	// 0.577 < ThresholdHigh(0.9)，不应命中
	if len(result.Entities) > 0 {
		t.Fatal("should not match with low cosine")
	}
}

func TestFlywheel_SuggestAliases(t *testing.T) {
	fw := intent.NewFlywheel()
	for i := 0; i < 5; i++ {
		fw.Record("萝卜坑", &intent.Intent{
			Entities:   []intent.EntityRef{{Type: "JobRequirement"}},
			ResolvedBy: "llm",
		})
	}
	suggestions := fw.SuggestAliases(3)
	if len(suggestions) == 0 {
		t.Fatal("expected alias suggestion")
	}
	if suggestions[0].EntityType != "JobRequirement" {
		t.Fatalf("expected JobRequirement, got %s", suggestions[0].EntityType)
	}
}

func TestRuleMatch_RelationKeyword(t *testing.T) {
	idx := buildTestIndex()
	result := intent.RuleMatch("比亚迪汉属于哪个品牌", idx)
	if result == nil {
		t.Fatal("expected match")
	}
	if result.Relation != "belongs_to" {
		t.Fatalf("expected relation belongs_to, got %s", result.Relation)
	}
}

func TestSemanticIndex_RelationMatch(t *testing.T) {
	enc := &mockEncoder{}
	si := intent.NewSemanticIndex(enc, intent.SemanticIndexConfig{
		ThresholdHigh: 0.4,
		ThresholdLow:  0.2,
	})
	si.Load(
		[]intent.EntityEntry{
			{ID: "VehicleTrim", Text: "车型", Vec: []float64{0.5, 0.5, 0.5}},
		},
		nil,
		[]intent.RelationEntry{
			{Type: "has_recall", Text: "召回", Vec: []float64{0.5, 0.5, 0.5}},
			{Type: "competes_with", Text: "竞品 竞争对手", Vec: []float64{0.4, 0.6, 0.5}},
		},
	)
	partial := &intent.Intent{
		Entities:    []intent.EntityRef{{Type: "VehicleTrim"}},
		Operation:   "traverse",
		Constraints: map[string]any{},
	}
	result, traces := si.Match("有没有被召回", partial)
	if result.Relation == "" {
		t.Fatal("expected relation match")
	}
	if len(traces) == 0 {
		t.Fatal("expected trace entries")
	}
}
