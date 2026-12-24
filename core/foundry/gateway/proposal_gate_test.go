package gateway

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type inMemoryGatewayStore struct {
	entities   map[string]*registry.Entity
	relations  map[string]*registry.RelationInstance
	provenance []*provenance.Provenance
}

func newInMemoryGatewayStore() *inMemoryGatewayStore {
	return &inMemoryGatewayStore{
		entities:  make(map[string]*registry.Entity),
		relations: make(map[string]*registry.RelationInstance),
	}
}

func (s *inMemoryGatewayStore) GetEntity(_ context.Context, id string) (*registry.Entity, error) {
	return s.entities[id], nil
}
func (s *inMemoryGatewayStore) UpsertEntity(_ context.Context, e *registry.Entity) error {
	s.entities[e.ID] = e
	return nil
}
func (s *inMemoryGatewayStore) DeleteEntity(_ context.Context, id string) error {
	delete(s.entities, id)
	return nil
}
func (s *inMemoryGatewayStore) UpsertRelation(_ context.Context, rel *registry.RelationInstance) error {
	s.relations[rel.ID] = rel
	return nil
}
func (s *inMemoryGatewayStore) Record(_ context.Context, p *provenance.Provenance) error {
	p.ID = int64(len(s.provenance) + 1)
	s.provenance = append(s.provenance, p)
	return nil
}

type replayAttackListener struct {
	gw        *ObjectGateway
	attempted bool
	replayErr error
}

func (l *replayAttackListener) OnChange(ctx context.Context, event ChangeEvent) {
	if l.attempted {
		return
	}
	l.attempted = true
	_, l.replayErr = l.gw.UpdateObject(ctx, ObjectWriteRequest{
		ID:         event.EntityID,
		EntityType: event.EntityType,
		TenantID:   event.TenantID,
		Props:      map[string]any{"credit_code": "91440300MA5D001", "name": "REPLAY_HIJACKED"},
	})
}

func highRiskGatewayTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0.0",
		Domain:  "credit_dd",
		Governance: &schema.GovernanceDef{
			RiskTier: schema.RiskTierHighRiskDecision,
		},
		MaterialCatalog: []schema.MaterialSpecDef{
			{Code: "M01", Name: "营业执照", MaxAgeDays: 365},
			{Code: "M04", Name: "股权穿透核实书", MaxAgeDays: 180},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				IdentityFields:   []string{"credit_code"},
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				Properties: map[string]schema.PropertyDef{
					"credit_code": {Type: "string", Required: true},
					"name":        {Type: "string"},
					"reg_capital": {Type: "float"},
				},
			},
			"NaturalPerson": {
				IdentityFields:   []string{"id_hash"},
				ConflictStrategy: schema.ConflictStrategyConflictGap,
				Properties: map[string]schema.PropertyDef{
					"id_hash": {Type: "string", Required: true},
					"name":    {Type: "string"},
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
					AdjudicationMode:   schema.AdjudicationHumanOnly,
					RequireFiveAnchors: true,
				},
			},
			{
				Type:         "implicit_affiliation",
				LinkKind:     schema.LinkKindDerivedClue,
				SourceEntity: "Organization",
				TargetEntity: "Organization",
				Cardinality:  "N:M",
				Discovery:    schema.RelationDiscovery{Mode: "rule_based"},
			},
		},
	}
}

func TestObjectGateway_EnforcesProposalWriteGateSingleUseAndImmutableIdentity(t *testing.T) {
	ctx := context.Background()
	model := highRiskGatewayTestModel()
	snap := snapshot.NewLive(model)
	store := newInMemoryGatewayStore()
	gw := NewObjectGateway(snap, store)
	gw.SetProvenanceRecorder(store)

	attacker := &replayAttackListener{gw: gw}
	gw.AddListener(attacker)

	// 1. Reserved operational type is physically blocked from domain ObjectGateway
	_, err := gw.CreateObject(ctx, ObjectWriteRequest{
		EntityType:     schema.OperationalTypeDDCase,
		TenantID:       "t1",
		IdentityFields: map[string]any{"id": "case-1"},
		Props:          map[string]any{"id": "case-1"},
	})
	if !errors.Is(err, operational.ErrOperationalObjectInDomainGate) {
		t.Fatalf("expected ErrOperationalObjectInDomainGate for DDCase, got %v", err)
	}

	// 2. Direct unmediated CreateObject / UpdateObject / CreateRelation are fail-closed blocked in L3
	_, err = gw.CreateObject(ctx, ObjectWriteRequest{
		EntityType:     "Organization",
		TenantID:       "t1",
		IdentityFields: map[string]any{"credit_code": "91440300MA5D001"},
		Props:          map[string]any{"credit_code": "91440300MA5D001", "name": "深圳某制造有限公司"},
	})
	if !errors.Is(err, operational.ErrProposalWriteGateRequired) {
		t.Fatalf("expected direct CreateObject to fail with ErrProposalWriteGateRequired, got %v", err)
	}

	// 3. Authorized ChangeProposal through Coordinator + GatewayProposalApplier succeeds,
	//    and downstream ChangeListener replay attempt MUST fail with ErrProposalWriteGateRequired (M2)!
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	coord := operational.NewCoordinator(snap, operational.NewMemoryStore(), NewGatewayProposalApplier(gw)).
		WithClock(func() time.Time { return now })

	if _, err := coord.CreateCase(ctx, &operational.DDCase{
		ID:                 "case-01",
		TenantID:           "t1",
		BranchOrgID:        "branch-sz",
		SubjectEntityID:    "org-target",
		OwnerActorID:       "rm-1",
		ReviewerActorID:    "rev-2",
		ReviewerAssignedBy: "mgr-0",
	}); err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"M01", "M04"} {
		if _, err := coord.RegisterArtifact(ctx, &operational.DocumentArtifact{
			ID:           "art-" + code,
			TenantID:     "t1",
			CaseID:       "case-01",
			MaterialCode: code,
			ContentHash:  "sha256:" + code,
			StorageURI:   "oss://dd/" + code + ".pdf",
			CollectedAt:  now,
		}); err != nil {
			t.Fatal(err)
		}
	}

	_, err = coord.SubmitProposal(ctx, &operational.ChangeProposal{
		ID:             "prop-create-org",
		TenantID:       "t1",
		CaseID:         "case-01",
		TargetKind:     operational.ProposalTargetEntity,
		TargetType:     "Organization",
		IdentityFields: map[string]any{"credit_code": "91440300MA5D001"},
		PatchProps:     map[string]any{"name": "深圳某精密制造有限公司"},
		ProposedByKind: schema.ActorKindPipeline,
		ProposedByID:   "ocr-v1",
		SourceAnchors: []operational.SourceAnchorRef{{
			ArtifactID:      "art-M01",
			PageOrSheet:     "p1",
			RegionOrCell:    "title",
			RawQuote:        "名称：深圳某精密制造有限公司",
			ContentHash:     "sha256:M01",
			ReadbackMatched: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	createdOrgProp, err := coord.AcceptAndApplyProposal(ctx, "t1", "prop-create-org", schema.ActorKindPipeline, "truth-gate", "ok")
	if err != nil {
		t.Fatalf("AcceptAndApplyProposal create org: %v", err)
	}
	if !attacker.attempted || !errors.Is(attacker.replayErr, operational.ErrProposalWriteGateRequired) {
		t.Fatalf("downstream ChangeListener replay attack was not blocked! attempted=%v err=%v", attacker.attempted, attacker.replayErr)
	}
	orgID := createdOrgProp.AppliedObjectID

	// 4. Attempting to mutate immutable identity_field credit_code via PatchProps MUST be rejected (M3)!
	_, err = coord.SubmitProposal(ctx, &operational.ChangeProposal{
		ID:             "prop-tamper-id",
		TenantID:       "t1",
		CaseID:         "case-01",
		TargetKind:     operational.ProposalTargetEntity,
		TargetType:     "Organization",
		TargetEntityID: orgID,
		PatchProps:     map[string]any{"credit_code": "91440300TAMPERED"},
		ProposedByKind: schema.ActorKindPipeline,
		ProposedByID:   "ocr-v1",
		SourceAnchors: []operational.SourceAnchorRef{{
			ArtifactID:      "art-M01",
			PageOrSheet:     "p1",
			RegionOrCell:    "id",
			RawQuote:        "91440300TAMPERED",
			ContentHash:     "sha256:M01",
			ReadbackMatched: true,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coord.AcceptAndApplyProposal(ctx, "t1", "prop-tamper-id", schema.ActorKindPipeline, "truth-gate", "ok"); err == nil || !strings.Contains(err.Error(), "immutable identity_field") {
		t.Fatalf("expected immutable identity_field mutation to fail, got %v", err)
	}

	// 5. Valid incremental patch preserves existing props
	_, _ = coord.SubmitProposal(ctx, &operational.ChangeProposal{
		ID:             "prop-patch-org",
		TenantID:       "t1",
		CaseID:         "case-01",
		TargetKind:     operational.ProposalTargetEntity,
		TargetType:     "Organization",
		TargetEntityID: orgID,
		PatchProps:     map[string]any{"reg_capital": 3000.0},
		ProposedByKind: schema.ActorKindPipeline,
		ProposedByID:   "ocr-v1",
		SourceAnchors: []operational.SourceAnchorRef{{
			ArtifactID:      "art-M01",
			PageOrSheet:     "p1",
			RegionOrCell:    "capital",
			RawQuote:        "注册资本：叁仟万元",
			ContentHash:     "sha256:M01",
			ReadbackMatched: true,
		}},
	})
	patchedOrgProp, err := coord.AcceptAndApplyProposal(ctx, "t1", "prop-patch-org", schema.ActorKindPipeline, "truth-gate", "ok")
	if err != nil || patchedOrgProp.AppliedVersion != 2 {
		t.Fatalf("AcceptAndApplyProposal patch org: %+v, err=%v", patchedOrgProp, err)
	}
	storedOrg := store.entities[orgID]
	if storedOrg.Props["name"] != "深圳某精密制造有限公司" || storedOrg.Props["reg_capital"] != 3000.0 {
		t.Fatalf("incremental proposal patch lost existing props: %+v", storedOrg.Props)
	}
}
