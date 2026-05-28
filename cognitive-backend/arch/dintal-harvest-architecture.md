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

## 模块总览

```mermaid
graph LR
    Runtime[DinTalClaw Runtime<br/>LLM / Tool / Skill / UI] --> Harvest[dintal-harvest<br/>采集 / 调度 / 抽取 / 入库编排]
    Harvest --> Ontology[dintal-ontology<br/>本体 / Registry / Provenance / Validation]

    Source[外部来源<br/>SaaS / API / Webhook / PDF / Excel / 人工录入] --> Pipeline[采集管线<br/>§06]
    Pipeline --> Harvest

    Ontology --> FactBase[业务事实基础<br/>Entity / RelationInstance / QualityState / Provenance<br/>§02 / §04 / §07]
    Source --> Raw[原始证据<br/>OBS / S3 / MinIO<br/>§11 / §07]

    FactBase --> OAG[OAG 可信业务事实消费图层<br/>business_graph_query / Review / Report<br/>§08]
    Raw --> OAG

    OAG --> Projection[投影层<br/>RAG / Search / GraphStore / ClickHouse / 数仓<br/>§08 Phase 2+]
    Projection --> Consumption[智能消费与运营<br/>Reasoning / BI / Workbench<br/>§09 / §12]
    OAG --> Consumption

    Consumption --> Review[审核与变更闭环<br/>ReviewDecision / Ontology Refinement<br/>§10 / §03]
    Review --> Ontology
    Review --> FactBase

    Consumption -. 观测 .-> Trace[追溯与观测<br/>Provenance / agentops / traces<br/>§11]
```

| 模块 | 关键职责 | 主要子章节 |
|------|----------|------------|
| 运行底座 | 提供 LLM、Tool、Skill、UI 和 Agent runtime；harvest / ontology 不直接持有 LLM provider。 | [§01 系统上下文](sections/01-system-context.md) |
| 采集与入库编排 | §06 调度已发布 DataSupplySkill、保存 Raw Evidence、交接候选；§07 通过 Candidate Ledger、TrustGate、Review Queue 和 Registry interface 裁决事实。 | [§06 数据供给 Skill 运行时](sections/06-data-ingestion-adapter.md)、[§07 业务事实入库](sections/07-fact-ingestion.md) |
| 本体与事实基础 | 定义 EntityType、Property、Relation、Rule、QualityState；保存 Registry、RelationInstance、Provenance；通过 Trust Gate 裁决入库质量状态。 | [§02 本体模型设计](sections/02-ontology-model.md)、[§04 数据架构与模型](sections/04-data-architecture.md)、[§07 业务事实入库](sections/07-fact-ingestion.md) |
| OAG 可信业务事实消费图层 | 把 §07 已入库事实组织成 OAG：`business_graph_query`、QueryView、RelationView、证据回钻、Review 查询、`ONTOLOGY_SCHEMA.md`、`KNOWLEDGE_REPORT.md`；Phase 2 再生成 RAG / Search / Graph / Warehouse 投影。 | [§08 OAG 可信业务事实消费图层](sections/08-oag-consumption.md) |
| 推理与智能消费 | 面向 Agent 的意图理解、查询规划、Prompt 编排、多轮对话、规则推理、答案组织；通过 OAG 获取事实，不直接读底层存储。 | [§09 推理引擎](sections/09-reasoning-engine.md)、[§12 知识运行洞察工作台](sections/12-cognitive-workbench.md) |
| 审核与变更闭环 | 数据审核、角色分配、本体微调、ReviewDecision 回写和运行学习飞轮。 | [§10 审核角色](sections/10-review-roles.md)、[§03 本体微调与变更闭环](sections/03-ontology-refinement.md) |
| 追溯与观测 | 保留 provenance、raw evidence、运行 trace、Agent 调用观测和审计链路。 | [§11 全链路追溯](sections/11-tracing-provenance.md) |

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
- **数据类型分层隔离**: 系统中的数据分为六层——L0 本体元模型（EntityTypeDef/PropertyDef/RelationDef/Rule）、L1 本体实例/主数据（Entity/RelationInstance/FactProvenance）、L2 候选数据（EntityCandidate/RelationCandidate, quality_state=pending）、L3 原始证据（RawItem/RawEvidenceRef/对象存储文件）、L4 运行数据（SupplyRun/SkillRunTrace/evaluation_trace/CursorState）、L5 策略配置（evaluation_policy/trust_thresholds/routing_rules）、L6 投影数据（RAG chunk/Graph node/Search index/BI table）。每个模块只能操作其声明的数据层级，跨层写操作一律禁止。具体约束：§06 只写 L2/L3/L4，不写 L1；§07 评估后通过 ontology 接口写 L1，不写 L6；§08 只读 L1/L3 并写可重建 L6 投影，不写事实实例或 quality_state；§12 只产出信号和建议，不直接改 L0/L1

---

## 章节索引

| § | 标题 | 摘要 | 文档 |
|---|------|------|------|
| — | 架构与代码生成准则 | 强约束、依赖方向、模型可追溯性 | [principles.md](principles.md) 等 |
| **基础层** | | | |
| 01 | 系统上下文 | 系统边界、角色、用例、部署拓扑、技术选型 | [sections/01-system-context.md](sections/01-system-context.md) |
| 02 | 本体模型设计 | EntityType、Property、Relation、Rule、QualityState、IntentHints | [sections/02-ontology-model.md](sections/02-ontology-model.md) |
| 03 | 本体微调与变更闭环 | 导师微调→任务规划→本体审核→采集任务→数据审核 | [sections/03-ontology-refinement.md](sections/03-ontology-refinement.md) |
| 04 | 数据架构与模型 | 存储分层、元模型、物理表设计、ER 模型 | [sections/04-data-architecture.md](sections/04-data-architecture.md) |
| 05 | 模型包与项目结构 | model_packs YAML schema、目录结构、包职责 | [sections/05-model-pack-spec.md](sections/05-model-pack-spec.md) |
| **入库层** | | | |
| 06 | 数据供给 Skill 运行时 | 执行已发布 DataSupplySkill、Raw Evidence 存证、增量状态、运行追溯、候选交接 | [sections/06-data-ingestion-adapter.md](sections/06-data-ingestion-adapter.md) |
| 07 | 业务事实入库 | Trust Gate、Identity Resolution、RelationInstance、Provenance、ReviewDecision | [sections/07-fact-ingestion.md](sections/07-fact-ingestion.md) |
| **消费层** | | | |
| 08 | OAG 可信业务事实消费图层 | OAG、QueryView、RelationView、business_graph_query 七类查询、证据回钻、Review 查询、投影策略、上下文报告、数据量约束 | [sections/08-oag-consumption.md](sections/08-oag-consumption.md) |
| 09 | 推理引擎 | 意图路由、查询规划、Prompt 编排、多轮对话 | [sections/09-reasoning-engine.md](sections/09-reasoning-engine.md) |
| **治理层** | | | |
| 10 | 审核角色 | de-identity 集成、Reviewer / DataArchitect 分配 | [sections/10-review-roles.md](sections/10-review-roles.md) |
| 11 | 全链路追溯 | 本体演化追溯、查询溯源、周边系统接口 | [sections/11-tracing-provenance.md](sections/11-tracing-provenance.md) |
| **运营层** | | | |
| 12 | 知识运行洞察工作台 | Data / Logic / Action / Signal / Insight / Governance 贯通 | [sections/12-cognitive-workbench.md](sections/12-cognitive-workbench.md) |
| **附录** | | | |
| A1 | 业界术语对齐与借鉴清单 | Graphify / Palantir 术语对照、差异分析 | [sections/A1-industry-alignment.md](sections/A1-industry-alignment.md) |
| A2 | 技术决策记录 | ADR：选型理由与替代方案 | [sections/A2-adr.md](sections/A2-adr.md) |
| A3 | 质量检查清单 | 新增模型/连接器的 checklist | [sections/A3-quality-checklist.md](sections/A3-quality-checklist.md) |

---

## 如何使用本文档

- **快速了解全貌**: 阅读本文件（总纲）
- **深入某个领域**: 点击上方链接进入子文档
- **AI Agent 按需加载**: 根据任务类型只读取相关子文档，避免加载全部 11000 行
- **子文档间互引**: 使用相对路径 `[§4 本体模型](04-ontology-model.md)`
