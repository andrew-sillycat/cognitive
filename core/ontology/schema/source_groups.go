package schema

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// SourceGroup retains the original zero-based row indexes in element order.
type SourceGroup struct {
	Props map[string]any
	Rows  []int
}

func (b SourceMappingDef) GroupsRows() bool {
	return b.Descriptor["array_property"] != "" || b.Descriptor["array_order_by"] != ""
}

// groupPlan builds a private single-element view without changing the active model.
func (m *OntologyModel) groupPlan(et EntityTypeDef, b SourceMappingDef) (EntityTypeDef, SourceMappingDef, error) {
	key, order := b.Descriptor["array_property"], b.Descriptor["array_order_by"]
	p := et.Properties[key]
	if p.Type != ValueTypeStructArray || strings.TrimSpace(order) == "" || len(et.IdentityFields) == 0 {
		return et, b, fmt.Errorf("row grouping requires a struct[] property, array_order_by and entity identity")
	}
	b.FieldMap = maps.Clone(b.FieldMap)
	if b.FieldMap == nil {
		b.FieldMap = map[string]string{}
	}
	for col, id := range b.IdentityMap {
		if !slices.Contains(et.IdentityFields, id) {
			return et, b, fmt.Errorf("invalid identity %q", id)
		}
		if prev, ok := b.FieldMap[col]; ok && prev != id {
			return et, b, fmt.Errorf("conflicting identity column %s", col)
		}
		b.FieldMap[col] = id
	}
	targets := map[string]bool{}
	found := false
	for _, path := range b.FieldMap {
		targets[path] = true
		if path == key {
			return et, b, fmt.Errorf("map element fields instead of a whole array")
		}
		if strings.HasPrefix(path, key+".") {
			if _, literal := et.Properties[path]; literal {
				return et, b, fmt.Errorf("ambiguous element path %q", path)
			}
			found = true
		}
	}
	if !found {
		return et, b, fmt.Errorf("missing element fields for %s", key)
	}
	for _, id := range et.IdentityFields {
		if !targets[id] {
			return et, b, fmt.Errorf("missing identity mapping %s", id)
		}
	}
	et.Properties = maps.Clone(et.Properties)
	p.Type = ValueTypeStruct
	et.Properties[key] = p
	b.Descriptor = nil
	return et, b, m.CheckMappingPaths(et, b.FieldMap)
}

func (m *OntologyModel) CheckSourceMapping(et EntityTypeDef, b SourceMappingDef) error {
	if !b.GroupsRows() {
		return m.CheckMappingPaths(et, b.FieldMap)
	}
	_, _, err := m.groupPlan(et, b)
	return err
}

// AssembleSourceGroups requires a complete batch from one source. Never emit
// a partial replacement when one item cannot be assigned or validated.
func (m *OntologyModel) AssembleSourceGroups(entity string, b SourceMappingDef, rows []map[string]any) ([]SourceGroup, error) {
	if m == nil || (b.BindsEntity != "" && b.BindsEntity != entity) {
		return nil, fmt.Errorf("invalid grouping owner %s", entity)
	}
	et, plan, err := m.groupPlan(m.EntityTypes[entity], b)
	if err != nil {
		return nil, err
	}
	view := OntologyModel{EntityTypes: map[string]EntityTypeDef{entity: et}, StructTypes: m.StructTypes}
	key, order := b.Descriptor["array_property"], b.Descriptor["array_order_by"]
	type item struct {
		value any
		index int
	}
	type group struct {
		props map[string]any
		items map[string]item
	}
	groups := map[string]*group{}
	for i, row := range rows {
		props, e := view.AssembleSourceRow(entity, plan, row)
		if e != nil {
			return nil, fmt.Errorf("row %d: %w", i+1, e)
		}
		element := props[key]
		delete(props, key)
		ids := make([]string, len(et.IdentityFields))
		for j, k := range et.IdentityFields {
			v := props[k]
			if v == nil || strings.TrimSpace(fmt.Sprint(v)) == "" {
				return nil, fmt.Errorf("row %d: missing identity %s", i+1, k)
			}
			switch v.(type) {
			case string, int, int32, int64, uint, uint64, float64, json.Number:
				ids[j] = strings.TrimSpace(fmt.Sprint(v))
			default:
				return nil, fmt.Errorf("row %d: invalid identity %s", i+1, k)
			}
		}
		id, _ := json.Marshal(ids)
		rank, ok := row[order].(string)
		if !ok || strings.TrimSpace(rank) == "" {
			return nil, fmt.Errorf("row %d: expected nonempty text sort key %s", i+1, order)
		}
		g := groups[string(id)]
		if g == nil {
			g = &group{props, map[string]item{}}
			groups[string(id)] = g
		}
		if !reflect.DeepEqual(g.props, props) {
			return nil, fmt.Errorf("row %d: conflicting parent attributes", i+1)
		}
		if _, dup := g.items[rank]; dup {
			return nil, fmt.Errorf("row %d: duplicate %s within entity", i+1, order)
		}
		g.items[rank] = item{element, i}
	}
	out := make([]SourceGroup, 0, len(groups))
	for _, id := range slices.Sorted(maps.Keys(groups)) {
		g := groups[id]
		result := SourceGroup{Props: g.props}
		values := make([]any, 0, len(g.items))
		for _, rank := range slices.Sorted(maps.Keys(g.items)) {
			v := g.items[rank]
			values = append(values, v.value)
			result.Rows = append(result.Rows, v.index)
		}
		result.Props[key] = values
		if err := m.ValidateStructPatch(m.EntityTypes[entity], result.Props); err != nil {
			return nil, err
		}
		out = append(out, result)
	}
	return out, nil
}
