package sqlite_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/graphwalk"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/cypherlite"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlite"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestMain(m *testing.M) { os.Exit(testsupabase.Run(m)) }

type dualRuntimeHarness struct {
	name       string
	reg        registry.RegistryStore
	rel        registry.RelationStore
	relSource  query.RelationSource
	prov       provenance.Tracker
	cylPath    string
	openSnap   func(query.SnapshotInput) (*query.Snapshot, error)
	boundaryFn func(ctx context.Context, tenant string, cat query.Catalog, ids []string, kind string, at time.Time) ([]string, error)
}

func openSQLiteHarness(t *testing.T) dualRuntimeHarness {
	t.Helper()
	ctx := t.Context()
	dir := t.TempDir()
	db, err := sqlite.Open(ctx, filepath.Join(dir, "claw-local.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := sqlite.NewRegistryStore(db)
	return dualRuntimeHarness{
		name:      "sqlite+cypherlite",
		reg:       store,
		rel:       store,
		relSource: store,
		prov:      sqlite.NewProvenanceStore(db),
		cylPath:   filepath.Join(dir, "claw-graph.cyl"),
		openSnap: func(in query.SnapshotInput) (*query.Snapshot, error) {
			return query.NewSQLiteSnapshot(db, in)
		},
		boundaryFn: func(ctx context.Context, tenant string, cat query.Catalog, ids []string, kind string, at time.Time) ([]string, error) {
			return store.RelationBoundary(ctx, tenant, cat, ids, kind, at)
		},
	}
}

func openSupabaseHarness(t *testing.T, tag string) dualRuntimeHarness {
	t.Helper()
	ctx := t.Context()
	dir := t.TempDir()
	db, err := testsupabase.Open(t, tag)
	if err != nil {
		t.Fatal(err)
	}
	if err := supabase.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := supabase.NewRegistryStore(db)
	wrapped := sqlutil.Wrap(db)
	return dualRuntimeHarness{
		name:      "supabase+cypherlite",
		reg:       store,
		rel:       store,
		relSource: store,
		prov:      supabase.NewProvenanceStore(db),
		cylPath:   filepath.Join(dir, "server-graph.cyl"),
		openSnap: func(in query.SnapshotInput) (*query.Snapshot, error) {
			return query.NewSnapshot(wrapped, in)
		},
		boundaryFn: func(ctx context.Context, tenant string, cat query.Catalog, ids []string, kind string, at time.Time) ([]string, error) {
			return query.RelationBoundary(ctx, wrapped, tenant, cat, ids, kind, at)
		},
	}
}

type canonicalEdgeReceipt struct {
	ID         string
	Kind       string
	From, To   string
	ContractNo string
	ExactFen   string
	DocID      string
	Locator    string
}

type parityReceipt struct {
	// Case 1: 互保闭环、>53-bit 精确分金额、反担保与未审候选排除
	MutualPaths   [][]string
	MutualEdgeIDs [][]string
	MutualEdges   []canonicalEdgeReceipt
	CylCyclePaths [][]string
	CylTotalFen   int64

	// Case 2: 平行多笔担保（ObjectSet 集合去重汇总 vs OAG 逐笔多边保留）
	ParallelSetMembers []string
	ParallelSetSumFen  string
	ParallelOAGEdges   []canonicalEdgeReceipt

	// Case 3: 微秒级历史时点切面 [effective_from, effective_to)
	EdgesAtT1 []string
	EdgesAtT2 []string
}

func guaranteeParityModel() *schema.OntologyModel {
	model := &schema.OntologyModel{
		Domain:  "credit_dd",
		Version: "2.1.1",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				ObjectKind: schema.ObjectKindEntity,
				Properties: map[string]schema.PropertyDef{
					"org_name":       {Type: "string"},
					"net_assets_fen": {Type: "money_fen"},
				},
			},
		},
	}
	for _, kind := range []string{"GUARANTEE", "COUNTER_GUARANTEE"} {
		model.Relations = append(model.Relations, schema.RelationDef{
			Type:          kind,
			SourceEntity:  "Organization",
			TargetEntity:  "Organization",
			IdentityProps: []string{"contract_no"},
			Properties: []schema.RelationPropDef{
				{Name: "contract_no", Type: "string"},
				{Name: "amount_fen", Type: "money_fen"},
			},
		})
	}
	return model
}

// TestDualRuntimeGuaranteeParity enforces INV-10 across three guarantee & due-diligence
// cases on both SQLite+CypherLite (Claw standalone) and Supabase+CypherLite (Server).
func TestDualRuntimeGuaranteeParity(t *testing.T) {
	model := guaranteeParityModel()
	runSuite := func(t *testing.T, h dualRuntimeHarness) parityReceipt {
		t.Helper()
		ctx := t.Context()
		const tenant = "njcb-credit"

		orgs := []struct {
			id, name string
			assets   int64
		}{
			{"ORG-A", "甲精密制造", 9007199254740993},
			{"ORG-B", "乙新材料", 6800000000},
			{"ORG-C", "丙供应链", 4200000000},
		}
		for _, o := range orgs {
			if err := h.reg.Put(ctx, &registry.Entity{
				ID:             o.id,
				TenantID:       tenant,
				EntityType:     "Organization",
				LifecycleState: registry.LifecycleActive,
				Props: map[string]any{
					"org_name":       o.name,
					"net_assets_fen": o.assets,
				},
			}); err != nil {
				t.Fatalf("%s put entity %s: %v", h.name, o.id, err)
			}
		}

		t0 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
		t1 := time.Date(2026, 6, 1, 12, 0, 0, 500000, time.UTC) // T1: H04 still active (until T2)
		t2 := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)       // T2: H04 expired at exact boundary

		type seedLeg struct {
			no, from, to, kind, review string
			fen                        int64
			start                      time.Time
			end                        *time.Time
		}
		legs := []seedLeg{
			// Case 1: 甲 ⇄ 乙 互保闭环（含 >53-bit 精确分金额）+ 反担保 + 未核实候选边
			{"H-AB-01", "ORG-A", "ORG-B", "GUARANTEE", registry.ReviewApproved, 9007199254740993, t0, nil},
			{"H-BA-01", "ORG-B", "ORG-A", "GUARANTEE", registry.ReviewApproved, 1250000000, t0, nil},
			{"H-COUNTER-01", "ORG-A", "ORG-B", "COUNTER_GUARANTEE", registry.ReviewApproved, 500000000, t0, nil},
			{"H-UNVERIFIED", "ORG-B", "ORG-C", "GUARANTEE", registry.ReviewPending, 880000000, t0, nil},
			// Case 2: 甲 → 丙 平行两笔有效担保（H01, H02）
			{"H-AC-01", "ORG-A", "ORG-C", "GUARANTEE", registry.ReviewApproved, 300000001, t0, nil},
			{"H-AC-02", "ORG-A", "ORG-C", "GUARANTEE", registry.ReviewApproved, 400000002, t0, nil},
			// Case 3: 丙 → 乙 阶段性担保，精确在 T2 失效（半开区间 [t0, t2)）
			{"H-CB-TEMP", "ORG-C", "ORG-B", "GUARANTEE", registry.ReviewApproved, 600000000, t0, &t2},
		}

		for _, leg := range legs {
			props := map[string]any{"contract_no": leg.no, "amount_fen": leg.fen}
			identity := []string{"contract_no"}
			relID := registry.ComputeScopedRelationID(leg.kind, leg.from, leg.to, identity, props)
			doc := &provenance.Provenance{
				EntityID: relID,
				Origin: provenance.Origin{
					SourceID:        "M45",
					RawItemID:       "contract-" + leg.no,
					EvidenceLocator: "page-3#row-" + leg.no,
				},
			}
			if err := h.prov.Record(ctx, doc); err != nil {
				t.Fatalf("%s record provenance %s: %v", h.name, leg.no, err)
			}
			if err := h.rel.PutRelation(ctx, &registry.RelationInstance{
				ID:             relID,
				TenantID:       tenant,
				FromEntityID:   leg.from,
				ToEntityID:     leg.to,
				RelationType:   leg.kind,
				IdentityProps:  identity,
				Props:          props,
				Confidence:     1.0,
				ReviewState:    leg.review,
				LifecycleState: registry.LifecycleActive,
				EffectiveFrom:  leg.start,
				EffectiveTo:    leg.end,
				ProvenanceRefs: []int64{doc.ID},
			}); err != nil {
				t.Fatalf("%s put relation %s: %v", h.name, leg.no, err)
			}
		}

		svc := oag.NewService(model, h.reg, h.rel)
		var out parityReceipt

		// --- Case 1: OAG 2-hop mutual guarantee ring + evidence + exact integer ---
		step := oag.TraversalStep{Direction: "out", RelationType: "GUARANTEE", TargetType: "Organization"}
		ring, err := svc.Query(ctx, oag.QueryRequest{
			QueryType: oag.QueryGraphTraverse,
			Constraints: oag.Constraints{
				TenantID:            tenant,
				AsOf:                &t2,
				PartialResultPolicy: oag.PartialRequireComplete,
			},
			Traversal: &oag.TraversalPlan{
				Seeds: []oag.TraversalSeed{{ObjectIDs: []string{"ORG-A"}}},
				Steps: []oag.TraversalStep{step, step},
			},
			Output: oag.Output{IncludeEvidence: true},
		})
		if err != nil {
			t.Fatalf("%s OAG traverse: %v", h.name, err)
		}
		if ring.Partial || ring.Traversal == nil || ring.Traversal.Truncated {
			t.Fatalf("%s expected complete non-truncated ring, got %+v", h.name, ring)
		}
		for _, p := range ring.Traversal.Paths {
			nodes := make([]string, len(p.Nodes))
			for i, n := range p.Nodes {
				nodes[i] = n.ObjectID
			}
			out.MutualPaths = append(out.MutualPaths, nodes)
			out.MutualEdgeIDs = append(out.MutualEdgeIDs, slices.Clone(p.RelationIDs))
		}
		out.MutualEdges = canonicalizeOAGEdges(ring)

		// Project authorized edges at T2 into CypherLite using interned ordinals
		// (matching native_projection.go: never concatenating app identifiers into Cypher)
		// and run graphwalk.Cycles over the read-back directed arcs.
		cyl, err := cypherlite.OpenProjection(h.cylPath)
		if err != nil {
			t.Fatalf("%s open cypherlite: %v", h.name, err)
		}
		defer cyl.Close()
		allGuarantees, err := svc.Query(ctx, oag.QueryRequest{
			QueryType:   oag.QueryRelationLookup,
			Target:      oag.Target{RelationTypes: []string{"GUARANTEE"}, Direction: "both"},
			Constraints: oag.Constraints{TenantID: tenant, AsOf: &t2, Limit: 50, PartialResultPolicy: oag.PartialRequireComplete},
			Output:      oag.Output{IncludeEvidence: true},
		})
		if err != nil {
			t.Fatalf("%s OAG relation lookup: %v", h.name, err)
		}
		if err := cyl.BeginImport(); err != nil {
			t.Fatalf("%s cyl begin import: %v", h.name, err)
		}
		ordinals := map[string]int64{}
		names := []string{}
		intern := func(id string) int64 {
			if n, ok := ordinals[id]; ok {
				return n
			}
			n := int64(len(names) + 1)
			names = append(names, id)
			ordinals[id] = n
			return n
		}
		seenNodes := map[int64]bool{}
		var patterns []string
		params := map[string]any{"__query_start_ms__": int64(0)}
		for idx, r := range allGuarantees.Relations {
			var fen int64
			if num, ok := r.Properties["amount_fen"].(json.Number); ok {
				fen, err = num.Int64()
				if err != nil {
					t.Fatalf("%s amount_fen int64: %v", h.name, err)
				}
			}
			u, v := intern(r.FromObjectID), intern(r.ToObjectID)
			for _, n := range []int64{u, v} {
				if !seenNodes[n] {
					patterns = append(patterns, fmt.Sprintf("(v%d:Object {idx:%d})", n, n))
					seenNodes[n] = true
				}
			}
			fkey := fmt.Sprintf("f%d", idx)
			params[fkey] = fen
			patterns = append(patterns, fmt.Sprintf("(v%d)-[:ARC {amount_fen: $%s}]->(v%d)", u, fkey, v))
		}
		if _, _, err := cyl.Exec("CREATE "+strings.Join(patterns, ","), params); err != nil {
			t.Fatalf("%s cyl batch create: %v", h.name, err)
		}
		if err := cyl.CommitImport(); err != nil {
			t.Fatalf("%s cyl commit import: %v", h.name, err)
		}
		rows, _, err := cyl.Exec("MATCH (a)-[g:ARC]->(b) RETURN a.idx AS src, b.idx AS dst, g.amount_fen AS fen", nil)
		if err != nil {
			t.Fatalf("%s cyl match: %v", h.name, err)
		}
		type cylArc struct{ to string }
		adj := map[string][]cylArc{}
		for _, row := range rows {
			sIdx, _ := row["src"].(int64)
			dIdx, _ := row["dst"].(int64)
			fen, _ := row["fen"].(int64)
			out.CylTotalFen += fen
			src, dst := names[sIdx-1], names[dIdx-1]
			adj[src] = append(adj[src], cylArc{to: dst})
		}
		if err := graphwalk.Cycles(ctx, adj, func(a cylArc) string { return a.to }, graphwalk.Options{MaxHops: 3, ByNodes: true}, func(nodes []string, _ []cylArc) {
			out.CylCyclePaths = append(out.CylCyclePaths, nodes)
		}); err != nil {
			t.Fatalf("%s graphwalk cycles: %v", h.name, err)
		}

		// --- Case 2: Parallel guarantees ORG-A -> ORG-C (ObjectSet deduplicates members & sums exact fen; OAG preserves both edges) ---
		acLookup, err := svc.Query(ctx, oag.QueryRequest{
			QueryType:   oag.QueryRelationLookup,
			Target:      oag.Target{ObjectIDs: []string{"ORG-A"}, RelationTypes: []string{"GUARANTEE"}, Direction: "out"},
			Constraints: oag.Constraints{TenantID: tenant, AsOf: &t2, Limit: 20, PartialResultPolicy: oag.PartialRequireComplete},
			Output:      oag.Output{IncludeEvidence: true},
		})
		if err != nil {
			t.Fatalf("%s parallel lookup: %v", h.name, err)
		}
		for _, e := range canonicalizeOAGEdges(acLookup) {
			if e.To == "ORG-C" {
				out.ParallelOAGEdges = append(out.ParallelOAGEdges, e)
			}
		}

		// Build Snapshot from the authorized entities & GUARANTEE links at T2 and verify ObjectSet deduplication + exact sum.
		hop := query.Traversal{RelationType: "GUARANTEE", Direction: "outgoing", TargetType: "Organization"}
		snapIn := query.SnapshotInput{
			Scope: tenant,
			At:    t2,
			Catalog: query.Catalog{
				"Organization": {
					Fields: map[string]string{"org_name": "string", "net_assets_fen": "number"},
					Units:  map[string]string{"net_assets_fen": "money_fen"},
					Links:  []query.Traversal{hop},
				},
				"GuaranteeContract": {
					Fields: map[string]string{"beneficiary": "string", "amount_fen": "number"},
					Units:  map[string]string{"amount_fen": "money_fen"},
				},
			},
		}
		for _, o := range orgs {
			snapIn.Objects = append(snapIn.Objects, query.SnapshotObject{
				ID: o.id, Type: "Organization", Props: map[string]any{"org_name": o.name, "net_assets_fen": o.assets},
			})
		}
		for _, edge := range acLookup.Relations {
			fen, _ := edge.Properties["amount_fen"].(json.Number).Int64()
			cid := "GC-" + fmt.Sprint(edge.Properties["contract_no"])
			snapIn.Objects = append(snapIn.Objects, query.SnapshotObject{
				ID: cid, Type: "GuaranteeContract", Props: map[string]any{"beneficiary": edge.ToObjectID, "amount_fen": fen},
			})
			snapIn.Links = append(snapIn.Links, query.SnapshotLink{
				Type: "GUARANTEE", From: edge.FromObjectID, To: edge.ToObjectID,
			})
		}
		snap, err := h.openSnap(snapIn)
		if err != nil {
			t.Fatalf("%s open snapshot: %v", h.name, err)
		}
		guaranteedOrgs, err := snap.All(ctx, &query.ObjectSet{
			EntityType: "Organization",
			IDs:        []string{"ORG-A"},
			Traversals: []query.Traversal{hop},
		})
		if err != nil {
			t.Fatalf("%s snapshot traversal: %v", h.name, err)
		}
		for _, ent := range guaranteedOrgs.Entities {
			out.ParallelSetMembers = append(out.ParallelSetMembers, fmt.Sprint(ent["primaryKey"]))
		}
		slices.Sort(out.ParallelSetMembers)

		acContracts, err := snap.All(ctx, &query.ObjectSet{
			EntityType: "GuaranteeContract",
			Filters:    []query.Filter{{Property: "beneficiary", Operator: "eq", Value: "ORG-C"}},
			GroupBy:    "beneficiary",
			Metric:     "amount_fen",
		})
		if err != nil || len(acContracts.Groups) != 1 || acContracts.Groups[0].Exact == nil {
			t.Fatalf("%s snapshot group sum: %+v %v", h.name, acContracts, err)
		}
		out.ParallelSetSumFen = acContracts.Groups[0].Exact.Sum

		// --- Case 3: Microsecond half-open temporal boundary [t0, t2) ---
		for _, instant := range []struct {
			at   time.Time
			dest *[]string
		}{{t1, &out.EdgesAtT1}, {t2, &out.EdgesAtT2}} {
			at := instant.at
			res, err := svc.Query(ctx, oag.QueryRequest{
				QueryType:   oag.QueryRelationLookup,
				Target:      oag.Target{RelationTypes: []string{"GUARANTEE"}, Direction: "both"},
				Constraints: oag.Constraints{TenantID: tenant, AsOf: &at, Limit: 50, PartialResultPolicy: oag.PartialRequireComplete},
			})
			if err != nil {
				t.Fatalf("%s temporal query at %s: %v", h.name, at, err)
			}
			for _, r := range res.Relations {
				*instant.dest = append(*instant.dest, fmt.Sprint(r.Properties["contract_no"]))
			}
			slices.Sort(*instant.dest)
		}
		return out
	}

	sqliteReceipt := runSuite(t, openSQLiteHarness(t))
	supabaseReceipt := runSuite(t, openSupabaseHarness(t, "dual_parity"))

	if !reflect.DeepEqual(sqliteReceipt, supabaseReceipt) {
		t.Fatalf("INV-10 dual-runtime parity mismatch:\nsqlite:   %+v\nsupabase: %+v", sqliteReceipt, supabaseReceipt)
	}
	if len(sqliteReceipt.CylCyclePaths) != 1 || !slices.Equal(sqliteReceipt.CylCyclePaths[0], []string{"ORG-A", "ORG-B", "ORG-A"}) {
		t.Fatalf("expected CypherLite+graphwalk mutual guarantee cycle [ORG-A ORG-B ORG-A], got %+v", sqliteReceipt.CylCyclePaths)
	}
	if sqliteReceipt.ParallelSetSumFen != "700000003" || len(sqliteReceipt.ParallelOAGEdges) != 2 || !slices.Equal(sqliteReceipt.ParallelSetMembers, []string{"ORG-B", "ORG-C"}) {
		t.Fatalf("unexpected Case 2 parallel set/edge semantics: %+v", sqliteReceipt)
	}
	if len(sqliteReceipt.MutualEdges) != 2 || sqliteReceipt.MutualEdges[0].ExactFen != "9007199254740993" && sqliteReceipt.MutualEdges[1].ExactFen != "9007199254740993" {
		t.Fatalf("lost >53-bit exact money_fen in mutual guarantee ring: %+v", sqliteReceipt.MutualEdges)
	}
	if !slices.Contains(sqliteReceipt.EdgesAtT1, "H-CB-TEMP") || slices.Contains(sqliteReceipt.EdgesAtT2, "H-CB-TEMP") {
		t.Fatalf("half-open [effective_from, effective_to) boundary violated: T1=%v T2=%v", sqliteReceipt.EdgesAtT1, sqliteReceipt.EdgesAtT2)
	}
}

// TestDualRuntimePartialScopeAndNegativeGuards verifies local subset scope-boundary
// completeness marking, truncation blocking, and forged cross-relation provenance
// rejection identically on SQLite and Supabase.
func TestDualRuntimePartialScopeAndNegativeGuards(t *testing.T) {
	model := guaranteeParityModel()
	at := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	const tenant = "njcb-scope"

	type guardOutcome struct {
		BoundaryAnchors      []string
		TruncatedPartial     bool
		TruncatedWarnCode    string
		RequireCompleteCode  oag.ErrorCode
		MissingEvidenceFlag  bool
		MissingEvidenceWarn  string
		CrossTenantVisible   int
	}

	exercise := func(t *testing.T, h dualRuntimeHarness) guardOutcome {
		t.Helper()
		ctx := t.Context()
		for _, id := range []string{"ORG-A", "ORG-B", "ORG-OUTSIDE"} {
			if err := h.reg.Put(ctx, &registry.Entity{
				ID: id, TenantID: tenant, EntityType: "Organization", LifecycleState: registry.LifecycleActive,
			}); err != nil {
				t.Fatal(err)
			}
		}
		// Seed a cross-tenant entity + edge that must never leak.
		if err := h.reg.Put(ctx, &registry.Entity{
			ID: "ORG-OTHER", TenantID: "other-bank", EntityType: "Organization", LifecycleState: registry.LifecycleActive,
		}); err != nil {
			t.Fatal(err)
		}
		if err := h.rel.PutRelation(ctx, &registry.RelationInstance{
			ID: "rel-other-tenant", TenantID: "other-bank", FromEntityID: "ORG-OTHER", ToEntityID: "ORG-OTHER",
			RelationType: "GUARANTEE", Props: map[string]any{"contract_no": "OTHER", "amount_fen": int64(100)},
			ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive, EffectiveFrom: at.Add(-time.Hour),
		}); err != nil {
			t.Fatal(err)
		}

		// Record one legitimate provenance on edge 1, then forge its provenance ID onto edge 2!
		p1 := map[string]any{"contract_no": "S-01", "amount_fen": int64(1000)}
		id1 := registry.ComputeScopedRelationID("GUARANTEE", "ORG-A", "ORG-B", []string{"contract_no"}, p1)
		doc1 := &provenance.Provenance{
			EntityID: id1,
			Origin:   provenance.Origin{SourceID: "M45", RawItemID: "doc-S-01", EvidenceLocator: "p1"},
		}
		if err := h.prov.Record(ctx, doc1); err != nil {
			t.Fatal(err)
		}
		if err := h.rel.PutRelation(ctx, &registry.RelationInstance{
			ID: id1, TenantID: tenant, FromEntityID: "ORG-A", ToEntityID: "ORG-B", RelationType: "GUARANTEE",
			Props: p1, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive,
			EffectiveFrom: at.Add(-time.Hour), ProvenanceRefs: []int64{doc1.ID},
		}); err != nil {
			t.Fatal(err)
		}

		// Edge 2 crosses outside the local case scope [ORG-A, ORG-B] -> ORG-OUTSIDE,
		// and attempts to reference doc1.ID (which belongs to id1, NOT id2).
		p2 := map[string]any{"contract_no": "S-02-OUT", "amount_fen": int64(2000)}
		id2 := registry.ComputeScopedRelationID("GUARANTEE", "ORG-B", "ORG-OUTSIDE", []string{"contract_no"}, p2)
		if err := h.rel.PutRelation(ctx, &registry.RelationInstance{
			ID: id2, TenantID: tenant, FromEntityID: "ORG-B", ToEntityID: "ORG-OUTSIDE", RelationType: "GUARANTEE",
			Props: p2, ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive,
			EffectiveFrom: at.Add(-time.Hour), ProvenanceRefs: []int64{doc1.ID},
		}); err != nil {
			t.Fatal(err)
		}

		cat := oag.GraphCatalog(model, tenant, nil)
		anchors, err := h.boundaryFn(ctx, tenant, cat, []string{"ORG-A", "ORG-B"}, "GUARANTEE", at)
		if err != nil {
			t.Fatalf("%s boundary: %v", h.name, err)
		}

		svc := oag.NewService(model, h.reg, h.rel)
		// Limit=1 with 2 eligible edges -> truncated warning under allow_with_warnings, error under require_complete.
		partialRes, err := svc.Query(ctx, oag.QueryRequest{
			QueryType:   oag.QueryRelationLookup,
			Target:      oag.Target{RelationTypes: []string{"GUARANTEE"}, Direction: "both"},
			Constraints: oag.Constraints{TenantID: tenant, AsOf: &at, Limit: 1, PartialResultPolicy: oag.PartialAllowWithWarnings},
		})
		if err != nil {
			t.Fatalf("%s allow_with_warnings: %v", h.name, err)
		}
		var warnCode string
		if len(partialRes.Warnings) > 0 {
			warnCode = partialRes.Warnings[0].Code
		}

		var strictCode oag.ErrorCode
		if _, err := svc.Query(ctx, oag.QueryRequest{
			QueryType:   oag.QueryRelationLookup,
			Target:      oag.Target{RelationTypes: []string{"GUARANTEE"}, Direction: "both"},
			Constraints: oag.Constraints{TenantID: tenant, AsOf: &at, Limit: 1, PartialResultPolicy: oag.PartialRequireComplete},
		}); err != nil {
			var qe *oag.QueryError
			if errors.As(err, &qe) {
				strictCode = qe.Code
			}
		}

		// Forged provenance reference on id2 must be stripped and flagged as relation_evidence_missing!
		evRes, err := svc.Query(ctx, oag.QueryRequest{
			QueryType:   oag.QueryEvidenceLookup,
			Target:      oag.Target{RelationIDs: []string{id2}},
			Constraints: oag.Constraints{TenantID: tenant, AsOf: &at, PartialResultPolicy: oag.PartialAllowWithWarnings},
			Output:      oag.Output{IncludeEvidence: true},
		})
		if err != nil || len(evRes.Relations) != 1 {
			t.Fatalf("%s evidence lookup: %+v %v", h.name, evRes, err)
		}
		if len(evRes.Evidence) != 0 {
			t.Fatalf("%s leaked foreign provenance across relations: %+v", h.name, evRes.Evidence)
		}
		var evWarn string
		if len(evRes.Warnings) > 0 {
			evWarn = evRes.Warnings[0].Code
		}

		allVisible, err := svc.Query(ctx, oag.QueryRequest{
			QueryType:   oag.QueryObjectSearch,
			Target:      oag.Target{EntityTypes: []string{"Organization"}},
			Constraints: oag.Constraints{TenantID: tenant, Limit: 50},
		})
		if err != nil {
			t.Fatal(err)
		}
		crossLeaks := 0
		for _, obj := range allVisible.Objects {
			if obj.ObjectID == "ORG-OTHER" {
				crossLeaks++
			}
		}

		return guardOutcome{
			BoundaryAnchors:     anchors,
			TruncatedPartial:    partialRes.Partial,
			TruncatedWarnCode:   warnCode,
			RequireCompleteCode: strictCode,
			MissingEvidenceFlag: evRes.Relations[0].EvidenceMissing,
			MissingEvidenceWarn: evWarn,
			CrossTenantVisible:  crossLeaks,
		}
	}

	gotSQLite := exercise(t, openSQLiteHarness(t))
	gotSupabase := exercise(t, openSupabaseHarness(t, "dual_guards"))

	if !reflect.DeepEqual(gotSQLite, gotSupabase) {
		t.Fatalf("guard parity mismatch:\nsqlite:   %+v\nsupabase: %+v", gotSQLite, gotSupabase)
	}
	// Boundary must report ONLY the in-scope anchor ORG-B (never leaking ORG-OUTSIDE!).
	if !slices.Equal(gotSQLite.BoundaryAnchors, []string{"ORG-B"}) {
		t.Fatalf("expected boundary anchor [ORG-B] without external ID leak, got %v", gotSQLite.BoundaryAnchors)
	}
	if !gotSQLite.TruncatedPartial || gotSQLite.TruncatedWarnCode != "relations_truncated" || gotSQLite.RequireCompleteCode != oag.ErrLimitExceeded {
		t.Fatalf("truncation gate failed: %+v", gotSQLite)
	}
	if !gotSQLite.MissingEvidenceFlag || gotSQLite.MissingEvidenceWarn != "relation_evidence_missing" || gotSQLite.CrossTenantVisible != 0 {
		t.Fatalf("forged evidence or tenant guard failed: %+v", gotSQLite)
	}
}

func TestSQLiteLedgerNegativeGuards(t *testing.T) {
	ctx := t.Context()
	for _, bad := range []string{"", "   ", ":memory:"} {
		if db, err := sqlite.Open(ctx, bad); err == nil {
			_ = db.Close()
			t.Fatalf("accepted ephemeral or blank sqlite path %q", bad)
		}
	}
	h := openSQLiteHarness(t)
	start := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	before := start.Add(-time.Second)

	// Empty / inverted [EffectiveFrom, EffectiveTo) interval must fail.
	if err := h.rel.PutRelation(ctx, &registry.RelationInstance{
		ID: "rel-bad-interval", TenantID: "t1", FromEntityID: "A", ToEntityID: "B",
		RelationType: "GUARANTEE", EffectiveFrom: start, EffectiveTo: &before,
	}); err == nil {
		t.Fatal("accepted inverted relation interval")
	}

	// Mutating endpoints or tenant under an existing relation_id must fail with identity conflict.
	if err := h.rel.PutRelation(ctx, &registry.RelationInstance{
		ID: "rel-fixed", TenantID: "t1", FromEntityID: "A", ToEntityID: "B",
		RelationType: "GUARANTEE", ReviewState: registry.ReviewApproved, EffectiveFrom: start,
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.rel.PutRelation(ctx, &registry.RelationInstance{
		ID: "rel-fixed", TenantID: "t1", FromEntityID: "A", ToEntityID: "TAMPERED-DST",
		RelationType: "GUARANTEE", ReviewState: registry.ReviewApproved, EffectiveFrom: start,
	}); err == nil || !strings.Contains(err.Error(), "relation identity conflict") {
		t.Fatalf("expected relation identity conflict on endpoint tamper, got %v", err)
	}
}

func canonicalizeOAGEdges(res *oag.OAGQueryResult) []canonicalEdgeReceipt {
	evByRel := map[string]oag.EvidenceSummary{}
	for _, ev := range res.Evidence {
		evByRel[ev.RelationID] = ev
	}
	out := make([]canonicalEdgeReceipt, 0, len(res.Relations))
	for _, r := range res.Relations {
		ev := evByRel[r.RelationID]
		out = append(out, canonicalEdgeReceipt{
			ID:         r.RelationID,
			Kind:       r.RelationType,
			From:       r.FromObjectID,
			To:         r.ToObjectID,
			ContractNo: fmt.Sprint(r.Properties["contract_no"]),
			ExactFen:   r.ExactProperties["amount_fen"],
			DocID:      ev.DocumentID,
			Locator:    ev.Locator,
		})
	}
	slices.SortFunc(out, func(a, b canonicalEdgeReceipt) int { return strings.Compare(a.ID, b.ID) })
	return out
}
