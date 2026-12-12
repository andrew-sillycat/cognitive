---
title: Sierra 的 ADP 为什么不是知识图谱
status: Draft
date: 2026-08-25
---

# Sierra 的 ADP 为什么不是知识图谱

> ADP 的关系可以用三元组理解，但它未必需要用三元组实现。真正的核心，是把企业事实编译成当前 Agent 能消费、能行动、能回写的上下文。

讨论 Sierra 的 Context Engine 和 Agent Data Platform（ADP）时，很容易滑向一个熟悉的解释：既然系统要理解客户、订单、设备、订阅和家庭关系，那它一定在背后建了一张知识图谱，关系也一定以 RDF 三元组保存。

这个判断有一半是对的。

从业务语义看，Sierra 确实需要处理实体、关系、事件、记忆和结果。用“客户购买了什么”“客户与哪些设备关联”“哪些行为暗示取消意图”来描述它，天然带有图谱味道。

但从公开材料能支持的范围看，不能进一步断言 Sierra 的 ADP 内部就是三元组存储、本体推理或图数据库。更合理的理解是：它把企业已有的结构化系统、实时信号和交互记忆，在决策发生时投影成一个面向 Agent 的上下文。

这是一种和 Palantir Ontology 很不一样的路线。

## 一、先把三个问题分开

“是不是三元组”至少包含三个不同的问题：

1. 业务关系能不能用三元组表达；
2. 系统内部是否把关系持久化成三元组；
3. Agent 在一次决策时是否需要看到完整的图。

第一个问题通常答案是可以。客户购买订单、订单包含商品、客户属于某个家庭，这些都能表达成：

    (Jess, PURCHASED, Order_456)
    (Order_456, CONTAINS_PRODUCT, iPhone_17)
    (Jess, MEMBER_OF, Household_12)

第二个问题没有公开证据可以确认。Sierra 的公开材料强调的是 Context Engine、customer data、signals、continuous reasoning、next-best action 和 data sovereignty，并没有公布一套 RDF Schema、SPARQL 接口或内部三元组存储设计。

第三个问题通常答案是否定的。Agent 并不需要在每次决策时读取客户关系网络的全部边。它需要的是围绕当前目标筛选出来的一小段上下文：相关订单、当前保单、最近一次失败、客户偏好、正在等待的外部结果，以及会改变下一步决策的信号。

因此，三元组可以是分析工具，却不必是运行时的唯一数据结构。

## 二、ADP 更像三种表示的组合

### 1. 结构化事实：关系型系统里的外键

客户、订单、订阅、账单和库存，通常已经存在于企业的 System of Record（SoR）中。它们的关系主要通过主键和外键表达：

    orders.customer_id -> customers.id
    subscriptions.customer_id -> customers.id
    order_items.order_id -> orders.id

从业务语义看，这是“客户购买了商品”；从物理实现看，它可能只是一次带条件的查询：

    SELECT orders.*, order_items.*
    FROM orders
    JOIN order_items ON order_items.order_id = orders.id
    WHERE orders.customer_id = 'jess_123'
      AND order_items.product = 'iPhone 17';

如果 ADP 的目标是服务 Agent，而不是重建企业数据仓库，那么直接查询 SoR 有两个好处：

- 不需要把所有业务数据复制成另一套图；
- 可以在决策时读取最新状态，避免本地副本滞后。

这并不意味着外键关系没有语义。相反，ADP 必须知道哪些外键代表客户、订单和订阅之间的业务关系，才能把结果组装成 Agent 能理解的上下文。只是这种语义可能存在于连接器、查询模板、上下文模块或业务配置中，而不一定以 RDF 谓词的形式持久化。

### 2. 交互记忆：向量加元数据

客户在对话中表达的偏好、未解决的问题和过去的处理结果，不一定适合进入企业的结构化表。

例如：

    “Jess 最近从伦敦回来，更愿意使用短信沟通。”
    “Jess 连续拒绝了两次优惠，但仍在使用一个设备。”
    “上一次退款请求因为超过期限被拒绝。”

这类信息可能以文本、摘要或嵌入向量的形式保存，再附带客户、时间、渠道、来源和置信度等元数据：

    customer_id: jess_123
    timestamp: 2026-08-20
    source: conversation
    type: preference
    text: preferred SMS after travel
    embedding: [ ... ]

决策时，系统可以用“退货、保修、优惠、取消”等查询检索相关记忆，再与实时订单和政策信息合并。

这里的关键不是“向量数据库一定是 Sierra 的内部选型”。公开资料不足以支持这个结论。更严谨的说法是：对非结构化交互记忆而言，语义检索加元数据过滤是一种合理的实现方式，也符合 Sierra 对 memory、contextual relevance 和 compounding outcomes 的公开描述。

### 3. 运行时上下文：一次决策的临时投影

当客户问：

    “我的 iPhone 17 还能退货吗？”

Agent 真正需要的可能是：

    客户：Jess
    订单：Order_456
    商品：iPhone 17
    购买日期：2026-08-01
    当前状态：已送达
    退货政策：30 天
    相关记忆：客户曾询问保修，偏好短信
    当前信号：没有高风险欺诈信号

这组内容不是完整客户图，也不是一份永久保存的三元组集合。它是由当前意图、当前目标和权限范围决定的上下文切片。

可以把一次决策描述成：

    用户问题 / 业务信号
          ↓
    身份归一
          ↓
    查询 SoR 的最新事实
          ↓
    检索相关交互记忆
          ↓
    合并关系和政策
          ↓
    相关性筛选与权限过滤
          ↓
    组装 Agent 上下文
          ↓
    提出下一步行动

这就是 Paging 或 contextual relevance 的工程意义：让 Agent 获得“现在需要的事实”，而不是让它拥有“所有可能的事实”。

## 三、为什么 ADP 没必要从零建一套三元组

如果一个系统的主要任务是通用知识推理、跨域图遍历或本体一致性检查，三元组很有价值。但 ADP 面对的是另一类约束。

### 建模成本

三元组系统需要显式定义实体类型、关系类型、域和值域，还要处理版本、来源、冲突和删除。客服和服务场景中的实体关系会随行业、客户和业务流程变化。把所有关系预先抽象成统一本体，投入很大。

### 数据来源

企业已经有 CRM、账单、订单、支付、医疗和预约系统。把这些数据批量抽成三元组，会引入复制、同步、权限和一致性成本。对一个以行动为目的的 Agent，最新订单状态通常比一张稍有延迟的本地关系图更重要。

### 查询模式

知识图谱擅长模式匹配：

    找出购买过 iPhone、位于 London、且有未解决工单的客户。

Agent 决策往往需要的是一个组合上下文：

    当前客户的订单状态 + 与当前意图相关的政策 + 最近一次失败原因 + 可执行的下一步。

这更像查询、检索、筛选和上下文编译的组合，而不是一次完整的图遍历。

### 更新频率

客户关系、订单状态和交互记忆可能随事件实时变化。三元组当然也能处理更新，但每一条边的新增、撤销、溯源和权限变更都需要治理。对于 ADP，更实用的选择可能是保留权威事实在 SoR，把交互观察异步沉淀为记忆，再在决策时投影。

### 消费方

三元组的典型消费方是 SPARQL 查询、图算法和规则推理。ADP 的直接消费方是 Agent。Agent 需要的是一份具有语义、权限和时间边界的上下文，而不是未经编译的三元组集合。

核心原因不是三元组“不好”，而是 ADP 的问题不同：它优先解决决策相关性、数据主权和跨系统行动，不优先解决通用图谱推理。

## 四、Context Engine 的真正工作：从事实到决策

如果不把 Context Engine 简化成“知识图谱”，它的结构会更清楚。

### 身份解析：many keys, one entity

同一个客户可能有 CRM ID、账单 ID、设备账户 ID、邮箱和电话号码。身份解析把这些键绑定到统一实体，但不必把所有源数据复制到一个中心库。

身份解析的输出至少要带来源和置信度：

    canonical_entity: customer:jess_123
    source_keys:
      - crm:00421
      - billing:88917
      - support:jess@example.com
    confidence: 0.98
    evidence:
      - verified_email
      - verified_phone

这一步是后续关系和记忆不被污染的前提。

### 关系组织：many entities, one graph

关系不一定由一个图数据库保存，但系统必须能够在运行时回答：

- 这个客户属于哪个家庭；
- 这个设备属于哪个订阅；
- 这个订单对应哪个客户和商品；
- 这个未解决问题是否与当前订单有关；
- 这次优惠是否已经尝试过。

这些关系可以来自外键查询、API 连接器、事件流、记忆元数据或运行时关联。对 Agent 来说，重要的是关系可被消费、可被解释、可被权限过滤。

### 信号理解：many events, one meaning

一条价格变更、一条暂停询问和一次设备活跃，单独看都很弱；放在同一个客户和目标上下文中，可能形成“取消意图较高”的信号。

信号不是事实的替代品。它应当保留：

    signal:
      type: cancel_intent
      value: high
      derived_from:
        - billing_change: price_increase
        - conversation: pause_inquiry
        - device: active
      observed_at: 2026-08-20
      confidence: 0.76

这样 Agent 可以消费信号，审计系统仍能追溯信号由哪些事件产生。

## 五、八类 Context Type 是业务契约，不是栏目菜单

Sierra 公开资料将上下文分为 Journey、Tool、Rule/Policy、Workflow、Knowledge、Memory、Glossary 和 Response phrasing。

可以按它们对 Agent 的作用分为四组：

| 组别 | 类型 | 作用 |
|---|---|---|
| 决策目标 | Journey、Workflow | 要达成什么，哪些步骤不能跳过 |
| 行动边界 | Rule/Policy、Tool | 哪些事情允许做，如何调用系统 |
| 事实与语义 | Knowledge、Memory、Glossary | 知道什么，记得什么，企业如何命名 |
| 表达约束 | Response phrasing | 以什么品牌和渠道规则回应 |

它们不能被处理成同一种文本：

- Journey 需要实例状态和目标结果；
- Workflow 需要步骤、前置条件和检查点；
- Rule 需要可判断的条件；
- Tool 需要输入输出、权限、超时和副作用；
- Memory 需要时间、来源、置信度和更新策略；
- Glossary 需要统一术语；
- Response phrasing 只影响表达，不应改变业务资格。

这组区分决定了上下文的装载时机，也决定了哪些内容可以由模型修改，哪些内容必须经过发布和审批。

## 六、从 Context 到 Action：为什么要有确定性门

上下文组装完成后，Agent 仍然不能直接改变系统状态。

一个安全的行动路径应包含五个阶段：

    1. Action Proposal
       模型提出对象、动作、参数和理由

    2. Eligibility / Policy Gate
       查询对象状态，判断资格、额度、时间和边界

    3. Identity / Approval
       确认最终用户、代理身份和人工审批要求

    4. Tool Gateway
       通过 MCP、REST 或连接器调用外部系统

    5. Outcome Reconciliation
       回读外部系统，确认成功、部分成功、失败或待处理

例如“给订单退款”并不是一个简单的函数调用：

- 订单是否属于当前客户；
- 是否在退货期限内；
- 商品是否属于不可退类别；
- 退款金额是否超过 Agent 权限；
- 是否已经执行过退款；
- 支付系统返回成功后，CRM 是否完成状态更新；
- 超时重试是否会造成重复退款。

模型可以处理自然语言和候选方案，但这些问题需要确定性系统、事务边界和审计记录。

## 七、长周期 Agent 的状态不在聊天记录里

Sierra 的 Horizon 强调跨互动、跨天或跨周推进目标。要实现这一点，系统保存的核心对象不是完整聊天记录，而是可恢复的目标实例：

    goal_id
    subject_entity
    desired_outcome
    current_stage
    completed_steps
    waiting_for
    external_references
    last_outcome
    next_wakeup_at
    policy_version
    context_snapshot

当信号或时间条件到达时，系统重新读取最新事实，重组上下文，再执行下一步。

这是一种滚动式规划：

- 不提前把所有未来步骤写死；
- 每次只推进一个可验证的动作；
- 外部结果到达后再决定后续；
- 失败时进入等待、补偿、换渠道或人工升级。

公开资料没有确认 Sierra 使用 DAG、HTN、MCTS 或其他固定规划算法。可以从产品行为推断它需要目标状态、唤醒、重规划和抑制机制，但具体算法仍应标记为未知。

## 八、Agency：运行时解决的是等待和安全

Agency 公开文章讨论的是安全、可扩展的 Agent 沙箱。它展示了另一层问题：即使目标和行动设计好了，Agent 也要有一个能持久运行、隔离执行、休眠恢复的宿主。

公开能力包括：

- 控制面负责创建和删除 Runner、模板、权限和调度；
- Runner 运行在隔离的 Kubernetes 工作负载中；
- 模型密钥放在沙箱外的代理层；
- 应用和 Runner 通过消息队列解耦；
- 持久卷保留代码和中间状态；
- checkpoint 和事件重放支持恢复；
- Hibernation 释放长期空闲的计算资源；
- Pre-warm 降低重新唤醒的延迟。

它解决的是一个经济问题：长周期目标大部分时间在等待。如果每个目标都永久占用高规格计算资源，系统无法扩大；如果每次等待都销毁进程，目标又无法可靠恢复。

需要注意，Agency 公开文章主要描述 Pinecone 和 Ghostwriter。它证明 Sierra 具备一套通用执行基础设施，但不能据此确认 Horizon 客户 Agent 直接运行在相同 Runner 上。

## 九、Sierra 与 Palantir Ontology：两种不同的企业 AI 路线

Sierra 和 Palantir 都在处理企业数据、业务对象和行动，但它们的核心取向不同。

| 维度 | Sierra ADP / Context Engine | Palantir Ontology |
|---|---|---|
| 关系来源 | SoR 外键、API、事件、记忆和运行时关联 | 显式 Object、Link、Property |
| 数据策略 | 尽量消费已有系统，运行时组装上下文 | 通过 Ontology 统一业务对象与关系 |
| 本体要求 | 公开资料未显示统一显式本体层 | Object Type、Link Type、Action Type 是核心 |
| 查询方式 | 外键查询、语义检索、相关性筛选和 Paging | 对象查询、图关系、Action 提交 |
| 目标 | 让 Agent 在客户关系中做出下一步 | 让企业通过统一语义层分析和改变业务世界 |
| 主要代价 | 关系语义分散，跨场景一致性治理更难 | 建模、映射、发布和迁移成本更高 |
| 适合的问题 | 多系统服务、长期客户关系、快速接入 | 复杂业务对象、跨域分析、严格行动治理 |

两者并不是简单的先进与落后。

Sierra 的外挂型路线降低了接入成本，不要求先重构企业数据；代价是关系语义可能分散在连接器、查询、上下文模块和记忆系统中。Palantir 的本体路线提高了语义一致性和可治理性；代价是企业需要投入更多建模和数据映射工作。

## 十、什么时候应该用三元组，什么时候不该用

三元组并不是一个必须全盘采用或全盘拒绝的选择。

适合显式三元组或图模型的场景包括：

- 关系本身是核心业务资产；
- 需要跨域多跳查询和图算法；
- 需要对关系进行版本、溯源和权限治理；
- 需要统一不同系统中的同一业务对象；
- 需要把规则、关系和行动绑定在稳定本体上。

更适合保留 SoR 并运行时投影的场景包括：

- 企业已经有多个权威系统；
- 目标是快速提供客户服务或下一步行动；
- 事实更新频繁，实时状态比本地复制重要；
- 交互记忆变化快，主要用于当前决策；
- 业务关系还没有稳定到值得建立统一本体。

在实践中，混合架构往往更合理：

    权威事实：留在 SoR
    稳定语义：用本体或关系契约表达
    交互记忆：用文本、向量和元数据保存
    实时信号：用事件流和派生状态表达
    决策输入：运行时投影成上下文切片
    行动结果：回写 SoR，并沉淀为 Outcome

这样既不会为了追求“全图化”复制所有业务数据，也不会把稳定的业务关系全部埋在 prompt 和连接器代码里。

## 结语：三元组是表示法，Context 是决策产品

ADP 不使用三元组，并不表示它没有关系语义；能够用三元组概念化理解，也不表示它内部就有一张 RDF 图。

更准确的结论是：

**Sierra 选择把企业事实、关系、事件和记忆保留在不同的存储与接入边界中，在决策发生时生成一份面向 Agent 的上下文投影。**

这条路线的护城河不在某个向量数据库或某个模型，而在三件事的长期积累：

- 哪些企业事实可以被安全消费；
- 哪些上下文对什么决策真正相关；
- 哪些行动和结果能够形成可复用的业务经验。

Palantir 更像是在建立一个显式的企业语义世界；Sierra 更像是在已有企业世界之上建立一个持续决策层。

两者最终都要回答同一个问题：Agent 看到的事实是否正确，采取的行动是否被允许，结果是否真实发生，下一次判断是否因此变得更好。

## 参考资料

- [Sierra Horizon 产品页](https://sierra.ai/product/horizon)
- [Context Engine 产品页](https://sierra.ai/product/context-engine)
- [Rent the intelligence, own the relationship](https://sierra.ai/blog/context-engine)
- [Context engineering: the key to great agents](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)
- [Agency: Secure, scalable sandboxes for agents](https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents)
- [Building Sierra's MCP Gateway](https://sierra.ai/blog?page=8)
