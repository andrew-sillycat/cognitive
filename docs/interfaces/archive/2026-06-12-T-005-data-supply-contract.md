# T-005 — 数据供给页面 Backend Contract

> **Task ID:** T-005-data-supply  
> **Created:** 2026-06-12  
> **Status:** proposed  
> **Consumer:** apps/web-pc — 数据供给页面 (MetadataBaseView / DataSupplyView)  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  

---

## 概述

数据供给页面管理所有已注册数据源：查看状态、浏览 Schema、映射字段、管理权限、注册新数据源。

---

## 一、GET /api/cognitive/datasources/summary

顶部统计栏数据。

**Response 200:**

```json
{
  "total": 6,
  "healthy": 4,
  "error": 1,
  "pending": 1,
  "total_fields": 115,
  "mapped_fields": 30,
  "mapped_percent": 26
}
```

| Field | Type | Description |
|-------|------|-------------|
| `total` | int | 数据源总数 |
| `healthy` | int | 状态正常的数据源数 |
| `error` | int | 连接异常的数据源数 |
| `pending` | int | 待接入的数据源数 |
| `total_fields` | int | 所有数据源字段总数 |
| `mapped_fields` | int | 已映射到认知的字段数 |
| `mapped_percent` | int | 映射百分比 (0-100) |

---

## 二、GET /api/cognitive/datasources

数据源列表（卡片渲染用）。

### Query Parameters

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `category` | string | `all` | 筛选类别：`all` / `db` / `api` / `mq` / `file` |

**Response 200:**

```json
{
  "sources": [
    {
      "id": "s1",
      "name": "ERP 订单库",
      "category": "db",
      "type": "MySQL",
      "level": "readwrite",
      "status": "ok",
      "object_count": 3,
      "field_count": 26,
      "mapped_count": 12,
      "host": "erp.internal:3306",
      "database": "erp_prod",
      "last_refreshed": "2h 前"
    }
  ],
  "total": 6,
  "category_counts": {
    "db": 2,
    "api": 2,
    "mq": 1,
    "file": 1
  }
}
```

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | 数据源唯一标识 |
| `name` | string | 展示名 |
| `category` | string | 类别：`db` / `api` / `mq` / `file` |
| `type` | string | 具体类型：MySQL / PgSQL / REST / Kafka / S3 等 |
| `level` | string | 访问级别：`readwrite` / `read` / `schema` |
| `status` | string | 状态：`ok` / `err` / `pending` |
| `object_count` | int | 表/端点/topic/文件数 |
| `field_count` | int | 总字段数 |
| `mapped_count` | int | 已映射字段数 |
| `host` | string | 连接地址 |
| `database` | string\|null | 数据库名（db 类型有值） |
| `last_refreshed` | string\|null | 最后刷新时间（友好格式） |

---

## 三、GET /api/cognitive/datasources/{id}/detail

数据源详情：表/端点/topic 列表 + 字段（含映射状态）。

**Response 200 (db 类型):**

```json
{
  "id": "s1",
  "name": "ERP 订单库",
  "category": "db",
  "type": "MySQL",
  "level": "readwrite",
  "status": "ok",
  "host": "erp.internal:3306",
  "database": "erp_prod",
  "last_refreshed": "2h 前",
  "objects": [
    {
      "name": "orders",
      "fields": [
        { "name": "customer_id", "type": "varchar(32)", "mapped_to": "Customer.identity" },
        { "name": "order_no", "type": "varchar(64)", "mapped_to": "Order.order_no" },
        { "name": "amount", "type": "decimal(12,2)", "mapped_to": "Order.amount" },
        { "name": "created_at", "type": "datetime", "mapped_to": null }
      ]
    },
    {
      "name": "order_items",
      "fields": [
        { "name": "item_id", "type": "varchar(32)", "mapped_to": "OrderItem.item_id" },
        { "name": "sku", "type": "varchar(32)", "mapped_to": null }
      ]
    }
  ]
}
```

**Response 200 (api 类型):**

```json
{
  "id": "s2",
  "name": "CRM 系统",
  "category": "api",
  "type": "REST",
  "level": "read",
  "status": "ok",
  "host": "api.crm.corp.com",
  "last_refreshed": "6h 前",
  "objects": [
    {
      "name": "GET /customers",
      "extract_path": "$.data.items[*]",
      "fields": [
        { "name": "$.id", "type": "string", "mapped_to": "Customer.identity" },
        { "name": "$.name", "type": "string", "mapped_to": "Customer.name" },
        { "name": "$.region", "type": "string", "mapped_to": "Customer.region" },
        { "name": "$.industry", "type": "string", "mapped_to": null }
      ]
    }
  ]
}
```

**Response 200 (mq 类型):**

```json
{
  "id": "s4",
  "name": "订单事件流",
  "category": "mq",
  "type": "Kafka",
  "level": "read",
  "status": "ok",
  "host": "kafka.internal:9092",
  "last_refreshed": "实时",
  "topics": [
    {
      "name": "order-events",
      "schema_format": "Avro",
      "fields": [
        { "name": "order_id", "type": "string", "mapped_to": "Order.order_no" },
        { "name": "event_type", "type": "enum", "mapped_to": null },
        { "name": "amount", "type": "double", "mapped_to": "Order.amount" }
      ],
      "consumer_groups": [
        { "name": "order-processor", "status": "ok", "lag": 0 },
        { "name": "analytics-sink", "status": "lag", "lag": 120 }
      ]
    }
  ]
}
```

**Response 200 (file 类型):**

```json
{
  "id": "s5",
  "name": "供应商数据湖",
  "category": "file",
  "type": "S3",
  "level": "read",
  "status": "ok",
  "host": "s3://data-lake/suppliers/",
  "last_refreshed": "1天前",
  "directory": {
    "format": "CSV",
    "encoding": "UTF-8",
    "delimiter": ",",
    "strategy": "按文件修改时间 · 每日扫描",
    "tree": "suppliers/\n  ├─ 2026-06-01.csv (128KB · 已解析)\n  ├─ 2026-06-10.csv (135KB · 已解析)\n  └─ 2026-06-11.csv (130KB · 待解析)"
  },
  "objects": [
    {
      "name": "suppliers/*.csv",
      "fields": [
        { "name": "supplier_id", "type": "string", "mapped_to": "Supplier.identity" },
        { "name": "supplier_name", "type": "string", "mapped_to": "Supplier.name" },
        { "name": "contact_phone", "type": "string", "mapped_to": null }
      ]
    }
  ]
}
```

---

## 四、GET /api/cognitive/datasources/{id}/permissions

数据源权限列表。

**Response 200:**

```json
{
  "source_id": "s1",
  "source_name": "ERP 订单库",
  "current_level": "readwrite",
  "permissions": [
    { "role": "DataArchitect", "level": "读写", "granted_by": "系统默认", "expires": "永久" },
    { "role": "FDE-张三", "level": "读取", "granted_by": "李总", "expires": "2027-01" },
    { "role": "Agent:订单处理", "level": "读写(审批中)", "granted_by": "—", "expires": "—" }
  ]
}
```

---

## 五、POST /api/cognitive/datasources

注册新数据源。

**Request body:**

```json
{
  "name": "ERP 订单库",
  "category": "db",
  "type": "mysql",
  "connection": {
    "host": "erp.internal",
    "port": 3306,
    "database": "erp_prod"
  },
  "connector_ref": "erp_readonly",
  "level": "read"
}
```

**category + type 枚举：**
- db: `mysql` / `pgsql` / `oracle` / `clickhouse`
- api: `rest` / `graphql` / `grpc`
- mq: `kafka` / `rabbitmq` / `pulsar`
- file: `s3` / `ftp` / `local`

**connection 字段按 category 不同：**
- db: `{ host, port, database }`
- api: `{ base_url, spec_url? }`（grpc 加 `proto_path`）
- mq: `{ broker, schema_registry?, topic_filter? }`
- file: `{ path }`（S3 含 bucket），file 类型加 `{ format, encoding, delimiter, strategy }`

**Response 201:**

```json
{
  "id": "s7",
  "name": "ERP 订单库",
  "status": "pending",
  "message": "已注册，正在发现 Schema..."
}
```

---

## 六、POST /api/cognitive/datasources/{id}/test-connection

测试数据源连接。

**Response 200:**

```json
{
  "success": true,
  "latency_ms": 45,
  "message": "连接正常"
}
```

**Response 200 (失败):**

```json
{
  "success": false,
  "latency_ms": null,
  "message": "Connection refused: erp.internal:3306"
}
```

---

## 七、POST /api/cognitive/datasources/{id}/refresh-schema

刷新数据源 Schema（重新发现表/字段）。

**Response 202:**

```json
{
  "status": "refreshing",
  "message": "Schema 刷新已启动，预计 10-30s 完成"
}
```

---

## 八、Backend TODO

| # | 接口 | 优先级 | 描述 |
|---|------|--------|------|
| E-01 | `GET /api/cognitive/datasources/summary` | high | 顶部统计栏 |
| E-02 | `GET /api/cognitive/datasources` | high | 数据源列表（含 category 筛选 + category_counts） |
| E-03 | `GET /api/cognitive/datasources/{id}/detail` | high | 数据源详情（表/端点/topic + 字段映射） |
| E-04 | `GET /api/cognitive/datasources/{id}/permissions` | medium | 权限列表 |
| E-05 | `POST /api/cognitive/datasources` | medium | 注册新数据源 |
| E-06 | `POST /api/cognitive/datasources/{id}/test-connection` | low | 测试连接 |
| E-07 | `POST /api/cognitive/datasources/{id}/refresh-schema` | low | 刷新 Schema |

---

## 九、与已有接口的关系

- `GET /api/cognitive/data-sources`（B-01）— 返回简化列表（key/name/provider_type/field_count/status），用于创建实体时选择数据源。本页面需要更详细的信息（category/level/host/mapped_count 等），建议用不同 path 或扩展 B-01 加 `?detail=true` 参数。
- `GET /api/cognitive/data-sources/{key}/schema`（B-02）— 返回单个数据源字段列表。E-03 是其超集（含多表/端点 + 映射状态）。

**建议：** E-02 和 B-01 可合并为同一端点（加 query param 控制详细程度），或保持独立路径 `/datasources` vs `/data-sources`。

---

## 十、前端页面结构

```
┌──────────────────────────────────────────────────────────────┐
│ Summary Bar: 6 数据源 | 4 正常 | 1 异常 | 115 字段 | 26% bar │
├──────────────────────────────────────────────────────────────┤
│ Tabs: [全部(6)] [数据库(2)] [API(2)] [消息(1)] [文件(1)]     │
├──────────────────────────────────────────────────────────────┤
│ Card Grid (3 cols)                                            │
│ ┌─────────┐ ┌─────────┐ ┌─────────┐                        │
│ │ MySQL   │ │ REST    │ │ Kafka   │                        │
│ │ ERP     │ │ CRM     │ │ 订单流  │                        │
│ │ ████░░  │ │ ███░░░  │ │ ██░░░░  │ (映射进度条)           │
│ └─────────┘ └─────────┘ └─────────┘                        │
├──────────────────────────────────────────────────────────────┤
│ Detail Panel (点击卡片展开)                                   │
│ [表1] [表2] [表3]  ← 子 tabs                                 │
│ ┌────────┬──────────┬───────────┐                            │
│ │ 字段名 │ 类型      │ 映射      │                            │
│ │ cust_id│ varchar   │→ Customer │                            │
│ │ amount │ decimal   │○ 未映射   │                            │
│ └────────┴──────────┴───────────┘                            │
└──────────────────────────────────────────────────────────────┘
```
