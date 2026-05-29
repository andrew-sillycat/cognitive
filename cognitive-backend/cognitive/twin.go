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
	Domain        string           `json:"domain"`
	Version       string           `json:"version"`
	Nodes         []TwinNode       `json:"nodes"`
	Edges         []TwinEdge       `json:"edges"`
	DomainStats   []TwinDomainStat `json:"domain_stats"`
	TotalEntities int              `json:"total_entities"`
	TotalRelations int             `json:"total_relations"`
	TotalInstances int             `json:"total_instances"`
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

func (s *TwinService) countInstances(ctx context.Context, tenantID, entityType string) (int, error) {
	if s.oag == nil {
		return 0, nil
	}
	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   oag.QueryObjectSearch,
		Target:      oag.Target{EntityTypes: []string{entityType}},
		Constraints: newAgentDefaultConstraints(tenantID, 100),
	})
	if err != nil {
		return 0, fmt.Errorf("twin: count %s: %w", entityType, err)
	}
	return len(result.Objects), nil
}

// 让 schema 包不被 import-cycle 检测警告
var _ = schema.OntologyModel{}
