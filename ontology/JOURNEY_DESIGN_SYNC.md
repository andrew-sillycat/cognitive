# Journey 设计同步给本体工程

日期：2026-09-27  
状态：设计基线，供 Ontology、AIP、ADP、Context Engine 和 Harness 对齐

## 1. 一句话定义

**Journey 是围绕一个长期存在的业务对象，为实现明确业务结果而持续运行的、可执行、可审查、可演化的业务行为定义。**

Journey 不是流程图、页面流、功能按钮、一次性任务、单条规则或单个事件处理器。它把业务目标编译成运行契约：什么时候开始，当前处于什么阶段，需要读取什么上下文，允许提出什么动作，什么条件下可以执行，什么证据证明完成，以及完成后向业务对象写回什么。

## 2. 最重要的设计结论

1. `JourneyDefinition` 是版本化的业务定义，`JourneyInstance` 是某个对象上的长期运行实例，两者必须分开。
2. 每个 Journey Instance 只跟踪一个主业务对象，避免业务人员设计网状 Journey。
3. 客户可以是 Journey 的中心对象，不能规定“绑定对象绝不能是客户”。
4. 当同一客户可能同时或反复发生同类事项时，Journey 应跟踪独立的事项对象，例如购车事项、订单、合同、保单、售后案件；该事项通过关系指向客户。
5. 事件负责启动、唤醒或推进 Journey，本身不是 Journey 的绑定对象。
6. Journey 的阶段、业务对象状态、运行状态是三种不同概念，不能混成一个 `status`。
7. 意图识别只负责召回候选 Journey；对象身份、当前实例、适用条件和发布版本共同决定最终路由。
8. 模型只能提出判断和动作候选；Action Guard、权限系统和目标业务系统决定能否执行。
9. Journey 必须同时声明完成契约和记忆契约，否则系统既不知道何时结束，也不知道结束后沉淀什么。
10. Journey 之间通过业务对象、事实和事件协同，不建立业务人员需要手工维护的 Journey 网。

## 3. Journey 应绑定什么对象

### 3.1 两个引用，解决“客户中心”和“事项生命周期”的冲突

工程契约保留两个对象引用：

- `subject_ref`：Journey 为谁服务或围绕谁理解上下文，销售与服务场景通常是客户。
- `tracked_object_ref`：Journey 真正推进其生命周期的唯一主业务对象。

二者可以指向同一个对象：

```text
客户入驻 Journey
subject_ref       = Customer:C001
tracked_object_ref = Customer:C001
```

也可以不同：

```text
客户购车 Journey
subject_ref       = Customer:C001
tracked_object_ref = PurchaseMatter:PM009
```

这样仍然以客户为中心，但不会把多次购车、多个订单、多个合同的状态全部塞进 Customer。

### 3.2 主业务对象的准入条件

一个对象类型适合被 Journey 跟踪，至少满足：

1. 有稳定身份，可跨事件持续定位。
2. 存续时间长于一次请求或一次函数调用。
3. 有可观察的生命周期、目标进展或责任状态。
4. 成功、失败、取消或升级可以归因到它。
5. 相关事件和证据能够关联到它。

第一版建议校验：`tracked_object_type` 必须引用具有 identity 和 lifecycle states 的 `EntityTypeDef`。如果业务确实需要长期推进，但当前只有零散事件，先在本体中补一个 Matter/Case 类型，再创建 Journey。

### 3.3 哪些对象通常拥有 Journey

| 类型 | 典型 Journey | 说明 |
|---|---|---|
| Customer | 客户入驻、客户恢复、关系培育 | 目标确实改变客户整体关系时可直接绑定 |
| PurchaseMatter / Opportunity | 购车决策、商机推进 | 是“某个客户的一次购车事项”，不是客户本人 |
| Order | 订单履约、异常恢复 | 有独立编号、责任和履约状态 |
| Contract / Subscription | 签约、续约、取消挽留 | 同一客户可有多份合同或订阅 |
| Claim / ServiceCase | 理赔、投诉、售后处理 | 独立时钟、证据和责任边界 |
| LoanApplication | 贷款申请、授信审核 | 监管证据和审批状态独立 |
| Project | 项目交付、风险恢复 | 长周期、多参与方、明确结果 |

设备 ID、手机号、Cookie 等通常是对象身份属性或身份线索，不因“有状态”就自动成为 Journey 对象。只有当业务目标就是管理设备生命周期时，Device 才应成为主业务对象。

### 3.4 并发与唯一性

运行时不能只按客户 ID 查 Journey。实例唯一键至少包含：

```text
tenant_id
+ journey_definition_id
+ tracked_object_ref
+ concurrency_key
```

`concurrency_key` 用于表达同一对象上是否允许多个同类 Journey，例如按产品、区域、合同周期或案件批次区分。默认策略是同一对象、同一定义只能有一个非终态实例。

## 4. 三类状态必须分开

### 4.1 业务对象状态

属于本体，例如 `Order.status = signed`、`Claim.status = settled`。它表示现实业务对象发生了什么，只能由有证据的事件、人工确认或权威系统回执改变。

### 4.2 Journey 阶段

属于 Journey Definition，例如 `qualified`、`test_drive`、`quoted`、`negotiating`。它表示为了目标目前关注什么。阶段应粗粒度，不把每个工具调用画成一步。

如果业务对象生命周期已经足够表达 Journey 进展，应直接映射对象状态，避免再造一套重复状态。只有 Journey 有独立等待、决策或推进语义时，才单独维护阶段。

### 4.3 Journey 运行状态

属于 ADP 运行实例，建议固定为：

```text
active | waiting | blocked | completion_pending_sync |
completed | failed | cancelled | escalated
```

`waiting` 表示正常等待事件、时间或人工决定；`blocked` 表示缺证据、权限或外部系统异常；`completion_pending_sync` 表示业务动作已经成功，但状态、记忆或下游事件尚未完全同步。

## 5. Journey Definition 的完整契约

Journey Definition 至少由下列十一个契约组成。

### 5.1 Identity Contract

定义 Journey 跟踪谁、如何定位实例、是否允许并发：

- `subject_type`
- `tracked_object_type`
- `identity_rule`
- `concurrency_key`
- `cardinality`

### 5.2 Goal Contract

定义业务目标及价值，而不是操作步骤：

- `objective`
- `business_value`
- `owner_role`
- `service_level`
- `non_goals`

### 5.3 Activation Contract

定义何时召回、创建或唤醒：

- 触发事件类型
- 可选意图线索
- 对象类型与关系要求
- 入口条件
- 抑制条件
- 去重窗口
- 已有实例恢复规则

### 5.4 Lifecycle Contract

定义有限阶段及合法推进：

- 初始阶段
- 阶段入口证据
- 允许的下一阶段
- 推进事件
- 等待条件
- 超时和重试
- `unknown` 与 `blocked` 处理

状态转换必须由事件和证据推导；`current_stage` 只是便于查询的投影。

### 5.5 Context Contract

定义每次运行最少读取什么：

- 主对象属性与事实
- 客户或服务主体事实
- 相关对象及允许的关系路径
- 最近相关事件
- 当前政策、知识、工具和权限
- 排除项与敏感信息策略
- 最大时效和版本快照

Context Engine 按当前阶段和事件动态投影，不把客户所有数据一次性塞给模型。

### 5.6 Decision Contract

定义哪些判断由规则确定，哪些可由模型提出候选：

- 决策类型
- 输入字段及未知值处理
- 确定性资格规则
- 模型候选及置信度
- 必需证据
- 人工裁决条件
- 决策记录和规则版本

价格、权限、政策解释、资格、不可逆操作不能只由模型决定。

### 5.7 Action Contract

定义 Journey 在不同阶段可以提出什么动作：

- 引用 `ActionDef`
- 参数 Schema
- 前置条件
- 预期效果
- 成功和失败事件
- 幂等键规则
- 超时、重试和补偿方式
- 是否需要人工确认

Journey 产生 `ActionProposal`，不能直接把“模型想执行”当成“已经执行”。

### 5.8 Guard Contract

Action Guard 至少检查：

1. 调用主体身份与权限。
2. Journey 和业务对象当前状态。
3. 政策、金额、频控、时间窗口等业务限制。
4. 必需证据是否存在、有效且未过期。
5. 动作参数是否与审批内容一致。
6. 是否重复执行。
7. 外部资源和目标系统约束是否仍然成立。
8. 高风险动作是否已获得绑定到具体参数的审批。

Guard 默认 fail-closed。目标业务系统仍应执行最终约束，Guard 不能替代核心系统授权。

### 5.9 Completion Contract

完成不能只写一个 `success_event`，必须声明：

- `success`：达成目标的条件。
- `failure`：目标明确无法达成的条件。
- `cancellation`：谁可以取消以及需要什么证据。
- `escalation`：转人工后 Journey 是暂停、结束还是等待回执。
- `evidence_required`：完成判定必需的证据。
- `outcome_event`：终态后追加的标准业务事件。

状态为真但缺少证据时不能完成；动作提案成功生成也不代表业务结果成功。

### 5.10 Memory Contract

定义 Journey 读取什么长期记忆、何时写入什么、写到哪个对象，以及如何治理。详细规则见第 7 节。

### 5.11 Evaluation and Release Contract

定义发布前和运行后的评价：

- 状态转换覆盖率
- 事件去重与重放
- 证据绑定准确率
- Journey 候选召回率
- 资格判断准确率
- Action Guard 误放行与误拒绝
- 动作执行错误率
- 业务结果成功率
- 固定输入下的回放一致性

发布包必须固定 Ontology、Policy、Logic、Knowledge、Tool 和 Journey 的版本及摘要。

## 6. Journey 的召回与意图识别

Journey 不是“根据客户找到所有 Journey”，也不是“模型识别一句话后直接启动”。推荐流程：

```text
事件进入
  -> 解析租户、主体和业务对象身份
  -> 按 event_type + object_type + 当前状态召回候选定义
  -> 意图识别补充候选和置信度
  -> 查找 tracked_object 上已有活跃实例
  -> 校验入口、抑制、权限和发布版本
  -> 唤醒已有实例或创建新实例
  -> Context Engine 投影本轮上下文
```

意图线索适合处理“我要取消”“想换一辆车”之类自然语言；订单付款回执、合同到期、定时任务等场景直接由结构化事件召回，不需要意图模型。

路由结果不能只按 query 文本缓存，至少要包含租户、对象、事件、当前阶段和定义版本。

## 7. Memory Contract：Journey 完成后写什么、怎么写

### 7.1 读写范围

长期记忆只保存未来决策会复用的业务事实，不保存整段聊天作为“记忆”。可写入：

- 客户明确表达的偏好与约束。
- 已验证的身份、资格和业务事实。
- 客户或企业作出的明确承诺。
- 拒绝原因及适用范围。
- ActionReceipt 证明的业务结果。
- Journey Outcome。
- 未解决事项、到期承诺和后续责任。

原始录音、对话、截图和文档保留为 Evidence；Memory 通过 `evidence_refs` 指向它们。

### 7.2 每条写入规则必须声明

| 字段 | 含义 |
|---|---|
| `when` | 哪个事件、阶段转换或完成结果触发 |
| `target` | `subject`、`tracked_object` 或明确的关联对象角色 |
| `record_type` | fact、relation、outcome、commitment、open_item |
| `schema_ref` | 引用本体中的属性、关系或事件定义 |
| `value_from` | 从事件、决定、人工确认或回执的哪个字段取值 |
| `evidence_required` | 必需证据类型 |
| `confidence_rule` | 允许写入的置信度和来源等级 |
| `valid_time` | 事实从何时生效、何时失效 |
| `merge_policy` | append_version、supersede、reject_conflict |
| `sensitivity` | 访问级别和脱敏策略 |
| `retention` | 保留期限 |

### 7.3 写入原则

1. 明确表达、人工确认、权威系统数据或成功回执才能成为确定事实。
2. 模型推测只能保存为 claim/hypothesis，不能静默覆盖对象事实。
3. 新事实保留版本、来源和有效时间，不直接抹掉旧事实。
4. 缺失值保持 `unknown`，不能自动变成 false、0 或“未完成”。
5. 临时会话状态只保存在本次运行上下文，不进入长期记忆。
6. 写入其他对象必须通过明确的关系角色和该对象的写权限。
7. 敏感信息遵守目的限制、可见范围和保留期限。

### 7.4 完成时的受控提交

一次业务完成至少关联以下记录：

```text
ActionReceipt
  -> BusinessEvent
  -> Journey transition / Outcome
  -> Memory writes
  -> Outbox event for downstream consumers
```

本地状态、事件、Outcome、MemoryWrite 和 Outbox 应尽量在同一事务提交。外部动作无法纳入本地事务时，使用幂等键、回执和补偿流程。动作已成功但记忆或状态同步失败时，实例进入 `completion_pending_sync`，不能重复执行动作。

## 8. Journey 之间如何协同

默认不建立 Journey 到 Journey 的直接网状依赖。协同方式只有三种：

1. **共享对象事实**：一个 Journey 写入经验证事实，另一个 Journey 下一次投影时读取。
2. **业务事件**：一个 Journey 完成动作后产生标准事件，Resolver 据此唤醒另一个 Journey。
3. **父子关系**：只有在目标、责任和完成条件存在真实包含关系时使用，并用 `parent_journey_instance_id` 与 `correlation_id` 记录因果。

例如购车 Journey 成功产生 `order.created`，订单履约 Journey 按该事件和新 Order 对象启动。购车 Journey 不需要知道履约 Journey 的内部阶段。

## 9. 运行时完整闭环

```text
业务事件 / 到期唤醒 / 人工恢复
  -> Subject/Object Resolver
  -> Journey Resolver
  -> 创建或恢复 JourneyInstance
  -> Context Engine 生成最小 Context Bundle
  -> Harness 生成 DecisionCandidate / ActionProposal
  -> 确定性规则与 Action Guard 裁决
  -> 审批（如需要）
  -> Action Gateway 执行
  -> ActionReceipt
  -> 追加事件、推进状态、写入记忆
  -> 等待下一事件或按证据完成
```

一个租户可以由一个逻辑 Context Engine 服务大量 Journey Definition 和 Instance。隔离单位是 tenant、runtime package、instance 和 context snapshot，不要求每个 Journey 单独部署一个引擎进程。

## 10. 本体、AIP、ADP 和 Harness 的职责边界

| 模块 | 负责 | 不负责 |
|---|---|---|
| Ontology | 对象类型、身份、属性、关系、生命周期语义、事件类型、动作语义、政策与 Logic 定义、事实与证据契约 | 运行 Journey、调用模型、调度定时任务 |
| AIP | 从 SOP/录音/截图/讨论稿生成候选定义，补齐缺口，仿真、审查、版本和发布 | 绕过审查修改生产规则，直接执行业务动作 |
| ADP | 接收事件、创建/恢复实例、等待、定时唤醒、重试、补偿、回执、审计 | 发明对象语义和政策 |
| Context Engine | 按 Journey、对象、事件和权限投影最小上下文并保存快照 | 代替 Action Guard 授权动作 |
| Harness | 基于上下文推理，生成判断和动作候选 | 把候选当成已执行结果 |
| Action Guard | 校验权限、政策、证据、状态、参数、审批、幂等与时效 | 伪造业务系统授权或保证所有动作可回滚 |

## 11. 建议的 JourneyDefinition v1

下面是工程契约示意。字段名可按 Go 规范调整，但语义不应删减。

```yaml
journey_definition:
  schema_version: cognitive-journey/1.0
  id: customer-purchase
  version: 1.0.0
  name: 客户购车决策
  status: draft
  domain: auto-retail

  identity_contract:
    subject_type: Customer
    tracked_object_type: PurchaseMatter
    identity_rule: PurchaseMatter.id
    concurrency_key: [subject_ref, product_line, purchase_cycle]
    cardinality: one_active_per_key

  goal_contract:
    objective: 帮助客户完成适合其需求的购车决策
    owner_role: sales_owner
    non_goals:
      - 未经确认替客户下单

  activation_contract:
    triggers:
      - event_type: purchase_intent.confirmed
      - event_type: test_drive.requested
    intent_hints: [想买车, 预约试驾, 咨询报价]
    entry_conditions:
      - fact: subject.identity_resolved
        operator: eq
        value: true
    suppression:
      - fact: subject.do_not_contact
        operator: eq
        value: true

  lifecycle_contract:
    initial_stage: discovery
    stages:
      - id: discovery
        waits_for: [customer.requirement.confirmed]
        allowed_next: [test_drive, solution]
      - id: test_drive
        waits_for: [test_drive.completed, test_drive.cancelled]
        allowed_next: [solution, discovery]
      - id: solution
        waits_for: [quote.presented]
        allowed_next: [decision]
      - id: decision
        waits_for: [customer.accepted, customer.declined]
        allowed_next: [won, lost]
      - id: won
        terminal: true
      - id: lost
        terminal: true

  context_contract:
    reads:
      - subject: [preference, budget, contact_policy]
      - tracked_object: [stage, interested_models, next_commitment]
      - related.Vehicle: [availability, price]
      - recent_events: [conversation, test_drive, quote]
    excludes: [unrelated_service_history]
    snapshot_refs: [ontology, policy, knowledge, tools]

  action_contract:
    allowed:
      - action_ref: create_follow_up
        stages: [discovery, test_drive, solution]
      - action_ref: create_quote
        stages: [solution]
      - action_ref: create_order
        stages: [decision]
        approval_required: customer_explicit_confirmation

  guard_contract:
    fail_closed_on_unknown: true
    checks: [identity, permission, policy, evidence, state, approval, idempotency, freshness]

  completion_contract:
    success:
      all:
        - event: order.created
        - fact: order.customer_confirmed
          operator: eq
          value: true
    failure:
      any:
        - event: customer.purchase_declined
        - event: purchase_matter.expired
    evidence_required: [customer_confirmation, order_receipt]
    outcome_event: purchase_journey.completed

  memory_contract:
    reads:
      - schema_ref: Customer.preference
      - schema_ref: Customer.purchase_budget
      - schema_ref: PurchaseMatter.rejection_reason
    writes:
      - when: customer.preference.confirmed
        target: subject
        record_type: fact
        schema_ref: Customer.preference
        value_from: event.payload.preference
        evidence_required: [customer_statement]
        merge_policy: append_version
      - when: journey.completed
        target: tracked_object
        record_type: outcome
        schema_ref: PurchaseMatter.outcome
        value_from: journey.outcome
        evidence_required: [order_receipt]
        merge_policy: append_version

  exception_contract:
    on_timeout: [notify_owner, wait]
    on_action_failure: [retry_if_safe, escalate]
    on_conflict: [block, human_review]

  provenance:
    source_refs: [sop:purchase-v3, transcript-set:2026-q3]
    generated_by: cognitive-aip
    reviewed_by: [role:business-owner, role:risk-owner]

  release_contract:
    ontology_revision: auto-retail-ontology@3.2.0
    policy_revision: sales-policy@4.1.0
    evaluation_suite: customer-purchase-eval@1.0.0
```

## 12. 本体工程需要提供的基础契约

### 12.1 类型级

- `EntityTypeDef`：identity、properties、relations、lifecycle states。
- `RelationDef`：源类型、目标类型、角色、基数和有效时间。
- `EventTypeDef`：payload schema、关联对象角色、producer、evidence requirements。
- `ActionDef`：参数、目标对象、前置条件、效果、风险和审批要求。
- `LogicDef` / `PolicyDef`：可引用 ID、版本、适用范围和确定性求值接口。
- `EvidenceTypeDef`：来源类型、定位方式、权威等级、有效期。

### 12.2 实例级

- 统一 `ObjectRef {type, id}`。
- 版本化 `FactAssertion`，包含 valid time、transaction time、source、evidence、confidence 和 sensitivity。
- 不可变 `BusinessEvent`，包含 event_id、occurred_at、actor、object_refs、causation_id、correlation_id 和 evidence_refs。
- `ActionReceipt` 和 `GuardDecision` 的存储接口。
- 对象身份解析与别名合并，但设备 ID 等仍作为身份属性或 IdentityClaim 管理。

### 12.3 查询级

- 按 ObjectRef 读取当前有效事实及历史版本。
- 按 RelationDef 的有限路径读取相关对象。
- 按时间窗、事件类型和对象读取事件。
- 返回 unknown、conflict、stale 和 access_denied，不能把它们折叠成空值。
- 每次查询可固定 ontology/data/policy revision，支持回放。

## 13. 对当前本体工程草案的修正

当前 `DESIGN_JOURNEY_MODEL.md`、`META_MODEL_COMPLETE.md` 和 `schema/journey.go` 已建立基本骨架，但需要按本设计调整：

1. 删除“绑定业务对象不是客户”的绝对限制，改为 `subject_type + tracked_object_type`，两者允许相同。
2. `JourneyDef` 增加版本、状态、来源和发布快照；定义不能只有 ID 和名称。
3. 增加 identity、activation、context、decision、action、guard、completion、memory、evaluation 契约。
4. `SuccessCriterion.Field string` 需要改为可校验的 `schema_ref` 或 fact expression，并声明 evidence 和 unknown 语义。
5. 阶段转换要绑定 event、guard 和 evidence；仅有 `NextStages []string` 无法确定推进原因。
6. `Branches` 与 `NextStages` 表意重复，建议统一为带条件的 transition。
7. `rollback` 不能作为通用异常处理承诺；区分 retry、compensate、correct、escalate 和 manual resolution。
8. `JourneyInstance`、等待、日志和决策属于 ADP/runtime 契约，不应与本体 TBox 定义混放在 `schema` 包中。
9. `ExecutionLog []JourneyLogEntry` 应改为不可变 EventStore/Trace 引用，避免实例内嵌日志不断膨胀。
10. `ContextSnapshot map[string]any` 应保存不可变 snapshot ref 和 digest，不能把任意可变 map 当成审计依据。
11. 补充 `ActionProposal -> GuardDecision -> ActionReceipt -> OutcomeEvent`，不能让 Capability/Orchestration 引用直接等同执行。
12. 补充 Memory Contract；当前草案无法声明 Journey 结束后向客户、事项或其他对象写什么。

## 14. 建议实施顺序

1. 先统一 `ObjectRef`、EvidenceRef、BusinessEvent、FactAssertion 的公共类型。
2. 将 `JourneyDef` 收敛为上述版本化契约，只引用本体元素，不复制对象 Schema。
3. 在 modelcheck 中增加引用闭合、对象准入、阶段可达、终态、证据、Action Guard 和 Memory 写入校验。
4. 将 `JourneyInstance` 移到 ADP/runtime 边界，以事件溯源方式保存进展。
5. 打通一个最小闭环：客户约定联系 -> FollowUpMatter -> 到期唤醒 -> ActionProposal -> Guard -> 待办回执 -> 状态与记忆写入。
6. 再扩展多 Journey、父子 Journey、仿真评测和持续优化，不先设计通用网状编排器。

## 15. 第一版必须保持的红线

- 一个 Journey Instance 只有一个 `tracked_object_ref`。
- 客户中心通过 `subject_ref` 和对象关系实现，不把所有业务状态塞进 Customer。
- 所有状态变化都有事件和证据。
- 所有外部动作先形成 Proposal，再经过 Guard。
- 不能从动作提案推断动作成功，必须以 Receipt 为准。
- 完成判定必须有 Evidence。
- 长期记忆必须有来源、有效时间、版本和写入策略。
- 推测不覆盖事实，unknown 不等于 false。
- Journey 通过事件与事实协同，不由业务人员维护复杂依赖网。
- 发布版本可回放；运行时不能修改已发布的本体、政策和 Journey Definition。
