package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestLegacyMigrationHTTPReadsAuthorizedSource(t *testing.T) {
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	store, err := logicassets.NewStore(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	fs, err := functions.NewService(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	model := snapshot.NewLive(&schema.OntologyModel{Logic: []schema.LogicDef{{ID: "old_logic", Name: "旧规则", Version: "1.0.0", Expression: "age > 17", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Inputs: []schema.LogicPortDef{{Name: "age", Type: "Integer"}}, Output: &schema.LogicPortDef{Name: "result", Type: "Boolean"}}}})
	h := NewHandler(Deps{LogicAssets: store, Functions: fs, Snapshot: model})
	writer := authn.Principal{Subject: "builder", TenantID: "t", OrgID: "org", Permissions: []string{"factory:read", "factory:write"}}
	scope := "?scope=project&workspace_id=A"
	r := httptest.NewRequest("GET", "/api/cognitive/functions"+scope, nil)
	r = r.WithContext(authn.WithPrincipal(r.Context(), writer))
	var ns string
	var ok bool
	withIdentity(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { ns, ok = groupNamespace(w, r) })).ServeHTTP(httptest.NewRecorder(), r)
	if !ok {
		t.Fatal("namespace")
	}
	source := functions.Definition{Spec: schema.FunctionSpec{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "old_function", Name: "旧计算", Version: "1.0.0"}, Inputs: []schema.FunctionPort{{Name: "amount", Type: "number", Required: true}}, Outputs: []schema.FunctionPort{{Name: "result", Type: "number"}}}, Implementation: functions.Implementation{Kind: "expression", Source: "amount * 2"}, Revision: 2}
	raw, _ := json.Marshal(source)
	if _, err = db.Exec(`INSERT INTO ontology_function_revision(namespace,id,version,revision,payload) VALUES($1,$2,$3,$4,$5)`, ns, source.Spec.ID, source.Spec.Version, source.Revision, string(raw)); err != nil {
		t.Fatal(err)
	}
	call := func(principal authn.Principal, method, path string, body any, status int) []byte {
		t.Helper()
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		r = r.WithContext(authn.WithPrincipal(r.Context(), principal))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	request := map[string]any{"kind": "function", "id": "old_function", "version": "1.0.0", "revision": 1}
	call(writer, "POST", "/api/cognitive/logic-assets/migrate"+scope, request, 409)
	request["revision"] = 2
	raw = call(writer, "POST", "/api/cognitive/logic-assets/migrate"+scope, request, 200)
	var result logicassets.MigrationResult
	if err = json.Unmarshal(raw, &result); err != nil || result.Draft.Origin.ID != "old_function" || result.Draft.SourceProject != "A" {
		t.Fatal(string(raw), err)
	}
	call(writer, "GET", "/api/cognitive/logic-assets/drafts/"+result.Draft.ID+"?scope=project&workspace_id=B", nil, 200)
	call(writer, "POST", "/api/cognitive/logic-assets/migrate"+scope, request, 200)
	call(writer, "POST", "/api/cognitive/logic-assets/migrate?scope=project&workspace_id=B", request, 404)
	reader := writer
	reader.Permissions = []string{"factory:read"}
	call(reader, "POST", "/api/cognitive/logic-assets/migrate"+scope, request, 403)
	other := writer
	other.OrgID = "other"
	call(other, "POST", "/api/cognitive/logic-assets/migrate"+scope, request, 404)
	request["source"] = map[string]any{"fake": "payload"}
	call(writer, "POST", "/api/cognitive/logic-assets/migrate"+scope, request, 400)
	call(writer, "POST", "/api/cognitive/logic-assets/migrate", map[string]any{"kind": "logic", "id": "old_logic", "version": "wrong"}, 409)
	call(writer, "POST", "/api/cognitive/logic-assets/migrate", map[string]any{"kind": "logic", "id": "old_logic", "version": "1.0.0"}, 200)
	unchanged, err := fs.Get(ctx, ns, "old_function", "1.0.0")
	if err != nil || unchanged.Revision != 2 {
		t.Fatal("legacy source changed", err)
	}
}
