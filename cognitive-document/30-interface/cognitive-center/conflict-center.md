# Conflict Center

> Base path: `/api/cognitive/conflict-center`
> 实现状态: planned
> Owning context: Governance + OKF Transfer

冲突中心是知识治理的第四个中心。它不是 OKF 管理页，而是 OKF claim 的构建、接收、冲突裁决、rag-kms 写入和组织上升工作台。

## GET /api/cognitive/conflict-center/summary

返回冲突中心概览。

**Response 200:**

```json
{
  "pending_claims": 57,
  "schema_gaps": 18,
  "value_conflicts": 11,
  "ragkms_pending_writes": 9,
  "accepted_today": 6,
  "rejected_today": 2
}
```

## GET /api/cognitive/conflict-center/claims

查询待处理 claim 队列。

**Query:**

| Field | Description |
| --- | --- |
| `state` | `pending`、`reviewing`、`accepted`、`merged`、`rejected` |
| `classification` | `duplicate`、`complement`、`value_conflict`、`schema_gap`、`low_confidence`、`out_of_scope` |
| `limit` | 默认 50 |
| `cursor` | 分页游标 |

**Response 200:**

```json
{
  "items": [
    {
      "claim_id": "okf-claim:claw-local:sales-2026-q2:zhang-season-end",
      "subject": "张总",
      "candidate_type": "客户偏好",
      "text": "张总季末好说话。",
      "confidence": 0.82,
      "classification": "complement",
      "state": "pending",
      "source_ref": "local-note:sales-2026-q2",
      "freshness": "2026-Q2",
      "ragkms_write_status": "pending"
    }
  ],
  "next_cursor": ""
}
```

## POST /api/cognitive/conflict-center/claims/{claim_id}/decision

提交裁决。

**Request:**

```json
{
  "decision": "accept_as_proposal",
  "target_center": "experience",
  "ragkms_write": {
    "enabled": true,
    "kb_id": "kb-sales-playbook"
  },
  "reason": "多条证据支持，适合作为销售经验候选"
}
```

**Response 200:**

```json
{
  "claim_id": "okf-claim:claw-local:sales-2026-q2:zhang-season-end",
  "decision": "accept_as_proposal",
  "proposal_id": "proposal-20260627-0001",
  "ragkms_outbox_id": "outbox-20260627-0001"
}
```

## GET /api/cognitive/conflict-center/ragkms/outbox

查询 rag-kms 写入队列。

**Response 200:**

```json
{
  "items": [
    {
      "outbox_id": "outbox-20260627-0001",
      "claim_id": "okf-claim:claw-local:sales-2026-q2:zhang-season-end",
      "kb_id": "kb-sales-playbook",
      "remote_doc_id": "doc-xxx",
      "status": "indexed",
      "attempts": 1,
      "last_error": ""
    }
  ],
  "next_cursor": ""
}
```

## POST /api/cognitive/conflict-center/ragkms/outbox/{outbox_id}/retry

重试写入失败的 outbox item。

**Response 200:**

```json
{
  "outbox_id": "outbox-20260627-0001",
  "status": "pending"
}
```
