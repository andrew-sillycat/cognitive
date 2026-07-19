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

## 8.4 `business_graph_query`：OAG Phase 1 主入口

`business_graph_query` 是 OAG 的 Phase 1 主查询工具，不是外部产品 API，也不是底层数据库查询。它由 Harvest 的业务事实模型派生：Entity 作为对象，RelationInstance / RelationView 作为关系，FactProvenance / Raw Evidence 作为证据，`quality_state` / permission 作为可见性约束。

Phase 1 不拆分大量 Agent tools。对象查找、对象搜索、关系查询、邻居查询、证据查询、审核查询和解释查询统一由 `business_graph_query.query_type` 表达。等 Search、Graph、RAG、Review、BI 任一消费形态出现独立性能、权限、分页、排序或产品体验需求时，再拆分专用接口。

### 8.4.1 七类 OAG 查询能力

| query_type | 能力 | 回答的问题 | Phase 1 支持边界 |
|---|---|---|---|
| `object_lookup` | 查业务对象 | 这个对象是谁？有没有这个客户 / 公司 / 产品 / 合同？ | 按 `object_id`、identity_fields、display/search 字段精确或前缀匹配。 |
| `object_search` | 按可搜索字段找对象 | 哪些对象匹配关键词或字段条件？ | 只查 ontology 声明的 `searchable/filterable` 字段。 |
| `relation_lookup` | 查业务关系 | A 和 B 有没有某种关系？有哪些某类关系？ | 合并 RelationInstance 和 property_ref 派生关系。 |
| `neighborhood` | 查邻居 / 一跳两跳关系 | 这个对象周围连接了什么？ | 默认一跳，最大两跳，限制每节点关系数。 |
| `evidence_lookup` | 查证据和来源 | 这个事实凭什么这么说？ | 默认返回摘要，显式请求才展开 raw anchor。 |
| `review_query` | 查待审核 / 冲突事实 | 哪些事实还不能默认消费？ | 仅 Review/Admin 可用。 |
| `explain` | 解释对象 / 关系 / 查询结果 | 为什么这个结果可信？为什么命中？ | Phase 1 只做确定性解释，不调用 LLM。 |

### 8.4.2 不建议 Phase 1 支持的查询

| 查询 | 原因 | 阶段 |
|---|---|---|
| 任意自然语言全文检索 | 需要 Search / RAG 投影 | Phase 2 |
| 多跳最短路径 | 需要 GraphStore 或 edge projection | Phase 2 |
| 大规模聚合统计 | 需要 Warehouse / ClickHouse | Phase 2 |
| 复杂时间序列分析 | BI / 数仓职责 | Phase 2 |
| LLM 生成解释 | Phase 1 先做 provenance 确定性解释 | Phase 2+ |
| 跨租户查询 | 权限复杂，Phase 1 禁止 | Phase 3 |

### 8.4.3 推荐接口形态

```yaml
business_graph_query:
  query_type: object_lookup | object_search | relation_lookup | neighborhood | evidence_lookup | review_query | explain

  target:
    object_ids: []
    relation_ids: []
    entity_types: []
    relation_types: []
    property_paths: []

  query:
    text: ""
    retrieval_mode: lexical | semantic | hybrid
    vector_fields: []
    filters: {}
    sort: []

  constraints:
    tenant_id: tenant_001
    quality_states: [verified, allowed]
    permission_scope: default
    max_depth: 1
    limit: 20
    relation_limit_per_node: 20

  output:
    evidence: none | summary | full
    include_source_summary: true
    include_explanation: false
```

### 8.4.4 统一返回结构

```yaml
OAGQueryResult:
  objects: []
  relations: []
  evidence: []
  explanations:
    - match_type: lexical | semantic | hybrid | deterministic
      matched_field: props.risk_summary
      score: 0.82
      projection_staleness: 3m
  review_items: []
  page_info:
    limit: 20
    next_cursor: null
  warnings: []
```

### 8.4.5 查询能力细化

#### Object Lookup

```yaml
query_type: object_lookup
target:
  entity_types: [Company]
query:
  text: "比亚迪"
output:
  evidence: summary
```

返回 `BusinessObjectView`，用于确认对象身份、展示主属性和来源摘要。

#### Object Search

```yaml
query_type: object_search
target:
  entity_types: [Company]
query:
  text: "新能源"
  filters:
    industry_code: automotive
constraints:
  limit: 20
```

Phase 1 只查 ontology 声明的 `display_field`、`searchable`、`filterable` 字段，不承诺任意 JSON props 搜索。

#### Relation Lookup

```yaml
query_type: relation_lookup
target:
  relation_types: [supplier_of]
  object_ids: [company_a, company_b]
output:
  evidence: summary
```

返回显式 RelationInstance 和可派生 RelationView 的统一 `BusinessRelationView`。

#### Neighborhood

```yaml
query_type: neighborhood
target:
  object_ids: [company_byd]
  relation_types: [owns, supplier_of, has_risk]
constraints:
  max_depth: 1
  relation_limit_per_node: 20
```

Phase 1 默认 `max_depth=1`，最大 `2`。高连接对象只返回排序后的 Top-N 关系。

#### Evidence Lookup

```yaml
query_type: evidence_lookup
target:
  object_ids: [company_byd]
  property_paths: [props.registered_capital]
output:
  evidence: full
```

返回 provenance refs、source summary、raw evidence anchor。默认不返回大段原文。

#### Review Query

```yaml
query_type: review_query
target:
  entity_types: [Company]
  relation_types: [supplier_of]
constraints:
  quality_states: [unverified, conflicted]
query:
  filters:
    review_priority: P0
```

只对 Review/Admin 可用，返回 `ReviewFactView`。

#### Explain

```yaml
query_type: explain
target:
  relation_ids: [rel_supplier_a_b]
output:
  include_explanation: true
```

Phase 1 解释内容来自 QueryView 命中、quality_state、confidence、source_summary、evidence_summary 和 provenance refs，不调用 LLM 生成解释。

---

## 8.5 QueryView、RelationView 与 OAG 读模型

### 8.5.1 QueryView

`QueryView` 是从 OntologyModel 派生的 typed query 能力描述，对标 Palantir OSDK 的低成本思想。它不生成外部 SDK，而是在 Go 进程内告诉 `business_graph_query`：某个 EntityType 能按哪些字段搜索、过滤、排序，能展示哪些主属性，能遍历哪些关系。

```go
type QueryView struct {
    EntityType        string
    DisplayField      string
    SearchableFields  []SearchableField
    FilterableFields  []FilterableField
    SortableFields    []string
    PrimaryProps      []string
    LinkableRelations []RelationViewDef
    DefaultQuality    []QualityState
}
```

Phase 1 轻量索引声明：

| Ontology 声明 | MySQL 实现 | 用途 |
|---|---|---|
| `display_field` | stored generated column | Agent 展示和精确匹配。 |
| `searchable: true` | stored generated column + BTree index | 精确 / 前缀匹配。 |
| `searchable: fulltext` | generated column + FULLTEXT index | 轻量全文检索。 |
| `vectorized: true` | Vector / RAG projection metadata | Phase 2 语义召回候选，不作为事实源。 |
| `filterable: true` | generated column + BTree index | 结构化过滤。 |

示例：

```sql
ALTER TABLE entity ADD COLUMN company_name VARCHAR(255)
  GENERATED ALWAYS AS (JSON_UNQUOTE(JSON_EXTRACT(props, '$.company_name'))) STORED;
CREATE INDEX idx_entity_company_name ON entity(tenant_id, entity_type, company_name);
```

如果某个 EntityType 没有声明 display/search/filter 字段，Phase 1 只能按 `entity_type + entity_id` 或 identity_fields 精确查询。复杂跨字段召回和语义召回属于 Phase 2 的 Search / Vector 投影。

### 8.5.2 向量化属性与语义召回

部分字段可以在 Ontology 中声明为可向量化属性，用于 Phase 2 的语义召回。`business_graph_query` 不直接把向量库结果当事实答案，而是采用两段式流程：

```text
semantic / hybrid retrieval
  -> 返回候选 object_id / relation_id / evidence_id
  -> 回 Registry / RelationView 校验 tenant_id、quality_state、permission_scope、provenance
  -> 返回 OAGQueryResult
```

Ontology 声明示例：

```yaml
properties:
  risk_summary:
    searchable: fulltext
    vectorized: true
    vector_index: risk_event_summary_v1
    vector_source: props.risk_summary
```

查询示例：

```yaml
business_graph_query:
  query_type: object_search
  target:
    entity_types: [RiskEvent]
  query:
    text: "有哪些和电池热失控相关的风险案例？"
    retrieval_mode: hybrid
    vector_fields:
      - props.risk_summary
      - evidence.text
  constraints:
    quality_states: [verified, allowed]
    limit: 20
  output:
    evidence: summary
    include_explanation: true
```

Phase 1 只要求保存 `vectorized` 元数据和接口预留，不要求建设生产级 Vector / RAG 投影。Phase 2 启用语义召回时必须满足：

1. 向量索引只保存候选召回副本，不是事实源。
2. 所有召回结果必须回 OAG 校验质量状态、租户权限和 provenance。
3. 返回解释必须标注 `match_type=semantic/hybrid`、`matched_field`、`score` 和 `projection_staleness`。
4. 当向量投影过期或不可用时，`business_graph_query` 可以降级为 lexical 查询，并在 `warnings` 中标注。

### 8.5.3 RelationView

`RelationView` 是 OAG 消费关系的统一视图，合并两类来源：

| 来源 | 生成方式 | 是否落 RelationInstance | OAG 呈现 |
|---|---|---:|---|
| 派生关系 | `RelationDef.derivation.mode=property_ref`，从 Entity props / backing fields join 得到 | 否 | Derived OAG Edge |
| 显式关系 | `RelationDef.derivation.mode=explicit` 或 `ai_extract`，由 [事实入库] 写入 | 是 | Explicit OAG Edge |

查询对象邻居、关系类型和路径时，OAG 必须同时读取派生关系和显式关系，并统一输出 `BusinessRelationView`。这避免把所有外键型关系复制到 `relation_instance` 表，同时保留 AI 抽取关系、跨系统关系和带属性关系的一等公民地位。

### 8.5.4 BusinessObjectView

```yaml
BusinessObjectView:
  object_id: entity:company:byd
  object_type: Company
  display_name: 比亚迪股份有限公司
  primary_props:
    company_name: 比亚迪股份有限公司
    industry: 新能源汽车
  quality_state: verified
  freshness_state: current
  evidence_summary:
    evidence_count: 3
    top_sources: [official_site, qichacha]
    last_verified_at: "2026-05-27T00:00:00Z"
    confidence: 0.96
  source_summary:
    source_count: 2
    sources: [official_site, qichacha]
    has_conflicting_sources: false
  relation_counts:
    supplier_of: 12
    owns: 4
  provenance_refs: [prov_001]
```

### 8.5.5 BusinessRelationView

```yaml
BusinessRelationView:
  relation_id: relation:supplier_of:company_a:company_b
  relation_type: supplier_of
  from_object_id: entity:company:a
  to_object_id: entity:company:b
  display_label: A supplies B
  derivation_mode: explicit | property_ref
  quality_state: verified
  confidence: 0.92
  evidence_summary:
    evidence_count: 2
    top_sources: [contract_pdf]
    last_verified_at: "2026-05-27T00:00:00Z"
  provenance_refs: [prov_101]
```

### 8.5.6 EvidenceSummary 与 SourceSummary

```yaml
EvidenceSummary:
  evidence_count: 3
  top_sources: [official_site, qichacha]
  last_verified_at: "2026-05-27T00:00:00Z"
  confidence: 0.96
  has_raw_anchor: true

SourceSummary:
  source_count: 2
  sources: [official_site, qichacha]
  has_conflicting_sources: false
  source_trust_range: [0.85, 0.95]
```

### 8.5.7 ReviewFactView

```yaml
ReviewFactView:
  fact_ref:
    fact_type: relation
    fact_id: relation:supplier_of:company_a:company_b
  quality_state: conflicted
  review_priority: P0
  conflict_summary:
    fields: [props.contract_amount]
    source_count: 2
    conflicting_values:
      - value: 8000
        source: source_a
      - value: 12000
        source: source_b
  evidence_summary:
    evidence_count: 2
    top_sources: [source_a, source_b]
  suggested_action: review_decision_required
```

---

### 8.5.8 属性读路由:storage resolution

读侧镜像 [事实入库] 的 property_cell 主脊与 resolveBucket 路由。`business_graph_query` 取属性值时,先按本体三轴(supply × carrier × shape)定位 bucket,再取值;整实体读按 bucket 分组并行,复用 planner 的 group-by-storage:

```text
readProperty(entity_id, prop):
  pd = PropertyDef(prop); b = resolveBucket(pd)
  switch b:
    CELL:        return cell.get(entity_id, prop)            # 点值/状态/已物化派生 + envelope
    OBSERVATION: return query.window ? obs.range(...) : cell.get(...)   # 默认只取最新快照
    REF_OBJECT:  return resolve(cell.get(...).oss_ref)       # OBS 数据湖解引用
    REF_VECTOR:  return cell.get(...).vector_ref             # 召回时才查向量库
    RELATIONAL:  return graph.project(entity_id, pd.relates_to)
    DERIVED:     return cell.fresh(...) ? cell.get(...) : compute(pd.logic_ref, entity_id)
    VIRTUAL:     return softcache.hit(...) ? softcache.get(...)
                        : rename(connector(binding).fetch(identity_map(entity_id)), binding.field_map[prop])
    CANDIDATE:   return ∅                                    # 未决候选对读不可见
```

cell envelope 同时供给读模型的时间语义:`last_refreshed_at`(本属性新鲜度)、`first_written_at`(首次获得)、`revision`(版本),无需再从实体级 `fetched_at` 推断。§8.5.1 的 generated column 索引在 cell 引擎下建在 `property_cell.value` 的 JSON 路径上(MySQL JSON / PG JSONB 同理)。

**文件类两条链的读**:

- **文件·document**:cell 取 `rag_ref` → 经 dintal-km API 拿 RAGFlow chunklist(语义检索);要原文则 `oss_ref` 解引用。chunklist 是可重建投影,由本层 Projection Jobs 产生(§8.6),不在入库热路径。
- **音视频·av**:cell 直接给 `description`(已是文本,无需解引用),其 `desc_supply` 决定可编辑性(declared 可直编 / derived 只读);要原文同样 `oss_ref`。若需语义检索,是把 description 向量化,而非 chunk 原始音视频。

两条链都遵守 [事实消费] 既有约束:**Harvest 禁止直连 RAGFlow,经 dintal-km REST API 入 RAG**;RAGFlow 检索结果必须回 OAG/Registry 校验 `quality_state` 与 permission,过滤 rejected / 不可见数据。

---

## 8.6 OAG 存储边界与投影写入

### 8.6.1 事实先进入事实基础层

只要候选通过 [事实入库]，被接受为事实，就必须先进入事实基础层：

| 数据 | 主存储 | 写入方 | 说明 |
|---|---|---|---|
| 业务对象当前值 | Entity Registry / MySQL | [事实入库] | 公司、产品、合同、客户、事件等当前事实。 |
| 显式业务关系 | RelationInstance / MySQL | [事实入库] | 供应、归属、持有、影响、风险等关系事实。 |
| 证据链 | FactProvenance / MySQL | [事实入库] | 事实来自哪里、怎么抽取、怎么审核。 |
| 原始材料 | Raw Evidence / OBS / S3 / MinIO | [采集适配] | PDF、网页快照、Excel、图片、API 原文、大段文本。 |

这四类是事实基础。RAG、GraphStore、Search、Warehouse 都不是事实源。

### 8.6.2 OAG 再决定是否进入投影

同一个事实可以进入多个投影，也可以一个投影都不进。

| 事实形态 | 默认事实源 | 可能投影 | 例子 |
|---|---|---|---|
| 结构化对象属性 | Entity Registry | Search / Warehouse | 公司名称、车型价格、客户等级、合同金额 |
| 显式关系 | RelationInstance | GraphStore / Search / Warehouse | A 供应 B、车型属于品牌、客户存在风险 |
| 长文本证据 | Raw Evidence + Provenance | RAG / Search | 政策文件、公告正文、合同条款、报告内容 |
| 指标 / 时间序列 | Entity / Relation 或来源系统 | Warehouse / ClickHouse | 销量、风险趋势、区域统计 |
| 审核状态 / 冲突信息 | Registry + Provenance | Review View，通常不进 RAG | `conflicted`、`unverified`、review backlog |
| 图邻接关系 | RelationInstance / property_ref | GraphStore / Edge Table | 两跳关系、路径查询、影响范围分析 |

### 8.6.3 ProjectionDecision

```text
ProjectionDecision =
  fact_shape
  + quality_state
  + projection_policy
  + tenant_permission
  + freshness_requirement
  + cost_budget
  + consumer_need
```

默认规则：

1. 所有被接受的事实必须先进入 Registry / RelationInstance / Provenance。
2. Raw Evidence 永远保存原始证据，不能把原文塞进 Registry props。
3. 投影是消费副本，不是事实源。
4. 一个事实可以多投影：Search + Graph + Warehouse + RAG。
5. 是否投影由 OAG 的 `projection_policy` 决定，不由 [采集适配] 或 [事实入库] 决定。
6. 投影默认只读取 `verified / allowed`，除非 Review/Admin 显式允许。
7. 投影失败不影响事实成立；投影可重建。
8. 消费端发现错误，只能回到 ReviewDecision / ActionRequest，不能直接改投影或 Registry。

### 8.6.4 投影记录必须保留回钻键

所有 OAG 投影写入必须至少保留：

```yaml
projection_record:
  projection_id: search_doc_001
  projection_type: search | rag | graph | warehouse | report
  tenant_id: tenant_001
  source_fact_type: entity | relation | property | evidence
  source_fact_id: entity:company:byd
  object_id: entity:company:byd
  relation_id: null
  provenance_refs: [prov_001, prov_002]
  quality_state_at_projection: verified
  ontology_version: "1.3.0"
  projection_policy_version: "1.0.0"
  projection_run_id: proj_run_001
  projected_at: "2026-05-28T00:00:00Z"
```

这些字段保证投影结果能回钻到 Registry / Provenance，也能按 ontology version 或 policy version 重建。

---

## 8.7 `ONTOLOGY_SCHEMA.md` 与 `KNOWLEDGE_REPORT.md`

### 8.7.1 `ONTOLOGY_SCHEMA.md`

`ONTOLOGY_SCHEMA.md` 是面向 Agent 的 OAG Schema Guide。它不是完整 API 文档，而是当前租户 / 行业模型的轻量查询说明，帮助 Agent 明确可用的 EntityType、RelationType、searchable/filterable 字段和示例查询参数。

建议结构：

```markdown
# Ontology Schema

## Entity Types
- Company
  - identity_fields: registration_no
  - display_field: company_name
  - searchable: company_name, aliases
  - filterable: industry_code, region
  - primary_props: company_name, registration_no, industry

## Relation Types
- supplier_of
  - from: Company
  - to: Company
  - derivation: explicit
- belongs_to
  - from: Employee
  - to: Department
  - derivation: property_ref(department_id)

## OAG Query Types
- object_lookup
- object_search
- relation_lookup
- neighborhood
- evidence_lookup
- review_query
- explain

## Query Hints
- 查公司：query_type="object_lookup", entity_types=["Company"], query.text="比亚迪"
- 查供应商关系：query_type="relation_lookup", relation_types=["supplier_of"]
- 查对象邻居：query_type="neighborhood", object_ids=["entity:company:byd"]
```

生成原则：

- 从 OntologyModel / QueryView / RelationView 确定性生成。
- 按租户、行业、model pack 和 ontology version 生成。
- 不包含真实业务数据，只包含 schema、字段和查询提示。
- Agent 读取它后即可构造 `business_graph_query` 参数。

### 8.7.2 `KNOWLEDGE_REPORT.md`

`KNOWLEDGE_REPORT.md` 是注入 Agent 上下文的业务知识摘要，不是全量数据导出。

建议结构：

```markdown
# Knowledge Report

## Domain Overview
当前租户/行业模型的主要 EntityType、RelationType、核心业务对象数量。

## Key Business Objects
高价值或高连接度对象，如核心客户、供应商、产品、合同、风险事件。

## Important Relations
最常见和最关键的关系类型，如 belongs_to、supplies、owns、depends_on。

## Recent Changes
最近新增、更新、冲突或审核通过的对象和关系。

## Open Review Items
低置信、冲突、高风险的候选实体和关系摘要。

## Evidence Coverage
哪些对象/关系证据充分，哪些缺证据或来源不可靠。

## Query Hints
Agent 查询时可以优先使用的 entity_types、relation_types、字段名和示例问题。
```

生成原则：

- Phase 1 使用确定性模板生成，不默认调用 LLM。
- 默认只包含 `verified / allowed` 事实。
- Review / Admin 模式可以附带 `unverified / conflicted` 摘要。
- 只放摘要，不放全量数据。
- 每条关键结论应能追溯到 provenance。
- 报告应按租户、行业和时间窗口生成。
- 生成触发为手动或定时任务；不在每次查询时实时生成。
- 报告需要设置大小上限，超出时按排序规则截断并标注 omitted count。

排序规则：

| 区块 | Phase 1 排序依据 |
|---|---|
| Key Business Objects | 关系连接度、最近更新时间、entity_type 优先级。 |
| Important Relations | relation_type 优先级、关系数量、最近更新时间。 |
| Recent Changes | `updated_at` 倒序。 |
| Open Review Items | `conflicted` 优先于 `unverified`，再按 confidence 接近阈值程度排序。 |
| Evidence Coverage | 证据数量、source_trust_score 和缺证据比例。 |

`summary` 字段不由报告生成器临时创造。Phase 1 若 Entity / RelationInstance 没有可用摘要，则报告只输出名称、类型、计数、关系和证据覆盖；LLM 摘要生成属于后续增强。

---

## 8.8 技术架构与平台集成

### 8.8.1 技术栈总览

| 层级 | 逻辑组件 | 参考实现 | Phase 1 定位 |
|---|---|---|---|
| 语义控制面 | Ontology Kernel | Go module | 定义 EntityType、Property、RelationDef、规则、索引声明和映射规则。 |
| 供给运行时 | [采集适配] Supply Runtime | Go module | 执行已发布 DataSupplySkill，产出 RawItem、EntityCandidate、RelationCandidate。 |
| [事实入库]层 | [事实入库] Fact Ingestion | Go module | 通过 ontology Registry interface 执行 TrustGate、Identity、Conflict、Provenance。 |
| 事实源 | Entity Registry | MySQL | 保存业务对象当前事实和质量状态。 |
| 关系事实源 | RelationInstance | MySQL | 保存需要独立存储的具体关系。 |
| 证据源 | Raw Evidence Store | S3 / OBS / MinIO | 保存不可变原始证据。 |
| 审计源 | FactProvenance | MySQL | 保存来源、抽取、审核和修正链路。 |
| OAG 语义层 | QueryView / RelationView / OAG Projector | Go projector | 派生 Agent 可消费查询能力和关系统一视图。 |
| OAG 主入口 | `business_graph_query` | DinTalClaw Tool / MCP Tool / CLI | 提供七类 OAG 查询能力。 |
| 轻量索引 | Generated columns / BTree / FULLTEXT | MySQL | 由 ontology searchable/filterable 声明生成。 |
| 投影层 | Graph / RAG / Search / Warehouse | GraphAdapter / dintal-km / ClickHouse | Phase 2+ 可选投影，不是事实源。 |

### 8.8.2 存储职责

| 存储 | Phase 1 定位 | 是否事实源 | 可重建 |
|---|---|---:|---|
| Entity Registry | 业务对象当前事实 | 是 | 可从审核后的历史重放，但当前实现以 Registry 为准。 |
| RelationInstance | 需要独立存储的业务关系当前事实 | 是 | 可从审核后的 relation candidate 重放，但当前实现以表为准。 |
| Derived RelationView | 从 Entity props / backing fields 派生的关系视图 | 否 | 可从 Entity + RelationDef.derivation 重建。 |
| Raw Evidence Store | 原始证据锚点 | 是，作为证据源 | 否，应长期保存。 |
| FactProvenance | 审计和解释链 | 是，作为审计源 | 不应丢失。 |
| Light Object Index | MySQL 生成列、普通索引、全文索引 | 否 | 可从 Ontology searchable/filterable 声明重建。 |
| GraphStore | 关系遍历投影 | 否 | 可从 Entity + RelationInstance 重建。 |
| Vector Index | 语义召回投影 | 否 | 可从 Registry + Raw 重建。 |
| Candidate Ledger | [事实入库] 候选暂存，不是 OAG 默认消费源 | 否 | 只通过 TrustGate / Review 转成事实后才进入默认消费。 |

### 8.8.3 与当前 Dintal 平台模块的关系

| 模块 | 当前定位 | 与 OAG 的关系 | 是否进入 Phase 1 主路径 | 边界说明 |
|---|---|---|---:|---|
| DinTalClaw / dintalclaw-masters | Agent runtime、Tool / Skill / UI 底座 | 运行时宿主与工具注册入口 | 是 | 承载 `business_graph_query`、报告注入和 Review 操作入口；LLM 调用归 DinTalClaw。 |
| dintal-ontology | 本体元模型、Registry、Provenance、Validation | 事实写入执行层和 OAG Schema 来源 | 是 | Harvest 通过 Go import 调用 Registry interface；ontology 不反向依赖 Harvest。 |
| dintal-harvest | [采集适配] Supply、[事实入库] Fact、[事实消费] OAG | 供给、入库和 OAG 消费编排 | 是 | [采集适配] 存证和交候选；[事实入库] 写事实；[事实消费] 生成 OAG 和投影。 |
| graphify-out / Graphify / CodeGraph | 代码/文档转换结果和图谱参考 | 参考与互操作导出 | 否 | 可借鉴 query/report/visual 消费形态；不作为业务事实源。 |
| dintal-km | 企业知识管理、RAGFlow 对接 | L2 文档与语义检索投影 | Phase 2+ | Harvest 通过 dintal-km API 入 RAG 或检索文档证据；禁止直连 RAGFlow。 |
| dintal-report | Superset + Agent + 数仓 | BI / Warehouse 消费端 | Phase 2+ | 读取数据仓库或 Registry 投影表，不直接修改 Registry。 |
| ClickHouse | 高吞吐分析库 | L1-Q 查询加速 / BI 投影 | Phase 2+ | 用于宽表、统计、时间序列聚合；不保存唯一事实。 |
| dintal-agentops | LLM observability、评估、prompt 管理 | Agent / LLM 调用观测旁路 | 否 | 记录抽取、RAG、Agent tool 调用和评估；不是业务事实来源。 |
| dintal-traces | 分布式 tracing agents / trace repos | 系统链路观测旁路 | 否 | 不参与业务对象建模。 |
| OBS / S3 / MinIO | 对象存储 | Raw Evidence Store | 是 | Registry 只保存 object_uri、hash、metadata；原文、PDF、图片不进 MySQL props。 |

### 8.8.4 平台关系图

```mermaid
graph TD
    Runtime[DinTalClaw Runtime<br/>LLM / Tool / Skill / UI] -->|register tool| Tool[business_graph_query]
    Tool --> OAG[OAG Projector / Query Service]

    Harvest[Harvest<br/>[采集适配] Supply / [事实入库] Fact / [事实消费] OAG] -->|Go import<br/>Registry interface| Ontology[dintal-ontology]
    Ontology --> Registry[(Registry / RelationInstance / Provenance)]
    Harvest --> Raw[(OBS / S3 / MinIO<br/>Raw Evidence)]

    OAG --> Registry
    OAG --> Raw
    OAG --> Report[KNOWLEDGE_REPORT.md]
    OAG --> Schema[ONTOLOGY_SCHEMA.md]

    Registry -->|verified projection| Warehouse[Data Warehouse<br/>PostgreSQL / ClickHouse]
    Warehouse --> Superset[Superset / Superset Agent]

    Registry -->|document / summary projection| KM[dintal-km / RAG]
    Raw --> KM

    Registry -->|optional graph snapshot| Graphify[Graphify-compatible Export]
    Graphify -. reference only .-> OAG

    Runtime -->|LLM traces / evals| AgentOps[dintal-agentops]
    Harvest -->|service traces| Traces[dintal-traces]
```

### 8.8.5 数据流边界

| 方向 | 允许 | 禁止 |
|---|---|---|
| Harvest -> ontology | Registry interface 写 Entity / RelationInstance / Provenance | Harvest 直连 MySQL 写事实表。 |
| OAG -> Registry | 读取 Entity / RelationInstance / Provenance | OAG 修改 quality_state 或合并 identity。 |
| Registry -> 数据仓库 | verified 事实、宽表、指标投影 | 数据仓库直接覆盖 Registry 当前事实。 |
| 数据仓库 -> Harvest | 作为外部 source 被 DataSupplySkill 读取，并产生 provenance | 绕过 [事实入库] 直接导入 Registry。 |
| Registry / Raw -> dintal-km | 文档、摘要、证据进入知识检索投影 | Harvest 直连 RAGFlow 或把向量库当事实源。 |
| Graphify -> Harvest | 术语、报告形态、兼容导出参考 | 以代码图谱 schema 约束业务对象模型。 |
| agentops / traces -> Harvest | 观测、调试、评估反馈 | 作为业务事实或审核决策来源。 |

---

## 8.9 数据量、查询限制与升级条件

Phase 1 的目标是验证 Registry-first OAG 消费闭环，不是建设湖仓级事实平台。因此必须给出明确规模边界：当数据超过边界时，先扩展投影层，不把 Registry 改造成分析仓库。

建议 Phase 1 按“单租户业务事实层”设计容量：

| 维度 | Phase 1 目标区间 | Phase 1 硬约束 | 超出后的处理 |
|---|---:|---:|---|
| Entity 当前事实 | 10 万 - 100 万 | 单租户不超过 300 万 | 引入 L1-Q ClickHouse / Search 投影。 |
| RelationInstance 显式关系 | 50 万 - 500 万 | 单租户不超过 1000 万 | 引入 GraphStore / edge table 投影。 |
| FactProvenance 证据链 | 100 万 - 3000 万 | 按时间分区或归档，禁止无限单表膨胀 | 冷证据转 Raw Evidence + 归档索引。 |
| Raw Item | 由对象存储承载 | MySQL 只保存 metadata 和 object_uri | 大文件、正文、图片、PDF 保留在 OBS / S3 / MinIO。 |
| EntityType 数量 | 10 - 100 | 单租户不超过 200 | 拆分 model pack 或行业域。 |
| RelationType 数量 | 20 - 300 | 单租户不超过 500 | 拆分 model pack 或延后长尾关系投影。 |
| searchable/filterable 字段 | 每 EntityType 3 - 10 个 | 每 EntityType 不超过 20 个生成索引列 | 超出字段进入 Search / ClickHouse 投影。 |

`business_graph_query` 必须默认限制查询展开规模：

| 查询参数 | Phase 1 默认值 | 最大值 | 说明 |
|---|---:|---:|---|
| `limit` | 20 | 100 | 防止 Agent 一次拉取过多对象。 |
| `max_depth` | 1 | 2 | 业务图默认只查一跳；两跳必须显式请求。 |
| `relation_limit_per_node` | 20 | 100 | 高连接对象只返回排序后的 Top-N 关系。 |
| `output.evidence` | summary | full | 默认只返回 evidence_summary。 |
| `quality_states` | `[verified, allowed]` | Review/Admin 可扩展 | 普通 Agent 默认不可见 rejected。 |

Phase 1 的 MySQL Registry 查询只承诺以下模式：

```text
1. tenant_id + entity_type + entity_id 精确查询
2. tenant_id + entity_type + display/searchable 字段精确 / 前缀 / 轻量全文查询
3. tenant_id + relation_type + from/to_entity_id 邻居查询
4. tenant_id + quality_state 审核队列查询
5. fact_id -> provenance 摘要查询
```

不承诺：任意 JSON props 搜索、全图最短路径、全量聚合分析、跨租户统计、复杂 OLAP、语义向量召回。这些能力进入 Phase 2+ 投影层。

升级触发条件：

| 触发 | 引入能力 | 关系 |
|---|---|---|
| Entity / Relation 查询 P95 持续超过 500ms | L1-Q ClickHouse / Search Projection | 查询加速投影，不替代 Registry。 |
| 单对象邻居超过 1 万或需要多跳路径 | GraphStore / edge table | 关系遍历投影，不作为事实源。 |
| 需要按时间、区域、组织做大规模统计 | 数据仓库 / Superset | 分析投影，不回写 Registry。 |
| 需要语义召回文档、PDF、长文本 | dintal-km / RAG / Vector Projection | L2 语义检索投影。 |
| FactProvenance 快速增长影响在线查询 | 分区、冷热归档、摘要表 | provenance 仍是审计源。 |

---

## 8.10 Phase 2 RAG 投影：dintal-km 集成参考

Harvest 通过 dintal-km REST API 生成 RAG 投影，禁止直连 RAGFlow。投影任务由 OAG Projection Jobs 触发，只读取 verified / allowed facts、FactProvenance 与 Raw Evidence；认证使用 Keycloak service account（client_credentials grant），因为投影是后台任务无用户会话。

### 8.10.1 平台知识子系统分工

| 子系统 | 项目 | 职责 | 与 Harvest / OAG 关系 |
|---|---|---|---|
| dintal-km | Java / JeecgBoot | 文档知识管理 + RAGFlow 对接 | OAG 的 RAG 投影目标（Phase 2） |
| dintal-ontology | Go | 结构化实体 Registry | OAG Schema 和事实基础来源 |
| noosphere | Go（DinTalClaw 内置） | 代码库→知识图谱编译 | 无直接关系 |

### 8.10.2 dintal-km KB 隔离模型

| 级别 | 隔离键 | 示例内容 |
|---|---|---|
| public | 无 | 行业标准、法规文件 |
| industry | tenantId | 产品手册、竞品分析、行业报告 |
| company | tenantId | 公司制度、培训材料 |
| department | orgCode | 部门 SOP、客户案例 |
| employee | userId | 个人笔记、学习记录 |

Harvest 投影目标 KB 为 industry / company 级别（租户公共）。

### 8.10.3 dintal-km 关键 API

| 类别 | 接口 | 说明 |
|---|---|---|
| KB 管理 | `createOrGetCompanyKnowledgeBase(companyId, name, token)` | 租户级 |
| KB 管理 | `createOrGetKnowledgeBase(orgCode, name, token)` | 部门级 |
| 文档操作 | `uploadDocument(kbId, doc, file, token)` | 上传到指定 KB |
| 文档操作 | `processDocument(docId, token)` | 触发 RAGFlow 解析 |
| 状态查询 | `waitForDocumentProcessed(docId, token, maxWait)` | 等待解析完成 |

查询时防泄漏：RAGFlow 检索结果必须回 OAG / Registry 校验 `quality_state` 和 permission，过滤掉 `rejected` 和普通用户不可见的数据。

---

## 8.11 分阶段落地

### 8.11.1 Phase 1：Registry-first OAG

目标：

```text
[采集适配] Supply Runtime
  -> RawItem / Candidate
  -> [事实入库] Candidate Ledger / TrustGate
  -> Entity / RelationInstance / Provenance
  -> [事实消费] OAG business_graph_query
  -> ONTOLOGY_SCHEMA.md / KNOWLEDGE_REPORT.md
  -> [业务推理] Reasoning Engine 使用 OAG 完成查询和回答
```

必做范围按最小闭环拆分：

| 项目 | 改动位置 | 验收重点 |
|---|---|---|
| RelationInstance 表 + CRUD | `dintal-ontology/store/mysql` | 显式关系能通过 Registry API 写入、查询、关联 provenance。 |
| RelationDef.derivation | `dintal-ontology/schema/types.go` | 支持 `property_ref` / `explicit` / `ai_extract`。 |
| Projector.QueryView() | `dintal-ontology/projection` | 从 OntologyModel 派生 searchable/filterable 字段和可遍历关系。 |
| Projector.RelationView() | `dintal-ontology/projection` | 合并 property_ref 派生关系和显式 RelationInstance。 |
| PropertyDef.searchable/filterable + 索引生成 | schema + migration | 从 ontology YAML 生成 MySQL generated column、BTree / FULLTEXT 索引。 |
| `business_graph_query` 工具注册 | `dintal-harvest/tools` | Agent 能执行七类 OAG 查询能力。 |
| `ONTOLOGY_SCHEMA.md` 生成 | `dintal-harvest` | 生成租户级 EntityType / RelationType / searchable 字段 / query hints。 |
| `KNOWLEDGE_REPORT.md` 模板生成 | `dintal-harvest` | 不调用 LLM，按 QueryView / RelationView 生成摘要。 |

Phase 1 不做：

- 独立 Search 服务。
- 独立 GraphStore 生产投影。
- RAG / Vector 生产投影。
- Warehouse / ClickHouse 投影。
- OAG 可视化配置器。
- 多租户复杂 ABAC。
- LLM 生成解释。
- 跨租户查询。

验收标准：

- 能保存 Entity 和显式 RelationInstance。
- RelationInstance ID 按 RelationDef identity rule 确定性计算。
- `RelationDef.derivation` 能声明 property_ref 派生关系和 explicit / ai_extract 显式关系。
- `Projector.RelationView()` 能合并派生关系和显式关系。
- Entity / RelationInstance 都有 `quality_state`。
- Entity / RelationInstance 都能关联 provenance。
- Harvest 与 ontology Phase 1 通过 Go import + Registry interface 集成，不新增 ontology API server，不允许 Harvest 直写数据库。
- 普通 Agent 默认只能查询 `verified / allowed` 事实。
- `business_graph_query` 支持七类 query_type，且关键词能力限制在 ontology 声明的 searchable/filterable 字段。
- `ONTOLOGY_SCHEMA.md` 能生成 OAG query hints。
- `KNOWLEDGE_REPORT.md` 能用模板生成领域摘要、关键对象、重要关系、最近变化、审核项和查询提示。

### 8.11.2 Phase 2：Projection and Interop

Phase 2 解决 OAG 到更多消费形态的投影：

| 能力 | 说明 |
|---|---|
| `business_graph_snapshot.json` | 从 Registry / RelationView 导出图快照。 |
| ExportGraphifyCompatible | 导出 Graphify 兼容格式，用于 PoC 或调试。 |
| `business_graph.html` | 静态图可视化。 |
| GraphStore Projection | 将 RelationInstance / RelationView 投影到 Neo4j / FalkorDB / Edge Table。 |
| Search Projection | 将 verified Entity / Relation 投影到全文索引。 |
| Vector / RAG Projection | 将业务对象摘要、文档证据投影到 dintal-km / 语义检索。 |
| Warehouse Projection | 将结构化事实投影到 ClickHouse / 数据仓库宽表。 |

所有投影必须能从以下事实基础重建：

```text
Registry + RelationInstance + Provenance + Raw Evidence + OntologyModel
```

### 8.11.3 Phase 3：Policy-driven OAG

Phase 3 才进入更完整的 OAG 治理：

```text
Business DSL / OntologyModel
  -> Registry
  -> OAG
  -> Search / Vector / Workflow / UI / Permission / Agent Action
```

可能引入：

| 能力 | 说明 |
|---|---|
| ProjectionPolicy | 声明哪些实体/关系/证据按什么质量状态投影到 Graph / Search / Vector / Warehouse。 |
| IngestionTrustPolicy | 按来源、实体、关系定义自动确认策略。 |
| OAG View DSL | 明确声明对象、关系、动作、视图和解释模板。 |
| Projection Rebuild | 按 ontology version / projection_policy version 重建投影。 |
| Policy Change Review | 策略变更进入 [本体引擎] 审核闭环。 |
| Advanced Permission | 更细粒度 ABAC / field-level visibility。 |

Phase 3 仍应坚持：本体 / DSL 是控制面，Registry 系是事实源，GraphStore / Vector / Warehouse 不是事实源，AI 不直接决定事实状态，人审核高风险和不确定边界。

---

## 8.12 技术决策记录

### [ADR-08-001] [事实消费] 采用 OAG 定位，而不是普通投影同步器

- **Status**: Accepted
- **Context**: 原设计把 [事实消费] 同时描述为投影与消费，容易让读者误以为 [事实消费] 负责业务实例写入，或只是把事实同步到 RAG / Graph / BI。
- **Decision**: [事实消费] 定位为 OAG：Ontology-grounded Agent Graph。OAG 是可信业务[事实消费]图层，负责查询、视图、证据回钻、报告和投影策略；业务事实实例仍由 [事实入库] 写入。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|---|---|---|---|
| 投影同步器 | 实现边界简单 | 容易忽略 Agent 查询、证据回钻和 Review 视图 | 单纯数据工程同步 |
| 多工具集合 | 每个工具职责清晰 | Agent 工具爆炸，Schema 发现复杂 | 后期成熟平台 |
| OAG | 产品主旨清楚，能统一 Agent / Review / Projection | 需要定义 OAG 概念和主入口 | Harvest Phase 1+ |

- **Consequences**:
  - 好处：[事实入库] / [事实消费] / [业务推理] 边界清晰：[事实入库]、[事实消费]、Agent 推理分离。
  - 代价：需要维护 OAG 术语、QueryView / RelationView 和 query_type 语义。
  - 后续行动：以 `business_graph_query` 作为 Phase 1 主入口，后续按真实消费压力拆分专用接口。

### [ADR-08-002] `business_graph_query` 是 OAG 主入口，而不是很多独立工具

- **Status**: Accepted
- **Context**: Agent 需要查询对象、关系、邻居、证据、审核项和解释。如果拆成大量工具，会增加工具选择复杂度和权限面。
- **Decision**: Phase 1 只提供一个主入口 `business_graph_query`，通过 `query_type` 支持七类 OAG 查询能力。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|---|---|---|---|
| 多工具拆分 | 单工具参数少 | 工具数量膨胀，Agent 难选，权限复杂 | Phase 2+ 局部能力成熟后 |
| 单自然语言工具 | Agent 使用简单 | 可控性差，难限制查询类型和成本 | Demo |
| 单入口 + query_type | 统一权限、统一返回、能力边界清楚 | 参数结构需要清晰设计 | Phase 1 |

- **Consequences**:
  - 好处：Phase 1 查询面可控，便于实现和验收。
  - 代价：`business_graph_query` 需要明确 query_type、target、constraints、output 四类参数。
  - 后续行动：当 Search / Graph / Evidence / Review / BI 形成独立产品需求时，再拆分专用接口。

### [ADR-08-003] OAG 只写投影记录，不写事实实例

- **Status**: Accepted
- **Context**: [事实入库] 包含新实例、关系实例、multi-source 归并和 provenance 追加；如果 [事实消费] 也能写事实，会破坏事实状态机和审核闭环。
- **Decision**: OAG 中的写入只表示写入可重建消费投影，不表示写入业务事实。Entity、RelationInstance、FactProvenance、quality_state、identity resolution 和 multi-source 归并均由 [事实入库] 完成。
- **Consequences**:
  - 好处：事实源唯一，投影可丢弃、可延迟、可重建。
  - 代价：消费端发现错误不能直接改数据，必须走 ReviewDecision / ActionRequest。

---

## 8.13 验收标准

- 文档明确说明：[事实消费] 的新定位是 OAG 可信业务[事实消费]图层，而不是普通投影同步器。
- 文档明确说明：OAG 不创建 Entity / RelationInstance，不裁决事实真假，不修改 `quality_state`。
- 文档明确区分：[事实入库] 负责事实实例写入和 multi-source 归并；[事实消费] 负责 OAG 查询、视图、投影和回钻；[业务推理] 负责 Agent 推理、回答和行动规划。
- 文档明确说明：`business_graph_query` 是 OAG Phase 1 主入口。
- 文档明确列出 `business_graph_query` 的七类 query_type：object_lookup、object_search、relation_lookup、neighborhood、evidence_lookup、review_query、explain。
- 文档明确说明：Phase 1 不拆大量 Agent tools，不做任意 JSON 搜索、复杂多跳路径、RAG 生产投影、Warehouse 分析投影或 LLM 解释。
- 文档明确区分：Registry / RelationInstance / Provenance / Raw Evidence 是事实基础，Search / RAG / Graph / Warehouse 是可重建投影。
- 文档明确规定：所有投影记录必须保留 `source_fact_id / object_id / relation_id / provenance_refs / projection_run_id` 等回钻键。
- 文档明确给出 Phase 1 数据量边界、查询默认限制和升级触发条件。
- 文档明确 `ONTOLOGY_SCHEMA.md` 和 `KNOWLEDGE_REPORT.md` 是 OAG Phase 1 的上下文产物。
- 所有图表使用 Mermaid，可直接在 Markdown 中渲染。
