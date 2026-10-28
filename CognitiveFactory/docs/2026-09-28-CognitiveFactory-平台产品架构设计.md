# CognitiveFactory 平台产品架构设计

日期：2026-09-28  
状态：目标产品架构基线  
适用对象：产品、FDE、领域专家、知识工程师、本体工程师、测试工程师、平台研发与运行团队

## 1. 产品定位

`CognitiveFactory` 是一个以 Solution 为交付单元的 AI Native 解决方案工厂，用于快速生产、验证、发布和持续演进本体工程与知识工程方案。

它解决的不是“如何一次性建设完整企业本体”，而是：

> 如何围绕一个真实业务问题，构建最小且有证据支撑的语义模型、知识处理链、业务规则和 Journey，用可重复的数据集证明其有效，再发布成可运行或可复用的解决方案。

产品主要服务 FDE、领域专家和知识工程团队。企业本体是 Solution 持续交付后沉淀的资产，不是用户开始工作的入口。

核心生产闭环：

```text
业务问题
  -> 数据与资料
  -> 规则和语义发现
  -> 最小本体切片
  -> 知识工程 Pipeline
  -> Journey 与资源绑定
  -> Dataset / Test / Eval
  -> Runtime Release 或 Industry Solution Package
  -> 运行反馈
  -> 下一次 Solution 修订
```

## 2. 产品名称与系统边界

平台名称使用 `CognitiveFactory`，它同时包含面向用户的 Solution Workbench 和负责构建发布的 Factory Control Plane。

```text
CognitiveFactory Platform
├── Solution Workbench       面向 FDE 的方案生产体验
├── Asset Workbenches        本体、知识、规则、Journey、数据集与绑定编辑
├── Test & Eval              测试、仿真、回放和发布门禁
├── Factory Control Plane    validate / build / test / verify / release
└── Release Governance       版本、签名、环境、回退和方案分发

CognitiveRuntime             独立运行面
├── Context Engine
├── Journey Runtime
├── Policy / Guard Runtime
├── Execution Gateway
└── Event / Evidence / Trace
```

Factory 负责定义、构建、测试和发布，不直接承担生产环境中的 Agent Loop、Journey 长期调度或外部业务写操作。生产动作由 CognitiveRuntime 和 Execution Gateway 执行，执行结果通过 Event、Receipt、Evidence 和 Trace 回流 Factory。

现有仓库已经实现的 `validate -> build -> test/simulate -> verify -> release` 是 Factory 内核，应继续保留并扩展，而不是被页面工作流替代。

## 3. 设计原则

### 3.1 Solution 是产品根对象

用户进入平台后先选择或创建 Solution，再围绕 Solution 建设本体、知识、规则、Journey、数据集和运行绑定。平台不要求用户先进入全局本体库寻找入口。

### 3.2 从业务问题纵向做通

每个 Solution 必须有明确业务问题、跟踪对象、业务结果和验收指标。第一版只建设完成该闭环所需的最小语义切片。

### 3.3 资产可复用，但交付结果必须可验证

本体定义、规则、Pipeline、Journey、Mapping 和测试用例都可以复用。复用不等于自动可信；进入新 Solution 后仍需通过适用性检查和该 Solution 的测试门禁。

### 3.4 证据贯穿发现、定义和运行

候选对象、关系、规则和判断必须指向来源。生产结果必须能够回到原始记录、文档位置、API 回执或人工决定。

### 3.5 AI 生成候选，确定性系统控制发布与执行

AI 可以发现术语、生成候选规则、推荐 Mapping、补充测试样本和解释失败。Schema 校验、权限、Policy、风险 Guard、幂等、发布门禁和外部执行不能由模型自行绕过。

### 3.6 定义与实例分离

Factory 管理版本化定义和测试资产。Runtime 管理事实、JourneyInstance、事件、回执和证据。运行实例不得写回发布定义。

### 3.7 一个定义只有一个所有者

每个本体定义、规则、Journey 和 Mapping 都有明确 owning Domain。跨领域只能引用已发布契约，不能复制后各自修改。

### 3.8 发布物不可变

任何内容变化都产生新版本和新摘要。运行环境只能加载经过验证的不可变发布物。

## 4. 产品对象模型

### 4.1 核心聚合

```text
Tenant
└── Solution
    ├── Workspace Revision
    ├── Problem Definition
    ├── Source & Dataset
    ├── Ontology Slice
    ├── Knowledge Pipeline
    ├── Logic & Policy
    ├── Journey Definition
    ├── Function / Action Binding
    ├── Test Suite & Eval
    ├── Build & Verification
    └── Release
```

### 4.2 Solution

Solution 表示一个可以独立说明价值、验证质量、部署运行和复用分发的完整业务方案。

最小字段：

```yaml
solution:
  id: sales.opportunity-growth
  name: 销售机会增长
  industry: automotive-retail
  problem_ref: problem.opportunity-stagnation
  owner_team: sales-intelligence-fde
  lifecycle: draft
  current_revision: 0.3.0
  target_release: runtime_and_industry_package
  success_metrics:
    - stalled_opportunity_recall
    - valid_followup_rate
```

Solution 必须回答：

1. 解决哪个业务问题。
2. 服务谁，持续跟踪哪个业务对象。
3. 依赖哪些来源、事实和证据。
4. 如何判断、行动和推进 Journey。
5. 用哪些数据集和指标验证。
6. 发布给哪个运行环境或行业方案库。

### 4.3 Workspace Revision

Workspace 是某个 Solution 版本的建设空间，承载草稿、实验、协作、评审和待发布变更。

```text
Solution: 销售机会增长
├── Release 1.0.0
├── Release 1.1.0
└── Workspace Revision: 1.2.0-draft
```

Workspace 不是 Tenant 安全边界，不是 Domain 边界，也不是 Journey 运行容器。普通单人交付默认只有一个 Workspace；出现并行试验或多人协作时再创建分支 Workspace。

### 4.4 Problem Definition

业务问题定义是所有后续资产的入口：

```text
业务现状
目标结果
服务对象 subject
跟踪对象 tracked object
当前决策或行动缺口
权威数据来源
业务限制与风险
成功指标
非目标
```

没有 Problem Definition 的对象、规则或 Pipeline 不能直接进入 Solution active scope。

### 4.5 Solution Asset

所有构建资产使用统一引用和生命周期：

```text
candidate -> experimental -> active -> deprecated
```

资产种类包括：

- 九个本体基础原语：Object、Property、Relation、Event、Function、Logic、Policy、Action、Evidence。
- 组合模型：JourneyDefinition。
- 知识资产：DocumentSource、KnowledgeUnit、Glossary、KnowledgePipeline。
- 接入资产：SourceMapping、ResourceBinding、CredentialReference。
- 验证资产：Dataset、TestCase、EvalProfile、Baseline。
- 发布资产：DomainRelease、ReasoningPackage、RuntimeRelease、IndustrySolutionPackage。

元模型细节以 [`AI Native 元模型与原语规范 v1`](../../ontology/AI_NATIVE_METAMODEL_V1.md) 为准。

## 5. 产品总体架构

```mermaid
flowchart TB
    U[FDE / 领域专家 / 知识工程师] --> W[Solution Workbench]

    subgraph BUILD[方案构建]
      P[业务目标与范围]
      S[数据与资料]
      O[本体切片]
      K[知识 Pipeline]
      L[Logic / Policy]
      J[Journey]
      B[Function / Action Binding]
    end

    subgraph VERIFY[验证与发布]
      D[Dataset Registry]
      T[Test / Replay / Simulation]
      E[Eval & Verification]
      C[Compiler / Builder]
      R[Release Registry]
    end

    subgraph OUTPUT[发布物]
      RP[RuntimeRelease]
      IP[IndustrySolutionPackage]
    end

    subgraph RUN[运行面]
      CR[CognitiveRuntime]
      JR[Journey Runtime]
      EG[Execution Gateway]
      TE[Trace / Event / Evidence]
    end

    W --> P --> S --> O
    O --> K
    O --> L
    O --> J
    J --> B
    K --> D
    L --> D
    J --> D
    B --> D
    D --> T --> E --> C --> R
    R --> RP --> CR
    R --> IP
    CR --> JR --> EG --> TE
    TE --> W
```

## 6. Solution 八阶段生产流程

平台页面和状态机采用八个阶段，而不是把技术模块平铺成菜单。

### 6.1 业务目标

产出：

- Problem Definition。
- subject 与 tracked object 候选。
- 成功指标、风险和非目标。
- Solution scope。

完成条件：业务负责人确认目标，至少有一个可测指标，范围不依赖全量企业本体。

### 6.2 数据与资料

产出：

- Source Registry。
- 样本文档与结构化数据。
- 字段画像、来源权威性和敏感级别。
- 初始 SourceDataset。

完成条件：关键判断所需来源已登记，缺失来源明确标记为 blocked 或 unknown。

### 6.3 本体工程

产出：

- 最小 Ontology Slice。
- Object identity、Property、Relation、Event 和 Evidence 类型。
- Function、Logic、Policy 和 Action 契约。
- SourceMapping 与定义来源。

完成条件：所有 active 定义均被 Problem、Journey、规则、测试或输出消费，并通过引用和兼容性校验。

### 6.4 知识工程

产出：

- 文档解析、切分、抽取、归一和映射 Pipeline。
- KnowledgeUnit、术语、引用位置和版本。
- 规则候选和冲突候选。
- 可重放的中间产物摘要。

完成条件：Pipeline 能在固定输入上稳定重放，关键产物具有来源和内容摘要。

### 6.5 Journey 与资源绑定

产出：

- JourneyDefinition 十一类契约。
- 状态、事件、证据、允许 Action 和 Guard。
- Function / Action 到 MCP、API 或内部系统的 ResourceBinding。
- 风险等级和审批要求。

完成条件：至少一条端到端路径可在沙箱中运行；未绑定资源被明确标记，不用假数据伪装已接通。

### 6.6 Dataset、Test 与 Eval

产出：

- 受版本治理的数据集。
- Contract、Mapping、Logic、Policy、Journey、Action 和 Replay 测试。
- 指标、分母、基线和失败分析。

完成条件：必需测试通过，指标达到 Solution 定义的门槛，测试数据无 Gold 泄漏。

### 6.7 Build 与发布

执行：

```text
validate -> build -> test/simulate -> verify -> release
```

产出不可变 artifact、摘要、依赖锁、验证报告和发布记录。门禁失败不能改变任何环境的 active release。

### 6.8 运行反馈

收集：

- Journey 等待、阻塞和终态结果。
- Logic 和 Policy 裁决分布。
- ActionProposal、GuardDecision、Receipt 和 OutcomeEvent。
- unknown、缺失 Evidence、失败 Mapping 和资源故障。
- 用户修正、人工审批和业务结果。

运行反馈只能生成候选变更或新 Dataset 样本，不能直接改写 active 定义。

## 7. 本体工程工作台

本体页面服务当前 Solution 的最小语义切片，同时允许引用企业已发布资产。

```text
当前 Solution Scope
├── 本次新增定义
├── 引用的企业定义
├── 待修改定义 Proposal
├── 来源与 Evidence
└── 影响分析
```

编辑区按业务任务组织：

```text
对象与身份
关系与事件
判断与策略
查询与行动
证据类型
```

Property 在所属 Object、Relation 或 Event 中维护，不单独占顶级菜单。

平台必须提示每个定义：

- 被哪个业务目标和 Journey 使用。
- 来源是什么。
- 当前成熟度和发布版本。
- 引用了哪些其他定义。
- 修改会影响哪些 Solution、Journey、Mapping 和测试。

## 8. 知识工程工作台

知识工程负责把非结构化和半结构化资料加工成有来源、可检索、可推理的知识资产。

```text
Source
  -> Parse
  -> Normalize
  -> Segment
  -> Extract candidate facts / terms / rules
  -> Map to ontology
  -> Validate evidence
  -> Review
  -> Publish KnowledgeRelease
```

工作台需要展示：

- 输入来源和解析状态。
- Pipeline 各阶段的输入、输出和失败样本。
- KnowledgeUnit 到原文位置的引用。
- 候选事实、术语和规则的审核队列。
- 本体 Mapping 覆盖率和冲突。
- KnowledgeRelease 与 SolutionVersion 的绑定。

Pipeline 是知识生产机制，不是业务 Journey。Journey 推进业务对象生命周期，Pipeline 加工知识资产，两者不能混用一个流程模型。

## 9. 规则发现与治理

规则发现是产品的一等流程，不等于自动生成表达式。

```mermaid
flowchart LR
    A[业务文档] --> C[候选规则]
    B[数据与运行轨迹] --> C
    C --> E[来源和适用边界]
    E --> X[正例 / 反例 / unknown]
    X --> M{实现形态}
    M -->|稳定| D[Deterministic Logic]
    M -->|需判断| R[Reasoning Logic]
    D --> T[测试与冲突分析]
    R --> T
    T --> V[专家评审]
    V --> P[发布]
```

候选规则至少包含：

```text
判断意图
适用对象与范围
输入事实
输出结论
正向条件
禁止条件
边界与反例
unknown 处理
冲突策略
来源 Evidence
确定性程度
测试覆盖
```

规则状态：

```text
discovered -> evidenced -> testable -> reviewed -> active
```

AI 可执行 discovered 到 testable 的辅助工作。reviewed 和 active 必须经过发布权限和门禁。

## 10. Dataset 体系

Dataset 是 Solution 的一等资产，必须具备稳定身份、不可变 revision、来源、内容摘要和使用目的。

### 10.1 数据集类型

| 类型 | 目的 |
|---|---|
| `SourceDataset` | 保存开发与分析使用的原始或脱敏来源样本 |
| `ExtractionDataset` | 验证术语、对象、属性、关系、事件和证据抽取 |
| `MappingDataset` | 验证来源字段和本体定义之间的映射 |
| `RuleDataset` | 验证 Logic、Policy、边界和冲突 |
| `JourneyDataset` | 验证事件、状态转换、等待、超时和完成 |
| `ActionDataset` | 验证参数、Guard、幂等、回执和 OutcomeEvent |
| `GoldenDataset` | 封存的正式发布评测集 |
| `RegressionDataset` | 防止已修复问题再次出现 |
| `ShadowDataset` | 对运行流量脱敏采样，不参与当前发布评分 |

### 10.2 数据集治理

每个 Dataset revision 至少记录：

```text
dataset_id / revision / kind / lifecycle
source_refs / consent / sensitivity / redaction
schema_ref / split / case_count
content_digest / parent_revision
created_by / reviewed_by / sealed_at
allowed_purposes
```

GoldenDataset 与运行时知识必须隔离，避免答案泄漏。行业方案包只能携带脱敏、合成或明确授权分发的数据集。

## 11. 测试与 Eval 架构

### 11.1 测试金字塔

```text
Solution Outcome Eval
Journey Replay / End-to-End
Action / Policy / Logic Tests
Mapping / Evidence Tests
Schema / Contract Tests
```

### 11.2 测试类型

| 类型 | 验证内容 |
|---|---|
| Contract | Schema、引用、版本、跨域契约、必填项 |
| Mapping | 来源字段到事实、事件和 Evidence 的映射 |
| Logic | 正例、反例、unknown、边界、冲突和解释 |
| Policy | 授权、范围、拒绝优先、越权和审批 |
| Journey | 激活、转换、等待、超时、幂等、完成和异常 |
| Context | 最小披露、敏感字段、预算和条件选择 |
| Action | Guard、参数绑定、幂等、回执、失败和补偿 |
| Replay | 固定输入和固定版本的可重放性 |
| Regression | 已修复案例和历史基线 |
| Outcome | 真实业务目标是否改善 |

### 11.3 指标原则

报告必须显示明确分母，不使用单一“准确率”掩盖问题。至少分开：

```text
候选召回
适用性判断
事实与 Evidence 绑定
Logic 裁决
Policy 拒绝与放行
Journey 转换
Action 执行
最终业务结果
```

模型指标、系统指标和业务指标分别呈现。

### 11.4 发布门禁

发布资格由 Solution 的 ReleasePolicy 决定：

```text
Schema valid
& required tests passed
& metric thresholds met
& no unresolved critical risk
& dependencies locked
& evidence coverage met
& reviewer approvals complete
```

门禁报告绑定 artifact digest、Dataset revision、代码版本、模型版本和报告摘要。

## 12. Journey 设计与运行边界

JourneyDefinition 是 Solution 内的长期业务生命周期模型，至少覆盖身份、目标、激活、生命周期、上下文、决策、行动、Guard、完成、记忆和评测发布十一类契约。

Factory 负责：

- JourneyDefinition 编辑和校验。
- 状态机完整性、事件引用和证据要求检查。
- Dataset 回放、超时仿真和发布编译。
- 固定定义与依赖版本。

Runtime 负责：

- JourneyInstance 持久化。
- 事件唤醒、等待、重试和长期调度。
- Context 投影和 DecisionRecord。
- ActionProposal、GuardDecision、ExecutionPlan 和 Receipt。
- OutcomeEvent、MemoryWrite 和运行 Trace。

Factory 页面可以查看运行反馈，但不能直接修改运行实例以制造测试通过。

## 13. 企业资源和 Execution Gateway

Solution 通过 ResourceBinding 使用 MCP、REST API、RPC、消息队列、数据库查询和内部服务。

```text
Journey / Logic
      ↓
Function 或 Action 语义契约
      ↓
ResourceBinding
      ↓
Execution Gateway
      ↓
MCP / API / Internal Service
```

Factory 管理：

- Resource 元数据和非敏感接口定义。
- Function / Action Binding 草稿。
- 输入输出 Mapping。
- 沙箱连通性和契约测试。
- 风险等级、允许环境和发布状态。

Runtime/Gateway 管理：

- 生产凭据和服务身份。
- 请求鉴权、限流、熔断、重试和幂等。
- 生产请求与原始 Receipt。
- 敏感字段处理和执行审计。

凭据不进入 Solution artifact 或行业方案包，只保存 `credential_ref`。

## 14. 权限与风险治理

### 14.1 权限分层

```text
Keycloak
  身份、用户组、角色和 JWT

CognitiveFactory
  Workspace、资产、评审和发布权限

Cognitive Policy
  对象、字段、事实行、Function 和 Action 权限

Execution Gateway
  技术资源、凭据和生产执行权限
```

### 14.2 操作风险

Function 和 Action 使用统一风险属性：

```text
effect: read / create / update / delete / execute
scope: single / bounded / bulk / global
reversibility: reversible / compensatable / irreversible
data_classification: public / internal / confidential / restricted
external_impact: none / communication / financial / legal / security
risk_level: low / medium / high / critical
```

统一风险等级与默认控制：

| 等级 | 典型操作 | 默认控制 |
|---|---|---|
| `low` | 纯计算、读取公开数据 | 鉴权后自动执行 |
| `medium` | 查询内部敏感数据、单条可撤销写入 | 权限、对象范围、审计、限流和幂等 |
| `high` | 批量写入、外部通知、审批状态变化 | 明确 Guard，通常需要人工确认 |
| `critical` | 付款、删除、权限变更、法律承诺 | 双人审批或仅允许人工执行 |

风险等级同时适用于语义层的 Function / Action 和技术层的 ResourceBinding；最终控制取两者中更严格的一方。未声明风险、副作用或数据范围的 Binding 不能发布到生产，只能进入沙箱。AI 可以提出高风险 ActionProposal，不能批准自己的提案。

## 15. 双重发布模型

### 15.1 RuntimeRelease

面向某个 Tenant 和环境的可运行发布物：

```text
RuntimeRelease
├── SolutionVersion
├── locked DomainRelease
├── JourneyDefinition versions
├── KnowledgeRelease
├── Logic / Policy snapshot
├── SourceMapping
├── ResourceBinding references
├── Model / Function versions
├── VerificationReport
└── rollback reference
```

不包含在线事实、JourneyInstance、生产凭据或未封存 Gold。

### 15.2 IndustrySolutionPackage

面向行业复用和交付的模板方案：

```text
IndustrySolutionPackage
├── Problem Pattern
├── Ontology Slice
├── Knowledge Pipeline
├── Logic / Policy
├── Journey Template
├── Mapping Template
├── Function / Action Contract
├── ResourceBinding Template
├── Test Suite
├── Redacted / Synthetic Dataset
├── Eval Baseline
├── Deployment Manifest
└── Compatibility & Migration Notes
```

行业方案包不能携带客户真实数据、身份分配、生产地址、凭据、运行实例或客户私有 Evidence。

### 15.3 客户实例化

```text
IndustrySolutionPackage
  -> 创建客户 Solution
  -> 选择适用模块
  -> 映射客户对象和字段
  -> 绑定客户数据源和工具
  -> 使用客户 Dataset 重新验证
  -> 发布 RuntimeRelease
```

行业基线测试通过不代表客户实例自动可发布。

## 16. 运行反馈闭环

Runtime 反馈按事实性质进入不同队列：

| 反馈 | 进入位置 |
|---|---|
| 来源字段缺失或漂移 | Mapping 修订候选 |
| 新术语或对象类型 | Ontology candidate |
| Logic 误判或边界案例 | RegressionDataset + Logic proposal |
| Policy 误拒绝或误放行 | Policy review，严重问题立即阻断 |
| Journey blocked / timeout | Journey 设计改进候选 |
| Action 执行失败 | Binding 或 Gateway 问题 |
| 用户修正 | Evidence-backed review item |
| 新业务结果 | Outcome Eval 数据 |

反馈闭环：

```text
Runtime Signal
  -> 分类与去重
  -> 关联原始 Trace / Evidence
  -> 生成 Change Proposal 或 Dataset Case
  -> Workspace 评审和修改
  -> 回归测试
  -> 新 SolutionVersion
```

## 17. 产品信息架构

### 17.1 一级导航

```text
工作台
解决方案
行业方案库
运行反馈
平台设置
```

### 17.2 工作台首页

首页围绕交付状态，不展示无上下文的资产总量：

```text
我的 Solution
待办与阻塞
本周测试与 Eval
待审核候选规则
待发布版本
运行反馈待处理
最近 RuntimeRelease
```

核心指标：

- 活跃 Solution 和当前阶段。
- 阻塞项及责任人。
- 数据和 Evidence 覆盖。
- 必需测试通过率。
- Eval 相对基线变化。
- 高风险未决项。
- 本周发布与回退。
- 运行反馈闭环时间。

### 17.3 Solution 内导航

```text
01 目标
02 数据与资料
03 本体工程
04 知识工程
05 Journey 与绑定
06 Dataset 与 Eval
07 Build 与发布
08 运行反馈
```

每个阶段统一显示：完成条件、当前资产、阻塞项、负责人、变更和下一步。

### 17.4 企业资产视图

企业本体、规则、Journey 和知识资产提供全局只读检索与影响分析。修改必须从某个 Solution Workspace 发起 Proposal，避免脱离交付目标直接修改正式资产。

## 18. 生命周期与状态机

### 18.1 Solution 生命周期

```text
draft
  -> building
  -> validating
  -> release_ready
  -> released
  -> monitoring
  -> revising
  -> retired
```

`blocked` 作为阶段状态和原因，不作为吞掉业务生命周期的万能终态。

### 18.2 Build 生命周期

```text
queued -> validating -> building -> testing -> verifying
       -> passed -> released
       -> failed
```

失败 Build 不改变当前 active release。

### 18.3 Release 生命周期

```text
candidate -> approved -> active -> superseded -> rolled_back / retired
```

active 是环境维度状态；同一 artifact 可以在 staging active、在 production 仍是 approved。

## 19. 控制面服务划分

目标服务边界按职责划分，首期可以保持模块化单体部署：

| 模块 | 职责 |
|---|---|
| Solution Registry | Solution、Workspace、阶段、负责人和依赖 |
| Asset Registry | 本体、知识、规则、Journey 和 Binding 草稿 |
| Source & Dataset Registry | 来源、Dataset revision、摘要、权限和用途 |
| Discovery Service | 术语、对象、关系和规则候选生成 |
| Compiler | 将 Solution source 编译为确定性 artifact |
| Test Runner | Contract、Replay、Regression、Simulation |
| Eval Service | 指标、基线、对比、错误切片和报告 |
| Verification Service | 发布门禁、审批和依赖锁定 |
| Release Registry | RuntimeRelease、行业包、环境和回退 |
| Feedback Ingest | 接收脱敏 Trace、Event、Evidence 和修正 |

只有当扩缩容、网络隔离、团队所有权或安全边界明确要求时再拆成独立服务。

## 20. 存储架构

```text
Metadata Store
  Solution、Workspace、定义索引、版本、引用、状态和审批

Artifact Store
  Source snapshot、Dataset content、Build artifact、报告和行业包

Git / Declarative Source
  可审查的本体、Journey、规则、Pipeline 和 Mapping 定义

Runtime Stores
  Object facts、Events、JourneyInstances、Receipts、Evidence 和 Trace

Projection Stores
  Search、Graph、Vector、Dashboard 和缓存
```

关键规则：

- Metadata 与大文件分开存储。
- sealed Dataset 和发布 artifact 使用内容摘要防止静默修改。
- Factory 只保存测试和构建所需的受控样本，不复制企业全量业务数据。
- Runtime 数据通过引用或脱敏样本回流，不把生产数据库变成 Factory 的内嵌表。
- Projection 可删除和重建，不是权威来源。

## 21. 核心产品契约

平台模块之间只通过版本化契约连接：

```text
SolutionManifest
OntologyBundle
KnowledgePipelineSpec
JourneyDefinition
ResourceBindingManifest
DatasetManifest
TestSuiteManifest
VerificationReport
ReasoningPackage
RuntimeReleaseManifest
IndustrySolutionManifest
RuntimeFeedbackEnvelope
```

每个契约必须包含 `schema_version`、稳定 ID、revision、内容摘要和来源引用。消费者遇到未知 schema version 必须拒绝加载或显式迁移。

## 22. 产品非目标

CognitiveFactory 不承担：

- 一次性建立完整企业本体。
- 替代 CRM、ERP、OA 和数据仓库成为所有数据的权威系统。
- 让 AI 自动发布未经审核的本体、规则或 Policy。
- 在 Factory 进程内运行生产 Agent Loop 和长期 Journey。
- 保存生产凭据或向行业方案包写入客户数据。
- 用一个总分替代分层测试和业务验收。
- 将每种业务名词提升为新的平台元模型。
- 为尚未出现的复用需求提前增加 Procedure、Capability 或 Orchestration 抽象。

## 23. 当前实现与目标差距

当前仓库已经具备：

- Industry Pack 加载与校验。
- `validate -> build -> test/simulate -> verify -> release` 流水线。
- Dataset 注册、版本和摘要。
- Context Engine / ReasoningPackage 构建。
- PCA 和汽车零售样例及相关 Eval 资产。

目标产品仍需补齐：

- Solution Registry 和 Workspace Revision。
- Problem Definition 与八阶段工作台。
- 九原语的统一 Asset Registry。
- Control / Data / Execution 三平面之间的版本化 Envelope。
- Source Contract、身份解析、事实时间和冲突治理。
- 知识 Pipeline 可视化与来源审核。
- 规则发现、反例和冲突治理。
- JourneyDefinition v1 编辑、验证和编译。
- ResourceBinding 和风险审核。
- 分层 Test Suite 与统一 Eval 报告。
- 可恢复 Job、模型/推理配置版本和环境晋级。
- 双重发布和行业方案实例化。
- RuntimeFeedbackEnvelope、运行 SLO、Incident 和修订闭环。
- 隐私保留、数据泄漏扫描、ReviewTask 和契约兼容矩阵。

## 24. 分阶段落地

### Phase 1：Solution 壳与现有 Factory 接通

- 建立 Solution、Problem、Workspace Revision 和阶段状态。
- 把现有行业包挂到 Solution 下。
- 复用已有 Dataset、Build、Test、Verify 和 Release。
- 首页改为 Solution 工作台。

验收：一个现有 PCA 或汽车零售包可以从 Solution 页面完成构建、测试和 staging 发布。

### Phase 2：本体、知识和规则生产

- 接入九原语 Asset Registry。
- 支持最小 Ontology Slice 和企业资产引用。
- 增加 Knowledge Pipeline、候选规则和 Evidence 审核。
- 建立 Mapping、Logic 和 Policy 测试。

验收：从一组业务资料生成候选定义和规则，经过审核与测试形成新的 DomainRelease。

### Phase 3：Journey 与资源绑定

- 实现 JourneyDefinition v1。
- 引入 Function / Action Binding 和沙箱测试。
- 加入风险、审批、幂等和 Receipt Mapping 校验。
- 与 CognitiveRuntime 建立版本化接口。

验收：一个 Solution 能在沙箱中完成 Event 到 Journey、ActionProposal、Guard、Receipt 和 OutcomeEvent 的闭环回放。

### Phase 4：行业方案与运行反馈

- 发布 IndustrySolutionPackage。
- 支持客户实例化、Mapping 差异和重新评测。
- 接收 RuntimeFeedbackEnvelope。
- 生成 RegressionDataset 和 Change Proposal。

验收：同一行业方案可在第二个客户环境完成配置、评测和 RuntimeRelease，且不携带第一个客户的数据和凭据。

## 25. 产品成功指标

平台是否成功不以定义数量衡量，而以交付效率和运行质量衡量：

| 维度 | 指标 |
|---|---|
| 交付效率 | 从 Problem 到首个可评测 Solution 的时间 |
| 复用效率 | 新客户直接复用且无需修改的资产比例 |
| 数据质量 | 有权威来源和 Evidence 支撑的 active 定义比例 |
| 测试质量 | 必需测试覆盖、边界案例覆盖和回归通过率 |
| 发布质量 | 发布失败率、回退率和回放一致性 |
| 运行质量 | unknown、blocked、Action 错误和证据缺失比例 |
| 治理质量 | 高风险误放行、越权和未审发布数量，目标为零 |
| 学习效率 | 运行反馈到验证修复版本的中位时间 |
| 业务效果 | 每个 Solution 自己声明的业务结果指标 |

## 26. 最终架构判断

CognitiveFactory 的核心不是一个本体编辑器，也不是一个 Agent 编排器。它是将业务问题编译为可验证解决方案的工程系统：

```text
业务问题
  + 最小本体
  + 知识 Pipeline
  + 规则与 Policy
  + Journey
  + Function / Action Binding
  + Dataset / Test / Eval
  = Solution

Solution
  -> RuntimeRelease
  -> IndustrySolutionPackage
```

本体提供稳定业务语言，知识工程提供有来源的内容，Journey 提供长期业务生命周期，Dataset 和 Eval 提供可验证性，Factory 提供确定性构建与发布，Runtime 负责受治理执行。所有新增功能都应能够落入这条生产链；不能落入的概念不应进入平台核心。

## 27. 复审结论与补充约束

对本方案按产品闭环、数据可信、运行安全、交付运营和现有代码落地性复审后，主链路成立，但以下约束必须补进实施基线。它们是平台工程契约，不是新的业务原语。

### 27.1 三平面必须明确分开

原方案已经区分 Factory 和 Runtime，但实施时还需要把数据平面单独列出：

```text
Control Plane
  Solution、Asset、Dataset、Build、Eval、Verification、Release、权限和审计

Data Plane
  Source、ObjectFact、RelationFact、Event、Evidence、Knowledge 和数据投影

Execution Plane
  Context、JourneyInstance、Decision、Guard、Action、Gateway 和 Trace
```

三平面的基本规则：

- Control Plane 发布不可变定义，不能直接写入生产事实。
- Data Plane 保存来源事实和证据，不能因为模型输出而静默覆盖权威来源。
- Execution Plane 使用已发布定义推进实例，不能直接修改定义或测试 Gold。
- 平面之间通过版本化 Envelope 和引用连接，不能共享可变内存对象。

这是部署、权限、备份、扩缩容和事故隔离的基础。首期可以模块化单体部署，但代码和数据接口仍按三平面分层。

### 27.2 Solution 包、客户实例和运行发布必须分开

行业方案、客户化 Solution 和实际环境发布是三个不同对象：

```text
IndustrySolutionPackage
  -> CustomerSolutionInstance
  -> RuntimeRelease
  -> Environment Deployment
```

`IndustrySolutionPackage` 提供模板、默认定义、脱敏数据集和测试基线；`CustomerSolutionInstance` 保存客户映射、覆盖配置、客户测试结果和本地审批；`RuntimeRelease` 固定某个环境实际加载的所有版本。

客户覆盖必须显式记录：

```text
base_asset_ref
override_kind: mapping | threshold | policy_scope | binding | terminology
override_value
reason
approved_by
compatible_versions
```

不能通过复制整包形成隐性分叉。覆盖项应能在新行业包版本到来时做三方合并和冲突报告。

Solution 对企业公共资产只有两种关系：

```text
consume：引用已发布 DomainRelease 的定义
propose：从当前交付中提交对 owning Domain 的变更提案
```

Solution 不能成为 `Customer`、`Contract` 或公共 Policy 的第二个长期所有者。这样才能避免同一个业务概念在多个 Solution 中出现不可合并的副本。

### 27.3 数据接入需要完整的 Source Contract

“数据与资料”阶段不能只登记文件或 API 名称，还必须记录来源运行契约：

```text
source_id / owner / authority
protocol / connector_version
sync_mode: snapshot | batch | CDC | pull | event
schedule / watermark / freshness_sla
schema_ref / schema_version
identity_keys / deletion_signal
data_classification / residency
failure_policy / retry_policy
```

平台需要识别并进入待办：

- Schema drift：字段删除、类型变化、枚举变化。
- Freshness breach：来源超过时效目标。
- Duplicate identity：不同来源无法确定是否为同一对象。
- Conflicting facts：多个权威级别相同但值冲突。
- Deletion request：来源删除或主体撤回授权。
- Mapping coverage gap：关键字段没有可靠映射。

没有 Source Contract 的数据只能进入探索或沙箱，不能支撑 production release。

### 27.4 身份、时间和冲突是事实层的必需能力

跨 CRM、ERP 和其他系统时，Object 统一身份不能依赖一个来源主键。需要把以下结果作为可审计资产：

```text
IdentityCandidate
  source_ref / local_id / canonical_object_ref
  match_method / confidence / reviewer / evidence_refs

FactConflict
  object_ref / property_ref / values
  source_authority / observed_at / valid_time
  resolution / resolver / evidence_refs
```

所有业务事实至少区分：

- `valid_time`：事实在业务世界中成立的时间。
- `observed_at`：系统观察到事实的时间。
- `recorded_at`：事实进入 Cognitive 的时间。

Logic、Journey 和 Eval 必须明确使用哪一种时间，不能把“最近同步时间”当成“业务发生时间”。

### 27.5 知识 Pipeline 需要可恢复的作业模型

Pipeline、Build、Test、Eval、Index 和发布都可能长时间运行，不能只用同步请求表示。统一 Job 契约至少包含：

```text
job_id / job_kind / solution_revision
input_refs / output_refs
status: queued | running | paused | succeeded | failed | cancelled
attempt / idempotency_key
started_at / finished_at
worker_version / error_code
resume_cursor / logs_ref
```

作业要求：

- 可重试且不会重复写入发布物。
- 可暂停、取消和从检查点恢复。
- 失败原因可分类并指向具体输入样本。
- 大规模任务使用队列和限流，不能阻塞 Web 请求。
- 产物写入临时区，完成校验后原子提升为可引用版本。

### 27.6 模型、Prompt 和推理配置也要版本化

原方案锁定了模型版本，但还遗漏了实际影响输出的完整推理配置。`InferenceProfile` 作为平台技术契约管理：

```text
provider / model / model_revision
system_prompt_ref / tool_policy_ref
temperature / max_tokens / timeout
embedding_model / reranker_model
fallback_chain
data_residency / allowed_data_classification
cost_budget / rate_limit
```

它不属于本体原语，也不应让模型配置散落在 Journey 或 Action 中。每次 Eval、Build 和 Runtime Decision 都要记录 `InferenceProfile` 摘要，支持同输入回放和供应商切换。

### 27.7 发布需要环境晋级、灰度和回滚策略

`approved` 和 `active` 还不够，Release Registry 必须记录环境晋级：

```text
dev -> sandbox -> staging -> canary -> production
```

每次晋级必须绑定：

- artifact digest 和依赖锁。
- 目标 Tenant、环境和数据范围。
- 验证报告与审批记录。
- 灰度比例、观察窗口和自动停止条件。
- 上一个可回退版本。
- 迁移和回滚脚本版本。

需要区分：

- **Artifact rollback**：回到旧的定义和运行包。
- **Data migration rollback**：回滚事实或索引迁移，可能不可逆。
- **External action compensation**：补偿已经发生的外部动作，不能假设回滚包会撤销它。

生产发布默认先 shadow/canary，再扩大流量；高风险 Action 的发布必须有人工观察窗口。

### 27.8 运行观测和事故处理是一等闭环

RuntimeFeedback 不只用于生成新规则，还需要支撑运营人员判断系统是否健康。至少采集：

```text
availability / latency / queue_delay
source_freshness / mapping_error
context_size / model_latency / model_cost
decision_unknown / guard_deny / human_escalation
action_failure / receipt_timeout / duplicate_suppression
journey_waiting_age / blocked_age / completion_rate
```

每个 Solution 必须有最小 SLO：来源新鲜度、上下文响应时间、Journey 唤醒延迟、Action 回执时限和高风险拒绝正确性。

运行故障进入 Incident，而不是直接生成规则：

```text
Incident
  -> scope / severity / tenant impact
  -> mitigation / owner / timeline
  -> root cause
  -> regression case 或 platform fix
  -> close with evidence
```

### 27.9 隐私、保留和数据主体请求必须进入设计

Dataset、Evidence、Trace 和运行反馈可能包含客户敏感数据。每个数据对象需要：

```text
classification
purpose
retention_until
residency
access_policy
redaction_policy
deletion_policy
legal_hold
```

至少支持：

- 生产数据与 Eval/行业包隔离。
- 日志和 Trace 的字段级脱敏。
- 删除、导出和撤回授权后的级联处理。
- Region/tenant 数据驻留限制。
- Secrets 只保存引用，不能进入 artifact、Dataset Gold 或模型上下文。

行业包发布前必须执行数据泄漏扫描，不能只依赖人工确认。

### 27.10 FDE 协作和审核需要任务化

“reviewer approvals complete”不足以指导产品实现。评审需要变成可分派、可追踪的 ReviewTask：

```text
review_task_id / asset_ref / change_set_ref
review_kind: semantic | evidence | policy | security | release
assignee / required_role / due_at
decision: pending | approved | rejected | request_changes
comments / evidence_refs / decided_at
```

页面必须支持：版本 Diff、影响范围、证据抽屉、反例样本、待办责任人和重新评审。评审记录归入发布审计，不能只保留页面操作日志。

### 27.11 契约演进需要兼容矩阵和迁移适配器

`schema_version` 只标记版本，还需要定义兼容策略：

```text
compatible: additive / backward_compatible / breaking
migration_adapter_ref
consumer_min_version
consumer_max_version
deprecation_at / removal_at
```

Schema、Dataset、ReasoningPackage、Runtime API、ResourceBinding 和 IndustryPackage 都要有兼容矩阵。旧运行实例继续运行时，必须锁定旧定义，不允许因为新版本发布而隐式改变其状态语义。

### 27.12 成本和配额必须可归因

AI 推理、文档解析、向量索引和外部工具调用都可能产生持续成本。Solution 需要声明预算，运行时按 Tenant、Solution、Journey 和 Action 归因：

```text
token_usage / model_cost
document_processing_cost
storage_cost
gateway_call_count / gateway_cost
monthly_budget / per_run_budget
```

超预算应进入降级或人工队列，不能静默关闭证据、权限和审计以节省成本。

### 27.13 事件摄取需要去重、顺序和死信

多 CRM、ERP 和消息系统同时接入时，事件通常会重复、延迟或乱序。Event Runtime 需要显式的摄取契约：

```text
inbox_id / source_event_id / source_sequence
occurred_at / received_at
partition_key / watermark
deduplication_key
schema_version / source_cursor
```

平台至少需要：

- Inbox 去重，保证重复回放不会重复推进 Journey 或重复发起 Action。
- 按 tracked object 或 source partition 维护顺序和水位。
- 延迟事件的补偿规则，区分“迟到事实”与“新状态”。
- 无法解析、Schema 不兼容或证据缺失事件的 Dead Letter Queue。
- Source cursor 和 replay window，支持从指定时间点重放。
- 外部 Action 使用 Outbox 或等价机制，保证事件记录与执行意图不会一边成功、一边丢失。

事件系统不承诺抽象的“全局 exactly-once”；平台要保证的是可重放、幂等和重复不会产生额外业务副作用。

### 27.14 发布物需要供应链完整性

RuntimeRelease 和 IndustrySolutionPackage 会跨环境、团队和客户传递，必须记录：

```text
artifact_digest
manifest_digest
source_commit
builder_version
dependency_lock
dataset / report digests
signer / signature
generated_at
```

发布前执行依赖扫描、包内容扫描和客户数据泄漏扫描；运行时只加载签名通过且依赖摘要匹配的 artifact。行业包的安装过程必须显示权限、网络、数据和资源需求，不能把安装视为单纯文件复制。

## 28. 复审后的优先级调整

### P0：没有它不能形成可信发布

- 三平面边界与版本化 Envelope。
- Solution、客户实例和 RuntimeRelease 的分离。
- Source Contract、身份解析、时间语义和冲突记录。
- Job 可恢复模型。
- 事件摄取去重、顺序、水位、死信和 Action Outbox。
- Dataset 泄漏隔离、Evidence 引用和分层发布门禁。
- 租户/环境隔离、Secret 引用、审计和回滚引用。

### P1：没有它不能稳定运营

- 模型与推理配置版本。
- 环境晋级、shadow/canary、回退和补偿说明。
- Runtime SLO、Incident 和运行健康视图。
- ReviewTask、版本 Diff 和影响分析。
- Schema/Package 兼容矩阵与迁移适配器。
- artifact 签名、依赖锁和安装前供应链扫描。

### P2：规模化后再做

- 成本归因和自动配额策略。
- 行业方案市场、评分和订阅分发。
- 多区域部署和跨区域复制。
- 复杂多租户共享索引和自动资源调度。

P2 不应阻塞第一个真实 Solution 的交付；P0 则不能因为“先做 Demo”而跳过。

## 29. 复审后的最小可交付闭环

第一条可交付链路建议收敛为：

```text
创建一个 Solution
  -> 定义一个 Problem 和 tracked object
  -> 接入一个有 Source Contract 的数据源
  -> 建立最小 Object / Event / Evidence
  -> 定义一个 Logic、一个 Policy、一个 Action
  -> 建立一个 Journey
  -> 注册一套 sealed Dataset
  -> 完成 Contract / Mapping / Journey / Replay 测试
  -> 构建并验证 ReasoningPackage
  -> 发布到 sandbox
  -> 产生一条可重放的 RuntimeFeedbackEnvelope
  -> 生成一个 RegressionDataset case
```

这条链路一旦稳定，再扩展多数据源、复杂知识 Pipeline、生产 Action、行业方案分发和多租户协作。

## 30. 复审后的最终判断

当前方案没有缺少新的业务原语；真正需要补齐的是围绕 Solution 的平台工程能力。架构应保持以下不变：

```text
九个原语保持稳定
Journey 负责长期业务生命周期
Solution 负责一次可验证交付
Factory 负责构建、测试和发布
Runtime 负责事实消费、状态推进和受控执行
Gateway 负责技术资源和外部动作
Feedback 负责生成候选修订和回归样本
```

任何新模块都先回答：它属于 Control Plane、Data Plane 还是 Execution Plane；它服务哪个 Solution 阶段；它产出哪个版本化契约；它如何被测试和回滚。回答不清楚的模块暂不进入核心平台。
