# Intent Understanding API

> Context: Intent Understanding
> Owns: natural-language mapping to ontology targets
> Code: `intent/match_index.go`, `intent/rule_match.go`, `intent/semantic_index.go`, `intent/router.go`, `intent/reload.go`

## Principles

- Intent configuration is derived from ontology first: entity alias, property display label, relation alias, semantic aliases.
- Manual synonyms are extensions to ontology semantic metadata, not page-local configuration.
- L1/L2 operate over full indexed ontology; L3 receives only candidate windows, not the whole model.
- Index updates should be dynamic: ontology/model changes compile into a new in-memory index and atomically swap.

## GET /api/cognitive/intent/entity-types/{entityType}/hints

Return intent hints for an entity type.

**Response 200**

```json
{
  "entity_type": "CheckRecord",
  "entity_aliases": ["复核记录", "审核退回记录"],
  "property_aliases": {
    "CHECK_REASON": ["复核原因", "退回原因", "无效原因"],
    "CHECK_RESULT": ["复核结果", "复核结论", "是否通过"]
  },
  "relation_aliases": {
    "task_has_check": ["被复核", "复核记录"]
  },
  "templates": [
    {
      "pattern": "有{entity}的数据吗",
      "operation": "data_existence"
    },
    {
      "pattern": "{entity}的{property}是什么",
      "operation": "property_lookup"
    }
  ],
  "derived_from_ontology": true
}
```

## PUT /api/cognitive/intent/entity-types/{entityType}/hints

Update manual synonyms and templates. The backend persists them as ontology semantic/intent metadata, then triggers index recompilation.

## GET /api/cognitive/intent/index/status

Return current index state.

```json
{
  "status": "ready",
  "model_domain": "ducha",
  "model_version": "1.0",
  "entity_keywords": 48,
  "property_keywords": 121,
  "relation_keywords": 26,
  "entity_instances": 0,
  "semantic_entries": {
    "entities": 12,
    "properties": 60,
    "relations": 11
  },
  "llm_model": "gpt-5.5",
  "updated_at": "2026-06-13T00:00:00Z"
}
```

## POST /api/cognitive/intent/index/compile

Compile ontology + manual hints + loaded instances into a new MatchIndex/SemanticIndex and atomically swap it.

## POST /api/cognitive/intent/test

Test how a query resolves through L1/L2/L3.

**Request**

```json
{"query": "有复核记录的数据吗", "top_k": 5}
```

**Response 200**

```json
{
  "query": "有复核记录的数据吗",
  "resolved": {
    "operation": "data_existence",
    "entity_type": "CheckRecord",
    "property": null,
    "relation": null,
    "confidence": 0.82
  },
  "layers": [
    {"layer": "L1", "status": "hit", "reason": "entity_alias + operation_template"},
    {"layer": "L2", "status": "skipped", "reason": "L1 sufficient"},
    {"layer": "L3", "status": "skipped", "reason": "candidate resolved"}
  ]
}
```

**Implementation status:** backend index exists; transport/API for hints/status/test/compile is planned.
