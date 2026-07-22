# Entity Workbench Projection

> Projection: Entity Workbench
> Canonical endpoint: `GET /api/cognitive/projections/entity-workbench/{entityType}`
> Current compatible routes: `/api/cognitive/entity-types/{entityType}/*`
> Code: `cognitive/projection_entity_workbench.go`, `cognitive/projection_entity_workbench_types.go`

## Purpose

Entity Workbench 是单个 EntityType 的建模视图。按数据来源分组展示该实体的全部认知属性，附带关系、规则、意图提示。

只关心结构定义，不关心运行时数据质量（覆盖率、实例数量属于数据质量监控投影）。

不拥有任何领域事实。每个字段必须追溯到 owning context。

## Composed From

- Ontology Model: profile, features, object views, consumer projections, relations, rules, semantic metadata
- Source Binding: system/object/attr mapping, identity map, schedule
- Storage Binding: deployment-neutral connector, locator, freshness, consistency and capabilities
- Intent Mapping: aliases, synonyms, templates

## Endpoint

```http
GET /api/cognitive/projections/entity-workbench/{entityType}
```

## API 样例

### Request

```bash
curl http://localhost:9902/api/cognitive/projections/entity-workbench/Task
```

### Response 200

```json
{
  "entity_type": "Task",
  "profile": {
    "alias": "任务",
    "description": "督办任务，归属于某个专项",
    "semantic": {
      "aliases": ["任务"]
    },
    "identity_fields": ["GUID0"],
    "domain": "supervision_management",
    "lifecycle_state": "active"
  },
  "cognitions": [
    {
      "system": {"key": "ds-ducha-01", "alias": "督查编码系统"},
      "object": {"key": "DC_TASK", "alias": "督办任务表"},
      "identity_map": {"GUID0": "GUID0"},
      "schedule": "每日增量",
      "attr_count": 11,
      "attrs": [
        {
          "attr": {"key": "TASK_NAME", "alias": "任务名称"},
          "type": "string",
          "modality": "structured",
          "cardinality": "one",
          "temporality": {"mode": "static"},
          "carrier": "inline",
          "projections": [{"target": "graph", "mode": "identity"}],
          "level": "instance",
          "supply_kind": "sourced",
          "source_attr": {"key": "TASK_NAME", "alias": "任务名称"},
          "is_identity_field": false
        },
        {
          "attr": {"key": "TASK_CONTENT", "alias": "任务清单"},
          "type": "text",
          "modality": "text",
          "cardinality": "optional",
          "temporality": {"mode": "current"},
          "carrier": "query",
          "binding_ref": "binding.task.content",
          "projections": [{"target": "search", "mode": "summary"}],
          "level": "instance",
          "ai_usage": "提取任务要点、生成进展摘要",
          "supply_kind": "sourced",
          "aliases": ["任务内容", "清单"],
          "source_attr": {"key": "TASK_CONTENT", "alias": "任务清单"},
          "is_identity_field": false
        },
        {
          "attr": {"key": "STATUS0", "alias": "状态"},
          "type": "string",
          "level": "instance",
          "supply_kind": "sourced",
          "source_attr": {"key": "STATUS0", "alias": "状态"},
          "is_identity_field": false
        }
      ]
    },
    {
      "system": {"key": "ds-ducha-02", "alias": "组织人事系统"},
      "object": {"key": "ORG_LEADER", "alias": "领导信息表"},
      "identity_map": {"GUID0": "GUID0"},
      "schedule": "每日增量",
      "attr_count": 1,
      "attrs": [
        {
          "attr": {"key": "LEADER_NAME", "alias": "牵头区领导"},
          "type": "string",
          "level": "instance",
          "supply_kind": "sourced",
          "source_attr": {"key": "LEADER_NAME", "alias": "牵头区领导"},
          "is_identity_field": false
        }
      ]
    },
    {
      "system": {"key": "ds-ducha-04", "alias": "AI 审核服务"},
      "object": {"key": "AI_TASK_ANALYSIS", "alias": "AI任务分析结果"},
      "identity_map": {"GUID0": "GUID0"},
      "schedule": "按需",
      "attr_count": 1,
      "attrs": [
        {
          "attr": {"key": "JINDU_STATUS_REASON", "alias": "AI进度解释"},
          "type": "text",
          "level": "instance",
          "ai_usage": "辅助判断任务推进状态",
          "supply_kind": "derived",
          "source_attr": {"key": "JINDU_STATUS_REASON", "alias": "AI进度解释"},
          "is_identity_field": false
        }
      ]
    },
    {
      "system": null,
      "object": null,
      "identity_map": null,
      "schedule": null,
      "attr_count": 2,
      "attrs": [
        {
          "attr": {"key": "GUID0", "alias": "主键"},
          "type": "string",
          "level": "instance",
          "supply_kind": "declared",
          "is_identity_field": true
        },
        {
          "attr": {"key": "SHOW_STATUS", "alias": "显示状态"},
          "type": "string",
          "level": "instance",
          "supply_kind": "derived",
          "is_identity_field": false
        }
      ]
    }
  ],
  "storage_bindings": [
    {
      "ref": "binding.task.content",
      "entity_type": "Task",
      "feature": "TASK_CONTENT",
      "connector_ref": "connector.document",
      "locator": {"collection": "task_documents"},
      "freshness": "15m",
      "consistency": "eventual",
      "capabilities": ["filter", "full_text"]
    }
  ],
  "object_views": [
    {"name": "任务摘要", "features": ["GUID0", "STATUS0"], "audience": "operator", "completeness": "partial"}
  ],
  "relations": [
    {
      "direction": "incoming",
      "name": "包含任务",
      "source_entity": "SpecialItem",
      "target_entity": "Task",
      "cardinality": "one_to_many"
    },
    {
      "direction": "outgoing",
      "name": "分配单位",
      "source_entity": "Task",
      "target_entity": "UnitHolder",
      "cardinality": "one_to_many"
    },
    {
      "direction": "outgoing",
      "name": "收到反馈",
      "source_entity": "Task",
      "target_entity": "Feedback",
      "cardinality": "one_to_many"
    }
  ],
  "rules": [],
  "intent_hints": {
    "entity_aliases": ["任务"],
    "template_count": 0
  }
}
```

### Expert 属性示例

当 supply_kind = "expert" 时，attr 附带专家经验块：

```json
{
  "attr": {"key": "RISK_LEVEL", "alias": "风险等级"},
  "type": "string",
  "level": "type",
  "description": "该类复核记录的风险评估基线",
  "supply_kind": "expert",
  "is_identity_field": false,
  "expert": {
    "quote": "连续退回3次以上视为高风险",
    "author": "督查办主任",
    "confirmed_by": "分管领导",
    "version_count": 2
  }
}
```

## 分组级字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| `system` | SourceNode? | 数据系统 key+name；null 表示本体声明/引擎计算组 |
| `object` | SourceNode? | 数据对象 key+name（table/api/mq）；null 同上 |
| `identity_map` | map[string]string? | 该源如何认领实体实例（源字段 → 本体主键） |
| `schedule` | string? | 同步频率描述（"实时同步"/"每日增量"/"按需"） |
| `attr_count` | int | 该组属性数量 |

## 属性级字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| `attr` | SourceNode | 属性自身 key+name |
| `aliases` | []string? | 别名列表（Intent Mapping） |
| `type` | string | 数据类型 |
| `level` | string | "instance"（实例级）/ "type"（类型级） |
| `description` | string? | 业务描述 |
| `ai_usage` | string? | AI 用途 |
| `supply_kind` | string | 供给种类：sourced/declared/derived/expert/relational/stateful/none |
| `source_attr` | SourceNode? | 源端字段/参数 key+name（仅 sourced 有值） |
| `is_identity_field` | bool | 是否主键 |
| `modality` | string | structured/text/image/audio/video/timeseries/vector |
| `cardinality` | string | one/optional/many |
| `temporality` | object | mode 以及可选的 valid/recorded time 字段 |
| `carrier` | string | inline/ref/query；不代表具体物理数据库 |
| `binding_ref` | string? | 指向 `StorageBindingDef.ref`；未声明时省略 |
| `projections` | []object | 面向 graph/search/timeseries/object/vector 的可重建副本声明 |
| `expert` | ExpertBlock? | 专家经验块（仅 supply_kind=expert） |

## Federated contract fields

`storage_bindings[]` 是 `StorageBindingDef` 的只读投影，包含逻辑 `connector_ref` 和非敏感 `locator`。部署地址、账号、密钥等运行时配置不出现在接口中。

`object_views[]` 来自 `EntityTypeDef.object_views`，至少表达视图名称和属性集合；`audience`、`completeness`、`description` 未声明时不由投影层推测。

`actions[]` 只返回目标对象为当前 EntityType 的 `ActionDef` 引用，工作台不得在此处编辑 Action。

## ExpertBlock

| 字段 | 类型 | 说明 |
|------|------|------|
| `quote` | string | 专家原话/经验表述 |
| `author` | string | 录入人 |
| `confirmed_by` | string | 确认人 |
| `version_count` | int | 版本数 |

## SourceNode

```json
{"key": "技术标识", "alias": "中文语义标签"}
```

贯穿 system / object / attr / source_attr 四处。

## Field Ownership Matrix

| Field | Owning context | Canonical contract |
|-------|----------------|--------------------|
| `profile.*` | Ontology Model | `ontology-model.md` |
| `cognitions[].system/object` | Source Binding | `source-binding.md` |
| `cognitions[].identity_map` | Source Binding | `source-binding.md` |
| `cognitions[].schedule` | Source Binding | `source-binding.md` |
| `cognitions[].attrs[].attr/type/level/description/ai_usage` | Ontology Model | `ontology-model.md` |
| `cognitions[].attrs[].aliases` | Intent Mapping | `intent-mapping.md` |
| `cognitions[].attrs[].source_attr` | Source Binding | `source-binding.md` |
| `cognitions[].attrs[].modality/cardinality/temporality/carrier/binding_ref/projections` | Ontology Model | `ontology-model.md` |
| `cognitions[].attrs[].expert` | Ontology Model (expert supply) | `ontology-model.md` |
| `storage_bindings[]` | Storage Binding | `source-binding.md` |
| `object_views[]` | Ontology Model | `ontology-model.md` |
| `actions[]` | Ontology Model / Action Definition | `ontology-model.md` |
| `relations[]` | Ontology Model | `ontology-model.md` |
| `rules[]` | Ontology Model / Reasoning Semantics | `ontology-model.md`, `reasoning-semantics.md` |
| `intent_hints` | Intent Mapping | `intent-mapping.md` |

## Legacy Compatibility

Existing `/api/cognitive/entity-types/{entityType}/*` routes remain compatible。

`GET /api/cognitive/objects/{entity_type}` is not the workbench projection. It is a legacy EntityType detail route owned by Ontology Model.
