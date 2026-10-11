---
id: trustgate-decision
parent: 02-数据管道/事实入库
derived_from: 事实入库 §7.4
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
