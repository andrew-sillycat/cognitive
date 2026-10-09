# Journey 场景模型设计

## 问题
当前系统有两个场景相关的概念：
- **LegacyScenarioPolicyDef** - 业务能力，事件驱动激活，包含规则集和动作契约
- **OrchestrationDef** - 线性管道编排，block 串接

但缺少一个**持续推进目标的业务场景执行模型**。用户说"场景模型应该对标 Journey"，而 Sierra 架构报告显示 Journey 应该包含：
- 绑定对象（具体业务事项，有持续身份）
- 目标与成功标准
- 当前阶段、等待条件、超时
- 执行历史、子任务、决策与人工介入

这是介于"场景设计模板"和"执行实例"之间的概念。

## 设计决策

### Journey 的定位

**Journey 是围绕具体业务对象持续推进目标的场景执行框架**，而不仅仅是上下文投影或观察视角。

| 概念 | 定位 | 示例 |
|---|---|---|
| **EntityDef** | 业务对象定义（结构、状态机） | 合同、订单、文件 |
| **LegacyScenarioPolicyDef** | 可复用的业务能力（事件驱动） | 路由文件、审批合同 |
| **JourneyDef** | 场景设计模板（目标、阶段、流程） | 合同续约场景、采购订单履约场景 |
| **JourneyInstance** | 场景执行实例（进度、决策历史） | "某份合同的续约过程" |
| **OrchestrationDef** | 确定性管道（block 串接） | 解析→归因→输出 |

### 关系说明

1. **Journey 绑定具体业务对象** - 不是围绕"客户"，而是围绕有明确目标的业务事项（订单、合同、项目）
2. **Journey 编排 Capabilities** - 一个 Journey 包含多个阶段，每个阶段可能激活不同的 Capability
3. **Orchestration 用于确定性任务** - 不需要等待、分支、人工介入的线性管道
4. **Context Engine 为决策选择上下文** - Journey 提供业务进展上下文，Context Engine 负责条件化选择

## Schema 设计

### JourneyDef（场景设计模板）

```go
// JourneyDef 业务场景定义 — 围绕业务对象持续推进目标的多阶段流程。
// 区别于 LegacyScenarioPolicyDef（单次激活的可复用能力）和 OrchestrationDef（确定性管道）。
type JourneyDef struct {
    ID          string              `yaml:"id"`
    Name        string              `yaml:"name"`
    Alias       string              `yaml:"alias,omitempty"`
    Description string              `yaml:"description,omitempty"`
    
    // 绑定对象 — Journey 围绕哪个业务对象推进
    BoundObjectType string          `yaml:"bound_object_type"` // 引用 EntityTypeDef
    
    // 目标与成功标准
    Objective       string          `yaml:"objective"`                // 自然语言目标描述
    SuccessCriteria []SuccessCriterion `yaml:"success_criteria"`    // 成功标准
    
    // 参与主体 — 谁会参与这个场景
    Participants    []JourneyParticipant `yaml:"participants,omitempty"`
    
    // 阶段与流程
    Stages          []JourneyStageDef    `yaml:"stages"`              // 主流程阶段
    Branches        []JourneyBranchDef   `yaml:"branches,omitempty"`  // 备选流程（条件分支）
    ExceptionFlows  []JourneyExceptionDef `yaml:"exception_flows,omitempty"` // 异常流程
    
    // 超时与升级
    Timeouts        []JourneyTimeout     `yaml:"timeouts,omitempty"`
    
    // 前后置条件
    Preconditions   []JourneyCondition   `yaml:"preconditions,omitempty"`
    Postconditions  []JourneyCondition   `yaml:"postconditions,omitempty"`
}

// SuccessCriterion 成功标准
type SuccessCriterion struct {
    Description string `yaml:"description"`           // 人类可读描述
    Field       string `yaml:"field,omitempty"`       // 字段检查
    Operator    string `yaml:"operator,omitempty"`    // eq/not_null/in_state/...
    Value       any    `yaml:"value,omitempty"`       // 期望值
}

// JourneyParticipant 场景参与主体
type JourneyParticipant struct {
    Role        string `yaml:"role"`                  // 业务角色（申请人、审批人、执行人）
    EntityType  string `yaml:"entity_type,omitempty"` // 实体类型（如 User、OrganizationUnit）
    Required    bool   `yaml:"required"`              // 是否必需
}

// JourneyStageDef 场景阶段
type JourneyStageDef struct {
    ID          string              `yaml:"id"`
    Name        string              `yaml:"name"`
    Description string              `yaml:"description,omitempty"`
    
    // 阶段激活条件
    Conditions  []JourneyCondition  `yaml:"conditions,omitempty"`
    
    // 阶段内执行的能力或编排
    Capabilities []string           `yaml:"capabilities,omitempty"` // 引用 LegacyScenarioPolicyDef.ID
    Orchestrations []string         `yaml:"orchestrations,omitempty"` // 引用 OrchestrationDef.ID
    
    // 等待条件（可选）
    WaitFor     *JourneyWaitDef     `yaml:"wait_for,omitempty"`
    
    // 阶段完成标准
    CompletionCriteria []SuccessCriterion `yaml:"completion_criteria,omitempty"`
    
    // 下一阶段
    NextStages  []string            `yaml:"next_stages,omitempty"` // 可能有多个（条件分支）
}

// JourneyWaitDef 等待声明（设计时声明，运行时需持久化支持）
type JourneyWaitDef struct {
    WaitType    string `yaml:"wait_type"`            // event/human_decision/external_system
    EventType   string `yaml:"event_type,omitempty"` // wait_type=event 时指定
    Description string `yaml:"description,omitempty"`
    TimeoutRef  string `yaml:"timeout_ref,omitempty"` // 引用 JourneyTimeout.ID
}

// JourneyBranchDef 备选流程
type JourneyBranchDef struct {
    ID          string             `yaml:"id"`
    Name        string             `yaml:"name"`
    Condition   []JourneyCondition `yaml:"condition"`     // 分支激活条件
    Stages      []string           `yaml:"stages"`        // 引用 JourneyStageDef.ID
}

// JourneyExceptionDef 异常流程
type JourneyExceptionDef struct {
    ID          string             `yaml:"id"`
    Name        string             `yaml:"name"`
    TriggerOn   string             `yaml:"trigger_on"`    // timeout/validation_failure/external_error
    Handler     string             `yaml:"handler"`       // rollback/compensate/escalate/manual_intervention
    Description string             `yaml:"description,omitempty"`
}

// JourneyTimeout 超时声明
type JourneyTimeout struct {
    ID          string `yaml:"id"`
    Stage       string `yaml:"stage"`               // 引用 JourneyStageDef.ID
    Duration    string `yaml:"duration"`            // ISO 8601 duration (如 P2D = 2天)
    Action      string `yaml:"action"`              // escalate/fail/notify
    EscalateTo  string `yaml:"escalate_to,omitempty"` // 升级目标角色
}

// JourneyCondition 通用条件声明
type JourneyCondition struct {
    Field    string `yaml:"field"`
    Operator string `yaml:"operator"` // eq/ne/in/not_null/in_state/...
    Value    any    `yaml:"value,omitempty"`
}
```

### JourneyInstance（运行时执行实例）

```go
// JourneyInstance Journey 执行实例 — 持续推进中的场景上下文。
// 不在 schema 层定义（运行时产物），但类型放这里供运行时和存储使用。
type JourneyInstance struct {
    ID               string            `json:"id"`
    JourneyDefID     string            `json:"journey_def_id"`
    BoundObjectID    string            `json:"bound_object_id"`    // entity_type:entity_id
    
    // 进度
    CurrentStage     string            `json:"current_stage"`      // 当前阶段 ID
    Status           JourneyStatus     `json:"status"`
    
    // 等待状态（如果有）
    WaitingFor       *JourneyWaitState `json:"waiting_for,omitempty"`
    
    // 执行历史
    ExecutionLog     []JourneyLogEntry `json:"execution_log"`
    
    // 决策与人工介入
    Decisions        []JourneyDecision `json:"decisions,omitempty"`
    
    // 子任务（如果有）
    SubTasks         []string          `json:"sub_tasks,omitempty"` // 引用其他 JourneyInstance.ID 或 TaskID
    
    // 上下文快照
    ContextSnapshot  map[string]any    `json:"context_snapshot,omitempty"`
    
    // 时间戳
    StartedAt        string            `json:"started_at"`
    CompletedAt      string            `json:"completed_at,omitempty"`
    LastUpdatedAt    string            `json:"last_updated_at"`
}

// JourneyStatus 场景执行状态
type JourneyStatus string

const (
    JourneyStatusActive    JourneyStatus = "active"     // 进行中
    JourneyStatusWaiting   JourneyStatus = "waiting"    // 等待中（事件/人工/外部系统）
    JourneyStatusCompleted JourneyStatus = "completed"  // 已完成
    JourneyStatusFailed    JourneyStatus = "failed"     // 失败
    JourneyStat  usCancelled JourneyStatus = "cancelled" // 已取消
    JourneyStatusEscalated JourneyStatus = "escalated"  // 已升级
)

// JourneyWaitState 等待状态
type JourneyWaitState struct {
    WaitType    string `json:"wait_type"`
    WaitingSince string `json:"waiting_since"`
    TimeoutAt    string `json:"timeout_at,omitempty"`
    Description  string `json:"description,omitempty"`
}

// JourneyLogEntry 执行日志条目
type JourneyLogEntry struct {
    Timestamp   string `json:"timestamp"`
    Stage       string `json:"stage"`
    EventType   string `json:"event_type"` // stage_entered/stage_completed/capability_activated/decision_made/escalated
    Details     string `json:"details,omitempty"`
    ActorID     string `json:"actor_id,omitempty"` // 谁触发的（系统/用户）
}

// JourneyDecision 决策记录
type JourneyDecision struct {
    ID          string `json:"id"`
    Timestamp   string `json:"timestamp"`
    Stage       string `json:"stage"`
    DecisionType string `json:"decision_type"` // approve/reject/escalate/modify
    DecisionBy   string `json:"decision_by"`   // 决策人 ID
    Rationale    string `json:"rationale,omitempty"`
    Evidence     []string `json:"evidence,omitempty"` // 证据引用
}
```

## 与现有模型的关系

| 现有模型 | Journey 如何使用它 |
|---|---|
| **EntityDef** | `BoundObjectType` 引用，Journey 围绕它推进 |
| **LegacyScenarioPolicyDef** | `JourneyStageDef.Capabilities` 引用，阶段内激活能力 |
| **OrchestrationDef** | `JourneyStageDef.Orchestrations` 引用，阶段内执行管道 |
| **EventTypeDef** | `JourneyWaitDef.EventType` 引用，等待特定事件 |
| **LogicDef** | 通过 Capability 或 Orchestration 间接使用 |
| **ActionDef** | 通过 Capability 或 Orchestration 间接使用 |

## 不直接注入运行时的部分

以下是**设计时声明**，需要配套的运行时能力才能真正执行：

1. **WaitFor（等待）** - 需要持久化等待状态、事件关联、恢复机制
2. **Timeouts（超时）** - 需要定时器、触发器、升级流程
3. **ExceptionFlows（异常流程）** - 需要补偿事务、回滚机制、人工介入接口
4. **Preconditions/Postconditions** - 区分"动作承诺的效果"和"执行后验证的条件"

第一批实现时，这些可以先作为**设计约束和文档**，运行时暂不完全支持。重点是建立 Journey 模型本身，以及它与 Entity、Capability、Orchestration 的关系。

## 迁移路径

1. **Schema 定义** - 增加 JourneyDef 和 JourneyInstance 类型
2. **加载器支持** - 解析 `journeys.yaml`，构建 Journey 定义
3. **校验** - 闭合校验（引用的 Entity、Capability、Orchestration 必须存在）
4. **运行时（简化版）** - 先支持线性 Journey（无等待、无分支），证明模型可用
5. **运行时（完整版）** - 逐步增加等待、超时、异常流程支持

## 示例

```yaml
journeys:
  - id: contract_renewal
    name: 合同续约
    alias: 合同续约场景
    bound_object_type: Contract
    objective: 完成合同续约流程，确保业务连续性
    
    success_criteria:
      - description: 合同状态变更为已续约
        field: status
        operator: eq
        value: renewed
      - description: 新合同条款已确认
        field: renewal_terms_confirmed
        operator: eq
        value: true
    
    participants:
      - role: contract_owner
        entity_type: User
        required: true
      - role: approver
        entity_type: User
        required: true
      - role: legal_reviewer
        entity_type: User
        required: false
    
    stages:
      - id: initiate
        name: 启动续约
        conditions:
          - field: expiry_date
            operator: within_days
            value: 90
        capabilities:
          - check_renewal_eligibility
        completion_criteria:
          - field: renewal_initiated
            operator: eq
            value: true
        next_stages:
          - review_terms
      
      - id: review_terms
        name: 审阅条款
        orchestrations:
          - extract_contract_terms
        wait_for:
          wait_type: human_decision
          description: 等待合同负责人审阅并确认条款
          timeout_ref: review_timeout
        completion_criteria:
          - field: terms_reviewed
            operator: eq
            value: true
        next_stages:
          - approval
      
      - id: approval
        name: 审批
        capabilities:
          - route_for_approval
        wait_for:
          wait_type: event
          event_type: approval_decision_made
          timeout_ref: approval_timeout
        completion_criteria:
          - field: approval_status
            operator: eq
            value: approved
        next_stages:
          - finalize
      
      - id: finalize
        name: 完成续约
        capabilities:
          - finalize_contract_renewal
        completion_criteria:
          - field: status
            operator: eq
            value: renewed
    
    timeouts:
      - id: review_timeout
        stage: review_terms
        duration: P7D
        action: escalate
        escalate_to: contract_manager
      
      - id: approval_timeout
        stage: approval
        duration: P3D
        action: escalate
        escalate_to: department_head
    
    exception_flows:
      - id: approval_rejected
        name: 审批被拒绝
        trigger_on: approval_decision_made.decision=rejected
        handler: manual_intervention
        description: 审批被拒绝，需要人工介入处理
```

## 设计原则

1. **Journey 围绕业务对象，不围绕客户** - 绑定具体业务事项
2. **Journey 是持续推进的执行框架** - 不仅是观察视角
3. **设计时声明与运行时能力分离** - 先建模型，逐步实现运行时
4. **与 Capability 和 Orchestration 协同** - Journey 编排它们，而不是替代它们
