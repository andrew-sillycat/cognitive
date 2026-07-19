---
title: "认知中心 以业务版图为中心的知识飞轮工作台"
parent: dintal-harvest-architecture.md
version: v1.0
status: Draft
author: DinTal 架构组
date: 2026-05-26
last_updated: 2026-05-30
---

# 认知中心 以业务版图为中心的知识飞轮工作台

## 目录

- [1. 主旨与边界](#1-主旨与边界)
  - 定位 · 四象映射（理/问/事/转）· 设计哲学 · 设计原则 · 边界 · 数据读取契约 · 平台角色 · Claw 映射
- [2. 页面功能](#2-页面功能)
  - 首页（业务孪生总览图 + 推荐场景）· 业务版图（理 + 事）· 业务场景（问）· 飞轮治理（转）
- [3. 认知引擎](#3-认知引擎)
  - 认知中心分析引擎（场景族 + 平台自省族）· 飞轮分析引擎 · 数据源与飞轮输入 · 业务能力洞察模型 · 本体微调引擎
- [4. 附录](#4-附录)
  - ADR-007 · ADR-008 · ADR-009 · 术语说明

---

## 1. 主旨与边界

### 1.1 定位

认知中心是 Harvest 平台面向人的协作窗口。它以客户业务版图为中心，让业务方、FDE、架构师、审核员和数据运营共同观察系统如何理解业务世界、知识运行是否健康、哪里需要演进。

业务版图是 FDE 对客户业务世界的理解和承诺，是解决方案导入后的交付校准视图。它承载当前系统对客户业务对象、关系、场景、规则和能力边界的理解；不是静态蓝图，而是随运行数据、客户反馈和本体引擎持续校准的交付视图。

操作主体是 FDE。客户（业务方）的角色是确认语义和消费结果，不参与结构定义。

认知中心不是传统企业架构目录的电子化，而是 AI 辅助企业架构抽象的运行系统。它从真实提问、事实命中、证据链、模型调用、技能执行、推理结果和治理反馈中发现高维业务抽象，再由 FDE / 业务专家确认其业务命名、成立性和复用价值。

核心逻辑链：

```
业务版图（企业业务世界）
  → 围绕本体运行产生事实
  → 事实沉淀为信号 / 缺口 / 数据资产
  → 驱动本体 / 模型 / Skill 演进
  → 业务验证
```

### 1.2 四象映射：理 / 问 / 事 / 转

认知中心的工作台不是平行的功能模块，而是一个闭环上的四个相位。它们对应一组哲学化的角色——**理、问、事、转**——分别承担"应然 / 需求 / 实然 / 演化"四个面。

哲学的"四相"不等于物理上的"四个 tab"。理与事是同一对象（业务版图）的两个剖面：类型层（理 — EntityType 应该是什么）与实例层（事 — EntityType 实际是哪些个体）。两者本就是 FDE 工作的一体两面，因此都收纳在**业务版图**工作台之内，不再独立出"业务实境"模块。

| 哲学角色 | 工作台位置 | 内容 | 操作主体 |
|---|---|---|---|
| 理（应然） | 业务版图·骨架视图 | 元模型实例化 — 企业、产品、政策、风险事件、零部件等 EntityType 定义；属性 schema、关系 schema、规则、行动、接口契约 | FDE 交付 |
| 事（实然） | 业务版图·实例视图 | EntityType 实例化 — 宁德时代、华为这些具体实例；属性事实、关系边、规则触发的推理痕迹；证据链 | 系统采集 + 自动推理 |
| 问（需求） | 业务场景 | 业务方在版图上的提问视角 — Scenario 聚类、可回答率、缺口、支撑能力 | 业务方提问 + AI 聚类 |
| 转（演化） | 飞轮治理 | 把 事/问 的差异翻译为 理 的演进 — 异常 inbox、缺口归因、数据资产、本体候选、治理动作 | FDE / Reviewer / DataArchitect |

三层结构（自上而下，依赖单向）：

```
元模型（平台稳定契约）
  ↓ 实例化
业务版图·骨架视图（EntityType 类型层）   ← 理
  ↓ 实例化
业务版图·实例视图（实例 + 事理层）        ← 事
```

业务场景（问）和飞轮治理（转）不在三层骨架中，它们是**横切**：业务场景从外部对版图发问、对实例取数；飞轮治理把实例与场景之间暴露的差异，翻译回骨架的演进候选，闭环成飞轮。

四象闭环：

```
理（骨架）→ 问（场景）→ 事（实例）→ 转（治理）→ 理（骨架升级）→ ...
```

依赖方向单向:骨架升契约 → 实例按新契约重组;实例绝不反向修改骨架。骨架的修改一律在骨架视图发生,不允许在实例视图直接改契约。修改路径按 `supply` 分流:`declared`(FDE 自建)在骨架视图直接编辑写回,受契约版本语义约束;`learned`(飞轮学出)经 飞轮治理 → 本体审批 的正式流程。

为什么理与事同居版图：殊相不可枚举，只可定位。共相（EntityType）可以列出来浏览，殊相（Entity 实例）只能被搜到、被推到、被引到。版图的入口必然从骨架（共相）进，下钻到实例（殊相）。把实例做成独立 tab 等于让用户"凭空选殊相"——这与殊相不可枚举的哲学公理冲突。理事同居版图，恰好对应"FDE 既定义又交付"——定义骨架是理，看到实例是事，本就是 FDE 工作的两面。

哲学注记：理 是**本体之理**（类型之理 + 关系/规则之理 + 接口契约之理）；事 是**实例之事 + 理事之痕**（具体记录 + 规则触发的推理痕迹）。规则定义在骨架（理），规则触发记录在实例（理事合一）。这个区分避免了"事理图谱"在 NLP 学术圈的术语撞车——事件因果的**模式**属于骨架，事件因果的**实例与触发**属于实例视图。

### 1.3 设计哲学：能力是涌现，不是实体

业务能力不是本体实体，而是业务本体、可信事实、规则、模型、技能、证据链和运行记录在特定业务场景下协同后形成的**可命名运行投影**。

- **本体**定义业务世界中"有什么"和"如何关联"
- **业务场景**定义用户"想完成什么"
- **能力投影**表达平台"在当前事实、证据和运行条件下能稳定做到什么"

因此，能力不进入 L0 本体，不作为独立事实源维护，不设独立页面。它由工作台在场景钻取时从运行数据中聚合生成，可由 FDE 命名，用于场景说明、复用分析和治理归因。

哲学依据：

| 视角 | 论证 |
|---|---|
| 亚里士多德·潜能论 | 能力是潜能（δύναμις），不是实体（οὐσία）。潜能只在实现（ἐνέργεια）中显现 — 即场景被成功执行时 |
| 海德格尔·工具论 | 模型、Skill、数据源单独看只是"现成物"；被纳入业务场景的使用整体时才成为"上手物"，显现为能力 |
| 系统论·涌现 | 能力是多组件协同的涌现属性，不属于任何单个组件。拆开看不到，组合才出现 |
| DDD·应用服务 | 能力不是领域对象，而是应用服务在特定用例中的可观测稳定表现 |

架构推论：**不设独立能力页 = 拒绝让技术指标脱离业务因果链独立存在。这是本体驱动架构在 UI 层的投影。**

与 TOGAF 的关系：传统企业架构由人预先定义业务场景、业务能力和能力地图，容易覆盖不全、滞后于现实并受主观经验影响。Harvest 用 AI 从运行数据中发现候选场景和候选能力，人从唯一的"定义者"变为抽象的确认者、校准者和治理者。AI 负责发现模式、总结候选；FDE / 业务专家负责确认这些抽象是否符合业务语言、是否真的成立、是否值得复用。

确认后的业务场景和能力投影只进入 L6 工作台投影，不进入 L0 本体，不成为事实源。它们不仅服务当前工作台展示，也为下一代代码生成提供语义底座：代码生成不再只从一句自然语言需求开始，而可以从已确认的业务场景、能力投影、实体、关系、逻辑、行动、数据来源和证据约束出发，生成应用、流程、接口、任务和 Agent。

### 1.4 设计原则

| # | 原则 | 说明 |
|---|---|---|
| 1 | 按 supply 分流写权限 | 写权限随**变更权威**(`supply`)分流:`declared` 定义(FDE 自建的 EntityType / Property / Relation / Logic)由 FDE 在版图上**直接编辑写回**——FDE 即 pack 权威,无需提候选给自己批;`learned`(飞轮学出的定义)与 L1 事实仍是**只读 + 发起候选**,转治理候选进 [本体引擎] / [事实入库] 正式流程。写权限落点在 OSDK Core 定义写 API,工作台只承接编辑体验(见 [本体契约])。 |
| 2 | 本体是锚点 | 所有页面围绕 EntityType / Property / Relation / Logic 组织,不出现脱离本体的孤立报告。 |
| 3 | 缺口反哺演进 | query miss、字段缺证据、关系冲突、人工修正、模型错误都要能转成本体调整候选或治理候选。 |
| 4 | 直接编辑限于 declared,且受契约版本约束 | FDE 直接编辑 `declared` 定义时,写 API 强制 [本体契约] 的契约版本语义:兼容变更(加属性/加关系/加事理)`NNNN` 递增、实例原地保留;不兼容变更(删、改 identity、改 cardinality、改类型)按 P15 删除重建+重采+重投影,编辑器须明确提示破坏性影响。业务方只确认语义,不编辑结构。 |
| 5 | 信号是飞轮连接器 | OperationalSignal 和 ValueDataCandidate 是运行事实暴露出的信号与价值候选,连接"运行"和"演进"。 |

### 1.5 边界：本模块不做什么

| 不做 | 归属 |
|---|---|
| 定义底层本体元模型 | [本体契约] |
| 持有定义写权限、落库与版本应用 | [本体契约] 定义写 API / ApplyChange 接口（认知中心只发编辑请求，不直接写 L0 表） |
| 采集外部数据 | [采集适配] |
| 裁决事实是否可信 | [事实入库] TrustGate / ReviewDecision |
| 生成 OAG 查询视图 | [事实消费] |
| Agent 推理和答案组织 | [业务推理] |
| 记录原始 Trace / Provenance / Audit | [溯源治理] |
| 直接修改 L1 事实 | [事实入库] 治理流程 |
| 直接修改 learned 定义 | 飞轮治理 → 本体审批 → [本体契约] ApplyChange |

### 1.6 数据读取契约

| 数据层 | 读取方式 | 约束 |
|---|---|---|
| L0 本体定义 | 通过 [本体契约] 接口 | 读取 EntityTypeDef / PropertyDef / RelationDef / LogicDef |
| L1 可信事实 | 通过 [事实消费] OAG `business_graph_query` | 不直读 Registry |
| L2 候选事实 | 通过 [事实入库] 候选查询契约 | 读取 ReviewTask / Candidate 状态和统计 |
| L3 原始证据 | 通过 [溯源治理] `evidence_summary_query` | 不直读 OBS / MinIO |
| L4 运行数据 | 通过各模块暴露的运行数据查询契约 | [采集适配] SupplyRunQuery / [业务推理] QueryTraceQuery 等 |

物理通路：L0 在 `entity_type_def / property_def / relation_type_def / rule_def` MySQL 表；L1 在 `entity / entity_relation` MySQL 表。认知中心只通过上述两条接口读取，不另开 SQL；本体契约接口背后是 ontology 包的 Snapshot（来自 `MysqlSchemaLoader`），OAG 背后是 ontology 的 `RegistryStore`（生产实现 = `store/mysql.RegistryStore`）。

**写入契约（建模平台）**：L0 `declared` 定义的编辑由认知中心**发请求、不自己写表**——调用 [本体契约] 的定义写 API，由 OSDK Core 在事务内落 L0 定义表、派生契约版本、记录变更溯源（存储归 ontology 管，见架构原则 P7）。认知中心负责编辑体验：表单/画布交互、提交前的结构完善性校验提示、破坏性变更影响预览。`learned` 定义和 L1 事实没有这条直写通路，仍走候选→审批→`ApplyChange`。

认知中心不把 OSDK / OAG 原始查询透传给前端。OSDK Core 和 [本体引擎] 提供通用查询原语：本体契约快照、实例详情、实例邻域、聚合统计、溯源摘要、质量状态和租户权限边界。认知中心服务负责把这些原语组合、裁剪、缓存为页面级视图模型。前端只消费认知中心 API，不直接访问 MySQL、本体 Registry 或任意图查询接口。

能力归属边界：

| 能力 | 归属 | 说明 |
|---|---|---|
| EntityType / RelationType / Rule / Action / Interface 契约查询 | [本体契约] / OSDK Core | 通用契约能力，不感知认知中心页面 |
| 实例详情、实例邻域、关系查询、聚合统计 | [事实消费] / OAG / OSDK Core | 通用事实查询原语，必须带租户、权限、质量状态和限深约束 |
| Provenance / Evidence 摘要 | [溯源治理] | 提供可审计证据，不暴露原始对象存储细节 |
| 首页业务孪生摘要、场景过滤、数据来源覆盖 | 认知中心服务 | 页面投影能力，不能下沉为本体引擎概念 |
| 业务版图骨架视图、实例 360° 视图 | 认知中心服务 | 组合本体契约、事实查询和证据摘要形成工作台视图 |
| 业务场景详情、可回答性、缺口、支撑能力面板 | 认知中心服务 + [业务推理] | 场景是 L6 工作台投影，不进入 L0 本体 |
| 投影缓存、物化快照、首页摘要刷新 | 认知中心服务 | 性能优化属于产品视图层，事实源仍是本体与运行数据 |

性能原则：认知中心页面不得以“实时全量图查询”作为默认路径。首页以元模型投影为骨架，叠加租户实例聚合统计；业务版图按 EntityType、上下文、邻域限深加载；业务场景按 Scenario 聚合读取。所有图 API 必须有明确的 `tenant_id`、`model_version` 或 `snapshot_version` 边界，并支持 `limit`、`depth`、`cursor`、`quality_state`、`scenario_id` 等裁剪参数。

### 1.7 平台角色

本模块统一使用 6 个平台角色（压缩自各章节散落的 15+ 角色标签）。一个人可以同时具有多个角色。

| 角色 | 合并来源 | Harvest 职责 | Claw 对应 | Keycloak Role |
|---|---|---|---|---|
| **业务方** | 客户、业务负责人、管理层、业务专家 | 看问题、看能力、确认属性定义 | 数智员工导师 Claw | `ROLE_USER` |
| **FDE** | FDE、实施负责人、产品架构 | 校准业务版图、推进治理、运营飞轮 | 产品经理 Claw | `ROLE_DESIGN_USER` |
| **DataArchitect** | DataArchitect、数据架构师、数据治理、审计 | 治理 L0 变更、血缘健康、审计 | 架构师 Claw | `ROLE_DATA_ARCHITECT` |
| **Reviewer** | Reviewer、审核负责人 | 裁决候选事实 quality_state | — | `ROLE_REVIEWER` |
| **DataOps** | 数据负责人、采集负责人、DataOps | 来源配置、采集监控、数据源质量 | 工程师/DevOps Claw | `ROLE_DATA_OPS` |
| **ModelOwner** | 模型负责人、Skill 负责人 | 模型/Skill 能力证据和改进 | — | `ROLE_DESIGN_USER` |

系统角色（非人）：**导师/Mentor**（[本体引擎] 中的 Agent，自动发起本体变更草案）。

#### 1.7.1 Claw 角色自动映射

用户从 DinTalClaw 进入工作台时，系统根据当前安装的灵魂包（Soul Package）自动映射为平台角色，无需手动配置：

| Claw 灵魂包 | 自动映射为 | 工作台默认入口 |
|---|---|---|
| 数智员工导师 Claw | 业务方 | 业务场景 / 业务版图 |
| 产品经理 Claw | FDE + Reviewer | 业务版图 / 飞轮治理 |
| 架构师 Claw | DataArchitect | 业务版图 → 本体审批面板 |
| 工程师 Claw | DataOps | 飞轮治理 |
| DevOps Claw | DataOps | 飞轮治理 |
| 敏捷教练 Claw | FDE + Reviewer | 飞轮治理 |
| 测试工程师 Claw | Reviewer | 飞轮治理 → 异常 inbox |
| UI/UX 设计师 Claw | 业务方 | 业务场景 |

映射规则：
- 硬编码在工作台网关层（灵魂包 ID → 平台角色），不走配置中心
- 一个 Claw 可安装多个灵魂包，取并集角色
- 未识别的灵魂包默认映射为"业务方"（最低权限视角）
- Keycloak JWT `realm_access.roles` 优先级高于灵魂包映射（显式授权 > 自动推断）

---

## 2. 页面功能

### 2.1 页面树

三个工作台 + 一个首页。首页承载推荐场景和企业孪生总览，三个工作台对应"理与事 / 问 / 转"。

```
首页（业务孪生总览图 + 推荐场景）
├─ 业务版图（理 + 事）  FDE 对客户业务世界的理解和承诺
│   ├─ 骨架视图  EntityType / Relation / Rule / Action / Interface 定义
│   │   ├─ [所有人] 业务对象总览、实体详情、AI 建议确认
│   │   └─ [DataArchitect] 本体审批面板
│   └─ 实例视图  具体实例的 360°（属性事实、关系边、推理痕迹、证据链）
├─ 业务场景（问）  业务方追问什么、答得怎样
│   ├─ 场景卡片墙
│   ├─ 场景详情（含支撑能力面板 — 能力在此显现）
│   └─ 单次提问回放
└─ 飞轮治理（转）  把异常与缺口翻译为契约演进与治理动作
    ├─ [Reviewer] 异常 inbox：待审、冲突、断链、规则失败
    ├─ 缺口归因与本体候选
    ├─ 数据资产清单
    └─ 治理动作执行
```

四象循环：版图骨架（理）定义类型 → 场景（问）暴露需求 → 版图实例（事）落到具体个体 → 治理（转）回灌骨架升级。依赖单向：实例不能反向修改骨架，所有结构变更必须经治理 → 本体审批。

为什么不把"实例"独立成 tab：殊相不可枚举。10000 个 Entity 实例不能被列出来浏览，只能被定位（搜索/异常/上下文跳转/历史足迹）。这与共相（EntityType）天然可枚举的属性相反。把实例做成独立工作台等于让用户"凭空选殊相"，违反这一公理。实例必须依附于骨架的下钻路径，才有合法的入口形态。

#### 2.1.1 工作台间的衔接

衔接不靠视觉缓冲（缩放、热力图、过渡动画），靠**主语转换 + 上下文继承**：

| 衔接 | 主语转换 | 实际路径 |
|---|---|---|
| 版图骨架 → 场景 | 类型 → 提问 | 场景页可按 EntityType 过滤；骨架页某个 EntityType 卡片"涉及它的场景列表" |
| 场景 → 版图实例 | 提问 → 个体 | 场景详情的提问历史每行带具体实例；点行落到该实例 360°，URL 带上下文锚点 |
| 版图实例 → 飞轮治理 | 个体 → 治理 | 实例剖面的不健康事实旁边"提交治理候选"按钮 |
| 飞轮治理 → 版图骨架 | 治理 → 契约升级 | 治理审批通过的本体候选自动 apply 到骨架新版本 |
| 飞轮治理 → 版图实例 | 异常 → 个体 | 异常 inbox 项点击 → 落到对应实例剖面 |

每跳一步主语都收紧一次，上下文不丢。没有"全局图谱"页面，全局态势在首页孪生总览呈现；没有"战况沙盘"中间层，场景的支撑能力面板已经承担同一职能。


### 2.2 首页：业务孪生总览图

首页放置企业业务孪生摘要图，表达当前租户启用的业务本体骨架及其运行态。它不是当前租户所有实例的全量 dump，而是“元模型投影 + 租户实例统计 + 场景过滤关系”的页面视图：图的主体结构由当前解决方案包中的 EntityType / RelationType / Rule / Action / Interface 决定，节点权重、健康状态、来源覆盖和缺口提示由实例侧聚合统计点亮。

```text
HomeTwinView = ModelGraphProjection + TenantInstanceStats + ScenarioProjection + SourceCoverage
```

#### 2.2.1 首页数据契约

首页读取认知中心服务提供的 `HomeTwinView`，不直接调用 OSDK 原始查询，不实时扫描全量实例图。

```http
GET /api/cognitive/home-twin?tenant_id={tenant_id}&model_version={model_version}&snapshot_version={snapshot_version}
```

返回视图模型：

```yaml
HomeTwinView:
  tenant_id: tenant_001
  model_pack:
    id: enterprise-ba-process-knowledge
    version: 0.1.0
  snapshot_version: wbs_20260530_001
  stats:
    entity_types: 27
    relation_types: 41
    instances: 37000
    relations: 128000
  domains:
    - domain: management_architecture
      entity_types: 8
      instances: 1200
    - domain: business_operation
      entity_types: 15
      instances: 34000
    - domain: shared_foundation
      entity_types: 4
      instances: 1800
  nodes:
    - id: Company
      label: 企业
      domain: business_operation
      semantic_role: core
      instance_count: 12000
      source_count: 5
      quality:
        verified: 11000
        unverified: 900
        rejected: 100
  edges:
    - id: Company_supplies_Product
      source: Company
      target: Product
      relation_type: supplies
      relation_count: 32000
  scenarios:
    - id: scenario_supplier_risk
      title: 供应商风险识别
      description: 识别高风险供应商及其影响对象
      related_entity_types: [Company, Product, RiskEvent]
      related_relation_types: [supplies, affects]
      metrics:
        entity_types: 3
        instances: 18000
        relation_coverage: 0.76
        source_coverage: 0.82
      gaps:
        - entity_type: RiskEvent
          reason: 部分风险事件缺少来源证据
  sources:
    - id: source_contract
      name: 合同文件
      covered_entity_types: [Company, Product]
      entity_types: 2
      instances: 8000
```

生成逻辑：

```text
读取当前租户启用的解决方案包版本
  → 通过 [本体契约] 获取 ModelGraphProjection
  → 通过 [事实消费] 获取 TenantInstanceStats
  → 通过 [采集适配] 和 [溯源治理] 聚合 SourceCoverage
  → 通过 WorkbenchSnapshot 读取 ScenarioProjection
  → 合并为 HomeTwinView
```

缓存策略：

| 数据 | 刷新边界 | 说明 |
|---|---|---|
| ModelGraphProjection | `tenant_id + model_pack_version` | 元模型数据量小，可长缓存；本体版本变更后失效 |
| TenantInstanceStats | `tenant_id + snapshot_version` | 聚合统计短缓存或异步物化；不扫全量实例明细 |
| ScenarioProjection | WorkbenchSnapshot | 场景来自 QueryTrace 聚类与 FDE 确认结果 |
| SourceCoverage | SupplyRun / Provenance 聚合 | 用于 L1 来源条带和来源到节点的覆盖关系 |

#### 2.2.2 三层语义结构

| 层 | 回答的问题 | ALL 态（默认） | 场景过滤态 |
|---|---|---|---|
| L3 场景卡片带 | 业务在关心什么？ | 所有场景卡片平铺，无高亮，作为过滤器入口 | 选中场景高亮，其余降灰 |
| L2 本体实例图谱 | 平台如何理解我的业务世界？ | 展示当前租户启用的 EntityType + RelationType 骨架，并叠加实例统计权重 | 相关节点/边正常色，无关节点降灰 30% |
| L1 数据来源条带 | 知识从哪里来？ | 展示所有数据来源 + 整体覆盖率 | 高亮为选中场景供给证据的来源 |

ALL 态下视觉上是 2 层（图谱 + 来源），L3 场景带作为过滤器存在。选中某场景后切换为 3 层联动视觉。

读取边界：业务孪生图只读取 [本体契约]（EntityTypeDef / RelationDef）和本模块物化资产（WorkbenchSnapshot），不直接读底层存储。首页图的主体结构主要取决于元模型数据，实例侧只提供聚合统计、来源覆盖、质量分布和最近更新时间。点击场景卡片等价于应用 ScenarioProjection，对相关 EntityType / RelationType 做筛选与高亮；点击来源或节点等价于查看 SourceCoverage，不触发全量实例图查询。

#### 2.2.3 2↔3 层切换的 UI 引导策略

| 策略 | 触发 | 效果 |
|---|---|---|
| Hover 预览 | 鼠标悬停场景卡片 | 图谱中相关节点短暂高亮 0.3s，松开恢复 ALL |
| 卡片指标 | 场景卡片右上角 | 显示"覆盖 5/8 实体 · 3 来源"，暗示点击后会过滤 |
| 节点色点 | 图谱节点右上角 | 小圆点表示"属于 N 个场景"，颜色对应场景 |
| 首次动画 | 用户首次进入 | 自动播放一次"ALL → 某场景 → ALL"的过渡动画（3s） |

#### 2.2.4 L1↔L2 数据流向链路

点击 L1 数据源或 L2 本体节点时，动态显示供给链路：

| 触发 | 效果 | 退出 |
|---|---|---|
| 点击 L1 数据源 | 该来源高亮 + 向 L2 画贝塞尔曲线连线 + 目标节点高亮 + 连线中点标注贡献数量 + 非相关元素降灰 | 再次点击 / 点击空白 / 切换来源 |
| 点击 L2 节点 | 该节点高亮 + 向 L1 画反向连线 + 相关来源高亮 + 连线标注贡献数量 | 同上 |
| 与 L3 场景过滤共存 | 场景过滤优先；过滤态下链路高亮只在可见范围内生效 | — |

视觉规格：贝塞尔曲线，brand 色 #3b6df5 透明度 0.6，宽度按贡献量比例（1.5–4px），连线中点气泡标注数量，0.3s draw-in 动画。

全局开关："数据流向"toggle 位于 L1 来源条带右侧。开启后同时显示所有 L1→L2 供给连线（透明度 0.35 避免视觉过载）。场景过滤态下只显示可见节点的连线。

交互优先级：`L3 场景过滤 > L1↔L2 链路高亮 > Hover 预览`

场景过滤数据来自 `HomeTwinView.scenarios[*].related_entity_types` 和 `related_relation_types`。点击场景卡片时，前端先基于已返回的 HomeTwinView 在本地高亮或降灰节点与边，不重新请求整张图；点击“进入场景”才跳转业务场景详情并请求 `GET /api/cognitive/scenarios/{scenario_id}`。

数据来源：读取 [采集适配] SupplyRun 统计，聚合为 source → entity_type 的贡献计数。

---

### 2.3 业务版图

业务版图是 FDE 对客户业务世界的理解和承诺，是解决方案导入后的交付校准工作面。它承载当前系统对客户业务对象、关系、规则的理解；不是静态蓝图，而是随运行数据、客户反馈和本体引擎持续校准的交付视图。

业务版图同时承担四象中的"理"与"事"——理是骨架（EntityType / Relation / Rule / Action / Interface 定义），事是实例（具体的企业、车型、风险事件等记录）。两者本就是 FDE 工作的一体两面，因此都收纳在业务版图工作台之内。

工作台顶部有视图切换：

| 视图 | 哲学角色 | 内容 | 默认入口 |
|---|---|---|---|
| 骨架视图 | 理（应然） | EntityType 定义、关系 schema、规则、行动、接口契约；本体审批 | 业务方 / FDE 默认进入 |
| 实例视图 | 事（实然） | 具体实例的 360°：属性事实、关系边、推理痕迹、证据链 | 由场景 / 异常 inbox / 历史足迹带锚点跳入 |

回答两个层次的问题：

- 骨架视图回答"平台把我的业务**理解**成什么样了、对不对、哪里缺"
- 实例视图回答"这一个具体**对象**长什么样、凭什么这样、被谁用过"

依赖方向单向：骨架升契约 → 实例按新契约重组；实例不能反向修改骨架。任何对骨架的调整都必须经飞轮治理 → 本体审批。

#### 2.3.1 定位

业务版图是认知中心中唯一直接面向本体结构与实例的页面。它的主要职责：

- 骨架视图——**展示与校准**：让业务方和 FDE 用业务语言看懂已导入的本体结构（来自方案市场 L1 行业预制包 + L2 租户增量包），并围绕客户真实业务进行交付微调
- 实例视图——**审视个体**：让用户从场景痛点 / 异常告警 / 历史足迹落到一条具体记录，看它的属性、关系、痕迹、证据是否健康

操作主体是 FDE。客户（业务方）的角色是确认语义（"这个描述对不对"）和消费结果，不参与结构定义。本体结构质量由 FDE 负责。

页面不强调"建模"或"创建"。在展示过程中，当 AI 发现运行缺口时，以隐藏式微调的方式让 FDE 确认调整建议。确认后的微调产出为 L2 增量配置，由 DataArchitect 审批后自动应用。本体变更频率极低（L1 季度级、L2 周级），不需要独立的编排引擎和 CLI。

核心逻辑：

```
方案市场 L1 + 租户 L2 → 已有本体（骨架）
  → 骨架视图以业务语言展示
  → 系统按骨架采集与推理，沉淀实例（事）
  → 实例视图按需展示具体个体
  → AI 从运行数据发现语义缺口
  → FDE 校准（语义校准直接生效 / 结构增量需审批）
  → 产出 L2 overlay 增量配置
  → 系统自动 apply + 触发采集补数据
```


#### 2.3.2 [骨架视图] 微调能力边界

业务版图页面的微调定位：**让 AI 更好地理解业务的语义增强操作**。不做从 0 到 1 的建模，不触碰影响已有数据的结构变更。

可做（L2 overlay 范围内，对已有数据零影响）：

| 操作 | 目的 | 影响 |
|---|---|---|
| 修改 `natural_language_definition` | 让 AI 更准确理解实体/属性语义 | 零 — 只影响 prompt 注入 |
| 修改 `display.label` | 让业务方和 AI 用同一套业务术语 | 零 — 只影响展示和 prompt |
| 新增属性 | AI 推理发现缺字段，补上后能回答更多问题 | 零 — 纯增量，旧数据不受影响 |
| 新增关系 | AI 发现实体间有关联但未建模 | 零 — 纯增量 |
| 新增/调整规则参数 | AI 推理需要判断逻辑 | 低 — 只影响未来推理，不改已有事实 |
| 调整 `trust` 优先级 | 多源冲突时哪个数据源优先 | 低 — 影响未来冲突裁决，不改已入库事实 |

不可做（超出微调范围，必须回方案市场发新版本）：

| 操作 | 原因 |
|---|---|
| 新增 EntityType | 需要完整的 identity、lifecycle、连接器配套 |
| 删除/重命名属性 | 已有数据会断裂 |
| 修改 semantic_kind | 影响引擎冲突策略和存储路由 |
| 修改 identity 策略 | 影响去重逻辑 |
| 修改数据类型 | 已有数据不兼容 |

审批分级：

| 级别 | 操作 | 流程 |
|---|---|---|
| 轻微调（语义校准） | 改描述、改显示名、改信任优先级 | FDE 确认即生效，无需 DataArchitect 审批 |
| 重微调（结构增量） | 新增属性、新增关系、新增规则 | FDE 确认 → DataArchitect 审批 → 系统自动 apply |

#### 2.3.3 [骨架视图] 校准来源

AI 发现，FDE 校准：

| 来源 | 生成逻辑 | 产出 |
|---|---|---|
| 运行缺口归因 | [业务推理] GapSignal 归因到缺失的 EntityType/Property/Relation | OntologyCandidate |
| 采集字段溢出 | [采集适配] 抽取出本体未定义的字段，频次超阈值 | OntologyCandidate |
| 冲突模式发现 | [事实入库] 同一属性多源冲突频繁，可能需要拆分或重定义 | OntologyCandidate |
| 关系模式发现 | [业务推理] 推理链路中反复出现未建模的实体间关联 | OntologyCandidate |
| 规则缺失发现 | [业务推理] 推理失败归因到缺少判断规则 | OntologyCandidate |

#### 2.3.4 [骨架视图] 一级：业务对象总览

左侧栏（业务版图专属）：

| 控件 | 功能 | 说明 |
|---|---|---|
| 搜索实体/属性 | 关键词过滤本体元素 | 匹配 EntityType 名称、natural_language_definition |
| 本体版本 | 切换查看历史版本 | 对比当前版本与历史版本的 diff |
| 待确认筛选 | 只看有待确认项的实体 | 快速定位需要业务方参与的部分 |
| 实体导航树 | EntityType 列表 + 关系连线缩略 | 点击进入实体详情 |

主区域：以卡片或列表展示所有 EntityType，每张卡片包含：

| 区域 | 内容 |
|---|---|
| 实体名称 | EntityType 名称 + natural_language_definition 摘要 |
| 属性覆盖 | 已定义属性数 / AI 建议属性数、已有数据的属性占比 |
| 关系数 | 该实体参与的 Relation 数量 |
| 待确认标记 | 有 AI 建议的新属性/关系/规则待确认时显示徽标 |
| 健康度 | 综合指标：定义完整度 × 数据覆盖率 × 冲突率 |

#### 2.3.5 [骨架视图] 二级：实体详情

| 板块 | 内容 | 数据来源 | 角色操作 |
|---|---|---|---|
| 业务定义 | natural_language_definition 全文、语义分类 | [本体契约] EntityTypeDef | 业务方确认"这个描述对不对" |
| 属性清单 | 所有 Property 列表：名称、语义类型、业务含义、数据覆盖率 | [本体契约] PropertyDef + [事实入库] 覆盖统计 | 业务方确认属性含义 |
| 关系图谱 | 该实体的局部关系网络（一跳邻居） | [本体契约] RelationDef | FDE 确认关系是否完整 |
| 规则列表 | 关联的 Rule（校验规则、派生规则、判断规则） | [本体契约] LogicDef | FDE 确认规则逻辑 |
| AI 建议 | 待确认的 OntologyCandidate 列表 | 飞轮分析引擎 | FDE/业务方 确认/修改/忽略 |
| 实例预览 | 该 EntityType 的 Top N 实例摘要（脱敏） | [事实消费] OAG | 业务方验证"系统存的数据对不对" |

#### 2.3.6 [骨架视图] AI 建议与确认流程

OntologyCandidate 由 AI 引擎生成，包含两层内容：

| 层 | 面向谁 | 内容 |
|---|---|---|
| 业务语义层 | 业务方 / FDE | 自然语言描述（"建议新增属性：实缴资本，来源：工商数据"） |
| 技术实现层 | DataArchitect | 完整 L2 YAML 草案（type、semantic_kind、source、pipeline、freshness、storage） |

AI 负责从语义意图自动推断技术字段（根据同实体已有属性模式、数据源特征、本体上下文）。人不碰 YAML。

```
AI 发现运行缺口 / CLI 收到人的意图描述
  → AI 引擎生成 OntologyCandidate（含业务描述 + 完整 YAML 草案）
  → 业务版图页面展示业务语义层（推荐卡片）
  → FDE 操作：确认 / 用自然语言修正 / 忽略
  → AI 根据修正重新生成 YAML
  → 轻微调（语义校准）直接 apply
  → 重微调（结构增量）进入 DataArchitect 审批队列（他看 YAML diff）
  → 审批通过 → 系统 apply L2 overlay → 自动触发采集
```

双入口，同一引擎：

| 入口 | 触发方式 | 适合谁 | 权限 |
|---|---|---|---|
| 业务版图页面 | AI 主动发现缺口 → FDE 校准 | FDE | 业务方可查看，FDE+ 可校准 |
| DinTalClaw CLI | 人主动描述意图 → AI 响应生成 | FDE、DataArchitect、开发者 | 需要 `ROLE_DESIGN_USER` 或 `ROLE_DATA_ARCHITECT` |

两个入口产出相同的 OntologyCandidate，走相同的确认和审批流程，最终都生成 L2 overlay YAML。

CLI 入口设计要点：
- 通过 DinTalClaw Tool 注册（`ontology.suggest`、`ontology.apply`），不是独立 HTTP 服务
- 权限校验复用 Keycloak JWT，CLI 登录态即角色态
- DataArchitect 在 CLI 中可直接审批（`ontology.approve`），不必切到页面
- CLI 操作同样产生 OntologyFeedbackRecord，进入飞轮数据集
- Phase 1 只开放页面入口；CLI 入口作为 Phase 2 能力开放，引擎相同、接口后置

OntologyFeedbackRecord 结构：

```yaml
OntologyFeedbackRecord:
  id: ofr_001
  candidate_type: property | relation | rule | entity_type
  candidate_id: candidate_042
  action: confirmed | modified_confirmed | dismissed
  actor: FDE_user_id
  timestamp: 2026-05-29T09:15:00Z
  context:
    source_signal: gap_signal_017
    frequency: 23
    affected_scenarios: [scenario_001, scenario_003]
  modification: "将属性名从'注册资本'改为'实缴资本'"
```

数据集用途：
- **改进本体建议模型**：confirmed 为正例、dismissed 为负例
- **优先级排序**：高确认率的候选类型优先展示
- **飞轮闭环**：作为 ValueDataCandidate 进入 [飞轮治理]

#### 2.3.7 [骨架视图] 三级：属性/关系详情

点击属性或关系进入详情：
- 业务定义（含 semantic_kind、trust 配置的业务语言解释）
- 数据来源（哪些 source 为该属性供给数据）
- 质量状态（verified / unverified / conflicted 分布）
- 冲突历史（同属性多源冲突的裁决记录）
- 证据链接（链接到本工作台 [实例视图] 的证据回钻）

#### 2.3.8 [骨架视图] DataArchitect 本体审批面板

DataArchitect 角色可见的审批操作区。展示所有 `confirmed` 状态的变更请求：

| 内容 | 说明 |
|---|---|
| 审批队列 | 按提交时间排序，显示变更类型、影响范围、提交人 |
| 变更详情 | 本体 diff（新增/修改/删除的 Property/Relation/Rule）|
| 治理决策 | 展示 [本体引擎] 本体变更治理引擎给出的 allow / allow_with_migration / require_approval / require_explicit_reset / block。 |
| 数据影响 | 活跃、冻结、归档、待迁移的事实数量和样例。 |
| 场景影响 | 受影响业务场景、可回答率变化和降级原因。 |
| 能力影响 | 退化、失效或需要重新确认的能力投影。 |
| 血缘影响 | Provenance、Lineage、Review、Audit 是否仍可回钻。 |
| 必要动作 | 迁移计划、重采、抽检、投影重建、FDE 确认。 |
| 操作 | 批准（必填理由）/ 驳回（必填原因）/ 要求迁移计划 / 要求显式重置确认。 |
| 版本时间线 | 历史已应用变更、审批人、时间 |

审批通过后系统按 [本体引擎] 的 ChangePlan 和治理报告自动执行，不需要 DataArchitect 手动触发 apply。认知中心只展示影响、承接审批和跟踪进度，不直接迁移事实、不清理数据、不补写血缘。

#### 2.3.9 [实例视图] 定位

实例视图承担"事"——骨架（理）所定义类型的实例化，加上事理之痕（规则触发的推理记录）。它是 EntityType 的实例工作台，也是全站任意一条断言的下钻终点。

| 维度 | 内容 |
|---|---|
| 内容范围 | EntityType 实例（宁德时代这条记录）· 属性事实（注册资本=8000万）· 关系边（A→[供应]→B 这条具体连接）· 规则触发的推理痕迹 · 每条上挂的证据链 |
| 与骨架的关系 | 单向消费：骨架升契约 → 实例按新契约重组。实例**不能**反向修改骨架。任何对契约的调整必须经飞轮治理 → 本体审批 |
| 与场景的关系 | 场景是 demand 侧（业务方在问什么），实例视图是 supply 侧（系统拿什么具体实例去回答）。场景红了下钻进去，落点是实例视图的具体断链事实 |
| 信任地位 | 实例是孪生的实存层。骨架给客户的承诺，靠实例的可审计性兑现 |

回答四类问题：

| 问题 | 落在哪 |
|---|---|
| 凭什么是这个值？ | 属性事实的证据链（源 → 抽取器 → 冲突裁决 → 入库） |
| 凭什么有这条关系？ | 关系边的证据链 |
| 凭什么得出这个结论？ | 推理链（输入事实 + 触发规则 → 输出） |
| 这个实例被谁用过？ | 痕迹流（被规则消费、被场景调用、入库变更） |

#### 2.3.10 [实例视图] 入口形态

殊相不可枚举，只可定位。无论实例量级是 100、10000 还是 100 万，实例视图都不暴露实例列表。入口只有四条：

| 入口 | 触发 | 说明 |
|---|---|---|
| 异常 inbox | 飞轮治理推送 | 系统替你定锚点（待审、冲突、断链、规则失败） |
| 上下文跳转 | 从场景 / 骨架视图 / 首页跳来 | 锚点已在 URL；落到对应实例 360° |
| 历史足迹 | 个人最近访问 | 接着上次看的实例 |
| 骨架下钻 | 骨架视图某个 EntityType 的"查看实例"入口 | 限定该类型，再选具体实例（不展开全列表，仍需上下文或抽样） |

不设全局搜索框：实例视图没有"凭空搜实例"的合法场景。所有合法访问必须带上下文（异常项、场景提问、骨架下钻、历史）。如果用户没有任何上下文，主区显示入口引导，而不是实例陈列。

#### 2.3.11 [实例视图] 单实例 360°

任何入口最终都落到同一个对象——单个实例的剖面。剖面以 5 个 tab 组织：

| Tab | 内容 | 下钻动作 |
|---|---|---|
| 概览 | identity、quality_state、关键属性、健康度摘要、上下文回路条 | — |
| 属性 | 所有属性事实 + 覆盖率（默认折叠 verified，展开⚠ 项） | 点属性 → 证据链 + 历史时间线 |
| 关系 | 一跳邻居图（不展开全图谱） | 点边 → 关系详情 + 证据 |
| 痕迹 | 被规则消费、参与的事件、推理记录、被场景调用 | 点条目 → 推理回放 |
| 审核 | 这条实例上的 quality_state 异常 | 点条目 → 飞轮治理异常 inbox |

每个 tab 内每条不健康事实旁边都有"提交治理候选"按钮，提交后右下角统一汇总气泡。这是飞轮"无处不在"的真正落地——不集中在一个 HUD，贴着具体的不健康事实出现。

不做：

- 全局图谱浏览（全局态势在首页孪生总览呈现，不需要再造）
- 实例间的统计大屏（统计是场景或治理的职能）
- "战况沙盘"中间层（场景的支撑能力面板已经回答"为什么打不赢"，不重复发明）

#### 2.3.12 [实例视图] API 契约

实例视图 API 由认知中心服务实现，底层调用 [事实消费] / OAG / OSDK Core 的实例、邻域、证据查询原语。API 不暴露任意图查询；所有入口必须带上下文，所有邻域查询必须限深、限量、分页。

单实例详情：

```http
GET /api/cognitive/entities/{entity_type}/{entity_id}?context_id={context_id}
```

```yaml
EntityDetailView:
  entity_type: Company
  entity_id: company_001
  title: 宁德时代
  subtitle: 动力电池企业
  quality_state: verified
  attributes:
    - name: registered_capital
      label: 注册资本
      value: 2440000000
      display_type: number
      quality_state: verified
  provenance:
    - source_id: source_gongshang
      source_name: 工商数据
      captured_at: 2026-05-29T10:00:00Z
      confidence: 0.96
  updated_at: 2026-05-30T08:00:00Z
```

实例一跳邻域：

```http
GET /api/cognitive/entities/{entity_type}/{entity_id}/neighborhood?depth=1&limit=50&cursor={cursor}&quality_state=verified
```

```yaml
EntityNeighborhoodView:
  center:
    entity_type: Company
    entity_id: company_001
    title: 宁德时代
  nodes:
    - entity_type: Product
      entity_id: product_001
      title: 动力电池
      domain: business_operation
      quality_state: verified
  edges:
    - id: rel_001
      relation_type: supplies
      source_entity_type: Company
      source_entity_id: company_001
      target_entity_type: Product
      target_entity_id: product_001
      label: 供应
  page_info:
    limit: 50
    has_more: true
    next_cursor: cursor_002
```

实例证据摘要：

```http
GET /api/cognitive/entities/{entity_type}/{entity_id}/evidence?limit=20&cursor={cursor}
```

```yaml
EntityEvidenceView:
  entity_type: Company
  entity_id: company_001
  evidences:
    - id: ev_001
      source_name: 工商数据
      source_type: system
      excerpt: 企业登记信息摘要
      captured_at: 2026-05-29T10:00:00Z
      confidence: 0.96
      derivation: crawler_extract_v1
```

骨架下钻的实例抽样入口：

```http
GET /api/cognitive/entity-types/{entity_type}/instances?context_id={context_id}&limit=50&cursor={cursor}
```

该接口只在骨架下钻、场景上下文、异常上下文或历史足迹中使用，不作为全局实例列表。返回结果必须脱敏、分页，并携带来源上下文，防止用户把实例视图当作全量数据浏览器。

#### 2.3.13 [实例视图] 上下文回路条

实例视图顶部有一条窄条记录用户从哪里来（场景 / 骨架 EntityType / 异常 inbox），把"场景→提问→实例"的主语转换轨迹留在画面上。它不是面包屑，而是衔接体验的视觉落点：

```
◀ 从「极氪 S7 竞对」场景的提问 q-3471 进来 · 上下文：竞品对比 · 时间窗 30 天   [清除]
```

点击"清除"返回上一跳。这条窄条解决了从场景到具体实例之间"梯度下降太快"的认知断层，靠主语转换 + 上下文继承，不靠视觉缓冲。

#### 2.3.14 [实例视图] 三种镜头

实例视图的镜头与骨架视图的镜头同构（骨架：浏览/校准/审批；实例：审计/复核/回放），各管一层：

| 镜头 | 主体 | 用途 |
|---|---|---|
| 审计 | 业务方 / FDE / DataArchitect | 任意实例下钻，看证据链与推理链 |
| 复核 | Reviewer | 处理实例上的异常项（接入异常 inbox） |
| 回放 | DataArchitect / FDE | 选时间点回放孪生快照（合规审计、纠纷溯源；Phase 2 能力） |

数据审核工作台位于飞轮治理（异常 inbox），Reviewer 在那里批量处理；点开具体异常项时跳到本视图的对应实例剖面进行单条裁决。这样实例视图保持"看（审视个体）"，治理保持"做（处理任务）"，职能清晰不混。

---

### 2.4 业务场景

以 Scenario 为锚点，展示每个业务场景的回答能力、覆盖度和缺口。回答"系统能帮业务解决什么问题、解决得好不好、哪里还不行"。

#### 2.4.1 Scenario 定位

Scenario 是认知中心的运营层概念，不是本体定义层概念。它描述"人看问题的视角"，不是"系统理解世界的结构"。不进入 [本体契约] L0 元模型，存储在 WorkbenchSnapshot 中。

来源：
- **AI 从 QueryTrace 聚类生成**（唯一来源）：飞轮分析引擎对历史 ReasoningTrace 按 `goal + target_objects` 聚类，生成候选场景。不支持人工创建，所有场景必须有真实提问数据支撑。

生命周期：`AI 聚类生成 → candidate（推荐卡片）→ FDE 确认/忽略 → active / dismissed → 持续运营 → 归档`

#### 2.4.2 场景推荐反馈数据集

FDE 对 AI 推荐的每一次确认或忽略操作都记录为 ScenarioFeedbackRecord，沉淀到飞轮数据资产中：

```yaml
ScenarioFeedbackRecord:
  id: sfr_001
  scenario_candidate_id: scenario_candidate_042
  action: confirmed | dismissed
  actor: FDE_user_id
  timestamp: 2026-05-28T10:32:00Z
  context:
    query_count: 47          # 推荐时的支撑提问数
    cluster_quality: 0.82    # 聚类置信度
    related_entities: [Company, Part, RiskEvent]
  reason: "业务方确认该场景有价值"  # 可选，FDE 填写
```

数据集用途：
- **改进聚类模型**：confirmed 样本作为正例、dismissed 样本作为负例，优化 QueryTrace 聚类算法的阈值和特征权重
- **推荐排序**：根据历史反馈率调整推荐卡片排序（高确认率模式优先展示）
- **飞轮闭环**：作为 ValueDataCandidate 进入 [飞轮治理]，纳入"运行事实 → 信号 → 演进"循环

存储：WorkbenchSnapshot 中的 ScenarioFeedbackDataset，按租户隔离。

```yaml
ScenarioView:
  id: scenario_001
  name: "供应商风险识别"
  description: "识别供应链中的风险企业及其对车型的影响"
  status: active  # candidate | active | archived
  related_entities: [Company, Part, RiskEvent]
  related_relations: [供应, 关联, 涉及]
  query_patterns: ["哪些供应商有风险", "某零部件的供应商是否安全"]
  created_by: ai_cluster
  confirmed_by: FDE_user_id
  metrics:
    total_queries: 234
    success_rate: 0.78
    top_gaps: [...]
```

#### 2.4.3 业务场景 API 契约

业务场景 API 由认知中心服务实现，底层消费 WorkbenchSnapshot、[业务推理] ReasoningTrace / GapSignal、[事实消费] 聚合统计和 [溯源治理] 证据摘要。Scenario 是页面投影，不进入 L0 本体；它通过 `related_entity_types` 与 `related_relation_types` 绑定版图骨架，通过查询历史和缺口绑定运行事实。

场景列表：

```http
GET /api/cognitive/scenarios?tenant_id={tenant_id}&status=active&time_window=30d&limit=50&cursor={cursor}
```

```yaml
ScenarioListView:
  scenarios:
    - id: scenario_supplier_risk
      title: 供应商风险识别
      description: 识别高风险供应商及其影响对象
      status: active
      health: yellow
      related_entity_types: [Company, Product, RiskEvent]
      related_relation_types: [supplies, affects]
      metrics:
        query_count: 234
        answerable_rate: 0.78
        entity_coverage: 0.75
        evidence_coverage: 0.76
      top_gaps:
        - 部分供应关系缺少来源证据
  page_info:
    has_more: false
```

场景详情：

```http
GET /api/cognitive/scenarios/{scenario_id}?time_window=30d
```

```yaml
ScenarioDetailView:
  id: scenario_supplier_risk
  title: 供应商风险识别
  business_question: 识别高风险供应商，并判断它会影响哪些对象
  related_entity_types: [Company, Product, RiskEvent]
  related_relation_types: [supplies, affects]
  related_instances_preview:
    - entity_type: Company
      entity_id: company_001
      title: 宁德时代
  answerability:
    status: partially_answerable
    reasons:
      - 供应关系覆盖率不足
      - 部分风险事件缺少证据
  gaps:
    - id: gap_001
      type: missing_evidence
      target_entity_type: RiskEvent
      reason: 风险事件缺少来源证据
  supporting_capabilities:
    - name: 关系发现
      status: degraded
      reason: 非结构化公告中的供应关系召回不足
```

场景相关实例预览：

```http
GET /api/cognitive/scenarios/{scenario_id}/entities?entity_type={entity_type}&limit=50&cursor={cursor}
```

单次提问回放：

```http
GET /api/cognitive/scenarios/{scenario_id}/queries/{query_trace_id}
```

首页与业务场景的关系：`HomeTwinView.scenarios` 是场景列表的摘要子集。首页点击场景只做业务孪生图筛选与高亮；进入详情页后才读取 `ScenarioDetailView`、相关实例预览和单次提问回放。

#### 2.4.4 业务场景与业务能力示例

以"供应商风险识别"为例，业务场景表达业务方想完成的任务，业务能力表达平台从多个场景中沉淀出来、可复用、可确认、可治理的能力投影。

```yaml
ScenarioView:
  id: scenario_supplier_risk
  name: 供应商风险识别
  type: 业务场景
  status: active
  business_goal: 识别高风险供应商，并判断它会影响哪些零部件和车型
  target_users: [采购负责人, 供应链风险负责人, 车型项目负责人]
  typical_questions:
    - 哪些供应商最近有风险
    - 某个供应商风险会影响哪些车型
    - 某个零部件是否存在供应中断风险
    - 这个风险是否有证据支撑
  related_entities: [企业, 零部件, 车型, 风险事件, 政策, 区域]
  related_relations: [供应, 适配, 关联, 影响, 适用]
  required_capabilities: [企业画像, 关系发现, 风险评估, 影响推演, 证据追溯, 治理行动]
  runtime_metrics:
    query_count_30d: 234
    answerable_rate: 0.78
    evidence_coverage: 0.76
    review_pass_rate: 0.91
  current_gaps:
    - 部分供应关系缺少来源证据
    - 风险事件与车型影响链路不完整
    - 部分企业别名未归一
  recommended_actions:
    - 补充供应关系来源
    - 发起重点样本审核
    - 创建企业别名治理候选
```

对应的"关系发现"不是场景，而是可复用能力投影：

```yaml
CapabilityProjection:
  id: cap_relation_discovery
  name: 关系发现
  type: 业务能力
  status: confirmed
  description: 识别企业、零部件、车型、风险事件之间的关键业务关系
  generated_by: ai_summary
  confirmed_by: fde_user_id
  confirmed_reason: 多个业务场景反复依赖企业关系、供应关系和车型适配关系，且已有稳定运行证据
  supports_scenarios: [供应商风险识别, 关联企业分析, 车型影响分析, 政策影响分析]
  ontology_dependencies:
    entities: [企业, 零部件, 车型, 风险事件]
    relations: [供应, 适配, 关联, 影响]
    rules: [关系可信判断, 供应关系有效性判断]
  data_dependencies:
    sources: [工商数据, 供应链数据, 舆情公告, 合同文件]
    evidence_types: [企业登记信息, 供应关系证明, 合同摘要, 公告证据]
  component_dependencies:
    models: [企业关系抽取模型, 供应关系识别模型]
    skills: [工商数据采集, 合同证据抽取, 舆情事件抽取]
    workflows: [关系候选审核, 冲突关系裁决]
  runtime_evidence:
    scenario_count: 4
    query_count_30d: 524
    success_rate: 0.84
    review_pass_rate: 0.91
    evidence_coverage: 0.79
  gaps:
    - 非结构化公告中的供应关系召回不足
    - 部分供应关系缺少原始证据
    - 企业别名导致关系重复
  generation_hints:
    inputs: [企业, 零部件, 风险事件]
    outputs: [关系图, 关系解释, 证据引用, 治理候选]
    constraints: [必须显示证据来源, 必须可回钻血缘, 不得直接修改可信事实]
```

两者关系：

```text
业务场景：供应商风险识别
  目标：识别高风险供应商及其影响车型
  依赖能力：企业画像、关系发现、风险评估、影响推演、证据追溯、治理行动

业务能力：关系发现
  支撑场景：供应商风险识别、关联企业分析、车型影响分析、政策影响分析
```

因此，业务场景定义"为什么需要"，业务能力定义"靠什么复用"；业务能力可以被 AI 推荐，但必须由 FDE 确认命名、边界和复用价值。

#### 2.4.5 一级视图：场景卡片墙

左侧栏（业务场景专属）：

| 控件 | 功能 | 说明 |
|---|---|---|
| 搜索场景 | 关键词实时过滤场景列表 | 匹配场景名称和描述 |
| 时间窗口 | 近 7 天 / 近 30 天 / 近 90 天 / 全部 | 影响提问历史、成功率和缺口统计的计算范围 |
| 健康状态 | 红/黄/绿 checkbox | 按健康度过滤卡片墙 |
| 场景导航列表 | 带健康色点和可回答率的快捷列表 | 点击直接进入场景详情 |

其他工作区左侧栏保持通用筛选（业务域 + 本体版本 + 时间窗口）。

每个 active Scenario 一张卡片，按健康度排序（红优先）：

| 区域 | 内容 |
|---|---|
| 标题 | 场景名称 |
| 能力指标 | 可回答率（成功回答 / 总提问）、覆盖实体数 / 总需求实体数 |
| 健康状态 | 绿（>90%）/ 黄（60-90%）/ 红（<60%） |
| 缺口摘要 | Top 1-2 GapSignal |
| 最近活动 | 最近 N 次提问的成功/失败趋势 |

#### 2.4.6 二级视图：场景详情

| 板块 | 内容 | 数据来源 |
|---|---|---|
| 场景定义 | 描述、涉及的 EntityType/Relation/Rule | ScenarioView |
| 回答能力 | 该场景下的 QueryView 列表 + 每个 QueryView 的可回答状态 | [事实消费] QueryView |
| 提问历史 | 最近 N 次真实提问、回答结果、耗时、引用证据数 | [业务推理] ReasoningTrace |
| 缺口清单 | 该场景累积的 GapSignal 列表（按频次排序） | [业务推理] GapSignal |
| 数据覆盖 | 涉及 EntityType 的实例数、字段覆盖率、来源健康度 | [采集适配] + [事实入库] |
| 质量状态 | verified / unverified / conflicted / rejected 分布 | [事实入库] quality_state |
| 推荐动作 | 基于缺口生成的 ActionRequest（补采、审核、本体调整） | [业务推理] → 治理候选 |

#### 2.4.7 三级视图：单次提问回放

点击提问历史中的某条记录，展示完整 ReasoningTrace：
- Intent → Plan → OAG Query → Rule Evaluation → Answer
- 命中了哪些事实、缺失了什么、规则是否通过
- 链接到 [溯源治理] 的证据回钻

#### 2.4.8 与首页的关系

首页 L3 场景卡片 = 业务场景工作区的入口摘要。点击首页场景卡片默认先筛选 / 高亮首页业务孪生摘要图中的相关 EntityType 与 RelationType；点击“进入场景”再跳转到对应场景详情。

#### 2.4.9 支撑能力面板

场景详情页底部展示"支撑该场景的能力链条"，回答"靠什么做到的、哪里断了"。这是"能力"在工作台中唯一的显现位置 — 不设独立页面，能力只在场景语境中被评估。

钻取路径：

```
场景红了（可回答率下降）
  → 支撑能力面板：哪个能力环节异常
    → 组件详情：具体是模型 OOM、Skill 限流、还是数据源断供
      → 链接到 [飞轮治理] 发起治理候选
```

面板内容：

| 能力环节 | 展示内容 | 数据来源 |
|---|---|---|
| 数据供给 | 该场景依赖的数据源列表、采集成功率、最近失败 | [采集适配] SupplyRun |
| 事实质量 | 涉及实体的 quality_state 分布、冲突数、审核积压 | [事实入库] QualityState |
| 模型能力 | 相关模型版本、准确率、最近评测结果 | [本体封装] ModelProfile |
| 技能执行 | 相关 Skill 成功率、平均耗时、最近异常 | [采集适配] SkillRunTrace |
| 推理链路 | 该场景的推理成功率、平均步骤数、常见失败点 | [业务推理] ReasoningTrace |
| 规则覆盖 | 涉及的 Rule 是否完备、是否有未覆盖的判断逻辑 | [本体契约] LogicDef |

能力命名：FDE 可为一组协同组件起业务名称（如"关系发现"、"风险评估"），存储为 WorkbenchSnapshot 中的 CapabilityLabel。这只是标签，不是本体实体。一个 CapabilityLabel 可跨多个场景复用，支持反向查询"哪些场景依赖此能力"。

反向路径：在 [飞轮治理] 的变更影响分析中，当某个组件升级或异常时，通过 CapabilityLabel 反向定位受影响的场景列表。

---

### 2.5 飞轮治理

把运行过程沉淀成可复用资产和可执行治理动作，承载四象闭环中的"转"。展示运行信号、能力缺口、数据资产、治理候选、异常 inbox 和飞轮健康度。

#### 2.5.1 定位

飞轮治理是 FDE / Reviewer / DataArchitect 的"做"工作台——前面三个工作台是"看"（看骨架、看场景、看实例），治理是把看到的差异翻译成动作。它不产生新的认知内容，只搬运、归因、裁决。

四类输入收敛到这里：

| 输入 | 来源 | 处置 |
|---|---|---|
| 实例异常 | 事实入库 ReviewTask、冲突、断链 | 异常 inbox → Reviewer 裁决 |
| 缺口信号 | 业务推理 GapSignal、采集失败、推理失败 | 归因 → 本体候选 / 采集补任务 |
| 资产候选 | AI 聚类的 ScenarioCandidate / OntologyCandidate / CapabilityLabel | FDE 确认 → 沉淀 |
| 治理动作 | 上述三类的执行项 | 派发到对应模块（[采集适配] / [本体引擎] / [事实入库]）|

#### 2.5.2 异常 inbox

承载 [事实入库] 的 ReviewTask 与运行链路上的所有不健康事实。Reviewer 默认入口；FDE / DataArchitect 也可见。

```
候选 / 异常进入队列 → Reviewer 查看证据和上下文 → 批准/修正/拒绝 → quality_state 更新
```

inbox 分四类：

| 类型 | 触发 | 处理动作 |
|---|---|---|
| 待审 | 新候选事实 quality_state=unverified | 批准 / 修正 / 拒绝 |
| 冲突 | 同 identity 异源异值 | 裁决取哪个值 |
| 断链 | 应有属性/关系无来源 | 触发采集补任务 |
| 规则失败 | 规则触发但未通过校验 | 调整规则参数或修正事实 |

核心内容：
- 队列优先级（P0 冲突 > P1 缺证据 > P2 不确定 > P3 抽检）
- 详情面板（候选值、原始证据、模型意见、冲突对比、已有事实）
- 批量操作（批量批准/拒绝）
- 修正操作（修改候选值后批准）
- 统计（通过率、修正率、拒绝率、平均处理时间、积压量）

跳转：点开具体异常项 → 跳到业务版图实例视图的对应实例 360°，承载"上下文回路条 + 单条裁决"的复合操作。处理完毕回到 inbox 处理下一项。

边界：不直接改 Registry，审核决定后由 [事实入库] ReviewDecision Handler 执行写入。

#### 2.5.3 三类审核的去向区分

异常 inbox 是数据审核的承载点，与本体审核、治理审核保持解耦：

| 审核类型 | 对象 | 操作主体 | 落在哪 |
|---|---|---|---|
| 数据审核 | 事实 / 关系 / 属性值（实例层） | Reviewer | 飞轮治理 → 异常 inbox |
| 本体审核 | EntityType 契约变更（类型层） | DataArchitect | 业务版图 → 本体审批面板 |
| 治理审核 | 飞轮候选（场景候选 / 资产候选 / 治理动作） | FDE | 飞轮治理 → 候选审议 |

事实入库走 `quality_state=unverified` 入 Registry，不阻塞写入。Reviewer 在 inbox 异步推进 quality_state，与本体审核完全解耦。

#### 2.5.4 缺口归因与本体候选

将 GapSignal、采集失败、推理失败、冲突模式等运行信号，归因到缺失或错误的 EntityType / Property / Relation / Rule，生成 OntologyCandidate。FDE 在此审议候选，确认后送 DataArchitect 审批（落到业务版图骨架视图的本体审批面板）。

#### 2.5.5 数据资产清单

沉淀飞轮运行过程中产出的可复用数据资产：ScenarioFeedbackDataset、OntologyFeedbackDataset、Skill/Action Dataset、Query Dataset、Review Dataset 等。FDE 可命名、归档、复用。资产仅作为 WorkbenchSnapshot 存储，不进入 L0 本体。

#### 2.5.6 治理动作执行

按归因结果派发动作到对应模块：补采任务给 [采集适配]、本体变更给 [本体引擎]、审核加权给 [事实入库] 审核子系统。每个动作有 owner、SLA、状态跟踪，闭环回飞轮 dataset。

---

## 3. 认知引擎

### 3.1 认知中心分析引擎

认知中心分析引擎是 Harvest 内部的本体化数据资产分析引擎。它有**两族分析单元**，共用同一套八维分析契约：

| 分析族 | 分析单元 | 回答的问题 | 哲学相位 | 呈现位 |
|---|---|---|---|---|
| **场景族**（域） | 业务场景 Scenario | 事实够不够支撑**这个业务场景**被销售应用或 Agent 消费 | 问 | 业务场景详情 `ScenarioDetailView.analysis` |
| **平台自省族**（自省） | 平台自身的一条能力 / 健康维度 | 平台**这条能力本身**健不健康、可不可信 | 理 / 事 / 痕 / 转 | 锚回业务因果后，在版图骨架健康度、场景支撑能力面板、飞轮治理中显现 |

两族的关系是**互补**而非并列：场景族回答"业务问题答得了吗"，平台自省族回答"答不了的话，是平台哪条能力塌了"。平台自省族不是技术指标大屏——它的每一条结论都必须锚回业务因果（影响哪些场景就绪度、哪些 EntityType、哪些能力投影），否则不允许独立呈现（见 [ADR-008](#42-adr-008-能力不设独立页面)）。

两族都遵守同一组边界：不生产事实、不直接存储事实、不调用 LLM、不替代 OAG、不提供 Agent 状态运行时。引擎读取 [本体契约]、[事实消费]、[溯源治理]、[采集适配]、[事实入库]、[业务推理] 暴露的读取契约，把依赖的本体、事实、关系、来源、证据、质量状态和消费记录聚合为稳定的分析输出。原始数据由各模块负责，引擎只做**跨模块综合**——产出"为什么 + 成熟度/就绪度 + 建议"，不在自己内部把别人的底层数据再查一遍。

**就绪度的两种语义**：八维中的"就绪度"是分析的收敛指标，两族取义不同——

- 场景族 `readiness`：事实**够不够支撑场景被消费**（ready / partial / blocked / unmeasured）
- 平台自省族 `maturity`：平台**这条能力本身可不可信、可不可用**（mature / developing / fragile / unmeasured）

八维契约统一，但 `算法` 与 `就绪度口径` 由每条分析单元各自定义，不照搬场景族的加权公式。


#### 3.1.2 平台自省族：平台能力健康分析

平台自省族回答与场景族互补的另一半问题：当某个业务场景答不了时，**是平台哪条能力塌了**。它的分析单元不是某个业务场景，而是**平台自身的一条能力或健康维度**。

##### 为什么平台族不是技术大屏

[ADR-008](#42-adr-008-能力不设独立页面) 当初拒绝独立能力页，理由是防止技术指标脱离业务因果链独立存在（Grafana 陷阱）。平台自省族不推翻这条原则，而是给它加一道闸门：**平台族的每一条分析都必须锚回业务因果**，携带 `affects_scenarios / affects_entity_types / affects_capabilities` 三类锚点中的至少一类，否则不允许呈现。这样"本体健康度""数据源健康度""飞轮闭环率"就不再是孤立的平台仪表盘，而是"这条平台能力塌了会让哪些业务场景降级"的因果起点。

##### 平台自省能力目录（按四象推导）

平台自省的分析单元贴在四象（理 / 事 / 痕 / 转）上推导，不是拍脑袋枚举。每条能力的原始数据都来自既有模块，平台族只做跨模块综合：

| 相 | 能力标识 | 分析单元 | 回答什么 | 主缺口类型 | 原始数据来源 | 阶段 |
|---|---|---|---|---|---|---|
| 理 | `ontology-health` | 模型包 / EntityType | 模型完不完整、孤儿类型、缺哪些属性/关系/规则 | `definition_gap` `orphan_type` `rule_gap` | [本体契约] | **P1** |
| 事 | `source-supply-health` | Source | 来源断没断、新不新鲜、source→EntityType 供给链覆盖谁 | `source_gap` `staleness_gap` | [采集适配] | **P1** |
| 事 | `fact-quality-health` | EntityType / Property | verified/conflict 分布、冲突热点、审核积压 | `quality_gap` `conflict_gap` | [事实入库] | P2 |
| 事 | `lineage-traceability` | Lineage roll-up | 多少事实没证据、链断在哪、可回钻率 | `evidence_gap` `lineage_break` | [溯源治理] | P2 |
| 痕 | `consumption-health` | QueryView / 消费链 | OAG 查询失败率、query miss 模式、推理失败归因 | `consumption_gap` `query_miss` | [业务推理] / [事实消费] | P2 |
| 痕 | `capability-emergence` | CapabilityProjection | 系统能稳定做什么、靠什么、证据、缺口 | `capability_degraded` | 综合（见 §3.5） | P2 |
| 转 | `flywheel-health` | 飞轮闭环本身 | 候选→审批→apply→验证 流转率、卡在哪一相 | `flywheel_stall` | [认知中心] 飞轮 dataset | **P1** |

排除项：本体演进**影响分析**（ImpactAnalysis）归 [本体引擎]（见 [§3.4](#34-本体微调引擎)），认知中心只消费展示，平台自省族不抢这块能力。

##### 三条边界铁律

平台自省族成立的前提是三条铁律写死，否则它会退化成重复造轮子的技术大屏：

1. **只做跨模块综合**：原始数据各模块负责（采集给 SupplyRun、入库给 quality、溯源给 finding……），平台族只产出"为什么 + 成熟度 + 建议"，不在自己内部把别人的底层数据再查一遍。
2. **只读 + 产候选**：不碰 L0/L1，缺口一律转 OntologyCandidate / 补采任务 / 审核任务，回飞轮治理走正式流程。
3. **锚回因果**：每条输出必带 `affects_scenarios / affects_entity_types / affects_capabilities` 中至少一类锚点，不带锚点的纯技术指标不予呈现。

##### 平台族八维契约

平台族复用场景族的八维基座，仅替换两个字段：`scenario` → `capability`（被分析的平台能力），`readiness` → `maturity`（这条能力本身的成熟度）。其余六维（算法、所需数据、输出含新鲜度、质量、缺口归因、AI 建议）语义一致。

```go
type CapabilityHealthView struct {
    Capability    CapabilityExplanation `json:"capability"`
    Algorithm     AnalysisAlgorithm     `json:"algorithm"`
    RequiredData  []AnalysisRequiredData `json:"required_data"`
    OutputFormat  AnalysisOutputFormat  `json:"output_format"`
    Maturity      CapabilityMaturity    `json:"maturity"`    // ← 取代 readiness
    Quality       QualitySummary        `json:"quality"`
    Gaps          []GapItemView         `json:"gaps"`
    AISuggestions []AISuggestion        `json:"ai_suggestions"`
    // 锚回因果：平台族强制，场景族隐含
    AffectsScenarios    []string `json:"affects_scenarios"`
    AffectsEntityTypes  []string `json:"affects_entity_types"`
    AffectsCapabilities []string `json:"affects_capabilities"`
}
```

`maturity` 的通用语义（具体口径每条能力各自定义，不照搬场景族加权公式）：

| 状态 | 含义 |
|---|---|
| `mature` | 这条平台能力稳定可信，依赖它的场景可放心消费 |
| `developing` | 能力基本可用但存在局部短板，依赖它的场景应提示并降级 |
| `fragile` | 能力存在关键缺口，依赖它的场景应判定 blocked |
| `unmeasured` | 缺少计算所需的快照或读接口，无法评估 |

下面 Phase 1 先落三条最不重叠、最能验证模板通用性的能力：`ontology-health`、`source-supply-health`、`flywheel-health`。其余四条（`fact-quality-health` / `lineage-traceability` / `consumption-health` / `capability-emergence`）标 Phase 2，待与对应模块的读取契约对齐后逐条展开。

#### 平台能力：本体健康分析

##### 场景说明

本体健康分析（`ontology-health`）回看平台**理**的一面：当前租户启用的模型包，其本体结构作为"业务世界的可能性边界"是否完整、自洽、被充分使用。它不评估事实有多少（那是数据源供给和事实质量的事），只评估**骨架本身**——EntityType 定义是否完整、有没有从不被关系连接的孤儿类型、有没有定义了却从无实例的空类型、规则有没有覆盖该判断的属性。面向 FDE 和 DataArchitect，是业务版图骨架视图健康度徽标背后的计算引擎。

| 项 | 内容 |
|---|---|
| 能力标识 | `ontology-health` |
| 分析单元 | 模型包 / EntityType |
| 业务目标 | 判断本体骨架是否完整、自洽、被充分引用，定位结构缺口并产候选 |
| 依赖输入 | EntityTypeDef、PropertyDef、RelationDef、LogicDef（[本体契约]）+ 实例计数（[事实消费] 聚合） |
| 消费入口 | 业务版图骨架视图健康度徽标、飞轮治理缺口归因、OntologyCandidate 生成 |

##### 算法逻辑

```text
1. 通过 [本体契约] 拉取当前租户启用模型包的 EntityTypeDef / PropertyDef / RelationDef / LogicDef 快照。
2. 定义完整度 definition_completeness：
   每个 EntityType 是否具备 identity、natural_language_definition、至少一个 structural 属性。
3. 引用率 reference_rate：
   被至少一条 RelationDef 作为 source 或 target 引用的 EntityType 占比（孤儿类型拉低此项）。
4. 反向关系完备 relation_symmetry：
   声明了方向性的 RelationDef，其反向可达性是否在骨架内闭合。
5. 规则覆盖 rule_coverage：
   带 invariant / 判断语义的属性中，有对应 LogicDef 覆盖的占比。
6. 空类型检测：定义存在但 [事实消费] 实例计数为 0 的 EntityType（不直接扣分，进 gaps 观察）。
7. 汇总为 maturity_score，映射 mature / developing / fragile / unmeasured。
8. 对孤儿类型、缺定义、缺规则、空类型生成 gaps，并锚回受影响的场景与能力。
9. 基于 gaps 生成 OntologyCandidate 或本体微调建议。
```

成熟度计算口径（本条能力专属，不照搬场景族加权）：

```text
maturity_score =
  definition_completeness * 0.35 +
  reference_rate          * 0.25 +
  relation_symmetry       * 0.20 +
  rule_coverage           * 0.20

score >= 0.85 → mature
score >= 0.60 → developing
score <  0.60 → fragile
缺少模型包快照 → unmeasured
```

##### 所需数据

| 数据类别 | 必需数据 | 来源模块 | 用途 |
|---|---|---|---|
| 本体定义 | EntityTypeDef、PropertyDef、RelationDef、LogicDef | [本体契约] | 计算定义完整度、引用率、反向关系、规则覆盖 |
| 模型包元信息 | 启用模型包 id / version、cognitive_domain 划分 | [本体契约] / WorkbenchSnapshot | 确定分析范围与分区 |
| 实例计数 | 每个 EntityType 的实例数（仅计数，不取明细） | [事实消费] OAG 聚合 | 检测空类型 |
| 场景绑定 | scenario.related_entity_types | WorkbenchSnapshot | 锚回受影响场景 |
| 能力绑定 | CapabilityProjection.ontology_dependencies | WorkbenchSnapshot | 锚回受影响能力 |

##### 输出格式（包含数据新鲜度）

```json
{
  "analysis": {
    "capability": {
      "capability_id": "ontology-health",
      "title": "本体健康分析",
      "phase": "理",
      "description": "评估当前模型包本体骨架的完整度、自洽性与引用充分度。",
      "analysis_unit": "model_pack",
      "target": {"model_pack": "sales-car-sop", "version": "0.1.0"}
    },
    "algorithm": {
      "name": "ontology_health_weighted_score",
      "version": "v1",
      "formula": "definition_completeness*0.35 + reference_rate*0.25 + relation_symmetry*0.20 + rule_coverage*0.20"
    },
    "required_data": [
      {"kind": "ontology_def", "required": ["EntityTypeDef", "RelationDef", "LogicDef"], "source": "本体契约快照"},
      {"kind": "instance_count", "required": ["per_entity_type_count"], "source": "OAG 聚合"}
    ],
    "output_format": {
      "format": "application/json",
      "fields": ["capability", "algorithm", "required_data", "output_format", "maturity", "quality", "gaps", "ai_suggestions"],
      "freshness": {
        "analysis_time": "2026-06-01T10:00:00Z",
        "latest_source_time": "2026-06-01T09:30:00Z",
        "mode": "snapshot_projection",
        "cycle": "on_modelpack_change",
        "trigger": "modelpack_updated | manual_refresh",
        "ttl_seconds": 3600,
        "stale": false
      }
    },
    "maturity": {
      "score": 0.78,
      "state": "developing",
      "definition_completeness": 0.92,
      "reference_rate": 0.74,
      "relation_symmetry": 0.70,
      "rule_coverage": 0.68
    },
    "quality": {
      "entity_types": 13,
      "with_definition": 13,
      "orphan_types": 2,
      "empty_types": 1,
      "rules": 7,
      "state": "developing"
    },
    "gaps": [
      {
        "type": "orphan_type",
        "reason": "SalesTool 未被任何关系连接，SalesActivity uses 关系未在骨架闭合。",
        "anchor": {"type": "entity_type", "id": "SalesTool"},
        "suggested_action": {"action_type": "add_relation", "target": "uses"}
      },
      {
        "type": "rule_gap",
        "reason": "SalesActivity.voice_prompt 有长度不变式但缺独立 LogicDef 覆盖。",
        "anchor": {"type": "property", "id": "SalesActivity.voice_prompt"},
        "suggested_action": {"action_type": "add_rule", "target": "RULE-SALES-VOICE-PROMPT-LENGTH"}
      }
    ],
    "affects_scenarios": ["lead-followup"],
    "affects_entity_types": ["SalesTool", "SalesActivity"],
    "affects_capabilities": ["关系发现"],
    "ai_suggestions": [
      {
        "priority": "medium",
        "title": "为孤儿类型 SalesTool 补关系",
        "reason": "孤儿类型无法参与关系推理，会让依赖工具链路的场景召回不全。",
        "action_type": "add_relation",
        "target": "SalesTool.uses",
        "owner_hint": "FDE / DataArchitect",
        "confidence": 0.8
      }
    ]
  }
}
```

##### 就绪度（成熟度）

| 状态 | 判断 |
|---|---|
| `mature` | 定义完整、引用充分、反向关系闭合、规则覆盖到位，骨架可放心承载场景 |
| `developing` | 定义基本完整，但存在孤儿类型、规则缺口或反向关系断点，需 FDE 校准 |
| `fragile` | 大量孤儿/空类型或核心规则缺失，骨架不足以支撑可信推理 |
| `unmeasured` | 模型包快照缺失，无法计算 |

##### 质量状态

本能力的"质量"描述骨架结构本身的健康分布（定义齐备数、孤儿数、空类型数、规则数），不涉及事实可信度——事实可信由 `fact-quality-health`（P2）负责，两者不重叠。

##### 缺口归因

| 条件 | 缺口类型 | 建议动作 |
|---|---|---|
| EntityType 缺 identity 或定义 | `definition_gap` | 补本体定义，发 OntologyCandidate |
| EntityType 不被任何关系引用 | `orphan_type` | 补关系或确认是否应删除 |
| 判断属性无对应 LogicDef | `rule_gap` | 新增校验/判断事理 |
| 定义存在但实例数为 0 | `empty_type` | 检查采集是否缺失，或确认类型是否冗余 |
| 方向关系反向不可达 | `relation_break` | 补反向关系定义 |

##### AI 建议

AI 建议由规则化归因产出，Harvest 内不调 LLM；自然语言润色留给 Claw 外部。每条建议都锚回受影响的场景或能力，并指向飞轮治理的对应入口。

| 优先级 | 建议 | 触发条件 | 治理入口 |
|---|---|---|---|
| high | 补关键 EntityType 定义 | `definition_gap` 命中核心类型 | 飞轮治理 → OntologyCandidate |
| medium | 为孤儿类型补关系 | `orphan_type` 且该类型被某场景引用 | 业务版图骨架视图微调 |
| medium | 补判断规则 | `rule_gap` 命中带不变式的属性 | 飞轮治理 → OntologyCandidate |
| low | 标记空类型为观察对象 | `empty_type` 且不影响主场景 | 业务版图骨架视图 |

#### 平台能力：数据源供给健康

##### 场景说明

数据源供给健康（`source-supply-health`）回看平台**事**的供给侧：每个已接入的数据源是否还在正常供给、供给的数据新不新鲜、它沿 `source → EntityType → 场景` 这条链覆盖了谁。它关注的是"水龙头"而不是"水质"——某个源断供或长期不更新，下游哪些 EntityType 会缺数据、哪些场景会因此降级。面向 DataOps 和 FDE，是首页业务孪生来源条带和场景支撑能力面板"数据供给"环节背后的引擎。

| 项 | 内容 |
|---|---|
| 能力标识 | `source-supply-health` |
| 分析单元 | Source（数据源） |
| 业务目标 | 判断数据源是否持续供给、是否新鲜、供给链覆盖哪些 EntityType 与场景 |
| 依赖输入 | SupplyRun、SkillRunTrace、增量状态、source→EntityType 供给映射（[采集适配]） |
| 消费入口 | 首页来源条带、场景支撑能力面板"数据供给"、飞轮治理补采候选 |

##### 算法逻辑

```text
1. 通过 [采集适配] 拉取每个已接入 source 的最近 SupplyRun、SkillRunTrace 和增量状态。
2. 覆盖率 coverage：该源声明供给的 EntityType 中，最近一个采集周期内实际产出候选的占比。
3. 成功率 success_rate：最近 N 次 SupplyRun 的成功比例（失败、超时、凭证失效计为失败）。
4. 新鲜度 freshness：最近成功采集时间与该源 SLA 周期的比值，超期拉低此项。
5. 沿 source→EntityType 供给映射，标注每个源覆盖的 EntityType 及其在各场景中的角色。
6. 汇总为 maturity_score，映射 mature / developing / fragile / unmeasured。
7. 对断供、超期、覆盖缺失生成 gaps，并锚回受影响的 EntityType 与场景。
8. 基于 gaps 生成补采任务或来源修复建议。
```

成熟度计算口径（本条能力专属）：

```text
maturity_score =
  coverage      * 0.40 +
  success_rate  * 0.35 +
  freshness     * 0.25

score >= 0.85 → mature
score >= 0.60 → developing
score <  0.60 → fragile
无 SupplyRun 记录 → unmeasured
```

##### 所需数据

| 数据类别 | 必需数据 | 来源模块 | 用途 |
|---|---|---|---|
| 采集运行 | SupplyRun（状态、时间）、SkillRunTrace、增量状态 | [采集适配] | 计算成功率、新鲜度 |
| 供给映射 | source → EntityType / Property 覆盖声明 | [采集适配] | 计算覆盖率、构建供给链 |
| 本体范围 | 受供给的 EntityType 列表 | [本体契约] | 确定覆盖分母 |
| 场景绑定 | scenario.related_entity_types | WorkbenchSnapshot | 锚回受影响场景 |
| 能力绑定 | CapabilityProjection.data_dependencies.sources | WorkbenchSnapshot | 锚回受影响能力 |

##### 输出格式（包含数据新鲜度）

```json
{
  "analysis": {
    "capability": {
      "capability_id": "source-supply-health",
      "title": "数据源供给健康",
      "phase": "事",
      "description": "评估数据源的持续供给、新鲜度与供给链覆盖。",
      "analysis_unit": "source",
      "target": {"source_id": "crm_export", "source_name": "门店 CRM 导出"}
    },
    "algorithm": {
      "name": "source_supply_health_weighted_score",
      "version": "v1",
      "formula": "coverage*0.40 + success_rate*0.35 + freshness*0.25"
    },
    "required_data": [
      {"kind": "supply_run", "required": ["status", "finished_at", "incremental_state"], "source": "采集适配读接口"},
      {"kind": "supply_map", "required": ["source_to_entity_type"], "source": "采集适配供给声明"}
    ],
    "output_format": {
      "format": "application/json",
      "fields": ["capability", "algorithm", "required_data", "output_format", "maturity", "quality", "gaps", "ai_suggestions"],
      "freshness": {
        "analysis_time": "2026-06-01T10:00:00Z",
        "latest_source_time": "2026-06-01T08:00:00Z",
        "mode": "snapshot_projection",
        "cycle": "on_supplyrun_finished",
        "trigger": "datasource_run_finished | manual_refresh",
        "ttl_seconds": 600,
        "stale": false
      }
    },
    "maturity": {
      "score": 0.66,
      "state": "developing",
      "coverage": 0.80,
      "success_rate": 0.60,
      "freshness": 0.55
    },
    "quality": {
      "covered_entity_types": ["SalesBusinessItem", "SalesDataField"],
      "last_success_at": "2026-06-01T08:00:00Z",
      "sla_cycle": "2h",
      "recent_failures": 2,
      "state": "developing"
    },
    "gaps": [
      {
        "type": "staleness_gap",
        "reason": "CRM 导出最近一次成功采集距今超过 SLA 周期 2h，客户联系方式事实可能滞后。",
        "anchor": {"type": "datasource", "id": "crm_export"},
        "suggested_action": {"action_type": "repair_source", "target": "crm_export"}
      }
    ],
    "affects_scenarios": ["lead-followup", "dealer-lead-coverage"],
    "affects_entity_types": ["SalesBusinessItem"],
    "affects_capabilities": ["企业画像"],
    "ai_suggestions": [
      {
        "priority": "high",
        "title": "修复 CRM 导出采集链路",
        "reason": "来源超期会让线索跟进和经销商覆盖两个场景的事实新鲜度下降。",
        "action_type": "repair_source",
        "target": "crm_export",
        "owner_hint": "DataOps / 采集负责人",
        "confidence": 0.86
      }
    ]
  }
}
```

##### 就绪度（成熟度）

> **这套供给健康的本质是"对齐探针"，不是运维监控指标。** 每次 SupplyRun 的读数测的是两种对齐：新鲜度/断供测 **事实与现实是否还对得上**（源还在不在、数据够不够新）；抽取命中率/字段增删测 **事实与本体契约是否还对得上**（源多出一列契约没有 = 本体 gap，源少一列 = 供给断）。所以健康降级不是"机器坏了"，是"认知与世界出现错位"——它和推理失败（事理与事实错位）同级，是飞轮的一类进水口。就绪度状态正是这种对齐度的外显。

| 状态 | 判断 |
|---|---|
| `mature` | 覆盖充分、采集稳定、数据新鲜，下游场景可放心依赖 |
| `developing` | 供给基本可用，但成功率或新鲜度存在短板，下游应提示滞后 |
| `fragile` | 断供、凭证失效或长期超期，下游场景应判定相关事实不可用 |
| `unmeasured` | 无 SupplyRun 记录，无法评估 |

##### 质量状态

本能力的"质量"描述供给运行态（覆盖的 EntityType、最近成功时间、SLA 周期、近期失败数），不裁决采集出来的事实是否可信——可信由 [事实入库] TrustGate 负责。

##### 缺口归因

| 条件 | 缺口类型 | 建议动作 |
|---|---|---|
| 源声明供给但本周期无候选产出 | `source_gap` | 检查 skill 配置或触发补采 |
| 最近成功采集超过 SLA 周期 | `staleness_gap` | 修复采集链路或调整调度 |
| 凭证失效 / 连接失败 | `source_gap` | 修复数据源凭证 |
| 某 EntityType 无任何源覆盖 | `coverage_gap` | 接入新数据源 |
| 源出现契约未声明的新字段 / 字段消失（schema 漂移） | `ontology_gap` | 归因到本体候选：补属性或确认弃用，送飞轮治理 |

##### AI 建议

| 优先级 | 建议 | 触发条件 | 治理入口 |
|---|---|---|---|
| high | 修复来源采集链路 | `source_gap` / `staleness_gap` 且影响多个场景 | 采集适配运行记录 |
| high | 接入缺失来源 | `coverage_gap` 命中核心 EntityType | 飞轮治理 → 补采候选 |
| medium | 调整采集调度周期 | 反复轻微超期 | 采集适配调度配置 |
| low | 标记低频源为观察对象 | 超期但不影响主场景 | 运营看板 |

#### 平台能力：飞轮闭环健康

##### 场景说明

飞轮闭环健康（`flywheel-health`）回看平台**转**的一面：知识飞轮"运行事实 → 信号/缺口 → 候选 → 审批 → apply → 业务验证"这条闭环到底转没转起来、卡在哪一相。它不评估单条候选的对错（那是异常 inbox 和本体审批的事），而是评估**闭环的流转健康**——候选生成了有没有人审、审了有没有 apply、apply 了有没有回到业务验证。这是最纯粹的平台自省能力，目前在各模块都无归属。面向 FDE，是飞轮治理总览健康度背后的引擎。

| 项 | 内容 |
|---|---|
| 能力标识 | `flywheel-health` |
| 分析单元 | 飞轮闭环（按候选类型分相） |
| 业务目标 | 判断飞轮各相的流转率，定位闭环卡点 |
| 依赖输入 | OntologyCandidate / ScenarioFeedbackRecord / OntologyFeedbackRecord / ReviewDecision / ValueDataCandidate（[认知中心] 飞轮 dataset） |
| 消费入口 | 飞轮治理总览健康度、角色专属面板待办、FDE 运营复盘 |

##### 算法逻辑

```text
1. 拉取飞轮各相计数：信号/缺口产出数、候选生成数、进入审批数、apply 数、验证闭环数。
2. 生成率 generation_rate：运行信号转化为候选的比例（信号没变候选 = 飞轮没起步）。
3. 审批流转率 review_throughput：候选进入审批并被裁决的比例（积压拉低此项）。
4. apply 率 apply_rate：裁决通过的候选实际 apply 到骨架/事实的比例。
5. 验证闭环率 validation_rate：apply 后回到业务验证（场景就绪度回升或复用证据）的比例。
6. 计算各相停留时长，定位最长卡点相位。
7. 汇总为 maturity_score，映射 mature / developing / fragile / unmeasured。
8. 对停滞相位生成 gaps，并锚回积压所影响的场景与能力演进。
9. 基于卡点生成派工、扩审或流程调整建议。
```

成熟度计算口径（本条能力专属，按相位串联取乘积——任何一相塌陷都让整体闭环失效）：

```text
maturity_score =
  generation_rate * review_throughput * apply_rate * validation_rate

score >= 0.70 → mature
score >= 0.40 → developing
score <  0.40 → fragile
无飞轮 dataset → unmeasured
```

##### 所需数据

| 数据类别 | 必需数据 | 来源模块 | 用途 |
|---|---|---|---|
| 信号/缺口 | OperationalSignal、CapabilityGap、GapSignal 计数 | [认知中心] 飞轮 dataset / [业务推理] | 计算生成率分母 |
| 候选 | OntologyCandidate、ScenarioCandidate、ValueDataCandidate 状态分布 | [认知中心] 飞轮 dataset | 计算各相流转 |
| 裁决 | ReviewDecision、OntologyFeedbackRecord、ScenarioFeedbackRecord | [事实入库] / [认知中心] | 计算审批流转率、apply 率 |
| 验证 | apply 后的场景就绪度回升、能力复用证据 | 场景族分析结果 / WorkbenchSnapshot | 计算验证闭环率 |
| 相位时长 | 各相进入/离开时间戳 | [认知中心] 飞轮 dataset | 定位卡点 |

##### 输出格式（包含数据新鲜度）

```json
{
  "analysis": {
    "capability": {
      "capability_id": "flywheel-health",
      "title": "飞轮闭环健康",
      "phase": "转",
      "description": "评估知识飞轮各相流转率，定位闭环卡点。",
      "analysis_unit": "flywheel_loop",
      "target": {"candidate_type": "ontology_candidate"}
    },
    "algorithm": {
      "name": "flywheel_throughput_product_score",
      "version": "v1",
      "formula": "generation_rate * review_throughput * apply_rate * validation_rate"
    },
    "required_data": [
      {"kind": "candidate_stats", "required": ["state_distribution", "phase_timestamps"], "source": "飞轮 dataset"},
      {"kind": "review_decision", "required": ["ReviewDecision", "FeedbackRecord"], "source": "事实入库 / 认知中心"}
    ],
    "output_format": {
      "format": "application/json",
      "fields": ["capability", "algorithm", "required_data", "output_format", "maturity", "quality", "gaps", "ai_suggestions"],
      "freshness": {
        "analysis_time": "2026-06-01T10:00:00Z",
        "latest_source_time": "2026-06-01T09:45:00Z",
        "mode": "snapshot_projection",
        "cycle": "1h",
        "trigger": "candidate_state_changed | review_decided | manual_refresh",
        "ttl_seconds": 1800,
        "stale": false
      }
    },
    "maturity": {
      "score": 0.34,
      "state": "fragile",
      "generation_rate": 0.80,
      "review_throughput": 0.50,
      "apply_rate": 0.95,
      "validation_rate": 0.90,
      "bottleneck_phase": "review"
    },
    "quality": {
      "signals": 120,
      "candidates": 96,
      "in_review": 48,
      "applied": 45,
      "validated": 41,
      "avg_review_wait_hours": 72,
      "state": "developing"
    },
    "gaps": [
      {
        "type": "flywheel_stall",
        "reason": "候选审批流转率仅 0.5，48 条候选平均积压 72h，飞轮卡在审批相。",
        "anchor": {"type": "flywheel_phase", "id": "review"},
        "suggested_action": {"action_type": "balance_review_load", "target": "review_queue"}
      }
    ],
    "affects_scenarios": ["lead-followup", "vehicle-interest-insight"],
    "affects_entity_types": [],
    "affects_capabilities": ["关系发现", "企业画像"],
    "ai_suggestions": [
      {
        "priority": "high",
        "title": "缓解本体候选审批积压",
        "reason": "审批相是当前飞轮唯一卡点，积压会拖慢所有依赖本体演进的场景改进。",
        "action_type": "balance_review_load",
        "target": "review_queue",
        "owner_hint": "FDE / DataArchitect",
        "confidence": 0.88
      }
    ]
  }
}
```

##### 就绪度（成熟度）

| 状态 | 判断 |
|---|---|
| `mature` | 四相都顺畅流转，信号能持续转化为已验证的演进 |
| `developing` | 闭环能转但某一相偏慢，演进有延迟但不致停滞 |
| `fragile` | 某一相近乎停滞（积压、无人 apply、无验证），飞轮实质未闭合 |
| `unmeasured` | 无飞轮 dataset，无法评估 |

##### 质量状态

本能力的"质量"描述飞轮各相的存量与等待时长（信号数、候选数、在审数、已 apply、已验证、平均审批等待），用于直观看出卡点，不裁决单条候选的对错。

##### 缺口归因

| 条件 | 缺口类型 | 建议动作 |
|---|---|---|
| 信号多但候选少 | `flywheel_stall`（生成相） | 检查归因引擎是否漏转候选 |
| 候选积压、审批流转率低 | `flywheel_stall`（审批相） | 均衡审核负载或扩充 Reviewer |
| 裁决通过但 apply 率低 | `flywheel_stall`（apply 相） | 检查本体引擎 ApplyChange 是否阻塞 |
| apply 后无业务验证回升 | `flywheel_stall`（验证相） | 复核场景就绪度是否真实改善 |

##### AI 建议

| 优先级 | 建议 | 触发条件 | 治理入口 |
|---|---|---|---|
| high | 缓解审批积压 | 审批相停滞且积压影响多场景 | 飞轮治理 → 候选审议 / 角色面板 |
| high | 修复 apply 阻塞 | apply 率低且裁决已通过 | 本体引擎 ApplyChange |
| medium | 复核漏转候选 | 生成相停滞、信号未转候选 | 飞轮分析引擎归因复核 |
| medium | 复核验证回升 | 验证相停滞 | 场景族就绪度复算 |

#### 实现结构

物理模块放在 Harvest 的 `cognitive` 内部，HTTP 层保持薄封装：

```text
cognitive/
  engine.go          # AnalysisEngine 门面，统一暴露两族分析与下钻投影
  types.go           # 两族共用的 AnalysisView 八维基座及页面级 request / response
  twin.go            # 首页孪生投影，作为场景入口和筛选数据
  scenario.go        # 场景族分析，承载 ScenarioDetailView.analysis
  capability.go      # 平台自省族分析，承载 CapabilityHealthView（含 affects_* 锚点）
  instance.go        # 实体详情、邻域、证据等场景下钻视图
  score.go           # 两族共用的就绪度/成熟度、覆盖率、质量分、缺口归因、AI 建议计算
  handlers.go        # HTTP handler，薄层调用 engine
```

构建规则：

1. 认知引擎有两族分析单元：场景族（业务场景）输出 `ScenarioDetailView.analysis`；平台自省族（平台能力）输出 `CapabilityHealthView`。首页、版图、实例、邻域和证据接口只是入口或下钻投影。
2. 两族复用同一套八维契约：场景内部完整描述说明、算法、数据、输出含新鲜度、就绪度（场景=readiness / 平台=maturity）、质量、缺口和建议；平台族额外强制携带 `affects_scenarios / affects_entity_types / affects_capabilities` 锚点。
3. 平台自省族只做跨模块综合，不重复查底层数据；不碰 L0/L1，缺口一律转候选回飞轮治理；无锚点的纯技术指标不予呈现。
4. 认知引擎只依赖读取型 port，不直接操作底层数据库、对象存储和外部运行时。
5. `handlers.go` 只解析请求、调用引擎、映射错误，不承载统计和归因逻辑。
6. `engine.go` 负责统一编排，`scenario.go` / `capability.go` 分别承载两族分析，`score.go` 承载评分、归因和建议口径；每条分析单元的算法与就绪度口径各自定义，不照搬场景族加权。
7. 所有输出都是页面级 ViewModel，不新增事实模型，不改变事实可信状态。
8. UI 和测试只验证 `analysis` JSON，不重复实现算法。
9. 第一阶段以固定数据格式验证为主；平台族先落 `ontology-health` / `source-supply-health` / `flywheel-health` 三条，其余四条标 Phase 2；后续再补齐真实 reader、缓存和调度。

错误处理：

```go
type CognitiveErrorCode string

const (
    CognitiveErrorInvalidRequest CognitiveErrorCode = "invalid_request"
    CognitiveErrorNotFound       CognitiveErrorCode = "not_found"
    CognitiveErrorDependency     CognitiveErrorCode = "dependency_error"
    CognitiveErrorInconsistent   CognitiveErrorCode = "inconsistent_snapshot"
)
```

| 错误 | HTTP | 场景分析处理 |
|---|---|---|
| `invalid_request` | 400 | 请求缺少 tenant、scenario_id 或分页参数非法 |
| `not_found` | 404 | 场景不存在或已被 FDE 取消确认 |
| `dependency_error` | 502 | 下游读取接口不可用，返回错误而不是伪造分析 |
| `inconsistent_snapshot` | 409 | 场景依赖的模型版本与事实快照不一致 |
| unknown | 500 | 未分类异常 |

### 3.2 飞轮分析引擎

异步读取围绕本体发生的 [采集适配]—[溯源治理] 运行事实，聚合为信号、缺口、数据集、报告、快照和治理候选。

```
[采集适配]—[溯源治理] 运行数据
  → 认知引擎（聚合、归因、趋势、本体微调生成）
  → OperationalSignal / CapabilityGap / OntologyCandidate / ValueDataCandidate / WorkbenchSnapshot
  → 页面消费 + CLI 消费
```

所有输入必须能回链到客户业务本体中的 EntityType、Property、Relation、Rule、QueryView 或 Scenario。

### 3.3 数据源与飞轮输入

| 数据源模块 | 读取对象 | 本体锚点 | 飞轮输出 |
|---|---|---|---|
| [本体契约] 本体模型 | EntityTypeDef、PropertyDef、RelationDef、LogicDef、QueryView | 本体源头 | 业务本体视图、能力语义锚点、治理影响范围 |
| [采集适配] 数据供给运行时 | SupplyRun、RawEvidence、SkillRunTrace、采集失败、增量状态 | source → EntityType / Property | 数据源质量、采集缺口、Skill / Action Dataset |
| [事实入库] 业务事实入库 | Candidate、TrustGateResult、ReviewTask、ReviewDecision、Entity、RelationInstance、QualityState | Entity / Property / Relation | 审核瓶颈、冲突字段、可信事实质量、Review Dataset |
| [事实消费] OAG 消费图层 | OAGQueryResult、QueryView、RelationView、EvidenceSummary、Projection | QueryView / RelationView | Query Dataset、Retrieval Dataset、OAG 事实消费健康度 |
| [业务推理] 推理引擎 | QueryTrace、ReasoningTrace、ToolCall、Answer、ActionLog | Scenario / EntityType / Property | query failure、能力缺口、Action Dataset、业务能力证据 |
| [事实入库] 审核子系统 | RoleAssignment、Reviewer workload、SLA policy | EntityType / Property ownership | 审核运营报告、责任归属、治理候选 owner |
| [溯源治理] 血缘治理 | TraceRecord、LineageGraph、LineageHealthFinding、AuditLog、EvidenceDrilldown | ObjectRef / property_path | 血缘健康汇总、断层影响分析、事实来源追溯入口 |
| [认知中心] 人工反馈 | ScenarioFeedbackRecord、OntologyFeedbackRecord | Scenario / EntityType | 聚类模型优化、本体建议模型优化 |

### 3.4 本体微调引擎

认知引擎的子能力，负责将语义意图翻译为完整的 L2 overlay YAML。同时服务页面入口和 CLI 入口。

```
输入：语义意图（自然语言描述 或 运行缺口信号）
  → 意图理解（识别目标 EntityType、变更类型）
  → 上下文推断（从同实体已有属性模式、数据源特征推断 semantic_kind/source/pipeline/storage）
  → 生成 L2 overlay YAML 草案
  → 调用 [本体引擎] 影响分析接口
输出：OntologyCandidate（业务描述层 + YAML 技术层 + ImpactSummary）
```

影响分析能力归属 [本体引擎] 模块（ImpactAnalysis 接口），认知中心只消费其结果并展示：

| 位置 | 形式 |
|---|---|
| AI 建议卡片底部 | 一行摘要："影响 2,100 个企业实例 · 关联 3 个场景 · 有数据源可供给" |
| DataArchitect 审批面板 | 完整 ImpactSummary 表格 + YAML diff |

### 3.5 业务能力洞察模型

业务能力洞察是 AI 生成的报告视图，回答"系统在某个业务场景中能稳定完成什么任务"。它不是人工维护的 Capability Map，底层真实事实来自本体、实体、模型能力画像、Skill/SOP、Provenance、审核、评测和 QueryTrace。

| 问题 | 回答内容 |
|---|---|
| 现在系统会做什么？ | 当前可稳定完成的业务任务 |
| 靠什么做到？ | 本体版本、模型版本、Skill/SOP、工具、数据与规则 |
| 证据是什么？ | Provenance、Review、EvaluationEvidence、QueryTrace、运行成功率 |
| 哪里还不行？ | OperationalSignal 和 CapabilityGap 暴露的缺口 |
| 最近升级了什么？ | 本体字段、模型能力画像、Skill/SOP 或数据质量变化 |

### 3.6 角色专属面板

登录后首页根据角色动态显示专属操作入口和待办摘要：

| 角色 | 专属面板 | 显示内容 | 点击去向 |
|---|---|---|---|
| **DataArchitect** | 本体变更待办 | "3 个变更待审核 · 最高风险: High · 最早提交: 2天前" | 业务版图 → 本体审批面板 |
| **Reviewer** | 数据审核待办 | "47 条候选待审 · P0 冲突: 5 · SLA 即将超时: 2" | 飞轮治理 → 异常 inbox |

面板只在有待办时显示，无待办时折叠。

---

## 4. 附录

### 4.1 ADR-007 角色模型压缩

| 维度 | 决策 |
|---|---|
| 问题 | 各章节散落 15+ 角色标签，工作台无法为每个角色设计独立视角 |
| 决策 | 压缩为 6 个平台角色，按职责而非组织架构划分 |
| 理由 | 减少认知负担、简化权限矩阵、对齐 Keycloak 和 Claw |
| 约束 | 一个人可同时具有多个角色；Keycloak JWT 优先于 Claw 推断 |

### 4.2 ADR-008 能力不设独立页面

| 维度 | 决策 |
|---|---|
| 问题 | "能力运营"作为独立顶级页面，与"业务场景"高度重叠，用户无法区分 |
| 决策 | 取消独立页面，能力作为业务场景详情的钻取视图（支撑能力面板）显现 |
| 理由 | 能力是涌现属性，不是本体实体；脱离业务场景的能力指标无法被准确评估（Grafana 陷阱）；因果链不应被 tab 切断 |
| 替代方案 | (A) 独立"能力中心"页面 — 否决，因为用户无自然触发动机且与场景重叠；(B) 并入飞轮治理 — 部分采纳，反向追溯（能力变更 → 影响场景）放在飞轮治理 |
| 约束 | 能力不进入 L0 本体；CapabilityLabel 只是 FDE 命名的标签，存储在 WorkbenchSnapshot |
| 补充约束（平台自省族） | [§3.1.2](#312-平台自省族平台能力健康分析) 引入平台自省分析（本体健康、数据源供给、飞轮闭环等）。它不推翻本 ADR，而是受同一精神约束：每条平台自省分析必须携带 `affects_scenarios / affects_entity_types / affects_capabilities` 至少一类锚点，锚回业务因果后才允许呈现。**不存在脱离业务因果链的孤立技术指标大屏**——这正是本 ADR"反 Grafana 陷阱"原意的延伸，而非例外。 |

### 4.3 ADR-009 四象映射与版图吞实境

| 维度 | 决策 |
|---|---|
| 问题 | 把"实例层（事）"独立成"业务实境"工作台后，无法解决两个矛盾：(1) 殊相不可枚举——10000 个 Entity 实例没有合法的浏览入口，"业务实境" tab 进入时永远在做"凭空选殊相"的伪动作；(2) 场景到实例的"梯度下降太快"问题，靠新增中间层（战况沙盘 / 缩放画布）补救只会重复发明，因为场景的支撑能力面板已经回答了同一问题 |
| 决策 | 取消"业务实境"独立工作台，将其内容合并进"业务版图"，作为业务版图的"实例视图"；业务版图同时承担骨架视图（理）和实例视图（事）。异常 inbox 抽到飞轮治理。砍掉首页飞轮导览带 |
| 理由 | (1) 殊相只可定位、不可枚举：实例必须从骨架（共相）下钻或从场景/异常带锚点跳入，不能独立成 tab。(2) 理与事是同一对象的两个剖面：FDE 既定义骨架又交付实例，本就是一体两面，不该被切成两个工作台。(3) 衔接靠主语转换 + 上下文继承，不靠视觉缓冲：场景→实例的跳转通过 URL 锚点和上下文回路条完成，不需要中间过渡层。(4) "看"与"做"职能分离：版图保持"看"（看骨架+看实例），治理保持"做"（处理 inbox+派发动作） |
| 替代方案 | (A) 保留独立"业务实境" tab — 否决，殊相不可枚举与"独立 tab"形态冲突；(B) 改名"业务孪生" / "业务全景"统称两个工作台 — 否决，"业务版图"语义已足够，"全景"还与"业务场景"撞字；(C) 用 Spatial Canvas 缩放呈现 — 否决，类型层和实例层不在同一语义空间，缩放是 PPT 效果不是产品逻辑 |
| 约束 | 实例视图对骨架单向消费，不可反向修改；殊相不可枚举原则：实例视图永远不暴露实例列表，入口只有四条（异常 inbox / 上下文跳转 / 历史足迹 / 骨架下钻）；衔接靠"上下文回路条"承载主语转换轨迹；飞轮闭环（理→问→事→转）写进 §1.2 哲学映射，不上首页 UI |

### 4.4 术语说明

"属性业务定义"指属性的业务含义、计算规则和来源优先级的组合描述。对应 [本体契约] PropertyMetaSchema 中 `semantic_kind`、`trust`、`display.label` 的组合语义。[本体契约] 当前缺少属性级自然语言业务定义字段，建议后续补充 `business_definition: text`。

