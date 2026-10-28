---
title: Journey-Centric ContextEngine 完整方案介绍
status: Proposed
version: v0.1
date: 2026-08-31
---

# Journey-Centric ContextEngine 完整方案介绍

## 1. 方案摘要

本方案建设一个以业务对象和 Journey 为中心的企业 Context Engine。它借鉴 Sierra 公开呈现的 Journey、Context、Workflow、Tool、Knowledge、Memory、Glossary、Response Phrasing、Trace 和 Release Governance 思想，但不把 Sierra 未公开的内部实现写成事实。

核心目标不是把更多资料放进 Prompt，而是把企业业务语义编译成一个能够：

- 识别消息对应的主体、客体和业务目标；
- 找到已有的 JourneyInstance，或根据 JourneyDefinition 创建新 Case；
- 按当前对象状态、证据、权限和 Intent 组装最小上下文；
- 通过确定性规则形成 Decision、Proof 和下一 Journey 判断；
- 生成受约束的 ActionProposal，而不是直接执行外部动作；
- 接收 OutcomeReceipt，更新案例状态并形成下一轮事件；
- 通过 Replay、Evaluation 和 Release Governance 持续改进 JourneyDefinition。

完整链路如下：

```text
Message / Event
  → Intent Candidate
  → Identity + Subject/Object Resolution
  → Journey Resolver
  → JourneyDefinition / JourneyInstance
  → Context Projection + Context Assembly
  → Deterministic Reasoning + Proof
  → Decision / Next Journey / ActionProposal
  → ActionGuard + Approval
  → Harness / Action Gateway
  → External Business System
  → Outcome Receipt
  → JourneyInstance Update
  → Trace / Replay / Evaluation / New Release
```

方案配图：[`diagrams/journey-centric-business-processing.png`](diagrams/journey-centric-business-processing.png)

可交互组件图：[`diagrams/sierra-context-engine-components.html`](diagrams/sierra-context-engine-components.html)

## 2. 最重要的设计判断

### 2.1 JourneyDefinition 是对象中心的 Skill

JourneyDefinition 在 Authoring 层确实可以被视为 Skill，但它不是无对象的通用技能，而是：

```text
Skill / JourneyDefinition
  = 面向某类业务对象生命周期的、无状态、可版本化能力类型
```

它必须声明：

```text
subject_type              主体类型
aggregate_object_type     核心客体类型，必填
state_owner               哪个对象或 Case 拥有生命周期状态
trigger                   什么事件或意图可以激活
object_lifecycle          核心客体如何变迁
outcome                   什么终态算完成
context_blocks            哪些上下文可以按条件加载
workflow_blocks           哪些步骤必须按顺序执行
allowed_actions           可以提出哪些动作
```

如果一段过程没有核心业务对象、状态归属和客体终态，它就不应编译为 JourneyDefinition，而应降级为 WorkflowDefinition 或 WorkflowBlock。

### 2.2 JourneyInstance 是运行时 Case

JourneyDefinition 只描述一类 Case；JourneyInstance 才绑定具体身份和业务对象：

```text
JourneyDefinition
  = 这类事情通常怎么处理

JourneyInstance
  = 这一件具体事情现在进行到哪
```

一个 JourneyInstance 至少要持有：

```text
case_id
subject_ref
aggregate_ref
related_refs
current_object_state
evidence[]
event_history[]
commitments[]
current_plan
outcome
```

### 2.3 Workflow 是 Journey 内的硬骨架

Workflow 不拥有完整业务 Case 的生命周期，而是 Journey 某个阶段内的程序性约束：

```text
Journey：处理订单漏发售后

WorkflowBlock：核验物流签收
  查询订单 → 查询物流 → 对比签收 → 生成核验结果
```

Workflow 可以被多个 Journey 复用；它不能替代 JourneyInstance，也不能单独推进业务对象的最终状态。

### 2.4 Plan 是运行时临时路径

Plan 是 Context Engine 或模型根据当前事实生成的候选路径：

```text
JourneyDefinition = 固化的业务能力
Plan               = 当前 Case 的临时执行计划
```

Plan 可以被模型提出，但必须接受 Policy、EvidenceGate、Journey 状态机和 ActionGuard 裁决。高频且验证成功的 Plan 才能沉淀为新的 JourneyDefinition 版本。

## 3. Sierra 公开语义与 CognitiveFactory 设计边界

### 3.1 可吸收的公开产品思想

Sierra 的公开材料可以作为以下能力的设计参考：

- Journey 以目标、触发器和结果组织业务处理；
- Context 可以拆成可组合、按条件激活的 Block；
- Workflow 用于需要固定顺序的场景；
- Tool 连接外部系统；
- Knowledge、Memory 和 Glossary 提供不同类型的上下文；
- Trace、Simulation、Regression 和 Release Governance 构成 Agent 生命周期；
- 长周期业务通过对象、信号、记忆和下一步行动持续推进。

### 3.2 本方案的工程推断

以下是 CognitiveFactory 的设计，不是 Sierra 内部实现事实：

```text
Ontology / TBox / ABox
Evidence Gate
Proof-producing Reasoning
Action Guard
Runtime Package
JourneyInstance
JourneyDefinitionGraph
```

这些组件用于把 Agent 上下文工程接到企业事实、权限、证据和可执行业务边界。

## 4. 总体架构

```text
┌──────────────────────────────────────────────────────────────────┐
│ 消息接收与解析层                                                 │
│ Message/Event → Intent Candidate → Identity + Object Resolution  │
└──────────────────────────────────────────────────────────────────┘
                                ↓
┌──────────────────────────────────────────────────────────────────┐
│ Journey 选择层                                                    │
│ Existing JourneyInstance / Match Definition / Validate Trigger   │
│ 无匹配 → 普通回答、临时 Plan 或人工接管                           │
└──────────────────────────────────────────────────────────────────┘
                                ↓
┌──────────────────────────────────────────────────────────────────┐
│ 核心推理层                                                        │
│ JourneyDefinition + JourneyInstance + Evidence + Policy          │
│ Context Projection → Context Assembly → Reasoning + Proof        │
└──────────────────────────────────────────────────────────────────┘
                                ↓
┌──────────────────────────────────────────────────────────────────┐
│ 执行与反馈层                                                      │
│ ActionProposal → ActionGuard → Approval → External API / System  │
│ Outcome Receipt → JourneyInstance Update → Trace / Replay        │
└──────────────────────────────────────────────────────────────────┘
```

### 4.1 CognitiveFactory：设计时控制面

```text
validate → build → test / simulate → verify → release
```

Factory 生产：

- JourneyDefinition；
- JourneyDefinitionGraph；
- Ontology 和 Source Mapping；
- ContextBlock、Condition 和 Policy；
- Logic、EvidenceGate 和 ActionGuard；
- Function / Tool / Action / Outcome 契约；
- sealed Dataset、Replay、Regression 和 Boundary 报告；
- 可签名、可回滚的 Runtime Package。

Factory 不负责：

- 在线 Agent Loop；
- 持久化客户 Session；
- 直接执行退款、预约、发消息等外部动作。

### 4.2 ContextEngine：确定性语义运行时

ContextEngine 负责：

1. 识别当前 Intent 和主体/客体；
2. 找到或创建 JourneyInstance；
3. 按 JourneyDefinition 和实例状态选择 Context Block；
4. 投影有限 Ontology 子图；
5. 评估 Condition、Policy、证据和状态迁移；
6. 生成 ContextEnvelope、Decision、Proof 和 ActionProposal；
7. 对 ActionProposal 执行确定性 Guard 裁决；
8. 校验 OutcomeReceipt 并更新实例状态；
9. 记录 Trace 和 Replay 所需输入。

ContextEngine 可以执行内部确定性计算，但不直接改变外部业务世界。

### 4.3 Harness / Action Gateway：执行外壳

Harness 负责：

- Session 和 Goal Loop；
- 模型调用；
- Tool 调度；
- 人工审批；
- 幂等执行；
- 外部系统写入；
- 读取和提交 OutcomeReceipt。

Harness 可以替换，企业本体、JourneyDefinition 和 Runtime Package 不应被某个 Harness 绑定。

## 5. Journey 元模型

### 5.1 JourneyDefinition

```yaml
schema_version: journey-definition/1.0
id: aftersales.missing-item
version: 1.0.0
status: released

case:
  type: AfterSalesCase
  state_owner: AfterSalesCase

subject:
  type: Customer
  identity_resolution: customer_identity.v1

aggregate_object:
  type: Order
  binding_rule: event.order_id

related_objects:
  - type: MissingItemClaim
    cardinality: zero_or_one
  - type: Delivery
    cardinality: zero_or_many
  - type: Payment
    cardinality: zero_or_many
  - type: Inventory
    cardinality: one

goal: 处理订单漏发售后

triggers:
  - event: customer_claimed_missing_item
  - event: delivery_marked_delivered

object_lifecycle:
  states:
    - reported
    - verifying
    - eligible
    - awaiting_approval
    - reshipped
    - refunded
    - closed

workflow_blocks:
  - aftersales.verify-delivery
  - aftersales.check-inventory
  - aftersales.request-approval

context_blocks:
  - aftersales.order-facts
  - aftersales.delivery-policy
  - aftersales.refund-policy
  - aftersales.response-policy

allowed_actions:
  - create_reshipment
  - process_refund
  - request_customer_evidence

outcome:
  success_states: [reshipped, refunded]
  evidence_required:
    - outcome_receipt
```

### 5.2 JourneyInstance

```yaml
schema_version: journey-instance/1.0
id: case:aftersales:20260831:001
definition_ref: aftersales.missing-item@1.0.0
status: active

subject_ref:
  type: Customer
  id: customer-001

aggregate_ref:
  type: Order
  id: order-7788

related_refs:
  claim: claim-88234
  delivery: delivery-1902

current_state: verifying
current_phase: delivery_check

evidence:
  - evidence:order-record-7788
  - evidence:customer-claim-88234

event_history:
  - event:customer-claimed-missing-item
  - event:delivery-marked-delivered

commitments:
  - id: commitment-001
    owner: agent
    text: 两个工作日内反馈核验结果
    status: open

current_plan:
  id: plan:case-001:delivery-check:01
  status: candidate
  steps:
    - query_delivery_record
    - compare_claim
    - request_missing_evidence
```

### 5.3 JourneyDefinitionGraph

JourneyDefinitionGraph 连接 Journey 类型，但不直接替代实例状态机：

```yaml
schema_version: journey-definition-graph/1.0
id: retail.customer-lifecycle
version: 1.0.0

nodes:
  - id: qualification
    journey_type: customer-qualification
    aggregate_object_type: Project
  - id: opportunity
    journey_type: opportunity-advance
    aggregate_object_type: Project
  - id: fulfillment
    journey_type: order-fulfillment
    aggregate_object_type: Order
  - id: aftersales
    journey_type: aftersales-service
    aggregate_object_type: AfterSalesCase

edges:
  - id: qualification-to-opportunity
    from: qualification
    to: opportunity
    trigger:
      outcome: qualified
    requires:
      - requirement_confirmed
      - decision_maker
    binding:
      subject_ref: $from.subject_ref
      aggregate_ref: $from.aggregate_ref
    mode: sequential
    creates_instance: true

  - id: fulfillment-to-aftersales
    from: fulfillment
    to: aftersales
    trigger:
      event: customer_claimed_after_delivery
    binding:
      subject_ref: $from.subject_ref
      aggregate_ref: create:AfterSalesCase
      related_order_ref: $from.aggregate_ref
    mode: conditional
    creates_instance: true
```

类型层可以要求 DAG，但实例层要允许重试、重开、并行和人工接管：

```text
JourneyDefinitionGraph = 可治理的类型级 DAG
JourneyInstanceGraph   = 运行时一般有向图
```

## 6. 消息如何进入系统

### 6.1 消息解析

输入可以来自：

- 微信、电话、邮件、短信和 Web 会话；
- CRM、订单、支付、物流和工单事件；
- 人工录入卡片；
- 定时信号和外部回执。

LLM 或抽取器可以生成候选：

```json
{
  "intent_candidate": "request_refund",
  "subject_candidate": "customer-001",
  "aggregate_candidate": "order-7788",
  "signals": [
    {
      "type": "missing_item_claim",
      "confidence": 0.92,
      "source": "conversation:wechat:8891"
    }
  ]
}
```

候选不是正式事实。正式对象、关系、状态和来源必须经过确定性解析。

### 6.2 Journey Resolver

Resolver 依次执行：

```text
1. 根据外部身份解析 canonical subject。
2. 根据对象类型、对象 ID、关联关系查找已有 JourneyInstance。
3. 如果已有实例，继续当前 Case。
4. 如果没有实例，匹配 JourneyDefinition。
5. 验证 Trigger、主体、核心客体和创建权限。
6. 创建新的 JourneyInstance。
7. 如果无法匹配，返回普通回答、临时 Plan 或转人工。
```

不能仅根据关键词直接创建 Journey。必须能够回答：

```text
这次业务围绕哪个对象？
对象是否有唯一身份？
触发事件是否真的关联到该对象？
是否已经存在同一 Case？
```

## 7. Context Engine 如何组装上下文

### 7.1 输入

Context Engine 的输入是：

```text
IntentEnvelope
JourneyDefinition
JourneyInstance
Subject / Aggregate / Related Objects
Event Snapshot
Evidence Set
Actor Context
Runtime Package Version
Context Budget
```

### 7.2 Context 选择

Context Engine 不会把所有材料都装进上下文，而是按条件选择：

```text
JourneyDefinition
  + current_object_state
  + intent
  + evidence
  + actor_permission
  + channel
  + context_budget
      ↓
Context Block Selection
      ↓
Context Projection
      ↓
Context Envelope
```

每个 Block 都必须产生选择结果：

```text
included
condition_not_met
scope_denied
permission_denied
evidence_missing
status_filtered
budget_exceeded
superseded
```

未进入 Context 的 Block 不能静默丢弃，必须进入 omission trace。

### 7.3 七类 Sierra Context 的使用位置

| 类型 | 运行时使用位置 | 是否直接决定业务状态 |
|---|---|---|
| Tool | 查询外部事实、计算或提出写动作 | 只有 Write Action 经 Guard 后才可改变状态 |
| Rule / Policy | 判断资格、权限、证据和合规 | 是，属于确定性裁决输入 |
| Workflow | 需要固定顺序的阶段 | 约束过程，不独立拥有 Case 状态 |
| Knowledge | 产品、政策、FAQ、操作知识 | 通常不是最终裁决依据 |
| Memory | 历史会话、偏好、过往问题、承诺 | 需区分权威事实与派生信号 |
| Glossary | 术语归一、别名、实体链接 | 间接影响对象识别 |
| Response Phrasing | 输出品牌、渠道、披露和真实性 | 不得改变事实或结果状态 |

## 8. Context Engine 做什么、不做什么

### 8.1 允许执行的内部计算

```text
Intent 归一化
身份和对象解析
Ontology 子图投影
Condition 判断
Policy 裁决
EvidenceGate 检查
上下文预算计算
Journey 状态迁移验证
纯函数计算
Proof 和 Trace 生成
ActionProposal 生成
OutcomeReceipt 结构校验
```

### 8.2 不允许执行的外部副作用

```text
真正退款
创建订单
创建预约
发送客户消息
修改 CRM
调用支付系统写接口
代替人工审批
```

正确边界是：

```text
Context Engine
  = 判断、证明、提案

Harness / Action Gateway
  = 审批、调用、执行、回执

Business System
  = 权威事实和最终状态
```

## 9. Deterministic Reasoning 与 Proof

### 9.1 概率候选与确定性裁决

概率组件可以生成：

```text
候选 Intent
候选实体
候选关系
候选 Knowledge 片段
候选下一 Journey
候选 Action
```

确定性组件负责：

```text
类型是否正确
关系是否存在
对象是否属于当前 Case
状态是否允许迁移
证据是否闭包
Policy 是否满足
权限是否足够
Action 是否在允许范围
```

### 9.2 Proof 不是模型思维链

Proof 只记录可复核的业务依据：

```json
{
  "proof_id": "proof:case-001:refund-eligibility",
  "claim": "order-7788 is eligible for refund",
  "verdict": "blocked",
  "premises": [
    {
      "fact": "Order.status = delivered",
      "source": "ods:order:7788@20260831T093000"
    }
  ],
  "rules": ["refund-policy@7#delivered-missing-item"],
  "missing_evidence": ["delivery_record"],
  "runtime_version": "retail.aftersales@1.0.0",
  "fact_snapshot": "retail-facts@20260831T093000"
}
```

## 10. Journey-to-Journey 转移

### 10.1 不是固定跳转

JourneyDefinition 只声明允许的转移：

```text
Qualification --qualified--> Opportunity
Opportunity   --won-------> Fulfillment
Fulfillment   --claim-----> AfterSales
```

Context Engine 根据当前实例决定：

```text
advance
stay
wait
review
spawn_next_journey
reject
```

### 10.2 通过 Event / Outcome 触发

推荐的转移形式是：

```text
当前 JourneyInstance
  + Event / Outcome
  + Evidence
  + Policy
  + Object Binding
      ↓
JourneyTransition
      ↓
创建或激活下一个 JourneyInstance
```

不能只配置：

```yaml
next_journey: fulfillment
```

而应记录：

```yaml
transition:
  from_instance: journey-instance-001
  to_definition: order-fulfillment@1.2.0
  trigger:
    outcome: opportunity_won
  proof_ref: proof:opportunity-001:won
  binding:
    subject_ref: customer-001
    aggregate_ref: order-009
  status: instantiated
```

## 11. ActionProposal、ActionGuard 与 Outcome

### 11.1 ActionProposal

```json
{
  "proposal_id": "proposal:case-001:refund:01",
  "journey_instance_id": "case:aftersales:20260831:001",
  "subject_ref": "customer-001",
  "target_object": {
    "type": "Order",
    "id": "order-7788"
  },
  "action": "process_refund",
  "parameters": {
    "amount": 299.0,
    "currency": "CNY"
  },
  "reason": "refund policy matched and evidence is complete",
  "proof_refs": ["proof:case-001:refund-eligibility"],
  "idempotency_key": "case-001/order-7788/refund/v1",
  "execution_status": "not_executed"
}
```

### 11.2 ActionGuard

ActionGuard 必须在真正执行前检查：

- Actor 身份和权限；
- Action 是否在 Intent 与 Package 范围内；
- target_object 是否与当前 JourneyInstance 匹配；
- Evidence 是否闭包；
- 幂等键是否存在且未冲突；
- 是否需要人工审批；
- 金额、隐私、合规和不可逆副作用；
- Guard、权限或证据未知时 fail closed。

输出只能是：

```text
allow
deny
require_approval
```

### 11.3 OutcomeReceipt

ActionProposal 不等于已执行事实。只有外部系统返回回执后，才可以更新业务状态：

```json
{
  "receipt_id": "receipt:payment:20260831:991",
  "proposal_id": "proposal:case-001:refund:01",
  "status": "succeeded",
  "external_reference": "payment-refund:991",
  "observed_at": "2026-08-31T10:01:08+08:00",
  "source": "payment-gateway@3",
  "proof_of_effect": {
    "order.status": "refunded"
  }
}
```

### 11.4 状态更新

```text
OutcomeReceipt = succeeded
  → 校验回执来源和目标对象
  → 写入 EventHistory
  → 更新 JourneyInstance.current_state
  → 形成 Next Event
  → 触发下一个 Journey 或关闭 Case
```

如果回执是 `failed`、`pending` 或 `unknown`，不得假设动作成功。

## 12. Runtime Package

Runtime Package 是可装载的、不可变的推理制品：

```text
CognitiveRuntimePackage/
├─ manifest.json
├─ ontology/
├─ journeys/
│  ├─ definitions.json
│  ├─ instances-schema.json
│  ├─ transitions.json
│  └─ state-machines.json
├─ context/
│  ├─ blocks.json
│  ├─ conditions.json
│  └─ disclosure-policy.json
├─ reasoning/
│  ├─ logic.json
│  ├─ policies.json
│  ├─ evidence-gates.json
│  └─ proof-schema.json
├─ actions/
│  ├─ contracts.json
│  ├─ guards.json
│  └─ outcomes.json
├─ knowledge/
├─ functions/
├─ schemas/
├─ smoke-tests/
└─ verification-summary.json
```

必须包含：

- Definition、Context、Policy、Logic 和 Action 的版本；
- JourneyDefinitionGraph 和对象类型引用；
- 支持的 Intent、Action 和 Outcome；
- Source、Evidence 和 Knowledge revision；
- Dataset、Replay、Boundary 和 Regression 验证摘要；
- artifact digest、compiler version 和父版本；
- 签名、环境指针和回滚信息。

不得包含：

- 在线凭据；
- Session 状态；
- 完整 Gold 答案；
- 生产 Tool 句柄；
- 未发布的候选 Plan；
- 企业全部在线 ABox 数据。

## 13. 端到端示例：订单漏发售后

### 13.1 接收消息

```text
客户：我已经签收了，但少了一个商品，能退款吗？
```

### 13.2 候选解析

```text
intent_candidate = request_refund
subject_candidate = customer-001
aggregate_candidate = order-7788
claim_candidate = missing_item
```

### 13.3 Journey Resolver

```text
找到 Order(order-7788)
找到已有 AfterSalesCase(case-001)？
  是 → 继续当前 Case
  否 → 匹配 aftersales.missing-item Definition
       校验 Trigger
       创建 JourneyInstance
```

### 13.4 Context 装配

加载：

```text
Order.status
Delivery.status
Customer claim
Refund Policy
Evidence Workflow
Response Policy
```

不加载：

```text
竞品比较知识
车辆试驾工具
会员续费 Journey
与本 Case 无关的客户历史
```

### 13.5 推理

如果物流凭证缺失：

```text
Decision = insufficient_evidence
Proof = order delivered, delivery evidence missing
Next Journey = none
ActionProposal = request_delivery_evidence
```

如果证据完整：

```text
Decision = refund_eligible
Proof = policy and evidence closure passed
ActionProposal = process_refund
ActionGuard = allow 或 require_approval
```

### 13.6 执行与回流

```text
ActionProposal
  → ActionGuard
  → Payment Gateway
  → OutcomeReceipt(succeeded)
  → AfterSalesCase.state = refunded
  → Outcome = refund_succeeded
```

如果客户之后再次投诉，则可以：

```text
重新打开当前 Case
或创建新的 AfterSalesCase
```

不能仅凭一条消息覆盖原有历史。

## 14. 数据与存储设计

### 14.1 权威事实

```text
Customer
Order
Claim
Delivery
Payment
Appointment
Task
```

由业务系统或受信 Source Adapter 提供。Context Engine 可以投影和引用，但不应把临时模型输出写成权威事实。

### 14.2 事件历史

```text
MessageReceived
IntentResolved
JourneyInstantiated
EvidenceSubmitted
DecisionRecorded
ActionProposed
ActionApproved
ActionExecuted
OutcomeReceived
JourneyAdvanced
```

事件是回放、审计和 Journey 转移的主要输入。

### 14.3 Memory

```text
AuthoritativeState
EventHistory
ConversationMemory
DerivedSignal
```

`DerivedSignal` 必须记录来源、模型版本、置信信息、有效期和用途，不得伪装成事实。

### 14.4 Persistence

第一阶段可以使用本地确定性存储；生产化需要：

- SQLite 或关系数据库保存 Case、对象引用和 Trace；
- append-only Event Log；
- Source Snapshot 和 revision；
- Trace 的链式摘要；
- 按租户、主体和权限隔离；
- Checkpoint / Restore；
- 重复事件和重复回执去重。

## 15. 当前 CognitiveFactory 映射

| 目标组件 | 当前实现 | 下一步 |
|---|---|---|
| JourneyDefinition | `JourneyTemplate` | 增加 subject、aggregate、state owner、trigger、outcome |
| JourneyInstance | 进程内 Journey 状态 | 建立独立 Case 对象和持久化引用 |
| JourneyDefinitionGraph | 尚未完整建模 | 增加 JourneyTransition 和类型级 DAG 校验 |
| WorkflowBlock | 部分由 Context Block / Journey steps 表达 | 独立为可复用程序性组件 |
| Plan | 尚未成为正式对象 | 增加临时计划、生命周期和固化流程 |
| ContextBlock | `context_engine/context/blocks.py` | 已具备条件、scope、status、disclosure |
| Condition | `context_engine/context/conditions.py` | 增加 evidence、permission、validity 操作符 |
| ContextAssembler | `context_engine/context/assembler.py` | 已具备八类上下文、预算和 omission trace |
| Journey Resolver | 分散在 Runtime / Identity / Journey | 形成独立解析与实例化服务 |
| Reasoning + Proof | `ReasoningEngine` 局部编排 | 拆出通用 Proof-producing Decision 接口 |
| ActionGuard | `context_engine/decision/guardrails.py` | 增加 target binding、evidence closure 和 fail-closed |
| OutcomeReceipt | `OutcomeRecord` | 增加外部来源、效果证明和重复回执语义 |
| Runtime Package | IndustryPack / ReleaseSnapshot | 补充 Journey Graph、Definition、Instance Schema |
| Harness Adapter | DeepSeek MCP reference adapter | 保持协议稳定，接入可信身份和持久化回执 |

## 16. 建设顺序

### P0：对象中心元模型

1. 固定 `JourneyDefinition`、`JourneyInstance`、`JourneyTransition`、`Plan` Schema；
2. 强制 `aggregate_object_type`、`state_owner` 和 `outcome`；
3. 增加 Definition 的编译校验；
4. 将现有 JourneyTemplate 保留为兼容别名；
5. 明确主体档案与客体生命周期状态的边界。

### P1：上下文和推理闭环

1. 固定 `IntentEnvelope` 和 `ContextEnvelope`；
2. 将 Context Projection 与 Proof-producing Decision 分离；
3. 增加 EvidenceGate、Policy 和权限条件；
4. 完善 omission trace；
5. 所有 Decision 绑定 Runtime、Fact、Policy 和 Function revision。

### P2：动作与长周期 Case

1. 引入独立 Action Gateway；
2. 实现幂等、审批、超时、重复回执和部分成功；
3. 持久化 JourneyInstance、EventHistory 和 Trace；
4. 支持等待、唤醒、安全点迁移、重开和转人工；
5. 允许多个 Journey 并行存在，每次请求明确 `focus_journey_id`。

### P3：动态 Plan 与固化回路

1. 对未覆盖 Intent 生成临时 Plan；
2. Plan 只能访问已发布 Ontology、Policy 和 Action Contract；
3. 用 sealed Dataset 做回放和边界测试；
4. 成功模式经过人工或治理审批后固化为 JourneyDefinition；
5. 新版本通过 Shadow、Canary、AB 和回滚发布。

## 17. 验收指标

不能只用“回复自然”或单一准确率验收。至少要分开报告：

```text
Journey match rate
Subject / aggregate binding rate
Existing Case recall
Context Block eligibility
Context omission correctness
Evidence closure rate
Decision determinism
Next Journey transition validity
Action Guard compliance
Idempotency violation rate
Human review rate
Outcome receipt completeness
Replay consistency
```

固定以下输入时，应得到相同的资格判断和 Journey 转移：

```text
Runtime Package version
JourneyDefinition version
Fact Snapshot
Event History
IntentEnvelope
Policy revision
Function revision
```

模型文本表达可以不同，但以下结果不能漂移：

```text
对象绑定
当前 Case
证据是否足够
是否可以进入下一 Journey
是否允许提出某个 Action
是否可以执行外部写动作
```

## 18. 方案最终定位

```text
Sierra Context Types
  = Agent 的可组合工作材料

JourneyDefinition
  = 围绕业务对象生命周期的 Skill 类型

JourneyInstance
  = 具体客户 / 订单 / Claim / Case 的运行实例

ContextEngine
  = 对象识别、上下文投影、Journey 推理、Proof 和 Action Proposal

Harness / Action Gateway
  = 模型、Session、审批、工具执行和回执

CognitiveFactory
  = 语义、Journey、规则、证据和 Runtime Package 的生产与治理控制面
```

最终系统形态不是：

```text
Prompt + Model + Tools
```

而是：

```text
Event / Message
  → JourneyDefinition / JourneyInstance
  → Object-centered Context Engine
  → Decision + Proof + Next Journey / ActionProposal
  → Guarded Execution
  → Outcome Receipt
  → Case Update
  → Replay / Evaluation / New JourneyDefinition
```

最核心的原则是：

> JourneyDefinition 定义一类业务对象如何被推进；JourneyInstance 保存这一件具体业务的命运；Context Engine 根据事实和证据决定下一步是否成立；Harness 负责把被允许的动作带入外部世界。

