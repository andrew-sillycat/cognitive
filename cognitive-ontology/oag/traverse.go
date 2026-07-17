package oag

import (
	"context"
	"fmt"
	"strings"
	"time"

	"dintal.io/ontology/registry"
)

// --- 声明式多跳图谱遍历 ---

// TraversalPlan 描述一条多跳遍历路径：从 Seeds 出发，逐 Step 展开，最终聚合。
type TraversalPlan struct {
	Seeds     []TraversalSeed  `json:"seeds"`
	Steps     []TraversalStep  `json:"steps"`
	Aggregate *AggregateSpec   `json:"aggregate,omitempty"`
}

// TraversalSeed 遍历起点。
type TraversalSeed struct {
	EntityType string         `json:"entity_type"`
	ObjectIDs  []string       `json:"object_ids,omitempty"`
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
	Paths      []TraversalPath      `json:"paths"`
	StepStats  []StepStat           `json:"step_stats"`
	Aggregated []AggregatedGroup    `json:"aggregated,omitempty"`
	Truncated  bool                 `json:"truncated"`
	ElapsedMs  int64                `json:"elapsed_ms"`
}

// TraversalPath 一条完整遍历路径。
type TraversalPath struct {
	Nodes []PathNode `json:"nodes"`
}

// PathNode 路径中的一个节点。
type PathNode struct {
	StepID     string         `json:"step_id"`
	EntityID   string         `json:"entity_id"`
	EntityType string         `json:"entity_type"`
	Props      map[string]any `json:"props,omitempty"`
	Exists     *bool          `json:"exists,omitempty"` // existence check 结果
}

// StepStat 每跳的统计信息。
type StepStat struct {
	StepID    string `json:"step_id"`
	InputSize int    `json:"input_size"`
	OutputSize int   `json:"output_size"`
	Truncated bool   `json:"truncated"`
}

// AggregatedGroup 聚合分组结果。
type AggregatedGroup struct {
	GroupKey string            `json:"group_key"` // 分组实体 ID
	Label    string            `json:"label"`     // 可读标签
	Metrics  map[string]any    `json:"metrics"`
	Items    []string          `json:"items,omitempty"` // 组内实体 IDs（可选）
}

// --- 遍历执行器 ---

const (
	defaultFanOutLimit = 200
	defaultMaxPaths    = 1000
)

// TraversalExecutor 多跳遍历执行器。
type TraversalExecutor struct {
	registry  registry.RegistryStore
	relations registry.RelationStore
	fanOut    int
	maxPaths  int
}

// NewTraversalExecutor 创建遍历执行器。
func NewTraversalExecutor(reg registry.RegistryStore, rel registry.RelationStore) *TraversalExecutor {
	return &TraversalExecutor{
		registry:  reg,
		relations: rel,
		fanOut:    defaultFanOutLimit,
		maxPaths:  defaultMaxPaths,
	}
}

// Execute 执行遍历计划。
func (e *TraversalExecutor) Execute(ctx context.Context, plan TraversalPlan, constraints Constraints) (*TraversalResult, error) {
	start := time.Now()
	result := &TraversalResult{
		StepStats: make([]StepStat, 0, len(plan.Steps)),
	}

	// 1. 解析种子集
	currentSet, err := e.resolveSeeds(ctx, plan.Seeds, constraints)
	if err != nil {
		return nil, fmt.Errorf("resolve seeds: %w", err)
	}

	// 用于追踪路径
	// pathTracker[entityID] = 该实体所在的所有路径
	type pathEntry struct {
		stepID   string
		entityID string
	}
	// 简化: 只追踪每层的实体集和 existence 标记
	stepResults := make(map[string][]*registry.Entity) // step_id → entities
	existenceResults := make(map[string]map[string]bool) // step_id → entity_id → exists

	// 将种子作为第一层
	seedStepID := "_seed"
	if len(plan.Steps) > 0 {
		seedStepID = plan.Steps[0].StepID
	}
	stepResults[seedStepID] = currentSet

	// 2. 逐跳执行
	for i, step := range plan.Steps {
		stat := StepStat{StepID: step.StepID, InputSize: len(currentSet)}

		if i == 0 && step.Direction == "" && step.Existence == nil {
			// 第一步如果是 identity（无方向、无 existence），直接用种子集
			stat.OutputSize = len(currentSet)
			result.StepStats = append(result.StepStats, stat)
			stepResults[step.StepID] = currentSet
			continue
		}

		// 处理 existence check
		if step.Existence != nil {
			existMap, err := e.checkExistence(ctx, currentSet, step.Existence, constraints)
			if err != nil {
				return nil, fmt.Errorf("step %s existence check: %w", step.StepID, err)
			}
			existenceResults[step.StepID] = existMap

			// 根据 negate 过滤当前集
			filtered := make([]*registry.Entity, 0)
			for _, ent := range currentSet {
				exists := existMap[ent.ID]
				if step.Existence.Negate {
					if !exists {
						filtered = append(filtered, ent)
					}
				} else {
					if exists {
						filtered = append(filtered, ent)
					}
				}
			}
			currentSet = filtered
			stat.OutputSize = len(currentSet)
			result.StepStats = append(result.StepStats, stat)
			stepResults[step.StepID] = currentSet
			continue
		}

		// 正常展开
		nextSet, truncated, err := e.expandStep(ctx, currentSet, step, constraints)
		if err != nil {
			return nil, fmt.Errorf("step %s expand: %w", step.StepID, err)
		}

		stat.OutputSize = len(nextSet)
		stat.Truncated = truncated
		result.StepStats = append(result.StepStats, stat)

		if truncated {
			result.Truncated = true
		}

		stepResults[step.StepID] = nextSet
		currentSet = nextSet
	}

	// 3. 构建路径（简化版: 不追踪完整路径，返回最终层实体）
	result.Paths = make([]TraversalPath, 0, len(currentSet))
	for _, ent := range currentSet {
		result.Paths = append(result.Paths, TraversalPath{
			Nodes: []PathNode{{
				StepID:     plan.Steps[len(plan.Steps)-1].StepID,
				EntityID:   ent.ID,
				EntityType: ent.EntityType,
				Props:      ent.Props,
			}},
		})
	}

	// 4. 聚合
	if plan.Aggregate != nil {
		groups, err := e.aggregate(plan.Aggregate, stepResults, existenceResults)
		if err != nil {
			return nil, fmt.Errorf("aggregate: %w", err)
		}
		result.Aggregated = groups
	}

	result.ElapsedMs = time.Since(start).Milliseconds()
	return result, nil
}

// --- internal methods ---

func (e *TraversalExecutor) resolveSeeds(ctx context.Context, seeds []TraversalSeed, constraints Constraints) ([]*registry.Entity, error) {
	var result []*registry.Entity
	for _, seed := range seeds {
		if len(seed.ObjectIDs) > 0 {
			for _, id := range seed.ObjectIDs {
				ent, err := e.registry.Get(ctx, id)
				if err != nil {
					continue
				}
				if constraints.TenantID != "" && ent.TenantID != constraints.TenantID {
					continue
				}
				result = append(result, ent)
			}
		} else {
			// 按 entity_type + filters 查询
			entities, err := e.registry.Query(ctx, registry.EntityFilter{
				EntityType: seed.EntityType,
				TenantID:   constraints.TenantID,
				Limit:      e.fanOut,
			})
			if err != nil {
				return nil, err
			}
			for _, ent := range entities {
				if matchPropsFilter(ent.Props, seed.Filters) {
					result = append(result, ent)
				}
			}
		}
	}
	return result, nil
}

func (e *TraversalExecutor) expandStep(ctx context.Context, currentSet []*registry.Entity, step TraversalStep, constraints Constraints) ([]*registry.Entity, bool, error) {
	if len(currentSet) == 0 {
		return nil, false, nil
	}

	// 收集当前集的 entity IDs
	var nextIDs []string
	truncated := false

	for _, ent := range currentSet {
		var filter registry.RelationFilter
		filter.TenantID = constraints.TenantID
		filter.RelationType = step.RelationType
		filter.Limit = e.fanOut

		switch step.Direction {
		case "out":
			filter.FromEntityID = ent.ID
		case "in":
			filter.ToEntityID = ent.ID
		case "both":
			// 两次查询合并
			filter.FromEntityID = ent.ID
		default:
			filter.FromEntityID = ent.ID
		}

		relations, err := e.relations.QueryRelations(ctx, filter)
		if err != nil {
			return nil, false, err
		}

		for _, rel := range relations {
			var targetID string
			switch step.Direction {
			case "out":
				targetID = rel.ToEntityID
			case "in":
				targetID = rel.FromEntityID
			default:
				if rel.FromEntityID == ent.ID {
					targetID = rel.ToEntityID
				} else {
					targetID = rel.FromEntityID
				}
			}
			nextIDs = append(nextIDs, targetID)
		}

		// both 方向: 补充反向查询
		if step.Direction == "both" {
			filter2 := filter
			filter2.FromEntityID = ""
			filter2.ToEntityID = ent.ID
			relations2, err := e.relations.QueryRelations(ctx, filter2)
			if err != nil {
				return nil, false, err
			}
			for _, rel := range relations2 {
				nextIDs = append(nextIDs, rel.FromEntityID)
			}
		}
	}

	// 去重
	nextIDs = dedup(nextIDs)
	if len(nextIDs) > e.fanOut {
		nextIDs = nextIDs[:e.fanOut]
		truncated = true
	}

	// 批量获取实体并过滤
	var result []*registry.Entity
	for _, id := range nextIDs {
		ent, err := e.registry.Get(ctx, id)
		if err != nil {
			continue
		}
		// 类型约束
		if step.TargetType != "" && ent.EntityType != step.TargetType {
			continue
		}
		// tenant 约束
		if constraints.TenantID != "" && ent.TenantID != constraints.TenantID {
			continue
		}
		// props 过滤
		if !matchPropsFilter(ent.Props, step.Filters) {
			continue
		}
		result = append(result, ent)
	}

	return result, truncated, nil
}

func (e *TraversalExecutor) checkExistence(ctx context.Context, currentSet []*registry.Entity, check *ExistenceCheck, constraints Constraints) (map[string]bool, error) {
	result := make(map[string]bool, len(currentSet))
	for _, ent := range currentSet {
		var filter registry.RelationFilter
		filter.TenantID = constraints.TenantID
		filter.RelationType = check.RelationType
		filter.Limit = 1 // 只需判断存在性

		switch check.Direction {
		case "out":
			filter.FromEntityID = ent.ID
		case "in":
			filter.ToEntityID = ent.ID
		default:
			filter.FromEntityID = ent.ID
		}

		relations, err := e.relations.QueryRelations(ctx, filter)
		if err != nil {
			return nil, err
		}

		exists := false
		for _, rel := range relations {
			// 检查目标类型
			if check.TargetType != "" {
				var targetID string
				if check.Direction == "in" {
					targetID = rel.FromEntityID
				} else {
					targetID = rel.ToEntityID
				}
				target, err := e.registry.Get(ctx, targetID)
				if err != nil {
					continue
				}
				if target.EntityType != check.TargetType {
					continue
				}
				if len(check.Filters) > 0 && !matchPropsFilter(target.Props, check.Filters) {
					continue
				}
			}
			exists = true
			break
		}
		result[ent.ID] = exists
	}
	return result, nil
}

func (e *TraversalExecutor) aggregate(spec *AggregateSpec, stepResults map[string][]*registry.Entity, existenceResults map[string]map[string]bool) ([]AggregatedGroup, error) {
	groupEntities := stepResults[spec.GroupBy]
	if groupEntities == nil {
		return nil, fmt.Errorf("aggregate group_by step %q not found in results", spec.GroupBy)
	}

	groups := make([]AggregatedGroup, 0, len(groupEntities))
	for _, ent := range groupEntities {
		group := AggregatedGroup{
			GroupKey: ent.ID,
			Label:    deriveLabel(ent),
			Metrics:  make(map[string]any),
		}

		for _, metric := range spec.Metrics {
			switch metric.Type {
			case "count":
				// 计算该组关联的下游实体数
				group.Metrics[metric.Name] = 1 // 简化: 需要路径追踪才能精确计算
			case "ratio":
				num := countStep(stepResults, metric.Numerator)
				den := countStep(stepResults, metric.Denominator)
				if den > 0 {
					group.Metrics[metric.Name] = float64(num) / float64(den)
				} else {
					group.Metrics[metric.Name] = 0.0
				}
			case "sum", "avg":
				// 需要字段级聚合
				group.Metrics[metric.Name] = 0.0
			}
		}
		groups = append(groups, group)
	}
	return groups, nil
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

func dedup(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

func deriveLabel(ent *registry.Entity) string {
	for _, key := range []string{"name", "title", "名称"} {
		if v, ok := ent.Props[key]; ok && v != nil {
			return fmt.Sprint(v)
		}
	}
	if len(ent.ID) > 8 {
		return ent.ID[:8]
	}
	return ent.ID
}

func countStep(stepResults map[string][]*registry.Entity, stepID string) int {
	if entities, ok := stepResults[stepID]; ok {
		return len(entities)
	}
	return 0
}
