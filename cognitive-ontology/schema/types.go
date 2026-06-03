package schema

// OntologyModel 本体顶层容器 — 一个行业领域的完整知识定义
type OntologyModel struct {
	Version       string                   `yaml:"version"`
	Domain        string                   `yaml:"domain"`
	Description   string                   `yaml:"description"`
	EntityTypes   map[string]EntityTypeDef `yaml:"entity_types"`
	Relations     []RelationDef            `yaml:"relations,omitempty"`
	Logic         []LogicDef               `yaml:"logic,omitempty"`
	Actions       []ActionDef              `yaml:"actions,omitempty"`
	EventTypes    []EventTypeDef           `yaml:"event_types,omitempty"`
	Interfaces    []InterfaceDef           `yaml:"interfaces,omitempty"`
	Hypotheses    []HypothesisDef          `yaml:"hypotheses,omitempty"`
	ModelVersions []ModelVersionDef        `yaml:"model_versions,omitempty"`
	IntentHints   *IntentHintsDef          `yaml:"intent_hints,omitempty"`
	Capabilities  []CapabilityDef          `yaml:"capabilities,omitempty"`
}

// IntentHintsDef 意图识别配置 — 从 model_pack 加载，替代硬编码
// 只描述本体语义下的候选意图和归因边界，不管理模型 provider、endpoint 或 retry。
type IntentHintsDef struct {
	OperationKeys  map[string]string `yaml:"operation_keys,omitempty"`
	ConstraintPats []string          `yaml:"constraint_patterns,omitempty"`
	Intents        []IntentDef       `yaml:"intents,omitempty"`
	MinConfidence  float64           `yaml:"min_confidence,omitempty"`
}

type IntentDef struct {
	Name            string   `yaml:"name"`
	Description     string   `yaml:"description,omitempty"`
	EntityTypes     []string `yaml:"entity_types,omitempty"`
	Keywords        []string `yaml:"keywords,omitempty"`
	Operations      []string `yaml:"operations,omitempty"`
	GapOnFailure    string   `yaml:"gap_on_failure,omitempty"`
	SignalOnFailure string   `yaml:"signal_on_failure,omitempty"`
}

type CapabilityDef struct {
	ID    string `yaml:"id"`
	Name  string `yaml:"name"`
	Alias string `yaml:"alias,omitempty"`
}

// EntityTypeDef 实体类型定义
type EntityTypeDef struct {
	Alias            string                 `yaml:"alias"`
	NLDefinition     string                 `yaml:"natural_language_definition"`
	Description      string                 `yaml:"description"`
	IdentityFields   []string               `yaml:"identity_fields"`
	Properties       map[string]PropertyDef `yaml:"properties"`
	BoundSources     []SourceBindingDef     `yaml:"bound_sources,omitempty"`
	Storage          StorageDef             `yaml:"storage"`
	ConflictStrategy string                 `yaml:"conflict_strategy"`
	Affordances      []AffordanceDef        `yaml:"affordances,omitempty"`
	CognitiveRules   []CognitiveRuleDef     `yaml:"cognitive_rules,omitempty"`
	IntentVisibility string                 `yaml:"intent_visibility,omitempty"`
	CognitiveDomain  string                 `yaml:"cognitive_domain,omitempty"`
}

// IntentVisibility 常量 — 控制 Entity 是否进入不同入口的意图候选。
const (
	IntentVisibilityPrimary    = "primary"
	IntentVisibilityOperator   = "operator"
	IntentVisibilitySupporting = "supporting"
	IntentVisibilityInternal   = "internal"
)

// CognitiveDomain 常量 — EntityType 在认知中心业务版图骨架视图的分区归属。
// 单值字段，是版图分区、角色视角和治理路由的唯一事实来源；
// 顶层分区只是 UI 投影，不是本体节点、父子层级或关系边。
const (
	CognitiveDomainManagementArchitecture = "management_architecture" // 管理架构：组织/角色/制度/政策
	CognitiveDomainBusinessOperation      = "business_operation"      // 业务运营：业务对象/事件/流程/产物
	CognitiveDomainSharedFoundation       = "shared_foundation"       // 共用基础：跨域字典/标准/通用引用
)

// PropertyDef 属性定义
type PropertyDef struct {
	Type         string         `yaml:"type"`
	Required     bool           `yaml:"required"`
	Description  string         `yaml:"description"`
	DisplayLabel string         `yaml:"display_label"`
	Supply       SupplyDef      `yaml:"supply"`            // 来历轴: declared/sourced/derived/relational/stateful/none
	Carrier      string         `yaml:"carrier,omitempty"` // inline=进语义层是事实; ref=只回钻
	Shape        string         `yaml:"shape,omitempty"`   // point/windowed/series_ref/object_ref
	Searchable   bool           `yaml:"searchable,omitempty"`
	Filterable   bool           `yaml:"filterable,omitempty"`
	Sortable     bool           `yaml:"sortable,omitempty"`
	Vectorized   bool           `yaml:"vectorized,omitempty"`
	VectorIndex  string         `yaml:"vector_index,omitempty"`
	Validation   *ValidationDef `yaml:"validation,omitempty"`
}

// SupplyDef 来历轴 — 值/事理由谁供给,本质是变更权威。
type SupplyDef struct {
	Kind       string            `yaml:"kind"`                 // property: declared/sourced/derived/relational/stateful/none; logic: declared/expert/learned/sourced
	Descriptor map[string]string `yaml:"descriptor,omitempty"` // 按 kind 取一支,一律是指针/值: declared_value/source_ref/logic_ref/relates_to/state_machine_ref 或 expert 归属字段
}

// supply.kind 常量(property 侧)
const (
	SupplyDeclared   = "declared"   // 值写死 pack, 无上游供给者(主力)
	SupplySourced    = "sourced"    // 由供给者(人/系统)供给, descriptor.source_ref → SourceBinding
	SupplyDerived    = "derived"    // 引擎按一等事理计算, descriptor.logic_ref → LogicDef
	SupplyRelational = "relational" // 投影自他对象, descriptor.relates_to
	SupplyStateful   = "stateful"   // 状态机随事件转移, descriptor.state_machine_ref
	SupplyNone       = "none"       // 已识别但来历未接的缺口
)

// supply.kind 常量(logic 侧) — expert/learned 是事理特有, declared/sourced 与 property 共享
const (
	SupplyExpert  = "expert"  // 具名专家口述 SOP, 复用 SourceBinding expert 归属字段
	SupplyLearned = "learned" // 飞轮学出, 先过 review 才可信
)

// SourceBindingDef 供给者元模型 — property.supply.descriptor.source_ref 指向它。
// 把专家经验与 data API 统一成同一类对象。住在 EntityType.bound_sources[] 里。
type SourceBindingDef struct {
	Key          string            `yaml:"key" json:"key"`                     // [必填] 供给者标识
	ProviderType string            `yaml:"provider_type" json:"provider_type"` // system/expert
	BindsEntity  string            `yaml:"binds_entity" json:"binds_entity"`   // [必填] 绑定到恰好一个实体(单对象约束 I1/I2)
	Descriptor   map[string]string `yaml:"descriptor,omitempty" json:"descriptor,omitempty"`
	FieldMap     map[string]string `yaml:"field_map,omitempty" json:"field_map,omitempty"`       // 源字段 → 本实体属性 key(不得跨实体)
	IdentityMap  map[string]string `yaml:"identity_map,omitempty" json:"identity_map,omitempty"` // 用哪些源字段认领本实体实例
}

// provider_type 常量
const (
	ProviderSystem = "system" // 系统源: connector_ref 接运行时 Connector
	ProviderExpert = "expert" // 专家源: 值即经验, 来历是人
)

// ValidationDef 校验规则
type ValidationDef struct {
	Min        *float64 `yaml:"min,omitempty"`
	Max        *float64 `yaml:"max,omitempty"`
	Pattern    string   `yaml:"pattern,omitempty"`
	Enum       []string `yaml:"enum,omitempty"`
	Plasticity string   `yaml:"plasticity,omitempty"`
}

// Plasticity 常量 — 控制 Agent 对规则的可挑战程度
const (
	PlasticityRigid   = "rigid"   // 不可变更（法规、安全）
	PlasticityFirm    = "firm"    // 需人工审批方可变更
	PlasticityElastic = "elastic" // Agent 可提议，自动审批
)

// StorageDef 存储路由定义
type StorageDef struct {
	Primary     string `yaml:"primary"`
	Attachments string `yaml:"attachments"`
}
