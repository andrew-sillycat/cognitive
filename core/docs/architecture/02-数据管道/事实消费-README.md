---
title: [事实消费] OAG 可信业务[事实消费]图层
version: v2.0
status: Draft
author: DinTal 架构组
date: 2026-05-28
last_updated: 2026-05-28
---

# [事实消费] OAG 可信业务[事实消费]图层

> OAG: Ontology-grounded Agent Graph for Trusted Business Fact Consumption

入库侧设计见 [[事实入库] 业务[事实入库]架构](07-fact-ingestion.md)，推理侧设计见 [[业务推理] 推理引擎架构](09-reasoning-engine.md)。[事实消费] 不裁决事实真假，不创建业务实例，不修改 `quality_state`；它把 [事实入库] 已入库的 Entity / RelationInstance / FactProvenance / Raw Evidence 组织成 **OAG（Ontology-grounded Agent Graph）**，为 Agent、Review、BI、图可视化和后续投影提供统一的[事实消费]语义层。

---

## 8.1 产品主旨：OAG 是事实怎么被用

[事实消费] 的主旨不是“把事实同步到各种数据库”，也不是“给 RAG / Graph / BI 各写一套导出逻辑”。它的产品定位是：

> **OAG 是 Harvest 面向 Agent 和业务消费端的可信业务[事实消费]图层。**

它承接 [事实入库] 裁决后的业务事实，把这些事实组织成 Agent 能查询、人能审核、BI 能回钻、图界面能展示、投影层能重建的统一消费视图。

### 8.1.1 OAG 回答的核心问题

```text
当一个候选事实已经通过 [事实入库] 成为业务事实后，
它应该以什么业务对象 / 关系 / 证据形态被谁读取？
读取时如何保证可信、可解释、可回钻、权限可控、成本可控？
如果消费中发现问题，如何回到审核与事实裁决闭环？
```

### 8.1.2 OAG 面向的消费角色

| 消费角色 | 真正要完成的事 | OAG 提供什么 |
|---|---|---|
| Agent | 回答业务问题、规划下一步动作、引用可信来源 | `business_graph_query`、`ONTOLOGY_SCHEMA.md`、`KNOWLEDGE_REPORT.md`、证据摘要与回钻 |
| 审核员 | 看冲突、低置信、缺证据事实，并做裁决 | Review 查询视图、证据聚合、冲突上下文、ReviewDecision 回写入口 |
| BI / 经营分析 | 看趋势、分布、指标和经营报表 | verified 事实到 Warehouse / ClickHouse 的分析投影与 Registry 回钻键 |
| 图可视化用户 | 理解对象之间的关系、路径、影响范围 | RelationView、Graph projection、对象 / 关系证据摘要 |
| 平台工程 | 控制成本、延迟、重建、权限和一致性边界 | `projection_policy`、投影任务、重建规则、消费权限门控 |

### 8.1.3 OAG 做什么

| 能力 | 说明 |
|---|---|
| 定义[事实消费]入口 | Phase 1 主入口是 `business_graph_query`，Agent 不直接查 MySQL、GraphStore、Vector DB 或 Warehouse。 |
| 定义 OAG 读模型 | `BusinessObjectView`、`BusinessRelationView`、`EvidenceSummary`、`SourceSummary`、`ReviewFactView`。 |
| 定义 OAG Schema | 从 OntologyModel 派生 `QueryView` / `RelationView`，并生成 `ONTOLOGY_SCHEMA.md`。 |
| 定义 OAG 上下文 | 生成 `KNOWLEDGE_REPORT.md`，为 Agent 注入租户 / 行业级业务事实摘要。 |
| 定义投影策略 | 决定哪些事实进入 Search / RAG / Graph / Warehouse 等可重建消费副本。 |
| 定义消费闭环 | 消费结果可解释、可回钻；消费发现错误后只能形成 ReviewDecision / ActionRequest / OperationalSignal，不直接改事实。 |

### 8.1.4 OAG 不做什么

| 不做 | 原因 |
|---|---|
| 不裁决事实真假 | 事实状态由 [事实入库] TrustGate / ReviewDecision / Registry 状态机决定。 |
| 不创建 Entity / RelationInstance 新实例 | 业务事实实例只能由 [事实入库] 通过 ontology Registry Interface 写入。 |
| 不做 identity resolution 或 multi-source 归并 | 同 identity 归并、冲突检测、provenance 追加属于 [事实入库]。 |
| 不让 Agent 直连底层数据库 | 避免绕过权限、质量状态和 provenance。 |
| 不把 GraphStore / Vector DB / Warehouse 当事实源 | 它们都是可重建投影，不能反向覆盖 Registry。 |
| 不在 Phase 1 建完整 Search / Vector / Graph 平台 | 先验证 Agent 消费闭环和审核回钻，避免过度设计。 |
| 不组织最终自然语言答案 | 意图理解、查询规划、回答组织属于 [业务推理]。 |

---

## 8.2 与 [采集适配] / [事实入库] / [业务推理] 的关系

### 8.2.1 一句话分工

```text
[采集适配]：从外部来源拿原材料，保存 Raw Evidence，产出候选。
[事实入库]：把候选裁决成可信 / 待审 / 冲突 / 拒绝的业务事实。
[事实消费]：把已入库事实组织成 OAG，让事实能被查、被看、被投影、被回钻。
[业务推理]：Agent 基于 OAG 做意图理解、查询规划、推理、回答和行动规划。
```

### 8.2.2 责任边界

| 模块 | 核心问题 | 主要对象 | 不做什么 |
|---|---|---|---|
| [采集适配] Data Supply Runtime | 数据从哪里来，如何存证，如何交接候选？ | RawItem、RawEvidenceRef、EntityCandidate、RelationCandidate、SupplyRun | 不裁决事实，不写 Registry，不写投影 |
| [事实入库] Fact Ingestion | 候选能不能成为事实，以什么质量状态入库？ | Entity、RelationInstance、FactProvenance、Candidate Ledger、ReviewDecision | 不生成 RAG / Graph / Warehouse，不组织 Agent 查询 |
| [事实消费] OAG Consumption | 事实如何被查询、展示、投影、解释和回钻？ | QueryView、RelationView、OAG Query、ProjectionPolicy、Report | 不创建事实，不做推理，不改质量状态 |
| [业务推理] Reasoning Engine | Agent 如何使用事实完成任务？ | Intent、QueryPlan、ToolCall、PromptContext、Answer、ActionPlan | 不直接读底层存储，不写投影，不裁决事实 |

### 8.2.3 数据流

```text
[采集适配] Supply Runtime
  -> RawItem / EntityCandidate / RelationCandidate
  -> [事实入库] Fact Ingestion
  -> Entity / RelationInstance / FactProvenance / quality_state
  -> [事实消费] OAG
       - QueryView / RelationView
       - business_graph_query
       - ONTOLOGY_SCHEMA.md
       - KNOWLEDGE_REPORT.md
       - Search / RAG / Graph / Warehouse Projection
  -> [业务推理] Reasoning Engine
       - query planning
       - tool calling
       - reasoning
       - answer / action plan
```

```mermaid
graph TD
    Source[外部来源 / 文件 / API / 人工输入] --> S06[[采集适配] Supply Runtime]
    S06 --> Raw[(Raw Evidence)]
    S06 --> Cand[EntityCandidate / RelationCandidate]
    Cand --> S07[[事实入库] Fact Ingestion]
    S07 --> Registry[(Entity Registry)]
    S07 --> Rel[(RelationInstance)]
    S07 --> Prov[(FactProvenance)]

    Registry --> OAG[[事实消费] OAG Consumption Layer]
    Rel --> OAG
    Prov --> OAG
    Raw --> OAG

    OAG --> Tool[business_graph_query]
    OAG --> Schema[ONTOLOGY_SCHEMA.md]
    OAG --> Report[KNOWLEDGE_REPORT.md]
    OAG --> Proj[Search / RAG / Graph / Warehouse Projection]

    S09[[业务推理] Reasoning Engine] -->|calls| Tool
    S09 -->|reads| Schema
    S09 -->|reads| Report
    S09 -->|uses optional retrieval| Proj
```

### 8.2.4 与 [事实入库] 的关键区别

[事实入库] 负责事实实例写入：

```text
EntityCandidate / RelationCandidate
  -> TrustGate / Identity / Conflict / Review
  -> Entity / RelationInstance / FactProvenance
```

[事实消费] 只负责消费视图和投影写入：

```text
Entity / RelationInstance / FactProvenance / Raw Evidence
  -> OAG ProjectionDecision
  -> Search index row / RAG document / Graph edge / Warehouse row / Report
```

| 写入对象 | 是否 [事实消费] 负责 | 说明 |
|---|---:|---|
| Entity 新实例 | 否 | [事实入库] 根据 candidate、identity 和 TrustGate 写入。 |
| RelationInstance 新实例 | 否 | [事实入库] 根据 relation candidate 写入。 |
| Entity 多来源 provenance | 否 | [事实入库] 追加 FactProvenance。 |
| 同 identity 归并 | 否 | [事实入库] identity resolution / conflict detection。 |
| `quality_state` 更新 | 否 | [事实入库] TrustGate / ReviewDecision。 |
| Search index row | 是 | [事实消费] 投影，可重建。 |
| RAG document / chunk | 是 | [事实消费] 投影，可重建。 |
| Graph node / edge projection | 是 | [事实消费] 投影，可重建。 |
| Warehouse row / snapshot | 是 | [事实消费] 投影，可重建。 |
| `KNOWLEDGE_REPORT.md` | 是 | [事实消费] 消费摘要，不是事实源。 |

### 8.2.5 与 [业务推理] 的关键区别

| 维度 | [事实消费] OAG | [业务推理] Reasoning Engine |
|---|---|---|
| 核心问题 | 事实能查什么、怎么看、怎么回钻？ | 用户想问什么、怎么查、怎么回答？ |
| 输入 | Registry / RelationInstance / Provenance / Raw Evidence | 用户问题、Agent 任务、OAG 查询能力 |
| 输出 | 结构化事实视图、证据摘要、投影副本 | 查询计划、工具调用、推理结果、自然语言答案、行动计划 |
| 是否直接访问底层存储 | 是，作为消费层实现 | 否，只通过 OAG / 投影能力访问 |
| 是否调用 LLM | Phase 1 不默认调用 | 可以调用，由 DinTalClaw Runtime 管理 |

---

## 8.3 OAG 概念模型

OAG 不是新的事实源，而是由事实基础派生出的消费语义层。

| [事实入库] / Ontology 事实基础 | OAG 概念 | 说明 |
|---|---|---|
| Entity | Business Object / OAG Node | Agent 和 UI 看到的业务对象。 |
| RelationInstance | Explicit Business Link / OAG Edge | 需要独立存储、带 provenance 的显式业务关系。 |
| `RelationDef.derivation=property_ref` | Derived Business Link | 从 Entity props / backing fields 派生的关系，不落 RelationInstance。 |
| FactProvenance | Evidence / Lineage | 解释事实来源、抽取方式、置信度、审核变更。 |
| Raw Evidence | Raw Evidence Anchor | 原始网页、PDF、Excel、图片、音视频、API 原文等证据锚点。 |
| `quality_state` | Trust / Visibility State | 决定默认可见性和投影资格。 |
| OntologyModel | OAG Schema | 决定对象类型、关系类型、可查询字段、展示字段和索引声明。 |
| QueryView / RelationView | OAG View Definition | Agent 查询能力的类型化描述。 |

### 8.3.1 OAG 的默认可见性

普通 Agent 默认只看可信事实：

```text
tenant_id scoped
AND quality_state in (verified, allowed)
AND permission_scope allowed
```

Review / Admin 可以显式查询：

```text
quality_state in (unverified, conflicted, rejected, stale)
```

其中 `rejected` 默认不进入普通消费，不进入普通投影，只能在审核、审计或调试视角中被访问。

### 8.3.2 multi-source 在 OAG 中的呈现

multi-source / multi-instance 归并由 [事实入库] 完成。OAG 不再判断“哪个来源是真的”，只读取 [事实入库] 的结果并呈现来源摘要。

```text
Entity: company_byd
quality_state: verified
source_summary:
  source_count: 3
  sources: [official_site, qichacha, annual_report]
  has_conflicting_sources: false
```

若来源冲突：

```text
quality_state = conflicted
```

普通 OAG 查询默认不可见；Review/Admin 查询可以返回冲突上下文、候选来源差异和 provenance refs。

### 8.3.3 Phase 1 权限模型

Phase 1 不实现复杂 ABAC，但必须把 `tenant_id + permission_scope` 的含义说清楚，避免 Agent 绕过事实可见性。

| 权限层 | Phase 1 粒度 | 说明 |
|---|---|---|
| 租户隔离 | `tenant_id` | 所有 OAG 查询必须带租户上下文，禁止跨租户查询。 |
| 角色模式 | `permission_scope` | `agent_default`、`reviewer`、`admin` 三类固定 scope。 |
| 对象类型可见性 | EntityType / RelationType allowlist | scope 决定可访问的对象类型和关系类型。 |
| 质量状态可见性 | `quality_states` allowlist | 普通 Agent 默认只能看 `verified / allowed`。 |
| 字段可见性 | Phase 1 只支持字段级 allowlist，不支持动态表达式 | 敏感字段默认不进入 `primary_props`、Search、Report。 |
| 证据展开 | `output.evidence` | full evidence 只允许 reviewer/admin 或明确授权的工具调用。 |

`permission_scope` 由 DinTalClaw Runtime 在工具调用上下文中传入，OAG 只做消费侧校验，不签发 scope。后台投影任务使用 service scope，但仍必须按租户、质量状态和 projection_policy 过滤。权限不足时返回 `permission_denied`，不得静默返回空列表。

### 8.3.4 来源供给视图（SourceSupplyView）：mapping 工作台的读取契约

七类 `business_graph_query` 查的是**事实实例**（这个客户是谁、A 和 B 有没有关系）。但认知中心的"来源供给/映射"工作台要的是另一种读取——**面向 EntityType 的供给态聚合**：这个业务对象的属性都由谁供给、覆盖到哪、健康不健康、缺口在哪。这是 setup/治理读视图，和 `QueryView` / `RelationView` 同级，由 OntologyModel + 运行态派生，**不是 `business_graph_query` 的第八个 query_type**（它不查实例、按类型维度聚合）。

`SourceSupplyView` 是一个**命名只读视图**，按 `(tenant_id, entity_type)` 组合既有数据，不新建存储：

| 组成 | 数据来源 | 回答 |
|---|---|---|
| 属性 supply 覆盖 | OntologyModel 的 `supply.kind` + 已有 sourced 属性是否绑定 | 哪些属性要外部供给、绑没绑上？ |
| 已绑供给者 | [本体契约] `bound_sources` + [采集适配] 租户实例 `source_field_binding` | 这个对象实际接了哪些 SourceBinding？ |
| 运行健康 | [认知中心] 供给健康（就绪度状态 + SupplyRun 聚合，[溯源治理] 留痕） | 这些供给新不新鲜、断没断？ |
| 缺口 | [认知中心] 缺口归因（`source_gap` / `coverage_gap` / `ontology_gap` 等） | 哪些属性没源、哪些源漂移了？ |

边界约束（守 [事实消费] 既有铁律）：

- **只读 + 租户级**：与所有 OAG 查询一致，必带 `tenant_id`，禁止跨租户；它不创建事实、不改 `quality_state`、不裁决（[8.2.2]）。
- **聚合不裁决**：它聚合既有 supply 声明 + 运行态 + 缺口信号呈现给工作台，健康判定与缺口归因的"算"归 [认知中心]，事实可信归 [事实入库] TrustGate——本视图不重算，只组合。
- **不暴露存储方言**：返回的是 supply 语义（来历/覆盖/健康/缺口），不泄漏 SQL / JSON path / source_registry 表结构（与 Registry 语义操作原则一致）。
- **接口签名归项目侧**：本视图只定"读什么、组合哪些既有数据、什么可见性"的语义契约；REST 端点与返回 schema 是 dintal-harvest 接口规格的产物，不在架构正文。

---

## 子文档索引

本 README 保留 OAG 产品主旨、模块关系与概念模型（§8.1–§8.3）。其余章节已按主题拆分到同目录及 `_assets` / `rationale`：

| 子文档 | 覆盖章节 | 内容 |
|---|---|---|
| [查询入口](查询入口.md) | §8.4 | `business_graph_query` OAG Phase 1 主入口、七类 query_type、接口形态与返回结构。 |
| [读模型与存储边界](读模型与存储边界.md) | §8.5、§8.6 | QueryView / RelationView / 读模型视图、属性读路由、OAG 存储边界与投影写入。 |
| [技术架构与阶段](技术架构与阶段.md) | §8.8–§8.11、§8.13 | 技术栈与平台集成、数据量与查询限制、Phase 2 RAG 投影、分阶段落地与验收标准。 |
| [ONTOLOGY_SCHEMA 与 KNOWLEDGE_REPORT 模板](../../../_assets/事实消费-schema与report模板.md) | §8.7 | `ONTOLOGY_SCHEMA.md` 与 `KNOWLEDGE_REPORT.md` 结构模板与生成原则。 |
| [技术决策记录 ADR](../../../rationale/adr-事实消费.md) | §8.12 | ADR-08-001 / 002 / 003 OAG 定位与投影写入决策。 |
