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

## 11.4 Trace Capture：运行事件采集

Trace Capture 负责记录系统运行中的关键事件。

### 11.4.1 事件类型

```text
SupplyRunStarted
SupplyRunCompleted
RawEvidenceSaved
SkillRunStarted
SkillRunCompleted
EntityCandidateCreated
RelationCandidateCreated
CandidateHandoffCreated
TrustGateEvaluated
ReviewTaskCreated
ReviewDecisionSubmitted
EntityUpserted
RelationUpserted
FactProvenanceCreated
OAGQueryExecuted
EvidenceLookupExecuted
ProjectionRefreshed
IntentResolved
QueryPlanGenerated
ReasoningStepExecuted
ToolCalled
AnswerGenerated
ActionProposed
ActionExecuted
PolicyEvaluated
SchemaVersionChanged
```

> `SupplyRunCompleted` 要存成**可派生信号的读数形状**，不是"跑完归档"的日志。除起止/状态外，须携带可算出对齐差异的字段：抽取行数、识别命中率、相对契约的新增/消失字段、freshness 实际 vs 目标、错误分类。这些读数是 [认知中心] 供给健康（对齐探针）与本章 `source_supply_drift` 断层的输入；只存 `{started, finished, status}` 则探针失明。本章只负责把读数**留痕**，把读数聚合成 OperationalSignal / 就绪度归 [认知中心]（见 11.1.3 边界）。

### 11.4.2 TraceRecord

```yaml
TraceRecord:
  trace_id: trace_001
  tenant_id: tenant_001
  event_type: OAGQueryExecuted
  event_time: 2026-05-28T10:00:00Z

  actor:
    actor_type: user | agent | system | skill
    actor_id: agent_001
    role: ReasoningAgent

  subject:
    subject_type: query | candidate | entity | relation | review | action | projection
    subject_id: query_001

  parent_trace_id: trace_parent_001
  root_trace_id: trace_root_001

  input_refs:
    - ref_type: entity
      ref_id: company_001

  output_refs:
    - ref_type: oag_result
      ref_id: oag_result_001

  evidence_refs:
    - ref_type: raw_evidence
      ref_id: raw_001

  policy_refs:
    - ref_type: policy
      ref_id: trust_policy_v1

  status: success | failed | partial
  error_code: ""
```

### 11.4.3 写入原则

- TraceRecord 追加写，不覆盖历史记录。
- 大 payload 不进入 TraceRecord，只保存 ref、hash、summary。
- 所有 trace 必须包含 `tenant_id`、`event_type`、`event_time`、`actor`、`subject`。
- Trace 写入失败不能让事实链静默断裂；关键事件至少要留下失败告警或补偿任务。

---

## 11.5 Provenance Binding：事实与证据绑定

Provenance Binding 负责把事实字段和来源证据、抽取过程、质量裁决、人工审核绑定。

### 11.5.1 字段级 provenance

[溯源治理] 必须支持字段级 provenance，而不是只支持 Entity 级 provenance。

例如：

```text
entity:company_001.props.legal_name
entity:company_001.props.registered_capital
relation:supplier_of_001.props.supply_ratio
```

原因是同一个 Entity 的不同字段可能来自不同数据源、不同时间、不同审核人和不同证据。

### 11.5.2 FactProvenance

```yaml
FactProvenance:
  provenance_id: prov_001
  tenant_id: tenant_001

  fact_ref:
    object_type: entity | relation
    object_id: company_001
    property_path: props.legal_name

  value_fingerprint: sha256:xxx
  schema_version: battery_supply_chain.v1

  source_refs:
    - ref_type: raw_evidence
      ref_id: raw_001

  extraction:
    skill_run_id: skill_run_001
    extraction_trace_id: trace_extract_001
    extractor_version: supplier_extractor_v3

  trust:
    trust_gate_trace_id: trace_gate_001
    confidence: 0.91
    quality_state: verified

  review:
    review_task_id: review_task_001
    review_decision_id: review_decision_001
    reviewer_id: user_123

  created_at: 2026-05-28T10:00:00Z
```

### 11.5.3 可信事实强约束

默认消费范围内的 verified fact 必须具备 provenance：

```text
quality_state = verified
  -> must have FactProvenance
  -> FactProvenance must have source_refs or explicit manual assertion audit
```

如果缺失 provenance，[溯源治理] 应生成 `LineageHealthFinding`，[事实消费] 默认消费层应能识别并降级或排除。

---

## 11.6 Lineage Linking：事实血缘建链

Lineage Linking 负责把跨模块对象串成事实血缘图。

### 11.6.1 标准链路

```text
RawEvidence
  -> EntityCandidate / RelationCandidate
  -> TrustGateResult
  -> ReviewTask / ReviewDecision
  -> Entity / RelationInstance
  -> OAGQueryResult
  -> ReasoningTrace
  -> Answer / Action
```

### 11.6.2 LineageEdge

```yaml
LineageEdge:
  edge_id: lineage_001
  tenant_id: tenant_001

  from_ref:
    ref_type: raw_evidence
    ref_id: raw_001

  to_ref:
    ref_type: entity_candidate
    ref_id: candidate_001

  relation_type: derived_from | extracted_by | evaluated_by | approved_by | materialized_as | consumed_by | triggered | superseded_by
  trace_id: trace_001
  created_at: 2026-05-28T10:00:00Z
```

### 11.6.3 关系类型

| relation_type | 含义 |
|---|---|
| `derived_from` | 候选或事实来源于某证据。 |
| `extracted_by` | 候选由某 SkillRun / Extractor 生成。 |
| `evaluated_by` | 候选被 TrustGate 或策略评估。 |
| `approved_by` | 候选被 ReviewDecision 裁决。 |
| `materialized_as` | 候选入库为 Entity / RelationInstance。 |
| `consumed_by` | 事实被 OAG 查询、回答、动作或投影消费。 |
| `triggered` | 一个事件触发另一个事件。 |
| `superseded_by` | 旧事实被新事实、修正或版本替代。 |

---

## 11.7 Audit Logging：审计记录

Audit Logging 记录有责任归属的操作。

### 11.7.1 审计范围

| 操作 | 必须审计 |
|---|---:|
| 人工审核 ReviewDecision | 是 |
| 管理员重放或修正 | 是 |
| 权限敏感查询 | 是 |
| 数据修正、merge、split | 是 |
| Action 执行 | 是 |
| 本体变更 | 是 |
| 策略变更 | 是 |
| 普通只读查询 | 记录 trace，按策略决定是否进入 audit |

### 11.7.2 AuditLog

```yaml
AuditLog:
  audit_id: audit_001
  tenant_id: tenant_001

  actor:
    actor_type: user | agent | system
    actor_id: user_123
    role: DomainReviewer

  action: review.approve

  target_ref:
    ref_type: review_task
    ref_id: review_task_001

  before_ref:
    ref_type: candidate
    ref_id: candidate_001

  after_ref:
    ref_type: entity
    ref_id: company_001

  reason: "证据充分，和工商注册信息一致"
  trace_id: trace_review_001
  occurred_at: 2026-05-28T10:00:00Z
```

### 11.7.3 审计原则

- 审计日志不可被业务流程覆盖。
- 人工动作必须记录 actor。
- Agent 动作必须记录 agent identity、tool、input/output refs。
- 敏感 Action 必须能反查输入事实、策略命中和审批链。
- 审计记录不能替代业务事实，只是责任链。

---

## 11.8 Evidence Drilldown：证据回钻

Evidence Drilldown 支持从事实、回答、动作和审核裁决反查证据。

### 11.8.1 回钻路径

```text
Fact -> FactProvenance -> RawEvidence
Answer -> OAGQuery -> Fact -> FactProvenance -> RawEvidence
Action -> ReasoningTrace -> OAGQuery -> Fact -> FactProvenance -> RawEvidence
ReviewDecision -> Candidate -> RawEvidence
Projection -> Registry Object -> FactProvenance -> RawEvidence
```

### 11.8.2 EvidenceSummary

```yaml
EvidenceSummary:
  evidence_ref: raw_evidence_001
  source_type: api | file | webhook | manual | third_party_crawler
  source_name: qichacha_api
  captured_at: 2026-05-28T09:50:00Z
  content_hash: sha256:xxx

  anchor:
    page: 3
    offset: 120
    field_path: company.legal_name

  summary: "工商登记名称显示为宁德时代新能源科技股份有限公司"
  access_policy: default | restricted | confidential
```

### 11.8.3 权限原则

- 默认返回 evidence summary，不直接展开 raw body。
- raw evidence 展开受权限控制。
- 证据引用必须可校验 hash。
- raw evidence 被删除或过期时，provenance 仍保留 tombstone ref。

---

## 11.9 Trace Query / Replay：追溯查询与回放

Trace Query 提供面向事实血缘和审计回放的查询能力。

### 11.9.1 查询类型

| query_type | 回答的问题 |
|---|---|
| `fact_lineage` | 这个事实从哪里来？ |
| `answer_lineage` | 这个回答用了哪些事实和证据？ |
| `action_lineage` | 这个动作基于什么触发，是否有审批？ |
| `review_lineage` | 这个审核裁决基于什么候选和证据？ |
| `source_impact` | 某个数据源影响了哪些事实、回答或投影？ |
| `run_replay` | 某次采集、抽取、推理或投影运行产生了什么？ |
| `lineage_health` | 某个对象或范围是否存在链路断层？ |

### 11.9.2 trace_query

```yaml
trace_query:
  query_type: fact_lineage | answer_lineage | action_lineage | review_lineage | source_impact | run_replay | lineage_health

  target:
    trace_ids: []
    entity_ids: []
    relation_ids: []
    candidate_ids: []
    review_decision_ids: []
    answer_ids: []
    action_ids: []
    source_refs: []

  constraints:
    tenant_id: tenant_001
    time_range: 2026-05-01..2026-05-28
    max_depth: 5
    include_raw_evidence: false
    permission_scope: default

  output:
    include_events: true
    include_evidence_summary: true
    include_audit: true
    include_graph: true
```

### 11.9.3 TraceQueryResult

```yaml
TraceQueryResult:
  root_ref:
    ref_type: entity
    ref_id: company_001

  nodes:
    - ref_type: raw_evidence
      ref_id: raw_001
      label: 工商 API 响应
    - ref_type: entity_candidate
      ref_id: candidate_001
      label: 候选公司事实
    - ref_type: entity
      ref_id: company_001
      label: 已验证公司事实

  edges:
    - from: raw_001
      to: candidate_001
      relation_type: derived_from
    - from: candidate_001
      to: company_001
      relation_type: materialized_as

  events:
    - trace_id: trace_extract_001
      event_type: EntityCandidateCreated
    - trace_id: trace_gate_001
      event_type: TrustGateEvaluated

  evidence_summaries:
    - evidence_ref: raw_001
      summary: 工商登记名称匹配

  audit_logs:
    - audit_id: audit_001
      action: review.approve

  health_findings:
    - finding_id: lineage_gap_001
      finding_type: missing_schema_version

  warnings:
    - code: raw_evidence_restricted
      message: 原始证据受权限限制，仅返回摘要
```

---

## 11.10 Lineage Health Check：血缘健康检查与数据断层发现

Lineage Health Check 是 [溯源治理] 的治理能力。它检查追溯链是否完整、证据是否可达、状态是否一致。

它不生成业务洞察，不判断业务能力好坏，只识别事实血缘和审计链路上的断点。

### 11.10.1 数据断层类型

| 断层类型 | 说明 | 风险 |
|---|---|---|
| `missing_fact_provenance` | verified fact 没有 FactProvenance。 | 事实不可解释，不应默认高置信消费。 |
| `missing_evidence` | provenance 没有 source_refs。 | 找不到证据来源。 |
| `missing_extraction_trace` | candidate 没有 extraction trace / skill_run_id。 | 无法复盘抽取质量。 |
| `missing_review_audit` | ReviewDecision 没有 audit log。 | 人工裁决不可审计。 |
| `missing_materialization` | approve 后没有 materialized_as Entity / Relation。 | 审核通过但事实未入库。 |
| `orphan_candidate` | candidate 无来源或无后续状态。 | 候选悬挂，状态机断裂。 |
| `orphan_projection` | 投影对象找不到 Registry source。 | 投影污染或与事实源不一致。 |
| `missing_answer_lineage` | Answer 找不到 OAG query / fact refs。 | 回答不可追溯。 |
| `missing_action_lineage` | Action 找不到 reasoning trace、事实依据或审批。 | 安全与合规风险高。 |
| `schema_version_gap` | fact / provenance 缺少 schema_version 或版本不一致。 | 本体演化不可追踪。 |
| `source_supply_drift` | SupplyRun 读数显示源相对契约漂移（新增/消失字段、命中率骤降、freshness 持续违约）。 | 事实与现实或与本体契约错位，需归因为补采 / 本体候选。 |

### 11.10.2 LineageHealthFinding

```yaml
LineageHealthFinding:
  finding_id: lineage_gap_001
  tenant_id: tenant_001
  finding_type: missing_evidence | missing_extraction_trace | missing_review_audit | orphan_candidate | orphan_projection | missing_answer_lineage | missing_action_lineage | schema_version_gap
  severity: low | medium | high | critical

  target_ref:
    ref_type: entity | relation | candidate | answer | action | projection
    ref_id: company_001
    property_path: props.legal_name

  expected_links:
    - source_refs
    - extraction_trace_id
    - trust_gate_trace_id

  missing_links:
    - source_refs

  impact:
    - cannot_explain_fact
    - should_exclude_from_default_oag
    - audit_incomplete

  suggested_action:
    - request_evidence_backfill
    - reopen_review
    - rebuild_projection
    - mark_fact_unverified

  status: open | acknowledged | fixed | ignored
  created_at: 2026-05-28T10:00:00Z
```

### 11.10.3 检查规则

| 规则 | 触发 finding |
|---|---|
| verified fact must have provenance | `missing_fact_provenance` |
| provenance must have source_refs or manual assertion audit | `missing_evidence` |
| candidate must link to extraction trace | `missing_extraction_trace` |
| accepted candidate must materialize as entity/relation | `missing_materialization` |
| review decision must have audit log | `missing_review_audit` |
| OAG result object must link to Registry object | `orphan_oag_result` |
| projection object must link to Registry object | `orphan_projection` |
| answer must link to OAG query result | `missing_answer_lineage` |
| action must link to reasoning trace and approval if required | `missing_action_lineage` |
| fact/provenance must carry schema_version | `schema_version_gap` |

### 11.10.4 实时与异步边界

| 能力 | 执行方式 | 说明 |
|---|---|---|
| TraceRecord 写入 | 实时 / 准实时 | 主流程发生事件时留痕。 |
| FactProvenance 绑定 | 实时 / 入库时 | 事实写入时必须绑定证据。 |
| AuditLog 写入 | 实时 | 人 / Agent / 系统动作发生时记录。 |
| LineageEdge 建链 | 实时 / 准实时 | 能同步建链则同步，否则由补偿任务补齐。 |
| 强约束检查 | 实时 | verified fact 必须有 provenance。 |
| 血缘健康扫描 | 异步 / 定期 | 扫 orphan、missing evidence、断链。 |
| 断层趋势分析 | [认知中心] 定期 | 不属于 [溯源治理]。 |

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

## 11.12 写入边界

[溯源治理] 只能写追溯、血缘、审计和健康检查类数据，不写业务事实。

| 对象 | [溯源治理] 是否写 | 说明 |
|---|---:|---|
| `TraceRecord` | 是 | 运行轨迹。 |
| `FactProvenance` | 是 / 通过 ontology 接口 | 字段和事实来源绑定。 |
| `LineageEdge` | 是 | 跨对象血缘链路。 |
| `AuditLog` | 是 | 审计日志。 |
| `LineageHealthFinding` | 是 | 数据断层和血缘健康问题。 |
| `Entity` | 否 | [事实入库] 写。 |
| `RelationInstance` | 否 | [事实入库] 写。 |
| `ReviewDecision` | 否 | [事实入库] 写，[溯源治理] 记录 audit。 |
| `OAGQueryResult` | 否 | [事实消费] 生成，[溯源治理] 记录 trace。 |
| `CapabilityGap` | 否 | [认知中心] 写。 |
| `FlywheelDataset` | 否 | [认知中心] 写。 |
| `OntologyModel` | 否 | [本体引擎] / 本体治理写。 |

---

## 11.13 与各章节接口关系

### 11.13.1 [采集适配] → [溯源治理]

[采集适配] 在采集、抽取、候选交接时写 trace：

```text
SupplyRunStarted
RawEvidenceSaved
SkillRunCompleted
CandidateHandoffCreated
```

### 11.13.2 [事实入库] → [溯源治理]

[事实入库] 在事实裁决时写 trace / provenance / audit：

```text
CandidateReceived
TrustGateEvaluated
ReviewTaskCreated
ReviewDecisionSubmitted
EntityUpserted
RelationUpserted
FactProvenanceCreated
```

### 11.13.3 [事实消费] → [溯源治理]

[事实消费] 在 OAG 查询和投影刷新时写 trace：

```text
OAGQueryExecuted
EvidenceLookupExecuted
ProjectionRefreshed
SchemaDocGenerated
KnowledgeReportGenerated
```

### 11.13.4 [业务推理] → [溯源治理]

[业务推理] 在推理、工具调用和回答生成时写 trace：

```text
IntentResolved
QueryPlanGenerated
ToolCalled
AnswerGenerated
ActionProposed
ActionExecuted
```

### 11.13.5 [认知中心] 读取 [溯源治理]

[认知中心] 读取 [溯源治理] 的：

```text
TraceRecord
FactProvenance
LineageEdge
AuditLog
LineageHealthFinding
EvidenceSummary
```

用于生成：

```text
OperationalSignal
CapabilityGap
FlywheelDataset
WorkbenchSnapshot
```

[认知中心] 可以聚合断层趋势和影响，但 [溯源治理] 只发现链路断点。

---

## 11.14 权限、脱敏与保留策略

### 11.14.1 默认访问策略

| 数据 | 默认访问 |
|---|---|
| Trace metadata | 租户内默认可见，敏感字段脱敏。 |
| Evidence summary | 受租户和权限控制。 |
| Raw evidence body | 默认不可展开。 |
| Reviewer identity | 仅管理员 / 审计员 / 授权角色可见。 |
| Sensitive Action audit | 仅管理员 / 合规角色可见。 |
| LLM prompt / tool input | 需要脱敏后可见。 |
| LineageHealthFinding | 默认对治理角色可见。 |

### 11.14.2 脱敏原则

- trace 可见不等于 raw evidence 可见。
- audit actor 可按权限脱敏。
- prompt / answer trace 必须支持敏感字段遮蔽。
- 删除 raw evidence 时，保留 evidence tombstone 和 hash。
- 跨租户 trace 严禁查询。

### 11.14.3 保留策略

| 数据 | 保留策略 |
|---|---|
| TraceRecord metadata | 长期保留或冷热分层。 |
| FactProvenance | 跟随事实生命周期长期保留。 |
| AuditLog | 按合规要求长期保留。 |
| Raw evidence body | 按租户 / 来源策略保留。 |
| ReasoningTrace detail | 可按时间归档或压缩。 |
| ToolCall payload | 脱敏后保留，原文可短期保留。 |
| Projection trace | 可重建，保留摘要即可。 |
| LineageHealthFinding | 保留状态变更历史，支持 [认知中心] 聚合。 |

---

## 11.15 Phase 1 落地范围

### 11.15.1 Phase 1 做

```text
1. TraceRecord 基础模型
2. FactProvenance 字段级模型
3. LineageEdge 基础链路
4. AuditLog 基础审计
5. trace_query 最小查询接口
6. EvidenceSummary 回钻
7. verified fact provenance 强约束
8. LineageHealthFinding 基础规则
9. OAG query trace
10. ReviewDecision audit
```

### 11.15.2 Phase 1 不做

```text
1. 完整链路图可视化
2. 分布式 tracing 平台
3. OpenTelemetry 全量接入
4. LLM trace 深度分析
5. 自动业务洞察
6. BI 查询
7. 任意复杂图查询
8. 自动修复数据
9. 跨租户审计聚合
10. 完整数据血缘平台替代品
```

### 11.15.3 最小闭环

```text
RawEvidence
  -> Candidate
  -> TrustGate
  -> ReviewDecision
  -> Entity / Relation
  -> OAGQuery
  -> Answer

任意节点都能反查前序证据链；verified fact 缺少 provenance 时必须产生 LineageHealthFinding。
```

---

## 11.16 非目标

[溯源治理] 不追求成为通用数据治理平台。

非目标包括：

- 不做通用数仓血缘；
- 不替代 Data Catalog；
- 不替代 BI；
- 不做任意图查询平台；
- 不自动修复数据；
- 不生成能力洞察；
- 不生成业务建议；
- 不做人机审核工作台；
- 不直接修改事实或本体。

[溯源治理] 的边界是：

> 围绕 Harvest 知识事实生命周期，记录链路、串联血缘、审计回放、证据回钻、发现数据断层。

---

## 11.17 可视化与工作台契约

[溯源治理] 不提供完整工作台页面，但必须为 [认知中心] 的 Lineage Governance 页面提供稳定的查询、视图、处理和权限契约。

[认知中心] 可以展示事实血缘、断层列表、证据回钻和审计回放，也可以提交治理处理动作；但 [认知中心] 不能绕过 [溯源治理]、[事实入库]、[事实消费]、[业务推理] 或 [本体引擎] 直接修改追溯链、事实、投影、推理记录或本体。

### 11.17.1 契约定位

[溯源治理] 的可视化契约回答：

```text
页面能查什么？
页面能展示什么？
页面能提交什么处理动作？
页面不能做什么？
哪些动作必须转交给 [采集适配] / [事实入库] / [事实消费] / [业务推理] / [本体引擎]？
哪些内容受权限和脱敏约束？
```

[认知中心] 的 Lineage Governance 页面只能消费这些契约，不能直接访问底层 trace / provenance / audit 表，也不能绕过治理流程修复数据。

### 11.17.2 [溯源治理] 提供给页面的能力

| 能力 | 页面用途 | [溯源治理] 输出 |
|---|---|---|
| `lineage_health_query` | 查询断层列表 | `LineageHealthFinding[]` |
| `trace_query` | 查询事实、回答、动作、审核链路 | `TraceQueryResult` |
| `lineage_graph_query` | 渲染事实血缘图 | `LineageGraphView` |
| `evidence_summary_query` | 展示证据摘要和 anchor | `EvidenceSummary[]` |
| `audit_replay_query` | 展示审计回放 | `AuditReplayView` |
| `finding_handling_command` | 提交断层处理动作 | `FindingHandlingResult` |

### 11.17.3 LineageGraphView

[溯源治理] 应提供页面友好的血缘图视图，[认知中心] 只负责渲染，不直接拼底层 trace。

```yaml
LineageGraphView:
  graph_id: graph_company_001
  root_ref:
    ref_type: entity
    ref_id: company_001

  nodes:
    - node_id: raw_001
      ref_type: raw_evidence
      ref_id: raw_001
      label: 工商 API 响应
      node_kind: evidence
      status: available | restricted | tombstoned
      health:
        severity: none | low | medium | high | critical
        finding_refs: []

    - node_id: candidate_001
      ref_type: candidate
      ref_id: candidate_001
      label: Company 候选事实
      node_kind: candidate
      status: accepted

    - node_id: entity_company_001
      ref_type: entity
      ref_id: company_001
      label: 宁德时代新能源科技股份有限公司
      node_kind: fact
      status: verified

  edges:
    - edge_id: edge_001
      from: raw_001
      to: candidate_001
      relation_type: derived_from
      trace_id: trace_extract_001

    - edge_id: edge_002
      from: candidate_001
      to: entity_company_001
      relation_type: materialized_as
      trace_id: trace_ingest_001

  evidence_summaries:
    - evidence_ref: raw_001
      summary: 工商登记名称匹配
      access_policy: restricted

  audit_logs:
    - audit_id: audit_001
      action: review.approve
      actor_display: DomainReviewer#123

  health_findings:
    - finding_id: lineage_gap_001
      finding_type: missing_schema_version
      severity: medium

  warnings:
    - code: raw_evidence_restricted
      message: 原始证据受权限限制，仅返回摘要
```

设计原则：

- graph node 必须使用权限过滤后的 label。
- raw evidence 默认只返回 summary。
- finding 可以挂在节点或边上。
- [认知中心] 不直接访问底层 lineage / trace 表。

### 11.17.4 AuditReplayView

审计回放必须是经过脱敏和摘要化的 view，不是 raw audit log 直出。

```yaml
AuditReplayView:
  replay_id: replay_review_001
  root_ref:
    ref_type: review_decision
    ref_id: review_001

  timeline:
    - occurred_at: 2026-05-28T09:50:00Z
      event_type: CandidateCreated
      actor_display: supplier_extractor_v3
      summary: 从工商 API 响应中抽取 Company 候选事实
      trace_id: trace_extract_001

    - occurred_at: 2026-05-28T09:55:00Z
      event_type: TrustGateEvaluated
      actor_display: TrustGate
      summary: 置信度 0.82，低于 verified 阈值，进入人工审核
      trace_id: trace_gate_001

    - occurred_at: 2026-05-28T10:00:00Z
      event_type: ReviewDecisionSubmitted
      actor_display: DomainReviewer#123
      summary: 审核通过，写入 verified Entity
      trace_id: trace_review_001

  evidence_refs:
    - raw_001

  decision_refs:
    - review_001

  warnings: []
```

### 11.17.5 FindingHandlingCommand

[认知中心] 页面可以提交断层处理动作，但动作必须受 [溯源治理] 契约和权限策略限制。

```yaml
FindingHandlingCommand:
  finding_id: lineage_gap_001
  command: acknowledge | assign | create_review_task | request_evidence_backfill | trigger_projection_rebuild | trigger_trace_backfill | accept_risk | mark_fixed | ignore | reopen

  actor:
    actor_type: user
    actor_id: user_123
    role: DataArchitect

  reason: 历史导入数据，原始证据源已下线，暂时接受风险
  payload:
    assignee: user_456
    target_module: [事实入库]
```

```yaml
FindingHandlingResult:
  finding_id: lineage_gap_001
  status: accepted_risk
  emitted_actions:
    - action_type: create_review_task
      target_module: [事实入库]
      target_ref: review_task_009

  audit_log_id: audit_009
  warnings:
    - code: fact_not_modified
      message: Finding 处理不直接修改 Entity / Relation
```

### 11.17.6 页面允许做什么

| 页面动作 | 是否允许 | 实际效果 |
|---|---:|---|
| 查看断层列表 | 是 | 调用 `lineage_health_query`。 |
| 查看事实血缘图 | 是 | 调用 `lineage_graph_query`。 |
| 查看证据摘要 | 是 | 调用 `evidence_summary_query`。 |
| 申请展开 raw evidence | 是，需权限 | 返回 raw anchor 或拒绝。 |
| 查看审计回放 | 是 | 调用 `audit_replay_query`。 |
| acknowledge finding | 是 | 更新 finding 处理状态并写 audit。 |
| assign finding | 是 | 分配 owner / role。 |
| trigger projection rebuild | 是 | 转交 [事实消费]。 |
| request evidence backfill | 是 | 转交 [采集适配] / [事实入库]。 |
| create review task | 是 | 转交 [事实入库]。 |
| accept risk | 是，需权限 | 标记 finding 风险接受并写 audit。 |
| mark fixed | 是 | 仅在验证断层消失后关闭。 |
| ignore finding | 是，需权限 | 保留 audit，不删除 finding。 |

### 11.17.7 页面不能做什么

| 页面动作 | 是否允许 | 原因 |
|---|---:|---|
| 直接修改 Entity / Relation | 否 | 必须走 [事实入库] Registry / ReviewDecision。 |
| 直接修改 `quality_state` | 否 | 必须走 TrustGate / ReviewDecision。 |
| 直接补写 FactProvenance | 否 | 必须走 ingestion / governance backfill。 |
| 删除 TraceRecord | 否 | 审计链不可破坏。 |
| 删除 AuditLog | 否 | 审计链不可破坏。 |
| 删除 LineageEdge | 否 | 只能追加 superseded / corrected edge。 |
| 绕过权限展开 raw evidence | 否 | 受 evidence access policy 控制。 |
| 直接修改 projection source | 否 | 必须触发 [事实消费] projection rebuild。 |
| 直接修改 reasoning trace | 否 | 必须修 [业务推理] instrumentation 或 trace backfill。 |
| 直接改本体 schema | 否 | 必须走 [本体引擎] 本体治理。 |
| 直接生成 CapabilityGap / Insight | 否 | 属于 [认知中心] Flywheel Analysis Engine。 |

### 11.17.8 断层处理命令路由

[溯源治理] 接收页面提交的 handling command，但不自己修所有问题，而是路由给对应模块。

```text
FindingHandlingCommand
  -> [溯源治理] validate permission / policy
  -> write AuditLog
  -> update LineageHealthFinding status
  -> route command:
       create_review_task         -> [事实入库]
       request_evidence_backfill  -> [采集适配] / [事实入库]
       trigger_projection_rebuild -> [事实消费]
       trigger_trace_backfill     -> owning module
       ontology_schema_fix        -> [本体引擎]
       accept_risk                -> [溯源治理] governance state
```

```mermaid
flowchart TD
    UI["[认知中心] Lineage Governance 页面"]
    CMD["FindingHandlingCommand"]
    S11["[溯源治理] Handling Policy Gate"]
    AUDIT["AuditLog"]
    FINDING["LineageHealthFinding 状态"]
    S06["[采集适配] 补采集 / 补证据"]
    S07["[事实入库] ReviewTask / Registry 治理"]
    S08["[事实消费] Projection Rebuild"]
    S09["[业务推理] Trace Instrumentation 修复"]
    S03["[本体引擎] 本体治理"]

    UI --> CMD
    CMD --> S11
    S11 --> AUDIT
    S11 --> FINDING
    S11 --> S06
    S11 --> S07
    S11 --> S08
    S11 --> S09
    S11 --> S03
```

### 11.17.9 HandlingPolicy

不是所有用户都能处理所有 finding。[溯源治理] 必须定义处理策略。

```yaml
HandlingPolicy:
  policy_id: lineage_policy_missing_fact_provenance_v1
  finding_type: missing_fact_provenance
  severity: critical

  allowed_commands:
    - create_review_task
    - request_evidence_backfill
    - accept_risk

  required_roles:
    create_review_task:
      - DataArchitect
      - ReviewManager
    request_evidence_backfill:
      - DataReviewer
      - DataArchitect
    accept_risk:
      - Admin
      - ComplianceReviewer

  owner_module: [事实入库]
  default_owner_role: DataArchitect
  sla: P1_24h

  forbidden_commands:
    - ignore
    - mark_fixed_without_verification
```

### 11.17.10 处理状态机

```mermaid
stateDiagram-v2
    [*] --> open
    open --> assigned: assign
    open --> acknowledged: acknowledge
    assigned --> acknowledged: acknowledge
    acknowledged --> routed: create task / trigger repair
    routed --> fixed: verification passed
    routed --> open: repair failed
    acknowledged --> accepted_risk: accept risk
    acknowledged --> ignored: ignore
    fixed --> reopened: regression detected
    accepted_risk --> reopened: policy changed / impact increased
    ignored --> reopened: new evidence / repeated finding
```

约束：

- `mark_fixed` 必须基于验证。
- `accepted_risk` 必须写 reason 和 actor。
- `ignored` 只能用于低风险或误报。
- critical finding 默认不能 ignore。

### 11.17.11 权限与脱敏约束

| 内容 | 页面展示规则 |
|---|---|
| raw evidence body | 默认不展示，只展示 summary。 |
| evidence anchor | 按权限展示。 |
| reviewer identity | 默认脱敏，管理员可见。 |
| action approval trace | 敏感动作仅授权角色可见。 |
| prompt / tool payload | 默认脱敏或摘要。 |
| cross-tenant refs | 禁止展示。 |
| tombstoned evidence | 显示 tombstone，不显示原文。 |
| accepted_risk reason | 治理角色可见，普通用户不可见。 |

### 11.17.12 [溯源治理] / [认知中心] 页面边界声明

[溯源治理] 提供 Lineage Governance 页面的查询与处理契约，包括 `lineage_health_query`、`trace_query`、`lineage_graph_query`、`evidence_summary_query`、`audit_replay_query` 和 `finding_handling_command`。

[认知中心] 负责页面导航、布局、筛选、图谱渲染和跨页面联动。[认知中心] 不得直接访问底层追溯表，不得直接修改 Entity、RelationInstance、FactProvenance、TraceRecord、AuditLog 或 LineageEdge；所有处理动作必须通过 [溯源治理] Handling Policy Gate，并由 [采集适配]/[事实入库]/[事实消费]/[业务推理]/[本体引擎] 对应模块执行实际修复或治理。

---

## 11.18 ADR

### ADR-001：[溯源治理] 定位为事实血缘治理引擎，而不是单纯日志系统

**决策**：[溯源治理] 同时承担 trace、provenance、audit、lineage 和 lineage health check。

**原因**：Harvest 的核心是可信业务事实。只记录日志无法回答事实来源、证据支撑、人工审核、投影来源、回答消费链等问题，也无法发现数据断层。

**影响**：[溯源治理] 需要统一 ObjectRef、LineageEdge 和 FactProvenance，不应退化为运行日志表。

### ADR-002：[溯源治理] 不生成 [认知中心] 的飞轮洞察

**决策**：[溯源治理] 可以发现链路断点，但不分析断点对业务能力的影响。

**原因**：断层检测是追溯完整性问题，能力缺口和治理建议是知识飞轮分析问题。混在一起会导致 [溯源治理] 膨胀成工作台和 BI。

**影响**：[溯源治理] 输出 LineageHealthFinding；[认知中心] 聚合这些 finding 并生成 OperationalSignal、CapabilityGap、FlywheelDataset。

### ADR-003：verified fact 必须具备 provenance

**决策**：默认可消费的 verified fact 必须有 FactProvenance，且 provenance 必须有 source_refs 或明确的 manual assertion audit。

**原因**：没有 provenance 的 verified fact 无法解释、无法审计、无法被 Agent 安全消费。

**影响**：缺失 provenance 时生成 `missing_fact_provenance` 或 `missing_evidence` finding，[事实消费] 默认消费应降级或排除。

### ADR-004：大 payload 不进入 trace

**决策**：TraceRecord、AuditLog、LineageEdge 只保存 ref、hash、summary 和必要 metadata，不保存 raw evidence body、完整 prompt、完整 tool output。

**原因**：追溯数据增长快，且可能包含敏感信息。大 payload 应由 OBS、trace store 或专用存储按权限回钻。

**影响**：所有查询默认返回 summary；raw 展开必须显式请求并通过权限校验。
