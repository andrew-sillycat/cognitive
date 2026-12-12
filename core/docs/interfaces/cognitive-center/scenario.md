# Scenario — 业务场景

> Base path: `/api/cognitive/scenarios`
> 实现状态: implemented

---

## GET /api/cognitive/scenarios

场景列表。

**Query:**

| 参数 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `tenant_id` | string | `default` | 租户 |
| `status` | string | `active` | 场景状态筛选 |
| `time_window` | string | — | 时间窗口 |
| `limit` | int | 50 | 条数上限 |
| `cursor` | string | — | 分页游标 |

**Response 200:**

```json
{
  "items": [
    {
      "id": "scenario_business_operation",
      "title": "业务运营",
      "description": "按认知域查看业务能力与数据覆盖",
      "status": "active",
      "related_entity_types": ["Customer", "Order"],
      "related_relation_types": ["places"],
      "metrics": { "entity_types": 12, "instances": 300, "relation_coverage": 0.8, "source_coverage": 1.0 },
      "gaps": []
    }
  ],
  "next_cursor": ""
}
```

---

## GET /api/cognitive/scenarios/{scenario_id}

场景详情（含能力清单 + 分析摘要）。

**Path:** `scenario_id`

**Query:** `tenant_id`, `time_window`

**Response 200:**

```json
{
  "id": "scenario_business_operation",
  "title": "业务运营",
  "description": "...",
  "status": "active",
  "related_entity_types": ["Customer", "Order"],
  "related_relation_types": ["places"],
  "metrics": { "entity_types": 12, "instances": 300, "relation_coverage": 0.8, "source_coverage": 1.0 },
  "gaps": [],
  "capabilities": [
    { "name": "业务版图筛选", "status": "ready" },
    { "name": "实例预览", "status": "ready" }
  ],
  "analysis": { ... }
}
```

**Response 500:** scenario_id 不存在。
