# 对象类型分类原则（Object Kind）

## 定位

本原则定义平台支持的对象类型分类。每种类型有不同的存储策略、查询通路和治理规则。行业包在定义 EntityType 时必须声明 `object_kind`。

## 六种对象类型

```yaml
object_kind:
  entity:    # 业务实体 — 有身份、有状态、可变、CRUD
  metric:    # 指标聚合 — 按维度切分、可重算、面向分析
  event:     # 事件流   — 已发生、不可变、时间线
  asset:     # 文件资产 — 二进制大对象、按路径取
  vector:    # 嵌入向量 — 相似度检索、跟随源实体
  dataset:   # 数据集   — 版本化批量数据、模型训练/评测
```

## 推导依据

从三个本质维度交叉分类：

| 维度 | 可能的值 |
|------|---------|
| 可变性 | 可变 / 重算覆盖 / 版本化 / 不可变 |
| 消费方式 | 点查 / 聚合切分 / 时间范围 / 按路径 / 相似度 / 批量 |
| 生命周期 | 永久 / 按粒度滚动 / TTL 过期 / 跟随源 / 按版本 |

交叉后合并同类项得出六种不可再归并的类型。

## 各类型详细定义

### entity（业务实体）

- **存储**：Registry（MySQL entity 表）
- **查询**：OAG（按 ID / 属性过滤 / 关系遍历）
- **可变**：可 CRUD，有 lifecycle_state 和 business_state
- **保留**：永久
- **身份**：identity_fields 唯一标识
- **例子**：Task、UnitHolder、Feedback、Brand、VehicleTrim

### metric（指标聚合）

- **存储**：OLAP 表（物化视图 / ClickHouse / 宽表）
- **查询**：指标引擎（按维度 + 时间窗口）
- **可变**：重算覆盖（数据变了重算，不是人工改）
- **保留**：按粒度滚动（日粒度保留 90 天，月粒度保留 2 年）
- **身份**：无单实例身份，按维度组合定位
- **例子**：逾期率日报、办结率月报、单位绩效排名
- **与术语的关系**：术语层定义指标的业务含义（category=metric），object_kind=metric 是计算结果的存储

### event（事件流）

- **存储**：Event Store / 时序库
- **查询**：按时间范围 + 事件类型
- **可变**：❌ 不可变（append-only）
- **保留**：TTL 过期（按配置，如 90 天 / 1 年）
- **身份**：event_id + timestamp
- **例子**：TaskOverdue、变更审计日志、Action 执行记录、Pipeline 执行记录、OAG 查询日志
- **备注**：业务事件和系统日志归同一类——本质相同（发生过、不可改、按时间查）

### asset（文件资产）

- **存储**：OBS / S3 / 文件系统
- **查询**：按路径 / key 取
- **可变**：可替换（上传新版本覆盖）
- **保留**：跟随关联实体
- **身份**：路径（entity_type/instance_id/key）
- **例子**：任务附件、合同扫描件、产品图片
- **备注**：作为实体属性（type=asset_set）时跟随实体生命周期；如果文件有独立生命周期，建为独立 entity

### vector（嵌入向量）

- **存储**：向量库（Milvus / pgvector）
- **查询**：相似度 TopK
- **可变**：可重算（源实体变了重新 embed）
- **保留**：跟随源实体
- **身份**：source_entity_id + property_key
- **例子**：任务内容 embedding、术语 embedding、文档段落向量

### dataset（数据集）

- **存储**：文件存储（JSON Lines / Parquet / CSV）
- **查询**：批量读（整个版本加载）
- **可变**：版本化（不改旧版本，建新版本）
- **保留**：按版本保留（可删除旧版本）
- **身份**：dataset_id + version
- **例子**：意图识别训练集、关系抽取标注数据、审核判别评测集
- **元数据**：task_type、model_ref、split（train/val/test）、metrics（accuracy/f1）

## 路由规则

平台根据 `object_kind` 自动路由到对应的存储和查询通路：

```
object_kind = entity  → WriteAdmission → Registry → OAG
object_kind = metric  → ETL/重算 → OLAP 表 → 指标查询引擎
object_kind = event   → append → Event Store → 时间范围查询
object_kind = asset   → upload → OBS → 按 key 取
object_kind = vector  → embed → 向量库 → 相似度检索
object_kind = dataset → version → 文件存储 → 批量加载
```

## YAML 声明示例

```yaml
entity_types:
  Task:
    object_kind: entity
    alias: "任务"
    identity_fields: [GUID0]
    states:
      values: [未下发, 执行中, 已催办, 已逾期, 已办结, 已销号]
      default: 未下发
    properties:
      GUID0: { type: string, required: true }
      TASK_NAME: { type: string }
      STATUS0: { type: string }

  DwTaskStatusDaily:
    object_kind: metric
    alias: "任务状态日报"
    metric_meta:
      sync_from: [Task, UnitHolder]
      granularity: daily
      dimensions: [unit_name, task_source, cognitive_domain]
      measures:
        - name: task_count
          aggregation: count
        - name: overdue_count
          aggregation: count
          filter: { STATUS0: "逾期" }
        - name: overdue_rate
          aggregation: ratio
          formula: "overdue_count / task_count"

  IntentTrainingSet:
    object_kind: dataset
    alias: "意图识别训练集"
    dataset_meta:
      task_type: intent_classification
      model_ref: claude-sonnet-4
      schema:
        input: string
        label: string
        entity_types: list
```

## 约束

1. **每个 EntityTypeDef 必须声明 object_kind** — 不声明则默认为 entity
2. **object_kind 不可变** — 一旦声明，不能从 entity 改成 metric（本质不同，必须新建）
3. **不同 kind 不共享存储** — entity 走 Registry，metric 走 OLAP，不混
4. **Gateway 按 kind 分流** — ObjectGateway 只处理 entity 类型的写入，其他 kind 走各自通路
5. **关系只能在 entity 之间建立** — metric/event/asset/vector/dataset 不参与关系图
6. **event 不可改** — 写入后不可 update/delete，只能追加
