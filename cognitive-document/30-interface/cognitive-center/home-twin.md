# Home Twin — 业务孪生首页

> Base path: `/api/cognitive/home-twin`
> 实现状态: implemented

---

## GET /api/cognitive/home-twin

业务孪生三层图谱首页数据。

**Query:**

| 参数 | 类型 | 默认 | 说明 |
|------|------|------|------|
| `tenant_id` | string | `default` | 租户 |
| `model_version` | string | — | 可选，指定模型版本 |
| `snapshot_version` | string | — | 可选，指定快照版本 |

**Response 200:**

```json
{
  "tenant_id": "default",
  "model_pack": { "id": "auto_retail", "version": "1.0" },
  "snapshot_version": "",
  "stats": {
    "entity_types": 27,
    "relation_types": 15,
    "instances": 450,
    "relations": 15
  },
  "domains": [
    { "domain": "business_operation", "entity_types": 12, "instances": 300 }
  ],
  "nodes": [
    {
      "id": "Customer",
      "label": "客户",
      "domain": "business_operation",
      "semantic_role": "core",
      "instance_count": 120,
      "source_count": 1,
      "property_count": 12,
      "relation_count": 5,
      "quality": { "verified": 120, "unverified": 0, "rejected": 0 }
    }
  ],
  "edges": [
    {
      "id": "Customer_places_Order",
      "source": "Customer",
      "target": "Order",
      "relation_type": "places",
      "label": "下单",
      "relation_count": 0
    }
  ],
  "scenarios": [
    {
      "id": "scenario_business_operation",
      "title": "业务运营",
      "description": "按认知域查看业务能力与数据覆盖",
      "related_entity_types": ["Customer", "Order"],
      "related_relation_types": ["places"],
      "metrics": {
        "entity_types": 12,
        "instances": 300,
        "relation_coverage": 0.8,
        "source_coverage": 1.0
      },
      "gaps": []
    }
  ],
  "sources": [
    {
      "id": "source_ontology_registry",
      "name": "本体实例库",
      "covered_entity_types": ["Customer", "Order"],
      "entity_types": 27,
      "instances": 450
    }
  ]
}
```

**字段说明:**

| 字段 | 类型 | 说明 |
|------|------|------|
| `nodes[].id` | string | EntityType 标识 |
| `nodes[].semantic_role` | string | `governance` / `core` / `foundation` / `support` |
| `nodes[].quality` | object | 实例质量分布（verified/unverified/rejected） |
| `edges[].relation_type` | string | 关系类型标识 |
| `scenarios` | array | 可选，为空时前端只展示「全部」 |
| `sources` | array | 来源覆盖聚合 |

---

## GET /api/home/twin

旧版精简接口（兼容），返回 `TwinGraph`（nodes/edges/domain_stats/totals），不含 scenarios/sources。

**Query:** `tenant=<string>`
