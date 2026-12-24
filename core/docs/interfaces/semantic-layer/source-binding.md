# Source Binding API

> Context: Source Binding
> Owns: data source, source object, source field, binding, identity map, field map, coverage, sync metadata
> Code: `cognitive/mapping.go`, `cognitive/source_supply.go`, `cognitive/data_source.go`, `cognitive/data_supply.go`, `ontology/store/supabase` binding stores

## Principles

- Source binding explains where each ontology cognition comes from.
- Mapping information is not part of skeleton/business-map; it belongs here and can be projected elsewhere.
- `supply_kind` is a property-level supply classification: `declared`, `sourced`, `derived`, `relational`, `stateful`, `none`, `expert`, `file`.
- Chinese source labels are required when known. Source mapping must expose both technical identity and Chinese semantic labels through `source_ref`, not only a concatenated string.

## Source Standard

All source mapping responses use this standard shape:

```json
{
  "source": {
    "system": {
      "key": "ds-ducha-01",
      "name": "督查编码系统"
    },
    "object": {
      "key": "DC_CHECK_RECORD",
      "name": "复核记录表"
    },
    "attr": {
      "key": "CHECK_REASON",
      "name": "复核原因"
    },
    "path": {
      "display": "督查编码系统 → 复核记录表.复核原因",
      "technical": "ds-ducha-01 → DC_CHECK_RECORD.CHECK_REASON"
    }
  }
}
```

Rules:

- `key` is stable technical identity.
- `name` is Chinese semantic label for humans and AI.
- `path.display` is the preferred explanation string.
- `path.technical` is the preferred engineering/debug string.
- Entity-level source omits `attr`; property-level source fills all three layers.
- `system` / `object` / `attr` are uniform key+name nodes reused at all granularity levels.

## Federated Storage Binding

`StorageBindingDef` is the deployment-neutral route used by a federated
`FeatureDef`. It names a logical connector and non-sensitive locator only:

```json
{
  "ref": "binding.device.temperature",
  "entity_type": "Device",
  "feature": "temperature",
  "connector_ref": "connector.telemetry",
  "locator": {"measurement": "device_temperature"},
  "freshness": "5m",
  "consistency": "eventual",
  "capabilities": ["filter", "aggregate"]
}
```

Runtime endpoints, credentials and secret-manager handles are resolved by the
connector registry and must not be authored in the ontology or returned by a
workbench projection. A feature with `carrier: ref|query` is incomplete until
its `binding_ref` resolves to one of these definitions.

## GET /api/cognitive/source-bindings/entity-types/{entityType}

Return all source bindings for an entity type.

**Response 200**

```json
{
  "entity_type": "CheckRecord",
  "bindings": [
    {
      "binding_key": "ds-ducha-01:CheckRecord",
      "binds_entity": "CheckRecord",
      "source_ref": {
        "source": {"key": "ds-ducha-01", "name": "督查编码系统"},
        "object": {"key": "DC_CHECK_RECORD", "name": "复核记录表"},
        "path": {
          "display": "督查编码系统 → 复核记录表",
          "technical": "ds-ducha-01 → DC_CHECK_RECORD"
        }
      },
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
      "source_ref": {
        "source": {"key": "ds-ducha-01", "name": "督查编码系统"},
        "object": {"key": "DC_CHECK_RECORD", "name": "复核记录表"},
        "field": {"key": "CHECK_REASON", "name": "复核原因"},
        "path": {
          "display": "督查编码系统 → 复核记录表.复核原因",
          "technical": "ds-ducha-01 → DC_CHECK_RECORD.CHECK_REASON"
        }
      },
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
