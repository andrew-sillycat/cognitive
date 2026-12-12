# T-001 Entity Workbench Backend Contract

> **Task ID:** T-001-entity-workbench-backend-contract  
> **Task Name:** Entity Workbench Backend Contract  
> **Created:** 2026-06-11  
> **Status:** proposed  
> **Task Description:** Backend data contract for the Entity Workbench page. Covers REST endpoints required by Web to render entity header, cognition cards, relations, logic, actions, and source lineage (来历). Web currently uses mock data for UI validation; once Backend implements these endpoints, Web will switch to live data.  
> **Consumer:** apps/web-pc — Cognitive Center (Entity Workbench view at `/cognitive/map/entity/:entityType`)  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  
> **Coordination Rule:** Edit this file directly. Do not use legacy inbox / action-ledger / questions / status side-channels.

---

## 0. Red Lines

| # | Rule |
|---|------|
| R-01 | Web calls Backend REST endpoints only. No fabricated field values in production. |
| R-02 | UI 中不出现"属性"二字 — 统一用"认知" |
| R-03 | 认知不用表格展示 — 必须用知识卡片三栏布局（前端侧约束） |
| R-04 | 调度在数据源级别 — 认知不单独配调度 |
| R-05 | asset_set 类型需要已有主键 — 未设主键时接口应返回校验错误 |
| R-06 | 主键仅 int/string — 其他类型不可做主识别键 |
| R-07 | 缺口卡片必须说明影响场景（`affected_scenarios` 字段） |
| R-08 | When endpoint returns 501, Web renders backend-gap state |

---

## 1. Overview

Entity Workbench 是单个 EntityType 的完整孪生画像。前端需要以下数据：

1. **实体概览** — 名称、健康度、描述、meta 指标
2. **认知列表** — 知识卡片（含 AI 用途、覆盖率、来历来源、供给类型）
3. **关联列表** — 关系方向、基数、发现模式、覆盖率
4. **判断列表** — 事理意图、resolution 类型、供给来源、关联行动
5. **行动列表** — 行动名、Skill 绑定、触发来源
6. **来历图谱** — 数据源卡片（身份映射 + 供给认知 + 调度）

Integration flow:

```
Web (Entity Workbench)
  └─ Entity header + meta     ──► GET /api/cognitive/entity-types/{entityType}
  └─ Cognition cards          ──► GET /api/cognitive/entity-types/{entityType}/cognitions
  └─ Relations                ──► GET /api/cognitive/entity-types/{entityType}/relations
  └─ Logic / judgments        ──► GET /api/cognitive/entity-types/{entityType}/logics
  └─ Actions                  ──► GET /api/cognitive/entity-types/{entityType}/actions
  └─ Source lineage (来历)    ──► GET /api/cognitive/entity-types/{entityType}/sources
  └─ Write: add cognition     ──► POST /api/cognitive/entity-types/{entityType}/cognitions
  └─ Write: add data source   ──► POST /api/cognitive/entity-types/{entityType}/sources
  └─ Write: patch cognition   ──► PATCH /api/cognitive/entity-types/{entityType}/cognitions/{key}
```

---

## 2. Common Error Semantics

Same as T-003 contract (§3). All endpoints follow:

| HTTP Status | Web behavior |
|-------------|--------------|
| 200 | Render data |
| 204 | Zero-state UI |
| 400 | Validation error banner |
| 401 | Auth redirect |
| 403 | Permission-denied placeholder |
| 404 | Entity not found placeholder |
| 501 | Backend-gap state |
| 5xx | Retry-able error |

---

## 3. Endpoints

### 3.1 GET /api/cognitive/entity-types/{entityType}

Returns entity header and meta overview.

**Path params:**

| Param | Type | Description |
|-------|------|-------------|
| `entityType` | string | Entity type name (e.g. `Customer`) |

**Response 200:**

```json
{
  "entity_type": "Customer",
  "display_name": "Customer",
  "alias": "客户",
  "domain": "销售",
  "description": "业务客户的完整画像 — 交易主体、信用评估和关系网络的聚合对象",
  "health_percent": 92,
  "health_status": "healthy",
  "cognition_count": 12,
  "relation_count": 5,
  "instance_count": 120,
  "sources_summary": "CRM · 工商",
  "identity_fields": ["customer_id"]
}
```

**Fields:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `entity_type` | string | no | Technical name |
| `display_name` | string | no | Display name |
| `alias` | string | no | Chinese alias |
| `domain` | string | no | Business domain |
| `description` | string | yes | Business description |
| `health_percent` | integer | no | Overall health 0-100 |
| `health_status` | string | no | `healthy` / `degraded` / `missing` |
| `cognition_count` | integer | no | Number of cognitions |
| `relation_count` | integer | no | Number of relations |
| `instance_count` | integer | no | Number of instances |
| `sources_summary` | string | no | Brief summary of data sources |
| `identity_fields` | string[] | no | List of identity field keys |

---
### 3.2 GET /api/cognitive/entity-types/{entityType}/cognitions

Returns all cognition cards for the entity type (knowledge card list).

**Path params:**

| Param | Type | Description |
|-------|------|-------------|
| `entityType` | string | Entity type name |

**Response 200:**

```json
{
  "entity_type": "Customer",
  "cognitions": [
    {
      "key": "name",
      "label": "客户名称",
      "type": "string",
      "level": "instance",
      "level_detail": null,
      "description": "客户的法定全称，用于合同签署、对外函件和实体身份识别",
      "ai_usage": "实体身份识别 · 合同主体匹配 · 客户合并判定",
      "coverage_percent": 100,
      "coverage_text": "覆盖 120/120",
      "source": "CRM API → 直接映射",
      "supply_kind": "sourced",
      "frequency": "每日增量",
      "is_identity_field": false,
      "is_gap": false,
      "suggestion": null,
      "file_link": null,
      "expert_block": null
    },
    {
      "key": "credit_level",
      "label": "信用等级",
      "type": "enum",
      "level": "instance",
      "level_detail": null,
      "description": "客户的综合信用评估（A/B/C/D），影响账期审批和授信额度",
      "ai_usage": "信用评级规则核心输入 · 付款风险判定 · 账期审批",
      "coverage_percent": 0,
      "coverage_text": "覆盖 0/120",
      "source": "未接入",
      "supply_kind": "none",
      "frequency": null,
      "is_identity_field": false,
      "is_gap": true,
      "suggestion": "建议接入征信 API 或专家手工评级。缺此认知影响\"供应商风险识别\"场景回答率约 -15%",
      "file_link": null,
      "expert_block": null
    },
    {
      "key": "tier_rule",
      "label": "客户分级规则",
      "type": "string",
      "level": "type",
      "level_detail": null,
      "description": "客户价值分级标准（A/B/C），定义各级别的判定条件和对应权益",
      "ai_usage": "服务优先级排序 · 账期额度判定 · 销售资源分配",
      "coverage_percent": -1,
      "coverage_text": "全局通用",
      "source": "经验录入",
      "supply_kind": "expert",
      "frequency": "2026-06-05",
      "is_identity_field": false,
      "is_gap": false,
      "suggestion": null,
      "file_link": null,
      "expert_block": {
        "quote": "客户分级标准：年采购额超200万为A类，50-200万B类，50万以下C类。A类客户享受60天账期，B类30天，C类预付款。",
        "author": "王强 · 销售VP · 销售策略会议 2026-06-05",
        "confirmed_by": "✓ FDE 已确认 · 李明 · 2026-06-06",
        "version_count": 1
      }
    }
  ],
  "total": 12
}
```

**Fields per cognition:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `key` | string | no | Unique key name (e.g. `name`, `credit_level`) |
| `label` | string | no | Chinese display label |
| `type` | string | no | Data type: `string`/`int`/`float`/`enum`/`bool`/`date`/`asset_set` |
| `level` | string | no | `instance` or `type` |
| `level_detail` | string | yes | Extended level info (e.g. "实例级 · 时序", "实例级 · 计算") |
| `description` | string | no | Business description |
| `ai_usage` | string | no | How AI uses this cognition |
| `coverage_percent` | integer | no | 0-100 for instance-level; -1 for type-level (不适用) |
| `coverage_text` | string | no | Display text (e.g. "覆盖 120/120" or "全局通用") |
| `source` | string | no | Source summary text |
| `supply_kind` | string | no | `sourced`/`derived`/`declared`/`none`/`expert`/`file` |
| `frequency` | string | yes | Sync frequency or timestamp |
| `is_identity_field` | boolean | no | Whether this is an identity field |
| `is_gap` | boolean | no | Whether this is a gap (no source) |
| `suggestion` | string | yes | Gap suggestion text; null if not a gap |
| `file_link` | string | yes | Sub-property summary for asset_set type; null otherwise |
| `expert_block` | object | yes | Expert knowledge block; null for non-expert |
| `expert_block.quote` | string | — | Expert's original statement |
| `expert_block.author` | string | — | Expert name + role + context |
| `expert_block.confirmed_by` | string | — | FDE confirmation info |
| `expert_block.version_count` | integer | — | Number of statement records |

---

### 3.3 GET /api/cognitive/entity-types/{entityType}/relations

Returns relations for the entity type.

**Response 200:**

```json
{
  "entity_type": "Customer",
  "relations": [
    {
      "id": "r1",
      "direction": "outgoing",
      "name": "places",
      "source_entity": "Customer",
      "target_entity": "Order",
      "cardinality": "1:N",
      "discovery_mode": "declared",
      "coverage": "95%",
      "pending_review": false
    }
  ],
  "total": 5
}
```

**Fields per relation:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | string | no | Unique ID |
| `direction` | string | no | `outgoing` or `incoming` |
| `name` | string | no | Relation name |
| `source_entity` | string | no | Source entity type |
| `target_entity` | string | no | Target entity type |
| `cardinality` | string | no | `1:1`, `1:N`, `N:1`, `N:M` |
| `discovery_mode` | string | no | `declared` or `learned` |
| `coverage` | string | no | Coverage percentage text |
| `pending_review` | boolean | no | Whether awaiting FDE review |

---

### 3.4 GET /api/cognitive/entity-types/{entityType}/logics

Returns logic/judgment cards.

**Response 200:**

```json
{
  "entity_type": "Customer",
  "logics": [
    {
      "id": "l1",
      "intent": "客户信用评级",
      "description": "当客户综合风险信号超过阈值时，自动调低信用等级并触发账期限制",
      "resolution": "reasoning",
      "supply": "expert",
      "related_action": "自动信用降级"
    }
  ],
  "total": 3
}
```

**Fields per logic:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | string | no | Unique ID |
| `intent` | string | no | Logic intent / title |
| `description` | string | no | Natural language description |
| `resolution` | string | no | `reasoning` / `deterministic` / `hybrid` |
| `supply` | string | no | `declared` / `expert` / `learned` / `regulatory` |
| `related_action` | string | yes | Name of related action; null if none |

---
### 3.5 GET /api/cognitive/entity-types/{entityType}/actions

Returns action cards.

**Response 200:**

```json
{
  "entity_type": "Customer",
  "actions": [
    {
      "id": "a1",
      "name": "自动信用降级",
      "description": "当信用评级规则触发\"高风险\"结论时，自动将客户信用等级下调一级并通知销售负责人",
      "skill": "credit_downgrade",
      "status": "bound",
      "trigger_source": "客户信用评级"
    }
  ],
  "total": 2
}
```

**Fields per action:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `id` | string | no | Unique ID |
| `name` | string | no | Action display name |
| `description` | string | no | What this action does |
| `skill` | string | no | Bound skill identifier |
| `status` | string | no | `bound` or `unbound` |
| `trigger_source` | string | yes | Name of the logic that triggers this action |

---

### 3.6 GET /api/cognitive/entity-types/{entityType}/sources

Returns source lineage cards (来历图谱).

**Response 200:**

```json
{
  "entity_type": "Customer",
  "sources": [
    {
      "key": "crm_api",
      "name": "CRM API",
      "provider_type": "system · 自动同步",
      "identity_map": "cust_id → customer_id（精确）",
      "supplied_knowledge": "name, region, industry, contact_name, phone — 覆盖 5/12",
      "schedule": "每日增量 · 最近同步: 2h 前",
      "pending_confirm": false
    },
    {
      "key": "contract_pdf",
      "name": "合同 PDF",
      "provider_type": "file · 萃取 · 待确认",
      "identity_map": "buyer_name → name（模糊 ≥0.85 · 需 FDE 确认）",
      "supplied_knowledge": "— 候选匹配中，未正式供给",
      "schedule": "按需 · 文件上传触发",
      "pending_confirm": true
    }
  ],
  "gaps": [
    {
      "key": "credit_level",
      "message": "credit_level 尚无来历 — 需在建模时为该认知配置数据源映射"
    }
  ],
  "total": 3
}
```

**Fields per source:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `key` | string | no | Unique source key |
| `name` | string | no | Source display name |
| `provider_type` | string | no | Provider type label (e.g. "system · 自动同步") |
| `identity_map` | string | no | Identity mapping description |
| `supplied_knowledge` | string | no | Which cognitions this source supplies |
| `schedule` | string | no | Schedule / sync info |
| `pending_confirm` | boolean | no | Whether awaiting FDE confirmation |

**Fields per gap:**

| Field | Type | Nullable | Description |
|-------|------|----------|-------------|
| `key` | string | no | Cognition key that has no source |
| `message` | string | no | Gap explanation text |

---

### 3.7 POST /api/cognitive/entity-types/{entityType}/cognitions

Creates a new cognition (→ DA approval queue).

**Request body:**

```json
{
  "key": "credit_level",
  "label": "信用等级",
  "type": "enum",
  "level": "instance",
  "description": "客户的综合信用评估（A/B/C/D），影响账期审批和授信额度",
  "is_identity_field": false,
  "source_binding_key": "crm_api",
  "identity_map": {
    "source_field": "cust_id",
    "target_field": "customer_id",
    "match_mode": "exact"
  },
  "field_map": {
    "source_field": "cust_credit",
    "mapping_mode": "direct"
  }
}
```

**Validation rules:**
- `is_identity_field` = true only when `type` is `int` or `string`; reject 400 otherwise
- `type` = `asset_set` requires entity already has at least one identity field; reject 400 otherwise
- `key` must be unique within entity type

**Response 201:**

```json
{
  "key": "credit_level",
  "status": "pending_approval",
  "approval_id": "approval-2026-06-11-001"
}
```

---

### 3.8 POST /api/cognitive/entity-types/{entityType}/sources

Adds a new data source binding.

**Request body:**

```json
{
  "key": "征信_api",
  "name": "征信 API",
  "provider_type": "system",
  "identity_map": {
    "source_field": "corp_id",
    "target_field": "customer_id",
    "match_mode": "exact"
  },
  "schedule": {
    "mode": "daily_incremental",
    "cron": "0 2 * * *"
  }
}
```

**Response 201:**

```json
{
  "key": "征信_api",
  "status": "active"
}
```

---

### 3.9 PATCH /api/cognitive/entity-types/{entityType}/cognitions/{key}

Light edit on an existing cognition.

**Request body:**

```json
{
  "description": "Updated description",
  "display_order": 5
}
```

**Response 200:**

```json
{
  "key": "name",
  "description": "Updated description",
  "display_order": 5
}
```

---

## 4. Backend TODO

| # | Item | Endpoint(s) | Priority | Status |
|---|------|-------------|----------|--------|
| B-01 | Implement entity header endpoint | §3.1 | high | open |
| B-02 | Implement cognitions list with full card data | §3.2 | high | open |
| B-03 | Implement relations list | §3.3 | high | open |
| B-04 | Implement logics list | §3.4 | high | open |
| B-05 | Implement actions list | §3.5 | high | open |
| B-06 | Implement source lineage (来历) with identity map + schedule | §3.6 | high | open |
| B-07 | Implement POST cognition (with identity_field / asset_set validation) | §3.7 | medium | open |
| B-08 | Implement POST source binding | §3.8 | medium | open |
| B-09 | Implement PATCH cognition (description + display_order) | §3.9 | low | open |
| B-10 | Confirm `supply_kind` enum: sourced/derived/declared/none/expert/file | §3.2 | high | open |
| B-11 | Confirm `expert_block` sub-structure (quote/author/confirmed_by/version_count) | §3.2 | medium | open |
| B-12 | `ai_usage` field — is this stored per-cognition or derived from ontology metadata? | §3.2 | medium | open |

---

## 5. Web Integration Notes

- Web 前端当前使用 `mocks/entityWorkbench.mock.ts` 作为 fallback，直到 Backend 实现上述接口。
- 接口就绪后，Web 将在 `api/businessMap.api.ts` 中添加对应 fetch 调用，并移除 mock fallback。
- `coverage_percent = -1` 表示类型级认知，前端展示"—"而非百分比。
- `is_gap = true` 的卡片必须带 `suggestion` 字段，说明影响场景。
