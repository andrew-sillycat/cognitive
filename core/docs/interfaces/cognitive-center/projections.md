# Query Projections API

> Context: Query Projections
> Owns: UI/read-model shaped views composed from domain contexts
> Code: `cognitive/business_map.go`, `cognitive/entity_workbench.go`, `cognitive/twin.go`, `cognitive/analysis_views.go`

## Principles

- Projections are read models. They do not own domain facts.
- A projection may aggregate ontology, registry, source binding, intent, knowledge, and reasoning summaries for UI performance.
- Adding a field to a projection requires identifying its owning context first.

## GET /api/cognitive/projections/business-map

Composite business map view.

**Sources**

- Ontology Model: entity/relation/logics definitions
- Entity Registry: instance counts
- Source Binding: supply health summaries

## GET /api/cognitive/projections/entity-workbench/{entityType}

Composite entity workbench view.

**Response 200**

```json
{
  "entity_type": "CheckRecord",
  "profile": {
    "alias": "复核记录",
    "description": "复核退回/无效记录",
    "semantic": {
      "aliases": ["复核记录", "审核退回记录"],
      "ai_usage": "解释复核结果、退回原因和流程卡点"
    },
    "identity_fields": ["GUID0"]
  },
  "instance_stats": {
    "total_count": 0,
    "verified_count": 0
  },
  "cognitions": [
    {
      "key": "CHECK_REASON",
      "alias": "复核原因",
      "synonyms": ["退回原因", "审核原因", "无效原因"],
      "type": "text",
      "description": "复核退回或无效时记录的原因说明",
      "ai_usage": "解释退回原因、识别流程卡点、生成整改建议",
      "supply_kind": "sourced",
      "source_key": "ds-ducha-01",
      "source_object": "DC_CHECK_RECORD",
      "source_field": "CHECK_REASON",
      "coverage_percent": 100,
      "coverage_text": "覆盖 5/5",
      "is_identity_field": false,
      "is_gap": false
    }
  ],
  "relations": [],
  "rules": [],
  "intent_hints": {
    "entity_aliases": ["复核记录"],
    "template_count": 2
  }
}
```

## GET /api/cognitive/projections/home-twin

Composite home twin summary.

## GET /api/cognitive/projections/metadata-governance

Composite metadata-governance view. Lists governed source objects with business naming and mapping coverage; drill into one object for field detail (synonyms + coverage + profiling).

**Sources (each field cites its owning context)**

- Source Binding: source object listing (`raw`/`biz`/`field_count`/`mapped_count`/`src_type`), field mapping coverage — see `source-binding.md` Governance View sections
- Ontology Model: field `synonyms` with `{value, source, locked}` shape, business naming overlay — see `ontology-model.md` cognitions overlay PATCH
- Source Binding (profiling): `null_pct`/`unique_count`/`top_vals`/`preview_rows` — `planned`, returns empty/omitted

**Routes**

- `GET /api/cognitive/projections/metadata-governance` — object listing. Optional `?src=<datasource_id>` filter (matches the governance object `src` field, which holds the datasource technical id; `?src=` therefore receives the id, not the display name).
- `GET /api/cognitive/projections/metadata-governance/entities/{id}` — single object field detail.

**Response 200 (listing)**

```json
{
  "items": [
    {
      "id": "DC_CHECK_RECORD",
      "raw": "DC_CHECK_RECORD",
      "biz": "复核记录",
      "src": "ds-ducha-01",
      "src_type": "db",
      "field_count": 5,
      "mapped_count": 5,
      "aliases": []
    }
  ],
  "total": 1
}
```

**Response 200 (field detail)** — profiling fields return null/empty (no pipeline yet):

```json
{
  "entity_id": "DC_CHECK_RECORD",
  "preview_rows": [],
  "fields": [
    {
      "name": "CHECK_REASON",
      "biz": "复核原因",
      "type": "text",
      "mapped_to": "CheckRecord.CHECK_REASON",
      "status": "ok",
      "synonyms": [
        {"value": "退回原因", "source": "governance", "locked": true},
        {"value": "审核原因", "source": "ontology", "locked": false}
      ],
      "null_pct": null,
      "unique_count": null,
      "top_vals": []
    }
  ]
}
```

**Write entry:** field business name / synonym edits go through `PATCH /api/cognitive/projections/entity-workbench/{entityType}/cognitions/{key}` (Ontology Model context). This projection is read-only.

**Implementation status:** listing + field synonyms/mapping = `implemented`; profiling = `planned` (empty).

## Legacy Projection Routes

Existing routes remain compatible:

- `/api/cognitive/business-map/*`
- `/api/cognitive/entity-types/{entityType}/*`
- `/api/cognitive/home-twin`
- `/api/cognitive/objects`

`/api/cognitive/objects/{entity_type}` is legacy and must not be expanded into a second EntityType profile API.
