package schema

import (
	"encoding/json"
	"strings"

	"gopkg.in/yaml.v3"
)

// RelationDef §6.3 关系元模型
type RelationDef struct {
	Type          string                `yaml:"type"`
	Alias         string                `yaml:"alias"`
	Description   string                `yaml:"description,omitempty"`
	LinkKind      string                `yaml:"link_kind,omitempty" json:"link_kind,omitempty"`       // domain_fact(默认) | derived_clue(纯规则派生风险线索边)
	SourceEntity  string                `yaml:"source_entity,omitempty"`                              // 单一 EntityType 或多态 InterfaceDef 名
	SourceTypes   []string              `yaml:"source_types,omitempty" json:"source_types,omitempty"` // 受控联合起点类型（与 SourceEntity 二选一）
	TargetEntity  string                `yaml:"target_entity,omitempty"`                              // 单一 EntityType 或多态 InterfaceDef 名
	TargetTypes   []string              `yaml:"target_types,omitempty" json:"target_types,omitempty"` // 受控联合终点类型（与 TargetEntity 二选一）
	Cardinality   string                `yaml:"cardinality"`
	Direction     string                `yaml:"direction,omitempty"`
	ForwardLabel  string                `yaml:"forward_label,omitempty" json:"forward_label,omitempty"`
	ReverseLabel  string                `yaml:"reverse_label,omitempty" json:"reverse_label,omitempty"`
	ForwardAPI    string                `yaml:"forward_api,omitempty" json:"forward_api,omitempty"`
	ReverseAPI    string                `yaml:"reverse_api,omitempty" json:"reverse_api,omitempty"`
	Mapping       *RelationMappingDef   `yaml:"mapping,omitempty" json:"mapping,omitempty"`
	Timeline      bool                  `yaml:"timeline,omitempty"`
	IdentityProps []string              `yaml:"identity_props,omitempty" json:"identity_props,omitempty"` // 同对主体间区分多条同类型边的业务属性（如 period / role / contract_no）
	TruthPolicy   *TruthPolicyDef       `yaml:"truth_policy,omitempty" json:"truth_policy,omitempty"`
	Discovery     RelationDiscovery     `yaml:"discovery,omitempty"`
	Derivation    RelationDerivationDef `yaml:"derivation,omitempty"`
	Properties    []RelationPropDef     `yaml:"properties,omitempty"`
	AnswerView    *RelationAnswerView   `yaml:"answer_view,omitempty"`
	Projections   []ProjectionDef       `yaml:"projections,omitempty"`
}

// RelationMappingDef describes how to identify the two ends of a relation.
// It carries logical identifiers only. Saving a definition never ingests edges.
type RelationMappingDef struct {
	Mode         string `yaml:"mode" json:"mode"` // manual | api | join_table | foreign_key | backing_object | direct (legacy)
	Dataset      string `yaml:"dataset,omitempty" json:"dataset,omitempty"`
	SourceField  string `yaml:"source_field,omitempty" json:"source_field,omitempty"`
	TargetField  string `yaml:"target_field,omitempty" json:"target_field,omitempty"`
	BridgeEntity string `yaml:"bridge_entity,omitempty" json:"bridge_entity,omitempty"`
	SourceLink   string `yaml:"source_link,omitempty" json:"source_link,omitempty"`
	TargetLink   string `yaml:"target_link,omitempty" json:"target_link,omitempty"`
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
	StructRef   string   `yaml:"struct_ref,omitempty" json:"struct_ref,omitempty"`
	Description string   `yaml:"description,omitempty"`
	Required    bool     `yaml:"required,omitempty"`
	Enum        []string `yaml:"enum,omitempty"`
}

// LogicDef 事理元模型 — 本体里"做判断"的知识单元。
// AI-native 命名(见 principle-ai-native-design):不叫 rule;reasoning 是裁决基线,
// deterministic 是事理稳定后可结晶出的廉价子集。每条事理先声明 Intent(判断意图,一等真相),
// Expression 仅是 Intent 稳定后的确定性结晶。
type LogicDef struct {
	ID             string        `yaml:"id"`
	Name           string        `yaml:"name"`
	Version        string        `yaml:"version,omitempty"`
	Status         string        `yaml:"status,omitempty"`
	Description    string        `yaml:"description,omitempty"`
	Intent         string        `yaml:"intent"`                   // [必填] 自然语言判断意图 — 一等真相
	LogicType      string        `yaml:"logic_type"`               // validation/calculation/inference/risk/trigger/constraint
	Supply         SupplyDef     `yaml:"supply"`                   // 来历轴: declared/expert/learned/sourced
	Resolution     ResolutionDef `yaml:"resolution"`               // 裁决方式: reasoning(基线)/deterministic/hybrid/model/orchestrated
	Implementation string        `yaml:"implementation,omitempty"` // expression/decision_table/pipeline/sort 等实现形态
	Expression     string        `yaml:"expression,omitempty"`     // Intent 结晶后的确定性表达式
	ModelRef       string        `yaml:"model_ref,omitempty"`      // resolution.kind=model → ModelVersionDef
	WorkflowRef    string        `yaml:"workflow_ref,omitempty"`   // resolution.kind=orchestrated → 运行时 Workflow(A5 接缝)
	AppliesTo      string        `yaml:"applies_to"`               // 宿主对象类型;logic_type=constraint 可空(按 scope/governs 生效)
	TriggerOn      string        `yaml:"trigger_on,omitempty"`
	OnConflict     string        `yaml:"on_conflict,omitempty"`
	Anomaly        *AnomalyDef   `yaml:"anomaly,omitempty"` // logic_type=risk 时可选
	ActionRef      string        `yaml:"action_ref,omitempty"`

	// ── 以下为 PLM 评审采纳的治理增强字段 ──

	Scope     *LogicScopeDef     `yaml:"scope,omitempty"`     // 适用边界: domain/unit_ref/scenario
	Inputs    []LogicPortDef     `yaml:"inputs,omitempty"`    // Logic Function 的类型化输入契约
	Output    *LogicPortDef      `yaml:"output,omitempty"`    // Logic Function 的类型化返回契约
	Reads     []string           `yaml:"reads,omitempty"`     // 读取声明: EntityType.Property 或 RelationType
	Writes    []string           `yaml:"writes,omitempty"`    // 写入声明: EntityType.Property 或 RelationType
	Condition *LogicConditionDef `yaml:"condition,omitempty"` // [可选] 结晶态条件 — 仅 deterministic/hybrid 时有意义
	Priority  int                `yaml:"priority,omitempty"`  // 冲突裁决优先级, 0=未设置
	Strength  string             `yaml:"strength,omitempty"`  // hard/firm/soft/advisory
	Evidence  *LogicEvidenceDef  `yaml:"evidence,omitempty"`  // 单条事理证据要求
	Trace     *LogicTraceDef     `yaml:"trace,omitempty"`     // 运行留痕声明

	// ── 负向下界与召回态触发 —— reasoning 型事理的语义完整性依赖这一组 ──
	// Strength/OnConflict 是正向约束(多硬、冲突时怎么办);Prohibitions 是负向约束
	// (即使命中也不许这样推)。reasoning 缺了它等于空壳智能裁决 —— 对位
	// deterministic 缺 expression。

	Prohibitions  []string           `yaml:"prohibitions,omitempty"`   // 禁止推理:命中也不许走的推理路径
	Boundaries    []string           `yaml:"boundaries,omitempty"`     // 边界与反例:不该命中的典型形态
	ReviewWhen    []string           `yaml:"review_when,omitempty"`    // 本条自身证据不足→转人工(区别于 on_conflict 的规则间冲突)
	ExclusiveWith []string           `yaml:"exclusive_with,omitempty"` // 互斥事理 ID:同一裁决轮内不得同时成立
	Retrieval     *LogicRetrievalDef `yaml:"retrieval,omitempty"`      // 召回态触发:第五种 trigger mode

	// ── 治理语义 —— 原 PolicyDef 的 applies_to/有效期/审批要求并入 Logic,Policy 不再是独立原语 ──

	Governs        []string `yaml:"governs,omitempty"`         // 受本条约束的 Action/Journey ID;Guard 据此收集适用事理
	EffectiveFrom  string   `yaml:"effective_from,omitempty"`  // 生效起点(ISO 8601),空=随发布生效
	EffectiveUntil string   `yaml:"effective_until,omitempty"` // 失效时点(ISO 8601),空=长期有效
	ApproverRole   string   `yaml:"approver_role,omitempty"`   // strength=firm 时可审批覆盖本条的角色
}

// LogicType 常量。calculation 已弃用:纯计算归 FunctionSpec,Logic 只做判断。
const (
	LogicTypeValidation  = "validation"
	LogicTypeCalculation = "calculation" // Deprecated: 迁移到 FunctionSpec
	LogicTypeInference   = "inference"
	LogicTypeRisk        = "risk"
	LogicTypeTrigger     = "trigger"
	LogicTypeConstraint  = "constraint" // 治理约束:原 Policy 条款的落点
)

// LogicRetrievalDef 召回态触发声明 —— reasoning 型事理的真实"触发"不是事件,是被 RAG 召回。
// TriggerOn 只有事件语义且是单 string,装不下召回线索,故独立成结构。
type LogicRetrievalDef struct {
	AlwaysRecall    bool     `yaml:"always_recall,omitempty"`    // 无条件进入候选集(全局治理/兜底类)
	SurfaceCues     []string `yaml:"surface_cues,omitempty"`     // 字面线索:命中即召回,弱信号不定论
	SemanticQueries []string `yaml:"semantic_queries,omitempty"` // 语义检索式
}

// LogicPortDef is a typed Logic Function input or output. Object references
// use their published KOS object id as Type; arrays use the "type[]" form.
type LogicPortDef struct {
	Name        string `yaml:"name" json:"name"`
	Type        string `yaml:"type,omitempty" json:"type,omitempty"`
	Unit        string `yaml:"unit,omitempty" json:"unit,omitempty"`
	Required    bool   `yaml:"required,omitempty" json:"required"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// PolicyPack 是一组治理 Logic 的发布分组,不是语义原语。约束条款本身是
// logic_type=constraint 的 LogicDef;Pack 只负责命名、版本和成员清单。
type PolicyPack struct {
	ID        string   `yaml:"id" json:"id"`
	Name      string   `yaml:"name" json:"name"`
	Version   string   `yaml:"version,omitempty" json:"version,omitempty"`
	Status    string   `yaml:"status,omitempty" json:"status,omitempty"`
	Domain    string   `yaml:"domain,omitempty" json:"domain,omitempty"`
	LogicRefs []string `yaml:"logic_refs,omitempty" json:"logic_refs,omitempty"`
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

// ── LogicDef 治理增强辅助结构 ──

// LogicScopeDef 事理适用边界 — 控制规则在哪些域/单位/场景下生效。
type LogicScopeDef struct {
	Domain   string `yaml:"domain,omitempty"`   // 认知域 key
	UnitRef  string `yaml:"unit_ref,omitempty"` // Unit 实例 ID（不硬编码中文名）
	Scenario string `yaml:"scenario,omitempty"` // 场景标识
}

// LogicConditionDef 事理结晶态条件 — 只在 resolution.kind=deterministic/hybrid 时有意义。
// Intent 是一等真相；condition 是 Intent 稳定后可自动评估的结晶产物。
type LogicConditionDef struct {
	All []LogicPredicateDef `yaml:"all,omitempty"` // 全部满足
	Any []LogicPredicateDef `yaml:"any,omitempty"` // 任一满足
	Not []LogicPredicateDef `yaml:"not,omitempty"` // 全部不满足
}

// LogicPredicateDef 单条谓词
type LogicPredicateDef struct {
	Fact     string      `yaml:"fact"`            // EntityType.Property 或 RelationType
	Operator string      `yaml:"operator"`        // contains_any/equals/gt/lt/has_explicit_calendar_date/...
	Value    interface{} `yaml:"value,omitempty"` // 比较值（string/[]string/number/bool）
}

// LogicEvidenceDef 单条事理证据要求
type LogicEvidenceDef struct {
	Required           bool     `yaml:"required"`                       // 命中后是否必须产出证据
	SourceSpanRequired bool     `yaml:"source_span_required,omitempty"` // 是否必须有原文片段
	Fields             []string `yaml:"fields,omitempty"`               // 证据来源字段
}

// LogicTraceDef 事理运行留痕声明
type LogicTraceDef struct {
	EmitEvent        string `yaml:"emit_event,omitempty"`         // 命中后发射的事件类型（如 rule_matched）
	ExposeToTimeline bool   `yaml:"expose_to_timeline,omitempty"` // 是否进入对象 timeline
}

// Strength 常量 — 控制事理的约束刚性
const (
	StrengthHard     = "hard"     // 不可突破（法规/流程底线）
	StrengthFirm     = "firm"     // 默认遵守，人工审批可覆盖
	StrengthSoft     = "soft"     // 建议遵守，可被更高优先级规则覆盖
	StrengthAdvisory = "advisory" // 仅作为模型建议或人工参考
)

// OnConflict 常量
const (
	ConflictHigherPriorityWins = "higher_priority_wins"
	ConflictMergeOutputs       = "merge_outputs"
	ConflictRequireHumanReview = "require_human_review"
	ConflictBlockOutput        = "block_output"
	// ConflictPreferMoreSpecificScope 作用域更窄者胜 —— 同一判断在租户/单位级有特化版本时,
	// 特化版本压过通用版本。补齐 UX 规范已在用但 schema 缺失的取值。
	ConflictPreferMoreSpecificScope = "prefer_more_specific_scope"
)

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
	ID               string                     `yaml:"id"`
	Name             string                     `yaml:"name"`
	Version          string                     `yaml:"version,omitempty"`
	Status           string                     `yaml:"status,omitempty"`
	Domain           string                     `yaml:"domain,omitempty"`
	Alias            string                     `yaml:"alias"`
	Description      string                     `yaml:"description,omitempty"`
	SkillRef         SkillRefDef                `yaml:"skill_ref"`
	TargetEntity     string                     `yaml:"target_entity"`
	Parameters       []ActionParamDef           `yaml:"parameters,omitempty"`
	Preconditions    []string                   `yaml:"preconditions,omitempty"`
	Effects          []ActionEffectDef          `yaml:"effects,omitempty"`
	StateTransitions []ActionStateTransitionDef `yaml:"state_transitions,omitempty"`
	Governance       ActionGovernance           `yaml:"governance,omitempty"`
	Instruction      string                     `yaml:"instruction,omitempty"` // [可选] llm block 的 markdown 方法论正文 — 执行态由 dsl2skill 渲进 skill 指令
	IO               *ActionIODef               `yaml:"io,omitempty"`          // block I/O 契约 — 供编排串接（output→input）；nil 表示非编排 block

	// ── Action—Logic 关系（改造一期）──
	// 显式声明该动作执行时必须应用哪些校验、计算和决策规则。
	// 区分不同阶段（pre/during/post），支持影响分析和运行时组装。
	AppliedLogics []AppliedLogicRef `yaml:"applied_logics,omitempty"`

	// ── Action—Event 关系（改造一期）──
	// 显式声明该动作执行后产生哪些事件，支持事件驱动编排和影响分析。
	ProducedEvents []ProducedEventRef `yaml:"produced_events,omitempty"`
}

// ActionIODef block 的输入/输出契约 + 执行定性 — 仿 Palantir AIP block。
// 编排引擎据此串接（前一 block 的 output_schema 喂下一 block 的 input_schema），
// 并据 eval_kind 决定是否允许 LLM（防幻觉的结构闸）。
type ActionIODef struct {
	Input    *ActionIOPort `yaml:"input,omitempty"`  // 吃什么
	Output   *ActionIOPort `yaml:"output,omitempty"` // 吐什么
	EvalKind string        `yaml:"eval_kind,omitempty"`
}

// ActionIOPort 一个 I/O 端口的类型声明（轻量命名引用 + 运行时 duck-typing，不引入完整 JSON Schema）。
type ActionIOPort struct {
	Type      string `yaml:"type,omitempty"`       // object/array/string（默认 object）
	SchemaRef string `yaml:"schema_ref,omitempty"` // pack 内类型命名引用
}

// eval_kind 常量 — block 执行定性，决定是否允许 LLM。
const (
	ActionEvalDeterministic = "deterministic" // 确定性（规则/统计）— 引擎拒绝注入 LLM（默认）
	ActionEvalLLM           = "llm"           // 归因判断 — 仅此类允许 LLM，且上下文隔离
	ActionEvalValidate      = "validate"      // 输出校验（schema/证据）— 确定性，不碰 LLM
)

// NormalizeEvalKind 归一 eval_kind。空或非法值一律归 deterministic（最保守：
// 漏标的 block 不许碰 LLM，防止幻觉从未声明的步骤泄漏进来）。
func (io *ActionIODef) NormalizeEvalKind() {
	if io == nil {
		return
	}
	switch io.EvalKind {
	case ActionEvalLLM, ActionEvalValidate, ActionEvalDeterministic:
		// 合法值保留
	default:
		io.EvalKind = ActionEvalDeterministic
	}
}

// IsLLM 该 block 是否被显式声明为 LLM 执行（唯一允许碰 LLM 的定性）。
func (a ActionDef) IsLLM() bool {
	return a.IO != nil && a.IO.EvalKind == ActionEvalLLM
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

// ActionStateTransitionDef is an explicit modeling declaration, not an
// execution grant. Runtime preconditions and effects remain authoritative.
type ActionStateTransitionDef struct {
	ObjectType string `yaml:"object_type" json:"object_type"`
	Property   string `yaml:"property" json:"property"`
	From       string `yaml:"from" json:"from"`
	To         string `yaml:"to" json:"to"`
}

type ActionGovernance struct {
	RequiresApproval  bool     `yaml:"requires_approval"`
	AuditLevel        string   `yaml:"audit_level,omitempty"`
	AllowedActorKinds []string `yaml:"allowed_actor_kinds,omitempty" json:"allowed_actor_kinds,omitempty"` // deterministic_pipeline | agent | human（高风险裁决仅允许 ["human"]）
}

// AppliedLogicRef 动作引用规则的声明 — Action 执行时应用的 Logic。
// 区分不同执行阶段，支持影响分析和运行时规则组装。
type AppliedLogicRef struct {
	LogicID  string `yaml:"logic_id"`          // 引用 LogicDef.ID
	Stage    string `yaml:"stage"`             // pre_validation/execution/post_validation
	Purpose  string `yaml:"purpose,omitempty"` // 人类可读的用途说明
	Required bool   `yaml:"required"`          // 是否必须通过（false 表示可降级）
}

// Logic 应用阶段常量 — Action 在不同执行阶段应用不同类型的 Logic。
const (
	LogicStagePreValidation  = "pre_validation"  // 执行前校验（前置条件）
	LogicStageExecution      = "execution"       // 执行中计算/决策
	LogicStagePostValidation = "post_validation" // 执行后验证（效果校验）
)

// ProducedEventRef 动作产生事件的声明 — Action 执行后产生的 Event。
// 支持条件化产生（成功/失败/总是），用于事件驱动编排和影响分析。
type ProducedEventRef struct {
	EventType string `yaml:"event_type"`          // 引用 EventTypeDef.Name
	Condition string `yaml:"condition,omitempty"` // always/on_success/on_failure（默认 always）
	Purpose   string `yaml:"purpose,omitempty"`   // 人类可读说明
}

// Event 产生条件常量
const (
	EventConditionAlways    = "always"     // 无条件产生（默认）
	EventConditionOnSuccess = "on_success" // 成功时产生
	EventConditionOnFailure = "on_failure" // 失败时产生
)

// EventTypeDef §6.8 事件元模型
type EventTypeDef struct {
	Name            string           `yaml:"name"`
	Alias           string           `yaml:"alias"`
	Description     string           `yaml:"description,omitempty"`
	Category        string           `yaml:"category"`
	RelatedEntities []EventEntityRef `yaml:"related_entities,omitempty"`
	Properties      []EventPropDef   `yaml:"properties,omitempty"`
	Triggers        []string         `yaml:"triggers,omitempty"` // 保留向后兼容，但新设计优先用 Producers

	// ── Action—Event 关系（改造一期）──
	// Producers 由加载器从所有 ActionDef.ProducedEvents 自动推导，无需手写。
	// 显式声明哪些 Action 产生此事件，支持反向查询和影响分析。
	Producers []EventProducerRef `yaml:"producers,omitempty"`
}

// EventProducerRef 事件生产者声明 — 由加载器自动从 ActionDef.ProducedEvents 推导。
type EventProducerRef struct {
	ActionID  string `yaml:"action_id"`           // 产生此事件的 Action.ID
	Condition string `yaml:"condition,omitempty"` // always/on_success/on_failure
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
	Name             string         `yaml:"name" json:"name"`
	Type             string         `yaml:"type" json:"type"`
	StructRef        string         `yaml:"struct_ref,omitempty" json:"struct_ref,omitempty"`
	TermRef          string         `yaml:"term_ref,omitempty" json:"term_ref,omitempty"`
	Validation       *ValidationDef `yaml:"validation,omitempty" json:"validation,omitempty"`
	ValueTypeRef     string         `yaml:"value_type_ref,omitempty" json:"value_type_ref,omitempty"`         // Retired(A+)
	ValueTypeVersion string         `yaml:"value_type_version,omitempty" json:"value_type_version,omitempty"` // Retired(A+)
	retiredVTKey     bool           `yaml:"-" json:"-"`
	SemanticRole     string         `yaml:"semantic_role,omitempty" json:"semantic_role,omitempty"`
	Required         bool           `yaml:"required" json:"required,omitempty"`
}

func (p InterfacePropDef) HasRetiredValueType() bool {
	return p.retiredVTKey || strings.TrimSpace(p.ValueTypeRef) != "" || strings.TrimSpace(p.ValueTypeVersion) != ""
}

func (p *InterfacePropDef) UnmarshalYAML(node *yaml.Node) error {
	type rawInterfaceProp InterfacePropDef
	var raw rawInterfaceProp
	if err := node.Decode(&raw); err != nil {
		return err
	}
	*p = InterfacePropDef(raw)
	p.retiredVTKey = yamlNodeHasRetiredValueTypeKey(node)
	return nil
}

func (p *InterfacePropDef) UnmarshalJSON(data []byte) error {
	type rawInterfaceProp InterfacePropDef
	var raw rawInterfaceProp
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*p = InterfacePropDef(raw)
	p.retiredVTKey = jsonBytesHasRetiredValueTypeKey(data)
	return nil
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

// EvidenceNodeDef 原文证据节点类型（Deprecated）。
// Deprecated: 严禁将原件切片（Chunk/BBox）物化为商业本体图一等推理节点（会导致 5,000+ 假节点物化爆炸）。
// 收件文件生命周期统一归作业空间 DocumentArtifact，原件页码/坐标框/原文回读统一使用内嵌 SourceAnchor Struct。
type EvidenceNodeDef struct {
	ID          string `yaml:"id" json:"id"`
	Name        string `yaml:"name" json:"name"`
	Alias       string `yaml:"alias,omitempty" json:"alias,omitempty"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	ContentType string `yaml:"content_type" json:"content_type"` // text | table | title | image_desc
}
