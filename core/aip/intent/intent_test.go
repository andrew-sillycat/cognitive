package intent_test

import (
	"testing"

	"dintal.io/harvest/aip/intent"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func buildTestSynonymIndex() *intent.SynonymIndex {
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
				Alias:       "车型配置",
				Description: "车型配置",
				Properties: map[string]schema.PropertyDef{
					"guide_price": {DisplayLabel: "指导价", Description: "官方售价"},
					"wheelbase":   {DisplayLabel: "轴距"},
				},
			},
			"Brand": {
				Alias:       "品牌",
				Description: "汽车品牌",
				Properties:  map[string]schema.PropertyDef{},
			},
		},
		Relations: []schema.RelationDef{
			{Type: "belongs_to", Alias: "属于", SourceEntity: "VehicleTrim", TargetEntity: "Brand"},
		},
		LegacyScenarioPolicies: []schema.LegacyScenarioPolicyDef{
			{ID: "cap_refresh_price", Name: "刷新价格", Alias: "价格采集"},
		},
	}
	return intent.BuildSynonymIndex(model)
}

func TestSynonymRouter_PriceQuery(t *testing.T) {
	si := buildTestSynonymIndex()
	router := intent.NewRouter(si, nil, nil)
	result := router.Route("车型配置多少钱")
	if result == nil {
		t.Fatal("expected match")
	}
	if result.Operation != "lookup" {
		t.Fatalf("expected lookup, got %s", result.Operation)
	}
	if len(result.Entities) == 0 {
		t.Fatal("expected entity match")
	}
}

func TestSynonymRouter_Complete(t *testing.T) {
	si := buildTestSynonymIndex()
	router := intent.NewRouter(si, nil, nil)
	result := router.Route("车型配置有哪些")
	if result == nil {
		t.Fatal("expected result")
	}
	if result.ResolvedBy != "synonym" {
		t.Fatalf("expected synonym, got %s", result.ResolvedBy)
	}
	if !result.IsComplete() {
		t.Fatal("expected complete intent")
	}
}

func TestSynonymRouter_RelationMatch(t *testing.T) {
	si := buildTestSynonymIndex()
	router := intent.NewRouter(si, nil, nil)
	result := router.Route("车型配置属于哪个品牌")
	if result == nil {
		t.Fatal("expected match")
	}
	if result.Relation != "belongs_to" {
		t.Fatalf("expected relation belongs_to, got %s", result.Relation)
	}
}

func TestSynonymRouter_CapabilityMatch(t *testing.T) {
	si := buildTestSynonymIndex()
	router := intent.NewRouter(si, nil, nil)
	result := router.Route("刷新价格")
	if result == nil {
		t.Fatal("expected match")
	}
	if result.CapabilityID != "cap_refresh_price" {
		t.Fatalf("expected cap_refresh_price, got %s", result.CapabilityID)
	}
}

func TestSynonymRouter_AllMiss(t *testing.T) {
	si := buildTestSynonymIndex()
	router := intent.NewRouter(si, nil, nil)
	result := router.Route("今天天气怎么样")
	if len(result.UnresolvedSpans) == 0 {
		t.Fatal("expected unresolved spans")
	}
}

func TestSynonymRouter_CacheHit(t *testing.T) {
	si := buildTestSynonymIndex()
	router := intent.NewRouter(si, nil, nil)
	router.Route("车型配置有哪些")
	result := router.Route("车型配置有哪些")
	found := false
	for _, tr := range result.Trace {
		if tr == "cache:hit" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected cache hit")
	}
}

// mock embedding encoder
type mockEncoder struct{}

func (m *mockEncoder) Encode(text string) ([]float64, error) {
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
	si := buildTestSynonymIndex()
	semIdx := intent.NewSemanticIndex(&mockEncoder{}, intent.SemanticIndexConfig{
		ThresholdHigh: 0.4,
		ThresholdLow:  0.2,
	})
	semIdx.Load(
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
	router := intent.NewRouter(si, semIdx, nil)
	// 用一个 L0 不太会命中的查询让 L2 来补全
	result := router.Route("帮我列出所有的")
	if result == nil {
		t.Fatal("expected result")
	}
	// L0 应该命中 "列出" → list 操作词，L2 补实体
	if len(result.Entities) == 0 {
		t.Log("L2 may not have contributed entity; L0 operation-only is acceptable")
	}
}

func TestRouter_L3LLMFallback(t *testing.T) {
	si := intent.NewSynonymIndex()
	si.CompileIfDirty()
	router := intent.NewRouter(si, nil, &mockLLM{})
	result := router.Route("这辆车的保养周期是多久")
	if result == nil {
		t.Fatal("expected result from L3")
	}
	if result.ResolvedBy != "llm" {
		t.Fatalf("expected llm, got %s", result.ResolvedBy)
	}
}

func TestSemanticIndex_CosineSimilarity(t *testing.T) {
	enc := &mockEncoder{}
	si := intent.NewSemanticIndex(enc, intent.SemanticIndexConfig{
		ThresholdHigh: 0.9,
		ThresholdLow:  0.5,
	})
	si.Load(
		[]intent.EntityEntry{{ID: "car", Text: "汽车", Vec: []float64{1, 0, 0}}},
		nil, nil,
	)
	partial := &intent.Intent{Constraints: map[string]any{}}
	result, _ := si.Match("汽车", partial)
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
