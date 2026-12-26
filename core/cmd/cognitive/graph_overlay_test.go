package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"

	"dintal.io/harvest/aip/function"
	graph "dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/changeset"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
)

// Use the migrated credit database, stored canvas, actual Function registrations
// and two distinct cases. The Go-only branch cannot be supplied by an HTTP client.
func checkCreditBranches(t *testing.T, db *sql.DB, svc *graph.Service, snap *snapshot.Live, scope graph.Scope) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), nil)
	ref := graph.CanvasRef{GraphID: "GRAPH_QINGCHUAN_RING_DD", Revision: 1, CaseID: "dd-A"}
	other := ref
	other.CaseID = "dd-B"
	for _, r := range []graph.CanvasRef{ref, other} {
		_, err := ops.CreateCase(ctx, &operational.DDCase{ID: r.CaseID, SubjectEntityID: "ASSET-A", OwnerActorID: scope.User, TenantID: scope.Tenant, BranchOrgID: scope.Org})
		must(err)
	}
	changes := func() string {
		var state string
		must(db.QueryRowContext(ctx, `SELECT jsonb_build_array(
        (SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM entity e),
        (SELECT jsonb_agg(to_jsonb(r) ORDER BY relation_id) FROM entity_relation r),
        (SELECT count(*) FROM action_log),
        (SELECT count(*) FROM action_receipt),
        (SELECT count(*) FROM action_outbox),
        (SELECT count(*) FROM op_change_proposal),
        (SELECT count(*) FROM entity_provenance))::text`).Scan(&state))
		return state
	}
	before := changes()
	base, err := svc.FreezeGraph(ctx, scope, ref)
	must(err)
	second, err := svc.FreezeGraph(ctx, scope, other)
	must(err)
	id, raw, err := svc.ExportGraphBase(ctx, scope, base)
	must(err)
	if _, err := svc.RestoreGraph(ctx, scope, other, id, raw); !errors.Is(err, overlay.ErrScope) {
		t.Fatalf("reused cross-case snapshot: %v", err)
	}
	viewer := scope
	viewer.User = "bob"
	if _, _, err := svc.ExportGraphBase(ctx, viewer, base); err == nil {
		t.Fatal("shared graph exposed private case")
	}
	canvas := []string{"ASSET-A", "FIN-A", "ORG-A", "ORG-B", "ORG-C", "PER-A"}
	invoke := func(branch *graph.GraphBranch, req graph.QueryRequest) *graph.QueryResponse {
		t.Helper()
		b, ok := function.RegisteredGraph(req.Mode)
		if !ok {
			t.Fatal(req.Mode)
		}
		result, err := function.InvokeGraphBranch(ctx, svc, scope, req, b.SkillID, b.Spec.ID, b.Spec.Version, branch)
		if err != nil {
			t.Fatalf("%s branch: %v", req.Mode, err)
		}
		if result.Truncated || result.Baseline == nil || result.FunctionRun == nil || result.FunctionRun.ID != b.Spec.ID {
			t.Fatalf("missing complete %s result", req.Mode)
		}
		return result
	}
	paths := graph.QueryRequest{Mode: "paths", SourceID: "PER-A", TargetID: "ASSET-A", MaxHops: 3}
	expand := graph.QueryRequest{Mode: "expand", SeedIDs: []string{"PER-A"}, MaxHops: 1}
	hold := graph.QueryRequest{Mode: "penetrate", TargetID: "ORG-A", SourceID: "PER-A", Preset: "equity_penetration"}
	cycles := graph.QueryRequest{Mode: "cycles", AnchorID: "ORG-B", Preset: "guarantee_cycles"}
	for _, req := range []graph.QueryRequest{paths, expand, hold, cycles} {
		frozen := invoke(base, req)
		req.ScopeNodeIDs = canvas
		live, err := svc.Query(ctx, scope, req)
		must(err)
		// A frozen ordinary edge has provenance IDs, not live document access.
		for idx, edge := range frozen.Graph.Edges {
			if len(edge.BackingSources) != 0 {
				continue
			}
			if !edge.EvidenceMissing || len(edge.Evidence) != 0 {
				t.Fatalf("frozen branch disclosed live evidence: %s", edge.ID)
			}
			if idx >= len(live.Graph.Edges) {
				t.Fatal("missing live edge")
			}
			current := &live.Graph.Edges[idx]
			if current.EvidenceMissing != (len(current.Evidence) == 0) {
				t.Fatalf("inconsistent live evidence for %s", current.ID)
			}
			if current.ID == "relations.csv:10" && (len(current.Evidence) != 1 || current.Evidence[0].DocumentID != "M51-DEED-ASSET-A") {
				t.Fatal("missing live deed evidence")
			}
			current.Evidence, current.EvidenceMissing = nil, true
		}
		// Compare every public field, not the private evidence indexes in metric.basis.
		frozenGraph, err := json.Marshal(frozen.Graph)
		must(err)
		liveGraph, err := json.Marshal(live.Graph)
		must(err)
		if frozen.Baseline.SnapshotID != id || live.Baseline != nil || live.Truncated || !bytes.Equal(frozenGraph, liveGraph) || !reflect.DeepEqual(frozen.Paths, live.Paths) || !reflect.DeepEqual(frozen.Cycles, live.Cycles) || !reflect.DeepEqual(frozen.Penetration, live.Penetration) {
			t.Fatalf("live/frozen mismatch for %s", req.Mode)
		}
		t.Logf("%s: %d nodes, %d edges, %d paths, %d cycles", req.Mode, len(frozen.Graph.Nodes), len(frozen.Graph.Edges), len(frozen.Paths), len(frozen.Cycles))
	}
	if r := invoke(base, paths); len(r.Paths) != 17 || r.Paths[0].Hops != 2 {
		t.Fatal("K01 missing shortest path")
	}
	limited := []string{"ORG-A", "PER-A"}
	expand.ScopeNodeIDs = limited
	if r := invoke(base, expand); len(r.Graph.Nodes) != 2 || len(r.Graph.Edges) == 0 || slices.ContainsFunc(r.Graph.Edges, func(e graph.Edge) bool { return !slices.Contains(limited, e.From) || !slices.Contains(limited, e.To) }) {
		t.Fatal("K02 escaped scope")
	}
	for _, q := range []graph.QueryRequest{
		{Mode: "expand", SeedIDs: []string{"PER-B"}},
		{Mode: "expand", SeedIDs: []string{"PER-A"}, ScopeNodeIDs: []string{"PER-A", "PER-B"}},
		{Mode: "expand", ObjectSet: &graph.ObjectSetRef{ID: "live", Revision: 1}},
		{Mode: "paths", SourceID: "PER-A", TargetID: "ASSET-A", ScopeNodeIDs: limited},
	} {
		if _, err := svc.QueryBranch(ctx, scope, base, q); !errors.Is(err, query.ErrInvalid) && !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("invalid scope %v: %v", q, err)
		}
	}
	ratio := func(r *graph.QueryResponse) int64 {
		if r.Penetration == nil || len(r.Penetration.Holders) != 1 {
			t.Fatal("missing holder")
		}
		return r.Penetration.Holders[0].TotalBps
	}
	if ratio(invoke(base, hold)) != 7300 {
		t.Fatal("K03 needs indirect shares")
	}
	hold.ScopeNodeIDs = limited
	if ratio(invoke(base, hold)) != 2500 {
		t.Fatal("K03 leaked indirect shares")
	}
	ring := invoke(base, cycles)
	if len(ring.Cycles) != 1 || !slices.Equal(ring.Cycles[0].NodeIDs, []string{"ORG-A", "ORG-C", "ORG-B", "ORG-A"}) {
		t.Fatal("K04 missing directed ring")
	}
	edgeID := ring.Cycles[0].EdgeIDs[1]
	removed, err := svc.ForkGraph(ctx, scope, base, changeset.Edit{Target: changeset.Target{Kind: changeset.Relation, ID: edgeID}})
	must(err)
	if r := invoke(removed, cycles); len(r.Cycles) != 0 || r.FunctionRun.RequestHash == ring.FunctionRun.RequestHash {
		t.Fatal("K04 removal did not change the result and run identity")
	}
	edit := changeset.Edit{Target: changeset.Target{Kind: changeset.Entity, ID: "FIN-A", Property: "exposure_amount_fen"}, Value: int64(3150000000)}
	child, err := svc.ForkGraph(ctx, scope, removed, edit)
	must(err)
	sibling, err := svc.ForkGraph(ctx, scope, base, edit)
	must(err)
	for _, test := range []struct {
		b                   *graph.GraphBranch
		wantDiff, wantRings int
		wantLoan            int64
	}{
		{base, 0, 1, 4500000000}, {removed, 1, 0, 4500000000}, {child, 2, 0, 3150000000}, {sibling, 1, 1, 3150000000}, {second, 0, 1, 4500000000},
	} {
		diff, err := svc.GraphDiff(ctx, scope, test.b)
		must(err)
		if len(diff) != test.wantDiff || len(invoke(test.b, cycles).Cycles) != test.wantRings {
			t.Fatalf("branch isolation: %+v", diff)
		}
		if test.wantLoan == 3150000000 && (diff[0].Target != edit.Target || diff[0].Before != int64(4500000000) || diff[0].After != edit.Value) {
			t.Fatal(diff)
		}
		r := invoke(test.b, graph.QueryRequest{Mode: "expand", SeedIDs: []string{"FIN-A"}, MaxHops: 1})
		if !slices.ContainsFunc(r.Graph.Nodes, func(n graph.Node) bool {
			return n.ID == "FIN-A" && n.Properties["exposure_amount_fen"] == test.wantLoan
		}) {
			t.Fatal("wrong exposure")
		}
	}
	preview, err := svc.QueryBranch(ctx, scope, base, graph.QueryRequest{Mode: "simulate", Shock: &graph.ShockSpec{EntityID: "ASSET-A", Property: "appraised_value_fen", DeltaPctBps: -2500}, ActionSimulation: &graph.ActionSimulationSpec{ActionID: "confirm_collateral_ltv_margin", TargetID: "FIN-A", Parameters: map[string]any{"adjusted_exposure_fen": int64(3150000000), "supplement_margin_bps": int64(3700)}}})
	must(err)
	if preview.Truncated || preview.Simulation == nil || !preview.Simulation.ReadOnly || len(preview.Simulation.FacilityImpacts) != 1 {
		t.Fatal("missing frozen preview")
	}
	f := preview.Simulation.FacilityImpacts[0]
	if f.BeforeLtvBps != 7500 || f.ShockedLtvBps != 10000 || f.AfterLtvBps != 7000 ||
		f.AfterState != "pass" || !slices.ContainsFunc(preview.Simulation.RuleTransitions, func(rule graph.RuleTransition) bool {
		return rule.NodeID == "FIN-A" && rule.RuleID == "RULE_FACILITY_COLLATERAL_LTV" && rule.BeforeState == "violation" && rule.ShockedState == "violation" && rule.AfterState == "pass" && rule.ResolvedByAction
	}) {
		t.Fatalf("frozen preview: %+v", f)
	}
	fine, err := svc.QueryBranch(ctx, scope, base, graph.QueryRequest{Mode: "simulate", Shock: &graph.ShockSpec{EntityID: "ASSET-A", Property: "appraised_value_fen", DeltaPctBps: -2549}, ActionSimulation: &graph.ActionSimulationSpec{ActionID: "confirm_collateral_ltv_margin", TargetID: "FIN-A", Parameters: map[string]any{"adjusted_exposure_fen": int64(3150000000), "supplement_margin_bps": int64(3700)}}})
	must(err)
	if f := fine.Simulation.FacilityImpacts[0]; f.AfterState != "breach" || f.AfterLtvBps != 7046 || fine.Simulation.Stages[1].AggregateLtvBps != 10066 || fine.Baseline.SnapshotID != preview.Baseline.SnapshotID || !fine.Simulation.Stages[2].Derivation.SameScope(*preview.Simulation.Stages[2].Derivation) {
		t.Fatal("frozen basis-point precision lost", f)
	}
	if before != changes() {
		t.Fatal("graph freeze, fork or preview wrote to Supabase")
	}
	// Narrowing a frozen view must not lose required inputs silently.
	single := graph.QueryRequest{Mode: "simulate", SeedIDs: []string{"ASSET-A"}, ScopeNodeIDs: []string{"ASSET-A"}}
	r, err := svc.QueryBranch(ctx, scope, base, single)
	must(err)
	if !r.DependencyIncomplete || r.Simulation.State != "unevaluated" {
		t.Error("frozen canvas narrowed past a required financing dependency")
	}
	_, err = sqlutil.Wrap(db).ExecContext(ctx, `INSERT INTO entity_relation (relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,review_state,lifecycle_state,effective_from,properties) VALUES ('outside-shop',?,'ASSET-B','facility_mitigation','FIN-A','approved','active','2010-01-01','{}')`, scope.DataTenant)
	must(err)
	partial, err := svc.FreezeGraph(ctx, scope, ref)
	must(err)
	_, err = db.ExecContext(ctx, "DELETE FROM entity_relation WHERE relation_id='outside-shop'")
	must(err)
	full := graph.QueryRequest{Mode: "simulate", SeedIDs: []string{"ASSET-A"}}
	r, err = svc.QueryBranch(ctx, scope, partial, full)
	must(err)
	if !r.DependencyIncomplete || r.Simulation.State != "unevaluated" {
		t.Error("frozen view silently used a partial denominator")
	}
	r, err = svc.QueryBranch(ctx, scope, base, full)
	must(err)
	if r.DependencyIncomplete || r.Simulation.State != "evaluated" {
		t.Error("later changes affected an earlier frozen view")
	}
	// Change the actual edge after freezing. The parent and restored reads
	// still contain the original evidence and never use a live fallback.
	_, err = sqlutil.Wrap(db).ExecContext(ctx, "UPDATE entity_relation SET review_state='pending' WHERE relation_id=?", edgeID)
	must(err)
	defer func() {
		_, err := sqlutil.Wrap(db).ExecContext(ctx, "UPDATE entity_relation SET review_state='approved' WHERE relation_id=?", edgeID)
		must(err)
	}()
	refreshed, err := svc.FreezeGraph(ctx, scope, ref)
	must(err)
	restored, err := svc.RestoreGraph(ctx, scope, ref, id, raw)
	must(err)
	if fresh := invoke(refreshed, cycles); len(fresh.Cycles) != 0 || fresh.Baseline.SnapshotID == id {
		t.Fatal("explicit refresh did not advance")
	}
	for _, b := range []*graph.GraphBranch{base, restored} {
		replay := invoke(b, cycles)
		if !reflect.DeepEqual(replay.Cycles, ring.Cycles) || replay.FunctionRun.RequestHash != ring.FunctionRun.RequestHash {
			t.Fatal("replay drift")
		}
	}
	// Historical inputs stay fixed, but the authority to open a case does not.
	_, err = sqlutil.Wrap(db).ExecContext(ctx, "UPDATE op_dd_case SET subject_entity_id='ORG-A' WHERE tenant_id=? AND id=?", scope.Tenant, ref.CaseID)
	must(err)
	if _, err := svc.RestoreGraph(ctx, scope, ref, id, raw); !errors.Is(err, overlay.ErrScope) {
		t.Fatalf("changed case subject accepted: %v", err)
	}
	_, err = sqlutil.Wrap(db).ExecContext(ctx, "UPDATE op_dd_case SET subject_entity_id='ASSET-A', owner_actor_id='bob' WHERE tenant_id=? AND id=?", scope.Tenant, ref.CaseID)
	must(err)
	if _, err := svc.QueryBranch(ctx, scope, base, cycles); !errors.Is(err, overlay.ErrScope) {
		t.Fatalf("previous case owner retained access: %v", err)
	}
	if _, err := svc.QueryBranch(operational.WithCallerBranch(ctx, "elsewhere"), scope, second, cycles); err == nil {
		t.Fatal("wrong branch retained access")
	}
	if len(invoke(second, cycles).Cycles) != 1 {
		t.Fatal("case reassignment changed sibling")
	}
}
