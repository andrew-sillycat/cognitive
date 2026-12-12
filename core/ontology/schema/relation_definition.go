package schema

import (
	"fmt"
	"strings"
)

// RelationCardinalityCode returns the display code for an explicitly declared
// multiplicity. Keep the source spelling intact when loading a signed pack.
func RelationCardinalityCode(value string) string {
	switch value {
	case "1:1", "one_to_one":
		return "1:1"
	case "1:N", "1:M", "one_to_many":
		return "1:N"
	case "N:1", "M:1", "many_to_one":
		return "N:1"
	case "M:N", "N:M", "many_to_many":
		return "M:N"
	}
	return ""
}

// RelationFieldIssue is shared by draft writes, model checks and export.
// Endpoint references are resolved against the full model by modelcheck.
type RelationFieldIssue struct {
	Code    string
	Message string
}

func RelationDefinitionIssues(r RelationDef) []RelationFieldIssue {
	var issues []RelationFieldIssue
	require := func(field, label, value string) {
		if strings.TrimSpace(value) == "" {
			issues = append(issues, RelationFieldIssue{"relation." + field + "_missing", label + "不能为空（" + field + "）"})
		}
	}
	require("type", "关系标识", r.Type)
	require("alias", "关系名称", r.Alias)
	if strings.TrimSpace(r.Cardinality) == "" {
		require("cardinality", "数量关系", r.Cardinality)
	} else if RelationCardinalityCode(r.Cardinality) == "" {
		issues = append(issues, RelationFieldIssue{"relation.cardinality_invalid", fmt.Sprintf("数量关系 cardinality %q 无效，请选择 1:1、1:N、N:1 或 M:N", r.Cardinality)})
	}
	switch r.Direction {
	case "directed", "undirected", "bidirectional":
	default:
		if strings.TrimSpace(r.Direction) == "" {
			require("direction", "关系方向", r.Direction)
		} else {
			issues = append(issues, RelationFieldIssue{"relation.direction_invalid", fmt.Sprintf("关系方向 direction %q 无效", r.Direction)})
		}
	}
	require("forward_label", "正向名称", r.ForwardLabel)
	require("reverse_label", "反向名称", r.ReverseLabel)
	return issues
}

func ValidateRelationDefinition(r RelationDef) error {
	if issues := RelationDefinitionIssues(r); len(issues) > 0 {
		return fmt.Errorf("关系 %q 的%s", r.Type, issues[0].Message)
	}
	for _, end := range []struct {
		name, key string
		types     []string
	}{
		{"起点", r.SourceEntity, r.SourceTypes},
		{"终点", r.TargetEntity, r.TargetTypes},
	} {
		if (strings.TrimSpace(end.key) != "") == (len(end.types) > 0) {
			return fmt.Errorf("关系 %q 的%s须指定一个对象、接口或一组联合类型", r.Type, end.name)
		}
		for _, key := range end.types {
			if strings.TrimSpace(key) == "" {
				return fmt.Errorf("关系 %q 的%s类型不能为空", r.Type, end.name)
			}
		}
	}
	return nil
}
