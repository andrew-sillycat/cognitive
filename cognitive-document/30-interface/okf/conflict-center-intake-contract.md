# Conflict Center Intake Contract

> Base path: `/api/cognitive/conflict-center/...`（建议路径，待实现时固化）
> 实现状态: planned

## 目标

冲突中心是 OKF 的消费者，不是 OKF 规格所有者。它接收个人/Agent/外部系统提交的 `knowledge_batch`，按 `claims[]` 拆解成治理单元，判断重复、补充、冲突、缺谱或低置信度，再输出组织候选 proposal 或治理任务。

## Intake 流程

```mermaid
flowchart TD
  A["POST knowledge_batch"] --> B["Envelope validation"]
  B --> C["Claim normalization"]
  C --> D["Schema candidate matching"]
  D --> E["Duplicate/similarity grouping"]
  E --> F["Conflict classification"]
  F --> G["Decision routing"]
  G --> H["Proposal / Merge / Review / Schema gap / Reject"]
```

## POST /api/cognitive/conflict-center/intake

提交一批 OKF claim。

**Request:** `KnowledgeBatch`

```json
{
  "okf_version": "dintal-okf-0.1",
  "kind": "knowledge_batch",
  "scope": "personal",
  "id": "okf-batch:claw-local:2026-06-27:sales-note-002",
  "producer": {
    "system": "dintal-claw",
    "agent": "cognitive-plugin",
    "user_id": "user-123"
  },
  "source": {
    "source_type": "chat_note",
    "source_ref": "local-note:sales-2026-q2"
  },
  "created_at": "2026-06-27T10:30:00+08:00",
  "governance_state": "personal_observed",
  "claims": [
    {
      "id": "okf-claim:claw-local:sales-2026-q2:zhang-season-end",
      "kind": "claim",
      "scope": "personal",
      "subject": "张总",
      "candidate_type": "客户偏好",
      "confidence": 0.82,
      "governance_state": "personal_observed",
      "freshness": "2026-Q2",
      "text": "张总季末好说话。",
      "slots": {
        "subject": "张总",
        "preference": "好谈",
        "condition": "季末"
      },
      "evidence": [
        {
          "citation_id": "ev-1",
          "source_ref": "local-note:sales-2026-q2",
          "quote": "张总季末好说话。"
        }
      ]
    }
  ]
}
```

**Response 200:**

```json
{
  "batch_id": "okf-batch:claw-local:2026-06-27:sales-note-002",
  "accepted_count": 1,
  "rejected_count": 0,
  "items": [
    {
      "claim_id": "okf-claim:claw-local:sales-2026-q2:zhang-season-end",
      "intake_id": "intake-20260627-0001",
      "classification": "complement",
      "decision": "accept_as_proposal",
      "proposal_id": "proposal-20260627-0001",
      "matched_schema": "cognitive.customer.preference",
      "matched_existing": [],
      "reasons": [
        "candidate_type matched customer preference schema",
        "confidence above review threshold"
      ]
    }
  ]
}
```

## Classification

| Value | Description |
| --- | --- |
| `duplicate` | 与已有 claim/proposal/组织知识语义重复。 |
| `complement` | 补充已有知识，不构成冲突。 |
| `value_conflict` | 与已有知识在值、条件、时间或适用范围上冲突。 |
| `schema_gap` | 没有合适 schema/type 承接。 |
| `low_confidence` | 证据或抽取置信度不足。 |
| `out_of_scope` | 不属于当前组织/领域/权限范围。 |

## Decision

| Value | Description |
| --- | --- |
| `accept_as_proposal` | 生成组织候选 proposal，等待治理。 |
| `merge_into_existing` | 合并到已有 claim/proposal/组织知识的证据或备注。 |
| `request_more_evidence` | 进入补证队列。 |
| `open_schema_gap` | 生成谱缺口/类型缺口治理任务。 |
| `reject` | 拒绝接收该 claim，保留原因。 |

## 治理规则

- 冲突中心不直接写组织 registry。任何可上升知识先变成 proposal。
- 冲突中心也不直接写 rag-kms。它只产生可写入决策；实际写入由 rag-kms KnowledgeWriteSink 和 outbox 执行。
- `confidence >= 0.75` 只能表示可进入 proposal，不表示自动成为组织事实。
- `candidate_type: unknown` 不拒收，优先进入 `schema_gap` 或 `low_confidence`。
- 同 batch 内 claim 可以得到不同 decision。
- 相同 claim ID 重复提交时必须幂等，返回原 intake/proposal/merge 结果。

## 多条 claim 的处理

同一批里三条关于“张总”的 claim 可能分别进入不同路径：

| Claim | Classification | Decision |
| --- | --- | --- |
| 张总季末好说话 | `complement` | `accept_as_proposal` |
| 张总不喜欢长 PPT | `duplicate` | `merge_into_existing` |
| 华东大区先补预算口径 | `schema_gap` | `open_schema_gap` |

这意味着“多条数据”不是在 OKF 里合并成一条大对象，而是在 batch 里并列携带；治理时再按 subject、schema、slots、freshness、evidence 做聚类与冲突判断。
