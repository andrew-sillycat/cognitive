// Package action checks proposed and actual changes. It never grants access,
// performs writes or owns the host's transaction.
package action

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type FunctionKey struct{ ID, Version string }
type Bindings map[FunctionKey]func(context.Context, map[string]any) (any, error)

// Only Proposal is a request. All other fields are authoritative host inputs,
// refreshed under lock before Verify.
type Input struct {
	Scope                       fact.Scope
	Actor, ActorKind            string
	At                          time.Time
	ModelVersion, ActionVersion string
	ExpectedRevision, Revision  int64
	Authorized                  bool
	VerifiedApproval            string
	VerifiedEvidence            []schema.EvidenceRef
	Proposal                    schema.ActionProposal
	Before                      fact.Surface
}

type Outcome struct{ After fact.Surface }

type Plan struct {
	model   *schema.OntologyModel
	actions map[string]*contract
}

type contract struct {
	def         schema.ActionDef
	namespace   string
	properties  map[string]schema.PropertyDef
	transitions map[string]map[string]string
	acceptance  map[string]schema.AcceptanceDef
	effects     map[string]string
	gates       []gate
}

// Compile takes the approved action set for this writer. Never ignore an
// unrecognized effect or condition and proceed with a partial plan.
func Compile(m *schema.OntologyModel, bindings Bindings) (*Plan, error) {
	if m == nil || m.Version == "" {
		return nil, errors.New("missing release")
	}
	if _, err := modelcheck.LogSources(m); err != nil {
		return nil, err
	}
	m = schema.CloneOntologyModel(m)
	p := &Plan{model: m, actions: map[string]*contract{}}
	used := map[FunctionKey]bool{}
	for _, a := range m.Actions {
		if a.ID == "" || a.TargetEntity == "" || p.actions[a.ID] != nil || a.Status != "" && a.Status != "published" {
			return nil, fmt.Errorf("invalid action %q", a.ID)
		}
		if a.Version == "" {
			a.Version = m.Version
		}
		c, err := compileChanges(m, a)
		if err != nil {
			return nil, fmt.Errorf("action %s: %w", a.ID, err)
		}
		if err = c.compileGates(m, bindings, used); err != nil {
			return nil, fmt.Errorf("action %s: %w", a.ID, err)
		}
		p.actions[a.ID] = c
	}
	if len(bindings) != len(used) {
		return nil, errors.New("unknown or unused native binding")
	}
	return p, nil
}

func compileChanges(m *schema.OntologyModel, a schema.ActionDef) (*contract, error) {
	if err := a.ValidateStateChanges(); err != nil {
		return nil, err
	}
	if len(a.Effects)+len(a.StateTransitions) == 0 {
		return nil, errors.New("missing effects")
	}
	c := &contract{def: a, properties: map[string]schema.PropertyDef{}, transitions: map[string]map[string]string{}, acceptance: map[string]schema.AcceptanceDef{}, effects: map[string]string{}}
	if e, ok := m.EntityTypes[a.TargetEntity]; ok {
		c.namespace = "domain"
		for name, prop := range e.Properties {
			if !slices.Contains(e.IdentityFields, name) && prop.Scope != schema.ScopeType {
				c.properties[name] = prop
			}
		}
		if len(e.States.Values) > 0 {
			c.properties["business_state"] = schema.PropertyDef{Type: "enum", Validation: &schema.ValidationDef{Enum: e.States.Values}}
		}
	}
	for _, h := range m.HostObjectTypes {
		if h.ObjectType != a.TargetEntity {
			continue
		}
		if c.namespace != "" {
			return nil, errors.New("ambiguous target namespace")
		}
		c.namespace = h.Namespace
		for name, state := range h.Properties {
			c.properties[name] = schema.PropertyDef{Type: "enum", Validation: &schema.ValidationDef{Enum: state.Enum}}
			if state.Acceptance != nil {
				c.acceptance[name] = *state.Acceptance
			}
		}
	}
	params := map[string]string{}
	for _, v := range a.Parameters {
		if v.Name == "" || v.Type == "" || params[v.Name] != "" {
			return nil, errors.New("invalid parameter")
		}
		params[v.Name] = v.Type
	}
	for _, s := range a.StateTransitions {
		prop := c.properties[s.Property]
		if s.ObjectType != a.TargetEntity || prop.Validation == nil || !slices.Contains(prop.Validation.Enum, s.From) ||
			!slices.Contains(prop.Validation.Enum, s.To) || s.From == s.To {
			return nil, errors.New("invalid transition")
		}
		if c.transitions[s.Property] == nil {
			c.transitions[s.Property] = map[string]string{}
		}
		c.transitions[s.Property][s.From] = s.To
	}
	for _, e := range a.Effects {
		name, local := strings.CutPrefix(e.Target, a.TargetEntity+".")
		param, bound := strings.CutPrefix(e.Expression, "params.")
		if !local || !bound || e.EffectType != "update_property" || params[param] == "" || params[param] != c.properties[name].Type || c.namespace != "domain" {
			return nil, fmt.Errorf("unsupported effect %s", e.Target)
		}
		c.effects[name] = param
	}
	return c, nil
}

func (p *Plan) Check(ctx context.Context, in Input) (schema.GuardDecision, error) {
	return p.check(ctx, in, nil)
}

func (p *Plan) Verify(ctx context.Context, in Input, out Outcome) (schema.GuardDecision, error) {
	return p.check(ctx, in, &out)
}

func (p *Plan) check(ctx context.Context, in Input, out *Outcome) (schema.GuardDecision, error) {
	q := in.Proposal
	d := schema.GuardDecision{ProposalRef: q.ID, DecidedAt: in.At.UTC().Format(time.RFC3339Nano), Decision: "deny"}
	fail := func(reason string, err error) (schema.GuardDecision, error) {
		d.Reason = reason
		d.Checks = append(d.Checks, schema.GuardCheck{Name: reason, Reason: reason})
		return d, err
	}
	if err := ctx.Err(); err != nil {
		return fail("cancelled", err)
	}
	c := p.actions[q.ActionRef]
	if c == nil || !in.Authorized || in.Actor == "" || in.At.IsZero() || q.ID == "" || q.TargetRef.ID == "" ||
		q.TargetRef.Type != c.def.TargetEntity || in.Scope.Namespace != c.namespace || in.Before.Scope() != in.Scope ||
		p.model.ValidateActionActor(q.ActionRef, in.ActorKind) != nil {
		return fail("unauthorized_or_invalid_target", nil)
	}
	if in.ModelVersion != p.model.Version || in.ActionVersion != c.def.Version || in.Revision < 1 || in.ExpectedRevision != in.Revision {
		return fail("stale", errors.New("model, action or target version changed"))
	}
	n := 0
	for _, param := range c.def.Parameters {
		v, ok := q.Parameters[param.Name]
		if !ok && !param.Required {
			continue
		}
		if schema.ValidateScalarValue(param.Type, v, nil) != nil {
			return fail("invalid_parameter", nil)
		}
		n++
	}
	if n != len(q.Parameters) {
		return fail("unknown_parameter", nil)
	}
	for _, ref := range q.EvidenceRefs {
		if ref.ID == "" || !slices.Contains(in.VerifiedEvidence, ref) {
			return fail("unverified_evidence", nil)
		}
	}
	d.EvidenceRefs = slices.Clone(q.EvidenceRefs)
	for _, g := range c.gates {
		d.LogicRefs = append(d.LogicRefs, g.id)
		if g.evidence && len(q.EvidenceRefs) == 0 {
			return fail("missing_evidence", nil)
		}
		ok, err := g.run(ctx, in)
		if err != nil || !ok {
			return fail(g.id, err)
		}
		d.Checks = append(d.Checks, schema.GuardCheck{Name: g.id, Passed: true})
	}
	if err := ctx.Err(); err != nil {
		return fail("cancelled", err)
	}
	if c.def.Governance.RequiresApproval || q.ApprovalRef != "" {
		if in.VerifiedApproval == "" || in.VerifiedApproval != q.ApprovalRef {
			d.Decision = "review"
			return fail("approval_required", nil)
		}
	}
	expected, err := c.expected(in)
	if err != nil {
		return fail(err.Error(), nil)
	}
	if out != nil {
		if out.After.Scope() != in.Scope || !matches(in.Before, out.After, expected) {
			return fail("unexpected_write_set", nil)
		}
		for name, a := range c.acceptance {
			if err := fact.VerifyAcceptance(in.Before, out.After, c.def.TargetEntity, name, a); err != nil {
				return fail("invalid_acceptance", nil)
			}
		}
	}
	d.Decision = "allow"
	d.Checks = append(d.Checks, schema.GuardCheck{Name: "contract", Passed: true})
	return d, nil
}

func (c *contract) expected(in Input) (map[fact.Field]fact.Cell, error) {
	q := in.Proposal
	want := map[fact.Field]fact.Cell{}
	for name, edges := range c.transitions {
		k := fact.Field{Type: q.TargetRef.Type, ID: q.TargetRef.ID, Property: name}
		v, ok := in.Before.Get(k)
		if !ok || edges[v.Value] == "" {
			return nil, errors.New("illegal_transition")
		}
		v.Value = edges[v.Value]
		if a, ok := c.acceptance[name]; ok && v.Value == a.Accepted {
			if v.Digest == "" || v.Dimension == "" || !slices.ContainsFunc(q.EvidenceRefs, func(e schema.EvidenceRef) bool { return e.ID == v.Evidence }) {
				return nil, errors.New("missing_candidate_evidence")
			}
			// An explicit model parameter and an authorized retirement edge
			// are both necessary to modify a second candidate.
			if id, ok := q.Parameters["replaces"].(string); ok {
				oldKey := k
				oldKey.ID = id
				old, exists := in.Before.Get(oldKey)
				if !exists || id == k.ID || old.Value != a.Accepted || old.Dimension != v.Dimension || edges[old.Value] != a.Superseded {
					return nil, errors.New("invalid_replacement")
				}
				old.Value = a.Superseded
				want[oldKey] = old
				v.Replaces = id
			}
		}
		want[k] = v
	}
	for name, param := range c.effects {
		k := fact.Field{Type: q.TargetRef.Type, ID: q.TargetRef.ID, Property: name}
		v, ok := in.Before.Get(k)
		prop := c.properties[name]
		value := q.Parameters[param]
		if !ok || schema.ValidateScalarValue(prop.Type, value, prop.Validation) != nil {
			return nil, errors.New("invalid_effect")
		}
		v.Value = fmt.Sprint(value)
		want[k] = v
	}
	return want, nil
}

// Check both directions: dropped fields and additional writes are violations,
// even for properties or relations that have no history definition.
func matches(before, after fact.Surface, want map[fact.Field]fact.Cell) bool {
	for k, v := range before.Cells() {
		if next, ok := want[k]; ok {
			v = next
		}
		if actual, ok := after.Get(k); !ok || actual != v {
			return false
		}
	}
	for k := range after.Cells() {
		if _, ok := before.Get(k); !ok {
			return false
		}
	}
	return true
}
