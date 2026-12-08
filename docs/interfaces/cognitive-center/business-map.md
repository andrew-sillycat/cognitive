# Business Map — 业务版图总览

> Base path: `/api/cognitive/business-map/`
> 实现状态: implemented

---

## GET /api/cognitive/business-map/summary

统计卡片 + 域分布 + 关注项。

**Response 200:**

```json
{
  "cards": [
    { "key": "entities", "label": "实体", "value": 27, "coverage": "74%", "gap_label": "7 缺口", "severity": "warning" },
    { "key": "relations", "label": "关系", "value": 41 },
    { "key": "logic", "label": "事理", "value": 8, "coverage": "25%", "gap_label": "6 待结晶", "severity": "danger" },
    { "key": "actions", "label": "行动", "value": 3, "coverage": "67%", "gap_label": "1 未实现", "severity": "danger" }
  ],
  "domains": [
    { "name": "business_operation", "entity_count": 12 }
  ],
  "attention": [
    { "severity": "danger", "label": "Product — 实体未接入任何数据源" }
  ]
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `cards[].severity` | string | `normal` / `warning` / `danger` |
| `attention[].severity` | string | `warning` / `danger` |

关系卡只返回定义数量。关系是否“覆盖”必须由实例、发现规则与证据校验共同证明；当前没有这套验证口径，因此不返回 `coverage`、`gap_label` 或 `severity`。

---

## GET /api/cognitive/business-map/entities

实体类型列表。

**Query:**

| 参数 | 类型 | 说明 |
|------|------|------|
| `keyword` | string | 名称/别名模糊搜索 |
| `domain` | string | 认知域筛选，`all` 或为空返回全部 |
| `status` | string | `all` / `gap` / `pending` |

**Response 200:**

```json
{
  "items": [
    {
      "name": "Customer",
      "alias": "客户",
      "domain": "business_operation",
      "property_count": 12,
      "relation_count": 5,
      "coverage": "92%",
      "status": "healthy",
      "source_summary": "crm_customer_api"
    }
  ],
  "total": 27
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `status` | string | `healthy` / `gap` / `missing` / `pending_review` / `structure_defined` |

---

## GET /api/cognitive/business-map/relations

关系定义列表。

**Query:**

| 参数 | 类型 | 说明 |
|------|------|------|
| `keyword` | string | 名称模糊搜索 |
| `mode` | string | `all` / `declared` / `learned` |

**Response 200:**

```json
{
  "items": [
    {
      "name": "分析主张解释观察主体",
      "source": "分析主张",
      "target": "经济观察主体",
      "cardinality": "many_to_many",
      "discovery_mode": "declared",
      "discovery_mode_label": "显式声明"
    }
  ],
  "total": 15
}
```

`discovery_mode` 是稳定枚举，供筛选和程序判断；`discovery_mode_label` 是后端提供的中文显示名。关系定义列表不返回无验证口径的覆盖率。

---

## GET /api/cognitive/business-map/logics

事理定义列表。

**Query:**

| 参数 | 类型 | 说明 |
|------|------|------|
| `keyword` | string | 名称/意图模糊搜索 |
| `resolution` | string | `all` / `reasoning` / `deterministic` / `hybrid` |
| `supply` | string | `all` / `declared` / `expert` / `learned` / `regulatory` |

**Response 200:**

```json
{
  "items": [
    {
      "name": "收入确认时点判定",
      "applies_to": ["Contract"],
      "resolution": "deterministic",
      "supply": "declared"
    }
  ],
  "total": 8
}
```

---

## GET /api/cognitive/business-map/actions

行动定义列表。

**Query:**

| 参数 | 类型 | 说明 |
|------|------|------|
| `keyword` | string | 名称模糊搜索 |
| `status` | string | `all` / `bound` / `missing` |

**Response 200:**

```json
{
  "items": [
    {
      "name": "发送催款通知",
      "target_entity": "Order",
      "skill": "notify_overdue",
      "status": "bound"
    }
  ],
  "total": 3
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `status` | string | `bound`（有 skill 绑定） / `missing`（未绑定） |
