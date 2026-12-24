package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/reasoning"
	"dintal.io/harvest/foundry/ontologydesign"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

const conversationsPath = "/api/copilot/conversations"

func copilotDeps(t *testing.T, file string, model copilot.Model, relations ...schema.RelationDef) Deps {
	t.Helper()
	db, err := testsupabase.Open(t, file)

	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	snap := snapshot.NewLive(&schema.OntologyModel{Domain: "test", Version: "1", EntityTypes: map[string]schema.EntityTypeDef{"Company": {Alias: "企业"}}, Relations: relations})
	service, err := copilot.New(t.Context(), db, snap, model)
	if err != nil {
		t.Fatal(err)
	}
	design, err := ontologydesign.New(t.Context(), db, snap)
	if err != nil {
		t.Fatal(err)
	}
	return Deps{Copilot: service, OntologyDesign: design}
}

func copilotRequest(t *testing.T, h http.Handler, p authn.Principal, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if p.Subject != "" {
		r = r.WithContext(authn.WithPrincipal(r.Context(), p))
		r.Header.Set(headerUserID, "ignored")
		r.Header.Set(headerOrgID, "ignored")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status || !json.Valid(w.Body.Bytes()) || !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("got %d for %s %s, want %d: %s", w.Code, method, path, status, w.Body)
	}
	return w
}

func TestCopilotPersonalHistorySurvivesServiceRestart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "copilot.db")
	h := NewHandler(copilotDeps(t, file, nil))
	p := authn.Principal{TenantID: "A", OrgID: "North", Subject: "Kim", Permissions: []string{"ontology:read"}}
	w := copilotRequest(t, h, p, "POST", conversationsPath, `{"message":"解释实体","context":{"kind":"entity","id":"Company"}}`, 200)
	var c copilot.Conversation
	if err := json.Unmarshal(w.Body.Bytes(), &c); err != nil || len(c.Turns) != 1 || c.Turns[0].Source != "ontology" || !strings.Contains(c.Turns[0].Answer, "企业") {
		t.Fatalf("bad response: %s, %v", w.Body, err)
	}
	h = NewHandler(copilotDeps(t, file, nil))
	path := conversationsPath + "/" + c.ID
	for _, route := range []string{path, conversationsPath} {
		if !strings.Contains(copilotRequest(t, h, p, "GET", route, "", 200).Body.String(), c.ID) {
			t.Fatal("missing conversation after restart")
		}
	}
	req := `{"conversation_id":"` + c.ID + `","message":"如何管理本体？"}`
	for _, other := range [][3]string{{"B", "North", "Kim"}, {"A", "South", "Kim"}, {"A", "North", "Oli"}} {
		q := p
		q.TenantID, q.OrgID, q.Subject = other[0], other[1], other[2]
		w := copilotRequest(t, h, q, "GET", conversationsPath, "", 200)
		if !strings.Contains(w.Body.String(), `"conversations":[]`) {
			t.Fatalf("leaked other user's data: %s", w.Body)
		}
		copilotRequest(t, h, q, "GET", path, "", 404)
		copilotRequest(t, h, q, "POST", conversationsPath, req, 404)
	}
	w = copilotRequest(t, h, p, "POST", conversationsPath, req, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &c); err != nil || len(c.Turns) != 2 || c.Turns[1].Source != "help" {
		t.Fatalf("expected appended help: %s", w.Body)
	}
	copilotRequest(t, h, p, "POST", conversationsPath, `{"message":"ask","owner":"Kim"}`, 400)
	copilotRequest(t, h, p, "POST", conversationsPath, `{"message":"ask","local_summary":"fake"}`, 400)
	copilotRequest(t, h, p, "POST", conversationsPath, `{"message":"`+strings.Repeat("字", 2001)+`"}`, 400)
	copilotRequest(t, h, p, "DELETE", path, "", 405)
	p.Permissions = nil
	copilotRequest(t, h, p, "GET", path, "", 403)
	copilotRequest(t, h, p, "POST", conversationsPath, req, 403)
	copilotRequest(t, h, authn.Principal{}, "GET", conversationsPath, "", 401)
}

type failingCopilot struct{ calls int }

func (m *failingCopilot) Chat(context.Context, string) (string, error) {
	m.calls++
	return "", errors.New("private provider details")
}

func TestCopilotDraftNeverSentToProvider(t *testing.T) {
	model := &failingCopilot{}
	deps := copilotDeps(t, ":memory:", model)
	h := NewHandler(deps)
	p := authn.Principal{TenantID: "A", OrgID: "North", Subject: "Kim", Permissions: []string{"factory:read"}}
	doc, err := deps.OntologyDesign.Read(t.Context(), p.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = deps.OntologyDesign.Change(t.Context(), p.TenantID, "editor", ontologydesign.Change{Base: doc.Base, Revision: doc.Revision, Action: "create", Kind: "entity", Key: "DraftEntity", Label: "私有草稿", PrimaryKey: "id"})
	if err != nil {
		t.Fatal(err)
	}
	body := `{"message":"解释草稿","context":{"kind":"draft_entity","id":"DraftEntity"}}`
	w := copilotRequest(t, h, p, "POST", conversationsPath, body, 200)
	if !strings.Contains(w.Body.String(), "私有草稿") {
		t.Fatalf("missing selected draft: %s", w.Body)
	}
	q := p
	q.TenantID = "B"
	copilotRequest(t, h, q, "POST", conversationsPath, body, 404)
	copilotRequest(t, h, p, "POST", conversationsPath, strings.Replace(body, "draft_entity", "entity", 1), 404)
	if model.calls != 0 {
		t.Fatal("draft or unknown ref reached provider")
	}
	w = copilotRequest(t, h, p, "POST", conversationsPath, `{"message":"介绍生效定义"}`, 502)
	if model.calls != 1 || strings.Contains(w.Body.String(), "private provider details") {
		t.Fatalf("leaked provider error: %s", w.Body)
	}
}

func TestCopilotAmbiguousRelationRejectedBeforeModel(t *testing.T) {
	model := &failingCopilot{}
	h := NewHandler(copilotDeps(t, ":memory:", model,
		schema.RelationDef{Type: "owns", SourceEntity: "Company", TargetEntity: "Account"},
		schema.RelationDef{Type: "holds", SourceEntity: "Company", TargetEntity: "Holding"},
		schema.RelationDef{Type: "owns", SourceEntity: "Company", TargetEntity: "Building"}))
	p := authn.Principal{TenantID: "A", OrgID: "North", Subject: "Kim", Permissions: []string{"factory:read"}}
	for _, kind := range []string{"relation", "draft_relation"} {
		req := `{"message":"解释所选关系","context":{"kind":"` + kind + `","id":"owns"}}`
		w := copilotRequest(t, h, p, "POST", conversationsPath, req, 409)
		if !strings.Contains(w.Body.String(), "ambiguous_definition") {
			t.Fatalf("unexpected rejection: %s", w.Body)
		}
	}
	if model.calls != 0 {
		t.Fatal("ambiguous relation sent to model")
	}
	if !strings.Contains(copilotRequest(t, h, p, "GET", conversationsPath, "", 200).Body.String(), `"conversations":[]`) {
		t.Fatal("ambiguous selection created conversation")
	}
	w := copilotRequest(t, h, p, "POST", conversationsPath, `{"message":"解释所选关系","context":{"kind":"draft_relation","id":"holds"}}`, 200)
	if !strings.Contains(w.Body.String(), "Company → Holding") {
		t.Fatalf("unique relation failed: %s", w.Body)
	}
}

func TestCopilotLocalBrowserIsolation(t *testing.T) {
	model := &failingCopilot{}
	deps := copilotDeps(t, ":memory:", model)
	deps.LocalBrowserDemo = true
	h := NewHandler(deps)
	roundTrip := func(method string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, conversationsPath, strings.NewReader(`{"message":"我的问题"}`))
		r.Header.Set("Content-Type", "application/json")
		r.RemoteAddr = "127.0.0.1:39282"
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("demo failed: %d %s", w.Code, w.Body)
		}
		return w
	}
	cookies := roundTrip("POST", nil).Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].Path != "/api/" {
		t.Fatal("no isolated cookie")
	}
	if !strings.Contains(roundTrip("GET", cookies[0]).Body.String(), "我的问题") || strings.Contains(roundTrip("GET", nil).Body.String(), "我的问题") {
		t.Fatal("demo history leaked or unavailable")
	}
	if model.calls != 0 {
		t.Fatal("browser demo must remain offline")
	}
	copilotRequest(t, h, authn.Principal{}, "GET", conversationsPath, "", 401)
}

func TestLocalCopilotRequiresLocalBrowser(t *testing.T) {
	model := &reasoning.OpenAIChatClient{Model: "Pangu_505B_ultra", BaseURL: "http://127.0.0.1:8787/v1"}
	deps := copilotDeps(t, ":memory:", model)
	deps.LocalBrowserDemo, deps.LocalCopilot = true, true
	h := NewHandler(deps)
	index := httptest.NewRequest("GET", "http://127.0.0.1:9902"+conversationsPath, nil)
	index.RemoteAddr = "127.0.0.1:39876"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, index)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"model_name":"Pangu_505B_ultra"`) ||
		!strings.Contains(w.Body.String(), `"model_available":true`) || strings.Contains(w.Body.String(), "8787") {
		t.Fatalf("bad local model metadata: %d %s", w.Code, w.Body)
	}
	unknown := httptest.NewRequest("POST", index.URL.String(), strings.NewReader(`{"message":"测试","model_name":"http://other.invalid/v1"}`))
	unknown.RemoteAddr = index.RemoteAddr
	unknown.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, unknown)
	if w.Code != 400 || !strings.Contains(w.Body.String(), "unknown_model") {
		t.Fatal("unconfigured target was accepted")
	}
	for _, tc := range []struct {
		origin, site string
		status       int
	}{
		{"http://127.0.0.1:5176", "same-origin", 400}, // gets as far as JSON validation
		{"http://127.0.0.1:5176", "same-site", 403},
		{"https://example.invalid", "same-origin", 403},
	} {
		req := httptest.NewRequest("POST", index.URL.String(), strings.NewReader("{}"))
		req.RemoteAddr = index.RemoteAddr
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Sec-Fetch-Site", tc.site)
		req.Header.Set("Content-Type", "application/json")
		got := httptest.NewRecorder()
		h.ServeHTTP(got, req)
		if got.Code != tc.status {
			t.Fatalf("%s %s: %d", tc.origin, tc.site, got.Code)
		}
	}
	p := authn.Principal{TenantID: "T", OrgID: "O", Subject: "S", Permissions: []string{"factory:read"}}
	if w := copilotRequest(t, h, p, "GET", conversationsPath, "", 200); !strings.Contains(w.Body.String(), `"model_available":false`) ||
		strings.Contains(w.Body.String(), "Pangu") {
		t.Fatal("demo proxy exposed outside local cookie realm")
	}
}
