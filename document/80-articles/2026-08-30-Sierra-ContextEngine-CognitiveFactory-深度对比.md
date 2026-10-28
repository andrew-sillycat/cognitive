---
title: Sierra Context Engine 与 CognitiveFactory：从 Context Block 到企业推理系统
status: Draft
version: v0.2
date: 2026-08-30
---

# Sierra Context Engine 与 CognitiveFactory：从 Context Block 到企业推理系统

## 问题从哪里开始：八类 Context 究竟是什么

当我们第一次看到 Sierra 的八类 Context，最自然的反应是把它们直接翻译成企业架构：Journey 像价值流，Workflow 像流程，Rule 像业务规则，Tool 像应用能力，Glossary 像统一语言，Memory 像实体状态，Knowledge 像信息资产。

这个直觉有价值，但如果马上下结论，就会跳过真正重要的推理。我们需要先问四个问题：

1. 这些 Context 是企业中的稳定语义对象，还是 Agent 设计与编排的产品级原语？
2. Journey 与 Workflow 到底是什么关系？一个是目标，一个是步骤，还是两套并列的流程系统？
3. Memory 记录的是事实、历史、会话，还是模型推导出来的信号？
4. 把这些 Context 接到本体之后，究竟增加了什么能力，为什么会更接近生产推理？

本文不从结论倒推架构，而是沿着每一类 Context 的边界逐项拆解：先看它在 Sierra 产品中的作用，再看它在 EA/DDD 中可以映射到什么，最后判断 CognitiveFactory 还必须补上哪些对象、证据和执行约束。

Sierra 官方确实把 Journey、Tool、Rule/Policy、Workflow、Knowledge、Memory、Glossary、Response Phrasing 作为可组合的 Context Types，并通过条件和渐进式披露，把不同上下文在合适时机提供给 Agent。[Sierra Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)

但是，Context Type 说明的是“Agent 如何获得工作材料”，不自动回答“企业事实是什么、谁有权改变、结论能否证明、动作是否允许执行”。后面的分析要验证的，正是这条从 Context Authoring 到 Enterprise Reasoning 的距离。

## 1. Journey 与 Workflow：方向相同，工程边界不同

把 Journey 说成“做正确的事”，把 Workflow 说成“正确地做事”，作为产品理解是成立的，但工程上应该改写为：

```text
Journey = 目标、触发器、生命周期、Outcome
Workflow = 某个 Journey 阶段内的程序性约束
```

例如零售售后中的“订单漏发”：

```text
Journey：处理订单漏发售后

Workflow：
  1. 查询订单
  2. 核验签收
  3. 判断缺失商品
  4. 检查补发库存
  5. 必要时请求审批
  6. 创建补发单
```

Journey 允许 Agent 根据事实选择路径；Workflow 约束某些场景下的顺序、必填步骤和合规要求。但 Sierra 自己也强调，Workflow 不再是整个 Agent 的总组织方式，而是在条件满足时作为一块 Context 被加载。[Sierra Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)

所以 CognitiveFactory 中建议这样建模：

```text
JourneyDefinition
  ├─ goal
  ├─ trigger
  ├─ state_machine
  ├─ outcome
  ├─ allowed_actions
  └─ context_blocks

WorkflowBlock
  ├─ steps
  ├─ order_constraints
  ├─ required_evidence
  └─ exit_conditions
```

Workflow 是 Journey 的一个受控组件，不应该取代 Journey。长期任务也不是一次执行时间很长，而是客户、订单、合同或工单等主客体在跨天、跨周甚至跨月的状态变迁中持续推进。

## 2. 八类 Context 与 CognitiveFactory 的映射

| Sierra Context | 企业架构含义 | CognitiveFactory 对应设计 |
|---|---|---|
| Journey | 目标、价值流片段、客户生命周期 | `JourneyDefinition`、`JourneyInstance`、`Outcome` |
| Workflow | SOP、程序性业务活动 | `WorkflowBlock`、`Procedure`、`StepConstraint` |
| Rule / Policy | 业务规则、权限、限制条件 | `Policy`、`EvidenceGate`、`ActionGuard` |
| Tool | 应用能力、查询和业务执行出口 | `ToolContract`、`Function`、`Action` |
| Knowledge | 文档、政策、产品知识、程序知识 | `KnowledgeSource`、RAG、GraphRAG、Evidence |
| Memory | 历史互动、偏好、过往问题、派生信号 | Event Log、ABox State、Episodic Memory |
| Glossary | 统一语言、术语、别名 | TBox、Ontology、Alias、Entity Linking |
| Response Phrasing | 品牌、渠道、语气和表达约束 | `ResponsePolicy`、`BrandVoice` |

这里最重要的是：这 8 类不是 CognitiveFactory 的全部对象。

我们还必须增加：

```text
Object
Property
Link
Event
Evidence
Proof
Permission
Source
Version
Release
```

Sierra 的 8 类更偏向“Agent 如何获得上下文”；CognitiveFactory 还需要解决“企业事实是什么、谁有权改变、结论能否证明、动作是否允许执行”。

## 3. Memory 不能直接等于实体状态机

把 Memory 映射为 `Entity State Machine / Dynamic Context`，方向部分正确，但还不够精确。Memory 至少应该拆为三层：

```text
权威事实
  Customer、Order、Member 的当前状态
  来源：CRM、订单系统、支付系统

事件历史
  下单、付款、投诉、沟通、退款、回执
  来源：Event Log

派生记忆
  客户偏好、流失倾向、最近承诺、情绪趋势
  来源：规则、模型、统计信号
```

不能把模型总结出来的“客户可能想取消”直接当成权威状态。

更适合 CognitiveFactory 的结构是：

```text
Memory
  ├─ AuthoritativeState
  ├─ EventHistory
  ├─ ConversationMemory
  ├─ DerivedSignal
  └─ MemoryPolicy
```

其中：

- `AuthoritativeState` 可以参与确定性推理；
- `EventHistory` 支持回放；
- `ConversationMemory` 用于上下文连续性；
- `DerivedSignal` 必须标记为推断，不得冒充事实；
- `MemoryPolicy` 决定保留周期、隐私和可使用范围。

## 4. Rule / Policy 不能只停留在自然语言

Sierra 将 Rule/Policy 表达为自然语言业务逻辑，例如高级会员免跨境交易费。[Sierra Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)

这对 Agent 设计很重要，但对生产推理机还不够。CognitiveFactory 应该把它编译成：

```text
自然语言 Policy
  → 结构化条件
  → 类型约束
  → 证据要求
  → 决策结果
  → Action Guard 规则
```

例如：

```yaml
policy_id: refund-after-delivery
when:
  - order.status == delivered
  - claim.type == missing_item
requires_evidence:
  - order_record
  - delivery_record
  - customer_claim
decision:
  missing_evidence: require_review
  evidence_complete: allow_reship_or_refund
```

模型可以帮助生成 Policy 候选，但最终必须经过：

```text
Schema 校验
→ 数据集回放
→ 边界测试
→ 证据门禁
→ Action Guard 验证
```

这正是 CognitiveFactory 可以比普通 Context Engine 更深入的地方。

## 5. Tool 不只是“Agent 的四肢”

把 Tool 映射为 Application Capability / Actuator 是对的，但还要增加两个属性：

```text
Tool = Capability Contract + Side Effect Contract
```

一个 Tool 至少要声明：

```yaml
tool_id: create_refund
kind: write
input_schema: RefundRequest
output_schema: RefundReceipt
requires:
  - refund_eligible
  - authenticated_customer
  - evidence_complete
idempotency: required
approval: amount > 500
side_effect: irreversible
```

所以 Tool 在 CognitiveFactory 中应拆成：

```text
Read Tool
  查询订单、会员、库存、历史记录

Compute Function
  计算金额、资格、风险、阶段

Write Action
  创建工单、补发、退款、发送通知
```

只有 `Write Action` 才必须经过严格的 Action Guard 和幂等控制。

## 6. Glossary 与 Ontology 的关系

把 Glossary 映射到 DDD 的统一语言和企业本体字典，这个判断非常准确。但 Glossary 只是 Ontology 的入口，不是 Ontology 的全部：

```text
Glossary
  = “这个词是什么意思”

Ontology
  = “它是什么类型、有哪些属性、和谁有什么关系、能参与什么推理”
```

例如：

```text
“金卡会员”
  Glossary：产品术语，别名为 Gold Member

  Ontology：
    type = MembershipTier
    linked_to = Customer
    grants = FeeWaiver
    valid_until = Date
    requires = MembershipStatus.active
```

因此在 CognitiveFactory 中：

```text
Glossary → Alias / Term / Canonical Name
Ontology → TBox / ABox / Link / Constraint / Reasoning
```

这是 CognitiveFactory 相比 Sierra Context Block 更重要的底层区别：我们不只是在管理“给模型看的上下文”，还要管理“企业可计算的语义结构”。

## 7. Response Phrasing 不只是品牌语气

Response Phrasing 映射到 Presentation Layer 是正确的，但在企业 Agent 中还包含安全约束：

```text
ResponsePolicy
  ├─ BrandVoice
  ├─ ChannelStyle
  ├─ Language
  ├─ Tone
  ├─ DisclosurePolicy
  ├─ SensitiveDataRedaction
  └─ TruthfulnessPolicy
```

例如：

- 不能把 `Outcome = unknown` 说成“已经退款成功”；
- 不能向用户展示内部风控规则；
- 不能在未经授权时暴露会员、支付或身份证信息；
- 电话、短信、微信、邮件的表达方式不同。

所以 Response Phrasing 属于输出控制层，但必须受事实、权限和结果状态约束。

## 8. 真正让 Sierra 撕开市场的，不只是 8 类 Context

你说“底层逻辑不是模型技术牛”，这点是对的。Sierra 的真正组合是：

```text
Context Blocks
+ Journey Authoring
+ Tool / System Integration
+ Goals / Guardrails
+ Traces
+ Simulations
+ Release Governance
+ Human Handoff
+ Outcome Feedback
```

Agent Studio 提供 Journeys、动态数据、工具、知识管理和 Agent Traces；Agent SDK 则提供目标、Guardrail、可组合能力、确定性/灵活性调节和仿真测试。[Agent Studio](https://sierra.ai/product/agent-studio) [Agent SDK](https://sierra.ai/product/agent-sdk)

Sierra 的 Context Engine 进一步把客户历史、业务信号和下一步行动连接起来，用于支撑长期的客户关系执行。[Context Engine](https://sierra.ai/blog/context-engine) Horizon 则面向跨天、跨周甚至跨月的客户旅程，并结合记忆、同意管理和下一最佳动作。[Horizon](https://sierra.ai/product/horizon)

所以 Sierra 的壁垒更准确地说是：

```text
企业业务目标
  → 上下文装配
  → 工具执行
  → 结果反馈
  → 评测与发布
  → 下一次决策
```

这是一套 Agent Development Lifecycle 和 Customer Relationship Execution Layer，而不是单独的 RAG 或 Prompt 系统。

## 9. CognitiveFactory 应该吸收 Sierra，但不能照搬

CognitiveFactory 的核心可以定义成：

```text
Sierra Context Types
  = Context Authoring Layer

CognitiveFactory
  = Context Authoring
  + Enterprise Ontology
  + Deterministic Reasoning
  + Proof / Evidence
  + Action Guard
  + Dataset Evaluation
  + Runtime Package Release
```

建议最终组合为：

```text
Event
  → Intent
  → Subject / Object Linking
  → Journey Selection
  → Condition Evaluation
  → Context Block Activation
  → Ontology Subgraph
  → Knowledge Retrieval
  → Logic / Policy Reasoning
  → Proof + Evidence
  → Action Proposal
  → Action Guard
  → Tool Execution
  → Outcome
  → Journey State Update
```

这里有一个 Sierra 8 类 Context 中没有被单独突出、但对我们极其重要的东西：

```text
Condition
```

Condition 是所有 Context Block 的连接组织机制：

```yaml
context_block:
  id: refund.policy
  when:
    - intent == request_refund
    - order.status == delivered
  requires:
    - subject.type == Order
  priority: high
  budget: 1200
  evidence_policy: refund.v1
  redaction: customer.payment
```

没有 Condition，8 类 Context 只是静态目录；有了 Condition，才变成真正的 Context Engine。

## 10. 最终评价：Sierra 是上下文编排层，CognitiveFactory 是企业推理层

沿着前面的拆解回到最初的问题，原始判断大约有 80% 是对的，但需要保留三个关键修正：

1. Sierra 的 8 类 Context 更像“Agent 设计与编排的产品级原语”，不等同于企业架构中的完整实体；
2. Journey 和 Workflow 不是简单的“做正确的事”和“正确地做事”二分；
3. Memory、Rule、Knowledge 必须继续拆成权威事实、派生状态、证据和执行约束，否则仍然会把 LLM 的模糊性带进生产。

因此，你的整体判断可以改写为：

> Sierra 把企业 Agent 的运行知识拆成了可组合的 Context Block；CognitiveFactory 则要进一步把这些 Context Block 连接到企业本体、事实、证据、确定性推理和可发布 Runtime Package。

因此：

```text
Sierra 更强的地方：
  Context 工程产品化
  Journeys
  企业工具集成
  渐进披露
  长期客户关系执行
  Agent 生命周期治理

CognitiveFactory 应该更强的地方：
  企业本体
  Object / Link / Event 语义
  Proof / Evidence
  权限与责任边界
  确定性 Policy
  Action Guard
  可回放 Runtime Package
  行业推理包
```

最重要的一句话是：

> Sierra 的 8 类 Context 是 Agent 的“可组合工作材料”；CognitiveFactory 要把这些材料编译成企业可验证、可审计、可执行的推理系统。

公开材料能够确认 Sierra 的 Context Block、Journey、Knowledge、Tool、Guardrail、Trace、Simulation 和 Release Governance；至于它内部是否采用 TBox/ABox、GraphRAG、事件溯源或某种具体数据库实现，不能仅凭这些公开描述直接推断。[Release Governance](https://sierra.ai/jp/blog/release-governance-guardrails-for-agents-at-scale)
