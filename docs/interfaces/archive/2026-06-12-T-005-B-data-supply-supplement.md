# T-005-B — 数据供给页面补充接口

> **Task ID:** T-005-B  
> **Created:** 2026-06-12  
> **Status:** proposed  
> **依赖:** T-005 (E-01~E-07 已实现)  
> **Consumer:** apps/web-pc — MetamodelBaseView  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  

---

## 概述

T-005 的 E-01~E-07 覆盖了只读展示和简单操作（注册、测试连接、刷新 Schema、权限查看）。
本补充契约增加：编辑、删除、字段映射 三类写操作。

---

## 一、PATCH /api/cognitive/datasources/{id}

编辑已有数据源的元信息和连接参数。

### Request body (partial update, 只传要改的字段):

```json
{
  "name": "ERP 订单库-新名",
  "level": "read",
  "connection": {
    "host": "erp-new.internal",
    "port": 3306,
    "database": "erp_prod"
  }
}
```

| Field | Type | Description |
|-------|------|-------------|
| `name` | string? | 展示名 |
| `level` | string? | 访问级别: `readwrite` / `read` / `schema` |
| `connection` | object? | 连接参数（结构同 E-05 POST 的 connection 字段） |
| `connector_ref` | string? | 连接器引用 |

### Response 200:

```json
{
  "id": "s1",
  "name": "ERP 订单库-新名",
  "status": "ok",
  "message": "已更新"
}
```

### Response 409 (名称冲突):

```json
{
  "error": "duplicate_name",
  "message": "名称已存在"
}
```

---

## 二、DELETE /api/cognitive/datasources/{id}

删除/注销数据源。已映射字段会变为"未映射"状态。

### Response 200:

```json
{
  "id": "s1",
  "deleted": true,
  "unmapped_fields": 12,
  "message": "已删除，12 个字段映射已解除"
}
```

### Response 409 (有活跃任务依赖):

```json
{
  "error": "has_dependencies",
  "message": "该数据源被 3 个实体的 source_binding 引用，无法直接删除",
  "dependencies": ["Customer", "Order", "Supplier"]
}
```

---

## 三、POST /api/cognitive/datasources/{id}/field-mapping

批量映射/更新字段到认知属性。

### Request body:

```json
{
  "object_name": "orders",
  "mappings": [
    { "field": "customer_id", "mapped_to": "Customer.identity" },
    { "field": "created_at", "mapped_to": "Order.created_time" }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `object_name` | string | 表/端点/topic 名称 |
| `mappings` | array | 映射列表 |
| `mappings[].field` | string | 源字段名 |
| `mappings[].mapped_to` | string | 目标认知属性（格式: `EntityType.property_key`） |

### Response 200:

```json
{
  "source_id": "s1",
  "object_name": "orders",
  "updated": 2,
  "total_mapped": 14,
  "total_fields": 26,
  "mapped_percent": 54
}
```

### Response 422 (目标属性不存在):

```json
{
  "error": "invalid_target",
  "message": "目标属性 Order.created_time 不存在",
  "invalid_mappings": ["created_at"]
}
```

---

## 四、DELETE /api/cognitive/datasources/{id}/field-mapping

批量取消字段映射。

### Request body:

```json
{
  "object_name": "orders",
  "fields": ["customer_id", "created_at"]
}
```

### Response 200:

```json
{
  "source_id": "s1",
  "object_name": "orders",
  "unmapped": 2,
  "total_mapped": 10,
  "total_fields": 26,
  "mapped_percent": 38
}
```

---

## 五、GET /api/cognitive/datasources/{id}/mapping-targets

获取可用的映射目标列表（用于下拉选择）。

### Query Parameters:

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `keyword` | string | - | 按属性名/实体名模糊搜索 |

### Response 200:

```json
{
  "targets": [
    { "value": "Customer.identity", "entity": "Customer", "property": "identity", "type": "string" },
    { "value": "Customer.name", "entity": "Customer", "property": "name", "type": "string" },
    { "value": "Order.order_no", "entity": "Order", "property": "order_no", "type": "string" },
    { "value": "Order.amount", "entity": "Order", "property": "amount", "type": "decimal" }
  ]
}
```

---

## 六、Backend TODO

| # | 接口 | 优先级 | 描述 |
|---|------|--------|------|
| E-08 | `PATCH /api/cognitive/datasources/{id}` | high | 编辑数据源元信息和连接参数 |
| E-09 | `DELETE /api/cognitive/datasources/{id}` | medium | 删除数据源（解除字段映射） |
| E-10 | `POST /api/cognitive/datasources/{id}/field-mapping` | high | 批量映射字段到认知属性 |
| E-11 | `DELETE /api/cognitive/datasources/{id}/field-mapping` | medium | 批量取消字段映射 |
| E-12 | `GET /api/cognitive/datasources/{id}/mapping-targets` | high | 获取可用映射目标列表 |

---

## 七、前端接线说明

E-04~E-07（已有）前端将补全 API 函数并接入按钮：
- "测试连接" → E-06 → toast 结果
- "刷新 Schema" → E-07 → toast + reload detail
- "权限" → E-04 → 弹出 drawer
- "注册数据源" → E-05 → modal form

E-08~E-12（本契约新增）前端将在 Phase 2 接入：
- "编辑" → E-08 → modal form
- 字段映射操作 → E-10/E-11/E-12 → inline mapping UI

---

## 八、E-03 Response 补充字段（objects[].label）

**优先级:** high — 前端立即需要

当前 `GET /api/cognitive/datasources/{id}/detail` 返回的 `objects[]` 没有 `label` 字段。
前端 Tab 需要显示中文表名为主、物理表名为辅。

**请求 Backend 在 E-03 响应的 `objects[]` 每项中增加:**

```json
{
  "name": "dc_special_item",
  "label": "督查专项表",
  "fields": [...]
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `label` | string \| null | 表/端点/topic 的中文注释。来源可以是数据库 TABLE_COMMENT、ontology.yaml alias、或模型包注册时手写的映射。无注释时返回 null。 |

**前端展示逻辑:**
- 有 label: Tab 显示 `label`，物理名 `(name)` 灰色小字跟在后面
- 无 label: 仅显示 `name`
