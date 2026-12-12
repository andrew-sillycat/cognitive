---
title: dintal-harvest 数据获取引擎架构设计
version: v2.0
status: Draft
author: DinTal 架构组
date: 2026-05-18
last_updated: 2026-05-28
---

# dintal-harvest 数据获取引擎 — 架构设计

> 声明式、本体驱动的多模态数据采集引擎。通过替换"模型包"（本体 + 规则 + 连接器配置）实现跨行业复用，引擎代码零改动。Entity Registry 作为统一关联层，联邦管理 RAGFlow（语义检索）、GraphStore（知识图谱）、OBS（文件存储）三大底座。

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
│              Storage                                             │
│   MySQL (Registry/RelationInstance/Provenance) │ MinIO (Raw Evidence) │ RAGFlow │ GraphStore │
└─────────────────────────────────────────────────────────────────┘
```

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
| L1 本体注册表 | ontology 平台（Schema / Registry / Validation）+ Storage（MySQL 契约表）|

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
| **OSDK Core** | 本体平台核心三件套：DSL 规范、包格式、运行时引擎。未来打包成 Ontology SDK Core 对外发布。 | [本体契约](sections/01-本体契约.md)、[本体封装](sections/02-本体封装.md)、[本体引擎](sections/03-本体引擎.md) |
| 采集与入库编排 | [采集适配]调度已发布 DataSupplySkill、保存 Raw Evidence、交接候选；[事实入库]通过 Candidate Ledger、TrustGate 和 Review Queue 裁决事实，并调用 [本体引擎] Registry interface 写入。 | [采集适配](sections/04-采集适配.md)、[事实入库](sections/05-事实入库.md) |
| OAG 可信业务事实消费图层 | 把已入库事实组织成 OAG：`business_graph_query`、QueryView、RelationView、证据回钻、Review 查询；Phase 2 再生成 RAG / Search / Graph / Warehouse 投影。 | [事实消费](sections/06-事实消费.md) |
| 推理与智能消费 | 面向 Agent 的意图理解、查询规划、Prompt 编排、多轮对话、规则推理、答案组织；通过 OAG 获取事实，不直接读底层存储。 | [业务推理](sections/07-业务推理.md) |
| 审核与变更闭环 | 数据审核、角色分配、本体微调、ReviewDecision 回写和运行学习飞轮。 | [事实入库](sections/05-事实入库.md)、[本体引擎](sections/03-本体引擎.md)、[认知中心](sections/09-认知中心.md) |
| 追溯与血缘治理 | 保留 provenance、raw evidence、运行 trace、Agent 调用观测和审计链路，提供血缘健康检查和回放查询。 | [溯源治理](sections/08-溯源治理.md) |
| 认知运营中心 | 以客户业务本体为中心，呈现业务本体、业务能力、血缘治理和飞轮资产，推动本体、数据、模型与 Skill 演进。 | [认知中心](sections/09-认知中心.md) |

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
| **OSDK Core** | 本体平台核心三件套 | |
| 本体契约 | EntityType、Property、Relation、Rule、QualityState、IntentHints — DSL 规范 | [sections/01-本体契约.md](sections/01-本体契约.md) |
| 本体封装 | model_pack 目录结构、manifest 契约、三方协议、加载与升级行为 — 包格式 | [sections/02-本体封装.md](sections/02-本体封装.md) |
| 本体引擎 | 加载和解释本体契约，提供写入校验、Registry 写入接口、规则执行、投影生成、影响分析和契约演进能力 — 运行时 | [sections/03-本体引擎.md](sections/03-本体引擎.md) |
| **入库层** | | |
| 采集适配 | 执行已发布 DataSupplySkill、Raw Evidence 存证、增量状态、运行追溯、候选交接 | [sections/04-采集适配.md](sections/04-采集适配.md) |
| 事实入库 | Trust Gate、Identity Resolution、RelationInstance、Provenance、ReviewDecision | [sections/05-事实入库.md](sections/05-事实入库.md) |
| **消费层** | | |
| 事实消费 | OAG、QueryView、RelationView、business_graph_query 七类查询、证据回钻、Review 查询、投影策略 | [sections/06-事实消费.md](sections/06-事实消费.md) |
| 业务推理 | 意图路由、查询规划、Prompt 编排、多轮对话 | [sections/07-业务推理.md](sections/07-业务推理.md) |
| **治理层** | | |
| 溯源治理 | Trace / Provenance / Audit / Lineage Health，支撑证据回钻、事实血缘图、审计回放和断层发现 | [sections/08-溯源治理.md](sections/08-溯源治理.md) |
| **运营层** | | |
| 认知中心 | 业务本体视图、业务能力运营总览、知识飞轮总览、血缘治理呈现、飞轮数据资产、能力缺口和治理动作 | [sections/09-认知中心.md](sections/09-认知中心.md) |
| 方案市场 | 行业解决方案模型包的发布、浏览、安装和版本管理，独立于租户 | [sections/10-方案市场.md](sections/10-方案市场.md) |
| **附录** | | |
| A1-行业对齐 | 业界术语对齐与借鉴清单 | [sections/A1-行业对齐.md](sections/A1-行业对齐.md) |
| A2-架构决策 | ADR：选型理由与替代方案 | [sections/A2-架构决策.md](sections/A2-架构决策.md) |
| A3-质量清单 | 新增模型/连接器的 checklist | [sections/A3-质量清单.md](sections/A3-质量清单.md) |
| A4-架构补齐 | 架构落地边界与补齐项 | [sections/A4-架构补齐.md](sections/A4-架构补齐.md) |
| A5-元模接缝 | 工作区元模型与本体元模型的两套语义及咬合接缝 | [sections/A5-元模接缝.md](sections/A5-元模接缝.md) |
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
