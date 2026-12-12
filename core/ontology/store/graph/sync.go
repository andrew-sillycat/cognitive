package graph

import (
	"context"
	"log"

	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

// SyncConfig 同步配置
type SyncConfig struct {
	// MinConfidence 关系置信度下限，低于此值不同步到图库
	MinConfidence float64
	// SearchableProps 需要同步到图库节点的属性名列表（按 entity_type）
	// key = entity_type, value = 属性名列表
	SearchableProps map[string][]string
	// Ontology makes graph projection policy authoritative. SearchableProps is
	// retained only as a fallback for legacy snapshots without projections.
	Ontology *schema.OntologyModel
}

// Syncer 负责将关系库中 active 的领域实体/关系同步到商业图库（物理排除作业运营对象与受控字典）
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
	if !s.projectsEntity(entity.EntityType) {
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
	if !s.projectsRelation(rel.RelationType) {
		return s.graph.DeleteEdge(ctx, rel.ID)
	}
	if s.endpointExcludedFromGraph(ctx, rel.FromEntityID) || s.endpointExcludedFromGraph(ctx, rel.ToEntityID) {
		return s.graph.DeleteEdge(ctx, rel.ID)
	}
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
		EntityType:     entityType,
		TenantID:       tenantID,
		LifecycleState: &verified,
		Limit:          10000,
	})
	if err != nil {
		return 0, err
	}

	// 批量写节点
	nodes := make([]*Node, 0, len(entities))
	for _, e := range entities {
		if !s.projectsEntity(e.EntityType) {
			continue
		}
		nodes = append(nodes, s.entityToNode(e))
	}
	if err := s.graph.BulkUpsertNodes(ctx, nodes); err != nil {
		return 0, err
	}

	// 同步所有相关关系
	for _, e := range entities {
		if !s.projectsEntity(e.EntityType) {
			continue
		}
		if err := s.syncRelationsForEntity(ctx, e.ID); err != nil {
			log.Printf("graph sync: relations for %s: %v", e.ID, err)
			// 继续处理其他实体
		}
	}

	return len(nodes), nil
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

	// 再放由本体 graph projection 声明的属性子集。旧模型没有声明时
	// 才回退 SearchableProps。
	for _, key := range s.graphFeatureKeys(e.EntityType) {
		if value, exists := e.InlineFeature(key); exists {
			props[key] = value.Value
		}
	}

	return &Node{
		EntityID:   e.ID,
		EntityType: e.EntityType,
		TenantID:   e.TenantID,
		Props:      props,
	}
}

func (s *Syncer) endpointExcludedFromGraph(ctx context.Context, entityID string) bool {
	if s.registry == nil || entityID == "" {
		return false
	}
	ent, err := s.registry.Get(ctx, entityID)
	if err != nil {
		// Fail-closed on registry lookup errors so unreadable endpoints never leak into business graph.
		return true
	}
	if ent == nil {
		return false
	}
	return !s.projectsEntity(ent.EntityType)
}

func (s *Syncer) projectsEntity(entityType string) bool {
	// 平台保留作业运营对象（DDCase / DocumentArtifact / IssueAlert / ChangeProposal）物理禁入商业图谱。
	if schema.IsReservedOperationalTypeName(entityType) {
		return false
	}
	if s.config.Ontology == nil {
		return true
	}
	entity, ok := s.config.Ontology.EntityTypes[entityType]
	if !ok {
		return false
	}
	if entity.ObjectKind == schema.ObjectKindOperational || entity.ObjectKind == schema.ObjectKindDict {
		return false
	}
	for _, projection := range entity.Projections {
		if projection.Target == schema.ProjectionGraph {
			return projection.Mode != schema.ProjectionNone
		}
	}
	// Backward-compatible default: identity skeleton enters the graph.
	return true
}

func (s *Syncer) projectsRelation(relationType string) bool {
	if s.config.Ontology == nil {
		return true
	}
	for _, relation := range s.config.Ontology.Relations {
		if relation.Type != relationType {
			continue
		}
		for _, projection := range relation.Projections {
			if projection.Target == schema.ProjectionGraph {
				return projection.Mode != schema.ProjectionNone
			}
		}
		return true
	}
	return false
}

func (s *Syncer) graphFeatureKeys(entityType string) []string {
	if s.config.Ontology == nil {
		return s.config.SearchableProps[entityType]
	}
	entity, ok := s.config.Ontology.EntityTypes[entityType]
	if !ok {
		return nil
	}
	if err := entity.NormalizeObjectFeatures(); err != nil {
		return nil
	}
	seen := map[string]struct{}{}
	var keys []string
	add := func(name string) {
		feature, exists := entity.Properties[name]
		if !exists {
			return
		}
		feature.NormalizeFederatedFeature()
		if feature.Carrier != schema.CarrierInline {
			return
		}
		if _, duplicate := seen[name]; duplicate {
			return
		}
		seen[name] = struct{}{}
		keys = append(keys, name)
	}
	explicit := false
	for _, projection := range entity.Projections {
		if projection.Target != schema.ProjectionGraph {
			continue
		}
		explicit = true
		if projection.Mode == schema.ProjectionNone {
			continue
		}
		if projection.Mode == schema.ProjectionFullFact && len(projection.Fields) == 0 {
			for name := range entity.Properties {
				add(name)
			}
			continue
		}
		for _, field := range projection.Fields {
			add(field)
		}
	}
	for name, feature := range entity.Properties {
		for _, projection := range feature.Projections {
			if projection.Target != schema.ProjectionGraph {
				continue
			}
			explicit = true
			if projection.Mode == schema.ProjectionSummary || projection.Mode == schema.ProjectionFullFact || projection.Mode == "" {
				add(name)
			}
		}
	}
	if !explicit {
		return s.config.SearchableProps[entityType]
	}
	return keys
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
		if rel.LifecycleState == registry.LifecycleActive && rel.Confidence >= s.config.MinConfidence &&
			s.projectsRelation(rel.RelationType) && !s.endpointExcludedFromGraph(ctx, rel.ToEntityID) {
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
		if rel.LifecycleState == registry.LifecycleActive && rel.Confidence >= s.config.MinConfidence &&
			s.projectsRelation(rel.RelationType) && !s.endpointExcludedFromGraph(ctx, rel.FromEntityID) {
			if err := s.graph.UpsertEdge(ctx, s.relationToEdge(rel)); err != nil {
				return err
			}
		}
	}

	return nil
}
