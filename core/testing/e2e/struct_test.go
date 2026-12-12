package e2e_test

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/transport"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/store/sqlite"
)

func TestStructReplacement(t *testing.T) {
	ctx := t.Context()
	model, err := loader.LoadYAML("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "struct.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := sqlite.NewRegistryStore(db)
	snap := snapshot.NewLive(model)
	gw := gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(store))
	handler := transport.NewHandler(transport.Deps{ObjectGateway: gw, Snapshot: snap})
	send := func(method, path, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	const asset = `{"entity_type":"Asset","tenant_id":"test","id":"asset","identity_fields":{"asset_id":"A"},"props":{"asset_id":"A","leases":`
	const first = `{"lessee":"甲","term":{"valid_from":"2024-02-29","valid_to":"2024-02-29"},"rent":{"currency":"CNY","amount_fen":9007199254740993}}`
	const second = `{"lessee":"乙","term":{"valid_from":"2025-01-01"}}`
	const original = "[" + first + "," + second + "]"
	send("POST", "/api/objects", asset+original+"}}", 201)
	check := func(version int64, expected string) {
		t.Helper()
		e, err := store.Get(ctx, "asset")
		if err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(e.Props["leases"])
		var want any
		dec := json.NewDecoder(strings.NewReader(expected))
		dec.UseNumber()
		if err := dec.Decode(&want); err != nil {
			t.Fatal(err)
		}
		canonical, _ := json.Marshal(want)
		if err != nil || e.Seq != version || string(got) != string(canonical) {
			t.Fatalf("seq=%d leases=%s error=%v", e.Seq, got, err)
		}
	}
	for _, tc := range []struct{ item, path string }{
		{`null`, "leases[1]"},
		{`{"lessee":"乙"}`, "leases[1].term"},
		{`{"lessee":"乙","term":{"valid_from":"2025-02-29"}}`, "leases[1].term.valid_from"},
		{`{"lessee":"乙","term":{"valid_from":"2026-01-01","valid_to":"2025-12-31"}}`, "leases[1].term.valid_to"},
		{`{"lessee":"乙","term":{"valid_from":"2025-01-01"},"rent":{"amount_fen":1}}`, "leases[1].rent.currency"},
		{`{"lessee":"乙","term":{"valid_from":"2025-01-01"},"extra":1}`, "leases[1].extra"},
	} {
		msg := send("PUT", "/api/objects/asset", asset+"["+second+","+tc.item+"]}}", 422)
		if !strings.Contains(msg, tc.path) {
			t.Errorf("expected %s: %s", tc.path, msg)
		}
		check(1, original)
	}
	send("PUT", "/api/objects/asset", asset+"["+second+"]}}", 200)
	check(2, "["+second+"]")
	send("PUT", "/api/objects/asset", asset+"[]}}", 200)
	check(3, "[]")
	send("POST", "/api/objects", `{"entity_type":"Organization","id":"org","tenant_id":"test","identity_fields":{"code":"O"},"props":{"code":"O","name":"甲"}}`, 201)
	const edge = `{"relation_type":"Ownership","tenant_id":"test","from_entity_id":"org","to_entity_id":"asset","properties":`
	msg := send("POST", "/api/relations", edge+`{"term":{"valid_from":"2025-01-01","valid_to":"2024-12-31"}}}`, 422)
	if !strings.Contains(msg, "term.valid_to") {
		t.Fatal(msg)
	}
	const price = `{"amount_fen":9007199254740993,"currency":"CNY"}`
	result := send("POST", "/api/relations", edge+`{"cost":`+price+`}}`, 201)
	var written gateway.RelationWriteResponse
	if err := json.Unmarshal([]byte(result), &written); err != nil {
		t.Fatal(err)
	}
	r, err := store.GetRelation(ctx, written.RelationID)
	if err != nil {
		t.Fatal(err)
	}
	value, err := json.Marshal(r.Props["cost"])
	if err != nil || string(value) != price {
		t.Fatalf("cost: %s %v", value, err)
	}
}
