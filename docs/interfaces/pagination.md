# 分页接口规范

> 版本：v1.0  
> 状态：active  
> 适用范围：所有返回列表数据的接口，无一例外。

---

## 核心原则

1. **禁止一次性返回全量数据**。任何列表接口都必须分页，哪怕当前数据量很小。
2. **分页参数统一命名**，不允许各接口自定义（不用 `offset`/`limit`/`cursor` 混用）。
3. **响应结构统一**，`data` + `pagination` 两个顶级字段。
4. `page_size` 只允许枚举值：`10 / 20 / 50`，默认 `20`。
5. 后端必须在 `pagination.total` 返回总条数，前端用于渲染分页控件。

---

## 请求参数

所有列表接口统一接受以下查询参数：

| 参数 | 类型 | 必填 | 默认值 | 说明 |
|---|---|---|---|---|
| `page` | integer | 否 | `1` | 当前页码，从 1 开始 |
| `page_size` | integer | 否 | `20` | 每页条数，枚举：`10 / 20 / 50` |
| `sort_by` | string | 否 | 各接口自定义 | 排序字段名 |
| `sort_order` | string | 否 | `desc` | `asc` 或 `desc` |

过滤参数各接口自定义，但命名规范见下方各接口说明。

**示例请求：**

```http
GET /api/cognitive/entity-types?page=2&page_size=20&sort_by=updated_at&sort_order=desc&domain=督办管理
```

---

## 响应结构

```json
{
  "data": [
    { ... },
    { ... }
  ],
  "pagination": {
    "page": 2,
    "page_size": 20,
    "total": 10432,
    "total_pages": 522,
    "has_next": true,
    "has_prev": true
  }
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `data` | array | 当前页数据列表 |
| `pagination.page` | integer | 当前页码 |
| `pagination.page_size` | integer | 本次实际每页条数 |
| `pagination.total` | integer | 总条数（用于分页控件） |
| `pagination.total_pages` | integer | 总页数 = ceil(total / page_size) |
| `pagination.has_next` | boolean | 是否有下一页 |
| `pagination.has_prev` | boolean | 是否有上一页 |

---

## 前端分页组件规范

所有列表页底部统一渲染分页控件，结构如下：

```
[ 共 10,432 条 ]   [ 10条/页 ▾ ]   [ < ]  1  2  3  ...  52  [ > ]   跳至 [__] 页
```

**行为规范：**

- 总条数始终显示，不能省略。
- 页码最多显示 7 个，超出用 `...` 省略，始终显示首页、末页、当前页前后各 1 页。
- `page_size` 下拉固定选项：10 / 20 / 50，切换后回到第 1 页。
- 跳转输入框：输入页码后回车跳转，超出范围自动修正到有效范围。
- 加载中状态：列表区域显示 skeleton，分页控件禁用。
- 空结果：显示空态，不显示分页控件。

---

## 涉及分页的所有接口

### 认知世界 · 业务版图

| 接口 | 默认排序 | 主要过滤参数 |
|---|---|---|
| `GET /api/cognitive/entity-types` | `updated_at desc` | `domain`, `lifecycle_state`, `capability_status` |
| `GET /api/cognitive/entity-types/{id}/instances` | `updated_at desc` | `business_state`, `keyword` |
| `GET /api/cognitive/relations` | `updated_at desc` | `domain`, `source_entity`, `target_entity` |
| `GET /api/cognitive/logics` | `updated_at desc` | `domain`, `logic_type`, `lifecycle_state` |
| `GET /api/cognitive/actions` | `updated_at desc` | `domain`, `trigger_event` |
| `GET /api/cognitive/terms` | `label asc` | `domain`, `keyword` |
| `GET /api/cognitive/capabilities` | `updated_at desc` | `domain`, `status` |

### 认知世界 · 实例 / 场景 / 溯源

| 接口 | 默认排序 | 主要过滤参数 |
|---|---|---|
| `GET /api/cognitive/instances` | `updated_at desc` | `entity_type`, `business_state`, `keyword` |
| `GET /api/cognitive/scenarios` | `updated_at desc` | `domain`, `status` |
| `GET /api/cognitive/lineage` | `created_at desc` | `entity_type`, `source`, `date_range` |

### 数字世界 · 数据供给

| 接口 | 默认排序 | 主要过滤参数 |
|---|---|---|
| `GET /api/data/sources` | `updated_at desc` | `type`, `status` |
| `GET /api/data/pipelines` | `updated_at desc` | `source_id`, `status` |
| `GET /api/data/instances` | `created_at desc` | `source_id`, `entity_type`, `date_range` |
| `GET /api/data/field-mappings` | `updated_at desc` | `source_id`, `entity_type` |

### 数字世界 · 推理中心

| 接口 | 默认排序 | 主要过滤参数 |
|---|---|---|
| `GET /api/inference/runs` | `started_at desc` | `capability_id`, `status`, `date_range` |
| `GET /api/inference/runs/{id}/traces` | `step_order asc` | `node_type`, `status` |
| `GET /api/inference/capabilities` | `updated_at desc` | `domain`, `status` |

### AI 工作台

| 接口 | 默认排序 | 主要过滤参数 |
|---|---|---|
| `GET /api/ai-workbench/sessions` | `updated_at desc` | `mode`, `status` |
| `GET /api/ai-workbench/sessions/{id}/cards` | `created_at asc` | `card_type`, `status` |
| `GET /api/ai-workbench/proposals` | `created_at desc` | `status`, `target_type` |

### 认知交付室

| 接口 | 默认排序 | 主要过滤参数 |
|---|---|---|
| `GET /api/cognitive-delivery/cases` | `updated_at desc` | `status`, `stage` |
| `GET /api/cognitive-delivery/cases/{id}/messages` | `created_at asc` | `role` |
| `GET /api/cognitive-delivery/cases/{id}/materials` | `created_at desc` | `status` |

### 孪生推演

| 接口 | 默认排序 | 主要过滤参数 |
|---|---|---|
| `GET /api/twin-simulation/sessions` | `created_at desc` | `ontology_id`, `status` |
| `GET /api/twin-simulation/sessions/{id}/events` | `event_index asc` | `status`, `node_id` |
| `GET /api/twin-simulation/sessions/{id}/scenarios` | `created_at asc` | — |

### 实体工作台

| 接口 | 默认排序 | 主要过滤参数 |
|---|---|---|
| `GET /api/entity-workbench/{id}/properties` | `order asc` | `supply`, `lifecycle_state` |
| `GET /api/entity-workbench/{id}/relations` | `updated_at desc` | `direction`, `target_type` |
| `GET /api/entity-workbench/{id}/sources` | `updated_at desc` | `status` |

---

## 错误响应

分页参数非法时返回 400：

```json
{
  "error": {
    "code": "INVALID_PAGINATION",
    "message": "page_size must be one of: 10, 20, 50",
    "field": "page_size"
  }
}
```

---

## Red Lines

1. 任何列表接口不得省略 `pagination` 对象。
2. `total` 必须是准确值，不允许返回估算值（除非接口文档明确标注 `approximate: true`）。
3. `page_size` 不允许接受任意整数，只接受 10 / 20 / 50。
4. 前端不允许在内存里做客户端分页（即一次取全量再前端切页）。
5. 空结果时 `data: []`，`total: 0`，不返回 null 或 404。
