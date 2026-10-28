# Ask — 认知问答

> Base path: `/api/ask`
> 实现状态: implemented

---

## POST /api/ask

自然语言认知问答。基于意图识别 + OAG 查询 + reasoning trace 生成回答。

**Body:**

```json
{
  "tenant_id": "default",
  "user_id": "u001",
  "query": "客户张三的最近订单？"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `tenant_id` | string | 是 | 租户 |
| `user_id` | string | 是 | 用户标识 |
| `query` | string | 是 | 自然语言问题 |

**Response 200:**

```json
{
  "answer": "客户张三有 3 笔订单，最近一笔是 2026-06-10 的订单 #ORD-2026-0610。",
  "trace": {
    "intent": "entity_lookup",
    "entity_type": "Order",
    "constraints": { "customer": "张三" },
    "oag_queries": 2,
    "duration_ms": 450
  },
  "sources": [
    { "object_id": "ord-001", "entity_type": "Order", "title": "订单 #ORD-2026-0610" }
  ]
}
```

**Response 400:** 请求 JSON 无效。

**Response 500:** 意图无法解析或 OAG 查询失败。
