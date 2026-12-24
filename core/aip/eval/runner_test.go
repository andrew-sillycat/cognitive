package eval

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dintal.io/harvest/foundry/gateway"
	graph "dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/changeset"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const suites = "../../testing/evals"

func TestPinnedCasesSupabase(t *testing.T) {
	report := Run(t.Context(), suites, "preview,commit")
	if !report.OK() || report.Total != 5 {
		for _, x := range report.Results {
			if !x.Passed {
				t.Errorf("%s: %s", x.ID, x.Difference)
			}
		}
		t.Fatalf("expected all five cases, got %d/%d", report.Passed, report.Total)
	}
}

func TestLostSuiteCannotShrinkTheGate(t *testing.T) {
	// Dropping a whole suite must not turn the remaining valid cases green.
	report := Run(t.Context(), filepath.Join(suites, "binary.yaml"), "commit",
		"commit:EV-REL-01", "commit:EV-OBJLINK-01", "preview:EV-EVAL-01")
	if report.OK() || report.Total != 4 || report.Passed != 3 || report.Skipped != 1 {
		t.Fatal(report)
	}
	missing := report.Results[len(report.Results)-1]
	if missing.ID != "EV-OBJLINK-01" || missing.Database != "supabase" || missing.Code != ErrMissing.Error() {
		t.Fatal(missing)
	}
}

func TestInvalidInputsCannotPass(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.yaml")
	for _, body := range []string{"", "eval_cases: []", "eval_cases: [{id: bad, group: commit}]", "not_a_field: 1"} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if report := Run(t.Context(), dir, "preview,commit"); report.OK() || report.Passed != 0 || report.Skipped != 1 {
			t.Fatal(report)
		}
	}
	if Run(t.Context(), filepath.Join(suites, "backed.yaml"), "model").OK() {
		t.Fatal("zero model runs counted")
	}
	if MustChange(Target{"entity", "G1", "amount_fen"}, int64(9007199254740993), int64(1), int64(9007199254740992), int64(1)) == nil {
		t.Fatal("lost precision")
	}
}

func fixtureRun(t *testing.T, name string) *run {
	t.Helper()
	s, err := Load(filepath.Join(suites, name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	r := newRun(t.Context(), s, &Result{Database: "supabase"})
	dir := t.TempDir()
	if err = r.open(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.close(); err != nil {
			t.Error(err)
		}
	})
	if err = r.seed(dir); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestFrozenFileMustMatchIndependentDigest(t *testing.T) {
	r := fixtureRun(t, "backed")
	st := Step{AsOf: r.Suite.AsOf}
	if _, err := r.freeze(st); err != nil {
		t.Fatal(err)
	}
	path := r.baselines[st.AsOf].path
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file baselineFile
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	// Keep a self-consistent file but replace both the payload and its ID.
	file.Content = json.RawMessage(`{}`)
	file.SnapshotID = digest(file.Content)
	bad, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bad, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.freeze(st); !errors.Is(err, ErrSnapshot) {
		t.Fatalf("substituted baseline: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := r.freeze(st); !errors.Is(err, ErrSnapshot) {
		t.Fatalf("missing baseline silently refrozen: %v", err)
	}
}

func TestContractScenarioSupabase(t *testing.T) {
	r := fixtureRun(t, "backed")
	m := *r.model
	m.GraphReasoning = &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{{ID: "release", Label: "解除担保", Algorithm: "simulate", Direction: "outbound", MaxHops: 1, Relations: []string{"external_guarantee"}}}}
	svc := graph.New(r.db, snapshot.NewLive(&m), nil)
	b, err := svc.FreezeGraphAt(r.ctx, r.scope, r.canvas, r.at)
	if err != nil {
		t.Fatal(err)
	}
	inactive, err := svc.ForkGraph(r.ctx, r.scope, b, changeset.Edit{Target: changeset.Target{Kind: changeset.Entity, ID: "G1", Property: "business_state"}, Value: "terminated"})
	if err != nil {
		t.Fatal(err)
	}
	changed, err := svc.QueryBranch(r.ctx, r.scope, inactive, graph.QueryRequest{Mode: "simulate", Preset: "release", SeedIDs: []string{"PERSON"}, MaxHops: 1, AsOf: r.Suite.AsOf})
	if err != nil {
		t.Fatal(err)
	}
	onlyG2 := int64(5000000000)
	if err := checkFold(Step{From: "PERSON", To: "ORG", Amount: &onlyG2, Contributors: []string{"G2"}}, changed.Graph); err != nil {
		t.Fatal(err)
	}
	for _, base := range []*graph.GraphBranch{nil, b} {
		run := func(ids []string, edges ...string) (*graph.QueryResponse, error) {
			q := graph.QueryRequest{Mode: "simulate", Preset: "release", SeedIDs: []string{"PERSON"}, MaxHops: 1, AsOf: r.Suite.AsOf, DisabledEdgeIDs: edges}
			q.ExcludedBackingIDs = ids
			if base != nil {
				return svc.QueryBranch(r.ctx, r.scope, base, q)
			}
			return svc.Query(r.ctx, r.scope, q)
		}
		check := func(ids []string, amount int64, contributors ...string) {
			t.Helper()
			out, err := run(ids)
			if err != nil {
				t.Fatal(err)
			}
			if len(contributors) == 1 {
				if len(out.Graph.Edges) != 1 || len(out.Graph.Edges[0].BackingSources) != 1 || out.Graph.Edges[0].BackingSources[0] != (graph.BackingSource{ContractID: "G2", SourceRelationID: "G2-guarantor", TargetRelationID: "G2-borrower"}) {
					t.Fatalf("wrong provenance: %+v", out.Graph.Edges)
				}
				edge := out.Graph.Edges[0]
				if edge.EvidenceMissing || len(edge.Evidence) != 2 {
					t.Fatalf("expected both original references, got %+v", edge.Evidence)
				}
				for _, ev := range edge.Evidence {
					var id string
					if len(ev.ProvenanceRefs) != 1 {
						t.Fatal(ev)
					}
					if err := r.sql.QueryRowContext(r.ctx, "SELECT entity_id FROM entity_provenance WHERE id=?", ev.ProvenanceRefs[0]).Scan(&id); err != nil || id != ev.RelationID || id != "G2-guarantor" && id != "G2-borrower" {
						t.Fatalf("unrelated document %s %+v %v", id, ev, err)
					}
				}
			}
			if err := checkFold(Step{From: "PERSON", To: "ORG", Amount: &amount, Contributors: contributors}, out.Graph); err != nil {
				t.Fatal(err)
			}
		}
		check([]string{"G1"}, 5000000000, "G2")
		check([]string{"G2", "G1"}, 0)
		if _, err := run(nil, "rel_backed:external_guarantee:PERSON:ORG"); err == nil {
			t.Fatal("accepted disabling the folded link")
		}
		if _, err := run([]string{"unavailable"}); err == nil {
			t.Fatal("accepted unknown contract")
		}
		check(nil, 8000000000, "G1", "G2")
	}
}

func TestBackingReplaySupabase(t *testing.T) {
	r := fixtureRun(t, "backed")
	st := Step{From: "PERSON", To: "ORG", AsOf: r.Suite.AsOf}
	base, err := r.freeze(st)
	if err != nil {
		t.Fatal(err)
	}
	id, raw, err := r.service.ExportGraphBase(r.ctx, r.scope, base)
	if err != nil {
		t.Fatal(err)
	}
	edit := func(id string) changeset.Edit {
		return changeset.Edit{Target: changeset.Target{Kind: changeset.Entity, ID: id}}
	}
	child, err := r.service.ForkGraph(r.ctx, r.scope, base, edit("G2"), edit("G1"))
	if err != nil {
		t.Fatal(err)
	}
	zero := int64(0)
	st.Amount = &zero
	if err = r.fold(st, child); err != nil {
		t.Fatal(err)
	}
	if _, err = r.sql.ExecContext(r.ctx, "UPDATE entity_relation SET effective_to=? WHERE relation_id='G1-borrower'", st.AsOf); err != nil {
		t.Fatal(err)
	}
	one := int64(5000000000)
	st.Amount, st.Contributors = &one, []string{"G2"}
	if err = r.fold(st, nil); err != nil {
		t.Fatal(err)
	}
	both := int64(8000000000)
	st.Amount, st.Contributors = &both, []string{"G1", "G2"}
	if err = r.fold(st, base); err != nil {
		t.Fatalf("frozen facts changed: %v", err)
	}
	justBefore := st
	justBefore.AsOf = r.at.Add(-time.Microsecond).Format(time.RFC3339Nano)
	if err = r.fold(justBefore, nil); err != nil {
		t.Fatalf("lost the last valid microsecond: %v", err)
	}
	if _, err = r.db.ExecContext(r.ctx, "UPDATE entity SET tenant_id='other' WHERE id='G1'"); err != nil {
		t.Fatal(err)
	}
	if _, err = r.service.RestoreGraph(r.ctx, r.scope, r.canvas, id, raw); !errors.Is(err, overlay.ErrScope) {
		t.Errorf("restore revoked: %v", err)
	}
	if _, err = r.service.GraphDiff(r.ctx, r.scope, child); !errors.Is(err, overlay.ErrScope) {
		t.Errorf("diff revoked: %v", err)
	}
	if _, _, err = r.service.ExportGraphBase(r.ctx, r.scope, base); !errors.Is(err, overlay.ErrScope) {
		t.Errorf("export revoked: %v", err)
	}
	if _, err = r.expand(st, base); !errors.Is(err, overlay.ErrScope) {
		t.Errorf("query revoked: %v", err)
	}
}

func TestReleaseRollbackSupabase(t *testing.T) {
	r := fixtureRun(t, "binary")
	st := r.Cases[0].Steps[1]
	in, err := r.prepare(st)
	if err != nil {
		t.Fatal(err)
	}
	a := r.Actor
	id, err := r.views.SubmitTermination(r.ctx, r.ops, sceneview.Scope{Tenant: a.Tenant, Org: a.Org, User: a.User}, in)
	if err != nil {
		t.Fatal(err)
	}
	reviewer := authn.Principal{Subject: a.Reviewer, ActionScopes: []string{in.Action}, ObjectScopes: []string{in.Type + ":" + in.ID}}
	cmd := operational.ActionCommand{Tenant: a.Tenant, Org: a.Org, Actor: a.Reviewer, ProposalID: id, CommandID: "first", Authorize: reviewer.AllowsAction}
	accept := func() (*operational.ActionReceipt, error) {
		return r.views.AcceptAction(r.ctx, r.ops, cmd, r.files, nil)
	}
	before, err := r.image()
	if err != nil {
		t.Fatal(err)
	}
	// Make the last insert fail on the real database, after the fact and
	// provenance writes. Restore the table and retry the exact same command.
	if _, err = r.db.ExecContext(r.ctx, "ALTER TABLE action_outbox RENAME TO withheld_outbox"); err != nil {
		t.Fatal(err)
	}
	if _, err = accept(); err == nil {
		t.Fatal("commit without outbox")
	}
	if _, err = r.db.ExecContext(r.ctx, "ALTER TABLE withheld_outbox RENAME TO action_outbox"); err != nil {
		t.Fatal(err)
	}
	after, err := r.image()
	if err != nil {
		t.Fatal(err)
	}
	if err = identical(before, after); err != nil {
		t.Fatal(err)
	}
	receipt, err := accept()
	if err != nil || receipt.TxSeq != 1 {
		t.Fatalf("retry: %+v %v", receipt, err)
	}
	if err = r.audit(in, receipt); err != nil {
		t.Fatal(err)
	}
	reviewer.ObjectScopes = []string{"external_guarantee:BC"}
	cmd.Authorize = reviewer.AllowsAction
	if _, err = accept(); !errors.Is(err, operational.ErrProposalWriteGateRequired) {
		t.Fatal("replay permission", err)
	}
}

func TestRelationWriteSupabase(t *testing.T) {
	r := fixtureRun(t, "binary")
	model := &schema.OntologyModel{Version: "1.0.0", Relations: []schema.RelationDef{{Type: "contract", SourceEntity: "Organization", TargetEntity: "Organization"}}}
	gw := gateway.NewObjectGateway(snapshot.NewLive(model), gateway.NewRegistryGatewayAdapter(r.store))
	start := r.at.Add(-time.Hour)
	end := r.at
	req := gateway.RelationWriteRequest{TenantID: r.Actor.Tenant, RelationType: "contract", FromEntityID: "A", ToEntityID: "C", EffectiveFrom: start, EffectiveTo: &end, ReviewState: registry.ReviewApproved}
	edge, err := gw.CreateRelation(r.ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	rel, err := r.store.GetRelation(r.ctx, edge.RelationID)
	if err != nil || !rel.EligibleAt(start) || rel.EligibleAt(end) {
		t.Fatalf("invalid interval: %+v %v", rel, err)
	}
	req.EffectiveFrom = end
	if _, err = gw.CreateRelation(r.ctx, req); err == nil {
		t.Fatal("accepted empty interval")
	}

}
