# T-001-B — 实体创建与预览 Backend Contract

> **Task ID:** T-001-B-entity-create-preview-contract  
> **Created:** 2026-06-12  
> **Status:** proposed  
> **Consumer:** apps/web-pc — 创建实体页 + 实体工作台预览  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  

---

## 概述

Web 前端需要以下接口支撑"创建实体"流程和"实体工作台预览"页面。分为两大块：

1. **创建实体** — 数据源注册表查询、字段 schema 获取、实体提交
2. **实体预览（工作台）** — 认知分组列表、关联详情、来历图谱

---

## 一、创建实体 所需接口

### 1.1 GET /api/cognitive/data-sources

获取已注册的数据源列表（供用户选择添加到实体）。

**Response 200:**

```json
{
  "sources": [
    {
      "key": "crm_api",
      "name": "CRM API",
      "provider_type": "system · 自动同步",
      "field_count": 42,
      "status": "active"
    },
    {
      "key": "erp_order",
      "name": "ERP 订单库",
      "provider_type": "system · 定时",
      "field_count": 35,
      "status": "active"
    }
  ],
  "total": 5
}
```

| Field | Type | Description |
|-------|------|-------------|
| `key` | string | 数据源唯一标识 |
| `name` | string | 数据源展示名 |
| `provider_type` | string | 类型标签（system/message/file） |
| `field_count` | integer | 可用字段数量 |
| `status` | string | `active` / `inactive` |

---

### 1.2 GET /api/cognitive/data-sources/{sourceKey}/schema

获取某个数据源的字段列表（供用户勾选映射为认知）。

**Response 200:**

```json
{
  "source_key": "crm_api",
  "source_name": "CRM API",
  "provider_type": "system · 自动同步",
  "table_name": "customers",
  "fields": [
    {
      "name": "cust_id",
      "type": "int",
      "full_type": "int",
      "nullable": false,
      "constraints": ["PRIMARY KEY"],
      "source_path": "CRM.customers.cust_id"
    },
    {
      "name": "cust_name",
      "type": "varchar",
      "full_type": "varchar(100)",
      "nullable": false,
      "constraints": ["NOT NULL"],
      "source_path": "CRM.customers.cust_name"
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `fields[].name` | string | 字段名 |
| `fields[].type` | string | 简化类型（int/varchar/decimal/date...） |
| `fields[].full_type` | string | 完整类型含长度 |
| `fields[].nullable` | boolean | 是否可空 |
| `fields[].constraints` | string[] | 约束列表 |
| `fields[].source_path` | string | 完整路径（schema.table.field） |

---

### 1.3 POST /api/cognitive/entity-types

创建实体（提交到 DA 审批队列）。

**Request body:**

```json
{
  "name": "Customer",
  "alias": "客户",
  "domain": "销售",
  "description": "业务客户的完整画像...",
  "identity_field": {
    "source_key": "crm_api",
    "field_name": "cust_id",
    "type": "int",
    "gov_key": "customer_id",
    "gov_alias": "客户ID"
  },
  "source_bindings": [
    {
      "source_key": "crm_api",
      "is_primary": true,
      "identity_map": { "source_field": "cust_id", "match_mode": "exact" },
      "selected_fields": ["cust_id", "cust_name", "region_cd", "monthly_amt"],
      "schedule": { "mode": "scheduled", "interval": "daily" }
    },
    {
      "source_key": "gsxt",
      "is_primary": false,
      "identity_map": { "source_field": "reg_id", "match_mode": "exact" },
      "selected_fields": ["reg_id", "founding_date", "legal_person"],
      "schedule": { "mode": "scheduled", "interval": "quarterly" }
    }
  ],
  "asset_bindings": [
    {
      "media_type": "image",
      "sub_properties": [
        { "name": "front", "label": "正门", "description": "客户办公正门照片" }
      ],
      "schedule": { "mode": "event", "concurrency": 5 }
    }
  ],
  "cognitions": [
    {
      "source_key": "crm_api",
      "source_field": "cust_name",
      "gov_key": "cust_name",
      "gov_alias": "客户名称",
      "description": "客户的法定全称...",
      "ai_usage": "实体身份识别 · 合同主体匹配",
      "type": "varchar",
      "level": "instance",
      "supply_kind": "sourced"
    },
    {
      "source_key": null,
      "source_field": null,
      "gov_key": "credit_level",
      "gov_alias": "信用等级",
      "description": "客户信用评级标准...",
      "ai_usage": "信用评级规则核心输入",
      "type": "enum",
      "level": "type",
      "supply_kind": "expert"
    }
  ]
}
```

**Response 201:**

```json
{
  "entity_type": "Customer",
  "status": "pending_approval",
  "approval_id": "approval-2026-06-12-001"
}
```

---

### 1.4 POST /api/cognitive/entity-types/{entityType}/validate

校验实体定义（不提交，只做验证）。

**Request body:** 同 1.3

**Response 200:**

```json
{
  "valid": true,
  "warnings": [],
  "errors": []
}
```

**Response 200 (有问题时):**

```json
{
  "valid": false,
  "warnings": ["credit_level 无数据源映射，将标记为 gap"],
  "errors": ["identity_field 类型必须为 int 或 string"]
}
```

---

## 二、实体工作台预览 所需接口

### 2.1 GET /api/cognitive/entity-types/{entityType}/cognitions

返回认知列表（**按数据源分组**）。

**Response 200:**

```json
{
  "entity_type": "Customer",
  "groups": [
    {
      "source_key": "crm_api",
      "source_name": "CRM API",
      "source_type": "system · 自动同步",
      "identity_map": "cust_id → customer_id (精确)",
      "cognitions": [
        {
          "key": "name",
          "label": "客户名称",
          "type": "string",
          "level": "instance",
          "level_detail": null,
          "description": "客户的法定全称...",
          "ai_usage": "实体身份识别 · 合同主体匹配 · 客户合并判定",
          "coverage_percent": 100,
          "coverage_text": "覆盖 120/120",
          "supply_kind": "sourced",
          "frequency": "每日增量",
          "is_gap": false,
          "suggestion": null
        }
      ]
    },
    {
      "source_key": "erp_order",
      "source_name": "ERP 订单库",
      "source_type": "system · 定时",
      "identity_map": "order_cust_id → customer_id (精确)",
      "cognitions": [...]
    },
    {
      "source_key": "_asset",
      "source_name": "文件资产",
      "source_type": "asset_set · 按需采集",
      "identity_map": "/{source}/Customer/{customer_id}/{sub_name}",
      "cognitions": [...]
    },
    {
      "source_key": "_derived",
      "source_name": "推导/计算",
      "source_type": "derived",
      "identity_map": null,
      "cognitions": [...]
    },
    {
      "source_key": "_expert",
      "source_name": "专家经验",
      "source_type": "expert · 类型级",
      "identity_map": null,
      "cognitions": [...]
    }
  ],
  "total": 12
}
```

**注意:** 这是对之前 T-001 契约 §3.2 的扩展 — 增加了 `groups` 结构按数据源分组返回。

---

### 2.2 GET /api/cognitive/entity-types/{entityType}/relations

返回关联详情（扩展版）。

**Response 200:**

```json
{
  "entity_type": "Customer",
  "relations": [
    {
      "id": "r1",
      "name": "places",
      "source_entity": "Customer",
      "target_entity": "Order",
      "direction": "outgoing",
      "cardinality": "1:N",
      "description": "客户下达订单",
      "join_key": "Customer.customer_id → Order.customer_id",
      "ai_usage": "订单归属 · 购买行为分析 · 流失预警信号",
      "data_evidence": "CRM API (orders 表) · 外键约束",
      "discovery_mode": "declared",
      "coverage": "95%",
      "coverage_detail": "114/120",
      "frequency": "随订单创建自动建立",
      "pending_review": false,
      "relation_properties": null
    },
    {
      "id": "r5",
      "name": "supplies",
      "source_entity": "Supplier",
      "target_entity": "Customer",
      "direction": "incoming",
      "cardinality": "N:M",
      "description": "(AI 推断) 供应商向客户提供商品或服务",
      "join_key": "推断 — Supplier.product_line ∩ Order.product_id",
      "ai_usage": "供应链分析 · 供应商集中度风险",
      "data_evidence": "Agent 从订单+采购数据中学习到的关联",
      "discovery_mode": "learned",
      "coverage": "72%",
      "coverage_detail": "86/120",
      "frequency": "月度推理更新",
      "pending_review": true,
      "relation_properties": [
        { "key": "unit_price", "type": "decimal" },
        { "key": "lead_time", "type": "int" },
        { "key": "is_primary", "type": "boolean" }
      ]
    }
  ],
  "total": 5
}
```

**新增字段 vs T-001 §3.3:**

| Field | Type | Description |
|-------|------|-------------|
| `description` | string | 关系描述 |
| `join_key` | string | 连接键表达式 |
| `ai_usage` | string | AI 用途 |
| `data_evidence` | string | 数据证据来源 |
| `coverage_detail` | string | 覆盖分子/分母 |
| `frequency` | string | 建立频率 |
| `relation_properties` | array\|null | N:M 关系自有属性 |

---

### 2.3 GET /api/cognitive/entity-types/{entityType}/lineage-graph

返回来历图谱数据（主键 + 数据源卡片 + 连线关系）。

**Response 200:**

```json
{
  "entity_type": "Customer",
  "identity_field": {
    "key": "customer_id",
    "type": "int",
    "label": "主识别键"
  },
  "sources": [
    {
      "key": "crm_api",
      "name": "CRM API",
      "provider_type": "system · 自动同步",
      "is_primary": true,
      "identity_map": {
        "source_field": "cust_id",
        "target_field": "customer_id",
        "match_mode": "exact",
        "label": "定义"
      },
      "supplied_cognitions": ["name", "region", "credit_level"],
      "supplied_count": 3,
      "schedule": "每日增量",
      "last_sync": "2h 前"
    },
    {
      "key": "gsxt",
      "name": "工商数据",
      "provider_type": "system · 按需查询",
      "is_primary": false,
      "identity_map": {
        "source_field": "reg_id",
        "target_field": "customer_id",
        "match_mode": "exact",
        "label": "精确"
      },
      "supplied_cognitions": ["founding_date", "legal_person"],
      "supplied_count": 2,
      "schedule": "季度更新",
      "last_sync": null
    },
    {
      "key": "erp_order",
      "name": "ERP 订单库",
      "provider_type": "system · 定时",
      "is_primary": false,
      "identity_map": {
        "source_field": "order_cust_id",
        "target_field": "customer_id",
        "match_mode": "exact",
        "label": "精确"
      },
      "supplied_cognitions": ["monthly_revenue"],
      "supplied_count": 1,
      "schedule": "每月归档",
      "last_sync": "3d 前"
    },
    {
      "key": "file_asset",
      "name": "文件资产",
      "provider_type": "asset_set · 挂载",
      "is_primary": false,
      "identity_map": {
        "source_field": null,
        "target_field": "customer_id",
        "match_mode": "path",
        "label": "归属",
        "path_pattern": "/{source}/Customer/{customer_id}/{sub_name}"
      },
      "supplied_cognitions": ["documents", "site_photos", "interviews"],
      "supplied_count": 3,
      "schedule": "事件触发（上传即处理）",
      "last_sync": null
    }
  ],
  "gaps": [
    {
      "cognition_key": "credit_level",
      "message": "credit_level 尚无来历 — 需在建模时为该认知配置数据源映射"
    }
  ]
}
```

**用途:** Web 用此数据渲染来历 Tab 的图谱——顶部主键 → SVG 连线 → 底部数据源卡片。

---

## 三、Backend TODO

| # | 接口 | 优先级 | 描述 |
|---|------|--------|------|
| B-01 | `GET /api/cognitive/data-sources` | high | 数据源注册表列表 |
| B-02 | `GET /api/cognitive/data-sources/{key}/schema` | high | 数据源字段 schema |
| B-03 | `POST /api/cognitive/entity-types` | high | 创建实体（提交审批） |
| B-04 | `POST /api/cognitive/entity-types/{type}/validate` | medium | 校验实体定义 |
| B-05 | `GET /api/cognitive/entity-types/{type}/cognitions` (分组版) | high | 认知列表按数据源分组 |
| B-06 | `GET /api/cognitive/entity-types/{type}/relations` (扩展版) | high | 关联详情含 join_key/ai_usage/evidence |
| B-07 | `GET /api/cognitive/entity-types/{type}/lineage-graph` | high | 来历图谱数据 |

---

## 四、与已有接口的关系

- `GET /api/cognitive/objects/{entityType}` — 继续用于实体 header 基本信息
- `GET /api/cognitive/entity-types/{type}/source-coverage` — 继续用于覆盖率
- `GET /api/cognitive/model/{type}/bindings` — 被 §2.3 lineage-graph 取代（更完整）
- T-001 §3.2 cognitions — 被 §2.1 分组版取代
- T-001 §3.3 relations — 被 §2.2 扩展版取代
