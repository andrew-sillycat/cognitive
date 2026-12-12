package transport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/harvest/platform/authn"
	"dintal.io/ontology/schema"
	_ "modernc.org/sqlite"
)

func TestFunctionWorkbenchTypedPersistentWorkflow(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "functions.db")
	open := func() (*sql.DB, *functions.Service, *valuetypes.Service, *groups.Service) {
		t.Helper()
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		v, err := valuetypes.NewService(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		f, err := functions.NewService(ctx, db, v, nil)
		if err != nil {
			t.Fatal(err)
		}
		g, err := groups.NewService(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		return db, f, v, g
	}
	db, fs, vs, gs := open()
	defer func() { db.Close() }()
	handler := func() http.Handler { return NewHandler(Deps{Functions: fs, ValueTypes: vs, Groups: gs}) }
	h := handler()
	scope := "?scope=project&workspace_id=contract"
	request := func(method, path string, body any, status int) *httptest.ResponseRecorder {
		t.Helper()
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s = %d, want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	for _, v := range []valuetypes.ValueType{{ID: "BusinessDate", Name: "业务日期", Version: "1.0.0", BaseType: "date"}, {ID: "DayCount", Name: "天数", Version: "1.0.0", BaseType: "integer", Constraints: map[string]any{"min": 0}}, {ID: "Amount", Name: "金额", Version: "1.0.0", BaseType: "decimal"}} {
		request("POST", "/api/cognitive/value-types"+scope, v, 200)
	}
	port := func(name, ref string) schema.FunctionPort {
		return schema.FunctionPort{Name: name, Required: true, ValueTypeRef: ref, ValueTypeVersion: "1.0.0"}
	}
	definition := functions.Definition{Spec: schema.FunctionSpec{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "overdue_days", Name: "逾期天数", Version: "0.1.0"}, Inputs: []schema.FunctionPort{port("due_date", "BusinessDate"), port("as_of", "BusinessDate")}, Outputs: []schema.FunctionPort{port("days", "DayCount")}, Deterministic: true}, Implementation: functions.Implementation{Kind: "expression", Source: "max(0, date_diff(as_of, due_date))"}}
	decode := func(w *httptest.ResponseRecorder) functions.Definition {
		t.Helper()
		var d functions.Definition
		if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	saved := decode(request("POST", "/api/cognitive/functions"+scope, definition, 200))
	if saved.Revision != 1 || saved.Spec.Owner != "local-developer" || saved.Spec.Inputs[0].Type != "date" {
		t.Fatalf("saved contract %+v", saved)
	}
	request("POST", "/api/cognitive/functions"+scope, definition, 409)
	test := func(d functions.Definition, inputs, expected map[string]any, status int) *httptest.ResponseRecorder {
		return request("POST", "/api/cognitive/functions/test"+scope, map[string]any{"definition": d, "inputs": inputs, "expected": expected}, status)
	}
	inputs := map[string]any{"due_date": "2026-10-13", "as_of": "2026-10-20"}
	w := test(saved, inputs, map[string]any{"days": 7}, 200)
	var got struct {
		Outputs map[string]any
		Passed  *bool
		Digest  string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Outputs["days"] != float64(7) || got.Passed == nil || !*got.Passed || got.Digest == "" {
		t.Fatalf("test output %s", w.Body.String())
	}
	test(saved, inputs, map[string]any{"days": 8}, 200)
	test(saved, map[string]any{"due_date": "2026-10-13"}, nil, 422)
	test(saved, map[string]any{"due_date": 13, "as_of": "2026-10-20"}, nil, 422)
	test(saved, map[string]any{"due_date": "not-a-date", "as_of": "2026-10-20"}, nil, 422)
	test(saved, map[string]any{"due_date": "2026-10-13", "as_of": "2026-10-20", "now": true}, nil, 422)
	bad := definition
	bad.Spec.Inputs = append([]schema.FunctionPort{}, definition.Spec.Inputs...)
	bad.Spec.Inputs[0].ValueTypeVersion = "9.0.0"
	request("POST", "/api/cognitive/functions"+scope, bad, 422)
	bad = definition
	bad.Implementation.Source = "0.5"
	test(bad, inputs, nil, 422)
	bad = definition
	bad.Implementation.Source = "-1"
	test(bad, inputs, nil, 422)
	bad = definition
	bad.Implementation.Source = "1 / 0"
	test(bad, inputs, nil, 422)
	bad = definition
	bad.Implementation.Source = "http('https://example.com')"
	test(bad, inputs, nil, 422)
	bad = definition
	bad.Spec.Reads = []string{"Contract"}
	request("POST", "/api/cognitive/functions"+scope, bad, 422)
	bad = definition
	bad.Spec.Status = "published"
	request("POST", "/api/cognitive/functions"+scope, bad, 422)
	for _, kind := range []string{"python", "registered"} {
		pending := definition
		pending.Spec.ID = "pending_" + kind
		pending.Implementation = functions.Implementation{Kind: kind, Source: "import os", Reference: "https://example.com"}
		d := decode(request("POST", "/api/cognitive/functions"+scope, pending, 200))
		if d.BindingStatus != "implementation_pending" || d.Spec.ImplementationRef != "" {
			t.Fatalf("false binding %+v", d)
		}
		test(d, inputs, nil, 501)
	}
	saved.Spec.Description = "修订"
	updated := decode(request("PATCH", "/api/cognitive/functions/overdue_days"+scope, saved, 200))
	if updated.Revision != 2 {
		t.Fatal("revision not incremented")
	}
	request("PATCH", "/api/cognitive/functions/overdue_days"+scope, saved, 409)
	next := definition
	next.Spec.Version = "0.2.0"
	decode(request("POST", "/api/cognitive/functions"+scope, next, 200))
	request("GET", "/api/cognitive/functions/overdue_days?scope=project&workspace_id=other&version=0.1.0", nil, 404)
	request("GET", "/api/cognitive/functions?scope=project", nil, 400)
	groupBody := map[string]any{"name": "计算资产", "members": []groups.AssetRef{{Kind: "function", ID: "overdue_days", Version: "0.1.0"}}}
	var group groups.Group
	json.Unmarshal(request("POST", "/api/cognitive/groups"+scope, groupBody, 200).Body.Bytes(), &group)
	list := request("GET", "/api/cognitive/functions"+scope+"&group="+group.ID, nil, 200)
	var filtered struct{ Items []functions.Definition }
	json.Unmarshal(list.Body.Bytes(), &filtered)
	if len(filtered.Items) != 1 {
		t.Fatalf("group filtering %s", list.Body.String())
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, fs, vs, gs = open()
	h = handler()
	persisted := decode(request("GET", "/api/cognitive/functions/overdue_days"+scope+"&version=0.1.0", nil, 200))
	if persisted.Revision != 2 || persisted.Spec.Description != "修订" {
		t.Fatal("draft did not survive reopening")
	}
	var revisions int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ontology_function_revision WHERE id='overdue_days'`).Scan(&revisions); err != nil || revisions != 3 {
		t.Fatalf("revision history %d: %v", revisions, err)
	}
	// Verified identities cannot write with read permission, or resolve another org's types.
	p := authn.Principal{Subject: "reader", TenantID: "t", OrgID: "o", Permissions: []string{"factory:read"}}
	raw, _ := json.Marshal(definition)
	r := httptest.NewRequest("POST", "/api/cognitive/functions"+scope, bytes.NewReader(raw))
	r = r.WithContext(authn.WithPrincipal(r.Context(), p))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("read-only write: %d %s", w.Code, w.Body.String())
	}
	r = httptest.NewRequest("GET", "/api/cognitive/functions/overdue_days"+scope+"&version=0.1.0", nil)
	r = r.WithContext(authn.WithPrincipal(r.Context(), p))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Fatalf("organization partition %d: %s", w.Code, w.Body.String())
	}
	// Pure execution needs read permission only, with types resolved in the reader's organization.
	namespaceRaw, _ := json.Marshal([]string{"t", "o", "project", "contract"})
	namespaceSum := sha256.Sum256(namespaceRaw)
	readerNamespace := hex.EncodeToString(namespaceSum[:])
	for _, v := range []valuetypes.ValueType{{ID: "BusinessDate", Name: "业务日期", Version: "1.0.0", BaseType: "date"}, {ID: "DayCount", Name: "天数", Version: "1.0.0", BaseType: "integer"}} {
		if _, err := vs.Create(ctx, readerNamespace, v); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ = json.Marshal(map[string]any{"definition": definition, "inputs": inputs, "expected": map[string]any{"days": 7}})
	r = httptest.NewRequest("POST", "/api/cognitive/functions/test"+scope, bytes.NewReader(raw))
	r = r.WithContext(authn.WithPrincipal(r.Context(), p))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("read-only pure execution: %d %s", w.Code, w.Body.String())
	}
}

func TestFunctionModesAndOntologyReadContracts(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "modes.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	values, err := valuetypes.NewService(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{Version: "1.0.0", EntityTypes: map[string]schema.EntityTypeDef{"Project": {Alias: "项目", Properties: map[string]schema.PropertyDef{"name": {Type: "string"}}}, "Task": {Alias: "任务", Properties: map[string]schema.PropertyDef{"due_date": {Type: "date"}, "status": {Type: "string"}}}}, Relations: []schema.RelationDef{{Type: "contains", SourceEntity: "Project", TargetEntity: "Task"}}}
	functionsService, err := functions.NewService(ctx, db, values, snapshot.Static{Model: model})
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{Functions: functionsService, ValueTypes: values})
	scope := "?scope=project&workspace_id=contracts"
	request := func(method, path string, body any, status int) *httptest.ResponseRecorder {
		t.Helper()
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path+scope, bytes.NewReader(raw))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: %d, want %d: %s", method, path, w.Code, status, w.Body.String())
		}
		return w
	}
	request("POST", "/api/cognitive/value-types", valuetypes.ValueType{ID: "DayCount", Name: "天数", Version: "1.0.0", BaseType: "integer"}, 200)
	w := request("GET", "/api/cognitive/functions/catalog", nil, 200)
	var catalog struct {
		Version string
		Objects []struct {
			ID                string
			Properties, Links []string
		}
		QueryRunner bool `json:"query_runner_available"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if catalog.Version != "1.0.0" || len(catalog.Objects) != 2 || catalog.Objects[0].ID != "Project" || catalog.Objects[0].Links[0] != "contains" || catalog.QueryRunner {
		t.Fatal("incorrect catalog capabilities", w.Body.String())
	}
	d := functions.Definition{Spec: schema.FunctionSpec{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "summarize_project", Name: "项目汇总", Version: "0.1.0"}, Mode: "ontology_query", OntologyVersion: "1.0.0", AllowedReads: []schema.FunctionReadScope{{ObjectType: "Project", Properties: []string{"name"}, Links: []string{"contains"}}, {ObjectType: "Task", Properties: []string{"due_date", "status"}}}, Inputs: []schema.FunctionPort{{Name: "project", Kind: "object_ref", ObjectTypeRef: "Project", Required: true}}, Outputs: []schema.FunctionPort{{Name: "days", ValueTypeRef: "DayCount", ValueTypeVersion: "1.0.0", Required: true}}}, Implementation: functions.Implementation{Kind: "python", Body: "return 0", EntryPoint: "untrusted_entry"}}
	raw := request("POST", "/api/cognitive/functions", d, 200).Body.Bytes()
	var saved functions.Definition
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.BindingStatus != "implementation_pending" || saved.Spec.Deterministic || saved.Implementation.EntryPoint != "summarize_project" || saved.Spec.Inputs[0].Type != "object_ref" {
		t.Fatal("query contract not normalized", string(raw))
	}
	request("POST", "/api/cognitive/functions/test", map[string]any{"definition": saved, "inputs": map[string]any{"project": map[string]string{"object_id": "p1"}}}, 501)
	w = request("GET", "/api/cognitive/functions/summarize_project", nil, 404) // A fixed version is required.
	r := httptest.NewRequest("GET", "/api/cognitive/functions?scope=project&workspace_id=contracts&mode=ontology_query", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var list struct{ Items []functions.Definition }
	json.Unmarshal(w.Body.Bytes(), &list)
	if w.Code != 200 || len(list.Items) != 1 {
		t.Fatal("mode filter", w.Body.String())
	}
	clone := func() functions.Definition {
		var next functions.Definition
		json.Unmarshal(raw, &next)
		next.Spec.ID = "candidate"
		next.Revision = 0
		return next
	}
	bad := clone()
	bad.Spec.AllowedReads[1].Properties = []string{"salary"}
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Spec.AllowedReads[0].Links = []string{"unknown_link"}
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Spec.AllowedReads[1].Links = []string{"contains"}
	bad.Spec.AllowedReads[1].ObjectType = "Missing"
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Spec.Inputs[0].ObjectTypeRef = "Missing"
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Spec.Inputs[0].ValueTypeRef = "DayCount"
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Spec.Deterministic = true
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Spec.OntologyVersion = "0.9.0"
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Implementation.Kind = "expression"
	bad.Implementation.Source = "1"
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Spec.Mode = "calculation"
	bad.Spec.Deterministic = true
	request("POST", "/api/cognitive/functions", bad, 422)
	bad = clone()
	bad.Spec.Mode = "calculation"
	bad.Spec.Deterministic = true
	bad.Spec.AllowedReads = nil
	request("POST", "/api/cognitive/functions", bad, 422) // Live references cannot enter pure calculations.
	snapshotContract := clone()
	snapshotContract.Spec.Mode = "calculation"
	snapshotContract.Spec.Deterministic = true
	snapshotContract.Spec.AllowedReads = nil
	snapshotContract.Spec.Inputs[0].Kind = "object_snapshot"
	snapshotContract.Implementation = functions.Implementation{Kind: "expression", Source: "1"}
	var snapshotSaved functions.Definition
	json.Unmarshal(request("POST", "/api/cognitive/functions", snapshotContract, 200).Body.Bytes(), &snapshotSaved)
	if snapshotSaved.BindingStatus != "implementation_pending" {
		t.Fatal("snapshot arguments cannot use scalar expression runner")
	}
	request("POST", "/api/cognitive/functions/test", map[string]any{"definition": snapshotSaved, "inputs": map[string]any{"project": map[string]string{"snapshot_id": "s1"}}}, 501)
	// A published row supplied by a release/import host remains immutable even if a client sends status=draft.
	persistedRaw, _ := json.Marshal([]string{"", "", "project", "contracts"})
	nsHash := sha256.Sum256(persistedRaw)
	ns := hex.EncodeToString(nsHash[:])
	published := saved
	published.Spec.Version = "1.0.0"
	published.Spec.Status = "published"
	publishedRaw, _ := json.Marshal(published)
	if _, err := db.Exec(`INSERT INTO ontology_function_revision(namespace,id,version,revision,payload) VALUES(?,?,?,?,?)`, ns, published.Spec.ID, published.Spec.Version, published.Revision, string(publishedRaw)); err != nil {
		t.Fatal(err)
	}
	published.Spec.Status = "draft"
	request("PATCH", "/api/cognitive/functions/summarize_project", published, 409)
	published.Spec.Version = "1.1.0"
	published.Revision = 0
	request("POST", "/api/cognitive/functions", published, 200)
	// A catalog is not fabricated for hosts without ontology snapshots.
	unbound, err := functions.NewService(ctx, db, values, nil)
	if err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	NewHandler(Deps{Functions: unbound}).ServeHTTP(w, httptest.NewRequest("GET", "/api/cognitive/functions/catalog"+scope, nil))
	if w.Code != 503 {
		t.Fatal("missing catalog must stay unavailable")
	}
}
