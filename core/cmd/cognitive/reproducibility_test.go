package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"net/http/httptest"

	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

// TestSealedCaseHistoricalReplayAcrossModelAndRuleUpgrade enforces INV-11 & RT.09:
// after sealing a due-diligence case under model v2.1.1 and rule 1.0.0 (7000 bps LTV gate),
// GET /api/operational/cases/DD-A/sealed-report automatically recovers pre/post rule inputs,
// five-anchor evidence, and derivations from the sealed ledger (zero caller-supplied inputs)
// and reconstructs a bit-for-bit identical SealedCaseReport + ReportDigest even after
// upgrading the rule to 2.0.0 (5000 bps gate), hot-swapping OntologyModel to v3.0.0 (M99 required),
// and mutating live entities in the database.
func TestSealedCaseHistoricalReplayAcrossModelAndRuleUpgrade(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit", "-case-pilot", "-second-facility")
	cmd.Dir = "../.."
	dsn := testsupabase.DSN(t, "repro_upgrade")
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "COGNITIVE_FIXTURE_DB_URL="+dsn)
	cmd.Stderr = os.Stderr
	rawDir, err := cmd.Output()
	must(err)
	fixtureDir := strings.TrimSpace(string(rawDir))

	modelV2, err := loader.LoadYAML(filepath.Join(fixtureDir, "ontology.yaml"))
	must(err)
	originalModelVersion := modelV2.Version
	snap := snapshot.NewLive(modelV2)

	db, err := supabase.Open(ctx, dsn)
	must(err)
	defer db.Close()

	regStore := supabase.NewRegistryStore(db)
	artifactDir := t.TempDir()
	files, err := pipeline.NewFilePipelineArtifactStore(artifactDir)
	must(err)
	fnSvc, err := functions.NewService(ctx, db, snap)
	must(err)
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	logicRT := &logicruntime.Runtime{Store: rules}
	views, err := sceneview.New(ctx, db, snap)
	must(err)
	applier := gateway.NewGatewayProposalApplier(gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(regStore)))
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), applier)
	handler := transport.NewHandler(transport.Deps{
		PilotTenant:     actionTenant,
		Snapshot:        snap,
		SceneViews:      views,
		Functions:       fnSvc,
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
		var payload []byte
		if body != nil {
			payload, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(payload)).WithContext(authn.WithPrincipal(ctx, actor))
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	send := func(actor authn.Principal, method, path, key string, body any, want int, out any) {
		t.Helper()
		res := call(actor, method, path, key, body)
		if res.Code != want {
			t.Fatalf("%s %s expected %d, got %d: %.600s", method, path, want, res.Code, res.Body.String())
		}
		if out != nil {
			must(json.Unmarshal(res.Body.Bytes(), out))
		}
	}

	// 1. Open DD-A (to be sealed under v2.1.1 + rule 1.0.0) and DD-B (remains open across upgrade).
	for _, suffix := range []string{"A", "B"} {
		cid := "DD-" + suffix
		send(owner, "POST", "/api/operational/cases", "", operational.DDCase{ID: cid, SubjectEntityID: "FIN-" + suffix, Title: cid}, 201, nil)
		send(manager, "POST", "/api/operational/cases/"+cid+"/reviewer", "", map[string]string{"reviewer_actor_id": reviewer.Subject}, 200, nil)
		send(owner, "POST", "/api/operational/cases/"+cid+"/status", "", map[string]string{"status": schema.CaseStatusInReview}, 200, nil)
	}

	const m41Quote = "案卷 DD-A 授信 FIN-A 核定敞口 3150000000 分，保证金比例 3700 基点"
	for _, doc := range []struct{ code, text string }{
		{"M78", "一号厂房租赁破租承诺函"},
		{"M41", m41Quote},
	} {
		blob, err := files.PutBlob(ctx, "DD-A", "review", doc.code, "text/plain", []byte(doc.text))
		must(err)
		send(owner, "POST", "/api/operational/artifacts", "", operational.DocumentArtifact{
			ID: doc.code, CaseID: "DD-A", MaterialCode: doc.code, StorageURI: blob.URI, ContentHash: blob.Digest, Status: schema.ArtifactStatusUploaded,
		}, 201, nil)
		send(reviewer, "POST", "/api/operational/artifacts/"+doc.code+"/verify", "", map[string]string{"case_id": "DD-A", "content_hash": blob.Digest}, 204, nil)
	}

	// 2. Execute preflight + human apply + reviewer accept + seal under v2.1.1 & rule 1.0.0 (LTV threshold > 7000 bps).
	var catV2 sceneview.Catalog
	send(owner, "GET", "/api/cognitive/scene-views", "", nil, 200, &catV2)
	pinV2 := "?base=" + catV2.Base + "&revision=1"
	actionPath := "/api/cognitive/scene-views/credit-facility-review/records/FIN-A/actions/confirm_collateral_ltv_margin/"

	in := sceneview.ActionInput{
		CaseID:     "DD-A",
		Parameters: map[string]any{"supplement_margin_bps": 3700, "adjusted_exposure_fen": 3150000000},
	}
	var preflight sceneview.ActionResult
	send(owner, "POST", actionPath+"validate"+pinV2, "", in, 200, &preflight)
	in.PreflightToken = preflight.PreflightToken

	var applied sceneview.ActionResult
	send(owner, "POST", actionPath+"apply"+pinV2, "propose-dd-a", in, 202, &applied)

	acceptPath := "/api/operational/proposals/" + applied.ProposalID + "/accept"
	acceptNote := map[string]string{"note": "按 1.0.0 规则核定通过"}
	firstAccept := call(reviewer, "POST", acceptPath, "approve-dd-a", acceptNote)
	if firstAccept.Code != 200 {
		t.Fatalf("accept DD-A failed: %d %s", firstAccept.Code, firstAccept.Body.String())
	}

	// Seal DD-A and capture BOTH the dossier and the automatically reconstructed SealedCaseReport!
	send(reviewer, "POST", "/api/operational/cases/DD-A/seal", "", map[string]string{}, 200, nil)
	var dossierAtSeal operational.CaseDossier
	send(owner, "GET", "/api/operational/cases/DD-A/dossier", "", nil, 200, &dossierAtSeal)

	var reportAtSeal transport.SealedCaseReportResponse
	send(owner, "GET", "/api/operational/cases/DD-A/sealed-report", "", nil, 200, &reportAtSeal)
	if !reportAtSeal.SealVerified || !strings.HasPrefix(reportAtSeal.ReportDigest, "sha256:") ||
		reportAtSeal.Report.SealedModelVersion != originalModelVersion ||
		len(reportAtSeal.Report.Actions) != 1 ||
		!reportAtSeal.Report.Actions[0].HistoricalBeforeMatched ||
		reportAtSeal.Report.Actions[0].HistoricalAfterMatched {
		t.Fatalf("unexpected sealed report at seal time: %+v", reportAtSeal)
	}
	for _, art := range reportAtSeal.Report.Artifacts {
		if !art.ReadbackVerified {
			t.Fatalf("expected artifact %s blob readback verified, got %+v", art.ArtifactID, art)
		}
	}

	// 3. UPGRADE PHASE:
	// (a) Upgrade RULE_FACILITY_COLLATERAL_LTV to 2.0.0 tightening risk threshold from > 7000 bps to > 5000 bps!
	space := (sceneview.Scope{Tenant: actionTenant, Org: "demo"}).Namespace()
	const ruleID = "RULE_FACILITY_COLLATERAL_LTV"
	activeRuleV1, err := rules.GetActive(ctx, space, ruleID)
	must(err)
	draft, err := rules.GetDraft(ctx, space, ruleID)
	must(err)
	draft.Implementation.Config = json.RawMessage(strings.ReplaceAll(string(draft.Implementation.Config), "7000", "5000"))
	draft, err = rules.SaveDraft(ctx, space, "architect", *draft)
	must(err)
	_, err = rules.SaveVersion(ctx, space, ruleID, "architect", "2.0.0", draft.Revision)
	must(err)
	_, err = logicRT.Activate(ctx, space, ruleID, "2.0.0", activeRuleV1.Revision)
	must(err)

	// (b) Upgrade and hot-swap active OntologyModel to major version 3.0.0 (adding new required material M99).
	modelV3, err := loader.LoadYAML(filepath.Join(fixtureDir, "ontology.yaml"))
	must(err)
	modelV3.Version = "3.0.0"
	modelV3.MaterialCatalog = append(modelV3.MaterialCatalog, schema.MaterialSpecDef{
		Code: "M99", Name: "3.0 新增穿透核查表", MaxAgeDays: 30,
	})
	modelV3.Operational.CasePolicy.RequiredMaterials = []string{"M78", "M99"}
	snap.SetModel(modelV3)

	// (c) Mutate live entities in registry (even ASSET-A / FIN-B for subsequent business) after DD-A was sealed!
	for _, eid := range []string{"ASSET-A", "FIN-B"} {
		ent, gErr := regStore.Get(ctx, eid)
		must(gErr)
		if eid == "ASSET-A" {
			ent.Props["appraised_value_fen"] = int64(3800000000)
		} else {
			ent.Props["exposure_amount_fen"] = int64(2900000000)
		}
		must(regStore.Put(ctx, ent))
	}

	// 4. AUTOMATIC ZERO-INPUT REPORT RECONSTRUCTION & DRIFT AUDIT (INV-11 & RT.09):
	// Call GET /api/operational/cases/DD-A/sealed-report with ZERO caller-supplied facts!
	var reportAfterUpgrade transport.SealedCaseReportResponse
	send(owner, "GET", "/api/operational/cases/DD-A/sealed-report", "", nil, 200, &reportAfterUpgrade)

	if reportAfterUpgrade.ReportDigest != reportAtSeal.ReportDigest || !reflect.DeepEqual(reportAfterUpgrade.Report, reportAtSeal.Report) {
		t.Fatalf("INV-11/RT.09 violation: reconstructed sealed report drifted after model 3.0.0 + rule 2.0.0 + live entity edits!\nbefore=%+v\nafter=%+v",
			reportAtSeal, reportAfterUpgrade)
	}
	if reportAfterUpgrade.EnvironmentDrift == nil ||
		!reportAfterUpgrade.EnvironmentDrift.ModelUpgraded ||
		reportAfterUpgrade.EnvironmentDrift.SealedModelVersion != originalModelVersion ||
		reportAfterUpgrade.EnvironmentDrift.ActiveModelVersion != "3.0.0" ||
		len(reportAfterUpgrade.EnvironmentDrift.RuleComparisons) != 1 {
		t.Fatalf("missing environment drift metadata: %+v", reportAfterUpgrade.EnvironmentDrift)
	}
	rc := reportAfterUpgrade.EnvironmentDrift.RuleComparisons[0]
	if rc.PinnedVersion != "1.0.0" || rc.ActiveVersion != "2.0.0" ||
		rc.HistoricalAfterMatched != false || rc.ActiveAfterMatched != true ||
		!rc.JudgmentChanged || len(rc.DefinitionDiffs) == 0 {
		t.Fatalf("expected structured rule comparison showing 1.0.0 (pass) vs 2.0.0 (breach), got %+v", rc)
	}

	// Historical idempotent accept receipt and dossier also remain byte-for-byte intact.
	var dossierAfterUpgrade operational.CaseDossier
	send(owner, "GET", "/api/operational/cases/DD-A/dossier", "", nil, 200, &dossierAfterUpgrade)
	if dossierAfterUpgrade.Case.SealedSnapshotDigest != dossierAtSeal.Case.SealedSnapshotDigest {
		t.Fatalf("sealed snapshot digest changed: %s vs %s", dossierAtSeal.Case.SealedSnapshotDigest, dossierAfterUpgrade.Case.SealedSnapshotDigest)
	}
	replayedHTTP := call(reviewer, "POST", acceptPath, "approve-dd-a", acceptNote)
	if replayedHTTP.Code != 200 || replayedHTTP.Body.String() != firstAccept.Body.String() {
		t.Fatalf("sealed receipt changed after upgrade: %d %s", replayedHTTP.Code, replayedHTTP.Body.String())
	}

	// Unsealed DD-B IS refused by /sealed-report (409) and governed by upgraded v3.0.0 policy (requires M99).
	send(owner, "GET", "/api/operational/cases/DD-B/sealed-report", "", nil, 409, nil)
	blob78B, err := files.PutBlob(ctx, "DD-B", "review", "M78-B", "text/plain", []byte("二号申请破租承诺函"))
	must(err)
	send(owner, "POST", "/api/operational/artifacts", "", operational.DocumentArtifact{
		ID: "M78-B", CaseID: "DD-B", MaterialCode: "M78", StorageURI: blob78B.URI, ContentHash: blob78B.Digest, Status: schema.ArtifactStatusUploaded,
	}, 201, nil)
	send(reviewer, "POST", "/api/operational/artifacts/M78-B/verify", "", map[string]string{"case_id": "DD-B", "content_hash": blob78B.Digest}, 204, nil)
	sealB := call(reviewer, "POST", "/api/operational/cases/DD-B/seal", "", map[string]string{})
	if sealB.Code != 409 || !strings.Contains(sealB.Body.String(), "M99") {
		t.Fatalf("expected unsealed DD-B under v3.0.0 to require M99, got %d %s", sealB.Code, sealB.Body.String())
	}
}

// TestSealedCaseUpgradeRejectsRetroactiveMutationAndTamper verifies the negative
// invariants of INV-11 & RT.09: immutable rule versions cannot be overwritten,
// sealed cases reject post-upgrade mutations/uploads/re-seals, cross-branch access
// to /sealed-report returns 403, tampered artifact blobs return 422 on /sealed-report,
// and out-of-band SQL row tampering is caught by SealedSnapshotDigest recomputation (422).
func TestSealedCaseUpgradeRejectsRetroactiveMutationAndTamper(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit", "-case-pilot")
	cmd.Dir = "../.."
	dsn := testsupabase.DSN(t, "repro_neg")
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "COGNITIVE_FIXTURE_DB_URL="+dsn)
	cmd.Stderr = os.Stderr
	rawDir, err := cmd.Output()
	must(err)
	fixtureDir := strings.TrimSpace(string(rawDir))

	modelV2, err := loader.LoadYAML(filepath.Join(fixtureDir, "ontology.yaml"))
	must(err)
	snap := snapshot.NewLive(modelV2)

	db, err := supabase.Open(ctx, dsn)
	must(err)
	defer db.Close()

	regStore := supabase.NewRegistryStore(db)
	artifactDir := t.TempDir()
	files, err := pipeline.NewFilePipelineArtifactStore(artifactDir)
	must(err)
	fnSvc, err := functions.NewService(ctx, db, snap)
	must(err)
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	views, err := sceneview.New(ctx, db, snap)
	must(err)
	applier := gateway.NewGatewayProposalApplier(gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(regStore)))
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), applier)
	handler := transport.NewHandler(transport.Deps{
		PilotTenant:     actionTenant,
		Snapshot:        snap,
		SceneViews:      views,
		Functions:       fnSvc,
		LogicAssets:     rules,
		LogicRuntime:    &logicruntime.Runtime{Store: rules},
		Operational:     ops,
		ActionArtifacts: files,
	})

	owner := authn.Principal{TenantID: actionTenant, OrgID: "demo", Subject: "alice", Permissions: []string{"factory:read", "scene:execute"}}
	manager, reviewer := owner, owner
	manager.Subject, manager.Roles, manager.Permissions = "manager", []string{"ROLE_ADMIN"}, []string{"factory:read", "factory:write"}
	reviewer.Subject = "reviewer"
	otherBranch := owner
	otherBranch.OrgID = "other-branch"

	call := func(actor authn.Principal, method, path string, body any) *httptest.ResponseRecorder {
		var payload []byte
		if body != nil {
			payload, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(payload)).WithContext(authn.WithPrincipal(ctx, actor))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	if r := call(owner, "POST", "/api/operational/cases", operational.DDCase{ID: "DD-A", SubjectEntityID: "FIN-A", Title: "DD-A"}); r.Code != 201 {
		t.Fatalf("create case: %d %s", r.Code, r.Body.String())
	}
	if r := call(manager, "POST", "/api/operational/cases/DD-A/reviewer", map[string]string{"reviewer_actor_id": reviewer.Subject}); r.Code != 200 {
		t.Fatalf("assign reviewer: %d %s", r.Code, r.Body.String())
	}
	if r := call(owner, "POST", "/api/operational/cases/DD-A/status", map[string]string{"status": schema.CaseStatusInReview}); r.Code != 200 {
		t.Fatalf("status: %d %s", r.Code, r.Body.String())
	}
	const m78Text = "一号厂房租赁破租承诺函"
	blob78, err := files.PutBlob(ctx, "DD-A", "review", "M78", "text/plain", []byte(m78Text))
	must(err)
	if r := call(owner, "POST", "/api/operational/artifacts", operational.DocumentArtifact{
		ID: "M78", CaseID: "DD-A", MaterialCode: "M78", StorageURI: blob78.URI, ContentHash: blob78.Digest, Status: schema.ArtifactStatusUploaded,
	}); r.Code != 201 {
		t.Fatalf("upload M78: %d %s", r.Code, r.Body.String())
	}
	if r := call(reviewer, "POST", "/api/operational/artifacts/M78/verify", map[string]string{"case_id": "DD-A", "content_hash": blob78.Digest}); r.Code != 204 {
		t.Fatalf("verify M78: %d %s", r.Code, r.Body.String())
	}

	var catV2 sceneview.Catalog
	must(json.Unmarshal(call(owner, "GET", "/api/cognitive/scene-views", nil).Body.Bytes(), &catV2))
	stalePinV2 := "?base=" + catV2.Base + "&revision=1"

	if r := call(reviewer, "POST", "/api/operational/cases/DD-A/seal", map[string]string{}); r.Code != 200 {
		t.Fatalf("seal DD-A: %d %s", r.Code, r.Body.String())
	}

	// Cross-branch read on /sealed-report must return 403 Forbidden.
	if r := call(otherBranch, "GET", "/api/operational/cases/DD-A/sealed-report", nil); r.Code != 403 {
		t.Fatalf("expected 403 on cross-branch sealed-report read, got %d", r.Code)
	}

	// 1. Overwriting immutable rule version 1.0.0 must be rejected with ErrConflict.
	space := (sceneview.Scope{Tenant: actionTenant, Org: "demo"}).Namespace()
	draft, err := rules.GetDraft(ctx, space, "RULE_FACILITY_COLLATERAL_LTV")
	must(err)
	if _, err := rules.SaveVersion(ctx, space, draft.ID, "attacker", "1.0.0", draft.Revision); !errors.Is(err, logicassets.ErrConflict) {
		t.Fatalf("immutable rule version 1.0.0 was overwritten: %v", err)
	}

	// 2. Upgrade model to 3.0.0 -> stale ?base=<v2_digest> pin on scene-views must fail with 409 Conflict.
	modelV3, err := loader.LoadYAML(filepath.Join(fixtureDir, "ontology.yaml"))
	must(err)
	modelV3.Version = "3.0.0"
	snap.SetModel(modelV3)

	if r := call(owner, "GET", "/api/cognitive/scene-views/credit-facility-review/records/FIN-A"+stalePinV2, nil); r.Code != 409 {
		t.Fatalf("expected 409 on stale model base pin after 3.0.0 upgrade, got %d %s", r.Code, r.Body.String())
	}

	// 3. Sealed case DD-A must reject retroactive artifact upload, status change, and re-seal after upgrade.
	if r := call(owner, "POST", "/api/operational/artifacts", operational.DocumentArtifact{
		ID: "M78-LATE", CaseID: "DD-A", MaterialCode: "M78", StorageURI: blob78.URI, ContentHash: blob78.Digest, Status: schema.ArtifactStatusUploaded,
	}); r.Code != 409 {
		t.Fatalf("expected 409 uploading artifact to sealed case, got %d", r.Code)
	}
	if r := call(owner, "POST", "/api/operational/cases/DD-A/status", map[string]string{"status": schema.CaseStatusInReview}); r.Code != 409 {
		t.Fatalf("expected 409 reopening sealed case after model upgrade, got %d", r.Code)
	}
	if r := call(reviewer, "POST", "/api/operational/cases/DD-A/seal", map[string]string{}); r.Code != 409 {
		t.Fatalf("expected 409 re-sealing sealed case, got %d", r.Code)
	}

	// 4. Tampering with a single byte of the sealed M78 artifact blob on disk must make /sealed-report fail closed with 422!
	blobFile := filepath.Join(artifactDir, "DD-A", "review", "M78-"+strings.TrimPrefix(blob78.Digest, "sha256:")+".blob")
	must(os.WriteFile(blobFile, []byte("篡改后的破租承诺函"), 0600))
	if r := call(owner, "GET", "/api/operational/cases/DD-A/sealed-report", nil); r.Code != 422 {
		t.Fatalf("expected 422 from /sealed-report when artifact blob tampered on disk, got %d %s", r.Code, r.Body.String())
	}

	// Restore disk blob, verify /sealed-report succeeds (200), then tamper an SQL row out-of-band -> must fail closed with 422!
	must(os.WriteFile(blobFile, []byte(m78Text), 0600))
	if r := call(owner, "GET", "/api/operational/cases/DD-A/sealed-report", nil); r.Code != 200 {
		t.Fatalf("expected 200 after restoring authentic artifact blob, got %d %s", r.Code, r.Body.String())
	}
	_, err = db.ExecContext(ctx, `UPDATE op_dd_case SET title = '被库内越权篡改的标题' WHERE tenant_id = $1 AND id = 'DD-A'`, actionTenant)
	must(err)
	if r := call(owner, "GET", "/api/operational/cases/DD-A/sealed-report", nil); r.Code != 422 {
		t.Fatalf("expected 422 from /sealed-report when op_dd_case row tampered in SQL, got %d %s", r.Code, r.Body.String())
	}
}
