---
title: §11 全链路追溯与事实血缘治理
version: v2.0
status: Draft
author: DinTal 架构组
date: 2026-05-28
last_updated: 2026-05-28
---

# §11 全链路追溯与事实血缘治理

> Trace / Provenance / Audit / Lineage Governance Engine for Trusted Knowledge Operations

§11 定义 Harvest 的可信记录与事实血缘治理底座。它统一记录原始证据、候选事实、事实裁决、OAG 查询、Agent 推理、工具调用和业务动作之间的链路，提供证据回钻、审计回放、事实血缘查询和数据断层发现能力。

§11 的核心问题不是“系统哪里需要改进”，而是：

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

> §11 是 Harvest 的全链路追溯与事实血缘治理引擎，负责实时留痕、事实血缘建链、审计回放、证据回钻和链路健康检查。

它是 §12 知识飞轮工作台的追溯数据底座，但不是 §12 的运行引擎。

```text
§11：发现链路断点。
§12：分析断点对知识飞轮的影响。
```

### 11.1.2 §11 负责什么

| 能力 | 说明 |
|---|---|
| Trace Capture | 记录采集、抽取、入库、查询、推理、工具调用、动作等运行事件。 |
| Provenance Binding | 将 Entity / Relation / 字段值与 RawEvidence、抽取过程、TrustGate、ReviewDecision 绑定。 |
| Lineage Linking | 串联 RawEvidence → Candidate → TrustGate → ReviewDecision → Entity / Relation → OAG Query → Answer / Action。 |
| Audit Logging | 记录人、Agent、系统对事实、审核、查询、动作、策略、本体的关键操作。 |
| Evidence Drilldown | 从事实、回答、动作反查证据摘要和 raw evidence anchor。 |
| Trace Query / Replay | 支持按事实、回答、动作、审核、来源、运行批次回放链路。 |
| Lineage Health Check | 发现证据断层、审核断层、消费断层、动作断层、投影断层、版本断层等追溯健康问题。 |

### 11.1.3 §11 不负责什么

| 不负责 | 归属 |
|---|---|
| 裁决事实是否可信 | §07 TrustGate / ReviewDecision |
| 修改 Entity / RelationInstance | §07 通过 ontology Registry interface |
| 生成 OAG 消费视图 | §08 |
| 生成能力洞察、能力缺口、飞轮数据集 | §12 Flywheel Analysis Engine |
| 做工作台页面 | §12 Workbench |
| 做 BI / 任意 SQL / 任意 Dashboard | 外部 BI / 数仓系统 |
| 调用 LLM 总结洞察 | §12 Phase 2+，且输出只能是 candidate |
| 自动修复事实或本体 | §03 / §07 / 治理流程 |

---

## 11.2 在整体架构中的位置

```mermaid
flowchart TD
    S06["§06 数据供给运行时<br/>SupplyRun / RawEvidence / SkillRunTrace"]
    S07["§07 业务事实入库<br/>Candidate / TrustGate / ReviewDecision / Registry"]
    S08["§08 OAG 可信业务事实消费图层<br/>business_graph_query / Projection"]
    S09["§09 推理引擎<br/>ReasoningTrace / ToolCall / Answer / Action"]
    S11["§11 全链路追溯与事实血缘治理<br/>Trace / Provenance / Audit / Lineage Health"]
    S12["§12 知识飞轮工作台<br/>Flywheel Analysis / Dataset / Workbench"]

    S06 --> S11
    S07 --> S11
    S08 --> S11
    S09 --> S11
    S11 --> S12
    S07 --> S12
    S08 --> S12
    S09 --> S12
```

§11 接收 §06-§09 的运行事件和事实链路，形成可审计的 trace / provenance / audit / lineage 数据。§12 可以读取这些数据并做聚合分析，但 §11 不生成 §12 的 OperationalSignal、CapabilityGap、FlywheelDataset 或 WorkbenchSnapshot。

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

§11 不直接复制大对象，统一通过 ref 串联链路：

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

§11 必须支持字段级 provenance，而不是只支持 Entity 级 provenance。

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

如果缺失 provenance，§11 应生成 `LineageHealthFinding`，§08 默认消费层应能识别并降级或排除。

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

Lineage Health Check 是 §11 的治理能力。它检查追溯链是否完整、证据是否可达、状态是否一致。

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
| 断层趋势分析 | §12 定期 | 不属于 §11。 |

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

§11 只能写追溯、血缘、审计和健康检查类数据，不写业务事实。

| 对象 | §11 是否写 | 说明 |
|---|---:|---|
| `TraceRecord` | 是 | 运行轨迹。 |
| `FactProvenance` | 是 / 通过 ontology 接口 | 字段和事实来源绑定。 |
| `LineageEdge` | 是 | 跨对象血缘链路。 |
| `AuditLog` | 是 | 审计日志。 |
| `LineageHealthFinding` | 是 | 数据断层和血缘健康问题。 |
| `Entity` | 否 | §07 写。 |
| `RelationInstance` | 否 | §07 写。 |
| `ReviewDecision` | 否 | §07 写，§11 记录 audit。 |
| `OAGQueryResult` | 否 | §08 生成，§11 记录 trace。 |
| `CapabilityGap` | 否 | §12 写。 |
| `FlywheelDataset` | 否 | §12 写。 |
| `OntologyModel` | 否 | §03 / 本体治理写。 |

---

## 11.13 与各章节接口关系

### 11.13.1 §06 → §11

§06 在采集、抽取、候选交接时写 trace：

```text
SupplyRunStarted
RawEvidenceSaved
SkillRunCompleted
CandidateHandoffCreated
```

### 11.13.2 §07 → §11

§07 在事实裁决时写 trace / provenance / audit：

```text
CandidateReceived
TrustGateEvaluated
ReviewTaskCreated
ReviewDecisionSubmitted
EntityUpserted
RelationUpserted
FactProvenanceCreated
```

### 11.13.3 §08 → §11

§08 在 OAG 查询和投影刷新时写 trace：

```text
OAGQueryExecuted
EvidenceLookupExecuted
ProjectionRefreshed
SchemaDocGenerated
KnowledgeReportGenerated
```

### 11.13.4 §09 → §11

§09 在推理、工具调用和回答生成时写 trace：

```text
IntentResolved
QueryPlanGenerated
ToolCalled
AnswerGenerated
ActionProposed
ActionExecuted
```

### 11.13.5 §12 读取 §11

§12 读取 §11 的：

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

§12 可以聚合断层趋势和影响，但 §11 只发现链路断点。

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
| LineageHealthFinding | 保留状态变更历史，支持 §12 聚合。 |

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

§11 不追求成为通用数据治理平台。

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

§11 的边界是：

> 围绕 Harvest 知识事实生命周期，记录链路、串联血缘、审计回放、证据回钻、发现数据断层。

---

## 11.17 ADR

### ADR-001：§11 定位为事实血缘治理引擎，而不是单纯日志系统

**决策**：§11 同时承担 trace、provenance、audit、lineage 和 lineage health check。

**原因**：Harvest 的核心是可信业务事实。只记录日志无法回答事实来源、证据支撑、人工审核、投影来源、回答消费链等问题，也无法发现数据断层。

**影响**：§11 需要统一 ObjectRef、LineageEdge 和 FactProvenance，不应退化为运行日志表。

### ADR-002：§11 不生成 §12 的飞轮洞察

**决策**：§11 可以发现链路断点，但不分析断点对业务能力的影响。

**原因**：断层检测是追溯完整性问题，能力缺口和治理建议是知识飞轮分析问题。混在一起会导致 §11 膨胀成工作台和 BI。

**影响**：§11 输出 LineageHealthFinding；§12 聚合这些 finding 并生成 OperationalSignal、CapabilityGap、FlywheelDataset。

### ADR-003：verified fact 必须具备 provenance

**决策**：默认可消费的 verified fact 必须有 FactProvenance，且 provenance 必须有 source_refs 或明确的 manual assertion audit。

**原因**：没有 provenance 的 verified fact 无法解释、无法审计、无法被 Agent 安全消费。

**影响**：缺失 provenance 时生成 `missing_fact_provenance` 或 `missing_evidence` finding，§08 默认消费应降级或排除。

### ADR-004：大 payload 不进入 trace

**决策**：TraceRecord、AuditLog、LineageEdge 只保存 ref、hash、summary 和必要 metadata，不保存 raw evidence body、完整 prompt、完整 tool output。

**原因**：追溯数据增长快，且可能包含敏感信息。大 payload 应由 OBS、trace store 或专用存储按权限回钻。

**影响**：所有查询默认返回 summary；raw 展开必须显式请求并通过权限校验。
