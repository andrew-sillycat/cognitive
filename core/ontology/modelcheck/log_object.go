package modelcheck

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var logToken = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.:+-]{0,127}$`)
var logIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)

func uniqueCodes(values []string) bool {
	seen := map[string]bool{}
	for _, v := range values {
		if !logToken.MatchString(v) || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

func checkHostTransitions(m *schema.OntologyModel, a schema.ActionDef) error {
	var host *schema.HostObjectTypeDef
	for i, h := range m.HostObjectTypes {
		if h.ObjectType == a.TargetEntity {
			if host != nil {
				return fmt.Errorf("ambiguous host type")
			}
			host = &m.HostObjectTypes[i]
		}
	}
	if host == nil || len(a.StateTransitions) == 0 || len(a.Effects) != 0 {
		return fmt.Errorf("expected host state transitions only")
	}
	if err := a.ValidateStateChanges(); err != nil {
		return err
	}
	for _, s := range a.StateTransitions {
		values := host.Properties[s.Property].Enum
		if s.ObjectType != a.TargetEntity || !slices.Contains(values, s.From) || !slices.Contains(values, s.To) || s.From == s.To {
			return fmt.Errorf("invalid host transition for %s", s.Property)
		}
	}
	return nil
}

// LogSources is shared by static validation and the runtime plan compiler.
func LogSources(m *schema.OntologyModel) (map[schema.LogSource]schema.HostStateDef, error) {
	hosts := map[[2]string]schema.HostObjectTypeDef{}
	for _, h := range m.HostObjectTypes {
		key := [2]string{h.Namespace, h.ObjectType}
		if h.Namespace == "domain" || !logToken.MatchString(h.Namespace) || !logToken.MatchString(h.ObjectType) || len(h.Properties) == 0 || hosts[key].ObjectType != "" {
			return nil, fmt.Errorf("invalid or duplicate host object %v", key)
		}
		hosts[key] = h
		for name, p := range h.Properties {
			if !logToken.MatchString(name) || len(p.Enum) == 0 || !uniqueCodes(p.Enum) || !p.OnChange {
				return nil, fmt.Errorf("invalid host state %v.%s", key, name)
			}
			if a := p.Acceptance; a != nil {
				if a.Accepted == a.Superseded || !slices.Contains(p.Enum, a.Accepted) || !slices.Contains(p.Enum, a.Superseded) {
					return nil, fmt.Errorf("invalid acceptance contract %v.%s", key, name)
				}
			}
		}
	}
	states := make(map[schema.LogSource]schema.HostStateDef)
	protected := map[string]bool{}
	for _, d := range m.LogObjectTypes {
		s := d.Source
		if !logIdentifier.MatchString(d.ID) || !logToken.MatchString(d.Version) || d.Kind != "state_transition" || !d.Capture.OnChange ||
			!logToken.MatchString(d.ReadPolicy) || (d.RetentionClass != "" && !logToken.MatchString(d.RetentionClass)) {
			return nil, fmt.Errorf("invalid log contract %q", d.ID)
		}
		for _, id := range []string{d.ID, d.HistoryLink()} {
			if _, used := m.EntityTypes[id]; used || protected[id] || slices.ContainsFunc(m.Relations, func(r schema.RelationDef) bool { return r.Type == id }) {
				return nil, fmt.Errorf("duplicate or reserved name %q", id)
			}
			protected[id] = true
		}
		if _, ok := states[s]; ok {
			return nil, fmt.Errorf("duplicate source %+v", s)
		}
		p := hosts[[2]string{s.Namespace, s.ObjectType}].Properties[s.Property]
		if s.Namespace == "domain" {
			if !logIdentifier.MatchString(s.ObjectType) || !logIdentifier.MatchString(s.Property) {
				return nil, fmt.Errorf("invalid domain history source %+v", s)
			}
			e, ok := m.EntityTypes[s.ObjectType]
			f, found := e.Properties[s.Property]
			if !ok || e.ObjectKind == schema.ObjectKindOperational || f.Scope == schema.ScopeType || slices.Contains(e.IdentityFields, s.Property) {
				return nil, fmt.Errorf("invalid entity state %+v", s)
			}
			p.OnChange = true
			if s.Property == "business_state" {
				p.Enum = e.States.Values
			} else if found && f.Validation != nil && (f.Type == "string" || f.Type == "enum") {
				p.Enum = f.Validation.Enum
			}
		}
		if !p.OnChange || d.Capture.Initial && !p.Initial || len(p.Enum) == 0 || !uniqueCodes(p.Enum) {
			return nil, fmt.Errorf("unknown or unsupported state source %+v", s)
		}
		states[s] = p
		if !uniqueCodes(d.Semantics.TerminalValues) {
			return nil, fmt.Errorf("duplicate terminal value in %s", d.ID)
		}
		for _, v := range d.Semantics.TerminalValues {
			if !slices.Contains(p.Enum, v) {
				return nil, fmt.Errorf("unknown terminal %q in %s", v, d.ID)
			}
		}
		edges := map[schema.LogTransition]bool{}
		for _, edge := range d.Semantics.ReworkTransitions {
			if edges[edge] || edge.From == edge.To || !slices.Contains(p.Enum, edge.From) || !slices.Contains(p.Enum, edge.To) {
				return nil, fmt.Errorf("invalid rework edge %+v in %s", edge, d.ID)
			}
			edges[edge] = true
		}
	}
	if len(protected) == 0 {
		return states, nil
	}
	for _, a := range m.Actions {
		targets := []string{a.TargetEntity}
		for _, e := range a.Effects {
			targets = append(targets, e.Target)
		}
		for _, e := range a.StateTransitions {
			targets = append(targets, e.ObjectType, e.Property)
		}
		for _, target := range targets {
			for _, part := range strings.FieldsFunc(target, func(r rune) bool { return strings.ContainsRune(".:/[] ", r) }) {
				if protected[part] || protected[target] {
					return nil, fmt.Errorf("action %s targets read-only history %s", a.ID, target)
				}
			}
		}
	}
	return states, nil
}
