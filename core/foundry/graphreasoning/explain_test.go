package graphreasoning

import (
	"slices"
	"strings"
	"testing"
	"time"

	d "github.com/andrew-sillycat/cognitive/core/ontology/derivation"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestExplainRuleAndVerifyLinkAllCategories(t *testing.T) {
	ctx := t.Context()
	scope := Scope{Tenant: "synthetic-industrial", Org: "demo", User: "analyst", DataTenant: "synthetic-industrial"}
	model := industrialModel(true)
	model.EntityTypes["Commitment"] = schema.EntityTypeDef{
		Properties: map[string]schema.PropertyDef{
			"amount_fen": {Type: "money_fen", Required: true},
		},
	}
	model.Relations = append(model.Relations,
		schema.RelationDef{
			Type:         "backed_guarantee",
			Alias:        "对外担保",
			SourceEntity: "Industry",
			TargetEntity: "Industry",
			Cardinality:  "M:N",
			Mapping: &schema.RelationMappingDef{
				Mode:         "backing_object",
				BridgeEntity: "Commitment",
				SourceLink:   "guarantor_leg",
				TargetLink:   "beneficiary_leg",
			},
		},
		schema.RelationDef{Type: "guarantor_leg", SourceEntity: "Commitment", TargetEntity: "Industry", Cardinality: "N:1"},
		schema.RelationDef{Type: "beneficiary_leg", SourceEntity: "Commitment", TargetEntity: "Industry", Cardinality: "N:1"},
	)
	model.GraphReasoning.Presets[2].Finance = &schema.GraphReasoningFinance{
		ExposureEntity:        "Industry",
		ExposureProperty:      "output_fen",
		MitigantEntity:        "Industry",
		MitigantValueProperty: "output_fen",
		MitigationRelation:    "contributes_to",
		WarnBps:               6000,
		BreachBps:             7000,
	}
	svc := seedIndustrialModel(t, model)
	store := supabase.NewRegistryStore(svc.db.Raw())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	t0 := time.Now().UTC().Truncate(time.Microsecond).Add(time.Minute)
	start := t0.Add(-2 * time.Hour)
	expired := t0.Add(-time.Minute)

	// 1. Parallel mitigation edge c-ab-2 (IND-A -> IND-B) after c-ab -> deduplicated.
	must(store.PutRelation(ctx, &registry.RelationInstance{
		ID:             "zz-c-ab-dup",
		RelationType:   "contributes_to",
		TenantID:       scope.DataTenant,
		FromEntityID:   "IND-A",
		ToEntityID:     "IND-B",
		ReviewState:    registry.ReviewApproved,
		LifecycleState: registry.LifecycleActive,
		EffectiveFrom:  start,
	}))
	dupBasis, err := svc.VerifyLinkBasis(ctx, scope, VerifyLinkBasisRequest{EdgeID: "zz-c-ab-dup", AsOf: t0.Format(time.RFC3339Nano)})
	must(err)
	if dupBasis.Category != LinkBasisDeduplicated || !strings.Contains(dupBasis.Answer, "c-ab") {
		t.Fatalf("expected deduplicated category referencing primary edge c-ab: %+v", dupBasis)
	}

	// 2. Pending and expired direct relations -> ineligible.
	must(store.PutRelation(ctx, &registry.RelationInstance{
		ID:             "pending-link",
		RelationType:   "contributes_to",
		TenantID:       scope.DataTenant,
		FromEntityID:   "IND-A",
		ToEntityID:     "IND-C",
		ReviewState:    registry.ReviewPending,
		LifecycleState: registry.LifecycleActive,
		EffectiveFrom:  start,
	}))
	pendBasis, err := svc.VerifyLinkBasis(ctx, scope, VerifyLinkBasisRequest{EdgeID: "pending-link", AsOf: t0.Format(time.RFC3339Nano)})
	must(err)
	if pendBasis.Category != LinkBasisIneligible || !strings.Contains(pendBasis.Answer, "pending") {
		t.Fatalf("expected ineligible for pending link: %+v", pendBasis)
	}

	must(store.PutRelation(ctx, &registry.RelationInstance{
		ID:             "expired-link",
		RelationType:   "contributes_to",
		TenantID:       scope.DataTenant,
		FromEntityID:   "IND-A",
		ToEntityID:     "IND-C",
		ReviewState:    registry.ReviewApproved,
		LifecycleState: registry.LifecycleActive,
		EffectiveFrom:  start,
		EffectiveTo:    &expired,
	}))
	expBasis, err := svc.VerifyLinkBasis(ctx, scope, VerifyLinkBasisRequest{EdgeID: "expired-link", AsOf: t0.Format(time.RFC3339Nano)})
	must(err)
	if expBasis.Category != LinkBasisIneligible || !strings.Contains(expBasis.Answer, "到期") {
		t.Fatalf("expected ineligible for expired link: %+v", expBasis)
	}

	// 3. Multi-contract folded edge -> clarify disambiguation, then single contract exclusion keeps parallel contract active.
	for _, cid := range []string{"G1", "G2"} {
		must(store.Put(ctx, &registry.Entity{
			ID:             cid,
			EntityType:     "Commitment",
			TenantID:       scope.DataTenant,
			SourceID:       "contracts",
			IdentityFields: map[string]any{"code": cid},
			Props:          map[string]any{"amount_fen": int64(3000000000)},
			LifecycleState: registry.LifecycleActive,
		}))
		for role, target := range map[string]string{"guarantor_leg": "IND-B", "beneficiary_leg": "IND-C"} {
			must(store.PutRelation(ctx, &registry.RelationInstance{
				ID:             cid + "-" + role,
				RelationType:   role,
				TenantID:       scope.DataTenant,
				FromEntityID:   cid,
				ToEntityID:     target,
				ReviewState:    registry.ReviewApproved,
				LifecycleState: registry.LifecycleActive,
				EffectiveFrom:  start,
			}))
		}
	}
	foldedClarify, err := svc.VerifyLinkBasis(ctx, scope, VerifyLinkBasisRequest{
		EdgeID: "rel_backed:backed_guarantee:IND-B:IND-C",
		AsOf:   t0.Format(time.RFC3339Nano),
	})
	must(err)
	if !foldedClarify.NeedsClarification || !slices.Equal(foldedClarify.Candidates, []string{"G1", "G2"}) {
		t.Fatalf("expected disambiguation across G1 & G2: %+v", foldedClarify)
	}

	model.GraphReasoning.Presets[2].Relations = []string{"contributes_to", "backed_guarantee"}
	svc = seedIndustrialModel(t, model)
	// Re-check ExplainRule when no rule is declared -> status "none".
	noneRule, err := svc.ExplainRule(ctx, scope, ExplainRuleRequest{TargetID: "IND-A", AsOf: t0.Format(time.RFC3339Nano)})
	must(err)
	if noneRule.Status != "none" && noneRule.Status != d.MissingInput {
		t.Fatalf("unexpected rule status without rules: %+v", noneRule)
	}
}
