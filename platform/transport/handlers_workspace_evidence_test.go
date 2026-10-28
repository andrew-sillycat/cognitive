package transport

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"dintal.io/harvest/fde/factory"
	fdeworkspace "dintal.io/harvest/fde/workspace"
	"dintal.io/harvest/platform/authn"
	"dintal.io/ontology/store/workspace"
	_ "modernc.org/sqlite"
)

func TestWorkspaceEvidenceRoutes(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaces := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "证据路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaces, FactoryEvidence: factory.NewFactorySourceEvidenceService(workspaces)})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/evidence", strings.NewReader(`{"source_ref":"制度.pdf","locator":"page:3","excerpt":"需要复核"}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), "page:3") {
		t.Fatalf("add evidence = %d body=%s", recorder.Code, recorder.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/evidence", nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "制度.pdf") {
		t.Fatalf("list evidence = %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkspaceEvidenceExtractRoute(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaces := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "证据抽取路由测试", "")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaces, FactoryEvidence: factory.NewFactorySourceEvidenceService(workspaces)})
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/evidence/extract", strings.NewReader(`{"source_ref":"制度.md","content":"第一条\n\n第二条","max_anchors":10}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusCreated || !strings.Contains(recorder.Body.String(), "line:1") || !strings.Contains(recorder.Body.String(), "line:3") {
		t.Fatalf("extract evidence = %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestFactoryEvidenceUsesVerifiedFactoryPermission(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaces := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "证据权限测试", "")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaces, FactoryEvidence: factory.NewFactorySourceEvidenceService(workspaces)})
	request := httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/evidence", strings.NewReader(`{"source_ref":"制度.pdf","excerpt":"受控片段"}`))
	request = request.WithContext(authn.WithPrincipal(request.Context(), authn.Principal{Subject: "reader", TenantID: "t1", OrgID: "o1", Permissions: []string{"factory:read"}}))
	request.Header.Set("Content-Type", "application/json")
	denied := httptest.NewRecorder()
	handler.ServeHTTP(denied, request)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("write without factory:write = %d, body=%s", denied.Code, denied.Body.String())
	}
	request = httptest.NewRequest(http.MethodPost, "/api/workspace/"+ws.ID+"/evidence", strings.NewReader(`{"source_ref":"制度.pdf","excerpt":"受控片段"}`))
	request = request.WithContext(authn.WithPrincipal(request.Context(), authn.Principal{Subject: "builder", TenantID: "t1", OrgID: "o1", Permissions: []string{"factory:write"}}))
	request.Header.Set("Content-Type", "application/json")
	allowed := httptest.NewRecorder()
	handler.ServeHTTP(allowed, request)
	if allowed.Code != http.StatusCreated {
		t.Fatalf("write with factory:write = %d, body=%s", allowed.Code, allowed.Body.String())
	}
}

func TestFactoryWorkspaceAndCognitionRoutesUseVerifiedPermissions(t *testing.T) {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaces := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "工作区权限测试", "")
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(Deps{Workspace: workspaces})
	request := httptest.NewRequest(http.MethodGet, "/api/workspace", nil).WithContext(authn.WithPrincipal(context.Background(), authn.Principal{Subject: "reader", TenantID: "t1", OrgID: "o1", Permissions: []string{"factory:write"}}))
	denied := httptest.NewRecorder()
	handler.ServeHTTP(denied, request)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("workspace list without factory:read = %d", denied.Code)
	}
	request = httptest.NewRequest(http.MethodGet, "/api/workspace/"+ws.ID+"/cognition?target_kind=audit", nil).WithContext(authn.WithPrincipal(context.Background(), authn.Principal{Subject: "reader", TenantID: "t1", OrgID: "o1", Permissions: []string{"factory:read"}}))
	allowed := httptest.NewRecorder()
	handler.ServeHTTP(allowed, request)
	if allowed.Code != http.StatusOK {
		t.Fatalf("cognition read with factory:read = %d, body=%s", allowed.Code, allowed.Body.String())
	}
}
