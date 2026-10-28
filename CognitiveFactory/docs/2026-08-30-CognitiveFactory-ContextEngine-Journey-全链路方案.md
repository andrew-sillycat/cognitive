---
title: CognitiveFactory Context Engine 与 Journey 全链路方案
status: Proposed
date: 2026-08-30
---

# CognitiveFactory Context Engine 与 Journey 全链路方案

> 本方案把企业本体、Context Engine、Knowledge、Logic、Policy、Action、Outcome、Journey 和数据集，收敛为一条可生成、可测试、可验证、可发布、可回放的确定性推理链。Agent Harness 负责持续运行，CognitiveFactory 负责把企业语义生产成可装载的 Runtime Package。

## 0. 先给结论

当前最合适的产品边界是：

```text
企业本体与知识治理
        ↓
CognitiveFactory
  设计 / 生成 / 测试 / 验证 / 发布
        ↓
不可变 CognitiveRuntimePackage
  Ontology Slice + Knowledge + Logic + Policy
  Action + Outcome + Journey + Intent + Eval Contract
        ↓
Context Runtime / Context Engine
  事件接入 → 意图解析 → Journey 状态 → 上下文投影
  → 确定性推理 → Action Proposal → Proof / Trace
        ↓
DeepSeek Harness 或其他 Agent Harness
  Session / Goal / Agent Loop / Tool / Approval / Replay
        ↓
企业业务系统（零售大师、支付、工单、CRM 等）
        ↓
Receipt / Outcome / Event 回流
```

这里有四个必须保持的边界：

1. **企业本体是持续演化的语义池**，但 Runtime 只能加载经过验证的不可变快照。
2. **CognitiveFactory 是生成与验证控制面**，不是 Agent Loop，也不是外部动作执行器。
3. **Context Engine 是 Runtime 的上下文投影和推理入口**，不是整个产品的名称；它每次根据事件、Intent 和 Journey 选择一个有限工作集。
4. **Harness 可以替换**。DeepSeek Harness 是第一参考宿主，不把它的源码复制到 CognitiveFactory，也不把 Harness 的会话状态写进 Runtime Package。

项目初期直接使用 `CognitiveFactory` 和当前 `cognitive_factory` 包完成迁移，不新增 `cognitive_engine_factory` 兼容层。旧名、兼容别名和双目录会让包发现、发布和文档产生歧义。

## 1. 目标与非目标

### 1.1 目标

- 用企业本体统一客户、订单、会员、项目、互动、任务、风险等术语及关系。
- 让自然语言事件能够定位对象、识别意图、选择一个或多个 Journey，并生成有限 Context。
- 让 `Ontology + Knowledge + Logic + Policy + Function + Journey` 组合成为可验证 Runtime Package。
- 让结论带有 `Proof + Evidence + knowledge_revision + trace_ref`，可以解释、审计和回放。
- 让动作在不可逆副作用前经过 Action Guard；拒绝、审批、约束和放行均可追踪。
- 让数据集成为一等对象，支持 smoke、contract、回放、回归、边界、OOD、仿真和版本比较。
- 让同一制品可以被 DeepSeek Harness、Codex 或其他 Agent 宿主消费。

### 1.2 非目标

- 当前不把 CognitiveFactory 做成通用 Agent 平台。
- 当前不复制 `deepseek-harness` 源码，不在 Factory 内实现完整 Session、Memory、Tool Loop。
- 当前不让 LLM 直接改变权威客户数据、权限、审批结果或业务状态。
- 当前不把“每句话都全量检索、全量推理”当成 Context Engine 的默认策略。
- 当前不追求一次性覆盖所有行业；先以零售大师的客户旅程闭环为第一正式行业包。

## 2. 核心概念模型

### 2.1 企业本体：统一术语池，不是一个静态 ER 图

企业本体持续增长、合并、废弃和调整。它至少包含下列八类原语：

| 原语 | 作用 | 零售大师示例 |
|---|---|---|
| Object | 稳定业务对象 | Customer、Order、Product、Member、Ticket |
| Property | 带类型的事实和状态 | 订单金额、会员等级、发货状态 |
| Link | 有方向、有语义的关系 | Customer OWNS Order、Order CONTAINS Product |
| Event | 已发生的对象状态变化 | 下单、支付、发货、签收、退款 |
| Function | 可复用的确定性能力 | 查询订单、计算退款额、校验资格 |
| Policy | 约束、权限、适用条件 | 退款证据门槛、数据范围、审批条件 |
| Action | 改变业务世界的操作 | 创建工单、发起退款、发送通知 |
| Outcome / Evidence | 结果及其依据 | 退款成功回执、原始订单记录、客服确认 |

本体分成两个状态空间：

```text
Authoring Ontology
  可编辑、可合并、可废弃、可审阅

Released Ontology Snapshot
  经过校验、签名、可回滚、不可原地修改
```

Runtime 不读取“当前正在修改的本体”。它读取 `OntologySlice`，并记录 `source_revision`、`content_digest` 和 `evidence_policy`。这样同一事件在同一 Runtime Revision 下才能得到可重放的结论。

### 2.2 定义、实例、事件、意图的边界

| 对象 | 生命周期 | 谁创建 | 是否可被模型直接写入 |
|---|---|---|---|
| `JourneyDefinition` | 随 Runtime Package 发布 | 人工设计 + LLM 辅助 + Factory 验证 | 否 |
| `JourneyInstance` | 从启动到完成/取消/过期 | `start_when` 规则、API 或受控人工确认 | 否，模型只能提出候选 |
| `Event` | 不可变事实 | Event Gateway / Source Adapter | 否 |
| `TurnIntent` | 当前一轮或一次事件的暂态判断 | Intent Resolver | 可生成候选，但需门禁 |
| `IntentEnvelope` | 一次 Runtime 调用的结构化目标 | 平台 / Harness / Resolver | 不能绕过权限 |
| `ActionProposal` | 待审查动作 | Agent + Runtime | 不能直接执行 |
| `ActionReceipt` | 外部执行回执 | Tool Executor / 业务系统 | 只能追加 |

### 2.3 一个用户可以有多个 Journey，一次对话也可以触及多个 Journey

`Customer` 不是只有一条长任务。一个客户可以同时存在：

```text
Customer
  ├─ JourneyInstance：订单售后（Order-1001）
  ├─ JourneyInstance：会员续费（Member-88）
  ├─ JourneyInstance：投诉处理（Ticket-302）
  └─ JourneyInstance：营销关怀（Customer-42）
```

一个 Session 可以引用多个 Journey，但每个事件/Turn 必须产生一个 `focus_journey_id`，并保留 `related_journey_ids`。因此不是把对话硬塞进一条长任务，而是：

```text
Session
  ├─ focus_journey：本轮真正要推进的 Journey
  ├─ related_journeys：被提及或提供证据的其他 Journey
  └─ unresolved_candidates：尚未达到启动门槛的候选
```

## 3. 四层产品架构

### 3.1 企业语义与治理层

负责统一术语、来源、权限和发布边界：

- TBox：类型、关系、约束和领域词表。
- ABox：当前业务事实和对象实例。
- Source / Mapping：CRM、订单、会员、工单、Webhook、CDC 到本体的映射。
- Knowledge：文档、FAQ、政策、GraphRAG、向量索引和 ESS/全文索引。
- Governance：审批、签名、版本、审计和回滚。

权限首先是**本体和治理对象的权限**：谁可以修改 Object、Property、Link、Policy、Action 和 Evidence Policy；Runtime 通过只读签名快照防止“加载后被别人悄悄改”。

### 3.2 CognitiveFactory 控制面

CognitiveFactory 是“本体连接和生产”加上“Context Engine 生成与测试”的组合：

```text
注册输入 → 生成候选 → 结构校验 → 数据集回放
      → Logic / Policy / Journey 验证
      → Proof / Guard / Outcome 验证
      → 构建 Runtime Package → 签名 → 发布
```

Factory 的核心产物不是一个 Python 文件，而是一个可装载、可验证、可回滚的包。Python 代码可以存在，但它属于受控 `Function Runtime`；业务语义优先使用声明式 Logic / Policy，避免把场景写死在通用引擎代码中。

### 3.3 CognitiveRuntime / Context Engine

Runtime 以 Python、SQLite、sqlite-vec 为第一交付形态：

- Python：编排、适配器、规则函数、包加载和评测。
- SQLite：事件 Inbox、Journey Instance、ABox 投影、Receipt、Trace、版本登记。
- sqlite-vec：小规模本地向量检索；生产规模可替换为外部向量/全文服务，但不改变 Runtime 合同。
- Graph Projection：从 ABox 和关系索引中裁剪当前对象相关子图。
- Context Projection：把状态、事实、知识和证明组织为模型可用的有限上下文。

Context Engine 不负责完整 Agent Loop。它提供：

```text
runtime.describe
intent.resolve
journey.resume
context.get
reasoning.run
reasoning.explain
action.propose
outcome.submit
trace.submit
```

### 3.4 Agent Harness 层

DeepSeek Harness（或 Codex、其他 Harness）负责：

- Session / Goal / Agent Loop；
- 模型调用和对话记忆；
- Tool Manifest 与参数收集；
- Approval UI / 人工确认；
- 重试、超时和 Replay；
- 在动作真正产生副作用前调用 Action Guard。

Harness 通过 Adapter 调用 Runtime；它可以更换，Runtime Package 不应绑定某个 Harness 的内部类名。

## 4. CognitiveFactory 生成的 Runtime Package

建议制品结构：

```text
runtime-package/
├─ manifest.json
├─ ontology/
│  ├─ tbox.json
│  ├─ ontology-slice.json
│  └─ relation-index.json
├─ knowledge/
│  ├─ retrieval-config.json
│  ├─ chunks.jsonl
│  ├─ sqlite-vec.index
│  └─ graph-projection.json
├─ logic/
│  ├─ rules.yaml
│  └─ functions.py
├─ policies/
│  ├─ evidence-gates.yaml
│  ├─ action-guards.yaml
│  └─ data-scope.yaml
├─ actions/
├─ outcomes/
├─ journeys/
├─ intents/
├─ schemas/
├─ mappings/
└─ smoke-tests/
```

Manifest 至少包含：

```json
{
  "package_id": "retail.customer-care",
  "version": "0.1.0",
  "status": "released",
  "runtime_api": "cognitive-runtime/1.0",
  "ontology_revision": "enterprise-retail@42",
  "knowledge_revision": "retail-knowledge@18",
  "policy_revision": "retail-policy@7",
  "function_runtime": "python>=3.11",
  "supported_intents": [
    "track_order",
    "request_after_sales",
    "renew_membership",
    "create_service_ticket"
  ],
  "artifact_digest": "sha256:...",
  "verification": {
    "dataset_revision": "retail-regression@2026.08.30",
    "report_digest": "sha256:...",
    "eligible": true
  },
  "harness_contract": "cognitive-runtime/1.0"
}
```

制品不包含在线凭据、会话状态、完整 Gold 答案和可直接改变生产数据的句柄。完整数据集留在 Factory 控制面；制品只携带协议 smoke case 和安装检查。

## 5. 模块清单与设计细节

| 模块 | 作用 | 关键设计 |
|---|---|---|
| `ontology` | TBox、ABox、术语和关系 | Schema 校验、别名归一、来源、只读 released snapshot |
| `graph` | 图投影、多跳查询、路径追踪 | 从 Subject 裁剪子图；每条边带方向、类型、证据 |
| `knowledge` | RAG、GraphRAG、sqlite-vec、全文检索 | Retriever 只返回带来源和版本的 EvidenceRef |
| `ingestion` | CDC、Webhook、对话、业务拉取适配 | 统一转成 EventEnvelope；原始采集可由外部系统完成 |
| `event_gateway` | 统一事件入口 | 鉴权、规范化、schema 校验、幂等键、租户隔离 |
| `event_inbox` | 不可变事件日志 | 追加写、唯一 `event_id`、可重放、消费游标 |
| `dispatcher` | 订阅匹配与唤醒 | 根据 `start_when`、`on_event`、subject scope 选择 Journey |
| `journey` | Definition、Instance、状态迁移 | 规则先行；状态快照 + 事件历史；支持等待和恢复 |
| `intent` | 意图分类、槽位、OOD 和澄清 | 轻量候选→对象链接→风险/置信度→受控确认 |
| `context` | 当前上下文投影 | Context Block、预算、渐进披露、敏感字段脱敏 |
| `reasoning` | Logic、类型闭包、证据门禁 | 确定性规则产生结论；Proof 是一等输出 |
| `function_runtime` | 受控 Python 函数 | 白名单、输入输出 Schema、超时、纯函数优先、版本锁定 |
| `action` | Action Proposal 合同 | 动作参数、前置条件、权限、幂等键、预期 Outcome |
| `action_guard` | 副作用前的硬门禁 | 规则为最终裁决；模型只给风险信号；失败关闭 |
| `approval` | 人工审批闭环 | 审批对象、审批人、理由、过期时间、审计证据 |
| `executor` | Tool 调用和外部副作用 | 幂等写入、超时、重试、凭据隔离、Receipt |
| `outcome` | 结果归一和 Journey 推进 | 区分 accepted、succeeded、failed、unknown |
| `trace` | Proof、Trace、Replay | 输入快照、包版本、推理步骤、动作和回执全链路关联 |
| `factory` | 生成、测试、验证、发布 | 所有门禁汇总为 immutable release snapshot |
| `eval` | 数据集、回放、指标 | Gold、OOD、回归、仿真、泄漏测试独立管理 |

### 5.1 Context Engine 的最小输出

```json
{
  "context_id": "ctx-20260830-001",
  "subject": { "type": "Customer", "id": "cust-42" },
  "focus_journey": {
    "journey_id": "j-after-sales-1001",
    "definition": "retail.after_sales@0.1",
    "state": "awaiting_evidence",
    "revision": 17
  },
  "turn_intent": {
    "name": "request_after_sales",
    "confidence": 0.96,
    "risk": "medium",
    "ood": false
  },
  "ontology_slice": "retail.customer-care@42",
  "blocks": [
    { "id": "customer.identity", "status": "active" },
    { "id": "order.delivery", "status": "active" },
    { "id": "refund.policy", "status": "active" },
    { "id": "contact.preference", "status": "masked" }
  ],
  "facts": [],
  "evidence_refs": [],
  "proof_refs": [],
  "budget": { "max_tokens": 8000, "used_tokens": 2140 },
  "knowledge_revision": "retail-knowledge@18",
  "trace_ref": "trace-20260830-001"
}
```

### 5.2 Context Block 与渐进披露

Context Engine 不把整个客户档案塞给模型，而是按 Intent 和 Journey 状态选择 Block：

```text
必需层：Subject identity、当前 Journey 状态、当前事件
判断层：相关订单/会员状态、Policy、Evidence、Proof
可选层：相邻 Journey、历史互动、营销偏好
受限层：敏感字段、越权对象、未经证实的推断
```

每个 Block 需要声明 `when`、`requires`、`priority`、`budget`、`redaction` 和 `evidence_policy`。条件选择由规则确定；模型可以建议需要哪个 Block，但不能自行扩大数据范围。

## 6. 事件、意图、Journey 的运行关系

### 6.1 事件如何被发现

系统不需要对每段对话做全量扫描来猜“是不是来了新事件”。所有可推进业务状态的输入先进入 Event Gateway：

```text
用户消息 / CRM CDC / Webhook / 定时器 / Tool Receipt
                 ↓
EventEnvelope
  event_id + event_type + occurred_at + subject_ref
  source + payload + idempotency_key + correlation_id
                 ↓
event_inbox（不可变）
                 ↓
dispatcher（订阅与唤醒）
```

对话消息本身也是一种 `conversation.turn.received` 事件；定时器是 `journey.deadline.reached`；业务回执是 `action.receipt.recorded`。这样“新事件”有确定来源，不依赖模型自行发现。

### 6.2 不是每个事件都创建 Journey

Journey 的建立采用“模板人工设计、实例规则创建、模型辅助解释”的三层策略：

1. 人工在 Factory 中定义 `JourneyDefinition`：目标、阶段、启动条件、等待条件、完成条件、超时和允许动作。
2. Dispatcher 用确定性 `start_when` 和对象关联判断是否创建或唤醒 `JourneyInstance`。
3. LLM 可以从自然语言中提出 `intent_candidate`、对象候选和启动理由，但没有权力直接落库创建长期实例。

当多个定义都可能匹配时，先做对象/事件/条件过滤；仍然无法裁决则进入澄清或人工审阅，不用“最高分”替代缺失业务知识。

### 6.3 意图识别的频率

每个新的事件/Turn 都做一次轻量意图路由，但不一定每次都全量运行模型：

```text
新 Turn
  ├─ 若仅是确认、感谢、继续：复用当前 focus intent
  ├─ 若出现新对象、新动作、新约束：重新解析
  ├─ 若 Receipt / 外部事件到达：走事件意图，不走对话意图
  └─ 若置信度不足或 OOD：进入澄清 / 人工分流
```

Intent 解析产出 `name + subject + slots + confidence + risk + ood + evidence`。意图不是“角色答案”；动作动词只帮助候选召回，最终需要对象、阶段、权限、当前职责和证据闭合。

## 7. 零售大师第一个端到端 Use Case

### UC-01：订单售后与退款资格判断

**目标**：客户说“这个订单漏发了一件，帮我补发；如果不能补发就退款”，系统识别订单、建立或恢复售后 Journey，查询确定性事实，生成动作提案，经 Guard 判断后执行或请求审批。

#### 7.1 触发事件

```json
{
  "event_id": "evt-20260830-0001",
  "event_type": "conversation.turn.received",
  "source": "wechat",
  "occurred_at": "2026-08-30T10:00:00+08:00",
  "subject_ref": { "type": "Customer", "id": "cust-42" },
  "correlation_id": "session-9001",
  "idempotency_key": "wechat:msg-7788",
  "payload": {
    "text": "订单1001漏发了一件，帮我补发，不能补发就退款"
  }
}
```

#### 7.2 事件到 Journey

```text
Event Gateway
  → event_inbox
  → Dispatcher 查找售后订阅
  → 发现 Order-1001 + Customer-42
  → 新建 JourneyInstance j-after-sales-1001
  → state = active
```

`JourneyDefinition` 的启动条件示意：

```yaml
journey_id: retail.after_sales
start_when:
  any:
    - intent in [request_after_sales, report_missing_item]
    - event_type == order.delivery.exception
  requires:
    - subject.type == Customer
    - related_object.type == Order
states:
  - active
  - awaiting_evidence
  - awaiting_approval
  - executing
  - resolved
  - completed
```

#### 7.3 Intent 与对象链接

Intent Resolver 做四件事：

1. 识别 `report_missing_item` 和 `request_after_sales` 候选。
2. 抽取 `Order-1001`、缺失商品、补发/退款动作和条件表达。
3. 用本体和零售大师映射把“订单1001”链接到权威 Order 对象。
4. 产出缺失槽位：缺失商品 SKU、数量、签收时间、补发库存等。

这里可以借鉴订票意图文章中的 20 类步骤：意图分类、实体边界、实体归一、实体链接、槽位填充、上下文继承、冲突检测、澄清、置信度和 OOD。但 `BIO/NER` 只是实现适配器，产品合同必须是可验证的 `IntentEnvelope` 和 `EvidenceRef`。

#### 7.4 Context 装配与推理

Context Engine 只激活售后相关子图：

```text
Customer-42
  └─ OWNS → Order-1001
       ├─ status = delivered
       ├─ delivered_at = 2026-08-28
       ├─ contains → SKU-9 × 2（实际签收 1）
       ├─ payment = paid
       └─ prior_ticket = none
```

Reasoning Runtime 执行可解释规则：

```yaml
- id: missing-item-eligible
  when:
    - order.status == delivered
    - delivery.received_quantity < order.ordered_quantity
    - order.payment.status == paid
  then:
    fact: after_sales.missing_item_confirmed
    proof_requires:
      - order_record
      - delivery_record
      - customer_claim
```

如果缺少签收明细，结论不是“模型认为漏发”，而是 `awaiting_evidence`，返回需要补充的证据或澄清问题。

#### 7.5 Action Proposal 与 Guard

```json
{
  "action_id": "act-20260830-01",
  "action_type": "create_reship_order",
  "subject": { "type": "Order", "id": "order-1001" },
  "parameters": { "sku": "SKU-9", "quantity": 1 },
  "preconditions": ["missing_item_confirmed", "inventory_available"],
  "expected_outcome": "reship_order_created",
  "idempotency_key": "after-sales:order-1001:SKU-9:1",
  "proof_refs": ["proof-20260830-01"],
  "policy_revision": "retail-policy@7"
}
```

Action Guard 只允许四种结果：

```text
ALLOW
ALLOW_WITH_CONSTRAINTS
REQUIRE_APPROVAL
DENY
```

规则是最终裁决；模型可以提供风险分，但不能用一句“看起来安全”覆盖证据缺失、权限不足、额度超限或幂等键冲突。所有写动作在 Tool Executor 前 fail-closed。

#### 7.6 Receipt、Outcome、Journey 推进

```text
Guard = ALLOW
  → Tool Executor 调零售大师
  → 零售大师返回 reship_order_id
  → Receipt 写入 action_runs / receipts
  → 归一为 Outcome = reship_order_created
  → 生成 action.receipt.recorded 事件
  → Journey state = resolved / completed
  → 回复客户并保留 trace_ref
```

若外部系统超时，Outcome 只能是 `unknown`，Journey 进入等待复核或重试，不得假装成功。

### UC-02：会员续费与关怀

- 触发：会员到期前 7 天定时器，或客户问“会员什么时候到期”。
- Intent：`check_membership_status`、`renew_membership`、`pause_contact`。
- Context：会员等级、到期时间、历史投诉、联系偏好、优惠政策。
- Policy：客户撤回营销同意时，任何主动触达动作均 `DENY`。
- Outcome：续费成功、客户拒绝、等待支付、不可联系；Journey 可长期休眠并由定时事件唤醒。

### UC-03：一段对话多个 Journey

客户先问“订单还没到”，又说“顺便看看我的会员什么时候到期”。同一 Session 形成：

```json
{
  "focus_journey_id": "j-delivery-1001",
  "related_journey_ids": ["j-membership-88"],
  "turn_intents": [
    { "name": "track_order", "journey_id": "j-delivery-1001" },
    { "name": "check_membership_status", "journey_id": "j-membership-88" }
  ]
}
```

当前轮只推进一个 Focus Journey；另一个 Journey 只更新证据或保持待处理。这样不会把会员状态误写到订单售后，也不会因为“一个用户只能有一个长任务”而丢失业务状态。

### UC-04：主动事件与长任务唤醒

Journey 可以由外部事件或定时器唤醒：发货、签收、支付失败、客服回执、截止时间到达。长任务的“长”指对象和状态的生命周期，不是 Agent 一直占着线程。

### UC-05：高风险动作

退款、改价、删除客户数据、批量触达、变更会员权益等动作必须经过 Guard：

```text
ActionProposal
  → Schema / Permission / Evidence / Idempotency
  → 风险模型信号
  → Policy 规则
  → ALLOW / APPROVAL / DENY
  → 审批或执行
```

### UC-06：Runtime Package 发布、A/B 与高速换轮胎

Factory 可以同时加载 `retail.customer-care@0.1.0` 和 `@0.2.0`，对相同 sealed dataset 做回放，比较：

- Intent Top-1 / Top-K；
- 对象链接准确率；
- Journey 路由和完成率；
- Proof / Evidence 闭合率；
- Action Guard false-allow / false-deny；
- Outcome 确认率、延迟和成本。

只有通过发布门禁的版本才进入 canary；发现问题时切回旧 digest，而不是修改生产包里的文件。它类似“高速换轮胎”：运行的底盘不变，只替换一个已验收、可回滚的 Runtime Package。

### UC-07：未知意图与边界输入

遇到新业务、缺少对象、冲突事实、过期知识或低置信度时：

```text
OOD / Conflict / Missing Evidence
  → 不创建错误 Journey
  → 不执行副作用
  → 生成澄清问题或人工 Review WorkItem
  → 把结果加入新数据集
```

## 8. 数据模型与 SQLite 设计

建议第一阶段表：

```text
ontology_revisions
ontology_objects
ontology_links
knowledge_documents
knowledge_chunks
knowledge_vectors          -- sqlite-vec
event_inbox
event_consumers
journey_definitions
journey_instances
journey_events
intent_resolutions
context_snapshots          -- 可选，按策略保留
action_proposals
action_runs
approval_requests
receipts
outcomes
trace_records
release_snapshots
dataset_revisions
dataset_cases
eval_reports
```

关键字段约束：

- 所有事实和事件都有 `source_ref`、`observed_at`、`status`、`revision`、`evidence_ref`。
- `event_inbox.event_id` 和 `idempotency_key` 唯一；原始 payload 追加保存，不原地覆盖。
- `journey_instances` 保存 `definition_revision`、`runtime_revision`、`state`、`focus_subject`、`deadline`、`last_event_id`。
- `action_runs` 保存 `proposal_digest`、`guard_decision`、`approval_ref`、`executor_ref` 和 `receipt_ref`。
- `trace_records` 关联 `session_id`、`correlation_id`、`package_digest`，确保回放找到完全相同的输入和版本。

SQLite 是第一阶段的本地事实仓和 Replay 基础，不等于直接承诺所有生产并发规模。未来可以把事件、知识和 Trace 分片到外部服务，但协议和版本字段保持不变。

## 9. Runtime API 合同

### `intent.resolve`

```json
{
  "runtime_revision": "retail.customer-care@0.1.0",
  "event_ref": "evt-20260830-0001",
  "session_id": "session-9001",
  "candidates": [
    {
      "intent": "report_missing_item",
      "subject": { "type": "Order", "id": "order-1001" },
      "slots": { "sku": "SKU-9", "quantity": 1 },
      "confidence": 0.96,
      "ood": false,
      "evidence": ["message-span:0-8", "order-link:order-1001"]
    }
  ],
  "focus_journey_id": "j-after-sales-1001",
  "related_journey_ids": []
}
```

### `context.get`

```json
{
  "intent": "request_after_sales",
  "subject": { "type": "Customer", "id": "cust-42" },
  "journey_id": "j-after-sales-1001",
  "requested_blocks": ["customer.identity", "order.delivery", "refund.policy"],
  "budget": 8000,
  "data_scope": ["customer", "order", "delivery"]
}
```

### `reasoning.run`

```json
{
  "rule_set": "retail.after-sales@0.1",
  "facts": ["fact:order-1001-delivered", "fact:missing-item-claim"],
  "evidence_refs": ["erp:order-1001", "delivery:sign-778"],
  "required_proof": true
}
```

返回：

```json
{
  "result": "after_sales.missing_item_confirmed",
  "proof": [{ "rule": "missing-item-eligible", "premises": ["..."], "conclusion": "..." }],
  "evidence": ["erp:order-1001", "delivery:sign-778"],
  "knowledge_revision": "retail-knowledge@18",
  "trace_ref": "trace-20260830-001"
}
```

### `action.propose` 与 `action.guard`

`action.propose` 只生成待审批对象；`action.guard` 在执行边界再次校验：包版本、权限、证据、参数、幂等键、审批和风险。Harness 不应只把 Guard 写在 Prompt 中；Guard 必须是 Tool Dispatcher / Executor 的结构化中间件。

## 10. Intent、实体和槽位设计

参考订票 Agent 文章中“一个请求拆成多个识别步骤”的思路，第一阶段定义以下可测试字段：

1. Intent Catalog：名称、示例、排除例、触发事件、关联 Journey。
2. Entity：边界、类型、别名、标准 ID、来源和置信度。
3. Relation Linking：客户–订单、订单–商品、会员–权益、工单–问题的方向性关系。
4. Slot：必填、可选、默认值、来源、冲突处理和补问策略。
5. Context Carry-over：跨 Turn 继承已确认对象和槽位，但不继承未经确认的猜测。
6. Conflict：同一订单号、数量、地址、意图发生冲突时显式进入 Review/Clarify。
7. Confidence / Risk / OOD：置信度不等于可执行资格；高风险动作仍需 Policy 和 Evidence。
8. Clarification：一次只问最小必要问题，并记录问题对应的 `ContextRequirement`。

评测分别统计 Intent、Entity Boundary、Entity Linking、Slot Completion、Journey Routing、Clarification Turns，不能把“回答看起来流畅”当成整体成功率。

## 11. Action Guard 的防护设计

### 11.1 Guard 放在哪里

```text
Agent Loop
  → ActionProposal
  → Harness Tool Dispatcher
  → Action Guard
  → Approval（如需）
  → Tool Executor
  → 业务系统
```

Guard 既使用 Runtime Package 生成的 Policy/Proof，又是 Harness 的不可绕过执行中间件。模型输出不能直接进入外部写操作。

### 11.2 Guard 判断层级

```text
1. Schema：动作、参数、对象类型是否合法
2. Scope：当前 Subject、租户、数据范围是否允许
3. Evidence：必要事实和证据是否闭合
4. Policy：金额、频率、状态、审批、黑名单等确定性约束
5. Risk model：只提供风险信号和解释候选
6. Decision：规则决定 ALLOW / APPROVAL / DENY
```

### 11.3 Fail-closed 与审计

- Guard 服务不可用：写动作拒绝或转人工，不默认放行。
- Evidence 缺失：返回 `REQUIRE_EVIDENCE` 或 `REQUIRE_APPROVAL`。
- 外部结果不确定：Outcome=`unknown`，不把 Journey 标成完成。
- 每次决定追加 `guard_policy_revision`、`proof_refs`、`decision_reason` 和 `trace_ref`。

## 12. 数据集、测试与验证门禁

### 12.1 数据集类型

| 类型 | 用途 | 是否进入 Runtime Package |
|---|---|---|
| `contract` | API、Schema、版本合同 | 只携带 smoke 摘要 |
| `gold` | Intent、实体、Journey、Proof 的标准答案 | 否，留在 Factory |
| `replay` | 真实事件脱敏回放 | 否 |
| `regression` | 已修复失败案例 | 否 |
| `boundary` | 权限、证据、金额、时间边界 | 否 |
| `ood` | 未知意图和新术语 | 否 |
| `simulation` | 事件/动作/回执的长任务仿真 | 否 |

数据集自身也有 `dataset_id`、`revision`、`content_digest`、`status`、`split`、`source` 和 `gold_schema`。通过 sealed 版本做 A/B，不把 Gold 答案注入运行时上下文。

### 12.2 Factory 阶段

```text
validate
  ├─ manifest / schema / ontology consistency
  ├─ mapping / source / relation integrity
  └─ Python Function contract

build
  ├─ ontology slice
  ├─ knowledge index
  ├─ logic / policy / journey registry
  └─ runtime manifest

test / simulate
  ├─ contract tests
  ├─ deterministic replay
  ├─ dataset regression
  ├─ long-journey simulation
  └─ guard negative cases

verify
  ├─ evidence / proof closure
  ├─ no forbidden action
  ├─ artifact digest
  └─ release eligibility

release
  ├─ sign immutable package
  ├─ canary / A-B registration
  ├─ online switch
  └─ rollback record
```

### 12.3 关键指标

- Intent：Top-1、Top-K、OOD Precision/Recall。
- Entity：边界 F1、标准 ID Linking Accuracy。
- Slot：必填完成率、错误继承率、澄清轮数。
- Journey：启动准确率、focus 选择、状态迁移准确率、完成率、超时率。
- Context：相关 Block 命中率、无关 Block 比例、预算、延迟。
- Reasoning：Proof 完整率、Evidence 覆盖率、未知事实比例。
- Guard：False Allow、False Deny、审批命中率、策略覆盖率。
- Execution：幂等冲突、外部错误、Receipt 完整率、Outcome unknown 率。
- 运行：P50/P95 延迟、成本、Replay 一致性。

候选召回、资格判断、证据裁决和动作执行必须分阶段报告，不能只报一个“准确率”。

## 13. 版本、权限与在线发布

### 13.1 本体防篡改

```text
Authoring edit
  → Review / Approval
  → Snapshot
  → Digest + Signature
  → Factory verification
  → Runtime read-only mount
```

Runtime 只允许写 ABox 事实、Event、Journey Instance、Receipt 和 Trace；禁止修改已经加载的 TBox、Policy、Logic 和 Action Guard。更新必须生成新 Package Revision。

### 13.2 在线升级与回滚

```text
Package v1（active）
  ↓ canary
Package v2（shadow / 5%）
  ↓ 指标与回放通过
Package v2（active）
  ↓ 异常
Package v1（rollback）
```

发布登记至少保存 `package_digest`、`ontology_revision`、`knowledge_revision`、`policy_revision`、验证报告摘要、环境、操作者和时间。

## 14. 数据流图与时序图的阅读方式

Archify 交付了四张可交互图：

1. 总架构：控制面、Harness 运行时、企业系统和 Guard 边界。
2. 数据流：事件源 → Inbox → Dispatcher → Journey → Context → Action Guard → 执行回执。
3. 时序：一次多 Journey 对话如何选出 Focus Journey，并在 Proof 后生成受保护动作。
4. 生命周期：Discovered → Active → Executing → Resolved → Completed，以及等待、失败、取消、过期分支。

Mermaid 纯文本备份：

```mermaid
flowchart LR
  S[用户消息 / CDC / Webhook / Timer] --> G[Event Gateway]
  G --> I[(event_inbox)] --> D[Dispatcher]
  P[CognitiveFactory Package] -.加载订阅与定义.-> D
  D --> J[(Journey Instances)] --> C[Context Engine]
  C --> R[Reasoning + Proof]
  R --> A[Agent Loop]
  A --> Q[Action Guard]
  Q --> X[Tool Executor]
  X --> B[零售大师 / 业务系统]
  B --> T[(Receipt + Trace)]
  T -.回执事件.-> G
```

```mermaid
sequenceDiagram
  participant U as 用户
  participant G as Event Gateway
  participant J as Journey Runtime
  participant C as Context Engine
  participant R as Reasoning
  participant A as Agent Loop
  participant Q as Action Guard
  participant X as Tool Executor
  participant B as 零售大师
  U->>G: conversation.turn.received
  G->>J: EventEnvelope + 对象链接
  J->>C: focus Journey + state
  C->>R: context.get / reasoning.run
  R-->>C: result + Proof + Evidence
  C->>A: active Context
  A->>Q: ActionProposal
  Q->>X: ALLOW 或审批后放行
  X->>B: 幂等业务写入
  B-->>X: Receipt / Outcome
  X-->>G: feedback event
```

## 15. 代码目录落位建议

当前 CognitiveFactory 项目可以按以下职责收敛，不再引入旧的 `cognitive_engine_factory` 兼容目录：

```text
/Users/andredw/workspace/CognitiveFactory
├─ cognitive_factory/
│  ├─ factory.py              # validate/build/test/verify/release 门面
│  ├─ package.py              # Runtime Package manifest / digest
│  ├─ datasets.py             # 数据集登记与版本
│  └─ release.py              # 签名、发布、回滚登记
├─ context_engine/
│  ├─ core/                   # Event / Evidence / ID / Source contracts
│  ├─ ontology/              # TBox / ABox / snapshot
│  ├─ graph/                 # subgraph / path / projection
│  ├─ ingestion/             # Source Adapter → EventEnvelope
│  ├─ event_gateway/          # 鉴权、规范化、幂等
│  ├─ journey/                # Definition / Instance / transition
│  ├─ intent/                 # resolver / entity / slot / OOD
│  ├─ context/                # Context Block / budget / projection
│  ├─ reasoning/              # rules / proof / evidence gate
│  ├─ actions/                # proposal / outcome contracts
│  ├─ runtime/                # CognitiveRuntime / Context Engine API
│  ├─ governance/             # audit / release snapshot
│  └─ adapters/               # Harness protocol，不复制 Harness
├─ runtime/data/              # 行业包和发布数据
├─ eval/                      # dataset / replay / simulation / metrics
├─ examples/                  # retail journey replay
├─ tests/                     # contract / factory / runtime / package tests
└─ docs/
```

`auto_retail` 是第一个行业包。EventRouting 的事实抽取、对象/动作归一、职责证明、主办协办裁决等，作为行业包中的 Ontology、Mapping、Logic、Policy、Journey 和 Dataset，不硬编码到通用 Runtime。

## 16. 分阶段交付

### Phase 0：单行业闭环

- 固定零售大师的 Customer、Order、Member、Ticket 本体。
- 完成 `conversation.turn.received → context.get → reasoning.run`。
- 用 SQLite 建立 Event、Journey、Evidence、Trace 基础表。
- 完成订单查询、售后判断、创建工单三个 Action Proposal，先只做 dry-run。

### Phase 1：可验证 Runtime Package

- Package manifest、digest、Ontology Slice、Knowledge index、Logic/Policy/Journey registry。
- Factory 的 validate/build/test/verify/release 门禁。
- sealed datasets、replay、smoke 和回归报告。

### Phase 2：长任务与 Guard

- 多 Journey Session、focus/related 路由。
- Timer、CDC、Receipt 事件唤醒。
- Harness Tool Dispatcher 接入 Action Guard；写动作 fail-closed。
- Approval、Outcome unknown、重试和回放。

### Phase 3：生产治理

- Package Registry、canary、A/B、在线切换、回滚。
- 本体变更审批、签名、只读挂载。
- sqlite-vec 与外部全文/向量服务的可替换 Adapter。

### Phase 4：Harness 可替换

- DeepSeek Harness Adapter、Codex Adapter、HTTP/MCP/stdio 协议适配。
- 同一 Runtime Package 在多个 Harness 上跑同一 Replay Case，比较协议一致性和执行差异。

## 17. 关键取舍与风险

### 17.1 Python 还是 Go

第一阶段用 Python：它更适合快速生成 Logic、数据集回放、sqlite-vec、规则实验和与 LLM/检索库组合。等事件吞吐、并发、沙箱和跨租户隔离成为瓶颈，再把稳定的 Event Gateway、Package Loader 或 Function Sandbox 下沉到 Go；不要在尚未冻结协议前提前拆成两个语言运行时。

### 17.2 DSL 还是 Python

采用“声明式合同 + 受控 Python Function”：

- Object、Link、Journey、Policy、Evidence Gate、Action Contract 优先 DSL/YAML/JSON；
- 计算、查询、聚合和适配放进带 Schema、白名单、超时和版本的 Python Function；
- LLM 负责候选生成和解释，不负责改写权威状态。

### 17.3 确定性边界

必须确定的部分：对象 ID、权限、证据门槛、状态迁移、动作参数、幂等、外部回执和发布版本。可以交给模型的部分：自然语言理解、意图候选、实体候选、澄清问题、非权威摘要和失败分析。

### 17.4 最容易失败的地方

- 把正在编辑的本体直接挂到线上 Runtime；
- 把“模型高分”当作职责、权限或动作资格；
- 用单一 Journey 覆盖一个客户的所有生命周期；
- 把事件和动作混为一谈，导致重复执行；
- 只测试 Intent，不测试 Proof、Guard、Receipt 和 Journey 完成；
- 把 DeepSeek Harness 的会话模型写死到 Factory。

## 18. 最终判断

这套架构是合理的，而且与 EventRouting 的核心经验一致：先建立统一语义、本体连接、证据和确定性推理，再让 Agent 负责持续交互和执行。但面向企业客户旅程时，需要把政务职责路由抽象成更通用的：

```text
Subject / Object
  → Event
  → Intent
  → Journey State
  → Context Projection
  → Deterministic Reasoning + Proof
  → Action Proposal
  → Guard / Approval
  → Receipt / Outcome
  → Next Event
```

因此 CognitiveFactory 的核心不是“再造一个 Agent”，而是把企业本体、知识、逻辑、策略、动作和旅程生产成一组任何 Harness 都能执行、任何结论都能解释、任何版本都能回放的推理制品。

