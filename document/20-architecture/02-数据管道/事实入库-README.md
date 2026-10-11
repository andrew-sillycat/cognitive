---
title: [事实入库] 业务[事实入库]架构
version: v2.1
status: Draft
author: DinTal 架构组
date: 2026-05-27
last_updated: 2026-05-27
---

# [事实入库] 业务[事实入库]架构 (Fact Ingestion)

> [事实入库] 是候选事实从 [采集适配] handoff 到 Registry / RelationInstance / FactProvenance 的裁决与入库域。它不采集数据，不执行 DataSupplySkill，不直接操作底层数据库；它通过 Candidate Ledger、TrustGate、Identity Resolution、Conflict Detection 和 Review Queue 决定候选事实状态，并在审核通过后调用 [本体引擎] Registry Interface 完成正式写入。

---

## 7.1 模块定位与设计哲学

[采集适配] 负责运行已发布 DataSupplySkill、保存 Raw Evidence、组装 `provenance_context`，并把 `EntityCandidate / RelationCandidate` 交给 [事实入库]。[事实入库] 接管候选后，决定候选是否成为事实、是否进入审核、是否拒绝、如何写入 Registry 和 Provenance。

一句话定位：

> **[事实入库] = Candidate Ledger + TrustGate + Registry Writer + ReviewDecision Handler。**

### 7.1.1 设计哲学：能力 Skill 化，不变式平台化

[事实入库] 可以调用 EvaluationSkill，但不能把[事实入库]的不变式交给 Skill。Skill 是可替换、可升级、可租户定制的能力插件；[事实入库]状态机、写入权限、幂等、审计和溯源是平台必须统一保证的系统不变式。

核心原则：

> **业务能力可以 Skill 化，系统不变式不能 Skill 化。Skill 输出判断材料，[事实入库] 拥有最终状态机和写入权。**

| 类型 | 适合放在 Skill 吗 | 归属 | 原因 |
|------|------------------|------|------|
| 证据充分性判断 | 是 | EvaluationSkill | 需要理解原文、图片、音视频或上下文，属于专业判断能力。 |
| 抽取准确性验证 | 是 | EvaluationSkill | 可由 LLM / 多模型辅助判断候选值是否被证据支持。 |
| 值合理性判断 | 是 | EvaluationSkill / 规则 | 可结合历史分布、本体定义和模型判断。 |
| schema validation | 否 | ontology Validator / [事实入库] 调用 | 必须确定性执行，不能因 Skill 版本变化而变化。 |
| identity resolution | 否 | [事实入库] TrustGate | 同一业务对象必须稳定生成同一 identity。 |
| conflict detection | 否 | [事实入库] TrustGate | 必须基于 Registry 当前事实做可重放比较。 |
| candidate_state 流转 | 否 | [事实入库] Candidate Ledger | 候选处理状态是平台状态机。 |
| quality_state 写入 | 否 | [事实入库] 经 ontology Registry Interface | 影响消费可见性和投影资格，必须统一控制。 |
| FactProvenance / mutations 写入 | 否 | [事实入库] 经 ontology Provenance Interface | 是审计链路，必须完整、顺序化、可回放。 |
| ReviewDecision 执行 | 否 | [事实入库] + Review | 涉及权限、人工裁决和事实修正，不允许 Skill 直接改事实。 |

即使 DinTalClaw 支持 Skill 嵌套，嵌套 Skill 也只能扩展评估能力，不能替代 [事实入库] 作为[事实入库]事务边界。最终必须由 [事实入库] 回答：谁记录候选状态、谁保证幂等、谁解决 identity 冲突、谁决定 rejected 不可投影、谁校验 ReviewDecision 权限、谁追加 provenance mutation。

### 7.1.2 模块边界

| 模块 | 负责 | 不负责 |
|------|------|--------|
| [采集适配] Data Supply Runtime | 运行 DataSupplySkill、存 Raw Evidence、handoff candidate + provenance_context | 不写 Registry、不决定事实真假、不改 quality_state |
| [事实入库] Fact Ingestion | Candidate Ledger、TrustGate、Review Queue、ReviewDecision Handler；审核通过后调用 [本体引擎] 写入 Registry / RelationInstance / FactProvenance | 不采集数据、不生产 Skill、不直接操作底层数据库、不绕过 [本体引擎] 契约校验 |
| ontology | Registry Interface、Provenance Interface、Validator、Identity / Conflict 底层能力 | 不依赖 harvest，不调 DinTalClaw |
| DinTalClaw Runtime | 执行 DataSupplySkill / EvaluationSkill、LLM / Tool / Browser 能力 | 不拥有事实状态机，不直接写事实 |
| [事实消费] Projection / Consumption | 根据 quality_state 和 projection_policy 生成 RAG / Search / Graph / BI 读模型 | 不裁决事实，不回写 Registry |

---

## 7.2 端到端主流程

```text
[采集适配] Candidate Handoff
  -> Candidate Ledger(received)
  -> Schema Validation
  -> Identity Resolution
  -> Duplicate / Conflict Detection
  -> TrustGate
      -> accepted: write Entity / RelationInstance / FactProvenance
      -> needs_review: create ReviewTask
      -> rejected: keep candidate + reason
  -> ReviewDecision
      -> approve / correct / reject
      -> update Registry through ontology interface
      -> append provenance mutations
```

```mermaid
graph TD
    A[[采集适配] Handoff<br/>Candidate + provenance_context] --> B[Candidate Ledger]
    B --> C[Schema Validation]
    C -->|invalid| R[Reject Candidate]
    C -->|valid| D[Identity Resolution]
    D --> E[Duplicate / Conflict Detection]
    E -->|duplicate| S[Skip + append provenance]
    E -->|conflict| Q[Review Queue]
    E -->|no conflict| F[TrustGate]
    F -->|accepted| G[Registry / RelationInstance Write]
    F -->|needs_review| Q
    F -->|rejected| R
    G --> H[FactProvenance Write]
    Q --> I[ReviewDecision]
    I -->|approve/correct| G
    I -->|reject| R
    H --> J[[事实消费] Projection Eligible]
```

### 7.2.1 Handoff 接口契约

[事实入库] 的 handoff 接口必须和 [采集适配] 的 durable ack 语义对齐。`durable = true` 只表示 [事实入库] 已把 handoff 与候选持久写入 Candidate Ledger；它不表示候选已通过 TrustGate，不表示已写 Registry，也不表示可被 [事实消费] 投影。

```yaml
handoff_request:
  handoff_id: handoff_001
  run_id: sr_123
  task_id: samr-recall-daily
  tenant_id: tenant_001
  candidates:
    - candidate_type: entity
      candidate_id: cand_001
      raw_item_id: raw_001
      entity_candidate:
        entity_type: VehicleRecall
        props: { ... }
        confidence: 0.87
        evidence_refs: [ ... ]
      provenance_context:
        origin: { ... }
        derivation: { ... }
    - candidate_type: relation
      candidate_id: cand_002
      raw_item_id: raw_001
      relation_candidate:
        relation_type: VehicleTrimHasRecall
        from_ref: { ... }
        to_ref: { ... }
        props: { ... }
        confidence: 0.82
        evidence_refs: [ ... ]
      provenance_context:
        origin: { ... }
        derivation: { ... }

handoff_ack:
  handoff_id: handoff_001
  durable: true
  accepted_count: 2
  rejected_count: 0
  received_candidate_ids: [cand_001, cand_002]
  rejected_candidates: []
```

Batch 规则：

- 一个 handoff 可以包含多个 Candidate。
- Candidate 按 `candidate_id` 幂等接收；重复 candidate 不重复写 Candidate Ledger。
- 单个 Candidate contract invalid 时，handoff 仍可 `durable = true`，该 Candidate 写 `candidate_state = rejected`，ack 返回 `rejected_candidates`。
- 整个 payload 无法解析、无法鉴权或无法持久化时，ack 必须 `durable = false`；[采集适配] 不推进 cursor。
- [采集适配] 只依赖 `durable = true` 判断是否可以推进供给侧 cursor；[采集适配] 不等待 TrustGate、Review 或 Registry 写入完成。

### 7.2.2 执行步骤

| Step | 动作 | 责任模块 | 输出 |
|------|------|----------|------|
| 1 | 接收 [采集适配] handoff | [事实入库] | `handoff_id` |
| 2 | 保存候选 | Candidate Ledger | `candidate_state = received` |
| 3 | schema 校验 | ontology Validator / [事实入库] | valid / invalid |
| 4 | identity 解析 | [事实入库] TrustGate | `entity_id` / relation identity |
| 5 | 重复检测 | [事实入库] TrustGate | duplicate / new |
| 6 | 冲突检测 | [事实入库] TrustGate | conflict set |
| 7 | trust gate 裁决 | [事实入库] | accepted / needs_review / rejected |
| 8 | 事实写入 | ontology Registry Interface | Entity / RelationInstance |
| 9 | 溯源固化 | ontology Provenance Interface | FactProvenance |
| 10 | 审核处理 | ReviewDecision Handler | mutations + quality_state update |

---

## 7.3 核心对象与状态模型

### 7.3.1 Candidate Ledger

Candidate Ledger 是 [事实入库] 的候选事实账本。它保存 [采集适配] handoff 的原始候选、运行上下文、处理状态和裁决结果。它不是消费事实源；消费事实源仍然是 Registry / RelationInstance / FactProvenance。

```yaml
candidate_record:
  candidate_id: cand_001
  handoff_id: handoff_001
  run_id: sr_123
  candidate_type: entity
  entity_type: VehicleRecall
  relation_type: null
  raw_item_id: raw_001
  props:
    title: "某车型召回公告"
    reason: "制动系统隐患"
  confidence: 0.87
  provenance_context:
    origin: { ... }
    derivation: { ... }
  candidate_state: received
  decision_reason: null
  created_at: "2026-05-27T02:15:00Z"
  updated_at: "2026-05-27T02:15:00Z"
```

### 7.3.2 最小持久化模型

Candidate Ledger 需要达到可重试、可审计、可回放的最小精度。以下是逻辑模型，不要求 [事实入库] 直接操作数据库；实际读写仍应通过 harvest repository / ontology interface 封装。

`candidate_record`：

| 字段 | 说明 |
|------|------|
| `candidate_id` | 候选唯一 ID，幂等键。 |
| `handoff_id` | [采集适配] 到 [事实入库] 的持久交接 ID。 |
| `run_id` | SupplyRun / SkillRun trace ID。 |
| `tenant_id` | 租户 ID。 |
| `candidate_type` | entity / relation。 |
| `entity_type` / `relation_type` | 目标本体类型。 |
| `raw_item_id` | 原始证据 ID。 |
| `props_json` | 候选属性快照。 |
| `evidence_refs_json` | 字段级证据引用。 |
| `provenance_context_json` | [采集适配] 传入的 origin / derivation。 |
| `candidate_state` | received / validated / gated / accepted / needs_review / rejected / superseded。 |
| `decision_reason` | 最近一次裁决原因。 |
| `created_at` / `updated_at` | 候选接收与更新时间。 |

`candidate_decision`：

| 字段 | 说明 |
|------|------|
| `decision_id` | 裁决记录 ID。 |
| `candidate_id` | 对应候选。 |
| `decision_type` | trust_gate / review_decision / duplicate_skip / conflict_resolution。 |
| `decision_method` | deterministic_rule / evaluation_skill_merge / human_review。 |
| `trust_score` | [事实入库] 合成后的可信分。 |
| `quality_state` | 写入事实时使用的质量状态；未入库候选为空。 |
| `reason` | 裁决原因摘要。 |
| `decided_at` | 裁决时间。 |

`review_task`：

| 字段 | 说明 |
|------|------|
| `task_id` | 审核任务 ID。 |
| `candidate_id` | 对应候选。 |
| `priority` | P0 / P1 / P2 / P3。 |
| `reason` | 进入审核原因。 |
| `status` | open / assigned / decided / cancelled。 |
| `assigned_to` | 审核人。 |
| `decision_json` | approve / correct / reject 及修正值。 |
| `created_at` / `decided_at` | 创建与裁决时间。 |

`evaluation_trace`：

| 字段 | 说明 |
|------|------|
| `trace_id` | [事实入库] 评估追溯 ID。 |
| `candidate_id` | 对应候选。 |
| `handoff_id` | 持久交接 ID。 |
| `run_id` | 供给运行 ID。 |
| `trace_json` | validation、identity、conflict、EvaluationSkill、TrustGate、final_decision。 |
| `created_at` | trace 创建时间。 |

### 7.3.3 candidate_state 与 quality_state 分离

`candidate_state` 管候选处理流程，`quality_state` 管事实可信状态。二者不能混用。

| 状态类型 | 作用 | 示例 |
|----------|------|------|
| `candidate_state` | 管候选在 [事实入库] 的处理进度 | received、validated、gated、accepted、needs_review、rejected、superseded |
| `quality_state` | 管 Registry 事实对消费层的可信状态 | unverified、verified、allowed、conflicted、rejected、stale |

### 7.3.4 candidate_state

```text
received       已接收 [采集适配] handoff，尚未校验
validated      schema / evidence / provenance 基础校验通过
gated          TrustGate 已执行
accepted       已写入 Registry / RelationInstance
needs_review   需要人工审核或补充判断
rejected       候选被拒绝，保留原因和证据
superseded     被更新候选或人工修正取代
```

### 7.3.5 quality_state

```text
unverified   已入 Registry，但未达到默认消费可信度
verified     自动或规则确认可信，可被 Agent 默认查询和投影消费
allowed      人工审核通过或修正后允许消费
conflicted   与已有事实发生异源异值冲突，默认不可消费
rejected     明确拒绝，不进入默认查询和投影
stale        超过 freshness_window 未更新，消费时标记过期
```

### 7.3.6 状态关系

```mermaid
stateDiagram-v2
    [*] --> received: [采集适配] handoff
    received --> validated: schema/evidence valid
    received --> rejected: schema/evidence invalid
    validated --> gated: TrustGate evaluated
    gated --> accepted: auto accept
    gated --> needs_review: uncertain/conflict/manual required
    gated --> rejected: trust gate reject
    needs_review --> accepted: Review approve/correct
    needs_review --> rejected: Review reject
    accepted --> superseded: newer candidate or correction
```

事实 `quality_state` 只在写 Registry 或 ReviewDecision 时改变：

```mermaid
stateDiagram-v2
    [*] --> unverified: accepted but not auto verified
    [*] --> verified: auto verified
    [*] --> conflicted: conflict detected
    unverified --> allowed: Reviewer approve
    unverified --> rejected: Reviewer reject
    conflicted --> allowed: Reviewer resolve
    conflicted --> rejected: Reviewer reject
    verified --> conflicted: new conflicting evidence
    verified --> stale: freshness expired
    stale --> verified: refreshed and confirmed
```

---

## 子文档索引

本节正文已拆分为以下子文档，README 只保留模块定位（7.1）、端到端主流程（7.2）与核心对象状态模型（7.3）总述。

| 子文档 | 覆盖小节 | 摘要 |
|--------|----------|------|
| [TrustGate 裁决](TrustGate裁决.md) | §7.4 | TrustGate 确定性裁决：裁决输入、六步确定性流程、evidence_score 定义与裁决结果表。 |
| [写入规则](写入规则.md) | §7.5 | 入库写入边界、Entity / RelationInstance 写入、幂等与一致性、多来源最小合并、property_cell 主脊与按 bucket 扇出。 |
| [评估能力](评估能力.md) | §7.6 §7.7 | EvaluationSkill 评估能力（契约、Sidecar 协议、结果合并）与审核兜底 ReviewDecision。 |
| [配置模型与验收](配置模型与验收.md) | §7.10 §7.12 §7.13 | trust / review / evaluation policy 配置模型、Phase 1 范围与验收标准。 |
| [溯源治理](../../08-推理治理/溯源治理/README.md) | §7.8 | Provenance 与 Trace 迁至溯源治理域统一维护。 |

---

## 7.8 Provenance 与 Trace

见 [溯源治理](../../08-推理治理/溯源治理/README.md)。

---

## 7.9 用例说明

### 7.9.1 用例 A：高可信官方来源自动入库

```text
1. [采集适配] 从政府召回公告 Skill 产出 VehicleRecallCandidate。
2. [采集适配] 已保存 Raw Evidence，并 handoff candidate + provenance_context。
3. [事实入库] 写 Candidate Ledger: candidate_state = received。
4. schema_check 通过，identity_resolve 得到 ent_recall_001。
5. conflict_detect 无冲突。
6. trust_score = 0.95 × 0.92 × 1.0 = 0.874，高于 VehicleRecall auto_verify 阈值。
7. [事实入库] 写 Entity，quality_state = verified。
8. [事实入库] 固化 FactProvenance origin + derivation + evaluation_summary。
9. [事实消费] 可按 projection_policy 生成 Search / Graph / RAG / BI 投影。
```

结果：无需 LLM 评估，也无需人工审核。

### 7.9.2 用例 B：证据不足进入审核

```text
1. [采集适配] 产出 SupplierRelationCandidate，但 relation props 中 contract_amount 没有字段级 evidence_ref。
2. [事实入库] schema_check 通过，但 evidence_check 发现关键字段缺证据。
3. TrustGate 不拒绝候选，因为来源可信且其他字段完整。
4. candidate_state = needs_review。
5. [事实入库] 创建 P1 ReviewTask，附带 raw evidence、缺失字段、候选值和 provenance_context。
6. Reviewer approve 后，quality_state = allowed；Reviewer reject 后，candidate_state = rejected。
```

结果：候选不丢，证据不丢，但不会默认进入消费。

### 7.9.3 用例 C：同 identity 异源冲突

```text
1. 官方来源说 affected_count = 12000。
2. 第三方来源对同一 recall identity 给出 affected_count = 8000。
3. [事实入库] identity_resolve 发现是同一业务对象。
4. affected_count 属于 canonical 字段，[事实入库] 发现异源异值。
5. 已有事实标记 quality_state = conflicted 或创建 conflict record。
6. 新候选 candidate_state = needs_review。
7. [事实入库] 创建 P0 ReviewTask，不允许该冲突字段进入默认投影。
8. Reviewer 选择官方来源后，FactProvenance.mutations 记录 review_decision。
```

结果：冲突显式化，而不是让投影层或 Agent 自行猜测。

### 7.9.4 用例 D：多来源汽车报价写 bounded observation

```text
1. Registry 中已有 VehicleQuote identity = model-city，quoted_price = 100000。
2. 新来源对同一 identity 上报 quoted_price = 98000。
3. [事实入库] 识别 quoted_price 是 observation 字段。
4. [事实入库] 不覆盖 Registry canonical props。
5. [事实入库] 写 FieldObservation(entity_id, quoted_price, source_id, value, raw_item_id, trust_score)。
6. 同 entity_id + field_path 最多保留 5 条 observation；同来源再次上报时替换最新值。
```

结果：多来源报价可被后续投影或行情模块使用，但不会把 Registry 变成无限增长的报价历史表。

### 7.9.5 用例 E：审核修正字段值

```text
1. Candidate 提取 affected_count = 8000。
2. Reviewer 查看证据后发现 8000 是首批数量，总数应为 12000。
3. Reviewer correct affected_count = 12000。
4. [事实入库] 通过 ontology Registry Interface 更新 props。
5. quality_state = allowed。
6. FactProvenance.mutations 记录 previous_value、new_value、actor、reason、evidence。
```

结果：事实修正可审计、可回放、可解释。

### 7.9.6 用例 F：重复候选幂等跳过

```text
1. [采集适配] 重试同一 run，或同一 raw_item 被重复抽取。
2. [事实入库] 发现 candidate_id 或 raw_item_id + identity_hash + prop_hash 已处理。
3. candidate_state = superseded 或 skip。
4. 不重复创建 Entity / RelationInstance。
5. 如有新 provenance，可追加 evidence lineage。
```

结果：重试安全，不产生重复事实。

---

## 7.11 与 [事实消费] / [溯源治理] / [认知中心] 的关系

| 下游 | [事实入库] 输出 | 下游如何使用 |
|------|----------|--------------|
| [事实消费] Projection / Consumption | Registry facts、RelationInstance、quality_state、FactProvenance | 只投影 verified / allowed / stale-with-label 的事实，不裁决真假 |
| [溯源治理] Tracing / Provenance | FactProvenance、evaluation_trace、mutations | 查询解释、回放、审计 |
| [认知中心] Knowledge Operations | TrustGate 统计、review backlog、conflict rate、source quality | 生成 OperationalSignal，推动策略调整和 Skill 改进 |

[事实入库] 只产生可解释的事实状态和运行信号；策略自动演进由 [认知中心] 负责，投影消费由 [事实消费] 负责。

---
