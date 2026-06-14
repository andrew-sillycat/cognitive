package cognitive

import (
	"context"
	"fmt"
	"sort"

	"dintal.io/ontology/oag"
	"dintal.io/ontology/schema"
)

// SnapshotProvider 抽象出 [本体引擎] runtime.Kernel.Current() 的最小依赖。
//
// 通过接口注入而不是具体类型，让 cognitive 包既能被生产代码（注入 *runtime.Kernel）
// 调用，也能在测试里直接喂一个 OntologyModel 而不用 Kernel。
type SnapshotProvider interface {
	CurrentModel() *schema.OntologyModel
}

// OAGClient 抽象 [事实消费] business_graph_query 的最小依赖。
// 与 reasoning 包的同名接口形态对齐，但分别声明 — 不让 cognitive 反向依赖 reasoning。
type OAGClient interface {
	BusinessGraphQuery(ctx context.Context, req oag.QueryRequest) (*oag.OAGQueryResult, error)
}

// SkeletonService 业务版图骨架视图服务（§2.3.4 / §2.3.5）。
//
// 不持有数据库连接，不持有 LLM provider，不持有 Registry — 严格走 ontology 接口。
type SkeletonService struct {
	snapshot SnapshotProvider
	oag      OAGClient
}

func NewSkeletonService(snapshot SnapshotProvider, oagClient OAGClient) *SkeletonService {
	return &SkeletonService{snapshot: snapshot, oag: oagClient}
}

// ListBusinessObjects 业务对象总览：返回所有 EntityType 的卡片列表。
//
// 调用方未指定 cognitive_domain 时返回全部三个分区，由 UI 自己分组。
// VerifiedInstanceCount 走 OAG object_search 取一份样本计数（见 BusinessObjectCard 注释）。
func (s *SkeletonService) ListBusinessObjects(ctx context.Context, req ListBusinessObjectsRequest) ([]BusinessObjectCard, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}

	relationCounts := countRelationsByEntity(model.Relations)
	ruleCounts := countLogicByEntity(model.Logic)

	cards := make([]BusinessObjectCard, 0, len(model.EntityTypes))
	for name, def := range model.EntityTypes {
		if req.CognitiveDomain != "" && def.CognitiveDomain != req.CognitiveDomain {
			continue
		}
		card := BusinessObjectCard{
			EntityType:      name,
			Alias:           def.Alias,
			NLDefinition:    def.NLDefinition,
			Description:     def.Description,
			CognitiveDomain: def.CognitiveDomain,
			PropertyCount:   len(def.Properties),
			RelationCount:   relationCounts[name],
			RuleCount:       ruleCounts[name],
		}
		count, err := s.countVerifiedInstances(ctx, req.TenantID, name)
		if err != nil {
			return nil, err
		}
		card.VerifiedInstanceCount = count
		cards = append(cards, card)
	}

	sort.Slice(cards, func(i, j int) bool { return cards[i].EntityType < cards[j].EntityType })
	return cards, nil
}

// GetEntityTypeDetail 返回单 EntityType 的完整骨架 + Top N 实例预览。
//
// InstancePreviewN 默认 5；上限由 OAG normalizeRequest 限到 100。
func (s *SkeletonService) GetEntityTypeDetail(ctx context.Context, req GetEntityTypeDetailRequest) (*EntityTypeDetail, error) {
	if req.EntityType == "" {
		return nil, fmt.Errorf("cognitive: entity_type is required")
	}
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}
	def, ok := model.EntityTypes[req.EntityType]
	if !ok {
		return nil, fmt.Errorf("cognitive: entity_type %q not found in ontology", req.EntityType)
	}

	previewN := req.InstancePreviewN
	if previewN <= 0 {
		previewN = 5
	}

	relations := selectRelationsForEntity(model.Relations, req.EntityType)
	logic := selectLogicForEntity(model.Logic, req.EntityType)

	detail := &EntityTypeDetail{
		BusinessObjectCard: BusinessObjectCard{
			EntityType:      req.EntityType,
			Alias:           def.Alias,
			NLDefinition:    def.NLDefinition,
			Description:     def.Description,
			CognitiveDomain: def.CognitiveDomain,
			PropertyCount:   len(def.Properties),
			RelationCount:   len(relations),
			RuleCount:       len(logic),
		},
		IdentityFields: append([]string(nil), def.IdentityFields...),
		Properties:     toPropertyViews(def.Properties),
		Relations:      toRelationViews(relations),
		Logic:          toLogicViews(logic),
	}

	previews, count, err := s.fetchInstancePreview(ctx, req.TenantID, req.EntityType, previewN)
	if err != nil {
		return nil, err
	}
	detail.InstancePreview = previews
	detail.VerifiedInstanceCount = count
	return detail, nil
}

func (s *SkeletonService) countVerifiedInstances(ctx context.Context, tenantID, entityType string) (int, error) {
	if s.oag == nil {
		return 0, nil
	}
	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   oag.QueryObjectSearch,
		Target:      oag.Target{EntityTypes: []string{entityType}},
		Constraints: newAgentDefaultConstraints(tenantID, 100),
	})
	if err != nil {
		return 0, fmt.Errorf("cognitive: count verified instances: %w", err)
	}
	return len(result.Objects), nil
}

func (s *SkeletonService) fetchInstancePreview(ctx context.Context, tenantID, entityType string, n int) ([]InstancePreview, int, error) {
	if s.oag == nil {
		return nil, 0, nil
	}
	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   oag.QueryObjectSearch,
		Target:      oag.Target{EntityTypes: []string{entityType}},
		Constraints: newAgentDefaultConstraints(tenantID, 100),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("cognitive: fetch instance preview: %w", err)
	}
	count := len(result.Objects)
	if n > count {
		n = count
	}
	previews := make([]InstancePreview, 0, n)
	for i := 0; i < n; i++ {
		obj := result.Objects[i]
		previews = append(previews, InstancePreview{
			ObjectID:       obj.ObjectID,
			IdentityFields: extractIdentity(obj.PrimaryProps, lookupEntityIdentity(s.snapshot.CurrentModel(), entityType)),
			LifecycleState:   obj.LifecycleState,
		})
	}
	return previews, count, nil
}

// 内部辅助 — 计数器/筛选器/转换器，全部纯函数，方便单测。
func countRelationsByEntity(relations []schema.RelationDef) map[string]int {
	out := make(map[string]int)
	for _, r := range relations {
		if r.SourceEntity != "" {
			out[r.SourceEntity]++
		}
		if r.TargetEntity != "" && r.TargetEntity != r.SourceEntity {
			out[r.TargetEntity]++
		}
	}
	return out
}

func countLogicByEntity(logic []schema.LogicDef) map[string]int {
	out := make(map[string]int)
	for _, l := range logic {
		if l.AppliesTo != "" {
			out[l.AppliesTo]++
		}
	}
	return out
}

func selectRelationsForEntity(relations []schema.RelationDef, entityType string) []schema.RelationDef {
	out := make([]schema.RelationDef, 0)
	for _, r := range relations {
		if r.SourceEntity == entityType || r.TargetEntity == entityType {
			out = append(out, r)
		}
	}
	return out
}

func selectLogicForEntity(logic []schema.LogicDef, entityType string) []schema.LogicDef {
	out := make([]schema.LogicDef, 0)
	for _, l := range logic {
		if l.AppliesTo == entityType {
			out = append(out, l)
		}
	}
	return out
}

func toPropertyViews(props map[string]schema.PropertyDef) []PropertyView {
	views := make([]PropertyView, 0, len(props))
	for name, def := range props {
		views = append(views, PropertyView{
			Name:        name,
			Type:        def.Type,
			Required:    def.Required,
			Description: def.Description,
			Supply:      def.Supply.Kind,
			Carrier:     def.Carrier,
			Shape:       def.Shape,
		})
	}
	sort.Slice(views, func(i, j int) bool { return views[i].Name < views[j].Name })
	return views
}

func toRelationViews(rels []schema.RelationDef) []RelationView {
	views := make([]RelationView, 0, len(rels))
	for _, r := range rels {
		views = append(views, RelationView{
			Type:         r.Type,
			Alias:        r.Alias,
			SourceEntity: r.SourceEntity,
			TargetEntity: r.TargetEntity,
			Cardinality:  r.Cardinality,
			Direction:    r.Direction,
		})
	}
	return views
}

func toLogicViews(logic []schema.LogicDef) []LogicView {
	views := make([]LogicView, 0, len(logic))
	for _, l := range logic {
		views = append(views, LogicView{
			ID:         l.ID,
			Name:       l.Name,
			Intent:     l.Intent,
			LogicType:  l.LogicType,
			Resolution: l.Resolution.Kind,
			TriggerOn:  l.TriggerOn,
		})
	}
	return views
}

func lookupEntityIdentity(model *schema.OntologyModel, entityType string) []string {
	if model == nil {
		return nil
	}
	def, ok := model.EntityTypes[entityType]
	if !ok {
		return nil
	}
	return def.IdentityFields
}

func extractIdentity(props map[string]any, identity []string) map[string]any {
	if len(identity) == 0 || len(props) == 0 {
		return nil
	}
	out := make(map[string]any, len(identity))
	for _, field := range identity {
		if v, ok := props[field]; ok {
			out[field] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
