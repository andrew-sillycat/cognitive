// Run from core/ontology with go run. All cases live in a disposable Supabase service.
package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	ctx := context.Background()
	dsn, stop, err := testsupabase.Start(ctx)
	check(err)
	defer stop()
	db, err := supabase.Open(ctx, dsn)
	check(err)
	defer db.Close()
	check(supabase.Migrate(ctx, db))
	store := operational.NewSQLStore(db)
	for _, version := range []string{"1.0.0", "2.0.0"} {
		model := &schema.OntologyModel{
			Domain: "study", Version: version,
			Operational: &schema.OperationalSpecDef{
				CasePolicy: schema.CasePolicyDef{IsolationScope: schema.CaseIsolationTenant},
				IssuePolicy: schema.IssueAlertPolicyDef{
					WaiverApproverRoles: []string{"risk_director"}, HighWaiverRateThreshold: "0.20",
				},
			},
		}
		// Only the case/issue APIs are used. No domain mutations or external services.
		service := operational.NewCoordinator(operational.StaticModelProvider{Model: model}, store, nil)
		for _, tenant := range []string{"with_history", "new_only"} {
			const rule = "R_SUPPORTING_DOCUMENT"
			add := func(id string, waive bool) {
				_, err := service.CreateCase(ctx, &operational.DDCase{
					ID: id, TenantID: tenant, SubjectEntityID: "org-" + id, OwnerActorID: "owner",
				})
				check(err)
				_, err = service.OpenIssue(ctx, &operational.IssueAlert{
					ID: id, TenantID: tenant, CaseID: id, RuleID: rule, GapKind: schema.GapKindDataGap, Description: "Supporting document missing",
				})
				check(err)
				if waive {
					_, err = service.WaiveIssue(ctx, tenant, id, schema.ActorKindAgent, "agent", "risk_director", "exception requested")
					if !errors.Is(err, operational.ErrWaiverUnauthorized) {
						panic("unexpected agent waiver result")
					}
					_, err = service.WaiveIssue(ctx, tenant, id, schema.ActorKindHuman, "director", "risk_director", "alternate source checked")
				} else {
					_, err = service.ResolveIssue(ctx, tenant, id, schema.ActorKindHuman, "reviewer", nil)
				}
				check(err)
			}
			if version == "1.0.0" {
				if tenant == "with_history" {
					for i := 1; i <= 4; i++ {
						add(fmt.Sprintf("old-%d", i), false)
					}
				}
				continue
			}
			add("current", true)
			stats, err := service.EvaluateRuleWaiverTelemetry(ctx, tenant, rule)
			check(err)
			expectedTotal := map[string]int{"with_history": 5, "new_only": 1}[tenant]
			fmt.Printf("version=%s tenant=%s waived=%d closed=%d rate=%.2f review=%v\n", version, tenant, stats.WaivedCount, stats.TotalClosed, stats.WaiverRate, stats.RequiresPolicyReview)
			if stats.TotalClosed != expectedTotal || stats.WaivedCount != 1 || stats.Threshold != 0.2 || stats.WaiverRate != 1/float64(expectedTotal) || stats.RequiresPolicyReview != (tenant == "new_only") {
				panic("Recheck version scoping, threshold or sample policy")
			}
		}
	}
}
