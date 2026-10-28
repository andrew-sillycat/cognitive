# Home Twin Projection

> Projection: Home Twin
> Canonical endpoint: `GET /api/cognitive/projections/home-twin`
> Current compatible routes: `/api/cognitive/home-twin`, `/api/home/twin`
> Code: `cognitive/twin.go`, `cognitive/analysis_views.go`

## Purpose

Home Twin is a dashboard/read-model projection for semantic-layer status: model overview, source supply status, instance graph summary, and reasoning/analysis entry points.

## Composed From

- Ontology Model: entity/relation/model metadata
- Entity Registry: instance counts and graph summaries
- Source Binding: datasource and supply coverage summaries
- Reasoning Semantics: optional analysis summaries

## Endpoint

```http
GET /api/cognitive/projections/home-twin
```

## Response 200

Shape is implementation-specific and must remain a projection. New fields require owning context assignment first.

```json
{
  "model": {
    "domain": "ducha",
    "version": "1.0"
  },
  "summary": {
    "entity_type_count": 12,
    "relation_count": 11,
    "instance_count": 0
  },
  "source_supply": {
    "bound_source_count": 4,
    "coverage_percent": 0
  }
}
```

## Field Ownership Matrix

| Field | Owning context | Canonical contract |
|-------|----------------|--------------------|
| `model.*` | Ontology Model | `ontology-model.md` |
| `summary.entity_type_count` | Ontology Model | `ontology-model.md` |
| `summary.relation_count` | Ontology Model | `ontology-model.md` |
| `summary.instance_count` | Entity Registry | `entity-registry.md` |
| `source_supply.*` | Source Binding | `source-binding.md` |

## Legacy Compatibility

Existing `/api/cognitive/home-twin` and `/api/home/twin` routes remain compatibility projection routes.
