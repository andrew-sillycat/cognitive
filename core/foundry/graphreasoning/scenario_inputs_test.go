package graphreasoning

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestScenarioDirectRelationEdit(t *testing.T) {
	ctx := t.Context()
	model := industrialModel(true)
	model.GraphReasoning.Presets[2].Direction = "outbound"
	svc := seedIndustrialModel(t, model)
	scope := Scope{Tenant: "synthetic-industrial", Org: "demo", User: "analyst", DataTenant: "synthetic-industrial"}
	in := ScenarioInputsRequest{ID: "IND-B", Preset: "chain_shock"}
	got, err := svc.ScenarioInputs(ctx, scope, in)
	if err != nil || len(got.RelationProperties["c-ab"]) != 1 || got.RelationProperties["c-ab"][0].Key != "output_share_bps" {
		t.Fatalf("missing actual edge property: %+v %v", got, err)
	}
	var edit RelationShockSpec
	if err := json.Unmarshal([]byte(`{"edgeId":"c-ab","property":"output_share_bps","deltaPctBps":0}`), &edit); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(edit)
	if err != nil || !strings.Contains(string(raw), `"deltaPctBps":0`) {
		t.Fatalf("lost explicit zero: %s %v", raw, err)
	}
	expected := int64(5000)
	edit.DeltaPctBps, edit.ExpectedValue = -2549, &expected
	req := QueryRequest{Mode: "simulate", Preset: in.Preset, SeedIDs: []string{in.ID}, AsOf: got.AsOf, RelationShock: &edit,
		Shock: &ShockSpec{EntityID: in.ID, Property: "output_fen", DeltaPctBps: -5000}}
	out, err := svc.Query(ctx, scope, req)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]any{}
	for _, edge := range out.Graph.Edges {
		seen[edge.ID] = edge.Properties["output_share_bps"]
	}
	if seen["c-ab"] != int64(3725) || seen["c-bc"] != int64(6000) || len(out.Simulation.RuleTransitions) != 0 {
		t.Fatalf("incorrect combined edit %+v", out)
	}
	for _, n := range out.Graph.Nodes {
		if n.ID == in.ID && n.Properties["output_fen"] != int64(200000000000) {
			t.Fatal("lost object edit")
		}
	}
	for _, impact := range out.Simulation.ImpactedNodes {
		if impact.Hop > 0 && impact.Severity != "related" {
			t.Fatal("invented risk without a rule")
		}
	}
	again, err := svc.ScenarioInputs(ctx, scope, in)
	if err != nil || again.Graph.Edges[0].Properties["output_share_bps"] != int64(5000) {
		t.Fatalf("mutated real edge: %+v %v", again, err)
	}
	edit.EdgeID, req.SeedIDs, req.Shock = "c-bc", []string{"IND-A"}, nil
	if _, err := svc.Query(ctx, scope, req); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("accepted unrelated edge: %v", err)
	}
}

func TestScenarioInputsBoundedByAnchorAndPreview(t *testing.T) {
	ctx := t.Context()
	svc := seedIndustrialModel(t, industrialModel(true))
	scope := Scope{Tenant: "synthetic-industrial", Org: "demo", User: "analyst", DataTenant: "synthetic-industrial"}
	in := ScenarioInputsRequest{ID: "IND-A", Preset: "chain_shock"}
	// A large, unrelated slice of the same tenant cannot push out c-ab.
	rows := func(from string, count int) {
		t.Helper()
		_, err := svc.db.ExecContext(ctx, `INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,review_state)
			SELECT '00-' || ?::text || '-' || i, ?, ?, 'contributes_to', 'IND-C', 'approved'
			FROM generate_series(1,?) AS i`, from, scope.DataTenant, from, count)
		if err != nil {
			t.Fatal(err)
		}
	}
	rows("IND-B", maxScannedEdges+1)
	one, err := svc.ScenarioInputs(ctx, scope, in)
	if err != nil || one.Graph.Truncated || len(one.Graph.Edges) != 1 || one.Graph.Edges[0].ID != "c-ab" {
		t.Fatalf("unrelated volume clipped anchor: %+v %v", one, err)
	}
	rows("IND-A", maxPreviewEdges)
	preview, err := svc.ScenarioInputs(ctx, scope, in)
	if err != nil || !preview.Graph.Truncated || len(preview.Graph.Edges) != maxPreviewEdges {
		t.Fatalf("preview budget failed: %v", err)
	}
	in.ID = "IND-B"
	clipped, err := svc.ScenarioInputs(ctx, scope, in)
	if err != nil || !clipped.Graph.Truncated || len(clipped.Graph.Edges) != 0 || clipped.Node.ID != "IND-B" {
		t.Fatalf("partial dependency scan exposed candidate links: %v", err)
	}
}

func TestScenarioInputsAndExecutionShareEligibility(t *testing.T) {
	ctx := t.Context()
	model := industrialModel(true)
	props := model.EntityTypes["Industry"].Properties
	props["ratio"] = schema.PropertyDef{Type: "rate_bps"}
	props["code"] = schema.PropertyDef{Type: "int64"}
	props["calculated"] = schema.PropertyDef{Type: "money_fen", Supply: schema.SupplyDef{Kind: "derived"}}
	props["unreported"] = schema.PropertyDef{Type: "money_fen"}
	props["unusable"] = schema.PropertyDef{Type: "number"}
	props["global"] = schema.PropertyDef{Type: "int", Scope: "type"}
	props["zero"] = schema.PropertyDef{Type: "money_fen"}
	props["series"] = schema.PropertyDef{Type: "int", Shape: "windowed"}
	props["loss"] = schema.PropertyDef{Type: "int64"}
	svc := seedIndustrialModel(t, model)
	const tenant = "synthetic-industrial"
	scope := Scope{Tenant: tenant, Org: "demo", User: "analyst", DataTenant: tenant}
	_, err := svc.db.ExecContext(ctx, `UPDATE entity SET props='{"code":82,"output_fen":740000001,"ratio":8000,"calculated":2,"unusable":3.5,"global":99,"zero":0,"series":47,"loss":-8,"private":201}'
		WHERE tenant_id=? AND id='IND-B'`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	in := ScenarioInputsRequest{ID: "IND-B", EntityType: "Industry", Preset: "chain_shock"}
	got, err := svc.ScenarioInputs(ctx, scope, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.AsOf == "" || got.ModelVersion != model.Version || got.Node.Properties["output_fen"] != int64(740000001) || got.Node.Properties["private"] != nil ||
		len(got.Properties) != 3 || got.Properties[0].Key != "output_fen" || got.Properties[0].Label != "行业产值" || got.Properties[1].Key != "ratio" || got.Properties[2].Key != "zero" {
		t.Fatalf("wrong selectable fields: %+v, facts: %+v", got.Properties, got.Node.Properties)
	}
	if got.Graph.Truncated || len(got.Graph.Nodes) != 3 || len(got.Graph.Edges) != 2 || got.Graph.Edges[0].Properties["output_share_bps"] != int64(5000) {
		t.Fatalf("missing a direction or properties: %+v", got.Graph)
	}
	in.ScopeNodeIDs = []string{"IND-B", "IND-C"}
	canvas, err := svc.ScenarioInputs(ctx, scope, in)
	if err != nil || len(canvas.Graph.Nodes) != 2 || len(canvas.Graph.Edges) != 1 || canvas.Graph.Edges[0].ID != "c-bc" {
		t.Fatalf("canvas: %+v %v", canvas, err)
	}
	req := QueryRequest{Mode: "simulate", Preset: in.Preset, SeedIDs: []string{in.ID}, AsOf: got.AsOf}
	for _, key := range []string{"code", "calculated", "unreported", "unusable", "global", "private", "series", "loss"} {
		req.Shock = &ShockSpec{EntityID: in.ID, Property: key, DeltaPctBps: 100}
		if _, err = svc.Query(ctx, scope, req); !errors.Is(err, query.ErrInvalid) {
			t.Fatalf("accepted %q: %v", key, err)
		}
	}
	req.Shock = &ShockSpec{EntityID: in.ID, Property: "ratio", DeltaPctBps: 2600}
	if _, err = svc.Query(ctx, scope, req); !errors.Is(err, query.ErrInvalid) {
		t.Fatalf("rate silently capped: %v", err)
	}
	before := int64(8000)
	req.Shock.DeltaPctBps, req.Shock.ExpectedValue = 2500, &before
	if _, err = svc.Query(ctx, scope, req); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.db.ExecContext(ctx, `UPDATE entity SET props='{"ratio":7900}' WHERE tenant_id=? AND id='IND-B'`, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Query(ctx, scope, req); !errors.Is(err, ErrScenarioInputChanged) {
		t.Fatalf("stale value accepted: %v", err)
	}
}

func TestScenarioExclusionsRequireLiveDirectTemplateLinks(t *testing.T) {
	ctx := t.Context()
	svc := seedIndustrialModel(t, industrialModel(true))
	scope := Scope{Tenant: "synthetic-industrial", Org: "demo", User: "analyst", DataTenant: "synthetic-industrial"}
	in := ScenarioInputsRequest{ID: "IND-A", Preset: "chain_shock"}
	result, err := svc.ScenarioInputs(ctx, scope, in)
	if err != nil || len(result.Graph.Nodes) != 2 || len(result.Graph.Edges) != 1 || result.Graph.Edges[0].ID != "c-ab" {
		t.Fatalf("expected only immediate neighbors: %+v %v", result, err)
	}
	req := QueryRequest{Mode: "simulate", Preset: in.Preset, SeedIDs: []string{"IND-A"}, DisabledEdgeIDs: []string{"c-ab"}, AsOf: result.AsOf}
	out, err := svc.Query(ctx, scope, req)
	if err != nil || out.Simulation == nil || !strings.HasPrefix(out.Simulation.ShockSummary, "临时解除 1 条直接关系") {
		t.Fatalf("wrong removal summary: %+v %v", out, err)
	}
	for _, id := range []string{"c-bc", "absent"} {
		req.DisabledEdgeIDs = []string{id}
		if _, err = svc.Query(ctx, scope, req); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("accepted %q outside immediate neighborhood: %v", id, err)
		}
	}
	req.SeedIDs, req.DisabledEdgeIDs = []string{"IDX-GDP"}, []string{"d-1"}
	if _, err = svc.Query(ctx, scope, req); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("accepted non-template link: %v", err)
	}
	req.Relations = []string{"derived_from"}
	if _, err = svc.Query(ctx, scope, req); !errors.Is(err, query.ErrInvalid) {
		t.Fatalf("accepted template override: %v", err)
	}
}
