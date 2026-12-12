# Personal Knowledge OKF Profile

> Base path: 个人知识导出/上升 profile。
> 实现状态: planned

## 目标

定义端侧个人知识如何在“上升到组织治理”时表达为 OKF。个人知识库本身不必按 OKF 存；OKF 只在提交、交接、导出、被 Agent 消费时生成。

## 抽取原则

- 谱先约束，LLM 再抽取。LLM 不开放创造类型名，只能在候选 schema 中选择；没有合适 schema 时填 `candidate_type: unknown`。
- 每条可判断的业务陈述生成一条 claim，不把一段笔记粗暴合成一条大 claim。
- 原文必须保留在 `text` 或 `evidence.quote`，slots 只是结构化视图。
- `confidence` 是抽取置信度，不是组织认可度。

## 单条示例

```yaml
okf_version: dintal-okf-0.1
kind: knowledge_batch
scope: personal
id: okf-batch:claw-local:2026-06-27:sales-note-001
producer:
  system: dintal-claw
  agent: cognitive-plugin
  user_id: user-123
  display_name: 老王
source:
  source_type: chat_note
  source_ref: local-note:sales-2026-q2
  title: Q2 客户沟通经验
created_at: "2026-06-27T10:20:00+08:00"
governance_state: personal_observed
claims:
  - id: okf-claim:claw-local:sales-2026-q2:zhang-season-end
    kind: claim
    scope: personal
    subject: 张总
    candidate_type: 客户偏好
    target_schema: cognitive.customer.preference
    confidence: 0.82
    governance_state: personal_observed
    freshness: 2026-Q2
    text: 张总季末好说话。
    slots:
      subject: 张总
      preference: 好谈
      condition: 季末
    evidence:
      - citation_id: ev-1
        source_type: chat_note
        source_ref: local-note:sales-2026-q2
        quote: 张总季末好说话。
        occurred_at: "2026-06-20"
    lineage:
      extraction_method: schema_constrained_llm
      candidate_recall: embedding
```

## 多条示例

```yaml
okf_version: dintal-okf-0.1
kind: knowledge_batch
scope: personal
id: okf-batch:claw-local:2026-06-27:sales-note-002
producer:
  system: dintal-claw
  agent: cognitive-plugin
  user_id: user-123
source:
  source_type: chat_note
  source_ref: local-note:sales-2026-q2
created_at: "2026-06-27T10:30:00+08:00"
governance_state: personal_observed
claims:
  - id: okf-claim:claw-local:sales-2026-q2:zhang-season-end
    kind: claim
    scope: personal
    subject: 张总
    candidate_type: 客户偏好
    confidence: 0.82
    governance_state: personal_observed
    freshness: 2026-Q2
    text: 张总季末好说话。
    slots:
      subject: 张总
      preference: 好谈
      condition: 季末
    evidence:
      - citation_id: ev-1
        source_ref: local-note:sales-2026-q2
        quote: 张总季末好说话。
  - id: okf-claim:claw-local:sales-2026-q2:zhang-no-long-ppt
    kind: claim
    scope: personal
    subject: 张总
    candidate_type: 客户偏好
    confidence: 0.76
    governance_state: personal_observed
    freshness: 2026-Q2
    text: 张总不喜欢长 PPT，最好先给三页以内的预算摘要。
    slots:
      subject: 张总
      preference: 三页以内预算摘要
      negative_preference: 长 PPT
    evidence:
      - citation_id: ev-2
        source_ref: local-note:sales-2026-q2
        quote: 张总不喜欢长 PPT，最好先给三页以内的预算摘要。
  - id: okf-claim:claw-local:sales-2026-q2:unknown-process-tip
    kind: claim
    scope: personal
    subject: 华东大区审批
    candidate_type: unknown
    confidence: 0.48
    governance_state: personal_inferred
    text: 华东大区好像要先补预算口径再走正式审批。
    evidence:
      - citation_id: ev-3
        source_ref: local-note:sales-2026-q2
        quote: 华东大区好像要先补预算口径再走正式审批。
```

## Claim ID 规则

推荐稳定 ID 形式：

```text
okf-claim:<producer>:<source-ref-normalized>:<semantic-hash>
```

`semantic-hash` 由 normalized subject、candidate_type、text、freshness 生成。这样同一条个人经验重复提交时，冲突中心可以识别为 duplicate/merge，而不是新建组织候选。

## 个人侧不做的事

- 不直接写组织本体、组织术语库或组织规则库。
- 不自行宣布 `accepted`。
- 不为了匹配组织 schema 而丢弃原话。
- 不因为当前没有 schema 就硬编一个新 type。
