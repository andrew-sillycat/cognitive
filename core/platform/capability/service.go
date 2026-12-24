package capability

import (
	"context"
	"fmt"
	"sort"

	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// PlatformCapabilityService 业务能力清单服务。
//
// 回答的是"这个平台到底能干什么"，诚实来源 = [事实消费] OAG 对外暴露的查询原语。
// 不读 model.LegacyScenarioPolicies（model_pack 当前不声明，恒空会冒充"无能力"），
// 而是把 OAG 的查询面投影成业务能力，并对运行时实测可用性，OAG 未接入即标 unprobed。
//
// 设计铁律（同平台自省族）：只读、不臆断。实测不到就 unprobed，绝不把"没探测"说成"不可用"或编造样本数。
type PlatformCapabilityService struct {
	snapshot snapshot.Provider
	oag      foundryoag.Client
}

func NewPlatformCapabilityService(snapshot snapshot.Provider, oagClient foundryoag.Client) *PlatformCapabilityService {
	return &PlatformCapabilityService{snapshot: snapshot, oag: oagClient}
}

// platformCapabilitySpec 一个 OAG 查询原语的静态契约（与运行时无关的部分）。
type platformCapabilitySpec struct {
	id       oag.QueryType
	name     string
	category PlatformCapabilityCategory
	question string
}

// Probe the actual read path, using a visible relation for evidence requests.
var oagCapabilitySpecs = []platformCapabilitySpec{
	{oag.QueryObjectLookup, "对象精确查取", PlatformCapabilityCategoryObject, "按 ID 取回指定业务对象的属性快照"},
	{oag.QueryObjectSearch, "对象检索", PlatformCapabilityCategoryObject, "按类型与关键词检索业务对象"},
	{oag.QueryRelationLookup, "关系查取", PlatformCapabilityCategoryRelation, "查取指定对象/类型的关系实例"},
	{oag.QueryNeighborhood, "邻域展开", PlatformCapabilityCategoryRelation, "从一个对象出发展开其一跳关系邻域"},
	{oag.QueryReviewQuery, "待审查询", PlatformCapabilityCategoryReview, "按质量态查取待审/已驳回对象"},
	{oag.QueryEvidenceLookup, "证据溯源", PlatformCapabilityCategoryEvidence, "按可见关系编号定位原件与出处"},
	{oag.QueryExplain, "关系解释", PlatformCapabilityCategoryExplain, "列明已审批关系及对应原件引用"},
}

func (s *PlatformCapabilityService) GetPlatformCapabilities(ctx context.Context, req GetPlatformCapabilitiesRequest) (*PlatformCapabilityListView, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("cognitive: ontology snapshot is nil")
	}

	entityTypes := sortedEntityTypeNames(model.EntityTypes)
	relationTypes := sortedRelationTypeNames(model.Relations)
	probed := s.oag != nil

	view := &PlatformCapabilityListView{
		Domain:        model.Domain,
		Version:       model.Version,
		Source:        "oag_query_surface",
		Probed:        probed,
		TotalDeclared: len(oagCapabilitySpecs),
		Capabilities:  make([]PlatformCapabilityView, 0, len(oagCapabilitySpecs)),
	}

	for _, spec := range oagCapabilitySpecs {
		cap := PlatformCapabilityView{
			ID:       string(spec.id),
			Name:     spec.name,
			Category: spec.category,
			Question: spec.question,
		}
		// grounding：对象/审查类能力服务于 EntityType；关系类服务于 RelationType。
		switch spec.category {
		case PlatformCapabilityCategoryObject, PlatformCapabilityCategoryReview:
			cap.ServesEntityTypes = entityTypes
		case PlatformCapabilityCategoryRelation, PlatformCapabilityCategoryEvidence, PlatformCapabilityCategoryExplain:
			cap.ServesRelationTypes = relationTypes
		}

		if !probed {
			cap.Status = PlatformCapabilityUnprobed
			cap.StatusReason = "OAG 未接入，无法实测可用性"
		} else {
			s.probe(ctx, req.TenantID, spec, entityTypes, relationTypes, &cap)
			if cap.Status == PlatformCapabilityAvailable {
				view.TotalAvailable++
			}
		}
		view.Capabilities = append(view.Capabilities, cap)
	}

	return view, nil
}

// probe 对单个能力发一次最小 OAG 请求，按返回结果落 Status/ProbeSampleCount。
// 只读、limit 极小，仅用于判定"通不通"，不做全量统计。
func (s *PlatformCapabilityService) probe(ctx context.Context, tenantID string, spec platformCapabilitySpec, entityTypes, relationTypes []string, cap *PlatformCapabilityView) {
	cap.ProbeMeasured = true

	target := oag.Target{}
	switch spec.category {
	case PlatformCapabilityCategoryEvidence, PlatformCapabilityCategoryExplain:
		sample, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{QueryType: oag.QueryRelationLookup, Constraints: defaultConstraints(tenantID, 1)})
		if err != nil {
			cap.Status = PlatformCapabilityError
			cap.StatusReason = err.Error()
			return
		}
		if len(sample.Relations) == 0 {
			cap.ProbeMeasured = false
			cap.Status = PlatformCapabilityUnprobed
			cap.StatusReason = "当前范围内没有可验证的关系"
			return
		}
		target.RelationIDs = []string{sample.Relations[0].RelationID}
	case PlatformCapabilityCategoryObject, PlatformCapabilityCategoryReview:
		if len(entityTypes) > 0 {
			target.EntityTypes = []string{entityTypes[0]}
		}
	case PlatformCapabilityCategoryRelation:
		// A tenant's first declared type may have no live instances.
		target.RelationTypes = relationTypes
	}

	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   spec.id,
		Target:      target,
		Constraints: defaultConstraints(tenantID, 1),
	})
	if err != nil {
		if oagErr, ok := err.(*oag.QueryError); ok && oagErr.Code == oag.ErrUnsupportedQuery {
			cap.Status = PlatformCapabilityUnsupported
			cap.StatusReason = "OAG 声明该原语但运行时未实现"
			return
		}
		cap.Status = PlatformCapabilityError
		cap.StatusReason = err.Error()
		return
	}
	cap.Status = PlatformCapabilityAvailable
	cap.ProbeSampleCount = len(result.Objects)
	if spec.category == PlatformCapabilityCategoryRelation {
		cap.ProbeSampleCount = len(result.Relations)
	}
	if spec.id == oag.QueryEvidenceLookup {
		cap.ProbeSampleCount = len(result.Evidence)
	}
	if spec.id == oag.QueryExplain {
		cap.ProbeSampleCount = len(result.Explanations)
	}
	if result.Partial && cap.ProbeSampleCount == 0 {
		cap.Status = PlatformCapabilityUnprobed
		cap.StatusReason = "查询已执行，样本缺少可用证据"
	}
}

func defaultConstraints(tenantID string, limit int) oag.Constraints {
	return oag.Constraints{
		TenantID:        tenantID,
		PermissionScope: oag.ScopeAgentDefault,
		LifecycleStates: []registry.LifecycleState{registry.LifecycleActive},
		Limit:           limit,
	}
}

func sortedEntityTypeNames(types map[string]schema.EntityTypeDef) []string {
	names := make([]string, 0, len(types))
	for name := range types {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func sortedRelationTypeNames(relations []schema.RelationDef) []string {
	seen := make(map[string]struct{}, len(relations))
	names := make([]string, 0, len(relations))
	for _, r := range relations {
		if r.Type == "" {
			continue
		}
		if _, ok := seen[r.Type]; ok {
			continue
		}
		seen[r.Type] = struct{}{}
		names = append(names, r.Type)
	}
	sort.Strings(names)
	return names
}
