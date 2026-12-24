package sceneview

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// The caller supplies a business command, never endpoints, patches, case
// ownership, approval status, or the assertion that readback matched.
type TerminationRequest struct {
	CaseID      string `json:"case_id"`
	Action      string `json:"action_id"`
	Kind        string `json:"kind"`
	Type        string `json:"type"`
	ID          string `json:"id"`
	Expected    int64  `json:"expected_instance_rev"`
	EffectiveTo string `json:"effective_to"`
	Reason      string `json:"reason"`
	Artifact    string `json:"artifact_id"`
}

type terminationBinding struct {
	Input                                                       TerminationRequest
	Proposal, Tenant, Org, Owner, Model, From, To, MaterialHash string
	CaseRevision, LegRevision                                   int64
	LegID                                                       string
}
type signedTermination struct {
	Binding   terminationBinding
	Signature string
}

func terminationDefinition(m *schema.OntologyModel, in TerminationRequest) (schema.ActionDef, error) {
	var action schema.ActionDef
	for _, a := range m.Actions {
		if a.ID == in.Action {
			if action.ID != "" {
				return action, ErrInvalid
			}
			action = a
		}
	}
	if action.ID == "" || action.Status != "published" || action.Version == "" || !action.Governance.RequiresApproval ||
		m.ValidateActionActor(in.Action, schema.ActorKindHuman) != nil || len(action.Effects) != 1 ||
		len(action.AppliedLogics) > 0 || len(action.Preconditions) > 0 || len(action.StateTransitions) > 0 {
		return action, operational.ErrProposalWriteGateRequired
	}
	effect := action.Effects[0]
	if effect.Target != in.Type || effect.EffectType != "terminate_"+in.Kind || effect.Expression != "" {
		return action, ErrInvalid
	}
	return action, nil
}

// Read and lock the actual endpoints, including the pointer that puts an
// off-canvas commitment in scope. A shared asset alone is never sufficient.
func readTermination(ctx context.Context, tx *sqlutil.Tx, m *schema.OntologyModel, dd *operational.DDCase, b *terminationBinding) (*operational.ChangeProposal, operational.Termination, error) {
	in := b.Input
	v := operational.Termination{ID: in.ID}
	end, err := operational.ParseEnd(in.EffectiveTo)
	if err != nil {
		return nil, v, err
	}
	v.End = end
	def, err := terminationDefinition(m, in)
	if err != nil {
		return nil, v, err
	}
	p := &operational.ChangeProposal{TenantID: dd.TenantID, ID: b.Proposal, CaseID: dd.ID, TargetKind: in.Kind, TargetType: in.Type, ProposedByKind: schema.ActorKindHuman, ProposedByID: dd.OwnerActorID,
		PatchProps: map[string]any{"effective_to": in.EffectiveTo}, ArtifactIDs: []string{in.Artifact}}
	var subjectType string
	if err = tx.QueryRowContext(ctx, `SELECT c.instance_rev,e.entity_type FROM op_dd_case c JOIN entity e ON e.tenant_id=c.tenant_id AND e.id=c.subject_entity_id WHERE c.tenant_id=? AND c.id=? AND e.lifecycle_state='active'`, dd.TenantID, dd.ID).Scan(&b.CaseRevision, &subjectType); err != nil {
		return nil, v, err
	}
	switch in.Kind {
	case operational.ProposalTargetRelation:
		if !m.RelationEndpointMatchesEntity(def.TargetEntity, nil, subjectType) {
			return nil, v, operational.ErrProposalWriteGateRequired
		}
		var fromType, toType string
		err = tx.QueryRowContext(ctx, `SELECT r.from_entity_id,r.to_entity_id,a.entity_type,z.entity_type FROM entity_relation r
   JOIN entity a ON a.id=r.from_entity_id AND a.tenant_id=r.tenant_id JOIN entity z ON z.id=r.to_entity_id AND z.tenant_id=r.tenant_id
   WHERE r.tenant_id=? AND r.relation_id=? AND r.relation_type=? AND (r.from_entity_id=? OR r.to_entity_id=?)`,
			dd.TenantID, in.ID, in.Type, dd.SubjectEntityID, dd.SubjectEntityID).Scan(&b.From, &b.To, &fromType, &toType)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, v, operational.ErrProposalWriteGateRequired
		}
		if err != nil {
			return nil, v, err
		}
		valid := false
		for _, rel := range m.Relations {
			if rel.Mapping != nil && rel.Mapping.Mode == "backing_object" && (rel.Type == in.Type || rel.Mapping.SourceLink == in.Type || rel.Mapping.TargetLink == in.Type) {
				return nil, v, ErrInvalid
			}
			if rel.Type == in.Type {
				if valid || rel.LinkKind == schema.LinkKindDerivedClue || !m.RelationEndpointMatchesEntity(rel.SourceEntity, rel.SourceTypes, fromType) || !m.RelationEndpointMatchesEntity(rel.TargetEntity, rel.TargetTypes, toType) {
					return nil, v, ErrInvalid
				}
				valid = true
			}
		}
		if !valid {
			return nil, v, ErrInvalid
		}
		p.RelationFromID, p.RelationToID = b.From, b.To
		p.IdentityFields = map[string]any{"relation_id": in.ID}
		v, err = operational.LockTermination(ctx, tx, p, in.Expected)
	case operational.ProposalTargetEntity:
		if def.TargetEntity != in.Type {
			return nil, v, ErrInvalid
		}
		et, ok := m.EntityTypes[in.Type]
		if !ok || et.Properties["effective_to"].Type == "" {
			return nil, v, ErrInvalid
		}
		var rel schema.RelationDef
		for _, r := range m.Relations {
			if r.Mapping != nil && r.Mapping.Mode == "backing_object" && r.Mapping.BridgeEntity == in.Type {
				if rel.Type != "" {
					return nil, v, ErrInvalid
				}
				rel = r
			}
		}
		if rel.Type == "" || snapshot.ValidateBackingObject(m, rel) != nil {
			return nil, v, ErrInvalid
		}
		// Use a single, stable qualifying leg. Never allow an auxiliary creditor
		// or collateral pointer to stand in for a party to this commitment.
		q := `SELECT e.props,COALESCE(e.business_state,''),l.relation_id,l.instance_rev,l.relation_type,CAST(l.effective_from AS TEXT),COALESCE(CAST(l.effective_to AS TEXT),'')
   FROM entity e JOIN entity_relation l ON l.tenant_id=e.tenant_id AND l.from_entity_id=e.id
   WHERE e.tenant_id=? AND e.id=? AND e.entity_type=? AND e.instance_rev=? AND e.lifecycle_state='active'
   AND l.to_entity_id=? AND l.relation_type IN (?,?) AND l.lifecycle_state='active' AND l.review_state='approved' ORDER BY l.relation_id LIMIT 1`
		q += " FOR UPDATE OF e FOR SHARE OF l"
		var raw []byte
		var state, legType, legFrom, legTo string
		err = tx.QueryRowContext(ctx, q, dd.TenantID, in.ID, in.Type, in.Expected, dd.SubjectEntityID, rel.Mapping.SourceLink, rel.Mapping.TargetLink).Scan(&raw, &state, &b.LegID, &b.LegRevision, &legType, &legFrom, &legTo)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, v, operational.ErrProposalStateConflict
		}
		if err != nil {
			return nil, v, err
		}
		if legType == rel.Mapping.SourceLink && !m.RelationEndpointMatchesEntity(rel.SourceEntity, rel.SourceTypes, subjectType) ||
			legType == rel.Mapping.TargetLink && !m.RelationEndpointMatchesEntity(rel.TargetEntity, rel.TargetTypes, subjectType) {
			return nil, v, operational.ErrProposalWriteGateRequired
		}
		start := operational.ParseStoredTimestamp(legFrom)
		if start.IsZero() || !start.Before(end) || legTo != "" && end.After(operational.ParseStoredTimestamp(legTo)) {
			return nil, v, operational.ErrProposalStateConflict
		}
		var props struct {
			From  string `json:"effective_from"`
			To    string `json:"effective_to"`
			State string `json:"business_state"`
		}
		if err = json.Unmarshal(raw, &props); err != nil {
			return nil, v, err
		}
		v.From = operational.ParseStoredTimestamp(props.From)
		if props.To != "" {
			v.Until = operational.ParseStoredTimestamp(props.To)
			if v.Until.IsZero() {
				return nil, v, ErrInvalid
			}
		}
		if state == "" {
			state = props.State
		}
		if state == "" {
			state = et.States.Default
		}
		if len(et.States.Values) > 0 {
			if state != "active" || !slices.Contains(et.States.Values, "terminated") || et.Properties["business_state"].Type == "" {
				return nil, v, operational.ErrProposalStateConflict
			}
			p.PatchProps["business_state"] = "terminated"
		} else if state != "" && state != "active" {
			return nil, v, ErrInvalid
		}
		b.From, b.To = in.ID, dd.SubjectEntityID
		p.TargetEntityID = in.ID
		p.RelationFromID, p.RelationToID = b.From, b.To
		p.IdentityFields = map[string]any{"backing_relation": rel.Type}
		err = v.Validate()
	default:
		return nil, v, ErrInvalid
	}
	return p, v, err
}

func (s *Service) SubmitTermination(ctx context.Context, ops *operational.Coordinator, scope Scope, in TerminationRequest) (string, error) {
	if in.Expected < 1 || in.ID == "" || in.Type == "" || in.Action == "" || in.Artifact == "" || strings.TrimSpace(in.Reason) == "" || len(in.Reason) > 1024 || strings.ContainsAny(in.Reason+in.ID+in.CaseID, "\n\r") {
		return "", ErrInvalid
	}
	dd, err := ops.GetCaseForBranch(ctx, scope.Tenant, scope.Org, in.CaseID)
	if err != nil {
		return "", err
	}
	if dd.OwnerActorID != scope.User || dd.ReviewerActorID == "" || dd.OwnerActorID == dd.ReviewerActorID {
		return "", operational.ErrSoDViolation
	}
	if dd.Status != schema.CaseStatusInReview && dd.Status != schema.CaseStatusMitigating {
		return "", operational.ErrCaseChanged
	}
	m := s.snap.CurrentModel()
	if m == nil {
		return "", ErrInvalid
	}
	b := terminationBinding{Input: in, Tenant: dd.TenantID, Org: dd.BranchOrgID, Owner: scope.User, Proposal: "PROP_" + rand.Text(), Model: s.sign(m)}
	// Resolve endpoints for the proposal, then re-read them under the case lock.
	db, ok := s.db.(*sqlutil.DB)
	if !ok {
		return "", ErrInvalid
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	p, _, err := readTermination(ctx, tx, m, dd, &b)
	if err != nil {
		return "", err
	}
	if err = tx.Rollback(); err != nil {
		return "", err
	}
	err = ops.SubmitCaseProposal(ctx, p, dd, func(tx *sqlutil.Tx) error {
		current := b
		if s.snap.CurrentModel() != m {
			return operational.ErrCaseChanged
		}
		if _, _, e := readTermination(ctx, tx, m, dd, &current); e != nil {
			return e
		}
		if current != b {
			return operational.ErrCaseChanged
		}
		e := tx.QueryRowContext(ctx, `SELECT content_hash FROM op_document_artifact WHERE tenant_id=? AND case_id=? AND id=? AND material_code='release_letter'`, dd.TenantID, dd.ID, in.Artifact).Scan(&b.MaterialHash)
		if errors.Is(e, sql.ErrNoRows) {
			return operational.ErrFiveAnchorsRequired
		}
		if e != nil {
			return e
		}
		raw, e := json.Marshal(signedTermination{b, s.sign("termination-v1", b)})
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO action_proposal(tenant_id,proposal_id,action_id,binding) VALUES(?,?,?,?)", dd.TenantID, p.ID, in.Action, string(raw))
		return e
	})
	return p.ID, err
}

func (s *Service) checkTermination(ctx context.Context, tx *sqlutil.Tx, dd *operational.DDCase, p *operational.ChangeProposal, arts []*operational.DocumentArtifact, raw string, files *pipeline.FilePipelineArtifactStore) (operational.ActionDecision, error) {
	var d operational.ActionDecision
	var env signedTermination
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return d, err
	}
	b := env.Binding
	m := s.snap.CurrentModel()
	if m == nil || b.Model != s.sign(m) || b.Proposal != p.ID || b.Owner != dd.OwnerActorID || b.Org != dd.BranchOrgID || b.Tenant != dd.TenantID || b.Input.CaseID != dd.ID || !hmac.Equal([]byte(s.sign("termination-v1", b)), []byte(env.Signature)) {
		return d, ErrDrift
	}
	current := b
	expected, v, err := readTermination(ctx, tx, m, dd, &current)
	if err != nil {
		return d, err
	}
	if current != b || expected.TargetType != p.TargetType || expected.TargetKind != p.TargetKind || expected.TargetEntityID != p.TargetEntityID || expected.RelationFromID != p.RelationFromID || expected.RelationToID != p.RelationToID || !sameJSON(expected.PatchProps, p.PatchProps) || !sameJSON(expected.IdentityFields, p.IdentityFields) {
		return d, ErrDrift
	}
	in := b.Input
	// Only the immutable, verified release letter supplies the actual quote.
	line := fmt.Sprintf("案卷 %s 解除 %s %s 生效于 %s，原因 %s", dd.ID, in.Type, in.ID, in.EffectiveTo, in.Reason)
	for _, a := range arts {
		if a.ID != in.Artifact || a.MaterialCode != "release_letter" || a.ContentHash != b.MaterialHash || a.Status != schema.ArtifactStatusValid {
			continue
		}
		if !strings.HasPrefix(a.StorageURI, "artifact://pipeline/") || strings.ContainsAny(a.StorageURI, "%\\") || strings.Contains(a.StorageURI, "..") {
			return d, operational.ErrArtifactInvalidOrUnauthorized
		}
		data, e := files.GetBlob(ctx, pipeline.ArtifactRef{URI: a.StorageURI, Digest: a.ContentHash, Count: int64(len(line))})
		if e != nil || string(data) != line {
			return d, operational.ErrArtifactInvalidOrUnauthorized
		}
		d.Anchor = operational.SourceAnchorRef{ArtifactID: a.ID, PageOrSheet: "1", RegionOrCell: "第 1 行", RawQuote: line, ContentHash: a.ContentHash, ReadbackMatched: true}
	}
	if !d.Anchor.HasCompleteFiveAnchors() {
		return d, operational.ErrFiveAnchorsRequired
	}
	act, err := terminationDefinition(m, in)
	if err != nil {
		return d, err
	}
	d.ActionID, d.Version, d.Name, d.Revision, d.Preflight, d.RuleID = in.Action, act.Version, act.Name, in.Expected, env.Signature, "termination_interval"
	if in.Kind == "relation" {
		d.RelationIDs = []string{in.ID}
	} else {
		d.ContractIDs = []string{in.ID}
	}
	d.Parameters, err = json.Marshal(in)
	if err != nil {
		return d, err
	}
	d.Basis, err = json.Marshal(map[string]any{"effective_from": v.From, "reason": in.Reason, "rule": d.RuleID, "rule_version": "1", "action_version": act.Version, "evidence": d.Anchor, "original_references": v.Refs, "proposer": p.ProposedByID, "case_rev": b.CaseRevision, "leg": b.LegID, "leg_revision": b.LegRevision, "from": b.From, "to": b.To})
	if err != nil {
		return d, err
	}
	var prior any
	if !v.Until.IsZero() {
		prior = v.Until
	}
	before := map[string]any{"instance_rev": in.Expected, "effective_to": prior}
	after := map[string]any{"instance_rev": in.Expected + 1, "effective_to": v.End}
	if next, ok := p.PatchProps["business_state"]; ok {
		before["business_state"] = "active"
		after["business_state"] = next
	}
	d.Changes, err = json.Marshal(map[string]any{"kind": in.Kind, "id": in.ID, "before": before, "after": after})
	return d, err
}
