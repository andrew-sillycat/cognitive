package transport_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	foundrygateway "dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type memTransportGatewayStore struct {
	entities  map[string]*registry.Entity
	relations map[string]*registry.RelationInstance
}

func (s *memTransportGatewayStore) GetEntity(_ context.Context, id string) (*registry.Entity, error) {
	return s.entities[id], nil
}
func (s *memTransportGatewayStore) UpsertEntity(_ context.Context, e *registry.Entity) error {
	s.entities[e.ID] = e
	return nil
}
func (s *memTransportGatewayStore) DeleteEntity(_ context.Context, id string) error {
	delete(s.entities, id)
	return nil
}
func (s *memTransportGatewayStore) UpsertRelation(_ context.Context, r *registry.RelationInstance) error {
	s.relations[r.ID] = r
	return nil
}

func TestOperationalHTTPTransport_EnforcesBranchIsolationSoDAndDefaultBlockingProposals(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		Governance: &schema.GovernanceDef{
			RiskTier: schema.RiskTierHighRiskDecision,
		},
		Operational: &schema.OperationalSpecDef{
			CasePolicy: schema.CasePolicyDef{
				IsolationScope:     schema.CaseIsolationBranchOrg,
				RequireSoDReviewer: true,
			},
			ArtifactPolicy: schema.ArtifactPolicyDef{
				EnforceMaterialCatalog:  true,
				AllowCrossCaseReuseAuth: true,
			},
			IssuePolicy: schema.IssueAlertPolicyDef{
				RequireThreeLayerMitigationOnHighRisk: true,
				WaiverApproverRoles:                   []string{"ROLE_CRO"},
				HighWaiverRateThreshold:               "0.20",
			},
			ProposalPolicy: schema.ProposalPolicyDef{
				EnforceProposalWriteGate: true,
			},
		},
		MaterialCatalog: []schema.MaterialSpecDef{
			{Code: "M01", Name: "营业执照", MaxAgeDays: 365},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				IdentityFields:   []string{"credit_code"},
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				Properties: map[string]schema.PropertyDef{
					"credit_code": {Type: "string", Required: true},
					"name":        {Type: "string"},
				},
			},
		},
	}
	snap := snapshot.NewLive(model)
	gwStore := &memTransportGatewayStore{
		entities:  make(map[string]*registry.Entity),
		relations: make(map[string]*registry.RelationInstance),
	}
	gw := foundrygateway.NewObjectGateway(snap, gwStore)
	coord := operational.NewCoordinator(snap, operational.NewMemoryStore(), foundrygateway.NewGatewayProposalApplier(gw))

	handler := transport.NewHandler(transport.Deps{
		ObjectGateway: gw,
		Operational:   coord,
		Snapshot:      snap,
	})

	doOIDC := func(method, path string, p authn.Principal, body any) *httptest.ResponseRecorder {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req = req.WithContext(authn.WithPrincipal(req.Context(), p))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	rmBranch1 := authn.Principal{Subject: "rm-alice", TenantID: "bank-t1", OrgID: "branch-01"}
	mgrBranch1 := authn.Principal{Subject: "mgr-lead", TenantID: "bank-t1", OrgID: "branch-01", Roles: []string{"ROLE_DD_MANAGER"}}
	revBranch1 := authn.Principal{Subject: "rev-bob", TenantID: "bank-t1", OrgID: "branch-01"}
	attackerBranch2 := authn.Principal{Subject: "mgr-other", TenantID: "bank-t1", OrgID: "branch-02", Roles: []string{"ROLE_DD_MANAGER", "ROLE_CRO"}}

	// 1. Direct POST /api/objects is blocked with 403 Forbidden in L3
	directResp := doOIDC(http.MethodPost, "/api/objects", rmBranch1, map[string]any{
		"entity_type":     "Organization",
		"tenant_id":       "bank-t1",
		"identity_fields": map[string]any{"credit_code": "91440300MA5D001"},
		"props":           map[string]any{"credit_code": "91440300MA5D001", "name": "直写企图"},
	})
	if directResp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden on direct /api/objects write, got %d: %s", directResp.Code, directResp.Body.String())
	}

	// 2. Create case in branch-01; owner cannot self-assign reviewer (M1)
	if rec := doOIDC(http.MethodPost, "/api/operational/cases", rmBranch1, map[string]any{
		"id":                "case-br-1",
		"branch_org_id":     "branch-01",
		"subject_entity_id": "org-1",
		"title":             "支行隔离与SoD授信核验",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("create case status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doOIDC(http.MethodPost, "/api/operational/cases/case-br-1/reviewer", rmBranch1, map[string]any{
		"reviewer_actor_id": "rev-bob",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when non-manager owner tries to assign reviewer, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec := doOIDC(http.MethodPost, "/api/operational/cases/case-br-1/reviewer", mgrBranch1, map[string]any{
		"reviewer_actor_id": "rev-bob",
	}); rec.Code != http.StatusOK {
		t.Fatalf("manager assign reviewer status=%d body=%s", rec.Code, rec.Body.String())
	}

	// 3. B1 Cross-branch isolation across EVERY read & mutation route (attacker in branch-02, even with ROLE_DD_MANAGER & query override!)
	crossBranchAttempts := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{"get_with_query_override", http.MethodGet, "/api/operational/cases/case-br-1?branch_org_id=branch-01", nil},
		{"hijack_reviewer", http.MethodPost, "/api/operational/cases/case-br-1/reviewer", map[string]any{"reviewer_actor_id": "mgr-other"}},
		{"advance_status", http.MethodPost, "/api/operational/cases/case-br-1/status", map[string]any{"status": "InReview"}},
		{"seal_case", http.MethodPost, "/api/operational/cases/case-br-1/seal", map[string]any{}},
		{"register_artifact", http.MethodPost, "/api/operational/artifacts", map[string]any{"id": "art-x", "case_id": "case-br-1", "material_code": "M01", "content_hash": "h", "storage_uri": "oss://x"}},
		{"open_issue", http.MethodPost, "/api/operational/issues", map[string]any{"id": "iss-x", "case_id": "case-br-1", "gap_kind": "DataGap", "description": "x"}},
		{"submit_proposal", http.MethodPost, "/api/operational/proposals", map[string]any{"id": "prop-x", "case_id": "case-br-1", "target_kind": "entity", "target_type": "Organization", "patch_props": map[string]any{"name": "x"}}},
	}
	for _, attempt := range crossBranchAttempts {
		rec := doOIDC(attempt.method, attempt.path, attackerBranch2, attempt.body)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("cross-branch %s must return 403 Forbidden, got %d: %s", attempt.name, rec.Code, rec.Body.String())
		}
	}

	// 4. Register artifact + issue + proposal WITHOUT specifying "blocking" field in JSON (M4: must default to blocking=true!)
	if rec := doOIDC(http.MethodPost, "/api/operational/artifacts", rmBranch1, map[string]any{
		"id":            "art-http-1",
		"case_id":       "case-br-1",
		"material_code": "M01",
		"content_hash":  "sha256:m01http",
		"storage_uri":   "oss://dd/m01.pdf",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("register artifact status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doOIDC(http.MethodPost, "/api/operational/proposals", rmBranch1, map[string]any{
		"id":              "prop-http-1",
		"case_id":         "case-br-1",
		"target_kind":     "entity",
		"target_type":     "Organization",
		"identity_fields": map[string]any{"credit_code": "91440300MA5D001"},
		"patch_props":     map[string]any{"name": "深圳授信核验企业"},
		// intentionally omit "blocking" field to verify M4 fail-closed default!
		"source_anchors": []map[string]any{{
			"artifact_id":      "art-http-1",
			"page_or_sheet":    "p1",
			"region_or_cell":   "header",
			"raw_quote":        "深圳授信核验企业",
			"content_hash":     "sha256:m01http",
			"readback_matched": true,
		}},
	}); rec.Code != http.StatusCreated {
		t.Fatalf("submit proposal status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Cross-branch accept/reject on existing proposal in branch-01 must also return 403 (B1)
	if rec := doOIDC(http.MethodPost, "/api/operational/proposals/prop-http-1/accept", attackerBranch2, map[string]any{}); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-branch proposal accept must return 403, got %d", rec.Code)
	}
	if rec := doOIDC(http.MethodPost, "/api/operational/proposals/prop-http-1/reject", attackerBranch2, map[string]any{}); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-branch proposal reject must return 403, got %d", rec.Code)
	}

	// Advance to InReview; attempting to seal while prop-http-1 (submitted without "blocking") is still Pending MUST fail with 409 Conflict (M4)!
	if rec := doOIDC(http.MethodPost, "/api/operational/cases/case-br-1/status", revBranch1, map[string]any{
		"status": "InReview",
	}); rec.Code != http.StatusForbidden {
		t.Fatalf("reviewer cannot submit for the owner: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doOIDC(http.MethodPost, "/api/operational/cases/case-br-1/status", rmBranch1, map[string]any{
		"status": "InReview",
	}); rec.Code != http.StatusOK {
		t.Fatalf("advance status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := doOIDC(http.MethodPost, "/api/operational/cases/case-br-1/seal", revBranch1, map[string]any{}); rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict sealing with pending default-blocking proposal, got %d: %s", rec.Code, rec.Body.String())
	}

	// Minor 6: Malformed JSON body on /seal must return 400 Bad Request
	malformedReq := httptest.NewRequest(http.MethodPost, "/api/operational/cases/case-br-1/seal", strings.NewReader("{bad-json"))
	malformedReq = malformedReq.WithContext(authn.WithPrincipal(malformedReq.Context(), revBranch1))
	malformedRec := httptest.NewRecorder()
	handler.ServeHTTP(malformedRec, malformedReq)
	if malformedRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request on malformed seal JSON, got %d", malformedRec.Code)
	}

	// Assigned reviewer rev-bob in branch-01 accepts proposal -> entity lands in gwStore, then seals case!
	acceptRec := doOIDC(http.MethodPost, "/api/operational/proposals/prop-http-1/accept", revBranch1, map[string]any{
		"note": "独立复核通过",
	})
	if acceptRec.Code != http.StatusOK || len(gwStore.entities) != 1 {
		t.Fatalf("accept proposal status=%d entities=%d body=%s", acceptRec.Code, len(gwStore.entities), acceptRec.Body.String())
	}

	sealRec := doOIDC(http.MethodPost, "/api/operational/cases/case-br-1/seal", revBranch1, nil)
	if sealRec.Code != http.StatusOK || !strings.Contains(sealRec.Body.String(), "sha256:") {
		t.Fatalf("seal case status=%d body=%s", sealRec.Code, sealRec.Body.String())
	}

	// 5. Verify management UI aggregation endpoints: overview full structure, branch/tenant isolation, 404 & 405 (M6)
	overviewRec := doOIDC(http.MethodGet, "/api/operational/overview", rmBranch1, nil)
	if overviewRec.Code != http.StatusOK {
		t.Fatalf("overview status=%d body=%s", overviewRec.Code, overviewRec.Body.String())
	}
	var overviewPayload struct {
		Domain                    string   `json:"domain"`
		Version                   string   `json:"version"`
		RiskTier                  string   `json:"risk_tier"`
		RequiresProposalWriteGate bool     `json:"requires_proposal_write_gate"`
		OperationalSpecActive     bool     `json:"operational_spec_active"`
		OIDCVerified              bool     `json:"oidc_verified"`
		CallerUserID              string   `json:"caller_user_id"`
		CallerTenantID            string   `json:"caller_tenant_id"`
		CallerBranchOrgID         string   `json:"caller_branch_org_id"`
		ReservedOperationalTypes  []string `json:"reserved_operational_types"`
		StructTypes               []struct {
			Name    string `json:"name"`
			Builtin bool   `json:"builtin"`
		} `json:"struct_types"`
		MaterialCatalog []struct {
			Code string `json:"code"`
		} `json:"material_catalog"`
		EntityTypes []struct {
			Name string `json:"name"`
		} `json:"entity_types"`
	}
	if err := json.Unmarshal(overviewRec.Body.Bytes(), &overviewPayload); err != nil {
		t.Fatalf("unmarshal overview: %v", err)
	}
	if overviewPayload.Domain != "credit_dd" || !overviewPayload.RequiresProposalWriteGate ||
		!overviewPayload.OIDCVerified || overviewPayload.CallerUserID != "rm-alice" ||
		overviewPayload.CallerTenantID != "bank-t1" || overviewPayload.CallerBranchOrgID != "branch-01" ||
		len(overviewPayload.ReservedOperationalTypes) != 4 || len(overviewPayload.StructTypes) < 5 ||
		len(overviewPayload.MaterialCatalog) != 1 || len(overviewPayload.EntityTypes) != 1 {
		t.Fatalf("unexpected overview payload: %+v", overviewPayload)
	}

	// Non-GET method and unknown subpaths on overview/dossier return 405 / 404
	if rec := doOIDC(http.MethodPost, "/api/operational/overview", rmBranch1, nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 on POST /overview, got %d", rec.Code)
	}
	if rec := doOIDC(http.MethodGet, "/api/operational/overview/extra", rmBranch1, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on /overview/extra, got %d", rec.Code)
	}
	if rec := doOIDC(http.MethodPost, "/api/operational/cases/case-br-1/dossier", rmBranch1, nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 on POST /dossier, got %d", rec.Code)
	}
	if rec := doOIDC(http.MethodGet, "/api/operational/cases/non-existent-case/dossier", rmBranch1, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on missing case dossier, got %d", rec.Code)
	}

	listBranch1 := doOIDC(http.MethodGet, "/api/operational/cases", rmBranch1, nil)
	if listBranch1.Code != http.StatusOK || !strings.Contains(listBranch1.Body.String(), "case-br-1") {
		t.Fatalf("list branch-01 cases status=%d body=%s", listBranch1.Code, listBranch1.Body.String())
	}
	listBranch2 := doOIDC(http.MethodGet, "/api/operational/cases", attackerBranch2, nil)
	if listBranch2.Code != http.StatusOK || strings.Contains(listBranch2.Body.String(), "case-br-1") {
		t.Fatalf("branch-02 list leaked branch-01 case! status=%d body=%s", listBranch2.Code, listBranch2.Body.String())
	}

	// Cross-tenant isolation (even with same branch_org_id "branch-01", another tenant bank-t2 sees empty list and 404 dossier!)
	otherTenantSameBranch := authn.Principal{Subject: "rm-t2", TenantID: "bank-t2", OrgID: "branch-01"}
	listOtherTenant := doOIDC(http.MethodGet, "/api/operational/cases", otherTenantSameBranch, nil)
	if listOtherTenant.Code != http.StatusOK || strings.Contains(listOtherTenant.Body.String(), "case-br-1") {
		t.Fatalf("cross-tenant list leaked bank-t1 case! status=%d body=%s", listOtherTenant.Code, listOtherTenant.Body.String())
	}
	if crossTenantDossier := doOIDC(http.MethodGet, "/api/operational/cases/case-br-1/dossier", otherTenantSameBranch, nil); crossTenantDossier.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on cross-tenant dossier read, got %d", crossTenantDossier.Code)
	}

	dossierRec := doOIDC(http.MethodGet, "/api/operational/cases/case-br-1/dossier", rmBranch1, nil)
	if dossierRec.Code != http.StatusOK || !strings.Contains(dossierRec.Body.String(), "seal_readiness") {
		t.Fatalf("dossier status=%d body=%s", dossierRec.Code, dossierRec.Body.String())
	}
	if crossDossier := doOIDC(http.MethodGet, "/api/operational/cases/case-br-1/dossier", attackerBranch2, nil); crossDossier.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-branch dossier read, got %d", crossDossier.Code)
	}
}

func TestCaseProcessLogHTTP(t *testing.T) {
	model := &schema.OntologyModel{Version: "v1", Operational: &schema.OperationalSpecDef{
		CasePolicy: schema.CasePolicyDef{IsolationScope: schema.CaseIsolationBranchOrg, RequireSoDReviewer: true},
	}}
	snap := snapshot.NewLive(model)
	ops := operational.NewCoordinator(snap, operational.NewMemoryStore(), nil)
	deps := transport.Deps{Snapshot: snap, Operational: ops}
	handler := transport.NewHandler(deps)
	owner := authn.Principal{Subject: "alice", OrgID: "north", TenantID: "bank", Permissions: []string{"operational:history:read"}}
	reviewer, manager, other := owner, owner, owner
	reviewer.Subject, manager.Subject, other.Subject = "bob", "manager", "unrelated"
	manager.Roles = []string{"ROLE_DD_MANAGER"}
	const root = "/api/operational/cases"
	const status = "/A/status"
	const history = "/A/process-log?dimension=status&limit=1"
	const submit = `{"status":"InReview"}`
	const create = `{"id":"A","subject_entity_id":"factory","owner_actor_id":"fake"}`
	do := func(p authn.Principal, path, body, key, match string, want int) *httptest.ResponseRecorder {
		t.Helper()
		method := http.MethodPost
		if body == "" {
			method = http.MethodGet
		}
		req := httptest.NewRequest(method, root+path, strings.NewReader(body))
		if p.Subject != "" {
			req = req.WithContext(authn.WithPrincipal(req.Context(), p))
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		if match != "" {
			req.Header.Set("If-Match", match)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s %s: want %d, got %d %s", p.Subject, path, body, want, rec.Code, rec.Body)
		}
		return rec
	}
	do(authn.Principal{}, "", create, "", "", 403)
	agent := owner
	agent.Roles = []string{"ROLE_AGENT"}
	do(agent, "", create, "", "", 403)
	first := do(owner, "", create, "create", "", 201)
	if first.Header().Get("ETag") != `"1"` || !strings.Contains(first.Body.String(), `"owner_actor_id":"alice"`) {
		t.Fatal(first.Body.String())
	}
	initial := do(owner, status, submit, "send", "", 200)
	if initial.Header().Get("X-Case-Missing-Preconditions") != "If-Match" {
		t.Fatal("missing compatibility diagnostic")
	}
	deps.EnforceCasePreconditions = true
	handler = transport.NewHandler(deps)
	do(owner, "", create, "", "", 400)
	do(owner, "", `{"id":"B","subject_entity_id":"factory"}`, "create", "", 409)
	do(owner, "/B", "", "", "", 404)
	do(owner, "", `{"id":"B","subject_entity_id":"factory"}`, "B", "", 201)
	do(manager, "/A/reviewer", `{"reviewer_actor_id":"bob"}`, "", "", 200)
	replay := do(owner, status, submit, "send", "", 200)
	if replay.Body.String() != initial.Body.String() || replay.Header().Get("X-Idempotent-Replayed") != "true" {
		t.Fatalf("original result lost: %s", replay.Body)
	}
	do(owner, status, `{"status":"ReadyToSeal"}`, "ready", "", 428)
	do(owner, status, `{"status":"ReadyToSeal"}`, "ready", "*", 400)
	do(owner, status, `{"status":"ReadyToSeal"}`, "ready", `"2"`, 412)
	do(owner, status, `{"status":"ReadyToSeal"}`, "ready", `"3"`, 200)
	do(manager, status, submit, "back", `"4"`, 403)
	do(other, status, submit, "back", `"4"`, 403)
	manager.Permissions = append(manager.Permissions, "operational:case:return")
	do(manager, status, submit, "back", `"4"`, 200)
	do(manager, "/A/seal", "{}", "seal", `"5"`, 403)
	do(reviewer, "/A/seal", "{}", "seal", "", 428)
	seal := do(reviewer, "/A/seal", "{}", "seal", `"5"`, 200)
	sealRetry := do(reviewer, "/A/seal", "{}", "seal", `"5"`, 200)
	if seal.Body.String() != sealRetry.Body.String() || sealRetry.Header().Get("X-Idempotent-Replayed") != "true" {
		t.Fatalf("seal result not replayed: %s", sealRetry.Body)
	}
	do(owner, "/A", "", "", "", 200)
	do(authn.Principal{}, history, "", "", "", 403)
	do(other, history, "", "", "", 403)
	wrongBranch := owner
	wrongBranch.OrgID = "south"
	do(wrongBranch, history, "", "", "", 403)
	wrongTenant := owner
	wrongTenant.TenantID = "other"
	do(wrongTenant, history, "", "", "", 404)
	do(owner, "/A/process-log?dimension=title", "", "", "", 400)
	do(owner, "/A/process-log?limit=101", "", "", "", 400)
	resp := do(manager, history, "", "", "", 200)
	var result operational.CaseHistory
	if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil || result.NextCursor == "" || len(result.Items) != 1 || result.Returns != 1 || result.Transitions != 4 ||
		strings.Contains(resp.Body.String(), "digest") || strings.Contains(resp.Body.String(), "command_id") {
		t.Fatalf("unexpected history: %s", resp.Body)
	}
	next := history + "&cursor=" + result.NextCursor
	do(manager, next, "", "", "", 200)
	do(owner, next, "", "", "", 422)
	manager.Permissions = nil
	do(manager, next, "", "", "", 403)
	do(manager, status, submit, "back", `"4"`, 403)
}
