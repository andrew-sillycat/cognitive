---
title: 从企业语义海洋到多 Journey：本体驱动的 Agent Context Engine 架构设计
status: Proposed
version: v0.1
date: 2026-09-02
---

# 从企业语义海洋到多 Journey：本体驱动的 Agent Context Engine 架构设计

> 企业有大量零散的业务对象、规则、工作流、Skill、术语、应对口径、工具、API、记忆和文档。Context Engine 的任务不是把这些内容全部塞给大模型，而是基于企业本体，围绕主体、客体和目标，组合多个 Journey，形成当前可推理的上下文水池，在确定性守门下推进长任务，并把结果沉淀为可回放的数据集。

本文以银行“企业账户开户尽调”为核心实施例，给出从企业语义治理到 Runtime 执行的完整架构。关于 Sierra 的内容只采用其公开材料可以支持的语义；主体权限、客体状态、多 Journey 组合、证据闭包和 Runtime Package 是 CognitiveFactory 的工程设计，不宣称为 Sierra 未公开的内部实现。

## 0. 先给结论

CognitiveFactory 的核心不是“做一个更大的知识库”，也不是“把 Skill 列表接到 Agent 上”，而是建设一条可生产、可验证、可执行、可审计的业务推理链：

~~~
企业零散资源
  → 本体化治理与版本发布
  → 主体 / 客体 / 目标解析
  → 多 Journey 组合
  → 上下文水池投影
  → Context Engine 局部推理
  → 确定性规则与 Action Guard
  → 外部业务系统执行
  → Outcome Receipt 结果回执
  → 客体状态、事件、记忆更新
  → 长任务继续或完成
  → 数据集沉淀、回放、评测和下一版本
~~~

一句话定义：

> **Journey 是以目标为牵引、以主体为权限边界、以客体为状态锚点的业务场景单元；Context Engine 把企业语义海洋投影成当前最小上下文水池，驱动 Agent 选择下一步，但不允许模型绕过确定性守门直接改变业务世界。**

## 1. 企业为什么需要这套架构

企业知识通常分散在不同系统和不同团队中：

~~~
数据库中的业务对象
CRM / 核心系统中的状态
SOP 与流程文档
业务规则和政策
产品知识与 FAQ
员工 Skill 或操作手册
工具、接口和函数
客户历史与会话记忆
应对口径与品牌话术
合同、影像、审批记录和外部查询结果
~~~

这些资源有四个问题：

1. **语义碎片化**：不同系统对“客户、账户、申请、负责人、风险”的命名和关系不一致。
2. **场景相似但适用范围不同**：向量相似度能找到“像”的内容，却不能保证适用于当前企业、当前阶段和当前权限。
3. **动态状态没有被保留**：同一条政策面对“资料待补充”和“已批准待开户”时，允许的下一步完全不同。
4. **推理和执行边界不清楚**：大模型可能提出合理建议，但不能因此获得修改状态、批准额度或执行敏感动作的权力。

系统必须同时处理三种世界：

~~~
企业定义世界：对象类型、关系、规则、流程、工具和知识
业务事实世界：某个企业、某个申请、某个状态和某组证据
推理执行世界：当前目标、候选决定、动作提案和结果回执
~~~

## 2. 企业语义海洋与上下文水池

### 2.1 企业语义海洋

企业语义海洋是所有经过登记、治理、版本化和授权的业务资源集合，不是单一向量库。

~~~
企业语义海洋
├─ 事实与本体
│  ├─ 业务对象
│  ├─ 属性与状态
│  ├─ 关系
│  ├─ 事件
│  └─ 证据来源
├─ 能力资源
│  ├─ 工具
│  ├─ API
│  ├─ 函数
│  ├─ Action 契约
│  └─ 权限与幂等约束
├─ 治理资源
│  ├─ Rule / Policy
│  ├─ 工作流
│  ├─ Skill
│  ├─ 审批矩阵
│  └─ 异常规范
├─ 认知资源
│  ├─ 业务知识
│  ├─ 文档
│  ├─ 术语
│  ├─ 应对口径
│  └─ 产品说明
└─ 记忆与轨迹
   ├─ 客户历史
   ├─ 已作承诺
   ├─ 交互记录
   ├─ 执行回执
   └─ 审计 Trace
~~~

### 2.2 上下文水池

上下文水池是某个事件、某个主体、某个客体、某个目标和某个 Journey 运行时，临时投影出来的有限工作集。

它不是：

- 企业海洋的完整复制品；
- 一个永久同步的小数据库；
- 一段把所有相关文档拼起来的 Prompt；
- 一个只根据语义相似度排序的搜索结果。

它包含：

~~~
当前客体事实
+ 当前事件
+ 已确认的证据
+ 当前目标
+ 主体可用权限
+ 适用规则和政策
+ 当前阶段所需工作流
+ 相关知识与记忆
+ 可用工具及动作边界
+ 需要输出的结果契约
~~~

上下文水池必须记录：

~~~
加载了什么
为什么加载
来源和版本是什么
哪些内容被过滤
哪些内容因权限被隐藏
哪些内容因证据不足而不可用
本次推理使用了哪个 Runtime Package
~~~

### 2.3 三个过滤透镜

上下文水池是三个透镜的交集：

~~~
ContextPool
 = 企业语义海洋
 ∩ GoalScope
 ∩ SubjectPermission
 ∩ ObjectState
 ∩ EvidenceGate
 ∩ PolicyScope
~~~

- **目标透镜**：决定这次事情要完成什么。
- **主体透镜**：决定当前执行者能看什么、用什么、做什么。
- **客体透镜**：决定当前业务对象处于什么状态、需要什么事实和证据。

## 3. 企业本体：把零散知识变成可推理的业务世界

### 3.1 本体不是静态 ER 图

企业本体要回答：

~~~
企业中有哪些对象？
对象之间是什么关系？
什么事件改变了什么状态？
哪些事实来自权威系统？
哪些结论需要证据支撑？
谁可以访问和改变这些事实？
哪些动作会产生不可逆副作用？
~~~

最小本体原语：

| 原语 | 作用 | 开户尽调示例 |
|---|---|---|
| Object | 稳定业务对象 | 企业、人员、开户申请、账户、证据 |
| Property | 对象事实和状态 | 登记状态、风险等级、申请阶段 |
| Link | 有语义的对象关系 | 企业—拥有—账户、企业—由—法人代表 |
| Event | 已发生的变化 | 提交申请、完成核验、审批通过 |
| Function | 确定性查询或计算 | 工商查询、黑名单筛查、风险计算 |
| Policy | 适用条件和限制 | 证据门槛、审批权限、数据范围 |
| Workflow | 必须按顺序执行的步骤 | 身份核验、现场核查、开户前检查 |
| Skill | 针对场景的过程性能力 | 补件引导、产品介绍、异常解释 |
| Evidence | 判断依据 | API 回执、文档、影像、人工确认 |
| Action | 改变外部世界的动作 | 创建账户、提交审批、发送通知 |
| Outcome | 对动作结果的确认 | 账户已开立、审批被拒、补件成功 |

### 3.2 类型与实例

~~~
TBox：定义“企业、开户申请、账户、风险评估”这些类型
ABox：记录“A企业、申请 AO-001、账户 AC-001”的具体事实
~~~

模型可以提出候选事实，但不能直接将候选事实写入权威 ABox。权威事实必须来自可信系统回执、客户确认、人工裁决或确定性规则闭包。

### 3.3 权威事实与派生信号

~~~yaml
fact:
  id: fact-001
  subject_ref: enterprise:A-001
  predicate: 开户用途
  value: 供应商货款收付
  fact_type: authoritative
  source_ref: application:AO-001
  evidence_refs:
    - evidence:EV-001

derived_signal:
  id: signal-001
  subject_ref: enterprise:A-001
  signal_type: 可能存在跨境结算需求
  status: candidate
  derived_from:
    - fact-001
    - observation:OBS-001
  may_update_authoritative_state: false
~~~

“客户可能需要跨境结算”可以是模型生成的派生信号；只有客户确认并满足产品资格规则后，才能成为可用于配置产品的事实。

## 4. 主体、客体与目标

### 4.1 主体：当前执行者与权限边界

主体是当前承担推进责任的角色、人或系统：

~~~
企业法人
客户经理
开户尽调智能体
合规审核员
审批委员会
业务系统
~~~

主体决定：

~~~
可查看的数据域
可使用的工具
可执行的动作类型
可访问的规则版本
是否需要人工审批
~~~

主体不是一个简单的用户角色字段，而是上下文投影和 Action Guard 的权限输入。

| 主体 | 可以使用 | 默认不能直接使用 |
|---|---|---|
| 客户经理 | 资料录入、OCR、补件沟通 | 账户冻结、高风险最终审批 |
| 开户尽调智能体 | 工商查询、身份核验、名单筛查 | 绕过证据门禁、直接开户 |
| 合规审核员 | 风险证据、强化尽调规则、审批意见 | 修改原始客户事实 |
| 审批系统 | 写入审批结果、建立账户 | 自行解释客户意图 |

### 4.2 客体：业务锚点与状态载体

客体是被办理、被观察、被改变的核心业务对象。开户尽调中建议分三层：

~~~
企业：跨案件的稳定身份和关系图根
开户尽调案件：本次办理的事实、证据和状态载体
企业账户：开户成功后的账户和服务状态载体
~~~

同一企业可以有多个申请和多个账户，不能把企业标识直接当作本次 Case 的唯一状态键。

~~~
企业 A
  ├─ 开户申请 AO-001
  ├─ 开户尽调案件 CASE-001
  ├─ 企业账户 AC-001
  ├─ 开户申请 AO-002
  └─ 开户尽调案件 CASE-002
~~~

客体状态必须从事件和证据推导，current_state 只能是缓存投影：

~~~
申请已提交
  → 材料收集中
  → 身份核验中
  → 风险评估中
  → 待审批
  → 已批准待开户
  → 账户已开立
  → 持续监控
~~~

缺失、冲突和过期值不能被悄悄转成“未完成”或“低风险”，必须保留为 unknown、conflict 或 expired。

### 4.3 目标：驱动 Journey 组合

目标回答“这次要完成什么结果”：

~~~
合规完成企业开户尽调
完成账户开立
识别企业真实开户目的
匹配适合的结算服务
在开户后持续监测风险
~~~

目标不是固定步骤，而是 Journey 选择、上下文范围和成功条件的来源。

## 5. Journey 的本体定义

### 5.1 Journey 是什么

Journey 是一种面向业务目标的场景编排模型。它把企业本体中的对象、状态、证据、规则、工具、知识和工作流组织起来，规定一类业务目标如何被持续推进。

~~~
JourneyDefinition
  = 这类目标通常如何被处理

JourneyInstance
  = 这一件具体事情当前进行到哪
~~~

Journey 不是：

- 无对象的 Skill 列表；
- 一条固定线性流程；
- 一个简单的 current_status 字段；
- 每轮对话都重新开始的 Prompt；
- 可以绕过权限直接执行动作的 Agent 指令。

### 5.2 JourneyDefinition 最小结构

~~~yaml
journey_definition:
  id: bank.enterprise-account.open-and-configure
  version: 1.0.0
  status: released

  goal:
    name: 合规完成企业开户尽调与账户服务配置
    success_condition: 账户开立回执有效，必要证据齐备，服务配置已确认

  subject_scope:
    allowed_types:
      - 客户经理
      - 开户尽调智能体
      - 合规审核员
      - 审批系统

  object_scope:
    aggregate_type: 开户尽调案件
    related_types:
      - 企业
      - 法定代表人
      - 实际控制人
      - 证明材料
      - 风险评估
      - 企业账户

  trigger:
    events:
      - 开户申请已提交
      - 客户表达企业开户意图

  state_owner: 开户尽调案件
  context_policy: account-opening-context-v1
  evidence_policy: account-opening-evidence-v1
  allowed_actions:
    - 请求补充材料
    - 发起身份核验
    - 提交风险审批
    - 提议开立账户
    - 转人工处理

  child_journeys:
    - 补齐开户材料
    - 完成实际控制人核验
    - 完成现场尽调
    - 完成强化尽调
    - 配置企业账户服务

  outcomes:
    - 已完成
    - 已拒绝
    - 已撤回
    - 等待外部条件
    - 转人工
~~~

### 5.3 Journey、Workflow、Skill、Plan 的关系

| 概念 | 解决的问题 | 生命周期 | 是否拥有 Case 状态 |
|---|---|---|---|
| Journey | 围绕目标如何持续推进 | 可跨会话、可长期 | 是，或引用状态载体 |
| Workflow | 固定顺序步骤如何执行 | 阶段内、短周期 | 通常否 |
| Skill | 某类场景的过程性知识和能力 | 可复用、无状态定义 | 否 |
| Plan | 当前 Case 的临时路径 | 易变、运行时 | 属于实例 |
| ReasoningInstance | 一次推理的输入、结论和证明 | 单次调用 | 否，引用 Journey |

~~~text
Journey：完成企业开户尽调
  └─ Workflow：法人身份核验
       查询身份 → 活体核验 → 比对结果 → 记录证据

JourneyInstance：CASE-001
  └─ Plan：先补齐 UBO 材料，再进行名单筛查
~~~

如果一段过程没有独立业务目标、没有状态归属、没有跨时间责任，也没有独立结果，就保留为 WorkflowBlock 或 Skill。

### 5.4 多 Journey 与长任务

复杂企业流程不应被建成一个无限膨胀的 Journey。采用“长任务案例 + 多个 JourneyInstance”的层次：

~~~
开户尽调长任务 CASE-001
  ├─ J01 开户意图与产品需求识别
  ├─ J02 材料补齐与确认
  ├─ J03 法人及实际控制人核验
  ├─ J04 实地尽调协调
  ├─ J05 反洗钱与风险筛查
  ├─ J06 强化尽调与合规审批
  ├─ J07 账户开立与服务配置
  └─ J08 开户后持续监控
~~~

这些 Journey 可以顺序执行、并行执行、因条件触发、因证据不足等待、因风险变化回退、转交另一个主体，或结束后触发后继 Journey。它们形成的是受约束的动态任务图，不是固定的页面流程。

## 6. 开户尽调实施例

### 6.1 对象图

~~~
企业 A
  ├─ 法定代表人
  ├─ 股东与实际控制人
  ├─ 高管与财务负责人
  ├─ 开户申请 AO-001
  │    └─ 开户尽调案件 CASE-001
  │          ├─ 材料证据
  │          ├─ 身份核验记录
  │          ├─ UBO 穿透结果
  │          ├─ 现场核查记录
  │          ├─ 名单筛查结果
  │          ├─ 风险评估
  │          ├─ 审批决定
  │          └─ JourneyInstances
  └─ 企业账户 AC-001
       └─ 开户后交易与监控事件
~~~

### 6.2 Journey 清单

| Journey | 目标 | 触发 | 独立原因 |
|---|---|---|---|
| 开户意图与产品需求识别 | 确认真实开户目的和服务需求 | 企业或法人表达开户意图 | 需要自然语言理解和产品推荐 |
| 材料补齐与确认 | 让必需证据齐备、有效、无冲突 | 材料缺失、过期或冲突 | 可能跨多次沟通和渠道等待 |
| 法人及实际控制人核验 | 确认法人和最终控制人 | 申请提交或关系不完整 | 涉及股权图、身份和外部数据 |
| 实地尽调协调 | 完成办公地址和经营真实性核验 | 政策要求现场核查 | 有预约、改期、影像和人工协作 |
| 反洗钱与风险筛查 | 形成有证据的筛查结论 | 身份和企业对象已绑定 | 可能命中名单并触发升级 |
| 强化尽调与合规审批 | 对高风险或冲突事实形成决定 | 风险规则触发 | 需要更高权限和人工审批 |
| 账户开立与服务配置 | 建立账户并配置获批服务 | 审批通过且条件满足 | 产生不可逆外部副作用 |
| 开户后持续监控 | 识别异常交易并处置 | 账户已开立、定期或信号触发 | 生命周期长、时钟独立 |

### 6.3 动态分支

~~~text
材料完整
  → 并行开展身份核验、UBO核验和风险筛查

材料缺失
  → 启动“材料补齐 Journey”
  → 主任务进入等待状态

实际控制人不清晰
  → 启动“强化尽调 Journey”
  → 屏蔽普通开户动作

命中高风险名单
  → 进入人工复核或拒绝路径

客户明确需要网银和工资代发
  → 并行启动“服务配置 Journey”
  → 仅在开户资格和产品资格都满足时形成配置提案

审批通过但账户系统失败
  → 保留“已批准待开户”状态
  → 重试开户动作，不重复审批

账户开立后发现异常流水
  → 结束普通监控周期
  → 启动风险预警或强化复核 Journey
~~~

## 7. Context Engine 运行架构

### 7.1 核心模块

~~~text
事件接入与去重
  ↓
身份、主体和客体解析
  ↓
Journey Resolver
  ↓
对象图投影
  ↓
Context Block Selector
  ↓
证据、Policy、Logic 评估
  ↓
上下文组装器
  ↓
确定性推理与证明
  ↓
模型候选推理
  ↓
Action Proposal
  ↓
Action Guard / Approval
  ↓
结果回执与状态更新
~~~

| 模块 | 职责 |
|---|---|
| Event Inbox | 接收、去重和排序事件 |
| Identity Resolver | 识别企业、人员、申请和账户 |
| Subject Resolver | 确定当前执行主体及权限 |
| Object Graph Projector | 从企业对象图裁剪相关子图 |
| Journey Resolver | 匹配、恢复、创建或挂起 Journey |
| Context Block Registry | 管理八类上下文资源和加载条件 |
| Context Assembler | 生成最小上下文水池 |
| Evidence Evaluator | 判断证据是否存在、有效、冲突或过期 |
| Policy / Logic Engine | 执行规则、资格和状态迁移检查 |
| Reasoning Orchestrator | 组织确定性计算和模型候选推理 |
| Proof Builder | 生成结论、依据、版本和推理轨迹 |
| Action Guard | 校验权限、证据、业务规则和幂等性 |
| Outcome Processor | 校验外部回执并产生新事件 |
| Trace Store | 保存可审计、可回放的运行记录 |

### 7.2 八类 Context Block

| Context Block | 开户尽调内容 | 加载条件 |
|---|---|---|
| Journey | 当前目标、阶段、可选下一 Journey | 当前案件命中定义 |
| Tool | 工商、身份、名单、预约、审批和账户接口 | 主体具备权限且阶段允许 |
| Rule / Policy | 准入、AML、反诈、证据、风险和审批政策 | 企业类型、风险和阶段匹配 |
| Workflow | 身份核验、UBO、现场核查、开户前检查 | 进入强制顺序阶段 |
| Knowledge | 产品、账户、费用、渠道和材料说明 | 客户提出相关问题 |
| Memory | 历史材料、沟通、承诺和已确认需求 | 案件已绑定且权限允许 |
| Glossary | UBO、强化尽调、非柜面业务等术语 | 当前话题需要解释 |
| Response Phrasing | 合规披露、风险说明、品牌口径 | 对外沟通或高风险场景 |

对象、事件、状态和证据属于本体事实层，不与上述 Context Block 混为一类。

### 7.3 上下文选择

~~~text
事件 / 消息
  ↓
解析主体、客体、目标
  ↓
绑定具体案件与当前 Journey
  ↓
读取客体状态和证据
  ↓
主体权限裁剪工具、流程和动作
  ↓
客体状态裁剪知识、记忆和规则
  ↓
目标裁剪相关 Journey 和结果契约
  ↓
生成 ContextEnvelope
~~~

ContextEnvelope 需要同时包含加载项、排除项、未知项和版本项。未加载的资源必须能解释原因，例如权限不足、阶段不适用、对象未绑定、证据缺失、版本失效或预算超限。

## 8. 端到端运行闭环

~~~text
1. 接收事件
   企业提交开户申请，或客户表达开户意图

2. 解析主体、客体和目标
   当前主体是谁？核心客体是哪一个申请？目标是什么？

3. 绑定 Journey
   恢复已有案件，或在触发条件满足时创建实例

4. 读取对象状态
   从事件和证据推导资料、身份、风险和审批状态

5. 组合上下文水池
   目标筛选场景，主体筛选权限，客体筛选事实和状态

6. 进行推理
   确定性规则先判断资格和缺口，模型生成问题、解释和候选计划

7. 输出 Decision / Next Journey / ActionProposal
   提出下一步，但不直接改变外部系统

8. 确定性守门
   校验权限、政策、证据、审批、金额、幂等键和状态迁移

9. 执行或等待
   调用银行业务系统，或进入等待、审批和人工状态

10. 接收结果回执
    只有外部系统回执有效，才能确认动作成功

11. 更新事实与状态
    追加事件、更新证据索引、刷新客体状态和记忆

12. 继续长任务
    根据新状态选择下一 Journey，或形成最终 Outcome
~~~

### 8.1 多推理实例

一个开户尽调案件可以产生多个彼此可追踪的推理实例：

~~~text
CASE-001 开户尽调
  ├─ R-001：意图与产品需求识别
  ├─ R-002：材料完整性判断
  ├─ R-003：实际控制人关系核验
  ├─ R-004：风险筛查与证据闭包
  ├─ R-005：下一 Journey 选择
  └─ R-006：账户开立行动资格判断
~~~

每个推理实例都保存输入事件、主体权限、客体状态快照、上下文摘要、规则和知识版本、候选结果、确定性裁决、Proof、Evidence、ActionProposal 和最终结果。

## 9. Action Guard：确定性守门

模型可以理解、归纳、检索、解释、提出候选和规划下一步，但不能单独决定：

~~~text
权限
政策解释
风险等级
审批结果
账户建立
账户冻结
账户限额修改
不可逆外部写入
~~~

Guard 检查链：

~~~text
ActionProposal
  ↓
动作类型检查
  ↓
主体权限检查
  ↓
客体状态检查
  ↓
证据门禁检查
  ↓
Policy / Rule 检查
  ↓
审批条件检查
  ↓
幂等键与重复执行检查
  ↓
敏感数据和输出检查
  ↓
批准、拒绝、阻塞或转人工
~~~

以下情况默认失败关闭或进入人工处理：

~~~text
权限服务不可用
证据来源冲突
动作资格为 unknown
幂等键已被使用但结果未知
外部系统回执无法验证
Policy 版本不兼容
Journey 状态无法从事件重放
~~~

## 10. 结果回执与长任务闭环

ActionProposal 被批准不等于动作成功。必须等待外部系统的结果回执：

~~~yaml
outcome_receipt:
  receipt_id: receipt-001
  action_id: action-001
  external_system: bank-account-platform
  external_request_id: req-bank-889
  status: succeeded
  observed_at: 2026-09-02T14:30:00+08:00
  before_state:
    account: not_created
  after_state:
    account: active
  evidence_refs:
    - source_type: api_response
      source_id: bank-response-889
  resulting_event:
    event_type: 企业账户已开立
    event_id: event-001
~~~

系统必须区分：

~~~text
模型提出了开户建议
审批系统批准了开户
银行账户系统接受了请求
银行账户实际已经建立
~~~

四者不能混为一个“成功”字段。

## 11. CognitiveFactory：把语义海洋生产成 Runtime

### 11.1 产品边界

CognitiveFactory 是 Context Engine 的生成、测试、验证和发布控制面：

~~~text
企业本体与零散知识
  ↓
候选本体、映射、规则、Journey 和上下文条件
  ↓
validate
  ↓
build
  ↓
test / simulate / replay
  ↓
verify
  ↓
release
  ↓
不可变 Runtime Package
~~~

它不是在线 Agent Loop、外部 API 执行网关、客户 Session 存储、长周期唤醒 Runner，也不是某个模型的专属运行底座。

### 11.2 Runtime Package

~~~text
runtime-package/
├─ manifest.json
├─ ontology/
│  ├─ tbox.json
│  ├─ ontology-slice.json
│  └─ relation-index.json
├─ context-blocks/
│  ├─ journeys.yaml
│  ├─ tools.yaml
│  ├─ policies.yaml
│  └─ workflows.yaml
├─ knowledge/
├─ logic/
├─ evidence/
├─ actions/
├─ outcomes/
├─ mappings/
├─ schemas/
└─ smoke-tests/
~~~

Runtime Package 必须包含本体和关系版本、知识来源、规则、政策、证据门禁、Journey 定义、状态迁移、工具与 Action 契约、上下文加载条件、测试报告、内容摘要和签名。

它不应包含在线客户 ABox、会话状态、生产凭据、生产工具句柄、完整 Gold 答案或未验证的编辑中规则。

### 11.3 发布生命周期

~~~text
采集
  → 解析
  → 对象和关系归一
  → 来源绑定
  → 候选规则 / Journey 生成
  → 专家审阅
  → Schema 校验
  → 回放与边界测试
  → 签名发布
  → 灰度运行
  → 结果反馈
  → 新版本
~~~

发布后的资源不可原地修改。修改规则、知识、Journey 或函数会产生新版本，并保留父版本、内容摘要和验证报告。

## 12. 数据集沉淀与评测体系

每次运行产生的不只是一次答案，还可以形成新的治理资产：

~~~text
原始事件
对象绑定
状态快照
证据集合
上下文选择
模型候选
确定性裁决
动作提案
执行回执
最终结果
人工纠正
~~~

这些记录可以沉淀为回放、边界、缺证据、权限冲突、Journey 选择、上下文泄漏、动作失败和回归数据集。

评测必须拆分：

| 指标 | 回答的问题 |
|---|---|
| 实体绑定准确率 | 找对企业、申请、人员和账户了吗？ |
| Journey 召回率 | 应该启动的 Journey 找到了吗？ |
| Journey 误激活率 | 是否启动了不适用的 Journey？ |
| 上下文覆盖率 | 必需上下文是否被加载？ |
| 上下文泄漏率 | 越权或不适用内容是否被隐藏？ |
| 状态迁移覆盖率 | 事件和证据能否覆盖所有合法状态？ |
| 证据归因率 | 结论是否有可解析的依据？ |
| 资格判断准确率 | Policy 和 Evidence Gate 是否正确？ |
| Action Guard 拦截率 | 越权和非法动作是否被拦截？ |
| 执行错误率 | 外部系统执行失败多少？ |
| 回执确认率 | 是否区分提案、批准和实际成功？ |
| 回放一致性 | 固定版本能否重放出相同裁决？ |

候选召回、资格裁决、动作执行和最终业务结果必须分别统计，不能用一个总分掩盖具体失败阶段。

## 13. 核心数据合同

### 13.1 JourneyEvent

~~~yaml
journey_event:
  event_id: event-001
  event_type: 材料已提交
  journey_id: journey-001
  subject:
    type: 客户经理
    id: employee-007
  aggregate_ref:
    type: 开户尽调案件
    id: CASE-001
  occurred_at: 2026-09-02T10:00:00+08:00
  source: bank-application-system
  payload:
    document_ids:
      - DOC-001
  evidence_refs:
    - evidence:EV-001
  correlation_id: CASE-001
  causation_id: request-001
~~~

### 13.2 EvidenceRef

~~~yaml
evidence_ref:
  source_type: api_response
  source_id: 工商查询-889
  locator:
    json_path: $.company.status
  authority: 企业登记系统
  observed_at: 2026-09-02T09:50:00+08:00
  validity:
    from: 2026-09-02T09:50:00+08:00
    to: null
~~~

证据必须能定位回数据库记录、API 响应、文档段落、影像文件、对话时间区间、人工确认记录或外部业务系统回执。

### 13.3 ActionProposal

~~~yaml
action_proposal:
  action_id: action-001
  journey_id: journey-001
  action_type: 提交开户审批
  target_ref: case:CASE-001
  parameters:
    risk_level: medium
  eligibility:
    status: eligible
    reasons:
      - 必需材料已齐备
      - 法人身份已核验
      - 名单筛查无有效命中
  evidence_refs:
    - evidence:EV-001
    - evidence:EV-002
  guard_status: pending
  idempotency_key: case-CASE-001-submit-approval-v1
  outcome_event_type: 开户审批已提交
~~~

## 14. 部署与边界

~~~text
┌─────────────────────────────────────────────┐
│ 企业语义治理与 CognitiveFactory 控制面       │
│ 本体 / 规则 / 知识 / Journey / 数据集 / 发布 │
└─────────────────────────────────────────────┘
                     ↓ Runtime Package
┌─────────────────────────────────────────────┐
│ Context Runtime                             │
│ 事件 / 对象图 / Journey / Context / 推理 / Guard │
└─────────────────────────────────────────────┘
                     ↕ 稳定协议
┌─────────────────────────────────────────────┐
│ Agent Harness                               │
│ Session / Model / Loop / Approval / Tool 调度 │
└─────────────────────────────────────────────┘
                     ↓
┌─────────────────────────────────────────────┐
│ 外部业务系统                                 │
│ 工商 / KYC / AML / 核心账户 / 审批 / 监控系统 │
└─────────────────────────────────────────────┘
~~~

| 组件 | 负责 | 不负责 |
|---|---|---|
| CognitiveFactory | 设计、生成、验证、仿真、回放、发布 | 在线会话和外部写操作 |
| Context Engine | 对象解析、Journey、上下文投影、规则、证明、动作提案 | 绕过守门直接执行副作用 |
| Agent Harness | 模型调用、会话循环、审批交互、工具调度 | 改写 Runtime 事实和政策 |
| Action Gateway | 权限、幂等、外部 API 执行、回执 | 自己解释客户目标 |
| 企业系统 | 权威事实和最终业务状态 | 接受未经授权的模型写入 |

Runtime Package 不绑定某个模型和某个 Harness，可通过 Python API、MCP、stdio 或 HTTP 提供稳定协议：

~~~text
runtime.describe
intent.resolve
journey.resume
context.get
reasoning.run
reasoning.explain
action.propose
action.guard
outcome.submit
trace.export
~~~

## 15. 建设路线

### 阶段一：开户尽调最小闭环

~~~text
企业、法人、开户申请、开户案件、材料、状态
  → 事件接入
  → 基本对象绑定
  → 材料 Journey
  → 身份核验 Workflow
  → Action Proposal + Guard
  → 结果回执
~~~

### 阶段二：多 Journey 与对象图

~~~text
UBO、担保关系、风险筛查、现场尽调
  → 对象关系图
  → 并行子 Journey
  → 等待、恢复、超时和人工协作
~~~

### 阶段三：Runtime Package 与 Factory 门禁

~~~text
本体、规则、知识、Journey、工具契约
  → validate / build / replay / verify / release
  → 可签名、可回滚、可回放 Runtime Package
~~~

### 阶段四：持续监控与数据沉淀

~~~text
开户后交易信号
  → 触发持续监控 Journey
  → 风险预警和处置
  → 生产 Trace 转为回放和边界数据集
  → 迭代下一版本
~~~

## 16. 关键风险与控制

| 风险 | 表现 | 控制 |
|---|---|---|
| 对象绑定错误 | 企业、法人或申请串案 | 稳定标识、关系校验、人工确认 |
| 上下文过量 | 模型看到无关或越权内容 | 目标、主体、客体三重投影 |
| 状态漂移 | 状态字段与事件不一致 | 事件驱动、证据追溯、定期重放 |
| 模型幻觉 | 把推测当事实 | 权威事实与派生信号分离 |
| Journey 爆炸 | 每个步骤都建成 Journey | 独立目标、独立时钟、独立结果升格规则 |
| Action 越权 | 模型直接调用敏感接口 | Guard、审批、幂等、失败关闭 |
| 规则陈旧 | 旧政策仍在运行 | 版本、签名、灰度和回滚 |
| 回执误判 | 提案被当成成功 | 外部回执作为唯一执行事实 |
| 评测泄漏 | Gold 进入 Runtime 知识 | sealed dataset 与 Runtime 分离 |

## 17. 与 Sierra 公开设计的关系

Sierra 的公开材料可以支持以下设计启发：

- Journey 用目标、触发条件和结果组织 Agent 业务能力；
- Context Block 按条件和阶段渐进披露；
- Tool、Rule/Policy、Workflow、Knowledge、Memory、Glossary、Response Phrasing 可以组合使用；
- Agent 需要确定性 Guard、模拟、回归和发布治理；
- Horizon 面向跨天、跨周或跨月的业务结果和持续信号。

CognitiveFactory 在此基础上进一步明确：

~~~text
企业本体作为语义骨架
主体作为权限透镜
客体作为状态锚点
目标作为 Journey 选择器
多 Journey 作为长任务组合
Context Pool 作为当前最小世界
Proof / Evidence 作为结论依据
Action Guard 作为确定性边界
Outcome Receipt 作为真实结果
Dataset 作为持续改进资产
~~~

这是一种面向企业本体的工程化扩展，不把 Sierra 未公开的内部存储、规划算法或执行实现写成既定事实。

## 18. 最终判断

企业 Agent 的核心问题不是“模型是否足够聪明”，而是：

~~~text
它是否理解当前处理的是哪一个对象？
它是否知道这件事情的目标是什么？
它是否知道当前主体拥有什么权限？
它是否知道客体现在处于什么状态？
它是否只看到了当前需要的上下文？
它提出的行动是否有证据和政策依据？
动作是否经过确定性守门？
结果是否真正回写到业务世界？
下一次是否可以从同一事实继续推进？
~~~

因此，CognitiveFactory 的价值链不是：

~~~text
知识库 → Prompt → 大模型回答
~~~

而是：

~~~text
零散企业知识
  → 企业本体
  → 主体 / 客体 / 目标
  → 多 Journey
  → 上下文水池
  → Context Engine
  → 局部推理与证明
  → 确定性守门
  → 业务执行与结果回执
  → 长任务闭环
  → 数据集沉淀与版本演进
~~~

最通俗的说法是：

> **企业有一片能力海洋；本体把海洋中的资源组织起来；目标决定要完成什么；主体决定谁能做什么；客体决定事情走到哪一步；Journey 组合成长任务；Context Engine 只把当前需要的内容捞进水池；Agent 在水池中推理；守门系统保证它不能越权；结果回执再把现实世界的变化写回来。**

这就是本体驱动的 Agent Context Engine 模式。

## 参考资料

- [Sierra：Context Engineering—the key to great agents](https://sierra.ai/blog/context-engineering-the-key-to-great-agents)
- [Sierra：Horizon](https://sierra.ai/product/horizon)
- [Sierra：Defense in Depth in the Age of Agents](https://sierra.ai/blog/defense-in-depth-in-the-age-of-agents)
- [Sierra：The Agent Development Lifecycle](https://sierra.ai/blog/agent-development-life-cycle)
- [context-engine-factory-scope.md](context-engine-factory-scope.md)
- [2026-08-30-CognitiveFactory-ContextEngine-Journey-全链路方案.md](2026-08-30-CognitiveFactory-ContextEngine-Journey-全链路方案.md)
- [2026-09-01-Sierra风格-企业开户尽调Journey与企业对象图设计.md](2026-09-01-Sierra风格-企业开户尽调Journey与企业对象图设计.md)
