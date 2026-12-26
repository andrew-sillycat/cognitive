package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"dintal.io/harvest/aip/dshbridge"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/gateway"
	j "dintal.io/harvest/foundry/journeyruntime"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func seedJourneyPilot(t *testing.T) (transport.Deps, *pipeline.FilePipelineArtifactStore) {
	t.Helper()
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	dsn := testsupabase.DSN(t, "journey_credit")
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit", "-journey-pilot")
	cmd.Dir = "../.."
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
	t.Cleanup(func() { db.Close() })
	files, err := pipeline.NewFilePipelineArtifactStore(filepath.Join(dir, "artifacts"))
	must(err)
	fn, err := functions.NewService(ctx, db, snap)
	must(err)
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	views, err := sceneview.New(ctx, db, snap)
	must(err)
	applier := gateway.NewGatewayProposalApplier(gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(supabase.NewRegistryStore(db))))
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), applier)
	store, err := j.New(ctx, db)
	must(err)
	deps := transport.Deps{Snapshot: snap, JourneyRuntime: store, PilotTenant: actionTenant, SceneViews: views, Functions: fn, LogicAssets: rules, LogicRuntime: &logicruntime.Runtime{Store: rules}, Operational: ops, ActionArtifacts: files}
	return deps, files
}

type journeyVerifier struct {
	owner   authn.Principal
	revoked atomic.Bool
}

func (v *journeyVerifier) Verify(ctx context.Context, bearer string) (authn.Principal, error) {
	if v.revoked.Load() || bearer != "pilot" {
		return authn.Principal{}, errors.New("revoked")
	}
	return v.owner, nil
}

const rootJourney = "/api/cognitive/journey-instances"

func TestJourneyDualCaseOfflineOutcome(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	deps, files := seedJourneyPilot(t)
	h := transport.NewHandler(deps)
	owner := authn.Principal{TenantID: actionTenant, OrgID: "demo", Subject: "alice", Permissions: []string{"factory:read", "scene:execute"}}
	reviewer := owner
	reviewer.Subject = "reviewer"
	call := func(actor authn.Principal, path string, body any, status int, out any) string {
		t.Helper()
		method := "POST"
		if body == nil {
			method = "GET"
		}
		data, err := json.Marshal(body)
		must(err)
		req := httptest.NewRequest(method, path, bytes.NewReader(data)).WithContext(authn.WithPrincipal(ctx, actor))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s = %d want %d: %s", path, rec.Code, status, rec.Body.String())
		}
		if out != nil {
			must(json.Unmarshal(rec.Body.Bytes(), out))
		}
		return rec.Body.String()
	}
	const root = rootJourney
	resolve := func(id string) j.Instance {
		var i j.Instance
		call(owner, root, map[string]string{"case_id": id, "asset_id": "ASSET-A", "definition_id": "collateral_review"}, 200, &i)
		return i
	}
	one, two := resolve("CASE-FIN-A-01"), resolve("CASE-FIN-A-02")
	if one.ID == two.ID || one.Key != "CASE-FIN-A-01:ASSET-A" || one.ID != resolve(one.Case).ID {
		t.Fatal(one, two)
	}
	url := root + "/" + one.ID
	for _, i := range []j.Instance{one, two} {
		var a j.Activation
		call(owner, root+"/"+i.ID+"/activations", map[string]any{"dedup_key": "initial", "cursor": 1}, 200, &a)
		if a.Package.Instance.Status != "waiting" || a.Result == nil || a.Result.Kind != "missing_evidence" || !slices.Equal(a.Package.Tools, []string{"oag_evidence_explain", "oag_object_query"}) {
			t.Fatal(a)
		}
	}
	blob, err := files.PutBlob(ctx, one.Case, "review", "M56", "text/plain", []byte("一号厂房评估净值 6000000000 分"))
	must(err)
	call(owner, "/api/operational/artifacts", operational.DocumentArtifact{ID: "report01", CaseID: one.Case, MaterialCode: "M56", StorageURI: blob.URI, ContentHash: blob.Digest, Status: "Uploaded"}, 201, nil)
	call(reviewer, "/api/operational/artifacts/report01/verify", map[string]string{"case_id": one.Case, "content_hash": blob.Digest}, 204, nil)
	h = transport.NewHandler(deps)
	var a j.Activation
	event := map[string]any{"dedup_key": "M56:report01", "cursor": 3}
	rawReview := call(owner, url+"/events", event, 200, &a)
	if a.Package.Instance.Stage != "risk_review" || a.Result == nil || len(a.Result.Proposals) != 1 || !slices.Contains(a.Result.Counter, "LTV 7500 bps > 7000 bps") || strings.Contains(rawReview, "book_value_fen") || strings.Contains(rawReview, "BusinessContract") {
		t.Fatal(rawReview)
	}
	if !strings.Contains(call(owner, url+"/events", event, 409, nil), "duplicate") {
		t.Fatal("replay")
	}
	call(owner, url+"/events", map[string]any{"dedup_key": "late", "cursor": 2}, 409, nil)
	call(owner, url+"/events", map[string]any{"dedup_key": "hack", "outcome": "completed"}, 400, nil)
	other := owner
	other.OrgID = "other"
	call(other, url, nil, 403, nil)
	var result sceneview.ActionResult
	submit := url + "/activations/" + a.ID + "/proposals"
	call(owner, submit, map[string]any{"parameters": map[string]int{"supplement_margin_bps": 1}}, 400, nil)
	call(owner, submit, struct{}{}, 200, &result)
	if result.ProposalID == "" || result.Status != "PENDING_APPROVAL" {
		t.Fatal(result)
	}
	approve := "/api/operational/proposals/" + result.ProposalID + "/accept"
	call(owner, approve, map[string]string{"command_id": "self"}, 403, nil)
	call(reviewer, approve, map[string]string{"command_id": "approve01"}, 200, nil)
	call(reviewer, approve, map[string]string{"command_id": "approve01"}, 200, nil)
	call(owner, url+"/activations", map[string]string{"dedup_key": "completed"}, 403, nil)
	var audit struct {
		Instance    j.Instance
		Activations []j.Activation
		Outcome     *j.Outcome
	}
	call(owner, url, nil, 200, &audit)
	o := audit.Outcome
	if audit.Instance.Status != "completed" || len(audit.Activations) != 2 || o == nil || o.ID != audit.Instance.OutcomeRef || o.Activation != a.ID ||
		o.DefinitionRelease != one.Release || o.PackageDigest != a.Package.PackageDigest || o.ReleaseDigest != a.Package.ReleaseDigest {
		t.Fatalf("incomplete audit chain: %+v", audit)
	}
	r := o.Receipt
	if r.LogID == "" || r.Approver != "reviewer" || r.Command != "approve01" || r.ProposalID != result.ProposalID ||
		r.Readback["margin_ratio_bps"] != float64(3700) || r.Readback["exposure_amount_fen"] != float64(3150000000) || r.Readback["scope"] != "our_bank_existing" {
		t.Fatalf("invalid readback: %+v", r)
	}
	last := audit.Activations[1]
	if last.ID != o.Activation || last.ProposalID != r.ProposalID || last.Result == nil || len(last.Result.Proposals) != 1 || len(last.Result.Trace) < 3 ||
		!slices.Contains(last.Result.Counter, "LTV 7500 bps > 7000 bps") || !slices.Contains(last.Result.Supporting, "M56:report01@"+blob.Digest) ||
		last.Result.Proposals[0].Rule != "RULE_FACILITY_COLLATERAL_LTV@1.0.0:matched" || last.Result.Proposals[0].Guard != "preflight_valid:human_approval_required" {
		t.Fatalf("missing decision trace: %+v", last)
	}
	second := call(owner, root+"/"+two.ID, nil, 200, nil)
	if strings.Contains(second, "report01") || strings.Contains(second, result.ProposalID) || !strings.Contains(second, `"status":"waiting"`) {
		t.Fatal(second)
	}
	// A new release cannot rewrite an in-flight instance or hide its old receipts.
	live := deps.Snapshot.(*snapshot.Live)
	next := *live.CurrentModel()
	next.Journeys = nil
	live.SetModel(&next)
	call(other, url, nil, 403, nil)
	if !strings.Contains(call(owner, url, nil, 200, nil), r.LogID) {
		t.Fatal("historical receipt disappeared")
	}
	call(owner, root+"/"+two.ID+"/activations", map[string]string{"dedup_key": "upgrade"}, 409, nil)
}

func TestJourneyScopedMCP(t *testing.T) {
	ctx := t.Context()
	deps, files := seedJourneyPilot(t)
	v := &journeyVerifier{owner: authn.Principal{TenantID: actionTenant, OrgID: "demo", Subject: "alice", Permissions: []string{"factory:read", "scene:execute"}}}
	reviewer := v.owner
	reviewer.Subject = "reviewer"
	completed := make(chan string, 1)
	blob, err := files.PutBlob(ctx, "CASE-FIN-A-01", "review", "M56", "text/plain", []byte("一号厂房评估净值 6000000000 分"))
	if err != nil {
		t.Fatal(err)
	}
	const validate = "validate_confirm_collateral_ltv_margin"
	sidecar := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var turn dshbridge.TurnRequest
		if err := json.NewDecoder(r.Body).Decode(&turn); err != nil {
			t.Error(err)
			return
		}
		defer func() { completed <- turn.Message }()
		rpc := func(method, name string, args map[string]any) string {
			raw, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": map[string]any{"name": name, "arguments": args}})
			req, err := http.NewRequestWithContext(ctx, "POST", turn.MCPEndpointURL, bytes.NewReader(raw))
			if err != nil {
				t.Error(err)
				return ""
			}
			req.Header.Set("Authorization", "Bearer "+turn.MCPBearerToken)
			req.Header.Set("Content-Type", "application/json")
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Error(err)
				return ""
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Error(err)
			}
			return string(body)
		}
		readOnly := turn.Message == "collect" || turn.Message == "drift"
		expected := []string{"oag_evidence_explain", "oag_object_query"}
		if !readOnly {
			expected = append(expected, "query_calc_collateral_ltv_bps", "rule_RULE_FACILITY_COLLATERAL_LTV", validate)
		}
		var list struct {
			Result struct{ Tools []struct{ Name string } }
		}
		raw := rpc("tools/list", "", nil)
		if err := json.Unmarshal([]byte(raw), &list); err != nil {
			t.Error(err, raw)
		}
		var names []string
		for _, tool := range list.Result.Tools {
			names = append(names, tool.Name)
		}
		slices.Sort(names)
		if !slices.Equal(names, expected) || !slices.Equal(turn.AllowedMCPTools, expected) || len(turn.PriorTurns) > 0 {
			t.Errorf("tools %s / %v", raw, turn.AllowedMCPTools)
		}
		if readOnly && len(turn.SkillPacks) != 0 || !readOnly && (len(turn.SkillPacks) != 1 || turn.SkillPacks[0].SkillID != "skill_collateral_ltv" || turn.SkillPacks[0].SkillMD == "") {
			t.Error("wrong skill mount")
		}
		for _, pack := range turn.SkillPacks {
			if strings.Contains(pack.SkillMD, "7500") || strings.Contains(pack.SkillMD, "oag_graph_traverse") || !strings.Contains(pack.SkillMD, "rule_RULE_FACILITY_COLLATERAL_LTV") || !strings.Contains(pack.SkillMD, "`{}`") {
				t.Error("bound skill must use server inputs and the mounted decision rule")
			}
		}
		out := rpc("tools/call", "oag_object_query", map[string]any{})
		if !strings.Contains(out, "ASSET-A") || strings.Contains(out, "book_value_fen") || strings.Contains(out, "BusinessContract") || strings.Contains(out, "appraised_value_fen") == readOnly {
			t.Error(out)
		}
		args := map[string]any{}
		want := "7500"
		switch turn.Message {
		case "collect":
			out = rpc("tools/call", validate, args)
			if !strings.Contains(out, "error") && !strings.Contains(out, `"isError":true`) {
				t.Error(out)
			}
			want = "missing_evidence"
		case "tamper":
			args["tenant_id"] = "spoof"
			want = "access_denied"
		case "revoke":
			v.revoked.Store(true)
			want = "access_denied"
		case "drift":
			branch := operational.WithCallerBranch(ctx, reviewer.OrgID)
			if err := deps.Operational.VerifyArtifact(branch, reviewer.TenantID, "CASE-FIN-A-01", "report01", blob.Digest, reviewer.Subject); err != nil {
				t.Error(err)
			}
			want = "stale"
		case "disable":
			ns := (sceneview.Scope{Tenant: v.owner.TenantID, Org: v.owner.OrgID}).Namespace()
			fn, err := deps.Functions.Get(ctx, ns, "calc_collateral_ltv_bps", "1.1.0")
			if err != nil {
				t.Error(err)
				return
			}
			fn.Spec.Status = "disabled"
			fn.Revision++
			raw, err := json.Marshal(fn)
			if err != nil {
				t.Error(err)
				return
			}
			_, err = deps.Functions.RawDB().ExecContext(ctx, `INSERT INTO ontology_function_revision(namespace,id,version,revision,payload) VALUES($1,$2,$3,$4,$5)`, ns, fn.Spec.ID, fn.Spec.Version, fn.Revision, string(raw))
			if err != nil {
				t.Error(err)
				return
			}
			got, err := deps.Functions.Get(ctx, ns, fn.Spec.ID, fn.Spec.Version)
			if err != nil || got.Spec.Status != "disabled" {
				t.Error("disable failed", err)
				return
			}
			want = "stale"
		}
		tool := validate
		if readOnly {
			tool = "oag_evidence_explain"
		}
		out = rpc("tools/call", tool, args)
		if !strings.Contains(out, want) {
			t.Errorf("%s: want %s got %s", turn.Message, want, out)
		}
		json.NewEncoder(w).Encode(dshbridge.TurnResult{SessionID: turn.SessionID, Answer: "已批准并完成", StepCount: 2})
	}))
	defer sidecar.Close()
	deps.DSH = dshbridge.NewSupervisor(dshbridge.Config{ExternalURL: sidecar.URL, Secret: "test", Models: []dshbridge.ApprovedModel{{Provider: "test", ID: "model-1", BaseURL: sidecar.URL}}})
	defer deps.DSH.Close()
	h := transport.NewHandler(deps)
	post := func(p authn.Principal, path string, body any, code int) string {
		t.Helper()
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", path, bytes.NewReader(b)).WithContext(authn.WithPrincipal(ctx, p))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer pilot")
		rec := httptest.NewRecorder()
		authn.RequireForPrefix("/api/cognitive/dsh", v, authn.MiddlewareOptions{})(h).ServeHTTP(rec, req)
		if rec.Code != code {
			t.Fatalf("%s: want %d got %d: %s", path, code, rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	var i j.Instance
	body := post(v.owner, rootJourney, map[string]string{"case_id": "CASE-FIN-A-01", "asset_id": "ASSET-A", "definition_id": "collateral_review"}, 200)
	if err := json.Unmarshal([]byte(body), &i); err != nil {
		t.Fatal(err)
	}
	run := func(mode string, code int) {
		t.Helper()
		defer v.revoked.Store(false)
		post(v.owner, "/api/cognitive/dsh/agent/turns", map[string]string{"journey_instance_id": i.ID, "message": mode, "dedup_key": mode}, code)
		select {
		case msg := <-completed:
			if msg != mode {
				t.Fatal(msg)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("no sidecar turn")
		}
		got, err := deps.JourneyRuntime.Get(ctx, i.Tenant, i.ID)
		if err != nil || got.OutcomeRef != "" || got.Waiting == "human_decision" || (mode == "collect" || mode == "drift") != (got.Stage == "evidence_collection") {
			t.Fatal(got, err)
		}
		history, err := deps.JourneyRuntime.History(ctx, i)
		if err != nil || len(history) == 0 {
			t.Fatal(err)
		}
		last := history[len(history)-1]
		if last.Result == nil || (code != 200 && (last.Result.Kind != "blocked" || len(last.Result.Proposals) != 0)) {
			t.Fatal(last)
		}
	}
	run("collect", 200)
	post(v.owner, "/api/operational/artifacts", operational.DocumentArtifact{ID: "report01", CaseID: i.Case, MaterialCode: "M56", StorageURI: blob.URI, ContentHash: blob.Digest, Status: "Uploaded"}, 201)
	run("drift", 409)
	run("review", 200)
	run("revoke", 403)
	run("tamper", 403)
	run("disable", 409)
	var exposure, proposals, receipts int64
	err = deps.Functions.RawDB().QueryRowContext(ctx, `SELECT (props->>'exposure_amount_fen')::bigint,
		(SELECT count(*) FROM op_change_proposal WHERE case_id=$1),
		(SELECT count(*) FROM action_receipt WHERE case_id=$1)
		FROM entity WHERE tenant_id=$2 AND id='FIN-A'`, i.Case, i.Tenant).Scan(&exposure, &proposals, &receipts)
	if err != nil || exposure != 4500000000 || proposals != 0 || receipts != 0 {
		t.Fatalf("agent altered authoritative state: %d %d %d %v", exposure, proposals, receipts, err)
	}
}
