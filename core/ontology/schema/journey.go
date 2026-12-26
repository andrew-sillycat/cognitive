package schema

// JourneyDef 业务场景定义 — 围绕业务对象持续推进目标的多阶段流程。
// 区别于 LegacyScenarioPolicyDef（单次激活的可复用能力）和 OrchestrationDef（确定性管道）。
// Journey 是持续推进业务目标的执行框架，绑定具体业务对象，包含阶段、流程、等待、超时。
type JourneyDef struct {
	ID            string `yaml:"id"`
	Name          string `yaml:"name"`
	Alias         string `yaml:"alias,omitempty"`
	Description   string `yaml:"description,omitempty"`
	SchemaVersion string `yaml:"schema_version,omitempty" json:"schema_version,omitempty"`
	Version       string `yaml:"version,omitempty" json:"version,omitempty"`
	Status        string `yaml:"status,omitempty" json:"status,omitempty"`

	// 绑定对象 — Journey 围绕哪个业务对象推进（不是围绕"客户"）
	BoundObjectType   string   `yaml:"bound_object_type"` // 引用 EntityTypeDef
	SubjectType       string   `yaml:"subject_type,omitempty" json:"subject_type,omitempty"`
	TrackedObjectType string   `yaml:"tracked_object_type,omitempty" json:"tracked_object_type,omitempty"`
	IdentityRule      string   `yaml:"identity_rule,omitempty" json:"identity_rule,omitempty"`
	ConcurrencyKey    []string `yaml:"concurrency_key,omitempty" json:"concurrency_key,omitempty"`
	Cardinality       string   `yaml:"cardinality,omitempty" json:"cardinality,omitempty"`

	// 目标与成功标准
	Objective       string             `yaml:"objective"`                // 自然语言目标描述
	SuccessCriteria []SuccessCriterion `yaml:"success_criteria"`         // 成功标准
	Preconditions   []JourneyCondition `yaml:"preconditions,omitempty"`  // 启动前置条件
	Postconditions  []JourneyCondition `yaml:"postconditions,omitempty"` // 完成后置条件

	// 参与主体 — 谁会参与这个场景
	Participants []JourneyParticipant `yaml:"participants,omitempty"`

	// 阶段与流程
	Stages         []JourneyStageDef     `yaml:"stages"`                    // 主流程阶段
	Branches       []JourneyBranchDef    `yaml:"branches,omitempty"`        // 备选流程（条件分支）
	ExceptionFlows []JourneyExceptionDef `yaml:"exception_flows,omitempty"` // 异常流程

	// 超时与升级
	Timeouts []JourneyTimeout `yaml:"timeouts,omitempty"`

	// Final contract fields. The legacy fields above remain readable during
	// migration; these fields are the canonical design-time shape.
	InitialStage       string                     `yaml:"initial_stage,omitempty" json:"initial_stage,omitempty"`
	GoalStages         []JourneyGoalStage         `yaml:"goal_stages,omitempty" json:"goal_stages,omitempty"`
	Outcome            *JourneyOutcomeSpec        `yaml:"outcome,omitempty" json:"outcome,omitempty"`
	ContextBindings    []JourneyContextBinding    `yaml:"context_bindings,omitempty" json:"context_bindings,omitempty"`
	ActivationContract *JourneyActivationContract `yaml:"activation_contract,omitempty" json:"activation_contract,omitempty"`
	ContextContract    *JourneyContextContract    `yaml:"context_contract,omitempty" json:"context_contract,omitempty"`
	DecisionContract   *JourneyDecisionContract   `yaml:"decision_contract,omitempty" json:"decision_contract,omitempty"`
	ActionContract     *JourneyActionContract     `yaml:"action_contract,omitempty" json:"action_contract,omitempty"`
	GuardContract      *JourneyGuardContract      `yaml:"guard_contract,omitempty" json:"guard_contract,omitempty"`
	CompletionContract *JourneyCompletionContract `yaml:"completion_contract,omitempty" json:"completion_contract,omitempty"`
	MemoryContract     *JourneyMemoryContract     `yaml:"memory_contract,omitempty" json:"memory_contract,omitempty"`
	EvaluationContract *JourneyEvaluationContract `yaml:"evaluation_contract,omitempty" json:"evaluation_contract,omitempty"`
}

type JourneyActivationContract struct {
	EventTriggers         []string `yaml:"event_triggers,omitempty" json:"event_triggers,omitempty"`
	IntentHints           []string `yaml:"intent_hints,omitempty" json:"intent_hints,omitempty"`
	EntryConditions       []string `yaml:"entry_conditions,omitempty" json:"entry_conditions,omitempty"`
	SuppressionConditions []string `yaml:"suppression_conditions,omitempty" json:"suppression_conditions,omitempty"`
	DeduplicationWindow   string   `yaml:"deduplication_window,omitempty" json:"deduplication_window,omitempty"`
}

type JourneyContextContract struct {
	Reads              []string `yaml:"reads,omitempty" json:"reads,omitempty"`
	RelatedObjectPaths []string `yaml:"related_object_paths,omitempty" json:"related_object_paths,omitempty"`
	ExcludedData       []string `yaml:"excluded_data,omitempty" json:"excluded_data,omitempty"`
	SnapshotRefs       []string `yaml:"snapshot_refs,omitempty" json:"snapshot_refs,omitempty"`
	FreshnessLimit     string   `yaml:"freshness_limit,omitempty" json:"freshness_limit,omitempty"`
}

type JourneyDecisionContract struct {
	DecisionTypes          []string `yaml:"decision_types,omitempty" json:"decision_types,omitempty"`
	DeterministicLogicRefs []string `yaml:"deterministic_logic_refs,omitempty" json:"deterministic_logic_refs,omitempty"`
	RequiredEvidence       []string `yaml:"required_evidence,omitempty" json:"required_evidence,omitempty"`
	HumanReviewConditions  []string `yaml:"human_review_conditions,omitempty" json:"human_review_conditions,omitempty"`
	DecisionRecordSchema   string   `yaml:"decision_record_schema,omitempty" json:"decision_record_schema,omitempty"`
}

// JourneyGuardContract declares which checks gate every Action of the
// Journey. The eight named booleans are the canonical form; the legacy
// Checks list stays readable and is normalized onto the booleans.
type JourneyGuardContract struct {
	IdentityCheck    bool `yaml:"identity_check,omitempty" json:"identity_check,omitempty"`
	PermissionCheck  bool `yaml:"permission_check,omitempty" json:"permission_check,omitempty"`
	LogicCheck       bool `yaml:"logic_check,omitempty" json:"logic_check,omitempty"` // 校验 governs 本 Action 的治理 Logic
	EvidenceCheck    bool `yaml:"evidence_check,omitempty" json:"evidence_check,omitempty"`
	StateCheck       bool `yaml:"state_check,omitempty" json:"state_check,omitempty"`
	ApprovalCheck    bool `yaml:"approval_check,omitempty" json:"approval_check,omitempty"`
	IdempotencyCheck bool `yaml:"idempotency_check,omitempty" json:"idempotency_check,omitempty"`
	FreshnessCheck   bool `yaml:"freshness_check,omitempty" json:"freshness_check,omitempty"`
	FailClosed       bool `yaml:"fail_closed" json:"fail_closed"`
	// Checks 是遗留简写（"identity"/"permission"/…），归一化到上面的具名布尔。
	Checks []string `yaml:"checks,omitempty" json:"checks,omitempty"`
}

// JourneyGuardCheckNames 合法 guard 检查名 — Checks 遗留简写只接受这些;
// "policy" 是 "logic" 的旧名,同样归一到 LogicCheck。
var JourneyGuardCheckNames = []string{
	"identity", "permission", "logic", "policy", "evidence",
	"state", "approval", "idempotency", "freshness",
}

// JourneyActionContract constrains which Actions a Journey may run, at which
// stage, under which approval rule. Stage-level ActionRefs must stay within
// this contract.
type JourneyActionContract struct {
	AllowedActionRefs []string                `yaml:"allowed_action_refs,omitempty" json:"allowed_action_refs,omitempty"`
	StageConstraints  []StageActionConstraint `yaml:"stage_constraints,omitempty" json:"stage_constraints,omitempty"`
	ParameterSchema   string                  `yaml:"parameter_schema,omitempty" json:"parameter_schema,omitempty"`
	ApprovalRequired  bool                    `yaml:"approval_required,omitempty" json:"approval_required,omitempty"`
	ExpectedEffects   []string                `yaml:"expected_effects,omitempty" json:"expected_effects,omitempty"`
}

// StageActionConstraint binds a set of Actions to one stage of the Journey.
type StageActionConstraint struct {
	Stage      string   `yaml:"stage" json:"stage"` // 引用 JourneyStageDef.ID
	ActionRefs []string `yaml:"action_refs" json:"action_refs"`
}

type JourneyCompletionContract struct {
	SuccessConditions      []string `yaml:"success_conditions,omitempty" json:"success_conditions,omitempty"`
	FailureConditions      []string `yaml:"failure_conditions,omitempty" json:"failure_conditions,omitempty"`
	CancellationConditions []string `yaml:"cancellation_conditions,omitempty" json:"cancellation_conditions,omitempty"`
	EscalationConditions   []string `yaml:"escalation_conditions,omitempty" json:"escalation_conditions,omitempty"`
	RequiredEvidence       []string `yaml:"required_evidence,omitempty" json:"required_evidence,omitempty"`
	OutcomeEvent           string   `yaml:"outcome_event,omitempty" json:"outcome_event,omitempty"`
}

type JourneyMemoryContract struct {
	Reads  []string      `yaml:"reads,omitempty" json:"reads,omitempty"`
	Writes []MemoryWrite `yaml:"writes,omitempty" json:"writes,omitempty"`
}

type JourneyEvaluationContract struct {
	SuiteRefs []string `yaml:"suite_refs,omitempty" json:"suite_refs,omitempty"`
}

// SuccessCriterion 成功标准 — 描述 Journey 或 Stage 的完成条件。
type SuccessCriterion struct {
	Description string `yaml:"description"`        // 人类可读描述
	Field       string `yaml:"field,omitempty"`    // 字段检查（如 status、approval_status）
	Operator    string `yaml:"operator,omitempty"` // eq/ne/not_null/in_state/...
	Value       any    `yaml:"value,omitempty"`    // 期望值
}

// JourneyParticipant 场景参与主体 — 声明哪些角色参与这个 Journey。
type JourneyParticipant struct {
	Role       string `yaml:"role"`                  // 业务角色（申请人、审批人、执行人）
	EntityType string `yaml:"entity_type,omitempty"` // 实体类型（如 User、OrganizationUnit）
	Required   bool   `yaml:"required"`              // 是否必需
}

// JourneyStageDef 场景阶段 — Journey 中的一个执行阶段。
type JourneyStageDef struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`

	// 阶段激活条件
	Conditions []JourneyCondition `yaml:"conditions,omitempty"`

	// 阶段内执行的能力或编排
	LegacyScenarioPolicies []string            `yaml:"capabilities,omitempty"`   // 引用 LegacyScenarioPolicyDef.ID
	Orchestrations         []string            `yaml:"orchestrations,omitempty"` // 引用 OrchestrationDef.ID
	ActionRefs             []string            `yaml:"action_refs,omitempty" json:"action_refs,omitempty"`
	GuardRefs              []string            `yaml:"guard_refs,omitempty" json:"guard_refs,omitempty"`
	EventRefs              []string            `yaml:"event_refs,omitempty" json:"event_refs,omitempty"`
	Transitions            []JourneyTransition `yaml:"transitions,omitempty" json:"transitions,omitempty"`

	// 等待条件（设计时声明，运行时需持久化支持）
	WaitFor *JourneyWaitDef `yaml:"wait_for,omitempty"`

	// 阶段完成标准
	CompletionCriteria []SuccessCriterion `yaml:"completion_criteria,omitempty"`

	// 下一阶段（可能有多个，用于条件分支）
	NextStages []string `yaml:"next_stages,omitempty"`
}

// JourneyTransition is the canonical stage transition. NextStages remains a
// legacy shorthand and is retained for compatibility during migration.
type JourneyTransition struct {
	EventRef     string   `yaml:"event_ref,omitempty" json:"event_ref,omitempty"`
	GuardRefs    []string `yaml:"guard_refs,omitempty" json:"guard_refs,omitempty"`
	EvidenceRefs []string `yaml:"evidence_refs,omitempty" json:"evidence_refs,omitempty"`
	Condition    string   `yaml:"condition,omitempty" json:"condition,omitempty"`
	NextStage    string   `yaml:"next_stage" json:"next_stage"`
}

// JourneyWaitDef 等待声明 — 设计时声明，运行时需要持久化支持。
type JourneyWaitDef struct {
	WaitType    string `yaml:"wait_type"`            // event/human_decision/external_system
	EventType   string `yaml:"event_type,omitempty"` // wait_type=event 时指定
	Description string `yaml:"description,omitempty"`
	TimeoutRef  string `yaml:"timeout_ref,omitempty"` // 引用 JourneyTimeout.ID
}

// Wait type 常量
const (
	WaitTypeEvent          = "event"           // 等待事件
	WaitTypeHumanDecision  = "human_decision"  // 等待人工决策
	WaitTypeExternalSystem = "external_system" // 等待外部系统
)

// JourneyBranchDef 备选流程 — 条件分支，满足条件时进入此分支。
type JourneyBranchDef struct {
	ID        string             `yaml:"id"`
	Name      string             `yaml:"name"`
	Condition []JourneyCondition `yaml:"condition"` // 分支激活条件
	Stages    []string           `yaml:"stages"`    // 引用 JourneyStageDef.ID
}

// JourneyExceptionDef 异常流程 — 定义异常情况的处理方式。
type JourneyExceptionDef struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	TriggerOn   string `yaml:"trigger_on"` // timeout/validation_failure/external_error
	Handler     string `yaml:"handler"`    // rollback/compensate/escalate/manual_intervention
	Description string `yaml:"description,omitempty"`
}

// Exception trigger 常量
const (
	ExceptionTriggerTimeout           = "timeout"
	ExceptionTriggerValidationFailure = "validation_failure"
	ExceptionTriggerExternalError     = "external_error"
)

// Exception handler 常量
const (
	ExceptionHandlerRollback           = "rollback"
	ExceptionHandlerCompensate         = "compensate"
	ExceptionHandlerEscalate           = "escalate"
	ExceptionHandlerManualIntervention = "manual_intervention"
)

// JourneyTimeout 超时声明 — 定义阶段的超时和处理方式。
type JourneyTimeout struct {
	ID         string `yaml:"id"`
	Stage      string `yaml:"stage"`                 // 引用 JourneyStageDef.ID
	Duration   string `yaml:"duration"`              // ISO 8601 duration (如 P2D = 2天)
	Action     string `yaml:"action"`                // escalate/fail/notify
	EscalateTo string `yaml:"escalate_to,omitempty"` // 升级目标角色
}

// Timeout action 常量
const (
	TimeoutActionEscalate = "escalate"
	TimeoutActionFail     = "fail"
	TimeoutActionNotify   = "notify"
)

// JourneyCondition 通用条件声明 — 用于前置条件、后置条件、阶段激活、分支判断。
type JourneyCondition struct {
	Field    string `yaml:"field"`
	Operator string `yaml:"operator"` // eq/ne/in/not_null/in_state/within_days/...
	Value    any    `yaml:"value,omitempty"`
}

// ── 运行时执行实例（不在 schema 层持久化定义，但类型放这里供运行时和存储使用）──

// JourneyInstance Journey 执行实例 — 持续推进中的场景上下文。
type JourneyInstance struct {
	ID                 string    `json:"id"`
	JourneyDefID       string    `json:"journey_def_id"`
	BoundObjectID      string    `json:"bound_object_id"` // entity_type:entity_id
	SubjectRef         ObjectRef `json:"subject_ref,omitempty"`
	TrackedObjectRef   ObjectRef `json:"tracked_object_ref,omitempty"`
	ConcurrencyKey     string    `json:"concurrency_key,omitempty"`
	ContextSnapshotRef string    `json:"context_snapshot_ref,omitempty"`
	EventCursor        string    `json:"event_cursor,omitempty"`
	OutcomeRef         string    `json:"outcome_ref,omitempty"`
	ReleaseRef         string    `json:"release_ref,omitempty"`

	// 进度
	CurrentStage string        `json:"current_stage"` // 当前阶段 ID
	Status       JourneyStatus `json:"status"`

	// 等待状态（如果有）
	WaitingFor *JourneyWaitState `json:"waiting_for,omitempty"`

	// 执行历史
	ExecutionLog []JourneyLogEntry `json:"execution_log"`

	// 决策与人工介入
	Decisions []JourneyDecision `json:"decisions,omitempty"`

	// 子任务（如果有）
	SubTasks []string `json:"sub_tasks,omitempty"` // 引用其他 JourneyInstance.ID 或 TaskID

	// 上下文快照
	ContextSnapshot map[string]any `json:"context_snapshot,omitempty"`

	// 时间戳
	StartedAt     string `json:"started_at"`
	CompletedAt   string `json:"completed_at,omitempty"`
	LastUpdatedAt string `json:"last_updated_at"`
}

// JourneyStatus 场景执行状态
type JourneyStatus string

const (
	JourneyStatusActive      JourneyStatus = "active"                  // 进行中
	JourneyStatusWaiting     JourneyStatus = "waiting"                 // 等待中（事件/人工/外部系统）
	JourneyStatusBlocked     JourneyStatus = "blocked"                 // 被证据、权限或人工门控阻塞
	JourneyStatusPendingSync JourneyStatus = "completion_pending_sync" // 动作已完成但状态/记忆尚未同步
	JourneyStatusCompleted   JourneyStatus = "completed"               // 已完成
	JourneyStatusFailed      JourneyStatus = "failed"                  // 失败
	JourneyStatusCancelled   JourneyStatus = "cancelled"               // 已取消
	JourneyStatusEscalated   JourneyStatus = "escalated"               // 已升级
)

// JourneyWaitState 等待状态 — 运行时实例当前等待什么。
type JourneyWaitState struct {
	WaitType     string `json:"wait_type"`
	WaitingSince string `json:"waiting_since"`
	TimeoutAt    string `json:"timeout_at,omitempty"`
	Description  string `json:"description,omitempty"`
}

// JourneyLogEntry 执行日志条目 — 记录 Journey 执行过程中的关键事件。
type JourneyLogEntry struct {
	Timestamp string `json:"timestamp"`
	Stage     string `json:"stage"`
	EventType string `json:"event_type"` // stage_entered/stage_completed/capability_activated/decision_made/escalated
	Details   string `json:"details,omitempty"`
	ActorID   string `json:"actor_id,omitempty"` // 谁触发的（系统/用户）
}

// Journey log event type 常量
const (
	JourneyLogStageEntered        = "stage_entered"
	JourneyLogStageCompleted      = "stage_completed"
	JourneyLogCapabilityActivated = "capability_activated"
	JourneyLogDecisionMade        = "decision_made"
	JourneyLogEscalated           = "escalated"
)

// JourneyDecision 决策记录 — 记录 Journey 执行过程中的人工决策。
type JourneyDecision struct {
	ID           string   `json:"id"`
	Timestamp    string   `json:"timestamp"`
	Stage        string   `json:"stage"`
	DecisionType string   `json:"decision_type"` // approve/reject/escalate/modify
	DecisionBy   string   `json:"decision_by"`   // 决策人 ID
	Rationale    string   `json:"rationale,omitempty"`
	Evidence     []string `json:"evidence,omitempty"` // 证据引用
}

// Decision type 常量
const (
	DecisionTypeApprove  = "approve"
	DecisionTypeReject   = "reject"
	DecisionTypeEscalate = "escalate"
	DecisionTypeModify   = "modify"
)
