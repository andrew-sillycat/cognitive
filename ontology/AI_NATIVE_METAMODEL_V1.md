# AI Native 元模型与原语规范 v1

日期：2026-09-28  
状态：目标设计基线  
适用范围：Cognitive Ontology、Context Engine、Journey Runtime、Execution Gateway、领域包与解决方案包

## 1. 结论

Cognitive 的稳定语义内核由九个基础原语组成：

```text
Object / Property / Relation / Event
Function / Logic / Policy / Action / Evidence
```

`JourneyDefinition` 是使用这些原语描述长期业务生命周期的组合模型，不是第十个基础原语。

平台还需要 Workspace、DomainRelease、Solution、ResourceBinding 和运行时记录，但它们分别属于建设治理、发布装配、技术接入和执行记录，不进入业务本体原语集合。

目标模型明确作出以下取舍：

- 不保留一等 旧场景策略记录。系统“当前能做什么”由 Function、Action、Journey 状态、Policy 和权限即时计算。
- 不保留一等 `OrchestrationDef`。动态调用顺序由运行时 `ExecutionPlan` 表达。
- 不引入 `ProcedureDef`。稳定步骤先直接放在 Journey 中引用 Action；只有将来出现明确且重复的维护成本时再评估。
- `Guard` 不是独立原语，而是 Policy、状态、证据、幂等和风险约束在一次执行上的联合判定。
- `Memory` 不是独立原语，而是事实、事件和证据的受治理读写契约。
- `JourneyInstance` 不进入 TBox Schema，属于运行时。

## 2. 设计目标

该元模型服务于五个目标：

1. 用稳定、少量的语义原语表达企业业务语言。
2. 支持从一个真实业务问题开始逐步建设，而非预先建设全量企业本体。
3. 让 AI 的判断和行动受到事实、权限、策略、证据和风险控制。
4. 让不同 CRM、ERP、MCP 和内部系统通过稳定语义契约接入。
5. 让所有发布和运行结果可审计、可重放、可回退。

## 3. 分层模型

```text
建设治理层
  Tenant / Workspace / Domain / Draft / Review

语义定义层（TBox）
  Object / Property / Relation / Event
  Function / Logic / Policy / Action / Evidence
  JourneyDefinition

发布装配层
  DomainRelease / SemanticContract / SolutionVersion

技术接入层
  BusinessResource / Interface / ResourceBinding

运行时层（ABox + ADP）
  ObjectRecord / RelationRecord / EventRecord / EvidenceRecord
  JourneyInstance / DecisionRecord / ActionProposal / GuardDecision
  ExecutionPlan / ActionReceipt / OutcomeEvent / MemoryWrite

派生层
  当前状态、可用操作、搜索索引、图投影、向量索引、统计视图
```

上层可以引用下层发布的稳定契约。运行时实例、缓存和投影不得反向混入 TBox。

## 4. 通用定义信封

每个可发布定义使用相同的最小信封：

```yaml
id: sales.opportunity
kind: Object
name: 商机
description: 一次可独立推进和归因的销售事项
domain: sales
lifecycle: active
tags: [crm, sales]
source_refs: [evidence://sales-handbook/section-3]
```

字段语义：

| 字段 | 要求 | 说明 |
|---|---|---|
| `id` | 必填 | 在所属 Domain 内稳定且唯一，发布后不可改名复用 |
| `kind` | 必填 | 九个原语之一，或 `JourneyDefinition` |
| `name` | 必填 | 面向业务人员的名称 |
| `description` | 必填 | 业务定义与边界，不写技术实现 |
| `domain` | 必填 | 语义所有权边界 |
| `lifecycle` | 必填 | `candidate / experimental / active / deprecated` |
| `tags` | 可选 | 检索与分类，不参与核心语义判断 |
| `source_refs` | 必填 | 定义依据的 Evidence 引用；实验定义可暂缺但不能发布为 active |

版本由 `DomainRelease` 固定。跨领域引用必须包含发布边界，例如：

```text
domain://customer@1.3/object/customer.customer
```

草稿内可使用短引用；发布编译时必须解析成不可变引用。

## 5. 九个基础原语

### 5.1 Object

`Object` 表示具有稳定身份、属性和生命周期的业务事物。

典型对象包括 Customer、Opportunity、Contract、Order、Case、Product 和 OrganizationUnit。

最小定义：

```yaml
id: sales.opportunity
kind: Object
name: 商机
identity:
  fields: [opportunity_id]
  primary_display: name
properties:
  - ref: sales.opportunity.stage
  - ref: sales.opportunity.amount
lifecycle_states: [open, won, lost]
```

约束：

- Object 必须有稳定身份；只有描述性内容而没有业务身份的材料应作为 Evidence 或文档资源。
- Object 类型生命周期与 Object 实例状态是两回事。
- 外部系统中的同一对象通过 Identity Mapping 合并，不以来源系统主键直接充当全局身份。
- Journey 的 `tracked_object_type` 必须引用具有稳定身份的 Object。

### 5.2 Property

`Property` 描述 Object、Relation 或 Event 的一个有类型语义特征。

```yaml
id: sales.opportunity.amount
kind: Property
name: 预计金额
owner_ref: sales.opportunity
value_type: decimal
unit: CNY
cardinality: one
required: false
sensitivity: confidential
```

约束：

- Property 是语义原语，但物理 Schema 中可以内嵌在所属 Object、Relation 或 Event 内，不要求独立表。
- 必须区分未知值、空值、零值和否定值。
- 枚举值应引用 Dictionary 或受控值集，不能让不同来源自行发明状态值。
- 实例值必须带来源、观察时间、有效时间和证据引用。

### 5.3 Relation

`Relation` 描述两个 Object 之间有类型、有方向、可验证的业务连接。

```yaml
id: sales.customer_owns_opportunity
kind: Relation
name: 客户拥有商机
source_object_ref: customer.customer
target_object_ref: sales.opportunity
cardinality: one_to_many
direction: directed
properties: []
evidence_required: true
```

约束：

- Relation 必须声明起点、终点、基数和方向。
- 可推导关系必须声明推导 Logic 和原始证据，不能把模型猜测直接写成已确认关系。
- 跨领域 Relation 由明确 Domain 拥有；它引用其他领域导出的 Object 契约。
- Relation 实例应支持有效时间，避免覆盖历史组织关系或责任关系。

### 5.4 Event

`Event` 表示在某个时间已经发生的业务事实。

```yaml
id: sales.opportunity_stage_changed
kind: Event
name: 商机阶段已变化
subject_roles:
  - role: opportunity
    object_ref: sales.opportunity
    required: true
payload:
  - name: from_stage
    type: string
  - name: to_stage
    type: string
evidence_required: true
```

事件实例至少包含：

```text
event_id
event_type_ref
tenant_id
subject_refs
tracked_object_ref
occurred_at
recorded_at
actor_ref
source_ref
payload
evidence_refs
idempotency_key
```

约束：

- Event 采用追加写，不能通过覆盖记录篡改历史。
- `occurred_at` 与 `recorded_at` 必须分开。
- 状态转换由 Event 和 Evidence 推导；`current_state` 只是投影。
- ActionProposal 不是业务成功事件，只有执行回执确认结果后才能产生 OutcomeEvent。

### 5.5 Function

`Function` 表示可调用、无业务副作用的计算或查询。

```yaml
id: sales.search_opportunities
kind: Function
name: 查询商机
mode: query
inputs:
  - name: owner_ref
    type: ObjectRef
outputs:
  type: sales.opportunity[]
reads: [sales.opportunity]
risk:
  level: medium
  effect: read
  data_classification: confidential
  max_records: 100
```

`mode` 取值：

- `compute`：纯计算，不访问外部可变状态。
- `query`：读取外部或内部事实，不改变业务状态。

约束：

- Function 不得产生业务副作用。
- 查询虽不写数据，仍必须执行字段、对象范围、敏感级别和返回数量控制。
- Function 定义描述业务输入输出；HTTP、MCP、SQL 等实现放在 ResourceBinding。
- 产生副作用的操作必须定义为 Action，不能伪装成 Function。

### 5.6 Logic

`Logic` 表示从事实推导结论、评分、分类、校验或风险判断的知识单元。

```yaml
id: sales.opportunity_stalled
kind: Logic
name: 商机停滞判断
intent: 判断商机是否长期没有有效推进
logic_type: inference
inputs:
  - sales.opportunity.stage
  - sales.activity.occurred_at
resolution:
  kind: deterministic
expression: days_since(last_effective_activity) > 14
output:
  type: boolean
evidence:
  required: true
```

约束：

- Logic 回答“如何从事实得到结论”，Function 回答“调用什么计算或查询”。
- `reasoning` 类型 Logic 可由模型提出候选，但必须记录输入、模型版本、证据、置信度和裁决结果。
- `deterministic` Logic 必须具有可执行表达式或决策表。
- 缺失值保持 unknown，不能默认为 false 或零。
- 高风险资格、价格、权限和不可逆决策不能仅由模型裁决。

### 5.7 Policy

`Policy` 表示必须遵守的授权规则或业务约束。

Policy 分为两类，但使用同一个基础原语：

```text
authorization：谁可以对什么资源执行什么操作
business：在什么业务条件下允许、禁止或要求某行为
```

授权示例：

```yaml
id: sales.owner_can_update_opportunity
kind: Policy
policy_kind: authorization
effect: allow
subject:
  roles: [sales]
resource:
  object_ref: sales.opportunity
  condition: resource.owner_id == subject.user_id
operations: [sales.update_opportunity]
```

业务约束示例：

```yaml
id: contract.large_discount_requires_approval
kind: Policy
policy_kind: business
effect: require_approval
applies_to: contract.submit_discount
condition: discount_rate > 0.15
approval:
  roles: [sales_manager]
  count: 1
```

约束：

- Keycloak 管理身份、用户组、角色分配和 JWT；Cognitive Policy 管理业务资源、对象范围、属性范围、事实行和 Action 授权。
- `deny` 优先于 `allow`；无法确定时默认拒绝。
- 授权 Policy 与业务 Policy 必须分别判定，并同时通过。
- Guard 是这些 Policy 在具体对象、Journey 状态和参数上的运行结果。

### 5.8 Action

`Action` 表示会改变业务状态或对外产生可观察影响的操作。

```yaml
id: sales.create_followup_task
kind: Action
name: 创建跟进任务
target_object_ref: sales.opportunity
inputs:
  - name: opportunity_ref
    type: ObjectRef
  - name: due_at
    type: datetime
precondition_logic_refs: [sales.opportunity_stalled]
policy_refs: [sales.owner_can_update_opportunity]
expected_events: [sales.followup_task_created]
idempotency:
  required: true
  key_fields: [opportunity_ref, due_at]
risk:
  level: medium
  effect: create
  scope: single
  reversibility: reversible
```

约束：

- Action 只描述业务动作、输入、预期效果和治理要求，不包含 Prompt、HTTP 重试或工具调用链。
- Action 必须先形成 ActionProposal，再经过权限、状态、业务、证据、幂等和风险 Guard。
- Action 成功必须由目标系统回执确认。
- 每次执行必须产生 ActionReceipt；成功或失败再映射为 OutcomeEvent。
- 高风险 Action 的审批必须绑定具体对象、参数、版本和有效期，不能使用笼统长期授权。

### 5.9 Evidence

`Evidence` 表示支持事实、关系、判断、授权、行动结果或状态转换的可追溯依据。

Evidence 类型定义：

```yaml
id: crm.api_receipt
kind: Evidence
name: CRM API 回执
media_type: application/json
retention: P3Y
integrity:
  content_hash_required: true
sensitivity: confidential
```

Evidence 实例至少包含：

```text
evidence_id
evidence_type_ref
source_uri
source_system
content_hash
captured_at
valid_from / valid_to
subject_refs
access_level
excerpt_or_location
```

约束：

- Evidence 定义描述证据类型；EvidenceRecord 表示一次具体证据。
- Cognitive 默认保存引用、位置、摘要和哈希；只有审计、离线运行或来源不稳定时才复制原文。
- Evidence 不能只保存模型摘要，必须能够回到原始记录、文件片段、时间范围或 API 回执。
- 证据过期、撤销或权限不可用时，依赖它的判断必须重新评估。

## 6. 原语之间的稳定关系

```text
Object
  ├── owns Property
  └── participates in Relation

Event + Evidence
        ↓
Function / Logic
        ↓
Policy decision
        ↓
ActionProposal
        ↓
GuardDecision
        ↓
ActionReceipt
        ↓
OutcomeEvent + Evidence
```

合法引用方向：

| 来源 | 可引用 |
|---|---|
| Object | Property、生命周期状态 |
| Relation | Object、Property、Evidence |
| Event | Object、Property、Evidence |
| Function | Object、Property、Relation、Evidence |
| Logic | Object、Property、Relation、Event、Function、Evidence |
| Policy | Object、Property、Relation、Logic、Function、Action、Evidence |
| Action | Object、Function、Logic、Policy、Event、Evidence |
| JourneyDefinition | 所有九个原语 |

引用形成环时必须由模型检查器拒绝或要求明确的分阶段求值策略。

## 7. JourneyDefinition 组合模型

Journey 表示围绕一个长期存在的业务对象，为实现明确结果而持续运行的业务生命周期。

它由十一个契约组成。

### 7.1 Identity Contract

```yaml
identity:
  subject_type_ref: customer.customer
  tracked_object_type_ref: sales.opportunity
  identity_rule: tracked_object.identity
  cardinality: one_active_per_object
  concurrency_key_fields: []
```

- `subject_ref` 表示 Journey 为谁服务，通常是客户。
- `tracked_object_ref` 表示唯一被持续推进的业务对象。
- 同一客户存在多次或并发事项时，应使用 Opportunity、PurchaseMatter、Order、Contract 或 Case 等独立对象。

### 7.2 Goal Contract

```yaml
goal:
  objective: 推动有效商机得到及时跟进并形成明确结果
  business_value: 降低商机无效停滞率
  owner_role: sales_owner
  service_level: P2D
  non_goals: [自动承诺价格, 自动签署合同]
```

### 7.3 Activation Contract

声明触发事件、可选意图线索、对象要求、入口条件、抑制条件、去重窗口和已有实例恢复规则。意图只召回候选 Journey，不能单独决定启动。

### 7.4 Lifecycle Contract

每个状态必须声明：

```text
id
entry_event_refs
entry_evidence_refs
allowed_action_refs
transition rules
wait conditions
timeout / retry
unknown / blocked handling
terminal kind
```

状态转换必须由 Event 和 Evidence 驱动；`current_state` 只是事件投影。

### 7.5 Context Contract

声明当前阶段最少需要读取的对象字段、关系路径、最近事件、知识、Policy、工具、权限、排除项、敏感字段和最大时效。

Context Engine 只能按契约构造最小上下文，不能把整个 Workspace 或客户全量数据交给模型。

### 7.6 Decision Contract

声明确定性资格规则、模型可提出的候选、未知值处理、必需证据、置信度、人工裁决条件及需要固定的 Logic、Policy 和模型版本。

### 7.7 Action Contract

按 Journey 状态声明允许提出的 Action、参数来源、成功与失败事件、幂等规则、超时、补偿和审批要求。

### 7.8 Guard Contract

每次执行至少检查：

1. 主体身份与授权 Policy。
2. Journey 和 tracked object 当前状态。
3. 业务 Policy 与 Logic。
4. 必需 Evidence 的存在、有效性和版本。
5. 参数与审批内容是否一致。
6. 幂等与重复执行。
7. Action 与 Binding 风险控制。
8. 外部目标系统约束。

### 7.9 Completion Contract

分别声明 success、failure、cancellation、escalation、所需 Evidence 和终态 OutcomeEvent。动作已经提出、模型认为成功或对象状态缺乏证据时，都不能判定 Journey 完成。

### 7.10 Memory Contract

声明：

```text
读什么
何时写
写什么事实
写到哪个 Object
需要什么 Evidence
有效时间和过期策略
合并与冲突策略
敏感级别
版本策略
```

长期记忆只保存未来决策会复用的事实，不把完整聊天记录直接当作业务事实。

### 7.11 Evaluation and Release Contract

至少评测状态转换覆盖、事件幂等、证据绑定、候选召回、资格判断、Guard 误放行与误拒绝、执行错误、业务结果和固定输入回放一致性。

发布时固定 Ontology、Journey、Logic、Policy、Knowledge、Model 和 ResourceBinding 的版本摘要。

## 8. Journey 运行时契约

以下都是运行时记录，不是本体原语：

| 契约 | 作用 |
|---|---|
| `JourneyInstance` | 一个 tracked object 上的长期运行实例 |
| `DecisionCandidate` | Logic 或模型提出的判断候选 |
| `DecisionRecord` | 最终裁决、依据和版本快照 |
| `ActionProposal` | 尚未授权和执行的动作建议 |
| `GuardDecision` | 各项 Guard 的允许、拒绝和原因 |
| `ExecutionPlan` | 本次激活所需的临时调用顺序 |
| `ActionReceipt` | 目标系统返回的原始执行结果 |
| `OutcomeEvent` | 根据回执确认的业务结果事件 |
| `MemoryWrite` | 有证据支持的长期事实写入记录 |

完整执行链固定为：

```text
ActionProposal
  -> GuardDecision
  -> ExecutionPlan
  -> ActionReceipt
  -> OutcomeEvent
  -> MemoryWrite
```

`ExecutionPlan` 可以动态生成，不发布到 TBox，也不升级为 OrchestrationDef。

JourneyInstance 唯一性至少包含：

```text
tenant_id
+ journey_definition_ref
+ tracked_object_ref
+ concurrency_key
```

运行状态建议固定为：

```text
active | waiting | blocked | completion_pending_sync |
completed | failed | cancelled | escalated
```

## 9. 建设与发布元模型

这些模型是平台控制面，不是业务语义原语。

### 9.1 Tenant

企业安全和数据隔离边界。Tenant 保存身份域、环境、密钥边界和激活的 SolutionVersion。

### 9.2 Workspace

本体建设、资料接入、候选定义、协作、试验、评审和发布准备的可变工作区。

```text
Workspace 不是业务数据隔离边界
Workspace 不是 Domain 所有权边界
Workspace 不是 Journey 运行容器
```

首期每个 Tenant 自动创建 Default Workspace，前端可以隐藏切换入口。出现并行团队、重大版本、外部协作或沙箱需求时再开放多个 Workspace。

### 9.3 Domain

语义所有权和发布边界。每个定义只有一个 owning Domain。跨 Domain 只能引用对方 SemanticContract 导出的定义。

### 9.4 DomainRelease

某个 Domain 的不可变发布快照，包含定义、依赖、导出契约、内容哈希、评测结果和来源证据。

```text
Draft -> Validate -> Review -> DomainRelease
```

发布后不能原地修改，只能产生新版本。

### 9.5 SolutionVersion

选择并锁定多个 DomainRelease、JourneyDefinition、ResourceBinding 和运行配置，形成一个可激活、可回退的交付单元。

```text
Customer Domain 1.3
+ Sales Domain 1.4
+ Contract Domain 1.1
+ Sales Journey Pack 1.0
= Sales Intelligence Solution 2.0
```

运行时依赖 Tenant、SolutionVersion、DomainRelease 和 JourneyDefinitionVersion，不依赖 Workspace 草稿。

## 10. 企业资源与统一执行网关

企业能力不建成 旧场景策略记录。技术系统按资源和绑定管理。

### 10.1 BusinessResource

表示可连接的技术资源：MCP Server、REST API、RPC、消息队列、数据库查询、内部服务或 SaaS Connector。

```yaml
id: crm.twenty
kind: BusinessResource
resource_type: rest_api
owner: sales_platform
environment: production
credential_ref: secret://tenant-a/twenty
```

### 10.2 ResourceBinding

把稳定语义 Function 或 Action 绑定到具体技术实现。

```yaml
id: binding.sales.create_followup.twenty
semantic_ref: sales.create_followup_task
resource_ref: crm.twenty
protocol: http
operation: POST /tasks
input_mapping_ref: map.create_followup_request
receipt_mapping_ref: map.create_followup_receipt
risk:
  level: medium
  effect: create
```

同一个 Action 可针对 Salesforce、Twenty 或自研 CRM 配置不同 Binding，Journey 不感知供应商。

### 10.3 Execution Gateway

统一逻辑入口负责：

- 资源注册、Tenant 和环境路由。
- Keycloak 身份传递或服务账号换取。
- 凭据托管、允许名单和网络控制。
- 输入输出 Schema 校验。
- 超时、重试、限流、熔断和幂等。
- 原始请求与回执审计。
- 敏感字段脱敏。
- Receipt 到 OutcomeEvent 和 Evidence 的映射。

它不负责 Journey 状态、业务决策、本体定义或模型 Prompt。

首期可以作为 Cognitive 平台内部模块实现，由 `platform`、`foundry` 和 `aip` 按职责承载：

```text
ResourceRegistry
BindingResolver
Executor
  |- MCPAdapter
  `- HTTPAdapter
```

出现独立扩缩容、网络隔离或多团队运维需求后再拆成单独服务。

## 11. 操作风险模型

风险是 Function、Action 和 ResourceBinding 的正交属性，不是新的 Capability 类型。

### 11.1 操作性质

```text
Logic                 内部推导
Function.compute      纯计算
Function.query        无业务写入的查询
Action                有业务副作用或外部影响
```

### 11.2 风险维度

```text
effect: read / create / update / delete / execute
scope: single / bounded / bulk / global
reversibility: reversible / compensatable / irreversible / not_applicable
data_classification: public / internal / confidential / restricted
external_impact: none / communication / financial / legal / security
```

### 11.3 风险等级与默认控制

| 等级 | 示例 | 默认控制 |
|---|---|---|
| `low` | 纯计算、读取公开数据 | 鉴权后自动执行 |
| `medium` | 敏感查询、单条可撤销写入 | 范围控制、审计、限流、幂等 |
| `high` | 批量写入、对外通知、审批状态变化 | 明确 Guard，通常需要人工确认 |
| `critical` | 付款、删除、权限变更、法律承诺 | 双人审批或仅人工执行 |

最终控制取语义定义与技术 Binding 中更严格的一方。未声明副作用或风险的工具默认禁止生产执行；新发现的 MCP Tool 只能先进入沙箱。

执行条件为：

```text
允许执行
= 身份授权
& Journey 当前状态允许
& 业务 Policy 允许
& Evidence 满足
& 风险控制满足
& Binding 可执行
& 幂等检查通过
```

## 12. 权限模型

权限不新增 PermissionDef 或 RoleDef 原语。

```text
Keycloak
  用户、组织、用户组、角色、登录、JWT

Cognitive Policy
  Subject + Resource + Operation + Scope + Condition + Effect

Runtime Enforcement
  JWT + Policy + Object facts + Journey state + request parameters
```

授权范围可以覆盖：

- Domain 和 Object 类型。
- 具体 Object 或 Relation 实例。
- Property 字段可见性和脱敏。
- 事实行过滤。
- Function 查询范围。
- Action 执行与审批。

前端只用于解释和减少无效操作，后端与 Execution Gateway 才是安全边界。每次允许和拒绝都记录主体、对象、操作、参数摘要、命中 Policy 版本和原因。

## 13. 存储逻辑

原语是语义语言，不是统一物理存储格式。存储分为五层：

| 层 | 内容 | 特征 |
|---|---|---|
| 定义库 | 九个原语、JourneyDefinition、引用 | 版本化；发布后不可变 |
| 事实层 | Object、Property、Relation 实例 | 来源、有效时间、观察时间、Evidence |
| 事件运行层 | Event、JourneyInstance、决策、回执 | 追加写、可重放 |
| 证据层 | 来源引用、文件、API 回执、内容哈希 | 可追溯、权限受控 |
| 投影索引层 | 当前状态、图、搜索、向量、统计 | 可删除、可重建 |

### 13.1 定义存储

逻辑结构：

```text
ontology_definition
  id / kind / domain / workspace_id / lifecycle
  payload / source_refs / content_hash

definition_reference
  source_definition / target_definition / reference_kind
```

### 13.2 事实存储

CRM、ERP 等系统继续作为权威来源。Cognitive 只同步当前 Journey、查询和推理需要的最小语义投影，不建设全量复制平台。

```text
ObjectRecord
  object_ref / object_type / source_identity / observed_at

PropertyFact
  object_ref / property_ref / value
  source_ref / valid_from / valid_to / observed_at / evidence_ref

RelationRecord
  relation_ref / from_object_ref / to_object_ref
  valid_from / valid_to / evidence_ref
```

不建议用万能 EAV 承载所有高频业务数据。稳定对象可以保留正常业务表或来源原生存储，通过统一语义查询层暴露。

### 13.3 事件与 Journey 存储

Event 是事实来源，Journey 当前状态是投影。运行时必须保留用于重放的定义、Logic、Policy、模型和 Binding 版本摘要。

### 13.4 证据存储

优先保存来源 URI、位置、摘要和内容哈希；实际大文件保存在来源系统或对象存储。必须支持来源不可用、撤销、过期和权限变化后的重新评估。

## 14. 渐进式本体建设

不做全量企业本体。每轮只建设一个可验证的语义切片：

```text
一个业务问题
+ 一个 tracked object
+ 最少的对象、属性和关系
+ 必要事件、Logic、Policy、Action 和 Evidence
+ 一个 Journey
```

建设流程：

```text
选择业务问题
  -> 确定 tracked object
  -> 列出回答问题所需的最少事实
  -> 映射权威来源和 Evidence
  -> 定义最小本体切片
  -> 建立 Journey
  -> 评测并发布 DomainRelease
  -> 运行并记录缺口
  -> 只扩展真实出现的缺口
```

每个候选定义必须回答：

```text
被哪个 Journey 或查询使用？
支撑哪个判断或行动？
来源和 Evidence 是什么？
由哪个 Domain 负责？
删除它会影响什么？
```

回答不出来就不进入 active 发布。

公共概念采用“重复后提升”：第一次放在当前 Domain，第二次通过明确契约复用，第三次确认稳定后再考虑提取为共享 Domain。不要预先设计企业级统一分类树。

## 15. 发布、兼容与增长治理

### 15.1 生命周期

```text
candidate -> experimental -> active -> deprecated -> removed
```

删除必须晚于所有 Solution、Journey、Binding 和运行实例的迁移。

### 15.2 兼容性检查

发布前至少检查：

- Object 身份与 Property 类型变化。
- Relation 端点、方向和基数变化。
- Event payload 与 Evidence 要求变化。
- Function 输入输出和查询范围变化。
- Logic 结果类型与未知值语义变化。
- Policy 是否扩大权限或降低控制。
- Action 输入、效果、风险和幂等变化。
- Journey 状态、转换和完成条件变化。
- Binding 的协议、凭据范围和副作用变化。

破坏性变化必须产生新的主版本，不能静默覆盖。

### 15.3 稳定增长原则

```text
内核原语保持稳定
Domain 内容持续增长
发布物不可变
运行反馈生成修订提案
AI 不直接修改 active 定义
投影和索引均可重建
```

平台衡量的不是本体条目总数，而是：

- 已跑通的真实业务问题和 Journey 数量。
- 有权威来源和 Evidence 支撑的定义比例。
- 运行中 unknown、blocked 和缺失证据的比例。
- 发布兼容性和回放一致性。
- Action Guard 误放行、误拒绝与执行错误率。
- 运行反馈形成并闭环的修订数量。

## 16. 最小端到端示例

业务目标：识别长期未推进的商机，并创建跟进任务。

```text
Objects
  Customer
  Opportunity
  SalesActivity

Relation
  Customer owns Opportunity

Events
  OpportunityCreated
  CustomerContacted
  OpportunityStageChanged
  FollowupTaskCreated

Logic
  最近 14 天无有效活动 -> OpportunityStalled

Policy
  销售只能读取和操作自己负责的 Opportunity

Function
  查询 Opportunity 最近活动

Action
  创建跟进任务

Evidence
  CRM 商机记录、活动记录、API 回执

Journey
  OpportunityFollowupJourney
```

执行过程：

```text
CRM Event
  -> 映射 Object / Event / Evidence
  -> 唤醒 OpportunityFollowupJourney
  -> Function 查询最小上下文
  -> Logic 判断停滞
  -> 生成 ActionProposal
  -> 授权 + 业务 + 风险 Guard
  -> Execution Gateway 调用当前 CRM Binding
  -> 保存 ActionReceipt
  -> 产生 FollowupTaskCreated + Evidence
  -> 推进 Journey 状态
```

第一版不需要合同、订单、产品和组织全量模型；只有该 Journey 真正需要时才增加。

## 17. 当前代码迁移要求

当前仓库仍包含以下过渡结构：

- `schema.旧场景策略记录`
- `schema.OrchestrationDef`
- `JourneyStageDef.Capabilities`
- `JourneyStageDef.Orchestrations`
- 位于 `ontology/schema` 的 `JourneyInstance` 及运行日志类型
- 以 capability/orchestration 命名的 API、前端页面、缓存和影响分析

迁移顺序：

1. 固化本规范和 JourneyDefinition v1。
2. 为 Journey 增加对 Event、Function、Logic、Policy、Action、Evidence 的直接引用。
3. 将 JourneyInstance 和执行记录交给外部 Harness 的运行时包；CognitiveFactory 只保存设计态契约、版本和发布绑定。
4. 增加 ResourceBinding、风险元数据和统一 Executor。
5. 对旧模型包提供只读兼容加载，将 Capability/Orchestration 编译为临时运行结构。
6. 迁移一个真实领域包并完成事件、证据、权限和 Action 回执闭环。
7. 前端改为本体设计、Journey 设计、运行观察和治理四个工作区。
8. 所有模型包迁移后删除旧 Schema、API 和兼容代码。

在完成迁移前，旧结构只表示兼容负担，不再作为新设计依据。

## 18. 不变量

1. 未知值不能静默变成零、false 或“未发生”。
2. 发布定义不可原地修改。
3. 状态变化必须由 Event 和 Evidence 支撑。
4. 模型只能提出候选，不能绕过授权、Policy、Guard 和目标系统约束。
5. ActionProposal 不等于 Action 成功。
6. 每次外部执行必须有 Receipt、幂等键和版本快照。
7. 高风险操作的审批必须绑定具体参数。
8. Journey 定义与 Journey 实例必须分离。
9. Workspace 草稿不能被生产运行时直接消费。
10. 外部系统保持其权威性，Cognitive 只保存必要语义投影和证据。
11. 跨 Domain 只引用已发布 SemanticContract。
12. 缓存、搜索、图和向量索引必须可由事实与发布物重建。

该规范是后续 Go Schema、模型包格式、API、前端信息架构和迁移计划的共同基线。
