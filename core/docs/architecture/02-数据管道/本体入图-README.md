---
title: 本体入图 — 知识图谱原生摄入设计
version: v0.1
status: Draft
author: DinTal 架构组
date: 2026-06-22
---

# 本体入图：知识图谱原生摄入设计

> 存储部分保留当时的技术选型和实验背景。当前部署、开发与测试均以[统一存储规范](../technical/supabase-cypherlite.md)为准。业务事实由 Supabase 保存，CypherLite 只读授权投影。

> 本体 Schema 定义"能存什么"，Delta 文件携带增量数据，TrustGate 在应用层裁决后直写图数据库。MySQL Registry 不再作为中间存储层。

---

## 1. 核心主张

当前架构（v2.0）的写入链路：

```
数据 → 采集适配 → 事实入库(MySQL Registry) → 投影任务 → 图数据库
              └──────── 两层存储 ────────┘
```

目标链路：

```
数据 → Delta 文件 → TrustGate(应用层) → 图数据库(Neo4j/FalkorDB)
              └──────── 一层存储 ───────┘
```

**三个不可缩减的步骤：**

| 步骤 | 谁做 | 说明 |
|------|------|------|
| Schema 校验 | TrustGate 读本体定义 | 字段类型、必填、identity rule |
| Identity 解析 + 冲突检测 | TrustGate 查询图数据库 | 同 identity 是否已存在、canonical 字段是否冲突 |
| 裁决写图 | TrustGate 事务写 | upsert / delete，附带 provenance 边 |

MySQL Registry + 投影任务两步压缩为一步——裁决完直接写图。Schema 定义独立管理，不进图数据库也不进 MySQL。

---

## 2. Schema 层：本体定义独立管理

EntityType、PropertyDef、RelationDef 是**契约**，不是**数据**。它们的生命周期与 Instance 完全分离：

| 维度 | Schema | Instance |
|------|--------|----------|
| 体量 | 数十个类型定义 | 百万级节点 |
| 变更频率 | 发版时改 | 持续增量写入 |
| 查询模式 | 按类型名查定义 | 按 identity / 关系遍历 |
| 存储 | YAML 文件 + 版本控制 | 图数据库 |
| 治理 | 架构评审 + 发版 | TrustGate 实时裁决 |

TrustGate 启动时加载 Schema 到内存；Schema 发版时热加载。图数据库不需要知道 EntityType 的定义——它只存节点和边，类型名作为 label。

---

## 3. Delta 文件契约

每次增量摄入由一个 Delta 文件承载。一个文件 = 一批原子摄入。

### 3.1 文件结构

```yaml
# delta-20260622-001.yaml
run: sr-20260622-001
source: ducha-oracle
timestamp: 2026-06-22T09:30:00Z

entities:
  - action: upsert
    entity_type: Task
    identity:
      GUID0: a1b2c3d4
    props:
      TASK_NAME: "优化政务服务平台"
      STATUS0: 2
      JJCD: "紧急"

  - action: delete
    entity_type: Task
    identity:
      GUID0: x9y8z7

relations:
  - action: upsert
    relation_type: assigned_to
    from: {entity_type: Task, identity: {GUID0: a1b2c3d4}}
    to: {entity_type: Unit, identity: {GUID0: unit-001}}

  - action: delete
    relation_type: assigned_to
    from: {entity_type: Task, identity: {GUID0: a1b2c3d4}}
    to: {entity_type: Unit, identity: {GUID0: unit-002}}
```

### 3.2 语义约定

| 规则 | 说明 |
|------|------|
| **upsert 做主模型** | identity 命中 → 更新已有节点属性；未命中 → 创建新节点。不拆 create/update |
| **属性级粒度** | props 只传有变化的字段，未列出的属性保持不变 |
| **delete 是显式的** | 不出现 ≠ 删除。不存在"全量快照"语义 |
| **一个文件 = 一批原子摄入** | 文件内实体和关系可按拓扑顺序写入，但 TrustGate 裁决是逐条的 |
| **provenance 在 run 级** | 不逐行携带 provenance，run/source/timestamp 概括整批 |

### 3.3 与采集适配的关系

Delta 文件由采集适配产出，保持现有 handoff 语义：

```
采集适配取数 → 跑映射装配 → 产出 Delta 文件 → 提交给 TrustGate
```

Delta 文件本质上就是 `EntityCandidate + RelationCandidate` 的批次序列化形式。去掉了 Candidate Ledger 的 MySQL 持久化——Delta 文件本身就是持久化载体。

### 3.4 cursor 推进

```
采集适配写入 Delta 文件 → TrustGate 摄入完成 → ack → cursor 推进
```

TrustGate 摄入失败（整个文件或部分条目被拒绝）→ cursor 不推进 → 下次重试。逐条目拒绝不阻塞 cursor（被拒条目记录在 TrustGate 输出中，由 Review 或人工处理）。

---

## 3.5 上游接缝：从 handoff 候选到 Delta（实例 ETL 主线）

> 本节把 [采集适配]（抽取 E + 装配 T）和本节（裁决 + 写图 L）焊成一条端到端运行期管线，讲透三处此前未明的接缝。贯通主线见主文档「数据生命线」的实例 ETL 贯通图。

这条线的本质是一条 **ETL / CDC 式运行期管线**：本体类型（EntityType/Property/Relation 定义）是它的**靶子/约束**，不在管线中途被"建"出来。从数据反推本体类型是设计期的另一条线（[采集适配] 的对象草案 / T-027 字段语义），不在本节范围。

```
数据源 ──E──▶ 候选装配 ──T──▶ handoff/Delta ──裁决──▶ 写图实例
[采集适配]    [采集适配]      【接缝1】        本节       本节
双通道取数    SourceBinding   候选批次=Delta   TrustGate  Entity/Prop/
            +AssemblyPlan    逻辑内容          六步       Relation/Prov 节点
```

### 接缝 1：handoff 候选 ≡ Delta 文件

[采集适配] handoff 的 `EntityCandidate + RelationCandidate` 批次，**就是**本节 §3.3 声明的 Delta 文件的逻辑内容——两端不是两种格式，是同一批次的两个名字。

| Delta 字段（§3.3） | handoff 候选字段 | 说明 |
|---|---|---|
| `entities[].action` | upsert / delete | 候选的写入意图 |
| `entities[].identity` | 候选 identity 字段 | 由 AssemblyPlan 的 identity 装配产出 |
| `entities[].props` | EntityCandidate 属性 | 只含本批变化字段（属性级粒度） |
| `relations[]` | RelationCandidate | AssemblyPlan 关系级装配产出 |
| `run/source/timestamp` | handoff 批次元信息 | run 级 provenance |

不为这条线引入第二套序列化格式（见 ADR-GI-004）。

### 接缝 2：identity 一套规则，两个时刻用

| 时刻 | 在哪 | 做什么 |
|---|---|---|
| setup 期 | [采集适配] §4.5.1 | 拿样例数据**预跑** Identity Resolution，给 FDE 看候选长什么样、供其调规则 |
| 运行期 | 本节 TrustGate Step 2 | 按 `EntityType.identity_fields` 算 `identity_hash`，对真实候选裁决 |

两处**共用同一套 identity 规则与解析器**，差别只是"拿样例试"vs"对真实候选裁"。identity 规则的单一真相在**本体类型定义**（identity_fields），setup 预览与运行裁决都从它读，不各配一套——规则一次定版、两处一致。

### 接缝 3：增量游标跨两端推进

```
采集适配写 Delta → TrustGate 摄入 → ack(accepted/needs_review/rejected 计数) → 采集适配推进 cursor
```

- 整文件失败 → cursor 不推进 → 下次重试（upsert 幂等保证重试安全）。
- 逐条目 `needs_review` / `rejected` **不阻塞** cursor——被拒条目落 Review / RejectedCandidate 节点（§6.1/§6.2），由 Review 或人工处理。

### 双通道分流：ETL 主线只覆盖离线通道

[采集适配] §4.5.2 的两种取数通道在本线分流不同：

| 通道 | 落 Delta / 写图 | 进 TrustGate | cursor |
|---|---|---|---|
| **离线 / 抽取型** | 是，落盘沉淀进图 | 是，走六步裁决 | 有增量 cursor |
| **在线 / 虚拟化型** | **否**，不复制数据进来 | **否**，短路裁决/写图 | 无（不沉淀，无增量概念） |

在线虚拟化通道只在 task 执行时实时拉、即用即弃，**不进 ETL 沉淀链路**（见 ADR-GI-005）。本节的 ETL 主线 = 离线抽取通道。

---

## 4. 图数据模型

### 4.1 实体节点

```cypher
(:Entity {
  entity_id: "task:a1b2c3d4",
  entity_type: "Task",
  tenant_id: "tenant_001",
  identity_hash: "sha256:GUID0=a1b2c3d4",
  quality_state: "verified",
  created_at: "2026-06-22T09:30:00Z"
})
```

- `entity_id` = `{entity_type}:{identity_hash 前 12 位}`，稳定可推导
- `entity_type` 作为 label，支持按类型遍历
- `identity_hash` 用于冲突检测和 upsert 定位
- `quality_state` 控制 OAG 可见性
- 业务属性不放在 entity 节点上——它们独立成属性节点

### 4.2 属性节点（推荐方案）

每个属性是独立节点，携带时间轴。entity 节点保持轻量。

```cypher
(:Entity {entity_id: "task:a1b2c3d4"})
  -[:HAS_PROP]->
(:Property {
  name: "TASK_NAME",
  value: "优化政务服务平台",
  first_written_at: "2026-06-22T09:30:00Z",
  last_refreshed_at: "2026-06-22T09:30:00Z",
  revision: 1
})
```

**与 property_cell 模型的对应：**

| property_cell 列 | 属性节点字段 | 说明 |
|---|---|---|
| entity_id | 通过 HAS_PROP 边关联 | |
| prop | Property.name | |
| value | Property.value | schemaless |
| first_written_at | Property.first_written_at | 首次写入，COALESCE 语义 |
| last_refreshed_at | Property.last_refreshed_at | 本次刷新时间 |
| revision | Property.revision | 单调递增 |

**刷新一个属性 = 写一个属性节点：**

```cypher
MATCH (e:Entity {entity_id: "task:a1b2c3d4"})
MERGE (e)-[:HAS_PROP]->(p:Property {name: "TASK_NAME"})
SET p.value = "优化政务服务平台（二期）",
    p.last_refreshed_at = "2026-06-23T10:00:00Z",
    p.revision = COALESCE(p.revision, 0) + 1
```

entity 节点不碰——属性刷新粒度天然隔离。

**读取一个实体的全部属性：**

```cypher
MATCH (e:Entity {entity_id: "task:a1b2c3d4"})-[:HAS_PROP]->(p:Property)
RETURN p.name, p.value, p.last_refreshed_at
```

一次遍历拿到所有属性节点。加 `PROPERTY_NAME` 索引后性能等同于行级查询。

### 4.2A 备选方案：属性信封（envelope）

属性作为 entity 节点上的一个 JSON 数组字段，每个元素带时间轴：

```json
{
  "entity_id": "task:a1b2c3d4",
  "props_envelope": [
    {"name": "TASK_NAME", "value": "...", "last_refreshed_at": "..."},
    {"name": "STATUS0", "value": 2, "last_refreshed_at": "..."}
  ]
}
```

- **优势**：读一个实体只需一次节点查询，无需遍历边
- **劣势**：刷新一个属性需要读-改-写整个数组；时间轴挤在 entity 上
- **适用**：属性数量少（<20）、很少独立刷新、读远多于写的场景

**推荐属性节点方案（4.2）**，因为在 Dintal 的属性模型中每个属性有独立的 refresh 来源和时间，属性节点天然对齐这个隔离粒度。读侧通过索引优化消除遍历开销。

### 4.3 关系边

```cypher
(:Entity {entity_id: "task:a1b2c3d4"})
  -[:ASSIGNED_TO {
    relation_type: "assigned_to",
    quality_state: "verified",
    first_written_at: "2026-06-22T09:30:00Z",
    last_refreshed_at: "2026-06-22T09:30:00Z"
  }]->
(:Entity {entity_id: "unit:unit-001"})
```

- 关系直接落图边，不另建关系节点
- relation_type 作为边 type（label），支持按类型遍历
- 边的属性携带时间轴和质量状态

### 4.4 Provenance 边

```cypher
(:Entity {entity_id: "task:a1b2c3d4"})
  -[:HAS_PROVENANCE]->
(:Provenance {
  run: "sr-20260622-001",
  source: "ducha-oracle",
  collected_at: "2026-06-22T09:30:00Z",
  trust_score: 0.91,
  decision: "verified"
})
```

- 每条事实可关联多个 Provenance（多来源、多批次）
- Provenance 节点承载溯源信息，不给 entity 节点加字段
- 审计查询：`MATCH (e)-[:HAS_PROVENANCE]->(prov) RETURN prov` — 一条边遍历

### 4.5 完整图模型示意图

```
(:Entity {entity_type: "Task", entity_id: "task:a1b2c3d4"})
  │
  ├──[:HAS_PROP]──→ (:Property {name: "TASK_NAME", value: "...", ...})
  ├──[:HAS_PROP]──→ (:Property {name: "STATUS0", value: 2, ...})
  ├──[:HAS_PROP]──→ (:Property {name: "JJCD", value: "紧急", ...})
  │
  ├──[:ASSIGNED_TO {relation_type: "assigned_to"}]──→ (:Entity {entity_type: "Unit", ...})
  ├──[:BELONGS_TO {relation_type: "belongs_to"}]──→ (:Entity {entity_type: "Project", ...})
  │
  └──[:HAS_PROVENANCE]──→ (:Provenance {run: "sr-20260622-001", ...})
```

---

## 5. TrustGate 图原生版

TrustGate 的裁决逻辑不变，读写的后端从 MySQL 换成图数据库。

### 5.1 输入

```yaml
trust_gate_input:
  entity_type: Task
  identity:
    GUID0: a1b2c3d4
  props:
    TASK_NAME: "优化政务服务平台"
    STATUS0: 2
  provenance:
    run: sr-20260622-001
    source: ducha-oracle
    timestamp: 2026-06-22T09:30:00Z
  policy:
    source_trust_score: 0.95
    auto_verify_threshold: 0.85
    reject_threshold: 0.30
```

### 5.2 六步裁决

```
Step 1: Schema 校验
  → 读内存中 EntityType 定义
  → props 字段类型是否匹配 PropertyDef.type
  → required 字段是否完整
  → 不通过：拒绝，不进图

Step 2: Identity 解析
  → 按 EntityType.identity_fields 计算 identity_hash
  → 生成 entity_id = {entity_type}:{identity_hash 前 12 位}
  → entity_id 是确定性的，不依赖数据库自增

Step 3: 图内查询现有事实
  → MATCH (e:Entity {entity_type: "Task", identity_hash: "xxx", tenant_id: "tenant_001"})
  → 不存在 → 新实体
  → 存在 → 读取现有属性节点做冲突检测

Step 4: 冲突检测（仅当现有实体存在）
  → 按 PropertyDef.merge_strategy 区分 canonical / observation
  → canonical 同值：跳过写入
  → canonical 异值：标记 conflicted，进 Review Queue
  → observation 异值：写新属性节点，保留旧值
  → 已有 quality_state = conflicted 的字段：新候选进 Review

Step 5: Trust Score
  → trust_score = source_trust × extraction_confidence × evidence_score
  → 高于 auto_verify_threshold：quality_state = verified
  → 中间区间：quality_state = unverified
  → 低于 reject_threshold：拒绝

Step 6: 事务写入图数据库
  → 一个 Cypher 事务内完成：
    - MERGE entity 节点（新实体）或跳过（已有实体）
    - MERGE 属性节点 + HAS_PROP 边（upsert 语义）
    - CREATE Provenance 节点 + HAS_PROVENANCE 边
    - SET quality_state，SET last_updated_at
  → conflict → 不写属性值，创建 Review 节点
  → reject → 写 RejectedCandidate 节点，不进 Entity
```

### 5.3 事务内写入（Cypher 示例）

```cypher
// 单条实体 upsert（新实体场景）
MERGE (e:Entity:Task {
  entity_id: "task:a1b2c3d4",
  tenant_id: "tenant_001"
})
ON CREATE SET
  e.identity_hash = "sha256:GUID0=a1b2c3d4",
  e.quality_state = "verified",
  e.created_at = "2026-06-22T09:30:00Z"
ON MATCH SET
  e.last_updated_at = "2026-06-22T09:30:00Z"

// 属性节点 upsert（每个属性一条）
WITH e
MERGE (e)-[:HAS_PROP]->(p:Property {name: "TASK_NAME"})
SET p.value = "优化政务服务平台",
    p.first_written_at = COALESCE(p.first_written_at, "2026-06-22T09:30:00Z"),
    p.last_refreshed_at = "2026-06-22T09:30:00Z",
    p.revision = COALESCE(p.revision, 0) + 1

// Provenance 追加
WITH e
CREATE (prov:Provenance {
  provenance_id: "prov-20260622-001-task_a1b2c",
  run: "sr-20260622-001",
  source: "ducha-oracle",
  collected_at: "2026-06-22T09:30:00Z",
  trust_score: 0.91,
  decision: "verified"
})
CREATE (e)-[:HAS_PROVENANCE]->(prov)
```

**事务保证：** Neo4j 和 FalkorDB 都支持多语句事务。上述 Cypher 在一个事务内执行——MERGE + SET + CREATE 要么全部生效，要么全部回滚。与 MySQL 事务语义等价。

---

## 6. 配套组件

### 6.1 Candidate 与 RejectedCandidate（替代 Candidate Ledger）

不再需要 MySQL Candidate Ledger 表。候选和拒绝记录直接落图：

```
(:Candidate {candidate_id, entity_type, props, state, run, timestamp})
  -[:CANDIDATE_FOR]->(:Entity {entity_id})

(:RejectedCandidate {candidate_id, entity_type, reason, run, timestamp})
  -[:REJECTED_FOR]->(:Entity {entity_id})
```

- `Candidate` 节点：state = `received | gated | accepted | needs_review`
- TrustGate 接受后 Candidate 节点可删（provenance 已记录在 Provenance 节点），或保留为审计链
- `RejectedCandidate` 节点长期保留，供分析和回流

### 6.2 Review Queue

冲突或低置信的候选进入 Review，不再需要 review_task MySQL 表：

```
(:Entity {entity_id, quality_state: "conflicted"})
  -[:HAS_REVIEW]->
(:Review {
  priority: "P0",
  reason: "canonical 字段 TASK_NAME 异值",
  field: "TASK_NAME",
  existing_value: "优化政务服务平台",
  candidate_value: "优化政务平台",
  candidate_run: "sr-20260622-002"
})
```

Reviwer 裁决：approve → 更新属性节点 + 写 Provenance（mutation）；reject → 写 RejectedCandidate。

### 6.3 Schema 存储与加载

EntityType/PropertyDef/RelationDef 定义存储在 YAML 文件中，跟随 dintal-ontology 项目版本控制：

```
dintal-ontology/
  model-packs/
    ducha-v1/
      entity-types.yaml
      relation-types.yaml
      trust-policy.yaml
```

TrustGate 启动时解析 YAML → 构建内存索引（`Map<EntityType, PropertyDef[]>`），不依赖任何数据库。Schema 变更通过发版推进，发版时 TrustGate 热加载新定义。

### 6.4 审计与回放

```
MATCH (e:Entity {entity_id: "task:a1b2c3d4"})
      -[:HAS_PROVENANCE]->(prov:Provenance)
RETURN prov
ORDER BY prov.collected_at
```

一条实体在任何时刻的完整溯源链：一次 MATCH 遍历。无需 MySQL JOIN。

Delta 文件本身按 run 归档，支持全量回放——删图重建全量重跑所有 delta 文件即得到最终状态。

---

## 7. 写入流程（端到端）

```
采集适配产出 Delta 文件
         │
         ▼
┌─ TrustGate 逐条处理 ───────────────────────────┐
│                                                  │
│  ① 读 Schema 定义（内存）                         │
│  ② 字段类型校验                                   │
│  ③ 按 identity 查图（MATCH entity）               │
│  ④ 冲突检测（canonical 字段对比）                  │
│  ⑤ Trust Score 计算                              │
│  ⑥ 裁决：accepted / needs_review / rejected      │
│                                                  │
│  accepted → 开图事务：                            │
│    MERGE entity                                  │
│    MERGE property nodes + HAS_PROP               │
│    CREATE provenance                             │
│    COMMIT                                        │
│                                                  │
│  needs_review →                                  │
│    MERGE entity (if new)                         │
│    CREATE Review node + HAS_REVIEW               │
│    COMMIT                                        │
│                                                  │
│  rejected →                                      │
│    CREATE RejectedCandidate                      │
│    COMMIT                                        │
│                                                  │
└──────────────────────────────────────────────────┘
         │
         ▼
  返回 ack（accepted / needs_review / rejected 计数）
         │
         ▼
  采集适配推进 cursor
```

---

## 8. 与 v2.0 架构的对比

| 维度 | v2.0（MySQL Registry） | 本体入图 |
|------|------------------------|----------|
| 事实存储 | MySQL Registry（Entity/PropertyCell/RelationInstance 表） | 图数据库直写 |
| 属性模型 | property_cell 行 (entity_id, prop) | Property 节点 + HAS_PROP 边 |
| 关系存储 | RelationInstance 表 | 图边 |
| Provenance | FactProvenance 表，SQL JOIN | Provenance 节点，图遍历 |
| Candidate Ledger | MySQL candidate_record 表 | Candidate 节点（可选 SQLite） |
| Review Queue | MySQL review_task 表 | Review 节点 + HAS_REVIEW 边 |
| Schema | YAML → store/mysql 同步 | YAML → 内存加载 |
| 投影 | MySQL → 投影任务 → 图数据库 | 无（已在图中） |
| 图查询 | 延迟到投影任务完成后 | 写入即查 |
| TrustGate | MySQL 事务 | 图数据库事务（语义等价） |
| Cursor | MySQL handoff ack | Delta 文件级别 ack |

---

## 9. Phase 1 范围

**做：**

- Delta 文件格式定版 + parser
- 图数据模型建图（Entity + Property 节点 + Relation 边 + Provenance 节点）
- TrustGate 六步裁决适配图数据库读写
- 单实体 upsert / delete 写入链路
- 属性节点 upsert（含 COALESCE first_written_at）
- 冲突检测（canonical 同值跳过 + 异值进 Review）
- Provenance 边写入
- Delta 文件级别 ack + cursor 推进
- OAG business_graph_query 直读图数据库（替代 MySQL 查询）

**不做：**

- 多源 AssemblyPlan 编辑
- 属性信封方案（envelope）
- 复杂关系级联删除
- 跨租户查询
- Review Queue 完整 UI
- Schema 热加载自动化
- 全量回放工具

---

## 10. 核心决策记录

### [ADR-GI-001] 属性节点化，而非信封

- **Status**: Accepted
- **Context**: property_cell 模型要求每个属性有独立刷新时间。图上有两种实现：属性节点（每个属性独立节点 + HAS_PROP 边）和信封（entity 节点的 JSON 数组字段）。
- **Decision**: 采用属性节点方案。刷新一个属性 = 写一个属性节点，不碰 entity 节点；读侧通过索引优化消除遍历开销。
- **Consequences**: 写粒度最优（单属性独立事务），读 entity 详情需要一次多跳遍历（单次 MATCH 可覆盖全部属性节点，性能与行查询等价）。

### [ADR-GI-002] Delta 文件 upsert 为主模型

- **Status**: Accepted
- **Context**: 增量摄入需要表达 create / update / delete。传统方案拆成三个独立 action。
- **Decision**: upsert 覆盖 create 和 update——identity 命中则更新，未命中则创建。delete 独立声明。一个文件 = 一批原子摄入。
- **Consequences**: Delta 文件结构简单，与图数据库 MERGE 语义对齐。不产生"update 了一个不存在的实体"这种错误类。

### [ADR-GI-003] TrustGate 图事务替代 MySQL 事务

- **Status**: Accepted
- **Context**: v2.0 TrustGate 依赖 MySQL 事务保证 entity + provenance + quality_state 原子写入。
- **Decision**: 图数据库（Neo4j/FalkorDB）都支持 ACID 事务。一个 Cypher 事务内完成全部写入，语义等价 MySQL 事务。Candidate Ledger 不再需要 MySQL 持久化。
- **Consequences**: 去除 MySQL 依赖。图事务失败时整个 delta 文件重试（upsert 幂等保证安全）。

### [ADR-GI-004] handoff 候选与 Delta 文件是同一批次的两种载体名

- **Status**: Accepted
- **Context**: [采集适配] handoff `EntityCandidate/RelationCandidate`，本节入口是 Delta 文件。两端看似两种产物。
- **Decision**: 二者是同一批次的两个名字——候选批次的字段与 Delta 的 `entities/relations` 一一对应（见 §3.5 接缝 1）。不为实例 ETL 引入第二套序列化格式。
- **Consequences**: 采集适配与本体入图共用一套批次契约；离线通道落 Delta 文件，在线通道生成等价内存候选流。

### [ADR-GI-005] 在线虚拟化通道短路 TrustGate / 写图，不进 ETL 沉淀链路

- **Status**: Accepted
- **Context**: [采集适配] §4.5.2 有离线抽取 / 在线虚拟化两通道。虚拟化通道"不复制数据进来"。
- **Decision**: 实例 ETL 沉淀主线（候选→Delta→TrustGate→写图→cursor）只覆盖**离线抽取通道**。在线虚拟化通道 task 执行时实时拉、即用即弃，不落 Delta、不进 TrustGate、无 cursor。
- **Consequences**: ETL 主线语义干净（只管沉淀型数据）；实时/合规不落地的数据走虚拟化旁路，不污染图谱沉淀与增量游标。
