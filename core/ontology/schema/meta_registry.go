package schema

// MetaModelDef 元模型的自描述 — 描述"一个元模型自己长什么样"。
// 这是 meta-schema 层：让系统能自省本体的结构定义，驱动 UI 呈现和 Agent 配置。
type MetaModelDef struct {
	Name        string            `json:"name"`                  // 元模型标识 (如 "entity_type", "relation", "logic")
	Alias       string            `json:"alias"`                 // 中文别名 (如 "实体类型", "关系", "事理")
	Description string            `json:"description"`           // 一句话定位
	Category    MetaModelCategory `json:"category"`              // 分类：reasoning / governance / inert
	Fields      []MetaFieldDef    `json:"fields"`                // 字段清单
	References  []MetaRefDef      `json:"references,omitempty"`  // 对其他元模型的引用关系
	Lifecycle   *MetaLifecycle    `json:"lifecycle,omitempty"`   // 生命周期定义（可选）
	Constraints []string          `json:"constraints,omitempty"` // 结构约束描述
}

// MetaModelCategory 元模型分类
// 划分依据（MM-002）：有推理价值 vs 惰性受控值。
type MetaModelCategory string

const (
	MetaCategoryReasoning  MetaModelCategory = "reasoning"  // 推理侧：进图或参与多态推理路由 — EntityType, Interface, Relation, Logic, Action, EventType
	MetaCategoryGovernance MetaModelCategory = "governance" // 治理型：假设验证、模型版本、收件核查画像、策略包
	MetaCategoryInert      MetaModelCategory = "inert"      // 惰性辅助：不进推理图、强类型值结构/纯声明/映射/门控 — StructType, Feature, StorageBinding, SourceMapping, Affordance, MaterialSpec, EvidenceNode(deprecated)
)

// MetaFieldDef 元模型中单个字段的自描述
type MetaFieldDef struct {
	Name         string   `json:"name"`                    // 字段标识
	Alias        string   `json:"alias,omitempty"`         // 中文别名
	Type         string   `json:"type"`                    // 字段类型: string/bool/int/float/enum/object/array/map
	Required     bool     `json:"required"`                // 是否必填
	Description  string   `json:"description"`             // 语义描述
	EnumValues   []string `json:"enum_values,omitempty"`   // type=enum 时的合法值
	RefTarget    string   `json:"ref_target,omitempty"`    // 引用目标元模型 (如 "entity_type")
	DefaultValue string   `json:"default_value,omitempty"` // 默认值描述
}

// MetaRefDef 元模型间引用关系
type MetaRefDef struct {
	Field       string `json:"field"`       // 本模型中的引用字段
	Target      string `json:"target"`      // 被引用的元模型 name
	Cardinality string `json:"cardinality"` // 1:1 / 1:N / N:1 / N:M
	Description string `json:"description"` // 引用语义
}

// MetaLifecycle 元模型实例的生命周期
type MetaLifecycle struct {
	States      []string `json:"states"`                // 可能的状态
	InitState   string   `json:"init_state"`            // 初始状态
	Transitions []string `json:"transitions,omitempty"` // 状态转移描述
}

// MetaModelRegistry 元模型注册表 — 存放所有元模型的自描述信息。
// 这是一个静态注册表（compile-time），不随租户数据变化。
var MetaModelRegistry = buildRegistry()

func buildRegistry() map[string]MetaModelDef {
	registry := map[string]MetaModelDef{
		"entity_type":          entityTypeMetaDef(),
		"operational_spec":     operationalSpecMetaDef(),
		"struct_type":          structTypeMetaDef(),
		"feature":              featureMetaDef(),
		"property":             propertyMetaDef(),
		"storage_binding":      storageBindingMetaDef(),
		"business_resource":    businessResourceMetaDef(),
		"relation":             relationMetaDef(),
		"logic":                logicMetaDef(),
		"policy":               policyMetaDef(),
		"action":               actionMetaDef(),
		"event_type":           eventTypeMetaDef(),
		"interface":            interfaceMetaDef(),
		"slot_profile":         slotProfileMetaDef(),
		"material_spec":        materialSpecMetaDef(),
		"hypothesis":           hypothesisMetaDef(),
		"model_version":        modelVersionMetaDef(),
		"journey":              journeyMetaDef(),
		"orchestration":        orchestrationMetaDef(),
		"resource_binding":     resourceBindingMetaDef(),
		"harness_binding":      harnessBindingMetaDef(),
		"delivery_manifest":    deliveryManifestMetaDef(),
		"source_mapping":       sourceMappingMetaDef(),
		"affordance":           affordanceMetaDef(),
		"evidence_node":        evidenceNodeMetaDef(),
		"analysis_spec":        analysisSpecMetaDef(),
		"function":             functionSpecMetaDef(),
		"evidence_type":        evidenceTypeSpecMetaDef(),
		"metric_spec":          metricSpecMetaDef(),
		"analysis_method_spec": analysisMethodSpecMetaDef(),
		"report_section_spec":  reportSectionSpecMetaDef(),
		"report_template_spec": reportTemplateSpecMetaDef(),
		"workflow":             workflowMetaDef(),
		"evaluation_suite":     evaluationSuiteMetaDef(),
	}
	return registry
}
