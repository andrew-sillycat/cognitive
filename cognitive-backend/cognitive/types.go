// Package cognitive 实现认知中心 业务版图工作台 的服务层。
//
// 业务版图承担四象中的"理"（骨架视图）和"事"（实例视图）。本包**只**通过
// [本体契约] 的 schema/Snapshot 接口读 L0 骨架，**只**通过 [事实消费] OAG
// business_graph_query 读 L1 事实，绝不直连 MySQL Registry。
//
// 与 [认知中心] §1.5 / §1.6 数据读取契约对齐：
//   - L0 EntityTypeDef / PropertyDef / RelationDef / RuleDef → 本体契约接口
//   - L1 Entity / RelationInstance                          → OAG object_lookup / object_search
package cognitive

import (
	"dintal.io/ontology/oag"
	"dintal.io/ontology/registry"
)

// BusinessObjectCard 业务对象总览卡片 — 对应 §2.3.4。
//
// 一个 EntityType 在骨架视图中的一张卡片，承载该类型在认知中心首屏的关键摘要。
// 字段全部源自 ontology Snapshot 与 OAG，没有计算上的派生表。
type BusinessObjectCard struct {
	EntityType      string `json:"entity_type"`
	Alias           string `json:"alias,omitempty"`
	NLDefinition    string `json:"natural_language_definition,omitempty"`
	Description     string `json:"description,omitempty"`
	CognitiveDomain string `json:"cognitive_domain,omitempty"`

	PropertyCount int `json:"property_count"`
	RelationCount int `json:"relation_count"`
	RuleCount     int `json:"rule_count"`

	// VerifiedInstanceCount 该 EntityType 当前可信实例数（quality_state=verified）。
	// 通过 OAG object_search 限定 entity_type 取一份样本上限的计数；
	// 上限默认为 OAG limit（最多 100），用于业务版图首屏感知规模，**不**是
	// 精确总数。架构 §2.3.4 健康度展示需要时由飞轮治理另算。
	VerifiedInstanceCount int `json:"verified_instance_count"`
}

// EntityTypeDetail 实体详情 — 对应 §2.3.5。
//
// 二级页面拍下一张 EntityType 的"理 + 事"剖面：左半边是骨架（属性 / 关系 / 规则），
// 右半边是 Top N 实例预览，给业务方做"系统存的数据对不对"的核对。
type EntityTypeDetail struct {
	BusinessObjectCard

	IdentityFields []string         `json:"identity_fields"`
	Properties     []PropertyView   `json:"properties"`
	Relations      []RelationView   `json:"relations"`
	Rules          []RuleView       `json:"rules"`
	InstancePreview []InstancePreview `json:"instance_preview"`
}

// PropertyView 属性骨架视图 — 不含覆盖率。覆盖率由飞轮统计另算，
// 避免业务版图变成实时统计页面。
type PropertyView struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Required     bool   `json:"required"`
	Description  string `json:"description,omitempty"`
	SemanticKind string `json:"semantic_kind,omitempty"`
}

// RelationView 关系骨架视图 — 一跳邻居 schema。
type RelationView struct {
	Type         string `json:"type"`
	Alias        string `json:"alias,omitempty"`
	SourceEntity string `json:"source_entity"`
	TargetEntity string `json:"target_entity"`
	Cardinality  string `json:"cardinality"`
	Direction    string `json:"direction,omitempty"`
}

// RuleView 规则骨架视图。
type RuleView struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	RuleType      string `json:"rule_type"`
	ExecutionMode string `json:"execution_mode"`
	TriggerOn     string `json:"trigger_on,omitempty"`
}

// InstancePreview 单条实例预览（Top N），仅给视觉核对用。
// 不暴露完整实例陈列 — 殊相不可枚举原则（§2.3.10）。
type InstancePreview struct {
	ObjectID     string                `json:"object_id"`
	IdentityFields map[string]any      `json:"identity_fields,omitempty"`
	QualityState registry.QualityState `json:"quality_state"`
}

// InstanceOverview 单实例 360° 概览 tab — 对应 §2.3.11 概览栏。
//
// 只承载概览所需的最小集合：identity / quality_state / 主属性。
// 属性、关系、痕迹、审核四个 tab 在后续迭代落地。
type InstanceOverview struct {
	ObjectID       string                `json:"object_id"`
	EntityType     string                `json:"entity_type"`
	Alias          string                `json:"alias,omitempty"`
	IdentityFields map[string]any        `json:"identity_fields,omitempty"`
	PrimaryProps   map[string]any        `json:"primary_props,omitempty"`
	QualityState   registry.QualityState `json:"quality_state"`
}

// ListBusinessObjectsRequest 业务对象总览的请求参数。
//
// 业务版图本身没有租户拼接 — 由调用方把 tenant 从 Claw JWT 解出来传入；
// CognitiveDomain 为空表示返回全部三个分区，前端在 UI 自己分组（§2.3.4 卡片墙）。
type ListBusinessObjectsRequest struct {
	TenantID        string
	CognitiveDomain string
}

// GetEntityTypeDetailRequest 实体详情请求。
type GetEntityTypeDetailRequest struct {
	TenantID         string
	EntityType       string
	InstancePreviewN int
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
func newAgentDefaultConstraints(tenantID string, limit int) oag.Constraints {
	return oag.Constraints{
		TenantID:        tenantID,
		PermissionScope: oag.ScopeAgentDefault,
		QualityStates:   []registry.QualityState{registry.QualityVerified},
		Limit:           limit,
	}
}
