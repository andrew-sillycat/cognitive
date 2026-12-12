package transport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/businessmap"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/harvest/platform/authn"
	"dintal.io/ontology/schema"
)

func TestObjectCapabilitiesDeclaredReferencesAndScope(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "capabilities.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	values, err := valuetypes.NewService(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{Version: "1.0.0", EntityTypes: map[string]schema.EntityTypeDef{"Task": {Alias: "任务", Properties: map[string]schema.PropertyDef{"status": {Type: "string"}}}, "TaskArchive": {}, "Project": {}}, Relations: []schema.RelationDef{{Type: "contains", SourceEntity: "Project", TargetEntity: "Task"}}, Actions: []schema.ActionDef{
		{ID: "close", Name: "关闭", TargetEntity: "Task", AppliedLogics: []schema.AppliedLogicRef{{LogicID: "closure_guard"}}, StateTransitions: []schema.ActionStateTransitionDef{{ObjectType: "Task", Property: "status", From: "open", To: "closed"}}},
		{ID: "write", TargetEntity: "Project", SkillRef: schema.SkillRefDef{Writes: []string{"Task.status"}}},
		{ID: "read_only", TargetEntity: "Project", SkillRef: schema.SkillRefDef{Reads: []string{"Task.status"}}},
		{ID: "archive", TargetEntity: "TaskArchive", Effects: []schema.ActionEffectDef{{Target: "TaskArchive.status"}}},
	}, Logic: []schema.LogicDef{{ID: "direct", AppliesTo: "Task"}, {ID: "reads", Reads: []string{"Task.status"}}, {ID: "prefix", AppliesTo: "TaskArchive"}, {ID: "governs", Governs: []string{"close"}}, {ID: "closure_guard"}}}
	snap := snapshot.Static{Model: model}
	fs, err := functions.NewService(ctx, db, values, snap)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(Deps{Snapshot: snap, Functions: fs, ValueTypes: values, BusinessMap: businessmap.NewBusinessMapService(snap, nil, nil)})
	request := func(method, path string, body any, want int) *httptest.ResponseRecorder {
		t.Helper()
		raw, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(raw)))
		if w.Code != want {
			t.Fatalf("%s: %d want %d %s", path, w.Code, want, w.Body.String())
		}
		return w
	}
	scope := "?scope=project&workspace_id=a"
	request("POST", "/api/cognitive/value-types"+scope, valuetypes.ValueType{ID: "Count", Name: "数量", Version: "1.0.0", BaseType: "integer"}, 200)
	f := functions.Definition{Spec: schema.FunctionSpec{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "task_query", Name: "任务查询", Version: "0.1.0"}, Mode: "ontology_query", OntologyVersion: model.Version, AllowedReads: []schema.FunctionReadScope{{ObjectType: "Task", Properties: []string{"status"}, Links: []string{"contains"}}}, Outputs: []schema.FunctionPort{{Name: "count", Type: "integer", Required: true, ValueTypeRef: "Count", ValueTypeVersion: "1.0.0"}}}, Implementation: functions.Implementation{Kind: "python"}}
	request("POST", "/api/cognitive/functions"+scope, f, 200)
	// Object-valued snapshot ports are calculation inputs, never proof of a query.
	model.Functions = []schema.FunctionSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "snapshot_calc"}, Mode: "calculation", Inputs: []schema.FunctionPort{{Kind: "object_snapshot", ObjectTypeRef: "Task"}}}}
	w := request("GET", "/api/cognitive/entity-types/Task/capabilities"+scope, nil, 200)
	var result struct {
		Actions, Queries, Logics []objectCapability
		Coverage                 struct {
			Complete bool
			Basis    string
			Registry bool `json:"function_registry_available"`
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Actions) != 2 || len(result.Queries) != 1 || len(result.Logics) != 4 || result.Coverage.Complete || result.Coverage.Basis != "declared_contracts" || !result.Coverage.Registry {
		t.Fatal(w.Body.String())
	}
	if len(result.Actions[0].Transitions) != 1 || result.Queries[0].Properties[0] != "status" || result.Queries[0].Links[0] != "contains" {
		t.Fatal(w.Body.String())
	}
	w = request("GET", "/api/cognitive/functions"+scope+"&object_type=Task", nil, 200)
	var list struct{ Total int }
	json.Unmarshal(w.Body.Bytes(), &list)
	if list.Total != 1 {
		t.Fatal(w.Body.String())
	}
	w = request("GET", "/api/cognitive/functions"+scope+"&object_type=TaskArchive", nil, 200)
	json.Unmarshal(w.Body.Bytes(), &list)
	if list.Total != 0 {
		t.Fatal(w.Body.String())
	}
	w = request("GET", "/api/cognitive/entity-types/Task/capabilities?scope=project&workspace_id=b", nil, 200)
	json.Unmarshal(w.Body.Bytes(), &result)
	if len(result.Queries) != 0 {
		t.Fatal("namespace leaked", w.Body.String())
	}
	request("GET", "/api/cognitive/entity-types/Missing/capabilities"+scope, nil, 404)
	request("GET", "/api/cognitive/entity-types/Task/capabilities?scope=domain", nil, 400)
	request("GET", "/api/cognitive/entity-types/Task/capabilities"+scope+"&ontology_version=old", nil, 409)
	w = request("GET", "/api/cognitive/business-map/actions?object_type=Task", nil, 200)
	json.Unmarshal(w.Body.Bytes(), &list)
	if list.Total != 2 {
		t.Fatal(w.Body.String())
	}
	// Explicitly expose an unavailable registry rather than asserting zero coverage.
	w = httptest.NewRecorder()
	NewHandler(Deps{Snapshot: snap}).ServeHTTP(w, httptest.NewRequest("GET", "/api/cognitive/entity-types/Task/capabilities", nil))
	json.Unmarshal(w.Body.Bytes(), &result)
	if result.Coverage.Registry {
		t.Fatal(w.Body.String())
	}
	w = httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/cognitive/entity-types/Task/capabilities", nil)
	req = req.WithContext(authn.WithPrincipal(req.Context(), authn.Principal{Subject: "denied", TenantID: "t", OrgID: "o"}))
	h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("permission: %d", w.Code)
	}
}
