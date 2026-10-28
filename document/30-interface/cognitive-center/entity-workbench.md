# Entity Workbench — 实体工作台

> Status: compatibility projection
> Superseded by: `projections.md`; owning contexts are `ontology-model.md`, `entity-registry.md`, `source-binding.md`, and `intent-understanding.md`
> Base path: `/api/cognitive/entity-types/{entityType}`
> 实现状态: implemented
> Contract 来源: `30-interface/archive/2026-06-11-T-001-entity-workbench-backend-contract.md`
>
> Governance: 本文件描述旧 Entity Workbench 聚合视图。新增字段必须先归属到领域上下文 contract，再由 projection 聚合暴露。

---

## 概述

Entity Workbench 是单个 EntityType 的完整孪生画像，前端路由 `/cognitive/map/entity/:entityType`。
提供实体头部、认知卡片、关系、事理、行动、来历六个只读聚合 + 三个写入端点。

---

## GET /api/cognitive/entity-types/{entityType}

实体头部概览。

**Path:** `entityType` — 实体类型标识（如 `Customer`）

**Response 200:**

```json
{
  "entity_type": "Customer",
  "display_name": "Customer",
  "alias": "客户",
  "domain": "销售",
  "description": "业务客户的完整画像",
  "health_percent": 92,
  "health_status": "healthy",
  "cognition_count": 12,
  "relation_count": 5,
  "instance_count": 120,
  "sources_summary": "CRM · 工商",
  "identity_fields": ["customer_id"]
}
```

**字段:**

| 字段 | 类型 | 说明 |
|------|------|------|
| `entity_type` | string | 技术名 |
| `display_name` | string | 显示名（= alias 或 entity_type） |
| `alias` | string | 中文别名 |
| `domain` | string | cognitive_domain |
| `description` | string | 业务描述 |
| `health_percent` | int | 健康度 0-100（sourced 属性被 binding 覆盖比） |
| `health_status` | string | `healthy` / `degraded` / `missing` |
| `cognition_count` | int | 认知数 |
| `relation_count` | int | 关系数 |
| `instance_count` | int | 实例数（OAG 计数，上限 100） |
| `sources_summary` | string | 数据源名称摘要 |
| `identity_fields` | string[] | 主键字段列表 |

---

## GET /api/cognitive/entity-types/{entityType}/cognitions

认知卡片列表（知识卡片三栏布局数据源）。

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
      "description": "客户的法定全称",
      "ai_usage": "实体身份识别 · 合同主体匹配",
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
    }
  ],
  "total": 12
}
```

**认知卡片字段:**

| 字段 | 类型 | Nullable | 说明 |
|------|------|----------|------|
| `key` | string | no | 属性标识 |
| `label` | string | no | 中文显示标签 |
| `type` | string | no | 数据类型: string/int/float/enum/bool/date/asset_set |
| `level` | string | no | `instance` 或 `type` |
| `level_detail` | string | yes | 扩展级别信息 |
| `description` | string | no | 业务描述 |
| `ai_usage` | string | no | AI 用途说明 |
| `coverage_percent` | int | no | 0-100 实例级; -1 类型级(不适用) |
| `coverage_text` | string | no | 显示文本 |
| `source` | string | no | 来源摘要 |
| `supply_kind` | string | no | `sourced`/`derived`/`declared`/`none`/`expert`/`file` |
| `frequency` | string | yes | 同步频率或时间戳 |
| `is_identity_field` | bool | no | 是否主键 |
| `is_gap` | bool | no | 是否缺口 |
| `suggestion` | string | yes | 缺口建议; 非缺口为 null |
| `file_link` | string | yes | asset_set 子属性摘要 |
| `expert_block` | object | yes | 专家知识块 |
| `expert_block.quote` | string | — | 专家原话 |
| `expert_block.author` | string | — | 专家身份 |
| `expert_block.confirmed_by` | string | — | FDE 确认信息 |
| `expert_block.version_count` | int | — | 版本数 |

---

## GET /api/cognitive/entity-types/{entityType}/relations

关系列表。

**Response 200:**

```json
{
  "entity_type": "Customer",
  "relations": [
    {
      "id": "r1",
      "direction": "outgoing",
      "name": "客户下单",
      "source_entity": "Customer",
      "target_entity": "Order",
      "cardinality": "1:N",
      "discovery_mode": "declared",
      "discovery_mode_label": "显式声明",
      "pending_review": false
    }
  ],
  "total": 5
}
```

**字段:**

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string | 唯一标识 |
| `direction` | string | `outgoing` 或 `incoming`（相对当前实体） |
| `name` | string | 关系名称 |
| `source_entity` | string | 源实体 |
| `target_entity` | string | 目标实体 |
| `cardinality` | string | `1:1`/`1:N`/`N:1`/`N:M` |
| `discovery_mode` | string | `declared` 或 `learned` |
| `discovery_mode_label` | string | 后端提供的中文显示名 |
| `pending_review` | bool | 是否待 FDE 审核 |

关系卡不提供覆盖率。没有关系实例、发现规则执行结果和证据校验时，不能从 RelationDef 是否存在推导覆盖率。

---

## GET /api/cognitive/entity-types/{entityType}/logics

事理/判断列表。

**Response 200:**

```json
{
  "entity_type": "Customer",
  "logics": [
    {
      "id": "l1",
      "intent": "客户信用评级",
      "description": "当客户综合风险信号超过阈值时，自动调低信用等级",
      "resolution": "reasoning",
      "supply": "expert",
      "related_action": "自动信用降级"
    }
  ],
  "total": 3
}
```

**字段:**

| 字段 | 类型 | Nullable | 说明 |
|------|------|----------|------|
| `id` | string | no | 唯一标识 |
| `intent` | string | no | 判断意图 |
| `description` | string | no | 自然语言描述 |
| `resolution` | string | no | `reasoning`/`deterministic`/`hybrid` |
| `supply` | string | no | `declared`/`expert`/`learned`/`regulatory` |
| `related_action` | string | yes | 关联行动名; 无则 null |

---

## GET /api/cognitive/entity-types/{entityType}/actions

行动列表。

**Response 200:**

```json
{
  "entity_type": "Customer",
  "actions": [
    {
      "id": "a1",
      "name": "自动信用降级",
      "description": "当信用评级规则触发\"高风险\"时自动下调一级",
      "skill": "credit_downgrade",
      "status": "bound",
      "trigger_source": "客户信用评级"
    }
  ],
  "total": 2
}
```

**字段:**

| 字段 | 类型 | Nullable | 说明 |
|------|------|----------|------|
| `id` | string | no | 唯一标识 |
| `name` | string | no | 行动名 |
| `description` | string | no | 行动描述 |
| `skill` | string | no | 绑定 Skill 标识 |
| `status` | string | no | `bound` 或 `unbound` |
| `trigger_source` | string | yes | 触发此行动的事理名; 无则 null |

---

## GET /api/cognitive/entity-types/{entityType}/sources

来历图谱（数据源卡片 + 缺口）。

**Response 200:**

```json
{
  "entity_type": "Customer",
  "sources": [
    {
      "key": "crm_api",
      "name": "CRM API",
      "identity_map": "cust_id → customer_id（精确）",
      "supplied_knowledge": "name, region — 覆盖 2/12",
      "schedule": "每日增量",
      "pending_confirm": false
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

**source 字段:**

| 字段 | 类型 | 说明 |
|------|------|------|
| `key` | string | 数据源标识 |
| `name` | string | 显示名 |
| `identity_map` | string | 身份映射描述 |
| `supplied_knowledge` | string | 供给认知摘要 |
| `schedule` | string | 调度信息 |
| `pending_confirm` | bool | 是否待 FDE 确认 |

**gap 字段:**

| 字段 | 类型 | 说明 |
|------|------|------|
| `key` | string | 无来源的认知 key |
| `message` | string | 缺口说明 |

---

## POST /api/cognitive/entity-types/{entityType}/cognitions

创建新认知（进入 DA 审批队列）。

**Request:**

```json
{
  "key": "credit_level",
  "label": "信用等级",
  "type": "enum",
  "level": "instance",
  "description": "客户的综合信用评估",
  "is_identity_field": false,
  "source_binding_key": "crm_api",
  "identity_map": { "source_field": "cust_id", "target_field": "customer_id", "match_mode": "exact" },
  "field_map": { "source_field": "cust_credit", "mapping_mode": "direct" }
}
```

**校验规则:**
- `is_identity_field=true` 时 `type` 必须为 `int` 或 `string`（否则 400）
- `type=asset_set` 时实体必须已有 identity_field（否则 400）
- `key` 在该实体内唯一

**Response 201:**

```json
{
  "key": "credit_level",
  "status": "pending_approval",
  "approval_id": "approval-2026-06-11-001"
}
```

---

## POST /api/cognitive/entity-types/{entityType}/sources

添加数据源绑定。

**Request:**

```json
{
  "key": "征信_api",
  "name": "征信 API",
  "identity_map": { "source_field": "corp_id", "target_field": "customer_id", "match_mode": "exact" },
  "schedule": { "mode": "daily_incremental", "cron": "0 2 * * *" }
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

## PATCH /api/cognitive/entity-types/{entityType}/cognitions/{key}

轻量编辑已有认知。

**Request:**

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

## 枚举值汇总

| 字段 | 值域 | 说明 |
|------|------|------|
| `health_status` | `healthy` / `degraded` / `missing` | ≥80% / >0% / 0% sourced 覆盖 |
| `supply_kind` | `sourced`/`derived`/`declared`/`none`/`expert`/`file` | 来历轴 |
| `level` | `instance` / `type` | 实例级 / 类型级 |
| `direction` | `outgoing` / `incoming` | 关系方向（相对当前实体） |
| `discovery_mode` | `declared` / `learned` | 关系发现模式 |
| `resolution` | `reasoning` / `deterministic` / `hybrid` | 事理裁决方式 |
| `status` (action) | `bound` / `unbound` | 是否已绑定 Skill |

---

## 实现说明

- **数据源:** L0 本体模型（SnapshotProvider） + L1 OAG 实例计数 + BindingStore 覆盖
- **健康度公式:** `covered_sourced / total_sourced × 100`，无 sourced 属性则 100%
- **coverage_percent = -1:** 表示类型级认知，前端显示 "—" 而非百分比
- **Phase 1:** overlay/proposal store 使用内存实现，重启丢失；后续升级 MySQL
