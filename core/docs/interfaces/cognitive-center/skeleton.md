# Skeleton — 骨架视图

> Status: legacy / compatibility
> Superseded by: `projections.md` for business-map skeleton; `ontology-model.md` for EntityType profile
> Base path: `/api/cognitive/objects`
> 实现状态: implemented
>
> Governance: 本接口只保留业务版图骨架兼容用途。不得继续扩展 AI 用途、同义词、source mapping、coverage、intent hints 等实体认知字段。

---

## GET /api/cognitive/objects

实体类型卡片墙（按认知域分组）。

**Query:**

| 参数 | 类型 | 说明 |
|------|------|------|
| `tenant` | string | 租户 |
| `domain` | string | 认知域筛选，为空返回全部 |

**Response 200:**

```json
{
  "version": "1.0",
  "domain": "auto_retail",
  "cards": [
    {
      "entity_type": "Customer",
      "alias": "客户",
      "natural_language_definition": "...",
      "description": "...",
      "cognitive_domain": "business_operation",
      "property_count": 12,
      "relation_count": 5,
      "rule_count": 2,
      "verified_instance_count": 120
    }
  ]
}
```

---

## GET /api/cognitive/objects/{entity_type}

实体类型详情（骨架 + 实例预览）。

**Path:** `entity_type` — 实体类型标识

**Query:** `tenant=<string>`

**Response 200:**

```json
{
  "entity_type": "Customer",
  "alias": "客户",
  "cognitive_domain": "business_operation",
  "property_count": 12,
  "relation_count": 5,
  "rule_count": 2,
  "verified_instance_count": 120,
  "identity_fields": ["customer_id"],
  "properties": [
    { "name": "name", "type": "string", "required": true, "description": "客户名称" }
  ],
  "relations": [
    { "type": "places", "alias": "下单", "source_entity": "Customer", "target_entity": "Order", "cardinality": "1:N" }
  ],
  "logic": [
    { "id": "logic-001", "name": "信用评估", "intent": "...", "logic_type": "risk", "resolution": "reasoning" }
  ],
  "instance_preview": [
    { "object_id": "cust-001", "identity_fields": {"customer_id": "C001"}, "quality_state": "verified" }
  ]
}
```

**Response 404:** entity_type 不存在。
