package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestTerminationHTTPSupabase(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	checkTerminationHTTP(t, db)
}

// Exercise the actual mux over loopback, starting at the authenticated
// principal boundary. The role is selected by the server, never the body.
func checkTerminationHTTP(t *testing.T, db *sql.DB) {
	t.Helper()
	ctx := t.Context()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	m, err := loader.LoadYAML("../../testing/evals/binary.ontology.yaml")
	must(err)
	snap := snapshot.NewLive(m)
	must(supabase.Migrate(ctx, db))
	store := supabase.NewRegistryStore(db)
	files, err := pipeline.NewFilePipelineArtifactStore(t.TempDir())
	must(err)
	views, err := sceneview.New(ctx, db, snap)
	must(err)
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	gw := gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(store))
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), gateway.NewGatewayProposalApplier(gw))
	handler := transport.NewHandler(transport.Deps{PilotTenant: actionTenant, SceneViews: views, LogicAssets: rules, LogicRuntime: &logicruntime.Runtime{Store: rules}, Operational: ops, ActionArtifacts: files})
	owner := authn.Principal{Subject: "alice", TenantID: actionTenant, OrgID: "branch", Permissions: []string{"factory:read", "actions:execute"}}
	manager, reviewer, agent := owner, owner, owner
	manager.Subject = "manager"
	manager.Roles = []string{"ROLE_ADMIN"}
	manager.Permissions = []string{"factory:read", "factory:write"}
	reviewer.Subject = "bob"
	agent.Roles = []string{"ROLE_AGENT"}
	clientFor := func(actor authn.Principal) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			handler.ServeHTTP(w, req.WithContext(authn.WithPrincipal(req.Context(), actor)))
		}))
		t.Cleanup(srv.Close)
		return srv.URL + "/api/operational/"
	}
	propose, approve := clientFor(owner), clientFor(reviewer)
	send := func(endpoint, key string, input any, want int) []byte {
		t.Helper()
		raw, err := json.Marshal(input)
		must(err)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
		must(err)
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		res, err := http.DefaultClient.Do(req)
		must(err)
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		must(err)
		if res.StatusCode != want {
			t.Fatalf("%s expected %d got %d %s", endpoint, want, res.StatusCode, data)
		}
		return data
	}
	for _, id := range []string{"A", "B"} {
		must(store.Put(ctx, &registry.Entity{ID: id, TenantID: actionTenant, EntityType: "Organization", IdentityFields: map[string]any{"id": id}, Props: map[string]any{"name": id}, LifecycleState: registry.LifecycleActive}))
	}
	must(store.PutRelation(ctx, &registry.RelationInstance{ID: "AB", TenantID: actionTenant, RelationType: "external_guarantee", FromEntityID: "A", ToEntityID: "B", EffectiveFrom: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), LifecycleState: registry.LifecycleActive, ReviewState: registry.ReviewApproved}))
	send(propose+"cases", "", operational.DDCase{ID: "CASE-A", SubjectEntityID: "A", Title: "解除担保"}, 201)
	send(clientFor(manager)+"cases/CASE-A/reviewer", "", map[string]string{"reviewer_actor_id": reviewer.Subject}, 200)
	send(propose+"cases/CASE-A/status", "", map[string]string{"status": schema.CaseStatusInReview}, 200)
	line := "案卷 CASE-A 解除 external_guarantee AB 生效于 2026-06-01T00:00:00Z，原因 合同解除"
	f, err := files.PutBlob(ctx, "CASE-A", "release", "letter", "text/plain", []byte(line))
	must(err)
	send(propose+"artifacts", "", operational.DocumentArtifact{CaseID: "CASE-A", ID: "letter", MaterialCode: "release_letter", StorageURI: f.URI, ContentHash: f.Digest, Status: schema.ArtifactStatusUploaded}, 201)
	in := sceneview.TerminationRequest{CaseID: "CASE-A", ID: "AB", Kind: "relation", Type: "external_guarantee", Action: "release_relation", Expected: 1, EffectiveTo: "2026-06-01T00:00:00Z", Reason: "合同解除", Artifact: "letter"}
	send(clientFor(agent)+"terminations", "", in, 403)
	bad := in
	bad.EffectiveTo = "2024-01-01T00:00:00Z"
	send(propose+"terminations", "", bad, 422)
	var created struct {
		ID string `json:"proposal_id"`
	}
	must(json.Unmarshal(send(propose+"terminations", "", in, 202), &created))
	if created.ID == "" {
		t.Fatal("missing proposal ID")
	}
	accept := "proposals/" + created.ID + "/accept"
	note := map[string]string{"note": "同意解除"}
	send(propose+accept, "release-1", note, 403)
	send(approve+accept, "release-1", note, 422)
	send(approve+"artifacts/letter/verify", "", map[string]string{"case_id": "CASE-A", "content_hash": f.Digest}, 204)
	first := send(approve+accept, "release-1", note, 200)
	var receipt operational.ActionReceipt
	must(json.Unmarshal(first, &receipt))
	if receipt.AppliedObjectID != "AB" || receipt.AppliedVersion != 2 || receipt.TxSeq != 1 || receipt.LogID == "" {
		t.Fatalf("wrong receipt %s", first)
	}
	if !bytes.Equal(first, send(approve+accept, "release-1", note, 200)) {
		t.Fatal("replay differs")
	}
	send(approve+accept, "release-1", map[string]string{"note": "another decision"}, 409)
	send(propose+"terminations", "", in, 409)
}
