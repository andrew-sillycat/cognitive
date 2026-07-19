# Model Validate — 模型草案校验

> Base path: `/api/cognitive/model/validate`
> 实现状态: implemented

---

## POST /api/cognitive/model/validate

无状态模型草案体检。接收 YAML/JSON 模型定义，返回聚合的完善性 issue 清单。

**Body:** 模型草案原文（YAML 或 JSON），上限 4MiB

**Response 200:**

```json
{
  "ok": true,
  "issues": [],
  "entity_count": 12,
  "relation_count": 8,
  "logic_count": 5
}
```

当有 issue 时：

```json
{
  "ok": false,
  "issues": [
    {
      "level": "error",
      "code": "MISSING_IDENTITY_FIELDS",
      "entity_type": "Order",
      "message": "entity_type Order has no identity_fields defined"
    }
  ],
  "entity_count": 12,
  "relation_count": 8,
  "logic_count": 5
}
```

| 字段 | 说明 |
|------|------|
| `ok` | 是否无 error 级 issue |
| `issues[].level` | `error` / `warning` / `info` |

**Response 400:** 无法解析（非法 YAML/JSON）。

**注意:** 即使有 error 级 issue 也返回 200（体检结果本身是正常响应）。400 只在完全无法解析时返回。
