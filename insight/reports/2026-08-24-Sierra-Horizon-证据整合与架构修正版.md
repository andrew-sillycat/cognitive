---
title: Sierra Horizon 与 Context Engine：证据整合与架构修正版
status: Draft
version: v2.1
date: 2026-08-24
scope: Horizon、Context Engine、Takeoff、Agency、Agent OS 与长周期 Agent
---

# Sierra Horizon 与 Context Engine：证据整合与架构修正版

## 0. 结论

Sierra 的产品演进可以确认地描述为：

~~~text
Agent OS
  面向单次及多轮客户互动

Context Engine
  把分散事实组织成决策所需的上下文

Horizon
  在数天、数周或数月内持续推进业务目标

Agent Development Lifecycle
  用测试、追踪、监督、灰度和回滚控制非确定性行为
~~~

它的运行闭环是：

~~~text
业务目标
  ↓
客户或业务实体的持续状态
  ↓
事件、信号或时间触发
  ↓
相关上下文组装
  ↓
下一步行动选择
  ↓
护栏、权限与系统执行
  ↓
外部结果验证
  ↓
上下文和策略效果更新
~~~

这条闭环有官方一手资料支持。[Horizon](https://sierra.ai/blog/horizon)、[Context Engine](https://sierra.ai/blog/context-engine)、[Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)

但 Sierra 没有公开 Long-Horizon Planning 的具体算法，也没有公开 Horizon 的完整存储、消息队列、图数据库、向量数据库或规划 DSL。因此，本文把证据和推断分开。

## 一、证据等级

### A 级：Sierra 官方资料

官方资料可以确认：

| 主题 | 已确认内容 |
|---|---|
| Horizon | 跨天、跨周、跨月推进目标；主动互动；客户旅程；面向贷款、医疗、销售和留存等结果 |
| Context Engine | 连续性、客户数据、实时信号、持续推理、上下文相关性、下一步行动、结果复利 |
| Context Engineering | Journey、Tool、Policy、Workflow、Knowledge、Memory 等上下文块；状态/观察条件；渐进式披露 |
| Takeoff | 构建过长周期 Agent Runtime；与 Sierra 共同建设 Horizon |
| Agent OS | 目标、护栏、技能、系统集成、模拟、调试、全渠道 |
| Agency | Kubernetes 原生的控制面和 Runner、安全沙箱、休眠与事件恢复 |
| 生命周期 | 不可变发布、人工标注、回归测试、仿真、Trace、Monitor、灰度和回滚 |

### B 级：客户案例和行业媒体

客户案例可以证明部署场景和使用方式，例如：

- Rocket Mortgage 的贷款咨询、信息收集、信用查询、利率展示和人工交接。
- WeightWatchers 的小流量试运行、人工评估、扩展用例和持续质量检查。
- Brex 的无代码 Journey 与 Agent SDK 并行维护。

这些材料不能证明 Sierra 内部采用了某个具体算法或数据库。

### C/D 级：访谈、技术社区和学术资料

Takeoff DSL、Always-On、三层记忆、Paging、Validator Agent、DAG、HTN 和执行状态树等内容，可以用来提出架构假设，但不能提升为 Sierra 官方已确认的内部实现。

## 二、Context Engine 的实际技术含义

### 2.1 从散乱事实到可用信号

Sierra 官方的 Context Engine 页面和博客反复强调：拥有数据不等于拥有上下文。设备遥测、订单、客户和工单，只有建立关系后才可能成为行动信号。[Context Engine](https://sierra.ai/blog/context-engine)

因此它至少需要完成三类处理：

~~~text
身份归一：
  多个系统键 → 一个客户或业务实体

关系组织：
  客户、家庭、设备、订阅、订单、互动 → 关系上下文

信号理解：
  多个事件 → 一个决策信号
~~~

示例：

~~~text
价格变化
+ 客户询问暂停
+ 设备仍然活跃
        ↓
取消意图较高
价格敏感性较高
~~~

“取消意图较高”是面向决策的信号，不应与原始事实混为一谈。它需要记录来源、时间、生成方式、有效期和置信信息。

### 2.2 上下文组装

Context Engine 的输出不是完整客户资料，也不是全量关系图，而是一个面向当前决策的上下文切片：

~~~text
中心实体
+ 当前目标
+ 当前阶段
+ 相关关系
+ 近期事件
+ 适用政策
+ 可用工具
+ 既往行动结果
~~~

其基本过程可以写成：

~~~text
Raw Facts
  → Identity / Relationships
  → Signals
  → Decision Context
~~~

### 2.3 渐进式披露

Sierra 的 Context Engineering 文章公开了上下文块与条件机制：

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

上下文块不是一次性全部进入模型。条件可以来自状态：

~~~text
用户已经认证
订阅已经加载
工具返回某种状态
~~~

也可以来自观察：

~~~text
用户提到取消
用户询问账单
用户提到某个产品
~~~

条件满足后，才披露相关知识、政策、工具或流程。[Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)

## 三、Horizon 的运行模型

### 3.1 从会话目标到长期目标

普通客服 Agent 的边界是：

~~~text
用户提问
  → 当前会话
  → 答案或行动
  → 结束
~~~

Horizon 的边界是：

~~~text
业务目标
  → 多次互动
  → 多个参与方
  → 多个外部系统
  → 等待和再次唤醒
  → 最终结果
~~~

Sierra 官方用医疗转诊说明这种模式：患者、专科医生和支付方之间可能需要多次电话和短信，Agent 要在互动之间继续判断下一步。[Horizon](https://sierra.ai/blog/horizon)

### 3.2 可能的状态模型

Sierra 没有公开完整状态枚举，但一个可行的长期目标状态至少需要：

~~~text
Goal
中心实体
当前阶段
已完成步骤
待处理事项
等待条件
外部引用
最近结果
下一次唤醒时间
~~~

合理的推断状态包括：

~~~text
active
waiting_for_customer
waiting_for_external_system
scheduled
running
needs_replanning
human_escalation
completed
failed
~~~

这只是运行时设计推断，不是 Sierra 官方公布的类型。

### 3.3 规划不是一次生成完整流程

官方只说 Horizon 会根据目标判断完成业务结果所需的步骤，没有说明它使用 DAG、HTN、MCTS 或其他算法。

从外部世界会不断变化这一点看，更合理的算法形态是滚动式规划：

~~~text
读取目标状态
  ↓
组装当前上下文
  ↓
生成下一步候选
  ↓
应用权限和护栏
  ↓
执行、追问、等待或转人工
  ↓
验证结果
  ↓
局部重新规划
~~~

如果保险方要求补材料，系统不需要重建全部历史计划，只需要从当前状态重新判断下一步。

## 四、Takeoff 与 Agency 的正确边界

### 4.1 Takeoff

Sierra 官方收购公告确认 Takeoff 在 14 个月内构建了 Long-Horizon Agent Runtime，双方随后共同建设 Horizon。[Sierra 收购 Takeoff](https://sierra.ai/blog/sierra-acquires-takeoff)

因此可以确认 Takeoff 提供了长周期 Agent Runtime 的产品方向和行业解决方案能力。

以下内容主要来自二手访谈，不能直接当作 Sierra 官方技术事实：

~~~text
完整 DSL 语法
Always-On 的具体实现
贷款工作流的内部状态机
跨服务计划的编译格式
~~~

### 4.2 Agency

Agency 官方技术文章明确公开了：

~~~text
无状态控制平面
  → 管理 Runner 生命周期

有状态 Runner
  → 执行 Agent 工作

Runner 休眠
  → 节省等待期间的计算资源

Checkpoint + 追加日志
  → 休眠后恢复状态
~~~

同时公开了 Kubernetes、DynamoDB、Redis Streams、持久卷、LLM Proxy、IAM、加固容器和出口过滤等实现细节。[Agency](https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents)

但这些资料证明的是 Agency 这套通用 Agent 执行基础设施，不足以证明 Horizon 直接复用了全部实现。

## 五、长周期 Action 的正确闭环

Horizon 不能只记录 Prompt 和回复。一个可审计的长期行动至少要记录：

~~~text
Goal
  ↓
Decision
  ↓
Action Proposal
  ↓
Guardrail / Permission
  ↓
External Execution
  ↓
Verified Outcome
~~~

Sierra Context Engine 公开说明：过去行动的结果会成为后续决策的证据；多数决策利用已验证效果，少量决策探索替代方案。[Context Engine](https://sierra.ai/blog/context-engine)

因此其学习闭环是：

~~~text
行动选择
  ↓
客户反应或外部结果
  ↓
效果判断
  ↓
上下文相关性更新
  ↓
下一次行动选择
~~~

这已经超出传统 CEP 的“事件触发告警”，也超出普通 RAG 的“召回相关文本”。

## 六、Sierra 的工程治理链

Sierra 官方 Agent Development Lifecycle 给出的工程链是：

~~~text
声明式目标和护栏
  ↓
不可变 Agent Release
  ↓
人工标注真实对话
  ↓
生成回归测试
  ↓
对话模拟
  ↓
Agent Traces
  ↓
Monitors
  ↓
合并审批
  ↓
灰度发布
  ↓
回滚或扩大
~~~

Agent Traces 记录每条 Agent 消息的决策路径，包括指令、工具调用、知识查询、网络请求和耗时。[Agent Traces](https://sierra.ai/blog/agent-traces)

Agent Monitoring 通过人工标注样本、多模型评估和一致性检查，校准监控模型，并显示监控结果的理由。[Agent Monitoring](https://sierra.ai/blog/agent-monitoring)

这说明 Sierra 把 Agent 当成有版本、有依赖、有测试、有发布门禁的软件产品，而不是一次性 Prompt 工程。

## 七、技术栈：已确认与未确认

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

### 高概率存在，但属于架构推断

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

## 八、最终整合判断

最稳妥的 Sierra 架构判断是：

~~~text
Context Engine
  把事实、关系和事件整理成当前决策上下文

Horizon
  让 Agent 跨互动持续推进目标

Agent OS
  负责模型、工具、监督、渠道和行动

Agency
  提供已公开的安全 Agent 执行基础设施

Outcome Loop
  将行动结果反馈到后续上下文和策略
~~~

Long-Horizon Planning 不应被理解成“让 LLM 一次生成很长的计划”，而应理解为：

> 一个持久化目标在外部世界不断变化时，通过事件唤醒、上下文重组、下一步行动选择、结果验证和局部重规划，持续走向可验证结果。

## 九、对已有资料的修正

### 可以保留的判断

~~~text
Context Engine 是上下文编排和决策学习层。
Horizon 是目标级、跨互动、长周期的 Agent。
Takeoff 为 Horizon 提供了长周期 Runtime 方向。
Agency 公开了 Sierra 的安全 Agent 执行基础设施。
Sierra 的核心闭环是上下文 → 决策 → 行动 → 结果 → 学习。
~~~

### 需要降级为推断的判断

~~~text
Horizon 使用 DAG / HTN / MCTS。
Horizon 采用三层记忆和 Paging。
Horizon 直接使用 Agency Runner 和 Redis Streams。
Sierra 内部一定使用图数据库、向量数据库和关系数据库。
Takeoff DSL 的具体编译和状态机机制已被公开。
所有行动结果都会自动写入正式知识图谱。
~~~

## 参考资料

- [Horizon 产品页](https://sierra.ai/product/horizon)
- [The next Horizon in agents](https://sierra.ai/blog/horizon)
- [Context Engine](https://sierra.ai/blog/context-engine)
- [Context Engine 产品页](https://sierra.ai/product/context-engine)
- [Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)
- [Sierra 收购 Takeoff](https://sierra.ai/blog/sierra-acquires-takeoff)
- [Agency](https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents)
- [Agent Development Lifecycle](https://sierra.ai/blog/agent-development-life-cycle)
- [Agent Traces](https://sierra.ai/blog/agent-traces)
- [Agent Monitoring](https://sierra.ai/blog/agent-monitoring)
- [Release Governance](https://sierra.ai/blog/release-governance-guardrails-for-agents-at-scale)
- [Takeoff 创始人访谈](https://www.tbpndigest.com/story/2026-07-28/takeoff-founder-aakash-thumaty-on-going-from-0-to-near-8-figures-in-revenue-before-being-acquired-by-sierra)
