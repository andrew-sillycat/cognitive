---
title: [溯源治理] 全链路追溯与事实血缘治理
version: v2.0
status: Draft
author: DinTal 架构组
date: 2026-05-28
last_updated: 2026-05-28
---

# [溯源治理] 全链路追溯与事实血缘治理

> Trace / Provenance / Audit / Lineage Governance Engine for Trusted Knowledge Operations

[溯源治理] 定义 Harvest 的可信记录与事实血缘治理底座。它统一记录原始证据、候选事实、事实裁决、OAG 查询、Agent 推理、工具调用和业务动作之间的链路，提供证据回钻、审计回放、事实血缘查询和数据断层发现能力。

[溯源治理] 的核心问题不是“系统哪里需要改进”，而是：

- 这件事是怎么发生的？
- 这个事实从哪里来？
- 这个字段由哪些证据支撑？
- 这个事实经过了哪些抽取、评估和审核？
- 这个回答或动作消费了哪些 OAG 事实？
- 如果结果错误，能否追到来源、规则、模型、审核人和数据源？
- 链路中是否存在 missing evidence、orphan projection、missing review audit、missing action lineage 等数据断层？

---

## 11.1 定位与边界

### 11.1.1 一句话定位

> [溯源治理] 是 Harvest 的全链路追溯与事实血缘治理引擎，负责实时留痕、事实血缘建链、审计回放、证据回钻和链路健康检查。

它是 [认知中心] 知识飞轮工作台的追溯数据底座，但不是 [认知中心] 的运行引擎。

```text
[溯源治理]：发现链路断点。
[认知中心]：分析断点对知识飞轮的影响。
```

### 11.1.2 [溯源治理] 负责什么

| 能力 | 说明 |
|---|---|
| Trace Capture | 记录采集、抽取、入库、查询、推理、工具调用、动作等运行事件。 |
| Provenance Binding | 将 Entity / Relation / 字段值与 RawEvidence、抽取过程、TrustGate、ReviewDecision 绑定。 |
| Lineage Linking | 串联 RawEvidence → Candidate → TrustGate → ReviewDecision → Entity / Relation → OAG Query → Answer / Action。 |
| Audit Logging | 记录人、Agent、系统对事实、审核、查询、动作、策略、本体的关键操作。 |
| Evidence Drilldown | 从事实、回答、动作反查证据摘要和 raw evidence anchor。 |
| Trace Query / Replay | 支持按事实、回答、动作、审核、来源、运行批次回放链路。 |
| Lineage Health Check | 发现证据断层、审核断层、消费断层、动作断层、投影断层、版本断层等追溯健康问题。 |

### 11.1.3 [溯源治理] 不负责什么

| 不负责 | 归属 |
|---|---|
| 裁决事实是否可信 | [事实入库] TrustGate / ReviewDecision |
| 修改 Entity / RelationInstance | [事实入库] 通过 ontology Registry interface |
| 生成 OAG 消费视图 | [事实消费] |
| 生成能力洞察、能力缺口、飞轮数据集 | [认知中心] Flywheel Analysis Engine |
| 做工作台页面 | [认知中心] Workbench |
| 做 BI / 任意 SQL / 任意 Dashboard | 外部 BI / 数仓系统 |
| 调用 LLM 总结洞察 | [认知中心] Phase 2+，且输出只能是 candidate |
| 自动修复事实或本体 | [本体引擎] / [事实入库] / 治理流程 |

---

## 11.2 在整体架构中的位置

```mermaid
flowchart TD
    S06["[采集适配] 数据供给运行时<br/>SupplyRun / RawEvidence / SkillRunTrace"]
    S07["[事实入库] 业务[事实入库]<br/>Candidate / TrustGate / ReviewDecision / Registry"]
    S08["[事实消费] OAG 可信业务[事实消费]图层<br/>business_graph_query / Projection"]
    S09["[业务推理] 推理引擎<br/>ReasoningTrace / ToolCall / Answer / Action"]
    S11["[溯源治理] 全链路追溯与事实血缘治理<br/>Trace / Provenance / Audit / Lineage Health"]
    S12["[认知中心] 知识飞轮工作台<br/>Flywheel Analysis / Dataset / Workbench"]

    S06 --> S11
    S07 --> S11
    S08 --> S11
    S09 --> S11
    S11 --> S12
    S07 --> S12
    S08 --> S12
    S09 --> S12
```

[溯源治理] 接收 [采集适配]-[业务推理] 的运行事件和事实链路，形成可审计的 trace / provenance / audit / lineage 数据。[认知中心] 可以读取这些数据并做聚合分析，但 [溯源治理] 不生成 [认知中心] 的 OperationalSignal、CapabilityGap、FlywheelDataset 或 WorkbenchSnapshot。

---

## 11.3 核心对象与追溯范围

### 11.3.1 追溯对象

| 对象 | 追溯重点 |
|---|---|
| RawEvidence | 来源、采集时间、content hash、证据 anchor、访问权限。 |
| EntityCandidate / RelationCandidate | 由哪个 Skill / Source / RawEvidence 抽取，为什么进入 TrustGate。 |
| TrustGateResult | 命中哪些规则、置信度、阈值、质量状态建议。 |
| ReviewTask / ReviewDecision | 谁审核、何时审核、基于什么证据、做了什么裁决。 |
| Entity / RelationInstance | 事实字段来源、质量状态、schema version、provenance refs。 |
| OAGQueryResult | 查询请求、命中对象、过滤策略、质量状态、返回证据摘要。 |
| ReasoningTrace / ToolCall | Agent 为什么调用工具、消费了哪些 OAG 事实。 |
| Answer / Action | 回答或动作基于哪些事实、证据、策略和审批。 |
| Projection | Search / RAG / Graph / Warehouse 投影来源于哪些 L1 事实。 |

### 11.3.2 统一引用格式

[溯源治理] 不直接复制大对象，统一通过 ref 串联链路：

```yaml
ObjectRef:
  ref_type: raw_evidence | candidate | entity | relation | review_task | review_decision | oag_query | answer | action | projection | trace | policy | schema
  ref_id: company_001
  property_path: props.legal_name
  schema_version: battery_supply_chain.v1
```

---


## 子文档索引

本域已按主题拆分为独立文档，正文见下表；README 保留定位（11.1）、架构位置（11.2）、核心对象（11.3）与数据模型总览（11.11）。

| 文档 | 覆盖内容 |
|---|---|
| [采集与绑定](采集与绑定.md) | 11.4 Trace Capture / 11.5 Provenance Binding / 11.6 Lineage Linking |
| [血缘审计与回钻](血缘审计与回钻.md) | 11.7 Audit Logging / 11.8 Evidence Drilldown / 11.9 Trace Query / Replay / 11.10 Lineage Health Check |
| [查询边界与策略](查询边界与策略.md) | 11.12 写入边界 / 11.13 接口关系 / 11.14 权限脱敏保留 / 11.15 Phase 1 / 11.16 非目标 |
| [工作台契约](工作台契约.md) | 11.17 可视化与工作台契约 |
| [ADR](../../../rationale/adr-溯源治理.md) | 11.18 架构决策记录 |

---

## 11.11 数据模型总览

```mermaid
erDiagram
    TRACE_RECORD ||--o{ LINEAGE_EDGE : links
    TRACE_RECORD ||--o{ AUDIT_LOG : audits
    FACT_PROVENANCE ||--o{ LINEAGE_EDGE : participates
    RAW_EVIDENCE_REF ||--o{ FACT_PROVENANCE : supports
    REVIEW_DECISION ||--o{ AUDIT_LOG : recorded_by
    ENTITY ||--o{ FACT_PROVENANCE : has
    RELATION_INSTANCE ||--o{ FACT_PROVENANCE : has
    LINEAGE_HEALTH_FINDING }o--|| LINEAGE_EDGE : detects

    TRACE_RECORD {
      string trace_id
      string tenant_id
      string event_type
      string actor_type
      string actor_id
      string subject_type
      string subject_id
      string parent_trace_id
      string root_trace_id
      string status
      datetime occurred_at
    }

    FACT_PROVENANCE {
      string provenance_id
      string tenant_id
      string object_type
      string object_id
      string property_path
      string value_fingerprint
      string quality_state
      string schema_version
      float confidence
      datetime created_at
    }

    LINEAGE_EDGE {
      string edge_id
      string tenant_id
      string from_type
      string from_id
      string to_type
      string to_id
      string relation_type
      string trace_id
      datetime created_at
    }

    AUDIT_LOG {
      string audit_id
      string tenant_id
      string actor_type
      string actor_id
      string action
      string target_type
      string target_id
      string trace_id
      datetime occurred_at
    }

    LINEAGE_HEALTH_FINDING {
      string finding_id
      string tenant_id
      string finding_type
      string severity
      string target_type
      string target_id
      string status
      datetime created_at
    }
```

---

## 11.17 / 11.18

- 可视化与工作台契约见 [工作台契约](工作台契约.md)。
- 架构决策记录（ADR）见 [ADR](../../../rationale/adr-溯源治理.md)。
