# Reasoning Semantics API

> Context: Reasoning Semantics
> Owns: ask flow, reasoning trace, rule evaluation, evidence composition, answer assembly
> Code: `reasoning/*`, `cognitive/ask.go`, `observability/agentops`

## Principles

Reasoning orchestrates deterministic and probabilistic capabilities in a strict order:

```text
intent understanding
  → ontology target resolution
  → registry fact query
  → executable rule evaluation
  → knowledge retrieval for explanation/citation
  → answer assembly
```

LLM may help classify intent and phrase answers. It must not invent facts or override rule execution.

## POST /api/ask

Ask a natural language question.

**Request**

```json
{
  "tenant_id": "default",
  "user_id": "u-001",
  "query": "有复核记录的数据吗"
}
```

**Response 200**

```json
{
  "trace_id": "reason_trace_001",
  "answer": {
    "answer": "当前图谱中 CheckRecord（复核记录）实例数据为空（0条）。",
    "conclusion": {
      "status": "no_data",
      "entity_type": "CheckRecord",
      "count": 0
    },
    "citations": [],
    "next_actions": [
      {"type": "supply_request", "label": "导入复核记录实例数据"}
    ]
  },
  "trace": {
    "intent": {
      "goal": "data_existence",
      "target_objects": [{"entity_type": "CheckRecord"}],
      "confidence": 0.82
    },
    "oag_queries": [
      {"query_id": "count_001", "query_type": "count", "result_count": 0}
    ],
    "rule_evaluations": [],
    "gap_signals": []
  }
}
```

## GET /api/cognitive/reasoning/traces/{traceId}

Return a persisted reasoning trace if trace persistence is enabled.

## POST /api/cognitive/reasoning/rules/{ruleId}/evaluate

Evaluate an ontology rule against explicit target facts.

**Implementation status:** `/api/ask` exists; trace retrieval and explicit rule evaluation endpoints are planned.
