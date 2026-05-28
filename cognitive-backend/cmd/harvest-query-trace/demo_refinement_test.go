package main

import (
	"context"
	"testing"

	"dintal.io/harvest/intent"
	"dintal.io/harvest/intent/planner"
	"dintal.io/harvest/refinement"
	"dintal.io/harvest/trace"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

func TestRefinementDemoAdvancesAllSteps(t *testing.T) {
	a := newTestDemoApp()
	var state demoState
	var err error
	for i := 0; i < 9; i++ {
		state, err = a.demo.advance(context.Background())
		if err != nil {
			t.Fatalf("advance %d: %v", i+1, err)
		}
	}
	if state.Step != 9 {
		t.Fatalf("step = %d", state.Step)
	}
	if state.Flow == nil || state.Flow.Stage != refinement.StageClosed {
		t.Fatalf("flow stage = %#v", state.Flow)
	}
	if state.Flow.DataResolution != refinement.DataVerified {
		t.Fatalf("data resolution = %s", state.Flow.DataResolution)
	}
}

func TestRefinementDemoInjectsGraphData(t *testing.T) {
	a := newTestDemoApp()
	advanceN(t, a, 5)
	if !hasDemoChange(a) {
		t.Fatal("expected demo ontology change")
	}
	advanceN(t, a, 2)
	if _, err := a.store.Get(context.Background(), "rc-demo-001"); err != nil {
		t.Fatalf("demo entity missing: %v", err)
	}
	provs, _ := a.prov.GetByEntity(context.Background(), "rc-demo-001")
	if len(provs) == 0 {
		t.Fatal("expected demo provenance")
	}
	advanceN(t, a, 2)
	if a.tracer.Get(demoQuestionID) == nil {
		t.Fatal("expected demo query trace")
	}
	graph := trace.BuildCognitiveGraph(a.cognitiveGraphInput())
	for _, id := range []string{"property:VehicleRecall.affected_count", "entity:rc-demo-001", "question:q-demo-001", "version:1.1.0"} {
		if !graphHasNode(graph, id) {
			t.Fatalf("graph missing node %s", id)
		}
	}
}

func TestRefinementDemoReset(t *testing.T) {
	a := newTestDemoApp()
	advanceN(t, a, 9)
	state := a.demo.reset()
	if state.Step != 0 {
		t.Fatalf("step = %d", state.Step)
	}
	if hasDemoChange(a) {
		t.Fatal("demo change remained after reset")
	}
	if a.tracer.Get(demoQuestionID) != nil {
		t.Fatal("demo query remained after reset")
	}
	if _, err := a.store.Get(context.Background(), "rc-demo-001"); err == nil {
		t.Fatal("demo entity remained after reset")
	}
	graph := trace.BuildCognitiveGraph(a.cognitiveGraphInput())
	if graphHasNode(graph, "entity:rc-demo-001") || graphHasNode(graph, "question:q-demo-001") {
		t.Fatal("demo graph nodes remained after reset")
	}
}

func advanceN(t *testing.T, a *app, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if _, err := a.demo.advance(context.Background()); err != nil {
			t.Fatalf("advance: %v", err)
		}
	}
}

func hasDemoChange(a *app) bool {
	for _, change := range a.ontTrace.List() {
		if change.ID == demoChangeID {
			return true
		}
	}
	return false
}

func graphHasNode(graph trace.CognitiveGraph, id string) bool {
	for _, node := range graph.Nodes {
		if node.ID == id {
			return true
		}
	}
	return false
}

func newTestDemoApp() *app {
	model := &schema.OntologyModel{Version: "1.0", Domain: "auto_retail", EntityTypes: map[string]schema.EntityTypeDef{
		"VehicleRecall": {Description: "召回公告", IdentityFields: []string{"recall_id"}, Properties: map[string]schema.PropertyDef{
			"recall_id":   {Type: "string", Required: true, Description: "召回编号"},
			"brand":       {Type: "string", Required: true, Description: "品牌"},
			"model":       {Type: "string", Description: "车型"},
			"reason":      {Type: "text", Description: "召回原因"},
			"recall_date": {Type: "string", Description: "召回日期"},
		}},
	}}
	idx := intent.BuildMatchIndex(model)
	store := newMemReg()
	app := &app{model: model, index: idx, router: intent.NewRouter(idx, nil, nil), planner: planner.NewPlanner(&modelAccessor{model: model}), store: store, prov: newMemProv(), tracer: trace.NewQueryTracer(), ontTrace: trace.NewOntologyTracer()}
	app.demo = newRefinementDemo(app)
	store.Put(context.Background(), &registry.Entity{ID: "seed-001", EntityType: "VehicleRecall", Props: map[string]any{"recall_id": "seed-001"}, QualityState: registry.QualityVerified})
	return app
}
