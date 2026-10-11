package businessmap

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/harvest/foundry/datasupply"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/oag"
)

// TwinNode 业务孪生总览图节点 — 一个 EntityType 在图谱里的呈现。
type TwinNode struct {
	EntityType      string `json:"entity_type"`
	Alias           string `json:"alias,omitempty"`
	CognitiveDomain string `json:"cognitive_domain,omitempty"`
	InstanceCount   int    `json:"instance_count"`
	PropertyCount   int    `json:"property_count"`
	RelationCount   int    `json:"relation_count"`
}

// TwinEdge EntityType 之间的关系 schema 边。
//
// 这条边来自 L0 关系定义（不是 L1 实例边）。L1 实例聚合数（按 from/to type）
// 走 InstanceCount 字段；首期不展示，需要时再加。
type TwinEdge struct {
	RelationType string `json:"relation_type"`
	Alias        string `json:"alias,omitempty"`
	Source       string `json:"source"`
	Target       string `json:"target"`
	Cardinality  string `json:"cardinality,omitempty"`
}

// TwinDomainStat 单个认知域的汇总。
type TwinDomainStat struct {
	Domain        string `json:"domain"`
	EntityTypes   int    `json:"entity_types"`
	InstanceCount int    `json:"instance_count"`
}

// TwinGraph 首页业务孪生总览图的完整载荷。
type TwinGraph struct {
	Domain         string           `json:"domain"`
	Version        string           `json:"version"`
	Nodes          []TwinNode       `json:"nodes"`
	Edges          []TwinEdge       `json:"edges"`
	DomainStats    []TwinDomainStat `json:"domain_stats"`
	TotalEntities  int              `json:"total_entities"`
	TotalRelations int              `json:"total_relations"`
	TotalInstances int              `json:"total_instances"`
}

// TwinService 首页业务孪生服务。
//
// 数据来源严格按 §1.6：L0 走 SnapshotProvider，L1 计数走 OAG（不直读 MySQL）。
// sources 数据走 DataSupplyStore + MappingStore（真实数据源注册 + 实体映射）。
type TwinService struct {
	snapshot   snapshot.Provider
	oag        foundryoag.Client
	dataSupply datasupply.DataSupplyStore
	bindings   datasupply.MappingStore
}

func NewTwinService(snapshot snapshot.Provider, oagClient foundryoag.Client) *TwinService {
	return &TwinService{snapshot: snapshot, oag: oagClient}
}

// SetDataSupply 注入数据供给 store，用于生成真实 sources 列表。可选：不设则退化为 Phase 1 硬编码。
func (s *TwinService) SetDataSupply(ds datasupply.DataSupplyStore, bs datasupply.MappingStore) {
	s.dataSupply = ds
	s.bindings = bs
}

// GetTwinGraph 拼装首页孪生总览图。
//
// 实例计数：每个 EntityType 走一次 OAG object_search（limit=100，与 §2.3.4 卡片墙保持一致）。
// 27 类 EntityType 触发 27 次 OAG 查询，对当前规模可接受；后续可加内存缓存或批量接口。
func (s *TwinService) GetTwinGraph(ctx context.Context, tenantID string) (*TwinGraph, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("businessmap: ontology snapshot is nil")
	}

	relationCounts := countRelationsByEntity(model.Relations)

	graph := &TwinGraph{
		Domain:         model.Domain,
		Version:        model.Version,
		TotalEntities:  len(model.EntityTypes),
		TotalRelations: len(model.Relations),
	}

	domainAccum := map[string]*TwinDomainStat{}
	graph.Nodes = make([]TwinNode, 0, len(model.EntityTypes))
	for name, def := range model.EntityTypes {
		count, err := s.countInstances(ctx, tenantID, name)
		if err != nil {
			return nil, err
		}
		node := TwinNode{
			EntityType:      name,
			Alias:           def.Alias,
			CognitiveDomain: def.CognitiveDomain,
			InstanceCount:   count,
			PropertyCount:   len(def.Properties),
			RelationCount:   relationCounts[name],
		}
		graph.Nodes = append(graph.Nodes, node)
		graph.TotalInstances += count

		dom := def.CognitiveDomain
		if dom == "" {
			dom = "_unspecified"
		}
		stat, ok := domainAccum[dom]
		if !ok {
			stat = &TwinDomainStat{Domain: dom}
			domainAccum[dom] = stat
		}
		stat.EntityTypes++
		stat.InstanceCount += count
	}

	sort.Slice(graph.Nodes, func(i, j int) bool { return graph.Nodes[i].EntityType < graph.Nodes[j].EntityType })

	graph.Edges = make([]TwinEdge, 0, len(model.Relations))
	for _, r := range model.Relations {
		graph.Edges = append(graph.Edges, TwinEdge{
			RelationType: r.Type,
			Alias:        r.Alias,
			Source:       r.SourceEntity,
			Target:       r.TargetEntity,
			Cardinality:  r.Cardinality,
		})
	}
	sort.Slice(graph.Edges, func(i, j int) bool { return graph.Edges[i].RelationType < graph.Edges[j].RelationType })

	graph.DomainStats = make([]TwinDomainStat, 0, len(domainAccum))
	for _, st := range domainAccum {
		graph.DomainStats = append(graph.DomainStats, *st)
	}
	sort.Slice(graph.DomainStats, func(i, j int) bool { return graph.DomainStats[i].Domain < graph.DomainStats[j].Domain })

	return graph, nil
}

func (s *TwinService) GetHomeTwinView(ctx context.Context, req GetHomeTwinViewRequest) (*HomeTwinView, error) {
	graph, err := s.GetTwinGraph(ctx, req.TenantID)
	if err != nil {
		return nil, err
	}

	view := &HomeTwinView{
		TenantID: req.TenantID,
		ModelPack: ModelPackView{
			ID:      graph.Domain,
			Version: firstNonEmptyRaw(req.ModelVersion, graph.Version),
		},
		SnapshotVersion: req.SnapshotVersion,
		Stats: HomeTwinStats{
			EntityTypes:   len(graph.Nodes),
			RelationTypes: len(graph.Edges),
			Instances:     graph.TotalInstances,
			Relations:     graph.TotalRelations,
		},
		Domains:   make([]HomeTwinDomainStat, 0, len(graph.DomainStats)),
		Nodes:     make([]HomeTwinNode, 0, len(graph.Nodes)),
		Edges:     make([]HomeTwinEdge, 0, len(graph.Edges)),
		Scenarios: deriveHomeScenarios(graph),
		Sources:   s.deriveSourceCoverageFromStore(ctx, graph),
	}

	for _, stat := range graph.DomainStats {
		view.Domains = append(view.Domains, HomeTwinDomainStat{
			Domain:      stat.Domain,
			EntityTypes: stat.EntityTypes,
			Instances:   stat.InstanceCount,
		})
	}

	for _, node := range graph.Nodes {
		quality := deriveNodeQuality(node)
		view.Nodes = append(view.Nodes, HomeTwinNode{
			ID:            node.EntityType,
			Label:         firstNonEmptyRaw(node.Alias, node.EntityType),
			Domain:        firstNonEmptyRaw(node.CognitiveDomain, "_unspecified"),
			SemanticRole:  semanticRoleFor(node.CognitiveDomain),
			InstanceCount: node.InstanceCount,
			SourceCount:   s.sourceCountForEntity(ctx, node.EntityType),
			PropertyCount: node.PropertyCount,
			RelationCount: node.RelationCount,
			Quality:       quality,
		})
	}

	for _, edge := range graph.Edges {
		view.Edges = append(view.Edges, HomeTwinEdge{
			ID:            edge.Source + "_" + edge.RelationType + "_" + edge.Target,
			Source:        edge.Source,
			Target:        edge.Target,
			RelationType:  edge.RelationType,
			Label:         firstNonEmptyRaw(edge.Alias, edge.RelationType),
			Quality:       "healthy",
			RelationCount: 0,
		})
	}

	return view, nil
}

// firstNonEmptyRaw 不裁剪空白，是 canonical 实现。同源副本共四处，改动需互相同步：
//
//	cognitive/twin.go(firstNonEmpty)、foundry/instances/types.go(firstNonEmptyRaw)、
//	fde/factory/ai_workbench.go(firstNonEmptyRaw)。
//
// 注意与本包 business_map.go 的 firstNonEmpty（裁剪版）语义不同。
func firstNonEmptyRaw(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func semanticRoleFor(domain string) string {
	switch domain {
	case "management_architecture", "organization_structure":
		return "governance"
	case "business_operation", "supervision_execution":
		return "core"
	case "shared_foundation":
		return "foundation"
	case "decision_governance":
		return "governance"
	default:
		return "support"
	}
}

// sourceCountForEntity 根据 MappingStore 返回该 EntityType 绑定的实际数据源数量。
// 无 MappingStore 时退化为 Phase 1 行为（恒 1）。
func (s *TwinService) sourceCountForEntity(ctx context.Context, entityType string) int {
	if s.bindings == nil {
		return 1
	}
	bindings, _ := s.bindings.ListMappings(ctx, entityType)
	if len(bindings) == 0 {
		return 0
	}
	// 按 key 去重（同一数据源只算一次）
	seen := map[string]struct{}{}
	for _, b := range bindings {
		seen[b.Key] = struct{}{}
	}
	return len(seen)
}

func deriveHomeScenarios(graph *TwinGraph) []HomeScenarioSummary {
	if len(graph.DomainStats) == 0 {
		return nil
	}
	result := make([]HomeScenarioSummary, 0, len(graph.DomainStats))
	for _, stat := range graph.DomainStats {
		entityTypes := entityTypesByDomain(graph.Nodes, stat.Domain)
		if len(entityTypes) == 0 {
			continue
		}
		relationTypes := relationTypesForEntities(graph.Edges, entityTypes)
		result = append(result, HomeScenarioSummary{
			ID:                   "scenario_" + stat.Domain,
			Title:                stat.Domain,
			Description:          "按认知域查看业务能力与数据覆盖",
			RelatedEntityTypes:   entityTypes,
			RelatedRelationTypes: relationTypes,
			Metrics: ScenarioMetricView{
				EntityTypes:      stat.EntityTypes,
				Instances:        stat.InstanceCount,
				RelationCoverage: coverageRatio(len(relationTypes), len(graph.Edges)),
				SourceCoverage:   1,
			},
		})
	}
	return result
}

// deriveSourceCoverageFromStore 从 DataSupplyStore 加载真实注册数据源，
// 结合 MappingStore 计算每个数据源覆盖了哪些 EntityType。
// 无 DataSupplyStore 时退化为 Phase 1 硬编码（本体实例库）。
func (s *TwinService) deriveSourceCoverageFromStore(ctx context.Context, graph *TwinGraph) []SourceCoverageView {
	if s.dataSupply == nil {
		return deriveSourceCoverageFallback(graph)
	}

	sources, err := s.dataSupply.ListAll(ctx)
	if err != nil || len(sources) == 0 {
		return deriveSourceCoverageFallback(graph)
	}

	// 构建 sourceID → 覆盖的 entityTypes 映射（从 MappingStore 反查）
	sourceEntityMap := map[string][]string{} // datasource_id → []entity_type
	if s.bindings != nil {
		// 建立 source name → source ID 索引
		sourceNameIndex := map[string]string{}
		for _, src := range sources {
			sourceNameIndex[src.Name] = src.ID
		}

		for _, node := range graph.Nodes {
			bindings, _ := s.bindings.ListMappings(ctx, node.EntityType)
			for _, b := range bindings {
				// 通过 descriptor["source"] 匹配到注册数据源的 name
				if srcName, ok := b.Descriptor["source"]; ok {
					if srcID, found := sourceNameIndex[srcName]; found {
						sourceEntityMap[srcID] = append(sourceEntityMap[srcID], node.EntityType)
					}
				}
			}
		}
	}

	// 按注册数据源生成 sources 列表
	result := make([]SourceCoverageView, 0, len(sources))
	for _, src := range sources {
		covered := sourceEntityMap[src.ID]
		if covered == nil {
			covered = []string{}
		}
		var primaryFeed *string
		if len(covered) > 0 {
			primaryFeed = &covered[0]
		}

		// 从 objects 算实例近似数（取 fields 总数作为 schema 面积指标）
		instances := 0
		for _, node := range graph.Nodes {
			for _, et := range covered {
				if node.EntityType == et {
					instances += node.InstanceCount
					break
				}
			}
		}

		health := "healthy"
		if src.Status == "err" {
			health = "error"
		} else if src.Status == "pending" {
			health = "pending"
		}

		providerType := src.Type
		if src.Category != "" {
			providerType = src.Category + " · " + src.Type
		}

		result = append(result, SourceCoverageView{
			ID:                 src.ID,
			Name:               src.Name,
			ProviderType:       providerType,
			Health:             health,
			CoveredEntityTypes: covered,
			PrimaryFeed:        primaryFeed,
			EntityTypes:        len(covered),
			Instances:          instances,
		})
	}
	return result
}

// deriveSourceCoverageFallback Phase 1 退化：无 DataSupplyStore 时返回本体实例库。
func deriveSourceCoverageFallback(graph *TwinGraph) []SourceCoverageView {
	if len(graph.Nodes) == 0 {
		return []SourceCoverageView{}
	}
	covered := make([]string, 0, len(graph.Nodes))
	instances := 0
	for _, node := range graph.Nodes {
		covered = append(covered, node.EntityType)
		instances += node.InstanceCount
	}
	var primaryFeed *string
	if len(covered) > 0 {
		primaryFeed = &covered[0]
	}
	return []SourceCoverageView{{
		ID:                 "source_ontology_registry",
		Name:               "本体实例库",
		ProviderType:       "system · 内置",
		Health:             "healthy",
		CoveredEntityTypes: covered,
		PrimaryFeed:        primaryFeed,
		EntityTypes:        len(covered),
		Instances:          instances,
	}}
}

// deriveNodeQuality 从节点统计推导健康状态字符串。
func deriveNodeQuality(node TwinNode) string {
	if node.InstanceCount > 0 {
		return "healthy"
	}
	if node.PropertyCount > 0 {
		return "structure_defined"
	}
	return "missing"
}

func entityTypesByDomain(nodes []TwinNode, domain string) []string {
	result := make([]string, 0)
	for _, node := range nodes {
		if node.CognitiveDomain == domain {
			result = append(result, node.EntityType)
		}
	}
	return result
}

func relationTypesForEntities(edges []TwinEdge, entityTypes []string) []string {
	set := make(map[string]struct{}, len(entityTypes))
	for _, entityType := range entityTypes {
		set[entityType] = struct{}{}
	}
	seen := make(map[string]struct{})
	result := make([]string, 0)
	for _, edge := range edges {
		_, sourceOK := set[edge.Source]
		_, targetOK := set[edge.Target]
		if !sourceOK && !targetOK {
			continue
		}
		if _, ok := seen[edge.RelationType]; ok {
			continue
		}
		seen[edge.RelationType] = struct{}{}
		result = append(result, edge.RelationType)
	}
	return result
}

func coverageRatio(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total)
}

func (s *TwinService) countInstances(ctx context.Context, tenantID, entityType string) (int, error) {
	return countInstancesVia(ctx, s.oag, tenantID, entityType)
}

// countInstancesVia 走 OAG object_search 取一份样本计数（limit=100，与卡片墙一致）。
// oag 为 nil 时返回 0（调用方据此判 unmeasured，不得把 0 当"全空"）。供 twin / capability 共用。
func countInstancesVia(ctx context.Context, client foundryoag.Client, tenantID, entityType string) (int, error) {
	if client == nil {
		return 0, nil
	}
	result, err := client.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   oag.QueryObjectSearch,
		Target:      oag.Target{EntityTypes: []string{entityType}},
		Constraints: newAgentDefaultConstraints(tenantID, 100),
	})
	if err != nil {
		return 0, fmt.Errorf("oag count %s: %w", entityType, err)
	}
	return len(result.Objects), nil
}
