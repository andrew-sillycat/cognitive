package reasoning

import (
	"strings"
	"time"
)

type OntologyQueryKind string

const (
	OntologyQueryObjectSearch   OntologyQueryKind = "object_search"
	OntologyQueryGraphTraverse  OntologyQueryKind = "graph_traverse"
	OntologyQueryAggregate      OntologyQueryKind = "aggregate"
	OntologyQueryEvidenceLookup OntologyQueryKind = "evidence_lookup"
)

type OntologyQueryPlan struct {
	Kind       OntologyQueryKind `json:"kind"`
	EntityType string            `json:"entity_type,omitempty"`
	Filters    map[string]any    `json:"filters,omitempty"`
	Fields     []string          `json:"fields,omitempty"`
	Limit      int               `json:"limit,omitempty"`
}

func BuildOntologyQueryPlan(query string, intent *ReasoningIntent, now time.Time) *OntologyQueryPlan {
	if intent == nil || len(intent.TargetObjects) == 0 {
		return nil
	}
	target := &intent.TargetObjects[0]
	plan := &OntologyQueryPlan{
		Kind:       ontologyKindForIntent(query, *intent),
		EntityType: target.EntityType,
		Filters:    copyFilters(target.Constraints),
		Fields:     append([]string(nil), intent.RequestedOutput.Fields...),
		Limit:      20,
	}
	if plan.Kind == OntologyQueryObjectSearch && shouldTreatAsCollectionQuery(query, *intent) {
		target.ObjectID = ""
		intent.Goal = GoalList
		applyDuchaFeedbackFilters(query, plan, now)
		target.Constraints = copyFilters(plan.Filters)
	}
	return plan
}

func ontologyKindForIntent(query string, intent ReasoningIntent) OntologyQueryKind {
	if containsAny(query, "多少", "几个", "统计", "分布", "占比") {
		return OntologyQueryAggregate
	}
	if containsAny(query, "关系", "关联", "上游", "下游", "链路", "影响") || intent.Goal == GoalTraverse || intent.Goal == GoalRelationLookup {
		return OntologyQueryGraphTraverse
	}
	if containsAny(query, "证据", "来源", "来历", "原文", "文件") {
		return OntologyQueryEvidenceLookup
	}
	return OntologyQueryObjectSearch
}

func shouldTreatAsCollectionQuery(query string, intent ReasoningIntent) bool {
	if len(intent.TargetObjects) == 0 {
		return false
	}
	switch intent.Goal {
	case GoalList, GoalLookup, GoalPropertyLookup, "":
	default:
		return false
	}
	if intent.Goal == GoalList || intent.TargetObjects[0].ObjectID == "" {
		return true
	}
	return containsAny(query, "近三个月", "最近三个月", "近3个月", "最近3个月", "反馈结果", "反馈情况", "情况如何", "列表", "有哪些", "多少")
}

func applyDuchaFeedbackFilters(query string, plan *OntologyQueryPlan, now time.Time) {
	if plan.EntityType != "Feedback" {
		return
	}
	if plan.Filters == nil {
		plan.Filters = map[string]any{}
	}
	if strings.Contains(query, "区发改委") {
		plan.Filters["UNIT_NAME"] = "区发改委"
		delete(plan.Filters, "name")
	}
	if containsAny(query, "近三个月", "最近三个月", "近3个月", "最近3个月") {
		plan.Filters["FB_DATE__gte"] = now.AddDate(0, -3, 0).Format("2006-01-02")
	}
}

func copyFilters(src map[string]any) map[string]any {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]any, len(src))
	for key, value := range src {
		out[key] = value
	}
	return out
}

func containsAny(text string, values ...string) bool {
	for _, value := range values {
		if strings.Contains(text, value) {
			return true
		}
	}
	return false
}
