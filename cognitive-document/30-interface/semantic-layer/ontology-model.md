# Ontology Model API

> Context: Ontology Model
> Owns: EntityType / Property / Relation / Rule / Semantic definition
> Code: `dintal-ontology/schema`, `cognitive/meta_model.go`, `cognitive/entity_workbench_types.go`

## Principles

- This context describes the business model, not runtime instances.
- Entity/property/relation aliases, AI usage, and semantic descriptions belong here.
- Executable business rules are ontology semantics. RAG may explain a rule, but cannot define or decide it.
- Object properties keep the familiar authoring label “属性”, while the
  published contract is `FeatureDef`: modality, cardinality, temporality,
  carrier, optional `binding_ref`, and rebuildable consumer projections are
  independent dimensions.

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

For federated object authoring the same response may expose the full feature
contract:

```json
{
  "name": "temperature",
  "type": "number",
  "modality": "timeseries",
  "cardinality": "many",
  "temporality": {"mode": "event_stream", "valid_time_field": "observed_at"},
  "carrier": "query",
  "binding_ref": "binding.device.temperature",
  "projections": [{"target": "timeseries", "mode": "full_fact"}]
}
```

The absence of a field is a modeling gap; consumers must not infer a binding
reference from the feature name or infer a modality from a storage type.

`EntityType.object_views[]` declares bounded role/task compositions:

```json
{
  "name": "运行摘要",
  "features": ["device_id", "risk_level"],
  "audience": "operator",
  "completeness": "partial"
}
```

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
