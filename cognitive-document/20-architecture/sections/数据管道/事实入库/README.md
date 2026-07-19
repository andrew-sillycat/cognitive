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

## 7.4 TrustGate 确定性裁决

TrustGate 是 [事实入库] 的核心确定性裁决器。它可以调用 EvaluationSkill 获取辅助判断，但最终输出必须由 [事实入库] 状态机产生。

### 7.4.1 裁决输入

```yaml
trust_gate_input:
  candidate: EntityCandidate | RelationCandidate
  provenance_context:
    origin: { source_id, raw_item_id, oss_path, evidence_location, collected_at }
    derivation: { pipeline, extractor_version, confidence, trace_id }
  ontology_defs:
    entity_type_def: { ... }
    property_defs: { ... }
    relation_def: { ... }
  existing_facts:
    same_identity_entity: { ... }
    same_relation_instance: { ... }
  policy:
    source_trust_score: 0.95
    auto_verify_threshold: 0.85
    reject_threshold: 0.30
```

### 7.4.2 确定性步骤

```text
Step 1: schema_check
  -> props 是否满足 EntityType / Relation 定义
  -> 字段类型是否匹配 PropertyDef.type
  -> required 字段是否完整
  -> 不通过：candidate_state = rejected

Step 2: evidence_check
  -> 每个关键字段是否有 evidence_ref
  -> evidence_ref 是否能映射到 raw_item_id
  -> 缺关键证据：candidate_state = needs_review 或 rejected

Step 3: identity_resolve
  -> 根据 identity_fields / relation endpoints 计算 identity
  -> 生成稳定 entity_id / relation_instance_id

Step 4: duplicate_detect
  -> 同 run / 同 raw_item / 同 identity 的重复候选跳过
  -> 已 verified 且值一致：追加 provenance，candidate_state = accepted/superseded

Step 5: conflict_detect
  -> 同 identity + canonical 字段异源异值：quality_state = conflicted，进入 Review Queue
  -> 同 identity + observation 字段异源异值：写入 bounded observation，不覆盖 Registry
  -> Phase 1 不做老化、TTL、冷摘要或复杂 compaction

Step 6: trust_score
  -> trust_score = source_trust_score × extraction_confidence × evidence_score
  -> 高于 auto_verify_threshold：accepted + quality_state = verified
  -> 位于中间区间：needs_review 或 unverified
  -> 低于 reject_threshold：rejected
```

### 7.4.3 evidence_score 定义

Phase 1 的 `evidence_score` 是确定性证据覆盖度评分，不做复杂 NLP 证据质量判断。它只回答：候选关键字段是否有可回放、可定位、可校验的证据锚点。

```text
evidence_score = 1.0
  raw_item 已持久化
  候选关键字段都有 evidence_ref
  evidence_location 可解析
  evidence_ref.raw_item_id 与 candidate.raw_item_id 一致

evidence_score = 0.5
  raw_item 已持久化
  关键字段只有部分 evidence_ref
  evidence anchor 可回放，但字段覆盖不完整

evidence_score = 0
  raw_item 缺失
  evidence_ref 缺失
  evidence_location 无法解析
  evidence_ref 指向错误 raw_item
```

关键字段由 TrustPolicy / Ontology property definition 指定。非关键字段缺证据不必直接拒绝候选，但会降低 `evidence_score` 或进入 Review Queue。

Phase 1 可信分公式固定为：

```text
trust_score = source_trust_score × extraction_confidence × evidence_score
```

后续版本可以引入字段级加权、来源级校准或 EvaluationSkill 对证据充分性的辅助判断，但不能改变 [事实入库] 拥有最终裁决权。

### 7.4.4 裁决结果

| 结果 | candidate_state | quality_state | 后续 |
|------|-----------------|---------------|------|
| 自动接受高可信事实 | accepted | verified | 写 Registry / Provenance，允许 [事实消费] 投影 |
| 接受但未验证 | accepted | unverified | 写 Registry / Provenance，默认不消费 |
| 需要人工确认 | needs_review | 不写或写 unverified/conflicted | 创建 ReviewTask |
| 冲突 | needs_review | conflicted | 创建高优先级 ReviewTask |
| 拒绝 | rejected | 不写 Registry | 保留 Candidate Ledger、decision_reason 和证据引用 |
| 重复 | superseded | 不变 | 追加 provenance 或跳过 |

---

## 7.5 入库写入规则

### 7.5.1 写入边界

[事实入库] 不直接操作数据库，只通过 ontology Registry Interface / Provenance Interface 写入事实。

当事实需要落平台内嵌库、版本化 JSON/Markdown、平台托管库或客户数据库时，统一遵循[事实存储路由与受控写入](存储路由与受控写入.md)：模型只生成候选，StoragePlanner 生成 WriteProposal，TrustGate/人工审核后由 ControlledWriteService 经受控适配器提交。Agent、模型和普通流水线算子均无正式数据库写权限。

低频指标类数据的定义/事实分离、长表模型、月度发布快照和文档单元格溯源见[指标事实本体与低频数据存储设计](指标事实本体与低频数据存储设计.md)。

```text
[事实入库] Fact Ingestion
  -> ontology.Registry.UpsertEntity
  -> ontology.Registry.UpsertRelationInstance
  -> ontology.Provenance.AppendFactProvenance
  -> ontology.Registry.UpdateQualityState
```

TrustGate reject 的新候选不写 Registry / RelationInstance，只写 Candidate Ledger：

```text
candidate_state = rejected
decision_reason = ...
```

`quality_state = rejected` 只用于已经入库的事实：例如 Reviewer 后续否定了既有事实，或 conflict resolution 判定某个已存在事实不可用。新候选被拒绝和既有事实被否定必须分开建模。

### 7.5.2 Entity 写入

```yaml
entity_write:
  entity_id: ent_vehicle_recall_xxx
  tenant_id: tenant_001
  entity_type: VehicleRecall
  props:
    title: "某车型召回公告"
    reason: "制动系统隐患"
  quality_state: verified
  identity:
    fields: [source_notice_id]
    value_hash: sha256:...
```

写入原则：

- `entity_id` 由 [事实入库] identity resolution 生成，不由 Skill 生成。
- `quality_state` 由 [事实入库] TrustGate 或 ReviewDecision 决定，不由 Skill 决定。
- `props` 可来自候选，也可在 ReviewDecision correct 后修正。
- 同 identity 写入必须幂等；重复候选不能生成重复实体。

### 7.5.3 RelationInstance 写入

显式业务关系必须写入 RelationInstance，而不是只藏在 `props` 中。

```yaml
relation_instance_write:
  relation_instance_id: rel_vehicle_trim_has_recall_xxx
  relation_type: VehicleTrimHasRecall
  from_entity_id: ent_vehicle_trim_xxx
  to_entity_id: ent_vehicle_recall_xxx
  props:
    affected_count: 12000
  quality_state: verified
```

写入原则：

- 关系端点必须能解析到实体 identity。
- 如果端点实体不存在，可进入 `needs_review` 或创建 unverified stub，具体由 relation policy 决定。
- RelationInstance 有独立 provenance，不默认复用实体 provenance。

### 7.5.4 幂等与一致性

[事实入库] 不引入分布式锁、两阶段提交、事件溯源或 CQRS。Phase 1 使用 MySQL UPSERT / ontology Registry Interface 的唯一约束实现隐式串行化。

| 场景 | 处理 |
|------|------|
| 同一 candidate 重放 | Candidate Ledger 按 `candidate_id` 幂等跳过 |
| 同一 raw_item 重复抽取 | 按 `raw_item_id + identity_hash + prop_hash` 去重 |
| 同 identity 同值 | 不重复写事实，可追加 provenance |
| 同 identity canonical 字段异值 | 不覆盖 Registry，进入 Review Queue |
| 同 identity observation 字段异值 | 写 bounded observation，不覆盖 Registry |
| [事实入库] 写入失败 | candidate_state 保持 received / gated，可重试 |

### 7.5.5 同实例多来源最小合并规则

Phase 1 只区分两类字段策略，避免把报价、库存、优惠等观测值直接塞进 Registry canonical props。

| 策略 | 行为 | 示例 |
|------|------|------|
| `canonical` | 同 identity 异值不覆盖，候选进入 `needs_review` | `official_msrp`、VIN、车型名称 |
| `observation` | 同 identity 异值写 observation，不覆盖 Registry | `quoted_price`、`dealer_inventory` |

默认策略是 `canonical`。只有显式配置为 `observation` 的字段才写入 observation。

Phase 1 observation 只做硬上限控制：

```text
entity_id + field_path + source_id 唯一：同来源再次上报时替换最新值
entity_id + field_path 最多保留 5 条：超过时淘汰最低 trust_score，分数相同淘汰最旧 observation
```

[事实入库] 不做老化、不做 TTL、不做 cold summary、不做行情聚合。原始网页、PDF、截图、HTML 等大对象仍在 Raw Evidence Store；[事实入库] observation 只保存结构化值、source、raw_item_id、evidence_score、trust_score 和时间。

汽车报价示例：

```yaml
official_msrp:
  merge_strategy: canonical
  behavior: 异源异值进入 Review，不覆盖 Registry

quoted_price:
  merge_strategy: observation
  max_observations: 5
  behavior: 多来源报价写 observation，不覆盖 Registry canonical fact
```

### 7.5.6 属性存储:cell 主脊 + 物理扇出

`entity.props` 单 JSON blob + 实体级 `fetched_at` 的旧形态无法承载两条业务需求:**每个属性有自己的刷新时间**(来源不同、调度不同),以及**部分属性是时序的**(报价、库存需留历史)。Phase 1 把属性持久化从"实体级一坨"升级为 **property_cell 主脊**:每个 (entity_id, prop) 一行,自带独立的刷新时间与首写时间。

属性是面向业务的,**不携带任何管理字段**;管理元数据(刷新时间、首写时间、版本、来历、质量态)由 cell envelope 承载,不污染业务值本身:

```text
property_cell envelope = {
  value,                 # 业务值 / 指针 / 状态当前值(schemaless)
  first_written_at,      # 首次落值时间,只写一次(COALESCE)
  last_refreshed_at,     # 本属性最近刷新时间(行级独立)
  revision,              # 单调递增版本
  provenance_id,         # → entity_provenance
  quality_state          # unverified/verified/rejected/conflict
}
```

cell 是主脊,其余物理存储是从 cell 分叉出去的"逃生口":时序进 observation,大对象进数据湖,向量进向量库,关系进图。**多属性共享一存储源的聚合发生在 binding/调度层,不在存储行层**:同一 `source_binding_def` 拉取的 N 个属性 → 一次 dispatch → 一笔批量 upsert N 行 cell,共享同一 `last_refreshed_at`;cell 行各自独立(PK 隔离、无写竞争),UI 按 binding 归为一个聚合卡。每属性刷新时间不同,正是因为它们绑在不同 binding、不同 `Trigger.Schedule`。

### 7.5.7 属性谱系与 resolveBucket 路由

属性的物理落地不靠人逐个拍板,而由本体契约的三轴推导:**supply(来历)× carrier(inline/ref/virtual)× shape(point/series/object/vector)**。引擎据此把每个属性路由到对应 bucket。"存储源谁决策"的答案是:**契约自描述,引擎投影**。

| 谱系 | supply | carrier | shape | 落地 bucket | 刷新时间来源 |
|------|--------|---------|-------|------------|------------|
| 普通点值 | declared/sourced | inline | point | `property_cell` | cell.last_refreshed_at |
| 时序 | sourced | inline | series | `property_observation` + cell 存最新快照 | observation.observed_at |
| 文件·document | sourced | ref | object | OBS 数据湖原文 + cell 存 `{oss_ref, rag_ref}` | cell.last_refreshed_at |
| 音视频·av | sourced | ref | object | OBS 数据湖原文 + cell 存 `{oss_ref, description}` | cell.last_refreshed_at |
| 面向 AI | derived | ref | vector | 向量库 + cell 存 vector_ref | 随源属性重算 |
| 派生 | derived | inline/virtual | point | 计算求值 + 可选 cell 物化 | 依赖失效时 |
| 关系投影 | relational | — | — | `entity_relation` 图 | 关系写时 |
| 状态机 | stateful | inline | point | cell(当前态) + business_event(转移史) | cell.last_refreshed_at |
| 虚拟直达 | sourced | virtual | point | 不落地,只存 binding;读时穿透源端 + rename | 读时即时(软 TTL) |
| AI 候选 | sourced未决 | — | — | `candidate_ledger` 隔离 | —(进 cell 才有) |

专家经验**不是属性值**,而是事理:落 `logic_def`(L0 本体层,supply=expert),不进 cell。这与 [本体契约] 的事实/事理边界一致。

```mermaid
flowchart TD
    E[entity 实体<br/>身份+租户] --> R{resolveBucket<br/>supply×carrier×shape}
    R -->|inline·point| C[property_cell<br/>一属性一行·主脊]
    R -->|inline·series| O[property_observation<br/>分区·留 last-N]
    R -->|ref·object·doc| L1[(OBS 数据湖<br/>oss_ref → RAGFlow chunklist)]
    R -->|ref·object·av| L2[(OBS 数据湖<br/>oss_ref + description)]
    R -->|ref·vector| V[(向量库 vector_ref)]
    R -->|relational| G[entity_relation 图]
    R -->|derived| K[计算求值·可物化]
    R -->|virtual| P((源端穿透·不落地))
    R -.候选未决.-> Q[candidate_ledger 隔离]
    O -.回填最新快照.-> C
    L1 & L2 & V & K -.指针/物化.-> C
    EXP[专家经验] -.不是属性值.-> LOGIC[logic_def L0 事理层]
    style C fill:#1f6feb,color:#fff
    style P fill:#8957e5,color:#fff
```

文件类属性分两条处理链(见 [事实消费] 的 chunk 投影):

- **文件·document**:原文进 OBS 数据湖,经 dintal-km API 触发 RAGFlow 向量化,cell.value 指向返回的 chunklist。`{oss_ref, rag_ref:[chunk_ids], mime}`。chunklist 是**可重建投影**,Phase 2 由 OAG Projection Jobs 产生,不在入库热路径。
- **音视频·av**:原文进 OBS 数据湖,可用表面是 **description 文本**——人工维护(supply=declared,认知中心可直编)或模型提取(supply=derived,挂 logic_ref)。`{oss_ref, description, desc_supply, mime}`。是否要语义检索则把 description 向量化,而非直接 chunk 原始音视频。

两条链都遵守:**入库只落 OBS + cell 指针,禁止 Harvest 直连 RAGFlow**(走 dintal-km),向量化是事后投影。

### 7.5.8 写入架构:按 bucket 扇出

写口仍只走 ontology Registry 接口(§7.5.1 边界不变),内部按 bucket 扇出。一次 dispatch 一笔事务,该 binding 这一批属性共享一个 `batch_ts`:

```text
ingest(entity_id, binding, candidate):
  if !TrustGate.pass(candidate): candidate_ledger.write(rejected); return
  batch_ts = now()
  for (prop, value) in candidate.props:
    pd = PropertyDef(prop); b = resolveBucket(pd)
    switch b:
      CELL:
          upsert cell(entity_id, prop):
            value, last_refreshed_at = batch_ts,
            first_written_at = COALESCE(existing.first_written_at, batch_ts),
            revision += 1
          if canonical-conflict: → needs_review   # 不覆盖, §7.5.5
      OBSERVATION:
          append obs(entity_id, prop, value, observed_at=batch_ts)
          enforce retention(pd.max_observations)   # last-N / 无限
          回填 cell 最新快照(同 CELL upsert)
      REF_OBJECT(doc): obs/lake.put → oss_ref; cell.upsert({oss_ref, rag_ref:pending})
      REF_OBJECT(av):  obs/lake.put → oss_ref; cell.upsert({oss_ref, description})
      REF_VECTOR: vectorstore.put(embed) → ref; cell.upsert(ref)
      RELATIONAL: entity_relation.upsert(...)       # 不碰 cell
      VIRTUAL:    skip                              # 只读视图,不写
      DERIVED:    if materialized: cell.upsert(compute(...))
  Provenance.AppendFactProvenance(entity_id, prop, origin)
```

三个写入要点:① **首写时间** `first_written_at = COALESCE(旧值, batch_ts)`,只在第一次落;② **每属性刷新时间**行级独立,各属性各 binding 各自的 `batch_ts`;③ **retention** 在 observation append 后即时裁剪(§7.5.5 的 max-5 推广为可配 last-N / 无限)。

读路径镜像 [事实消费] 的 storage resolution:resolve 属性 → bucket → 取值,按 bucket 分组并行,复用现有 planner 的 group-by-storage。

### 7.5.9 cell 引擎可插拔

cell 模型与存储引擎无关:每个 cell 是关系行还是文档,是 Registry 接口背后的实现选择,指向图/读写算法不变。

- **Phase 1**:cell 用关系库 JSON 列(MySQL `JSON` / PostgreSQL `JSONB`)拿到文档级 schemaless 灵活度 + 行级每属性隔离,零新基础设施。EAV 行(`PK=entity_id+prop`)给的是写入粒度,与"每属性独立刷新"1:1 对齐——这不需要 NoSQL。
- **存储后端选型**:既有物理表在 MySQL(`dintal-ontology/store/mysql`)。若改用 **Supabase(PostgreSQL)**,`JSONB` + GIN 索引比 MySQL JSON 更强,且 `pgvector`(向量 bucket)、原生分区(时序 observation)一家覆盖更多 bucket,是升级而非妥协。
- **切换点已预留**:Indexer 唯一写口走 `ontology.Registry` 接口,后端被接口挡住可热插拔——MySQL JSON → 文档库 / Supabase PG,Registry 契约不动,只多一个 `store/postgres` 方言实现。

边界:**`dintal-addon-supabase` MCP 插件仅作 AI Agent 在工作台的 ad-hoc 探查通道,禁止当 Harvest 写口**。它持 service_role(含 drop_table/delete)、走 PostgREST HTTP 包装、绕过 TrustGate/provenance/幂等,与"Indexer 唯一写、只走 Registry"冲突。服务持久层若用 Supabase PG,应 Go 直连 PG(pgx)经 Registry 接口,不借道该 Agent 插件。

时序进 observation、关系进图、审计/溯源进关系库(`entity_provenance`/`ontology_change`)三条约束不随引擎切换而变。

---

## 7.6 EvaluationSkill 作为评估能力

Phase 1 必须支持 EvaluationSkill，但只支持单轮、结构化、可审计的 EvaluationSkill 调用框架。EvaluationSkill 是 [事实入库] 的辅助判断能力，不是 [事实入库] 的主实现方式。它只能输出结构化 `evaluation_result`，不能直接写 Registry、不能修改 `quality_state`、不能追加 FactProvenance mutations。

EvaluationSkill 必须通过 DinTalClaw Skill Runner / Sidecar 执行；[事实入库] 不 import LLM SDK，不直接调用模型，也不持有 LLM provider。这与 [采集适配] 执行 DataSupplySkill 的 Sidecar 设计保持一致：Skill 只产出结构化材料，平台模块保留最终状态机和写入权。

### 7.6.1 什么时候调用 EvaluationSkill

| 场景 | 是否调用 | 说明 |
|------|----------|------|
| schema invalid | 不调用 | 确定性拒绝即可 |
| 高可信结构化来源 + evidence 完整 | 不调用 | TrustGate 可自动 verified |
| 非结构化抽取 + 低/中置信 | 可调用 | 用 extraction_verifier 检查证据是否支持候选 |
| evidence_ref 不充分但候选重要 | 可调用 | 用 evidence_sufficiency_checker 辅助判断 |
| 异源冲突 | 可调用 | Phase 1 可调用单轮 conflict_evaluator 生成判断材料，但默认仍进入 Review Queue；不做多模型投票或自动仲裁。 |
| 值异常 | 可调用 | value_plausibility_checker 可生成异常解释，最终裁决仍由 TrustGate / ReviewDecision 完成。 |

### 7.6.2 EvaluationSkill 契约

```yaml
kind: EvaluationSkill
name: platform.extraction_verifier
version: 1.0.0
status: built_in

input_contract:
  required:
    - candidate
    - raw_item_ref
    - evidence_refs
    - property_defs
  optional:
    - existing_fact
    - conflict_context

output_contract:
  required:
    - dimension
    - conclusion       # verified | rejected | uncertain
    - confidence       # 0.0 - 1.0
    - reason
  optional:
    - field_verdicts
    - corrected_value_suggestion
    - divergence_point
```

示例输出：

```json
{
  "dimension": "evidence_sufficiency",
  "conclusion": "verified",
  "confidence": 0.91,
  "reason": "证据片段明确支持 reason 字段",
  "field_verdicts": {
    "props.reason": {
      "verdict": "verified",
      "evidence_quote": "制动系统存在安全隐患"
    }
  }
}
```

### 7.6.3 EvaluationSkill Sidecar 协议

[事实入库] 调用 EvaluationSkill 时复用 DinTalClaw Skill Runner / Sidecar 模式。输入输出仍是文件协议，便于审计、回放和隔离。

```text
evaluation_runs/{evaluation_run_id}/
├── request.json
├── result.json
├── stdout.log
├── stderr.log
└── artifacts/
```

`request.json` 最小结构：

```yaml
evaluation_request:
  evaluation_run_id: eval_run_001
  candidate_id: cand_001
  handoff_id: handoff_001
  run_id: sr_123
  evaluation_skill_id: platform.evidence_sufficiency_checker
  evaluation_skill_version: 1.0.0
  candidate:
    candidate_type: entity
    entity_type: VehicleRecall
    props: { ... }
    confidence: 0.87
  raw_evidence_refs:
    - raw_item_id: raw_001
      object_uri: minio://evidence/raw_001.html
      content_hash: sha256:raw
  evidence_refs: [ ... ]
  ontology_defs:
    entity_type_def: { ... }
    property_defs: { ... }
  trace_context:
    task_id: samr-recall-daily
    state_ref: cursor/samr-recall-prod
```

`result.json` 最小结构：

```yaml
evaluation_result:
  evaluation_run_id: eval_run_001
  candidate_id: cand_001
  status: succeeded
  dimension: evidence_sufficiency
  conclusion: verified | rejected | uncertain
  confidence: 0.0
  reason: "一句话说明"
  field_verdicts:
    props.reason:
      verdict: verified
      evidence_quote_ref: raw_001#text_span:120-180
  trace:
    model_id: claude-opus-4-7
    prompt_hash: sha256:prompt
    input_hash: sha256:input
    output_hash: sha256:output
```

约束：

- `request.json` 只包含 secret refs、raw evidence refs 和证据锚点，不包含真实凭据。
- EvaluationSkill 可以读取 Raw Evidence Store 中授权证据，但不能写 Registry、FactProvenance 或 Candidate Ledger。
- [事实入库] 必须校验 `result.json` 契约；不合法输出只能进入 `evaluation_trace` 的失败记录，不能参与 TrustGate 合并。
- EvaluationSkill 失败不自动拒绝候选；[事实入库] 根据 policy 决定继续确定性裁决或进入 Review Queue。

### 7.6.4 [事实入库] 合并 EvaluationSkill 结果

```text
1. [事实入库] 校验 evaluation_result schema。
2. [事实入库] 检查 result 是否对应当前 candidate_id / evidence_ref。
3. [事实入库] 把 evaluation_result 写入 evaluation_trace。
4. [事实入库] 根据 merge_rules 合并 TrustGate、规则、来源可信度和 Skill 判断。
5. [事实入库] 输出 accepted / needs_review / rejected。
6. [事实入库] 写 evaluation_trace_ref 或 evaluation_summary。
```

Phase 1 不做多 EvaluationSkill 编排、多模型投票、agent debate 或 LLM 自主裁决入库。

### 7.6.5 Prompt 模板示例：evidence_sufficiency_checker

```text
你是证据充分性检查器。判断候选的 evidence_ref 是否足以支撑其声称的属性值。

## 候选信息
entity_type: {{entity_type}}
candidate_props:
{{#each candidate_props}}
  {{field_name}}: {{field_value}}
{{/each}}

## 证据引用
{{#each evidence_refs}}
### 字段 {{field_path}}
媒介类型：{{media_type}}
定位：{{evidence_location}}
原文片段：
---
{{evidence_text}}
---
{{/each}}

## 输出格式（严格 JSON）
{
  "dimension": "evidence_sufficiency",
  "conclusion": "verified | rejected | uncertain",
  "confidence": 0.0-1.0,
  "field_verdicts": { ... },
  "reason": "一句话说明"
}
```

---

## 7.7 审核兜底与 ReviewDecision

### 7.7.1 进入审核的条件

| 条件 | 审核优先级 | 原因 |
|------|------------|------|
| 同 identity 异源异值 | P0 | 冲突会影响已消费事实 |
| 关键字段缺证据 | P1 | 需要人工判断是否可接受 |
| EvaluationSkill uncertain | P1 | 模型不能给出稳定判断 |
| TrustScore 位于 uncertain_range | P2 | 来源可信但证据或置信度不足 |
| auto verified 抽检 | P3 | 质量运营抽样，不阻塞消费 |

### 7.7.2 ReviewTask 结构

```yaml
review_task:
  task_id: rev_001
  candidate_id: cand_001
  entity_id: ent_xyz
  entity_type: VehicleRecall
  priority: P1
  reason: "affected_count 字段评估不确定"
  context:
    candidate_props: { ... }
    provenance_context: { ... }
    evidence_snippet: "召回 12,000 台（含首批 8,000 台及后续 4,000 台）"
    uncertain_fields: [affected_count]
    model_opinions:
      - dimension: evidence_sufficiency
        conclusion: uncertain
        reason: "可能是 8000，也可能是 12000"
    suggested_action: approve_with_value_12000
  decision: null
  actor: null
  corrected_value: null
  decided_at: null
```

### 7.7.3 ReviewDecision 执行

```text
Reviewer approve:
  -> candidate_state = accepted
  -> ontology.Registry.UpdateQualityState(entity_id, "allowed" 或 "verified")
  -> FactProvenance.mutations.append(review_decision)

Reviewer correct:
  -> candidate_state = accepted
  -> ontology.Registry.UpdateProps(entity_id, corrected_props)
  -> ontology.Registry.UpdateQualityState(entity_id, "allowed")
  -> FactProvenance.mutations.append(review_decision + corrected_value)

Reviewer reject:
  -> candidate_state = rejected
  -> ontology.Registry.UpdateQualityState(entity_id, "rejected") 或保持原事实不变
  -> FactProvenance.mutations.append(review_decision)
```

### 7.7.4 审核 SLA

| 优先级 | SLA | 超时处理 |
|--------|-----|----------|
| P0 冲突 | 2h | 通知升级到 DataArchitect |
| P1 异常 / 不确定 | 8h | 保持 needs_review，不自动升级 |
| P2 常规 | 24h | 保持 needs_review |
| P3 抽检 | 72h | 无超时处理，抽检不影响消费 |

---

## 7.8 Provenance 与 Trace

[事实入库] 是溯源链的固化点：它接收 [采集适配] 随 Candidate handoff 传入的 `provenance_context`，在候选被 TrustGate 或 ReviewDecision 接受后，把候选级上下文绑定到最终 `Entity / RelationInstance / Property`，并通过 ontology Provenance Interface 写入 `FactProvenance`。

[事实入库] 不重新采集原始证据，也不改写 [采集适配] 的 `origin / derivation`。它负责补上事实裁决上下文：候选如何被校验、如何被 identity resolution 命中、是否发生冲突、TrustGate 如何裁决、是否经过人工审核，以及审核如何改变最终事实。

```text
[采集适配] Data Supply Runtime
  -> RawItem / RawEvidenceRef
  -> EntityCandidate / RelationCandidate
  -> provenance_context(origin + derivation)
        │
        ▼
[事实入库] Fact Ingestion
  -> Candidate Ledger
  -> Schema / Evidence Validation
  -> Identity Resolution
  -> Duplicate / Conflict Detection
  -> TrustGate / ReviewDecision
  -> FactProvenance(origin + derivation + evaluation_summary + mutations)
        │
        ▼
[溯源治理] Tracing / Provenance
  -> 查询、解释、审核、回放和审计
```

### 7.8.1 与本体 Provenance Meta-Schema 的关系

[事实入库] 必须复用 [本体契约] 定义的 Provenance Meta-Schema，不创建一套平行 schema。字段归属如下：

| Provenance 区域 | 来源 | [事实入库] 责任 |
|-----------------|------|----------|
| `origin` | [采集适配] `provenance_context.origin` | 原样固化到最终事实，保留 source、raw item、object URI、证据定位和采集时间。 |
| `derivation` | [采集适配] `provenance_context.derivation` + [事实入库] 裁决上下文 | 保留 Skill / model / prompt / run trace，并补充事实裁决摘要引用。 |
| `mutations` | [事实入库] ReviewDecision / conflict resolution / correction | 追加人工审核、修正、拒绝、覆盖、冲突解决等变更记录。 |
| `evaluation_trace` | [事实入库] 运行追溯 | 可独立存储，FactProvenance 只保存摘要和引用，供 [溯源治理] 查询与回放。 |

字段映射：

| [采集适配] / [事实入库] 字段 | Ontology Provenance 字段 | 说明 |
|----------------|--------------------------|------|
| `datasource_id` | `origin.source_id` | 来源系统 / 数据源。 |
| `raw_item_id` | `origin.raw_item_id` | 原始证据 ID。 |
| `object_uri` | `origin.oss_path` | OBS / S3 / MinIO 对象地址。 |
| `evidence_ref.evidence_location` | `origin.evidence_location` | 字段级证据锚点，如 CSS selector、JSONPath、page bbox、timestamp range、cell ref。 |
| `captured_at` | `origin.collected_at` | 原始证据采集时间。 |
| `skill_id` / `skill_version` | `derivation.extractor_version` | 产生候选的 DataSupplySkill 版本。 |
| `pipeline = data_supply_skill` | `derivation.pipeline` | 候选来源管线类型。 |
| `ontology_version` | `derivation.ontology_version` | Skill manifest 绑定的本体版本。 |
| `model_id` | `derivation.model_id` | LLM 类 Skill 使用的模型。 |
| `prompt_hash` | `derivation.prompt_hash` | Prompt 版本 hash，不保存完整 prompt。 |
| `confidence` | `derivation.confidence` | Skill 输出的抽取置信度。 |
| `run_id` | `derivation.trace_id` | 串联 SupplyRun / SkillRun / Candidate / FactProvenance。 |
| `input_hash` / `output_hash` | `derivation.input_hash` / `derivation.output_hash` | 回放与一致性校验。 |
| `candidate_id` | `evaluation_trace.candidate_id` | 候选处理链路 ID，不是最终事实 ID。 |
| `handoff_id` | `evaluation_trace.handoff_id` | [采集适配] 到 [事实入库] 的持久交接 ID。 |
| `trust_score` / `decision_method` | `evaluation_summary` | [事实入库] 裁决摘要。 |
| `review_decision` | `mutations[]` | 人工审核、修正、拒绝或冲突解决记录。 |

### 7.8.2 FactProvenance 写入形态

`FactProvenance` 绑定的是最终事实，而不是候选本身。Entity、RelationInstance、字段级 Property 都可以拥有 provenance；当一个候选只更新部分字段时，[事实入库] 应能把证据锚点绑定到对应字段。

```yaml
fact_provenance:
  fact_type: entity_property
  fact_id: ent_vehicle_recall_001
  property_path: props.reason

  # [采集适配] 产出，[事实入库] 原样固化
  origin:
    source_id: samr-recall
    raw_item_id: raw_001
    oss_path: minio://evidence/raw_001.html
    evidence_location:
      media_type: html
      css_selector: "#content .reason"
      text_span: [120, 180]
    collected_at: "2026-05-27T02:15:00Z"

  # [采集适配] 产出，[事实入库] 保留并补齐裁决可追溯信息
  derivation:
    pipeline: data_supply_skill
    extractor_version: auto_retail.samr_recall_collect@1.2.0
    ontology_version: "1.3.0"
    model_id: claude-opus-4-7
    prompt_hash: sha256:abc
    confidence: 0.87
    trace_id: sr_123
    input_hash: sha256:input
    output_hash: sha256:output
    derived_at: "2026-05-27T03:00:12Z"

  # [事实入库] 追加摘要或引用，不替代 origin / derivation
  evaluation_summary:
    evaluation_trace_ref: eval_001
    candidate_id: cand_001
    handoff_id: handoff_001
    identity_resolution: ent_vehicle_recall_001
    duplicate: false
    conflict: false
    trust_score: 0.91
    decision: verified
    decision_method: trust_gate
    decided_at: "2026-05-27T03:00:12Z"

  mutations: []
```

写入规则：

- 自动通过 TrustGate 的候选，必须写 `origin`、`derivation` 和 `evaluation_summary`。
- 进入 Review Queue 的候选，在未通过审核前只保留 Candidate Ledger 和 `evaluation_trace`，默认不生成可消费事实 provenance。
- Reviewer approve / correct / reject 后，[事实入库] 必须追加 `mutations`，并记录 actor、reason、evidence 和变更前后值。
- 重复候选不重复创建事实；如果它提供了新的证据来源，可追加新的 provenance 记录或 lineage 引用。
- 异源冲突不能被吞掉；[事实入库] 必须记录 conflict trace，并把相关事实标记为 `conflicted` 或进入 Review Queue。

### 7.8.3 evaluation_trace

`evaluation_trace` 是 [事实入库] 的运行追溯记录，用于解释“为什么这个候选被接受 / 拒绝 / 送审”。Phase 1 不要求把完整 trace 内嵌进 FactProvenance；FactProvenance 保存 `evaluation_trace_ref` 即可。

```yaml
evaluation_trace:
  trace_id: eval_001
  handoff_id: handoff_001
  candidate_id: cand_001
  run_id: sr_123

  validation:
    schema_valid: true
    evidence_valid: true
    missing_evidence_fields: []

  identity_resolution:
    resolved_entity_id: ent_vehicle_recall_001
    identity_fields: [source_notice_id]
    identity_hash: sha256:identity
    matched_existing_fact: false

  duplicate_detection:
    duplicate: false
    duplicate_key: sha256:raw_identity_props

  conflict_detection:
    conflict: false
    conflicting_fact_ids: []
    conflict_fields: []

  trust_gate:
    source_trust_score: 0.95
    extraction_confidence: 0.87
    evidence_score: 1.0
    trust_score: 0.91
    threshold: 0.85
    decision: accepted
    quality_state: verified
    reason: "官方来源 + 字段证据完整 + trust_score 高于阈值"

  skill_evaluations: []

  final_decision:
    candidate_state: accepted
    quality_state: verified
    decided_by: trust_gate
    decided_at: "2026-05-27T03:00:12Z"

  cost_summary:
    total_model_invocations: 0
    total_tokens: 0
```

约束：

- `evaluation_trace` 可以引用 EvaluationSkill 输出，但最终 `final_decision` 必须由 [事实入库] 产生。
- trace 只保存 hash、版本、引用、摘要和必要裁决理由，不保存真实凭据、Cookie、API token 或大段原文。
- 证据原文、图片、PDF、音视频文件仍在 Raw Evidence Store；trace 只保存 `raw_item_id`、`object_uri` 和锚点。

### 7.8.4 mutations

`mutations` 记录事实被人工或策略改变的历史。它不是候选处理日志，而是最终事实的审计链。

```yaml
mutation:
  type: review_decision
  actor: reviewer_001
  action: correct
  previous_value: 8000
  new_value: 12000
  reason: "原文说明 12000 是总数，8000 是首批"
  evidence: raw_001#text_span:120-180
  timestamp: "2026-05-27T10:30:00Z"
```

常见 mutation 类型：

| mutation type | 触发场景 | 必带信息 |
|---------------|----------|----------|
| `review_decision` | Reviewer approve / correct / reject | actor、action、reason、evidence、timestamp |
| `value_correction` | 字段值被修正 | property_path、previous_value、new_value、evidence |
| `conflict_resolution` | 异源冲突被裁决 | conflict_id、chosen_fact_id、rejected_fact_ids、reason |
| `quality_state_change` | `quality_state` 被人工或策略改变 | previous_state、new_state、actor / policy |
| `superseded_by_new_evidence` | 新证据覆盖旧事实 | previous_fact_id、new_fact_id、source、collected_at |

### 7.8.5 与 [采集适配] / [溯源治理] 的边界

| 模块 | 对溯源链的贡献 | 不负责 |
|------|----------------|--------|
| [采集适配] Data Supply Runtime | 产生 Raw Evidence、EvidenceRef、Candidate、`provenance_context.origin / derivation`、SupplyRun trace | 不写最终 FactProvenance，不写 mutations，不决定 `quality_state`。 |
| [事实入库] Fact Ingestion | 把候选 provenance 固化到 Entity / RelationInstance / Property，记录 TrustGate / ReviewDecision / mutations | 不重新采集证据，不执行 DataSupplySkill，不保存真实凭据。 |
| [溯源治理] Tracing / Provenance | 跨 SupplyRun、Candidate、FactProvenance、ReviewDecision 做查询、解释、回放和审计 | 不裁决事实，不修改 Registry。 |

因此，一条事实必须能回答：

```text
这个事实来自哪个 datasource？
原始证据在哪里？
证据锚点指向哪一段文本、页面、表格单元格或音视频时间段？
由哪个 DataSupplySkill 版本、哪个 ontology version、哪个 model / prompt 产生？
[事实入库] 如何校验、合并、裁决它？
是否经过人工审核或修正？
如果发生冲突，最终选择了哪条证据，为什么？
```

这些问题由 [采集适配] 提供前半段上下文，由 [事实入库] 固化事实级 provenance，由 [溯源治理] 提供跨链路查询与解释。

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

## 7.10 配置模型

Phase 1 配置应同时覆盖 TrustGate、Review 和 EvaluationSkill。EvaluationSkill 在 Phase 1 必须支持单轮 Sidecar 调用，但不启用 LLM router、vote、debate 或自动仲裁。

### 7.10.1 trust_policy.yaml

```yaml
kind: TrustPolicy
model_pack: auto-retail
version: 1.0.0

source_trust:
  samr-recall: 0.95
  oem-official: 0.90
  third-party-news: 0.65
  user-upload: 0.50

thresholds:
  default:
    auto_verify: 0.85
    reject: 0.30
  overrides:
    VehicleRecall:
      auto_verify: 0.80
      reject: 0.25
    Person:
      auto_verify: 0.92
      reject: 0.40

evidence_policy:
  default_required: true
  critical_fields:
    VehicleRecall: [title, reason, recall_date]
    SupplierRelation: [supplier_name, buyer_name, relation_type]
```

### 7.10.2 review_policy.yaml

```yaml
kind: ReviewPolicy
model_pack: auto-retail
version: 1.0.0

priorities:
  conflict: P0
  missing_critical_evidence: P1
  uncertain_trust_score: P2
  sampling: P3

sla:
  P0: 2h
  P1: 8h
  P2: 24h
  P3: 72h
```

### 7.10.3 evaluation_policy.yaml（可选增强）

```yaml
kind: EvaluationPolicy
model_pack: auto-retail
version: 1.0.0

enabled: true

dimensions:
  evidence_sufficiency:
    skill: platform.evidence_sufficiency_checker@1.0.0
    trigger:
      confidence: "[0.50, 0.85)"
      media_type: [html, pdf, audio, video]

  extraction_verifier:
    skill: platform.extraction_verifier@1.0.0
    trigger:
      confidence: "<0.70"

phase2:
  cross_source_arbitrator: single_round_review_input_only
  value_reasonableness_checker: single_round_review_input_only
  llm_router: disabled
  vote: disabled
  debate: disabled
```

---

## 7.11 与 [事实消费] / [溯源治理] / [认知中心] 的关系

| 下游 | [事实入库] 输出 | 下游如何使用 |
|------|----------|--------------|
| [事实消费] Projection / Consumption | Registry facts、RelationInstance、quality_state、FactProvenance | 只投影 verified / allowed / stale-with-label 的事实，不裁决真假 |
| [溯源治理] Tracing / Provenance | FactProvenance、evaluation_trace、mutations | 查询解释、回放、审计 |
| [认知中心] Knowledge Operations | TrustGate 统计、review backlog、conflict rate、source quality | 生成 OperationalSignal，推动策略调整和 Skill 改进 |

[事实入库] 只产生可解释的事实状态和运行信号；策略自动演进由 [认知中心] 负责，投影消费由 [事实消费] 负责。

---

## 7.12 Phase 1 范围

Phase 1 做：

- Candidate Ledger。
- 接收 [采集适配] `candidate + provenance_context` handoff。
- [事实入库] Handoff durable ack：`durable = true` 只表示候选已持久接收，不表示已入库。
- schema validation adapter。
- identity resolution。
- duplicate detection。
- conflict detection。
- bounded observation：多来源观测字段不覆盖 Registry，最多保留 5 条 / entity_id / field_path。
- TrustGate：source_trust × extraction_confidence × evidence_score。
- `evidence_score` 确定性覆盖度评分。
- EvaluationSkill 单轮 Sidecar 调用框架。
- evaluation_result schema validation 与 evaluation_trace 持久化。
- Entity / RelationInstance 写入 adapter。
- FactProvenance 固化：origin + derivation + evaluation_summary。
- Review Queue + ReviewDecision Handler。
- candidate_state / quality_state 分离。
- trust_policy.yaml / review_policy.yaml / evaluation_policy.yaml。

Phase 1 不做：

- LLM router。
- vote / debate 多模型策略。
- EvaluationSkill 自主裁决入库。
- Skill 直接写 Registry / quality_state / mutations。
- 策略自动演进。
- 复杂事件溯源、CQRS、分布式锁或两阶段提交。
- observation 老化、TTL、cold summary、行情聚合或均价 / 最低价计算。

Phase 1 升级触发条件：

| 触发 | 升级方向 |
|------|----------|
| 审核队列积压 > 500 条 | 启用 evidence_sufficiency / extraction_verifier 减少人工审核 |
| 多来源冲突频繁 | 上线 cross_source_arbitrator |
| 同类 entity 积累 > 1000 条 | 上线 value_reasonableness_checker |
| 某来源 rejected 率持续升高 | 调整 source_trust 或触发 DataOps 检查 |
| P0 SLA 超时率高 | 增加 Reviewer 或升级分配策略 |

---

## 7.13 验收标准

1. [事实入库] 明确接收 [采集适配] handoff，而不是由 [采集适配] 写 Registry。
2. Handoff ack 的 `durable = true` 明确只代表 Candidate Ledger 已持久接收；[采集适配] 可据此推进 cursor，但不能理解为事实已入库。
3. Candidate Ledger 能记录候选、状态、裁决原因、run_id、raw_item_id 和 provenance_context。
4. Candidate Ledger 有最小持久化模型，覆盖 candidate_record、candidate_decision、review_task、evaluation_trace。
5. `candidate_state` 与 `quality_state` 分离，状态流转不混用。
6. schema validation、identity resolution、conflict detection、quality_state 写入由 [事实入库] / ontology 确定性执行，不由 Skill 决定。
7. `evidence_score` 有 Phase 1 确定性定义，并参与 `trust_score = source_trust_score × extraction_confidence × evidence_score`。
8. TrustGate reject 的新候选不写 Registry；只有既有事实被否定时才更新 `quality_state = rejected`。
9. Entity / RelationInstance / FactProvenance 只通过 ontology interface 写入，harvest 不直接操作数据库。
10. 同一 candidate 或同一 identity 同值重复处理时幂等，不产生重复事实。
11. 异源异值冲突进入 Review Queue，默认不进入 [事实消费] 投影消费。
12. ReviewDecision approve / correct / reject 能更新 Registry 状态并追加 FactProvenance mutations。
13. Phase 1 必须支持 EvaluationSkill 单轮 Sidecar 调用、evaluation_result schema validation 和 evaluation_trace 持久化。
14. EvaluationSkill 只能输出 evaluation_result，不能直接写 Registry、quality_state 或 mutations。
15. Phase 1 不依赖 LLM router、vote、debate 或复杂分布式一致性机制。
16. FactProvenance 至少包含 [采集适配] origin / derivation、[事实入库] decision summary 和审核 mutations。
17. [事实消费] 只消费 verified / allowed 等可见事实，不反向裁决 [事实入库]。
18. 多来源 observation 字段不覆盖 Registry，且同 `entity_id + field_path` 最多保留 5 条。
19. Phase 1 不引入老化、TTL、cold summary 或行情聚合。
