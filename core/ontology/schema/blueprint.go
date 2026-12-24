package schema

// 业务蓝图（Blueprints）设计态元模型 — 面向人类业务专家与实施顾问的三层权责画布契约。
//
// 架构边界（见 05-本体/14-业务蓝图驱动本体注入与供数对账规格.md 与 13-Journey退役与业务状态迁移.md）：
//  1. BlueprintDef 与 JourneyDef 完全解耦，不复用、不生成旧 JourneyDef；
//  2. 画布以「阶段 ×（人类岗位 · Agent 数智员工 · 系统底数与规则托底）」表达业务权责与交接；
//  3. 编译期仅将蓝图实际消费的对象、属性、承载关系、作业材料契约（MaterialSpec）、
//     受控行动（Maker ≠ Checker）与确定性规则注入共享草稿，未消费物理表零注入；
//  4. 四源供数缺口（DataGap）允许保存草稿，但在发布预检（Precheck / Publish）中刚性阻断。

const (
	BlueprintLaneHuman  = "human"
	BlueprintLaneAgent  = "agent"
	BlueprintLaneSystem = "system"
)

const (
	// 人类岗位泳道活动种类
	BlueprintActHumanEntry      = "entry"      // 经办建档/录入
	BlueprintActHumanAdjudicate = "adjudicate" // 冲突裁决与事实认定（Maker）
	BlueprintActHumanGate       = "gate"       // 独立复核/终审门禁（◆ Gate, Checker ≠ Maker）

	// Agent 数智员工泳道活动种类（物理禁止直写正式账本或代批门禁）
	BlueprintActAgentExtract = "extract_proposal" // 解析原件产出候选《待核实单》（ChangeProposal）
	BlueprintActAgentAssist  = "assist_readonly"  // 同阶段只读筛查与辅助参考

	// 系统底数与规则托底槽芯片种类（无连线托底，不画垂直函数调用线）
	BlueprintActSystemSync = "sync_ledger" // 自动同步外部台账消费列
	BlueprintActSystemRule = "guard_rule"  // 自动执行确定性公式与红线守卫
	BlueprintActSystemSeal = "seal_commit" // 门禁放行后自动封签落账与留痕
)

const (
	// 面向人的权责流转连线种类（仅连接 human 与 agent 泳道，禁止连入 system 托底槽）
	BlueprintEdgeFlow     = "flow"     // 阶段主干推进
	BlueprintEdgeProposal = "proposal" // 🤖 -> 👤 候选《待核实单》交接
	BlueprintEdgeBranch   = "branch"   // 条件分流（如 LTV > 70% vs LTV <= 70%）
	BlueprintEdgeReturn   = "return"   // ◆ 门禁未通过虚线退回前序人类阶段（含 max_returns）
)

const (
	BlueprintAnchorMatter  = "matter"  // 同一主体可同时在办多笔业务（事项主实体 + 关联主体）
	BlueprintAnchorSubject = "subject" // 同一主体同一时间仅办一笔（直接以主体跟踪）
)

const (
	BlueprintSupplyUnbound = ""       // 尚未配置供数来源（DataGap）
	BlueprintSupplyTable   = "table"  // 库表同步（绑定 datasupply 物理表列）
	BlueprintSupplyDoc     = "doc"    // 文档抽取 + 人工信任门（绑定 MaterialCatalog + factingestion）
	BlueprintSupplyAction  = "action" // 阶段活动产出（绑定人类受控 Action 写回）
	BlueprintSupplyInput   = "input"  // 当阶段人工表单录入
)

const (
	// Solution Designer 三态资源节点层级（对标 Palantir Concept / Component / Resource）
	SolutionNodeTierConcept   = "concept"   // 概念占位节点（尚未绑定具体平台结构）
	SolutionNodeTierComponent = "component" // 计划平台组件（草稿待建或待发布）
	SolutionNodeTierResource  = "resource"  // 真实活资源引用（绑定平台已存在资产）

	// Solution Designer 全栈资产节点类别
	SolutionNodeCatDataset      = "dataset"         // 物理数据集 / 库表
	SolutionNodeCatMaterial     = "material"        // 作业原件与收件槽位
	SolutionNodeCatObject       = "object"          // 本体业务对象
	SolutionNodeCatLink         = "link"            // 本体关系 / 承载对象
	SolutionNodeCatFunctionRule = "function_rule"   // 计算函数与守卫规则
	SolutionNodeCatAgent        = "agent"           // AIP 智能体 / 提案助手
	SolutionNodeCatSceneView    = "scene_view"      // 可执行场景工作台（对标 Workshop / Autopilot）
	SolutionNodeCatAction       = "action"          // 受控业务动作与异人门禁
	SolutionNodeCatUserGroup    = "user_group"      // 业务岗位角色组
	SolutionNodeCatExternal     = "external_system" // 外部业务系统

	// Solution Designer 默认逻辑分层容器（Groups）
	SolutionGroupData       = "data_integration"   // 数据与原件接入层
	SolutionGroupOntology   = "ontology_logic"     // 本体语义与智能计算层
	SolutionGroupOperations = "operations_closing" // 场景工作台与动作闭环层
)

// BlueprintDef 单张方案（Solution Designer 方案图 + 业务权责泳道 + 供数契约）的完整设计态声明。
type BlueprintDef struct {
	ID                  string                   `yaml:"id" json:"id"`
	Name                string                   `yaml:"name" json:"name"`
	Description         string                   `yaml:"description,omitempty" json:"description,omitempty"`
	SolutionRef         string                   `yaml:"solution_ref,omitempty" json:"solution_ref,omitempty"`
	SolutionVersion     string                   `yaml:"solution_version,omitempty" json:"solution_version,omitempty"`
	SourceDocName       string                   `yaml:"source_doc_name,omitempty" json:"source_doc_name,omitempty"`
	SourceProse         string                   `yaml:"source_prose,omitempty" json:"source_prose,omitempty"`
	ConcurrencyQuestion string                   `yaml:"concurrency_question,omitempty" json:"concurrency_question,omitempty"`
	AnchorMode          string                   `yaml:"anchor_mode,omitempty" json:"anchor_mode,omitempty"` // matter | subject
	TrackedEntity       string                   `yaml:"tracked_entity,omitempty" json:"tracked_entity,omitempty"`
	TrackedEntityLabel  string                   `yaml:"tracked_entity_label,omitempty" json:"tracked_entity_label,omitempty"`
	SubjectEntity       string                   `yaml:"subject_entity,omitempty" json:"subject_entity,omitempty"`
	SubjectEntityLabel  string                   `yaml:"subject_entity_label,omitempty" json:"subject_entity_label,omitempty"`
	CheckCatalog        bool                     `yaml:"check_catalog,omitempty" json:"check_catalog,omitempty"`
	Entities            []BlueprintEntitySpec    `yaml:"entities,omitempty" json:"entities,omitempty"`
	Relations           []BlueprintRelationSpec  `yaml:"relations,omitempty" json:"relations,omitempty"`
	Materials           []BlueprintMaterialSpec  `yaml:"materials,omitempty" json:"materials,omitempty"`
	Stages              []BlueprintStageDef      `yaml:"stages,omitempty" json:"stages,omitempty"`
	Edges               []BlueprintEdgeDef       `yaml:"edges,omitempty" json:"edges,omitempty"`
	SupplyBindings      []BlueprintSupplyBinding `yaml:"supply_bindings,omitempty" json:"supply_bindings,omitempty"`
	ArchGroups          []SolutionArchGroupDef   `yaml:"arch_groups,omitempty" json:"arch_groups,omitempty"`
	ArchNodes           []SolutionArchNodeDef    `yaml:"arch_nodes,omitempty" json:"arch_nodes,omitempty"`
	ArchEdges           []SolutionArchEdgeDef    `yaml:"arch_edges,omitempty" json:"arch_edges,omitempty"`
}

// SolutionArchGroupDef 方案架构画布的逻辑分层容器（Groups）。
type SolutionArchGroupDef struct {
	ID          string `yaml:"id" json:"id"`
	Name        string `yaml:"name" json:"name"`
	Layer       string `yaml:"layer,omitempty" json:"layer,omitempty"` // data | ontology | operations | custom
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// SolutionArchNodeDef 方案架构画布补充声明的三态节点（Concept / Component / Resource）。
type SolutionArchNodeDef struct {
	ID          string `yaml:"id" json:"id"`
	Tier        string `yaml:"tier" json:"tier"`         // concept | component | resource
	Category    string `yaml:"category" json:"category"` // dataset | material | object | link | function_rule | agent | scene_view | action | user_group | external_system
	GroupID     string `yaml:"group_id,omitempty" json:"group_id,omitempty"`
	Label       string `yaml:"label" json:"label"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	ResourceRef string `yaml:"resource_ref,omitempty" json:"resource_ref,omitempty"`
	StageID     string `yaml:"stage_id,omitempty" json:"stage_id,omitempty"`
	AIDraft     bool   `yaml:"ai_draft,omitempty" json:"ai_draft,omitempty"`
	Verified    bool   `yaml:"verified,omitempty" json:"verified,omitempty"`
}

// SolutionArchEdgeDef 方案架构画布补充声明的跨组件依赖连线（受 Edge Validity 语法校验）。
type SolutionArchEdgeDef struct {
	ID         string `yaml:"id" json:"id"`
	FromNodeID string `yaml:"from_node_id" json:"from_node_id"`
	ToNodeID   string `yaml:"to_node_id" json:"to_node_id"`
	Label      string `yaml:"label,omitempty" json:"label,omitempty"`
	Conceptual bool   `yaml:"conceptual,omitempty" json:"conceptual,omitempty"`
}

// BlueprintEntitySpec 蓝图按需认领的领域业务对象骨架（不含作业凭证与工单）。
type BlueprintEntitySpec struct {
	Key            string `yaml:"key" json:"key"`
	Label          string `yaml:"label" json:"label"`
	Description    string `yaml:"description,omitempty" json:"description,omitempty"`
	PrimaryKey     string `yaml:"primary_key,omitempty" json:"primary_key,omitempty"`
	PrimaryDisplay string `yaml:"primary_display,omitempty" json:"primary_display,omitempty"`
	Role           string `yaml:"role,omitempty" json:"role,omitempty"` // tracked | subject | participant | bridge
}

// BlueprintRelationSpec 蓝图消费的领域关系定义（支持直接关联或承载对象 backing_object）。
type BlueprintRelationSpec struct {
	Key                string `yaml:"key" json:"key"`
	Label              string `yaml:"label" json:"label"`
	Description        string `yaml:"description,omitempty" json:"description,omitempty"`
	SourceEntity       string `yaml:"source_entity" json:"source_entity"`
	TargetEntity       string `yaml:"target_entity" json:"target_entity"`
	Cardinality        string `yaml:"cardinality" json:"cardinality"`
	ForwardLabel       string `yaml:"forward_label,omitempty" json:"forward_label,omitempty"`
	ReverseLabel       string `yaml:"reverse_label,omitempty" json:"reverse_label,omitempty"`
	BackingEntity      string `yaml:"backing_entity,omitempty" json:"backing_entity,omitempty"`
	BackingEntityLabel string `yaml:"backing_entity_label,omitempty" json:"backing_entity_label,omitempty"`
	StageID            string `yaml:"stage_id,omitempty" json:"stage_id,omitempty"`
}

// BlueprintMaterialSpec 蓝图引用的作业凭证/原件契约（落 MaterialCatalog / SlotProfiles，不入领域实体图谱）。
type BlueprintMaterialSpec struct {
	Code         string `yaml:"code" json:"code"`
	Name         string `yaml:"name" json:"name"`
	Category     string `yaml:"category,omitempty" json:"category,omitempty"`
	TargetEntity string `yaml:"target_entity,omitempty" json:"target_entity,omitempty"`
	MaxAgeDays   int    `yaml:"max_age_days,omitempty" json:"max_age_days,omitempty"`
	SlotBound    bool   `yaml:"slot_bound,omitempty" json:"slot_bound,omitempty"`
	Required     bool   `yaml:"required,omitempty" json:"required,omitempty"`
	StageID      string `yaml:"stage_id,omitempty" json:"stage_id,omitempty"`
}

// BlueprintStageDef 业务阶段列（STAGE 01 .. N）。
type BlueprintStageDef struct {
	ID         string                 `yaml:"id" json:"id"`
	Order      int                    `yaml:"order,omitempty" json:"order,omitempty"`
	Name       string                 `yaml:"name" json:"name"`
	Goal       string                 `yaml:"goal,omitempty" json:"goal,omitempty"`
	Activities []BlueprintActivityDef `yaml:"activities,omitempty" json:"activities,omitempty"`
}

// BlueprintActivityDef 阶段内单条泳道活动或系统托底芯片。
type BlueprintActivityDef struct {
	ID              string                `yaml:"id" json:"id"`
	Lane            string                `yaml:"lane" json:"lane"` // human | agent | system
	Kind            string                `yaml:"kind" json:"kind"`
	Name            string                `yaml:"name" json:"name"`
	Role            string                `yaml:"role,omitempty" json:"role,omitempty"`
	Description     string                `yaml:"description,omitempty" json:"description,omitempty"`
	InputMaterials  []string              `yaml:"input_materials,omitempty" json:"input_materials,omitempty"`
	CheckItems      []BlueprintElementRef `yaml:"check_items,omitempty" json:"check_items,omitempty"`
	Outputs         []BlueprintElementRef `yaml:"outputs,omitempty" json:"outputs,omitempty"`
	ActionID        string                `yaml:"action_id,omitempty" json:"action_id,omitempty"`
	MakerActivityID string                `yaml:"maker_activity_id,omitempty" json:"maker_activity_id,omitempty"`
	MaxReturns      int                   `yaml:"max_returns,omitempty" json:"max_returns,omitempty"`
	SyncDataset     string                `yaml:"sync_dataset,omitempty" json:"sync_dataset,omitempty"`
	RuleID          string                `yaml:"rule_id,omitempty" json:"rule_id,omitempty"`
	RuleIntent      string                `yaml:"rule_intent,omitempty" json:"rule_intent,omitempty"`
	RuleExpr        string                `yaml:"rule_expr,omitempty" json:"rule_expr,omitempty"`
	SourceExcerpt   string                `yaml:"source_excerpt,omitempty" json:"source_excerpt,omitempty"`
}

// BlueprintElementRef 活动卡片上的输入核查项、核定写回项或交付单据标签。
type BlueprintElementRef struct {
	Kind         string `yaml:"kind,omitempty" json:"kind,omitempty"` // property | deliverable | material
	Entity       string `yaml:"entity,omitempty" json:"entity,omitempty"`
	EntityLabel  string `yaml:"entity_label,omitempty" json:"entity_label,omitempty"`
	Property     string `yaml:"property,omitempty" json:"property,omitempty"`
	Label        string `yaml:"label" json:"label"`
	PropertyType string `yaml:"property_type,omitempty" json:"property_type,omitempty"`
	MaterialCode string `yaml:"material_code,omitempty" json:"material_code,omitempty"`
}

// BlueprintEdgeDef 权责流转连线（仅限人类岗位与 Agent 泳道之间）。
type BlueprintEdgeDef struct {
	ID             string `yaml:"id" json:"id"`
	Kind           string `yaml:"kind" json:"kind"` // flow | proposal | branch | return
	FromActivityID string `yaml:"from_activity_id" json:"from_activity_id"`
	ToActivityID   string `yaml:"to_activity_id" json:"to_activity_id"`
	Label          string `yaml:"label,omitempty" json:"label,omitempty"`
	Condition      string `yaml:"condition,omitempty" json:"condition,omitempty"`
	MaxReturns     int    `yaml:"max_returns,omitempty" json:"max_returns,omitempty"`
}

// BlueprintSupplyBinding 四源供数对账项（覆盖消费属性与作业材料收件槽位）。
type BlueprintSupplyBinding struct {
	ID              string `yaml:"id" json:"id"`
	TargetKind      string `yaml:"target_kind" json:"target_kind"` // property | material
	Entity          string `yaml:"entity,omitempty" json:"entity,omitempty"`
	EntityLabel     string `yaml:"entity_label,omitempty" json:"entity_label,omitempty"`
	Property        string `yaml:"property,omitempty" json:"property,omitempty"`
	Label           string `yaml:"label" json:"label"`
	PropertyType    string `yaml:"property_type,omitempty" json:"property_type,omitempty"`
	Required        bool   `yaml:"required,omitempty" json:"required,omitempty"`
	MaterialCode    string `yaml:"material_code,omitempty" json:"material_code,omitempty"`
	StageID         string `yaml:"stage_id,omitempty" json:"stage_id,omitempty"`
	ActivityID      string `yaml:"activity_id,omitempty" json:"activity_id,omitempty"`
	SupplySource    string `yaml:"supply_source,omitempty" json:"supply_source,omitempty"` // "" | table | doc | action | input
	Dataset         string `yaml:"dataset,omitempty" json:"dataset,omitempty"`
	Column          string `yaml:"column,omitempty" json:"column,omitempty"`
	UnitTransform   string `yaml:"unit_transform,omitempty" json:"unit_transform,omitempty"`
	DocMaterialCode string `yaml:"doc_material_code,omitempty" json:"doc_material_code,omitempty"`
	SlotBound       bool   `yaml:"slot_bound,omitempty" json:"slot_bound,omitempty"`
	AdjudicatorRole string `yaml:"adjudicator_role,omitempty" json:"adjudicator_role,omitempty"`
	ActionRef       string `yaml:"action_ref,omitempty" json:"action_ref,omitempty"`
}
