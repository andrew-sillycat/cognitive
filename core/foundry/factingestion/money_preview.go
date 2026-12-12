package factingestion

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"dintal.io/ontology/schema"
)

type MoneyPreview struct {
	Property string              `json:"property"`
	Value    map[string]string   `json:"value"`
	Errors   []schema.MoneyIssue `json:"errors"`
}

// PreviewMoney assembles one source row. The caller resolves the target
// property against the active entity and supplies the matching binding.
func PreviewMoney(property string, binding schema.SourceMappingDef, row map[string]any) MoneyPreview {
	p := MoneyPreview{Property: property, Errors: []schema.MoneyIssue{}}
	fields := map[string]any{}
	prefix := property + "."
	for _, column := range slices.Sorted(maps.Keys(binding.FieldMap)) {
		target := binding.FieldMap[column]
		if target == property {
			p.Errors = append(p.Errors, schema.MoneyIssue{Code: "MAPPING_CONFLICT", Path: property, Message: "多列组装不能同时绑定整个金额。"})
			return p
		}
		if !strings.HasPrefix(target, prefix) {
			continue
		}
		field := strings.TrimPrefix(target, prefix)
		if _, ok := fields[field]; ok {
			p.Errors = append(p.Errors, schema.MoneyIssue{Code: "MAPPING_CONFLICT", Path: target, Message: "目标字段重复绑定。"})
			return p
		}
		fields[field] = row[column]
	}

	// A CSV field can carry integer text. Only the mapper converts that source
	// representation; the write API still requires a JSON integer.
	if raw, ok := fields["amount_fen"].(string); ok && raw != "" {
		fields["amount_fen"] = json.Number(raw)
	}
	if fields["raw_text"] == nil {
		delete(fields, "raw_text")
	}
	if issue := schema.CheckMoney(property, fields); issue != nil {
		p.Errors = append(p.Errors, *issue)
		return p
	}
	p.Value = map[string]string{}
	for k, v := range fields {
		p.Value[k] = fmt.Sprint(v)
	}
	return p
}
