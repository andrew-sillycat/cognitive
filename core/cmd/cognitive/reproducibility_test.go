package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

// TestSealedCaseHistoricalReplayAcrossModelAndRuleUpgrade enforces INV-11:
// after sealing a due-diligence case under model v2.1.1 and rule 1.0.0 (7000 bps LTV gate),
// upgrading the rule to 2.0.0 (5000 bps gate), hot-swapping the active OntologyModel to
// v3.0.0 (requiring an extra M99 material), and mutating other live facts must never
// alter the sealed case's SealedSnapshotDigest, ActionReceipt, five-anchor evidence, or
// pinned historical rule replay, while structured comparison explains 1.0.0 vs 2.0.0.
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
	var m41Ref pipeline.ArtifactRef
	for _, doc := range []struct{ code, text string }{
		{"M78", "一号厂房租赁破租承诺函"},
		{"M41", m41Quote},
	} {
		blob, err := files.PutBlob(ctx, "DD-A", "review", doc.code, "text/plain", []byte(doc.text))
		must(err)
		if doc.code == "M41" {
			m41Ref = blob
		}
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
	var sealedReceiptBefore operational.ActionReceipt
	must(json.Unmarshal(firstAccept.Body.Bytes(), &sealedReceiptBefore))

	// Verify live scene view under v2.1.1 + rule 1.0.0 passes at 5250 bps (52.50% <= 70.00%).
	var detailBeforeUpgrade sceneview.Detail
	send(owner, "GET", "/api/cognitive/scene-views/credit-facility-review/records/FIN-A"+pinV2, "", nil, 200, &detailBeforeUpgrade)
	for _, chk := range detailBeforeUpgrade.CheckResults {
		if chk.State != "pass" || !strings.Contains(chk.Summary, "5250 bps / 52.50%") {
			t.Fatalf("expected pass at 5250 bps before rule upgrade, got %+v", chk)
		}
	}

	// Seal DD-A and capture the full immutable dossier snapshot before any upgrades.
	send(reviewer, "POST", "/api/operational/cases/DD-A/seal", "", map[string]string{}, 200, nil)
	var dossierAtSeal operational.CaseDossier
	send(owner, "GET", "/api/operational/cases/DD-A/dossier", "", nil, 200, &dossierAtSeal)
	if dossierAtSeal.Case.Status != schema.CaseStatusSealed || !strings.HasPrefix(dossierAtSeal.Case.SealedSnapshotDigest, "sha256:") {
		t.Fatalf("unexpected sealed dossier: %+v", dossierAtSeal.Case)
	}

	// 3. UPGRADE PHASE:
	// (a) Upgrade RULE_FACILITY_COLLATERAL_LTV to 2.0.0 tightening risk threshold from > 7000 bps to > 5000 bps!
	space := (sceneview.Scope{Tenant: actionTenant, Org: "demo"}).Namespace()
	const ruleID = "RULE_FACILITY_COLLATERAL_LTV"
	activeRuleV1, err := rules.GetActive(ctx, space, ruleID)
	must(err)
	if activeRuleV1.Version != "1.0.0" {
		t.Fatalf("expected initial rule version 1.0.0, got %s", activeRuleV1.Version)
	}
	v1Snap, err := rules.GetVersion(ctx, space, ruleID, "1.0.0")
	must(err)
	draft, err := rules.GetDraft(ctx, space, ruleID)
	must(err)
	tightenedCfg := strings.ReplaceAll(string(draft.Implementation.Config), "7000", "5000")
	draft.Implementation.Config = json.RawMessage(tightenedCfg)
	draft, err = rules.SaveDraft(ctx, space, "architect", *draft)
	must(err)
	v2Snap, err := rules.SaveVersion(ctx, space, ruleID, "architect", "2.0.0", draft.Revision)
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

	// (c) Mutate another live entity (FIN-B) after DD-A was sealed.
	finB, err := regStore.Get(ctx, "FIN-B")
	must(err)
	finB.Props["exposure_amount_fen"] = int64(2900000000)
	must(regStore.Put(ctx, finB))

	// 4. REPRODUCIBILITY & AUDIT REPLAY VERIFICATION (INV-11):
	// (a) Sealed DD-A dossier, SealedSnapshotDigest, AppliedVersion, and M78/M41 anchors are 100% preserved!
	var dossierAfterUpgrade operational.CaseDossier
	send(owner, "GET", "/api/operational/cases/DD-A/dossier", "", nil, 200, &dossierAfterUpgrade)
	if dossierAfterUpgrade.Case.SealedSnapshotDigest != dossierAtSeal.Case.SealedSnapshotDigest ||
		!reflect.DeepEqual(dossierAfterUpgrade.Proposals, dossierAtSeal.Proposals) ||
		!reflect.DeepEqual(dossierAfterUpgrade.Artifacts, dossierAtSeal.Artifacts) {
		t.Fatalf("INV-11 violation: model/rule upgrade mutated sealed DD-A dossier:\nbefore=%+v\nafter=%+v", dossierAtSeal, dossierAfterUpgrade)
	}

	// (b) Replaying the historical accept delivery returns the exact original receipt byte-for-byte.
	replayedHTTP := call(reviewer, "POST", acceptPath, "approve-dd-a", acceptNote)
	if replayedHTTP.Code != 200 || replayedHTTP.Body.String() != firstAccept.Body.String() {
		t.Fatalf("sealed receipt changed after upgrade: %d %s", replayedHTTP.Code, replayedHTTP.Body.String())
	}

	// (c) Read DD-A's formal action_log record, verify pinned model_version + derivation + five anchors,
	// and replay the exact pinned rule 1.0.0 via ReplayHistoricalVersion!
	var loggedModelVer, rawBasis, rawChanges string
	must(db.QueryRowContext(ctx,
		`SELECT model_version, decision_basis, atomic_changeset FROM action_log WHERE tenant_id=$1 AND case_id='DD-A' AND tx_seq=1`,
		actionTenant,
	).Scan(&loggedModelVer, &rawBasis, &rawChanges))
	if loggedModelVer != originalModelVersion {
		t.Fatalf("expected action_log pinned to model %s, got %s", originalModelVersion, loggedModelVer)
	}

	var basis struct {
		Base       string                      `json:"base"`
		Rule       sceneview.RuleRun           `json:"rule"`
		Evidence   operational.SourceAnchorRef `json:"evidence"`
		Derivation derivation.DerivationRecord `json:"derivation"`
	}
	must(json.Unmarshal([]byte(rawBasis), &basis))
	must(basis.Derivation.Validate())
	if basis.Derivation.ModelVersion != originalModelVersion || basis.Rule.ID != ruleID || basis.Rule.Version != "1.0.0" || !basis.Evidence.HasCompleteFiveAnchors() {
		t.Fatalf("incomplete pinned basis in action_log: %+v", basis)
	}

	// Verify original artifact bytes still match the recorded content hash.
	blobBytes, err := files.GetBlob(ctx, m41Ref)
	must(err)
	if string(blobBytes) != m41Quote || basis.Evidence.ContentHash != m41Ref.Digest {
		t.Fatalf("sealed artifact evidence drift: %q vs %q", string(blobBytes), m41Quote)
	}

	// Replay pre-mitigation (4,500万 -> 7500 bps > 7000 -> true) and post-mitigation (3,150万 -> 5250 bps <= 7000 -> false / pass)
	// against pinned historical rule 1.0.0 even though live active rule is now 2.0.0!
	preFacts := map[string]any{"exposure_amount_fen": int64(4500000000), "appraised_value_fen": int64(6000000000), "lien_rank": int64(1)}
	postFacts := map[string]any{"exposure_amount_fen": int64(3150000000), "appraised_value_fen": int64(6000000000), "lien_rank": int64(1)}

	histPre, err := logicRT.ReplayHistoricalVersion(ctx, space, basis.Rule.ID, basis.Rule.Version, "auditor", preFacts)
	must(err)
	if histPre.Version != "1.0.0" || histPre.Output != basis.Rule.Matched || histPre.Output != true {
		t.Fatalf("historical pre-action rule replay diverged from recorded decision_basis: %+v", histPre)
	}

	histPost, err := logicRT.ReplayHistoricalVersion(ctx, space, basis.Rule.ID, basis.Rule.Version, "auditor", postFacts)
	must(err)
	if histPost.Version != "1.0.0" || histPost.Output != false {
		t.Fatalf("historical post-action rule 1.0.0 replay must remain pass (risk=false), got %+v", histPost)
	}

	// (d) Structured comparison against upgraded live rule 2.0.0 (> 5000 bps):
	// postFacts (5250 bps) now hits risk=true under 2.0.0, and logicassets.Compare explains the exact threshold change!
	liveV2Post, err := logicRT.Run(ctx, space, basis.Rule.ID, "auditor", postFacts)
	must(err)
	if liveV2Post.Version != "2.0.0" || liveV2Post.Output != true {
		t.Fatalf("expected upgraded 2.0.0 rule (>5000 bps) to flag 5250 bps as risk=true, got %+v", liveV2Post)
	}
	ruleDiffs, err := logicassets.Compare(v1Snap.Definition, v2Snap.Definition)
	must(err)
	if len(ruleDiffs) == 0 {
		t.Fatal("expected structured RFC-6901 diff between rule 1.0.0 and 2.0.0")
	}

	// Unsealed DD-B IS governed by the upgraded v3.0.0 policy (blocked on new required M99).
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
// invariants of INV-11: immutable rule versions cannot be overwritten, sealed cases
// reject post-upgrade mutations/uploads/re-seals, stale model-base pins return 409,
// and tampered artifact blobs fail readback digest verification.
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
	blob78, err := files.PutBlob(ctx, "DD-A", "review", "M78", "text/plain", []byte("一号厂房租赁破租承诺函"))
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

	// 4. Tampering with a single byte of the sealed M78 artifact blob on disk must be caught on readback.
	blobFile := filepath.Join(artifactDir, "DD-A", "review", "M78-"+strings.TrimPrefix(blob78.Digest, "sha256:")+".blob")
	must(os.WriteFile(blobFile, []byte("篡改后的破租承诺函"), 0600))
	if _, err := files.GetBlob(ctx, blob78); err == nil {
		t.Fatal("tampered sealed artifact blob passed digest verification")
	}
}
