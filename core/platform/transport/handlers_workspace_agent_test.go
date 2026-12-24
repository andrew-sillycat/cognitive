package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/fde/factory"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/workspace"
)

func TestWorkspaceAgentProfileRoutes(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSupabaseStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaces := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "Agent 路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaces, FactoryAgents: factory.NewFactoryAgentProfileService(workspaces)})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/agents", strings.NewReader(`{"name":"合同评审 Agent","status":"active","allowed_action_ids":["review-action"],"risk_ceiling":"high"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-Id", "verified-agent-owner")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create agent = %d, body=%s", recorder.Code, recorder.Body.String())
	}
	var profile factory.FactoryAgentProfile
	if err := json.Unmarshal(recorder.Body.Bytes(), &profile); err != nil || profile.ID == "" || profile.UpdatedBy != "verified-agent-owner" {
		t.Fatalf("profile = %s", recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/agents", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), profile.ID) {
		t.Fatalf("list agent = %d, body=%s", recorder.Code, recorder.Body.String())
	}
}
