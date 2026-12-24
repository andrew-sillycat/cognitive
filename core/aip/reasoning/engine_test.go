package reasoning

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

type stubExtractor struct{ intent ReasoningIntent }

func (s stubExtractor) Extract(context.Context, string) (ReasoningIntent, error) {
	return s.intent, nil
}

type stubOAGClient struct {
	results  map[string]*oag.OAGQueryResult
	requests []oag.QueryRequest
}

func (s *stubOAGClient) BusinessGraphQuery(_ context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error) {
	s.requests = append(s.requests, req)
	if len(req.Target.EntityTypes) == 0 {
		return &oag.OAGQueryResult{}, nil
	}
	key := req.Target.EntityTypes[0]
	if req.QueryType != "" {
		if result, ok := s.results[string(req.QueryType)+":"+key]; ok {
			return result, nil
		}
	}
	if result, ok := s.results[key]; ok {
		return result, nil
	}
	return &oag.OAGQueryResult{}, nil
}

func TestEngineReturnsEligibleAnswerWithCitationsAndTrace(t *testing.T) {
	engine := NewEngine(EngineConfig{
		Extractor: stubExtractor{intent: ReasoningIntent{IntentID: "intent_001", Goal: GoalEligibilityCheck, TargetObjects: []TargetObject{{EntityType: "VehicleTrim", Constraints: map[string]any{"brand": "比亚迪", "series": "汉"}}}, Constraints: map[string]any{"region": "广东"}}},
		OAG: &stubOAGClient{results: map[string]*oag.OAGQueryResult{
			"VehicleTrim":   {Objects: []oag.BusinessObjectView{{ObjectID: "vehicle_trim_001", ObjectType: "VehicleTrim", LifecycleState: registry.LifecycleActive, PrimaryProps: map[string]any{"brand": "比亚迪", "series": "汉", "energy_type": "纯电"}}}},
			"SubsidyPolicy": {Objects: []oag.BusinessObjectView{{ObjectID: "policy_001", ObjectType: "SubsidyPolicy", LifecycleState: registry.LifecycleActive, PrimaryProps: map[string]any{"region": "广东", "status": "effective", "amount": 10000, "policy_basis": "广东新能源补贴政策"}}}},
		}},
	})

	result, err := engine.Ask(context.Background(), "比亚迪汉在广东能拿补贴吗？")
	if err != nil {
		t.Fatalf("ask: %v", err)
	}
	if result.Answer.Conclusion["eligible"] != true {
		t.Fatalf("conclusion = %#v", result.Answer.Conclusion)
	}
	if len(result.Answer.Citations) == 0 {
		t.Fatal("expected citations")
	}
	if result.Trace.Intent.IntentID != "intent_001" || len(result.Trace.RuleEvaluations) == 0 {
		t.Fatalf("trace = %#v", result.Trace)
	}
}

func TestEngineReturnsNoDataAnswerWithoutSchemaWhenInstancesAreEmpty(t *testing.T) {
	engine := NewEngine(EngineConfig{
		Extractor: stubExtractor{intent: ReasoningIntent{IntentID: "intent_feedback", Goal: GoalLookup, TargetObjects: []TargetObject{{EntityType: "Feedback", Constraints: map[string]any{"UNIT_NAME": "区发改委"}}}}},
		OAG: &stubOAGClient{results: map[string]*oag.OAGQueryResult{
			"schema_lookup:Feedback": {Schema: &oag.SchemaResult{Answer: "## 反馈（Feedback）\n\n| 属性 | 字段名 | 类型 |", Items: []oag.SchemaItem{{Name: "CHECK_STATUS", Alias: "复核状态"}}}},
			"object_search:Feedback": {Objects: nil},
		}},
	})

	result, err := engine.Ask(context.Background(), "区发改委近三个月的反馈情况如何？")
	if err != nil {
		t.Fatalf("ask: %v", err)
	}
	if strings.Contains(result.Answer.Answer, "| 属性 | 字段名 |") || strings.Contains(result.Answer.Answer, "共 8 个属性") {
		t.Fatalf("answer should not include schema when instances are empty: %s", result.Answer.Answer)
	}
	if !strings.Contains(result.Answer.Answer, "暂无实例数据") {
		t.Fatalf("answer should explain missing instances: %s", result.Answer.Answer)
	}
	if result.Answer.Conclusion["status"] != "no_instance_data" {
		t.Fatalf("conclusion = %#v", result.Answer.Conclusion)
	}
}

func TestEngineNormalizesCollectionQuestionToOntologyObjectSearch(t *testing.T) {
	oagClient := &stubOAGClient{results: map[string]*oag.OAGQueryResult{
		"schema_lookup:Feedback": {Schema: &oag.SchemaResult{Answer: "## 反馈（Feedback）\n\n| 属性 | 字段名 | 类型 |\n| 反馈单位 | UNIT_NAME | 文本 |", Items: []oag.SchemaItem{{Name: "UNIT_NAME", Alias: "责任单位"}}}},
		"object_search:Feedback": {Objects: []oag.BusinessObjectView{
			{ObjectID: "FB_FGW_20260410", ObjectType: "Feedback", LifecycleState: registry.LifecycleActive, PrimaryProps: map[string]any{"UNIT_NAME": "区发改委", "FB_DATE": "2026-04-10"}},
			{ObjectID: "FB_FGW_20260512", ObjectType: "Feedback", LifecycleState: registry.LifecycleActive, PrimaryProps: map[string]any{"UNIT_NAME": "区发改委", "FB_DATE": "2026-05-12"}},
			{ObjectID: "FB_FGW_20260606", ObjectType: "Feedback", LifecycleState: registry.LifecycleActive, PrimaryProps: map[string]any{"UNIT_NAME": "区发改委", "FB_DATE": "2026-06-06"}},
		}},
	}}
	engine := NewEngine(EngineConfig{
		Extractor: stubExtractor{intent: ReasoningIntent{IntentID: "intent_feedback", Goal: GoalLookup, TargetObjects: []TargetObject{{EntityType: "Feedback", ObjectID: "FB_FGW_20260410", Constraints: map[string]any{"name": "区发改委"}}}}},
		OAG:       oagClient,
		Now:       func() time.Time { return time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local) },
	})

	result, err := engine.Ask(context.Background(), "区发改委近三个月的反馈情况如何？")
	if err != nil {
		t.Fatalf("ask: %v", err)
	}
	if result.Trace.Plan.OntologyQuery == nil || result.Trace.Plan.OntologyQuery.Kind != OntologyQueryObjectSearch {
		t.Fatalf("ontology query = %#v", result.Trace.Plan.OntologyQuery)
	}
	filters := result.Trace.Plan.OntologyQuery.Filters
	if filters["UNIT_NAME"] != "区发改委" || filters["FB_DATE__gte"] != "2026-03-15" {
		t.Fatalf("filters = %#v", filters)
	}
	if result.Trace.Intent.TargetObjects[0].ObjectID != "" || result.Trace.Intent.Goal != GoalList {
		t.Fatalf("intent was not normalized: %#v", result.Trace.Intent)
	}
	var dataReq *oag.QueryRequest
	for i := range oagClient.requests {
		if oagClient.requests[i].QueryType == oag.QueryObjectSearch {
			dataReq = &oagClient.requests[i]
		}
	}
	if dataReq == nil || dataReq.Query.Filters["UNIT_NAME"] != "区发改委" || dataReq.Query.Filters["FB_DATE__gte"] != "2026-03-15" {
		t.Fatalf("object_search request = %#v", dataReq)
	}
	if result.Answer.Conclusion["instance_count"] != 3 {
		t.Fatalf("conclusion = %#v", result.Answer.Conclusion)
	}
	if strings.Contains(result.Answer.Answer, "| 属性 | 字段名 |") || strings.Contains(result.Answer.Answer, "## 反馈（Feedback）") {
		t.Fatalf("answer should not include schema definitions with instance data: %s", result.Answer.Answer)
	}
}

func TestEngineReturnsGapSignalWhenOAGHasNoPolicy(t *testing.T) {
	engine := NewEngine(EngineConfig{
		Extractor: stubExtractor{intent: ReasoningIntent{IntentID: "intent_001", Goal: GoalEligibilityCheck, TargetObjects: []TargetObject{{EntityType: "VehicleTrim", Constraints: map[string]any{"brand": "比亚迪", "series": "汉"}}}, Constraints: map[string]any{"region": "广东"}}},
		OAG: &stubOAGClient{results: map[string]*oag.OAGQueryResult{
			"VehicleTrim":   {Objects: []oag.BusinessObjectView{{ObjectID: "vehicle_trim_001", ObjectType: "VehicleTrim", LifecycleState: registry.LifecycleActive, PrimaryProps: map[string]any{"brand": "比亚迪", "series": "汉", "energy_type": "纯电"}}}},
			"SubsidyPolicy": {Objects: nil},
		}},
	})

	result, err := engine.Ask(context.Background(), "比亚迪汉在广东能拿补贴吗？")
	if err != nil {
		t.Fatalf("ask: %v", err)
	}
	if result.Answer.Conclusion["status"] != "unable_to_confirm" {
		t.Fatalf("conclusion = %#v", result.Answer.Conclusion)
	}
	if len(result.Trace.GapSignals) == 0 || len(result.Trace.GapSignals[0].EvidenceOfAbsence) == 0 {
		t.Fatalf("gap signals = %#v", result.Trace.GapSignals)
	}
	if !strings.Contains(result.Answer.Answer, "无法确认") {
		t.Fatalf("answer = %s", result.Answer.Answer)
	}
}
