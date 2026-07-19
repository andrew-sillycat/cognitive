# Instance — 单实例概览

> Base path: `/api/cognitive/instance/`
> 实现状态: implemented

---

## GET /api/cognitive/instance/{object_id}

单实例 360° 概览。

**Path:** `object_id` — 实例 ID

**Query:** `tenant=<string>`

**Response 200:**

```json
{
  "object_id": "cust-001",
  "entity_type": "Customer",
  "alias": "客户",
  "identity_fields": { "customer_id": "C001" },
  "primary_props": { "name": "张三", "level": "VIP" },
  "quality_state": "verified"
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `quality_state` | string | `verified` / `unverified` / `rejected` |

**Response 404:** 实例不存在。
