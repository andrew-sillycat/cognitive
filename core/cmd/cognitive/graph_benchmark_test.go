package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	graph "dintal.io/harvest/foundry/graphreasoning"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// Each sub-benchmark uses a fresh migrated Supabase schema. Measure only the
// actual service query, including asset resolution, all stages and derivation.
func BenchmarkScenarioClosure(b *testing.B) {
	for _, tc := range []struct {
		name              string
		extra, facilities int
		prefix            string
	}{
		{"one", 0, 1, ""},
		{"unrelated5000", 5000, 1, "!"},
		{"early10000", 10000, 1, "!"},
		{"late10000", 10000, 1, "z"},
		{"shared100", 0, 100, ""},
	} {
		b.Run(tc.name, func(b *testing.B) {
			db, _, deps := openCreditGraph(b)
			store, ctx := sqlutil.Wrap(db), b.Context()
			exec := func(stmt string, args ...any) {
				b.Helper()
				if _, err := store.ExecContext(ctx, stmt, args...); err != nil {
					b.Fatal(err)
				}
			}
			tenant := deps.PilotTenant
			if tc.extra > 0 {
				exec(`INSERT INTO entity(id,entity_type,tenant_id,identity_fields,props,lifecycle_state)
				SELECT 'ext-'||i,'Organization',?,'{}','{}','active' FROM generate_series(0,?::int) AS i`, tenant, tc.extra)
				exec(`INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,review_state,lifecycle_state,effective_from,properties)
				SELECT ?::text||'bench-'||i,?,'ext-'||(i-1),'external_guarantee','ext-'||i,'approved','active','2010-01-01','{}'
				FROM generate_series(1,?::int) AS i`, tc.prefix, tenant, tc.extra)
			}
			if tc.facilities > 1 {
				exec(`INSERT INTO entity(id,entity_type,tenant_id,identity_fields,props,lifecycle_state)
				SELECT 'loan-'||i,entity_type,tenant_id,'{}',props||jsonb_build_object('facility_id','loan-'||i),'active'
				FROM entity CROSS JOIN generate_series(2,?::int) AS i WHERE tenant_id=? AND id='FIN-A'`, tc.facilities, tenant)
				exec(`INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,review_state,lifecycle_state,effective_from,properties)
				SELECT 'pledge-'||i,?,'ASSET-A','facility_mitigation','loan-'||i,'approved','active','2010-01-01','{}'
				FROM generate_series(2,?::int) AS i`, tenant, tc.facilities)
			}
			exec("ANALYZE entity_relation")
			exec("ANALYZE entity")
			exec("ANALYZE entity_provenance")
			svc := deps.GraphService()
			scope := graph.Scope{Tenant: tenant, DataTenant: tenant, Org: "demo", User: "alice"}
			req := graph.QueryRequest{Mode: "simulate", Shock: &graph.ShockSpec{EntityID: "ASSET-A", Property: "appraised_value_fen", DeltaPctBps: -2500},
				ActionSimulation: &graph.ActionSimulationSpec{ActionID: "confirm_collateral_ltv_margin", TargetID: "FIN-A", Parameters: map[string]any{"adjusted_exposure_fen": int64(3150000000), "supplement_margin_bps": int64(3700)}}}
			check := func() {
				r, err := svc.Query(ctx, scope, req)
				if err != nil {
					b.Fatal(err)
				}
				if r.Truncated || len(r.Simulation.FacilityImpacts) != tc.facilities {
					b.Fatal("incomplete result", r.Warnings)
				}
				if tc.facilities > 1 && !slices.ContainsFunc(r.Warnings, func(s string) bool { return strings.Contains(s, "共用押品") }) {
					b.Fatal("missing shared collateral warning")
				}
				for _, f := range r.Simulation.FacilityImpacts {
					if f.RuleID != "RULE_FACILITY_COLLATERAL_LTV" || f.BeforeLtvBps != 7500 || f.ShockedLtvBps != 10000 ||
						(f.FacilityID == "FIN-A" && (f.AfterState != "pass" || f.AfterLtvBps != 7000)) ||
						(f.FacilityID != "FIN-A" && f.AfterState != "breach") {
						b.Fatal(f)
					}
				}
			}
			check()
			times := make([]time.Duration, 0, b.N)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				start := time.Now()
				check()
				times = append(times, time.Since(start))
			}
			b.StopTimer()
			slices.Sort(times)
			b.ReportMetric(float64(times[(b.N-1)/2]+times[b.N/2])/2e6, "ms/median")
		})
	}
}
