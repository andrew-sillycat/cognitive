# T-003 Cognitive Business Map Backend Contract

> **Task ID:** T-003-cognitive-business-map-backend-contract  
> **Task Name:** Cognitive Business Map Backend Contract  
> **Created:** 2026-06-11  
> **Status:** proposed  
> **Task Description:** Backend-only data contract for Cognitive Center Business Twin Home and Business Map. Covers REST endpoints or Backend-provided OSDK parameters required by Web. Web must render only Backend-provided data or explicit backend-gap states; no mock API data is permitted.  
> **Consumer:** apps/web-pc — Cognitive Center (Business Twin Home + Business Map views)  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  
> **Coordination Rule:** Edit this file directly. Do not use legacy inbox / action-ledger / questions / status side-channels. All clarifications, amendments and decisions are recorded as inline comments or section updates in this document.

---

## 0. Red Lines

The following constraints are non-negotiable and must not be violated by either agent.

| # | Rule |
|---|------|
| R-01 | Web must call Backend REST endpoints, or call OSDK with Backend-provided parameters (see §2). Web must not generate, hard-code, or otherwise fabricate any field values. |
| R-02 | Web must not mock API responses for entity, relation, source, logic, action, coverage, or metric data under any circumstance, including development mode. |
| R-03 | When a required Backend API is absent or returns 501, Web must render an explicit **backend-gap** state (placeholder UI + error code) rather than silently hiding the section. |
| R-04 | `instance_count = 0` is valid Backend data, not a frontend error. Web must render zero-state UI; it must not substitute fabricated data. |
| R-05 | Scenario membership (which entities or relations belong to a scenario) comes from Backend only. Web must not compute or infer membership client-side. |
| R-06 | Graph node drag position is client-only ephemeral state (stored in memory for the session). It must never be treated as persistent data or sent to Backend. |

---

## 1. Overview

Business Twin Home surfaces a summary card on the Cognitive Center landing page.
Business Map is the full graph view: entities, relations, logics, actions and source-coverage
organized as an interactive graph. All data originates from Backend's cognitive service layer.

Integration flow:

```
Web (Cognitive Center)
  └─ Home Twin card       ──► GET /api/cognitive/home-twin
  └─ Business Map summary ──► GET /api/cognitive/business-map/summary
  └─ Graph: entities      ──► GET /api/cognitive/business-map/entities
  └─ Graph: relations     ──► GET /api/cognitive/business-map/relations
  └─ Graph: logics        ──► GET /api/cognitive/business-map/logics
  └─ Graph: actions       ──► GET /api/cognitive/business-map/actions
  └─ Entity binding panel ──► GET /api/cognitive/model/{entityType}/bindings
  └─ Source coverage      ──► GET /api/cognitive/entity-types/{entityType}/source-coverage
```

---

## 2. Data Access Decision

**Default: REST**

Web calls the REST endpoints listed in §4. This is the baseline and requires no additional
configuration from Backend.

**Optional: OSDK**

If Backend chooses to expose cognitive data via OSDK instead of (or in addition to) REST,
Backend must fill every field in the table below before Web calls any OSDK API.
Until this table is fully filled by Backend, Web does not call OSDK directly.

| Field | Backend must supply | Status |
|-------|---------------------|--------|
| OSDK package name | e.g. `@dintal/cognitive-osdk` | not filled |
| OSDK import path | e.g. `import { BusinessMap } from '@dintal/cognitive-osdk'` | not filled |
| Auth / session wiring | Token source, session init call | not filled |
| Tenant / model-pack / snapshot identifiers | How Web resolves current tenant context | not filled |
| Object type IDs | Canonical IDs for entity, relation, logic, action objects | not filled |
| Relation type IDs | Canonical IDs for all relation types used in graph | not filled |
| Action IDs | Canonical IDs for OSDK actions (if any) | not filled |
| Query examples | Runnable OSDK query snippets for each data shape in §4 | not filled |
| DTO mapping | How OSDK response fields map to the JSON shapes defined in §4 | not filled |
| Error / permission behavior | What OSDK throws vs returns on 401/403/404/5xx | not filled |

---

## 3. Common Error Semantics

All endpoints follow this error table. Web must handle every code listed.

| HTTP Status | Meaning | Web behavior |
|-------------|---------|--------------|
| 200 | Success, body present | Render data normally |
| 204 | Success, no content (empty result set is valid) | Render zero-state UI |
| 400 | Bad request — malformed query param | Log error; show generic error banner |
| 401 | Unauthenticated | Trigger auth redirect flow |
| 403 | Authenticated but not authorized | Show permission-denied placeholder |
| 404 | Resource not found (entity type, model pack, etc.) | Show not-found placeholder with resource id |
| 501 | Endpoint not yet implemented by Backend | Render backend-gap state (R-03) |
| 5xx | Backend internal error | Show retry-able error state; surface error code |
| Network error | No response received | Show offline / retry state |

---

## 4. Endpoints

### 4.1 GET /api/cognitive/home-twin

Returns summary data for the Business Twin Home card on the Cognitive Center landing page.

**Query params:** none

**Response 200:**

```json
{
  "entity_type_count": 12,
  "relation_type_count": 8,
  "logic_count": 34,
  "action_count": 17,
  "source_count": 5,
  "coverage_pct": 68,
  "last_updated_at": "2026-06-11T08:00:00Z",
  "model_version": "1.0",
  "snapshot_id": "snap-20260611-001"
}
```

**Fields:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `entity_type_count` | integer | no | Total number of entity types in the current model pack |
| `relation_type_count` | integer | no | Total number of relation types |
| `logic_count` | integer | no | Total number of logic units |
| `action_count` | integer | no | Total number of actions |
| `source_count` | integer | no | Number of connected data sources |
| `coverage_pct` | integer | no | Overall source coverage percentage (0–100) |
| `last_updated_at` | ISO-8601 string | no | Timestamp of last model/data update |
| `model_version` | string | no | Semantic version of the active model pack |
| `snapshot_id` | string | yes | Identifier of the current snapshot; null if snapshots not supported |

---

### 4.2 GET /api/cognitive/business-map/summary

Returns aggregate counts for the Business Map header bar.

**Query params:** none

**Response 200:**

```json
{
  "entity_type_count": 12,
  "relation_type_count": 8,
  "logic_count": 34,
  "action_count": 17,
  "scenario_count": 6,
  "model_version": "1.0"
}
```

**Fields:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `entity_type_count` | integer | no | Count of entity types visible in this map |
| `relation_type_count` | integer | no | Count of relation types |
| `logic_count` | integer | no | Count of logic units |
| `action_count` | integer | no | Count of actions |
| `scenario_count` | integer | no | Count of defined business scenarios |
| `model_version` | string | no | Active model pack version |

---

### 4.3 GET /api/cognitive/business-map/entities

Returns all entity types to be rendered as graph nodes.

**Query params:**

| Param | Type | Required | Description |
|-------|------|----------|-------------|
| `scenario_id` | string | no | Filter to entities belonging to a specific scenario |

**Response 200:**

```json
{
  "entities": [
    {
      "id": "entity-type-project",
      "name": "Project",
      "alias": "项目",
      "category": "core",
      "instance_count": 142,
      "has_lifecycle": true,
      "source_bound": true,
      "logic_count": 5,
      "action_count": 3,
      "icon": "project",
      "color_token": "primary"
    },
    {
      "id": "entity-type-milestone",
      "name": "Milestone",
      "alias": "里程碑",
      "category": "core",
      "instance_count": 0,
      "has_lifecycle": false,
      "source_bound": false,
      "logic_count": 2,
      "action_count": 1,
      "icon": "milestone",
      "color_token": "secondary"
    }
  ],
  "total": 12
}
```

**Fields per entity:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | string | no | Stable unique identifier for this entity type |
| `name` | string | no | Technical name |
| `alias` | string | no | Human-readable display name |
| `category` | string | no | Grouping category (e.g. `core`, `supporting`, `external`) |
| `instance_count` | integer | no | Number of data instances; 0 is valid (R-04) |
| `has_lifecycle` | boolean | no | Whether this entity type has a lifecycle definition |
| `source_bound` | boolean | no | Whether at least one source binding exists |
| `logic_count` | integer | no | Number of logic units attached to this entity type |
| `action_count` | integer | no | Number of actions attached to this entity type |
| `icon` | string | yes | Icon token; null means use default |
| `color_token` | string | yes | Design-system color token; null means use default |

---

### 4.4 GET /api/cognitive/business-map/relations

Returns all relation types to be rendered as graph edges.

**Query params:**

| Param | Type | Required | Description |
|-------|------|----------|-------------|
| `scenario_id` | string | no | Filter to relations belonging to a specific scenario |

**Response 200:**

```json
{
  "relations": [
    {
      "id": "relation-project-milestone",
      "name": "project_has_milestone",
      "alias": "项目包含里程碑",
      "source_entity_id": "entity-type-project",
      "target_entity_id": "entity-type-milestone",
      "cardinality": "one-to-many",
      "instance_count": 89,
      "bidirectional": false
    }
  ],
  "total": 8
}
```

**Fields per relation:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | string | no | Stable unique identifier for this relation type |
| `name` | string | no | Technical name |
| `alias` | string | no | Human-readable display name |
| `source_entity_id` | string | no | ID of the source entity type node |
| `target_entity_id` | string | no | ID of the target entity type node |
| `cardinality` | string | no | `one-to-one`, `one-to-many`, `many-to-many` |
| `instance_count` | integer | no | Number of relation instances; 0 is valid (R-04) |
| `bidirectional` | boolean | no | Whether the edge should be rendered bidirectionally |

---

### 4.5 GET /api/cognitive/business-map/logics

Returns all logic units associated with entity types in the map.

**Query params:**

| Param | Type | Required | Description |
|-------|------|----------|-------------|
| `entity_id` | string | no | Filter to logics attached to a specific entity type |
| `scenario_id` | string | no | Filter to logics belonging to a specific scenario |

**Response 200:**

```json
{
  "logics": [
    {
      "id": "logic-project-risk-threshold",
      "name": "risk_threshold",
      "alias": "风险阈值判断",
      "entity_id": "entity-type-project",
      "intent": "When project cost exceeds budget by 15%, flag as high-risk.",
      "expression": "cost_actual / cost_budget > 1.15",
      "category": "threshold",
      "active": true
    }
  ],
  "total": 34
}
```

**Fields per logic:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | string | no | Stable unique identifier |
| `name` | string | no | Technical name |
| `alias` | string | no | Human-readable display name |
| `entity_id` | string | no | Owning entity type ID |
| `intent` | string | yes | Natural-language description of what this logic checks |
| `expression` | string | yes | Machine-readable expression; null if not yet defined |
| `category` | string | no | Logic category (e.g. `threshold`, `classification`, `derivation`) |
| `active` | boolean | no | Whether this logic is currently active in the model |

---

### 4.6 GET /api/cognitive/business-map/actions

Returns all actions associated with entity types in the map.

**Query params:**

| Param | Type | Required | Description |
|-------|------|----------|-------------|
| `entity_id` | string | no | Filter to actions attached to a specific entity type |
| `scenario_id` | string | no | Filter to actions belonging to a specific scenario |

**Response 200:**

```json
{
  "actions": [
    {
      "id": "action-project-approve",
      "name": "approve_project",
      "alias": "审批项目",
      "entity_id": "entity-type-project",
      "trigger": "manual",
      "effect": "transitions project lifecycle to approved state",
      "permission_required": "project:approve",
      "active": true
    }
  ],
  "total": 17
}
```

**Fields per action:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | string | no | Stable unique identifier |
| `name` | string | no | Technical name |
| `alias` | string | no | Human-readable display name |
| `entity_id` | string | no | Owning entity type ID |
| `trigger` | string | no | `manual`, `automated`, or `event-driven` |
| `effect` | string | yes | Natural-language description of what this action does |
| `permission_required` | string | yes | Permission key required to invoke; null if open |
| `active` | boolean | no | Whether this action is currently active |

---

### 4.7 GET /api/cognitive/model/{entityType}/bindings

Returns source bindings for a specific entity type (used in the binding detail panel).

**Path params:**

| Param | Type | Description |
|-------|------|-------------|
| `entityType` | string | Technical name of the entity type (e.g. `project`) |

**Response 200:**

```json
{
  "entity_type": "project",
  "bindings": [
    {
      "id": "binding-project-oa-001",
      "source_id": "source-oa-system",
      "source_name": "OA System",
      "source_alias": "OA 系统",
      "field_mappings": [
        {
          "source_field": "proj_code",
          "target_field": "code",
          "transform": null
        },
        {
          "source_field": "proj_name",
          "target_field": "name",
          "transform": "trim"
        }
      ],
      "sync_mode": "scheduled",
      "last_synced_at": "2026-06-11T06:00:00Z",
      "record_count": 142,
      "status": "active"
    }
  ],
  "total": 1
}
```

**Fields per binding:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | string | no | Stable unique identifier for this binding |
| `source_id` | string | no | ID of the connected data source |
| `source_name` | string | no | Technical name of the source |
| `source_alias` | string | no | Human-readable source name |
| `field_mappings` | array | no | List of field-level mapping rules |
| `field_mappings[].source_field` | string | no | Field name in the source system |
| `field_mappings[].target_field` | string | no | Field name in the entity type |
| `field_mappings[].transform` | string | yes | Optional transform applied; null if none |
| `sync_mode` | string | no | `scheduled`, `realtime`, or `manual` |
| `last_synced_at` | ISO-8601 string | yes | Timestamp of last successful sync; null if never synced |
| `record_count` | integer | no | Number of records currently synced |
| `status` | string | no | `active`, `paused`, or `error` |

---

### 4.8 GET /api/cognitive/entity-types/{entityType}/source-coverage

Returns source coverage metrics for a specific entity type.

**Path params:**

| Param | Type | Description |
|-------|------|-------------|
| `entityType` | string | Technical name of the entity type (e.g. `project`) |

**Response 200:**

```json
{
  "entity_type": "project",
  "coverage_pct": 87,
  "total_fields": 24,
  "covered_fields": 21,
  "uncovered_fields": [
    "risk_level",
    "sponsor_id",
    "closeout_date"
  ],
  "sources": [
    {
      "source_id": "source-oa-system",
      "source_name": "OA System",
      "source_alias": "OA 系统",
      "fields_covered": 18,
      "last_synced_at": "2026-06-11T06:00:00Z"
    },
    {
      "source_id": "source-pms",
      "source_name": "PMS",
      "source_alias": "项目管理系统",
      "fields_covered": 3,
      "last_synced_at": "2026-06-10T22:00:00Z"
    }
  ],
  "last_evaluated_at": "2026-06-11T08:00:00Z"
}
```

**Fields:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `entity_type` | string | no | Entity type name echoed from path param |
| `coverage_pct` | integer | no | Percentage of fields covered by at least one source (0–100) |
| `total_fields` | integer | no | Total number of fields defined on this entity type |
| `covered_fields` | integer | no | Number of fields with at least one source mapping |
| `uncovered_fields` | string[] | no | List of field names with no source mapping; empty array if fully covered |
| `sources[].source_id` | string | no | Source identifier |
| `sources[].source_name` | string | no | Technical source name |
| `sources[].source_alias` | string | no | Display source name |
| `sources[].fields_covered` | integer | no | Number of fields this source covers |
| `sources[].last_synced_at` | ISO-8601 string | yes | Last successful sync timestamp; null if never synced |
| `last_evaluated_at` | ISO-8601 string | no | When coverage metrics were last computed |

---

## 5. Backend TODO

The following items must be resolved by Backend before Web can implement the affected views.
Web will render backend-gap state for any item marked as open.

| # | Item | Endpoint(s) | Priority | Status |
|---|------|-------------|----------|--------|
| B-01 | Confirm base path prefix (`/api/cognitive/` vs tenant-scoped path) | all | high | open |
| B-02 | Auth header convention (Bearer JWT vs cookie; token source for web-pc OAuth2 session) | all | high | open |
| B-03 | Tenant / model-pack / snapshot resolution (query param, header, or derived from session) | all | high | open |
| B-04 | Confirm `scenario_id` filter behavior for 4.3, 4.4, 4.5, 4.6 (returns all if absent vs returns default scenario) | §4.3–4.6 | medium | open |
| B-05 | Pagination strategy for large graphs (cursor / offset-limit; max page size) | §4.3, §4.4, §4.5, §4.6 | medium | open |
| B-06 | Define `category` enum values for entities (e.g. `core`, `supporting`, `external`) | §4.3 | medium | open |
| B-07 | Define `logic.category` enum values | §4.5 | medium | open |
| B-08 | Define `binding.status` enum values and error payload shape when `status = error` | §4.7 | medium | open |
| B-09 | Confirm whether `snapshot_id` is supported in Phase 1 or deferred | §4.1 | low | open |
| B-10 | Specify HTTP caching headers or ETag strategy for graph data (can be large) | §4.3, §4.4 | low | open |
