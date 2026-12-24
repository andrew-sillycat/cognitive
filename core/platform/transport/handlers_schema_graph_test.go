package transport

import (
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"encoding/json"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"net/http/httptest"
	"testing"
)

func TestSchemaGraphDefinitionProjection(t *testing.T) {
	model := &schema.OntologyModel{Version: "2.0.0", EntityTypes: map[string]schema.EntityTypeDef{"Person": {Alias: "人员", Properties: map[string]schema.PropertyDef{"name": {Type: "string"}}}, "Meeting": {Alias: "会议"}, "Isolated": {Alias: "孤立类型"}}, Relations: []schema.RelationDef{{Type: "initiates", SourceEntity: "Person", TargetEntity: "Meeting", Cardinality: "one_to_many"}, {Type: "missing", SourceEntity: "Missing", TargetEntity: "Meeting"}}}
	h := NewHandler(Deps{Snapshot: snapshot.Static{Model: model}})
	r := httptest.NewRequest("GET", "/api/cognitive/ontology/schema-graph", nil)
	r = r.WithContext(authn.WithPrincipal(r.Context(), authn.Principal{Subject: "reader", TenantID: "t", OrgID: "o", Permissions: []string{"ontology:read"}}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var result struct {
		Version    string
		Nodes      []schemaGraphNode
		Edges      []schemaGraphEdge
		Unresolved int `json:"unresolved_links"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Nodes) != 3 || len(result.Edges) != 1 || result.Unresolved != 1 || result.Version != "2.0.0" {
		t.Fatalf("wrong schema projection: %s", w.Body.String())
	}
	if result.Nodes[2].ID != "Person" || result.Nodes[2].PropertyCount != 1 || result.Nodes[2].PropertyTypes[0] != "string" {
		t.Fatal("properties not projected")
	}
	if len(model.Relations) != 2 {
		t.Fatal("graph read changed source schema")
	}
	denied := r.WithContext(authn.WithPrincipal(r.Context(), authn.Principal{Subject: "denied", TenantID: "t", OrgID: "o"}))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, denied)
	if w.Code != 403 {
		t.Fatal("graph must check ontology read")
	}
	empty := NewHandler(Deps{})
	w = httptest.NewRecorder()
	empty.ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatal("missing snapshot must not return synthetic graph")
	}
}
