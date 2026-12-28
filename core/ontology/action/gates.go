package action

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/eval"
	"github.com/andrew-sillycat/cognitive/core/ontology/fact"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type gate struct {
	id       string
	evidence bool
	run      func(context.Context, Input) (bool, error)
}

func (c *contract) compileGates(m *schema.OntologyModel, bindings Bindings, used map[FunctionKey]bool) error {
	refs := slices.Clone(c.def.Preconditions)
	for _, r := range c.def.AppliedLogics {
		if r.Stage != schema.LogicStagePreValidation {
			return fmt.Errorf("unsupported rule stage %s", r.Stage)
		}
		refs = append(refs, r.LogicID)
	}
	rules := map[string]schema.LogicDef{}
	for _, r := range m.Logic {
		if _, ok := rules[r.ID]; ok {
			return fmt.Errorf("ambiguous rule %q", r.ID)
		}
		rules[r.ID] = r
		if slices.Contains(r.Governs, c.def.ID) {
			refs = append(refs, r.ID)
		}
	}
	seen := map[string]bool{}
	for _, id := range refs {
		if seen[id] {
			continue
		}
		seen[id] = true
		g := gate{id: id}
		var err error
		if strings.HasPrefix(id, "function://") {
			err = c.functionGate(&g, m.Functions, bindings, used)
		} else if rule, exists := rules[id]; exists {
			err = c.ruleGate(&g, rule)
		} else if slices.Contains(c.def.Preconditions, id) && strings.ContainsAny(id, "<>=!") {
			err = c.ruleGate(&g, schema.LogicDef{ID: id, Expression: id, Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}})
		} else {
			return fmt.Errorf("missing rule %s", id)
		}
		if err != nil {
			return fmt.Errorf("gate %s: %w", id, err)
		}
		c.gates = append(c.gates, g)
	}
	return nil
}

func (c *contract) functionGate(g *gate, specs []schema.FunctionSpec, bindings Bindings, used map[FunctionKey]bool) error {
	ref, err := schema.ParseJourneyRef(string(schema.ContextBlockTool), g.id)
	if err != nil {
		return err
	}
	key := FunctionKey{ref.ID, ref.Version}
	var f schema.FunctionSpec
	for _, s := range specs {
		if s.ID == ref.ID && s.Version == ref.Version {
			if f.ID != "" {
				return errors.New("ambiguous function")
			}
			f = s
		}
	}
	if !f.Deterministic || f.Status != "" && f.Status != "published" || len(f.Outputs) != 1 ||
		(f.Outputs[0].Type != "boolean" && f.Outputs[0].Type != "bool") {
		return errors.New("expected a pinned deterministic boolean function")
	}
	inputs := map[string]bool{}
	for _, port := range f.Inputs {
		if inputs[port.Name] || !slices.ContainsFunc(c.def.Parameters, func(v schema.ActionParamDef) bool { return v.Name == port.Name && v.Type == port.Type }) {
			return fmt.Errorf("invalid input %s", port.Name)
		}
		inputs[port.Name] = true
	}
	run := bindings[key]
	expr, pure := strings.CutPrefix(f.ImplementationRef, "expr://")
	switch {
	case pure && (f.Mode == "calculation" || f.Mode == "expression"):
		names, err := eval.AnalyzeExpression(expr)
		if err != nil {
			return err
		}
		for _, name := range names {
			if !inputs[name] {
				return fmt.Errorf("undeclared input %s", name)
			}
		}
		run = func(_ context.Context, args map[string]any) (any, error) { return eval.EvalExactExpression(expr, args) }
	case !pure && f.Mode == "registered" && run != nil:
		used[key] = true
	default:
		return errors.New("unsupported or unbound function")
	}
	g.run = func(ctx context.Context, in Input) (bool, error) {
		args := map[string]any{}
		for _, port := range f.Inputs {
			v := in.Proposal.Parameters[port.Name]
			if err := schema.ValidateScalarValue(port.Type, v, port.Validation); err != nil {
				return false, err
			}
			args[port.Name] = v
		}
		v, err := run(ctx, args)
		if err != nil {
			return false, err
		}
		if err := schema.ValidateScalarValue(f.Outputs[0].Type, v, f.Outputs[0].Validation); err != nil {
			return false, err
		}
		return v.(bool), nil
	}
	return nil
}

var operators = map[string]string{"equals": "==", "eq": "==", "ne": "!=", "gt": ">", "gte": ">=", "lt": "<", "lte": "<="}

// Resolve only fields declared on the locked target. Missing values must
// produce an error even in a negated predicate.
func (c *contract) ruleGate(g *gate, r schema.LogicDef) error {
	if r.ID == "" || r.Resolution.Kind != schema.ResolutionDeterministic || r.Status != "" && r.Status != "published" ||
		r.Scope != nil || r.AppliesTo != "" && r.AppliesTo != c.def.TargetEntity || r.ApproverRole != "" ||
		r.Strength != "" && r.Strength != schema.StrengthHard || r.EffectiveFrom != "" || r.EffectiveUntil != "" ||
		len(r.Writes)+len(r.ReviewWhen)+len(r.ExclusiveWith) > 0 || (r.Condition == nil) == (r.Expression == "") {
		return errors.New("unknown or unsupported deterministic rule")
	}
	if r.Evidence != nil {
		if r.Evidence.SourceSpanRequired || len(r.Evidence.Fields) > 0 {
			return errors.New("unsupported evidence scope")
		}
		g.evidence = r.Evidence.Required
	}
	var refs []string
	if r.Condition == nil {
		var err error
		refs, err = eval.AnalyzeExpression(r.Expression)
		if err != nil {
			return err
		}
	} else {
		for _, group := range [][]schema.LogicPredicateDef{r.Condition.All, r.Condition.Any, r.Condition.Not} {
			for _, p := range group {
				if operators[p.Operator] == "" || p.Value == nil {
					return errors.New("unsupported predicate")
				}
				refs = append(refs, p.Fact)
			}
		}
		if len(refs) == 0 {
			return errors.New("empty condition")
		}
	}
	for _, ref := range refs {
		if c.properties[strings.TrimPrefix(ref, c.def.TargetEntity+".")].Type == "" {
			return fmt.Errorf("unknown fact %s", ref)
		}
	}
	g.run = func(_ context.Context, in Input) (bool, error) {
		values := map[string]any{}
		for _, ref := range refs {
			name := strings.TrimPrefix(ref, c.def.TargetEntity+".")
			prop := c.properties[name]
			cell, ok := in.Before.Get(fact.Field{Type: c.def.TargetEntity, ID: in.Proposal.TargetRef.ID, Property: name})
			if !ok {
				return false, fmt.Errorf("missing fact %s", ref)
			}
			var v any = cell.Value
			switch prop.Type {
			case "money_fen", "rate_bps", "integer", "int", "int64", "long":
				v = json.Number(cell.Value)
			case "boolean", "bool":
				if cell.Value != "true" && cell.Value != "false" {
					return false, errors.New("invalid boolean")
				}
				v = cell.Value == "true"
			}
			if err := schema.ValidateScalarValue(prop.Type, v, prop.Validation); err != nil {
				return false, err
			}
			values[ref] = v
		}
		if r.Condition != nil {
			return evaluate(r.Condition, values)
		}
		return boolean(r.Expression, values)
	}
	return nil
}

func boolean(expr string, values map[string]any) (bool, error) {
	v, err := eval.EvalExactExpression(expr, values)
	if err != nil {
		return false, err
	}
	b, ok := v.(bool)
	if !ok {
		return false, errors.New("rule must return boolean")
	}
	return b, nil
}

func evaluate(cond *schema.LogicConditionDef, values map[string]any) (bool, error) {
	all, anyMatch, none := true, len(cond.Any) == 0, true
	for i, group := range [][]schema.LogicPredicateDef{cond.All, cond.Any, cond.Not} {
		for _, p := range group {
			b, err := boolean("lhs "+operators[p.Operator]+" rhs", map[string]any{"lhs": values[p.Fact], "rhs": p.Value})
			if err != nil {
				return false, err
			}
			switch i {
			case 0:
				all = all && b
			case 1:
				anyMatch = anyMatch || b
			case 2:
				none = none && !b
			}
		}
	}
	return all && anyMatch && none, nil
}
