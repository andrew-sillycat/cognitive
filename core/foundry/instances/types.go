// Package instances 实现业务版图实例视图族服务（单实例 360°、实体详情/邻域/证据、实例图谱）。
//
// 与 cognitive 原实现同源：本包**只**通过 [本体契约] Snapshot 读 L0 骨架，
// **只**通过 [事实消费] OAG business_graph_query 读 L1 事实，绝不直连 MySQL Registry。
package instances

import (
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

// InstanceOverview 单实例 360° 概览 tab — 对应 §2.3.11 概览栏。
//
// 只承载概览所需的最小集合：identity / lifecycle_state / 主属性。
// 属性、关系、痕迹、审核四个 tab 在后续迭代落地。
type InstanceOverview struct {
	ObjectID       string                  `json:"object_id"`
	EntityType     string                  `json:"entity_type"`
	Alias          string                  `json:"alias,omitempty"`
	IdentityFields map[string]any          `json:"identity_fields,omitempty"`
	PrimaryProps   map[string]any          `json:"primary_props,omitempty"`
	LifecycleState registry.LifecycleState `json:"lifecycle_state"`
}

type EntityAttributeView struct {
	Name           string `json:"name"`
	Label          string `json:"label"`
	Value          any    `json:"value"`
	DisplayType    string `json:"display_type"`
	LifecycleState string `json:"lifecycle_state"`
}

type EntityProvenanceView struct {
	SourceID   string  `json:"source_id"`
	SourceName string  `json:"source_name"`
	CapturedAt string  `json:"captured_at,omitempty"`
	Confidence float64 `json:"confidence"`
}

type GetEntityDetailRequest struct {
	TenantID   string
	EntityType string
	EntityID   string
	ContextID  string
}

type EntityDetailView struct {
	EntityType     string                 `json:"entity_type"`
	EntityID       string                 `json:"entity_id"`
	Title          string                 `json:"title"`
	Subtitle       string                 `json:"subtitle"`
	LifecycleState string                 `json:"lifecycle_state"`
	Attributes     []EntityAttributeView  `json:"attributes"`
	Provenance     []EntityProvenanceView `json:"provenance"`
	UpdatedAt      string                 `json:"updated_at,omitempty"`
}

type GetEntityNeighborhoodRequest struct {
	TenantID       string
	EntityType     string
	EntityID       string
	Depth          int
	Limit          int
	Cursor         string
	LifecycleState string
}

type EntityNeighborhoodNodeView struct {
	EntityType     string `json:"entity_type"`
	EntityID       string `json:"entity_id"`
	Title          string `json:"title"`
	LifecycleState string `json:"lifecycle_state"`
}

type EntityNeighborhoodEdgeView struct {
	ID             string `json:"id"`
	SourceID       string `json:"source_id"`
	TargetID       string `json:"target_id"`
	RelationType   string `json:"relation_type"`
	LifecycleState string `json:"lifecycle_state"`
}

type EntityNeighborhoodView struct {
	Center     EntityNeighborhoodNodeView   `json:"center"`
	Nodes      []EntityNeighborhoodNodeView `json:"nodes"`
	Edges      []EntityNeighborhoodEdgeView `json:"edges"`
	NextCursor string                       `json:"next_cursor,omitempty"`
}

type GetEntityEvidenceRequest struct {
	TenantID   string
	EntityType string
	EntityID   string
	Limit      int
	Cursor     string
}

type EntityEvidenceItemView struct {
	ID         string  `json:"id"`
	SourceID   string  `json:"source_id"`
	SourceName string  `json:"source_name"`
	Summary    string  `json:"summary"`
	Confidence float64 `json:"confidence"`
}

type EntityEvidenceView struct {
	EntityType string                   `json:"entity_type"`
	EntityID   string                   `json:"entity_id"`
	Items      []EntityEvidenceItemView `json:"items"`
	NextCursor string                   `json:"next_cursor,omitempty"`
}

// GetInstanceOverviewRequest 单实例 360° 概览请求。
//
// 实例视图入口形态（§2.3.10）规定调用方必带上下文（异常 inbox / 上下文跳转 /
// 历史 / 骨架下钻），也即 ObjectID 总是已知的。本接口不接受"用属性搜索实例"的入参。
type GetInstanceOverviewRequest struct {
	TenantID string
	ObjectID string
}

// 公共辅助：构造一个最小的 OAG 请求。
// 与 foundry/businessmap 中的同名实现同源（自 cognitive 迁入时分别拷贝）。
func newAgentDefaultConstraints(tenantID string, limit int) oag.Constraints {
	return oag.Constraints{
		TenantID:        tenantID,
		PermissionScope: oag.ScopeAgentDefault,
		LifecycleStates: []registry.LifecycleState{registry.LifecycleActive},
		Limit:           limit,
	}
}

// extractIdentity 与 foundry/businessmap 中的同名实现同源（自 cognitive 迁入时分别拷贝）。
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

// firstNonEmpty 与 foundry/businessmap 的 firstNonEmptyRaw 同源（自 cognitive 迁入时分别拷贝）：
// 不做空白裁剪，与 foundry/businessmap/business_map.go 的 firstNonEmpty（裁剪版）语义不同。
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
