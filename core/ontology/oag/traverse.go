package oag

import (
	"fmt"
	"strings"
)

// --- 声明式多跳图谱遍历 ---

// TraversalPlan 描述一条多跳遍历路径：按种子和步骤展开并保留逐笔关系编号。聚合由对象集服务执行。
type TraversalPlan struct {
	Seeds     []TraversalSeed `json:"seeds"`
	Steps     []TraversalStep `json:"steps"`
	Aggregate *AggregateSpec  `json:"aggregate,omitempty"`
}

// TraversalSeed 遍历起点。
type TraversalSeed struct {
	TextMatch  string         `json:"text_match,omitempty"`
	EntityType string         `json:"entity_type"`
	ObjectIDs  []string       `json:"object_ids,omitzero"`
	Filters    map[string]any `json:"filters,omitempty"`
}

// TraversalStep 单跳定义。
type TraversalStep struct {
	StepID       string          `json:"step_id"`
	Direction    string          `json:"direction"`     // "out" / "in" / "both"
	RelationType string          `json:"relation_type"` // 关系类型
	TargetType   string          `json:"target_type"`   // 目标实体类型约束
	Filters      map[string]any  `json:"filters"`       // 目标实体 props 过滤
	Existence    *ExistenceCheck `json:"existence,omitempty"`
}

// ExistenceCheck 存在性检查（不展开目标集，只判断有没有）。
type ExistenceCheck struct {
	RelationType string         `json:"relation_type"`
	Direction    string         `json:"direction"`
	TargetType   string         `json:"target_type"`
	Filters      map[string]any `json:"filters,omitempty"`
	Negate       bool           `json:"negate"` // true = 判断"不存在"
}

// AggregateSpec 终端聚合规格。
type AggregateSpec struct {
	GroupBy string      `json:"group_by"` // 按哪个 step_id 的结果分组
	Metrics []MetricDef `json:"metrics"`
}

// MetricDef 聚合指标。
type MetricDef struct {
	Name        string `json:"name"`                  // "conversion_rate"
	Type        string `json:"type"`                  // "count" / "ratio" / "avg" / "sum"
	Field       string `json:"field,omitempty"`       // avg/sum 用: props 字段名
	Numerator   string `json:"numerator,omitempty"`   // ratio 用: 分子 step_id
	Denominator string `json:"denominator,omitempty"` // ratio 用: 分母 step_id
}

// --- 遍历结果 ---

// TraversalResult 遍历执行结果。
type TraversalResult struct {
	Paths      []TraversalPath   `json:"paths"`
	StepStats  []StepStat        `json:"step_stats"`
	Aggregated []AggregatedGroup `json:"aggregated,omitempty"`
	Truncated  bool              `json:"truncated"`
	ElapsedMs  int64             `json:"elapsed_ms"`
}

// TraversalPath 一条完整遍历路径。
type TraversalPath struct {
	Relations   []string   `json:"relations,omitempty"`
	RelationIDs []string   `json:"relation_ids,omitempty"`
	Nodes       []PathNode `json:"nodes"`
}

// PathNode 路径中的一个节点。
type PathNode struct {
	Label string `json:"label,omitempty"`
	// Both products expose object_id and object_type. Keep entity_id and
	// entity_type for existing clients of /graph/traverse.
	ObjectID   string         `json:"object_id"`
	ObjectType string         `json:"object_type"`
	Layer      string         `json:"layer"`
	StepID     string         `json:"step_id"`
	EntityID   string         `json:"entity_id"`
	EntityType string         `json:"entity_type"`
	Props      map[string]any `json:"props,omitempty"`
	Exists     *bool          `json:"exists,omitempty"` // existence check 结果
}

// StepStat 每跳的统计信息。
type StepStat struct {
	StepID     string `json:"step_id"`
	InputSize  int    `json:"input_size"`
	OutputSize int    `json:"output_size"`
	Truncated  bool   `json:"truncated"`
}

// AggregatedGroup 聚合分组结果。
type AggregatedGroup struct {
	GroupKey string         `json:"group_key"` // 分组实体 ID
	Label    string         `json:"label"`     // 可读标签
	Metrics  map[string]any `json:"metrics"`
	Items    []string       `json:"items,omitempty"` // 组内实体 IDs（可选）
}

// --- 工具函数 ---

func matchPropsFilter(props map[string]any, filters map[string]any) bool {
	if len(filters) == 0 {
		return true
	}
	for key, expected := range filters {
		actual, ok := props[key]
		if !ok {
			return false
		}
		// 支持 map 条件（$gte/$lt/$in 等）
		if cond, ok := expected.(map[string]any); ok {
			if !evalCondition(actual, cond) {
				return false
			}
			continue
		}
		// 直接相等
		if fmt.Sprint(actual) != fmt.Sprint(expected) {
			return false
		}
	}
	return true
}

func evalCondition(actual any, cond map[string]any) bool {
	actualStr := fmt.Sprint(actual)
	for op, val := range cond {
		valStr := fmt.Sprint(val)
		switch op {
		case "$eq":
			if actualStr != valStr {
				return false
			}
		case "$ne":
			if actualStr == valStr {
				return false
			}
		case "$gt":
			if !(actualStr > valStr) {
				return false
			}
		case "$gte":
			if !(actualStr >= valStr) {
				return false
			}
		case "$lt":
			if !(actualStr < valStr) {
				return false
			}
		case "$lte":
			if !(actualStr <= valStr) {
				return false
			}
		case "$contains":
			if !strings.Contains(actualStr, valStr) {
				return false
			}
		case "$in":
			if arr, ok := val.([]any); ok {
				found := false
				for _, item := range arr {
					if fmt.Sprint(item) == actualStr {
						found = true
						break
					}
				}
				if !found {
					return false
				}
			}
		}
	}
	return true
}
