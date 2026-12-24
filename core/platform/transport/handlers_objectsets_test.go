package transport

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestObjectSetScopeAndLogic(t *testing.T) {
	ctx := t.Context()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err = supabase.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	snap := snapshot.Static{Model: &schema.OntologyModel{Domain: "test", EntityTypes: map[string]schema.EntityTypeDef{"Company": {}}}}
	svc, err := objectset.New(ctx, db, snap)
	if err != nil {
		t.Fatal(err)
	}
	store, err := logicassets.NewStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	rt := &logicruntime.Runtime{Store: store}
	h := NewHandler(Deps{ObjectSets: svc, LogicRuntime: rt, LogicAssets: store})
	author := authn.Principal{TenantID: "one", OrgID: "org", Subject: "member", Permissions: []string{"factory:*"}}
	call := func(p authn.Principal, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/cognitive/object-sets", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if p.Subject != "" {
			req = req.WithContext(authn.WithPrincipal(ctx, p))
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("want %d got %d: %s", status, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	const save = `{"action":"save","asset":{"name":"company","definition":{"entityType":"Company"}}}`
	call(authn.Principal{}, save, 401)
	call(author, `{"action":"preview","tenant":"another"}`, 400)
	viewer := author
	viewer.Permissions = []string{"ontology:read"}
	call(viewer, save, 403)
	var asset objectset.Asset
	if err = json.Unmarshal([]byte(call(author, save, 200)), &asset); err != nil {
		t.Fatal(err)
	}
	run := `{"action":"execute","asset":{"id":"` + asset.ID + `","revision":1}}`
	viewer.Subject = "reader"
	call(viewer, run, 404)
	other := author
	other.OrgID = "elsewhere"
	call(other, run, 404)
	other = author
	other.TenantID = "other"
	call(other, run, 404)
	if _, err = db.Exec(`INSERT INTO entity(id,tenant_id,entity_type,props,lifecycle_state,identity_fields) VALUES ('a','one','Company','{}','active','{}'),('b','other','Company','{}','active','{}')`); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(call(author, run, 200), `"total":1`) {
		t.Fatal("dynamic set not refreshed")
	}
	cfg := `{"editor":{"blockGraph":{"blocks":[{"id":"n","kind":"object_set_count","setId":"` + asset.ID + `","setRevision":1,"outputName":"count","outputType":"Number"}],"output":{"source":"count"}}}}`
	draft, err := store.SaveDraft(ctx, "org", "member", logicassets.Draft{Definition: logicassets.Definition{ID: "counter", Name: "counter", Contract: json.RawMessage(`{"inputs":[],"output":{"name":"result","type":"Number"}}`), Implementation: logicassets.Implementation{Kind: "orchestration", Config: json.RawMessage(cfg)}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.SaveVersion(ctx, "org", "counter", "member", "1.0.0", draft.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err = rt.Activate(ctx, "org", "counter", "1.0.0", 0); err != nil {
		t.Fatal(err)
	}
	for _, user := range []string{"member", "reader"} {
		sc := objectset.Scope{Tenant: "one", DataTenant: "one", Org: "org", User: user}
		res, err := rt.Run(logicruntime.WithObjectSets(ctx, svc, sc), "org", "counter", user, map[string]any{})
		if err != nil || len(res.Dependencies) != 1 || res.Dependencies[0].Kind != "object_set" || user == "member" && (res.Status != "completed" || res.Output != float64(1)) || user == "reader" && res.Status != "failed" {
			t.Fatalf("%s: %+v %v", user, res, err)
		}
	}
	impact, err := rt.ObjectSetImpact(ctx, "org", asset.ID)
	if err != nil || len(impact.Items) != 2 {
		t.Fatal(impact, err)
	}
}
