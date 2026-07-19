---
title: 结构化知识流水线架构
version: v0.1
status: Draft
designed_at: 2026-07-17
last_updated: 2026-07-17
parent: ../../../dintal-harvest-architecture.md
---

# 结构化知识流水线架构

结构化知识流水线是一个**版本化、声明式、受本体约束的 DAG**：从业务资源中引用已经注册的数据源，在画布内配置取数与转换，把记录确定性地变成对象候选、关系候选和变更意图，经过质量门禁后幂等提交到图谱。

它不是通用 ETL 产品，也不是本体设计器。它只解决“已知来源如何持续、可追溯地生成符合某个 KOS 发布版本的事实”。

## 1. 已定边界

| 决策 | 结论 |
|---|---|
| 数据源在哪里选 | 连接与凭据在“业务资源”注册；具体表、API、文件集和读取模式在管线画布的 Source 节点配置 |
| 目标本体在哪里选 | 管线级配置 `target_kos_ref`，并由对象/关系映射节点选择该 release 内的目标类型 |
| 新建向导要什么 | 名称、所属空间、目标 KOS 范围；不收“业务目标”“验收问题”，数据源也不在向导选择 |
| Pipeline 是什么 | 可编译的 DAG 定义，不是 UI 节点坐标集合 |
| 算子是否开放 | 平台注册的封闭目录；允许新增经过治理的算子类型，不允许用户上传任意脚本或二进制 |
| 写入入口 | 所有正式写图必须经过质量门禁和 Graph Upsert；算子不能直接操作图存储 |
| 结构化与文档 | 共用 PipelineVersion、Run、Checkpoint、观测和 GraphChangeSet 契约；本文只定义结构化算子，OCR/VLM/文档抽取见[文档知识流水线](../文档知识流水线/README.md) |

## 2. 与相邻域的关系

```mermaid
flowchart LR
    BR["业务资源<br/>连接、API、MCP、工具、Skill"]
    KOS["KOS 企业知识<br/>分类、对象、关系、Logic、Policy、Action"]
    CP["流水线控制面<br/>定义、版本、编译、调度"]
    DP["流水线数据面<br/>算子执行、状态、Checkpoint"]
    QG["质量门禁与隔离区"]
    GI["事实入库 / Graph Upsert"]
    KG["知识图谱实例"]
    BR -->|SourceBindingRef| CP
    KOS -->|KOSReleaseRef| CP
    CP -->|ExecutionPlan| DP
    DP -->|GraphChangeSet| QG
    QG -->|accepted| GI
    QG -->|quarantined| QZ["隔离记录"]
    GI --> KG
```

- 业务资源拥有连接、鉴权、网络策略和可用性；流水线只保存资源引用和只读快照。
- KOS 拥有类型、属性、关系、分类、身份规则和时态约束；流水线锁定发布版本，不修改 KOS。
- [采集适配](../采集适配/README.md) 的 `SourceBinding` 与 `AssemblyPlan` 是管线定义的领域前身；本 section 将它们落实为可编译节点与边。
- [事实入库](../事实入库/README.md) 拥有最终准入、身份不变式和审计；Graph Upsert 是它对流水线暴露的批次写入适配器。

## 3. 三平面架构

### 3.1 控制面

负责 PipelineDefinition、草稿协作、版本发布、静态编译、调度、部署、权限检查和运行指令。控制面不搬运业务数据。

### 3.2 数据面

负责 Source Runner、算子执行、分区、Shuffle、状态存储、Checkpoint、重试、背压和批次输出。数据面只执行已发布的不可变 `ExecutionPlan`。

### 3.3 治理与观测面

负责 Schema 漂移、数据质量、字段级血缘、运行指标、审计事件、隔离修复、版本比较和成本归集。它读取事件，不介入算子业务逻辑。

## 4. 核心对象

| 对象 | 不变式 |
|---|---|
| `PipelineDefinition` | 一个草稿工作区中的逻辑 DAG；有稳定 `pipeline_id` |
| `PipelineVersion` | 发布后不可变；锁定节点、边、参数 Schema、KOS release 与资源 revision |
| `NodeDefinition` | 引用 `operator_type@version`；配置必须通过该版本的 JSON Schema |
| `EdgeDefinition` | 连接具名端口；上游输出 Schema 必须与下游输入兼容 |
| `SourceBindingRef` | 引用业务资源、源对象和凭据别名；不内嵌密钥 |
| `TargetKOSRef` | `kos_id + release_id + allowed_type_ids`，发布后不可漂移 |
| `ExecutionPlan` | 编译产物；包含拓扑序、分区、融合优化、资源预算与恢复点 |
| `PipelineRun` | 一次执行；绑定唯一 PipelineVersion 和触发原因 |
| `Checkpoint` | 每个有状态节点与源分区的恢复位置；只在提交成功后推进 |
| `GraphChangeSet` | 待准入的对象、关系、归档及字段级 provenance 批次 |
| `CommitManifest` | 图写入结果、幂等键、计数、隔离引用和 checkpoint ack |

最小定义示例：

```yaml
pipeline_id: pipe_futian_oa
version: 17
target_kos_ref:
  kos_id: gov_document
  release_id: v2.3
sources:
  - binding_id: oa_document
    resource_ref: resource:mysql:futian_oa
    object: oa_document
nodes:
  - id: read_doc
    operator: source.cdc@1
    config: {binding_id: oa_document, table: oa_document}
  - id: map_doc
    operator: knowledge.entity_map@1
    config: {target_type: GovernmentDocument, identity: [document_id]}
  - id: gate
    operator: quality.gate@1
  - id: write_graph
    operator: sink.graph_upsert@1
edges:
  - {from: read_doc.events, to: map_doc.rows}
  - {from: map_doc.changes, to: gate.changes}
  - {from: gate.accepted, to: write_graph.changes}
```

## 5. 生命周期

定义状态：`draft → validating → ready → published → deployed → suspended → retired`。

- `draft` 可编辑，不允许运行生产触发器。
- `validating` 执行编译、样本试跑和策略检查。
- `published` 形成不可变版本；后续编辑产生新草稿。
- `deployed` 指定环境中激活触发器，同一环境同一 pipeline 只有一个 active version。
- `suspended` 停止新运行但保留恢复、查询和隔离修复。
- `retired` 禁止重新部署，历史版本仍可审计。

运行状态：`queued → planning → running → preparing_commit → committed`，异常终态为 `partial`、`failed`、`cancelled`。

`partial` 只允许在质量规则把坏记录送隔离、好记录成功提交时出现；基础设施失败不得伪装成部分成功。

## 6. 编译期门禁

发布前必须完成：

1. DAG 无环、端口可达、至少一个 Source 和一个 Graph Upsert。
2. 所有正式写图路径都经过 Quality Gate。
3. 输入输出 Schema 类型兼容；显式 cast 才允许窄化转换。
4. 对象/关系/KOS 引用存在于锁定的 KOS release。
5. 关系端点在同批可生成或能通过 Identity Resolve 定位。
6. 有状态算子声明 state key、TTL、checkpoint codec 和升级兼容策略。
7. CDC 链路上的算子支持 change semantics；不支持 delete/update 的节点必须阻断发布。
8. 资源引用、凭据权限、网络策略与目标图写权限通过预检。
9. Graph Upsert 的幂等键、分区键和事务边界完整。
10. 样本契约测试通过；失败样本必须命中预期的 block/quarantine/warn 动作。

## 7. 运行不变式

- **版本固定**：一次 Run 从开始到完成只读同一个 PipelineVersion、OperatorVersion 和 KOS release。
- **可重放**：相同版本、输入快照和确定性算子必须产生等价 GraphChangeSet。
- **结果级 exactly-once**：不宣称所有来源端到端 exactly-once；通过 source position、run attempt、change identity 与图端幂等提交保证重复执行不重复生效。
- **Checkpoint 后移**：只有 CommitManifest 持久化并 ack 后，源游标才推进。
- **删除显式**：源记录消失不等于删除；CDC delete 或带版本的快照差异才能产生 archive/delete intent。
- **逐记录溯源**：每个事实至少能回到 source resource、source object、record key、pipeline version、run、node 和输入 position。
- **密钥不入定义**：节点只保存 credential alias，运行时按租户与环境短时解析。

## 8. 非功能目标

| 维度 | 基线目标 |
|---|---|
| 可用性 | 控制面故障不打断已经下发的数据面 Run；恢复后可接管 |
| 恢复 | 进程崩溃从最近已确认 checkpoint 恢复，禁止越过未提交批次 |
| 扩展 | 无状态节点可按分区水平扩展；有状态节点按 state key 固定分区 |
| 延迟 | CDC 端到端延迟分来源配置 SLO，默认观测 p50/p95/p99 |
| 隔离 | 坏记录与原输入、规则版本、错误码一起保存，可从失败节点重放 |
| 审计 | 发布、部署、手工运行、跳过门禁、隔离修复均记录操作者与理由 |

## 9. 详细设计入口

- [运行时与技术实现](运行时与技术实现.md)
- [算子详细设计](算子详细设计.md)
- [治理与演进](治理与演进.md)
- [事实存储路由与受控写入](../事实入库/存储路由与受控写入.md)
- [指标事实本体与低频数据存储设计](../事实入库/指标事实本体与低频数据存储设计.md)
