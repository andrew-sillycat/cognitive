---
title: 从 Sierra 与 EA 的关系谈 2B Agent：从渐进式上下文到业务执行
status: Draft
version: v0.2
date: 2026-08-31
---

# 从 Sierra 与 EA 的关系谈 2B Agent：从渐进式上下文到业务执行

## 先不急着造 Agent：2B 的问题到底是什么

企业并不缺一个能够聊天的模型，也不缺几套可以调用 API 的 Skill。企业真正缺的是：当客户、订单、合同、工单或组织事项发生变化时，Agent 能否在正确的业务边界内，使用正确的知识，完成正确的动作，并且在数天、数周甚至数月后仍然知道事情走到了哪里。

这解释了为什么很多 Agent Demo 看起来很聪明，一进入 2B 场景却很快遇到问题：

- CRM 里的“客户”和财务系统里的“客户”不是同一个对象；
- “退款”“补发”“升级投诉”在不同部门有不同的条件和权限；
- 文档里有规则，数据库里有状态，消息里有事件，但它们没有统一语义；
- 模型可以给出一个听起来合理的答案，却不能说明依据是什么；
- Agent 说“已经处理”，外部系统实际上可能没有成功；
- 一个客户可以同时处于多个业务旅程，单一会话线程无法代替生命周期管理。

2B 问题的本质，不是模型不够聪明，而是企业缺少一组能够把非结构化输入可靠映射到企业语义、状态和动作上的架构原语。

所以，2B Agent 的起点不应该是“我们要做多少个 Skill”，而应该是：

```text
企业的业务对象是什么？
什么事件改变了它的状态？
当前要完成的业务目标是什么？
哪些知识和规则在本轮有效？
什么证据足以得出结论？
什么动作允许改变现实？
结果如何回写并推动下一步？
```

本文只讨论 Sierra 与 EA 的关系，以及由此推导出的 2B Agent 方法。Cognitive 尚未开始正式设计，因此本文不把 Cognitive 当作对比对象，也不提前替它下产品结论；后续产品设计应该建立在这套方法论之上。

## 为什么必须是 Agent，而不只是 RPA 或硬编码系统

如果企业的 Rule、Workflow、权限和回执都要求确定，确实会产生一个合理的诘问：为什么不直接写一套表单、工作流或 RPA，反而引入可能产生幻觉的 LLM？

答案不在确定性流程内部，而在流程的入口和边界。传统系统擅长处理已经结构化、字段完备、路径已知的输入；现实中的客户请求、工单描述、附件、邮件、语音、图片和跨系统线索，却经常是不完整、非标准和带歧义的。

LLM 的第一性价值，是完成从高维、模糊、非结构化现实到企业领域语义的“降维与映射”：

```text
自然语言 / 附件 / 对话 / 异常描述
             ↓ LLM：理解、抽取、对齐、追问
Intent Candidate / Object Linking / Domain Event Candidate
             ↓ 身份、类型、来源和证据验证
Confirmed Event / Structured Intent
             ↓ 确定性系统
State Transition / Policy / Action / Receipt
```

LLM 负责识别“用户到底在说什么、缺什么信息、可能关联哪个对象”；EA、本体和业务系统负责确认“这个对象是谁、当前状态是什么、什么规则有效、谁有权执行”。模型输出的候选未经验证不能直接成为业务事实。

因此，2B Agent 的本质可以压缩成一句话：

> 用非确定性的柔性交互，把现实世界映射到企业语义；再用确定性的刚性系统，完成状态流转和副作用执行。

没有 Agent，企业很难消化大量非结构化入口和开放式例外；没有 EA、本体和确定性系统，Agent 的理解又无法安全地改变现实。RPA、工作流和 Agent 不是替代关系：前两者承接稳定的执行路径，Agent 负责处理路径之外的语言、歧义和动态组合。

## 一、先观察 Sierra：它为什么不只是一个 Skill 集合

Sierra 的公开产品资料给出的不是“一个更长的 Prompt”，而是一套围绕业务执行组织上下文的方式。[Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents) 将上下文拆成 Journey、Tool、Rule/Policy、Workflow、Knowledge、Memory、Glossary 和 Response Phrasing，并强调根据条件渐进式披露。[Context Engine](https://sierra.ai/blog/context-engine)则把客户历史、业务信号和结果反馈连接到后续决策；Agent SDK、Studio、[Horizon](https://sierra.ai/product/horizon)和[发布治理](https://sierra.ai/jp/blog/release-governance-guardrails-for-agents-at-scale)把目标、工具、护栏、模拟、Trace、长期旅程和分阶段发布接起来。

我们先不把这些概念直接翻译成 EA，而是逐个观察它们在 Agent 运行中解决什么问题。

### 1. Journey：不是页面流程，而是目标的生命周期

Journey 解决的是：Agent 当前到底在为谁、围绕什么业务目标工作。

例如“处理订单漏发售后”不是一句用户问题，而是一个可能跨越多轮沟通和多个外部系统的业务目标：确认订单、核验签收、判断缺失商品、检查库存、决定补发或退款、等待结果并通知客户。

Journey 至少包含：

```text
goal
trigger
subject / object
state
pending conditions
allowed actions
outcome
completion / timeout / escalation
```

它不规定每一步必须完全相同，而是规定 Agent 应该把什么事情视为同一个长期目标。

### 2. Workflow：是 Journey 阶段内的程序性约束

Workflow 解决的是：在某个 Journey 阶段，有哪些步骤、顺序、必填证据和退出条件不能被跳过。

```text
Journey：处理订单漏发售后

Workflow：
  查询订单
  → 核验签收
  → 判断缺失商品
  → 检查补发库存
  → 必要时请求审批
  → 创建补发单
```

Journey 允许 Agent 根据事实选择路径；Workflow 在需要合规、顺序或程序约束的地方收敛自由度。Sierra 的公开说明也表明，Workflow 更适合作为满足条件时加载的一块 Context，而不是取代所有 Agent 行为的总流程图。[Sierra Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)

可以把两者的关系概括为：**Journey 圈定业务的终局目标，Workflow 划出某个阶段不可逾越的底线路径。**

因此，Journey 与 Workflow 不是“二选一”：

```text
Journey = 目标、触发器、状态和结果
Workflow = 当前阶段需要遵守的程序性约束
```

### 3. Memory：不是一个万能记忆区

Memory 解决的是连续性，但连续性不等于所有历史都可以放进一个上下文窗口。至少要区分：

```text
Authoritative State
  CRM、订单、支付系统确认的当前状态

Event History
  下单、付款、投诉、沟通、退款、外部回执

Conversation Memory
  本次对话中用户已确认的事实和偏好

Derived Signal
  流失倾向、情绪趋势、可能的下一步意图
```

“客户已经付款”可以来自支付系统的权威状态；“客户可能想取消会员”可能只是模型或统计信号。两者都能影响上下文，但不能拥有同样的事实等级、保留期限和权限。

### 4. Rule / Policy：不是写给模型看的提醒

Rule/Policy 解决的是：什么条件必须满足，什么行为必须禁止，什么情况下需要审批。

自然语言规则是业务专家容易维护的入口，例如“金卡会员免跨境交易费”。但生产执行至少还要继续得到：

```text
结构化条件
→ 类型约束
→ 所需证据
→ 缺失时的降级状态
→ 决策结果
→ Action Guard 规则
```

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

### 5. Tool：不是 Agent 的四肢，而是能力与副作用契约

Tool 解决的是 Agent 如何读取企业事实或提交动作，但“查”和“改”不是同一类风险：

```text
Read Tool
  查询订单、会员、库存、合同、历史记录

Compute Function
  计算金额、资格、风险、阶段、归因

Write Action
  创建工单、补发、退款、发送通知、变更状态
```

一个写动作至少需要声明：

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

副作用治理是 2B Agent 与普通消费级对话 Agent 的重要分水岭：回答措辞不理想可以重试，错误退款、重复下单、错误改价和越权通知却会直接改变现实。

真正的企业环境还需要面对 Legacy 系统。很多 ERP、CRM 和行业系统并没有 Agent 友好的 API，接口可能非幂等、字段语义不一致，甚至只能通过旧服务、文件或数据库同步。Agent 与这些系统之间因此需要一层 Anti-Corruption Layer（ACL），也可以称为 Harness Engineering：

```text
Agent
  声明式意图：为 order:8841 申请退款 50 元
            ↓
Capability / Action Contract
            ↓
Anti-Corruption Layer
  身份解析、字段转换、协议适配、幂等、重试、错误归一
            ↓
Legacy ERP / CRM / Payment
  命令式调用：procedure_17(A01, 5000, reason_code=3)
            ↓
原始错误 / 回执
            ↓ ACL 反向翻译
Outcome：insufficient_balance / accepted / pending_review
```

Agent 发出的是与业务语义一致的声明式 Action Intent；ACL 负责将它翻译为底层系统能够执行的命令式调用，并把系统错误重新翻译成 Agent 能理解但不能随意改写的 Outcome。模型不应该直接拼接 Legacy 参数，更不能绕过这层边界直连生产数据库。

模型可以提出 Action，不能凭一句自然语言改变企业事实。经过 ActionGuard 与 ACL 后，外部系统返回的 Receipt 才能形成 Outcome。

### 6. Knowledge：检索材料，不自动生成权威事实

Knowledge 解决的是 Agent 去哪里找到制度、产品、操作和案例信息。RAG、GraphRAG 或其他检索方式都只是找到候选材料；Source、版本、权限和证据定位决定这些材料能否支撑一个业务结论。

```text
Source
  原始文档、系统记录、接口响应、消息

Knowledge
  分段、索引、关联后的可检索内容

Fact
  经过映射和裁决、带来源引用的业务事实

Proof
  说明结论如何由事实和规则推出
```

相似度高不等于事实权威。企业需要的是“这句话来自哪份制度、哪个版本、哪一条记录”，而不是只返回一个相似度分数。

### 7. Glossary：是统一语言的入口，不是完整本体

Glossary 解决的是“企业如何称呼同一件事”。Ontology 继续回答“它是什么类型、有哪些属性、和谁有什么关系、能参与什么推理”。

```text
Glossary
  “金卡会员” = Gold Member 的企业术语

Ontology
  MembershipTier
  linked_to Customer
  grants FeeWaiver
  valid_until Date
  requires MembershipStatus.active
```

如果只有术语表，模型知道词是什么意思，但仍不知道它能否参与退款资格判断，也不知道哪个系统拥有最终状态。

### 8. Response Phrasing：输出层，也必须受事实约束

Response Phrasing 不只是品牌语气，还要包含渠道、披露、敏感数据和真实性约束：

```text
ResponsePolicy
  ├─ BrandVoice
  ├─ ChannelStyle
  ├─ Language / Tone
  ├─ DisclosurePolicy
  ├─ SensitiveDataRedaction
  └─ TruthfulnessPolicy
```

如果 `Outcome = unknown`，Agent 不能说“已经退款成功”；如果 Action 尚未得到回执，响应中必须明确“已提交申请”还是“已完成退款”。表达可以灵活，事实状态不能被话术改写。

## 二、关键分辨：Skill 与渐进式披露不是同一层

到这里可以看到一个常见误区：以为 Agent 只要把更多 Skill 组装起来，就会得到更强的企业能力。实际上，Skill 和渐进式披露解决的是两个不同问题。

### 1. Skill 解决“会做什么”

Skill 是能力、步骤、工具使用方式和输出契约的封装。它适合表达：如何查询订单、如何生成退款提案、如何解释证据缺口、如何提交审批。

```text
Skill
  ├─ purpose
  ├─ instructions
  ├─ tools / functions
  ├─ input / output schema
  ├─ preconditions
  └─ failure handling
```

### 2. 渐进式披露解决“什么时候给它看”

渐进式披露是运行时的选择机制：根据当前 Intent、对象、Journey 阶段、事件、权限和证据状态，决定本轮激活哪些 Context Block、工具和规则。

```text
全量企业能力
  ↓ Intent + Event + Journey + Permission
当前最小工作集
  ↓ Condition
Context / Skill / Tool 按需激活
```

它不是把所有 Skill 预先加载进模型，而是让 Runtime 只暴露当前业务阶段需要的能力。

### 3. 正确组合方式

```text
Skill = 能力的封装
Condition = 能力的激活条件
Context Projection = 当前材料的选择
Policy / ActionGuard = 能力的使用边界
```

例如退款请求到来时：

```yaml
activation:
  when:
    intent: request_refund
    journey_stage: check_eligibility
  load:
    context: [order.state, payment.capture, refund.policy]
    skills: [query_order, check_eligibility, propose_refund]
  withhold:
    skills: [send_marketing_message, change_membership_tier]
```

所以答案不是“用 Skill 还是用渐进式披露”，而是：**用 Skill 封装能力，用渐进式披露决定何时暴露能力**。没有 Skill，能力无法复用；没有渐进式披露，能力会以过量上下文和过宽权限进入模型。

### 4. 更深一层：面向 Agent 的声明式、约束优先架构

Skill 与渐进式披露结合之后，会自然形成一种面向 AI 的声明式架构。传统命令式系统预先规定每一步怎么走；Agent 场景更适合声明当前目标、可用事实、必须满足的约束和允许的动作，再让 Agent 在这个受限空间内选择下一步。

```text
命令式：
  step_1 → step_2 → step_3 → step_4

声明式 / 约束优先：
  Goal
  + Current State
  + Available Context
  + Policy Constraints
  + Evidence Requirements
  + Allowed Actions
  → 求解当前可行的 Next Best Action
```

Journey、Policy、Memory、Workflow Block 和 Tool Contract 共同描述的是一个可行域。Agent 的价值不是无边界地规划，而是在满足约束的候选动作中处理不完整信息、例外和动态组合。必须严格执行的法定程序、财务控制或安全步骤仍然可以由 Workflow 固定；声明式架构不是取消流程，而是只在确有必要的地方固定流程。

可以把一次决策表达为：

```text
NextAction = Solve(
  Goal,
  CurrentState,
  ActivatedContext,
  AvailableCapabilities,
  Policy,
  Evidence,
  Permission
)
```

这使 Context Engineering 从“Prompt 内容管理”提升为 Constraint-Driven Architecture：模型负责在约束空间中理解和生成候选，确定性组件负责检查候选是否属于可执行集合。

## 三、从这些边界推导 Sierra 与 EA 的关系

经过逐项拆解，才可以回答 Sierra 是否属于 EA：它不是传统意义上的 EA 平台，但它把 EA 中与业务执行最接近的部分产品化了。

### 1. EA 管全局，Context Engine 管当前决策

EA 关注战略、能力、组织、价值流、流程、信息、应用、技术和治理；Context Engine 关注当前事件下 Agent 应该看什么、判断什么、做什么。

```text
EA
  企业应该如何被理解和设计

Context Engine
  当前事件发生时，Agent 应该加载什么并完成什么
```

EA 提供全局边界，Context Engine 提供局部投影。二者不是替代关系，而是设计层与执行层的关系。

### 2. 八类 Context 的 EA 映射

| Sierra Context | EA / DDD 中的近似位置 | 需要补充的工程语义 |
|---|---|---|
| Journey | 价值流、业务用例、生命周期 | 对象、状态、触发器、Outcome |
| Workflow | 业务活动、SOP、程序约束 | 顺序、必填证据、退出条件 |
| Rule / Policy | 业务规则、权限和风险治理 | 类型、证据、审批、ActionGuard |
| Tool | 应用能力和 API | 读/写、副作用、幂等、回执 |
| Knowledge | 信息架构、制度和产品知识 | 来源、版本、权限、Evidence |
| Memory | 状态、历史、会话、信号 | 权威等级、生命周期、隐私 |
| Glossary | 统一语言、术语和别名 | TBox、ABox、身份和关系 |
| Response Phrasing | 品牌、渠道和体验规范 | 真实性、披露和敏感信息规则 |

Sierra 的 Context 更像 Agent 设计与编排的产品级原语；企业要把它们用于生产推理，还需要 Object、Property、Link、Event、Source、Evidence、Proof、Permission、Version 和 Release。

### 3. 本体是 EA 的语义压缩层

本体可以被理解为 EA 的机器可读语义存储，但不是 EA 全部内容的复制品：

```text
EA 的能力、对象、组织、关系、规则、状态和边界
                         ↓
Ontology 的 Object / Property / Link / Event / Policy / Evidence
                         ↓
当前事件下的 Ontology Subgraph
```

本体规定企业世界允许如何表达；ABox 和事件记录当前世界是什么状态；Source 和 Evidence 说明为什么相信；Logic 和 Policy 说明可以推出什么以及是否可以行动。

Palantir Foundry 提供了一个值得参照、但不能被简化的例子。Palantir 官方文档把 Object、Link 和 Action 的定义组成 Ontology，并称其为组织的数字化表示；其更完整的 Ontology System 又明确强调 Data、Logic、Action 和 Security 的一体化，以及对运行系统的读写闭环。[Palantir Foundry introductory concepts](https://www.palantir.com/docs/foundry/getting-started/introductory-concepts) [The Ontology system](https://www.palantir.com/docs/foundry/architecture-center/ontology-system)

因此，不能简单地把 Palantir 说成“静态数据本体”，它本身就包含 Action、权限、状态变化和运行应用。更准确的对照是：Palantir 的公开架构以企业对象及 Data/Logic/Action/Security 的运营层为中心；Sierra 的公开叙事更强调客户交互、Journey、Memory 和按条件装配 Context。前者像企业运行世界的骨架与关节，后者强调在一次次客户事件中如何调动这些结构。两者体现的是不同的产品切入面，而不是谁简单填补了谁的空白。

用一个不严格但直观的比喻：**Ontology 提供骨架和关节，Context 为当前动作调动肌肉、感知和注意力。** 没有骨架，上下文无法稳定落到业务对象；没有动态 Context，再完整的语义结构也不会自动知道本轮应该关注什么。

## 四、2B 的正确打法：从一个业务闭环开始，而不是从平台开始

### 1. 第一步：选择一个可量化的业务结果

不要先做“企业通用 Agent”，也不要先做一个拥有上百个 Skill 的工作台。先选一个对象明确、事件清晰、结果可验证的业务闭环：

```text
零售：退款资格与退款申请
物流：异常件补偿与重新派送
金融：授信材料补齐与审批准备
政务：事项分拨与责任证明
销售：商机阶段推进与下一步触达
```

第一个用例必须有明确的 Outcome，例如“退款申请被支付系统接受”“补发单创建成功”“材料缺口已确认”，而不是“模型回答得更自然”。

### 2. 第二步：先建最小业务世界

只为这个闭环建立必要的对象和关系：

```text
Customer
Order
Payment
RefundRequest
Evidence
Approval
```

不要一开始就建立全企业本体。先把对象身份、状态、来源、权限和关系端点做正确，再随着真实失败案例增量扩展。

### 3. 第三步：把事件和 Journey 连接起来

事件是“发生了什么”，Journey 是“围绕什么目标持续推进”。

```text
refund_requested
  → 选择已有 after_sale JourneyInstance
  → 若无匹配实例则按触发条件创建
  → 读取当前阶段和未完成条件
  → 进入 check_eligibility
```

同一个客户可以同时拥有多个 JourneyInstance：售后退款、会员续费、投诉处理可以并行存在。一次对话只需要选择一个 `focus_journey`，其他相关旅程保持可见但不混用权限和完成条件。

### 4. 第四步：先只读，再受保护地写

2B 落地顺序应该是：

```text
只读查询
  → 确定性计算
  → Proof / Evidence
  → Action Proposal
  → 人工审批
  → 外部系统执行
  → Outcome 回执
```

先证明 Agent 能正确理解和解释，再让它提出动作，最后才开放有副作用的写操作。每个写动作都要有身份、权限、证据、幂等、审批、审计和回读。

### 5. 第五步：用数据集和回放替代 Demo 评价

一组成功 Demo 不能代表 2B 质量。验证集至少要包含：

```text
正常样例
边界样例
缺失事实
冲突事实
权限隔离
重复事件
超时和外部失败
历史版本
```

评测要分开统计候选召回、实体映射、规则闭合、证据完整、Action 资格、外部执行和最终业务 Outcome。不能只给一个“Agent 成功率”。

### 6. 第六步：像软件一样发布 Agent 能力

一个可运营的 2B Agent 必须有：

```text
版本
验证报告
签名摘要
灰度流量
A/B 对比
Trace
回放
回滚
```

“高速换轮胎”指的是原子切换推理包或上下文版本指针，而不是修改正在运行会话的规则。新会话使用新版本，旧会话继续使用锁定的快照，外部已确认的 Outcome 永久保留。

HITL（Human-in-the-loop）也不只是上线初期的临时兜底。对于歧义事实、高风险动作、规则冲突和首次出现的例外，运营专家的确认与修正是形成高质量 Gold、Policy 变更和边界案例的重要来源。Agent 不能把一次对话总结自动晋升为新规则；人的修正应当带着原因、证据、适用范围和审批进入下一次验证与发布。

但 HITL 也不是唯一的权威反馈源。外部系统回执、业务结果指标、用户明确纠正、审计结论和制度版本变化都可能提供权威反馈。正确的闭环是：

```text
Trace / Receipt / KPI / Human Correction
             ↓
结构化归因与案例标注
             ↓
Ontology / Policy / Dataset 候选变更
             ↓
回放、评测、审批和发布
```

这样，系统学习的是经过治理的业务反馈，而不是 Agent 对自身表现的主观总结。

## 五、用一个零售例子看完整的 2B 数据流

以“客户申请退款”为例，正确的 2B Agent 不是收到一句话后直接调用 `create_refund`，而是经过以下链路：

```text
客户消息 / 支付事件
        ↓
Event Gateway：接收、去重、排序、记录来源
        ↓
Intent Router：识别 refund_request 候选
        ↓
Journey Resolver：选择或创建 after_sale JourneyInstance
        ↓
Context Projection：加载订单、支付和退款 Policy
        ↓
Reasoning：检查资格并生成 Proof
        ↓
ActionGuard：校验身份、证据、权限、幂等和审批
        ↓
Integration ACL：将声明式 Action 翻译为 Legacy 命令
        ↓
支付系统：创建退款申请或返回原始错误
        ↓
Integration ACL：归一回执和错误语义
        ↓
Outcome：receipt / rejected / pending
        ↓
更新对象状态、Journey 阶段和 Trace
```

可以把运行时结果表达为：

```json
{
  "intent": "refund_request",
  "focus_journey": "journey:after-sale:42",
  "context": ["order.state", "payment.capture", "refund.policy"],
  "decision": "eligible",
  "proof": {
    "status": "closed",
    "evidence": ["order-db:8841", "payment-ledger:8841"]
  },
  "action_proposal": {
    "id": "create_refund_request",
    "status": "requires_approval"
  },
  "outcome": null,
  "trace_ref": "trace:77a"
}
```

如果支付系统没有回执，结果只能是 `pending` 或 `unknown`，不能在对话里被包装成“退款成功”。这就是 2B 与普通聊天 Agent 的分界线。

## 六、2B 产品应该提供什么 UX

### 1. 给业务专家：看懂为什么

业务专家需要看到：

```text
当前对象
当前事件
当前 Journey
本轮加载的 Context
使用的规则
支持结论的证据
缺失或冲突的事实
将要产生的动作
```

而不是只看到一个模型回答。企业购买的不是魔法黑盒，而是一台可追溯、可审计、可干预的自动化业务机器；解释的重点也不是暴露模型的内部思维过程，而是展示结构化决策依据。

GraphRAG 或显式 Evidence Graph 对多跳关系、来源路径和责任链解释很有帮助，但“使用图”本身不产生权威性。真正的优势来自治理后的对象身份、SourceRef、版本、权限、规则和 Proof 链；如果这些基础缺失，GraphRAG 仍然只是在图结构上召回候选内容。

### 2. 给领域设计者：组合可执行语义

领域专家需要能够维护：

```text
术语与别名
对象与关系
Journey 与 Workflow Block
Policy 与 Evidence Gate
Tool Contract 与 Action
Outcome 与状态转移
```

LLM 可以帮助生成候选，但所有候选都要落到结构化定义、来源和验证案例中。

### 3. 给运营与治理人员：发布和追责

运营人员需要看到版本差异、灰度结果、失败 Trace、人工复核比例、ActionGuard 拦截原因和外部回执。企业买的不是一个“看起来会思考”的黑盒，而是一套可以解释、回放和改进的业务执行系统。

## 七、需要避免的五个错误

### 错误一：把 Agent 等同于 Skill 集合

Skill 只是能力封装。没有本体、对象状态、事件、权限、证据和结果回执，Skill 越多，系统越难管理。

### 错误二：把所有 Context 一次性塞给模型

全量上下文会增加噪声、成本和越权机会。应通过 Intent、Journey、Condition 和权限过滤做渐进式披露。

### 错误三：把 Workflow 做成总流程

企业业务存在例外、等待和多路径。Workflow 应该是特定 Journey 阶段的程序性约束，不是所有业务的唯一组织方式。

### 错误四：把模型记忆当成权威状态

模型总结、情绪判断和可能意图属于派生信号，不能覆盖 CRM、订单或支付系统的权威事实。

### 错误五：先做平台，再找用例

2B 的正确顺序是先用一个可验证的业务闭环证明价值，再抽象通用能力、包格式和治理机制。平台抽象必须从真实失败案例中长出来。

## 八、最终推导：2B Agent 的正确架构

经过前面的分析，可以得到一条循序渐进的结论：

第一，Sierra 的价值不在于八个 Context 名称，而在于把业务目标、上下文、工具、规则、记忆、长期旅程和发布治理组织成可持续执行的系统。

第二，这套系统可以映射到 EA，但它不是完整 EA。EA 提供企业全局的能力、对象、组织、流程和治理边界；Context Engine 把与当前事件有关的部分投影出来。

第三，本体是 EA 中可机器读取、可查询、可证明、可执行的语义浓缩层。它让 Agent 不只是“读到一些资料”，而是知道对象是什么、关系是什么、状态是什么、证据是什么、什么动作被允许。

第四，Skill 与渐进式披露必须同时存在：Skill 封装能力，Condition 决定激活，Context Projection 选择材料，Policy 和 ActionGuard 限制动作。这共同构成声明式、约束优先的运行空间。

第五，2B 的落地必须围绕业务结果、事件、Journey、证据、Action 和 Outcome 展开，先只读、后提案、再审批写入，最后用版本、回放和灰度把它运营起来。

第六，引入 LLM 不是为了替换确定性系统，而是用它处理非结构化输入、歧义和例外，将现实请求映射成受类型和证据约束的领域事件；后续的状态流转、权限和副作用仍由确定性系统托底。

第七，Agent 与 Legacy 系统之间必须有防腐层。业务侧提交声明式 Action Intent，ACL 将其翻译为底层命令、处理幂等和错误，再把外部结果归一成可追踪的 Outcome。

因此，2B Agent 的基本形态不是：

```text
LLM + 一堆 Skill
```

而是：

```text
企业 EA 边界
  + 统一语言与本体
  + LLM Mapping / Object Linking
  + 权威状态与事件
  + 渐进式 Context Projection
  + Constraint-Driven Skill Activation
  + Knowledge / Evidence
  + Logic / Policy
  + Guarded Action
  + Integration ACL / Legacy Adapter
  + Outcome / Journey 生命周期
  + Trace / Evaluation / Release
```

Sierra 让我们看见了“上下文工程”如何成为企业 Agent 的产品核心；EA 让我们看见这些上下文背后必须有稳定的企业语义；2B 的正确打法，则是从一个真实业务闭环出发，把二者逐步连接起来。

这条路径不要求一开始就设计一个庞大的企业 AI 平台，也不要求一开始就决定所有技术名词。先把一个业务对象、一个事件、一个 Journey、一组证据和一个可回执的 Action 做成闭环，企业 Agent 才真正开始从 Demo 走向生产。

---

## 附录：Gemini 生图提示词

以下提示词用于本文的正文配图。每张图只表达一个认知锚点，建议使用 Gemini 单张生成 16:9 横版图片。统一要求：纯白背景、黑色手绘线稿、轻微不规则笔触、大量留白、克制的红橙蓝批注；小黑必须参与核心动作，不要把它画成装饰性吉祥物。图内不生成标题、段落、UI 截图或大段文字。

### 01｜为什么 2B Agent 必须存在

```text
生成一张 16:9 横版中文文章配图，纯白背景，极简黑色手绘线稿，轻微抖动的笔触，大量留白，清爽、克制、略带荒诞的产品草图感。画面只表达一个意思：Agent 把混乱的非结构化现实映射成企业可以执行的确定性事件。

画面中心是小黑：黑色实心、白色圆点眼睛、细腿、空白而认真表情。小黑正在把一团由邮件碎片、语音波形、皱掉的工单纸和模糊附件组成的“现实混乱”塞进一个奇怪的金属压印机；压印机另一侧吐出一张干净、带明确孔位的白色业务事件卡，并落进一个坚固的企业状态盒子。小黑一只脚卡在压印机里，认真地转动一个很大的旋钮，动作有点荒诞但成立。

橙色只用于从混乱纸团到事件卡的单一路径，红色只标出一个未对齐的纸角，蓝色只表示小黑正在识别的模糊语音波形。不要画正式流程图、网格、PPT、科技感界面，不要让文字承担解释，不要生成标题或可读文字。
```

### 02｜Sierra 的 Context 不是八个菜单，而是按条件打开的工作材料

```text
生成一张 16:9 横版中文文章配图，纯白背景，黑色手绘线稿，留白充足，少量红橙蓝手写色块，风格像一个认真做系统设计的人在白纸上画出的怪诞产品草图。

画面表现一个巨大的白色抽屉柜，但抽屉不是整齐排列，而是像一朵收拢的花瓣围绕一个小小的中央孔洞。八个抽屉里隐约放着不同形状的物件：一条旅程绳、一个工具扳手、一张规则卡、一段步骤带、一本知识册、一颗记忆石、一块词语标签和一张语气面具。中央的小黑戴着过大的单孔护目镜，正在拉动一个“条件闸门”，只让其中两三个抽屉的内容通过孔洞落到一张正在处理的订单纸上。

小黑必须是核心动作主体；橙色表示被激活的少量材料，蓝色表示当前上下文窗口，红色表示被挡住的无关材料。不要把画面做成八宫格、架构图或菜单截图，不要生成标题和任何可读文字，抽屉上的符号保持抽象。
```

### 03｜Skill 与渐进式披露的分工

```text
生成一张 16:9 横版中文文章配图，纯白背景，极简黑色手绘线稿，轻微不规则线条，大量空白，冷静、简洁、荒诞但不幼稚。

画面是一座很大的旧式剧院后台，远处堆着许多不同形状的工具箱，代表可复用的 Skill；前景只有一扇很窄的舞台小门，门上没有文字。小黑站在门边，认真地用一把细长钥匙只打开当前需要的那一扇门，门后露出一个小小的订单对象、一个规则卡片和一只可控的扳手。其他工具箱仍然关着，安静地堆在黑暗但干净的后台。

橙色只画从小黑到当前小门的一条细路径，蓝色表示门内的当前 Context，红色只标出一只被禁止使用的工具箱。不要画流程图、箭头网络、软件界面或大量标签；图内不生成标题和可读文字。核心隐喻是“Skill 封装能力，渐进式披露决定何时暴露”。
```

### 04｜EA、本体与动态 Context

```text
生成一张 16:9 横版中文文章配图，纯白背景，黑色手绘线稿，少量红橙蓝色彩，大量留白，像一张有点怪但很清楚的企业语义草图。

画面中心是一具非常简洁的黑白“企业骨架”，骨架由对象关节、关系杆和状态节点组成，但不要画成医学骨骼；它更像一座由木质连接件组成的城市骨架。小黑正在用一条柔软、橙色边缘的“动态肌肉带”把骨架中当前的一小段连接起来，肌肉带只覆盖一个客户、一个订单和一个状态变化，其他骨架保持安静。旁边有一只小蓝色探照灯，照亮当前要执行的局部；远处的整体骨架保持留白。

核心意思是：Ontology 是 EA 的可执行语义骨架，Context 是面向当前事件的动态投影。小黑必须在连接骨架和肌肉之间做实际动作，例如缝合、拧紧或固定关节。不要生成完整架构图、金字塔、科技 UI、标题或可读文字。
```

### 05｜2B 的正确打法：从业务闭环而不是平台开始

```text
生成一张 16:9 横版中文文章配图，纯白背景，黑色手绘线稿，极简、克制、留白充足，具有手绘产品草图的荒诞感。

画面是一张很长但非常空的企业服务柜台，左侧放着一张客户手写的退款纸条和一个订单小盒子，中间是小黑正在操作的三孔打孔器，右侧是一扇只允许一张“回执纸”通过的小门。小黑把退款纸条先压成一个规整的业务事件，再把它送到带锁的动作闸门前；闸门后面只露出半张外部系统回执。小黑一只手拿着证据放大镜，另一只手扶着打孔器，认真检查每个孔位。

橙色只表示从客户输入到回执的主路径，红色只表示闸门上一个缺失证据的位置，蓝色表示等待外部回执的状态。不要画成标准流程图，不要画大量节点和箭头，不要生成标题或可读文字。核心意思是：先选一个可量化的业务结果，再从只读、证明、提案走到受保护的写入。
```

### 06｜HITL、证据与版本发布

```text
生成一张 16:9 横版中文文章配图，纯白背景，黑色手绘线稿，少量红橙蓝批注色，大量留白，冷静、认真、略带黑色幽默。

画面中心是一台很小的旧式“业务判断缝纫机”。小黑正在机器里缝合一条由 Trace、外部回执和用户纠正组成的线，但线的末端必须经过一个坐在旁边的人类运营专家手中的放大镜。专家不是老板姿态，而是认真检查一块证据布片；通过检查后，小黑把缝好的补丁贴到一只标有抽象版本刻度的轮胎上。远处放着两个不同大小的轮胎，代表灰度版本和回滚版本，但不要写文字。

红色只表示需要人工复核的断线，橙色表示从 Trace 到修正再到新版本的路径，蓝色表示外部回执和观察信号。不要画成发布流程图或仪表盘，不要生成标题、段落和可读文字。核心意思是：HITL 是持续获取治理反馈的重要入口，规则和版本必须经过回放、评测和审批才能更新。
```
