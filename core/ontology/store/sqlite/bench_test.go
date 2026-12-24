package sqlite_test

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlite"
)

func BenchmarkSQLiteReadRelationsWithEvidence(b *testing.B) {
	ctx := b.Context()
	db, err := sqlite.Open(ctx, filepath.Join(b.TempDir(), "bench-rel.sqlite3"))
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		b.Fatal(err)
	}

	store := sqlite.NewRegistryStore(db)
	prov := sqlite.NewProvenanceStore(db)
	model := guaranteeParityModel()
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	const tenant = "bench-tenant"
	for i := 0; i < 60; i++ {
		if err := store.Put(ctx, &registry.Entity{
			ID: fmt.Sprintf("ORG-%03d", i), TenantID: tenant, EntityType: "Organization", LifecycleState: registry.LifecycleActive,
		}); err != nil {
			b.Fatal(err)
		}
	}
	for i := 0; i < 120; i++ {
		from := fmt.Sprintf("ORG-%03d", i%60)
		to := fmt.Sprintf("ORG-%03d", (i+1)%60)
		no := fmt.Sprintf("C-%04d", i)
		props := map[string]any{"contract_no": no, "amount_fen": int64(1000000000 + i)}
		id := registry.ComputeScopedRelationID("GUARANTEE", from, to, []string{"contract_no"}, props)
		doc := &provenance.Provenance{
			EntityID: id,
			Origin:   provenance.Origin{SourceID: "M45", RawItemID: "doc-" + no, EvidenceLocator: "p1"},
		}
		if err := prov.Record(ctx, doc); err != nil {
			b.Fatal(err)
		}
		if err := store.PutRelation(ctx, &registry.RelationInstance{
			ID: id, TenantID: tenant, FromEntityID: from, ToEntityID: to, RelationType: "GUARANTEE",
			Props: props, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive,
			EffectiveFrom: at.Add(-time.Hour), ProvenanceRefs: []int64{doc.ID},
		}); err != nil {
			b.Fatal(err)
		}
	}
	plan := query.RelationPlan{
		Tenant:  tenant,
		Catalog: oag.GraphCatalog(model, tenant, nil),
		Selection: query.RelationSelection{
			Direction:     "both",
			RelationTypes: []string{"GUARANTEE"},
			At:            at,
		},
		Limit:    150,
		Evidence: true,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		links, err := store.ReadRelations(ctx, plan)
		if err != nil || len(links) != 120 {
			b.Fatalf("expected 120 links, got %d (%v)", len(links), err)
		}
	}
}
