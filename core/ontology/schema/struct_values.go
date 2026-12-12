package schema

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"math/big"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
)

// StructIssue locates the first invalid field in an atomic replacement.
type StructIssue struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

func (e StructIssue) Error() string { return fmt.Sprintf("%s %s: %s", e.Code, e.Path, e.Message) }

// ValidateStructPatch validates only supplied values. The gateway checks host
// requiredness on the final snapshot, never by merging children with old data.
func (m *OntologyModel) ValidateStructPatch(et EntityTypeDef, props map[string]any) error {
	return m.validateCompositeValues(props, func(key string) (string, string, bool) {
		d, ok := et.Properties[key]
		return d.Type, d.StructRef, ok
	})
}

func (m *OntologyModel) ValidateRelationStructPatch(rel RelationDef, props map[string]any) error {
	return m.validateCompositeValues(props, func(key string) (string, string, bool) {
		for _, d := range rel.Properties {
			if d.Name == key {
				return d.Type, d.StructRef, true
			}
		}
		return "", "", false
	})
}

func (m *OntologyModel) validateCompositeValues(props map[string]any, lookup func(string) (string, string, bool)) error {
	for _, key := range slices.Sorted(maps.Keys(props)) {
		typ, ref, ok := lookup(key)
		if !ok {
			// An explicitly declared key containing dots stays a literal property.
			for i, r := range key {
				if r == '.' || r == '[' {
					if parent, _, _ := lookup(key[:i]); IsStructTypeRef(parent) {
						return &StructIssue{"STRUCT_PATH", key, "请整体替换复合属性。"}
					}
				}
			}
			continue
		}
		if IsStructTypeRef(typ) {
			if err := m.checkField(key, StructFieldDef{Type: typ, StructRef: ref}, props[key]); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *OntologyModel) checkField(path string, f StructFieldDef, v any) error {
	if strings.HasSuffix(f.Type, "[]") {
		list := reflect.ValueOf(v)
		if list.Kind() != reflect.Slice || list.IsNil() || list.Type().Elem().Kind() == reflect.Uint8 {
			return &StructIssue{"STRUCT_INVALID", path, "请提供完整数组。"}
		}
		f.Type = strings.TrimSuffix(f.Type, "[]")
		for i := 0; i < list.Len(); i++ {
			if err := m.checkField(fmt.Sprintf("%s[%d]", path, i), f, list.Index(i).Interface()); err != nil {
				return err
			}
		}
		return nil
	}
	if f.Type != ValueTypeStruct {
		if !validFieldScalar(f, v) {
			return &StructIssue{"STRUCT_INVALID", path, "字段不符合 " + f.Type + " 类型或校验约束。"}
		}
		return nil
	}
	if f.StructRef == BuiltinStructMoney {
		if issue := CheckMoney(path, v); issue != nil {
			return issue
		}
		return nil
	}
	obj, ok := v.(map[string]any)
	if !ok || obj == nil {
		return &StructIssue{"STRUCT_INVALID", path, "请提供完整对象。"}
	}
	if m == nil {
		return &StructIssue{"STRUCT_UNKNOWN", path, "未加载本体模型。"}
	}
	def, ok := ResolveStructType(m.StructTypes, f.StructRef)
	if !ok {
		return &StructIssue{"STRUCT_UNKNOWN", path, "未定义复合类型 " + f.StructRef}
	}
	for _, name := range slices.Sorted(maps.Keys(def.Fields)) {
		child := def.Fields[name]
		value, exists := obj[name]
		if !exists && !child.Required {
			continue
		}
		childPath := path + "." + name
		if child.Required && (value == nil || value == "") {
			return &StructIssue{"STRUCT_REQUIRED", childPath, "缺少必填字段。"}
		}
		if err := m.checkField(childPath, child, value); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(obj)) {
		if _, ok := def.Fields[name]; !ok {
			return &StructIssue{"STRUCT_UNKNOWN", path + "." + name, "未声明的字段。"}
		}
	}
	if f.StructRef == BuiltinStructDateRange {
		// Both boundaries have already passed strict ISO date validation.
		if end, ok := obj["valid_to"].(string); ok && end < obj["valid_from"].(string) {
			return &StructIssue{"STRUCT_RANGE", path + ".valid_to", "截止日期不能早于起始日期。"}
		}
	}
	return nil
}

var decimalText = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

func validFieldScalar(f StructFieldDef, v any) bool {
	if v == nil {
		return false
	}
	s, isText := v.(string)
	switch f.Type {
	case "string", "text", "enum":
		if !isText || (f.Required && strings.TrimSpace(s) == "") {
			return false
		}
	case "date":
		if _, err := time.Parse(time.DateOnly, s); err != nil {
			return false
		}
	case "datetime", "timestamp":
		if _, err := time.Parse(time.RFC3339, s); err != nil {
			return false
		}
	case "boolean", "bool":
		if _, ok := v.(bool); !ok {
			return false
		}
	case "object", "map":
		if o, ok := v.(map[string]any); !ok || o == nil {
			return false
		}
	case "array", "list":
		if a := reflect.ValueOf(v); a.Kind() != reflect.Slice || a.IsNil() {
			return false
		}
	case "int", "integer", "int64", "long", ValueTypeMoneyFen, ValueTypeDecimal, ValueTypeRateBps, "number", "double", "float":
		if !validStructNumber(f, v) {
			return false
		}
	case "json", "geo_point", "geo_polygon", "geo_linestring", "file", "spatiotemporal_trajectory_ref":
		// Specialized payloads retain their existing domain-specific validation.
		_, err := json.Marshal(v)
		return err == nil
	default:
		return false
	}
	if c := f.Validation; c != nil {
		if len(c.Enum) > 0 && !slices.Contains(c.Enum, s) {
			return false
		}
		if c.Pattern != "" {
			ok, err := regexp.MatchString(c.Pattern, s)
			if err != nil || !ok {
				return false
			}
		}
	}
	return true
}

func validStructNumber(f StructFieldDef, v any) bool {
	fraction := f.Type == "number" || f.Type == "double" || f.Type == "float"
	fixed := f.Type == ValueTypeDecimal || f.Type == ValueTypeRateBps
	switch n := v.(type) {
	case int, int32, int64:
	case float32, float64:
		if !fraction {
			return false
		}
		x := reflect.ValueOf(v).Float()
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	case string:
		if !fixed || !decimalText.MatchString(n) {
			return false
		}
	case json.Number:
		if !json.Valid([]byte(n)) {
			return false
		}
		switch {
		case fixed:
			if !decimalText.MatchString(string(n)) {
				return false
			}
		case fraction:
			if _, err := n.Float64(); err != nil {
				return false
			}
		default:
			if _, err := n.Int64(); err != nil {
				return false
			}
		}
	default:
		return false
	}
	// Do not round an int64 to float64 when comparing it to an inclusive limit.
	c := f.Validation
	if c == nil || c.Min == nil && c.Max == nil {
		return true
	}
	x, ok := new(big.Rat).SetString(fmt.Sprint(v))
	if !ok {
		return false
	}
	if c.Min != nil {
		min, ok := new(big.Rat).SetString(fmt.Sprint(*c.Min))
		if !ok || x.Cmp(min) < 0 {
			return false
		}
	}
	if c.Max != nil {
		max, ok := new(big.Rat).SetString(fmt.Sprint(*c.Max))
		if !ok || x.Cmp(max) > 0 {
			return false
		}
	}
	return true
}
