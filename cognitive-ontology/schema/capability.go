package schema

// --- Capability 元模型子结构 ---
// 业务能力 = 场景级可执行语义声明。
// 把已有本体构件（Entity/Property/Logic/Relation/Action）按特定场景组合，
// 声明运行时边界，引擎据此派生 Router/Projector/Gate/Collector/Trigger 行为。

// CapActivationDef §1 激活条件 — 什么事件+状态组合触发此能力。
type CapActivationDef struct {
	TriggerEvent    string              `yaml:"trigger_event"`              // 触发事件标识（对应 EventTypeDef.Name）
	Conditions      []CapCondition      `yaml:"conditions"`                 // 跨实体条件组（全部满足才激活）
	RoutingPriority int                 `yaml:"routing_priority,omitempty"` // 多能力匹配时的优先级（越高越优先）
	ConflictsWith   []string            `yaml:"conflicts_with,omitempty"`   // 互斥能力 ID 列表
}

// CapCondition 单条激活条件 — 引用某实体的状态或属性。
type CapCondition struct {
	Entity        string            `yaml:"entity"`                   // 实体类型名
	Relation      string            `yaml:"relation,omitempty"`       // 与 primary 的关系路径（如 order.has_item）
	State         string            `yaml:"state,omitempty"`          // 实体当前 lifecycle 状态
	PropertyMatch map[string]string `yaml:"property_match,omitempty"` // 属性值匹配（key=属性名, value=期望值或表达式）
}

// CapParticipantsDef §2 参与实体 — 能力运行时操作哪些对象。
type CapParticipantsDef struct {
	Primary string           `yaml:"primary"`  // 主体实体类型
	Related []CapParticipant `yaml:"related"`  // 关联实体及角色
}

// CapParticipant 关联实体声明。
type CapParticipant struct {
	Entity              string `yaml:"entity"`                           // 实体类型名
	Role                string `yaml:"role"`                             // 业务角色（constrained_item/prerequisite/execution_artifact）
	CreatedByCapability bool   `yaml:"created_by_capability,omitempty"`  // 是否由本能力运行时创建
}

// CapContextViewDef §3 上下文视图 — 能力激活时 AI 能看到什么。
type CapContextViewDef struct {
	Include   map[string][]string `yaml:"include"`             // entity_type → 可见属性列表
	Exclude   map[string][]string `yaml:"exclude,omitempty"`   // entity_type → 不可见属性列表（PII 等）
	Computed  []CapComputedField  `yaml:"computed,omitempty"`  // 运行时计算字段
	PIIPolicy string              `yaml:"pii_policy,omitempty"` // masked/redacted/omit
}

// CapComputedField 运行时计算字段（缺口、策略摘要等）。
type CapComputedField struct {
	Key         string `yaml:"key"`                    // 字段标识（如 missing_fields, policy_summary）
	Type        string `yaml:"type"`                   // array/string/object
	Description string `yaml:"description,omitempty"`  // 计算逻辑说明
	Expression  string `yaml:"expression,omitempty"`   // 计算表达式（可选，简单场景直接描述）
}

// CapActionContract §4 动作契约 — 场景内什么动作允许/禁止/需审批。
type CapActionContract struct {
	Action              string   `yaml:"action"`                            // Action 标识（对应 ActionDef.ID 或运行时动作名）
	Verdict             string   `yaml:"verdict"`                           // hard_block/approval_required/allowed
	Reason              string   `yaml:"reason,omitempty"`                  // verdict=hard_block 时的原因
	Preconditions       []CapPrecondition `yaml:"preconditions,omitempty"` // verdict=allowed 时的前提条件
	OnPreconditionFail  string   `yaml:"on_precondition_fail,omitempty"`   // hold_until_satisfied/reject/prompt_user
	Approver            string   `yaml:"approver,omitempty"`               // verdict=approval_required 时的审批人角色
	EvidenceOnExecute   []string `yaml:"evidence_on_execute,omitempty"`    // 执行后必须产出的证据类型
	ApprovalEvidence    []string `yaml:"approval_evidence,omitempty"`      // 审批需要的证据类型
}

// CapPrecondition 动作前提条件。
type CapPrecondition struct {
	Field    string   `yaml:"field"`              // 字段标识
	Operator string   `yaml:"operator,omitempty"` // eq/in/not_null/true，默认 eq
	Value    any      `yaml:"value,omitempty"`    // 期望值（operator=in 时为列表）
}

// Verdict 常量
const (
	VerdictHardBlock        = "hard_block"
	VerdictApprovalRequired = "approval_required"
	VerdictAllowed          = "allowed"
)

// OnPreconditionFail 常量
const (
	PrecondFailHold   = "hold_until_satisfied"
	PrecondFailReject = "reject"
	PrecondFailPrompt = "prompt_user"
)

// CapEvidenceSpec §5 证据规格 — 能力运行生命周期各阶段必须产出什么。
type CapEvidenceSpec struct {
	OnActivation       []string `yaml:"on_activation,omitempty"`        // 激活时
	OnAIRecommendation []string `yaml:"on_ai_recommendation,omitempty"` // AI 推荐时
	OnCompletion       []string `yaml:"on_completion,omitempty"`        // 完成时
	OnFailure          []string `yaml:"on_failure,omitempty"`           // 失败时
}

// CapLearningConfig §6 学习配置 — 运行时经验如何沉淀。
type CapLearningConfig struct {
	OnHumanOverride  *CapLearningTrigger `yaml:"on_human_override,omitempty"`
	OnFailure        *CapLearningTrigger `yaml:"on_failure,omitempty"`
	OnRepeatedPattern *CapPatternTrigger `yaml:"on_repeated_pattern,omitempty"`
}

// CapLearningTrigger 单次学习触发配置。
type CapLearningTrigger struct {
	CaptureAs      string   `yaml:"capture_as"`                 // experience/rule_candidate
	Fields         []string `yaml:"fields"`                     // 需捕获的字段列表
	EscalationPath string   `yaml:"escalation_path,omitempty"`  // 升级路径（rule_candidate_review 等）
}

// CapPatternTrigger 重复模式学习触发。
type CapPatternTrigger struct {
	Threshold int    `yaml:"threshold"`           // 累计次数阈值
	Action    string `yaml:"action"`              // generate_rule_candidate/notify/...
}

// CapabilityRun 运行实例 — 能力被激活后创建的执行上下文。
// 不在 schema 层持久化定义（它是运行时产物），但类型放这里供引擎和 store 使用。
type CapabilityRun struct {
	ID             string            `json:"id"`
	CapabilityID   string            `json:"capability_id"`
	TriggerEventID string            `json:"trigger_event_id,omitempty"`
	PrimaryEntity  string            `json:"primary_entity"`       // entity_type:entity_id
	Status         CapRunStatus      `json:"status"`
	ContextSnapshot map[string]any   `json:"context_snapshot,omitempty"`
	EvidenceRefs   []string          `json:"evidence_refs,omitempty"`
	CreatedAt      string            `json:"created_at"`
	CompletedAt    string            `json:"completed_at,omitempty"`
}

// CapRunStatus 能力运行状态。
type CapRunStatus string

const (
	CapRunActive    CapRunStatus = "active"
	CapRunHeld      CapRunStatus = "held"       // 等待前提条件
	CapRunCompleted CapRunStatus = "completed"
	CapRunFailed    CapRunStatus = "failed"
	CapRunCancelled CapRunStatus = "cancelled"
)
