// Package businessmap 实现认知中心 业务版图工作台 的读模型族服务。
//
// 业务版图承担四象中的"理"（骨架视图）和"事"（实例视图）。本包**只**通过
// [本体契约] 的 schema/Snapshot 接口读 L0 骨架，**只**通过 [事实消费] OAG
// business_graph_query 读 L1 事实，绝不直连 MySQL Registry。
//
// 与 [认知中心] §1.5 / §1.6 数据读取契约对齐：
//   - L0 EntityTypeDef / PropertyDef / RelationDef / RuleDef → 本体契约接口
//   - L1 Entity / RelationInstance                          → OAG object_lookup / object_search
//
// 本文件类型与 cognitive 原 types.go 同源（自 cognitive 迁入）。
package businessmap

import (
	foundryanalysis "dintal.io/harvest/foundry/analysis"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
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

	// VerifiedInstanceCount 该 EntityType 当前可信实例数（lifecycle_state=verified）。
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

	IdentityFields  []string          `json:"identity_fields"`
	Properties      []PropertyView    `json:"properties"`
	Relations       []RelationView    `json:"relations"`
	Logic           []LogicView       `json:"logic"`
	InstancePreview []InstancePreview `json:"instance_preview"`
}

// PropertyView 属性骨架视图 — 投影属性四正交轴里 UI 关心的子集：
// type（标量类型）、supply（来历）、carrier（成事实/回钻）、shape（值形态）。
// 不含覆盖率（飞轮另算）；不含 storage/物化谱系（平台内部路由，不外泄给业务视图）。
type PropertyView struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description,omitempty"`
	Supply      string `json:"supply,omitempty"`
	Carrier     string `json:"carrier,omitempty"`
	Shape       string `json:"shape,omitempty"`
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

// LogicView 事理骨架视图 — 投影 LogicDef 里 UI 关心的子集。
// AI-native 命名：本体里"做判断"的知识单元是事理（Logic），不是 rule；
// resolution 表达裁决方式（reasoning 基线 / deterministic 结晶）。
type LogicView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Intent     string `json:"intent,omitempty"`
	LogicType  string `json:"logic_type"`
	Resolution string `json:"resolution"`
	TriggerOn  string `json:"trigger_on,omitempty"`
}

// InstancePreview 单条实例预览（Top N），仅给视觉核对用。
// 不暴露完整实例陈列 — 殊相不可枚举原则（§2.3.10）。
type InstancePreview struct {
	ObjectID       string                  `json:"object_id"`
	IdentityFields map[string]any          `json:"identity_fields,omitempty"`
	LifecycleState registry.LifecycleState `json:"lifecycle_state"`
}

type GetHomeTwinViewRequest struct {
	TenantID        string
	ModelVersion    string
	SnapshotVersion string
}

type ModelPackView struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

type HomeTwinStats struct {
	EntityTypes   int `json:"entity_types"`
	RelationTypes int `json:"relation_types"`
	Instances     int `json:"instances"`
	Relations     int `json:"relations"`
}

type HomeTwinDomainStat struct {
	Domain      string `json:"domain"`
	EntityTypes int    `json:"entity_types"`
	Instances   int    `json:"instances"`
}

type HomeTwinNode struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	Domain        string `json:"domain,omitempty"`
	SemanticRole  string `json:"semantic_role,omitempty"`
	InstanceCount int    `json:"instance_count"`
	SourceCount   int    `json:"source_count"`
	PropertyCount int    `json:"property_count"`
	RelationCount int    `json:"relation_count"`
	Quality       string `json:"quality"`
}

type HomeTwinEdge struct {
	ID            string `json:"id"`
	Source        string `json:"source"`
	Target        string `json:"target"`
	RelationType  string `json:"relation_type"`
	Label         string `json:"label,omitempty"`
	Quality       string `json:"quality,omitempty"`
	RelationCount int    `json:"relation_count"`
}

type ScenarioMetricView = foundryanalysis.ScenarioMetricView

type ScenarioGapView = foundryanalysis.ScenarioGapView

type HomeScenarioSummary struct {
	ID                   string             `json:"id"`
	Title                string             `json:"title"`
	Description          string             `json:"description"`
	RelatedEntityTypes   []string           `json:"related_entity_types"`
	RelatedRelationTypes []string           `json:"related_relation_types"`
	Metrics              ScenarioMetricView `json:"metrics"`
	Gaps                 []ScenarioGapView  `json:"gaps"`
}

type SourceCoverageView struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	ProviderType       string   `json:"provider_type,omitempty"`
	Health             string   `json:"health,omitempty"`
	CoveredEntityTypes []string `json:"covered_entity_types"`
	PrimaryFeed        *string  `json:"primary_feed"`
	EntityTypes        int      `json:"entity_types"`
	Instances          int      `json:"instances"`
}

type HomeTwinView struct {
	TenantID        string                `json:"tenant_id"`
	ModelPack       ModelPackView         `json:"model_pack"`
	SnapshotVersion string                `json:"snapshot_version"`
	Stats           HomeTwinStats         `json:"stats"`
	Domains         []HomeTwinDomainStat  `json:"domains"`
	Nodes           []HomeTwinNode        `json:"nodes"`
	Edges           []HomeTwinEdge        `json:"edges"`
	Scenarios       []HomeScenarioSummary `json:"scenarios"`
	Sources         []SourceCoverageView  `json:"sources"`
}

type ListScenariosRequest struct {
	TenantID   string
	Status     string
	TimeWindow string
	Limit      int
	Cursor     string
}

type ScenarioListView struct {
	Items      []ScenarioSummaryView `json:"items"`
	NextCursor string                `json:"next_cursor,omitempty"`
}

type ScenarioSummaryView = foundryanalysis.ScenarioSummaryView

type GetScenarioDetailRequest struct {
	TenantID   string
	ScenarioID string
	TimeWindow string
}

type ScenarioCapabilityView struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type AnalysisSummaryView = foundryanalysis.AnalysisSummaryView

type ScenarioDetailView struct {
	ID                   string                   `json:"id"`
	Title                string                   `json:"title"`
	Description          string                   `json:"description"`
	Status               string                   `json:"status"`
	RelatedEntityTypes   []string                 `json:"related_entity_types"`
	RelatedRelationTypes []string                 `json:"related_relation_types"`
	Metrics              ScenarioMetricView       `json:"metrics"`
	Gaps                 []ScenarioGapView        `json:"gaps"`
	Capabilities         []ScenarioCapabilityView `json:"capabilities"`
	Analysis             AnalysisSummaryView      `json:"analysis"`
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

// 公共辅助：构造一个最小的 OAG 请求。
// 与 foundry/instances 中的同名实现同源（自 cognitive 迁入时分别拷贝）。
func newAgentDefaultConstraints(tenantID string, limit int) oag.Constraints {
	return oag.Constraints{
		TenantID:        tenantID,
		PermissionScope: oag.ScopeAgentDefault,
		LifecycleStates: []registry.LifecycleState{registry.LifecycleActive},
		Limit:           limit,
	}
}
