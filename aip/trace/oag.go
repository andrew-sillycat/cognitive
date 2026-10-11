package trace

import (
	"fmt"
	"strings"

	"dintal.io/harvest/aip/intent/planner"
)

// FormatOAG 将 QueryStep 转为人类可读的 OAG 查询表达式
func FormatOAG(step planner.QueryStep) string {
	switch step.Storage {
	case "registry":
		return formatRegistryOAG(step)
	case "graphstore":
		return formatGraphOAG(step)
	case "ragflow":
		return formatRAGOAG(step)
	case "obs":
		return formatOBSOAG(step)
	case "rule_engine":
		return formatRuleOAG(step)
	default:
		return fmt.Sprintf("%s.%s(%s)", step.Storage, step.Operation, step.EntityType)
	}
}

func formatRegistryOAG(step planner.QueryStep) string {
	switch step.Operation {
	case "get":
		filters := formatFilters(step.Filters)
		fields := "*"
		if len(step.Fields) > 0 {
			fields = strings.Join(step.Fields, ", ")
		}
		limit := ""
		if step.Limit > 0 {
			limit = fmt.Sprintf(", limit=%d", step.Limit)
		}
		if step.EntityID != "" {
			return fmt.Sprintf("Registry.Get(%s, id=%s, fields=[%s])", step.EntityType, step.EntityID, fields)
		}
		return fmt.Sprintf("Registry.Query(%s, {%s}, fields=[%s]%s)", step.EntityType, filters, fields, limit)
	case "hydrate":
		fields := "*"
		if len(step.Fields) > 0 {
			fields = strings.Join(step.Fields, ", ")
		}
		return fmt.Sprintf("Registry.Hydrate(ids=<from %s>, fields=[%s])", strings.Join(step.DependsOn, ","), fields)
	case "aggregate":
		groupBy := strings.Join(step.GroupBy, ", ")
		return fmt.Sprintf("Registry.Aggregate(%s, func=%s, groupBy=[%s])", step.EntityType, step.AggFunc, groupBy)
	case "get_provenance":
		return fmt.Sprintf("Registry.GetProvenance(%s, id=%s)", step.EntityType, step.EntityID)
	default:
		return fmt.Sprintf("Registry.%s(%s)", step.Operation, step.EntityType)
	}
}

func formatGraphOAG(step planner.QueryStep) string {
	dir := step.Direction
	if dir == "" {
		dir = "outgoing"
	}
	depth := step.Depth
	if depth == 0 {
		depth = 1
	}
	return fmt.Sprintf("Graph.Traverse(%s, id=%s, rel=%s, dir=%s, depth=%d)", step.EntityType, step.EntityID, step.Relation, dir, depth)
}

func formatRAGOAG(step planner.QueryStep) string {
	topK := step.TopK
	if topK == 0 {
		topK = 5
	}
	return fmt.Sprintf("RAG.Search(\"%s\", topK=%d)", step.QueryText, topK)
}

func formatOBSOAG(step planner.QueryStep) string {
	return fmt.Sprintf("OBS.GetFile(url=<from %s>)", strings.Join(step.DependsOn, ","))
}

func formatRuleOAG(step planner.QueryStep) string {
	if step.RuleID != "" {
		return fmt.Sprintf("Rule.Execute(%s)", step.RuleID)
	}
	return fmt.Sprintf("Rule.%s(fields=[%s])", step.Operation, strings.Join(step.Fields, ", "))
}

func formatFilters(filters map[string]any) string {
	if len(filters) == 0 {
		return ""
	}
	var parts []string
	for k, v := range filters {
		parts = append(parts, fmt.Sprintf("%s=%v", k, v))
	}
	return strings.Join(parts, ", ")
}
