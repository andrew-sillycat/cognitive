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

func TestProvisionSolutionViewsDetailedReceiptsAndAtomicRollback(t *testing.T) {
	ctx := t.Context()
	db, err := testsupabase.Open(t, "provision_receipts_rollback")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	model := &schema.OntologyModel{
		Domain:  "credit_dd",
		Version: "1.0.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"CreditFacility": {
				Alias:          "融资项",
				IdentityFields: []string{"facility_id"},
				Properties: map[string]schema.PropertyDef{
					"facility_id":     {Type: "string", Required: true},
					"business_status": {Type: "string"},
				},
			},
		},
		Blueprints: []schema.BlueprintDef{
			{
				ID:            "bp_valid",
				Name:          "合格授信方案",
				TrackedEntity: "CreditFacility",
				Stages: []schema.BlueprintStageDef{
					{ID: "s1", Name: "初审", Activities: []schema.BlueprintActivityDef{{ID: "a1", Name: "录入", Lane: schema.BlueprintLaneHuman}}},
				},
			},
			{
				ID:            "bp_no_anchor",
				Name:          "未绑定跟踪对象草稿",
				TrackedEntity: "",
				SubjectEntity: "",
			},
			{
				ID:            "bp_tombstoned",
				Name:          "已删除工作台方案",
				TrackedEntity: "CreditFacility",
				Stages: []schema.BlueprintStageDef{
					{ID: "s1", Name: "复核", Activities: []schema.BlueprintActivityDef{{ID: "a1", Name: "复核", Lane: schema.BlueprintLaneHuman}}},
				},
			},
		},
	}

	snap := snapshot.NewLive(model)
	svc, err := New(ctx, db, snap)
	if err != nil {
		t.Fatal(err)
	}
	scope := Scope{Tenant: "tenant_bank", Org: "branch_nj", User: "lead"}
	base, err := modelDigest(model)
	if err != nil {
		t.Fatal(err)
	}

	// Pre-seed a deletion tombstone for bp_tombstoned on this digest.
	if _, err := db.ExecContext(ctx,
		`INSERT INTO scene_view (tenant_id,org_id,base_digest,view_id,revision,definition) VALUES($1,$2,$3,$4,1,'')`,
		scope.Tenant, scope.Org, base, SolutionViewID("bp_tombstoned"),
	); err != nil {
		t.Fatal(err)
	}

	receipts, err := svc.ProvisionSolutionViewsDetailed(ctx, scope, model)
	if err != nil {
		t.Fatalf("ProvisionSolutionViewsDetailed failed: %v", err)
	}
	if len(receipts) != 3 ||
		receipts[0].Status != ProvisionStatusProvisioned || receipts[0].Revision != 1 ||
		receipts[1].Status != ProvisionStatusSkippedIncomplete || receipts[1].Reason == "" ||
		receipts[2].Status != ProvisionStatusSkippedTombstone {
		t.Fatalf("unexpected per-blueprint receipts: %+v", receipts)
	}

	// Force a database constraint failure on the second writable blueprint and verify
	// that the first blueprint's update in the same batch rolls back atomically!
	model2 := schema.CloneOntologyModel(model)
	model2.Version = "1.1.0"
	model2.Blueprints = []schema.BlueprintDef{
		model.Blueprints[0], // bp_valid
		{
			ID:            "bp_second_fail",
			Name:          "第二套方案触发写库失败",
			TrackedEntity: "CreditFacility",
			Stages: []schema.BlueprintStageDef{
				{ID: "s1", Name: "终审", Activities: []schema.BlueprintActivityDef{{ID: "a1", Name: "终审", Lane: schema.BlueprintLaneHuman}}},
			},
		},
	}
	if _, err := db.ExecContext(ctx,
		`ALTER TABLE scene_view ADD CONSTRAINT reject_second_bp CHECK (view_id <> 'sv_sol_bp_second_fail')`,
	); err != nil {
		t.Fatal(err)
	}
	failedReceipts, err := svc.ProvisionSolutionViewsDetailed(ctx, scope, model2)
	if err == nil {
		t.Fatal("expected ProvisionSolutionViewsDetailed to fail on DB constraint")
	}
	if len(failedReceipts) != 2 || failedReceipts[0].Status != ProvisionStatusFailed || failedReceipts[1].Status != ProvisionStatusFailed {
		t.Fatalf("expected rolled-back failure receipts on both blueprints, got %+v", failedReceipts)
	}
	base2, _ := modelDigest(model2)
	var partialCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM scene_view WHERE base_digest=$1`, base2).Scan(&partialCount); err != nil {
		t.Fatal(err)
	}
	if partialCount != 0 {
		t.Fatalf("atomic transaction violated: %d partial scene_view rows remained on failed batch", partialCount)
	}
}
