package schema

// RelationDef §6.3 关系元模型
type RelationDef struct {
	Type         string                `yaml:"type"`
	Alias        string                `yaml:"alias"`
	Description  string                `yaml:"description,omitempty"`
	SourceEntity string                `yaml:"source_entity"`
	TargetEntity string                `yaml:"target_entity"`
	Cardinality  string                `yaml:"cardinality"`
	Direction    string                `yaml:"direction,omitempty"`
	Timeline     bool                  `yaml:"timeline,omitempty"`
	Discovery    RelationDiscovery     `yaml:"discovery,omitempty"`
	Derivation   RelationDerivationDef `yaml:"derivation,omitempty"`
	Properties   []RelationPropDef     `yaml:"properties,omitempty"`
	AnswerView   *RelationAnswerView   `yaml:"answer_view,omitempty"`
}

// RelationAnswerView 关系的答案输出契约
type RelationAnswerView struct {
	Verbalize             string   `yaml:"verbalize"`                         // 模板："{target.unit_name}以{role}身份承办{source.task_name}"
	MustIncludeProperties []string `yaml:"must_include_properties,omitempty"` // 必须输出的关系属性
	RoleProperty          string   `yaml:"role_property,omitempty"`           // 哪个属性表示角色
}

type RelationDerivationDef struct {
	Mode           string `yaml:"mode"`
	SourceProperty string `yaml:"source_property,omitempty"`
	TargetProperty string `yaml:"target_property,omitempty"`
	Rule           string `yaml:"rule,omitempty"`
}

type RelationDiscovery struct {
	Mode                string  `yaml:"mode"`
	Rule                string  `yaml:"rule,omitempty"`
	ConfidenceThreshold float64 `yaml:"confidence_threshold,omitempty"`
}

type RelationPropDef struct {
	Name        string   `yaml:"name"`
	Type        string   `yaml:"type"`
	Description string   `yaml:"description,omitempty"`
	Required    bool     `yaml:"required,omitempty"`
	Enum        []string `yaml:"enum,omitempty"`
}

// LogicDef 事理元模型 — 本体里"做判断"的知识单元。
// AI-native 命名(见 principle-ai-native-design):不叫 rule;reasoning 是裁决基线,
// deterministic 是事理稳定后可结晶出的廉价子集。每条事理先声明 Intent(判断意图,一等真相),
// Expression 仅是 Intent 稳定后的确定性结晶。
type LogicDef struct {
	ID          string        `yaml:"id"`
	Name        string        `yaml:"name"`
	Description string        `yaml:"description,omitempty"`
	Intent      string        `yaml:"intent"`                 // [必填] 自然语言判断意图
	LogicType   string        `yaml:"logic_type"`             // validation/calculation/inference/risk/trigger
	Supply      SupplyDef     `yaml:"supply"`                 // 来历轴: declared/expert/learned/sourced
	Resolution  ResolutionDef `yaml:"resolution"`             // 裁决方式: reasoning(基线)/deterministic/hybrid/model/orchestrated
	Expression  string        `yaml:"expression,omitempty"`   // Intent 结晶后的确定性表达式
	ModelRef    string        `yaml:"model_ref,omitempty"`    // resolution.kind=model → ModelVersionDef
	WorkflowRef string        `yaml:"workflow_ref,omitempty"` // resolution.kind=orchestrated → 运行时 Workflow(A5 接缝)
	AppliesTo   string        `yaml:"applies_to"`
	TriggerOn   string        `yaml:"trigger_on,omitempty"`
	OnConflict  string        `yaml:"on_conflict,omitempty"`
	Anomaly     *AnomalyDef   `yaml:"anomaly,omitempty"` // logic_type=risk 时可选
	ActionRef   string        `yaml:"action_ref,omitempty"`
}

// ResolutionDef 裁决方式 — 智能是基线,确定性是结晶。
type ResolutionDef struct {
	Kind string `yaml:"kind"` // reasoning/deterministic/hybrid/model/orchestrated, 默认 reasoning
}

// AnomalyDef 异常检测专用(logic_type=risk)
type AnomalyDef struct {
	Threshold    float64 `yaml:"threshold,omitempty"`
	ThresholdAbs float64 `yaml:"threshold_abs,omitempty"`
	MinBase      float64 `yaml:"min_base,omitempty"`
	Action       string  `yaml:"action,omitempty"`
}

// Resolution.kind 常量
const (
	ResolutionReasoning     = "reasoning"     // 智能裁决: AI-native 基线
	ResolutionDeterministic = "deterministic" // 确定性裁决: 已稳定到可固化为 expression
	ResolutionHybrid        = "hybrid"        // 智能为主 + expression 兜底
	ResolutionModel         = "model"         // foundation model 裁决
	ResolutionOrchestrated  = "orchestrated"  // 多步编排裁决
)

// ActionDef §6.7 修复意图元模型
// Action 只表达本体语义下的改进意图；Skill 运行时、prompt、tool chain、model routing 归外部 runtime 管理。
type ActionDef struct {
	ID            string            `yaml:"id"`
	Name          string            `yaml:"name"`
	Alias         string            `yaml:"alias"`
	Description   string            `yaml:"description,omitempty"`
	SkillRef      SkillRefDef       `yaml:"skill_ref"`
	TargetEntity  string            `yaml:"target_entity"`
	Parameters    []ActionParamDef  `yaml:"parameters,omitempty"`
	Preconditions []string          `yaml:"preconditions,omitempty"`
	Effects       []ActionEffectDef `yaml:"effects,omitempty"`
	Governance    ActionGovernance  `yaml:"governance,omitempty"`
}

type SkillRefDef struct {
	SkillID      string   `yaml:"skill_id"`
	RuntimeOwner string   `yaml:"runtime_owner"`
	Reads        []string `yaml:"reads,omitempty"`
	Writes       []string `yaml:"writes,omitempty"`
	ClosesGaps   []string `yaml:"closes_gaps,omitempty"`
}

type ActionParamDef struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	Required bool   `yaml:"required"`
	Source   string `yaml:"source,omitempty"`
}

type ActionEffectDef struct {
	EffectType string `yaml:"effect_type"`
	Target     string `yaml:"target"`
	Expression string `yaml:"expression,omitempty"`
}

type ActionGovernance struct {
	RequiresApproval bool   `yaml:"requires_approval"`
	AuditLevel       string `yaml:"audit_level,omitempty"`
}

// EventTypeDef §6.8 事件元模型
type EventTypeDef struct {
	Name            string           `yaml:"name"`
	Alias           string           `yaml:"alias"`
	Description     string           `yaml:"description,omitempty"`
	Category        string           `yaml:"category"`
	RelatedEntities []EventEntityRef `yaml:"related_entities,omitempty"`
	Properties      []EventPropDef   `yaml:"properties,omitempty"`
	Triggers        []string         `yaml:"triggers,omitempty"`
}

type EventEntityRef struct {
	Role       string `yaml:"role"`
	EntityType string `yaml:"entity_type"`
	Required   bool   `yaml:"required"`
}

type EventPropDef struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Required    bool   `yaml:"required"`
	Description string `yaml:"description,omitempty"`
}

// InterfaceDef §6.9 接口元模型
type InterfaceDef struct {
	Name             string             `yaml:"name"`
	Alias            string             `yaml:"alias"`
	Description      string             `yaml:"description,omitempty"`
	SharedProperties []InterfacePropDef `yaml:"shared_properties,omitempty"`
	Implementations  []InterfaceImplDef `yaml:"implementations,omitempty"`
}

type InterfacePropDef struct {
	Name         string `yaml:"name"`
	Type         string `yaml:"type"`
	SemanticRole string `yaml:"semantic_role,omitempty"`
	Required     bool   `yaml:"required"`
}

type InterfaceImplDef struct {
	EntityType       string            `yaml:"entity_type"`
	PropertyBindings map[string]string `yaml:"property_bindings"`
}

// HypothesisDef §6.10 假设与验证元模型
type HypothesisDef struct {
	ID                 string `yaml:"id"`
	Statement          string `yaml:"statement"`
	Status             string `yaml:"status"`
	VerificationMethod string `yaml:"verification_method,omitempty"`
	ActionID           string `yaml:"action_id,omitempty"`
}

// ModelVersionDef §6.11 模型版本登记
// 只登记外部训练/评测平台产出的 artifact 与证据引用，不管理 API key、endpoint、retry、routing 或价格策略。
type ModelVersionDef struct {
	ID                 string                      `yaml:"id"`
	Name               string                      `yaml:"name"`
	Alias              string                      `yaml:"alias,omitempty"`
	Provider           string                      `yaml:"provider"`
	ModelType          string                      `yaml:"model_type"`
	Version            string                      `yaml:"version,omitempty"`
	ArtifactURI        string                      `yaml:"artifact_uri,omitempty"`
	ExternalPlatform   string                      `yaml:"external_platform,omitempty"`
	CapabilityProfiles []ModelCapabilityProfileDef `yaml:"capability_profiles,omitempty"`
	EvaluationEvidence []EvaluationEvidenceDef     `yaml:"evaluation_evidence,omitempty"`
	Status             string                      `yaml:"status"`
}

type ModelCapabilityProfileDef struct {
	ID           string   `yaml:"id"`
	Status       string   `yaml:"status"`
	TaskType     string   `yaml:"task_type"`
	EntityTypes  []string `yaml:"entity_types,omitempty"`
	Properties   []string `yaml:"properties,omitempty"`
	Scenarios    []string `yaml:"scenarios,omitempty"`
	EvidenceRefs []string `yaml:"evidence_refs,omitempty"`
	Confidence   float64  `yaml:"confidence,omitempty"`
	Boundary     string   `yaml:"boundary,omitempty"`
}

type EvaluationEvidenceDef struct {
	ID           string             `yaml:"id"`
	EvidenceType string             `yaml:"evidence_type"`
	Source       string             `yaml:"source"`
	Metrics      map[string]float64 `yaml:"metrics,omitempty"`
	Verdict      string             `yaml:"verdict"`
	ReportURI    string             `yaml:"report_uri,omitempty"`
}
