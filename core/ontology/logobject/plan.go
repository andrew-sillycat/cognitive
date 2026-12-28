// Package logobject captures enum transitions inside a caller-owned transaction.
package logobject

import (
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/andrew-sillycat/cognitive/core/ontology/modelcheck"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Link struct {
	ID          string           `json:"id"`
	Source      schema.LogSource `json:"source"`
	Target      string           `json:"target"`
	Cardinality string           `json:"cardinality"`
	ReadOnly    bool             `json:"read_only"`
}

type Plan struct {
	host     string
	release  string
	defs     []schema.LogObjectTypeDef
	states   map[schema.LogSource]schema.HostStateDef
	bySource map[schema.LogSource]schema.LogObjectTypeDef
	byID     map[string]schema.LogObjectTypeDef
}

func Compile(m *schema.OntologyModel) (*Plan, error) {
	if m == nil || len(m.LogObjectTypes) > 0 && m.Version == "" {
		return nil, errors.New("log plan requires a published model")
	}
	states, err := modelcheck.LogSources(m)
	if err != nil {
		return nil, err
	}
	p := &Plan{release: m.Version, states: states, bySource: map[schema.LogSource]schema.LogObjectTypeDef{}, byID: map[string]schema.LogObjectTypeDef{}}
	for _, d := range m.LogObjectTypes {
		s := states[d.Source]
		s.Enum = slices.Clone(s.Enum)
		if s.Acceptance != nil {
			a := *s.Acceptance
			s.Acceptance = &a
		}
		states[d.Source] = s
		d.Semantics.TerminalValues = slices.Clone(d.Semantics.TerminalValues)
		d.Semantics.ReworkTransitions = slices.Clone(d.Semantics.ReworkTransitions)
		p.defs = append(p.defs, d)
		p.bySource[d.Source] = d
		p.byID[d.ID] = d
	}
	slices.SortFunc(p.defs, func(a, b schema.LogObjectTypeDef) int { return cmp.Compare(a.ID, b.ID) })
	return p, nil
}

func (p *Plan) Links() []Link {
	var out []Link
	for _, d := range p.defs {
		out = append(out, Link{d.HistoryLink(), d.Source, d.ID, "1:N", true})
	}
	return out
}

// BindHost returns a separate plan for the trusted local registration. An
// exported plan alone cannot authorize use of a foreign namespace.
func (p *Plan) BindHost(ns string, actual []schema.HostObjectTypeDef, policy func(string) bool) (*Plan, error) {
	if ns == "" || ns == "domain" {
		return nil, errors.New("invalid host namespace")
	}
	matched := false
	for _, d := range p.defs {
		s := d.Source
		if s.Namespace != ns {
			continue
		}
		if policy == nil || !policy(d.ReadPolicy) {
			return nil, fmt.Errorf("unbound history policy %s", d.ReadPolicy)
		}
		ok := slices.ContainsFunc(actual, func(h schema.HostObjectTypeDef) bool {
			return h.Namespace == ns && h.ObjectType == s.ObjectType && reflect.DeepEqual(h.Properties[s.Property], p.states[s])
		})
		if !ok {
			return nil, fmt.Errorf("unsupported history source %+v", s)
		}
		matched = true
	}
	if !matched {
		return nil, errors.New("host has no active bindings")
	}
	bound := *p
	bound.host = ns
	return &bound, nil
}

func (p *Plan) permits(ns string) bool {
	return ns != "" && (p.host == ns || p.host == "" && ns == "domain")
}
