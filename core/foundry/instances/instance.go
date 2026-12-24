package instances

import (
	"context"
	"fmt"
	"sort"

	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

// InstanceService 业务版图实例视图服务（§2.3.11 单实例 360°）。
//
// 当前阶段只实现概览 tab，对应 §2.3.11 表格的"概览"行：
//
//	identity / lifecycle_state / 关键属性 / 上下文回路条
//
// UI 侧拼装上下文回路条，服务层只回 identity / 主属性 / lifecycle_state。
//
// 入口形态遵守 §2.3.10：调用方必带 ObjectID，服务层不接受"凭空搜实例"的入参。
type InstanceService struct {
	snapshot snapshot.Provider
	oag      foundryoag.Client
}

func NewInstanceService(snapshot snapshot.Provider, oagClient foundryoag.Client) *InstanceService {
	return &InstanceService{snapshot: snapshot, oag: oagClient}
}

// GetOverview 通过 OAG object_lookup 取一个实例的概览。
//
// 找不到返回 (nil, nil)，让上层决定是 404 还是回到入口引导（§2.3.10：
// 没有合法上下文时主区显示入口引导，而不是空白）。
func (s *InstanceService) GetOverview(ctx context.Context, req GetInstanceOverviewRequest) (*InstanceOverview, error) {
	if req.ObjectID == "" {
		return nil, fmt.Errorf("instances: object_id is required for instance overview")
	}
	if s.oag == nil {
		return nil, fmt.Errorf("instances: oag client is nil")
	}

	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   oag.QueryObjectLookup,
		Target:      oag.Target{ObjectIDs: []string{req.ObjectID}},
		Constraints: newAgentDefaultConstraints(req.TenantID, 1),
	})
	if err != nil {
		return nil, fmt.Errorf("instances: lookup instance: %w", err)
	}
	if len(result.Objects) == 0 {
		return nil, nil
	}
	obj := result.Objects[0]
	return s.buildOverview(obj), nil
}

func (s *InstanceService) GetEntityDetail(ctx context.Context, req GetEntityDetailRequest) (*EntityDetailView, error) {
	if req.EntityID == "" {
		return nil, fmt.Errorf("instances: entity_id is required")
	}
	if s.oag == nil {
		return nil, fmt.Errorf("instances: oag client is nil")
	}
	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   oag.QueryObjectLookup,
		Target:      oag.Target{ObjectIDs: []string{req.EntityID}},
		Constraints: newAgentDefaultConstraints(req.TenantID, 1),
	})
	if err != nil {
		return nil, fmt.Errorf("instances: lookup entity detail: %w", err)
	}
	if len(result.Objects) == 0 {
		return nil, fmt.Errorf("instances: entity not found: %s", req.EntityID)
	}
	object := result.Objects[0]
	return &EntityDetailView{
		EntityType:     firstNonEmpty(req.EntityType, object.ObjectType),
		EntityID:       object.ObjectID,
		Title:          titleForObject(object),
		Subtitle:       object.ObjectType,
		LifecycleState: string(nonEmptyLifecycleState(object.LifecycleState)),
		Attributes:     attributesForObject(object),
		Provenance: []EntityProvenanceView{{
			SourceID:   "source_ontology_registry",
			SourceName: "本体实例库",
			Confidence: 1,
		}},
	}, nil
}

func (s *InstanceService) GetEntityNeighborhood(ctx context.Context, req GetEntityNeighborhoodRequest) (*EntityNeighborhoodView, error) {
	if req.EntityID == "" {
		return nil, fmt.Errorf("instances: entity_id is required")
	}
	if s.oag == nil {
		return nil, fmt.Errorf("instances: oag client is nil")
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}
	depth := req.Depth
	if depth <= 0 {
		depth = 1
	}
	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType: oag.QueryNeighborhood,
		Target:    oag.Target{ObjectIDs: []string{req.EntityID}},
		Constraints: oag.Constraints{
			TenantID:        req.TenantID,
			PermissionScope: oag.ScopeAgentDefault,
			LifecycleStates: []registry.LifecycleState{registry.LifecycleActive},
			MaxDepth:        depth,
			Limit:           limit,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("instances: lookup entity neighborhood: %w", err)
	}
	center := EntityNeighborhoodNodeView{EntityType: req.EntityType, EntityID: req.EntityID, Title: req.EntityID, LifecycleState: string(registry.LifecycleActive)}
	if len(result.Objects) > 0 {
		center = nodeViewForObject(result.Objects[0])
	}
	view := &EntityNeighborhoodView{Center: center, Nodes: []EntityNeighborhoodNodeView{center}}
	for _, object := range result.Objects {
		if object.ObjectID == req.EntityID {
			continue
		}
		view.Nodes = append(view.Nodes, nodeViewForObject(object))
	}
	for _, edge := range result.Relations {
		view.Edges = append(view.Edges, EntityNeighborhoodEdgeView{
			ID:             edge.RelationID,
			SourceID:       edge.FromObjectID,
			TargetID:       edge.ToObjectID,
			RelationType:   edge.RelationType,
			LifecycleState: string(nonEmptyLifecycleState(edge.LifecycleState)),
		})
	}
	return view, nil
}

func (s *InstanceService) GetEntityEvidence(ctx context.Context, req GetEntityEvidenceRequest) (*EntityEvidenceView, error) {
	if req.EntityID == "" {
		return nil, fmt.Errorf("instances: entity_id is required")
	}
	return &EntityEvidenceView{
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
		Items: []EntityEvidenceItemView{{
			ID:         "evidence_" + req.EntityID,
			SourceID:   "source_ontology_registry",
			SourceName: "本体实例库",
			Summary:    "实例来自本体事实查询结果",
			Confidence: 1,
		}},
	}, nil
}

func titleForObject(object oag.BusinessObjectView) string {
	for _, key := range []string{"name", "title", "label"} {
		if value, ok := object.PrimaryProps[key]; ok {
			return fmt.Sprint(value)
		}
	}
	return object.ObjectID
}

func attributesForObject(object oag.BusinessObjectView) []EntityAttributeView {
	keys := make([]string, 0, len(object.PrimaryProps))
	for name := range object.PrimaryProps {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	attributes := make([]EntityAttributeView, 0, len(keys))
	for _, name := range keys {
		value := object.PrimaryProps[name]
		attributes = append(attributes, EntityAttributeView{
			Name:           name,
			Label:          name,
			Value:          value,
			DisplayType:    displayTypeFor(value),
			LifecycleState: string(nonEmptyLifecycleState(object.LifecycleState)),
		})
	}
	return attributes
}

func displayTypeFor(value any) string {
	switch value.(type) {
	case int, int64, float32, float64:
		return "number"
	case bool:
		return "boolean"
	default:
		return "text"
	}
}

func nodeViewForObject(object oag.BusinessObjectView) EntityNeighborhoodNodeView {
	return EntityNeighborhoodNodeView{
		EntityType:     object.ObjectType,
		EntityID:       object.ObjectID,
		Title:          titleForObject(object),
		LifecycleState: string(nonEmptyLifecycleState(object.LifecycleState)),
	}
}

func nonEmptyLifecycleState(state registry.LifecycleState) registry.LifecycleState {
	if state == "" {
		return registry.LifecycleExperimental
	}
	return state
}

func (s *InstanceService) buildOverview(obj oag.BusinessObjectView) *InstanceOverview {
	model := s.snapshot.CurrentModel()
	overview := &InstanceOverview{
		ObjectID:       obj.ObjectID,
		EntityType:     obj.ObjectType,
		PrimaryProps:   obj.PrimaryProps,
		LifecycleState: obj.LifecycleState,
	}
	if model != nil {
		if def, ok := model.EntityTypes[obj.ObjectType]; ok {
			overview.Alias = def.Alias
			overview.IdentityFields = extractIdentity(obj.PrimaryProps, def.IdentityFields)
		}
	}
	if overview.LifecycleState == "" {
		overview.LifecycleState = registry.LifecycleExperimental
	}
	return overview
}
