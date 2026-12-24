package contracts_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	foundrygateway "dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestMain(m *testing.M) { os.Exit(testsupabase.Run(m)) }

type contractGatewayStore struct{}

func (contractGatewayStore) GetEntity(context.Context, string) (*registry.Entity, error) {
	return nil, nil
}
func (contractGatewayStore) UpsertEntity(context.Context, *registry.Entity) error { return nil }
func (contractGatewayStore) DeleteEntity(context.Context, string) error           { return nil }
func (contractGatewayStore) UpsertRelation(context.Context, *registry.RelationInstance) error {
	return nil
}

type contractViewProvisioner struct{}

func (contractViewProvisioner) InspectViews(context.Context, string, string, *schema.OntologyModel, *schema.OntologyModel) ([]ontologydesign.ViewSummary, error) {
	return nil, nil
}
func (contractViewProvisioner) CarryForwardViews(context.Context, string, string, *schema.OntologyModel, *schema.OntologyModel) (int, error) {
	return 0, nil
}
func (contractViewProvisioner) ProvisionSolutionViewsDetailed(_ context.Context, _, _ string, m *schema.OntologyModel) ([]ontologydesign.SolutionViewReceipt, error) {
	out := make([]ontologydesign.SolutionViewReceipt, 0, len(m.Blueprints))
	for _, bp := range m.Blueprints {
		out = append(out, ontologydesign.SolutionViewReceipt{
			BlueprintID:  bp.ID,
			ViewID:       ontologydesign.SolutionViewID(bp.ID),
			AnchorEntity: bp.TrackedEntity,
			Revision:     1,
			Status:       "provisioned",
		})
	}
	return out, nil
}
func (contractViewProvisioner) PurgeModelViews(context.Context, string, string, *schema.OntologyModel) error {
	return nil
}

func TestTransportContract_OntologyPublishReceiptsAndStrictPayload(t *testing.T) {
	ctx := t.Context()
	db, err := testsupabase.Open(t, "design_contract")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	baseModel := &schema.OntologyModel{
		Domain:  "credit_dd",
		Version: "1.0.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"CreditFacility": {
				Alias:          "融资项",
				IdentityFields: []string{"facility_id"},
				Properties: map[string]schema.PropertyDef{
					"facility_id":     {Type: "string", Required: true},
					"business_status": {Type: "string"},
				},
			},
		},
	}
	snap := snapshot.NewLive(baseModel)
	designSvc, err := ontologydesign.New(ctx, db, snap)
	if err != nil {
		t.Fatal(err)
	}
	designSvc = designSvc.WithViewStore(contractViewProvisioner{})
	handler := transport.NewHandler(transport.Deps{
		OntologyDesign: designSvc,
		Snapshot:       snap,
	})

	reader := authn.Principal{TenantID: "t1", OrgID: "org1", Subject: "viewer", Permissions: []string{"factory:read"}}
	writer := authn.Principal{TenantID: "t1", OrgID: "org1", Subject: "editor", Permissions: []string{"factory:read", "factory:write"}}
	publisher := authn.Principal{TenantID: "t1", OrgID: "org1", Subject: "publisher", Permissions: []string{"factory:read", "factory:write", "ontology:publish"}}

	callRaw := func(actor authn.Principal, method, path, contentType, rawBody string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(rawBody)).WithContext(authn.WithPrincipal(ctx, actor))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	readRec := callRaw(writer, http.MethodGet, "/api/cognitive/ontology-design", "application/json", "")
	if readRec.Code != http.StatusOK || readRec.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("expected 200 with private, no-store Cache-Control, got %d (%q)", readRec.Code, readRec.Header().Get("Cache-Control"))
	}
	var doc struct {
		Base     string `json:"base"`
		Revision int    `json:"revision"`
	}
	if err := json.Unmarshal(readRec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}

	// Reject non-JSON Content-Type (415), unknown JSON fields (400), negative revision (400), and unauthorized publish actor (403).
	if r := callRaw(writer, http.MethodPost, "/api/cognitive/ontology-design/blueprints", "text/plain", `{}`); r.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 on non-JSON Content-Type, got %d", r.Code)
	}
	if r := callRaw(publisher, http.MethodPost, "/api/cognitive/ontology-design/publish", "application/json",
		`{"base":"`+doc.Base+`","revision":0,"unknownField":true}`); r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on unknown publish field, got %d", r.Code)
	}
	if r := callRaw(publisher, http.MethodPost, "/api/cognitive/ontology-design/publish", "application/json",
		`{"base":"`+doc.Base+`","revision":-1}`); r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on negative revision, got %d", r.Code)
	}
	if r := callRaw(reader, http.MethodPost, "/api/cognitive/ontology-design/publish", "application/json",
		`{"base":"`+doc.Base+`","revision":0}`); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when caller lacks publish permission, got %d", r.Code)
	}

	// 1. Blueprint with an unbound CheckItem creates draft (201) but Publish MUST reject with 422 DataGap!
	gapBp := schema.BlueprintDef{
		ID:            "bp_contract_1",
		Name:          "契约验收方案",
		TrackedEntity: "CreditFacility",
		Stages: []schema.BlueprintStageDef{{
			ID:   "s1",
			Name: "初审",
			Activities: []schema.BlueprintActivityDef{{
				ID:   "a1",
				Name: "核验融资标识",
				Lane: schema.BlueprintLaneHuman,
				Kind: schema.BlueprintActHumanEntry,
				Role: "客户经理",
				CheckItems: []schema.BlueprintElementRef{{
					Kind:     "property",
					Entity:   "CreditFacility",
					Property: "facility_id",
					Label:    "融资编号",
				}},
			}},
		}},
	}
	changePayload, _ := json.Marshal(ontologydesign.Change{
		Base: doc.Base, Revision: doc.Revision, Key: gapBp.ID, Label: gapBp.Name, Blueprint: &gapBp,
	})
	chgRec := callRaw(writer, http.MethodPost, "/api/cognitive/ontology-design/blueprints", "application/json", string(changePayload))
	if chgRec.Code != http.StatusCreated {
		t.Fatalf("create blueprint draft failed: %d %s", chgRec.Code, chgRec.Body.String())
	}
	if err := json.Unmarshal(chgRec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if gapPub := callRaw(publisher, http.MethodPost, "/api/cognitive/ontology-design/publish", "application/json",
		`{"base":"`+doc.Base+`","revision":1,"version":"1.1.0"}`); gapPub.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 DataGap blocker on publish, got %d %s", gapPub.Code, gapPub.Body.String())
	}

	// 2. Resolve supply by binding facility_id as human entry Output -> PATCH 200 -> Publish 200 with view_receipts!
	readyBp := gapBp
	readyBp.Stages[0].Activities[0].Outputs = readyBp.Stages[0].Activities[0].CheckItems
	readyBp.Stages[0].Activities[0].CheckItems = nil
	patchPayload, _ := json.Marshal(ontologydesign.Change{
		Base: doc.Base, Revision: doc.Revision, Key: readyBp.ID, Label: readyBp.Name, Blueprint: &readyBp,
	})
	patchRec := callRaw(writer, http.MethodPatch, "/api/cognitive/ontology-design/blueprints/bp_contract_1", "application/json", string(patchPayload))
	if patchRec.Code != http.StatusOK {
		t.Fatalf("patch blueprint failed: %d %s", patchRec.Code, patchRec.Body.String())
	}
	if err := json.Unmarshal(patchRec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}

	pubRec := callRaw(publisher, http.MethodPost, "/api/cognitive/ontology-design/publish", "application/json",
		`{"base":"`+doc.Base+`","revision":2,"version":"1.1.0"}`)
	if pubRec.Code != http.StatusOK {
		t.Fatalf("publish failed: %d %s", pubRec.Code, pubRec.Body.String())
	}
	var pubOut struct {
		PreviousVersion  string                               `json:"previous_version"`
		ProvisionedViews []string                             `json:"provisioned_views"`
		ViewReceipts     []ontologydesign.SolutionViewReceipt `json:"view_receipts"`
	}
	if err := json.Unmarshal(pubRec.Body.Bytes(), &pubOut); err != nil {
		t.Fatal(err)
	}
	if pubOut.PreviousVersion != "1.0.0" || len(pubOut.ProvisionedViews) != 1 ||
		len(pubOut.ViewReceipts) != 1 || pubOut.ViewReceipts[0].Status != "provisioned" ||
		pubOut.ViewReceipts[0].BlueprintID != "bp_contract_1" {
		t.Fatalf("unexpected publish response contract: %+v", pubOut)
	}
}

func TestTransportContract_SealedReportStatusAndIsolationMatrix(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		Operational: &schema.OperationalSpecDef{
			CasePolicy: schema.CasePolicyDef{
				IsolationScope:     schema.CaseIsolationBranchOrg,
				RequireSoDReviewer: true,
			},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"CreditFacility": {
				IdentityFields: []string{"facility_id"},
				Properties:     map[string]schema.PropertyDef{"facility_id": {Type: "string", Required: true}},
			},
		},
	}
	snap := snapshot.NewLive(model)
	gw := foundrygateway.NewObjectGateway(snap, contractGatewayStore{})
	coord := operational.NewCoordinator(snap, operational.NewMemoryStore(), foundrygateway.NewGatewayProposalApplier(gw))
	handler := transport.NewHandler(transport.Deps{
		ObjectGateway: gw,
		Operational:   coord,
		Snapshot:      snap,
	})

	do := func(actor authn.Principal, method, path string, body any) *httptest.ResponseRecorder {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw)).WithContext(authn.WithPrincipal(t.Context(), actor))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	rm := authn.Principal{Subject: "rm-1", TenantID: "bank-a", OrgID: "branch-1"}
	mgr := authn.Principal{Subject: "mgr-1", TenantID: "bank-a", OrgID: "branch-1", Roles: []string{"ROLE_DD_MANAGER"}}
	rev := authn.Principal{Subject: "rev-1", TenantID: "bank-a", OrgID: "branch-1"}
	otherBranch := authn.Principal{Subject: "rm-2", TenantID: "bank-a", OrgID: "branch-2"}
	otherTenant := authn.Principal{Subject: "rm-3", TenantID: "bank-b", OrgID: "branch-1"}

	if r := do(rm, http.MethodPost, "/api/operational/cases", map[string]any{"id": "C-1", "branch_org_id": "branch-1", "subject_entity_id": "FIN-1", "title": "契约案卷"}); r.Code != http.StatusCreated {
		t.Fatalf("create case: %d %s", r.Code, r.Body.String())
	}
	if r := do(mgr, http.MethodPost, "/api/operational/cases/C-1/reviewer", map[string]any{"reviewer_actor_id": rev.Subject}); r.Code != http.StatusOK {
		t.Fatalf("assign reviewer: %d", r.Code)
	}
	if r := do(rm, http.MethodPost, "/api/operational/cases/C-1/status", map[string]any{"status": "InReview"}); r.Code != http.StatusOK {
		t.Fatalf("advance status: %d", r.Code)
	}

	// Contract matrix BEFORE seal: POST -> 405, unknown -> 404, cross-tenant -> 404, cross-branch -> 403, unsealed -> 409.
	if r := do(rm, http.MethodPost, "/api/operational/cases/C-1/sealed-report", nil); r.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 on POST /sealed-report, got %d", r.Code)
	}
	if r := do(rm, http.MethodGet, "/api/operational/cases/NO-SUCH/sealed-report", nil); r.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown case /sealed-report, got %d", r.Code)
	}
	if r := do(otherTenant, http.MethodGet, "/api/operational/cases/C-1/sealed-report", nil); r.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on cross-tenant /sealed-report, got %d", r.Code)
	}
	if r := do(otherBranch, http.MethodGet, "/api/operational/cases/C-1/sealed-report", nil); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-branch /sealed-report, got %d", r.Code)
	}
	if r := do(rm, http.MethodGet, "/api/operational/cases/C-1/sealed-report", nil); r.Code != http.StatusConflict {
		t.Fatalf("expected 409 on unsealed case /sealed-report, got %d", r.Code)
	}

	// Seal C-1 -> /sealed-report returns 200 with verified sha256 ReportDigest!
	if r := do(rev, http.MethodPost, "/api/operational/cases/C-1/seal", nil); r.Code != http.StatusOK {
		t.Fatalf("seal case: %d %s", r.Code, r.Body.String())
	}
	repRec := do(rm, http.MethodGet, "/api/operational/cases/C-1/sealed-report", nil)
	if repRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on sealed case /sealed-report, got %d %s", repRec.Code, repRec.Body.String())
	}
	var rep transport.SealedCaseReportResponse
	if err := json.Unmarshal(repRec.Body.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if !rep.SealVerified || !strings.HasPrefix(rep.ReportDigest, "sha256:") || rep.Report.SealedModelVersion != "1.0.0" {
		t.Fatalf("unexpected sealed-report contract payload: %+v", rep)
	}
}
