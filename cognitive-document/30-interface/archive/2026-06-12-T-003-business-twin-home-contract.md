# T-003 — 业务孪生首页 Backend Contract

> **Task ID:** T-003-business-twin-home  
> **Created:** 2026-06-12  
> **Status:** proposed  
> **Consumer:** apps/web-pc — CognitiveHomeView (业务孪生首页)  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  

---

## 概述

业务孪生首页需要渲染：
1. 业务场景筛选条（chips）
2. 知识图谱画板（ontology nodes + edges + source nodes）
3. 节点摘要卡片（点击节点弹出详情）
4. 顶部统计 metrics（正常/有缺口/待配置）

现有 `GET /api/cognitive/home-twin` 已提供大部分数据，但需要**扩展**以下字段和**新增**一个端点。

---

## 一、扩展现有 `GET /api/cognitive/home-twin`

### 1.1 nodes[] 补充 `domain` 字段

当前 `nodes[]` 缺少 `domain` 字段，前端需要按域着色和分组。

**期望:**

```json
{
  "id": "Customer",
  "label": "Customer",
  "domain": "销售",
  "semantic_role": "core",
  "instance_count": 120,
  "source_count": 3,
  "property_count": 12,
  "relation_count": 5,
  "quality": "healthy"
}
```

| Field | Type | Description |
|-------|------|-------------|
| `domain` | string | 实体所属认知域（从 entity-type 定义读取，无则返回 `"_unspecified"`） |

**quality 字段统一:** 当前 quality 有时返回 `{verified, unverified, rejected}` 对象，前端更希望统一为字符串枚举。建议：

- 如果 quality 已是 string (`"healthy"` / `"degraded"` / `"missing"` / `"structure_defined"`) → 直接返回
- 如果是 object → 后端按规则推导为 string：
  - 全部 verified → `"healthy"`
  - 有 unverified > 0 → `"degraded"`
  - 有 rejected > 0 → `"missing"`

### 1.2 edges[] 补充 `label` 和 `quality`

当前 edges 为空数组。当有关系数据时，前端需要：

```json
{
  "source": "Customer",
  "target": "Order",
  "label": "places",
  "relation_type": "declared",
  "quality": "healthy"
}
```

| Field | Type | Description |
|-------|------|-------------|
| `label` | string | 关系名称（如 places, contains, owns） |
| `quality` | string | 关系健康状态：`"healthy"` / `"gap"` / `"missing"` |

前端用 quality 区分连线样式：healthy=实线, gap=虚线+黄色

### 1.3 sources[] 补充 `health` 和结构调整

当前 sources 结构：

```json
{ "id": "...", "name": "...", "covered_entity_types": [...], "entity_types": 2, "instances": 0 }
```

**期望增加：**

```json
{
  "id": "crm_api",
  "name": "CRM API",
  "provider_type": "system · 自动同步",
  "health": "healthy",
  "covered_entity_types": ["Customer", "Order"],
  "primary_feed": "Customer"
}
```

| Field | Type | Description |
|-------|------|-------------|
| `provider_type` | string | 数据源类型标签 |
| `health` | string | `"healthy"` / `"degraded"` / `"gap"` / `"disconnected"` |
| `primary_feed` | string\|null | 该数据源主要供给的实体（图谱连线目标），无则 null |

### 1.4 scenarios[] 结构

当前返回空数组。当有场景数据时：

```json
{
  "id": "sales_growth",
  "name": "销售增长",
  "entity_types": ["Customer", "Order", "SalesOpportunity"],
  "status": "active"
}
```

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | 场景标识 |
| `name` | string | 场景展示名 |
| `entity_types` | string[] | 该场景涉及的实体类型列表 |
| `status` | string | `"active"` / `"draft"` |

前端用场景筛选 → 只显示该场景 entity_types 涉及的节点和连线。

---

## 二、新增 `GET /api/cognitive/entity-types/{entityType}/summary`

点击图谱节点时弹出摘要卡片，需要轻量接口返回该实体的核心统计。

**Response 200:**

```json
{
  "entity_type": "Order",
  "display_name": "订单",
  "domain": "交易域",
  "health": "degraded",
  "counts": {
    "cognitions": 8,
    "logics": 2,
    "actions": 1,
    "relations": 3,
    "instances": 1200
  },
  "top_relations": [
    { "direction": "incoming", "target_entity": "Customer", "name": "places" },
    { "direction": "outgoing", "target_entity": "Product", "name": "contains" },
    { "direction": "outgoing", "target_entity": "Account", "name": "bills_to" }
  ],
  "gaps": [
    { "type": "source_missing", "message": "stock_status 无数据源映射" }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `entity_type` | string | 实体类型 key |
| `display_name` | string | 展示名（alias） |
| `domain` | string | 所属域 |
| `health` | string | 健康状态枚举 |
| `counts.cognitions` | int | 认知属性数 |
| `counts.logics` | int | 事理/判断规则数 |
| `counts.actions` | int | 行动数 |
| `counts.relations` | int | 关系数 |
| `counts.instances` | int | 实例数 |
| `top_relations` | array | 前 N 条关系（用于卡片预览，最多 5 条） |
| `top_relations[].direction` | string | `"incoming"` / `"outgoing"` |
| `top_relations[].target_entity` | string | 对端实体 |
| `top_relations[].name` | string | 关系名 |
| `gaps` | array | 当前缺口列表（可选，为空则 `[]`） |

**注意:** 这是轻量端点，不要返回完整的 cognitions/relations 详情 — 那些用 B-05/B-06。

---

## 三、Backend TODO

| # | 接口 | 优先级 | 描述 |
|---|------|--------|------|
| C-01 | `GET /api/cognitive/home-twin` (扩展) | high | nodes 补 domain + quality 统一为 string；edges 补 label + quality；sources 补 health + provider_type + primary_feed |
| C-02 | `GET /api/cognitive/entity-types/{type}/summary` | medium | 节点摘要卡片（counts + top_relations + gaps） |

---

## 四、与已有接口的关系

- `GET /api/cognitive/home-twin` — 在现有响应体上扩展，不破坏已有字段
- `GET /api/cognitive/objects/{entityType}` — summary 端点是其轻量版，不含完整 properties/logic/instance_preview
- `GET /api/cognitive/entity-types/{type}/cognitions` — summary 只返回 count，不返回列表
- `GET /api/cognitive/entity-types/{type}/relations` — summary 只返回 top N 预览

---

## 五、前端消费方式

前端页面结构：

```
┌─────────────────────────────────────────────────┐
│ Header: 标题 + 搜索框 + 3 metrics             │
├─────────────────────────────────────────────────┤
│ Scenario chips: [全部] [销售增长] [订单履约]... │
├─────────────────────────────────────────────────┤
│ Graph Board:                                     │
│   ┌ Ontology nodes (circles, draggable) ──────┐ │
│   │  ○ Customer   ○ Order   ○ Product         │ │
│   │       edges (SVG paths with labels)        │ │
│   ├────────────── divider ────────────────────┤ │
│   │  Source nodes (pills at bottom)            │ │
│   │  ◎ CRM API   ◎ ERP   ◎ File   ◎ Gap     │ │
│   └───────────────────────────────────────────┘ │
│                     [Node Card] ←── 点击节点弹出 │
└─────────────────────────────────────────────────┘
```

- metrics 从 `nodes[].quality` 统计得出（正常 = healthy, 有缺口 = degraded, 待配置 = missing/structure_defined）
- 场景筛选：选中某场景 → 只渲染该场景 `entity_types[]` 中的节点
- 点击节点 → 调用 `/summary` → 渲染 node-card
- Source nodes 从 `sources[]` 渲染，连线通过 `primary_feed` 确定目标

---

## 补充: sources[] 数据不完整

**当前问题:** `GET /api/cognitive/home-twin` 返回的 `sources[]` 只有 1 条抽象的 `本体实例库`，但系统中已注册 5 个真实数据源（督查编码系统、组织人事系统、公文流转系统、AI 审核服务、附件存储 NAS）。

**期望:** `sources[]` 应该返回所有已注册且有 binding 的数据源，每条包含：

```json
{
  "id": "ds-ducha-01",
  "name": "督查编码系统",
  "kind": "db",
  "status": "ok",
  "primary_feed": ["SpecialItem", "Task", "Feedback"]
}
```

这样前端供给层才能渲染出多个数据源节点及其到本体节点的连线。
