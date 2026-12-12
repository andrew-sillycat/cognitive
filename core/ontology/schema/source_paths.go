package schema

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// MappingPath returns a path relative to one entity. A literal top-level
// property takes precedence over interpreting dots as field separators.
func (m *OntologyModel) MappingPath(et EntityTypeDef, target string) ([]string, StructFieldDef, error) {
	parts := strings.Split(target, ".")
	if _, ok := et.Properties[target]; ok {
		parts = []string{target}
	}
	p, ok := et.Properties[parts[0]]
	if !ok {
		return nil, StructFieldDef{}, fmt.Errorf("unknown property %q", target)
	}
	field := StructFieldDef{Type: p.Type, StructRef: p.StructRef}
	for i, name := range parts[1:] {
		if _, ambiguous := et.Properties[strings.Join(parts[:i+2], ".")]; ambiguous {
			return nil, field, fmt.Errorf("ambiguous mapping target %q", target)
		}
		if field.Type != ValueTypeStruct {
			return nil, field, fmt.Errorf("cannot descend into %s in %q", field.Type, target)
		}
		def, exists := ResolveStructType(m.StructTypes, field.StructRef)
		if !exists {
			return nil, field, fmt.Errorf("unknown struct %q", field.StructRef)
		}
		field, ok = def.Fields[name]
		if !ok {
			return nil, field, fmt.Errorf("unknown field in %q", target)
		}
	}
	return parts, field, nil
}

// CheckMappingPaths validates all columns together, before any row is read.
func (m *OntologyModel) CheckMappingPaths(et EntityTypeDef, fields map[string]string) error {
	assigned := map[string]bool{}
	groups := map[string]StructTypeDef{}
	for _, src := range slices.Sorted(maps.Keys(fields)) {
		target := fields[src]
		parts, _, err := m.MappingPath(et, target)
		if err != nil {
			return fmt.Errorf("%s: %w", src, err)
		}
		if strings.TrimSpace(src) == "" || assigned[target] {
			return fmt.Errorf("empty source or duplicate target %q", target)
		}
		assigned[target] = true
		for i := 1; i < len(parts); i++ {
			parent := strings.Join(parts[:i], ".")
			_, f, _ := m.MappingPath(et, parent)
			groups[parent], _ = ResolveStructType(m.StructTypes, f.StructRef)
		}
	}
	for _, path := range slices.Sorted(maps.Keys(groups)) {
		if assigned[path] {
			return fmt.Errorf("cannot bind both %s and its children", path)
		}
		def := groups[path]
		for _, name := range slices.Sorted(maps.Keys(def.Fields)) {
			child := path + "." + name
			_, nested := groups[child]
			if def.Fields[name].Required && !assigned[child] && !nested {
				return fmt.Errorf("missing required mapping %s", child)
			}
		}
	}
	return nil
}

// AssembleSourceRow does not receive any previous value or other source row.
func (m *OntologyModel) AssembleSourceRow(entity string, b SourceMappingDef, row map[string]any) (map[string]any, error) {
	if b.GroupsRows() {
		return nil, fmt.Errorf("grouped binding requires a complete source batch")
	}
	et, ok := m.EntityTypes[entity]
	if !ok || b.BindsEntity != "" && b.BindsEntity != entity {
		return nil, fmt.Errorf("invalid mapping owner %q", entity)
	}
	if err := m.CheckMappingPaths(et, b.FieldMap); err != nil {
		return nil, err
	}
	out := map[string]any{}
	for _, src := range slices.Sorted(maps.Keys(b.FieldMap)) {
		parts, f, err := m.MappingPath(et, b.FieldMap[src])
		if err != nil {
			return nil, err
		}
		dst := out
		for _, k := range parts[:len(parts)-1] {
			if dst[k] == nil {
				dst[k] = map[string]any{}
			}
			dst = dst[k].(map[string]any)
		}
		value, found := row[src]
		if !found {
			if len(parts) == 1 && IsStructTypeRef(f.Type) {
				return nil, fmt.Errorf("missing source column %s", src)
			}
			continue
		}
		if raw, ok := value.(string); ok {
			if IsStructTypeRef(f.Type) {
				if !json.Valid([]byte(raw)) {
					return nil, fmt.Errorf("%s: invalid JSON", src)
				}
				dec := json.NewDecoder(strings.NewReader(raw))
				dec.UseNumber()
				if err := dec.Decode(&value); err != nil {
					return nil, err
				}
			} else if len(parts) > 1 {
				switch f.Type {
				case ValueTypeMoneyFen, "int", "integer", "int64", "long", "number", "float", "double":
					value = json.Number(raw)
				case "bool", "boolean":
					if raw == "true" || raw == "false" {
						value = raw == "true"
					}
				}
			}
		}
		dst[parts[len(parts)-1]] = value
	}
	if err := m.ValidateStructPatch(et, out); err != nil {
		return nil, err
	}
	return ClonePropertyValues(out), nil
}
