package reasoning

import (
	"context"
	"strings"
	"testing"

	"dintal.io/ontology/oag"
	"dintal.io/ontology/registry"
)

type stubExtractor struct{ intent ReasoningIntent }

func (s stubExtractor) Extract(context.Context, string) (ReasoningIntent, error) {
	return s.intent, nil
}

type stubOAGClient struct {
	results map[string]*oag.OAGQueryResult
}

func (s stubOAGClient) BusinessGraphQuery(_ context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error) {
	if len(req.Target.EntityTypes) > 0 {
		return s.results[req.Target.EntityTypes[0]], nil
	}
	return &oag.OAGQueryResult{}, nil
}

func TestEngineReturnsEligibleAnswerWithCitationsAndTrace(t *testing.T) {
	engine := NewEngine(EngineConfig{
		Extractor: stubExtractor{intent: ReasoningIntent{IntentID: "intent_001", Goal: GoalEligibilityCheck, TargetObjects: []TargetObject{{EntityType: "VehicleTrim", Constraints: map[string]any{"brand": "比亚迪", "series": "汉"}}}, Constraints: map[string]any{"region": "广东"}}},
		OAG: stubOAGClient{results: map[string]*oag.OAGQueryResult{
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

func TestEngineReturnsGapSignalWhenOAGHasNoPolicy(t *testing.T) {
	engine := NewEngine(EngineConfig{
		Extractor: stubExtractor{intent: ReasoningIntent{IntentID: "intent_001", Goal: GoalEligibilityCheck, TargetObjects: []TargetObject{{EntityType: "VehicleTrim", Constraints: map[string]any{"brand": "比亚迪", "series": "汉"}}}, Constraints: map[string]any{"region": "广东"}}},
		OAG: stubOAGClient{results: map[string]*oag.OAGQueryResult{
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
