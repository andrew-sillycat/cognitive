package cognitive

import (
	"context"
	"fmt"

	"dintal.io/ontology/oag"
	"dintal.io/ontology/registry"
)

// InstanceService 业务版图实例视图服务（§2.3.11 单实例 360°）。
//
// 当前阶段只实现概览 tab，对应 §2.3.11 表格的"概览"行：
//
//	identity / quality_state / 关键属性 / 健康度摘要 / 上下文回路条
//
// 健康度摘要、上下文回路条由 UI 侧拼装；服务层只回 identity / 主属性 / quality_state。
//
// 入口形态遵守 §2.3.10：调用方必带 ObjectID，服务层不接受"凭空搜实例"的入参。
type InstanceService struct {
	snapshot SnapshotProvider
	oag      OAGClient
}

func NewInstanceService(snapshot SnapshotProvider, oagClient OAGClient) *InstanceService {
	return &InstanceService{snapshot: snapshot, oag: oagClient}
}

// GetOverview 通过 OAG object_lookup 取一个实例的概览。
//
// 找不到返回 (nil, nil)，让上层决定是 404 还是回到入口引导（§2.3.10：
// 没有合法上下文时主区显示入口引导，而不是空白）。
func (s *InstanceService) GetOverview(ctx context.Context, req GetInstanceOverviewRequest) (*InstanceOverview, error) {
	if req.ObjectID == "" {
		return nil, fmt.Errorf("cognitive: object_id is required for instance overview")
	}
	if s.oag == nil {
		return nil, fmt.Errorf("cognitive: oag client is nil")
	}

	result, err := s.oag.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType:   oag.QueryObjectLookup,
		Target:      oag.Target{ObjectIDs: []string{req.ObjectID}},
		Constraints: newAgentDefaultConstraints(req.TenantID, 1),
	})
	if err != nil {
		return nil, fmt.Errorf("cognitive: lookup instance: %w", err)
	}
	if len(result.Objects) == 0 {
		return nil, nil
	}
	obj := result.Objects[0]
	return s.buildOverview(obj), nil
}

func (s *InstanceService) buildOverview(obj oag.BusinessObjectView) *InstanceOverview {
	model := s.snapshot.CurrentModel()
	overview := &InstanceOverview{
		ObjectID:     obj.ObjectID,
		EntityType:   obj.ObjectType,
		PrimaryProps: obj.PrimaryProps,
		QualityState: obj.QualityState,
	}
	if model != nil {
		if def, ok := model.EntityTypes[obj.ObjectType]; ok {
			overview.Alias = def.Alias
			overview.IdentityFields = extractIdentity(obj.PrimaryProps, def.IdentityFields)
		}
	}
	if overview.QualityState == "" {
		overview.QualityState = registry.QualityUnverified
	}
	return overview
}
