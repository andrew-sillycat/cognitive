package e2e_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/transport"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/operational"
	"dintal.io/ontology/store/sqlite"
)

func TestMoneyWriteAndProposal(t *testing.T) {
	ctx := t.Context()
	model, err := loader.LoadYAML("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "money.db"))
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
	proposals := operational.NewSQLStore(db)
	coord := operational.NewCoordinator(snap, proposals, gateway.NewGatewayProposalApplier(gw))
	handler := transport.NewHandler(transport.Deps{ObjectGateway: gw, Snapshot: snap, Operational: coord})
	write := func(method, path, capital string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(`{"entity_type":"Organization","tenant_id":"test","identity_fields":{"code":"ORG-001"},"props":{"code":"ORG-001","name":"示例企业甲","registered_capital":`+capital+`}}`))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s: %d %s", method, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	body := write(http.MethodPost, "/api/objects", `{"currency":"USD","amount_fen":0,"raw_text":"old"}`, 201)
	var created gateway.ObjectWriteResponse
	if err := json.Unmarshal([]byte(body), &created); err != nil || created.ID == "" {
		t.Fatal(body, err)
	}
	path := "/api/objects/" + created.ID
	for _, bad := range []string{`{"amount_fen":2}`, `{}`, `null`, `{"currency":"CNY","amount_fen":1.0}`, `{"currency":"CNY","amount_fen":1e3}`, `{"currency":"CNY","amount_fen":9223372036854775808}`, `{"currency":"CNY","amount_fen":1,"extra":true}`} {
		if msg := write(http.MethodPut, path, bad, 422); !strings.Contains(msg, "registered_capital") {
			t.Fatal(msg)
		}
	}
	check := func(seq int64, want string) {
		t.Helper()
		e, err := store.Get(ctx, created.ID)
		if err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(e.Props["registered_capital"])
		if err != nil || e.Seq != seq || string(got) != want {
			t.Fatalf("version %d value %s err %v", e.Seq, got, err)
		}
	}
	check(1, `{"amount_fen":0,"currency":"USD","raw_text":"old"}`)
	const amount = `{"amount_fen":9007199254740993,"currency":"CNY"}`
	write(http.MethodPut, path, amount, 200)
	check(2, amount)
	if _, err := coord.CreateCase(ctx, &operational.DDCase{ID: "case", TenantID: "test", OwnerActorID: "reviewer", SubjectEntityID: created.ID}); err != nil {
		t.Fatal(err)
	}
	const nextAmount = `{"amount_fen":9007199254740995,"currency":"CNY"}`
	var proposal operational.ChangeProposal
	if err := json.Unmarshal([]byte(`{"id":"p","case_id":"case","tenant_id":"test","target_kind":"entity","target_type":"Organization","proposed_by_id":"author","proposed_by_kind":"human","patch_props":{"registered_capital":`+nextAmount+`}}`), &proposal); err != nil {
		t.Fatal(err)
	}
	proposal.TargetEntityID = created.ID
	complete := proposal.PatchProps
	for _, patch := range []map[string]any{{"registered_capital.amount_fen": 1}, {"registered_capital": map[string]any{"amount_fen": 1}}} {
		proposal.PatchProps = patch
		if _, err := coord.SubmitProposal(ctx, &proposal); err == nil || !strings.Contains(err.Error(), "registered_capital") {
			t.Fatalf("invalid proposal: %v", err)
		}
	}
	proposal.PatchProps = complete
	if _, err := coord.SubmitProposal(ctx, &proposal); err != nil {
		t.Fatal(err)
	}
	stored, err := proposals.GetProposal(ctx, "test", "p")
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(stored.PatchProps["registered_capital"])
	if err != nil || string(got) != nextAmount {
		t.Fatalf("proposal round trip: %s %v", got, err)
	}
	check(2, amount)

	if _, err := coord.AcceptAndApplyProposal(ctx, "test", "p", "human", "reviewer", "核实通过"); err != nil {
		t.Fatal(err)
	}
	check(3, nextAmount)
}
