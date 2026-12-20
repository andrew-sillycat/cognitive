package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/operational"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlite"
)

func checkTwoCases(t *testing.T, h http.Handler, send func(authn.Principal, string, any, string, int, any) string, user, admin authn.Principal, record, action, requests, pin string, input sceneview.ActionInput, secondFacility bool) {
	t.Helper()
	const cases = "/api/operational/cases"
	const a = cases + "/DD-A"
	const b = cases + "/DD-B"
	manager, reviewer := admin, user
	manager.Subject = "manager"
	reviewer.Subject = "reviewer"
	facilityB := "FIN-A"
	wantChoices := 2
	if secondFacility {
		facilityB = "FIN-B"
		wantChoices = 1
	}
	actionB := strings.Replace(action, "FIN-A", facilityB, 1)
	for _, id := range []string{"DD-A", "DD-B"} {
		subject := "FIN-A"
		if id == "DD-B" {
			subject = facilityB
		}
		send(user, cases, operational.DDCase{ID: id, SubjectEntityID: subject, Title: id + " 一号厂房尽调"}, "", 201, nil)
		send(manager, cases+"/"+id+"/reviewer", map[string]string{"reviewer_actor_id": reviewer.Subject}, "", 200, nil)
		send(user, cases+"/"+id+"/status", map[string]string{"status": schema.CaseStatusInReview}, "", 200, nil)
	}
	var detail sceneview.Detail
	send(user, record+pin, nil, "", 200, &detail)
	if detail.Record.Cases == nil || len(*detail.Record.Cases) != wantChoices || len(detail.Linked["collateral"].Records) != 1 || detail.Linked["collateral"].Records[0].ID != "ASSET-A" {
		t.Fatalf("missing shared collateral or case selection: %+v", detail.Record.Cases)
	}
	dossier := func(path string) operational.CaseDossier {
		var d operational.CaseDossier
		send(user, path+"/dossier", nil, "", 200, &d)
		return d
	}
	if secondFacility {
		var second sceneview.Detail
		send(user, strings.Replace(record, "FIN-A", facilityB, 1)+pin, nil, "", 200, &second)
		if second.Record.Cases == nil || len(*second.Record.Cases) != 1 || (*second.Record.Cases)[0].ID != "DD-B" || second.Linked["collateral"].Count != 1 || second.Linked["collateral"].Records[0].ID != "ASSET-A" {
			t.Fatal("second application did not resolve its own case and shared collateral")
		}
		invalid := input
		invalid.CaseID = "DD-B"
		send(user, action+"validate"+pin, invalid, "", 404, nil)
	}
	initialB := dossier(b)
	send(user, "/api/operational/proposals", operational.ChangeProposal{ID: "bypass", CaseID: "DD-A", TargetKind: "entity", TargetType: "CreditFacility", TargetEntityID: "FIN-A", PatchProps: map[string]any{"scope": "our_bank_existing"}}, "", 403, nil)
	validate := func(id string) sceneview.ActionInput {
		in := input
		in.CaseID = id
		var out sceneview.ActionResult
		endpoint := action
		if id == "DD-B" {
			endpoint = actionB
		}
		send(user, endpoint+"validate"+pin, in, "", 200, &out)
		if !out.Valid || out.CaseID != id || len(out.RuleRuns) != 1 || !out.RuleRuns[0].Matched || out.PreflightToken == "" {
			t.Fatalf("bad validation %+v", out)
		}
		in.PreflightToken = out.PreflightToken
		return in
	}
	send(user, action+"validate"+pin, input, "", 422, nil)
	in := validate("DD-A")
	other := user
	other.Subject = "bob"
	send(other, action+"validate"+pin, in, "", 404, nil)
	other = user
	other.OrgID = "another"
	send(other, action+"validate"+pin, in, "", 404, nil)
	send(admin, action+"apply"+pin, in, "op-a", 403, nil)
	swapped := in
	swapped.CaseID = "DD-B"
	send(user, action+"apply"+pin, swapped, "op-a", 409, nil)
	// Race the same operation via two independent HTTP requests to the real handler.
	race := func(actor authn.Principal, path, key string, body any) []*httptest.ResponseRecorder {
		raw, e := json.Marshal(body)
		if e != nil {
			t.Fatal(e)
		}
		done := make(chan *httptest.ResponseRecorder, 2)
		for range 2 {
			go func() {
				req := httptest.NewRequest("POST", path, bytes.NewReader(raw))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", key)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, req.WithContext(authn.WithPrincipal(t.Context(), actor)))
				done <- w
			}()
		}
		return []*httptest.ResponseRecorder{<-done, <-done}
	}
	var saved sceneview.ActionResult
	for _, w := range race(user, "/api/cognitive/scene-views"+action+"apply"+pin, "op-a", in) {
		var out sceneview.ActionResult
		if w.Code != 202 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.ProposalID == "" || out.CaseID != "DD-A" || saved.ProposalID != "" && saved.ProposalID != out.ProposalID {
			t.Fatalf("race %d %.400s", w.Code, w.Body)
		}
		saved = out
	}
	send(user, action+"apply"+pin, in, "op-a", 202, nil)
	send(user, action+"apply"+pin, in, "op-dup", 409, nil)
	send(user, actionB+"apply"+pin, validate("DD-B"), "op-a", 409, nil)
	send(admin, requests+"op-a"+pin, nil, "", 403, nil)
	send(user, requests+"op-a"+pin, nil, "", 200, nil)
	var all struct {
		Total int `json:"total"`
	}
	send(user, cases, nil, "", 200, &all)
	if current := dossier(a); all.Total != 2 || len(current.Proposals) != 1 || current.Proposals[0].ID != saved.ProposalID || !reflect.DeepEqual(initialB, dossier(b)) {
		t.Fatal("wrong case or duplicate proposal")
	}
	t.Logf("ASSET-A: FIN-A/DD-A one proposal. %s/DD-B unchanged. Duplicate, swapped case and revoked access checked.", facilityB)
	send(reviewer, "/api/operational/proposals/"+saved.ProposalID+"/reject", map[string]string{"note": "待核验原件"}, "", 200, nil)
	stale := validate("DD-A")
	send(user, a+"/status", map[string]string{"status": schema.CaseStatusMitigating}, "", 200, nil)
	send(user, action+"apply"+pin, stale, "op-stale", 409, nil)
	// Register a file with the actual SHA-256 of the bytes written in the isolated run.
	path := filepath.Join(t.TempDir(), "M78.txt")
	if e := os.WriteFile(path, []byte("隔离验收材料 DD-A 一号厂房承租人声明，非真实客户文件"), 0600); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(data))
	const artifacts = "/api/operational/artifacts"
	var uploaded operational.DocumentArtifact
	send(user, artifacts, operational.DocumentArtifact{ID: "receipt-a", CaseID: "DD-A", MaterialCode: "M78", StorageURI: "file://" + path, ContentHash: hash, Status: schema.ArtifactStatusValid, Metadata: map[string]string{"verified_by": "reviewer"}}, "", 201, &uploaded)
	if uploaded.Status != schema.ArtifactStatusUploaded || uploaded.Metadata["verified_by"] != "" || dossier(a).SealReadiness.Ready {
		t.Fatal("self-certification accepted")
	}
	if s := send(reviewer, a+"/seal", map[string]string{}, "", 409, nil); !strings.Contains(s, "M78") {
		t.Fatalf("unexpected blocker %s", s)
	}
	verify := func(actor authn.Principal, id, digest string, status int) {
		send(actor, artifacts+"/receipt-a/verify", map[string]string{"case_id": id, "content_hash": digest}, "", status, nil)
	}
	revoked := reviewer
	revoked.Permissions = nil
	verify(revoked, "DD-A", hash, 403)
	verify(user, "DD-A", hash, 403)
	verify(reviewer, "DD-B", hash, 422)
	verify(reviewer, "DD-A", hash+"0", 422)
	verify(reviewer, "DD-A", hash, 204)
	if !dossier(a).SealReadiness.Ready {
		t.Fatal("verified case blocked")
	}
	send(revoked, a+"/seal", map[string]string{}, "", 403, nil)
	wins := 0
	for _, r := range race(reviewer, a+"/seal", "", map[string]string{}) {
		if r.Code == 200 {
			wins++
		} else if r.Code != 409 {
			t.Fatalf("seal %d %s", r.Code, r.Body)
		}
	}
	send(reviewer, b+"/seal", map[string]string{}, "", 409, nil)
	send(user, action+"validate"+pin, sceneview.ActionInput{CaseID: "DD-A", Parameters: input.Parameters}, "", 409, nil)
	var final sceneview.ActionResult
	send(user, action+"apply"+pin, in, "op-a", 200, &final)
	if final.Status != "REJECTED" || final.ProposalID != saved.ProposalID {
		t.Fatal("replay after sealing lost the original adjudication")
	}
	if wins != 1 || dossier(a).Case.SealedSnapshotDigest == "" || !reflect.DeepEqual(initialB, dossier(b)) {
		t.Fatal("seal race or DD-B changed")
	}
	t.Log("M78 uploaded: seal rejected; independent verification: one concurrent seal won; DD-B remains unsealed.")
}

// Optional external-tool drill. The SQLite file is open and contains real
// requests and adjudications. Restore only into new test-owned directories.
func checkBatchRestore(t *testing.T, dir string) {
	ctx := t.Context()
	var manifest []byte
	for i := range 2 {
		root := filepath.Join(t.TempDir(), "inventory")
		cmd := exec.CommandContext(ctx, "python3", "scripts/case_inventory.py", "--db", filepath.Join(dir, "demo.sqlite"), "--model", filepath.Join(dir, "ontology.yaml"), "--out", root)
		cmd.Dir = "../.."
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("restore: %s %v", out, err)
		}
		t.Log(string(out))
		current, err := os.ReadFile(filepath.Join(root, "inventory.json"))
		if err != nil || i > 0 && !bytes.Equal(current, manifest) {
			t.Fatalf("inventory changed on repeat: %v", err)
		}
		manifest = current
		m, err := loader.LoadYAML(filepath.Join(root, "restore", "0", "ontology.yaml"))
		if err != nil || len(m.Journeys) != 2 || m.Operational == nil || !reflect.DeepEqual(m.Operational.CasePolicy.RequiredMaterials, []string{"M78"}) {
			t.Fatalf("restored ontology: %v", err)
		}
		db, err := sqlite.Open(ctx, filepath.Join(root, "restore", "ledger.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		coord := operational.NewCoordinator(snapshot.NewLive(m), operational.NewSQLStore(db), nil)
		a, err := coord.GetCaseDossier(ctx, "synthetic-credit", "demo", "DD-A")
		if err != nil || a.Case.SealedSnapshotDigest == "" || len(a.Proposals) != 1 || len(a.Artifacts) != 1 || a.Artifacts[0].Metadata["verified_by"] != "reviewer" {
			t.Fatalf("restored DD-A: %v", err)
		}
		b, err := coord.GetCaseDossier(ctx, "synthetic-credit", "demo", "DD-B")
		if err != nil || b.Case.Status != schema.CaseStatusInReview || len(b.Proposals) != 0 || len(b.Artifacts) != 0 || b.SealReadiness.Ready {
			t.Fatalf("restored DD-B: %v", err)
		}
		var count int
		err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM scene_view_action_request WHERE scoped_key='op-a'`).Scan(&count)
		if err != nil || count != 1 {
			t.Fatalf("restored receipt: %v (%d)", err, count)
		}
	}
}
