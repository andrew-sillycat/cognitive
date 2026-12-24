package projection

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
)

func TestIntentRouterViewRoutesWithSignalsAndGaps(t *testing.T) {
	model, err := loader.LoadYAML("../testdata/model_packs/auto_retail/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}

	view := NewProjector(model).IntentRouterView()
	matched := view.Route(IntentRouteRequest{Text: "帮我对比 比亚迪汉 和 Model 3 的价格"})
	if matched.Intent != "compare_vehicle" {
		t.Fatalf("expected compare_vehicle intent, got %q", matched.Intent)
	}
	if matched.NeedsSemanticRouter {
		t.Fatal("expected rule route to be enough")
	}
	if matched.OperationalSignal != "" || matched.CapabilityGap != "" {
		t.Fatalf("matched route should not emit signal/gap, got %q/%q", matched.OperationalSignal, matched.CapabilityGap)
	}

	miss := view.Route(IntentRouteRequest{Text: "帮我判断售后投诉赔付策略"})
	if !miss.NeedsSemanticRouter {
		t.Fatal("expected unmatched query to need semantic router")
	}
	if miss.OperationalSignal != "unknown_intent" {
		t.Fatalf("expected unknown_intent signal, got %q", miss.OperationalSignal)
	}
	if miss.CapabilityGap != "ReasoningGap" {
		t.Fatalf("expected ReasoningGap, got %q", miss.CapabilityGap)
	}
}

func TestIntentRouterViewFiltersEntityTypesByEntryPoint(t *testing.T) {
	model, err := loader.LoadYAML("../testdata/model_packs/auto_retail/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}

	view := NewProjector(model).IntentRouterView()
	business := view.Route(IntentRouteRequest{Text: "营销 活动 Campaign"})
	if business.Intent == "manage_campaign" {
		t.Fatal("expected business entry point to filter operator entity intent")
	}
	if !business.NeedsSemanticRouter {
		t.Fatal("expected filtered business route to need semantic router")
	}

	operator := view.Route(IntentRouteRequest{Text: "营销 活动 Campaign", EntryPoint: "operator"})
	if operator.Intent != "manage_campaign" {
		t.Fatalf("expected operator route to match manage_campaign, got %q", operator.Intent)
	}
	if operator.NeedsSemanticRouter {
		t.Fatal("expected operator route to be enough")
	}
	if len(operator.EntityTypes) != 1 || operator.EntityTypes[0] != "Campaign" {
		t.Fatalf("expected filtered entity types [Campaign], got %#v", operator.EntityTypes)
	}

	supportingAsOperator := view.Route(IntentRouteRequest{Text: "竞品关系 CompeteRelation", EntryPoint: "operator"})
	if supportingAsOperator.Intent == "inspect_compete_relation" {
		t.Fatal("expected operator entry point to filter supporting entity intent")
	}

	governance := view.Route(IntentRouteRequest{Text: "竞品关系 CompeteRelation", EntryPoint: "governance"})
	if governance.Intent != "inspect_compete_relation" {
		t.Fatalf("expected governance route to match inspect_compete_relation, got %q", governance.Intent)
	}
	if governance.NeedsSemanticRouter {
		t.Fatal("expected governance route to be enough")
	}
}
