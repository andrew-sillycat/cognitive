package reasoning

import (
	"fmt"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
)

type AnswerBuilder struct{}

// FromData 从 OAG 查询结果直接组装答案（list / lookup / traversal 等不走 rule 的场景）。
func (b AnswerBuilder) FromData(intent ReasoningIntent, results map[string]*oag.OAGQueryResult) ReasoningAnswer {
	var allObjects []oag.BusinessObjectView
	var allRelations []oag.BusinessRelationView
	var traversal *oag.TraversalResult
	for _, r := range results {
		if r != nil {
			allObjects = append(allObjects, r.Objects...)
			allRelations = append(allRelations, r.Relations...)
			if r.Traversal != nil {
				traversal = r.Traversal
			}
		}
	}

	// 多跳 graph_traverse 结果
	if traversal != nil {
		return b.fromTraversal(intent, traversal, results)
	}

	// 关系遍历型目标（traversal / relation_lookup）优先展示关系
	if (intent.Goal == GoalRelationLookup || intent.Goal == GoalTraverse) && len(allRelations) > 0 {
		return b.fromRelations(intent, allRelations, allObjects, results)
	}

	// 关系结果但无对象（单步 neighborhood 无 object_search 前置）
	if len(allObjects) == 0 && len(allRelations) > 0 {
		return b.fromRelations(intent, allRelations, nil, results)
	}

	if len(allObjects) == 0 {
		return ReasoningAnswer{
			Answer:     "当前图谱中暂无匹配的实例数据。",
			Conclusion: map[string]any{"status": "no_data"},
		}
	}

	entityType := ""
	if len(intent.TargetObjects) > 0 {
		entityType = intent.TargetObjects[0].EntityType
	}

	var lines []string
	lines = append(lines, fmt.Sprintf("共查询到 %d 条「%s」的实例数据：\n", len(allObjects), entityType))

	for i, obj := range allObjects {
		// 尝试从 PrimaryProps 中提取名称
		name := propString(obj.PrimaryProps, "name")
		if name == "" {
			name = obj.ObjectID
		}
		line := fmt.Sprintf("%d. **%s**（ID: %s）", i+1, name, obj.ObjectID)
		lines = append(lines, line)

		// 展示关键属性（最多 6 个，跳过 name/GUID0 等 identity 字段）
		shown := 0
		for k, v := range obj.PrimaryProps {
			if k == "name" || k == "GUID0" || strings.HasSuffix(k, "_GUID") {
				continue
			}
			vs := fmt.Sprint(v)
			if vs == "" || vs == "<nil>" {
				continue
			}
			if len(vs) > 80 {
				vs = vs[:77] + "..."
			}
			lines = append(lines, fmt.Sprintf("   - %s: %s", k, vs))
			shown++
			if shown >= 6 {
				break
			}
		}
	}

	return ReasoningAnswer{
		Answer:     strings.Join(lines, "\n"),
		Conclusion: map[string]any{"status": "data_list", "source": "oag", "count": len(allObjects)},
		Citations:  buildCitations(results),
	}
}

// fromRelations 组装关系遍历结果的可读答案。
func (b AnswerBuilder) fromRelations(intent ReasoningIntent, relations []oag.BusinessRelationView, objects []oag.BusinessObjectView, results map[string]*oag.OAGQueryResult) ReasoningAnswer {
	sourceType := ""
	targetType := ""
	if len(intent.TargetObjects) > 0 {
		sourceType = intent.TargetObjects[0].EntityType
	}
	if len(intent.TargetObjects) > 1 {
		targetType = intent.TargetObjects[1].EntityType
	}

	// 构建 objectID → name 映射
	nameMap := map[string]string{}
	for _, obj := range objects {
		name := propString(obj.PrimaryProps, "name")
		if name == "" {
			name = propString(obj.PrimaryProps, "TASK_NAME")
		}
		if name != "" {
			nameMap[obj.ObjectID] = name
		}
	}

	// 按 relation_type 分组
	grouped := map[string][]oag.BusinessRelationView{}
	for _, rel := range relations {
		grouped[rel.RelationType] = append(grouped[rel.RelationType], rel)
	}

	var lines []string
	if targetType != "" {
		lines = append(lines, fmt.Sprintf("「%s」→「%s」的关系链路（共 %d 条）：\n", sourceType, targetType, len(relations)))
	} else {
		lines = append(lines, fmt.Sprintf("「%s」的邻居关系（共 %d 条）：\n", sourceType, len(relations)))
	}

	for relType, rels := range grouped {
		lines = append(lines, fmt.Sprintf("### %s（%d 条）", relType, len(rels)))
		for i, rel := range rels {
			if i >= 10 {
				lines = append(lines, fmt.Sprintf("   ... 及其他 %d 条", len(rels)-10))
				break
			}
			from := nameMap[rel.FromObjectID]
			if from == "" {
				from = rel.FromObjectID
			}
			to := nameMap[rel.ToObjectID]
			if to == "" {
				to = rel.ToObjectID
			}
			lines = append(lines, fmt.Sprintf("- %s → %s", from, to))
		}
		lines = append(lines, "")
	}

	return ReasoningAnswer{
		Answer:     strings.Join(lines, "\n"),
		Conclusion: map[string]any{"status": "relation_traversal", "source": "oag", "relation_count": len(relations), "relation_types": len(grouped)},
		Citations:  buildCitations(results),
	}
}

// fromTraversal 组装多跳 graph_traverse 结果。
func (b AnswerBuilder) fromTraversal(intent ReasoningIntent, traversal *oag.TraversalResult, results map[string]*oag.OAGQueryResult) ReasoningAnswer {
	sourceType := ""
	if len(intent.TargetObjects) > 0 {
		sourceType = intent.TargetObjects[0].EntityType
	}

	var lines []string
	pathCount := len(traversal.Paths)
	hopCount := len(traversal.StepStats)
	lines = append(lines, fmt.Sprintf("从「%s」出发，经 %d 跳遍历，共找到 %d 条路径：\n", sourceType, hopCount, pathCount))

	// 展示 step stats
	for _, stat := range traversal.StepStats {
		truncLabel := ""
		if stat.Truncated {
			truncLabel = " ⚠️截断"
		}
		lines = append(lines, fmt.Sprintf("- **%s**: 输入 %d → 输出 %d%s", stat.StepID, stat.InputSize, stat.OutputSize, truncLabel))
	}
	lines = append(lines, "")

	// 展示终端节点（路径最后一跳的实体）
	lines = append(lines, "### 终端实体")
	for i, path := range traversal.Paths {
		if i >= 20 {
			lines = append(lines, fmt.Sprintf("... 及其他 %d 条路径", pathCount-20))
			break
		}
		if len(path.Nodes) == 0 {
			continue
		}
		lastNode := path.Nodes[len(path.Nodes)-1]
		name := ""
		if lastNode.Props != nil {
			for _, key := range []string{"name", "TASK_NAME", "title"} {
				if v, ok := lastNode.Props[key].(string); ok && v != "" {
					name = v
					break
				}
			}
		}
		if name == "" {
			name = lastNode.EntityID
		}
		lines = append(lines, fmt.Sprintf("%d. **%s**（%s, ID: %s）", i+1, name, lastNode.EntityType, lastNode.EntityID))
	}

	// 聚合结果（如果有）
	if len(traversal.Aggregated) > 0 {
		lines = append(lines, "")
		lines = append(lines, "### 聚合")
		for _, group := range traversal.Aggregated {
			line := fmt.Sprintf("- **%s**: ", group.Label)
			for k, v := range group.Metrics {
				line += fmt.Sprintf("%s=%v ", k, v)
			}
			lines = append(lines, line)
		}
	}

	conclusion := map[string]any{
		"status":     "graph_traversal",
		"source":     "oag",
		"path_count": pathCount,
		"hops":       hopCount,
		"elapsed_ms": traversal.ElapsedMs,
	}
	if traversal.Truncated {
		conclusion["truncated"] = true
	}

	return ReasoningAnswer{
		Answer:     strings.Join(lines, "\n"),
		Conclusion: conclusion,
		Citations:  buildCitations(results),
	}
}

func propString(props map[string]any, key string) string {
	if props == nil {
		return ""
	}
	v, _ := props[key].(string)
	return v
}

func (b AnswerBuilder) FromRule(intent ReasoningIntent, evaluation RuleEvaluation, results map[string]*oag.OAGQueryResult) ReasoningAnswer {
	warnings := collectWarnings(results)
	if evaluation.Status != RuleStatusMatched || evaluation.Output == nil {
		return ReasoningAnswer{Answer: "无法确认该问题的结论，当前可信事实或证据不足。", Conclusion: map[string]any{"status": "unable_to_confirm"}, Warnings: warnings, NextActions: []ActionRequest{{Type: "supply_request", Label: "补齐缺失事实或证据"}}}
	}
	answer := ReasoningAnswer{Conclusion: evaluation.Output, Warnings: warnings, Citations: buildCitations(results)}
	if eligible, _ := evaluation.Output["eligible"].(bool); eligible {
		answer.Answer = "当前可信事实显示符合条件，具体金额和政策依据请以引用证据为准。"
	} else {
		answer.Answer = "当前可信事实显示不符合条件，具体依据请以引用证据为准。"
	}
	if amount, ok := evaluation.Output["amount"]; ok {
		answer.Conclusion["amount"] = amount
	}
	if intent.RequestedOutput.Format == "" {
		answer.NextActions = []ActionRequest{{Type: "ask_user", Label: "是否需要查看政策依据详情？"}}
	}
	return answer
}

func collectWarnings(results map[string]*oag.OAGQueryResult) []string {
	var warnings []string
	for _, result := range results {
		if result == nil {
			continue
		}
		for _, warning := range result.Warnings {
			warnings = append(warnings, warning.Code+": "+warning.Message)
		}
	}
	return warnings
}

func buildCitations(results map[string]*oag.OAGQueryResult) []AnswerCitation {
	var citations []AnswerCitation
	for queryID, result := range results {
		if result == nil {
			continue
		}
		for _, object := range result.Objects {
			citation := AnswerCitation{CitationID: "cite_" + queryID + "_" + object.ObjectID, ClaimPath: "conclusion", QueryID: queryID, ObjectID: object.ObjectID, Usage: "supports"}
			citations = append(citations, citation)
		}
		for _, relation := range result.Relations {
			citation := AnswerCitation{CitationID: "cite_" + queryID + "_" + relation.RelationID, ClaimPath: "conclusion", QueryID: queryID, RelationID: relation.RelationID, Usage: "supports"}
			citations = append(citations, citation)
		}
	}
	return citations
}
