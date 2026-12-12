package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"strings"
	"time"

	"dintal.io/ontology/operational"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

// GatewayProposalApplier 实现 operational.DomainMutationApplier，
// 将已通过 operational.Coordinator 全套门禁校验并携带不可伪造 ProposalWriteGrant 的受控提案落入 ObjectGateway。
type GatewayProposalApplier struct {
	gateway *ObjectGateway
}

func NewGatewayProposalApplier(gateway *ObjectGateway) *GatewayProposalApplier {
	return &GatewayProposalApplier{gateway: gateway}
}

func (a *GatewayProposalApplier) ApplyEntityProposal(ctx context.Context, proposal *operational.ChangeProposal) (string, int64, error) {
	if a == nil || a.gateway == nil {
		return "", 0, fmt.Errorf("proposal applier: gateway is nil")
	}
	model := a.gateway.snapshot.CurrentModel()
	if model == nil {
		return "", 0, fmt.Errorf("proposal applier: ontology model not loaded")
	}
	etDef, ok := model.EntityTypes[proposal.TargetType]
	if !ok {
		return "", 0, fmt.Errorf("proposal applier: entity_type %q not defined", proposal.TargetType)
	}

	targetID := strings.TrimSpace(proposal.TargetEntityID)
	if targetID == "" && len(proposal.IdentityFields) > 0 {
		targetID = GenerateEntityID(proposal.TargetType, proposal.IdentityFields)
	}

	var existing *registry.Entity
	if targetID != "" {
		var err error
		existing, err = a.gateway.store.GetEntity(operational.WithoutWriteGrant(ctx), targetID)
		if err != nil {
			return "", 0, fmt.Errorf("proposal applier: lookup existing entity: %w", err)
		}
	}

	if proposal.ExpectedSeq == nil && proposal.HasCompositePatch(etDef) {
		return "", 0, fmt.Errorf("%w: missing base version, resubmit the proposal", operational.ErrProposalStateConflict)
	}
	if proposal.ExpectedSeq != nil {
		expected := *proposal.ExpectedSeq
		if (existing == nil && expected != 0) || (existing != nil && (expected == 0 || existing.Seq != expected)) {
			return "", 0, fmt.Errorf("%w: expected entity version %d, review again", operational.ErrProposalStateConflict, expected)
		}
	}
	mergedProps := make(map[string]any, len(proposal.PatchProps))
	identityFields := maps.Clone(proposal.IdentityFields)
	businessState := ""
	if existing != nil {
		if existing.TenantID != proposal.TenantID {
			return "", 0, fmt.Errorf("proposal applier: entity %q belongs to another tenant", targetID)
		}
		if existing.EntityType != proposal.TargetType {
			return "", 0, fmt.Errorf("proposal applier: entity %q has type %q, expected %q", targetID, existing.EntityType, proposal.TargetType)
		}
		// 严禁提案篡改既有实体的业务身份主键（M3）：不论通过 IdentityFields 还是 PatchProps。
		for _, idKey := range etDef.IdentityFields {
			origVal := existing.IdentityFields[idKey]
			if len(proposal.IdentityFields) > 0 {
				if pVal, given := proposal.IdentityFields[idKey]; given && !reflect.DeepEqual(origVal, pVal) {
					return "", 0, fmt.Errorf("proposal applier: cannot mutate immutable identity_field %q on existing %s", idKey, proposal.TargetType)
				}
			}
			if patchVal, patched := proposal.PatchProps[idKey]; patched && !reflect.DeepEqual(origVal, patchVal) {
				return "", 0, fmt.Errorf("proposal applier: patch_props cannot mutate immutable identity_field %q on existing %s", idKey, proposal.TargetType)
			}
		}
		identityFields = maps.Clone(existing.IdentityFields)
		maps.Copy(mergedProps, existing.Props)
		businessState = existing.BusinessState
	}
	maps.Copy(mergedProps, proposal.PatchProps)
	for k, v := range identityFields {
		mergedProps[k] = v
	}

	req := ObjectWriteRequest{
		ExpectedSeq:    proposal.ExpectedSeq,
		ID:             targetID,
		EntityType:     proposal.TargetType,
		TenantID:       proposal.TenantID,
		IdentityFields: identityFields,
		Props:          mergedProps,
		SourceID:       "proposal:" + proposal.ID,
		BusinessState:  businessState,
		Provenance:     buildProposalProvenance(proposal),
	}

	var (
		resp *ObjectWriteResponse
		err  error
	)
	if existing == nil {
		resp, err = a.gateway.CreateObject(ctx, req)
	} else {
		resp, err = a.gateway.UpdateObject(ctx, req)
	}
	if err != nil {
		return "", 0, err
	}
	return resp.ID, resp.Version, nil
}

func (a *GatewayProposalApplier) ApplyRelationProposal(ctx context.Context, proposal *operational.ChangeProposal) (string, error) {
	if a == nil || a.gateway == nil {
		return "", fmt.Errorf("proposal applier: gateway is nil")
	}
	model := a.gateway.snapshot.CurrentModel()
	if model == nil {
		return "", fmt.Errorf("proposal applier: ontology model not loaded")
	}
	relDef := a.gateway.findRelationDef(model, proposal.TargetType)
	if relDef == nil {
		return "", fmt.Errorf("proposal applier: relation_type %q not defined", proposal.TargetType)
	}

	lookupCtx := operational.WithoutWriteGrant(ctx)
	fromEnt, err := a.gateway.store.GetEntity(lookupCtx, proposal.RelationFromID)
	if err != nil || fromEnt == nil {
		return "", fmt.Errorf("proposal applier: source endpoint %q not found", proposal.RelationFromID)
	}
	toEnt, err := a.gateway.store.GetEntity(lookupCtx, proposal.RelationToID)
	if err != nil || toEnt == nil {
		return "", fmt.Errorf("proposal applier: target endpoint %q not found", proposal.RelationToID)
	}
	if fromEnt.TenantID != proposal.TenantID || toEnt.TenantID != proposal.TenantID {
		return "", fmt.Errorf("proposal applier: relation endpoints cross tenant boundary")
	}
	if !model.RelationEndpointMatchesEntity(relDef.SourceEntity, relDef.SourceTypes, fromEnt.EntityType) ||
		!model.RelationEndpointMatchesEntity(relDef.TargetEntity, relDef.TargetTypes, toEnt.EntityType) {
		return "", fmt.Errorf("proposal applier: endpoint types %s -> %s do not match relation %q contract",
			fromEnt.EntityType, toEnt.EntityType, proposal.TargetType)
	}

	reviewState := registry.ReviewApproved
	now := time.Now().UTC()
	resp, err := a.gateway.CreateRelation(ctx, RelationWriteRequest{
		RelationType:  proposal.TargetType,
		TenantID:      proposal.TenantID,
		FromEntityID:  proposal.RelationFromID,
		ToEntityID:    proposal.RelationToID,
		Properties:    maps.Clone(proposal.PatchProps),
		DiscoveryMode: defaultRelationDiscoveryMode(proposal.ProposedByKind),
		Confidence:    1.0,
		SourceID:      "proposal:" + proposal.ID,
		ReviewState:   reviewState,
		ReviewedAt:    &now,
		Provenance:    buildProposalProvenance(proposal),
	})
	if err != nil {
		return "", err
	}
	return resp.RelationID, nil
}

func defaultRelationDiscoveryMode(actorKind string) string {
	switch actorKind {
	case schema.ActorKindAgent:
		return "llm_inferred"
	case schema.ActorKindPipeline:
		return "rule_based"
	default:
		return "explicit"
	}
}

func buildProposalProvenance(p *operational.ChangeProposal) *provenance.Provenance {
	anchorsJSON, _ := json.Marshal(p.SourceAnchors)
	rawArtifact := ""
	if len(p.SourceAnchors) > 0 {
		rawArtifact = p.SourceAnchors[0].ArtifactID
	} else if len(p.ArtifactIDs) > 0 {
		rawArtifact = p.ArtifactIDs[0]
	}
	now := time.Now().UTC()
	return &provenance.Provenance{
		Origin: provenance.Origin{
			SourceID:        "proposal:" + p.ID,
			RawItemID:       rawArtifact,
			EvidenceLocator: string(anchorsJSON),
			CollectedAt:     now,
		},
		Derivation: provenance.Derivation{
			Pipeline:   p.ProposedByKind + ":" + p.ProposedByID,
			Confidence: 1.0,
			TraceID:    p.CaseID,
			DerivedAt:  now,
		},
		CreatedAt: now,
	}
}

var _ operational.DomainMutationApplier = (*GatewayProposalApplier)(nil)

// ProposalBaseSeq records the version at submission, never at approval.
func (a *GatewayProposalApplier) ProposalBaseSeq(ctx context.Context, p *operational.ChangeProposal) (int64, error) {
	id := strings.TrimSpace(p.TargetEntityID)
	if id == "" {
		if len(p.IdentityFields) == 0 {
			return 0, fmt.Errorf("proposal requires a target id or identity")
		}
		id = GenerateEntityID(p.TargetType, p.IdentityFields)
	}
	current, err := a.gateway.store.GetEntity(operational.WithoutWriteGrant(ctx), id)
	if err != nil || current == nil {
		return 0, err
	}
	if current.TenantID != p.TenantID || current.EntityType != p.TargetType {
		return 0, fmt.Errorf("proposal target mismatch")
	}
	return current.Seq, nil
}
