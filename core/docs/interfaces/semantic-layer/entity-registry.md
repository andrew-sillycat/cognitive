# Entity Registry API

> Context: Entity Registry
> Owns: Entity instances, relation instances, quality state, instance counts, evidence refs
> Code: `cognitive/instance.go`, `cognitive/instance_graph.go`, `cognitive/graph_traverse.go`, `ontology/oag`, `ontology/store/supabase`

## Principles

- `entity-types` are ontology definitions; `entities` are runtime facts.
- Questions like “有复核记录的数据吗” are registry questions and must be answered from counts, not from LLM guessing.
- Quality state filtering is explicit. Default visible quality states should be contractually stated.

## GET /api/cognitive/registry/entities/counts

Return instance counts by entity type.

**Query**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `entity_type` | string | no | optional entity type filter |
| `quality_state` | string | no | optional quality state filter; default implementation may use `verified` only |
| `tenant_id` | string | no | tenant scope |

**Response 200**

```json
{
  "counts": [
    {
      "entity_type": "CheckRecord",
      "total_count": 0,
      "verified_count": 0,
      "unverified_count": 0,
      "rejected_count": 0
    }
  ]
}
```

## GET /api/cognitive/registry/entities

List entity instances.

**Query**

| Parameter | Type | Description |
|-----------|------|-------------|
| `entity_type` | string | required |
| `quality_state` | string | optional |
| `limit` | int | default 20 |
| `cursor` | string | optional |

**Response 200**

```json
{
  "entity_type": "CheckRecord",
  "items": [
    {
      "object_id": "check-001",
      "identity_fields": {"GUID0": "check-001"},
      "quality_state": "verified",
      "properties": {
        "CHECK_REASON": "材料不完整"
      }
    }
  ],
  "next_cursor": ""
}
```

## GET /api/cognitive/registry/entities/{entityType}/{objectId}

Return a single entity instance with properties, quality state, provenance references, and source summaries.

## GET /api/cognitive/registry/entities/{entityType}/{objectId}/relations

Return relation instances around an object.

## GET /api/cognitive/registry/relations

Query relation instances by source/target type or object.

**Implementation status:** partially implemented through OAG-backed instance and graph services; count endpoint is a required backend gap.
