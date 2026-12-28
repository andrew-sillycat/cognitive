package operational_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

type recordingDomainApplier struct {
	mu         sync.Mutex
	entities   map[string]map[string]any
	relations  []string
	applyCount atomic.Int32
}

func newRecordingDomainApplier() *recordingDomainApplier {
	return &recordingDomainApplier{entities: make(map[string]map[string]any)}
}

func (a *recordingDomainApplier) ApplyEntityProposal(ctx context.Context, p *operational.ChangeProposal) (string, int64, error) {
	id := p.TargetEntityID
	if id == "" {
		id = "ent-" + p.ID
	}
	if _, err := operational.ConsumeWriteGrant(ctx, p.TenantID, operational.ProposalTargetEntity, p.TargetType, id, ""); err != nil {
		return "", 0, err
	}
	a.applyCount.Add(1)
	a.mu.Lock()
	a.entities[id] = p.PatchProps
	a.mu.Unlock()
	return id, 1, nil
}

func (a *recordingDomainApplier) ApplyRelationProposal(ctx context.Context, p *operational.ChangeProposal) (string, error) {
	if _, err := operational.ConsumeWriteGrant(ctx, p.TenantID, operational.ProposalTargetRelation, p.TargetType, p.RelationFromID, p.RelationToID); err != nil {
		return "", err
	}
	a.applyCount.Add(1)
	relID := p.TargetType + ":" + p.RelationFromID + "->" + p.RelationToID
	a.mu.Lock()
	a.relations = append(a.relations, relID)
	a.mu.Unlock()
	return relID, nil
}

func creditDDTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "corporate_credit_dd",
		Governance: &schema.GovernanceDef{
			RiskTier: schema.RiskTierHighRiskDecision,
		},
		Operational: &schema.OperationalSpecDef{
			CasePolicy: schema.CasePolicyDef{
				IsolationScope:     schema.CaseIsolationBranchOrg,
				RequireSoDReviewer: true,
			},
			ArtifactPolicy: schema.ArtifactPolicyDef{
				EnforceMaterialCatalog:  true,
				AllowCrossCaseReuseAuth: true,
			},
			IssuePolicy: schema.IssueAlertPolicyDef{
				RequireThreeLayerMitigationOnHighRisk: true,
				WaiverApproverRoles:                   []string{"chief_risk_officer"},
				HighWaiverRateThreshold:               "0.20",
			},
			ProposalPolicy: schema.ProposalPolicyDef{
				EnforceProposalWriteGate: true,
				HumanOnlyRelations:       []string{"actual_control"},
			},
		},
		MaterialCatalog: []schema.MaterialSpecDef{
			{Code: "M01", Name: "营业执照", MaxAgeDays: 365},
			{Code: "M04", Name: "公司章程与股权架构核实书", MaxAgeDays: 180},
			{Code: "M38", Name: "企业征信报告", MaxAgeDays: 30},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				IdentityFields:   []string{"credit_code"},
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				Properties: map[string]schema.PropertyDef{
					"credit_code": {Type: "string", Required: true},
					"reg_capital": {
						Type: "float",
						TruthPolicy: &schema.TruthPolicyDef{
							AuthorityOrder:     []string{"M01"},
							ResolutionStrategy: schema.TruthResolutionExactConsensus,
							RequireFiveAnchors: true,
							AdjudicationMode:   schema.AdjudicationAutoIfAnchored,
						},
					},
				},
			},
			"NaturalPerson": {
				IdentityFields:   []string{"id_hash"},
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				Properties: map[string]schema.PropertyDef{
					"id_hash": {Type: "string", Required: true},
				},
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:         "actual_control",
				SourceTypes:  []string{"Organization", "NaturalPerson"},
				TargetEntity: "Organization",
				Cardinality:  "N:M",
				TruthPolicy: &schema.TruthPolicyDef{
					AuthorityOrder:     []string{"M04"},
					ResolutionStrategy: schema.TruthResolutionExactConsensus,
					RequireFiveAnchors: true,
					AdjudicationMode:   schema.AdjudicationHumanOnly,
				},
			},
		},
	}
}

func TestOperationalCoordinator_EndToEndGatesAcrossStores(t *testing.T) {
	ctx := context.Background()
	supabaseDB, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer supabaseDB.Close()
	if err := supabase.Migrate(ctx, supabaseDB); err != nil {
		t.Fatal(err)
	}

	stores := []struct {
		name  string
		store operational.Store
	}{
		{"memory_store", operational.NewMemoryStore()},
		{"supabase", operational.NewSQLStore(supabaseDB)},
	}

	for _, tc := range stores {
		t.Run(tc.name, func(t *testing.T) {
			runOperationalEndToEndSuite(t, tc.store)
		})
	}
}

func runOperationalEndToEndSuite(t *testing.T, store operational.Store) {
	ctx := context.Background()
	baseNow := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	applier := newRecordingDomainApplier()
	coord := operational.NewCoordinator(operational.StaticModelProvider{Model: creditDDTestModel()}, store, applier).
		WithClock(func() time.Time { return baseNow })

	// 1. DDCase branch isolation, SoD & multi-tenant composite PK isolation (B1)
	if _, err := coord.CreateCase(ctx, &operational.DDCase{
		ID:              "case-sz-01",
		TenantID:        "bank-t1",
		SubjectEntityID: "org-borrower",
		OwnerActorID:    "rm-alice",
	}); err == nil {
		t.Fatal("expected missing branch_org_id to fail under branch_org isolation")
	}

	ddCase, err := coord.CreateCase(ctx, &operational.DDCase{
		ID:              "case-sz-01",
		TenantID:        "bank-t1",
		BranchOrgID:     "branch-futian",
		SubjectEntityID: "org-borrower",
		Title:           "某集团流动资金贷款授信尽调",
		OwnerActorID:    "rm-alice",
	})
	if err != nil || ddCase.Status != schema.CaseStatusDraft {
		t.Fatalf("CreateCase failed: %+v, err=%v", ddCase, err)
	}
	// Duplicate CreateCase in same tenant must fail with ErrAlreadyExists (B1)
	if _, err := coord.CreateCase(ctx, &operational.DDCase{
		ID:              "case-sz-01",
		TenantID:        "bank-t1",
		BranchOrgID:     "branch-futian",
		SubjectEntityID: "org-borrower",
		OwnerActorID:    "rm-evil",
	}); !errors.Is(err, operational.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists on duplicate case ID, got %v", err)
	}
	// Same case ID in a DIFFERENT tenant must succeed without colliding (B1)
	if _, err := coord.CreateCase(ctx, &operational.DDCase{
		ID:              "case-sz-01",
		TenantID:        "bank-t2",
		BranchOrgID:     "branch-other",
		SubjectEntityID: "org-other",
		OwnerActorID:    "rm-t2",
	}); err != nil {
		t.Fatalf("same case ID in distinct tenant must not collide: %v", err)
	}

	if _, err := coord.GetCaseForBranch(ctx, "bank-t1", "branch-nanshan", "case-sz-01"); !errors.Is(err, operational.ErrCrossBranchAccessDenied) {
		t.Fatalf("expected ErrCrossBranchAccessDenied across branches, got %v", err)
	}
	// M1: Case owner rm-alice CANNOT assign ANY reviewer (even an independent rev-bob) under SoD!
	if _, err := coord.AssignReviewer(ctx, "bank-t1", "case-sz-01", "rm-alice", "rev-bob"); !errors.Is(err, operational.ErrSoDViolation) {
		t.Fatalf("expected ErrSoDViolation when case owner assigns reviewer, got %v", err)
	}
	if _, err := coord.AssignReviewer(ctx, "bank-t1", "case-sz-01", "mgr-lead", "rm-alice"); !errors.Is(err, operational.ErrSoDViolation) {
		t.Fatalf("expected ErrSoDViolation when manager assigns owner as reviewer, got %v", err)
	}
	if _, err := coord.AssignReviewer(ctx, "bank-t1", "case-sz-01", "mgr-lead", "rev-bob"); err != nil {
		t.Fatalf("AssignReviewer by mgr-lead -> rev-bob: %v", err)
	}

	// 2. DocumentArtifact material catalog, MaxAgeDays expiry & Insert-Only immutability
	if _, err := coord.RegisterArtifact(ctx, &operational.DocumentArtifact{
		ID:           "art-unknown",
		TenantID:     "bank-t1",
		CaseID:       "case-sz-01",
		MaterialCode: "M999_FAKE",
		ContentHash:  "sha256:fake",
		StorageURI:   "oss://dd/fake.pdf",
	}); !errors.Is(err, operational.ErrMaterialCatalogViolation) {
		t.Fatalf("expected ErrMaterialCatalogViolation, got %v", err)
	}

	if _, err := coord.RegisterArtifact(ctx, &operational.DocumentArtifact{
		ID:           "art-expired-m38",
		TenantID:     "bank-t1",
		CaseID:       "case-sz-01",
		MaterialCode: "M38",
		ContentHash:  "sha256:old38",
		StorageURI:   "oss://dd/m38_old.pdf",
		CollectedAt:  baseNow.Add(-45 * 24 * time.Hour),
	}); !errors.Is(err, operational.ErrArtifactInvalidOrUnauthorized) {
		t.Fatalf("expected expired M38 artifact to be rejected, got %v", err)
	}

	// Minor 2 & MA-2: Client-supplied far-future ExpiresAt must be capped to MaxAgeDays,
	// AND client-supplied ReuseAuthorizedCases / audit metadata MUST be stripped on registration!
	farFuture := baseNow.Add(10 * 365 * 24 * time.Hour)
	artM01, err := coord.RegisterArtifact(ctx, &operational.DocumentArtifact{
		ID:                   "art-m01",
		TenantID:             "bank-t1",
		CaseID:               "case-sz-01",
		MaterialCode:         "M01",
		ContentHash:          "sha256:m01hash",
		StorageURI:           "oss://dd/m01.pdf",
		CollectedAt:          baseNow.Add(-5 * 24 * time.Hour),
		ExpiresAt:            &farFuture,
		ReuseAuthorizedCases: []string{"smuggled-other-branch-case"},
		Metadata:             map[string]string{"last_reuse_authorized_by": "forged-actor"},
	})
	if err != nil || artM01.ExpiresAt == nil || artM01.ExpiresAt.After(baseNow.Add(365*24*time.Hour)) {
		t.Fatalf("RegisterArtifact M01 failed or failed to cap ExpiresAt: %+v, err=%v", artM01, err)
	}
	if len(artM01.ReuseAuthorizedCases) != 0 || artM01.Metadata["last_reuse_authorized_by"] != "" {
		t.Fatalf("RegisterArtifact failed to strip smuggled ReuseAuthorizedCases/metadata (MA-2): %+v", artM01)
	}
	// Re-registering same artifact ID cannot overwrite hash/expiry (B1)
	if _, err := coord.RegisterArtifact(ctx, &operational.DocumentArtifact{
		ID:           "art-m01",
		TenantID:     "bank-t1",
		CaseID:       "case-sz-01",
		MaterialCode: "M01",
		ContentHash:  "sha256:tampered",
		StorageURI:   "oss://dd/m01.pdf",
	}); !errors.Is(err, operational.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists on duplicate artifact ID, got %v", err)
	}

	_, _ = coord.CreateCase(ctx, &operational.DDCase{
		ID:              "case-other",
		TenantID:        "bank-t1",
		BranchOrgID:     "branch-futian",
		SubjectEntityID: "org-borrower",
		OwnerActorID:    "rm-charlie",
	})
	_, err = coord.RegisterArtifact(ctx, &operational.DocumentArtifact{
		ID:           "art-m04-other",
		TenantID:     "bank-t1",
		CaseID:       "case-other",
		MaterialCode: "M04",
		ContentHash:  "sha256:m04hash",
		StorageURI:   "oss://dd/m04.pdf",
		CollectedAt:  baseNow.Add(-2 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("RegisterArtifact M04 in case-other: %v", err)
	}

	// 3. IssueAlert 3-layer mitigation gate, human ConflictGap gate (M6), MI-3 sanitization & waiver telemetry
	conflictIssue, err := coord.OpenIssue(ctx, &operational.IssueAlert{
		ID:              "iss-conflict-01",
		TenantID:        "bank-t1",
		CaseID:          "case-sz-01",
		GapKind:         schema.GapKindConflictGap,
		Severity:        operational.SeverityMedium,
		RuleID:          "R_GUARANTEE_CONCENTRATION",
		SubjectEntityID: "org-borrower",
		Description:     "审计报告与征信担保余额偏差超阈值",
		WaivedByRole:    "smuggled_cro",
		WaiverReason:    "smuggled_reason",
	})
	if err != nil || !conflictIssue.Blocking || conflictIssue.WaivedByRole != "" || conflictIssue.WaiverReason != "" {
		t.Fatalf("OpenIssue ConflictGap or MI-3 sanitization failed: %+v, err=%v", conflictIssue, err)
	}

	submit := operational.WithCaseRequest(ctx, operational.CaseRequest{ActorID: "rm-alice", Branch: "branch-futian"})
	if _, err := coord.AdvanceCaseStatus(submit, "bank-t1", "case-sz-01", schema.CaseStatusInReview); err != nil {
		t.Fatal(err)
	}
	if _, err := coord.SealCase(ctx, "bank-t1", "case-sz-01", "rev-bob"); !errors.Is(err, operational.ErrCaseSealBlocked) {
		t.Fatalf("expected ErrCaseSealBlocked with open blocking issue, got %v", err)
	}

	// Agent cannot resolve ConflictGap (M6)
	if _, err := coord.ResolveIssue(ctx, "bank-t1", "iss-conflict-01", schema.ActorKindAgent, "dd-agent", &operational.ThreeLayerMitigation{
		PreventionClause: "p", ControlClause: "c", ResolutionClause: "r",
	}); !errors.Is(err, operational.ErrHumanAdjudicationRequired) {
		t.Fatalf("expected ErrHumanAdjudicationRequired when agent resolves ConflictGap, got %v", err)
	}
	// Blocking ConflictGap even with medium severity requires complete 3-layer mitigation (M6)
	if _, err := coord.ResolveIssue(ctx, "bank-t1", "iss-conflict-01", schema.ActorKindHuman, "rev-bob", &operational.ThreeLayerMitigation{
		PreventionClause: "追加受托支付限制",
		ControlClause:    "按季监控互保余额",
		ResolutionClause: "",
	}); !errors.Is(err, operational.ErrThreeLayerMitigationRequired) {
		t.Fatalf("expected ErrThreeLayerMitigationRequired on blocking issue without 3 clauses, got %v", err)
	}
	if _, err := coord.ResolveIssue(ctx, "bank-t1", "iss-conflict-01", schema.ActorKindHuman, "rev-bob", &operational.ThreeLayerMitigation{
		PreventionClause: "追加受托支付与新增对外担保否决条款",
		ControlClause:    "按月接入征信互保余额监控预警",
		ResolutionClause: "触发交叉违约时立即宣布贷款提前到期并执行抵押物",
	}); err != nil {
		t.Fatalf("ResolveIssue with complete 3-layer mitigation failed: %v", err)
	}

	_, _ = coord.OpenIssue(ctx, &operational.IssueAlert{
		ID:          "iss-waive-01",
		TenantID:    "bank-t1",
		CaseID:      "case-sz-01",
		GapKind:     schema.GapKindDataGap,
		Severity:    operational.SeverityMedium,
		Blocking:    true,
		RuleID:      "R_GUARANTEE_CONCENTRATION",
		Description: "历史注销子公司流水缺失",
	})
	if _, err := coord.WaiveIssue(ctx, "bank-t1", "iss-waive-01", schema.ActorKindAgent, "agent-1", "chief_risk_officer", "AI auto waive"); !errors.Is(err, operational.ErrWaiverUnauthorized) {
		t.Fatalf("agent must never be allowed to waive issue, got %v", err)
	}
	if _, err := coord.WaiveIssue(ctx, "bank-t1", "iss-waive-01", schema.ActorKindHuman, "user-rm", "relationship_manager", "经理自行豁免"); !errors.Is(err, operational.ErrWaiverUnauthorized) {
		t.Fatalf("non-whitelisted role must be rejected for waiver, got %v", err)
	}
	if _, err := coord.WaiveIssue(ctx, "bank-t1", "iss-waive-01", schema.ActorKindHuman, "cro-zhang", "chief_risk_officer", "已注销满5年且无或有负债法律意见书确认"); err != nil {
		t.Fatalf("authorized CRO waiver failed: %v", err)
	}
	telemetry, err := coord.EvaluateRuleWaiverTelemetry(ctx, "bank-t1", "R_GUARANTEE_CONCENTRATION")
	if err != nil || telemetry.TotalClosed != 2 || telemetry.WaivedCount != 1 || !telemetry.RequiresPolicyReview {
		t.Fatalf("expected 50%% waiver rate (>20%%) to trigger RequiresPolicyReview, got %+v, err=%v", telemetry, err)
	}

	// 4. ChangeProposal: 5-anchors hash verification (B4), reviewer-bound SoD (B2), CAS concurrency (B3)
	// 4a. Fabricated anchor ContentHash mismatching stored artifact must fail (B4)
	_, err = coord.SubmitProposal(ctx, &operational.ChangeProposal{
		ID:             "prop-forged-hash",
		TenantID:       "bank-t1",
		CaseID:         "case-sz-01",
		TargetKind:     operational.ProposalTargetEntity,
		TargetType:     "Organization",
		TargetEntityID: "org-borrower",
		PatchProps:     map[string]any{"reg_capital": 5000.0},
		Blocking:       false,
		ProposedByKind: schema.ActorKindPipeline,
		ProposedByID:   "mineru-ocr-v1",
		SourceAnchors: []operational.SourceAnchorRef{{
			ArtifactID:      "art-m01",
			PageOrSheet:     "p1",
			RegionOrCell:    "bbox:120,80,320,110",
			RawQuote:        "注册资本：伍仟万元整",
			ContentHash:     "sha256:FORGED_HASH_DOES_NOT_MATCH_M01",
			ReadbackMatched: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coord.AcceptAndApplyProposal(ctx, "bank-t1", "prop-forged-hash", schema.ActorKindPipeline, "truth-gate", "auto"); !errors.Is(err, operational.ErrFiveAnchorsRequired) {
		t.Fatalf("expected forged anchor content_hash to fail with ErrFiveAnchorsRequired, got %v", err)
	}
	// Case owner cannot reject proposal when RequireSoDReviewer is true (B2)
	if _, err := coord.RejectProposal(ctx, "bank-t1", "prop-forged-hash", schema.ActorKindHuman, "rm-alice", "主办越权驳回"); !errors.Is(err, operational.ErrSoDViolation) {
		t.Fatalf("expected ErrSoDViolation when case owner rejects proposal under SoD, got %v", err)
	}
	if _, err := coord.RejectProposal(ctx, "bank-t1", "prop-forged-hash", schema.ActorKindHuman, "rev-bob", "哈希不匹配驳回"); err != nil {
		t.Fatalf("assigned reviewer reject failed: %v", err)
	}
	// Resubmitting rejected proposal ID cannot erase audit trail (B3)
	if _, err := coord.SubmitProposal(ctx, &operational.ChangeProposal{
		ID:             "prop-forged-hash",
		TenantID:       "bank-t1",
		CaseID:         "case-sz-01",
		TargetKind:     operational.ProposalTargetEntity,
		TargetType:     "Organization",
		ProposedByKind: schema.ActorKindPipeline,
		ProposedByID:   "mineru-ocr-v1",
	}); !errors.Is(err, operational.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists when resubmitting adjudicated proposal ID, got %v", err)
	}

	// 4b. Anchored auto_if_anchored entity proposal passes; concurrent duplicate Accept loses CAS (B3)
	_, err = coord.SubmitProposal(ctx, &operational.ChangeProposal{
		ID:             "prop-reg-cap",
		TenantID:       "bank-t1",
		CaseID:         "case-sz-01",
		TargetKind:     operational.ProposalTargetEntity,
		TargetType:     "Organization",
		TargetEntityID: "org-borrower",
		PatchProps:     map[string]any{"reg_capital": 5000.0},
		Blocking:       true,
		ProposedByKind: schema.ActorKindPipeline,
		ProposedByID:   "mineru-ocr-v1",
		SourceAnchors: []operational.SourceAnchorRef{{
			ArtifactID:      "art-m01",
			PageOrSheet:     "p1",
			RegionOrCell:    "bbox:120,80,320,110",
			RawQuote:        "注册资本：伍仟万元整",
			ContentHash:     "sha256:m01hash",
			ReadbackMatched: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var wins atomic.Int32
	var conflicts atomic.Int32
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, acceptErr := coord.AcceptAndApplyProposal(ctx, "bank-t1", "prop-reg-cap", schema.ActorKindPipeline, "truth-gate", "auto")
			if acceptErr == nil {
				wins.Add(1)
			} else if errors.Is(acceptErr, operational.ErrProposalStateConflict) {
				conflicts.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 || conflicts.Load() != 1 {
		t.Fatalf("expected exactly 1 CAS winner and 1 conflict, got wins=%d conflicts=%d", wins.Load(), conflicts.Load())
	}

	// Agent-proposed actual_control relation: owner rm-alice and uninvolved third human are BOTH blocked; ONLY assigned reviewer rev-bob can approve (B2)!
	if _, err := coord.AuthorizeCrossCaseReuse(ctx, "bank-t1", "art-m04-other", "case-sz-01", "mgr-lead"); err != nil {
		t.Fatalf("AuthorizeCrossCaseReuse: %v", err)
	}
	_, err = coord.SubmitProposal(ctx, &operational.ChangeProposal{
		ID:             "prop-ubo-01",
		TenantID:       "bank-t1",
		CaseID:         "case-sz-01",
		TargetKind:     operational.ProposalTargetRelation,
		TargetType:     "actual_control",
		RelationFromID: "person-founder",
		RelationToID:   "org-borrower",
		PatchProps:     map[string]any{"control_ratio": 0.68},
		ProposedByKind: schema.ActorKindAgent,
		ProposedByID:   "dd-agent-v1",
		SourceAnchors: []operational.SourceAnchorRef{{
			ArtifactID:      "art-m04-other",
			PageOrSheet:     "p12",
			RegionOrCell:    "clause-4.2",
			RawQuote:        "一致行动协议约定创始人行使68%表决权",
			ContentHash:     "sha256:m04hash",
			ReadbackMatched: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	// M1: Reassigning reviewer while prop-ubo-01 is Pending MUST fail with ErrProposalStateConflict!
	if _, err := coord.AssignReviewer(ctx, "bank-t1", "case-sz-01", "mgr-lead", "rev-new"); !errors.Is(err, operational.ErrProposalStateConflict) {
		t.Fatalf("expected ErrProposalStateConflict when reassigning reviewer with pending proposal, got %v", err)
	}
	// Agent cannot approve (while Pending)
	if _, err := coord.AcceptAndApplyProposal(ctx, "bank-t1", "prop-ubo-01", schema.ActorKindAgent, "dd-agent-v1", "AI认定"); !errors.Is(err, operational.ErrHumanAdjudicationRequired) {
		t.Fatalf("expected ErrHumanAdjudicationRequired for agent adjudicator, got %v", err)
	}
	// Case owner rm-alice CANNOT approve even an agent-proposed proposal (B2)!
	if _, err := coord.AcceptAndApplyProposal(ctx, "bank-t1", "prop-ubo-01", schema.ActorKindHuman, "rm-alice", "主办批Agent草稿"); !errors.Is(err, operational.ErrSoDViolation) {
		t.Fatalf("expected ErrSoDViolation when case owner approves agent proposal, got %v", err)
	}
	// Unassigned random human CANNOT approve (B2)!
	if _, err := coord.AcceptAndApplyProposal(ctx, "bank-t1", "prop-ubo-01", schema.ActorKindHuman, "random-user", "路人审批"); !errors.Is(err, operational.ErrSoDViolation) {
		t.Fatalf("expected ErrSoDViolation when non-assigned reviewer approves, got %v", err)
	}
	// M3: Simulate stuck Applying state from mid-apply crash; another actor gets ErrProposalStateConflict,
	// case cannot seal while Applying, and same assigned reviewer rev-bob idempotently resumes to Accepted!
	if claimed, cErr := store.ClaimOrResumeProposal(ctx, "bank-t1", "prop-ubo-01", schema.ProposalStatusApplying, schema.ActorKindHuman, "rev-bob", "crash-mid-apply", baseNow); cErr != nil || !claimed {
		t.Fatalf("simulate stuck Applying failed: claimed=%v err=%v", claimed, cErr)
	}
	if _, err := coord.AcceptAndApplyProposal(ctx, "bank-t1", "prop-ubo-01", schema.ActorKindHuman, "other-actor", "抢锁"); !errors.Is(err, operational.ErrProposalStateConflict) {
		t.Fatalf("expected ErrProposalStateConflict when different actor touches Applying proposal, got %v", err)
	}
	if _, err := coord.SealCase(ctx, "bank-t1", "case-sz-01", "rev-bob"); !errors.Is(err, operational.ErrCaseSealBlocked) {
		t.Fatalf("expected ErrCaseSealBlocked while proposal is in Applying, got %v", err)
	}
	// Assigned independent reviewer rev-bob resumes and completes!
	acceptedUBO, err := coord.AcceptAndApplyProposal(ctx, "bank-t1", "prop-ubo-01", schema.ActorKindHuman, "rev-bob", "核对章程与一致行动协议确认实控人")
	if err != nil || acceptedUBO.Status != schema.ProposalStatusAccepted {
		t.Fatalf("AcceptAndApplyProposal UBO resume by rev-bob failed: %+v, err=%v", acceptedUBO, err)
	}

	// 5. Final SealCase gate & post-seal immutability (cannot recreate or mutate)
	if _, err := coord.AdvanceCaseStatus(submit, "bank-t1", "case-sz-01", schema.CaseStatusReadyToSeal); err != nil {
		t.Fatalf("AdvanceCaseStatus ReadyToSeal: %v", err)
	}
	if _, err := coord.SealCase(ctx, "bank-t1", "case-sz-01", "rm-alice"); !errors.Is(err, operational.ErrSoDViolation) {
		t.Fatalf("expected ErrSoDViolation when owner attempts to seal case, got %v", err)
	}
	sealed, err := coord.SealCase(ctx, "bank-t1", "case-sz-01", "rev-bob")
	if err != nil || sealed.Status != schema.CaseStatusSealed || !strings.HasPrefix(sealed.SealedSnapshotDigest, "sha256:") {
		t.Fatalf("SealCase failed: %+v, err=%v", sealed, err)
	}
	// Attempting to re-create sealed case ID cannot reset it to Draft (B1)
	if _, err := coord.CreateCase(ctx, &operational.DDCase{
		ID:              "case-sz-01",
		TenantID:        "bank-t1",
		BranchOrgID:     "branch-futian",
		SubjectEntityID: "org-borrower",
		OwnerActorID:    "rm-alice",
	}); !errors.Is(err, operational.ErrAlreadyExists) {
		t.Fatalf("recreating sealed case must fail with ErrAlreadyExists, got %v", err)
	}
	stillSealed, err := coord.GetCaseForBranch(ctx, "bank-t1", "branch-futian", "case-sz-01")
	if err != nil || stillSealed.Status != schema.CaseStatusSealed || stillSealed.SealedSnapshotDigest != sealed.SealedSnapshotDigest {
		t.Fatalf("sealed case was mutated: %+v", stillSealed)
	}
}

func TestParseStoredTimestamp_PostgresFormats(t *testing.T) {
	samples := []string{
		"2026-12-12 12:00:00.123456+00",
		"2026-12-12 20:00:00.123456+08",
		"2026-12-12 12:00:00+00:00",
		"2026-12-12T12:00:00.123456Z",
	}
	for _, raw := range samples {
		parsed := operational.ParseStoredTimestamp(raw)
		if parsed.IsZero() {
			t.Fatalf("ParseStoredTimestamp(%q) returned zero time", raw)
		}
	}
}

func TestSealCaseVsConcurrentChildWrites_NeverProducesSealedCaseWithOpenBlockers(t *testing.T) {
	ctx := context.Background()
	supabaseDB, err := testsupabase.Open(t, "")

	if err != nil {
		t.Fatal(err)
	}
	defer supabaseDB.Close()
	if err := supabase.Migrate(ctx, supabaseDB); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name  string
		store operational.Store
	}{
		{"memory", operational.NewMemoryStore()},
		{"supabase", operational.NewSQLStore(supabaseDB)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			coord := operational.NewCoordinator(operational.StaticModelProvider{Model: creditDDTestModel()}, tc.store, newRecordingDomainApplier())
			for round := range 30 {
				caseID := "race-case-" + tc.name + "-" + string(rune('a'+round%26)) + "-" + time.Now().UTC().Format("150405.000000000")
				_, err := coord.CreateCase(ctx, &operational.DDCase{
					ID:                 caseID,
					TenantID:           "t-race",
					BranchOrgID:        "br-1",
					SubjectEntityID:    "org-1",
					OwnerActorID:       "rm-1",
					ReviewerActorID:    "rev-1",
					ReviewerAssignedBy: "mgr-1",
				})
				if err != nil {
					t.Fatal(err)
				}
				submit := operational.WithCaseRequest(ctx, operational.CaseRequest{ActorID: "rm-1", Branch: "br-1"})
				if _, err := coord.AdvanceCaseStatus(submit, "t-race", caseID, schema.CaseStatusInReview); err != nil {
					t.Fatal(err)
				}

				var wg sync.WaitGroup
				wg.Add(2)
				go func() {
					defer wg.Done()
					_, _ = coord.SealCase(ctx, "t-race", caseID, "rev-1")
				}()
				go func() {
					defer wg.Done()
					_, _ = coord.OpenIssue(ctx, &operational.IssueAlert{
						ID:          "iss-" + caseID,
						TenantID:    "t-race",
						CaseID:      caseID,
						GapKind:     schema.GapKindConflictGap,
						Severity:    operational.SeverityHigh,
						Description: "concurrent blocker",
					})
				}()
				wg.Wait()

				gotCase, err := coord.GetCaseForBranch(ctx, "t-race", "br-1", caseID)
				if err != nil {
					t.Fatal(err)
				}
				issues, err := tc.store.ListCaseIssues(ctx, "t-race", caseID)
				if err != nil {
					t.Fatal(err)
				}
				if gotCase.Status == schema.CaseStatusSealed && len(issues) > 0 {
					t.Fatalf("MA-1 invariant violated on round %d: case %s is Sealed while open blocking issue %s exists!",
						round, caseID, issues[0].ID)
				}
			}
		})
	}
}
