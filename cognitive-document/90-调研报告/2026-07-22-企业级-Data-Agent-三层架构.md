---
title: 客户要 Data Agent，FDE 要快速组装，平台到底应该建设什么？
subtitle: 从经济运行分析案例看企业级数据智能体的三层架构
status: Draft
version: v0.1
designed_at: 2026-07-22
last_updated: 2026-07-22
source:
  - 企业级 Data Agent 行业文章分析
  - 经济运行分析客户拜访纪要与产品思考
  - Cognitive 平台、领域与解决方案现状
data_classification: internal
---

# 客户要 Data Agent，FDE 要快速组装，平台到底应该建设什么？

## 从经济运行分析案例看企业级数据智能体的三层架构

## 摘要

企业对 Data Agent 的需求正在快速增长。但“客户需要一个 Data Agent”，对不同角色意味着完全不同的事情。

对客户而言，Data Agent 是一个能够理解业务问题、调用可信数据、执行分析方法、生成卡片和报告、支持持续追问并推动业务行动的应用。

对 FDE 而言，Data Agent 不是一个 Prompt，也不是从零开发的一套定制系统，而是领域知识、数据映射、分析能力、工具、流程、策略、体验模板和金标的版本化组合。

对平台而言，真正需要建设的不是某一个经济分析 Agent、销售 Agent 或财务 Agent，而是一套能够持续生产、部署、运行、治理和演进 Data Agent 的企业级架构。

本文以经济运行分析为例，尝试穿透客户价值、FDE 交付与平台战略三个层次，回答几个核心问题：

- Data Agent 究竟是什么？
- 它与普通 AI 问数、BI 助手有什么区别？
- 客户最终看到和购买的是什么？
- FDE 如何快速组装一个可信的 Data Agent？
- 知识平台需要提供哪些底层能力？
- Data Agent 的知识定义、部署配置和运行结果如何分离？
- 分析卡片、归因图和报告如何成为一等运行资产？
- 运行反馈如何形成数据飞轮，并推动 Agent 持续演进？

全文的核心判断是：

> Data Agent 是企业知识从“被管理”走向“被执行”的应用形态；FDE 是把客户知识编译成 Data Agent 的解决方案工程师；平台则是 Data Agent 的生产系统、运行系统和治理系统。

---

## 一、企业真正缺少的不是数据，而是完成分析任务的能力

以经济运行分析为例。

一个区级经济运行分析部门，每个月可能收到十余份 Word、Excel、PDF 和其他部门报送材料。工作人员需要从这些材料中提取 GDP、十大行业、39 项核算指标、重点企业经营数据、地区对标数据，再形成月度经济分析报告。

系统中可能已经存在：

- 数据库；
- 统计报表；
- 经营看板；
- Excel 模板；
- 历史分析报告；
- 文档知识库；
- 指标台账。

但当领导问：

- 本期 GDP 为什么没有达到目标？
- 哪些行业拉动了增长？
- 哪些指标拖累了行业表现？
- 某个行业变化是否由重点企业导致？
- 过去五年这个指标是否使用了同一口径？
- 当前风险是否会延续到下一季度？

业务人员往往仍然需要重新翻材料、核口径、拉数据、做计算、找原因、开会确认。

问题不在于企业没有数据，而在于：

~~~text
数据存在
≠ 数据已经成为可信事实

指标存在
≠ 指标口径已经统一

报表存在
≠ 系统能够理解业务问题

模型能够回答
≠ 结论可以进入正式分析

历史材料很多
≠ 分析方法已经沉淀

分析完成
≠ 结果能够复用和持续演进
~~~

这正是 Data Agent 出现的背景。

它试图把过去依赖分析人员手工完成的链路：

~~~text
找材料
→ 核口径
→ 拉数据
→ 做计算
→ 找原因
→ 画图表
→ 写结论
→ 形成报告
→ 审核发布
~~~

转化为一条由人提出问题、系统组织执行、人负责最终判断的可信分析过程。

---

## 二、Data Agent 不是“大模型加数据库”

最容易出现的误解，是把 Data Agent 简化为：

~~~text
大模型
+ 数据库连接
+ 自动生成 SQL
+ 返回自然语言答案
~~~

这最多是 AI 问数的起点，不是企业级 Data Agent 的完整形态。

如果用户问“本月销售额是多少”，自然语言转 SQL 可能已经足够。

但如果用户问“为什么本月利润下降”，系统需要处理的就不再只是 SQL：

1. “利润”采用什么口径？
2. 比较基线是上月、去年同期、预算还是预测？
3. 利润变化应拆成收入、成本、费用还是业务单元？
4. 哪些数据用户有权访问？
5. 计算使用了哪个指标版本？
6. 某项变化是数量贡献、统计关联，还是原因假设？
7. 结论能否进入正式报告？
8. 用户追问时，系统能否沿用相同的数据和分析上下文？
9. 本次成功的分析路径能否被后续复用？
10. 如果业务人员纠正了结论，系统是否知道为什么错？

因此，更完整的定义应该是：

> Data Agent 是一种由领域知识、数据资产、分析能力、工具、程序和治理策略共同构成，能够在运行时把业务问题转化为可追溯分析成果和业务动作的企业应用。

可以进一步写成一个架构公式：

~~~text
Data Agent
=
业务意图接口
+ 领域语义
+ 可信数据
+ 分析能力
+ 工具调用
+ 受治理的执行计划
+ 结构化分析成果
+ 人工审核
+ 行动与反馈闭环
~~~

这里最重要的是：大模型只是其中一个运行组件，不是全部真相的来源。

---

## 三、Data Agent 与 AI 问数、BI 助手有什么不同

可以用四种产品形态来区分。

| 产品形态 | 主要解决什么 | 典型输出 | 主要局限 |
|---|---|---|---|
| 报表与看板 | 展示预先定义的数据 | 表格、指标、图表 | 用户需要自己找报表、做判断 |
| AI 问数 | 用自然语言查询一个数 | 数值、查询结果 | 通常停留在“是多少” |
| BI 分析助手 | 辅助生成图表、分析表和解释 | 图表、分析说明 | 可能缺少正式业务流程和知识版本 |
| Data Agent | 围绕业务问题完成分析任务 | 卡片、归因图、报告、任务和行动 | 需要完整数据、知识、运行与治理底座 |

Data Agent 的核心不是“说得更多”，而是“做得更完整”。

~~~text
普通问数：
问题 → 查询 → 答案

Data Agent：
问题
→ 意图识别
→ 分析计划
→ 权限检查
→ 数据和知识解析
→ 工具与算法执行
→ 结果校验
→ 卡片与图表
→ 原因与证据
→ 报告和行动
→ 审核与反馈
~~~

所以，连续追问也不是简单地保留聊天记录。

真正的连续分析，需要保留：

- 当前分析对象；
- 当前期次；
- 比较基线；
- 指标口径；
- 已使用的数据快照；
- 已执行的分析步骤；
- 当前卡片和图表；
- 用户已经接受或排除的结论；
- 权限和证据边界。

只有这样，用户追问“具体是哪几个行业”“再下钻到企业”“换成与年度目标比较”时，系统才是在延续同一次分析，而不是重新猜测问题。

---

## 四、同一个 Data Agent，三类角色看到的是三种东西

企业级 Data Agent 的架构设计，首先要承认客户、FDE 和平台团队的关注点不同。

### 1. 客户看到的是一个业务产品

客户不会因为平台拥有 Ontology、Logic、Tool、Skill、MCP、Pipeline 或 Orchestration 就自然获得价值。

客户真正关心的是：

- 能不能提出业务问题；
- 系统能不能理解我的业务语言；
- 数据是不是正确；
- 指标口径是不是我认可的；
- 能不能告诉我为什么；
- 能不能展示卡片、图表和报告；
- 能不能查看来源和计算过程；
- 能不能继续追问和下钻；
- 能不能进入审核、会议和行动流程；
- 下个月能不能继续使用，而不是重新做一遍。

因此，客户购买的是一个“正在工作的 Data Agent”。

### 2. FDE 看到的是一个可交付的解决方案

FDE 面对的是另一组问题：

- 客户有哪些数据和材料？
- 客户口中的“利润”“拉动力”“贡献度”具体是什么意思？
- 哪些指标可以复用，哪些是客户特有？
- 哪些步骤可以由程序执行？
- 哪些步骤需要大模型？
- 哪些判断必须由业务专家审核？
- 客户环境有哪些数据库、API 和工具？
- 企业数据能否离开安全域？
- 如何证明 Agent 给出的结果是正确的？
- 方案如何升级而不破坏历史结果？

因此，FDE 需要的不是一个空白聊天机器人，而是一套能够快速组装、验证和发布 Data Agent 的工程体系。

### 3. 平台看到的是一类企业应用的生命周期

平台不能为每个行业预先写死一个 Agent。

平台需要抽象的是：

~~~text
如何定义 Agent
如何组合能力
如何绑定环境
如何发布版本
如何执行任务
如何保存状态
如何治理权限
如何追溯结果
如何审核结论
如何评估质量
如何吸收反馈
如何升级和回退
~~~

换句话说：

> 客户需要 Data Agent 产品，FDE 需要 Data Agent 解决方案工程，平台需要 Data Agent 的生产与运行架构。

---

## 五、贯穿三层的总体架构

可以把整个体系理解为五个平面。

~~~text
┌──────────────────────────────────────────────────┐
│ 一、客户体验平面                                 │
│ 对话入口｜分析卡片｜图表｜归因图｜报告｜审核｜行动 │
└──────────────────────┬───────────────────────────┘
                       │ DataAgentDeployment
┌──────────────────────▼───────────────────────────┐
│ 二、FDE 解决方案工程平面                          │
│ Domain｜Capability Graph｜Procedure｜Policy       │
│ Tool Binding｜Artifact Template｜Gold Set         │
└──────────────────────┬───────────────────────────┘
                       │ DataAgentRevision
┌──────────────────────▼───────────────────────────┐
│ 三、平台控制平面                                  │
│ Registry｜Version｜Release｜Deployment｜Policy    │
│ Evaluation｜Approval｜Rollback                    │
└──────────────────────┬───────────────────────────┘
                       │
┌──────────────────────▼───────────────────────────┐
│ 四、平台运行平面                                  │
│ Intent｜Plan｜Context｜Logic｜Tool｜Orchestration │
│ State｜Trace｜Review｜Artifact                    │
└──────────────────────┬───────────────────────────┘
                       │
┌──────────────────────▼───────────────────────────┐
│ 五、数据与知识平面                                │
│ Resource｜Fact｜Metric｜Ontology｜Evidence        │
│ Logic｜Model｜Tool｜Skill｜API                    │
└──────────────────────────────────────────────────┘
~~~

横向贯穿所有平面的，是两类能力：

~~~text
治理与安全：
身份、租户、密级、权限、审核、审计、合规

学习与飞轮：
Run、反馈、人工纠正、Gap、价值数据集、ChangeProposal
~~~

这套架构的关键，不是分了多少层，而是明确：

- 什么是可复用知识；
- 什么是客户环境配置；
- 什么是不可变版本；
- 什么是一次运行；
- 什么是运行结果；
- 什么可以沉淀为新知识；
- 什么必须经过人工审核。

---

## 六、Data Agent 应该是 Artifact-first，而不是 Chat-first

企业用户最终消费的不是一段聊天文本。

在经济分析、财务分析、经营分析、销售分析等场景中，人真正需要的是：

- 指标卡片；
- 趋势图；
- 对比表；
- 贡献瀑布图；
- 归因关系图；
- 风险清单；
- 建议卡片；
- 正式报告；
- 审核任务；
- 后续行动。

因此，对话应该被定位为“意图入口和分析控制面”，而不是产品全部。

~~~text
对话是入口
计划是过程
卡片是分析单元
图表是交互载体
报告是正式交付
行动是业务闭环
Run 是审计与复现基础
~~~

### 1. Agent 的核心输出应该是 AnalysisBundle

不应该只有：

~~~json
{
  "answer": "本期经济运行总体平稳。"
}
~~~

而应该产生：

~~~text
AnalysisBundle
├─ RunContext
├─ ExecutiveSummary
├─ AnalysisCard[]
├─ Visualization[]
├─ AttributionGraph
├─ AnalysisClaim[]
├─ EvidenceCoverage
├─ DataGap[]
├─ Recommendation[]
└─ ReportDraft
~~~

### 2. 分析卡片是一等业务对象

一张分析卡片不能只是前端组件，它应该是有业务语义、有来源、有版本的分析资产。

~~~text
AnalysisCard
├─ card_id
├─ card_type
├─ analysis_run_id
├─ title
├─ business_question
├─ metric_values[]
├─ dimensions[]
├─ comparison_context
├─ visualization_spec
├─ logic_refs[]
├─ fact_snapshot_refs[]
├─ calculation_trace_refs[]
├─ claim_refs[]
├─ evidence_refs[]
├─ knowledge_state
├─ review_state
├─ permission_scope
└─ artifact_revision
~~~

这样才能支持：

- 点击数字查看事实来源；
- 查看计算公式和输入；
- 切换比较基线重新运行；
- 把卡片加入报告；
- 更新数据后生成新版本；
- 复用到经营分析会；
- 根据权限裁剪企业明细；
- 审核后成为正式分析成果。

### 3. 报告是卡片的组合，不是模型重新写一遍

报告应该由已确认卡片组成：

~~~text
ReportVersion
├─ 总体运行卡
├─ 行业贡献卡
├─ 重点指标卡
├─ 原因与风险卡
├─ 地区对标卡
└─ 建议卡
~~~

模型可以帮助：

- 生成摘要；
- 调整表达；
- 衔接段落；
- 选择标题；
- 规范语言。

但不能：

- 自行创造数字；
- 把不同期次的数据混在一起；
- 把原因候选写成确定因果；
- 绕过卡片和事实重新生成结论；
- 在报告发布后静默修改内容。

经济运行调研报告已经明确提出：报告应当从分析卡片组装，而不是从空白提示词直接生成长文。

---

## 七、FDE 构建的不是 Prompt，而是 DataAgentRevision

如果平台只给 FDE 一个 Prompt 编辑器，FDE 仍然需要自己解决：

- 数据从哪里来；
- 指标如何定义；
- 问题如何拆解；
- 哪些工具可以使用；
- 权限如何控制；
- 结果如何校验；
- 卡片如何生成；
- 报告如何发布；
- 错误如何修复。

这不叫快速组装，只是把定制开发换成了定制提示词。

FDE 真正需要构建的是：

~~~text
DataAgentRevision
=
DomainPackage
+ IntentCatalog
+ CapabilityGraph
+ Procedure
+ ToolBindings
+ Policies
+ ArtifactTemplates
+ EvaluationSuite
~~~

### 1. DomainPackage：Agent 理解什么业务

领域包定义：

- 业务对象；
- 指标和维度；
- 对象之间的关系；
- 正式事实结构；
- 分析结果结构；
- 计算和判断逻辑；
- 证据与主张状态；
- 发布与审核边界。

经济运行分析中的领域知识包括：

- 地区；
- 统计期间；
- 指标概念；
- 指标口径版本；
- 十大行业；
- 39 项核算指标；
- 重点企业；
- 监测发布；
- 贡献结果；
- 分析主张；
- 风险与建议。

### 2. IntentCatalog：Agent 支持什么问题

Agent 不应该宣称“什么都能问”，而应该明确支持的业务意图。

| Intent | 用户问题示例 | 主要能力 |
|---|---|---|
| overall_assessment | 本期经济运行怎么样 | 总体分析、行业评价 |
| contribution_attribution | 哪些行业主要拉动或拖累 | 贡献计算、排序、残差 |
| driver_drilldown | 金融业改善由哪些指标带动 | 指标下钻、影响分析 |
| historical_trend | 证券交易额近五年如何变化 | 趋势分段、可比性门禁 |
| benchmark_analysis | 与全市和其他区相比如何 | 地区对标 |
| risk_analysis | 哪些风险可能延续 | 风险识别、证据检索 |
| what_if_analysis | 如果金融业恢复，GDP 能否达标 | 情景推演 |
| report_composition | 生成本月经济分析报告 | 卡片组装、报告校验 |

Intent 的价值在于约束 Agent 的能力边界，也让平台能够选择正确 Procedure 和评估方法。

### 3. CapabilityGraph：Agent 能做哪些受治理的动作

能力不是简单的工具名称，而应该具有完整契约。

~~~text
CapabilityDefinition
├─ id
├─ intent
├─ description
├─ input_schema
├─ output_schema
├─ required_objects[]
├─ required_facts[]
├─ required_logic[]
├─ allowed_tools[]
├─ policies[]
├─ permission_requirements[]
├─ trace_requirements[]
├─ failure_modes[]
└─ evaluation_suite
~~~

例如“贡献归因能力”：

~~~text
ContributionAttributionCapability

输入：
  current_snapshot
  baseline_snapshot
  target_metric
  methodology_revision
  comparison_context

执行：
  可比性检查
  目标差异计算
  贡献计算
  拉动/拖累排序
  残差闭合
  Trace 生成

输出：
  contribution_result[]
  attribution_graph
  calculation_trace[]
  residual
  data_gap[]
~~~

如果当前事实不完整，它不应该让模型补齐结果，而应该输出明确的 DataGap。

~~~text
DataGap
  type: missing_fact
  target: finance_growth_rate
  period: 2025-M03
  impact: contribution_attribution_blocked
~~~

### 4. Procedure：业务方法如何组织

Capability 回答“系统会做什么”，Procedure 回答“完成一次业务任务需要按什么步骤做”。

例如月度经济分析：

~~~text
锁定年度版本
→ 检查数据完整性
→ 分析总体和行业变化
→ 计算主要拉动与拖累
→ 连接指标、企业和事件
→ 执行地区对标
→ 形成风险和建议候选
→ 人工审核
→ 组装报告
~~~

Procedure 应该是版本化的，不允许 Agent 在生产运行时根据自己的判断永久修改。

Agent 可以在允许范围内：

- 跳过与本次问题无关的步骤；
- 增加只读检查；
- 请求用户补充必要参数；
- 根据数据缺口暂停。

但不能：

- 绕过人工审核；
- 改变正式计算公式；
- 自动提升原因主张为因果关系；
- 修改已发布业务方法。

### 5. ToolBindings：能力如何在客户环境执行

同一个能力，在不同客户环境可能使用不同工具。

例如“查询经济事实”可以绑定：

- 客户数据仓库 SQL；
- 平台事实 API；
- BI 语义查询接口；
- 内部 MCP 服务；
- 受控 Python 计算服务；
- 本地 SQLite 样例适配器。

因此，能力定义和工具实现必须分开：

~~~text
CapabilityDefinition
  声明需要什么输入、产生什么输出

ToolContract
  声明工具能做什么、输入输出和安全边界

ToolBinding
  在某个环境中绑定具体 endpoint、凭据和版本
~~~

方案包可以引用 Tool Contract，但不能保存生产凭据。

### 6. ArtifactTemplates：结果如何呈现

FDE 需要配置的不是固定页面，而是业务成果模板：

- 总体运行卡；
- 行业贡献卡；
- 指标趋势卡；
- 企业下钻卡；
- 原因与证据卡；
- 风险与建议卡；
- 报告章节模板。

模板规定：

- 使用什么数据；
- 采用什么图表；
- 显示哪些状态；
- 如何展示 Trace；
- 哪些字段受权限控制；
- 缺失和冲突如何表达；
- 什么情况下允许进入报告。

### 7. EvaluationSuite：如何证明 Agent 可以交付

没有真实样例和金标，就无法证明 Agent 的升级是改进还是退化。

FDE 至少要准备：

- 数据抽取金标；
- 指标映射金标；
- 计算公式金标；
- 分析计划金标；
- 卡片内容金标；
- 原因主张审核样例；
- 报告数字与引用金标；
- 权限和安全测试；
- 缺失、冲突和不可比边界样例。

DataAgentRevision 发布前应通过：

~~~text
引用闭合检查
→ Schema 兼容检查
→ Tool Binding 检查
→ 权限检查
→ 样例试跑
→ 内容金标
→ 安全金标
→ 影响分析
→ 发布审批
~~~

---

## 八、FDE 需要的不是流程画布，而是解决方案工程工作台

低代码流程图只能解决“节点怎么连”，解决不了“为什么这样连、输入是否兼容、结果是否可信”。

FDE 工作台至少应覆盖五个阶段。

### 1. 发现与建模

- 登记客户业务目标；
- 导入调研纪要、历史报告和模板；
- 发现业务对象、指标、关系和术语候选；
- 识别年度口径和方法变化；
- 区分平台共性、领域共性和客户差异；
- 建立数据分级与安全边界。

### 2. 能力装配

- 选择 DomainRelease；
- 选择支持的 AnalysisIntent；
- 搜索可复用 Capability；
- 配置 CapabilityGraph；
- 绑定 Procedure；
- 绑定 Tool Contract；
- 配置 Policy；
- 配置卡片和报告模板。

### 3. 环境绑定

- 选择真实数据源；
- 配置字段映射；
- 绑定 API、Tool 或 MCP；
- 校验凭据和权限；
- 配置模型供应商；
- 配置安全域和跨域规则；
- 检查生产依赖是否闭合。

### 4. 测试与验证

- 使用脱敏或受限样例试跑；
- 查看单步输入输出；
- 查看 Tool Call；
- 查看 Calculation Trace；
- 对比人工金标；
- 检查卡片和报告；
- 执行权限测试；
- 查看不同 Revision 的结果 Diff。

### 5. 发布与演进

- 发布不可变 DataAgentRevision；
- 创建测试、预发布和生产 Deployment；
- 观察 Run 成功率和人工修改；
- 从 GapSignal 生成 ChangeProposal；
- 修改领域、能力、映射或 Procedure；
- 回放历史金标；
- 发布新版本；
- 支持灰度、回退和历史解释。

因此，FDE 工作台本质上是一个“Data Agent 解决方案 IDE”，而不是聊天机器人配置页。

---

## 九、平台需要建设的七层能力

从平台战略看，可以进一步把能力拆成七层。

### 第一层：业务资源层

业务资源层解决“Agent 可以访问什么”。

统一登记：

- 数据库；
- 文件；
- API；
- 消息；
- Tool；
- MCP；
- Skill；
- 模型；
- BI 数据集；
- 报告模板；
- 外部信息服务。

每项资源都应包含：

- 稳定标识；
- 类型；
- 所有者；
- 环境；
- 版本；
- 数据密级；
- 权限策略；
- 输入输出；
- 健康状态；
- 使用审计；
- 绑定方式。

资源目录不是简单的连接器列表，而是 Agent 的受控能力边界。

### 第二层：事实与证据层

这一层解决“哪些数据可以被正式引用”。

需要管理：

~~~text
原始资料
→ 解析证据
→ 抽取候选
→ 人工审核
→ 正式事实
→ 不可变发布快照
~~~

关键能力包括：

- 文档解析和 OCR；
- 字段级溯源；
- Candidate；
- ReviewTask；
- 冲突裁决；
- 事实追加和修订；
- MonitoringRelease；
- 历史时点查询；
- 数据质量；
- 数据密级传播。

Data Agent 不能把模型临时读取的文本直接等同于正式事实。

### 第三层：语义与知识层

这一层解决“数据意味着什么，以及如何计算和判断”。

需要管理：

- 业务对象；
- 属性和关系；
- 指标定义；
- 指标版本；
- 维度和分类；
- Logic；
- Policy；
- Procedure；
- Evidence；
- AnalysisClaim；
- DomainRelease；
- SolutionVersion。

知识不只是一张图谱。

经济分析中的知识至少包括：

| 知识类型 | 示例 |
|---|---|
| 概念知识 | 什么是指标、行业、期间 |
| 事实知识 | 某指标某期的正式值 |
| 计算知识 | 贡献值如何计算 |
| 判断知识 | 什么叫向好、承压或异常 |
| 程序知识 | 月度分析按什么步骤完成 |
| 证据知识 | 数字和原因来自哪里 |
| 经验知识 | 专家如何处理例外和冲突 |

### 第四层：能力与方案层

这一层解决“如何把底层知识和工具组织成可复用能力”。

核心对象包括：

- CapabilityDefinition；
- CapabilityRevision；
- Input/Output Contract；
- RequiredKnowledge；
- AllowedTool；
- PolicyBinding；
- EvaluationSuite；
- ProcedureBinding；
- ArtifactContract。

能力应该能够被：

- 搜索；
- 理解；
- 组合；
- 校验；
- 试跑；
- 版本化；
- 发布；
- 复用；
- 评估。

这才是 FDE 快速装配的基础。

### 第五层：Agent 定义与部署层

这一层解决“如何把能力组合成具体 Data Agent”。

需要区分：

~~~text
DataAgentDefinition
DataAgentRevision
DataAgentDeployment
~~~

定义层不能包含客户生产凭据；部署层不能修改不可变 Revision；运行层不能静默改变定义。

### 第六层：Agent Runtime

运行层负责一次真实任务的执行。

至少包含：

- Intent Resolver；
- Plan Compiler；
- Context Resolver；
- Policy Gate；
- Permission Resolver；
- Logic Runtime；
- Tool Runtime；
- Orchestration Engine；
- State Store；
- Checkpoint；
- Trace；
- Review Gate；
- Artifact Builder；
- Error Recovery；
- Cost and Latency Control。

这里更适合使用“受治理的计划编译”，而不是无限自由的自主规划。

~~~text
用户问题
→ 识别已支持 Intent
→ 选择已发布 Procedure
→ 根据问题裁剪步骤
→ 绑定数据、Logic 和 Tool
→ 策略校验
→ 执行
→ 保存 Trace
~~~

LLM 可以参与：

- 意图识别；
- 参数补全；
- 语义匹配；
- 计划候选；
- 文档理解；
- 原因候选；
- 报告表达。

确定性程序负责：

- 权限；
- 事实选择；
- 公式；
- 单位；
- 聚合；
- 排序；
- 校验；
- 版本；
- 发布。

### 第七层：体验与成果层

这一层把运行结果转换为客户可用的产品。

支持：

- 对话；
- 分析卡片；
- 趋势和对标；
- 归因图；
- 证据检查器；
- Trace 检查器；
- 报告工作区；
- 审核工作台；
- 预警；
- 任务；
- 行动和结果验证。

平台不一定要取代所有 BI 产品。

成熟 BI 可以作为：

- 数据资源；
- 语义查询工具；
- 图表渲染器；
- 分析资产存储；
- 客户体验入口。

Cognitive 平台更应该拥有的是：

- Agent 定义；
- 领域知识；
- 运行编排；
- Trace；
- 审核；
- Artifact Contract；
- 跨工具治理。

这样既可以原生渲染卡片，也可以把结果发布到 BI、报告系统或业务门户。

---

## 十、必须区分 Definition、Revision、Deployment 和 Run

这是平台架构中最重要的生命周期边界。

### 1. DataAgentDefinition

表示一个稳定的业务产品身份。

例如：

~~~text
经济运行分析 Data Agent
销售经营分析 Data Agent
财务风险分析 Data Agent
项目交付分析 Data Agent
~~~

它描述：

- Agent 的业务目标；
- 面向角色；
- 支持的业务范围；
- 稳定身份；
- 所属领域。

### 2. DataAgentRevision

表示某一不可变版本。

它锁定：

- DomainRelease；
- IntentCatalog；
- CapabilityGraph；
- ProcedureRevision；
- PolicyRevision；
- ToolContract 约束；
- ArtifactTemplates；
- EvaluationSuite；
- 依赖版本。

历史运行永远引用当时的 Revision。

### 3. DataAgentDeployment

表示 Revision 在某个客户环境中的部署。

它绑定：

- 租户；
- 环境；
- 数据源；
- Tool endpoint；
- 凭据引用；
- 模型供应商；
- 权限策略；
- 安全域；
- 资源配额；
- 发布渠道。

同一个 Revision 可以部署在开发、测试、生产或不同客户环境中。

### 4. AgentSession

表示用户的一段连续交互上下文。

保存：

- 用户身份；
- 当前业务主题；
- 已选择的对象；
- 当前期次和比较基线；
- 已产生的分析卡片；
- 用户确认和排除的信息。

Session 不等于正式分析结果。

### 5. AnalysisRun

表示一次真实分析任务。

它必须锁定：

- AgentRevision；
- Deployment；
- 用户与权限；
- 输入问题；
- 结构化 Intent；
- 数据快照；
- 方法版本；
- 执行计划；
- Tool Call；
- Calculation Trace；
- 运行状态；
- 结果和错误。

### 6. AnalysisArtifact

表示运行产生的业务成果：

- 卡片；
- 图表；
- 归因图；
- 分析主张；
- 报告草稿；
- 风险；
- 建议；
- 行动提案。

### 7. Feedback、Gap 和 ChangeProposal

运行之后可能产生：

- 用户确认；
- 用户驳回；
- 数字纠正；
- 方法纠正；
- 证据补充；
- 结果采用；
- 实际效果；
- 数据缺口；
- 能力缺口；
- 工具失败。

这些反馈不能直接修改已发布 Revision，而应形成 ChangeProposal。

完整关系如下：

~~~text
DataAgentDefinition
  └─ DataAgentRevision
       └─ DataAgentDeployment
            └─ AgentSession
                 └─ AnalysisRun
                      ├─ RunStep
                      ├─ Trace
                      ├─ AnalysisArtifact
                      ├─ ReviewDecision
                      ├─ FeedbackSignal
                      └─ GapSignal
                           └─ ChangeProposal
                                └─ 新 DataAgentRevision
~~~

---

## 十一、知识与运行时必须分开

Data Agent 中有些内容是知识，有些内容是运行数据。

### 属于知识的内容

- 指标定义；
- 关系语义；
- 正式公式；
- 公式适用范围；
- 分析方法；
- Procedure；
- Policy；
- 卡片模板；
- 证据要求；
- 能力契约；
- 金标。

### 属于运行时的内容

- 用户这次问了什么；
- 当前期和基线期；
- 本次使用的事实快照；
- 本次执行计划；
- 本次贡献值；
- 本次归因图；
- Tool Call；
- Calculation Trace；
- 本次原因候选；
- 本次报告草稿；
- 本次审核结果。

例如：

~~~text
“金融业可以按照正式核算公式贡献于 GDP”
属于版本化知识

“2025 年 1—3 月金融业拉动 GDP 多少个百分点”
属于运行结果

“证券交易额下降可能解释金融业变化”
最初属于本次运行产生的原因候选

经过多期验证和专家确认后
可以通过 ChangeProposal 晋升为领域经验或 Logic
~~~

运行结果不能自动进入本体。

正确的知识晋升流程是：

~~~text
运行结果或模式
→ Candidate
→ 证据积累
→ 专家审核
→ ChangeProposal
→ 金标回放
→ 发布新知识版本
~~~

---

## 十二、用经济运行分析 Data Agent 验证整套架构

经济运行分析是一个非常合适的纵向验证场景，因为它同时涉及：

- 多源数据；
- 文档解析；
- 指标体系；
- 版本和有效期；
- 确定性计算；
- 原因解释；
- 企业敏感数据；
- 人工审核；
- 报告发布；
- 历史回填；
- 数据飞轮。

当前调研已经明确客户真正需要：

~~~text
年度指标体系和方法版本
+ 月度、季度、年度事实快照
+ 行业、指标、企业三级归因
+ 跨年度可比趋势和口径断点
+ 有证据的原因、风险和建议
+ 可审核、可修订、可发布的报告版本
~~~

### 1. 客户问题

用户提出：

> 本期 GDP 为什么没有达到目标？

Agent 首先不能直接回答。

它需要把问题规范化为：

~~~text
Intent：contribution_attribution
Target：GDP growth rate
Current period：2025-01~03
Comparison：annual target
Region：当前区
Analysis depth：industry → indicator → enterprise
Run mode：observed attribution
~~~

如果“目标”存在多个版本，Agent 需要要求用户选择或按已发布政策选择，不能自行猜测。

### 2. 选择 Procedure

Agent 选择已发布的月度经济分析 Procedure，并裁剪出相关步骤：

~~~text
锁定方法版本
→ 检查数据完整性
→ 计算目标差异
→ 计算行业贡献
→ 下钻指标
→ 在安全域下钻企业
→ 检索原因证据
→ 形成分析卡片
→ 人工审核
~~~

### 3. 锁定事实与方法

运行必须绑定：

- CurrentMonitoringRelease；
- Baseline 或 TargetRevision；
- YearEdition；
- MethodologyRevision；
- IndicatorSetEdition；
- LogicVersion；
- 权限上下文。

这样才能保证同一运行可以复现。

### 4. 执行数量归因

第一层是 GDP 到行业：

~~~text
GDP 差异
=
Σ 行业贡献
+ 未解释残差
+ 舍入差
~~~

第二层是行业到指标。

如果客户确认：

~~~text
指标贡献值
=
指标增速变化
× 拉动力系数
~~~

平台可以执行确定性计算。

但必须确认：

- 拉动力系数含义；
- 单位；
- 适用期间；
- 正负方向；
- 精度；
- 缺失值；
- 是否要求闭合到行业贡献。

第三层是指标到企业。

企业贡献涉及：

- 企业产值或营收；
- 企业行业占比；
- 增长量或增速；
- 企业新增、退出、迁移；
- 安全域；
- 行级和字段级权限。

未经正式确认，企业层只能作为扩展点或解释候选。

### 5. 数量归因和原因解释分开

“为什么”至少包含四种不同语义：

| 层次 | 方法 | 可以如何表述 |
|---|---|---|
| 数量分解 | 核算公式、贡献闭合 | measured / calculated |
| 模型传播 | 弹性、回归、传播规则 | model-derived |
| 原因解释 | 历史材料、证据、专家判断 | may_explain |
| 严格因果 | 实验或准实验识别 | causal |

Agent 的归因图不能把这些关系画成同一种边。

例如：

~~~text
金融业 → GDP
contributes_to
+0.xx pp
确定性计算

证券交易额 → 金融业
model_influences
使用 elasticity@version
模型传播

市场活跃度下降 → 企业业务量下降
may_explain
待专家审核

历史报告段落 → 原因主张
supported_by
文档证据
~~~

没有因果识别策略时，严格因果数量必须显示为零，而不是让模型生成因果语言。

### 6. 输出结构化卡片

本次运行可以产生：

- 总体运行卡；
- GDP 目标差异卡；
- 十大行业贡献卡；
- 39 项指标分析卡；
- 企业聚合下钻卡；
- 归因分析卡；
- 原因与证据卡；
- 风险与建议卡；
- 数据缺口卡。

### 7. 组装报告

业务人员选择卡片组成报告。

模型负责语言组织，确定性校验器负责：

- 报告中的每个数字是否来自事实投影；
- 是否混用了期间；
- 是否混用了统计状态；
- 是否使用了不同口径；
- 每条判断是否带证据；
- 模型假设是否使用了确定语气；
- 企业敏感内容是否越权。

### 8. 进入审核和发布

至少经过：

~~~text
数据审核
→ 方法审核
→ 原因与建议审核
→ 报告审核
→ 发布
~~~

发布时锁定：

- MonitoringRelease；
- AnalysisRun；
- AnalysisArtifactRevision；
- ReportVersion；
- LogicVersion；
- ReviewDecision。

---

## 十三、Data Agent 的两条飞轮

平台不能只关心 Agent 有没有返回答案，还要建立两条相互连接的飞轮。

### 第一条：业务运行飞轮

~~~text
业务问题
→ Agent 分析
→ 卡片和报告
→ 人工判断
→ 业务行动
→ 实际结果
→ 后续分析
~~~

这条飞轮产生业务价值。

### 第二条：Agent 演进飞轮

~~~text
运行失败或人工纠正
→ OperationalSignal
→ CapabilityGap
→ FDE 分析
→ 修改数据映射、Logic、Procedure、Tool 或模板
→ 金标回放
→ 发布新 DataAgentRevision
→ 后续运行采用新版本
~~~

这条飞轮改进产生业务价值的方法。

两条飞轮不能混在一起。

运行时 Agent 不能根据一次失败自行修改正式公式；FDE 也不能只在设计环境里改方案，却不观察真实运行效果。

---

## 十四、飞轮真正产生哪些价值数据集

不是所有日志都叫价值数据。

平台需要把运行数据整理成有明确用途、质量和治理边界的数据集。

### 1. 意图理解数据集

包含：

- 用户原始问题；
- 规范化 Intent；
- 关键参数；
- 是否需要澄清；
- 最终用户确认；
- 错误分类。

用途：

- 优化意图识别；
- 发现新的业务问题类型；
- 改进澄清策略。

### 2. 分析计划数据集

包含：

- 问题；
- 使用的 Procedure；
- 计划步骤；
- 被跳过步骤；
- 人工修改；
- 最终是否完成。

用途：

- 评估计划正确性；
- 发现缺失 Capability；
- 优化 Procedure。

### 3. Tool 执行数据集

包含：

- ToolContract；
- ToolBinding；
- 输入摘要；
- 输出 Schema；
- 成功、失败、耗时；
- 重试和降级；
- 数据质量诊断。

用途：

- 工具可靠性评估；
- 绑定选择；
- 容量与成本优化。

### 4. 计算与归因数据集

包含：

- 数据快照；
- LogicVersion；
- 输入事实；
- 中间结果；
- 最终贡献；
- 残差；
- 实际后验结果。

用途：

- 公式回放；
- 参数校准；
- 模型评估；
- 归因质量改进。

### 5. 主张与证据数据集

包含：

- 原因主张；
- assertion level；
- 支撑事实；
- 证据；
- 人工确认或驳回；
- 驳回理由。

用途：

- 原因候选排序；
- 证据检索优化；
- 防止重复生成已驳回结论。

### 6. 分析成果采用数据集

包含：

- 哪些卡片被查看；
- 哪些被加入报告；
- 哪些被删除；
- 哪些被修改；
- 哪些结论最终发布；
- 哪些行动被采纳。

用途：

- 评估业务价值；
- 优化卡片模板；
- 识别高价值分析路径。

### 7. 结果验证数据集

包含：

- Agent 当时预测或判断；
- 后续真实结果；
- 偏差；
- 行动；
- 行动后的变化；
- 专家复盘。

用途：

- 评估预测和建议；
- 校准模型与规则；
- 形成长期业务知识。

这些数据集必须继承：

- 租户边界；
- 数据密级；
- 权限；
- 保留期限；
- 脱敏策略；
- 使用目的；
- 训练授权。

不能因为它们“有助于改进模型”，就默认跨客户汇总。

---

## 十五、平台应该抽象什么，不应该硬编码什么

平台战略的关键是抽象稳定机制，同时保留行业和客户差异。

### 平台应该提供

- DataAgent 元模型；
- Definition、Revision、Deployment、Run 生命周期；
- Capability Contract；
- Capability Registry；
- Solution Compiler；
- Tool Contract Runtime；
- Intent 与 Plan Runtime；
- Orchestration；
- State 和 Checkpoint；
- Trace；
- Artifact Contract；
- Permission；
- Review；
- Evaluation；
- 发布、灰度和回退；
- Gap 和 ChangeProposal；
- ValueDataset 管理。

### 领域应该提供

- 稳定业务对象；
- 指标语义；
- 分析结果语义；
- 关系类型；
- 通用 Logic；
- 通用 Policy；
- 领域公开契约。

### 解决方案应该提供

- 客户年度指标体系；
- 客户指标映射；
- 客户正式公式；
- 客户分析 Procedure；
- 客户 Tool 约束；
- 客户卡片和报告模板；
- 客户金标；
- 客户审批要求。

### 租户环境应该保存

- 真实业务数据；
- 企业明细；
- 数据库连接；
- 凭据；
- 用户和角色；
- 审核任务；
- DataAgentDeployment；
- AnalysisRun；
- 报告与行动。

如果平台硬编码客户公式，它就无法复用；如果解决方案保存生产凭据，它就无法安全发布；如果运行结果直接进入领域本体，它就会污染知识权威。

---

## 十六、当前 Cognitive 已经具备什么

当前经济运行分析方案已经形成了相当一部分设计期资产：

- economic-monitoring 领域对象；
- 关系、Logic、Policy 和 Action；
- 年度版本与方法修订；
- 39 项指标映射；
- 月度和年度 Procedure；
- 数据 Pipeline；
- Tool Contract；
- 真实受限样例；
- 抽取 Run；
- SQLite 样例分析库；
- 解决方案测试和金标结构。

平台也已经存在部分通用能力：

- 解决方案加载；
- Logic 元模型；
- 确定性表达式执行；
- 单条 Logic dry-run；
- Capability 和 Orchestration 基础；
- 业务资源目录；
- 数据采集和审核；
- 本体与事实基础；
- 前台认知中心框架。

但距离真正的经济运行分析 Data Agent，还缺少几个关键连接件。

### 1. 缺 DataAgent 一等元模型

当前需要补充：

- DataAgentDefinition；
- DataAgentRevision；
- DataAgentDeployment；
- AgentSession；
- AnalysisRun；
- AnalysisArtifact；
- FeedbackSignal；
- ValueDataset。

### 2. 缺从 Intent 到 Procedure 的计划编译

目前需要建立：

~~~text
用户问题
→ AnalysisIntent
→ Procedure 选择
→ CapabilityGraph
→ 可执行 RunPlan
~~~

### 3. 缺生产 Tool Binding

当前不少 Tool 仍然是契约或样例适配器，需要绑定：

- 生产 OCR；
- 客户事实 Writer；
- 经济分析查询服务；
- 报告 Composer；
- 客户数据库和权限体系。

### 4. 缺结构化 Artifact Runtime

前台已有 UX 原型，但后台还需要真正产生：

- AnalysisCard；
- VisualizationSpec；
- AttributionRunGraph；
- ReportDraft；
- EvidenceCoverage；
- DataGap。

### 5. 缺完整归因运行

当前已有单公式执行能力，但缺少：

- Experiment/AnalysisRun；
- 当前和基线快照；
- DAG 执行；
- 多层归因；
- 残差闭合；
- Trace 持久化；
- 原因审核；
- 结果图。

### 6. 缺 FDE Agent 组装工作台

FDE 仍然需要一个面向方案工程的工作台，统一管理：

- Agent Intent；
- Capability；
- Procedure；
- Tool Binding；
- Policy；
- Artifact Template；
- Gold Set；
- Revision；
- Deployment；
- Evaluation。

### 7. 缺飞轮价值数据集管理

当前运行日志、审核记录、金标和纠错数据还需要被组织成可治理的 ValueDataset，而不是散落的日志和样例文件。

---

## 十七、平台落地路线

平台不应该一开始就建设一个过度抽象的“万能智能体工厂”，也不能只做一个经济分析定制项目。

比较稳妥的路线是：用一个纵向真实闭环验证核心元模型，再抽象成可复用平台能力。

### 阶段 0：锁定架构边界

目标：

- 明确 DataAgentDefinition、Revision、Deployment、Run；
- 明确 Capability Contract；
- 明确 AnalysisArtifact；
- 明确知识与运行时边界；
- 明确平台、领域、方案和租户数据边界。

交付：

- Data Agent 元模型；
- 状态机；
- API 契约；
- Artifact Schema；
- 安全与审计模型；
- 经济分析纵向样例。

### 阶段 1：跑通经济分析最短闭环

选择一个真实期次，完成：

~~~text
真实材料
→ 候选
→ 人工确认
→ 正式事实
→ MonitoringRelease
→ EconomicAnalysisRun
→ 贡献计算
→ 分析卡片
→ 原因候选
→ 人工审核
→ 报告草稿
~~~

第一阶段只支持三类问题：

- 本期总体和行业运行怎么样；
- 哪些行业或指标主要拉动、拖累；
- 这些变化有哪些有证据的原因候选。

验收标准：

- 所有数字来自已确认事实；
- 贡献可以闭合或明确显示残差；
- 每个数字有 Trace；
- 未确认原因不使用确定语气；
- 相同 Revision 和 Snapshot 重跑结果一致；
- 企业数据不离开安全域；
- 卡片可以进入报告；
- 报告数字可以确定性校验。

### 阶段 2：形成 FDE 装配能力

建设：

- Capability Registry；
- Agent Solution Studio；
- Tool Binding；
- 样例试跑；
- 金标管理；
- Revision Diff；
- 发布与回退；
- Deployment 管理。

目标是让第二个 Data Agent 不再复制第一套代码。

可以选择销售分析或财务分析作为第二个验证场景，检验哪些能力真正可复用。

### 阶段 3：形成多 Agent 平台

支持：

- 多领域；
- 多租户；
- 多 Deployment；
- 多模型；
- 多 Tool Runtime；
- Agent 协作；
- 统一 Run 和 Trace；
- 统一 Artifact；
- 统一权限和审核；
- 统一评估。

### 阶段 4：形成演进飞轮

建设：

- FeedbackSignal；
- GapSignal；
- ValueDataset；
- ChangeProposal；
- 自动回归；
- 运行质量分析；
- 能力推荐；
- 参数校准；
- 灰度发布。

这时平台才真正从“Agent 能运行”进入“Agent 能持续改进”。

---

## 十八、需要避免的十个架构误区

### 1. 把 Data Agent 做成聊天页面

聊天只是入口，不是完整产品。

### 2. 把 NL2SQL 当成 Data Agent

SQL 能查数，但不能自动解决指标语义、归因、证据、审核和行动。

### 3. 让模型自由选择所有分析方法

企业分析需要已发布 Procedure、Logic 和 Policy 约束。

### 4. 把工具数量当成能力数量

Tool 是执行单元，Capability 才是可复用业务能力。

### 5. 让 FDE 主要维护 Prompt

Prompt 不能替代领域模型、数据映射、工具绑定、金标和版本治理。

### 6. 把流程画布当成解决方案工程

流程图无法证明输入输出兼容、权限正确和结果可信。

### 7. 把运行结果直接沉淀成本体知识

运行结果只能先成为候选，经过审核和版本发布后才能晋升。

### 8. 报告每次由模型从头生成

报告应引用卡片、事实、主张和版本化模板。

### 9. 收集所有日志却没有 ValueDataset

原始日志不等于可治理、可复用的价值数据。

### 10. 为追求平台化而抽空客户差异

平台必须抽象共性机制，但真正产生客户价值的指标、公式、SOP 和经验仍然需要由 FDE 沉淀。

---

## 十九、如何衡量三层是否成功

不同层需要不同指标。

### 客户价值指标

- 分析周期缩短多少；
- 人工搬运减少多少；
- 数字错误下降多少；
- 问题回答覆盖率；
- 报告审核通过率；
- 卡片和报告采用率；
- 行动闭环率；
- 用户是否愿意持续使用。

### FDE 交付指标

- 首个可信 Agent 交付时间；
- 复用 Capability 比例；
- 客户特有代码比例；
- 金标覆盖率；
- Revision 升级周期；
- 回归通过率；
- Tool Binding 成功率；
- 问题定位和修复时间。

### 平台运行指标

- Run 成功率；
- Trace 完整率；
- 权限违规数量；
- 数据与公式可追溯率；
- Artifact 生成成功率；
- 失败恢复率；
- Revision 回退时间；
- 单次 Run 成本和延迟；
- Gap 转化为新 Revision 的闭环率。

如果平台只统计模型调用次数、Token 数和聊天数量，就无法证明 Data Agent 是否产生了真实业务价值。

---

## 二十、结语：平台最终建设的不是某一个 Agent

客户最终购买的，不是平台拥有多少元模型和工具，而是一个能够持续完成业务任务、交付可信成果的 Data Agent。

FDE 最终交付的，不是一段 Prompt，也不是一套无法复用的客户定制代码，而是由领域知识、能力、工具、流程、策略、体验和金标组成的 DataAgentRevision。

平台最终建设的，也不是某一个经济分析 Agent、销售 Agent 或财务 Agent，而是一套让不同 FDE 能够持续完成以下工作的企业级体系：

~~~text
发现客户问题
→ 沉淀领域知识
→ 选择和组装能力
→ 绑定客户环境
→ 验证真实样例
→ 发布 Data Agent
→ 执行业务任务
→ 生成卡片和报告
→ 进入审核和行动
→ 收集运行反馈
→ 演进下一版本
~~~

可以用三句话概括整套战略：

> 对客户，Data Agent 是一个能够完成业务任务并交付可信成果的应用。

> 对 FDE，Data Agent 是一个由知识、能力、工具、流程、策略、体验和金标组成的版本化解决方案。

> 对平台，Data Agent 是企业知识的可执行应用形态，平台要建设的是它的生产系统、运行系统、治理系统和演进系统。

当这三层真正贯通以后，知识平台就不再只是管理对象、规则和文档的后台。

它开始成为企业持续生产智能业务应用的底座。
