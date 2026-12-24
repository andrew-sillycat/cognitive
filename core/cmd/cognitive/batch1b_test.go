package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

const actionTenant = "synthetic-credit"

func TestAtomicActionSupabase(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit", "-case-pilot", "-second-facility")
	cmd.Dir = "../.."
	dsn := testsupabase.DSN(t, "credit")
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "COGNITIVE_FIXTURE_DB_URL="+dsn)
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	must(err)
	dir := strings.TrimSpace(string(raw))
	model, err := loader.LoadYAML(filepath.Join(dir, "ontology.yaml"))
	must(err)
	snap := snapshot.NewLive(model)
	db, err := supabase.Open(ctx, dsn)
	must(err)
	defer db.Close()
	store := supabase.NewRegistryStore(db)
	artifactDir := t.TempDir()
	files, err := pipeline.NewFilePipelineArtifactStore(artifactDir)
	must(err)
	start := func() http.Handler {
		fn, err := functions.NewService(ctx, db, snap)
		must(err)
		rules, err := logicassets.NewStore(ctx, db)
		must(err)
		views, err := sceneview.New(ctx, db, snap)
		must(err)
		applier := gateway.NewGatewayProposalApplier(gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(store)))
		ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), applier)
		return transport.NewHandler(transport.Deps{PilotTenant: actionTenant, SceneViews: views, Functions: fn, LogicAssets: rules, LogicRuntime: &logicruntime.Runtime{Store: rules}, Operational: ops, ActionArtifacts: files})
	}
	handler := start()
	owner := authn.Principal{TenantID: actionTenant, OrgID: "demo", Subject: "alice", Permissions: []string{"factory:read", "scene:execute"}}
	manager, reviewer := owner, owner
	manager.Subject = "manager"
	manager.Roles = []string{"ROLE_ADMIN"}
	manager.Permissions = []string{"factory:read", "factory:write"}
	reviewer.Subject = "reviewer"
	call := func(actor authn.Principal, path, key string, body any) *httptest.ResponseRecorder {
		method := "POST"
		if body == nil {
			method = "GET"
		}
		data, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(data)).WithContext(authn.WithPrincipal(ctx, actor))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res
	}
	send := func(actor authn.Principal, path, key string, body any, status int, out any) {
		t.Helper()
		res := call(actor, path, key, body)
		if res.Code != status {
			t.Fatalf("%s %s expected %d got %d: %.700s", path, key, status, res.Code, res.Body.String())
		}
		if out != nil {
			must(json.Unmarshal(res.Body.Bytes(), out))
		}
	}
	const cases = "/api/operational/cases"
	const docs = "/api/operational/artifacts"
	const scene = "/api/cognitive/scene-views"
	const action = scene + "/credit-facility-review/records/FIN-A/actions/confirm_collateral_ltv_margin/"
	for _, suffix := range []string{"A", "B"} {
		id := "DD-" + suffix
		send(owner, cases, "", operational.DDCase{ID: id, SubjectEntityID: "FIN-" + suffix, Title: id}, 201, nil)
		send(manager, cases+"/"+id+"/reviewer", "", map[string]string{"reviewer_actor_id": reviewer.Subject}, 200, nil)
		send(owner, cases+"/"+id+"/status", "", map[string]string{"status": schema.CaseStatusInReview}, 200, nil)
	}
	var catalog sceneview.Catalog
	send(owner, scene, "", nil, 200, &catalog)
	pin := "?base=" + catalog.Base + "&revision=1"
	propose := func(key string) string {
		t.Helper()
		in := sceneview.ActionInput{CaseID: "DD-A", Parameters: map[string]any{"supplement_margin_bps": 3700, "adjusted_exposure_fen": 3150000000}}
		var result sceneview.ActionResult
		send(owner, action+"validate"+pin, "", in, 200, &result)
		if !result.Valid || len(result.RuleRuns) != 1 || !result.RuleRuns[0].Matched || len(result.PlannedEdits) != 3 {
			t.Fatalf("preflight: %+v", result)
		}
		in.PreflightToken = result.PreflightToken
		send(owner, action+"apply"+pin, key, in, 202, &result)
		if result.ProposalID == "" || result.RuleRuns[0].RunID == "" {
			t.Fatal(result)
		}
		return "/api/operational/proposals/" + result.ProposalID + "/accept"
	}
	upload := func(code, line string) pipeline.ArtifactRef {
		f, err := files.PutBlob(ctx, "DD-A", "review", code, "text/plain", []byte(line))
		must(err)
		send(owner, docs, "", operational.DocumentArtifact{ID: code, CaseID: "DD-A", MaterialCode: code, StorageURI: f.URI, ContentHash: f.Digest, Status: schema.ArtifactStatusUploaded}, 201, nil)
		send(reviewer, docs+"/"+code+"/verify", "", map[string]string{"case_id": "DD-A", "content_hash": f.Digest}, 204, nil)
		return f
	}
	run := func(s string) { t.Helper(); _, e := db.ExecContext(ctx, s); must(e) }
	num := func(s string) int { t.Helper(); var i int; must(db.QueryRowContext(ctx, s).Scan(&i)); return i }
	rev := num("SELECT instance_rev FROM entity WHERE id='FIN-A'")
	other := num("SELECT SUM(instance_rev) FROM entity WHERE id IN ('ASSET-A','FIN-B')")
	before := num("SELECT COUNT(*) FROM entity_provenance")
	inspect := func(n int) {
		t.Helper()
		if n == 0 {
			obj, err := store.Get(ctx, "FIN-A")
			must(err)
			if obj.Props["scope"] != "apply_this_case" || obj.Props["exposure_amount_fen"] != float64(4500000000) || obj.Props["margin_ratio_bps"] != float64(2000) {
				t.Fatalf("rolled-back facts changed: %v", obj.Props)
			}
		}
		for _, q := range []string{"SELECT COUNT(*) FROM action_log WHERE status='applied'", "SELECT COUNT(*) FROM action_receipt", "SELECT COUNT(*) FROM action_outbox WHERE status='pending'", "SELECT COUNT(*) FROM op_change_proposal WHERE status='Accepted'", "SELECT COALESCE(SUM(tx_seq),0) FROM action_watermark"} {
			if got := num(q); got != n {
				t.Fatalf("%s got %d want %d", q, got, n)
			}
		}
		if num("SELECT instance_rev FROM entity WHERE id='FIN-A'") != rev+n || num("SELECT SUM(instance_rev) FROM entity WHERE id IN ('ASSET-A','FIN-B')") != other || num("SELECT COUNT(*) FROM entity_provenance") != before+3*n || num("SELECT COUNT(*) FROM op_change_proposal WHERE case_id='DD-B' OR status='Applying'") != 0 {
			t.Fatal("version, isolation or rollback failure")
		}
	}
	note := map[string]string{"note": "核定通过"}
	upload("M78", "一号厂房租赁破租承诺函")
	missing := propose("propose-missing")
	send(reviewer, missing, "approve-no-proof", note, 422, nil)
	const line = "案卷 DD-A 授信 FIN-A 核定敞口 3150000000 分，保证金比例 3700 基点"
	m41 := upload("M41", line)
	send(reviewer, missing, "approve-no-proof", note, 409, nil)
	stale := propose("propose-stale")
	run("UPDATE entity_relation SET confidence=0.99 WHERE relation_type='facility_mitigation' AND from_entity_id='ASSET-A' AND to_entity_id='FIN-A'")
	send(reviewer, stale, "approve-stale", note, 409, nil)
	expired := propose("propose-expired")
	const onA = " WHERE relation_type='facility_mitigation' AND from_entity_id='ASSET-A' AND to_entity_id='FIN-A'"
	run("UPDATE entity_relation SET effective_from='2019-01-01T00:00:00Z', effective_to='2020-01-01T00:00:00Z'" + onA)
	send(reviewer, expired, "approve-expired", note, 409, nil)
	run("UPDATE entity_relation SET effective_to=NULL" + onA)
	ruleStale := propose("propose-rule")
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	space := (sceneview.Scope{Tenant: actionTenant, Org: "demo"}).Namespace()
	const rule = "RULE_FACILITY_COLLATERAL_LTV"
	active, err := rules.GetActive(ctx, space, rule)
	must(err)
	_, err = rules.SetActive(ctx, space, rule, active.Version, active.Revision)
	must(err)
	send(reviewer, ruleStale, "approve-rule", note, 409, nil)
	// ABA: even restoring the visible value cannot revive the old signed revision.
	changed := propose("propose-changed")
	run("UPDATE entity SET seq=seq+1 WHERE id='FIN-A'")
	run("UPDATE entity SET seq=seq-1 WHERE id='FIN-A'")
	rev += 2
	send(reviewer, changed, "approve-changed", note, 409, nil)
	a, b := propose("propose-a"), propose("propose-b")
	path := filepath.Join(artifactDir, "DD-A", "review", "M41-"+strings.TrimPrefix(m41.Digest, "sha256:")+".blob")
	must(os.WriteFile(path, []byte(strings.Replace(line, "3150", "3151", 1)), 0600))
	send(reviewer, a, "approve-a", note, 422, nil)
	must(os.WriteFile(path, []byte(line), 0600))
	outside := reviewer
	outside.OrgID = "another"
	send(outside, a, "approve-a", note, 403, nil)
	scoped := reviewer
	scoped.ObjectScopes = []string{"CreditFacility:FIN-B"}
	send(scoped, a, "approve-a", note, 403, nil)
	machine := reviewer
	machine.Roles = []string{"ROLE_AGENT"}
	send(machine, a, "approve-a", note, 403, nil)
	denied := reviewer
	denied.ActionScopes = []string{"freeze_lgfv_redline_facility"}
	send(denied, a, "approve-a", note, 403, nil)
	proposedOnly := reviewer
	proposedOnly.Permissions = []string{"factory:read", "operational:propose"}
	send(proposedOnly, a, "approve-a", note, 403, nil)
	send(reviewer, a, "approve-a", map[string]any{"patch_props": map[string]any{"scope": "apply_this_case"}}, 400, nil)
	send(reviewer, a, "", note, 400, nil)
	// No legacy two-phase acceptance of an action-bound proposal.
	claimed, err := operational.NewSQLStore(db).ClaimOrResumeProposal(ctx, actionTenant, strings.Split(a, "/")[4], schema.ProposalStatusApplying, schema.ActorKindHuman, reviewer.Subject, "", time.Now())
	if claimed || !errors.Is(err, operational.ErrProposalStateConflict) {
		t.Fatal("legacy bypass", claimed, err)
	}
	send(owner, a, "approve-a", note, 403, nil)
	revoked := reviewer
	revoked.Permissions = []string{"factory:read"}
	send(revoked, a, "approve-a", note, 403, nil)
	send(reviewer, a, "approve-a", map[string]string{"command_id": "other"}, 400, nil)
	inspect(0)
	for _, table := range []string{"action_log", "action_receipt", "action_outbox"} {
		run("ALTER TABLE " + table + " ADD CONSTRAINT fail_insert CHECK (false)")
		send(reviewer, a, "approve-a", note, 500, nil)
		inspect(0)
		run("ALTER TABLE " + table + " DROP CONSTRAINT fail_insert")
	}
	// Race two independent proposals at one version, each delivered twice.
	// Exactly one command wins and both its deliveries must return the same receipt.
	type pair struct {
		path, key string
		replies   chan *httptest.ResponseRecorder
	}
	one := pair{a, "approve-a", make(chan *httptest.ResponseRecorder, 2)}
	two := pair{b, "approve-b", make(chan *httptest.ResponseRecorder, 2)}
	gate := make(chan struct{})
	for _, op := range []pair{one, two} {
		for range 2 {
			go func() { <-gate; op.replies <- call(reviewer, op.path, op.key, note) }()
		}
	}
	close(gate)
	first, second, third, fourth := <-one.replies, <-one.replies, <-two.replies, <-two.replies
	if first.Code == 409 {
		one, two = two, one
		first, second, third, fourth = third, fourth, first, second
	}
	if third.Code != 409 || fourth.Code != 409 {
		t.Fatalf("stale proposal: %d %d", third.Code, fourth.Code)
	}
	if first.Code != 200 || second.Code != 200 || first.Body.String() != second.Body.String() {
		t.Fatalf("concurrent commands %d %s %d %s", first.Code, first.Body, second.Code, second.Body)
	}
	inspect(1)
	handler = start()
	retry := call(reviewer, one.path, one.key, note)
	if retry.Code != 200 || retry.Body.String() != first.Body.String() {
		t.Fatal("replay after restart", retry.Code, retry.Body)
	}
	send(revoked, one.path, one.key, note, 403, nil)
	send(scoped, one.path, one.key, note, 403, nil)
	send(reviewer, one.path, one.key, map[string]string{"note": "变更"}, 409, nil)
	send(reviewer, one.path, "approve-again", note, 409, nil)
	send(reviewer, two.path, one.key, note, 409, nil)
	send(reviewer, two.path, two.key, note, 409, nil)
	var receipt operational.ActionReceipt
	must(json.Unmarshal(first.Body.Bytes(), &receipt))
	if receipt.CommandID != one.key || receipt.TxSeq != 1 || receipt.LogID == "" || receipt.AppliedVersion != int64(rev+1) || len(receipt.SourceAnchors) != 1 || receipt.SourceAnchors[0].ContentHash != m41.Digest || !receipt.SourceAnchors[0].HasCompleteFiveAnchors() {
		t.Fatal("bad receipt", receipt)
	}
	var request sceneview.ActionResult
	requestURL := scene + "/credit-facility-review/action-requests/" + strings.Replace(one.key, "approve", "propose", 1) + pin
	send(owner, requestURL, "", nil, 200, &request)
	restricted := owner
	restricted.ObjectScopes = []string{"CreditFacility:FIN-B"}
	send(restricted, requestURL, "", nil, 404, nil)
	restricted = owner
	restricted.ActionScopes = []string{"freeze_lgfv_redline_facility"}
	send(restricted, requestURL, "", nil, 404, nil)
	if request.Status != "COMPLETED" || request.ProposalID != receipt.ID {
		t.Fatal("request not updated", request.Status)
	}
	send(reviewer, one.path, "", map[string]string{"idempotency_key": one.key, "note": note["note"]}, 200, nil)
	inspect(1)
	obj, err := store.Get(ctx, "FIN-A")
	must(err)
	if fmt.Sprint(obj.Props["scope"]) != "our_bank_existing" || obj.Props["exposure_amount_fen"] != float64(3150000000) || obj.Props["margin_ratio_bps"] != float64(3700) {
		t.Fatalf("after: %v", obj.Props)
	}
	// Check the same scene view the officer sees, using its actual function and rule.
	for _, item := range []struct{ id, state, want string }{{"FIN-A", "pass", "5250 bps / 52.50%"}, {"FIN-B", "warn", "7500 bps / 75.00%"}} {
		var detail sceneview.Detail
		send(owner, scene+"/credit-facility-review/records/"+item.id+pin, "", nil, 200, &detail)
		if len(detail.CheckResults) != 2 {
			t.Fatal("expected function and rule results")
		}
		for _, check := range detail.CheckResults {
			if check.State != item.state || !strings.Contains(check.Summary, item.want) {
				t.Fatalf("post-commit %s %+v", item.id, check)
			}
		}
	}
	oldRefs, ok := obj.Props["provenance"].(map[string]any)
	if !ok || oldRefs["exposure_amount_fen"] != nil || oldRefs["facility_id"] == nil || len(obj.InlineValues["exposure_amount_fen"].ProvenanceRefs) != 1 {
		t.Fatal("stale or incomplete field provenance", oldRefs)
	}
	var diff, basis string
	must(db.QueryRowContext(ctx, `SELECT atomic_changeset,decision_basis FROM action_log JOIN action_receipt USING(tenant_id,log_id,tx_seq) JOIN action_outbox USING(tenant_id,log_id,tx_seq) WHERE action_log.case_id='DD-A' AND action_log.tx_seq=1 AND action_log.action_id='confirm_collateral_ltv_margin'`).Scan(&diff, &basis))
	if !strings.Contains(basis, "M41") || !strings.Contains(basis, "RULE_FACILITY_COLLATERAL_LTV") || !strings.Contains(diff, "4500000000") || !strings.Contains(diff, "3150000000") {
		t.Fatal(diff, basis)
	}
	var decision struct{ Derivation derivation.DerivationRecord }
	must(json.Unmarshal([]byte(basis), &decision))
	d := decision.Derivation
	must(d.Validate())
	if d.Stage != "formal" || len(d.Steps) != 1 || d.Steps[0].Status != derivation.Evaluated || len(d.Steps[0].Key.RelationIDs) != 1 || d.Steps[0].Key.TargetID != "FIN-A" {
		t.Fatal("missing formal derivation")
	}
	// Clear the remaining independent proposals before sealing through the real endpoint.
	for _, path := range []string{missing, stale, expired, ruleStale, changed, two.path} {
		send(reviewer, strings.TrimSuffix(path, "accept")+"reject", "", map[string]string{"note": "所依据的版本已失效"}, 200, nil)
	}
	send(reviewer, cases+"/DD-A/seal", "", map[string]string{}, 200, nil)
	replay := call(reviewer, one.path, one.key, note)
	if replay.Code != 200 || replay.Body.String() != first.Body.String() {
		t.Fatal("sealed receipt", replay.Code, replay.Body)
	}
	send(revoked, one.path, one.key, note, 403, nil)
	inspect(1)
	t.Logf("%s FIN-A rev %d -> %d, tx_seq 1, exposure 4500000000 -> 3150000000, margin 3700, FIN-B and ASSET-A unchanged", "supabase", rev, rev+1)
}

func TestScenarioActionHandoffStripsShockAndPreflightsLiveLedger(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit", "-case-pilot", "-second-facility")
	cmd.Dir = "../.."
	dsn := testsupabase.DSN(t, "credit_handoff")
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "COGNITIVE_FIXTURE_DB_URL="+dsn)
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	must(err)
	dir := strings.TrimSpace(string(raw))
	model, err := loader.LoadYAML(filepath.Join(dir, "ontology.yaml"))
	must(err)
	snap := snapshot.NewLive(model)
	db, err := supabase.Open(ctx, dsn)
	must(err)
	defer db.Close()
	store := supabase.NewRegistryStore(db)
	files, err := pipeline.NewFilePipelineArtifactStore(t.TempDir())
	must(err)
	sets, err := objectset.New(ctx, db, snap)
	must(err)
	fn, err := functions.NewService(ctx, db, snap)
	must(err)
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	logicRT := &logicruntime.Runtime{Store: rules}
	views, err := sceneview.New(ctx, db, snap)
	must(err)
	graphSvc := graphreasoning.New(db, snap, sets)
	applier := gateway.NewGatewayProposalApplier(gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(store)))
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), applier)
	handler := transport.NewHandler(transport.Deps{
		PilotTenant:     actionTenant,
		GraphReasoning:  graphSvc,
		ObjectSets:      sets,
		SceneViews:      views,
		Functions:       fn,
		LogicAssets:     rules,
		LogicRuntime:    logicRT,
		Operational:     ops,
		ActionArtifacts: files,
	})

	owner := authn.Principal{TenantID: actionTenant, OrgID: "demo", Subject: "alice", Permissions: []string{"factory:read", "scene:execute"}}
	manager, reviewer := owner, owner
	manager.Subject, manager.Roles, manager.Permissions = "manager", []string{"ROLE_ADMIN"}, []string{"factory:read", "factory:write"}
	reviewer.Subject = "reviewer"

	call := func(actor authn.Principal, method, path, key string, body any) *httptest.ResponseRecorder {
		var reader *bytes.Reader
		if s, ok := body.(string); ok {
			reader = bytes.NewReader([]byte(s))
		} else if body != nil {
			data, _ := json.Marshal(body)
			reader = bytes.NewReader(data)
		} else {
			reader = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, path, reader).WithContext(authn.WithPrincipal(ctx, actor))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Set up case DD-A on FIN-A.
	if res := call(owner, "POST", "/api/operational/cases", "", operational.DDCase{ID: "DD-A", SubjectEntityID: "FIN-A", Title: "DD-A"}); res.Code != 201 {
		t.Fatalf("create case: %d %s", res.Code, res.Body.String())
	}
	if res := call(manager, "POST", "/api/operational/cases/DD-A/reviewer", "", map[string]string{"reviewer_actor_id": reviewer.Subject}); res.Code != 200 {
		t.Fatalf("assign reviewer: %d %s", res.Code, res.Body.String())
	}
	if res := call(owner, "POST", "/api/operational/cases/DD-A/status", "", map[string]string{"status": schema.CaseStatusInReview}); res.Code != 200 {
		t.Fatalf("case status: %d %s", res.Code, res.Body.String())
	}
	for _, doc := range []struct{ code, text string }{
		{"M78", "一号厂房租赁破租承诺函"},
		{"M41", "案卷 DD-A 授信 FIN-A 核定敞口 3150000000 分，保证金比例 3700 基点"},
	} {
		blob, err := files.PutBlob(ctx, "DD-A", "review", doc.code, "text/plain", []byte(doc.text))
		must(err)
		if res := call(owner, "POST", "/api/operational/artifacts", "", operational.DocumentArtifact{ID: doc.code, CaseID: "DD-A", MaterialCode: doc.code, StorageURI: blob.URI, ContentHash: blob.Digest, Status: schema.ArtifactStatusUploaded}); res.Code != 201 {
			t.Fatalf("upload artifact %s: %d %s", doc.code, res.Code, res.Body.String())
		}
		if res := call(reviewer, "POST", "/api/operational/artifacts/"+doc.code+"/verify", "", map[string]string{"case_id": "DD-A", "content_hash": blob.Digest}); res.Code != 204 {
			t.Fatalf("verify artifact %s: %d %s", doc.code, res.Code, res.Body.String())
		}
	}

	// 1. Run scenario simulation: ASSET-A -25% shock (4,500万) + action simulation on FIN-A (3,150万 / 37%) -> simulated LTV 70.00%.
	simRes := call(owner, "POST", "/api/cognitive/graph-reasoning/query", "", map[string]any{
		"mode":    "simulate",
		"seedIds": []string{"ASSET-A"},
		"shock":   map[string]any{"entityId": "ASSET-A", "property": "appraised_value_fen", "deltaPctBps": -2500},
		"actionSimulation": map[string]any{
			"actionId":   "confirm_collateral_ltv_margin",
			"targetId":   "FIN-A",
			"parameters": map[string]any{"adjusted_exposure_fen": int64(3150000000), "supplement_margin_bps": int64(3700)},
		},
	})
	if simRes.Code != 200 {
		t.Fatalf("simulate: %d %s", simRes.Code, simRes.Body.String())
	}
	var simOut graphreasoning.QueryResponse
	must(json.Unmarshal(simRes.Body.Bytes(), &simOut))
	if simOut.DependencyIncomplete || simOut.Simulation == nil || len(simOut.Simulation.ActionProposals) == 0 {
		t.Fatalf("missing action proposals: %+v", simOut.Simulation)
	}
	prop := simOut.Simulation.ActionProposals[0]
	if prop.ActionID != "confirm_collateral_ltv_margin" || prop.TargetID != "FIN-A" || prop.SceneViewID != "credit-facility-review" || !prop.Simulated || !prop.ResolvedViolation {
		t.Fatalf("unexpected proposal: %+v", prop)
	}
	if simOut.Simulation.FacilityImpacts[0].AfterLtvBps != 7000 {
		t.Fatalf("expected simulated LTV 7000 bps under -25%% shock, got %d", simOut.Simulation.FacilityImpacts[0].AfterLtvBps)
	}

	// 2. Contract C2 firewall: attempting to smuggle shock fields into /validate is rejected with 400, and zero proposals exist before apply.
	var catalog sceneview.Catalog
	must(json.Unmarshal(call(owner, "GET", "/api/cognitive/scene-views", "", nil).Body.Bytes(), &catalog))
	actionBase := "/api/cognitive/scene-views/" + prop.SceneViewID + "/records/" + prop.TargetID + "/actions/" + prop.ActionID + "/"
	pin := "?base=" + catalog.Base + "&revision=1"
	if bad := call(owner, "POST", actionBase+"validate"+pin, "", `{"caseId":"DD-A","parameters":{"adjusted_exposure_fen":3150000000,"supplement_margin_bps":3700},"shock":{"entityId":"ASSET-A","deltaPctBps":-2500}}`); bad.Code != 400 {
		t.Fatalf("expected 400 when shock payload is smuggled into formal preflight, got %d", bad.Code)
	}

	// 3. Handoff live preflight: uses ONLY prop.SuggestedParameters against live 6,000万 valuation; zero proposals created before human apply.
	preRes := call(owner, "POST", actionBase+"validate"+pin, "", sceneview.ActionInput{
		CaseID:     "DD-A",
		Parameters: prop.SuggestedParameters,
	})
	if preRes.Code != 200 {
		t.Fatalf("live preflight failed: %d %s", preRes.Code, preRes.Body.String())
	}
	var preflight sceneview.ActionResult
	must(json.Unmarshal(preRes.Body.Bytes(), &preflight))
	if !preflight.Valid || preflight.PreflightToken == "" || len(preflight.PlannedEdits) != 3 {
		t.Fatalf("unexpected preflight result: %+v", preflight)
	}
	var proposalCount int
	must(db.QueryRowContext(ctx, `SELECT count(*) FROM action_proposal`).Scan(&proposalCount))
	if proposalCount != 0 {
		t.Fatalf("handoff preflight must not auto-submit proposals, count=%d", proposalCount)
	}

	// 4. Explicit human apply (202) + reviewer accept (200) -> FIN-A updates to 52.50% live LTV, ASSET-A remains 6,000万 (rev 1).
	applyRes := call(owner, "POST", actionBase+"apply"+pin, "handoff-apply-1", sceneview.ActionInput{
		CaseID:         "DD-A",
		Parameters:     prop.SuggestedParameters,
		PreflightToken: preflight.PreflightToken,
	})
	if applyRes.Code != 202 {
		t.Fatalf("apply failed: %d %s", applyRes.Code, applyRes.Body.String())
	}
	var applied sceneview.ActionResult
	must(json.Unmarshal(applyRes.Body.Bytes(), &applied))
	if acc := call(reviewer, "POST", "/api/operational/proposals/"+applied.ProposalID+"/accept", "handoff-accept-1", map[string]string{"note": "已核对实时估值与补足保证金"}); acc.Code != 200 {
		t.Fatalf("accept failed: %d %s", acc.Code, acc.Body.String())
	}
	var detail sceneview.Detail
	must(json.Unmarshal(call(owner, "GET", "/api/cognitive/scene-views/credit-facility-review/records/FIN-A"+pin, "", nil).Body.Bytes(), &detail))
	for _, check := range detail.CheckResults {
		if check.State != "pass" || !strings.Contains(check.Summary, "5250 bps / 52.50%") {
			t.Fatalf("expected live post-commit LTV 52.50%% (not 70.00%% shocked LTV): %+v", check)
		}
	}
	var assetVal, assetRev int64
	must(db.QueryRowContext(ctx, `SELECT (props->>'appraised_value_fen')::bigint, instance_rev FROM entity WHERE tenant_id=$1 AND id='ASSET-A'`, actionTenant).Scan(&assetVal, &assetRev))
	if assetVal != 6000000000 || assetRev != 1 {
		t.Fatalf("hypothetical shock leaked into formal ASSET-A record: val=%d rev=%d", assetVal, assetRev)
	}
}
