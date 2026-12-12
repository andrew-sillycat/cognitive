# Source Binding API

> Context: Source Binding
> Owns: data source, source object, source field, binding, identity map, field map, coverage, sync metadata
> Code: `cognitive/mapping.go`, `cognitive/source_supply.go`, `cognitive/data_source.go`, `cognitive/data_supply.go`, `ontology/store/mysql` binding stores

## Principles

- Source binding explains where each ontology cognition comes from.
- Mapping information is not part of skeleton/business-map; it belongs here and can be projected elsewhere.
- `supply_kind` is a property-level supply classification: `declared`, `sourced`, `derived`, `relational`, `stateful`, `none`, `expert`, `file`.
- **`provider_type` (system/expert) is removed across the cognitive-center (2026-06).** It was an entity-level field with no real data source (packs declared only `system`, never `expert`) and its DB column was dropped. The system/expert distinction, if needed, lives in property-level `supply_kind` (`expert`) or datasource type. Web has dropped `provider_type` from all read/create payloads (binding, coverage sources, home-twin sources, B-01/B-02/B-07 schemas).

## GET /api/cognitive/source-bindings/entity-types/{entityType}

Return all source bindings for an entity type.

**Response 200**

```json
{
  "entity_type": "CheckRecord",
  "bindings": [
    {
      "binding_key": "ds-ducha-01:CheckRecord",
      "source_key": "ds-ducha-01",
      "source_name": "督查编码系统",
      "source_object": "DC_CHECK_RECORD",
      "binds_entity": "CheckRecord",
      "identity_map": {"GUID0": "GUID0"},
      "field_map": {
        "CHECK_REASON": "CHECK_REASON",
        "CHECK_RESULT": "CHECK_RESULT"
      },
      "sync": {
        "frequency": "实时同步",
        "last_synced_at": null,
        "status": "not_started"
      }
    }
  ]
}
```

## POST /api/cognitive/source-bindings/entity-types/{entityType}

Create a binding for an entity type.

## PUT /api/cognitive/source-bindings/{bindingKey}

Update field map, identity map, or sync metadata.

## POST /api/cognitive/source-bindings/{bindingKey}/validate

Validate whether identity map and field map can supply the target ontology fields.

## GET /api/cognitive/source-bindings/entity-types/{entityType}/coverage

Return coverage by cognition/property.

```json
{
  "entity_type": "CheckRecord",
  "items": [
    {
      "property": "CHECK_REASON",
      "supply_kind": "sourced",
      "source_key": "ds-ducha-01",
      "source_object": "DC_CHECK_RECORD",
      "source_field": "CHECK_REASON",
      "coverage_percent": 100,
      "coverage_text": "覆盖 5/5",
      "is_gap": false
    }
  ]
}
```

## Legacy Mapping

Existing `/api/cognitive/model/{entity_type}/bindings` remains compatible but is superseded by this context.

**Implementation status:** compatible route exists; canonical route is planned.

## Governance View — Source Object Listing (G-01)

The metadata-governance view lists governed source objects (raw tables / endpoints / topics / file objects) with their business naming and mapping coverage. This is a **read projection over Source Binding facts** — it owns no new data; it reshapes `DataSourceObject` (`cognitive/data_supply.go`) for the governance perspective.

**Item shape**

| Field | Meaning | Owning fact |
|-------|---------|-------------|
| `id` | object identity | `DataSourceObject` key |
| `raw` | original table/endpoint/topic/file name | `DataSourceObject.Name` |
| `biz` | business name (empty = unnamed) | `DataSourceObject.Label` |
| `src` | data source technical id (matches `?src=` filter; e.g. `ds-ducha-01`) | `DataSourceRecord.ID` |
| `src_type` | `db`/`api`/`mq`/`file`/`upload` | `DataSourceRecord.Category` |
| `field_count` | field total | `countFields` |
| `mapped_count` | mapped field total | `countFields` |
| `aliases` | dataset aliases | overlay / planned |

**Implementation status:** raw/biz/field_count/mapped_count = `implemented` (reshaped from DataSupply); `aliases` = `planned`.

## Governance View — Field Profiling (G-02)

Field detail in the governance view may surface profiling statistics. **These are not yet collected by any backend pipeline.**

| Field | Meaning | Status |
|-------|---------|--------|
| `null_pct` | null ratio 0~100 | `planned` — returns null/omitted |
| `unique_count` | distinct value count | `planned` — returns null/omitted |
| `top_vals` | top frequent values `[{v, pct}]` | `planned` — returns empty |
| `preview_rows` | sample rows | `planned` — returns empty |

Per governance rule R-05, an empty/omitted profiling field is a **valid backend fact** (no profiling pipeline yet); the consumer must render a "profiling not connected" placeholder, never fabricate statistics. Field mapping/coverage themselves remain read-only here (T-007 Red Line #3); edits to mapping happen in the business-map context.
