# Projection Contracts

Projection documents define composed read models. They are not domain fact owners.

## Index

| Projection | Endpoint | File |
|------------|----------|------|
| Business Map | `GET /api/cognitive/projections/business-map` | `business-map.md` |
| Entity Workbench | `GET /api/cognitive/projections/entity-workbench/{entityType}` | `entity-workbench.md` |
| Home Twin | `GET /api/cognitive/projections/home-twin` | `home-twin.md` |

## Required Sections

Each projection contract must include:

1. Purpose
2. Composed From
3. Endpoint
4. Response
5. Field Ownership Matrix
6. Legacy Compatibility
7. Backend Gaps, if any
