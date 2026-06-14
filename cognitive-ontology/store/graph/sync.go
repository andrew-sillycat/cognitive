package graph

import (
	"context"
	"log"

	"dintal.io/ontology/registry"
)

// SyncConfig 同步配置
type SyncConfig struct {
	// MinConfidence 关系置信度下限，低于此值不同步到图库
	MinConfidence float64
	// SearchableProps 需要同步到图库节点的属性名列表（按 entity_type）
	// key = entity_type, value = 属性名列表
	SearchableProps map[string][]string
}

// Syncer 负责将 MySQL 中 verified 的实体/关系同步到图库
type Syncer struct {
	graph    Store
	registry registry.RegistryStore
	relation registry.RelationStore
	config   SyncConfig
}

// NewSyncer 创建同步器
func NewSyncer(graphStore Store, regStore registry.RegistryStore, relStore registry.RelationStore, cfg SyncConfig) *Syncer {
	if cfg.MinConfidence <= 0 {
		cfg.MinConfidence = 0.5
	}
	return &Syncer{
		graph:    graphStore,
		registry: regStore,
		relation: relStore,
		config:   cfg,
	}
}

// SyncEntity 同步单个实体到图库（仅 verified 状态）
func (s *Syncer) SyncEntity(ctx context.Context, entityID string) error {
	entity, err := s.registry.Get(ctx, entityID)
	if err != nil {
		return err
	}
	if entity == nil {
		// 实体不存在，从图库删除
		return s.graph.DeleteNode(ctx, entityID)
	}
	if entity.LifecycleState != registry.LifecycleActive {
		// 非 verified 不入图
		return nil
	}

	node := s.entityToNode(entity)
	if err := s.graph.UpsertNode(ctx, node); err != nil {
		return err
	}

	// 同步该实体相关的关系
	return s.syncRelationsForEntity(ctx, entityID)
}

// SyncRelation 同步单条关系到图库
func (s *Syncer) SyncRelation(ctx context.Context, rel *registry.RelationInstance) error {
	if rel.LifecycleState != registry.LifecycleActive {
		return nil
	}
	if rel.Confidence < s.config.MinConfidence {
		return nil
	}

	edge := s.relationToEdge(rel)
	return s.graph.UpsertEdge(ctx, edge)
}

// BulkSync 批量同步指定类型的全部 verified 实体
func (s *Syncer) BulkSync(ctx context.Context, entityType string, tenantID string) (synced int, err error) {
	verified := registry.LifecycleActive
	entities, err := s.registry.Query(ctx, registry.EntityFilter{
		EntityType:   entityType,
		TenantID:     tenantID,
		LifecycleState: &verified,
		Limit:        10000,
	})
	if err != nil {
		return 0, err
	}

	// 批量写节点
	nodes := make([]*Node, 0, len(entities))
	for _, e := range entities {
		nodes = append(nodes, s.entityToNode(e))
	}
	if err := s.graph.BulkUpsertNodes(ctx, nodes); err != nil {
		return 0, err
	}

	// 同步所有相关关系
	for _, e := range entities {
		if err := s.syncRelationsForEntity(ctx, e.ID); err != nil {
			log.Printf("graph sync: relations for %s: %v", e.ID, err)
			// 继续处理其他实体
		}
	}

	return len(entities), nil
}

// RemoveEntity 从图库移除实体（当 lifecycle_state 降级或删除时调用）
func (s *Syncer) RemoveEntity(ctx context.Context, entityID string) error {
	return s.graph.DeleteNode(ctx, entityID)
}

// --- 内部方法 ---

func (s *Syncer) entityToNode(e *registry.Entity) *Node {
	props := make(map[string]any)

	// 先放 identity_fields
	for k, v := range e.IdentityFields {
		props[k] = v
	}

	// 再放 searchable 属性子集
	if keys, ok := s.config.SearchableProps[e.EntityType]; ok {
		for _, k := range keys {
			if v, exists := e.Props[k]; exists {
				props[k] = v
			}
		}
	}

	return &Node{
		EntityID:   e.ID,
		EntityType: e.EntityType,
		TenantID:   e.TenantID,
		Props:      props,
	}
}

func (s *Syncer) relationToEdge(r *registry.RelationInstance) *Edge {
	return &Edge{
		RelationID:    r.ID,
		RelationType:  r.RelationType,
		FromEntityID:  r.FromEntityID,
		ToEntityID:    r.ToEntityID,
		Props:         r.Props,
		Confidence:    r.Confidence,
		DiscoveryMode: r.RunID, // run_id 替代原 derivation_mode，graph 层暂用此字段追溯
	}
}

func (s *Syncer) syncRelationsForEntity(ctx context.Context, entityID string) error {
	// 查出发边
	outRels, err := s.relation.QueryRelations(ctx, registry.RelationFilter{
		FromEntityID: entityID,
	})
	if err != nil {
		return err
	}
	for _, rel := range outRels {
		if rel.LifecycleState == registry.LifecycleActive && rel.Confidence >= s.config.MinConfidence {
			if err := s.graph.UpsertEdge(ctx, s.relationToEdge(rel)); err != nil {
				return err
			}
		}
	}

	// 查入边
	inRels, err := s.relation.QueryRelations(ctx, registry.RelationFilter{
		ToEntityID: entityID,
	})
	if err != nil {
		return err
	}
	for _, rel := range inRels {
		if rel.LifecycleState == registry.LifecycleActive && rel.Confidence >= s.config.MinConfidence {
			if err := s.graph.UpsertEdge(ctx, s.relationToEdge(rel)); err != nil {
				return err
			}
		}
	}

	return nil
}
