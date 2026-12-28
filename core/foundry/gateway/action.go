package gateway

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/andrew-sillycat/cognitive/core/ontology/action"
	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
	"github.com/andrew-sillycat/cognitive/core/ontology/logobject"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// ApplyAction updates one existing entity or relation through the coordinator's transaction.
// Never call the standalone registry upsert here. It cannot join this commit.
func (a *GatewayProposalApplier) ApplyAction(ctx context.Context, tx *sqlutil.Tx, p *operational.ChangeProposal, rev int64, commit logobject.Commit) (int64, error) {
	if a == nil || a.gateway == nil || tx == nil || p == nil || rev < 1 || len(p.PatchProps) == 0 {
		return 0, operational.ErrProposalWriteGateRequired
	}
	if p.TargetKind == operational.ProposalTargetRelation {
		return applyTermination(ctx, tx, p, rev)
	}
	if p.TargetKind != operational.ProposalTargetEntity || p.TargetEntityID == "" {
		return 0, operational.ErrProposalWriteGateRequired
	}
	grant, err := operational.ConsumeWriteGrant(ctx, p.TenantID, p.TargetKind, p.TargetType, p.TargetEntityID, "")
	if err != nil {
		return 0, err
	}
	if grant.ProposalID() != p.ID || grant.CaseID() != p.CaseID {
		return 0, operational.ErrProposalWriteGateRequired
	}
	model := a.gateway.snapshot.CurrentModel()
	decision, ok := grant.FormalDecision(model)
	if !ok || decision.Revision != rev || grant.AdjudicatedByID() != commit.Actor || commit.Tenant != p.TenantID {
		return 0, operational.ErrCaseChanged
	}
	index := slices.IndexFunc(model.Actions, func(d schema.ActionDef) bool { return d.ID == decision.ActionID })
	if index < 0 {
		return 0, operational.ErrCaseChanged
	}
	contract := model.Actions[index]
	def, ok := model.EntityTypes[p.TargetType]
	if !ok {
		return 0, operational.ErrCaseChanged
	}
	var plain, features []byte
	var business string
	err = tx.QueryRowContext(ctx, `SELECT props,inline_values,COALESCE(business_state,'') FROM entity WHERE tenant_id=? AND id=? AND entity_type=? AND instance_rev=? AND lifecycle_state='active' FOR UPDATE`, p.TenantID, p.TargetEntityID, p.TargetType, rev).Scan(&plain, &features, &business)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, operational.ErrCaseChanged
	}
	if err != nil {
		return 0, err
	}
	// Preserve unrelated fields and large numbers byte-for-byte when decoding.
	var props, inline, refs map[string]json.RawMessage
	if err = json.Unmarshal(plain, &props); err != nil {
		return 0, err
	}
	if props == nil {
		return 0, operational.ErrCaseChanged
	}
	if len(features) > 0 {
		if err = json.Unmarshal(features, &inline); err != nil {
			return 0, err
		}
	}
	if inline == nil {
		inline = map[string]json.RawMessage{}
	}
	var plan *logobject.Plan
	var guards *action.Plan
	var input action.Input
	trackedBusiness := false
	if slices.ContainsFunc(model.LogObjectTypes, func(d schema.LogObjectTypeDef) bool {
		return d.Source.Namespace == "domain" && d.Source.ObjectType == p.TargetType
	}) {
		live, ok := a.gateway.snapshot.(interface {
			LogPlan(*schema.OntologyModel) *logobject.Plan
		})
		if !ok {
			return 0, operational.ErrCaseChanged
		}
		plan = live.LogPlan(model)
		if plan == nil {
			return 0, operational.ErrCaseChanged
		}
		trackedBusiness = slices.ContainsFunc(model.LogObjectTypes, func(d schema.LogObjectTypeDef) bool {
			return d.Source.Namespace == "domain" && d.Source.ObjectType == p.TargetType && d.Source.Property == "business_state"
		})
	}
	if plan != nil || len(contract.StateTransitions) > 0 {
		input.Before, err = domainSurface(p, props, inline, business)
		if err != nil {
			return 0, err
		}
	}
	if len(contract.StateTransitions) > 0 {
		live, ok := a.gateway.snapshot.(interface {
			ActionPlan(*schema.OntologyModel, string, string) *action.Plan
		})
		if !ok {
			return 0, operational.ErrCaseChanged
		}
		matched := ""
		if decision.RuleMatched {
			matched = decision.RuleID
		}
		guards = live.ActionPlan(model, decision.ActionID, matched)
		if guards == nil {
			return 0, operational.ErrCaseChanged
		}
		input, err = lockedInput(input.Before, p, contract, decision, model.Version, rev, commit)
		if err != nil {
			return 0, err
		}
		if d, err := guards.Check(ctx, input); err != nil {
			return 0, err
		} else if d.Decision != "allow" {
			return 0, operational.ErrProposalWriteGateRequired
		}
	}
	if raw := props["provenance"]; len(raw) > 0 {
		if err = json.Unmarshal(raw, &refs); err != nil {
			return 0, err
		}
	}
	prov := buildProposalProvenance(p)
	origin, err := json.Marshal(prov.Origin)
	if err != nil {
		return 0, err
	}
	derivation, err := json.Marshal(prov.Derivation)
	if err != nil {
		return 0, err
	}
	for _, name := range slices.Sorted(maps.Keys(p.PatchProps)) {
		value := p.PatchProps[name]
		property, exists := def.Properties[name]
		if !exists || name == "provenance" || slices.Contains(def.IdentityFields, name) || value == nil {
			return 0, operational.ErrCaseChanged
		}
		if guards != nil && schema.ValidateScalarValue(property.Type, value, property.Validation) != nil {
			return 0, operational.ErrCaseChanged
		}
		var ref int64
		if err = tx.QueryRowContext(ctx, `INSERT INTO entity_provenance(entity_id,property_name,origin,derivation) VALUES(?,?,?,?) RETURNING id`, p.TargetEntityID, name, string(origin), string(derivation)).Scan(&ref); err != nil {
			return 0, err
		}
		if props[name], err = json.Marshal(value); err != nil {
			return 0, err
		}
		if inline[name], err = json.Marshal(registry.FeatureValue{Value: value, RecordedAt: &prov.CreatedAt, ProvenanceRefs: []int64{ref}}); err != nil {
			return 0, err
		}
		// The old display citation must no longer assert the previous value.
		delete(refs, name)
	}
	if refs != nil {
		if props["provenance"], err = json.Marshal(refs); err != nil {
			return 0, err
		}
		if raw, exists := inline["provenance"]; exists {
			var field map[string]json.RawMessage
			if err = json.Unmarshal(raw, &field); err != nil {
				return 0, err
			}
			if field == nil {
				return 0, operational.ErrCaseChanged
			}
			field["value"] = props["provenance"]
			if inline["provenance"], err = json.Marshal(field); err != nil {
				return 0, err
			}
		}
	}
	plain, err = json.Marshal(props)
	if err != nil {
		return 0, err
	}
	features, err = json.Marshal(inline)
	if err != nil {
		return 0, err
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(plain))[:16]
	var version int64
	var state any
	if p.IdentityFields["backing_relation"] != nil || trackedBusiness || guards != nil {
		if next, ok := p.PatchProps["business_state"].(string); ok {
			state = next
			business = next
		}
	}
	// One formal command writes exactly one entity. Stage its final projection
	// before the CAS, so the database can reject every unlogged overwrite.
	var out action.Outcome
	if plan != nil || guards != nil {
		out.After, err = domainSurface(p, props, inline, business)
		if err != nil {
			return 0, err
		}
	}
	if guards != nil {
		if d, err := guards.Verify(ctx, input, out); err != nil {
			return 0, err
		} else if d.Decision != "allow" {
			return 0, operational.ErrProposalWriteGateRequired
		}
	}
	if plan != nil {
		capture := plan.Begin(tx, commit)
		if err = capture.Stage(rev+1, input.Before, out.After); err != nil {
			return 0, err
		}
		if err = capture.Flush(ctx); err != nil {
			return 0, err
		}
	}
	err = tx.QueryRowContext(ctx, `UPDATE entity SET props=?,inline_values=?,seq=seq+1,content_hash=?,business_state=COALESCE(?,business_state),sync_state='pending',updated_at=CURRENT_TIMESTAMP,instance_rev=instance_rev+1
 WHERE tenant_id=? AND id=? AND entity_type=? AND lifecycle_state='active' AND instance_rev=? RETURNING instance_rev`,
		string(plain), string(features), hash, state, p.TenantID, p.TargetEntityID, p.TargetType, rev).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, operational.ErrCaseChanged
	}
	return version, err
}

// Project the locked row once per image. Prefer inline feature values, never
// round integers through float64, and exclude only host-managed citations.
func domainSurface(p *operational.ChangeProposal, props, inline map[string]json.RawMessage, business string) (fact.Surface, error) {
	values := maps.Clone(props)
	for name, b := range inline {
		var feature struct {
			Value json.RawMessage `json:"value"`
		}
		if err := json.Unmarshal(b, &feature); err != nil {
			return fact.Surface{}, err
		}
		if len(feature.Value) > 0 {
			values[name] = feature.Value
		}
	}
	delete(values, "provenance")
	fields := map[fact.Field]fact.Cell{}
	k := fact.Field{Type: p.TargetType, ID: p.TargetEntityID}
	for name, b := range values {
		k.Property = name
		text := string(b)
		if len(b) > 0 && b[0] == '"' {
			if err := json.Unmarshal(b, &text); err != nil {
				return fact.Surface{}, err
			}
		}
		fields[k] = fact.Cell{Value: text}
	}
	k.Property = "business_state"
	fields[k] = fact.Cell{Value: business}
	return fact.Freeze(fact.Scope{Tenant: p.TenantID, Namespace: "domain", ID: "root"}, fields)
}

func lockedInput(before fact.Surface, p *operational.ChangeProposal, def schema.ActionDef, d operational.ActionDecision, release string, rev int64, commit logobject.Commit) (action.Input, error) {
	var typed map[string]struct {
		Type  string `json:"type"`
		Value any    `json:"value"`
	}
	dec := json.NewDecoder(bytes.NewReader(d.Parameters))
	dec.UseNumber()
	if !json.Valid(d.Parameters) || dec.Decode(&typed) != nil || typed == nil {
		return action.Input{}, operational.ErrCaseChanged
	}
	params := map[string]any{}
	for name, v := range typed {
		if !slices.ContainsFunc(def.Parameters, func(param schema.ActionParamDef) bool { return param.Name == name && param.Type == v.Type }) {
			return action.Input{}, operational.ErrCaseChanged
		}
		params[name] = v.Value
	}
	// A no-op patch still creates provenance. Limit those writes too.
	for name := range p.PatchProps {
		transition := slices.ContainsFunc(def.StateTransitions, func(s schema.ActionStateTransitionDef) bool { return s.Property == name })
		if !transition && !slices.ContainsFunc(def.Effects, func(e schema.ActionEffectDef) bool { return e.Target == p.TargetType+"."+name }) {
			return action.Input{}, operational.ErrProposalWriteGateRequired
		}
	}
	evidence := []schema.EvidenceRef{{ID: d.Anchor.ArtifactID, Locator: d.Anchor.ContentHash}}
	return action.Input{
		Scope: before.Scope(), Before: before, Actor: commit.Actor, ActorKind: p.AdjudicatedByKind, At: commit.At,
		Authorized: true, VerifiedApproval: commit.Ref, VerifiedEvidence: evidence, ModelVersion: release, ActionVersion: d.Version,
		ExpectedRevision: d.Revision, Revision: rev,
		Proposal: schema.ActionProposal{ID: p.ID, ActionRef: d.ActionID, TargetRef: schema.ObjectRef{Type: p.TargetType, ID: p.TargetEntityID},
			Parameters: params, ApprovalRef: commit.Ref, EvidenceRefs: evidence},
	}, nil
}
