package schema

// OntologyModel 本体顶层容器 — 一个行业领域的完整知识定义
type OntologyModel struct {
	Version       string                   `yaml:"version"`
	Domain        string                   `yaml:"domain"`
	Description   string                   `yaml:"description"`
	EntityTypes   map[string]EntityTypeDef `yaml:"entity_types"`
	Relations     []RelationDef            `yaml:"relations,omitempty"`
	Rules         []RuleDef                `yaml:"rules,omitempty"`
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
	Alias            string                  `yaml:"alias"`
	NLDefinition     string                  `yaml:"natural_language_definition"`
	Description      string                  `yaml:"description"`
	IdentityFields   []string                `yaml:"identity_fields"`
	Properties       map[string]PropertyDef  `yaml:"properties"`
	Sources          []SourceDef             `yaml:"sources"`
	Freshness        map[string]FreshnessDef `yaml:"freshness"`
	Storage          StorageDef              `yaml:"storage"`
	ConflictStrategy string                  `yaml:"conflict_strategy"`
	Affordances      []AffordanceDef         `yaml:"affordances,omitempty"`
	CognitiveRules   []CognitiveRuleDef      `yaml:"cognitive_rules,omitempty"`
	IntentVisibility string                  `yaml:"intent_visibility,omitempty"`
}

// IntentVisibility 常量 — 控制 Entity 是否进入不同入口的意图候选。
const (
	IntentVisibilityPrimary    = "primary"
	IntentVisibilityOperator   = "operator"
	IntentVisibilitySupporting = "supporting"
	IntentVisibilityInternal   = "internal"
)

// PropertyDef 属性定义
type PropertyDef struct {
	Type         string         `yaml:"type"`
	Required     bool           `yaml:"required"`
	Description  string         `yaml:"description"`
	DisplayLabel string         `yaml:"display_label"`
	SemanticKind string         `yaml:"semantic_kind"`
	Searchable   bool           `yaml:"searchable,omitempty"`
	Filterable   bool           `yaml:"filterable,omitempty"`
	Sortable     bool           `yaml:"sortable,omitempty"`
	Vectorized   bool           `yaml:"vectorized,omitempty"`
	VectorIndex  string         `yaml:"vector_index,omitempty"`
	Validation   *ValidationDef `yaml:"validation,omitempty"`
}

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

// SourceDef 数据来源定义
type SourceDef struct {
	Type     string         `yaml:"type"`
	Pipeline string         `yaml:"pipeline"`
	Config   map[string]any `yaml:"config"`
}

// FreshnessDef 新鲜度定义
type FreshnessDef struct {
	Interval string `yaml:"interval"`
	Priority string `yaml:"priority"`
}

// StorageDef 存储路由定义
type StorageDef struct {
	Primary     string `yaml:"primary"`
	Attachments string `yaml:"attachments"`
}
