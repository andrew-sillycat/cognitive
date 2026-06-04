package cognitive

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/ontology/oag"
	"dintal.io/ontology/schema"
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
type TwinService struct {
	snapshot SnapshotProvider
	oag      OAGClient
}

func NewTwinService(snapshot SnapshotProvider, oagClient OAGClient) *TwinService {
	return &TwinService{snapshot: snapshot, oag: oagClient}
}

// GetTwinGraph 拼装首页孪生总览图。
//
// 实例计数：每个 EntityType 走一次 OAG object_search（limit=100，与 §2.3.4 卡片墙保持一致）。
// 27 类 EntityType 触发 27 次 OAG 查询，对当前规模可接受；后续可加内存缓存或批量接口。
func (s *TwinService) GetTwinGraph(ctx context.Context, tenantID string) (*TwinGraph, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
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
			Version: firstNonEmpty(req.ModelVersion, graph.Version),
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
		Sources:   deriveSourceCoverage(graph),
	}

	for _, stat := range graph.DomainStats {
		view.Domains = append(view.Domains, HomeTwinDomainStat{
			Domain:      stat.Domain,
			EntityTypes: stat.EntityTypes,
			Instances:   stat.InstanceCount,
		})
	}

	for _, node := range graph.Nodes {
		view.Nodes = append(view.Nodes, HomeTwinNode{
			ID:            node.EntityType,
			Label:         firstNonEmpty(node.Alias, node.EntityType),
			Domain:        node.CognitiveDomain,
			SemanticRole:  semanticRoleFor(node.CognitiveDomain),
			InstanceCount: node.InstanceCount,
			SourceCount:   sourceCountFor(node),
			PropertyCount: node.PropertyCount,
			RelationCount: node.RelationCount,
			Quality: HomeTwinQuality{
				Verified:   node.InstanceCount,
				Unverified: 0,
				Rejected:   0,
			},
		})
	}

	for _, edge := range graph.Edges {
		view.Edges = append(view.Edges, HomeTwinEdge{
			ID:            edge.Source + "_" + edge.RelationType + "_" + edge.Target,
			Source:        edge.Source,
			Target:        edge.Target,
			RelationType:  edge.RelationType,
			Label:         firstNonEmpty(edge.Alias, edge.RelationType),
			RelationCount: 0,
		})
	}

	return view, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func semanticRoleFor(domain string) string {
	switch domain {
	case schema.CognitiveDomainManagementArchitecture:
		return "governance"
	case schema.CognitiveDomainBusinessOperation:
		return "core"
	case schema.CognitiveDomainSharedFoundation:
		return "foundation"
	default:
		return "support"
	}
}

// sourceCountFor Phase 1：本体实例库覆盖全部已声明 EntityType，故每个节点恒有 1 个来源。
// 不随 instance_count 归零，与 deriveSourceCoverage 全量覆盖保持一致（I-002）。
func sourceCountFor(node TwinNode) int {
	return 1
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

// deriveSourceCoverage Phase 1 把本体实例库作为唯一来源，覆盖全部已声明 EntityType。
// 不按 instance_count 过滤：业务大盘要求哪怕零实例/低覆盖也返回完整骨架，不塌空态（I-002）。
func deriveSourceCoverage(graph *TwinGraph) []SourceCoverageView {
	if len(graph.Nodes) == 0 {
		return []SourceCoverageView{}
	}
	covered := make([]string, 0, len(graph.Nodes))
	instances := 0
	for _, node := range graph.Nodes {
		covered = append(covered, node.EntityType)
		instances += node.InstanceCount
	}
	return []SourceCoverageView{{
		ID:                 "source_ontology_registry",
		Name:               "本体实例库",
		CoveredEntityTypes: covered,
		EntityTypes:        len(covered),
		Instances:          instances,
	}}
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
func countInstancesVia(ctx context.Context, client OAGClient, tenantID, entityType string) (int, error) {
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

// 让 schema 包不被 import-cycle 检测警告
var _ = schema.OntologyModel{}
