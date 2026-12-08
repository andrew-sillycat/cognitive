---
title: Sierra Agent Data Platform 与 Palantir Action 的架构洞察
status: Draft
version: v1.0
date: 2026-08-24
scope: Agent 数据层、智能决策、业务行动与本体 Action 对比
---

# Sierra Agent Data Platform 与 Palantir Action 的架构洞察

## 0. 结论先行

Sierra 最近公开的 Agent Data Platform（ADP）值得关注的地方，不是增加了一个“记忆库”，而是把 Agent 的工作对象从一次会话扩展成一个持续的客户关系：跨会话、跨渠道、跨系统地组织结构化数据与非结构化互动，再在企业定义的策略空间内做个性化决策。

ADP 的公开描述包含两个核心部分：

```text
Memory
  统一跨会话、跨渠道、跨系统的客户上下文

Intelligent Decisioning
  根据人群、目标、资源和触发器选择下一步行动
```

Sierra 的产品链条因此可以抽象为：

```text
Customer Context
    ↓
Strategy
    ↓
AI Decisioning
    ↓
Action
    ↓
Business Outcome
    ↓
Memory Enrichment
```

Palantir Ontology 的 Action 则从另一个方向解决行动问题：把一个或多个对象、属性和链接的变更包装成一次受约束的事务，并定义参数、规则、提交条件和副作用。[Palantir Action Types 官方文档](https://www.palantir.com/docs/foundry/action-types/overview/)

两者的差异可以先概括为：

| 维度 | Sierra ADP | Palantir Ontology Action |
|---|---|---|
| 起点 | 客户上下文与经营策略 | 本体对象与对象关系 |
| 核心问题 | 现在应该为这个客户推荐或采取什么行动 | 这个业务动作如何安全地改变对象世界 |
| AI 位置 | 参与个性化决策与推荐 | 主要用于理解意图、选择 Action 和辅助执行 |
| 确定性位置 | 人群、目标、资源、触发器、护栏 | 参数、规则、权限、事务、对象状态 |
| Action 形态 | 面向客户旅程的个性化行动 | 面向对象状态变更的事务动作 |
| 结果闭环 | 续费、留存、推荐、满意度、收入 | 对象变更、链接变更、外部副作用、审计 |

这不是两个相互排斥的产品方向。它们分别代表了 Agent 行动的两种必要能力：

```text
Sierra：决定“对谁、在什么时候、选哪个行动更合适”
Palantir：保证“这个行动如何合法、可审计地改变业务世界”
```

## 一、证据边界

本文将证据分成三类：

- **公开事实**：来自 Sierra 官方 Agent Data Platform、Agent OS、Agent SDK 和 Enterprise-grade Agents 页面，或 Palantir 官方 Action Types 文档。
- **架构推断**：根据公开产品能力还原其合理的系统分层，不代表厂商内部模块名称或实现细节。
- **待验证内容**：公开材料没有说明的内部协议、数据库结构、事务实现、模型路由细节和运行时恢复机制。

Sierra 官方文章明确表示，ADP 将公司掌握的客户信息统一到一个智能层中，连接聊天、邮件、电话等非结构化数据，以及 CRM、账单、交易、库存、政策等结构化数据；同时，ADP 通过 AI-powered decisioning 对高价值行动进行个性化决策。[Sierra Agent Data Platform](https://sierra.ai/blog/agent-data-platform)

Sierra 还公开强调了策略输入：人群、目标结果、可用资源和触发条件。至于这些策略在内部如何编译成运行时计划、是否采用显式状态机、Action 是否具备跨系统事务语义，公开材料没有给出完整答案。本文不会把推断写成内部事实。

## 二、ADP 改变了什么

### 2.1 从会话记忆变成关系上下文

普通客服 Agent 的上下文通常局限在当前会话：

```text
用户输入
  ↓
当前会话历史
  ↓
当前回复或工具调用
  ↓
会话结束
```

ADP 描述的是另一种形态：

```text
客户身份
  ├─ 历史会话
  ├─ 跨渠道互动
  ├─ 账单与交易
  ├─ 会员与订阅
  ├─ 购买与使用行为
  ├─ 政策适用情况
  └─ 过去的行动结果
          ↓
     当前客户上下文
```

这意味着 Agent 接收的不仅是“用户刚刚说了什么”，还包括：

- 这个客户过去遇到过什么问题。
- 以前采取过什么行动。
- 之前的承诺是否兑现。
- 客户是否已经获得过某种优惠。
- 账户、账单、订阅和库存现在处于什么状态。
- 过去的互动是否显示出续费、流失或升级信号。

### 2.2 记忆的价值在于支持下一步决策

ADP 的记忆不是为了让 Agent 更像人在聊天，而是为了让 Agent 能够：

```text
识别状态
  ↓
发现关系
  ↓
预测需要
  ↓
推荐下一步
  ↓
采取行动
```

例如“即将续费”在普通系统中只是一个日期条件；在 ADP 的语境中，它可能同时关联：

```text
客户近期活跃度下降
过去使用过某套餐
曾经因价格问题提出取消
已有一次优惠记录
当前存在可推荐的替代计划
```

Agent 因而能够在更完整的关系上下文中选择行动。

## 三、ADP 的两条主链

ADP 不是一条把所有数据直接喂给 LLM 的链路。根据公开描述，可以抽象出两条相互配合的链：

```mermaid
flowchart LR
    A[结构化数据\nCRM·账单·交易·库存] --> C[统一客户上下文]
    B[非结构化互动\n聊天·邮件·电话] --> C
    C --> D[记忆与关系理解]
    D --> E[智能决策]
    S[企业策略\n人群·目标·资源·触发器] --> E
    G[护栏与经营约束] --> E
    E --> F[个性化行动]
    F --> H[业务结果]
    H --> D
```

### 3.1 Memory Chain

Memory Chain 解决：

```text
企业知道什么？
这个客户过去发生过什么？
当前上下文中哪些事实相关？
哪些信息来自对话，哪些来自业务系统？
```

它至少要完成：

1. 客户身份归一。
2. 跨渠道会话归并。
3. 结构化业务数据关联。
4. 非结构化内容提取。
5. 历史互动与行动结果关联。
6. 当前上下文构建。

### 3.2 Intelligent Decisioning Chain

Decisioning Chain 解决：

```text
在当前上下文和企业策略下，下一步最合适的行动是什么？
```

策略输入不是具体答案，而是决策空间：

```text
Audience       哪些客户
Outcomes       期望达到什么结果
Inventory      可以提供哪些产品、计划、优惠或服务
Triggers       何时触发、以什么条件触发
Guardrails     哪些事情不能做
```

这是一种从“流程配置”向“策略配置”的移动。企业不需要把每个客户的最终答案预先写好，而是规定选择范围和经营边界，让 AI 在其中进行个性化选择。

## 四、Sierra 的 Action 应该怎样理解

公开材料没有给出完整的 Action Contract，但从 Agent SDK 的“系统集成、实时知识、安全行动、可组合技能、模拟和调试”能力，可以推断 Action 至少有四层：

```text
Skill Action
  业务语义：想完成什么

Decision Proposal
  当前上下文：为什么现在选择它

Secure Execution
  权限、参数、护栏、系统调用

Outcome
  外部系统是否真正完成
```

例如“取消订阅”：

```json
{
  "skill": "cancel_subscription",
  "goal": "完成客户主动取消",
  "context": {
    "customer_id": "customer-001",
    "subscription_id": "sub-001",
    "status": "active",
    "identity_verified": true
  },
  "decision": {
    "selected_action": "cancel_subscription",
    "reason": "customer_requested"
  },
  "guardrails": [
    "必须已完成身份确认",
    "订阅状态必须为 active",
    "涉及退款时进入额外审批"
  ],
  "result": {
    "status": "pending"
  }
}
```

这里的 `decision` 可以由 AI 参与；`guardrails` 和外部系统状态不能由 AI 自行改写；最终 `result` 必须来自业务系统回执。

## 五、与 Palantir Ontology Action 的潜在对比

### 5.1 Palantir Action 的公开定义

Palantir 官方文档把 Action Type 描述为一组可以一次性应用的对象、属性值和链接变更，并包含动作提交时发生的副作用。官方示例是通过一个 Action 改变 Employee 的 role，并根据参数自动建立链接，同时向相关人员发送通知。[Palantir Action Types](https://www.palantir.com/docs/foundry/action-types/overview/)

可以抽象为：

```text
ActionType
├─ Target Objects
├─ Parameters
├─ Property Changes
├─ Link Changes
├─ Submission Criteria
├─ Permission Rules
├─ Validation Rules
└─ Side Effects
```

它关注的是：

```text
一次业务操作如何安全地改变本体对象世界
```

### 5.2 Sierra Action 的公开产品位置

Sierra 的 Action 主要出现在客户旅程和个性化决策中：

```text
当前客户上下文
  + 企业策略
  + 可用产品/计划/优惠
  + 触发器
        ↓
个性化行动选择
        ↓
系统集成与安全行动
        ↓
客户结果
```

它关注的是：

```text
面对这个客户，现在应该选择哪个高价值行动
```

### 5.3 两者的行动模型差异

```mermaid
flowchart TB
    subgraph SIERRA[Sierra：面向客户关系的行动决策]
        S1[客户上下文]
        S2[经营策略\n人群·目标·资源·触发器]
        S3[AI 个性化决策]
        S4[安全行动与系统集成]
        S5[客户结果]
        S1 --> S3
        S2 --> S3
        S3 --> S4 --> S5
        S5 -.反馈.-> S1
    end

    subgraph PALANTIR[Palantir：面向本体对象的事务行动]
        P1[本体对象与关系]
        P2[Action Type]
        P3[参数与提交条件]
        P4[对象/属性/链接变更]
        P5[副作用与审计]
        P1 --> P2 --> P3 --> P4 --> P5
    end
```

| 对比点 | Sierra ADP | Palantir Action |
|---|---|---|
| 决策对象 | 客户、关系、下一步经营机会 | 本体中的对象和关系 |
| 决策问题 | 对这个人现在做什么更合适 | 这个动作是否允许提交 |
| 主要输入 | 跨渠道记忆、交易、政策、策略 | 对象状态、参数、权限、规则 |
| AI 角色 | 个性化选择、推荐、主动性 | 意图理解、Action 选择、辅助编排 |
| 确定性机制 | 策略、触发器、护栏、系统状态 | 参数、提交条件、事务和对象变更 |
| 事务中心 | 行动是否带来客户/经营结果 | 一次对象世界变更是否原子完成 |
| 输出 | 推荐、优惠、续费、取消、升级、转人工 | 对象/属性/链接更新及副作用 |
| 反馈 | 客户反应、留存、收入、满意度 | 对象状态、执行回执、审计记录 |

### 5.4 互补关系

两者可以组合成更完整的企业 Agent Action：

```text
Sierra Decisioning
  决定“对谁、在何时、选择哪个行动”
          ↓
Palantir-style Action Contract
  定义“如何改变对象、需要什么参数、哪些条件必须满足”
          ↓
External System / Ontology Runtime
  执行并返回真实结果
```

前一层解决行动选择问题，后一层解决行动合法性和状态变更问题。

## 六、两者共同暴露出的产品分界

### 6.1 Skill 不是 Action

Skill 描述一项可以完成的业务能力：

```text
取消订阅
续费挽回
更换套餐
提交保修
安排人工回访
```

Action 描述一次具体的状态变更：

```text
subscription.status: active → canceled
plan_id: basic → premium
warranty_request: none → submitted
```

Skill 允许多步判断和追问，Action 必须有结构化参数和可验证结果。

### 6.2 决策策略不是规则表

Sierra 的 ADP 表明，企业要配置的是：

```text
人群、目标、资源、触发器和护栏
```

而不是把所有客户都写成固定 if/else。

Palantir Action 又表明，最终状态变更仍然需要：

```text
参数、前置条件、权限、事务和副作用
```

因此一个完整的 Agent Action 产品至少要分开：

```text
Decision Policy
  决定何时、对谁、为什么推荐

Action Contract
  规定能改变什么、如何改变

Execution Binding
  绑定具体系统和 API

Outcome Verification
  证明实际结果是否发生
```

### 6.3 记忆不是业务事实

Sierra ADP 将对话、账单、交易和客户历史统一进 Agent 上下文，但这不意味着 Agent 记忆自动成为权威事实。

至少要区分：

```text
Raw Interaction
  原始聊天、电话、邮件

Extracted Memory
  从互动中抽取的偏好、意图、状态线索

System Fact
  来自 CRM、账单、库存等系统的权威事实

Decision Context
  为本次决策构建的上下文投影

Business Outcome
  经外部系统确认的结果
```

如果这几层混成一个“记忆库”，Agent 很容易把客户曾经说过的话当成当前真实状态。

## 七、从两家产品可以抽象出的最小行动内核

不先讨论具体平台命名，可以把可治理的业务行动抽象为：

```yaml
action:
  id: cancel_subscription
  intent: 客户主动取消订阅

decision_policy:
  audience: 已验证身份且存在有效订阅的客户
  outcomes:
    - 完成取消
    - 保留客户
    - 转人工
  inventory:
    - 取消
    - 降级套餐
    - 延长试用
  triggers:
    - 客户明确提出取消
    - 续费前出现流失信号

contract:
  input:
    customer_id: string
    subscription_id: string
    reason: string
  preconditions:
    - customer_verified
    - subscription.status == active
  changes:
    - subscription.status = canceled
  side_effects:
    - notify_customer
    - create_audit_record
  verification:
    - external_status == canceled

execution:
  adapter: billing.cancelSubscription
  idempotency_key: required
  timeout_ms: 5000
  unknown_result: verify_before_retry
```

其中：

- `decision_policy` 接近 Sierra ADP 的智能决策策略。
- `contract` 接近 Palantir Action Type 的对象变更契约。
- `execution` 是对接外部业务系统的执行绑定。
- `verification` 决定什么时候可以把行动标记为成功。

## 八、对企业 Agent 产品的判断

Sierra 和 Palantir 的公开能力共同说明，企业 Agent 的产品核心不是 Prompt 管理，也不是工具目录，而是“从上下文到行动结果”的完整闭环。

这条闭环至少应包含：

```text
Context
  当前知道什么

Strategy
  企业希望达到什么结果

Decision
  当前最适合选择什么

Action Contract
  允许改变什么

Execution
  由哪个系统执行

Verification
  如何证明已经完成

Outcome
  对客户和企业产生了什么结果
```

Sierra 的优势在于把客户关系上下文和个性化经营决策合在一起；Palantir 的优势在于把对象世界、事务行动、权限和副作用做成一套可治理的业务操作层。

## 九、仍需验证的地方

下面这些问题不能从公开材料直接得出结论：

1. Sierra ADP 的对象模型和事件模型是否对客户开放。
2. Sierra 的记忆是否具备显式来源、时间有效期和冲突版本。
3. Intelligent Decisioning 是否由规则、模型、策略引擎或多者组合实现。
4. Sierra 的 Action 是否具备跨系统事务、一致性和幂等保证。
5. Supervisor Agent 与硬护栏的实际决策优先级如何编排。
6. Sierra 的 Outcome 是否直接由外部系统回执确认。
7. Palantir Action 与智能推荐策略之间是否有官方统一的策略层。

这些问题需要通过产品试用、技术交流、客户实施材料或更细的官方文档进一步验证，不能只依据市场宣传页面推断。

## 十、最终洞察

Sierra ADP 提供了一个重要视角：Agent 的记忆价值不在“记住更多文本”，而在于把跨时间、跨渠道和跨系统的信息组织成当前决策可以消费的上下文。

它进一步把决策从固定流程推进到策略空间：企业定义人群、目标结果、可用资源和触发器，AI 在这些边界内做个性化选择。

Palantir Action 则提醒我们：一旦真正改变业务对象，必须回到参数、权限、提交条件、事务、外部副作用和验证结果。智能选择可以有概率，状态变更不能只靠一句模型输出确认。

因此，企业 Agent 的行动内核应当同时具备两种能力：

```text
Decisioning
  面向上下文选择最合适的行动

Action Governance
  保证行动只能在合法条件下改变真实业务状态
```

前者使 Agent 能处理复杂的人和情境，后者使 Agent 的行动能够被企业接受、审计和持续改进。Sierra 和 Palantir 的潜在互补，正发生在这两层之间。

## 参考资料

- [Sierra：Agent Data Platform](https://sierra.ai/blog/agent-data-platform)
- [Sierra：Agent OS 2.0](https://sierra.ai/blog/agent-os-2-0)
- [Sierra：Enterprise-grade Agents](https://sierra.ai/blog/enterprise-grade-agents)
- [Sierra：Agent SDK](https://sierra.ai/product/agent-sdk)
- [Palantir：Action Types Overview](https://www.palantir.com/docs/foundry/action-types/overview/)

## 附录：Gemini 技术配图提示词

以下提示词用于生成技术架构图。每张图都应保持企业架构图风格，不生成产品宣传海报。

### 图一：Sierra Agent Data Platform 总体架构

```text
请生成一张 16:9 横版企业级智能体数据平台技术架构图，主题是“智能体数据平台：从客户上下文到个性化行动”。

图内全部使用简体中文，不要出现英文、英文缩写和品牌营销口号。采用白色或浅灰背景、深灰文字、蓝色和绿色细边框，使用规整的矩形模块和清晰的单向箭头。不要使用人物、机器人、芯片、发光粒子、三维地球、聊天气泡或装饰性插图。

从左到右分成五个区域：

第一列“数据来源”：
- 客户关系系统
- 账单系统
- 交易系统
- 库存系统
- 会员系统
- 聊天记录
- 邮件记录
- 电话记录

第二列“数据统一”：
- 客户身份归一
- 跨渠道会话归并
- 结构化数据关联
- 非结构化内容提取
- 时间线整理
- 行动结果关联

第三列“客户关系上下文”：
- 客户资料
- 历史偏好
- 当前账户状态
- 交易历史
- 既往行动
- 当前风险
- 续费或流失信号

第四列“智能决策”：
- 企业人群策略
- 目标结果
- 可用资源
- 触发条件
- 业务护栏
- 个性化行动选择

第五列“业务结果”：
- 推荐计划
- 提供优惠
- 续费挽回
- 取消订阅
- 提交服务请求
- 转人工
- 客户结果

用一条底部反馈箭头从“客户结果”返回“客户关系上下文”，标注“结果反馈与记忆增强”。

请突出两个核心模块：“客户关系上下文”和“智能决策”。图的主线必须清晰表现：结构化数据与非结构化互动先形成统一上下文，再结合企业策略选择行动，行动结果反过来更新后续上下文。

图中不要出现长句，不要添加提示词中没有指定的模块，不要画成数据库产品宣传图。
```

### 图二：记忆与智能决策的双链结构

```text
请生成一张 16:9 横版技术架构图，主题是“记忆链与智能决策链”。

全部使用简体中文，禁止英文文字和英文缩写。风格为专业软件架构图：浅灰背景，黑色文字，蓝色表示数据，紫色表示智能决策，橙色表示策略约束，绿色表示业务结果。不要使用人物、机器人、云朵、芯片、发光效果或装饰图标。

画出上下两条并行链路。

上方链路标题“记忆链”：
原始互动 → 身份归一 → 事件抽取 → 事实关联 → 历史上下文 → 当前客户画像

原始互动包含：
- 聊天
- 邮件
- 电话
- 客服记录

事实关联包含：
- 客户
- 账单
- 交易
- 订阅
- 库存
- 政策

下方链路标题“智能决策链”：
客户上下文 + 企业策略 → 人群筛选 → 目标判断 → 资源选择 → 行动推荐 → 结果验证

企业策略拆成四个小模块：
- 服务人群
- 目标结果
- 可用资源
- 触发条件

在“行动推荐”与“结果验证”之间增加“业务系统执行”模块。结果验证后画一条回到上方“历史上下文”的反馈箭头，标注“行动结果进入后续记忆”。

请清楚区分：记忆链负责整理事实和上下文；智能决策链负责在策略边界内选择行动；业务系统负责真实状态变化；结果验证负责确认行动是否真正完成。
```

### 图三：Sierra 与 Palantir Action 的技术对比

```text
请生成一张 16:9 横版左右对比技术架构图，主题是“Sierra 个性化行动决策与 Palantir 本体事务行动”。

图内只使用简体中文，禁止英文标签。采用白色背景、深灰文字、细线边框。左侧使用蓝绿色，右侧使用深蓝和橙色。不要使用品牌标志、人物、机器人、宣传语或复杂背景。

左侧标题“Sierra：客户关系行动决策”，从上到下排列：
1. 客户关系上下文
2. 企业经营策略
3. 人群与触发器
4. 智能行动选择
5. 系统集成
6. 客户结果

左侧旁注：
- 跨会话
- 跨渠道
- 个性化
- 推荐下一步
- 关注客户关系和经营结果

右侧标题“Palantir：本体对象事务行动”，从上到下排列：
1. 本体对象与关系
2. 行动类型
3. 行动参数
4. 提交条件与权限
5. 对象、属性与链接变更
6. 副作用与审计

右侧旁注：
- 对象状态
- 事务变更
- 权限控制
- 规则校验
- 关注业务世界的合法变化

中间画一条双向关系说明：
“行动选择”连接“行动契约”
“个性化决策”连接“事务执行”

底部增加一个共同结果框：
“企业智能体行动闭环：上下文 → 决策 → 合法行动 → 真实结果”

不要把两侧画成谁替代谁，而要表现它们关注点不同、可以组合：左侧决定选择什么，右侧保证如何安全执行。
```

### 图四：一次智能行动的时序追踪

```text
请生成一张 16:9 横版技术时序图，主题是“智能体行动从用户请求到业务结果的完整链路”。

全部使用简体中文，不要出现英文、英文缩写和装饰性文字。使用专业系统时序图风格：白色背景、黑色参与者标题、蓝色表示模型处理、橙色表示策略与护栏、绿色表示业务系统结果、红色表示拒绝或转人工。不要使用人物图标、机器人图标、发光效果或三维场景。

从左到右放置八个参与者：

1. 用户
2. 智能体
3. 客户关系上下文
4. 企业策略
5. 监督与护栏
6. 行动网关
7. 外部业务系统
8. 结果与审计

绘制以下时序：

用户 → 智能体：“提出请求”
智能体 → 客户关系上下文：“读取历史、账户和交易状态”
客户关系上下文 → 智能体：“返回当前上下文”
智能体 → 企业策略：“获取人群、目标、资源和触发条件”
企业策略 → 智能体：“返回允许的决策范围”
智能体 → 监督与护栏：“提交行动提案”
监督与护栏 → 监督与护栏：“检查身份、权限、参数和风险”
监督与护栏 → 行动网关：“允许执行”
监督与护栏 → 智能体：“拒绝、追问或转人工”
行动网关 → 外部业务系统：“调用业务动作”
外部业务系统 → 行动网关：“返回成功、失败或未知”
行动网关 → 结果与审计：“记录行动和回执”
结果与审计 → 客户关系上下文：“写入行动结果”
结果与审计 → 用户：“返回已验证结果”

请用不同颜色区分三种内容：
- 模型推理：允许存在不确定性。
- 策略与护栏：决定是否允许行动。
- 外部系统回执：决定行动是否真正成功。

图底部增加一句简短说明：
“模型可以提出行动，护栏决定能否执行，业务系统决定是否成功。”
```
