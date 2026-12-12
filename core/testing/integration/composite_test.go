package integration_test

import (
	"encoding/json"
	"errors"
	"maps"
	"path/filepath"
	"testing"

	"dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/operational"
	"dintal.io/ontology/propjson"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlite"
)

func TestCompositeSourceThroughApproval(t *testing.T) {
	ctx := t.Context()
	m, err := loader.LoadYAML("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i := 0; i < 2; i++ {
		if err := sqlite.Migrate(ctx, db); err != nil {
			t.Fatal(err)
		}
	}
	const key = "registered_capital"
	org := m.EntityTypes["Organization"]
	p := org.Properties[key]
	p.TruthPolicy = &schema.TruthPolicyDef{AuthorityOrder: []string{"registry", "report"}, ResolutionStrategy: schema.TruthResolutionPriorityWithCheck, DeviationThreshold: "0.10"}
	org.Properties[key] = p
	snap := snapshot.NewLive(m)
	bindings := datasupply.NewMappingService(snap, sqlite.NewMappingStore(db), m.Version)
	save := func(entity string, b schema.SourceMappingDef, want bool) {
		t.Helper()
		result, err := bindings.UpsertMapping(ctx, entity, "designer", &b)
		if err != nil || result.Applied != want {
			t.Fatalf("save mapping %v: %+v %v", b, result, err)
		}
	}
	fields := map[string]string{"ccy": key + ".currency", "amt": key + ".amount_fen", "raw": key + ".raw_text"}
	for _, source := range []string{"registry", "report"} {
		save("Organization", schema.SourceMappingDef{Key: source, FieldMap: fields}, true)
	}
	for _, bad := range []map[string]string{{"amt": key + ".amount_fen"}, {"a": key, "ccy": key + ".currency"}, {"a": key + ".currency", "b": key + ".currency", "c": key + ".amount_fen"}, {"a": key + ".unknown"}} {
		save("Organization", schema.SourceMappingDef{Key: "registry", FieldMap: bad}, false)
	}
	listed, err := bindings.ListMappings(ctx, "Organization")
	if err != nil || len(listed) != 2 || !maps.Equal(listed[0].FieldMap, fields) {
		t.Fatal(listed, err)
	}
	save("Asset", schema.SourceMappingDef{Key: "lease", FieldMap: map[string]string{"json": "leases"}}, true)
	save("Asset", schema.SourceMappingDef{Key: "lease", FieldMap: map[string]string{"json": "leases[0].term"}}, false)
	leases, err := bindings.AssembleMapping(ctx, "Asset", "lease", map[string]any{"json": `[{"lessee":"甲","term":{"valid_from":"2020-01-01"}}]`})
	if err != nil || len(leases["leases"].([]any)) != 1 {
		t.Fatal(leases, err)
	}
	if _, err := bindings.AssembleMapping(ctx, "Organization", "registry", map[string]any{"amt": "100"}); err == nil {
		t.Fatal("missing currency accepted")
	}
	store := sqlite.NewRegistryStore(db)
	gw := gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(store))
	_, err = gw.CreateObject(ctx, gateway.ObjectWriteRequest{ID: "org", TenantID: "t", EntityType: "Organization", IdentityFields: map[string]any{"code": "X"}, Props: map[string]any{"code": "X", "name": "Example"}})
	if err != nil {
		t.Fatal(err)
	}
	ps := operational.NewSQLStore(db)
	c := operational.NewCoordinator(snap, ps, gateway.NewGatewayProposalApplier(gw))
	if _, err := c.CreateCase(ctx, &operational.DDCase{ID: "case", TenantID: "t", SubjectEntityID: "org", OwnerActorID: "author"}); err != nil {
		t.Fatal(err)
	}
	submit := func(id, a, b string) error {
		obs := propjson.Values{}
		for source, n := range map[string]string{"registry": a, "report": b} {
			row, err := bindings.AssembleMapping(ctx, "Organization", source, map[string]any{"ccy": "CNY", "amt": n, "raw": source})
			if err != nil {
				t.Fatal(err)
			}
			obs[source] = row[key]
		}
		_, err := c.SubmitProposal(ctx, &operational.ChangeProposal{ID: id, TenantID: "t", CaseID: "case", TargetKind: "entity", TargetType: "Organization", TargetEntityID: "org", ProposedByKind: "human", ProposedByID: "author", Truth: map[string]operational.CompositeEvidence{key: {Candidates: obs}}})
		return err
	}
	if submit("bad", "100", "89") == nil {
		t.Fatal("over tolerance")
	}
	if err := submit("p1", "100", "90"); err != nil {
		t.Fatal(err)
	}
	if err := submit("p2", "200", "199"); err != nil {
		t.Fatal(err)
	}
	saved, err := ps.GetProposal(ctx, "t", "p1")
	if err != nil || saved == nil || saved.ExpectedSeq == nil || *saved.ExpectedSeq != 1 || saved.Truth[key].Decision.Comparisons["report"] != "within_tolerance" {
		t.Fatal(saved, err)
	}
	accept := func(id string) error {
		_, err := c.AcceptAndApplyProposal(ctx, "t", id, "human", "reviewer", "ok")
		return err
	}
	if err := accept("p1"); err != nil {
		t.Fatal(err)
	}
	if err := accept("p2"); !errors.Is(err, operational.ErrProposalStateConflict) {
		t.Fatalf("stale: %v", err)
	}
	entity, err := store.Get(ctx, "org")
	if err != nil || entity.Seq != 2 {
		t.Fatal(entity, err)
	}
	value := entity.Props[key].(map[string]any)
	if value["raw_text"] != "registry" || value["amount_fen"] != json.Number("100") {
		t.Fatal(value)
	}

	_, err = gw.CreateObject(ctx, gateway.ObjectWriteRequest{ID: "asset", TenantID: "t", EntityType: "Asset", IdentityFields: map[string]any{"asset_id": "a"}, Props: map[string]any{"asset_id": "a"}})
	if err != nil {
		t.Fatal(err)
	}
	for i, val := range []any{leases["leases"], []any{}} {
		id := []string{"add", "clear"}[i]
		_, err = c.SubmitProposal(ctx, &operational.ChangeProposal{ID: id, TenantID: "t", CaseID: "case", TargetKind: "entity", TargetType: "Asset", TargetEntityID: "asset", ProposedByKind: "human", ProposedByID: "author", PatchProps: propjson.Values{"leases": val}})
		if err != nil {
			t.Fatal(err)
		}
		if err := accept(id); err != nil {
			t.Fatal(err)
		}
		asset, err := store.Get(ctx, "asset")
		if err != nil || len(asset.Props["leases"].([]any)) != 1-i {
			t.Fatal(asset, err)
		}
	}
	db.SetMaxOpenConns(1)
	for _, expected := range []int64{0, 1} {
		results := make(chan bool, 2)
		for i := range 2 {
			go func() {
				ok, e := store.PutIfSeq(ctx, &registry.Entity{TenantID: "t", ID: "race", EntityType: "Asset", Seq: expected + 1, Props: map[string]any{"asset_id": i}}, expected)
				if e != nil {
					t.Error(e)
				}
				results <- ok
			}()
		}
		first, second := <-results, <-results
		if first == second {
			t.Fatal("expected exactly one successful writer", expected)
		}
	}
}

func TestCompositePipelineRows(t *testing.T) {
	m, err := loader.LoadYAML("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	node := pipeline.DefinitionNode{OperatorRef: "knowledge.entity-map@1", Config: map[string]any{"field_map": "c -> registered_capital.currency;n -> registered_capital.amount_fen"}}
	inputs := map[string][][]pipeline.Row{"records": {{{"c": "CNY", "n": "9007199254740993"}, {"n": "1"}}}}
	out, handled, err := pipeline.ExecuteBuiltinRowsWithModel(node, pipeline.OntologyTarget{Kind: "entity", Ref: "Organization"}, inputs, m)
	if err != nil || !handled {
		t.Fatal(err)
	}
	data, err := json.Marshal(out["candidates"])
	var rows []pipeline.Row
	if err != nil || json.Unmarshal(data, &rows) != nil || len(rows) != 2 {
		t.Fatal(string(data), err)
	}
	if rows[0]["registered_capital"].(map[string]any)["amount_fen"] != json.Number("9007199254740993") || rows[1]["_sample_issue"] == nil || rows[1]["registered_capital"] != nil {
		t.Fatal(rows)
	}
}

func TestLeaseGrouping(t *testing.T) {
	ctx := t.Context()
	m, err := loader.LoadYAML("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "leases.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	bindings := datasupply.NewMappingService(snapshot.NewLive(m), sqlite.NewMappingStore(db), m.Version)
	b := schema.SourceMappingDef{Key: "rentals", BindsEntity: "Asset", Descriptor: map[string]string{"array_property": "leases", "array_order_by": "lease_id"}, IdentityMap: map[string]string{"asset": "asset_id"}, FieldMap: map[string]string{"name": "leases.lessee", "start": "leases.term.valid_from", "ccy": "leases.rent.currency", "amount": "leases.rent.amount_fen"}}
	saved, err := bindings.UpsertMapping(ctx, "Asset", "designer", &b)
	if err != nil || !saved.Applied {
		t.Fatal(saved, err)
	}
	listed, err := bindings.ListMappings(ctx, "Asset")
	if err != nil || len(listed) != 1 || !maps.Equal(listed[0].Descriptor, b.Descriptor) || !maps.Equal(listed[0].FieldMap, b.FieldMap) {
		t.Fatal(listed, err)
	}
	row := func(asset, id, name string, line int) map[string]any {
		return map[string]any{"asset": asset, "lease_id": id, "name": name, "start": "2026-01-01", "ccy": "CNY", "amount": "9007199254740993", "_source_row": line, "_source_path": "leases.csv"}
	}
	rows := []map[string]any{row("A", "02", "乙", 2), row("B", "01", "丙", 3), row("A", "01", "甲", 4)}
	groups, err := bindings.AssembleGroups(ctx, "Asset", "rentals", rows)
	if err != nil || len(groups) != 2 {
		t.Fatal(groups, err)
	}
	leases := groups[0].Props["leases"].([]any)
	if len(leases) != 2 || leases[0].(map[string]any)["lessee"] != "甲" || leases[1].(map[string]any)["lessee"] != "乙" || len(groups[1].Props["leases"].([]any)) != 1 {
		t.Fatal(groups)
	}
	if _, err := bindings.AssembleMapping(ctx, "Asset", "rentals", rows[0]); err == nil {
		t.Fatal("single row accepted")
	}
	for key, value := range map[string]string{"lease_id": "02", "asset": " ", "start": "2026-02-30", "amount": "1.5"} {
		bad := maps.Clone(rows[2])
		bad[key] = value
		if got, err := bindings.AssembleGroups(ctx, "Asset", "rentals", []map[string]any{rows[0], rows[1], bad}); err == nil || len(got) > 0 {
			t.Fatal(key, got, err)
		}
	}
	node := pipeline.DefinitionNode{OperatorRef: "knowledge.entity-map@1", Config: map[string]any{"array_property": "leases", "array_order_by": "lease_id", "field_map": "asset -> asset_id;name -> leases.lessee;start -> leases.term.valid_from;ccy -> leases.rent.currency;amount -> leases.rent.amount_fen"}}
	inputs := map[string][][]pipeline.Row{"records": {{rows[0], rows[1], rows[2]}}}
	out, handled, err := pipeline.ExecuteBuiltinRowsWithModel(node, pipeline.OntologyTarget{Kind: "entity", Ref: "entity://Asset"}, inputs, m)
	candidates := out["candidates"]
	if err != nil || !handled || len(candidates) != 2 || candidates[0]["_source_row"] != "4,2" {
		t.Fatal(out, err)
	}
	first := candidates[0]["leases"].([]any)[0].(map[string]any)
	if first["rent"].(map[string]any)["amount_fen"] != json.Number("9007199254740993") {
		t.Fatal(first)
	}
}
