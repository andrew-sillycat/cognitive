package graphreasoning

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestBackingProjectionExactAndBounded(t *testing.T) {
	def := schema.EntityTypeDef{Properties: map[string]schema.PropertyDef{"amount_fen": {Type: "money_fen", Required: true}}}
	model := &schema.OntologyModel{EntityTypes: map[string]schema.EntityTypeDef{"Commitment": def}}
	props, err := backingProperties(def, []byte(`{"amount_fen":9007199254740993,"effective_from":"2024-01-01T00:00:00Z","effective_to":"2026-06-01T00:00:00Z"}`), "terminated", "")
	if err != nil {
		t.Fatal(err)
	}
	one := overlay.BackingLink{Type: "guarantee", Bridge: "G1", From: "P", To: "C"}
	two := one
	two.Bridge = "G2"
	state := overlay.State{Backings: map[string]overlay.Record{
		"G1": {Type: "Commitment", Properties: props},
		"G2": {Type: "Commitment", Properties: map[string]any{"amount_fen": int64(2)}},
	}, Links: []overlay.BackingLink{two, one, one}}
	end := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		at  time.Time
		ids []string
		sum int64
	}{
		{time.Date(2023, 12, 31, 23, 59, 59, 0, time.UTC), []string{"G2"}, 2},
		{time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), []string{"G1", "G2"}, 9007199254740995},
		{end.Add(-time.Microsecond), []string{"G1", "G2"}, 9007199254740995},
		{end, []string{"G2"}, 2},
	} {
		edges, err := foldBacking(state, model, tc.at)
		if err != nil || len(edges) != 1 {
			t.Fatalf("%v: %v %v", tc.at, err, edges)
		}
		p := edges[0].Properties
		ids, ok := p["backing_entity_ids"].([]string)
		if !ok || !slices.Equal(ids, tc.ids) || p["amount_fen"] != tc.sum || p["backing_count"] != int64(len(tc.ids)) {
			t.Fatalf("%v: %v", tc.at, p)
		}
	}
	undated := map[string]any{"business_state": "terminated", "released_at": ""}
	if active, err := backingActive(def, undated, end); err != nil || active {
		t.Fatalf("empty release date revived a terminated contract: %v", err)
	}
	props["amount_fen"] = int64(math.MaxInt64)
	if _, err = foldBacking(state, model, end.Add(-time.Hour)); err == nil {
		t.Fatal("overflow accepted")
	}
	for _, raw := range []string{`{"amount_fen":1.25}`, `{"amount_fen":9223372036854775808}`, `{}`} {
		if _, err = backingProperties(def, []byte(raw), "", ""); err == nil {
			t.Fatalf("accepted invalid money %s", raw)
		}
	}
}

func TestBackingRelationCanvasBoundary(t *testing.T) {
	ctx := t.Context()
	scope := Scope{Tenant: "synthetic-industrial", Org: "demo", User: "analyst", DataTenant: "synthetic-industrial"}
	model := industrialModel(true)
	model.EntityTypes["Facility"] = schema.EntityTypeDef{
		IdentityFields: []string{"code"},
		Properties: map[string]schema.PropertyDef{
			"name":         {Type: "string"},
			"exposure_fen": {Type: "money_fen", Required: true},
		},
	}
	model.EntityTypes["PledgeContract"] = schema.EntityTypeDef{
		Properties: map[string]schema.PropertyDef{
			"pledge_amount_fen": {Type: "money_fen", Required: true},
		},
	}
	model.Relations = append(model.Relations,
		schema.RelationDef{
			Type:         "backed_mitigation",
			SourceEntity: "Industry",
			TargetEntity: "Facility",
			Cardinality:  "M:N",
			Mapping: &schema.RelationMappingDef{
				Mode:         "backing_object",
				BridgeEntity: "PledgeContract",
				SourceLink:   "pledgor_leg",
				TargetLink:   "facility_leg",
			},
		},
		schema.RelationDef{Type: "pledgor_leg", SourceEntity: "PledgeContract", TargetEntity: "Industry", Cardinality: "N:1"},
		schema.RelationDef{Type: "facility_leg", SourceEntity: "PledgeContract", TargetEntity: "Facility", Cardinality: "N:1"},
	)
	model.GraphReasoning.Presets = append(model.GraphReasoning.Presets, schema.GraphReasoningPreset{
		ID:        "backed_ltv_shock",
		Label:     "承载缓释沙箱",
		Algorithm: schema.GraphReasoningAlgorithmSimulate,
		Direction: "outbound",
		MaxHops:   1,
		Relations: []string{"backed_mitigation"},
		Finance: &schema.GraphReasoningFinance{
			ExposureEntity:        "Facility",
			ExposureProperty:      "exposure_fen",
			MitigantEntity:        "Industry",
			MitigantValueProperty: "output_fen",
			MitigationRelation:    "backed_mitigation",
			WarnBps:               6000,
			BreachBps:             7000,
		},
	})
	svc := seedIndustrialModel(t, model)
	store := supabase.NewRegistryStore(svc.db.Raw())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// IND-A (collateral: 6000万) -> FAC-1 (exposure: 4000万); IND-C is off-canvas (2000万).
	for id, val := range map[string]int64{"IND-A": 6000000000, "IND-C": 2000000000} {
		_, err := svc.db.ExecContext(ctx, `UPDATE entity SET props=? WHERE tenant_id=? AND id=?`,
			`{"name":"`+id+`","output_fen":`+formatInt(val)+`}`, scope.DataTenant, id)
		must(err)
	}
	must(store.Put(ctx, &registry.Entity{
		ID:             "FAC-1",
		EntityType:     "Facility",
		TenantID:       scope.DataTenant,
		SourceID:       "facilities",
		IdentityFields: map[string]any{"code": "FAC-1"},
		Props:          map[string]any{"name": "FAC-1", "exposure_fen": int64(4000000000)},
		LifecycleState: registry.LifecycleActive,
	}))
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	start := t0.Add(-24 * time.Hour)
	putContract := func(id, src, dst, rawProps, bizState string, until *time.Time) {
		t.Helper()
		must(store.Put(ctx, &registry.Entity{
			ID:             id,
			EntityType:     "PledgeContract",
			TenantID:       scope.DataTenant,
			SourceID:       "pledges",
			IdentityFields: map[string]any{"code": id},
			LifecycleState: registry.LifecycleActive,
		}))
		_, err := svc.db.ExecContext(ctx, `UPDATE entity SET props=?, business_state=? WHERE tenant_id=? AND id=?`,
			rawProps, bizState, scope.DataTenant, id)
		must(err)
		for role, target := range map[string]string{"pledgor_leg": src, "facility_leg": dst} {
			must(store.PutRelation(ctx, &registry.RelationInstance{
				ID:             id + "-" + role,
				RelationType:   role,
				TenantID:       scope.DataTenant,
				FromEntityID:   id,
				ToEntityID:     target,
				ReviewState:    registry.ReviewApproved,
				LifecycleState: registry.LifecycleActive,
				EffectiveFrom:  start,
				EffectiveTo:    until,
			}))
		}
	}

	putContract("P-IN", "IND-A", "FAC-1", `{"pledge_amount_fen":6000000000}`, "active", nil)
	canvas := []string{"IND-A", "FAC-1"}
	saved, err := svc.SaveGraph(ctx, scope, GraphInstance{Name: "承载画布", NodeIDs: canvas}, false)
	must(err)
	ref := CanvasRef{GraphID: saved.ID, Revision: saved.Revision}

	simReq := QueryRequest{
		Mode:    "simulate",
		Preset:  "backed_ltv_shock",
		SeedIDs: []string{"IND-A"},
		AsOf:    t0.Format(time.RFC3339Nano),
		Shock:   &ShockSpec{EntityID: "IND-A", Property: "output_fen", DeltaPctBps: -2500},
	}

	// 1. Complete canvas: no off-canvas backing contracts -> evaluated on both live ScopeNodeIDs and frozen branch.
	liveReq := simReq
	liveReq.ScopeNodeIDs = canvas
	liveRes, err := svc.Query(ctx, scope, liveReq)
	must(err)
	if liveRes.DependencyIncomplete || liveRes.Simulation.State != "evaluated" || len(liveRes.Simulation.FacilityImpacts) != 1 || liveRes.Simulation.FacilityImpacts[0].ShockedLtvBps != 8888 {
		t.Fatalf("complete backed canvas should evaluate cleanly: %+v", liveRes.Simulation)
	}
	branchComplete, err := svc.FreezeGraphAt(ctx, scope, ref, t0)
	must(err)
	branchReq := simReq
	branchReq.AsOf = ""
	frozenRes, err := svc.QueryBranch(ctx, scope, branchComplete, branchReq)
	must(err)
	if frozenRes.DependencyIncomplete || frozenRes.Simulation.State != "evaluated" || frozenRes.Simulation.FacilityImpacts[0].ShockedLtvBps != 8888 {
		t.Fatalf("complete frozen backed canvas should evaluate cleanly: %+v", frozenRes.Simulation)
	}

	// 2. Active off-canvas backing contract P-OUT (IND-C -> FAC-1) -> must mark boundary incomplete and withhold verdict.
	putContract("P-OUT", "IND-C", "FAC-1", `{"pledge_amount_fen":2000000000}`, "active", nil)
	liveIncomplete, err := svc.Query(ctx, scope, liveReq)
	must(err)
	if !liveIncomplete.DependencyIncomplete || liveIncomplete.Simulation.State != unevaluated {
		t.Fatalf("off-canvas active backing contract must withhold scoped simulation: %+v", liveIncomplete.Simulation)
	}
	branchPartial, err := svc.FreezeGraphAt(ctx, scope, ref, t0)
	must(err)
	frozenIncomplete, err := svc.QueryBranch(ctx, scope, branchPartial, branchReq)
	must(err)
	if !frozenIncomplete.DependencyIncomplete || frozenIncomplete.Simulation.State != unevaluated {
		t.Fatalf("off-canvas active backing contract must withhold frozen simulation: %+v", frozenIncomplete.Simulation)
	}

	// 3. Once P-OUT is terminated/expired prior to t0, canvas completeness is restored.
	expiredAt := t0.Add(-time.Minute)
	putContract("P-OUT", "IND-C", "FAC-1", `{"pledge_amount_fen":2000000000,"effective_from":"2026-05-01T00:00:00Z","effective_to":"`+expiredAt.Format(time.RFC3339Nano)+`"}`, "terminated", &expiredAt)
	liveRestored, err := svc.Query(ctx, scope, liveReq)
	must(err)
	if liveRestored.DependencyIncomplete || liveRestored.Simulation.State != "evaluated" {
		t.Fatalf("expired off-canvas backing contract should not block canvas simulation: %+v", liveRestored.Simulation)
	}
	branchRestored, err := svc.FreezeGraphAt(ctx, scope, ref, t0)
	must(err)
	frozenRestored, err := svc.QueryBranch(ctx, scope, branchRestored, branchReq)
	must(err)
	if frozenRestored.DependencyIncomplete || frozenRestored.Simulation.State != "evaluated" {
		t.Fatalf("expired off-canvas backing contract should not block frozen simulation: %+v", frozenRestored.Simulation)
	}
}

func formatInt(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
