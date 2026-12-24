package oag_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

// Consumers run this test from the downloaded module. The receipt must be
// derived from persisted, re-read edges and their evidence, never fixture IDs.
func TestGuaranteeContract(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := testsupabase.Open(t, "guarantees")
	must(err)
	must(supabase.Migrate(ctx, db))
	store := supabase.NewRegistryStore(db)
	sources := supabase.NewProvenanceStore(db)
	model := &schema.OntologyModel{Domain: "audit", Version: "1.0.0", EntityTypes: map[string]schema.EntityTypeDef{"Org": {ObjectKind: schema.ObjectKindEntity}}}
	for _, kind := range []string{"GUARANTEE", "COUNTER_GUARANTEE"} {
		model.Relations = append(model.Relations, schema.RelationDef{Type: kind, SourceEntity: "Org", TargetEntity: "Org", IdentityProps: []string{"contract_no"}, Properties: []schema.RelationPropDef{{Name: "contract_no", Type: "string"}, {Name: "amount_fen", Type: "money_fen"}}})
	}
	for _, id := range []string{"A", "B"} {
		must(store.Put(ctx, &registry.Entity{ID: id, TenantID: "credit", EntityType: "Org", LifecycleState: registry.LifecycleActive}))
	}
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ids := map[string]string{}
	for _, leg := range []struct {
		number, from, to, kind string
		fen                    int64
	}{{"out", "A", "B", "GUARANTEE", 1500500001}, {"back", "B", "A", "GUARANTEE", 1200500002}, {"counter", "A", "B", "COUNTER_GUARANTEE", 203}} {
		props := map[string]any{"contract_no": leg.number, "amount_fen": leg.fen}
		identity := []string{"contract_no"}
		id := registry.ComputeScopedRelationID(leg.kind, leg.from, leg.to, identity, props)
		doc := &provenance.Provenance{EntityID: id, Origin: provenance.Origin{SourceID: "M45", RawItemID: "doc-" + leg.number, EvidenceLocator: "p1-l1"}}
		must(sources.Record(ctx, doc))
		must(store.PutRelation(ctx, &registry.RelationInstance{
			ID: id, TenantID: "credit", FromEntityID: leg.from, ToEntityID: leg.to, RelationType: leg.kind,
			IdentityProps: identity, Props: props, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive,
			EffectiveFrom: at, ProvenanceRefs: []int64{doc.ID},
		}))
		ids[leg.number] = id
	}
	svc := oag.NewService(model, store, store)
	step := oag.TraversalStep{Direction: "out", RelationType: "GUARANTEE", TargetType: "Org"}
	ring, err := svc.Query(ctx, oag.QueryRequest{QueryType: oag.QueryGraphTraverse,
		Constraints: oag.Constraints{TenantID: "credit", AsOf: &at, PartialResultPolicy: "require_complete"},
		Traversal:   &oag.TraversalPlan{Seeds: []oag.TraversalSeed{{ObjectIDs: []string{"A"}}}, Steps: []oag.TraversalStep{step, step}},
		Output:      oag.Output{IncludeEvidence: true},
	})
	must(err)
	if ring.Partial || ring.Traversal == nil || ring.Traversal.Truncated || len(ring.Traversal.Paths) != 1 || len(ring.Evidence) != 2 || len(ring.Relations) != 2 {
		t.Fatal("expected one complete path and two verified edges")
	}
	path := ring.Traversal.Paths[0]
	if !slices.Equal(path.RelationIDs, []string{ids["out"], ids["back"]}) || len(path.Nodes) != 3 || path.Nodes[0].ObjectID != "A" || path.Nodes[1].ObjectID != "B" || path.Nodes[2].ObjectID != "A" {
		t.Fatalf("unexpected guarantee path: %+v", path)
	}
	byDoc := map[string]string{}
	for _, edge := range ring.Relations {
		for _, ev := range ring.Evidence {
			if ev.RelationID == edge.RelationID && ev.DocumentID == "doc-"+fmt.Sprint(edge.Properties["contract_no"]) && ev.Locator == "p1-l1" {
				byDoc[ev.DocumentID] = fmt.Sprint(edge.Properties["amount_fen"])
			}
		}
	}
	if byDoc["doc-out"] != "1500500001" || byDoc["doc-back"] != "1200500002" {
		t.Fatalf("wrong contract or amount: %v", byDoc)
	}
	t.Logf("GUARANTEE_CONTRACT paths=%d doc-out=%s doc-back=%s", len(ring.Traversal.Paths), byDoc["doc-out"], byDoc["doc-back"])
}
