package gateway_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestMain(m *testing.M) { os.Exit(testsupabase.Run(m)) }

func TestFacilityFormalHistory(t *testing.T) {
	ctx := operational.WithCallerBranch(t.Context(), "branch")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := testsupabase.Open(t, "")
	must(err)
	must(supabase.Migrate(ctx, db))
	m := &schema.OntologyModel{
		Version: "1", Domain: "credit",
		MaterialCatalog: []schema.MaterialSpecDef{{Code: "M", Name: "decision"}},
		Operational:     &schema.OperationalSpecDef{CasePolicy: schema.CasePolicyDef{IsolationScope: schema.CaseIsolationBranchOrg, RequireSoDReviewer: true, RequiredMaterials: []string{"M"}}},
		EntityTypes: map[string]schema.EntityTypeDef{"CreditFacility": {Properties: map[string]schema.PropertyDef{
			"approval_status":     {Type: "string", Validation: &schema.ValidationDef{Enum: []string{"Reviewing", "Approved"}}},
			"disbursement_status": {Type: "string", Validation: &schema.ValidationDef{Enum: []string{"Blocked", "Eligible"}}},
		}}},
		Actions: []schema.ActionDef{{ID: "release", Version: "1", Name: "Release", TargetEntity: "CreditFacility",
			StateTransitions: []schema.ActionStateTransitionDef{
				{ObjectType: "CreditFacility", Property: "approval_status", From: "Reviewing", To: "Approved"},
				{ObjectType: "CreditFacility", Property: "disbursement_status", From: "Blocked", To: "Eligible"},
			}}},
	}
	def := func(name string) schema.LogObjectTypeDef {
		return schema.LogObjectTypeDef{
			ID: name, Version: "1", Kind: "state_transition", Source: schema.LogSource{Namespace: "domain", ObjectType: "CreditFacility", Property: name + "_status"},
			Capture: schema.LogCapture{OnChange: true}, ReadPolicy: "facility_history_read",
		}
	}
	m.LogObjectTypes = []schema.LogObjectTypeDef{def("approval")}
	snap, err := snapshot.NewProtected(ctx, db, m)
	must(err)
	store := supabase.NewRegistryStore(db)
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), gateway.NewGatewayProposalApplier(gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(store))))
	prepare := func(id, cmd string) operational.ActionCommand {
		t.Helper()
		must(store.Put(ctx, &registry.Entity{ID: id, TenantID: "tenant", EntityType: "CreditFacility", LifecycleState: "active", Props: map[string]any{"approval_status": "Reviewing", "disbursement_status": "Blocked"}}))
		dd, err := ops.CreateCase(ctx, &operational.DDCase{ID: "dd-" + id, TenantID: "tenant", BranchOrgID: "branch", SubjectEntityID: id, Title: id, OwnerActorID: "owner"})
		must(err)
		_, err = ops.AssignReviewer(ctx, "tenant", dd.ID, "manager", "reviewer")
		must(err)
		dd, err = ops.AdvanceCaseStatus(operational.WithCaseRequest(ctx, operational.CaseRequest{ActorID: "owner", Branch: "branch"}), "tenant", dd.ID, schema.CaseStatusInReview)
		must(err)
		art, err := ops.RegisterArtifact(ctx, &operational.DocumentArtifact{ID: "doc-" + id, TenantID: "tenant", CaseID: dd.ID, MaterialCode: "M", StorageURI: "fixture:" + id, ContentHash: "hash-" + id, Status: schema.ArtifactStatusUploaded})
		must(err)
		must(ops.VerifyArtifact(ctx, "tenant", dd.ID, art.ID, art.ContentHash, "reviewer"))
		a := snap.CurrentModel().Actions[0]
		p := &operational.ChangeProposal{ID: "p-" + id, TenantID: "tenant", CaseID: dd.ID, TargetKind: operational.ProposalTargetEntity, TargetType: a.TargetEntity, TargetEntityID: id, ProposedByKind: schema.ActorKindHuman, ProposedByID: "owner", PatchProps: map[string]any{}}
		for _, s := range a.StateTransitions {
			p.PatchProps[s.Property] = s.To
		}
		must(ops.SubmitCaseProposal(ctx, p, dd, func(tx *sqlutil.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO action_proposal(tenant_id,proposal_id,action_id,binding) VALUES(?,?,?,?)`, "tenant", p.ID, a.ID, snap.CurrentModel().Version)
			return err
		}))
		return operational.ActionCommand{Tenant: "tenant", Org: "branch", Actor: "reviewer", ProposalID: p.ID, CommandID: cmd, Authorize: func(action, kind, object string) bool {
			return action == a.ID && kind == a.TargetEntity && object == id
		}}
	}
	// Synthetic action-specific recheck. Case lock, grants, evidence, write,
	// receipts, idempotency and rollback all use production code.
	recheck := func(ctx context.Context, tx *sqlutil.Tx, dd *operational.DDCase, p *operational.ChangeProposal, arts []*operational.DocumentArtifact, binding string) (operational.ActionDecision, error) {
		d := operational.ActionDecision{}
		a := snap.CurrentModel().Actions[0]
		if binding != snap.CurrentModel().Version || len(arts) != 1 || p.TargetType != a.TargetEntity {
			return d, operational.ErrCaseChanged
		}
		var raw []byte
		if err := tx.QueryRowContext(ctx, `SELECT props,instance_rev FROM entity WHERE tenant_id=? AND id=? FOR UPDATE`, p.TenantID, p.TargetEntityID).Scan(&raw, &d.Revision); err != nil {
			return d, err
		}
		var props map[string]any
		if err := json.Unmarshal(raw, &props); err != nil {
			return d, err
		}
		for _, s := range a.StateTransitions {
			if props[s.Property] != s.From || p.PatchProps[s.Property] != s.To {
				return d, operational.ErrCaseChanged
			}
		}
		d.ActionID, d.Name, d.Version, d.RuleID, d.Preflight = a.ID, a.Name, a.Version, "check", "verified"
		d.Anchor = operational.SourceAnchorRef{ArtifactID: arts[0].ID, ContentHash: arts[0].ContentHash, PageOrSheet: "1", RegionOrCell: "1", RawQuote: "release", ReadbackMatched: true}
		d.Basis, d.Parameters = []byte("{}"), []byte("{}")
		d.Changes, _ = json.Marshal(p.PatchProps)
		return d, nil
	}
	check := func(want int, q string, args ...any) {
		t.Helper()
		var n int
		must(db.QueryRow(q, args...).Scan(&n))
		if n != want {
			t.Fatalf("%s got %d want %d", q, n, want)
		}
	}
	first, err := ops.AcceptAction(ctx, prepare("FIN-1", "C16"), recheck)
	must(err)
	check(1, "SELECT count(*) FROM ot_log_entry WHERE commit_ref=$1", first.LogID)
	next := schema.CloneOntologyModel(m)
	next.Version = "2"
	next.LogObjectTypes = append(next.LogObjectTypes, def("disbursement"))
	must(snap.Activate(ctx, next))
	if err = snap.Activate(ctx, m); err == nil || snap.CurrentModel() != next {
		t.Fatal("unsafe downgrade")
	}
	cmd := prepare("FIN-A", "C17")
	r, err := ops.AcceptAction(ctx, cmd, recheck)
	must(err)
	replay, err := ops.AcceptAction(ctx, cmd, recheck)
	must(err)
	if replay.LogID != r.LogID {
		t.Fatal("replay changed")
	}
	check(2, "SELECT count(DISTINCT log_type_id) FROM ot_log_entry WHERE commit_ref=$1 AND release_ref='2' AND source_revision=$2", r.LogID, r.AppliedVersion)
	e, err := store.Get(ctx, "FIN-A")
	must(err)
	e.Props["other"] = "unrelated"
	must(store.Put(ctx, e))
	e.InlineValues["approval_status"] = registry.FeatureValue{Value: "Reviewing"}
	if store.Put(ctx, e) == nil || store.Delete(ctx, e.ID) == nil {
		t.Fatal("unguarded registry")
	}
	check(1, `SELECT count(*) FROM entity WHERE id='FIN-A' AND props->>'approval_status'='Approved'`)
	bad := prepare("FIN-B", "C18")
	_, err = db.Exec(`ALTER TABLE ot_log_entry ADD CONSTRAINT fail_second CHECK(object_id<>'FIN-B' OR log_type_id<>'disbursement')`)
	must(err)
	if _, err = ops.AcceptAction(ctx, bad, recheck); err == nil || !strings.Contains(err.Error(), "fail_second") {
		t.Fatalf("expected injected failure: %v", err)
	}
	check(3, "SELECT count(*) FROM ot_log_entry")
	check(1, `SELECT count(*) FROM entity WHERE id='FIN-B' AND props->>'approval_status'='Reviewing' AND instance_rev=1`)
	check(1, `SELECT count(*) FROM op_change_proposal WHERE id='p-FIN-B' AND status='Pending'`)
	for _, table := range []string{"action_receipt", "action_outbox", "action_log"} {
		check(2, "SELECT count(*) FROM "+table)
	}
	check(6, "SELECT count(*) FROM op_state_event")
}
