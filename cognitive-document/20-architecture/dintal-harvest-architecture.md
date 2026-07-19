---
title: dintal-harvest 数据获取引擎架构设计
version: v2.0
status: Draft
author: DinTal 架构组
date: 2026-05-18
last_updated: 2026-07-18
---

# dintal-harvest 数据获取引擎 — 架构设计

> 声明式、本体驱动的多模态数据采集引擎。业务语义按领域发布，通过 SemanticContract 与 CrossDomainLink 交换；模型包只负责装载兼容的领域版本和配套资源，引擎代码保持行业无关。Entity Registry 作为统一关联层，联邦管理 RAGFlow（语义检索）、GraphStore（知识图谱）、OBS（文件存储）三大底座。

---

## 架构全景

```
┌─────────────────────────────────────────────────────────────────┐
│                    DinTalClaw Runtime (Layer 2)                  │
│                  LLM / Tool / Skill / UI                        │
├─────────────────────────────────────────────────────────────────┤
│              dintal-harvest (Layer 1: 编排)                      │
│   Crawler ─→ Scheduler ─→ Extraction ─→ Gap ─→ Tool            │
├─────────────────────────────────────────────────────────────────┤
│              dintal-ontology (Layer 0: 知识平台)                 │
│   Schema ─→ Registry ─→ Provenance ─→ Validation               │
├─────────────────────────────────────────────────────────────────┤
│      Storage（逻辑种类 + adapter，按规格可换）                   │
│   registry │ graphstore │ tsdb │ ragflow │ obs                  │
│   小规格 = SQLite(实例/点值/时序/关系) + RAGFlow(经dintal-km,RAG) + OBS/湖(文件) │
└─────────────────────────────────────────────────────────────────┘
```

## 数据生命线：从原始数据到业务推理

前面两张图是"分层切面"——回答"代码跑在哪、谁看什么"。本节给的是**纵贯主线**：一条数据从外部系统进来，如何被翻译、聚合、对象化、自动落位，进而被推理消费、触发行动，最后把运行差异回流成本体的进化。看懂这条线，再回头看各层切面就不再散。

一句话定调：**我们不是在做字段配置，而是在做一个可执行、可回流、可进化的业务认知系统。** DSL 让业务知识可执行，数据回流让业务知识可进化。

```mermaid
flowchart TB
    SRC["① 原始来源<br/>CRM / ERP / 网页 / 文档 / 人工"]
    MAP["② SourceBinding 映射<br/>来源语言 → 平台语言"]
    AGG["③ Entity 聚合<br/>碎片记录 → 业务对象"]
    OBJ["④ 对象化<br/>Property 值对象 / Relation 连接对象"]
    STO["⑤ 自动存储与穿透<br/>supply×carrier×shape×usage_intent 派生 bucket"]
    LOG["⑥ Logic 推理<br/>intent 判断 · resolution 裁决"]
    ACT["⑦ Action 执行<br/>通知 / 工单 / 工作流"]
    FB["⑧ 数据回流<br/>新事实 + Gap 信号"]
    EVO["⑨ 本体进化<br/>候选 → 审核 → 改契约/数据源/模型"]

    SRC --> MAP --> AGG --> OBJ --> STO --> LOG --> ACT --> FB --> EVO
    EVO -. 修正声明 .-> MAP
    EVO -. 补全契约 .-> OBJ
    FB -. 回写候选事实 .-> STO
```

虚线 = **进化回路**：运行暴露的差异不是丢弃，而是变成修正声明、补全契约、回写候选事实的输入。这正是与传统"采集入库"系统的根本区别——传统系统数据流是单向的，我们这条线是闭环的。

### 九个环节各自做什么

| 环节 | 一句话 | 关键约束 | 落在哪个模块 |
|---|---|---|---|
| ① 原始来源 | 来源系统说的是自己的语言 | 来源字段不是本体，只是外部方言 | 外部 |
| ② SourceBinding 映射 | 把来源方言翻成平台语言 | 只负责翻译，不决定存储/推理/是否是关系；字段映射单一真相在 `field_map` | [采集适配] |
| ③ Entity 聚合 | 多源碎片聚成一个业务对象 | 以业务对象 Entity 为中心，不以表/API 为中心；身份由 `identity` 认领 | [事实入库] |
| ④ 对象化 | 值变 Property、连接变 Relation | Property 是值对象、Relation 是连接对象，两者都携带 `supply`（来历轴） | [本体契约] |
| ⑤ 自动存储与穿透 | 引擎按四轴派生落地桶 | 业务只声明 `usage_intent`+`materialization`，bucket 是派生结果，业务声明不到物理 | [事实入库] |
| ⑥ Logic 推理 | 事实说明了什么 | Logic 是判断对象，首声明 `intent`，`resolution` 默认 reasoning | [业务推理] |
| ⑦ Action 执行 | 把判断变成改变 | Action 是改变对象，推理产出的新事实必须走 L2 标准管道回写 | [业务推理] + 运行时 |
| ⑧ 数据回流 | 运行产出事实 + 暴露缺口 | 推理失败不只是"失败"，而是 Gap 信号（数据/本体/推理/模型/工具/流程） | [溯源治理] + [认知中心] |
| ⑨ 本体进化 | 把差异翻译回契约 | 任何修改先成候选，审核后由对应模块自己执行写入 | [认知中心] → [本体引擎] |

### 实例 ETL 贯通图：结构化数据怎么变成图谱实例

上面九环里，②→⑤ 这一段（映射→聚合→对象化→存储）在落地时是**一条 ETL / CDC 式运行期管线**：本体类型是它的靶子，结构化数据按映射抽取、装配成候选、裁决、写成图谱实例。但这条管线的零件横跨两个 section——容易看成两段，其实是一条线。这里把它显式串起来：

该主线的 PipelineDefinition、运行时、Checkpoint、Graph Commit 与逐算子合同，统一见[结构化知识流水线架构](sections/数据管道/结构化流水线/README.md)。总纲只保留领域接缝，不重复实现细节。

```text
  数据源 ──E──▶ 候选装配 ──T──▶ handoff / Delta ──裁决──▶ 写图实例
 ┌─────────[采集适配]─────────┐ 【接缝1】 ┌────────[本体入图]────────┐
  双通道取数    SourceBinding              TrustGate     Entity/Property/
 （离线/在线）  + AssemblyPlan              六步裁决      Relation/Provenance
                装配成候选                              节点（图数据库）

  接缝1：handoff 候选批次 ≡ Delta 文件逻辑内容（同一批次两个名字，不另立格式）
  接缝2：identity 一套规则两个时刻——setup 期预跑预览 / 运行期 TrustGate 裁决，共用 identity_fields
  接缝3：增量 cursor 跨两端——写 Delta → 摄入 ack → 推进 cursor；离线有 cursor，在线虚拟化无
```

> **边界**：这条线是「数据→图谱实例」，本体类型（schema）是约束、不在中途被建。"从数据/文档反推本体类型"是设计期的另一条线（[采集适配] 对象草案 / 文档支 [知识落锚]），不要和这条 ETL 运行期管线混。三处接缝的完整契约见 [本体入图] §3.5。

### 贯穿主线的对象化骨架

这条线之所以能闭环，是因为每一环都落在**六类一等对象**上，而不是散落的表和字段。理解这六个对象，就理解了整条线：

| 对象 | 本质 | 回答的问题 | 携带 supply |
|---|---|---|:--:|
| **Entity** | 业务对象 | 这是谁？ | — |
| **Property** | 值对象 | 这个对象有什么值？ | ✅ |
| **Relation** | 连接对象 | 这个对象连向谁？ | ✅ |
| **Logic** | 判断对象 | 这些值/连接说明了什么？ | ✅ |
| **Action** | 改变对象 | 该做什么？ | — |
| **SourceBinding** | 翻译对象 | 这些值从哪来、怎么对上？ | — |

> ⚠️ **属性不是"存储类型清单"**：业务用户看到的是属性的语义（来历、形态、用途），不是"选一个存储桶"。普通点值/时序/文件/向量/派生/关系投影/状态机/穿透/AI 候选这些**不是九种业务属性种类**，而是 `supply × carrier × shape × usage_intent` 四个正交轴派生出的落地结果。轴是声明的，桶是派生的——详见 [事实入库] 属性谱系与 [本体契约] 属性元模型。

---

## 产品核心命题：本体引力中心 × 应用投影

> **本体在左永存并演进，右边是它投影出来、面向客户稳定运行的应用。**

这是 Dintal 与传统低代码、传统 AI 应用平台的根本分歧。它不是实现细节，是整个产品的底层逻辑。

### 两态模型

```
  设计态 · AI 工作台（引力中心模型）                   运行态 · 面向客户的应用（本体的投影）
  ┌──────────────────────────────────────┐              ┌──────────────────────────────────────┐
  │                                      │              │                                      │
  │  Raw 数据 (Excel/API/文档/库)         │              │      ● 业务事件 / 客户进入             │
  │       │  多源聚合 (pipeline)          │              │            │                         │
  │       ▼                              │              │            ▼                         │
  │  ┌─────────────────────────────┐     │              │      匹配 Capability                 │
  │  │      本体（引力中心）          │     │   发布 active│            │                         │
  │  │  对象·关系·Logic·Action·     │─────────────────▶│  从「本体 + 图谱」投影                │
  │  │  Capability                  │     │   （投影成应用│            │                         │
  │  │  [draft → active → retired]  │     │              │            ▼                         │
  │  └─────────────────────────────┘     │              │      组装工作面（友好 UI · 能跑）      │
  │      ↙          ↑          ↘         │              │            │                         │
  │  知识图谱    可执行知识    双追溯       │              │            ▼                         │
  │ （翻译事实） （取代代码）  （可解释）   │              │  人操作 → 回写本体/图谱              │
  │                                      │              │                                      │
  │      〔本体自身演进：越用越准〕        │              │      面向客户的稳定应用              │
  │                                      │              │                                      │
  └──────────────────────────────────────┘              └──────────────────────────────────────┘
                    ▲                                                     │
                    └────────────── 运行信号回流（辅助参考）──────────────┘
```

### 两态对比

| | 设计态 · AI 工作台 | 运行态 · 客户应用 |
|---|---|---|
| **角色** | 引力中心本体，逻辑完全不变 | 本体投影出的实例 = 能跑的真实应用 |
| **追求** | 知识构建的合理性 | 执行可靠、面向客户友好 |
| **关系** | 本体永存、版本化演进 | 应用从本体投影，稳定服务客户 |
| **接缝** | →「发布 active 本体」往右投影 | ←「运行信号回流」往左反哺 |

### 三个关键判断

**1. 本体是引力中心，不是配置项**

传统系统把业务逻辑写在代码里，知识随版本迭代而流失。Dintal 把业务逻辑声明在本体里：对象、关系、Logic、Action、Capability 都是可版本化、可追溯、可回流的一等对象。代码是推导出来的，本体才是源头。

**2. 应用是投影，不是独立实现**

客户用到的"公文拟办应用"、"大客户流失分析应用"，不是单独开发的产品，而是本体在特定 Capability 上的投影。FDE 在 AI 工作台里建好本体，发布 active 版本，平台从本体 + 图谱里推导出应用的交互流程、数据绑定、输出格式。应用的质量上限由本体的质量决定。

**3. 运行产生信号，信号反哺本体**

客户在运行态的每一次操作——确认一个定义、补充一份材料、纠正一个草稿——都是对本体的反馈信号。这些信号经过 FDE 审核后回写到本体，让知识越用越准。这是与传统 AI 应用的本质区别：传统应用运行完就消失，Dintal 的运行沉淀成知识。

### 对产品结构的含义

```
AI 工作台（设计态）
  FDE 在这里：
  · 建对象、关系、Logic、Capability
  · 配置应用的交互流程和数据绑定
  · 发布 active 本体
          ↓ 发布
认知交付室（运行态）
  客户在这里：
  · 用已发布的应用（公文拟办 / 流失分析 / 合同风险…）
  · 补充材料、确认理解、验收结果
  · 操作产生信号
          ↓ 回流
AI 工作台（本体演进）
  FDE 审核运行信号
  · 修正定义、补全规则、调整模型
```

认知交付室不是固定功能页面，而是**已发布应用的运行容器**。它展示什么，取决于 FDE 在 AI 工作台里发布了什么。

---

## 产品分层视图

上面的"架构全景"是技术栈分层——按运行时、编排、平台、存储划分。本节是**产品语义分层**——按"理 / 事 / 痕 / 问转"划分，给出每一层的产品形态、操作主体、写入边界。两个视图互补：技术栈视图回答"代码跑在哪"，产品分层视图回答"业务上谁在看什么、改什么"。

```mermaid
flowchart TB
    subgraph L4["L4 · 认知中心 Cognitive Center  ─  问 + 转"]
        direction LR
        L4A[业务版图<br/>骨架 / 实例]
        L4B[业务场景<br/>提问 / 缺口]
        L4C[飞轮治理<br/>异常 inbox / 资产 / 候选]
        L4D[认知引擎<br/>聚类 / 归因 / Snapshot]
    end

    subgraph L3["L3 · 语义运行时 Semantic Runtime  ─  事 / 理之痕"]
        direction LR
        L3A[推理引擎<br/>Reasoning / Answer]
        L3B[规则触发<br/>Rule firing]
        L3C[行动执行<br/>Action exec]
        L3D[事件 + 状态<br/>Event / State transition]
        L3E[反馈信号<br/>Gap / Failure]
    end

    subgraph L2["L2 · 事实治理 Fact Governance  ─  事"]
        direction LR
        L2A[采集适配<br/>SupplyRun / RawEvidence]
        L2B[事实入库<br/>Candidate / TrustGate / Review]
        L2C[事实消费 OAG<br/>business_graph_query / Projection]
        L2D[溯源治理<br/>Provenance / Audit / Lineage Health]
    end

    subgraph L1["L1 · 本体注册表 Ontology Registry  ─  理"]
        direction LR
        L1A[本体契约<br/>Entity / Relation / Rule /<br/>Action / Event / State Type]
        L1B[本体封装 OSDK<br/>Snapshot / Client]
        L1C[本体引擎<br/>ImpactAnalysis / ApplyChange]
        L1D[方案市场<br/>行业本体包]
    end

    L2 -. 契约约束 .-> L1
    L3 -. 契约约束 .-> L1
    L4 -. 读契约 .-> L1

    L3 == 消费 / 写入 ==> L2
    L4 -. 读事实+血缘 .-> L2
    L4 -. 读痕迹+反馈 .-> L3

    L4 == 治理候选 ==> L1
    L4 == 审核裁决 ==> L2
    L4 == 参数调优 ==> L3
```

虚线 = **契约依赖（top-down，下层按上层契约工作）**；粗实线 = **数据/治理流（双向，但写入必须经 L4 候选审批 + 对应模块执行）**。

### 四层定义与边界

| 产品层 | 哲学角色 | 包含模块 | 主操作主体 | 写入边界 |
|---|---|---|---|---|
| **L1 本体注册表** | 应然 · 理 | [本体契约] [本体封装] [本体引擎] [方案市场] | DataArchitect | 唯一契约源；只能通过 ImpactAnalysis + ApplyChange 升级，下层一律按 Snapshot 工作 |
| **L2 事实治理** | 实然 · 事（静） | [采集适配] [事实入库] [事实消费] [溯源治理] | DataOps + Reviewer | 事实写入必须有 provenance；裁决走 ReviewDecision；不修改 L1 契约 |
| **L3 语义运行时** | 实然 · 理事之痕（动） | [业务推理] + Rule / Action / Event / State 运行时 | 系统 + ModelOwner | 推理产出的"新事实"经 L2 标准管道（Candidate → TrustGate → Registry）回写，不开后门 |
| **L4 认知中心** | 问 + 转 | [认知中心] | FDE + 业务方 | 只读 + 发起候选；任何对 L1/L2/L3 的修改都必须先生成候选，再由对应模块审批后由对应模块执行 |

### 知识飞轮闭环

```mermaid
flowchart LR
    EXT["外部世界<br/>API · 文档 · 流 · 传感"]
    USER["用户<br/>提问 / 治理动作"]
    L1["L1 本体注册表<br/>Type 契约"]
    L2["L2 事实治理<br/>Verified Facts + Provenance"]
    L3["L3 语义运行时<br/>Reasoning / Rules / Actions"]
    L4["L4 认知中心<br/>版图 / 场景 / 飞轮"]

    EXT -->|采集 + 抽取| L2
    L1 -->|schema 约束| L2
    L1 -->|RuleType / ActionType| L3
    L2 -->|OAG 查询| L3
    L3 -->|新事实 + 推理痕迹| L2
    L3 -->|Gap / Failure| L4
    L2 -->|Lineage Health / Quality| L4
    USER -->|问 / 看 / 治理| L4
    L4 -->|OntologyCandidate<br/>审批后| L1
    L4 -->|ReviewDecision<br/>FindingHandling| L2
    L4 -->|Rule 参数 / 模型重训| L3
```

闭环口诀：**L1 定义可能 → L2 沉淀真实 → L3 让真实运转 → L4 把差异翻译回 L1 演进**。

### 关键边界规则

1. **L1 是唯一契约源** — L2 / L3 / L4 都按 L1 的 Snapshot 工作，不允许在下层私造 schema
2. **L4 不绕过治理** — 任何对 L1 / L2 / L3 的修改必须经 L4 飞轮治理生成候选，再由对应模块审批，**最终由该模块自身执行写入**
3. **L3 写事实必须经 L2** — 推理产出的"新事实"走 Candidate → TrustGate → Registry，和外部采集的事实同一管道
4. **溯源治理是 L2 内的横切组件** — 物理上分类到 L2（provenance 锚在事实上），但 trace 范围覆盖 L3 的 ToolCall / Action / Reasoning。L3 通过 L2 接口写 trace，不另设独立溯源服务

### 与"架构全景"技术栈视图的对应

| 产品层 | 主要落在技术栈的哪一层 |
|---|---|
| L4 认知中心 | DinTalClaw Runtime（Workbench UI）+ harvest 编排（认知中心服务）|
| L3 语义运行时 | DinTalClaw Runtime（LLM / Tool / Skill）+ harvest 编排（推理 / 规则 / 动作）|
| L2 事实治理 | harvest 编排（采集 / 入库 / OAG）+ ontology 平台（Registry 接口）+ Storage |
| L1 本体注册表 | ontology 平台（Schema / Registry / Validation）+ Storage（契约表，小规格 SQLite / 中大规格 MySQL，按 adapter 切换）|

---

## 模块总览

```mermaid
graph LR
    Runtime[DinTalClaw Runtime<br/>LLM / Tool / Skill / UI] --> Harvest[dintal-harvest<br/>采集 / 调度 / 抽取 / 入库编排]
    Harvest --> Ontology[dintal-ontology<br/>本体 / Registry / Provenance / Validation]

    Source[外部来源<br/>SaaS / API / Webhook / PDF / Excel / 人工录入] --> Pipeline[采集管线<br/>采集适配]
    Pipeline --> Harvest

    Ontology --> FactBase[业务事实基础<br/>Entity / RelationInstance / QualityState / Provenance<br/>本体契约 / 事实入库]
    Source --> Raw[原始证据<br/>OBS / S3 / MinIO<br/>溯源治理 / 事实入库]

    FactBase --> OAG[OAG 可信业务事实消费图层<br/>business_graph_query / Review / Report<br/>事实消费]
    Raw --> OAG

    OAG --> Projection[投影层<br/>RAG / Search / GraphStore / ClickHouse / 数仓<br/>事实消费 Phase 2+]
    Projection --> Consumption[智能消费与运营<br/>Reasoning / BI / Workbench<br/>业务推理 / 认知中心]
    OAG --> Consumption

    Consumption --> Review[审核与变更闭环<br/>ReviewDecision / Ontology Engine<br/>事实入库 / 本体引擎]
    Review --> Ontology
    Review --> FactBase

    Consumption -. 观测 .-> Trace[追溯与观测<br/>Provenance / agentops / traces<br/>溯源治理]
```

| 模块 | 关键职责 | 文档 |
|------|----------|------|
| 运行底座 | 提供 LLM、Tool、Skill、UI 和 Agent runtime；harvest / ontology 不直接持有 LLM provider。 | （已归档，见 arch/01-system-context.md） |
| **OSDK Core** | 本体平台核心三件套：DSL 规范、包格式、运行时引擎。未来打包成 Ontology SDK Core 对外发布。 | [本体契约](sections/知识平台/本体契约/README.md)、[本体封装](sections/知识平台/本体封装/README.md)、[本体引擎](sections/知识平台/本体引擎/README.md) |
| 采集与入库编排 | [采集适配]调度已发布 DataSupplySkill、保存 Raw Evidence、交接候选；[事实入库]通过 Candidate Ledger、TrustGate 和 Review Queue 裁决事实，并调用 [本体引擎] Registry interface 写入。 | [采集适配](sections/数据管道/采集适配/README.md)、[事实入库](sections/数据管道/事实入库/README.md) |
| OAG 可信业务事实消费图层 | 把已入库事实组织成 OAG：`business_graph_query`、QueryView、RelationView、证据回钻、Review 查询；Phase 2 再生成 RAG / Search / Graph / Warehouse 投影。 | [事实消费](sections/数据管道/事实消费/README.md) |
| 推理与智能消费 | 面向 Agent 的意图理解、查询规划、Prompt 编排、多轮对话、规则推理、答案组织；通过 OAG 获取事实，不直接读底层存储。 | [业务推理](sections/推理治理/业务推理/README.md) |
| 审核与变更闭环 | 数据审核、角色分配、本体微调、ReviewDecision 回写和运行学习飞轮。 | [事实入库](sections/数据管道/事实入库/README.md)、[本体引擎](sections/知识平台/本体引擎/README.md)、[认知中心](sections/认知中心/总览/README.md) |
| 追溯与血缘治理 | 保留 provenance、raw evidence、运行 trace、Agent 调用观测和审计链路，提供血缘健康检查和回放查询。 | [溯源治理](sections/推理治理/溯源治理/README.md) |
| 认知运营中心 | 以客户业务本体为中心，呈现业务本体、业务能力、血缘治理和飞轮资产，推动本体、数据、模型与 Skill 演进。 | [认知中心](sections/认知中心/总览/README.md) |

---

## 核心约束

- **依赖方向单向**: harvest → ontology → 标准库（禁止反向）
- **LLM 归框架管**: harvest/ontology 禁止 import LLM SDK
- **存储通过 ontology**: harvest 禁止直接操作数据库
- **纯 Go，零 CGo**: 跨平台约束
- **事实裁决在 Registry**: 投影层（RAG/Search/GraphStore/数仓）不裁决事实，不回写 Registry；修正必须通过 ReviewDecision 回到 Registry interface
- **容忍时延，拒绝复杂**: 本体系统不是实时交易系统，可接受秒级到分钟级时延；禁止引入分布式锁、两阶段提交、事件溯源、CQRS 等高并发基础设施；用 MySQL UPSERT 隐式串行化、单进程顺序写入、异步审核解决一致性问题
- **不做爬虫，只做接入**: Harvest 不实现网页爬取、反爬对抗、代理池、浏览器渲染等能力。原因：(1) 网络爬虫存在法律合规风险，不应由知识平台承担；(2) 爬虫是通用基础设施能力，与 AI 知识建模无关，市面有成熟工具（Firecrawl/Apify 等）；(3) 产品核心价值是"把非结构化数据变成本体驱动的可信业务事实"，不是"怎么从网站抓 HTML"。Harvest 只接入已合法获取的数据源（API、文件、Webhook、人工上传、第三方爬虫工具产出），通过 Skill 注入做内容识别和本体映射
- **知识运行学习飞轮**: 企业知识运行必须产生价值数据，持续服务业务本体调整与模型能力提升；新增能力必须能进入”运行事实 → OperationalSignal → CapabilityGap → Action / SkillRef / ActionLog → ValueDataCandidate → 本体调整/模型提升 → 业务验证”闭环
- **运行底座可替换**: Harvest / ontology 通过接口（SkillRunner、ToolRegistry、LLMProvider）与运行底座交互，不硬绑定 DinTalClaw 具体实现。任何满足接口契约的 Agent Runtime（DinTalClaw、LangGraph、AutoGen、自研 runtime 等）均可作为 Skill 执行宿主和 Tool 注册入口。Harvest 代码禁止 import DinTalClaw 内部包路径；依赖的接口定义归 harvest 或独立 interface module 所有，DinTalClaw 作为实现方注入
- **数据类型分层隔离**: 系统中的数据分为六层——L0 本体元模型（EntityTypeDef/PropertyDef/RelationDef/Rule）、L1 本体实例/主数据（Entity/RelationInstance/FactProvenance）、L2 候选数据（EntityCandidate/RelationCandidate, quality_state=pending）、L3 原始证据（RawItem/RawEvidenceRef/对象存储文件）、L4 运行数据（SupplyRun/SkillRunTrace/evaluation_trace/CursorState）、L5 策略配置（evaluation_policy/trust_thresholds/routing_rules）、L6 投影数据（RAG chunk/Graph node/Search index/BI table）。每个模块只能操作其声明的数据层级，跨层写操作一律禁止。具体约束：采集适配只写 L2/L3/L4，不写 L1；事实入库评估后调用本体引擎写入 L1，不直接操作底层存储，不写 L6；事实消费只读 L1/L3 并写可重建 L6 投影，不写事实实例或 quality_state；认知中心只产出信号和建议，不直接改 L0/L1

---

## 章节索引

| 模块 | 摘要 | 文档 |
|------|------|------|
| — | 架构与代码生成准则 | [principles.md](principles.md) 等 |
| **道层** | 所有 section 之上的第一性原理 | |
| 架构纲领 | AI Native 声明式应用三原理：声明式不命令式、数据表达一切、向上 what 向下 how（LLM 本行）；所有设计的判据 | [sections/纲领基础/架构纲领.md](sections/纲领基础/架构纲领.md) |
| **OSDK Core** | 本体平台核心三件套 | |
| 本体契约 | EntityType、Property、Relation、Rule、QualityState、IntentHints — DSL 规范 | [sections/知识平台/本体契约/README.md](sections/知识平台/本体契约/README.md) |
| 本体封装 | model_pack 目录结构、manifest 契约、三方协议、加载与升级行为 — 包格式 | [sections/知识平台/本体封装/README.md](sections/知识平台/本体封装/README.md) |
| 本体引擎 | 加载和解释本体契约，提供写入校验、Registry 写入接口、规则执行、投影生成、影响分析和契约演进能力 — 运行时 | [sections/知识平台/本体引擎/README.md](sections/知识平台/本体引擎/README.md) |
| **入库层** | | |
| 采集适配 | 执行已发布 DataSupplySkill、Raw Evidence 存证、增量状态、运行追溯、候选交接 | [sections/数据管道/采集适配/README.md](sections/数据管道/采集适配/README.md) |
| 事实入库 | Trust Gate、Identity Resolution、RelationInstance、Provenance、ReviewDecision | [sections/数据管道/事实入库/README.md](sections/数据管道/事实入库/README.md) |
| 知识落锚 | 非结构化文档 → 概念落锚 → 规则编译 → scope → 冲突 → 准入闸门 → 溯源回流；enterprise-kb 管线出口焊到本体骨架 | [sections/数据管道/知识落锚/README.md](sections/数据管道/知识落锚/README.md) |
| 文档知识流水线 | 原始媒体 → 文本层检测 → 原生提取/OCR/Layout OCR/VLM → 结构恢复 → Schema 抽取 → 评估 → 知识候选；原页 bbox 与策略版本全程留痕 | [sections/数据管道/文档知识流水线/README.md](sections/数据管道/文档知识流水线/README.md) |
| **消费层** | | |
| 事实消费 | OAG、QueryView、RelationView、business_graph_query 七类查询、证据回钻、Review 查询、投影策略 | [sections/数据管道/事实消费/README.md](sections/数据管道/事实消费/README.md) |
| 业务推理 | 意图路由、查询规划、Prompt 编排、多轮对话 | [sections/推理治理/业务推理/README.md](sections/推理治理/业务推理/README.md) |
| **治理层** | | |
| 溯源治理 | Trace / Provenance / Audit / Lineage Health，支撑证据回钻、事实血缘图、审计回放和断层发现 | [sections/推理治理/溯源治理/README.md](sections/推理治理/溯源治理/README.md) |
| **运营层** | | |
| 认知中心 | 业务本体视图、业务能力运营总览、知识飞轮总览、血缘治理呈现、飞轮数据资产、能力缺口和治理动作 | [sections/认知中心/总览/README.md](sections/认知中心/总览/README.md) |
| 解决方案目录 | 从独立 `cognitive-solutions` 内容仓声明式发现行业方案，解析依赖并按环境原子激活，不经上传导入 | [sections/方案运行时/解决方案目录/README.md](sections/方案运行时/解决方案目录/README.md) |
| 方案市场 | 解决方案的发布审核与后续远程分发；Phase 1 退化为本地声明目录 | [sections/方案运行时/方案市场/README.md](sections/方案运行时/方案市场/README.md) |
| **语义层** | | |
| 术语指标谱系 | Term 三层结构、指标四层谱系（原子/聚合/对比/推断）、维度本质、术语图三存储同源 | [sections/认知中心/术语指标谱系/README.md](sections/认知中心/术语指标谱系/README.md) |
| **治理层** | | |
| 数据权限 | 基于本体字段权限轴的行级数据范围治理：权限轴声明、随子集代入应用、OAG 查询层过滤、claim 缺失 fail-closed | [sections/推理治理/数据权限/README.md](sections/推理治理/数据权限/README.md) |
| 卡片协议 | 认知中心通用卡片信封与前后端渲染契约：type 作渲染词典 key、payload 扁平、操作协议、借 NocoBase 思路但拒其递归重量 | [sections/认知中心/卡片协议/README.md](sections/认知中心/卡片协议/README.md) |
| 拟办状态迁移 | 文档驱动的拟办件 Task 状态机与串行审批链路应用：taskid 编码、待处理/处理中/完毕/退回、退回即整体重办、路由可追溯、4 种卡片 | [sections/认知中心/拟办状态迁移/README.md](sections/认知中心/拟办状态迁移/README.md) |
| **附录** | | |
| A1-行业对齐 | 业界术语对齐与借鉴清单 | [sections/纲领基础/附录/行业对齐.md](sections/纲领基础/附录/行业对齐.md) |
| A2-架构决策 | ADR：选型理由与替代方案 | [sections/纲领基础/附录/架构决策.md](sections/纲领基础/附录/架构决策.md) |
| A3-质量清单 | 新增模型/连接器的 checklist | [sections/纲领基础/附录/质量清单.md](sections/纲领基础/附录/质量清单.md) |
| A4-架构补齐 | 架构落地边界与补齐项 | [sections/纲领基础/附录/架构补齐.md](sections/纲领基础/附录/架构补齐.md) |
| A5-元模接缝 | 工作区元模型与本体元模型的两套语义及咬合接缝 | [sections/纲领基础/附录/元模接缝.md](sections/纲领基础/附录/元模接缝.md) |
| **已归档** | | |
| ~~系统上下文~~ | 系统边界、角色、用例、部署拓扑（内容已分散至各模块） | arch/01-system-context.md |
| ~~数据架构~~ | 存储分层、物理表设计（实现细节下沉至项目文档） | arch/04-data-architecture.md |
| ~~审核角色~~ | 已合并至[事实入库]（审核流程）和[认知中心]（角色定义） | — |

---

## 如何使用本文档

- **快速了解全貌**: 阅读本文件（总纲）
- **深入某个领域**: 点击上方链接进入子文档
- **AI Agent 按需加载**: 根据任务类型只读取相关子文档，避免加载全部内容
- **子文档间互引**: 使用 `[模块名]` 引用（如 `[本体契约]`），文件名带序号但引用文本不带
