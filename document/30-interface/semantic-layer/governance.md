# Semantic Layer Interface Governance

> This file defines contract governance for `architecture/30-interface/semantic-layer`.
> `cognitive-center` remains the product/page legacy directory; canonical contracts live here.

## Non-Negotiable Rules

| # | Rule | Owner |
|---|------|-------|
| R-01 | Web consumes backend contracts; Web must not invent domain fields or product data. | Web |
| R-02 | API contracts are organized by backend bounded context, not by page layout. | Backend |
| R-03 | Page/workbench APIs are projections/read models only; every field must point to an owning context. | Backend |
| R-04 | Web must render explicit backend-gap states for missing or 501 endpoints. | Web |
| R-05 | `count = 0` and empty lists are valid backend facts; Web must not replace them with mock data. | Web |
| R-06 | Backend DTO changes must be additive unless a versioned migration is documented. | Backend |
| R-07 | RAG is explanation/retrieval only; executable business rule semantics live in ontology/modelcheck. | Backend |
| R-08 | Harvest must access RAG through dintal-km, not direct RAGFlow/de-rag endpoints. | Backend |
| R-09 | `entity-types` means ontology types; `entities` means runtime instances. Do not mix them. | Backend + Web |
| R-10 | Legacy endpoints remain compatible but must not become new domain sources. | Backend |
| R-11 | Chinese semantic labels are first-class contract fields. Entity, property, relation, source, object, and field responses must expose Chinese display names when known. | Backend |

## Contract Change Flow

1. Identify the owning bounded context:
   - Ontology Model
   - Entity Registry
   - Source Binding
   - Intent Mapping
   - Knowledge Context
   - Reasoning Semantics
   - Query Projections
2. Add or update the context contract first.
3. If a page needs a composed view, add it to `projections.md` and cite the owning context for each field.
4. Mark implementation status: `implemented`, `partial`, `planned`, `legacy`, or `deprecated`.
5. Web consumes only merged contracts; no mock data or field guessing.

## Error Semantics

| Status | Meaning | Consumer behavior |
|--------|---------|-------------------|
| 200 | success | render normally |
| 204 | empty success | render empty state |
| 400 | invalid request | show request error; do not retry automatically |
| 401 | unauthenticated | trigger auth flow |
| 403 | forbidden | show permission placeholder |
| 404 | resource not found | show not-found state |
| 409 | domain conflict | show conflict and remediation |
| 422 | semantic validation failed | show validation report |
| 501 | backend gap / not implemented | show backend-gap state |
| 5xx | server/dependency failure | show retry affordance |

## Pagination

List endpoints use cursor pagination when needed:

```text
?limit=50&cursor=<opaque>
```

Response:

```json
{"items": [], "next_cursor": ""}
```

Small model-pack endpoints may return full lists but must state that in the contract.

## Compatibility Policy

- Old page-driven docs are legacy/compatibility contracts.
- New fields must not be added to legacy contracts until ownership is assigned in a context contract.
- `legacy/` is the archive target after consumers migrate.

## Change Log

| Date | Change |
|------|--------|
| 2026-06-13 | Re-governed contracts around DDD bounded contexts and projection policy |
| 2026-06-11 | Initial Web ↔ Backend collaboration rules extracted from task pack work |
