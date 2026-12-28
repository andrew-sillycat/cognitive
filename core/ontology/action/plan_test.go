package action_test

import (
	"context"
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/action"
	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

var status = fact.Field{Type: "Order", ID: "1", Property: "status"}
var amount = fact.Field{Type: "Order", ID: "1", Property: "amount"}

func frozen(t *testing.T, scope fact.Scope, fields map[fact.Field]fact.Cell) fact.Surface {
	t.Helper()
	s, err := fact.Freeze(scope, fields)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func order(t *testing.T) (*schema.OntologyModel, action.Input, action.Outcome) {
	m := &schema.OntologyModel{Version: "v1", EntityTypes: map[string]schema.EntityTypeDef{
		"Order": {Properties: map[string]schema.PropertyDef{
			"status": {Type: "string", Validation: &schema.ValidationDef{Enum: []string{"pending", "paid"}}},
			"amount": {Type: "money_fen"},
		}},
	}, Actions: []schema.ActionDef{{ID: "pay", Version: "1", TargetEntity: "Order",
		Governance:       schema.ActionGovernance{RequiresApproval: true, AllowedActorKinds: []string{"human"}},
		StateTransitions: []schema.ActionStateTransitionDef{{ObjectType: "Order", Property: "status", From: "pending", To: "paid"}},
	}}}
	e := schema.EvidenceRef{ID: "receipt", Locator: "hash"}
	in := action.Input{Actor: "alice", ActorKind: "human", Authorized: true, At: time.Now(), ModelVersion: "v1", ActionVersion: "1",
		Scope: fact.Scope{Tenant: "t", Namespace: "domain", ID: "root"}, Revision: 2, ExpectedRevision: 2,
		VerifiedApproval: "ok", VerifiedEvidence: []schema.EvidenceRef{e},
		Proposal: schema.ActionProposal{ID: "p", ActionRef: "pay", TargetRef: schema.ObjectRef{Type: "Order", ID: "1"}, ApprovalRef: "ok", EvidenceRefs: []schema.EvidenceRef{e}}}
	fields := map[fact.Field]fact.Cell{status: {Value: "pending"}, amount: {Value: "9007199254740993"}}
	in.Before = frozen(t, in.Scope, fields)
	fields[status] = fact.Cell{Value: "paid"}
	return m, in, action.Outcome{After: frozen(t, in.Scope, fields)}
}

func TestGovernedChanges(t *testing.T) {
	m, in, out := order(t)
	p, err := action.Compile(m, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.Actions[0].Governance.AllowedActorKinds[0] = "agent"
	if d, err := p.Check(t.Context(), in); err != nil || d.Decision != "allow" {
		t.Fatal(d, err)
	}
	if d, err := p.Verify(t.Context(), in, out); err != nil || d.Decision != "allow" {
		t.Fatal(d, err)
	}
	for _, tc := range []string{"revoke", "stale", "version", "action", "agent", "approval", "anchor", "relation", "amount", "omit", "delete", "other", "scope", "param", "source"} {
		t.Run(tc, func(t *testing.T) {
			i, o := in, out
			fields := maps.Collect(out.After.Cells())
			switch tc {
			case "revoke":
				i.Authorized = false
			case "stale":
				i.Revision++
			case "version":
				i.ModelVersion = "v2"
			case "action":
				i.ActionVersion = "2"
			case "agent":
				i.ActorKind = "agent"
			case "approval":
				i.VerifiedApproval = ""
			case "anchor":
				i.VerifiedEvidence = []schema.EvidenceRef{{ID: "receipt", Locator: "new"}}
			case "relation":
				fields[fact.Field{Relation: true, Type: "Guarantee", ID: "1", Property: "to"}] = fact.Cell{Value: "other"}
			case "amount":
				fields[amount] = fact.Cell{Value: "9007199254740992"}
			case "omit":
				fields[status] = fact.Cell{Value: "pending"}
			case "delete":
				delete(fields, amount)
			case "other":
				i.Proposal.TargetRef.ID = "2"
			case "scope":
				i.Scope.Tenant = "different"
			case "param":
				i.Proposal.Parameters = map[string]any{"unknown": true}
			case "source":
				i.Before = out.After
			}
			o.After = frozen(t, i.Scope, fields)
			d, _ := p.Verify(t.Context(), i, o)
			if d.Decision == "allow" || tc == "approval" && d.Decision != "review" {
				t.Fatal(d)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if d, err := p.Check(ctx, in); d.Decision == "allow" || !errors.Is(err, context.Canceled) {
		t.Fatal(d, err)
	}
}

func TestModelOwnedGates(t *testing.T) {
	m, in, out := order(t)
	m.Actions[0].Parameters = []schema.ActionParamDef{{Name: "number", Type: "money_fen", Required: true}}
	m.Actions[0].Effects = []schema.ActionEffectDef{{EffectType: "update_property", Target: "Order.amount", Expression: "params.number"}}
	m.Actions[0].Preconditions = []string{"function://positive@1.0.0", "function://available@2.0.0"}
	m.Logic = []schema.LogicDef{{ID: "bound", Governs: []string{"pay"}, Resolution: schema.ResolutionDef{Kind: "deterministic"},
		Condition: &schema.LogicConditionDef{
			All: []schema.LogicPredicateDef{{Fact: "Order.amount", Operator: "gt", Value: int64(9007199254740992)}},
			Any: []schema.LogicPredicateDef{{Fact: "Order.status", Operator: "equals", Value: "pending"}},
			Not: []schema.LogicPredicateDef{{Fact: "Order.status", Operator: "equals", Value: "paid"}},
		}, Evidence: &schema.LogicEvidenceDef{Required: true}}}
	m.Functions = []schema.FunctionSpec{
		{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "positive", Version: "1.0.0"}, Deterministic: true, Mode: "calculation", ImplementationRef: "expr://number > 0"},
		{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "available", Version: "2.0.0"}, Deterministic: true, Mode: "registered"},
	}
	for j := range m.Functions {
		m.Functions[j].Inputs = []schema.FunctionPort{{Name: "number", Type: "money_fen", Required: true}}
		m.Functions[j].Outputs = []schema.FunctionPort{{Name: "ok", Type: "boolean"}}
	}
	in.Proposal.Parameters = map[string]any{"number": int64(22)}
	cells := maps.Collect(out.After.Cells())
	cells[amount] = fact.Cell{Value: "22"}
	out.After = frozen(t, in.Scope, cells)
	native := func(ctx context.Context, args map[string]any) (any, error) { return args["number"] == int64(22), nil }
	key := action.FunctionKey{ID: "available", Version: "2.0.0"}
	for _, b := range []action.Bindings{nil, {{ID: "available", Version: "1.0.0"}: native}, {key: native, {ID: "positive", Version: "1.0.0"}: native}} {
		if _, err := action.Compile(m, b); err == nil {
			t.Fatal("missing, stale or overriding binding")
		}
	}
	for range 2 {
		b := action.Bindings{key: native}
		p, err := action.Compile(m, b)
		if err != nil {
			t.Fatal(err)
		}
		delete(b, key)
		if d, err := p.Verify(t.Context(), in, out); err != nil || d.Decision != "allow" || len(d.LogicRefs) != 3 {
			t.Fatal(d, err)
		}
		for _, n := range []int64{0, 23} {
			i := in
			i.Proposal.Parameters = map[string]any{"number": n}
			if d, _ := p.Check(t.Context(), i); d.Decision != "deny" {
				t.Fatal(d)
			}
		}
		i := in
		i.Proposal.EvidenceRefs = nil
		if d, _ := p.Check(t.Context(), i); d.Decision != "deny" {
			t.Fatal(d)
		}
	}
	b := action.Bindings{key: func(context.Context, map[string]any) (any, error) { return true, errors.New("offline") }}
	p, err := action.Compile(m, b)
	if err != nil {
		t.Fatal(err)
	}
	if d, err := p.Check(t.Context(), in); err == nil || d.Decision != "deny" {
		t.Fatal(d, err)
	}
	m.Logic[0].Condition.All[0].Operator = "unsupported"
	if _, err := action.Compile(m, b); err == nil {
		t.Fatal("unknown predicate")
	}
}

func TestRuleRequiresTypedFacts(t *testing.T) {
	m, in, _ := order(t)
	m.Actions[0].Preconditions = []string{"amount > 0", "unpaid"}
	m.Logic = []schema.LogicDef{{ID: "unpaid", Resolution: schema.ResolutionDef{Kind: "deterministic"},
		Condition: &schema.LogicConditionDef{Not: []schema.LogicPredicateDef{{Fact: "Order.amount", Operator: "equals", Value: int64(1)}}}}}
	p, err := action.Compile(m, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d, err := p.Check(t.Context(), in); err != nil || d.Decision != "allow" {
		t.Fatal(d, err)
	}
	for _, value := range []string{"", "1", "0", "not-an-integer"} {
		cells := maps.Collect(in.Before.Cells())
		if value == "" {
			delete(cells, amount)
		} else {
			cells[amount] = fact.Cell{Value: value}
		}
		i := in
		i.Before = frozen(t, i.Scope, cells)
		if d, _ := p.Check(t.Context(), i); d.Decision != "deny" {
			t.Fatal(value, d)
		}
	}
}

func TestUnloggedReplacement(t *testing.T) {
	m, in, _ := order(t)
	m.HostObjectTypes = []schema.HostObjectTypeDef{{Namespace: "casebook", ObjectType: "Candidate", Properties: map[string]schema.HostStateDef{
		"status": {Enum: []string{"accepted", "superseded", "pending"}, OnChange: true, Acceptance: &schema.AcceptanceDef{Accepted: "accepted", Superseded: "superseded"}},
	}}}
	a := &m.Actions[0]
	a.TargetEntity = "Candidate"
	a.Parameters = []schema.ActionParamDef{{Name: "replaces", Type: "string", Required: true}}
	a.StateTransitions = []schema.ActionStateTransitionDef{
		{ObjectType: "Candidate", Property: "status", From: "accepted", To: "superseded"},
		{ObjectType: "Candidate", Property: "status", From: "pending", To: "accepted"},
	}
	m.Domain = "casebook"
	m.EntityTypes = map[string]schema.EntityTypeDef{"Case": {Alias: "Case", IdentityFields: []string{"id"}, Properties: map[string]schema.PropertyDef{"id": {Type: "string"}}}}
	raw, err := yaml.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = loader.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"ambiguous", "unknown", "write"} {
		invalid := schema.CloneOntologyModel(m)
		switch bad {
		case "ambiguous":
			h := invalid.HostObjectTypes[0]
			h.Namespace = "other"
			invalid.HostObjectTypes = append(invalid.HostObjectTypes, h)
		case "unknown":
			invalid.Actions[0].StateTransitions[0].From = "unknown"
		case "write":
			invalid.Actions[0].Effects = []schema.ActionEffectDef{{EffectType: "update_property", Target: "Candidate.status"}}
		}
		raw, err := yaml.Marshal(invalid)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := loader.Parse(raw); err == nil {
			t.Fatal("invalid host contract:", bad)
		}
	}
	p, err := action.Compile(m, nil)
	if err != nil {
		t.Fatal(err)
	}
	in.Scope = fact.Scope{Tenant: "t", Namespace: "casebook", ID: "DD-17"}
	in.Proposal.TargetRef = schema.ObjectRef{Type: "Candidate", ID: "C"}
	in.Proposal.Parameters = map[string]any{"replaces": "A"}
	old := fact.Field{Type: "Candidate", ID: "A", Property: "status"}
	next := fact.Field{Type: "Candidate", ID: "C", Property: "status"}
	x := fact.Cell{Value: "accepted", Digest: "old", Evidence: "first", Dimension: "income"}
	y := fact.Cell{Value: "pending", Digest: "new", Evidence: "receipt", Dimension: "income"}
	pair := func() fact.Surface { return frozen(t, in.Scope, map[fact.Field]fact.Cell{old: x, next: y}) }
	in.Before = pair()
	x.Value, y.Value, y.Replaces = "superseded", "accepted", "A"
	if d, err := p.Verify(t.Context(), in, action.Outcome{After: pair()}); err != nil || d.Decision != "allow" {
		t.Fatal(d, err)
	}
	x.Evidence = "changed"
	if d, _ := p.Verify(t.Context(), in, action.Outcome{After: pair()}); d.Decision != "deny" {
		t.Fatal(d)
	}
}
