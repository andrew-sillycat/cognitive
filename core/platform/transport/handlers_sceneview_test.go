package transport

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestSceneViewsHTTP(t *testing.T) {
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	snap := snapshot.NewLive(&schema.OntologyModel{Domain: "other", Version: "1", EntityTypes: map[string]schema.EntityTypeDef{
		"Company": {Properties: map[string]schema.PropertyDef{"id": {Type: "string"}, "name": {Type: "string"}}},
	}})
	if err := supabase.Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	service, err := sceneview.New(t.Context(), db, snap)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{SceneViews: service})
	author := authn.Principal{TenantID: "A", OrgID: "org", Subject: "alice", Permissions: []string{"factory:*"}}
	reader := authn.Principal{TenantID: "A", OrgID: "org", Subject: "bob", Permissions: []string{"ontology:read"}}
	call := func(p authn.Principal, method, path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, sceneViewRoot+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if p.Subject != "" {
			r = r.WithContext(authn.WithPrincipal(r.Context(), p))
			r.Header.Set(headerUserID, "spoofed")
			r.Header.Set(headerOrgID, "spoofed")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status || !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, status, w.Body)
		}
		return w.Body.String()
	}
	call(authn.Principal{}, "GET", "", "", 401)
	call(authn.Principal{Subject: "u", TenantID: "A"}, "GET", "", "", 401)
	call(authn.Principal{Subject: "u", TenantID: "A", OrgID: "org"}, "GET", "", "", 403)
	var initial struct {
		sceneview.Catalog
		CanWrite bool `json:"can_write"`
	}
	if err := json.Unmarshal([]byte(call(author, "GET", "", "", 200)), &initial); err != nil || !initial.CanWrite || initial.Base == "" || len(initial.Views) != 0 {
		t.Fatalf("bad catalog %+v %v", initial, err)
	}
	body := `{"base":"` + initial.Base + `","id":"a","entity":"Company","name":"企业","action":"save","fields":["name"],"revision":0}`
	call(reader, "POST", "", body, 403)
	call(author, "POST", "", strings.Replace(body, `"revision":0`, `"tenant_id":"X"`, 1), 400)
	call(author, "POST", "", strings.Replace(body, `"name"]`, `"unknown"]`, 1), 422)
	call(author, "POST", "", body, 200)
	call(author, "POST", "", body, 409)
	if s := call(reader, "GET", "", "", 200); !strings.Contains(s, `"views":[]`) || !strings.Contains(s, `"can_write":false`) {
		t.Fatalf("private draft leaked %s", s)
	}
	records := "/a/records?base=" + initial.Base + "&revision="
	call(author, "GET", records+"1", "", 404)
	call(author, "POST", "", strings.Replace(strings.Replace(body, `"save"`, `"publish"`, 1), `"revision":0`, `"revision":1`, 1), 200)
	call(reader, "GET", records, "", 400)
	call(reader, "GET", records+"1", "", 409)
	if s := call(reader, "GET", records+"2", "", 200); !strings.Contains(s, `"sample":false`) || !strings.Contains(s, `"records":[]`) {
		t.Fatalf("unexpected fixture use: %s", s)
	}
	reader.OrgID = "other"
	call(reader, "GET", records+"2", "", 404)
}
