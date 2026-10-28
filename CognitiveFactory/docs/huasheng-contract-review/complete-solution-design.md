# 华胜天成经营分析与合同评审方案

## 方案定位

本方案只基于华胜天成《定制数智员工产品服务合同》及其附件一、附件二构建，不引入其他行业包。

目标是把现有材料转化为一个可运行的 BusinessSolution：

```text
企业经营本体
+ 指标和分析方法
+ AnalysisDefinition
+ 经营分析 Journey
+ 灵活专项分析 Journey
+ 合同评审 Journey
+ BI/BPM 数据绑定
+ PPT/HTML 输出
```

## 一 业务对象

### 组织和主体

| 对象 | English | 说明 |
|---|---|---|
| 企业 | Enterprise | 集团整体 |
| 事业群 | BusinessGroup | BG 层级 |
| 业务单元 | BusinessUnit | BU 层级 |
| 组织部门 | OrganizationUnit | 法务、财务、采购等部门 |
| 客户 | Customer | 销售合同和回款主体 |
| 供应商 | Supplier | 采购和交付主体 |
| 最终用户 | EndUser | 项目最终使用方 |
| 员工 | Employee | 人数、人效和薪酬分析主体 |
| 租户 | Tenant | 大楼运营分析主体 |

### 业务和资金

| 对象 | English | 说明 |
|---|---|---|
| 项目 | Project | 经营、交付、回款和垫资分析主体 |
| 合同 | Contract | 合同父类 |
| 销售合同 | SalesContract | 面向客户的销售合同 |
| 采购合同 | PurchaseContract | 面向供应商的采购合同 |
| 订单 | Order | 订单和成本利润信息 |
| 框架协议 | FrameworkAgreement | 订单关联的框架协议 |
| 里程碑 | Milestone | 交付和回款节点 |
| 交付物 | Deliverable | 项目交付内容 |
| 验收文件 | AcceptanceDocument | 到货、验收、测试等证明 |
| 付款条件 | PaymentTerm | 合同中的付款约定 |
| 回款 | Collection | 客户实际回款 |
| 付款申请 | PaymentRequest | 通用付款申请 |
| 采购付款 | PurchasePayment | 采购付款实例 |
| 付款计划 | PaymentPlan | 计划日期和比例 |
| 资金计划 | FundPlan | 企业或项目资金计划 |
| 垫资 | AdvanceFunding | 项目资金占用 |
| 借款 | Loan | 借款或保证金借款 |
| 保函 | Guarantee | 履约、预付款、质保等保函 |
| 保证金 | Deposit | 履约保证金、质保金等 |
| 发票 | Invoice | 进项发票和开票状态 |
| 结算方式 | SettlementMethod | 电汇、网银、中转等 |

### 语义和运行对象

| 对象 | English | 说明 |
|---|---|---|
| 指标 | Metric | 原始、派生、预测和状态指标 |
| 分析方法 | AnalysisMethod | 比较、排名、下钻、预测等方法 |
| 分析定义 | AnalysisDefinition | 一次分析的目标、范围、指标、方法和输出契约 |
| 分析计划 | AnalysisPlan | 本次运行动态编译出的执行计划 |
| 分析执行 | AnalysisExecution | 一个分析定义的运行实例 |
| 报告 | Report | PPT、HTML 或其他报告产物 |
| 报告章节 | ReportSection | 报告中的一个业务章节 |
| 报告模板 | ReportTemplate | 视觉和版式模板 |
| 洞察 | Insight | 基于事实和证据形成的分析结论 |
| 数据快照 | DataSnapshot | 某次分析使用的数据版本 |
| 外部信号 | ExternalSignal | 行业政策、客户风险等外部变化 |
| 评审事项 | ReviewCase | 一次合同或付款评审 |
| 评审规则 | ReviewRule | 单条可执行规则 |
| 评审策略包 | ReviewPolicy | 某一审批类型的规则集合 |
| 评审意见 | ReviewOpinion | 部门或角色评审结果 |
| 评审结论 | ReviewDecision | 汇总后的最终评审结果 |
| 证据 | Evidence | 数据、合同条款、API 响应或附件 |
| 修订建议 | RevisionSuggestion | 合同条款修改建议 |
| 修订文档 | RevisionDocument | 修改版 Word 等文件 |

## 二 核心关系

| Relation ID | 中文关系 | English | Domain → Range |
|---|---|---|---|
| `HAS_CUSTOMER` | 拥有客户 | has customer | `Contract` → `Customer` |
| `HAS_SUPPLIER` | 拥有供应商 | has supplier | `Contract` → `Supplier` |
| `HAS_END_USER` | 拥有最终用户 | has end user | `Contract` → `EndUser` |
| `BELONGS_TO_PROJECT` | 属于项目 | belongs to project | `Contract` → `Project` |
| `GENERATES_ORDER` | 生成订单 | generates order | `Contract` → `Order` |
| `USES_FRAMEWORK_AGREEMENT` | 使用框架协议 | uses framework agreement | `Contract` → `FrameworkAgreement` |
| `HAS_MILESTONE` | 包含里程碑 | has milestone | `Contract` → `Milestone` |
| `HAS_PAYMENT_TERM` | 包含付款条件 | has payment term | `Contract` → `PaymentTerm` |
| `HAS_DELIVERABLE` | 包含交付物 | has deliverable | `Contract` → `Deliverable` |
| `REQUIRES_GUARANTEE` | 要求保函 | requires guarantee | `Contract` → `Guarantee` |
| `REQUIRES_DEPOSIT` | 要求保证金 | requires deposit | `Contract` → `Deposit` |
| `HAS_ACCEPTANCE_DOCUMENT` | 拥有验收文件 | has acceptance document | `Project` → `AcceptanceDocument` |
| `HAS_COLLECTION` | 拥有回款 | has collection | `Contract` → `Collection` |
| `HAS_PAYMENT_PLAN` | 拥有付款计划 | has payment plan | `Contract` → `PaymentPlan` |
| `HAS_FUND_PLAN` | 拥有资金计划 | has fund plan | `Project` → `FundPlan` |
| `HAS_ADVANCE_FUNDING` | 存在垫资 | has advance funding | `Project` → `AdvanceFunding` |
| `HAS_INVOICE` | 拥有发票 | has invoice | `PurchasePayment` → `Invoice` |
| `SUPPORTS_SALES_CONTRACT` | 支持销售合同 | supports sales contract | `PurchaseContract` → `SalesContract` |
| `PAYS_FOR` | 支付采购合同 | pays for | `PurchasePayment` → `PurchaseContract` |
| `RELATES_TO_SALES_ORDER` | 关联销售订单 | relates to sales order | `PaymentRequest` → `Order` |
| `APPLIES_TO` | 评审对象为 | applies to | `ReviewCase` → `Contract` |
| `HAS_BPM_SUBMISSION` | 拥有BPM提交 | has BPM submission | `ReviewCase` → `BPMSubmission` |
| `ASSIGNED_TO` | 分配给组织 | assigned to | `ReviewCase` → `OrganizationUnit` |
| `PERFORMS_ROLE` | 承担评审角色 | performs role | `OrganizationUnit` → `ReviewRole` |
| `USES_POLICY` | 使用评审策略 | uses policy | `ReviewCase` → `ReviewPolicy` |
| `CONTAINS_RULE` | 包含规则 | contains rule | `ReviewPolicy` → `ReviewRule` |
| `HAS_OPINION` | 拥有评审意见 | has opinion | `ReviewCase` → `ReviewOpinion` |
| `AGGREGATES_TO` | 汇总为评审结论 | aggregates to | `ReviewOpinion` → `ReviewDecision` |
| `IDENTIFIES_RISK` | 识别风险 | identifies risk | `ReviewOpinion` → `RiskItem` |
| `MITIGATED_BY` | 由增信措施缓解 | mitigated by | `RiskItem` → `CreditEnhancement` |
| `SUPPORTED_BY` | 由证据支持 | supported by | `ReviewOpinion` → `Evidence` |
| `SUGGESTS_REVISION` | 提出修订建议 | suggests revision | `ReviewOpinion` → `RevisionSuggestion` |
| `PRODUCES_DOCUMENT` | 生成修订文档 | produces document | `ReviewCase` → `RevisionDocument` |
| `BINDS_FIELD` | 绑定字段 | binds field | `DataSourceBinding` → `BusinessObject` |
| `HAS_JOURNEY` | 拥有旅程实例 | has journey | `ReviewCase` → `Journey` |
| `HAS_STAGE` | 包含阶段 | has stage | `Journey` → `Stage` |
| `TRIGGERS_ACTION` | 触发行动 | triggers action | `Event` → `Action` |
| `PROTECTED_BY` | 受守卫保护 | protected by | `Action` → `Guard` |
| `GENERATES_EVENT` | 生成事件 | generates event | `Action` → `Event` |
| `CITES_EVIDENCE` | 引用证据 | cites evidence | `ReviewRule` → `Evidence` |
| `HAS_METRIC` | 使用指标 | has metric | `AnalysisDefinition` → `Metric` |
| `USES_ANALYSIS_METHOD` | 使用分析方法 | uses analysis method | `AnalysisDefinition` → `AnalysisMethod` |
| `HAS_ANALYSIS_DEFINITION` | 包含分析定义 | has analysis definition | `BusinessSolution` → `AnalysisDefinition` |
| `USES_REPORT_TEMPLATE` | 使用报告模板 | uses report template | `Report` → `ReportTemplate` |
| `INSTANTIATES_DEFINITION` | 实例化分析定义 | instantiates definition | `AnalysisExecution` → `AnalysisDefinition` |
| `HAS_ANALYSIS_PLAN` | 拥有分析计划 | has analysis plan | `Journey` → `AnalysisPlan` |
| `HAS_EXECUTION` | 包含分析执行 | has execution | `AnalysisPlan` → `AnalysisExecution` |
| `GENERATES_REPORT` | 生成报告 | generates report | `AnalysisPlan` → `Report` |
| `CONTAINS_SECTION` | 包含报告章节 | contains section | `Report` → `ReportSection` |
| `GENERATES_INSIGHT` | 生成洞察 | generates insight | `AnalysisExecution` → `Insight` |
| `USES_SNAPSHOT` | 使用数据快照 | uses snapshot | `AnalysisExecution` → `DataSnapshot` |
| `COMPARES_WITH_BUDGET` | 对比预算 | compares with budget | `AnalysisExecution` → `Budget` |
| `USES_FORECAST` | 使用预测 | uses forecast | `AnalysisExecution` → `Forecast` |
| `TRIGGERED_BY_SIGNAL` | 由外部信号触发 | triggered by signal | `Journey` → `ExternalSignal` |
| `OWNED_BY_SOLUTION` | 归属于业务方案 | owned by solution | `AnalysisDefinition` → `BusinessSolution` |

## 三 指标体系

附件一已经抽取 81 个指标和数据项，分为以下类别：

### 经营业绩

```text
合同额
收入
净利润
同比增速
预算达成率
TOP 新签订单合同额
项目毛利润率
```

### 人效

```text
人数
人均签约
人均净利
```

### 项目和回款

```text
已回款
未回款
垫资金额
资金占用
应收账龄
里程碑状态
```

### 预测

```text
预测合同额
预测收入
预测净利润
```

### 现金流

```text
经营性现金流净额
融资性现金流净额
投资性现金流净额
现金流净额
收款
付款
期初现金余额
累计净现金流
大额垫资项目排名
```

### 费用和薪酬

```text
总费用
费用同比增减
费用环比增减
费用预算执行率
薪酬总额
月度薪酬波动率
工资、福利、绩效、赔偿占比
报销总金额
报销预算执行率
费用分项金额和占比
部门费用占比
高频报销次数
出差频次和金额
```

### 公司级费用、楼宇和后台

```text
公司级费用总额
分摊至业务部门成本
外部服务商年度费用
供应商付款排名
供应商涨价幅度
固定和非固定支出占比
新增诉讼案件数
单案诉讼成本
大楼运营费用
租赁收入
租赁毛利
租户集中度
租赁单价、面积、免租期
维修费用和维修频次
能耗浪费信号
后台收入、费用、利润
单据审批量
后台人力成本占比
IT 技术外包费用
审计及法律服务费
```

完整定义在 `ontology/metrics.json`。

## 四 分析方法

分析方法不是底层原语，而是对 `Function`、`Logic`、`Policy` 和 `Projection` 的组合。

```text
Metric：分析什么
AnalysisMethod：怎么分析
Function：怎么算
Logic：怎么解释
Policy：什么情况算异常
Projection：如何展示
```

当前定义 31 个分析方法：

```text
期间比较
同比分析
环比分析
预算达成
预测与预算对比
排名分析
TOP-N 分析
横向对比
纵向趋势分析
结构分析
异常检测
层层下钻
风险等级判断
红黄绿灯
事由归纳
驱动因素分析
供应商集中度
租户集中度
跨章节汇总
风险与机遇分析
业务类型分组
基准对比
正负向排名
累计口径分析
BG 归属分析
图表呈现
收入拆解
成本结构分析
损益分析
人效分析
```

## 五 AnalysisDefinition

`AnalysisDefinition` 是解决“每个分析模块怎么定义”的对象。它不是 Journey，也不是核心本体原语，而是 Solution 层的可复用分析资产。

一个分析定义包含：

```text
分析目标
分析范围
业务对象
使用指标
分析方法
分析问题
触发条件
输出契约
证据要求
页面扩展规则
```

示例：

```yaml
analysis_definition:
  id: bg_performance
  name: 各BG业绩分析
  scope:
    object: BusinessGroup
    period: current_period | ytd

  metrics:
    - contract_amount
    - revenue
    - net_profit
    - headcount
    - contract_amount_per_employee
    - profit_per_employee

  methods:
    - period_comparison
    - budget_achievement
    - forecast_vs_budget
    - ranking
    - risk_classification

  questions:
    - 哪些BG达到预算
    - 哪些BG同比改善
    - 哪些BG是主要风险来源
    - 需要采取什么措施

  triggers:
    - bg_budget_miss
    - bg_profit_drop
    - low_per_capita_profit

  output:
    - metric_interpretation
    - risk_level
    - warning
    - improvement_measure
```

当前已经生成 20 个分析定义：

- 17 个固定或可配置报告章节定义；
- 客户回款风险专项分析；
- 供应商集中度专项分析；
- 外部行业事件影响分析。

## 六 三个 Journey

### 1. 经营分析 Journey

```text
OperatingReviewJourney
```

目标是按月度、季度生成集团经营分析报告。

```text
确定周期和主题
→ 同步数据
→ 创建数据快照
→ 数据字典校验
→ 计算指标和预测
→ 执行分析定义
→ 识别异常和动态章节
→ 编排报告页面
→ 逐页生成
→ 数据和证据校验
→ 人工审核
→ 发布 PPT/HTML
```

固定部分包括：

```text
集团概览
BG 汇总
BU 汇总
整体总结
```

可配置或动态展开部分包括：

```text
重点项目与客户
预测
现金流
垫资项目
薪酬
报销
公司级费用
大楼运营
后台损益
```

### 2. 灵活专项分析 Journey

```text
InsightExplorationJourney
```

由自然语言问题触发。例如：

```text
找出影响华东BG利润的前十个项目
分析供应商费用集中度
分析行业政策变化对项目毛利的影响
```

流程：

```text
理解问题
→ 编译分析计划
→ 选择分析定义
→ 取数和计算
→ 获取证据
→ 对话下钻
→ 确认观点
→ 输出回答或专项报告
```

它不要求提前定义所有问题。只要已有对象、指标、方法和数据源能够支持，就可以动态组合。

### 3. 合同评审 Journey

```text
ContractReviewJourney
```

由 BPM 评审提交触发。

```text
接收 BPM 任务
→ 提取合同和 BPM 字段
→ 获取 BI、外部信用和关联合同证据
→ 根据 review_type 选择规则包
→ 执行规则
→ 汇总部门意见
→ 生成修订建议
→ 人工确认
→ 回传 BPM
```

六类评审共用一个 Journey：

```text
销售合同
采购合同
采购付款
借款
保函
费用审批
```

差异由六个 Policy Pack 表达：

```text
SalesContractPolicy
PurchaseContractPolicy
PurchasePaymentPolicy
LoanPolicy
GuaranteePolicy
ExpenseDisplayPolicy
```

## 七 数据来源

### 第一阶段

```text
BI：收入、利润、合同额、现金流、费用、预算
BPM：合同、订单、项目、付款、回款计划、审批量
Excel：历史数据和缺失数据补录
Word/PDF：合同正文和附件
```

### 后续接入

```text
HR：人数、组织、薪酬、编制
项目系统：里程碑、交付、验收
费用系统：报销、供应商费用、维修费用
租赁或物业系统：租金、面积、免租期、能耗
外部企业信息：客户和供应商信用
外部行业数据：政策、市场和竞争变化
```

每次运行保存 `DataSnapshot`，确保报告可以重放。

## 八 LLM 和确定性引擎的分工

### LLM 负责

```text
理解自然语言问题
识别业务对象和分析目标
推荐分析定义
生成 AnalysisPlan 草案
解释数据结果
归纳费用和合同条款文本
组织页面叙事
生成管理层摘要
```

### 确定性引擎负责

```text
读取数据
执行指标公式
同比、环比和预算计算
排名和过滤
阈值判断
权限范围
数据校验
证据绑定
报告发布条件
```

LLM 不能自行修改指标结果，也不能把没有证据的推测写成事实。

## 九 页面生成和动态报告

报告采用三层结构：

```text
ReportTemplate
→ ReportPlan
→ ReportSection / ReportPage
```

固定的是：

```text
必须回答的问题
核心指标
分析方法
数据范围
证据要求
```

动态的是：

```text
本期异常对象
本期重点主题
页面数量
页面展开深度
具体结论
改善建议
```

例如出现高额垫资时：

```text
重点项目章节
→ 触发 advance_funding_high
→ 增加垫资排名页面
→ 增加BG归属页面
→ 增加资金压力解释页面
```

## 十 运行时公共链路

```text
AnalysisRequest
→ AnalysisPlan
→ AnalysisDefinition
→ Function / Logic / Policy
→ GuardDecision
→ Evidence
→ AnalysisExecution
→ Insight
→ ReportSection
→ Report
```

数据校验作为 Guard：

```text
数据完整性 Guard
指标一致性 Guard
页面数据 Guard
证据覆盖 Guard
页面预算 Guard
人工审核 Guard
发布版本 Guard
```

原来的 Hook 在运行时可以保留为技术实现，但在业务模型中统一表达为 Guard。

## 十一 发布结构

```text
BusinessSolution
└── 华胜天成经营分析与合同评审方案
    ├── Business Ontology
    ├── Metrics
    ├── Analysis Methods
    ├── Analysis Definitions
    ├── Review Policies
    ├── OperatingReviewJourney
    ├── InsightExplorationJourney
    ├── ContractReviewJourney
    ├── Data Bindings
    ├── Report Templates
    ├── Evaluation Dataset
    └── Runtime Configuration
```

发布阶段：

```text
Draft
→ Test
→ Business Review
→ Release
→ Runtime
```

每个发布版本应固定：

```text
对象和关系版本
指标公式版本
分析方法版本
AnalysisDefinition 版本
规则版本
Prompt 和模型版本
数据源映射版本
报告模板版本
```

## 十二 统一解决方案清单

所有资产已经挂载到同一个 `BusinessSolution` 清单：

- `runtime/data/industries/huasheng-contract-review/solution.json`
- 该清单统一引用本体、指标、分析定义、Journey、规则和测试数据；
- 资产文件保持独立，便于版本控制和局部测试；
- 对外发布时以该解决方案作为一个整体发布。

## 十三 合同评审规则如何使用

合同评审规则不是孤立的提示词，而是挂在本体和 Journey 上的原子化 `Policy`。规则负责回答一个明确问题；`ReviewPolicy` 按评审类型组织规则；`ContractReviewJourney` 负责接收 BPM 提交、准备上下文、执行规则、汇总意见和回传结果。这样可以把“业务规则是什么”和“什么时候调用规则”分开管理。

### 13.1 规则在方案中的位置

| 层级 | 对象 | 作用 |
| --- | --- | --- |
| 业务本体 | `Contract`、`PaymentRequest`、`LoanRequest`、`GuaranteeRequest`、`ExpenseRequest` 等 | 提供规则所引用的业务对象、属性和关系 |
| 规则层 | `ReviewRule` | 描述一个可独立执行、可追溯、可测试的条件判断 |
| 规则集合 | `ReviewPolicy` | 按六类评审类型和评审部门组织适用规则 |
| Journey 层 | `ContractReviewJourney` | 决定规则何时执行、缺资料时如何等待、如何汇总意见、如何回传 BPM |
| 运行层 | `Function`、`Evidence`、`GuardDecision`、`ReviewOpinion` | 取数、计算、保留证据并生成确定性结果 |

LLM 只负责从提交材料中抽取字段、识别评审类型、解释规则结果和生成意见草稿；规则的条件判断、阈值计算、证据绑定和最终状态由确定性引擎完成。

### 13.2 规则数量与分组

当前候选规则共 **99 条**。其中 **98 条为决策规则**，**1 条为只读展示规则**。候选规则来自《附件二：合同评审规则要点》，上线前仍需由对应部门确认、补充测试案例并发布版本。

| 评审类型 | 英文标识 | 规则数 | 运行方式 |
| --- | --- | ---: | --- |
| 销售合同（Sales Contract） | `sales_contract` | 53 | 规则判断并形成评审意见 |
| 采购合同（Purchase Contract） | `purchase_contract` | 9 | 规则判断并形成评审意见 |
| 采购付款（Purchase Payment） | `purchase_payment` | 19 | 规则判断并形成评审意见 |
| 借款（Loan） | `loan` | 8 | 规则判断并形成评审意见 |
| 保函（Guarantee） | `guarantee` | 9 | 规则判断并形成评审意见 |
| 费用审批（Expense Approval） | `expense` | 1 | 只读提取和展示，不作自动判断 |

| 规则分类 | 规则数 | 主要用途 |
| --- | ---: | --- |
| 法务 (`legal`) | 17 | 合同主体、责任、违约、争议和文本完整性 |
| 财务BP (`finance`) | 26 | 毛利、回款、付款比例和财务风险 |
| 商务/采购 (`commercial`) | 10 | 商务条款、价格、客户及供应商条件 |
| 税务 (`tax`) | 5 | 税率、发票和税务合规 |
| 资金 (`treasury`) | 8 | 资金计划、付款和融资约束 |
| 核算 (`accounting`) | 24 | 会计处理、科目和核算口径 |
| 采购/项目 (`procurement`) | 6 | 采购、项目和供应商约束 |
| 项目 (`project`) | 1 | 项目执行与履约条件 |
| 综合治理 (`governance`) | 1 | 制度、审批和治理要求 |
| 数据展示 (`display`) | 1 | 只提取数据供人工查看 |

### 13.3 单条规则的数据结构

每条规则至少包含身份、适用评审类型、分类、输入、条件、结果、证据和来源。规则不直接调用某个具体接口，而是引用本体对象和数据源映射；这样同一条规则可以在 API、数仓或上传数据上复用。

```yaml
id: HS-PP-005
name: 采购付款比例不得高于销售回款比例
review_type: purchase_payment
category: finance
rule_kind: decision
inputs:
  - sales_contract.collection_ratio
  - payment_request.payment_ratio
condition: payment_request.payment_ratio <= sales_contract.collection_ratio
outcomes:
  pass: 通过
  reserve: 付款比例高于回款比例，转财务BP核实
evidence_sources:
  - bpm.collection_record
  - bpm.payment_plan
version: v1
status: candidate
```

### 13.4 运行时如何调用规则

一次评审不把 99 条规则全部执行，而是先由评审类型和上下文筛选适用规则。运行链路如下：

```text
BPMSubmission
  → 识别 review_type 和初审节点
  → 路由到对应 ReviewPolicy
  → 按对象、字段、金额、组织和资料状态筛选 ReviewRule
  → 从 API / 数仓 / Excel 上传数据读取 inputs
  → Function / Logic 计算条件和阈值
  → 绑定 Evidence，生成 GuardDecision
  → 汇总为 ReviewOpinion 和 ReviewDecision
  → 回传 BPM：部门意见、审批结论、补件项和修订文档
```

规则调用的最小闭环是：

1. **路由**：根据 `review_type` 选择销售合同、采购合同、采购付款、借款、保函或费用审批策略。
1. **筛选**：根据规则的对象、输入字段、金额区间、组织范围、合同类型和当前节点，排除不适用规则。
1. **取数**：从已配置的数据源读取规则输入；缺少必需输入时输出“补充材料”，不能把未知当作通过。
1. **执行**：确定性引擎计算条件，LLM 不得自行改写阈值、绕过权限或替代证据。
1. **留痕**：保存规则 ID、版本、输入快照、证据引用、执行时间、执行主体和结果。
1. **汇总**：按法务、财务BP、税务、商务/采购等评审部门汇总意见，再由 Journey 负责回传 BPM。

标准结果包括：`通过`、`保留意见`、`要求修改`、`补充材料`、`不通过`、`转人工`。费用审批中的 `display_only` 规则只返回数据展示结果，不自动生成通过或不通过结论。

### 13.5 六类 ReviewPolicy 的职责

| ReviewPolicy | 中文名称 | 负责内容 |
| --- | --- | --- |
| `SalesContractReviewPolicy` | 销售合同 | 合同主体、商务条件、毛利、回款、税务、法务和项目履约风险 |
| `PurchaseContractReviewPolicy` | 采购合同 | 供应商、采购条款、付款、交付、税务和合同责任 |
| `PurchasePaymentReviewPolicy` | 采购付款 | 付款比例、回款、预算、发票、验收和资金条件 |
| `LoanReviewPolicy` | 借款 | 借款用途、额度、期限、担保、还款来源和资金风险 |
| `GuaranteeReviewPolicy` | 保函 | 保函类型、金额、期限、反担保、审批和或有负债 |
| `ExpenseReviewPolicy` | 费用审批 | 费用数据抽取和展示；当前候选规则不作自动决策 |

### 13.6 99 条规则清单

下面列出当前候选规则的 ID、分类、名称和结果类型。完整条件、输入字段、证据来源和原文定位见 [合同评审规则目录](rule-catalog.md)；机器读取版本见 `knowledge/rules.json`。

#### 销售合同（Sales Contract）（53 条）

| ID | 分类 | 规则名称 | 结果类型 |
| --- | --- | --- | --- |
| `HS-SC-001` | 法务 | 重大项目交易结构合理性 | 通过、保留意见、不通过 |
| `HS-SC-002` | 法务 | 客户资信综合状态 | 通过、保留意见、不通过 |
| `HS-SC-003` | 法务 | 新设小微客户风险 | 通过、保留意见、不通过 |
| `HS-SC-004` | 法务 | 注册资本及实缴风险 | 通过、保留意见、不通过 |
| `HS-SC-005` | 法务 | 客户被执行风险 | 通过、保留意见、不通过 |
| `HS-SC-006` | 法务 | 客户失信被执行风险 | 通过、保留意见、不通过 |
| `HS-SC-007` | 法务 | 客户限制高消费风险 | 通过、保留意见、不通过 |
| `HS-SC-008` | 法务 | 客户主体存续状态 | 通过、保留意见、不通过 |
| `HS-SC-009` | 法务 | 付款条件清晰可执行 | 通过、要求修改 |
| `HS-SC-010` | 法务 | 验收款质保款与工程整体解绑 | 通过、要求修改 |
| `HS-SC-011` | 法务 | 我方逾期交付违约金上限 | 通过、要求修改 |
| `HS-SC-012` | 法务 | 客户逾期付款违约金 | 通过、要求修改 |
| `HS-SC-013` | 法务 | 争议解决机构明确 | 通过、要求修改 |
| `HS-SC-014` | 财务BP | 合同类型与业务实质一致 | 通过、保留意见 |
| `HS-SC-015` | 财务BP | 主体和最终用户信息一致 | 通过、保留意见 |
| `HS-SC-016` | 财务BP | 框架协议关联 | 通过、保留意见 |
| `HS-SC-017` | 财务BP | 提前执行信息完整 | 通过、保留意见 |
| `HS-SC-018` | 财务BP | 服务期限一致性 | 通过、保留意见 |
| `HS-SC-019` | 财务BP | 销售分成比例合理 | 通过、保留意见 |
| `HS-SC-020` | 财务BP | 成本利润基础数据真实 | 通过、保留意见 |
| `HS-SC-021` | 财务BP | 项目毛利率达到基线 | 通过、保留意见 |
| `HS-SC-022` | 财务BP | 垫资峰值和周期可接受 | 通过、保留意见 |
| `HS-SC-023` | 财务BP | 大额资金需求与保函可行 | 通过、保留意见 |
| `HS-SC-024` | 财务BP | 内部技术实施时间匹配业务 | 通过、保留意见 |
| `HS-SC-025` | 财务BP | 内部技术实施架构正确 | 通过、保留意见 |
| `HS-SC-026` | 财务BP | 内部实施成本合理 | 通过、保留意见 |
| `HS-SC-027` | 财务BP | 长周期项目验收控制权 | 通过、保留意见 |
| `HS-SC-028` | 财务BP | 交付模式和供应商资信 | 通过、保留意见 |
| `HS-SC-029` | 财务BP | 商务违约赔付风险 | 通过、保留意见 |
| `HS-SC-030` | 财务BP | 项目里程碑与回款匹配 | 通过、保留意见 |
| `HS-SC-031` | 财务BP | 系统里程碑与合同一致 | 通过、保留意见 |
| `HS-SC-032` | 商务/采购 | 客户要求交期一致 | 通过、保留意见 |
| `HS-SC-033` | 商务/采购 | 预计货齐时间合理 | 通过、保留意见 |
| `HS-SC-034` | 商务/采购 | 合同保函金额一致 | 通过、保留意见 |
| `HS-SC-035` | 商务/采购 | 合同保函期限合理 | 通过、保留意见 |
| `HS-SC-036` | 商务/采购 | 保证金金额和期限一致 | 通过、保留意见 |
| `HS-SC-037` | 商务/采购 | 合同付款里程碑一致 | 通过、保留意见 |
| `HS-SC-038` | 商务/采购 | 预计回款时间合理 | 通过、保留意见 |
| `HS-SC-039` | 税务 | 货物销售税率 | 通过、不通过 |
| `HS-SC-040` | 税务 | 服务销售税率 | 通过、不通过 |
| `HS-SC-041` | 税务 | 建筑安装税率 | 通过、不通过 |
| `HS-SC-042` | 税务 | 设备租赁税率 | 通过、不通过 |
| `HS-SC-043` | 税务 | 多项义务税率可区分 | 通过、转人工 |
| `HS-SC-044` | 资金 | BKB项目利润率 | 通过、保留意见、不通过 |
| `HS-SC-045` | 资金 | 小额垫资项目利润率 | 通过、不通过 |
| `HS-SC-046` | 资金 | 大额垫资资金匹配 | 通过、不通过 |
| `HS-SC-047` | 核算 | 签发类销售识别 | 通过 |
| `HS-SC-048` | 核算 | 服务类销售识别 | 通过 |
| `HS-SC-049` | 核算 | 验收类销售识别 | 通过 |
| `HS-SC-050` | 核算 | 验收类服务销售识别 | 通过 |
| `HS-SC-051` | 商务/采购 | 供应商资质和交付能力 | 通过、保留意见 |
| `HS-SC-052` | 商务/采购 | 采购成本和账期合理 | 通过、保留意见 |
| `HS-SC-053` | 商务/采购 | 采销清单和保修差异 | 通过、保留意见 |

#### 采购合同（Purchase Contract）（9 条）

| ID | 分类 | 规则名称 | 结果类型 |
| --- | --- | --- | --- |
| `HS-PC-001` | 法务 | 采购合同基本要素 | 通过、要求修改 |
| `HS-PC-002` | 法务 | 供应商失信及被执行风险 | 通过、不通过 |
| `HS-PC-003` | 法务 | 软件授权期限 | 通过、要求修改 |
| `HS-PC-004` | 法务 | 采购逾期付款违约金上限 | 通过、不通过 |
| `HS-PC-005` | 采购/项目 | 采购内容与销售订单一致 | 通过、不通过 |
| `HS-PC-006` | 采购/项目 | 采购付款条款不劣于主合同 | 通过、保留意见 |
| `HS-PC-007` | 采购/项目 | 采购验收材料齐备 | 通过、保留意见 |
| `HS-PC-008` | 财务BP | 主合同回款达到要求 | 通过、保留意见 |
| `HS-PC-009` | 采购/项目 | 采购意见与销售订单审批一致 | 通过、保留意见 |

#### 采购付款（Purchase Payment）（19 条）

| ID | 分类 | 规则名称 | 结果类型 |
| --- | --- | --- | --- |
| `HS-PP-001` | 采购/项目 | 付款条款与采购合同一致 | 通过、不通过 |
| `HS-PP-002` | 项目 | 主要付款条件满足 | 通过、保留意见、不通过 |
| `HS-PP-003` | 财务BP | BKB付款时间不早于回款 | 通过、保留意见 |
| `HS-PP-004` | 财务BP | 非BKB付款时间人工核实 | 通过、保留意见 |
| `HS-PP-005` | 财务BP | BKB付款比例不超过回款比例 | 通过、保留意见 |
| `HS-PP-006` | 财务BP | 非BKB付款比例人工核实 | 通过、保留意见 |
| `HS-PP-007` | 财务BP | 付款与资金计划和毛利匹配 | 通过、保留意见、不通过 |
| `HS-PP-008` | 财务BP | 收付款计划变更已同步 | 通过、保留意见、不通过 |
| `HS-PP-009` | 财务BP | 客户逾期风险可接受 | 通过、保留意见、不通过 |
| `HS-PP-010` | 资金 | 大额付款纳入资金计划 | 通过、保留意见、不通过 |
| `HS-PP-011` | 采购/项目 | 供应商违约已联动扣款 | 通过、保留意见、不通过 |
| `HS-PP-012` | 资金 | 外币付款汇率风险 | 通过、保留意见、不通过 |
| `HS-PP-013` | 综合治理 | 特殊付款完成综合评估 | 通过、保留意见、不通过 |
| `HS-PP-014` | 核算 | 采购合同双方盖章 | 通过、保留意见 |
| `HS-PP-015` | 核算 | 合同金额和币种一致 | 通过、不通过 |
| `HS-PP-016` | 核算 | 到货入库和发票条件 | 通过、保留意见、不通过 |
| `HS-PP-017` | 核算 | 背靠背回款条件 | 通过、保留意见、不通过 |
| `HS-PP-018` | 核算 | 预付承诺日期 | 通过、保留意见 |
| `HS-PP-019` | 核算 | 结算方式一致 | 通过、保留意见、不通过 |

#### 借款（Loan）（8 条）

| ID | 分类 | 规则名称 | 结果类型 |
| --- | --- | --- | --- |
| `HS-LN-001` | 核算 | 借款签约主体一致 | 通过、不通过 |
| `HS-LN-002` | 核算 | 资金计划项目和借款金额一致 | 通过、不通过 |
| `HS-LN-003` | 核算 | 借款币种 | 通过、转人工 |
| `HS-LN-004` | 核算 | 收款账户信息完整 | 通过、补充材料 |
| `HS-LN-005` | 核算 | 付款方式与合同一致 | 通过、转人工、不通过 |
| `HS-LN-006` | 核算 | SI垫付保证金回款证据 | 通过、补充材料 |
| `HS-LN-007` | 核算 | 预计还款时间 | 通过、不通过 |
| `HS-LN-008` | 核算 | 借款付款条件 | 通过、不通过、转人工 |

#### 保函（Guarantee）（9 条）

| ID | 分类 | 规则名称 | 结果类型 |
| --- | --- | --- | --- |
| `HS-GF-001` | 资金 | 500万以内银行模板保函 | 通过、转人工 |
| `HS-GF-002` | 资金 | 500万以上提前报备 | 通过、不通过 |
| `HS-GF-003` | 资金 | 客户模板银行可承做性 | 通过、转人工 |
| `HS-GF-004` | 核算 | 保函签约公司 | 通过、不通过 |
| `HS-GF-005` | 核算 | 保函性质和金额 | 通过、不通过 |
| `HS-GF-006` | 核算 | 保函受益人 | 通过、转人工 |
| `HS-GF-007` | 核算 | 保函期限 | 通过、转人工 |
| `HS-GF-008` | 核算 | 合同是否要求保函 | 通过、转人工 |
| `HS-GF-009` | 核算 | 保函付款条件 | 通过、不通过、转人工 |

#### 费用审批（Expense Approval）（1 条）

| ID | 分类 | 规则名称 | 结果类型 |
| --- | --- | --- | --- |
| `HS-EX-001` | 数据展示 | 费用审批经营数据展示 | 只读展示 |

### 13.7 规则发布和测试

99 条规则目前是候选规则，不代表全部已经生产启用。发布前按以下顺序处理：

1. 部门负责人确认规则含义、阈值、适用范围和责任人。
1. 为每条决策规则补充至少一个通过、一个不通过或保留意见、一个缺资料案例。
1. 用 `eval/datasets/huasheng_contract_review_rule_cases.json` 执行回归测试，并记录规则版本和证据快照。
1. 通过后将 `status` 从 `candidate` 改为 `active`，生成不可变规则版本。
1. 规则变更只新增版本，不覆盖历史执行记录；历史评审按原规则版本回放。

当前测试集是冒烟测试入口，不等于 99 条规则已经全部覆盖。生产发布应把测试覆盖率提升到“每条规则至少一组正例、一组反例、一组缺失证据例”。
### 13.8 使用案例：采购付款评审

场景：一个 BKB 项目提交采购付款申请，BPM 把付款申请、销售合同和回款记录一起提交给合同评审 Journey。

#### 输入

```json
{
  "review_type": "purchase_payment",
  "sales_contract": {
    "type": "BKB",
    "collection_ratio": 0.40
  },
  "payment_request": {
    "payment_ratio": 0.60,
    "amount": 600000
  },
  "evidence": [
    "bpm.collection_record",
    "bpm.payment_plan"
  ]
}
```

#### 执行过程

1. Journey 根据 `review_type=purchase_payment` 路由到 `PurchasePaymentReviewPolicy`。
2. Policy 根据项目类型和字段范围筛选出规则 `HS-PP-005：BKB付款比例不超过回款比例`。
3. 规则读取 `payment_request.payment_ratio=60%` 和 `sales_contract.collection_ratio=40%`。
4. 确定性引擎执行条件：`60% <= 40%`，结果为假。
5. 引擎引用 BPM 回款记录和付款计划作为 Evidence，生成可回放的 `GuardDecision`。
6. Journey 汇总为财务BP评审意见，并把结果回传 BPM。

#### 输出

```json
{
  "rule_id": "HS-PP-005",
  "result": "reserve",
  "opinion": "付款比例高于销售回款比例，需财务BP核实资金安排后再付款",
  "evidence": [
    "bpm.collection_record",
    "bpm.payment_plan"
  ],
  "next_state": "awaiting_finance_review"
}
```

如果付款比例为 30%，回款比例为 40%，同一规则的结果就是 `pass`。如果回款记录缺失，则结果应为 `supplement`，要求 BPM 补充资料，不能把“查不到”当作“通过”。整个过程不需要 LLM 自行判断阈值；LLM 只负责从附件中抽取字段、解释结果和生成面向人的评审意见。

### 13.9 使用案例：经营分析 Journey

场景：6 月经营周期结束，BI 发布 `DataSnapshot`，系统自动生成集团经营分析报告。以下数字仅用于说明运行方式，正式运行时全部来自已登记的数据源。

#### 输入

```json
{
  "event": "REPORT_PERIOD_READY",
  "period": "2026-06",
  "report_type": "monthly_operating_review",
  "focus": ["集团整体", "BG达成", "现金流"],
  "page_budget": 12,
  "data_snapshot": "bi://snapshot/2026-06"
}
```

#### Journey 执行

1. `period_setup` 确认周期为 2026 年 6 月，并加载固定报告模板；用户把“现金流压力”设为本期重点。
2. `data_readiness` 从 BI、财务和项目系统生成统一快照，检查合同额、收入、净利润、现金流等字段是否齐全，并确认权威来源。
3. `metric_computation` 计算同比、预算达成率、红黄绿灯、预测值和 BG 排名。
4. `section_analysis` 先执行必选的 `enterprise_overview`、`bg_achievement`、`bu_achievement`、`overall_summary`；由于经营性现金流为负，触发 `enterprise_cash_flow`、`bg_cash_flow` 和 `advance_project_monitor`。
5. `report_planning` 在 12 页预算内分配页面：集团概览 2 页、BG/BU 达成 3 页、现金流 3 页、重点垫资项目 2 页、总结和改进建议 2 页。未触发的可选章节不占用页面。
6. `page_generation` 按页建立独立上下文，生成图表、结论和证据引用；每页只使用该页声明的指标和证据。
7. `review_and_publish` 由经营分析负责人审核后发布 HTML/PPT 版本，并保存本次快照、分析定义版本和页面计划。

#### 典型输出

```json
{
  "report_id": "RPT-2026-06-001",
  "triggered_sections": [
    "enterprise_overview",
    "bg_achievement",
    "bu_achievement",
    "enterprise_cash_flow",
    "bg_cash_flow",
    "advance_project_monitor",
    "overall_summary"
  ],
  "page_count": 12,
  "headline": "经营性现金流承压，区域平台和智慧能源是主要压力来源",
  "status": "waiting_for_human_review"
}
```

这个案例说明：经营分析 Journey 是“固定主干 + 条件扩展 + 页面预算”的报告生产流程。它规定报告怎么推进，但不把每一页的文字写死；页面内容由当期数据、触发器和证据共同决定。

### 13.10 使用案例：灵活专项分析 Journey

场景：管理层临时追问：“为什么 6 月经营性现金流为负？哪些 BG 的资金压力最大？是否由垫资项目造成？”这不是固定报告章节，而是一次新的 `AnalysisRequest`。

#### 输入

```json
{
  "event": "ANALYSIS_QUESTION_SUBMITTED",
  "question": "为什么6月经营性现金流为负？哪些BG压力最大？是否由垫资项目造成？",
  "period": "2026-06",
  "scope": "Enterprise",
  "output": "html",
  "audience": "经营管理层"
}
```

#### Journey 执行

1. `question_understanding` 将问题拆成三个可验证的问题：集团现金流原因、BG 压力排序、垫资项目贡献。
2. `plan_compilation` 检索并组合 `enterprise_cash_flow`、`bg_cash_flow`、`advance_project_monitor` 三个 `AnalysisDefinition`，分别绑定结构分析、正负向排名、累计分析、Top-N 排名和 BG 归因方法。
3. `evidence_analysis` 从财务快照获取经营性收付款，从 BG 明细获取分组织现金流，从项目台账获取垫资金额；权限 Guard 确认用户可以查看 BG 和项目级数据。
4. 如果发现项目台账没有“资金占用”字段，Journey 进入 `waiting_for_data`，只提出补数请求，不编造原因；字段补齐后从该阶段继续执行。
5. `interactive_drilldown` 先展示中间结果，例如“区域平台累计净现金流最低、垫资项目金额最高”，用户可以继续追问某个 BG 或项目。
6. `conclusion_confirmation` 将事实、计算结果和推断分开，等待用户确认是否把“垫资是主要原因”作为报告结论。
7. `output` 生成一份专项 HTML，也可以把确认后的结论发布为临时 PPT 页面。

#### 典型输出

```json
{
  "analysis_id": "ANL-2026-06-CASH-001",
  "plan": [
    "enterprise_cash_flow",
    "bg_cash_flow",
    "advance_project_monitor"
  ],
  "facts": [
    "经营性现金流为负",
    "区域平台累计净现金流最低",
    "前5大垫资项目集中在区域平台和智慧能源"
  ],
  "conclusion": "经营性现金流压力主要与高垫资项目和回款滞后有关，需优先检查区域平台项目回款和付款节奏",
  "evidence_required": true,
  "status": "answered"
}
```

这个案例说明：灵活专项分析 Journey 不增加新的固定报告模板，而是根据问题动态组合已有的 `AnalysisDefinition`、指标、方法和证据。它可以输出一次性答案，也可以在用户确认后沉淀为新的固定章节或新的分析定义。

## 十四 当前已生成资产

- `ontology/classes.json`：业务对象和运行对象；
- `ontology/relations.json`：对象关系；
- `ontology/metrics.json`：81 个指标和数据项；
- `ontology/analysis_methods.json`：31 个分析方法；
- `ontology/report_sections.json`：17 个报告章节；
- `ontology/analysis_definitions.json`：20 个分析定义；
- `ontology/journey_templates.json`：3 个 Journey；
- `knowledge/rules.json`：99 条合同评审候选规则，覆盖销售合同、采购合同、采购付款、借款、保函和费用审批六类评审； 详见 [合同评审规则目录](rule-catalog.md)；
- `eval/datasets/huasheng_contract_review_rule_cases.json`：合同评审规则测试案例。
