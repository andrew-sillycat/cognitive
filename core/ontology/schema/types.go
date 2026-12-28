package schema

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// OntologyModel 本体顶层容器 — 一个行业领域的完整知识定义
type OntologyModel struct {
	Version           string                   `yaml:"version"`
	Domain            string                   `yaml:"domain"`
	Description       string                   `yaml:"description"`
	Source            *ModelSourceDef          `yaml:"source,omitempty"`
	Governance        *GovernanceDef           `yaml:"governance,omitempty"`
	Operational       *OperationalSpecDef      `yaml:"operational,omitempty" json:"operational,omitempty"`
	CognitiveDomains  []CognitiveDomainDef     `yaml:"cognitive_domains,omitempty"`
	StructTypes       map[string]StructTypeDef `yaml:"struct_types,omitempty" json:"struct_types,omitempty"`
	EntityTypes       map[string]EntityTypeDef `yaml:"entity_types"`
	MaterialCatalog   []MaterialSpecDef        `yaml:"material_catalog,omitempty" json:"material_catalog,omitempty"`
	SlotProfiles      []SlotProfileDef         `yaml:"slot_profiles,omitempty" json:"slot_profiles,omitempty"`
	BusinessResources []BusinessResourceDef    `yaml:"business_resources,omitempty"`
	StorageBindings   []StorageBindingDef      `yaml:"storage_bindings,omitempty"`
	Relations         []RelationDef            `yaml:"relations,omitempty"`
	Logic             []LogicDef               `yaml:"logic,omitempty"`
	PolicyPacks       []PolicyPack             `yaml:"policy_packs,omitempty"`
	Actions           []ActionDef              `yaml:"actions,omitempty"`
	EventTypes        []EventTypeDef           `yaml:"event_types,omitempty"`
	HostObjectTypes   []HostObjectTypeDef      `yaml:"host_object_types,omitempty" json:"host_object_types,omitempty"`
	LogObjectTypes    []LogObjectTypeDef       `yaml:"log_object_types,omitempty" json:"log_object_types,omitempty"`
	Interfaces        []InterfaceDef           `yaml:"interfaces,omitempty"`
	Hypotheses        []HypothesisDef          `yaml:"hypotheses,omitempty"`
	ModelVersions     []ModelVersionDef        `yaml:"model_versions,omitempty"`
	IntentHints       *IntentHintsDef          `yaml:"intent_hints,omitempty"`
	// LegacyScenarioPolicies is an input-only compatibility lane for old packs.
	// It is deliberately absent from the meta-model registry and JSON contracts.
	LegacyScenarioPolicies []LegacyScenarioPolicyDef `yaml:"capabilities,omitempty" json:"-"`
	Orchestrations         []OrchestrationDef        `yaml:"orchestrations,omitempty"` // 旧模型兼容读取，不是 Journey/Workflow 替代
	Journeys               []JourneyDef              `yaml:"journeys,omitempty"`       // 长期业务目标契约，兼容旧阶段定义
	Blueprints             []BlueprintDef            `yaml:"blueprints,omitempty" json:"blueprints,omitempty"`
	Provenance             []ProvenanceEntry         `yaml:"provenance,omitempty"`
	Dictionaries           []DictionaryDef           `yaml:"dictionaries,omitempty"` // 术语库受控编码表(每包自带一份) — 见 [本体契约/术语库整改]
	EvidenceNodes          []EvidenceNodeDef         `yaml:"evidence_nodes,omitempty"`
	Functions              []FunctionSpec            `yaml:"functions,omitempty" json:"functions,omitempty"`
	EvidenceTypes          []EvidenceTypeSpec        `yaml:"evidence_types,omitempty" json:"evidence_types,omitempty"`
	AnalysisSpecs          []AnalysisSpec            `yaml:"analysis_specs,omitempty" json:"analysis_specs,omitempty"`
	AnalysisMethods        []AnalysisMethodSpec      `yaml:"analysis_methods,omitempty" json:"analysis_methods,omitempty"`
	ReportSections         []ReportSectionSpec       `yaml:"report_sections,omitempty" json:"report_sections,omitempty"`
	ReportTemplates        []ReportTemplateSpec      `yaml:"report_templates,omitempty" json:"report_templates,omitempty"`
	Workflows              []WorkflowDefinition      `yaml:"workflows,omitempty" json:"workflows,omitempty"`
	ResourceBindings       []ResourceBinding         `yaml:"resource_bindings,omitempty" json:"resource_bindings,omitempty"`
	HarnessBindings        []HarnessBinding          `yaml:"harness_bindings,omitempty" json:"harness_bindings,omitempty"`
	DeliveryManifests      []DeliveryManifest        `yaml:"delivery_manifests,omitempty" json:"delivery_manifests,omitempty"`
	EvaluationSuites       []EvaluationSuite         `yaml:"evaluation_suites,omitempty" json:"evaluation_suites,omitempty"`
	GraphReasoning         *GraphReasoningDef        `yaml:"graph_reasoning,omitempty" json:"graph_reasoning,omitempty"`
}

// ModelSourceDef records the immutable declarative source compiled into a
// runtime ontology snapshot. Runtime services use this metadata for release
// provenance; they must not reopen the source repository to reconstruct it.
type ModelSourceDef struct {
	Kind            string             `yaml:"kind,omitempty" json:"kind,omitempty"`
	SolutionID      string             `yaml:"solution_id,omitempty" json:"solution_id,omitempty"`
	SolutionName    string             `yaml:"solution_name,omitempty" json:"solution_name,omitempty"`
	SolutionVersion string             `yaml:"solution_version,omitempty" json:"solution_version,omitempty"`
	SolutionStatus  string             `yaml:"solution_status,omitempty" json:"solution_status,omitempty"`
	ContentHash     string             `yaml:"content_hash,omitempty" json:"content_hash,omitempty"`
	DomainReleases  []DomainReleaseDef `yaml:"domain_releases,omitempty" json:"domain_releases,omitempty"`
}

// DomainReleaseDef identifies one verified DomainRelease locked by a
// Solution. Digest is the content hash verified by the solution loader.
type DomainReleaseDef struct {
	Ref      string           `yaml:"ref" json:"ref"`
	Domain   string           `yaml:"domain" json:"domain"`
	Version  string           `yaml:"version" json:"version"`
	Status   string           `yaml:"status" json:"status"`
	Contract string           `yaml:"contract" json:"contract"`
	Digest   string           `yaml:"digest" json:"digest"`
	Exports  DomainExportsDef `yaml:"exports,omitempty" json:"exports,omitempty"`
}

// DomainExportsDef is the public surface declared by a SemanticContract.
// A release may include internal assets that are intentionally absent here.
type DomainExportsDef struct {
	Objects   []string `yaml:"objects,omitempty" json:"objects,omitempty"`
	Relations []string `yaml:"relations,omitempty" json:"relations,omitempty"`
	Logic     []string `yaml:"logic,omitempty" json:"logic,omitempty"`
	Policies  []string `yaml:"policies,omitempty" json:"policies,omitempty"`
	Actions   []string `yaml:"actions,omitempty" json:"actions,omitempty"`
}

// DictionaryDef 受控编码表 — 如行政区划码、证件类型、状态码。
// 字典随模型包加载,公共字典每包各 copy 一份(平台就简,不做共享层)。
type DictionaryDef struct {
	Key     string         `yaml:"key" json:"key"`     // 标识,如 admin_division_code
	Alias   string         `yaml:"alias" json:"alias"` // 中文名,如 行政区划码
	Entries []DictEntryDef `yaml:"entries,omitempty" json:"entries,omitempty"`
}

// DictEntryDef 单条字典值。废弃 code 标 deprecated 不物理删,保留历史。
type DictEntryDef struct {
	Code    string `yaml:"code" json:"code"`                           // 110000
	Label   string `yaml:"label" json:"label"`                         // 北京市
	Meaning string `yaml:"meaning,omitempty" json:"meaning,omitempty"` // 直辖市
	State   string `yaml:"state,omitempty" json:"state,omitempty"`     // active(默认) / deprecated
}

// 字典值状态常量
const (
	DictEntryActive     = "active"     // 启用(默认)
	DictEntryDeprecated = "deprecated" // 废弃(保留历史,不物理删)
)

// ProvenanceEntry 知识追溯台账条目 — 一条 logic/action 由哪些原始材料支撑。
// 通过 ref 与 LogicDef.Supply.Descriptor["provenance_ref"] 关联（PROV-<rule_id>）。
type ProvenanceEntry struct {
	Ref          string   `yaml:"ref" json:"ref"`                                       // PROV-<rule_id>
	RuleID       string   `yaml:"rule_id" json:"rule_id"`                               // 关联的 logic/action id
	SourceFiles  []string `yaml:"source_files" json:"source_files"`                     // 印证文件（代表）
	Universality string   `yaml:"universality" json:"universality"`                     // 通用 / 单位特有
	VariantNote  string   `yaml:"variant_note,omitempty" json:"variant_note,omitempty"` // 变体/加强说明
}

// CognitiveDomainDef 认知域定义 — key 是代码标识（英文），label 是展示名（中文）。
type CognitiveDomainDef struct {
	Key   string `yaml:"key" json:"key"`
	Label string `yaml:"label" json:"label"`
}

// DomainLabel 根据 key 返回中文 label。找不到则返回 key 本身。
func (m *OntologyModel) DomainLabel(key string) string {
	for _, d := range m.CognitiveDomains {
		if d.Key == key {
			return d.Label
		}
	}
	if key == "" || key == "_unspecified" {
		return "未分类"
	}
	return key
}

// GovernanceDef 行业包治理配置 — 约束不写死代码，跟随行业包配置
type GovernanceDef struct {
	RiskTier           string                       `yaml:"risk_tier,omitempty" json:"risk_tier,omitempty"` // L1_ASSIST | L2_OPERATIONAL | L3_HIGH_RISK_DECISION
	DomainEntities     DomainEntityGovernance       `yaml:"domain_entities,omitempty" json:"domain_entities,omitempty"`
	BusinessState      BusinessStateGovernance      `yaml:"business_state"`
	RelationProperties RelationPropertiesGovernance `yaml:"relation_properties,omitempty"`
}

// BusinessStateGovernance 业务状态治理约束
type BusinessStateGovernance struct {
	MaxValues      int `yaml:"max_values"`                // 硬上限，超过则加载报错
	RecommendedMin int `yaml:"recommended_min,omitempty"` // 建议最少
	RecommendedMax int `yaml:"recommended_max,omitempty"` // 建议最多（超过警告，不阻断）
}

// DefaultBusinessStateGovernance 无配置时的默认值
func DefaultBusinessStateGovernance() BusinessStateGovernance {
	return BusinessStateGovernance{
		MaxValues:      7,
		RecommendedMin: 3,
		RecommendedMax: 5,
	}
}

// RelationPropertiesGovernance 关系属性治理约束
type RelationPropertiesGovernance struct {
	MaxProperties  int `yaml:"max_properties"`            // 硬上限，超过则加载报错
	RecommendedMax int `yaml:"recommended_max,omitempty"` // 建议最多（超过警告，不阻断）
}

// DefaultRelationPropertiesGovernance 无配置时的默认值
func DefaultRelationPropertiesGovernance() RelationPropertiesGovernance {
	return RelationPropertiesGovernance{
		MaxProperties:  8,
		RecommendedMax: 5,
	}
}

// IntentHintsDef 意图识别配置 — 从 model_pack 加载，替代硬编码
// 只描述本体语义下的候选意图和归因边界，不管理模型 provider、endpoint 或 retry。
type IntentHintsDef struct {
	OperationKeys   map[string]string `yaml:"operation_keys,omitempty"`
	SysMetaGlossary []SysMetaTermDef  `yaml:"sys_meta_glossary,omitempty"`
	ConstraintPats  []string          `yaml:"constraint_patterns,omitempty"`
	Intents         []IntentDef       `yaml:"intents,omitempty"`
	MinConfidence   float64           `yaml:"min_confidence,omitempty"`
}

// SysMetaTermDef 系统元本体术语定义 — 描述框架固有概念（实体类型、关系、数据源等）。
// 命中时走 schema meta 短路，不查 OAG 实例。
type SysMetaTermDef struct {
	Concept string   `yaml:"concept"`           // 标识：EntityTypes / Relations / BoundMappings / Properties / Capabilities
	Route   string   `yaml:"route"`             // 短路路由标识：meta.schema.entity.list 等
	Aliases []string `yaml:"aliases,omitempty"` // 用户可能使用的同义表达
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

type LegacyScenarioPolicyDef struct {
	ID           string `yaml:"id"`
	Name         string `yaml:"name"`
	Alias        string `yaml:"alias,omitempty"`
	NLDefinition string `yaml:"natural_language_definition,omitempty"`

	Activation   CapActivationDef    `yaml:"activation"`
	Participants CapParticipantsDef  `yaml:"participants"`
	ContextView  CapContextViewDef   `yaml:"context_view"`
	Actions      []CapActionContract `yaml:"action_contracts"`
	Evidence     CapEvidenceSpec     `yaml:"evidence_spec"`
	Learning     CapLearningConfig   `yaml:"learning"`
	RuleSet      *RuleSetDef         `yaml:"rule_set,omitempty"` // 业务能力内嵌规则集
}

// RuleSetDef 规则集 — 组织一组 LogicDef，内嵌于 LegacyScenarioPolicyDef。
// 规则集是业务能力的内部组织方式，不独立于 ontology 顶层。
type RuleSetDef struct {
	Version string         `yaml:"version,omitempty"` // 规则集版本
	Rules   []string       `yaml:"rules"`             // LogicDef.ID 列表
	Stages  []RuleStageDef `yaml:"stages,omitempty"`  // [可选] 分段编排：同一批规则的裁决流水线
}

// RuleStageDef 规则集内的一个裁决段 —— 流水线位次属于编排事实，不属于事理自身属性
// （同一条 Logic 在两条能力里可以站不同位次），故落在 RuleSetDef 而非 LogicDef。
type RuleStageDef struct {
	Stage int      `yaml:"stage"`          // 段序号，从 1 起
	Name  string   `yaml:"name"`           // 段名：预处理/职责绑定/主办通路/…
	Rules []string `yaml:"rules"`          // 段内 LogicDef.ID，按序裁决
	Gate  string   `yaml:"gate,omitempty"` // [可选] 段出口门：block_on_review 等
}

// EntityTypeDef 实体类型定义
type EntityTypeDef struct {
	ObjectKind     string   `yaml:"object_kind,omitempty"` // entity(默认) / domain / dict — 决定治理重量与推理行为
	Alias          string   `yaml:"alias"`
	NLDefinition   string   `yaml:"natural_language_definition"`
	Description    string   `yaml:"description"`
	IdentityFields []string `yaml:"identity_fields"`
	PrimaryDisplay string   `yaml:"primary_display,omitempty"` // 人可读主标识字段
	// Features is the canonical source vocabulary for multimodal object
	// definitions. Loaders normalize it into Properties for compatibility with
	// existing runtime consumers.
	Features         map[string]FeatureDef  `yaml:"features,omitempty"`
	Properties       map[string]PropertyDef `yaml:"properties,omitempty"`
	PropertyGroups   []PropertyGroupDef     `yaml:"property_groups,omitempty" json:"property_groups,omitempty"`
	BoundMappings    []SourceMappingDef     `yaml:"bound_mappings,omitempty"`
	Storage          StorageDef             `yaml:"storage"`
	ConflictStrategy string                 `yaml:"conflict_strategy"`
	Affordances      []AffordanceDef        `yaml:"affordances,omitempty"`
	CognitiveRules   []CognitiveRuleDef     `yaml:"cognitive_rules,omitempty"`
	IntentVisibility string                 `yaml:"intent_visibility,omitempty"`
	CognitiveDomain  string                 `yaml:"cognitive_domain,omitempty"`
	States           EntityStatesDef        `yaml:"states,omitempty"`
	LifecycleState   string                 `yaml:"lifecycle_state,omitempty"` // 类型级成熟度: experimental/active/deprecated（实例级 lifecycle 在 registry，二者同名不同层）
	AnswerView       *AnswerViewDef         `yaml:"answer_view,omitempty"`
	ObjectViews      []ObjectViewDef        `yaml:"object_views,omitempty"`
	Projections      []ProjectionDef        `yaml:"projections,omitempty"`
}

// NormalizeObjectFeatures merges the new features vocabulary into the legacy
// runtime property map. Defining the same key in both vocabularies is rejected
// because there is no deterministic source of truth.
func (e *EntityTypeDef) NormalizeObjectFeatures() error {
	for name := range e.Features {
		if _, duplicate := e.Properties[name]; duplicate {
			return fmt.Errorf("feature %q is declared in both features and properties", name)
		}
	}
	// Build a fresh map so normalizing a copied EntityTypeDef cannot mutate the
	// source definition through a shared map header. It also makes the merge
	// atomic: a vocabulary conflict never leaves Properties partially updated.
	merged := make(map[string]PropertyDef, len(e.Properties)+len(e.Features))
	for name, property := range e.Properties {
		merged[name] = property
	}
	for name, feature := range e.Features {
		merged[name] = feature
	}
	e.Properties = merged
	// Features is a source-level alias. Clearing it prevents duplicate output
	// when a normalized runtime snapshot is serialized again.
	e.Features = nil
	return nil
}

// ObjectKind 常量 — 统一对象底座的行为分档（MM-002）。
const (
	ObjectKindEntity = "entity" // 业务对象：完整实例治理（默认）
	ObjectKindDomain = "domain" // 领域/类目：进图、可推理、受控治理
	ObjectKindDict   = "dict"   // 惰性受控值：纯枚举校验，不进推理图
)

// EntityType lifecycle_state 常量 — 类型成熟度（管类型可见性/可依赖/可供业务能力）。
// 注意：与 registry 包的实例级 LifecycleState 同名不同层——本字段描述 EntityType 类型成熟度，
// registry.LifecycleState 描述单个 Entity 实例的生命周期。
const (
	EntityLifecycleExperimental = "experimental" // 试验中，可能变化（默认）
	EntityLifecycleActive       = "active"       // 正式可用，稳定
	EntityLifecycleDeprecated   = "deprecated"   // 已废弃
)

// NormalizeLifecycleState 归一类型级 lifecycle_state。
// 空或非法值一律归 experimental（最保守默认：未声明的类型视为未成熟，不伪造成熟度）。
func (e *EntityTypeDef) NormalizeLifecycleState() {
	switch e.LifecycleState {
	case EntityLifecycleActive, EntityLifecycleDeprecated, EntityLifecycleExperimental:
		// 合法值保留
	default:
		e.LifecycleState = EntityLifecycleExperimental
	}
}

// AnswerViewDef 答案输出契约 — 声明该对象在问答结果中如何被人看懂。
// 引擎做确定性翻译，LLM 只负责组织语言。
type AnswerViewDef struct {
	TitleField       string   `yaml:"title_field"`                  // 作为标题的字段 key
	SubtitleFields   []string `yaml:"subtitle_fields,omitempty"`    // 副标题字段列表
	TimeField        string   `yaml:"time_field,omitempty"`         // 时间字段（排序用）
	SortDefault      string   `yaml:"sort_default,omitempty"`       // 默认排序（如 "submitted_at asc"）
	MustInclude      []string `yaml:"must_include"`                 // 必须出现在答案中的字段
	IncludeIfPresent []string `yaml:"include_if_present,omitempty"` // 有值就包含，没值就省略
	HighlightOn      []string `yaml:"highlight_on,omitempty"`       // 什么条件需要高亮（状态值或表达式）
	EvidenceFields   []string `yaml:"evidence_fields,omitempty"`    // 溯源字段，不进正文，留给证据区
}

// EntityStatesDef 业务状态枚举声明 — 业务人员在本体建模时定义对象可经历的状态。
type EntityStatesDef struct {
	Values  []string `yaml:"values"`
	Default string   `yaml:"default"`
}

// IntentVisibility 常量 — 控制 Entity 是否进入不同入口的意图候选。
const (
	IntentVisibilityPrimary    = "primary"
	IntentVisibilityOperator   = "operator"
	IntentVisibilitySupporting = "supporting"
	IntentVisibilityInternal   = "internal"
)

// CognitiveDomain 不再硬编码枚举。
// 合法值由行业包 manifest.cognitive_domains 声明，loader 做闭合校验。
// 以下常量仅用于测试和迁移兼容，新代码不应引用。

// PropertyDef 属性定义
type PropertyDef struct {
	Type             string          `yaml:"type" json:"type"`
	StructRef        string          `yaml:"struct_ref,omitempty" json:"struct_ref,omitempty"`                 // type=struct/struct[] 时引用的 StructTypeDef
	TermRef          string          `yaml:"term_ref,omitempty" json:"term_ref,omitempty"`                     // 纯语义弱引用源域 SourceTerm（管释义/同义词/贯标追溯，不驱动校验）
	ValueTypeRef     string          `yaml:"value_type_ref,omitempty" json:"value_type_ref,omitempty"`         // Retired(A+): 仅作退役字段显式报错检测，禁止业务使用
	ValueTypeVersion string          `yaml:"value_type_version,omitempty" json:"value_type_version,omitempty"` // Retired(A+): 仅作退役字段显式报错检测，禁止业务使用
	retiredVTKey     bool            `yaml:"-" json:"-"`
	Required         bool            `yaml:"required" json:"required,omitempty"`
	Description      string          `yaml:"description"`        // Deprecated: 迁移到 Semantic.Description，保留兼容读取
	DisplayLabel     string          `yaml:"display_label"`      // Deprecated: 迁移到 Semantic.Alias，保留兼容读取
	Scope            string          `yaml:"scope,omitempty"`    // instance(默认)/type — 实例级值 vs 类型级知识
	Semantic         *SemanticDef    `yaml:"semantic,omitempty"` // 语义身份（描述/AI用途/别名）
	Supply           SupplyDef       `yaml:"supply"`             // 来历轴: declared/sourced/derived/relational/stateful/none
	TruthPolicy      *TruthPolicyDef `yaml:"truth_policy,omitempty" json:"truth_policy,omitempty"`
	Carrier          string          `yaml:"carrier,omitempty"`    // inline=进语义层是事实; ref=只回钻
	Shape            string          `yaml:"shape,omitempty"`      // point/windowed/series_ref/object_ref
	AssetMeta        *AssetMetaDef   `yaml:"asset_meta,omitempty"` // type=asset_set 时必填
	Searchable       bool            `yaml:"searchable,omitempty"`
	Filterable       bool            `yaml:"filterable,omitempty"`
	Sortable         bool            `yaml:"sortable,omitempty"`
	Vectorized       bool            `yaml:"vectorized,omitempty"`
	VectorIndex      string          `yaml:"vector_index,omitempty"`
	SemanticRole     string          `yaml:"semantic_role,omitempty"` // 检索语义角色: lexical/embedding/lexical+embedding/none，收敛 Searchable/Vectorized 零散开关（见 [本体契约·语义检索与混合召回]）
	Validation       *ValidationDef  `yaml:"validation,omitempty"`
	Modality         string          `yaml:"modality,omitempty"`
	Cardinality      string          `yaml:"cardinality,omitempty"`
	Temporality      TemporalityDef  `yaml:"temporality,omitempty"`
	BindingRef       string          `yaml:"binding_ref,omitempty"`
	Projections      []ProjectionDef `yaml:"projections,omitempty"`
}

// FeatureDef is the federated-object name for PropertyDef. The alias keeps
// existing model packs and consumers source compatible while properties evolve
// from inline scalar fields into modality-aware features.
type FeatureDef = PropertyDef

const (
	ModalityStructured = "structured"
	ModalityText       = "text"
	ModalityImage      = "image"
	ModalityAudio      = "audio"
	ModalityVideo      = "video"
	ModalityTimeSeries = "timeseries"
	ModalityVector     = "vector"

	CardinalityOne      = "one"
	CardinalityOptional = "optional"
	CardinalityMany     = "many"

	CarrierInline = "inline"
	CarrierRef    = "ref"
	CarrierQuery  = "query"

	TemporalStatic      = "static"
	TemporalCurrent     = "current"
	TemporalValidTime   = "valid_time"
	TemporalBitemporal  = "bitemporal"
	TemporalEventStream = "event_stream"

	ProjectionGraph      = "graph"
	ProjectionSearch     = "search"
	ProjectionTimeSeries = "timeseries"
	ProjectionObject     = "object"
	ProjectionVector     = "vector"

	ProjectionNone                = "none"
	ProjectionIdentity            = "identity"
	ProjectionIdentityAndRelation = "identity_and_relation"
	ProjectionSummary             = "summary"
	ProjectionFullFact            = "full_fact"

	ConsistencyStrong   = "strong"
	ConsistencySnapshot = "snapshot"
	ConsistencyEventual = "eventual"
)

// HasRetiredValueType 判断属性是否携带了已下线的 value_type_ref / value_type_version 字段（含空串或 null 键）。
func (p PropertyDef) HasRetiredValueType() bool {
	return p.retiredVTKey || strings.TrimSpace(p.ValueTypeRef) != "" || strings.TrimSpace(p.ValueTypeVersion) != ""
}

func (p *PropertyDef) UnmarshalYAML(node *yaml.Node) error {
	type rawPropertyDef PropertyDef
	var raw rawPropertyDef
	if err := node.Decode(&raw); err != nil {
		return err
	}
	*p = PropertyDef(raw)
	p.retiredVTKey = yamlNodeHasRetiredValueTypeKey(node)
	return nil
}

func (p *PropertyDef) UnmarshalJSON(data []byte) error {
	type rawPropertyDef PropertyDef
	var raw rawPropertyDef
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*p = PropertyDef(raw)
	p.retiredVTKey = jsonBytesHasRetiredValueTypeKey(data)
	return nil
}

// TemporalityDef describes how a feature changes without prescribing its
// physical store. Mode is static/current/valid_time/bitemporal/event_stream.
type TemporalityDef struct {
	Mode            string `yaml:"mode,omitempty" json:"mode,omitempty"`
	ValidTimeField  string `yaml:"valid_time_field,omitempty" json:"valid_time_field,omitempty"`
	RecordedAtField string `yaml:"recorded_at_field,omitempty" json:"recorded_at_field,omitempty"`
}

// ProjectionDef declares a rebuildable consumer projection. Mode is
// none/identity/identity_and_relation/summary/full_fact for graph targets.
type ProjectionDef struct {
	Target string   `yaml:"target" json:"target"`
	Mode   string   `yaml:"mode,omitempty" json:"mode,omitempty"`
	Fields []string `yaml:"fields,omitempty" json:"fields,omitempty"`
	Index  string   `yaml:"index,omitempty" json:"index,omitempty"`
}

// ObjectViewDef declares a bounded composition of features for a use case.
type ObjectViewDef struct {
	Name         string   `yaml:"name" json:"name"`
	Features     []string `yaml:"features" json:"features"`
	Audience     string   `yaml:"audience,omitempty" json:"audience,omitempty"`
	Completeness string   `yaml:"completeness,omitempty" json:"completeness,omitempty"`
	Description  string   `yaml:"description,omitempty" json:"description,omitempty"`
}

// StorageBindingDef is deployment-neutral routing metadata. Connector secrets
// and endpoints live outside the ontology; this contract only names them.
type StorageBindingDef struct {
	Ref          string            `yaml:"ref" json:"ref"`
	EntityType   string            `yaml:"entity_type" json:"entity_type"`
	Feature      string            `yaml:"feature" json:"feature"`
	ConnectorRef string            `yaml:"connector_ref" json:"connector_ref"`
	Locator      map[string]string `yaml:"locator,omitempty" json:"locator,omitempty"`
	Freshness    string            `yaml:"freshness,omitempty" json:"freshness,omitempty"`
	Consistency  string            `yaml:"consistency,omitempty" json:"consistency,omitempty"`
	Capabilities []string          `yaml:"capabilities,omitempty" json:"capabilities,omitempty"`
}

// ValidateDeploymentNeutral rejects runtime connection details from ontology
// content. Endpoints and credentials belong to the connector registry or a
// secret manager; StorageBindingDef contains only logical routing metadata.
func (b StorageBindingDef) ValidateDeploymentNeutral() error {
	if strings.Contains(b.ConnectorRef, "://") {
		return fmt.Errorf("connector_ref must be a logical name, not an endpoint URI")
	}
	for key := range b.Locator {
		normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(key, "-", "_"), ".", "_"))
		switch normalized {
		case "endpoint", "endpoint_url", "url", "host", "hostname", "dsn",
			"user", "username", "password", "passwd", "token", "access_token",
			"secret", "api_key", "apikey", "access_key", "secret_key",
			"credential", "credentials":
			return fmt.Errorf("locator key %q contains runtime endpoint or credential material", key)
		}
		for _, component := range strings.Split(normalized, "_") {
			switch component {
			case "endpoint", "url", "host", "hostname", "dsn", "user", "username",
				"password", "passwd", "token", "secret", "credential", "credentials":
				return fmt.Errorf("locator key %q contains runtime endpoint or credential material", key)
			}
		}
	}
	return nil
}

// StorageBindingCatalog is versioned independently from business semantics.
// OntologyModel.StorageBindings is the resolved snapshot embedded for runtime
// convenience; authoring systems should manage this catalog separately.
type StorageBindingCatalog struct {
	Version     string              `yaml:"version" json:"version"`
	Environment string              `yaml:"environment,omitempty" json:"environment,omitempty"`
	Bindings    []StorageBindingDef `yaml:"storage_bindings" json:"storage_bindings"`
}

// NormalizeFederatedFeature fills semantic defaults only. It does not invent a
// binding: legacy bound_mappings remain the source adapter until migrated.
func (p *PropertyDef) NormalizeFederatedFeature() {
	if p.Modality == "" {
		switch {
		case p.Type == "asset_set" && p.AssetMeta != nil:
			switch p.AssetMeta.MediaType {
			case AssetMediaImage:
				p.Modality = ModalityImage
			case AssetMediaAudioVideo:
				p.Modality = ModalityVideo
			default:
				p.Modality = ModalityText
			}
		case p.Shape == "series_ref":
			p.Modality = ModalityTimeSeries
		case p.HasEmbedding() && p.Carrier == CarrierRef:
			p.Modality = ModalityVector
		default:
			p.Modality = ModalityStructured
		}
	}
	if p.Cardinality == "" {
		if p.Type == "asset_set" {
			p.Cardinality = CardinalityMany
		} else if p.Required {
			p.Cardinality = CardinalityOne
		} else {
			p.Cardinality = CardinalityOptional
		}
	}
	if p.Carrier == "" {
		if p.Shape == "series_ref" || p.Shape == "object_ref" || p.Type == "asset_set" {
			p.Carrier = CarrierRef
		} else {
			p.Carrier = CarrierInline
		}
	}
	if p.Temporality.Mode == "" {
		if p.Shape == "series_ref" {
			p.Temporality.Mode = TemporalValidTime
		} else {
			p.Temporality.Mode = TemporalCurrent
		}
	}
}

// semantic_role 常量 — 属性在检索中扮演的角色（声明侧，引擎据此派生索引）。
const (
	SemanticRoleNone      = "none"      // 不参与检索，纯业务字段（默认）
	SemanticRoleLexical   = "lexical"   // 词法信号：精确/同义词命中 → L0 关键词索引（AC 自动机）
	SemanticRoleEmbedding = "embedding" // 语义信号：向量相似度召回 → L2 向量索引
)

// HasLexical 该属性是否参与 L0 词法检索（含组合声明）。
func (p PropertyDef) HasLexical() bool {
	return roleContains(p.SemanticRole, SemanticRoleLexical)
}

// HasEmbedding 该属性是否参与 L2 语义检索（含组合声明）。
func (p PropertyDef) HasEmbedding() bool {
	return roleContains(p.SemanticRole, SemanticRoleEmbedding)
}

// NormalizeSemanticRole 把零散的旧检索开关（Vectorized/Searchable）归一到 semantic_role，
// 向后兼容旧 pack（不强制迁移）。已显式声明 semantic_role 的以声明为准。
//   - Vectorized=true  → 含 embedding
//   - Searchable=true   → 含 lexical
//
// 归一后回写 Searchable/Vectorized 保持与 semantic_role 一致，供既有消费方（projection 等）继续读。
func (p *PropertyDef) NormalizeSemanticRole() {
	hasLex := roleContains(p.SemanticRole, SemanticRoleLexical) || p.Searchable
	hasEmb := roleContains(p.SemanticRole, SemanticRoleEmbedding) || p.Vectorized

	switch {
	case hasLex && hasEmb:
		p.SemanticRole = SemanticRoleLexical + "+" + SemanticRoleEmbedding
	case hasLex:
		p.SemanticRole = SemanticRoleLexical
	case hasEmb:
		p.SemanticRole = SemanticRoleEmbedding
	default:
		p.SemanticRole = SemanticRoleNone
	}
	// 回写旧开关，保持一致（既有 projection.oag 读 Vectorized/VectorIndex）
	p.Searchable = hasLex
	p.Vectorized = hasEmb
}

// roleContains 判断 semantic_role 声明（可能是 "lexical+embedding" 组合）是否含某角色。
func roleContains(role, want string) bool {
	if role == "" {
		return false
	}
	for _, part := range strings.Split(role, "+") {
		if strings.TrimSpace(part) == want {
			return true
		}
	}
	return false
}

// scope 常量
const (
	ScopeInstance = "instance" // 每个实例有独立值（默认）
	ScopeType     = "type"     // 对该类型所有实例通用的知识
)

// SemanticDef 语义身份 — 供 OAG 查询路由和认知中心展示
type SemanticDef struct {
	Description     string   `yaml:"description"`                // [必填] 业务描述 — 这条认知在业务中代表什么（术语库释义复用此字段）
	AIUsage         string   `yaml:"ai_usage,omitempty"`         // [可选] AI 用途 — Agent 拿这条认知做什么判断
	Alias           string   `yaml:"alias"`                      // [必填] 中文别名
	Aliases         []string `yaml:"aliases,omitempty"`          // [可选] 同义词/别名列表 — Intent Mapping 消费（术语库同义词复用此字段）
	EmbeddingCached bool     `yaml:"embedding_cached,omitempty"` // [系统字段] 是否已缓存 embedding

	// ── 术语库(Glossary)增强字段 ── 见 [本体契约/术语库整改]
	Usage          string `yaml:"usage,omitempty"`           // [可选] 口径/坑/边界（markdown）— "用这个词要注意什么"
	NormalizeState string `yaml:"normalize_state,omitempty"` // [可选] 归一状态: active(默认) / pending_merge(别名挂多候选标准词,待归一)
	Category       string `yaml:"category,omitempty"`        // [可选] 术语分类节点 key — Phase 1 自由字符串,后续接统一分类骨架
}

// 术语归一状态常量
const (
	NormalizeStateActive       = "active"        // 已归一(默认)
	NormalizeStatePendingMerge = "pending_merge" // 待归一: 一个别名挂多个候选标准词
)

// NormalizeSemanticState 归一 normalize_state。空或非法值一律归 active。
func (s *SemanticDef) NormalizeSemanticState() {
	switch s.NormalizeState {
	case NormalizeStateActive, NormalizeStatePendingMerge:
		// 合法值保留
	default:
		s.NormalizeState = NormalizeStateActive
	}
}

// AssetMetaDef 文件资产集合的结构定义 — type=asset_set 时必填
type AssetMetaDef struct {
	MediaType     string              `yaml:"media_type"`           // image/document/audio_video
	SubProperties []AssetSubPropDef   `yaml:"sub_properties"`       // 子属性定义（至少1项）
	Convention    *AssetConventionDef `yaml:"convention,omitempty"` // 存储约定
	Pipeline      *AssetPipelineDef   `yaml:"pipeline,omitempty"`   // 预处理管线配置
}

// AssetSubPropDef 资产集合的子属性（对应一个 tag/槽位）
type AssetSubPropDef struct {
	Key         string `yaml:"key"`                   // 子属性标识（如 front, contract），同时是文件名前缀
	Label       string `yaml:"label"`                 // 中文标签
	Description string `yaml:"description,omitempty"` // 说明
	Required    bool   `yaml:"required,omitempty"`    // 是否必填
}

// AssetConventionDef 存储路径约定
type AssetConventionDef struct {
	PathPattern     string   `yaml:"path_pattern,omitempty"`      // 如 /{source}/{entity_type}/{instance_id}/{key}/
	FilePattern     string   `yaml:"file_pattern,omitempty"`      // 如 {key}.{ext}，伴随描述文件为 {key}.txt
	MaxFilesPerKey  int      `yaml:"max_files_per_key,omitempty"` // 每子属性上限，默认 1
	MaxFileSize     string   `yaml:"max_file_size,omitempty"`     // 如 20MB
	AcceptedFormats []string `yaml:"accepted_formats,omitempty"`  // 如 [jpg, png, webp]
}

// AssetPipelineDef 预处理管线引用
type AssetPipelineDef struct {
	Template string               `yaml:"template"`           // 管线模板标识（image_default/document_default/av_default）
	Params   map[string]string    `yaml:"params,omitempty"`   // 可覆盖参数
	Schedule *PipelineScheduleDef `yaml:"schedule,omitempty"` // 调度配置
}

// PipelineScheduleDef 管线调度
type PipelineScheduleDef struct {
	Trigger     string `yaml:"trigger"`               // event/cron/manual
	CronExpr    string `yaml:"cron_expr,omitempty"`   // trigger=cron 时
	Concurrency int    `yaml:"concurrency,omitempty"` // 并发上限，默认 5
	Timeout     string `yaml:"timeout,omitempty"`     // 单文件超时，默认 30min
}

// AssetMediaType 常量
const (
	AssetMediaImage      = "image"
	AssetMediaDocument   = "document"
	AssetMediaAudioVideo = "audio_video"
)

// PipelineTrigger 常量
const (
	PipelineTriggerEvent  = "event"
	PipelineTriggerCron   = "cron"
	PipelineTriggerManual = "manual"
)

// SupplyDef 来历轴 — 值/事理由谁供给,本质是变更权威。
type SupplyDef struct {
	Kind       string             `yaml:"kind"`                 // property: declared/sourced/derived/relational/stateful/none; logic: declared/expert/learned/sourced
	Descriptor map[string]string  `yaml:"descriptor,omitempty"` // 按 kind 取一支: declared_value/source_ref/function_ref(旧 logic_ref)/relates_to/state_machine_ref 或 expert 归属字段
	Schedule   *SupplyScheduleDef `yaml:"schedule,omitempty"`   // [P2] 调度声明 — 仅 kind=sourced 时有效
}

// SupplyScheduleDef 供给调度声明 — "多久刷一次"的业务期望
type SupplyScheduleDef struct {
	Frequency string `yaml:"frequency"`           // realtime/5min/15min/hourly/6h/daily/weekly
	SyncMode  string `yaml:"sync_mode,omitempty"` // incremental/full — 仅 shape=point 时有效
}

// SupplyFrequency 常量
const (
	FreqRealtime = "realtime"
	Freq5Min     = "5min"
	Freq15Min    = "15min"
	FreqHourly   = "hourly"
	Freq6H       = "6h"
	FreqDaily    = "daily"
	FreqWeekly   = "weekly"
)

// SyncMode 常量
const (
	SyncIncremental = "incremental"
	SyncFull        = "full"
)

// supply.kind 常量(property 侧)
const (
	SupplyDeclared   = "declared"   // 值写死 pack, 无上游供给者(主力)
	SupplySourced    = "sourced"    // 由供给者(人/系统)供给, descriptor.source_ref → SourceMapping
	SupplyDerived    = "derived"    // 引擎按 FunctionSpec 计算, descriptor.function_ref；旧包可暂用 logic_ref
	SupplyRelational = "relational" // 投影自他对象, descriptor.relates_to
	SupplyStateful   = "stateful"   // 状态机随事件转移, descriptor.state_machine_ref
	SupplyNone       = "none"       // 已识别但来历未接的缺口
)

// supply.kind 常量(logic 侧) — expert/learned 是事理特有, declared/sourced 与 property 共享
const (
	SupplyExpert  = "expert"  // 具名专家口述 SOP, 复用 SourceMapping expert 归属字段
	SupplyLearned = "learned" // 飞轮学出, 先过 review 才可信
)

// SourceMappingDef 供给者元模型 — property.supply.descriptor.source_ref 指向它。
// 把专家经验与 data API 统一成同一类对象。住在 EntityType.bound_mappings[] 里。
type SourceMappingDef struct {
	Key            string                     `yaml:"key" json:"key"`                                             // [必填] 供给者标识
	BindsEntity    string                     `yaml:"binds_entity" json:"binds_entity"`                           // [必填] 绑定到恰好一个实体(单对象约束 I1/I2)
	Descriptor     map[string]string          `yaml:"descriptor,omitempty" json:"descriptor,omitempty"`           // 数据源描述符
	FieldMap       map[string]string          `yaml:"field_map,omitempty" json:"field_map,omitempty"`             // 兼容存量扁平映射：源字段 → 本实体顶层属性 key
	TargetBindings map[string]FieldBindingDef `yaml:"target_bindings,omitempty" json:"target_bindings,omitempty"` // 目标属性树同构映射：目标属性 key → 单列或 Struct 子树绑定
	FieldProofs    map[string]FieldProofDef   `yaml:"field_proofs,omitempty" json:"field_proofs,omitempty"`       // 证面要素三级证明力映射(direct_proof/clue_only/artifact_metadata)
	IdentityMap    map[string]string          `yaml:"identity_map,omitempty" json:"identity_map,omitempty"`       // 用哪些源字段认领本实体实例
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

// StorageDef 存储路由定义
type StorageDef struct {
	Primary     string `yaml:"primary"`
	Attachments string `yaml:"attachments"`
}
