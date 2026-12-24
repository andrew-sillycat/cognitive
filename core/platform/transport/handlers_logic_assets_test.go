package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/platform/authn"
)

func TestSharedLogicDraftHTTP(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	store, err := logicassets.NewStore(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{LogicAssets: store})
	call := func(method, path string, body any, status int) *httptest.ResponseRecorder {
		t.Helper()
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(raw)))
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w
	}
	d := logicassets.Draft{Definition: logicassets.Definition{ID: "check", Name: "检查", Contract: json.RawMessage(`{}`), Implementation: logicassets.Implementation{Kind: "rule", Config: json.RawMessage(`{"expression":"true"}`)}}}
	base := "/api/cognitive/logic-assets/drafts/check"
	w := call(http.MethodPut, base+"?scope=project&workspace_id=A", d, 200)
	var saved logicassets.Draft
	if err = json.Unmarshal(w.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Revision != 1 {
		t.Fatal(saved)
	}
	w = call(http.MethodGet, base+"?scope=project&workspace_id=B", nil, 200)
	var shared logicassets.Draft
	if err = json.Unmarshal(w.Body.Bytes(), &shared); err != nil || shared.ID != saved.ID {
		t.Fatalf("not shared: %v", err)
	}
	call(http.MethodPut, base, d, 409)
	saved.Name = "更新"
	call(http.MethodPut, base, saved, 200)
	versions := "/api/cognitive/logic-assets/versions/check"
	call(http.MethodPost, versions, map[string]any{"version": "1.0.0", "revision": 1}, 409)
	call(http.MethodPost, versions, map[string]any{"version": "1.0.0", "revision": 2}, 200)
	call(http.MethodPost, versions, map[string]any{"version": "1.0.0", "revision": 2}, 409)
	call(http.MethodGet, versions+"?version=1.0.0", nil, 200)
	call(http.MethodGet, versions, nil, 200)
	call(http.MethodGet, "/api/cognitive/logic-assets/compare/check?before=1.0.0&after=draft", nil, 200)
	d.ID = "different"
	call(http.MethodPut, base, d, 400)
	call(http.MethodGet, "/api/cognitive/logic-assets/drafts/missing", nil, 404)
	call(http.MethodPost, base, d, 405)
	w = call(http.MethodGet, "/api/cognitive/logic-assets/drafts?scope=project&workspace_id=C", nil, 200)
	var listing struct {
		Items []logicassets.Draft `json:"items"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &listing); err != nil || len(listing.Items) != 1 {
		t.Fatalf("draft list: %s %v", w.Body.String(), err)
	}
	reader := authn.Principal{Subject: "reader", TenantID: "t", OrgID: "o", Permissions: []string{"factory:read"}}
	r := httptest.NewRequest(http.MethodPut, base, bytes.NewReader([]byte(`{}`)))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r.WithContext(authn.WithPrincipal(r.Context(), reader)))
	if w.Code != 403 {
		t.Fatalf("reader write: %d", w.Code)
	}
	r = httptest.NewRequest(http.MethodPost, versions, bytes.NewReader([]byte(`{"version":"2.0.0","revision":2}`)))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r.WithContext(authn.WithPrincipal(r.Context(), reader)))
	if w.Code != 403 {
		t.Fatalf("reader creates version: %d", w.Code)
	}
	r = httptest.NewRequest(http.MethodGet, "/api/cognitive/logic-assets/drafts", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r.WithContext(authn.WithPrincipal(r.Context(), reader)))
	if w.Code != 200 {
		t.Fatalf("reader list: %d", w.Code)
	}
	if err = json.Unmarshal(w.Body.Bytes(), &listing); err != nil || len(listing.Items) != 0 {
		t.Fatalf("organization leak: %s", w.Body.String())
	}
}
