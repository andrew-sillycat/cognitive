# Source Coverage — 来源供给覆盖

> Base path: `/api/cognitive/entity-types/{entityType}/source-coverage`
> 实现状态: implemented

---

## GET /api/cognitive/entity-types/{entityType}/source-coverage

某 EntityType 的来源供给覆盖聚合（属性级 × binding 级）。

**Path:** `entityType` — 实体类型标识

**Response 200:**

```json
{
  "entity_type": "Customer",
  "entity_label": "客户",
  "health": {
    "status": "degraded",
    "summary": "2 个 sourced 属性缺少来源供给",
    "affected_scenarios": []
  },
  "properties": [
    {
      "key": "name",
      "label": "姓名",
      "supply_kind": "sourced",
      "coverage_status": "covered",
      "source_binding_keys": ["crm_customer_api"]
    },
    {
      "key": "email",
      "label": "邮箱",
      "supply_kind": "sourced",
      "coverage_status": "missing",
      "source_binding_keys": []
    }
  ],
  "relations": [
    {
      "type": "places",
      "target_entity": "Order",
      "coverage_status": "not_required",
      "source_binding_keys": []
    }
  ],
  "sources": [
    {
      "key": "crm_customer_api",
      "name": "crm_customer_api",
      "health_status": "unmeasured",
      "last_success_at": null
    }
  ],
  "gaps": [
    {
      "id": "gap-source-email",
      "type": "source_gap",
      "severity": "medium",
      "title": "邮箱 缺少来源供给",
      "description": "属性 email 标记为 sourced 但没有任何 SourceBinding 的 field_map 覆盖",
      "affected_property": "email"
    }
  ]
}
```

**枚举值:**

| 字段 | 值 | 说明 |
|------|-----|------|
| `health.status` | `healthy` | 无覆盖缺口 |
| | `degraded` | 存在缺口 |
| `coverage_status` | `covered` | sourced 属性被 binding 覆盖 |
| | `partial` | 部分覆盖（预留） |
| | `missing` | sourced 但无 binding |
| | `not_required` | 非 sourced 来历，不需要 binding |
| `health_status` | `unmeasured` | Phase 1 恒值（SupplyRun 未接入） |
| `gap.severity` | `medium` | Phase 1 默认严重度 |

**Response 500:** entityType 不存在。
