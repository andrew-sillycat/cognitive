package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	j "dintal.io/harvest/foundry/journeyruntime"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
)

type journeyFixture struct {
	t               *testing.T
	deps            transport.Deps
	files           *pipeline.FilePipelineArtifactStore
	owner, reviewer authn.Principal
	instance        j.Instance
	url             string
}

func newJourneyFixture(t *testing.T) *journeyFixture {
	t.Helper()
	f := &journeyFixture{t: t}
	f.deps, f.files = seedJourneyPilot(t)
	f.owner = authn.Principal{TenantID: actionTenant, OrgID: "demo", Subject: "alice", Permissions: []string{"factory:read", "scene:execute"}}
	f.reviewer = f.owner
	f.reviewer.Subject = "reviewer"
	f.call(f.owner, rootJourney, map[string]string{"case_id": "CASE-FIN-A-01", "asset_id": "ASSET-A", "definition_id": "collateral_review"}, 200, &f.instance)
	f.url = rootJourney + "/" + f.instance.ID
	return f
}

func (f *journeyFixture) call(p authn.Principal, path string, body any, want int, out any) {
	f.t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		f.t.Fatal(err)
	}
	method := "POST"
	if body == nil {
		method = "GET"
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(data)).WithContext(authn.WithPrincipal(f.t.Context(), p))
	r.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	transport.NewHandler(f.deps).ServeHTTP(rec, r)
	if rec.Code != want {
		f.t.Fatalf("%s: expected %d, got %d: %s", path, want, rec.Code, rec.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			f.t.Fatal(err)
		}
	}
}

func (f *journeyFixture) report(id string) operational.DocumentArtifact {
	f.t.Helper()
	blob, err := f.files.PutBlob(f.t.Context(), f.instance.Case, "review", id, "text/plain", []byte("M56 6000000000 "+id))
	if err != nil {
		f.t.Fatal(err)
	}
	art := operational.DocumentArtifact{ID: id, CaseID: f.instance.Case, MaterialCode: "M56", StorageURI: blob.URI, ContentHash: blob.Digest, Status: "Uploaded"}
	f.call(f.owner, "/api/operational/artifacts", art, 201, nil)
	f.call(f.reviewer, "/api/operational/artifacts/"+id+"/verify", map[string]string{"case_id": art.CaseID, "content_hash": blob.Digest}, 204, nil)
	return art
}

func TestJourneyOriginalCannotBeRelabelled(t *testing.T) {
	f := newJourneyFixture(t)
	art := f.report("original")
	original := art
	art.CaseID, art.ID = "CASE-FIN-A-02", "alias"
	f.call(f.owner, "/api/operational/artifacts", art, 422, nil)
	foreign := f.owner
	foreign.TenantID = "other"
	f.call(foreign, f.url, nil, 403, nil)
	f.call(foreign, "/api/operational/cases", operational.DDCase{ID: f.instance.Case, SubjectEntityID: "FIN-A", Title: "other", BranchOrgID: foreign.OrgID}, 201, nil)
	f.call(foreign, "/api/operational/artifacts", original, 422, nil)
	if d := f.read(); d.Instance != f.instance || len(d.Activations) != 0 {
		t.Fatal("unexpected activation", d.Instance)
	}
}

func (f *journeyFixture) fixtureSQL(query string, args ...any) {
	f.t.Helper()
	if _, err := f.deps.Functions.RawDB().ExecContext(f.t.Context(), query, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *journeyFixture) activate(key string, cursor int) j.Activation {
	f.t.Helper()
	var a j.Activation
	f.call(f.owner, f.url+"/events", map[string]any{"dedup_key": key, "cursor": cursor}, 200, &a)
	if a.Result == nil {
		f.t.Fatal("missing activation result")
	}
	return a
}

func (f *journeyFixture) submit(a j.Activation) string {
	f.t.Helper()
	var result sceneview.ActionResult
	f.call(f.owner, f.url+"/activations/"+a.ID+"/proposals", struct{}{}, 200, &result)
	if result.ProposalID == "" || result.Status != "PENDING_APPROVAL" {
		f.t.Fatal(result)
	}
	return "/api/operational/proposals/" + result.ProposalID
}

func TestJourneyExactThreshold(t *testing.T) {
	f := newJourneyFixture(t)
	f.report("report1")
	for k, tc := range []struct {
		name                string
		exposure, valuation int64
		match               bool
	}{
		{"below", 4199999999, 6000000000, false},
		{"equal", 4200000000, 6000000000, false},
		{"rounded", 4200240000, 6000000000, true},
		{"above", 1050000000000005, 1500000000000007, true},
	} {
		f.fixtureSQL(`UPDATE entity SET props=jsonb_set(props,'{exposure_amount_fen}',to_jsonb($1::bigint)) WHERE id='FIN-A' AND tenant_id=$2`, tc.exposure, f.instance.Tenant)
		f.fixtureSQL(`UPDATE entity SET props=jsonb_set(props,'{appraised_value_fen}',to_jsonb($1::bigint)) WHERE id='ASSET-A' AND tenant_id=$2`, tc.valuation, f.instance.Tenant)
		a := f.activate(tc.name, k+1)
		if (len(a.Result.Proposals) == 1) != tc.match || strings.Contains(strings.Join(a.Result.Counter, " "), "7000 bps > 7000 bps") {
			t.Errorf("%s: %+v", tc.name, a.Result)
		}
		if tc.name == "above" && len(a.Result.Proposals) == 1 {
			approve := f.submit(a) + "/accept"
			f.call(f.reviewer, approve, map[string]string{"command_id": "exact-threshold"}, 200, nil)
		}
	}
}

func TestJourneyRuleTraceResolves(t *testing.T) {
	f := newJourneyFixture(t)
	f.report("report1")
	a := f.activate("review", 1)
	for _, ref := range a.Result.Trace {
		if id, ok := strings.CutPrefix(ref, "rule_RULE_FACILITY_COLLATERAL_LTV@1.0.0:"); ok {
			ns := (sceneview.Scope{Tenant: f.instance.Tenant, Org: f.owner.OrgID}).Namespace()
			run, err := f.deps.LogicAssets.GetRun(t.Context(), ns, id)
			if err != nil || run == nil || run.Status != "completed" || run.Version != "1.0.0" {
				t.Fatalf("rule trace %s: %v, %v", ref, run, err)
			}
			return
		}
	}
	t.Fatal("missing rule trace")
}

func TestJourneyEvidenceReplacement(t *testing.T) {
	f := newJourneyFixture(t)
	f.report("old")
	f.fixtureSQL(`UPDATE op_document_artifact SET collected_at=now()-interval '31 days',expires_at=now()-interval '1 day' WHERE id='old'`)
	f.report("fresh")
	a := f.activate("replace", 1)
	refs := strings.Join(a.Result.Supporting, " ")
	if len(a.Result.Proposals) != 1 || !strings.Contains(refs, "M56:fresh@") || strings.Contains(refs, "M56:old@") {
		t.Errorf("replacement: %+v", a.Result)
	}
	f.report("another")
	a = f.activate("conflict", 2)
	if len(a.Result.Proposals) != 0 || !strings.Contains(strings.Join(a.Result.Uncertainties, " "), "M56:conflict") {
		t.Errorf("conflict: %+v", a.Result)
	}
}

type journeyDetail struct {
	Instance    j.Instance
	Activations []j.Activation
	Outcome     *j.Outcome
	CanActivate bool `json:"can_activate"`
}

func (f *journeyFixture) read() journeyDetail {
	f.t.Helper()
	var d journeyDetail
	f.call(f.owner, f.url, nil, 200, &d)
	return d
}

func TestJourneyRejectedDelivery(t *testing.T) {
	f := newJourneyFixture(t)
	f.report("report")
	path := f.submit(f.activate("collect", 3))
	f.call(f.reviewer, path+"/reject", map[string]string{"note": "return"}, 200, nil)
	d := f.read()
	if !d.CanActivate || d.Instance.Waiting != "" || len(d.Activations) != 1 {
		t.Errorf("rejection: %+v", d.Instance)
	}
	f.call(f.owner, f.url+"/events", map[string]any{"dedup_key": "old", "cursor": 2}, 409, nil)
	event := map[string]any{"dedup_key": "rejected", "cursor": 4}
	f.call(f.owner, f.url+"/events", event, 200, nil)
	before := f.read()
	f.call(f.owner, f.url+"/events", event, 409, nil)
	event["cursor"] = 5
	f.call(f.owner, f.url+"/events", event, 409, nil)
	after := f.read()
	if before.Instance.Cursor != 4 || before.Instance != after.Instance || len(before.Activations) != len(after.Activations) {
		t.Fatalf("replay: %+v -> %+v", before.Instance, after.Instance)
	}
}

func TestJourneyMissedRejection(t *testing.T) {
	f := newJourneyFixture(t)
	f.report("report")
	path := f.submit(f.activate("collect", 3))
	// Fail just the internal delivery after the reviewer has rejected the proposal.
	f.fixtureSQL(`ALTER TABLE journey_event ADD CONSTRAINT test_missed CHECK(origin!='decision')`)
	f.call(f.reviewer, path+"/reject", map[string]string{"note": "return"}, 202, nil)
	f.fixtureSQL(`ALTER TABLE journey_event DROP CONSTRAINT test_missed`)
	f.call(f.owner, f.url+"/events", map[string]any{"dedup_key": "late", "cursor": 2}, 409, nil)
	ev := map[string]any{"dedup_key": "reject", "cursor": 4}
	f.call(f.owner, f.url+"/events", ev, 200, nil)
	f.call(f.owner, f.url+"/events", ev, 409, nil)
	d := f.read()
	if !d.CanActivate || d.Instance.Cursor != 4 || d.Instance.Waiting != "" || len(d.Activations) != 1 {
		t.Fatal(d.Instance)
	}
}

func TestJourneyReceiptRecovery(t *testing.T) {
	for _, mode := range []string{"command", "event", "changed"} {
		t.Run(mode, func(t *testing.T) {
			f := newJourneyFixture(t)
			f.report("report")
			a := f.activate("collect", 3)
			path := f.submit(a) + "/accept"
			cmd := map[string]string{"command_id": "approve"}
			f.fixtureSQL(`ALTER TABLE journey_outcome ADD CONSTRAINT test_unavailable CHECK(false)`)
			f.call(f.reviewer, path, cmd, 202, nil)
			f.fixtureSQL(`ALTER TABLE journey_outcome DROP CONSTRAINT test_unavailable`)
			d := f.read()
			if d.Instance.Waiting != "completion_pending_sync" || d.CanActivate || d.Outcome != nil {
				t.Errorf("pending: %+v", d.Instance)
			}
			f.call(f.owner, f.url+"/activations", map[string]string{"dedup_key": "again"}, 409, nil)
			f.fixtureSQL(`UPDATE entity SET instance_rev=instance_rev+1 WHERE id='FIN-A' AND tenant_id=$1`, f.instance.Tenant)
			if mode == "changed" {
				f.fixtureSQL(`UPDATE entity SET props=jsonb_set(props,'{margin_ratio_bps}','3900') WHERE id='FIN-A' AND tenant_id=$1`, f.instance.Tenant)
				f.call(f.reviewer, path, cmd, 202, nil)
				if now := f.read(); now.Instance.Waiting != "completion_pending_sync" || now.Outcome != nil {
					t.Fatal(now.Instance)
				}
			} else {
				if mode == "event" {
					ev := map[string]any{"dedup_key": "done", "cursor": 4}
					f.call(f.owner, f.url+"/events", map[string]any{"dedup_key": "collect", "cursor": 4}, 409, nil)
					f.call(f.owner, f.url+"/events", map[string]any{"dedup_key": "late", "cursor": 2}, 409, nil)
					f.call(f.owner, f.url+"/events", ev, 200, nil)
					if now := f.read(); now.Instance.Cursor != 4 {
						t.Fatal(now.Instance)
					}
				}
				f.call(f.reviewer, path, cmd, 200, nil)
				now := f.read()
				if now.Outcome == nil || now.Outcome.Activation != a.ID || now.Outcome.Receipt.Command != "approve" || now.Instance.Status != "completed" || len(now.Activations) != 1 {
					t.Fatalf("recovered: %+v", now.Instance)
				}
				var rev int64
				if err := f.deps.Functions.RawDB().QueryRowContext(t.Context(), `SELECT instance_rev FROM entity WHERE id='FIN-A' AND tenant_id=$1`, f.instance.Tenant).Scan(&rev); err != nil || rev != now.Outcome.Receipt.Version+1 {
					t.Fatal("lost original receipt version", rev, err)
				}
			}
			var count int
			if err := f.deps.Functions.RawDB().QueryRowContext(t.Context(), `SELECT count(*) FROM action_receipt WHERE case_id=$1`, f.instance.Case).Scan(&count); err != nil || count != 1 {
				t.Fatal("receipts", count, err)
			}
		})
	}
}
