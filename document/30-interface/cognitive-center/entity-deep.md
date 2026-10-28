# Entity Deep — 实体深度查询

> Base path: `/api/cognitive/entities/`
> 实现状态: implemented

---

## GET /api/cognitive/entities/{entity_type}/{entity_id}

实体详情视图（属性值 + 溯源）。

**Query:** `tenant_id`, `context_id`（可选，来源上下文）

**Response 200:**

```json
{
  "entity_type": "Customer",
  "entity_id": "cust-001",
  "title": "张三",
  "subtitle": "VIP 客户",
  "quality_state": "verified",
  "attributes": [
    { "name": "name", "label": "姓名", "value": "张三", "display_type": "text", "quality_state": "verified" }
  ],
  "provenance": [
    { "source_id": "crm", "source_name": "CRM 系统", "captured_at": "2026-06-01T00:00:00Z", "confidence": 0.95 }
  ],
  "updated_at": "2026-06-10T12:00:00Z"
}
```

---

## GET /api/cognitive/entities/{entity_type}/{entity_id}/neighborhood

实体关系邻域图。

**Query:**

| 参数 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `tenant_id` | string | `default` | 租户 |
| `depth` | int | 1 | 展开深度 |
| `limit` | int | 50 | 邻居上限 |
| `cursor` | string | — | 分页游标 |
| `quality_state` | string | — | 过滤质量态 |

**Response 200:**

```json
{
  "center": { "entity_type": "Customer", "entity_id": "cust-001", "title": "张三", "quality_state": "verified" },
  "nodes": [
    { "entity_type": "Order", "entity_id": "ord-001", "title": "订单#001", "quality_state": "verified" }
  ],
  "edges": [
    { "id": "rel-001", "source_id": "cust-001", "target_id": "ord-001", "relation_type": "places", "quality_state": "verified" }
  ],
  "next_cursor": ""
}
```

---

## GET /api/cognitive/entities/{entity_type}/{entity_id}/evidence

实体证据链。

**Query:**

| 参数 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `tenant_id` | string | `default` | 租户 |
| `limit` | int | 20 | 条数上限 |
| `cursor` | string | — | 分页游标 |

**Response 200:**

```json
{
  "entity_type": "Customer",
  "entity_id": "cust-001",
  "items": [
    { "id": "ev-001", "source_id": "crm", "source_name": "CRM", "summary": "客户创建记录", "confidence": 0.95 }
  ],
  "next_cursor": ""
}
```
