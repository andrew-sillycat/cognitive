package graphreasoning_test

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestGuaranteeOSSAndOAG(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	db, err := testsupabase.Open(t, "")
	must(err)
	must(supabase.Migrate(ctx, db))
	_, err = db.ExecContext(ctx, "ALTER TABLE entity_relation ADD CONSTRAINT old_effective UNIQUE (from_entity_id, relation_type, to_entity_id, effective_from); CREATE UNIQUE INDEX IF NOT EXISTS uq_entity_relation_effective ON entity_relation (from_entity_id, relation_type, to_entity_id, effective_from)")
	must(err)
	must(supabase.Migrate(ctx, db))
	must(supabase.Migrate(ctx, db))
	model := &schema.OntologyModel{Domain: "audit", Version: "1.0.0", EntityTypes: map[string]schema.EntityTypeDef{"Org": {ObjectKind: schema.ObjectKindEntity}}, Relations: []schema.RelationDef{{Type: "guarantee", SourceEntity: "Org", TargetEntity: "Org", IdentityProps: []string{"contract_no"}, Properties: []schema.RelationPropDef{{Name: "amount_fen", Type: "money_fen"}}}}}
	snap := snapshot.NewLive(model)
	sets, err := objectset.New(ctx, db, snap)
	must(err)
	g := graphreasoning.New(db, snap, sets)
	reg := supabase.NewRegistryStore(db)
	api := oag.NewService(model, reg, reg)
	at, err := time.Parse(time.RFC3339, "2026-01-01T00:00:00Z")
	must(err)
	earlier := at.Add(-24 * time.Hour)
	later := at.Add(24 * time.Hour)
	for _, id := range []string{"A", "valid", "expired", "future", "pending", "rejected", "inbound", "next"} {
		_, err = db.ExecContext(ctx, "INSERT INTO entity(id,tenant_id,entity_type,lifecycle_state,identity_fields,props) VALUES ($1,'t','Org','active','{}','{}')", id)
		must(err)
	}
	for _, r := range []struct {
		src, dst, state string
		start           time.Time
		end             *time.Time
	}{
		{"A", "valid", "approved", earlier, nil}, {"A", "expired", "approved", earlier, &at}, {"A", "future", "approved", later, nil}, {"A", "pending", "pending", earlier, nil}, {"A", "rejected", "rejected", earlier, nil}, {"inbound", "A", "approved", earlier, nil}, {"valid", "next", "approved", earlier, nil},
	} {
		id := r.src + "-" + r.dst
		p := &provenance.Provenance{EntityID: id, Origin: provenance.Origin{SourceID: "contracts", RawItemID: "doc-" + id, EvidenceLocator: "page 1"}}
		must(supabase.NewProvenanceStore(db).Record(ctx, p))
		must(reg.PutRelation(ctx, &registry.RelationInstance{ProvenanceRefs: []int64{p.ID}, ID: r.src + "-" + r.dst, TenantID: "t", FromEntityID: r.src, ToEntityID: r.dst, RelationType: "guarantee", ReviewState: r.state, LifecycleState: registry.LifecycleActive, EffectiveFrom: r.start, EffectiveTo: r.end, Props: map[string]any{"contract_no": r.dst}}))
	}
	scope := objectset.Scope{Tenant: "t", Org: "dept", User: "u", DataTenant: "t"}
	want := map[string]string{"graph.outbound": "A-valid", "graph.both": "A-valid,inbound-A", "ObjectSet.outgoing": "valid", "OAG.relation_lookup": "A-valid", "OAG.neighborhood": "A-valid,inbound-A", "OAG.by_relation_id(A-valid)": "A-valid", "OAG.traverse.one": "valid"}
	emit := func(name string, s []string) {
		t.Helper()
		sort.Strings(s)
		if v := strings.Join(s, ","); v != want[name] {
			t.Errorf("%s got %s want %s", name, v, want[name])
		}
	}
	for _, dir := range []string{"outbound", "both"} {
		res, err := g.Query(ctx, scope, graphreasoning.QueryRequest{Mode: "expand", MaxHops: 1, AsOf: at.Format(time.RFC3339), Direction: dir, SeedIDs: []string{"A"}})
		must(err)
		ids := []string{}
		for _, e := range res.Graph.Edges {
			ids = append(ids, e.ID)
		}
		emit("graph."+dir, ids)
	}
	reader := sets.Reader(scope)
	reader.AsOf = at
	set := query.ObjectSet{EntityType: "Org", IDs: []string{"A"}, Traversals: []query.Traversal{{RelationType: "guarantee", Direction: "outgoing", TargetType: "Org"}}}
	res, err := reader.Execute(ctx, &set)
	must(err)
	ids := []string{}
	for _, e := range res.Entities {
		ids = append(ids, e["primaryKey"].(string))
	}
	emit("ObjectSet.outgoing", ids)
	req := oag.QueryRequest{Target: oag.Target{ObjectIDs: []string{"A"}, RelationTypes: []string{"guarantee"}}, Constraints: oag.Constraints{TenantID: "t", AsOf: &at, ValidAt: &at}}
	for _, qt := range []oag.QueryType{oag.QueryRelationLookup, oag.QueryNeighborhood} {
		req.QueryType = qt
		result, e := api.Query(ctx, req)
		must(e)
		ids := []string{}
		for _, edge := range result.Relations {
			ids = append(ids, edge.RelationID)
		}
		emit("OAG."+string(qt), ids)
	}
	req.QueryType = oag.QueryRelationLookup
	req.Target = oag.Target{RelationIDs: []string{"A-valid"}}
	r, err := api.Query(ctx, req)
	must(err)
	ids = nil
	for _, e := range r.Relations {
		ids = append(ids, e.RelationID)
	}
	emit("OAG.by_relation_id(A-valid)", ids)
	req.Target = oag.Target{}
	req.QueryType = oag.QueryGraphTraverse
	req.Traversal = &oag.TraversalPlan{Seeds: []oag.TraversalSeed{{ObjectIDs: []string{"A"}}}, Steps: []oag.TraversalStep{{StepID: "one", Direction: "out", RelationType: "guarantee", TargetType: "Org"}}}
	r, err = api.Query(ctx, req)
	must(err)
	ids = nil
	for _, p := range r.Traversal.Paths {
		ids = append(ids, p.Nodes[len(p.Nodes)-1].EntityID)
	}
	emit("OAG.traverse.one", ids)
	req.Traversal.Steps = append(req.Traversal.Steps, oag.TraversalStep{StepID: "two", Direction: "out", RelationType: "guarantee", TargetType: "Org"})
	r, err = api.Query(ctx, req)
	must(err)
	if len(r.Traversal.Paths) != 1 || len(r.Traversal.Paths[0].Nodes) != 3 {
		t.Errorf("incomplete path %+v", r.Traversal.Paths)
	}
	for _, qt := range []oag.QueryType{oag.QueryEvidenceLookup, oag.QueryExplain} {
		got, e := api.Query(ctx, oag.QueryRequest{QueryType: qt, Target: oag.Target{RelationIDs: []string{"A-valid", "A-expired", "A-rejected"}}, Constraints: req.Constraints})
		if e != nil || len(got.Evidence) != 1 {
			t.Errorf("%s evidence=%+v err=%v", qt, got, e)
		}
	}
	for _, number := range []string{"1", "2"} {
		entry := &registry.RelationInstance{TenantID: "t", FromEntityID: "next", ToEntityID: "valid", RelationType: "guarantee", ReviewState: "approved", LifecycleState: registry.LifecycleActive, EffectiveFrom: earlier, IdentityProps: []string{"contract_no"}, Props: map[string]any{"contract_no": number, "amount_fen": int64(9007199254740993)}}
		err := reg.PutRelation(ctx, entry)
		if err != nil {
			t.Errorf("parallel contract %s: %v", number, err)
			continue
		}
		must(reg.PutRelation(ctx, entry))
	}
	req.QueryType = oag.QueryRelationLookup
	req.Target = oag.Target{ObjectIDs: []string{"next"}}
	req.Traversal = nil
	r, err = api.Query(ctx, req)
	must(err)
	if len(r.Relations) != 2 {
		t.Fatalf("expected two contracts, got %d", len(r.Relations))
	}
	for _, edge := range r.Relations {
		if edge.Properties["amount_fen"] != json.Number("9007199254740993") || edge.ExactProperties["amount_fen"] != "9007199254740993" {
			t.Fatal("lost precision above 2^53")
		}
	}
	t.Log("OSS, OAG and graph agree on A-valid at 2026-01-01, inbound edge preserved, parallel contracts=2 after retry")
	req.Output.IncludeEvidence = true
	req.Constraints.Limit = 1
	r, err = api.Query(ctx, req)
	must(err)
	if len(r.Relations) != 1 || !r.Partial || len(r.Warnings) != 2 || len(r.Evidence) != 0 {
		t.Fatalf("truncation or missing evidence not reported: %+v", r)
	}
	req.Constraints.Limit = 20
	req.Constraints.PartialResultPolicy = oag.PartialRequireComplete
	if _, err = api.Query(ctx, req); err == nil {
		t.Fatal("accepted missing evidence")
	}
	req.Target = oag.Target{ObjectIDs: []string{"A"}, EntityTypes: []string{"Org"}, Direction: "in"}
	req.Constraints.RelationFilter = "Org"
	r, err = api.Query(ctx, req)
	must(err)
	if len(r.Relations) != 1 || r.Relations[0].RelationID != "inbound-A" || len(r.Evidence) != 1 {
		t.Fatal("typed inbound selection")
	}
	req.Constraints.RelationFilter = "Other"
	r, err = api.Query(ctx, req)
	must(err)
	if len(r.Relations) != 0 {
		t.Fatal("ignored neighbor type")
	}
	req.Constraints.RelationFilter = ""
	for _, target := range []oag.Target{
		{ObjectIDs: []string{}}, {EntityTypes: []string{}}, {RelationIDs: []string{}}, {RelationTypes: []string{}},
		{ObjectIDs: []string{"A"}, EntityTypes: []string{"Other"}, Direction: "both"},
		{ObjectIDs: []string{"A"}, RelationIDs: []string{"valid-next"}, Direction: "both"},
	} {
		req.Target = target
		r, err = api.Query(ctx, req)
		must(err)
		if len(r.Relations)+len(r.Evidence) != 0 {
			t.Fatalf("scope widened: %+v", target)
		}
	}
	for _, target := range []oag.Target{{Direction: "invalid"}, {Layers: []string{"L2_ONTOLOGY"}}} {
		req.Target = target
		if _, err = api.Query(ctx, req); err == nil {
			t.Fatalf("unsafe selection: %+v", target)
		}
	}
	req.Target = oag.Target{RelationIDs: []string{"A-valid"}}
	req.Constraints.ValidAt = &later
	if _, err = api.Query(ctx, req); err == nil {
		t.Fatal("accepted conflicting clocks")
	}
	req.Constraints.ValidAt = &at
	// A stale upstream pointer for a different contract must not resolve.
	_, err = db.ExecContext(ctx, "UPDATE entity_relation SET provenance_refs=(SELECT provenance_refs FROM entity_relation WHERE relation_id='inbound-A') WHERE relation_id='A-valid'")
	must(err)
	req.QueryType = oag.QueryEvidenceLookup
	req.Constraints.PartialResultPolicy = oag.PartialAllowWithWarnings
	r, err = api.Query(ctx, req)
	must(err)
	if !r.Partial || len(r.Evidence) != 0 || len(r.Relations) != 1 || len(r.Relations[0].ProvenanceRefs) != 0 {
		t.Fatalf("cross-contract evidence: %+v", r)
	}
	_, err = db.ExecContext(ctx, "UPDATE entity SET tenant_id='other' WHERE id='valid'")
	must(err)
	r, err = api.Query(ctx, req)
	must(err)
	if len(r.Relations) != 0 || len(r.Evidence) != 0 {
		t.Fatal("foreign endpoint exposed")
	}
}
