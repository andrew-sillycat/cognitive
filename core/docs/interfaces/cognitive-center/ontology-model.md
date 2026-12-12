# Ontology Model API

> Context: Ontology Model
> Owns: EntityType / Property / Relation / Rule / Semantic definition
> Code: `dintal-ontology/schema`, `cognitive/meta_model.go`, `cognitive/entity_workbench_types.go`

## Principles

- This context describes the business model, not runtime instances.
- Entity/property/relation aliases, AI usage, and semantic descriptions belong here.
- Executable business rules are ontology semantics. RAG may explain a rule, but cannot define or decide it.
- `lifecycle_state` on an entity type is **type-level maturity** (`experimental`/`active`/`deprecated`), governing visibility, dependency eligibility, and capability supply. It is distinct from the runtime `registry.LifecycleState` on individual entity instances — same name, different layer (R-09). Unset/invalid normalizes to `experimental` (conservative default; an undeclared type is not assumed mature).

## GET /api/cognitive/entity-types/summary

Global type-level lifecycle summary across all entity types in the active model pack. Used by the object page's three lifecycle cards (试验中/正式可用/已废弃).

**Response 200**

```json
{
  "lifecycle": {
    "experimental": 12,
    "active": 3,
    "deprecated": 0
  }
}
```

- Counts aggregate `EntityType.lifecycle_state` (real field, not heuristic). Types without a declared `lifecycle_state` count as `experimental`.
- `count = 0` is a valid fact (R-05); consumers must not fabricate counts or fall back to per-page aggregation.
- Route note: this is **global** — distinct from `GET /api/cognitive/entity-types/{entityType}/summary` (C-02, single-instance node card). The dispatcher intercepts `summary` before treating it as an entity name.

**Implementation status:** implemented. Owning context: Ontology Model. Data source: `BusinessMapService.GetEntityTypeLifecycleSummary`.

## GET /api/cognitive/ontology/entity-types

List entity type summaries.

**Query**

| Parameter | Type | Description |
|-----------|------|-------------|
| `domain` | string | optional cognitive domain filter |

**Response 200**

```json
{
  "entity_types": [
    {
      "entity_type": "CheckRecord",
      "alias": "复核记录",
      "description": "复核退回/无效记录",
      "cognitive_domain": "business_operation",
      "property_count": 5,
      "relation_count": 1,
      "rule_count": 0,
      "semantic": {
        "aliases": ["复核记录", "审核退回记录"],
        "ai_usage": "解释复核结果、退回原因和流程卡点"
      }
    }
  ],
  "total": 1
}
```

## GET /api/cognitive/ontology/entity-types/{entityType}

Return the canonical entity type profile.

**Response 200**

```json
{
  "entity_type": "CheckRecord",
  "alias": "复核记录",
  "description": "复核退回/无效记录",
  "cognitive_domain": "business_operation",
  "identity_fields": ["GUID0"],
  "semantic": {
    "aliases": ["复核记录", "审核退回记录"],
    "ai_usage": "解释复核结果、退回原因和流程卡点",
    "definition": "业务审核流程中形成的复核过程记录"
  },
  "properties": [
    {
      "name": "CHECK_REASON",
      "type": "text",
      "required": false,
      "display_label": "复核原因",
      "description": "复核退回或无效时记录的原因说明",
      "semantic": {
        "aliases": ["退回原因", "审核原因", "无效原因"],
        "ai_usage": "解释退回原因、识别流程卡点、生成整改建议"
      },
      "supply_kind": "sourced",
      "is_identity_field": false
    }
  ],
  "relations": [
    {
      "type": "task_has_check",
      "alias": "被复核",
      "source_entity": "Task",
      "target_entity": "CheckRecord",
      "cardinality": "1:N",
      "semantic": {
        "aliases": ["复核记录", "被复核"],
        "ai_usage": "查询任务对应的复核记录"
      }
    }
  ],
  "rules": []
}
```

## GET /api/cognitive/ontology/entity-types/{entityType}/properties

Return property definitions and semantics. This is the source of truth for property alias, synonyms, AI usage, type, required, and supply kind.

## GET /api/cognitive/ontology/entity-types/{entityType}/relations

Return relation definitions and semantics. Relation aliases are used by intent indexing and graph traversal.

## GET /api/cognitive/ontology/entity-types/{entityType}/rules

Return executable ontology rule metadata. Rule bodies are deterministic model semantics, not RAG content.

```json
{
  "rules": [
    {
      "id": "task_overdue",
      "name": "任务是否逾期",
      "target_entity": "Task",
      "input_properties": ["STATUS0", "XIAOHAO_DATE"],
      "rule_type": "expression",
      "version": "1.0",
      "status": "active"
    }
  ]
}
```

## PATCH /api/cognitive/ontology/entity-types/{entityType}/semantic

Update semantic metadata only: aliases, AI usage, definition. It must not mutate source mappings or instance facts.

**Implementation status:** planned. Current equivalent data exists in model pack schema but is not fully exposed by transport.

## PATCH /api/cognitive/projections/entity-workbench/{entityType}/cognitions/{key}

Update display-layer overlay for a single property/cognition. This is the write entry used by the metadata-governance view to add business naming and synonyms **without mutating the model pack**.

**Path:** `entityType`, `key` (property key)

**Request**

```json
{
  "alias": "复核原因",
  "synonyms": ["退回原因", "审核原因"],
  "description": "复核退回或无效时记录的原因说明",
  "display_order": 3
}
```

- All fields optional; only provided fields are upserted into the overlay.
- `alias`/`synonyms` written here are **ontology supplements** (`source: "ontology"`, `locked: false`).
- Synonyms carried by a governed source (metadata field comments, mapped source field) stay `source: "governance"`, `locked: true`, and **cannot be edited or deleted through this endpoint** — they are merged read-only at projection time.

**Response 200**

```json
{
  "key": "CHECK_REASON",
  "alias": "复核原因",
  "synonyms": ["退回原因", "审核原因"],
  "description": "复核退回或无效时记录的原因说明",
  "display_order": 3
}
```

**Synonym source rule (单一判据):** a property's synonym lock follows whether its source is governed. Governed-source synonyms lock 🔒; ontology-layer overlay synonyms are editable ✏️. The model pack (`PropertyDef.Semantic.Aliases`) is unchanged; the overlay is a separate display-layer store. The projection `cognitions[].synonyms` element is upgraded from a plain string to `{value, source, locked}` to carry this distinction.

**Implementation status:** partial. Overlay store persists `description`/`display_order` today; `alias`/`synonyms` overlay fields and the `locked/source` projection shape are being added.
