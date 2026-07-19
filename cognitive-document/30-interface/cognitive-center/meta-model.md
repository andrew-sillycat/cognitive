# Meta Model — 元模型自省

> Base path: `/api/cognitive/meta-models`
> 实现状态: implemented

---

## GET /api/cognitive/meta-models

元模型概览清单 — Claw Setup 配置 Workspace 各层时调用。

**Response 200:**

```json
{
  "meta_models": [
    {
      "name": "entity_type",
      "alias": "实体类型",
      "description": "业务对象的类型定义",
      "field_count": 12,
      "instance_count": 27
    }
  ],
  "total": 7,
  "model_version": "1.0"
}
```

---

## GET /api/cognitive/meta-models/{name}

单个元模型详情（字段定义、引用拓扑、实例统计）。

**Path:** `name` — 元模型标识（如 `entity_type`, `relation`, `logic`, `action`）

**Response 200:** 元模型详情视图。

**Response 404:** 元模型不存在。

---

## GET /api/cognitive/meta-models-topology

元模型引用拓扑图 — 供 UI 绘制元模型结构关系。

**Response 200:**

```json
{
  "nodes": [
    { "id": "entity_type", "label": "实体类型", "instance_count": 27 }
  ],
  "edges": [
    { "source": "entity_type", "target": "relation", "label": "defines_endpoint" }
  ]
}
```
