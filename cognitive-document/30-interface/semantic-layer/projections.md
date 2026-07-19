# Query Projections

> Context: Query Projections
> Owns: read models composed from semantic-layer contexts
> Code: `cognitive/business_map.go`, `cognitive/entity_workbench.go`, `cognitive/twin.go`, `cognitive/analysis_views.go`

## Rule

Projection contracts are kept under `projections/`. This file is only the index and governance summary.

A projection:

- is a read model, not a domain fact owner;
- may aggregate multiple semantic contexts for UI/API convenience;
- must declare `Composed From` and a `Field Ownership Matrix`;
- must not invent fields that are absent from owning context contracts;
- may keep legacy route compatibility while canonical contracts live here.

## Projection Index

| Projection | File | Canonical endpoint | Legacy routes |
|------------|------|--------------------|---------------|
| Business Map | `projections/business-map.md` | `GET /api/cognitive/projections/business-map` | `/api/cognitive/objects`, `/api/cognitive/business-map/*` |
| Entity Workbench | `projections/entity-workbench.md` | `GET /api/cognitive/projections/entity-workbench/{entityType}` | `/api/cognitive/entity-types/{entityType}/*` |
| Home Twin | `projections/home-twin.md` | `GET /api/cognitive/projections/home-twin` | `/api/cognitive/home-twin`, `/api/home/twin` |

## Compatibility Note

`GET /api/cognitive/objects/{entity_type}` is not a projection endpoint. It is a legacy EntityType detail route whose canonical owner is `ontology-model.md`.
