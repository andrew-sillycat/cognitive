package planner

import (
	"fmt"

	"dintal.io/harvest/aip/intent"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// OntologyAccessor 本体元数据访问接口（Planner 只读本体，不持有存储）
type OntologyAccessor interface {
	GetEntityType(name string) *schema.EntityTypeDef
	GetProperty(entityType, propName string) *schema.PropertyDef
	GetRelation(relType string) *schema.RelationDef
}

// Planner 根据 Intent + 本体元数据生成 ExecutionPlan
type Planner struct {
	ontology OntologyAccessor
	stepSeq  int
}

func NewPlanner(ontology OntologyAccessor) *Planner {
	return &Planner{ontology: ontology}
}

func (p *Planner) nextID() string {
	p.stepSeq++
	return fmt.Sprintf("s%d", p.stepSeq)
}

// Plan 根据 Intent 生成执行计划
func (p *Planner) Plan(i *intent.Intent) *ExecutionPlan {
	p.stepSeq = 0

	switch i.Operation {
	case "lookup":
		return p.planLookup(i)
	case "traverse":
		return p.planTraverse(i)
	case "list":
		return p.planList(i)
	case "compare":
		return p.planCompare(i)
	case "search":
		return p.planSearch(i)
	case "aggregate":
		return p.planAggregate(i)
	case "trace":
		return p.planTrace(i)
	default:
		return p.planLookup(i)
	}
}

func (p *Planner) planLookup(i *intent.Intent) *ExecutionPlan {
	if len(i.Entities) == 0 {
		return &ExecutionPlan{}
	}
	entityType := i.Entities[0].Type

	// 按 storage 分组
	storageGroups := map[string][]string{}
	for _, propName := range i.Properties {
		pd := p.ontology.GetProperty(entityType, propName)
		storage := "registry"
		if pd != nil {
			storage = p.resolveStorage(pd)
		}
		storageGroups[storage] = append(storageGroups[storage], propName)
	}

	// 无指定属性时默认查 registry
	if len(storageGroups) == 0 {
		storageGroups["registry"] = nil
	}

	var steps []QueryStep
	for storage, fields := range storageGroups {
		step := QueryStep{
			ID:         p.nextID(),
			Storage:    storage,
			Operation:  "get",
			EntityType: entityType,
			EntityID:   i.Entities[0].ID,
			Fields:     fields,
			Filters:    i.Constraints,
		}
		if pd := p.ontology.GetProperty(entityType, firstOr(fields, "")); pd != nil {
			step.CacheTTL = p.cacheTTLForProp(pd)
		}
		steps = append(steps, step)
	}

	return &ExecutionPlan{Steps: steps}
}

func (p *Planner) planTraverse(i *intent.Intent) *ExecutionPlan {
	if len(i.Entities) == 0 {
		return &ExecutionPlan{}
	}

	// Step 1: 图遍历
	direction := "outgoing"
	if rel := p.ontology.GetRelation(i.Relation); rel != nil {
		if rel.TargetEntity == i.Entities[0].Type {
			direction = "incoming"
		}
	}
	traverseStep := QueryStep{
		ID:         p.nextID(),
		Storage:    "graphstore",
		Operation:  "traverse",
		EntityType: i.Entities[0].Type,
		EntityID:   i.Entities[0].ID,
		Relation:   i.Relation,
		Direction:  direction,
		Depth:      1,
		Filters:    i.Constraints,
	}

	// Step 2: 回 Registry 补全属性
	hydrateStep := QueryStep{
		ID:        p.nextID(),
		Storage:   "registry",
		Operation: "hydrate",
		Fields:    i.Properties,
		DependsOn: []string{traverseStep.ID},
	}

	return &ExecutionPlan{Steps: []QueryStep{traverseStep, hydrateStep}}
}

func (p *Planner) planList(i *intent.Intent) *ExecutionPlan {
	if len(i.Entities) == 0 {
		return &ExecutionPlan{}
	}
	// list = registry 查询 + 过滤
	step := QueryStep{
		ID:         p.nextID(),
		Storage:    "registry",
		Operation:  "get",
		EntityType: i.Entities[0].Type,
		Fields:     i.Properties,
		Filters:    i.Constraints,
		Limit:      20,
	}
	return &ExecutionPlan{Steps: []QueryStep{step}}
}

func (p *Planner) planCompare(i *intent.Intent) *ExecutionPlan {
	var steps []QueryStep
	var ids []string
	for _, entity := range i.Entities {
		s := QueryStep{
			ID:         p.nextID(),
			Storage:    "registry",
			Operation:  "get",
			EntityType: entity.Type,
			EntityID:   entity.ID,
			Fields:     i.Properties,
		}
		ids = append(ids, s.ID)
		steps = append(steps, s)
	}
	// 对比步骤
	steps = append(steps, QueryStep{
		ID:        p.nextID(),
		Storage:   "rule_engine",
		Operation: "compare",
		Fields:    i.Properties,
		DependsOn: ids,
	})
	return &ExecutionPlan{Steps: steps}
}

func (p *Planner) planSearch(i *intent.Intent) *ExecutionPlan {
	entityType := ""
	if len(i.Entities) > 0 {
		entityType = i.Entities[0].Type
	}
	filters := map[string]any{"lifecycle_state": "approved"}
	if entityType != "" {
		filters["entity_type"] = entityType
	}
	step := QueryStep{
		ID:        p.nextID(),
		Storage:   "ragflow",
		Operation: "semantic_search",
		QueryText: joinSpans(i),
		Filters:   filters,
		TopK:      5,
	}
	return &ExecutionPlan{Steps: []QueryStep{step}}
}

func (p *Planner) planAggregate(i *intent.Intent) *ExecutionPlan {
	entityType := ""
	if len(i.Entities) > 0 {
		entityType = i.Entities[0].Type
	}
	step := QueryStep{
		ID:         p.nextID(),
		Storage:    "registry",
		Operation:  "aggregate",
		EntityType: entityType,
		AggFunc:    "count",
		GroupBy:    i.Properties,
		Filters:    i.Constraints,
		OrderBy:    "desc",
		Limit:      10,
	}
	return &ExecutionPlan{Steps: []QueryStep{step}}
}

func (p *Planner) planTrace(i *intent.Intent) *ExecutionPlan {
	if len(i.Entities) == 0 {
		return &ExecutionPlan{}
	}
	s1 := QueryStep{
		ID:         p.nextID(),
		Storage:    "registry",
		Operation:  "get_provenance",
		EntityType: i.Entities[0].Type,
		EntityID:   i.Entities[0].ID,
		Fields:     i.Properties,
	}
	s2 := QueryStep{
		ID:        p.nextID(),
		Storage:   "obs",
		Operation: "get_raw_file",
		DependsOn: []string{s1.ID},
	}
	return &ExecutionPlan{Steps: []QueryStep{s1, s2}}
}

// resolveStorage 根据 supply.kind × shape 决定实际存储底座。
// 对齐 [本体契约]：semantic_kind 已退役，存储路由由来历轴与值形态派生。
func (p *Planner) resolveStorage(pd *schema.PropertyDef) string {
	if pd.Supply.Kind == schema.SupplyRelational {
		return "graphstore"
	}
	switch pd.Shape {
	case "object_ref":
		return "obs"
	case "series_ref":
		return "tsdb"
	default:
		return "registry"
	}
}

// cacheTTLForProp 由 supply.kind 派生缓存时长（秒）。
// declared/derived 结构稳定可长缓存；sourced/stateful 易变需短缓存或不缓存。
func (p *Planner) cacheTTLForProp(pd *schema.PropertyDef) int {
	switch pd.Supply.Kind {
	case schema.SupplyDeclared:
		return 86400
	case schema.SupplyDerived, schema.SupplyRelational:
		return 3600
	case schema.SupplyStateful, schema.SupplySourced:
		return 300
	default:
		return 0
	}
}

func firstOr(s []string, def string) string {
	if len(s) > 0 {
		return s[0]
	}
	return def
}

func joinSpans(i *intent.Intent) string {
	if len(i.UnresolvedSpans) > 0 {
		result := ""
		for _, s := range i.UnresolvedSpans {
			result += s + " "
		}
		return result
	}
	if len(i.Entities) > 0 {
		return i.Entities[0].Name
	}
	return ""
}
