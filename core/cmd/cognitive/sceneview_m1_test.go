package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestSceneViewM1(t *testing.T)          { runSceneView(t, false, false) }
func TestBatch01TwoCases(t *testing.T)      { runSceneView(t, true, false) }
func TestBatch01TwoFacilities(t *testing.T) { runSceneView(t, true, true) }
func runSceneView(t *testing.T, pilot, secondFacility bool) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit")
	var tenant string
	if pilot {
		tenant = "synthetic-credit"
		cmd.Args = append(cmd.Args, "-case-pilot")
	}
	if secondFacility {
		cmd.Args = append(cmd.Args, "-second-facility")
	}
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
	fn, err := functions.NewService(ctx, db, snap)
	must(err)
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	views, err := sceneview.New(ctx, db, snap)
	must(err)
	assistant, err := copilot.New(ctx, db, snap, nil)
	must(err)
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), nil)
	handler := transport.NewHandler(transport.Deps{PilotTenant: tenant, SceneViews: views, Functions: fn, LogicAssets: rules, LogicRuntime: &logicruntime.Runtime{Store: rules}, Operational: ops, Copilot: assistant, LocalBrowserDemo: true, OSDKDemoTenant: "synthetic-credit"})
	const root = "/api/cognitive/scene-views"
	const facility = "/credit-facility-review"
	const asset = "/collateral-instance-review"
	const record = facility + "/records/FIN-A"
	const action = record + "/actions/confirm_collateral_ltv_margin/"
	const requests = facility + "/action-requests/"
	user := authn.Principal{TenantID: "synthetic-credit", OrgID: "demo", Subject: "alice", Permissions: []string{"factory:read", "factory:write", "scene:execute"}}
	bob := user
	bob.Subject = "bob"
	admin := user
	admin.Permissions = []string{"factory:read", "factory:write"}
	admin.Roles = []string{"ROLE_ADMIN"}
	var cookie *http.Cookie
	send := func(principal authn.Principal, path string, body any, key string, status int, target any) string {
		t.Helper()
		method := "GET"
		if body != nil {
			method = "POST"
		}
		data, err := json.Marshal(body)
		must(err)
		if !strings.HasPrefix(path, "/api/") {
			path = root + path
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(data))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		if principal.Subject != "" {
			req = req.WithContext(authn.WithPrincipal(ctx, principal))
		} else {
			req.RemoteAddr = "127.0.0.1:12345"
			if cookie != nil {
				req.AddCookie(cookie)
			}
		}
		writer := httptest.NewRecorder()
		handler.ServeHTTP(writer, req)
		if cookies := writer.Result().Cookies(); len(cookies) > 0 {
			cookie = cookies[0]
		}
		if writer.Code != status {
			t.Fatalf("%s %s: got %d want %d: %.1400s", method, path, writer.Code, status, writer.Body.String())
		}
		if target != nil {
			must(json.Unmarshal(writer.Body.Bytes(), target))
		}
		return writer.Body.String()
	}
	var catalog sceneview.Catalog
	send(user, "", nil, "", 200, &catalog)
	for _, id := range []string{"futian-cross-year-economic-analysis", "huasheng-operating-review-view"} {
		if !slices.ContainsFunc(catalog.SolutionViews, func(item sceneview.SolutionViewDiagnostic) bool {
			return item.ID == id && item.Status == "domain_mismatch" && item.PerspectiveCount == 4 && len(item.Diagnostics) > 0 && len(item.Controls) > 0
		}) {
			t.Fatalf("solution %s: %+v", id, catalog.SolutionViews)
		}
	}
	pin := "?base=" + catalog.Base + "&revision=1"
	var pub sceneview.Published
	send(user, facility+"/published"+pin, nil, "", 200, &pub)
	if !pub.CanExecuteActions || len(pub.View.Actions) != 1 || len(pub.View.Perspectives) != 2 {
		t.Fatalf("bad publication: %+v", pub.View)
	}
	var adminPub sceneview.Published
	send(admin, facility+"/published"+pin, nil, "", 200, &adminPub)
	if adminPub.CanExecuteActions {
		t.Fatal("admin without scene:execute must receive can_execute_actions=false")
	}
	var detail sceneview.Detail
	send(user, record+pin, nil, "", 200, &detail)
	if detail.SourceKind != "tenant_instances" || detail.Linked["borrower"].Count != 1 || detail.Linked["guarantor"].Count != 1 || detail.Linked["collateral"].Count != 1 || len(detail.CheckResults) != 2 {
		t.Fatalf("bad detail: %+v", detail)
	}
	for _, check := range detail.CheckResults {
		if check.State != "warn" || check.Badge != "FORMULA" || !strings.Contains(check.Summary, "7500 bps / 75.00%") {
			t.Fatalf("bad check: %+v", check)
		}
	}
	anchor := detail.Linked["collateral"].Records[0].EvidenceAnchors["appraised_value_fen"]
	if anchor.Code != "M56" || anchor.Page != 3 || anchor.Accessible || anchor.Locator == "" {
		t.Fatalf("bad anchor: %+v", anchor)
	}
	var assets sceneview.Detail
	expectedFacilities := 1
	if secondFacility {
		expectedFacilities = 2
	}
	send(user, asset+"/records/ASSET-A"+pin, nil, "", 200, &assets)
	if assets.Record.Values["lease_info.has_waiver_letter"] != false || assets.CheckResults[0].State != "blocked_missing_evidence" || assets.Linked["facility"].Count != expectedFacilities {
		t.Fatalf("bad lease projection: %+v", assets)
	}
	var page sceneview.Projection
	send(user, asset+"/records"+pin+"&limit=1", nil, "", 200, &page)
	if !page.HasMore || page.NextPageToken == "" || len(page.Records) != 1 {
		t.Fatalf("bad page: %+v", page)
	}
	next := asset + "/records" + pin + "&limit=1&pageToken=" + url.QueryEscape(page.NextPageToken)
	send(user, next+"x", nil, "", 400, nil)
	send(user, next+"&q=ASSET", nil, "", 400, nil)
	// Multi-replica / restart check: a second Service sharing the same DB must validate pageToken signed by the first replica.
	viewsReplica, err := sceneview.New(ctx, db, snap)
	must(err)
	replicaHandler := transport.NewHandler(transport.Deps{SceneViews: viewsReplica, Functions: fn, LogicAssets: rules, LogicRuntime: &logicruntime.Runtime{Store: rules}, Operational: ops, Copilot: assistant, LocalBrowserDemo: true, OSDKDemoTenant: "synthetic-credit"})
	replicaReq := httptest.NewRequest("GET", root+next, nil)
	replicaReq = replicaReq.WithContext(authn.WithPrincipal(ctx, user))
	replicaRec := httptest.NewRecorder()
	replicaHandler.ServeHTTP(replicaRec, replicaReq)
	if replicaRec.Code != 200 {
		t.Fatalf("replica rejected shared DB-signed pageToken: %d %s", replicaRec.Code, replicaRec.Body.String())
	}
	send(user, next, nil, "", 200, &page)
	if page.HasMore || page.Records[0].ID != "ASSET-B" {
		t.Fatalf("next page: %+v", page)
	}
	send(user, asset+"/records"+pin+"&q="+url.QueryEscape("一号厂房"), nil, "", 200, &page)
	if len(page.Records) != 0 {
		t.Fatal("hidden name matched")
	}
	send(user, asset+"/records"+pin+"&ctrl.name=x", nil, "", 400, nil)
	send(user, asset+"/records"+pin+"&ctrl.collateral_kind=industrial_plant", nil, "", 200, &page)
	if len(page.Records) != 1 || page.Records[0].ID != "ASSET-A" {
		t.Fatal("control filter failed")
	}
	send(user, "/collateral-lease/records"+pin, nil, "", 200, &page)
	if !page.Sample || page.Records[0].ID != "DD-001" {
		t.Fatal("sample mixed with instances")
	}
	demo := authn.Principal{}
	if !strings.Contains(send(demo, "", nil, "", 200, nil), "credit-facility-review") {
		t.Fatal("no demo seed")
	}
	send(demo, record+pin, nil, "", 200, &detail)
	if detail.SourceKind != "synthetic_seed" || detail.CheckResults[0].State != "warn" {
		t.Fatalf("demo: %+v", detail)
	}
	ask := copilot.Request{Message: "核对", Context: &copilot.Reference{Kind: "scene_view", ID: pub.View.ID, Base: catalog.Base, Revision: 1, RecordID: "FIN-A", Perspective: "borrower-guarantee"}}
	answer := send(user, "/api/copilot/conversations", ask, "", 200, nil)
	if !strings.Contains(answer, "租户实例") || !strings.Contains(answer, "ORG-A") || strings.Contains(answer, "appraised_value_fen") || strings.Contains(answer, "exposure_amount_fen") || strings.Contains(answer, "7500 bps") {
		t.Fatalf("perspective leak: %s", answer)
	}
	ask.UseSceneModel = true
	send(user, "/api/copilot/conversations", ask, "", 422, nil)
	input := sceneview.ActionInput{Parameters: map[string]any{"supplement_margin_bps": 3000, "adjusted_exposure_fen": 4000000000}}
	if pilot {
		checkTwoCases(t, handler, send, user, admin, record, action, requests, pin, input, secondFacility)
		if secondFacility {
			checkBatchRestart(t, dir)
		}
		return
	}
	preflight := func(principal authn.Principal) sceneview.ActionInput {
		t.Helper()
		var validation sceneview.ActionResult
		send(principal, action+"validate"+pin, input, "", 200, &validation)
		if !validation.Valid || validation.PreflightToken == "" || len(validation.RuleRuns) != 1 || !validation.RuleRuns[0].Matched || len(validation.PlannedEdits) != 3 || validation.PlannedEdits[0].Before == nil {
			t.Fatalf("preflight: %+v", validation)
		}
		return sceneview.ActionInput{Parameters: input.Parameters, PreflightToken: validation.PreflightToken}
	}
	send(admin, action+"apply"+pin, preflight(admin), "forbidden", 403, nil)
	first := preflight(user)
	send(bob, action+"apply"+pin, first, "stolen", 409, nil)
	send(user, action+"apply"+pin, first, "..", 422, nil)
	changed := sceneview.ActionInput{Parameters: map[string]any{"supplement_margin_bps": 1}, PreflightToken: first.PreflightToken}
	send(user, action+"apply"+pin, changed, "changed", 409, nil)
	store := supabase.NewRegistryStore(db)
	target, err := store.Get(ctx, "FIN-A")
	must(err)
	target.InlineValues["exposure_amount_fen"] = registry.FeatureValue{Value: 4400000000}
	must(store.Put(ctx, target))
	if !strings.Contains(send(user, action+"apply"+pin, first, "stale", 409, nil), "发生变更") {
		t.Fatal("drift not detected")
	}
	valid := preflight(user)
	var result sceneview.ActionResult
	send(user, action+"apply"+pin, valid, "review", 202, &result)
	proposal, err := ops.Store().GetProposal(ctx, user.TenantID, result.ProposalID)
	must(err)
	if proposal == nil || proposal.ProposedByKind != schema.ActorKindHuman || proposal.ProposedByID != "user:alice" || result.Status != "PENDING_APPROVAL" || result.RequestKey != "review" {
		t.Fatalf("proposal: %+v", proposal)
	}
	target, err = store.Get(ctx, "FIN-A")
	must(err)
	if target.Props["exposure_amount_fen"] != float64(4400000000) || target.Props["margin_ratio_bps"] != float64(2000) {
		t.Fatal("proposal changed instance")
	}
	if !strings.Contains(send(user, action+"apply"+pin, valid, "review", 202, nil), proposal.ID) {
		t.Fatal("idempotency failed")
	}
	send(user, action+"apply"+pin, valid, "replay", 409, nil)
	send(bob, requests+"review"+pin, nil, "", 404, nil)
	send(user, requests+"review"+pin, nil, "", 200, &result)
	branch := operational.WithCallerBranch(ctx, user.OrgID)
	_, err = ops.AssignReviewer(branch, user.TenantID, proposal.CaseID, "user:manager", "user:reviewer")
	must(err)
	_, err = ops.RejectProposal(branch, user.TenantID, result.ProposalID, schema.ActorKindHuman, "user:reviewer", "材料待补")
	must(err)
	send(user, requests+"review"+pin, nil, "", 200, &result)
	if result.Status != "REJECTED" {
		t.Fatal("stale proposal status")
	}
	send(demo, action+"apply"+pin, preflight(demo), "demo", 202, nil)
	beforeLinkChange := preflight(user)
	must(store.PutRelation(ctx, &registry.RelationInstance{ID: "extra", TenantID: user.TenantID, RelationType: "facility_mitigation", FromEntityID: "ASSET-B", ToEntityID: "FIN-A", RunID: "extra", ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive}))
	send(user, action+"apply"+pin, beforeLinkChange, "changed-link", 409, nil)
	var ambiguous sceneview.ActionResult
	send(user, action+"validate"+pin, input, "", 200, &ambiguous)
	if ambiguous.Valid || ambiguous.PreflightToken != "" {
		t.Fatal("ambiguous collateral allowed preflight")
	}
	send(user, record+pin, nil, "", 200, &detail)
	if detail.Linked["collateral"].Count != 2 || detail.CheckResults[0].State != "blocked_missing_evidence" || detail.CheckResults[1].State != "blocked_missing_evidence" {
		t.Fatal("ambiguous join did not block")
	}
	_, err = sqlutil.Wrap(db).ExecContext(ctx, `UPDATE entity_relation SET review_state='pending' WHERE tenant_id=? AND relation_id=?`, user.TenantID, "extra")
	must(err)
	concurrent := preflight(user)
	payload, err := json.Marshal(concurrent)
	must(err)
	results := make(chan int, 2)
	for _, key := range []string{"concurrent-a", "concurrent-b"} {
		go func() {
			req := httptest.NewRequest("POST", root+action+"apply"+pin, bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", key)
			writer := httptest.NewRecorder()
			handler.ServeHTTP(writer, req.WithContext(authn.WithPrincipal(ctx, user)))
			results <- writer.Code
		}()
	}
	statuses := []int{<-results, <-results}
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{202, 409}) {
		t.Fatalf("concurrent preflight replay: %v", statuses)
	}
	change := sceneview.Change{Action: "save", ID: pub.View.ID, Name: "未发布", Base: catalog.Base, Revision: 1, Entity: pub.View.Entity, Queue: pub.View.Queue, Perspectives: pub.View.Perspectives, Checks: pub.View.Checks}
	change.Perspectives[0].Name = "草稿视角"
	change.Perspectives[0].Links[0].Fields = []string{"lien_rank"}
	send(user, "", change, "", 200, nil)
	published := send(user, facility+"/published"+pin, nil, "", 200, nil)
	if strings.Contains(published, "草稿视角") || !strings.Contains(published, "confirm_collateral_ltv_margin") {
		t.Fatal("draft leaked")
	}
	send(user, record+pin, nil, "", 200, &detail)
	if detail.CheckResults[0].State != "warn" || detail.Linked["collateral"].Records[0].Values["appraised_value_fen"] == nil {
		t.Fatal("draft changed checks")
	}
	change.Action, change.Revision = "publish", 2
	if !strings.Contains(send(user, "", change, "", 422, nil), "appraised_value_fen") {
		t.Fatal("missing field diagnosis")
	}
	change.Checks = nil
	send(user, "", change, "", 200, nil)
	send(user, record+pin, nil, "", 409, nil)
	send(user, facility+"/published"+pin, nil, "", 409, nil)
}
