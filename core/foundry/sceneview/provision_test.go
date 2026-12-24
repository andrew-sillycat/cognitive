package sceneview

import (
	"slices"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestProvisionSolutionViewsCompilesExecutableMultiStageWorkbench(t *testing.T) {
	model := &schema.OntologyModel{
		Domain:  "credit_dd",
		Version: "1.0.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"CreditFacility": {
				Alias:          "融资项",
				IdentityFields: []string{"facility_id"},
				PrimaryDisplay: "name",
				Properties: map[string]schema.PropertyDef{
					"facility_id":       {Type: "string", Required: true},
					"name":              {Type: "string"},
					"business_status":   {Type: "string"},
					"exposure_amt":      {Type: "money_fen"},
					"purpose_summary":   {Type: "string"},
					"confirmed_ltv_bps": {Type: "rate_bps"},
					"mitigation_plan":   {Type: "string"},
				},
			},
			"CollateralAsset": {
				Alias:          "抵质押物",
				IdentityFields: []string{"collateral_id"},
				Properties: map[string]schema.PropertyDef{
					"collateral_id":       {Type: "string", Required: true},
					"appraised_value_fen": {Type: "money_fen"},
					"has_waiver_letter":   {Type: "string"},
				},
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:         "facility_collateral",
				Alias:        "融资抵质押物",
				SourceEntity: "CreditFacility",
				TargetEntity: "CollateralAsset",
				Cardinality:  "1:N",
				Direction:    "directed",
			},
		},
		Actions: []schema.ActionDef{
			{
				ID:           "bp_credit_stage_01_entry",
				Name:         "进件建档初核",
				TargetEntity: "CreditFacility",
				Parameters: []schema.ActionParamDef{
					{Name: "purpose_summary", Type: "string", Required: true},
				},
				Effects: []schema.ActionEffectDef{
					{EffectType: "update_property", Target: "CreditFacility.purpose_summary", Expression: "params.purpose_summary"},
				},
				StateTransitions: []schema.ActionStateTransitionDef{
					{ObjectType: "CreditFacility", Property: "business_status", From: "Draft", To: "stage_01"},
				},
				Governance: schema.ActionGovernance{
					RequiresApproval:  true,
					AllowedActorKinds: []string{schema.ActorKindHuman},
				},
			},
		},
		Blueprints: []schema.BlueprintDef{
			{
				ID:                 "corporate_credit_due_diligence",
				Name:               "对公授信尽调方案",
				AnchorMode:         schema.BlueprintAnchorMatter,
				TrackedEntity:      "CreditFacility",
				TrackedEntityLabel: "融资项",
				Stages: []schema.BlueprintStageDef{
					{
						ID:   "stage_01",
						Name: "进件与底数初核",
						Activities: []schema.BlueprintActivityDef{
							{
								ID:       "act_s1",
								Lane:     schema.BlueprintLaneHuman,
								Kind:     schema.BlueprintActHumanEntry,
								Name:     "进件建档初核",
								Role:     "客户经理",
								ActionID: "bp_credit_stage_01_entry",
								CheckItems: []schema.BlueprintElementRef{
									{Entity: "CreditFacility", Property: "exposure_amt", Label: "申请敞口"},
								},
								Outputs: []schema.BlueprintElementRef{
									{Entity: "CreditFacility", Property: "purpose_summary", Label: "融资用途"},
								},
							},
						},
					},
					{
						ID:   "stage_02",
						Name: "押品与租赁穿透",
						Activities: []schema.BlueprintActivityDef{
							{
								ID:   "act_s2",
								Lane: schema.BlueprintLaneHuman,
								Kind: schema.BlueprintActHumanAdjudicate,
								Name: "押品估值裁决",
								Role: "客户经理",
								CheckItems: []schema.BlueprintElementRef{
									{Entity: "CollateralAsset", Property: "appraised_value_fen", Label: "评估净值"},
									{Entity: "CollateralAsset", Property: "has_waiver_letter", Label: "破租承诺"},
								},
								Outputs: []schema.BlueprintElementRef{
									{Entity: "CreditFacility", Property: "confirmed_ltv_bps", Label: "核定 LTV"},
								},
							},
						},
					},
				},
			},
		},
	}

	db, err := testsupabase.Open(t, "")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	snap := snapshot.NewLive(model)
	svc, err := New(t.Context(), db, snap)
	if err != nil {
		t.Fatal(err)
	}
	scope := Scope{Tenant: "tenant_bank", Org: "branch_nj", User: "lead_carol"}
	ids, err := svc.ProvisionSolutionViews(t.Context(), scope, model)
	if err != nil {
		t.Fatalf("ProvisionSolutionViews failed: %v", err)
	}
	wantID := SolutionViewID("corporate_credit_due_diligence")
	if !slices.Equal(ids, []string{wantID}) {
		t.Fatalf("expected provisioned IDs [%s], got %v", wantID, ids)
	}

	cat, err := svc.Read(t.Context(), scope, false)
	if err != nil {
		t.Fatal(err)
	}
	idx := slices.IndexFunc(cat.Views, func(v View) bool { return v.ID == wantID })
	if idx < 0 {
		t.Fatalf("expected published scene view %s in catalog, got %+v", wantID, cat.Views)
	}
	view := cat.Views[idx]
	if view.PublishedRevision < 1 || len(view.PublishedPerspectives) != 2 {
		t.Fatalf("expected 2 published stage perspectives, got rev=%d persp=%+v", view.PublishedRevision, view.PublishedPerspectives)
	}
	if len(view.PublishedPerspectives[1].Links) != 1 || view.PublishedPerspectives[1].Links[0].TargetEntity != "CollateralAsset" {
		t.Fatalf("expected Stage 02 perspective to link CollateralAsset, got %+v", view.PublishedPerspectives[1].Links)
	}
	if !slices.Contains(view.PublishedActions, "bp_credit_stage_01_entry") {
		t.Fatalf("expected executable action bp_credit_stage_01_entry bound on view, got %v", view.PublishedActions)
	}
}
