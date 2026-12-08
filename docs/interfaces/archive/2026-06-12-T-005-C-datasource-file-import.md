# T-005-C — 数据供给：从文件导入（AI 分析 Schema）

> **Task ID:** T-005-C  
> **Created:** 2026-06-12  
> **Status:** proposed  
> **依赖:** T-005 (E-01~E-07 已实现)  
> **Consumer:** apps/web-pc — MetamodelBaseView  
> **Web Owner:** Web Agent  
> **Backend Owner:** Backend Agent  

---

## 概述

用户上传任意数据文件（CSV/Excel/JSON），后端 AI 自动分析文件内容，推断 schema（字段名、类型、样例值），返回分析结果供用户确认后注册为数据源。

---

## 一、POST /api/cognitive/datasources/analyze-file

上传文件，AI 分析推断 schema。

### Request (multipart/form-data):

| Field | Type | Description |
|-------|------|-------------|
| `file` | File | 数据文件 (CSV/Excel/JSON, max 10MB) |
| `name` | string? | 可选，数据源名称（不传则 AI 从文件名/内容推断） |

### Response 200:

```json
{
  "file_name": "orders_2024.csv",
  "suggested_name": "订单数据",
  "suggested_category": "file",
  "suggested_type": "CSV",
  "row_count": 1523,
  "fields": [
    { "name": "order_id", "type": "string", "sample": "ORD-20240101-001", "nullable": false },
    { "name": "customer_name", "type": "string", "sample": "张三", "nullable": false },
    { "name": "amount", "type": "decimal", "sample": "1299.00", "nullable": false },
    { "name": "created_at", "type": "datetime", "sample": "2024-01-01T08:30:00Z", "nullable": false },
    { "name": "status", "type": "enum", "sample": "shipped", "nullable": false }
  ],
  "ai_summary": "订单交易数据，包含 5 个字段，1523 行记录。主键推断为 order_id。",
  "suggested_identity_field": "order_id"
}
```

### Response 422 (无法解析):

```json
{
  "error": "unrecognized_format",
  "message": "无法识别文件格式或内容为空"
}
```

### Response 413 (文件过大):

```json
{
  "error": "file_too_large",
  "message": "文件大小超过 10MB 限制"
}
```

---

## 二、POST /api/cognitive/datasources/import-confirm

用户确认 AI 分析结果后，正式注册为数据源。

### Request body:

```json
{
  "file_name": "orders_2024.csv",
  "name": "订单数据",
  "category": "file",
  "type": "CSV",
  "level": "read",
  "fields": [
    { "name": "order_id", "type": "string", "nullable": false },
    { "name": "customer_name", "type": "string", "nullable": false },
    { "name": "amount", "type": "decimal", "nullable": false },
    { "name": "created_at", "type": "datetime", "nullable": false },
    { "name": "status", "type": "enum", "nullable": false }
  ],
  "identity_field": "order_id"
}
```

### Response 200:

```json
{
  "id": "s12",
  "name": "订单数据",
  "status": "pending",
  "field_count": 5,
  "message": "数据源已注册，5 个字段已识别"
}
```

---

## 三、Backend TODO

| # | 接口 | 优先级 | 描述 |
|---|------|--------|------|
| E-13 | `POST /api/cognitive/datasources/analyze-file` | high | 上传文件，AI 分析推断 schema |
| E-14 | `POST /api/cognitive/datasources/import-confirm` | high | 确认分析结果，注册数据源 |

---

## 四、前端流程

1. 用户点 "从文件导入" → 弹 Modal
2. 选择文件上传 → 调用 E-13 → 展示 AI 分析结果（字段表格 + 推断摘要）
3. 用户可修改名称/字段 → 点确认 → 调用 E-14 → 注册成功 → 刷新列表
