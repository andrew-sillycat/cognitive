package graphreasoning

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestTemplateExecutionAndPreview(t *testing.T) {
	m := industrialModel(true)
	scope := Scope{Tenant: "synthetic-industrial", DataTenant: "synthetic-industrial", Org: "demo", User: "analyst"}
	p := &m.GraphReasoning.Presets[0]
	p.TargetTypes = []string{"Industry"}
	p.MaxHops = 4
	p.LockedParameters = []string{"threshold_bps", "max_hops"}
	p.Presentation = &schema.GraphReasoningPresentation{Placements: []string{"inspector"}}
	svc := seedIndustrialModel(t, m)
	for _, req := range []QueryRequest{
		{TargetID: "IND-C", MaxHops: 2},
		{TargetID: "IND-C", ThresholdBps: 9000},
		{TargetID: "IND-C", WeightField: "unexpected"},
		{TargetID: "IDX-GDP"},
	} {
		req.Mode, req.Preset = p.Algorithm, p.ID
		if _, err := svc.Query(t.Context(), scope, req); err == nil {
			t.Fatalf("accepted invalid override %+v", req)
		}
	}
	if _, err := svc.Query(t.Context(), scope, QueryRequest{Mode: p.Algorithm, Preset: p.ID, TargetID: "IND-C", MaxHops: 4, ThresholdBps: 2500}); err != nil {
		t.Fatal(err)
	}
	draft := m.GraphReasoning.Presets[1]
	draft.ID = "test_draft"
	draft.LockedParameters = []string{"relations"}
	draft.Presentation = &schema.GraphReasoningPresentation{Placements: []string{"subgraph"}}
	result, err := svc.Preview(t.Context(), scope, draft, "")
	if err != nil || len(result.Cycles) != 1 {
		t.Fatal("preview", err)
	}
	req := QueryRequest{Mode: "cycles", Preset: draft.ID}
	if _, err := svc.Query(t.Context(), scope, req); err == nil {
		t.Fatal("preview leaked into live queries")
	}
	m.GraphReasoning.Presets = append(m.GraphReasoning.Presets, draft)
	req.Relations = []string{"contributes_to"}
	if _, err := svc.Query(t.Context(), scope, req); err == nil {
		t.Fatal("accepted modified locked relations")
	}
	g := GraphInstance{Name: "test", Kind: "template", Template: &TemplateSpec{RootEntityType: "Industry", AnalysisPreset: draft.ID}}
	if err := validateGraphInput(m, &g); err != nil {
		t.Fatal(err)
	}
	m.GraphReasoning.Presets[3].Disabled = true
	req.Relations = nil
	if _, err := svc.Query(t.Context(), scope, req); err == nil {
		t.Fatal("offline preset executable")
	}
	if err := validateGraphInput(m, &g); err == nil {
		t.Fatal("offline preset can still be bound")
	}
}
