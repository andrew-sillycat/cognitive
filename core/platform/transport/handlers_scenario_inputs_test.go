package transport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestScenarioInputsHTTP(t *testing.T) {
	ctx := t.Context()
	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := supabase.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{
		Version: "1.0.0", Domain: "audit",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Org": {Properties: map[string]schema.PropertyDef{"capital": {Type: "money_fen"}}},
			"Guarantee": {Properties: map[string]schema.PropertyDef{
				"amount": {Type: "money_fen", Required: true}, "ratio": {Type: "rate_bps"},
				"private": {Type: "money_fen", Carrier: schema.CarrierRef},
			}},
		},
		Relations: []schema.RelationDef{
			{Type: "guarantee", SourceEntity: "Org", TargetEntity: "Org", Cardinality: "M:N", Mapping: &schema.RelationMappingDef{
				Mode: "backing_object", BridgeEntity: "Guarantee", SourceLink: "guarantor", TargetLink: "borrower",
			}},
			{Type: "guarantor", SourceEntity: "Guarantee", TargetEntity: "Org", Cardinality: "N:1"},
			{Type: "borrower", SourceEntity: "Guarantee", TargetEntity: "Org", Cardinality: "N:1"},
		},
		GraphReasoning: &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{{
			ID: "release", Algorithm: "simulate", Label: "解除担保", Relations: []string{"guarantee"}, Direction: "both",
		}}},
	}
	_, err = db.ExecContext(ctx, `INSERT INTO entity(id,entity_type,tenant_id,identity_fields,props)
		VALUES ('A','Org','credit','{}','{"capital":500,"private":500}'),('B','Org','credit','{}','{}'),
			('G1','Guarantee','credit','{}','{"amount":90,"ratio":5123,"private":1}'),('G2','Guarantee','credit','{}','{"amount":50}');
		INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,review_state,effective_from,effective_to)
		VALUES ('g1a','credit','G1','guarantor','A','approved','2026-01-01T00:00:00Z','2027-01-01T00:00:00Z'),
			('g1b','credit','G1','borrower','B','approved','2026-01-01T00:00:00Z',NULL),
			('g2a','credit','G2','guarantor','A','approved','2026-01-01T00:00:00Z',NULL),
			('g2b','credit','G2','borrower','B','approved','2026-01-01T00:00:00Z',NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	svc := graphreasoning.New(db, snapshot.NewLive(model), nil)
	api := NewHandler(Deps{GraphReasoning: svc})
	call := func(tenant, path, body string, status int) graphreasoning.ScenarioInputs {
		t.Helper()
		method := http.MethodGet
		if body != "" {
			method = http.MethodPost
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/cognitive/graph-reasoning/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if tenant != "" {
			req.Header.Set("X-Org-Id", tenant)
			req.Header.Set("X-User-Id", "reviewer")
		}
		w := httptest.NewRecorder()
		api.ServeHTTP(w, req)
		if w.Code != status || strings.Contains(w.Body.String(), "private") || !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Fatalf("%s as %q returned %d: %s", path, tenant, w.Code, w.Body.String())
		}
		var out graphreasoning.ScenarioInputs
		if status == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	const inputs = "scenario-inputs?id=A&preset=release"
	call("", inputs, "", 401)
	call("other", inputs, "", 404)
	call("credit", inputs+"&entityType=Guarantee", "", 404)
	call("credit", "scenario-inputs?id=A&preset=unpublished", "", 400)
	bypass := call("credit", "scenario-inputs?id=G1&preset=release", "", 200)
	if len(bypass.Properties) != 0 || bypass.PropertyHint == "" {
		t.Fatal("backing amount editable outside its relationship")
	}
	call("credit", "query", `{"mode":"simulate","preset":"release","shock":{"entityId":"G1","property":"amount","overrideValue":100}}`, 400)
	call("credit", "query", `{"mode":"expand","seedIds":["A"],"relationShock":{"contractId":"G1","property":"amount","overrideValue":80}}`, 400)
	for _, suffix := range []string{"&scopeNodeId=", "&scopeNodeId=B", "&scopeNodeIds=A", "&scopeNodeId=%ZZ", "&id=B", "&as_of=bad"} {
		call("credit", inputs+suffix, "", 400)
	}
	in := call("credit", inputs+"&entityType=Org&scopeNodeId=A&scopeNodeId=B&as_of=2026-10-01T00:00:00Z", "", 200)
	if len(in.Properties) != 1 || in.Properties[0].Key != "capital" || in.Node.Properties["capital"] != 500.0 ||
		len(in.RelationProperties["G1"]) != 2 || len(in.RelationProperties["G2"]) != 1 ||
		len(in.Graph.Edges) != 1 || len(in.Graph.Edges[0].BackingSources) != 2 || !in.Graph.Edges[0].EvidenceMissing ||
		in.Graph.Edges[0].Properties["amount"] != 140.0 || in.BackingObjects["G1"].Properties["amount"] != 90.0 || in.BackingObjects["G2"].Properties["amount"] != 50.0 {
		t.Fatalf("wrong inputs %+v", in)
	}
	end := call("credit", inputs+"&as_of=2027-01-01T00:00:00Z", "", 200)
	if len(end.Graph.Edges) != 1 || len(end.BackingObjects) != 1 || end.BackingObjects["G2"].ID != "G2" || end.Graph.Edges[0].Properties["amount"] != 50.0 {
		t.Fatalf("expired backing: %+v", end)
	}
	call("credit", "query", `{"mode":"simulate","preset":"release","as_of":"2027-01-01T00:00:00Z","seedIds":["A"],"excludedBackingIds":["G1"]}`, 404)
	call("credit", "query", `{"mode":"simulate","preset":"release","shock":{"entityId":"A","property":"capital","deltaPctBps":100,"expectedValue":510}}`, 409)
	const base = `{"mode":"simulate","preset":"release","as_of":"2026-10-01T00:00:00Z","seedIds":["A"],"relationShock":`
	for _, bad := range []string{
		`{"contractId":"G1","property":"amount"}`,
		`{"contractId":"G1","property":"amount","deltaPctBps":0,"overrideValue":0}`,
		`{"contractId":"G1","edgeId":"g1a","property":"amount","deltaPctBps":100}`,
		`{"contractId":"G1","property":"amount","overrideValue":null}`,
		`{"contractId":"G1","property":"private","overrideValue":20}`,
		`{"contractId":"G1","property":"ratio","overrideValue":10001}`,
		`{"contractId":"G1","property":"amount","overrideValue":1},"excludedBackingIds":["G2"]`,
	} {
		call("credit", "query", base+bad+"}", 400)
	}
	call("credit", "query", base+`{"contractId":"G1","property":"amount","overrideValue":30,"expectedValue":88}}`, 409)
	call("credit", "query", base+`{"edgeId":"rel_backed:guarantee:A:B","property":"amount","overrideValue":30}}`, 404)
	adjusted := call("credit", "query", base+`{"contractId":"G1","property":"amount","overrideValue":0,"expectedValue":90}}`, 200)
	if len(adjusted.Graph.Edges) != 1 || adjusted.Graph.Edges[0].Properties["amount"] != 50.0 || len(adjusted.Graph.Edges[0].BackingSources) != 2 {
		t.Fatalf("editing one contract removed its neighbor or changed topology: %+v", adjusted.Graph)
	}
	rate := call("credit", "query", base+`{"contractId":"G1","property":"ratio","deltaPctBps":100,"expectedValue":5123}}`, 200)
	if len(rate.Graph.Edges) != 1 || rate.Graph.Edges[0].Properties["amount"] != 140.0 || rate.Graph.Edges[0].Properties["ratio"] != nil {
		t.Fatalf("rate was summed or baseline overwritten: %+v", rate.Graph)
	}
	detail, err := json.Marshal(rate.Graph.Edges[0].Properties["backing_properties"])
	if err != nil || string(detail) != `{"G1":{"ratio":5174}}` {
		t.Fatalf("wrong individual rate: %s, %v", detail, err)
	}
	reopened := call("credit", inputs+"&as_of=2026-10-01T00:00:00Z", "", 200)
	if reopened.BackingObjects["G1"].Properties["amount"] != 90.0 || reopened.BackingObjects["G1"].Properties["ratio"] != 5123.0 {
		t.Fatal("a read-only edit persisted in the database")
	}
	// Replay against the saved facts after a live value changes. Only current
	// permissions, never current amounts, may be consulted on this path.
	scope := graphreasoning.Scope{Tenant: "credit", DataTenant: "credit", Org: "credit", User: "reviewer"}
	canvas, err := svc.SaveGraph(ctx, scope, graphreasoning.GraphInstance{Name: "在保合同", NodeIDs: []string{"A", "B"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	frozen, err := svc.FreezeGraphAt(ctx, scope, graphreasoning.CanvasRef{GraphID: canvas.ID, Revision: canvas.Revision},
		time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE entity SET props='{"amount":60}' WHERE tenant_id='credit' AND id='G1'`); err != nil {
		t.Fatal(err)
	}
	expected := int64(90)
	projection, err := svc.QueryBranch(ctx, scope, frozen, graphreasoning.QueryRequest{
		Mode: "simulate", Preset: "release", SeedIDs: []string{"A"},
		RelationShock: &graphreasoning.RelationShockSpec{ContractID: "G1", Property: "amount", ExpectedValue: &expected, DeltaPctBps: -5000},
	})
	if err != nil || len(projection.Graph.Edges) != 1 || projection.Graph.Edges[0].Properties["amount"] != int64(95) {
		t.Fatalf("frozen branch must use 90/2 + 50: %+v %v", projection, err)
	}
}
