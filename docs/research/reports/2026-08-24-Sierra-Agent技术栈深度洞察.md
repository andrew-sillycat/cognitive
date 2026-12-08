---
title: Sierra Agent 技术栈深度洞察
status: Draft
version: v1.0
date: 2026-08-24
scope: Context Engine、Horizon、Agent OS、Agency、MCP Gateway、评测与发布
---

# Sierra Agent 技术栈深度洞察

## 0. 先给结论

Sierra 公开的不是一份基础设施供应商清单，而是一套逐渐成形的 Agent 技术栈：

~~~text
多源企业数据
  ↓
身份与关系归一
  ↓
信号与上下文编排
  ↓
目标驱动 Agent
  ↓
监督与确定性护栏
  ↓
MCP / REST / Sidecar 行动网关
  ↓
外部业务系统
  ↓
结果、轨迹、评测、发布反馈
~~~

真正的技术核心不在“用了哪一个模型”，而在模型周围的工程系统：

~~~text
Context Runtime
Durable Goal State
Tool Gateway
Policy / Guardrails
Agent Trace
Simulation / Regression
Release Governance
~~~

Sierra 自己也公开承认，Agent 的困难主要来自上下文、系统集成、非确定性、版本变化和安全边界，而不是单纯的模型调用。[Agent Development Lifecycle](https://sierra.ai/blog/agent-development-life-cycle)

## 一、证据边界

### 已公开确认

- Context Engine 将企业数据和 Agent 互动组织成上下文。
- Context Engineering 使用上下文块、条件和渐进式披露。
- Horizon 跨天、跨周或跨月推进目标。
- Agent SDK 支持声明式目标、技能和护栏。
- Agency 是 Kubernetes 原生的 Agent 沙箱和 Runner 编排层。
- MCP Gateway 统一接入工具、权限和审计。
- Agent Traces 记录逐步决策路径。
- Agent Checks、Simulation、Monitor 和 Release Governance 形成发布链。

### 只能作为推断

- Horizon 是否采用显式 DAG、HTN、MCTS 或其他规划算法。
- Context Engine 是否使用图数据库或向量数据库。
- Takeoff DSL 的完整语法和编译方式。
- Horizon 是否直接使用 Agency 的 Redis Streams、DynamoDB 和 Runner。
- Sierra 的具体消息队列、云服务和模型供应商。

本文只把第一组写成产品事实，第二组标为架构推断。

## 二、整体技术架构

~~~text
┌──────────────────────────────────────────────────────────┐
│ 设计控制面                                                │
│ Agent Studio · Agent SDK · Journey · Goal · Guardrail     │
│ Ghostwriter · 版本 · 合并审批                             │
└──────────────────────┬───────────────────────────────────┘
                       ▼
┌──────────────────────────────────────────────────────────┐
│ 数据平面                                                  │
│ 系统记录 · 数据仓库 · API · Webhook · 实时行为 · 对话      │
└──────────────────────┬───────────────────────────────────┘
                       ▼
┌──────────────────────────────────────────────────────────┐
│ Context Engine                                            │
│ 身份归一 · 关系组织 · 信号生成 · Context Block · 条件评估  │
│ 渐进披露 · 上下文相关性                                   │
└──────────────────────┬───────────────────────────────────┘
                       ▼
┌──────────────────────────────────────────────────────────┐
│ Agent Runtime                                             │
│ 目标 · Journey · Skill · LLM · Tool · Supervisor           │
│ 当前会话 · 长周期目标 · 下一步行动                         │
└──────────────────────┬───────────────────────────────────┘
                       ▼
┌──────────────────────────────────────────────────────────┐
│ Action Gateway                                            │
│ MCP · REST · Sidecar · IAM · Approval · Audit              │
└──────────────────────┬───────────────────────────────────┘
                       ▼
┌──────────────────────────────────────────────────────────┐
│ 外部业务系统                                               │
│ CRM · 账单 · 订单 · 医疗 · 贷款 · 支付 · 联系中心           │
└──────────────────────┬───────────────────────────────────┘
                       ▼
┌──────────────────────────────────────────────────────────┐
│ Trace / Eval / Release                                    │
│ Agent Traces · Monitors · Simulation · CI/CD · 灰度 · 回滚  │
└──────────────────────────────────────────────────────────┘
~~~

## 三、L0：数据平面

Context Engine 需要同时处理：

~~~text
企业已知信息：
  客户、账单、购买、理赔、预约、会员、产品使用、库存、政策

Agent 新产生的信息：
  对话偏好、失败步骤、客户反馈、行动结果

实时信号：
  行为、交易、账户变化、状态变化
~~~

技术上，这要求同时支持在线 API 查询、批量数据同步、Webhook、事件流或变更捕获、数据仓库查询，以及原地访问或零复制查询。官方 Context Engine 页面只确认系统记录、客户数据和实时信号，并未公开内部 CDC、消息队列或数据湖技术。[Context Engine](https://sierra.ai/product/context-engine)

## 四、L1：身份与关系平面

图中“many keys, one entity”表示同一客户在不同系统中的身份归一：

~~~text
billing_customer_id
streaming_user_id
support_user_id
device_account_id
email / phone
        ↓
customer-001
~~~

“many entities, one graph”表示客户不是孤立记录，而是连接：

~~~text
Customer
  ├─ Household
  ├─ Subscription
  ├─ Device
  ├─ Order
  ├─ Billing Account
  ├─ Conversation
  └─ Action History
~~~

这层可能由身份图、关系索引和实体解析服务构成，但 Sierra 没有公开具体图数据库。因此应使用能力名描述：Identity Resolution、Entity Linking、Relationship Index、Temporal Context。

## 五、L2：信号平面

Context Engine 不会把每一个事件直接当作决策。它需要把多个事件组合成有意义的信号：

~~~text
价格变化
+ 客户询问暂停
+ 设备仍然活跃
        ↓
取消意图较高
价格敏感性较高
~~~

信号层可能包含：

~~~text
时间窗口
事件序列
次数与阈值
状态变化
跨实体关联
行为特征
预测分数
~~~

这里有 CEP 风格能力，但不能把 Context Engine 直接等同于 CEP。CEP 负责发现事件模式；Context Engine 还要判断该信号对当前目标是否重要，以及下一步是否应该行动。

## 六、L3：Context Block Runtime

Sierra 的 Context Engineering 文章公开了上下文块：

~~~text
Journey
Tool
Rule / Policy
Workflow
Knowledge
Memory
Glossary
Response Phrasing
~~~

每个块都可以附带条件。条件来源包括：

~~~text
工具返回的状态
用户身份认证状态
订阅是否加载
用户表达的主题
用户是否提出取消
当前 Journey 阶段
~~~

运行机制：

~~~text
初始上下文
  只有通用工具、基础政策、品牌语气
        ↓
观察或工具结果
        ↓
条件满足
        ↓
加载特定政策、工具、知识或工作流
        ↓
下一步推理
~~~

这说明 Sierra 的核心技术组件很可能不是普通 RAG，而是：

~~~text
Context Block Registry
Condition Evaluator
Context Assembly
Progressive Disclosure
~~~

## 六点一、Context Engineering 不是 Prompt 编排

Sierra 把 Agent 的演进描述成三个阶段：

~~~text
第一阶段：菜单式交互
  用户必须沿固定选项前进

第二阶段：流程式 Agent
  自然语言输入 + 预先写好的流程、决策树或 SOP

第三阶段：Context Engineering
  目标驱动 + 护栏约束 + 动态上下文
~~~

这三个阶段的差别不在界面，而在运行时的控制对象：

| 方式 | 运行时控制什么 | 主要问题 |
|---|---|---|
| 菜单 | 用户选择哪一个选项 | 无法处理未预设表达 |
| 流程 | 下一步固定走哪一个节点 | 分支越多，维护和异常越复杂 |
| Context Engineering | 当前 Agent 在当前时刻可以看到什么 | 需要上下文条件、状态和证据管理 |

所以 Context Engineering 不是把 Prompt 写得更长，也不是简单把 RAG 结果拼到 Prompt 末尾。它至少需要管理：

~~~text
Context Block
  一块可被 Agent 使用的知识、工具、政策或流程

Activation Condition
  何时这块内容才相关

Scope
  对哪个客户、Journey、阶段或权限范围有效

Priority
  与其他上下文冲突时如何处理

Expiration
  何时失效

Trace
  为什么这次上下文被加载
~~~

这意味着 Context Engine 实际上承担了一个“运行时上下文编译器”的角色：

~~~text
当前状态 + 当前观察 + 当前目标
        ↓
选择 Context Blocks
        ↓
生成本轮 Context
        ↓
交给 Agent 推理
~~~

## 六点二、上下文条件是长任务的连接层

短对话中，Context Engineering 解决的是：

~~~text
本轮回答需要哪些内容？
~~~

长任务中，它解决的是：

~~~text
这个长期目标当前进入了哪个阶段？
此时应该解锁哪些工具、政策和行动？
哪些上下文应该保留到下一次唤醒？
~~~

因此，长任务的运行形态可以写成：

~~~text
Goal State
  ↓
Current Stage
  ↓
Condition Evaluation
  ↓
Context Block Activation
  ↓
Next Action
  ↓
Wait / External Event
  ↓
State Update
  ↓
Rehydrate Context
~~~

例如医疗转诊：

| 当前阶段 | 触发条件 | 解锁上下文 | 下一步 |
|---|---|---|---|
| 初始转诊 | 创建转诊记录 | 患者、医生、转诊基础信息 | 联系患者 |
| 等待资料 | 患者已确认身份 | 资料清单、上传工具、隐私政策 | 收集资料 |
| 等待预授权 | 资料已完整 | 支付方规则、授权工具、拒绝处理 | 查询授权 |
| 安排预约 | 授权已批准 | 医生排期、患者偏好、预约工具 | 匹配时间 |
| 预约异常 | 医生无可用时间 | 替代医生、人工协调策略 | 重规划或转人工 |

每次唤醒都不需要把整个转诊流程重新塞给模型，只需要恢复：

~~~text
目标状态
当前阶段
尚未完成事项
最近外部结果
当前阶段的 Context Blocks
下一步允许的 Action
~~~

## 六点三、长任务不是“让模型一直在线”

Horizon 的长周期能力不能简单理解成一个持续占用上下文窗口的 Agent。

更合理的运行时是：

~~~text
持久化目标状态
  ↓
Agent 运行一小段
  ↓
提交行动、等待条件或外部结果
  ↓
释放计算资源
  ↓
事件或时间触发唤醒
  ↓
重新加载状态和相关上下文
  ↓
继续下一小段
~~~

这使长任务具备三个工程属性：

1. **可暂停**：等待客户、支付方、医生或外部系统时不持续消耗模型资源。
2. **可恢复**：重启后恢复目标状态、已完成步骤、外部引用和下一步条件。
3. **可重规划**：外部状态变化后，只重新计算受影响的下一步，不必重放整个任务。

Agency 的公开设计提供了一个可验证的基础设施模式：有状态 Runner、消息队列、休眠、Checkpoint 和事件重放。但这只能证明 Sierra 已经有长时间 Agent 执行的工程经验，不能证明 Horizon 直接使用了同一套实现。[Agency](https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents)

## 六点四、Context Engineering 的确定性边界

Context Engineering 把确定性放在“上下文是否可用”，而不是要求 LLM 的每次推理完全相同：

~~~text
确定性：
  身份是否认证
  订阅是否加载
  哪个政策已生效
  哪个工具可以使用
  哪个 Action 被禁止
  哪些数据不能暴露

非确定性：
  用户意图理解
  解释方式
  多个合法行动之间的选择
  复杂异常的语言处理
~~~

这也是 Sierra 从固定流程转向目标驱动 Agent 的关键：模型可以在合法行动空间内灵活推理，但不能自行扩展上下文权限和行动权限。

## 六点五、对长任务规划算法的约束

从 Context Engineering 的公开设计，可以排除一种过于简单的理解：

~~~text
输入全部历史
  → LLM 生成完整长期计划
  → 顺序执行到底
~~~

更合理的规划过程是：

~~~text
目标
  ↓
当前状态
  ↓
当前 Context Blocks
  ↓
可用 Action 集合
  ↓
选择下一步
  ↓
执行或等待
  ↓
验证外部结果
  ↓
局部再规划
~~~

因此，Context Engineering 与 Long-Horizon Planning 的关系是：

~~~text
Context Engineering
  决定规划器当前能看到什么

Long-Horizon Planning
  决定长期目标下一步做什么

Action Runtime
  决定行动能否安全执行

Outcome Learning
  决定以后哪些上下文和行动更值得使用
~~~

Sierra 没有公开说明使用 DAG、HTN、MCTS 或某个强化学习算法。本文只确认上述运行约束，不把算法名称推断成 Sierra 实现。

## 七、L4：Agent Runtime

Sierra 的运行时由三种能力组成。

### 目标

目标决定长期要达到的结果，例如：

~~~text
完成贷款申请
完成专科预约
降低取消率
完成订阅升级
~~~

### Journey / Skill

Journey 是目标的业务路径表达。Skill 是可组合的业务能力：

~~~text
识别用户
查询账户
解释政策
收集资料
提交申请
发送提醒
转人工
~~~

### LLM 规划

LLM 负责理解自然语言、识别当前目标、选择 Journey / Skill、处理歧义、提出下一步行动和生成自然语言表达。

LLM 不应独立决定：

~~~text
是否有权限
是否满足硬条件
是否可以修改业务状态
外部系统是否已成功
~~~

## 八、L5：Long-Horizon Runtime

Horizon 需要把会话级运行扩展成目标级运行：

~~~text
目标创建
  ↓
绑定客户或业务实体
  ↓
事件或时间触发
  ↓
读取当前状态
  ↓
选择下一步
  ↓
执行、等待、追问或转人工
  ↓
验证外部结果
  ↓
重新评估
~~~

一个合理的持久状态结构是：

~~~text
Goal ID
Entity ID
Journey
Current Stage
Completed Steps
Pending Conditions
External References
Last Outcome
Next Wake-up
Plan Revision
~~~

这些字段是长周期运行所需要的工程状态，不是 Sierra 官方公布的 Schema。

### 更可能的规划模式

官方没有证明 Horizon 使用 DAG、HTN 或 MCTS。基于其“事件之间持续推理”和“决定完成目标所需步骤”的描述，更合理的推断是：

~~~text
Persistent Goal State
  +
Current Context
  +
Available Actions
  ↓
Next-Step Planning
  ↓
Execute / Wait / Escalate
  ↓
Outcome Verification
  ↓
Local Replanning
~~~

这更像事件驱动的滚动式规划，而不是一次性生成完整流程图。

## 九、L6：Action Gateway

Sierra 的 MCP Gateway 公开了最具体的工程做法：

~~~text
统一 MCP 网关
  ├─ MCP Server
  ├─ REST 扩展
  ├─ Sidecar 服务
  ├─ 区域参数
  ├─ 身份与权限
  ├─ 审批
  └─ 审计日志
~~~

官方文章还提到：

- 交互式任务使用用户身份和审批。
- 计划任务使用受限服务账号。
- 跨客户数据访问需要显式批准。
- 访问客户数据要经过多阶段判断。
- 工具不应该暴露 Agent 不需要看到的敏感数据。[MCP Gateway](https://sierra.ai/blog/building-sierras-mcp-gateway-an-engineering-iceberg)

所以 Action 的技术路径更接近：

~~~text
LLM Action Proposal
  ↓
Schema / Parameter
  ↓
Policy / Identity
  ↓
Approval
  ↓
MCP / REST / Sidecar
  ↓
External System
  ↓
Result / Audit
~~~

## 十、L7：Agency 执行基础设施

Agency 是 Sierra 公开的执行基础设施：

~~~text
无状态控制面
  负责认证、Runner 管理、状态跟踪和 Kubernetes 调度

有状态 Runner
  负责实际 Agent 执行、代码、文件和持久卷
~~~

公开实现细节包括：

~~~text
Kubernetes
DynamoDB
Redis Streams
Persistent Volume
LLM Proxy
IAM
加固容器
只读根文件系统
出口过滤
隔离 Nodepool
~~~

Runner 休眠恢复的公开模型是：

~~~text
Runner FSM
  ↓
输出事件追加到有序队列
  ↓
周期性 Checkpoint
  ↓
休眠
  ↓
从 Checkpoint 后重放事件
  ↓
恢复 FSM
~~~

Agency 文章证明 Sierra 已经拥有这种长周期、安全、可恢复执行环境，但不能证明 Horizon 内部完整采用相同实现。[Agency](https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents)

## 十一、L8：Trace、Monitor 和发布治理

### Agent Traces

Sierra 的 Trace 不是普通输入输出日志，而是：

~~~text
指令
知识查询
工具调用
网络请求
Supervisor
模型调用
耗时
最终结果
~~~

它回答：

~~~text
为什么选择这个工具？
还有哪些可选路径？
哪个上下文块影响了决策？
哪条指令发生冲突？
哪一步最慢？
~~~

[Agent Traces](https://sierra.ai/blog/agent-traces)

### Agent Monitoring

Monitor 使用：

~~~text
人工标注样本
多模型评估
模型一致性检查
监控结果理由
持续扩展边界样本
~~~

[Agent Monitoring](https://sierra.ai/blog/agent-monitoring)

### Release Governance

发布链包括：

~~~text
Agent Checks
  ↓
Simulations
  ↓
Merge Approval
  ↓
Immutable Snapshot
  ↓
Split Traffic
  ↓
扩大或回滚
~~~

[Release Governance](https://sierra.ai/blog/release-governance-guardrails-for-agents-at-scale)

## 十二、真正的技术壁垒

Sierra 的壁垒不在单个基础设施组件：

~~~text
Kubernetes      可购买
Redis           可替换
DynamoDB        可替换
MCP             可采用
LLM             可替换
~~~

更难复制的是这些能力的组合：

~~~text
行业 Journey
  +
上下文块和条件运行时
  +
客户身份与关系上下文
  +
行动网关和安全边界
  +
持续 Trace 和评测
  +
结果数据飞轮
  +
行业部署团队
~~~

Takeoff 官方收购公告也强调，长周期 Agent 需要深入理解贷款、医疗等行业的真实操作、参与方、激励和异常，而不是把模型接到系统和 SOP 上就结束。[Takeoff](https://sierra.ai/blog/sierra-acquires-takeoff)

## 十三、最可信的技术栈判断

### 已确认

~~~text
MCP
REST 扩展
Kubernetes
DynamoDB
Redis Streams
Persistent Volume
IAM
LLM Proxy
Agent SDK
Agent Studio
Agent Traces
Monitors
Simulation
CI/CD
不可变发布
灰度流量
~~~

Agency 文章直接支持 Kubernetes、DynamoDB、Redis Streams、持久卷和 LLM Proxy，但这些是 Agency 的公开基础设施，不应自动等同于 Horizon 的完整技术栈。

### 高概率存在但未公开确认

~~~text
事件接入与调度器
持久 Goal / Case 状态
身份归一服务
关系上下文存储
事件信号计算
上下文块注册表
条件评估器
下一步行动选择器
长期目标重规划器
行动网关
结果存储
实验和策略学习服务
~~~

### 不能确认

~~~text
Horizon 的规划算法
Takeoff DSL 的语法
内部图数据库
内部向量数据库
Kafka / Pulsar 等消息系统
Context Engine 的模型训练框架
跨系统事务实现
短期、情节、语义三层记忆是否为官方模型
~~~

## 十四、最终判断

Sierra 的深层技术栈可以概括为：

~~~text
数据接入
  → 身份关系
  → 事件信号
  → 上下文块
  → 条件披露
  → 目标与 Journey
  → 下一步规划
  → Supervisor / Guardrail
  → MCP / REST Action
  → 外部系统
  → Outcome
  → Trace / Eval / Release
~~~

这不是一套“LLM + 向量库 + 工具调用”的拼装，而是一个持续运行的 Agent 软件系统。

最重要的技术判断是：

> Sierra 的 Context Engine 负责决定当前 Agent 应该看到什么；Horizon 负责决定长期目标还缺什么；Agent Runtime 负责提出下一步；Action Gateway 负责安全执行；外部系统负责给出真实结果；Trace 和评测负责证明这条链是否可靠。

## 十五、仍未知的内部实现

以下内容仍不能从公开资料确认：

~~~text
Horizon 的具体规划算法
Takeoff DSL 的语法和编译器
Context Engine 的存储组合
是否使用专用图数据库
是否使用专用向量数据库
消息流和调度系统的最终选型
跨系统事务与补偿机制
结果学习的具体模型
Horizon 是否直接复用 Agency Runner
~~~

## 参考资料

- [Horizon](https://sierra.ai/blog/horizon)
- [Horizon 产品页](https://sierra.ai/product/horizon)
- [Context Engine](https://sierra.ai/blog/context-engine)
- [Context Engine 产品页](https://sierra.ai/product/context-engine)
- [Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)
- [Sierra 收购 Takeoff](https://sierra.ai/blog/sierra-acquires-takeoff)
- [Agency](https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents)
- [MCP Gateway](https://sierra.ai/blog/building-sierras-mcp-gateway-an-engineering-iceberg)
- [Agent Development Lifecycle](https://sierra.ai/blog/agent-development-life-cycle)
- [Agent Traces](https://sierra.ai/blog/agent-traces)
- [Agent Monitoring](https://sierra.ai/blog/agent-monitoring)
- [Release Governance](https://sierra.ai/blog/release-governance-guardrails-for-agents-at-scale)
