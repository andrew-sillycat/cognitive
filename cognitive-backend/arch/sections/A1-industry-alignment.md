---
title: "附录 A1: 业界术语对齐与借鉴清单"
version: v1.0
status: Draft
author: DinTal 架构组
date: 2026-05-27
last_updated: 2026-05-28
---

# 附录 A1: 业界术语对齐与借鉴清单

> Graphify / CodeGraph / Palantir Foundry 术语对齐、差异分析和选择性借鉴。

本文不是设计决策本身，而是决策的背景材料。设计详见 [§07 业务事实入库](07-fact-ingestion.md) 和 [§08 OAG 可信业务事实消费图层](08-oag-consumption.md)。

---

## 术语对照

| 业界术语 / 产品概念 | 典型产品 | Harvest / Ontology 对应 | 采用边界 |
|---------------------|----------|--------------------------|----------|
| Code Graph | CodeGraph / Graphify | 不直接对应 | 代码结构图，不作为企业业务事实模型。 |
| Graph Query | Graphify | `business_graph_query` / OAG Query | 借鉴 Agent 查询形态，不复用 AST pipeline。 |
| Graph Report | Graphify | `KNOWLEDGE_REPORT.md` | 借鉴上下文报告形态，不复用代码报告结构。 |
| Object Type | Palantir Ontology | `EntityTypeDef` | 业务对象类型定义。 |
| Object Instance | Palantir Ontology | `Entity` | Registry 中的业务对象实例。 |
| Backing Dataset | Palantir Foundry | Entity Registry / 后续 external backing table | Phase 1 以 Registry 为 backing source，Phase 2 可映射外部同步表。 |
| Link Type | Palantir Ontology | `RelationDef` | 关系类型定义，支持派生关系和显式关系。 |
| Link Instance | Palantir Ontology | RelationView / RelationInstance | property_ref 关系派生生成；explicit / ai_extract 关系落 RelationInstance。 |
| Object Storage | Palantir Ontology | MySQL generated columns + indexes | 不建独立服务，先用 ontology 驱动的轻量索引。 |
| OSDK / Typed Query | Palantir OSDK | `QueryView` / `RelationView` | Go 进程内从 OntologyModel 派生查询能力。 |
| Action | Palantir Ontology | Registry interface / future ActionDef | Phase 1 写入路径是 Indexer → Registry；ActionDef 延后。 |
| Lineage | Palantir Foundry | `FactProvenance` | 每条事实保留来源、抽取方式、置信度和证据锚点。 |
| Security Policy | Palantir Ontology | `tenant_id + permission_scope + quality_state` | 借鉴策略分层，不在 Phase 1 引入复杂 ABAC。 |
| Object Lifecycle | Palantir Ontology | `quality_state` | 用质量状态控制 OAG 默认可见性和投影资格。 |

## Graphify / CodeGraph 对齐边界

Graphify 和 CodeGraph 的核心事实源是 Git repo、AST、Markdown docs 和代码语义聚类。Harvest 不复用其 AST / repository analysis pipeline，只借鉴消费形态：

```text
稳定事实源 -> 可重建图投影 -> 可查询接口 -> Agent 上下文报告 -> 人类可视化
```

如需快速 PoC，可提供 `ExportGraphifyCompatible()` 导出 graph.json-like snapshot，但该导出只是调试和互操作格式，不是业务事实源。

## Palantir Foundry / Ontology 对齐边界

| 维度 | Palantir Foundry | Dintal Harvest | 差异本质 |
|------|------------------|----------------|----------|
| 事实生成 | Pipeline 精确映射成 Object 和 Link | AI 抽取候选，Trust Gate + Review 决定质量状态 | Palantir 拒绝黑盒猜测；Harvest 拥抱非结构化，人守底线 |
| 多源冲突 | 规则融合 source of truth | 冲突进入 `quality_state=conflict`，异步仲裁 | Palantir 投入入库前规则；Harvest 延迟到审核时处理 |
| 持久化 | Ontology 为 backing dataset 之上的逻辑层 | Ontology 物理化为 Registry + RelationInstance | Palantir 高代价 lakehouse；Harvest 低代价 MySQL |
| 权限 | 行级 / 属性级安全策略 | `tenant_id + quality_state + permission_scope` 粗粒度 | Harvest 优先 Agent 知识喂养和快速落地 |
| 写入路径 | Action 显式、审计化、受控 | Indexer → Registry 唯一写入；ReviewDecision 轻量 Action | 不引入完整 Action 平台 |

| Palantir 层 | Harvest 对应 | 采用边界 |
|-------------|-------------|----------|
| Foundry Platform | DinTalClaw | 不建设完整数据平台 |
| Magritte / Transform | Harvest Indexer | Indexer 是唯一写入发起方 |
| Backing Dataset | Entity Registry / RelationInstance | Phase 2 可映射外部 backing table |
| Object Storage | MySQL generated columns + indexes | 不建独立服务 |
| OSQL / OSDK | QueryView / RelationView | Go 进程内派生 |

### Palantir → Harvest OAG 选择性借鉴

Harvest OAG 借鉴 Palantir 的重点不是 Foundry 平台能力，而是“对象化、关系化、类型化、可追溯、受控消费”的设计思想。

| 借鉴点 | Harvest OAG 落地 | 采用边界 |
|---|---|---|
| Object / Link typed consumption | `BusinessObjectView`、`BusinessRelationView`、`QueryView`、`RelationView` | Agent 查询对象和关系，不直接查表。 |
| Backing source 思想 | Registry / RelationInstance / Raw Evidence / Phase 2 external backing table | Phase 1 不建设 lakehouse；Registry 仍是事实源。 |
| Lineage 一等化 | `FactProvenance`、`EvidenceSummary`、`SourceSummary` | OAG 返回事实时默认带可信解释摘要。 |
| Object-level Action 审计思想 | ReviewDecision / correction_request / future ActionDef | Phase 1 只落审核闭环，不做完整 Action 平台。 |
| Typed Query / Schema Guide | `ONTOLOGY_SCHEMA.md`、`business_graph_query` query_type | 不生成外部 OSDK，Go 进程内派生。 |
| Security policy 分层 | tenant boundary、role scope、object/field allowlist、quality_state allowlist、evidence expansion permission | Phase 1 不做复杂 ABAC / policy engine。 |
| Object lifecycle / visibility | `quality_state` 控制默认查询和投影资格 | OAG 消费状态，不修改状态。 |

### 不借鉴的 Palantir 能力

| 不借鉴 | 原因 |
|---|---|
| 完整 Foundry 数据平台 | Harvest 目标不是 lakehouse / 数据工程平台。 |
| 低代码业务应用构建器 | 会把 OAG 扩成业务应用平台，偏离可信事实消费层定位。 |
| 完整 Workflow / Action 平台 | 超出 §08，与 DinTalClaw / 外部业务系统边界冲突。 |
| 复杂 ABAC / Policy Engine | Phase 1 成本过高，先用固定 scope 和 allowlist。 |
| 双向 SaaS 写回 | Harvest 当前只做事实消费和审核闭环，不做业务系统写操作。 |
| 独立 Ontology HTTP/gRPC 服务 | Phase 1 保持 Go module + Registry interface，避免服务化复杂度。 |

## 最小借鉴清单

| 借鉴 | 设计 | 实现代价 |
|------|------|----------|
| 轻量 Action payload | ReviewDecision 记录 payload，Registry interface 应用 | 复用状态机 |
| Backing Data 摘要 | 查询返回 `source_summary` / `evidence_summary` | Provenance 聚合 |
| ONTOLOGY_SCHEMA.md | 自动生成 EntityType / RelationType / query hints | 模板生成 |
| 关系派生 | `RelationDef.derivation` 声明 property_ref / explicit / ai_extract | YAML + Projector |
| 轻量 Object Storage | `PropertyDef.searchable/filterable` 驱动 MySQL 索引 | schema + migration |
| Typed Query | `Projector.QueryView()` 派生可搜索/过滤/遍历能力 | Go 结构体 |
| 向量化属性声明 | `PropertyDef.vectorized` 声明 Phase 2 semantic / hybrid retrieval 候选召回字段 | 元数据 + 投影预留 |
| 统一 RelationView | 合并 props 派生关系与显式 RelationInstance | Projector 层 |
| Lazy Resolution | 返回多个相似实体，Agent 运行时判断 | 不做入库前 golden record |

## Phase 1 明确不借鉴

完整 Foundry 平台、独立 Object Storage 服务、复杂 ABAC 权限系统、低代码应用构建器、跨系统 Action 执行、双向 SaaS 写回和独立 HTTP/gRPC ontology 服务。

