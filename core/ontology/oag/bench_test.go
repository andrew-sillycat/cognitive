package oag_test

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlite"
)

func seedOAGBenchmarkGraph(b *testing.B, orgCount int) (*oag.Service, *schema.OntologyModel, time.Time) {
	b.Helper()
	ctx := b.Context()
	db, err := sqlite.Open(ctx, filepath.Join(b.TempDir(), "oag-bench.sqlite3"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = db.Close() })
	if err := sqlite.Migrate(ctx, db); err != nil {
		b.Fatal(err)
	}
	reg := sqlite.NewRegistryStore(db)
	prov := sqlite.NewProvenanceStore(db)

	model := &schema.OntologyModel{
		Domain:  "credit_bench",
		Version: "2.1.1",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Org": {
				ObjectKind: schema.ObjectKindEntity,
				Properties: map[string]schema.PropertyDef{
					"name":           {Type: "string"},
					"net_assets_fen": {Type: "money_fen"},
				},
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:          "GUARANTEE",
				SourceEntity:  "Org",
				TargetEntity:  "Org",
				IdentityProps: []string{"contract_no"},
				Properties: []schema.RelationPropDef{
					{Name: "contract_no", Type: "string"},
					{Name: "amount_fen", Type: "money_fen"},
				},
			},
		},
	}

	at := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < orgCount; i++ {
		id := fmt.Sprintf("ORG-%03d", i)
		if err := reg.Put(ctx, &registry.Entity{
			ID:             id,
			TenantID:       "credit",
			EntityType:     "Org",
			LifecycleState: registry.LifecycleActive,
			Props:          map[string]any{"name": id, "net_assets_fen": int64(5000000000 + i)},
		}); err != nil {
			b.Fatal(err)
		}
	}
	for i := 0; i < orgCount; i++ {
		from := fmt.Sprintf("ORG-%03d", i)
		to := fmt.Sprintf("ORG-%03d", (i+1)%orgCount)
		no := fmt.Sprintf("H-%03d", i)
		props := map[string]any{"contract_no": no, "amount_fen": int64(9007199254740993) + int64(i)}
		relID := registry.ComputeScopedRelationID("GUARANTEE", from, to, []string{"contract_no"}, props)
		doc := &provenance.Provenance{
			EntityID: relID,
			Origin:   provenance.Origin{SourceID: "M45", RawItemID: "doc-" + no, EvidenceLocator: "p1"},
		}
		if err := prov.Record(ctx, doc); err != nil {
			b.Fatal(err)
		}
		if err := reg.PutRelation(ctx, &registry.RelationInstance{
			ID:             relID,
			TenantID:       "credit",
			FromEntityID:   from,
			ToEntityID:     to,
			RelationType:   "GUARANTEE",
			IdentityProps:  []string{"contract_no"},
			Props:          props,
			ReviewState:    registry.ReviewApproved,
			LifecycleState: registry.LifecycleActive,
			EffectiveFrom:  at.Add(-24 * time.Hour),
			ProvenanceRefs: []int64{doc.ID},
		}); err != nil {
			b.Fatal(err)
		}
	}
	return oag.NewService(model, reg, reg), model, at
}

func BenchmarkOAGMultiHopTraverseSQLite(b *testing.B) {
	svc, _, at := seedOAGBenchmarkGraph(b, 120)
	step := oag.TraversalStep{Direction: "out", RelationType: "GUARANTEE", TargetType: "Org"}
	req := oag.QueryRequest{
		QueryType:   oag.QueryGraphTraverse,
		Constraints: oag.Constraints{TenantID: "credit", AsOf: &at, PartialResultPolicy: oag.PartialRequireComplete},
		Traversal: &oag.TraversalPlan{
			Seeds: []oag.TraversalSeed{{ObjectIDs: []string{"ORG-000", "ORG-030", "ORG-060"}}},
			Steps: []oag.TraversalStep{step, step, step},
		},
		Output: oag.Output{IncludeEvidence: true},
	}
	ctx := b.Context()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := svc.Query(ctx, req)
		if err != nil || res.Traversal == nil || len(res.Traversal.Paths) != 3 || len(res.Evidence) != 9 {
			b.Fatalf("unexpected traverse result: %+v %v", res, err)
		}
	}
}

func BenchmarkOAGRelationLookupWithEvidence(b *testing.B) {
	svc, _, at := seedOAGBenchmarkGraph(b, 90)
	req := oag.QueryRequest{
		QueryType:   oag.QueryRelationLookup,
		Target:      oag.Target{RelationTypes: []string{"GUARANTEE"}, Direction: "both"},
		Constraints: oag.Constraints{TenantID: "credit", AsOf: &at, Limit: 100, PartialResultPolicy: oag.PartialRequireComplete},
		Output:      oag.Output{IncludeEvidence: true},
	}
	ctx := b.Context()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := svc.Query(ctx, req)
		if err != nil || len(res.Relations) != 90 || len(res.Evidence) != 90 {
			b.Fatalf("unexpected relation lookup result: %+v %v", res, err)
		}
	}
}

func BenchmarkOAGGraphCatalogProjection(b *testing.B) {
	_, model, _ := seedOAGBenchmarkGraph(b, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cat := oag.GraphCatalog(model, "credit", nil)
		if len(cat) != 1 || len(cat["Org"].Links) != 2 {
			b.Fatalf("unexpected catalog: %+v", cat)
		}
	}
}
