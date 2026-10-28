# Business Map Projection

> Projection: Business Map
> Canonical endpoint: `GET /api/cognitive/projections/business-map`
> Current compatible routes: `/api/cognitive/objects`, `/api/cognitive/business-map/*`
> Code: `cognitive/business_map.go`, `cognitive/skeleton.go`

## Purpose

Business Map is a topology/read-model projection for the business semantic graph. It is used to render entity cards, relation edges, logic/action summaries, and high-level supply health.

## Composed From

- Ontology Model: entity type, relation, logic/action definitions
- Entity Registry: instance counts and quality-state counts
- Source Binding: supply health summaries

## Endpoint

```http
GET /api/cognitive/projections/business-map
```

## Response 200

```json
{
  "model_domain": "ducha",
  "model_version": "1.0",
  "entities": [
    {
      "entity_type": "CheckRecord",
      "alias": "复核记录",
      "cognitive_domain": "business_operation",
      "property_count": 5,
      "relation_count": 1,
      "rule_count": 0,
      "verified_instance_count": 0
    }
  ],
  "relations": []
}
```

## Field Ownership Matrix

| Field | Owning context | Canonical contract |
|-------|----------------|--------------------|
| `entities[].entity_type` | Ontology Model | `ontology-model.md` |
| `entities[].alias` | Ontology Model | `ontology-model.md` |
| `entities[].property_count` | Ontology Model | `ontology-model.md` |
| `entities[].relation_count` | Ontology Model | `ontology-model.md` |
| `entities[].verified_instance_count` | Entity Registry | `entity-registry.md` |
| `relations[]` | Ontology Model | `ontology-model.md` |

## Legacy Compatibility

`GET /api/cognitive/objects` remains the current skeleton/card-wall route. It maps to this projection and should not grow into EntityType detail or Source Binding APIs.
