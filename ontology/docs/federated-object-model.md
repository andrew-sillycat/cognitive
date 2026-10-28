# 联邦多模态对象模型

## 结论

对象不是一张“大宽表”。对象负责稳定身份、业务语义和生命周期；结构化值、时序、文档、图片、音视频与向量是对象的不同 `Feature`。Feature 可由不同物理系统承载，Ontology 声明它们如何组成对象视图、如何查询，以及哪些摘要值得进入图谱。

完整示例见 [`examples/federated-object/ontology.yaml`](../examples/federated-object/ontology.yaml)。

## 定义边界

一个 Feature 由五组彼此正交的契约描述：

| 轴 | 回答的问题 | 示例 |
|---|---|---|
| `type` / `modality` | 值是什么结构、什么模态 | `number + timeseries`、`asset_set + text` |
| `cardinality` | 一个对象有几个值 | `one`、`optional`、`many` |
| `temporality` | 值如何随时间变化 | `current`、`valid_time`、`bitemporal`、`event_stream` |
| `carrier` / `binding_ref` | 值在哪里、如何读取 | `inline`、`ref`、`query` |
| `projections` | 哪些消费者需要可重建副本 | `graph`、`search`、`vector`、`timeseries`、`object` |

不要因为存储不同就拆成新的业务实体。只有当一个组成部分具备独立身份、独立生命周期、独立权限，或需要独立参与关系和行为时，才把它拆成 DDD 子实体/聚合；否则保留为同一对象的联邦 Feature。

`SourceMapping` 与 `StorageBinding` 的职责不同：

- `SourceMapping` 描述外部数据如何采集、映射成对象事实。
- `StorageBinding` 描述一个已定义 Feature 在运行时由哪个逻辑连接器解析。

## 查询路径

```mermaid
flowchart LR
    Q[OAG Query] --> P[Ontology-driven plan]
    P --> R[Registry: identity + inline facts]
    P --> T[Time-series resolver]
    P --> O[Object/document resolver]
    P --> V[Vector resolver]
    R --> H[Hydrate + filter + temporal alignment]
    T --> H
    O --> H
    V --> H
    H --> A[Object view + evidence + warnings]
```

OAG 首先读取对象注册表获得身份和 inline Feature，再依据 `binding_ref` 生成外部步骤。每个 resolver 接收对象 ID、过滤条件、`as_of` / `valid_at`、freshness 和 consistency；OAG 合并结果，并对外部谓词做交集。

查询示例：

```json
{
  "query_type": "object_search",
  "target": {
    "entity_types": ["Equipment"],
    "feature_paths": ["name", "telemetry", "manuals", "risk_summary"]
  },
  "query": {
    "filters": {"telemetry__gte": 80}
  },
  "constraints": {
    "tenant_id": "tenant-a",
    "valid_at": "2026-07-21T10:00:00+08:00",
    "freshness": {"Equipment.telemetry": "5m"},
    "partial_result_policy": "allow_with_warnings"
  },
  "output": {"include_query_plan": true}
}
```

缺少 resolver 时，默认返回已有引用、`partial=true` 和 warning；`partial_result_policy=require_complete` 会返回结构化错误。外部过滤条件无法在缺少 resolver 时可靠判断，因此不会静默放行。

## 什么进入图谱

图谱只保存值得遍历和推理的稳定结构：

- 对象身份与少量稳定业务摘要；
- 明确、有方向、可解释的业务关系；
- 必要的置信度、时间和证据引用。

原始时序点、文档正文、图片、音视频和高维向量留在专用存储。若图推理需要它们，应先产出 inline 的派生摘要 Feature，再把该摘要声明到 graph projection。图投影是可重建副本，不是事实权威源。

## 部署与安全

Ontology 和独立 Binding Catalog 都只保存逻辑 `connector_ref` 与非敏感 locator，例如 measurement、bucket、prefix、index。endpoint、DSN、用户名、密码、token 和 secret 必须由运行时连接器注册表或密钥系统注入；加载器会拒绝把这些信息写进绑定目录。

Binding Catalog 可按环境独立版本化，示例见 [`storage-bindings.production.yaml`](../examples/federated-object/storage-bindings.production.yaml)。发布时将已解析的绑定快照嵌入 `OntologyModel.StorageBindings`，查询执行期间不回读设计仓库。

## 兼容迁移

- 新模型使用 `features:`；加载器归一到当前运行时的 `Properties` map。
- 同一 key 不得同时出现在 `features` 与 `properties`。
- 实例以 `InlineValues` 和 `FeatureRefs` 表达新模型；`Props` 继续作为 inline 标量兼容镜像。
- `StorageDef` 与 `BoundMappings` 保留，分别兼容对象级旧路由和采集映射。
- MySQL/SQLite L0 定义表持久化模态、时态、绑定和投影；SQLite 旧库采用幂等加列迁移。
