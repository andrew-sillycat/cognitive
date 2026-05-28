---
title: "§11 全链路追溯架构"
parent: dintal-harvest-architecture.md
---

# §11 全链路追溯架构

> 覆盖两条追溯链路：**本体演化追溯**（Schema 从何而来、被谁改过）和**查询溯源**（数据从哪来、到哪去、被谁用）。

---

## 1. 设计目标

| 目标 | 说明 |
|------|------|
| 本体可审计 | 每次 Schema 变更（增/删/改属性）记录 actor、reason、版本 diff |
| 数据可溯源 | 每条实体可追溯 origin（采集源）→ derivation（管线处理）→ mutation（审核/修正） |
| 查询可回放 | 用户提问 → 意图识别 → 查询执行 → 结果组装，全链路可视化 |
| 零外部依赖 | 纯内存 + 接口抽象，不引入 Kafka/ES/外部 tracing 系统 |

---

## 2. 系统定位与边界

```
┌─────────────────────────────────────────────────────────────┐
│                    dintal-harvest                             │
│                                                              │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐   │
│  │ trace/       │    │ schema_plan/ │    │ crawler/     │   │
│  │ ontology_    │◄───│ executor     │    │ indexer      │   │
│  │ trace.go     │    └──────────────┘    └──────┬───────┘   │
│  │              │                               │            │
│  │ query_       │◄──────────────────────────────┘            │
│  │ trace.go     │                                            │
│  └──────┬───────┘                                            │
│         │                                                    │
├─────────┼────────────────────────────────────────────────────┤
│         ▼                                                    │
│  ┌──────────────┐    ┌──────────────┐                        │
│  │ ontology/    │    │ ontology/    │    dintal-ontology      │
│  │ runtime/     │    │ provenance/  │                        │
│  │ evolver      │    │ provenance   │                        │
│  └──────────────┘    └──────────────┘                        │
└─────────────────────────────────────────────────────────────┘
```

**职责划分：**

| 包 | 层 | 职责 |
|----|---|------|
| `ontology/provenance` | Layer 0 | 单条实体的 Origin/Derivation/Mutation 记录 |
| `ontology/runtime` | Layer 0 | 本体演化执行（Evolver）、版本快照（Kernel.History） |
| `harvest/trace` | Layer 1 | 聚合追溯：本体演化时间线 + 查询全链路 |
| `cmd/harvest-trace` | 可视化 | Web 页面，展示追溯数据 |

---

## 3. 本体演化追溯

### 3.1 数据模型

```go
type OntologyChange struct {
    ID          string          // 变更唯一标识 (evo-001)
    VersionFrom string          // 源版本 (1.0)
    VersionTo   string          // 目标版本 (1.1)
    ChangeType  ChangeType      // add_property | remove_property | modify_property
    EntityType  string          // 被变更的实体类型
    Field       string          // 被变更的属性名
    Actor       string          // "system" | "agent:导师" | "user:数据架构师"
    Reason      string          // 变更原因
    AppliedAt   time.Time       // 生效时间
}
```

### 3.2 记录时机

```
Evolver.Evaluate(req)
    │
    ▼ Verdict = Approved
Evolver.ApplyApproved(result)
    │
    ▼
OntologyTracer.RecordFromEvolution(result, vFrom, vTo, actor)
```

每次本体演化（导师微调、用户请求、系统自动）通过 `RecordFromEvolution` 自动记录。

### 3.3 查询接口

| 方法 | 用途 |
|------|------|
| `List()` | 全量变更记录 |
| `ByVersion(v)` | 某版本的所有变更 |
| `ByEntityType(t)` | 某实体类型的演化历史 |

### 3.4 可视化方案

**图谱视图**（`cmd/harvest-trace`）：

- Canvas 绘制实体节点 + 关系边
- 节点大小 ∝ 属性数量
- 时间范围过滤（1h/12h/1d/1w/1m/全部）高亮有变更的实体
- 点击节点 → 侧边栏展示该实体的演化故事线（时间轴）
- 变更列表面板：按时间倒序展示所有变更

---

## 4. 查询溯源

### 4.1 数据模型（FullQueryTrace）

完整的查询溯源包含 5 层信息：

```go
type FullQueryTrace struct {
    ID        string
    Question  string          // 用户原始问题
    Timestamp time.Time
    Duration  time.Duration   // 总耗时
    Intent    IntentTrace     // ① 意图识别
    Plan      PlanTrace       // ② 查询规划
    Execution []StepTrace     // ③ 执行链
    Results   []ResultTrace   // ④ 结果溯源
    Stats     QueryStats      // ⑤ 统计
}
```

#### ① IntentTrace — 意图识别详情

```go
type IntentTrace struct {
    Entities    []EntityHit     // 命中实体（类型、名称、置信度）
    Properties  []string        // 命中属性
    Relations   []string        // 命中关系
    Operation   string          // list | lookup | traverse | compare | aggregate
    Constraints map[string]any  // 提取的约束条件
    Method      string          // rule_match | embedding | llm
    Confidence  float64
    Trace       []string        // 路由日志 (L1:rule_match → entity:召回→VehicleRecall → ...)
    Duration    time.Duration
}
```

#### ② PlanTrace — 查询规划 + OAG 表达式

```go
type PlanTrace struct {
    Steps    []PlanStepTrace  // 规划步骤
    Batches  int              // 可并行批次数
    Storages []string         // 涉及的存储系统
}

type PlanStepTrace struct {
    ID, Storage, Operation, EntityType string
    Fields     []string
    Filters    map[string]any
    DependsOn  []string
    OAGExpr    string  // 人类可读的 OAG 查询表达式
}
```

OAG 表达式示例：
- `Registry.Query(VehicleRecall, {brand=宝马}, fields=[*], limit=20)`
- `Graph.Traverse(VehicleTrim, id=trim-001, rel=has_recall, dir=outgoing, depth=1)`
- `RAG.Search("宝马召回", topK=5)`

#### ③ StepTrace — 执行链

```go
type StepTrace struct {
    StepID        string
    Storage       string          // registry | graphstore | ragflow | obs
    Operation     string
    Duration      time.Duration
    ResultCount   int             // 返回数量
    FilteredCount int             // 被质量过滤的数量
    Error         string
    CacheHit      bool
}
```

#### ④ ResultTrace — 结果溯源

```go
type ResultTrace struct {
    EntityID   string
    EntityType string
    Properties map[string]any
    Quality    string                   // verified | unverified | rejected
    RagRef     string                   // RAG 文档引用
    Provenance *provenance.Provenance   // Origin + Derivation
    Mutations  []*provenance.Mutation   // 审核/修正记录
}
```

#### ⑤ QueryStats — 统计摘要

```go
type QueryStats struct {
    TotalDuration, IntentDuration, PlanDuration, ExecDuration time.Duration
    TotalEntities, FilteredEntities, ReturnedEntities int
    PropertyCoverage float64                  // 返回属性数 / 实体总属性数
    StorageBreakdown map[string]time.Duration // 各存储耗时
    QualityDist      map[string]int           // verified/unverified/rejected 分布
}
```

### 4.2 溯源链路（完整 5 层）

```
用户问题: "宝马有哪些召回？"
    │
    ▼ ① 意图识别 (5ms, rule_match L1)
┌─────────────────────────────────────┐
│ 命中实体: VehicleRecall (召回) [0.9] │
│ 命中属性: brand                      │
│ 操作: list                           │
│ 约束: {brand: "宝马"}               │
│ Trace: L1:rule_match → entity:召回→  │
│        VehicleRecall → op:有哪些→list│
└───────────────┬─────────────────────┘
                │
                ▼ ② 查询规划 (1 batch, 1 storage)
┌─────────────────────────────────────┐
│ Step s1:                             │
│   Registry.Query(VehicleRecall,      │
│     {brand="宝马"}, fields=[*],      │
│     limit=20)                        │
└───────────────┬─────────────────────┘
                │
                ▼ ③ 执行链
┌─────────────────────────────────────┐
│ s1: registry.get (8ms)               │
│   命中 4 条, 过滤 1 条(rejected)     │
│   → 返回 3 条                        │
└───────────────┬─────────────────────┘
                │
                ▼ ④ 结果溯源 (per entity)
┌─────────────────────────────────────┐
│ 2025-RC-001 宝马 X3 [verified]       │
│   Origin: samr-recall-main           │
│   Pipeline: harvest-recall v1.0      │
│   Confidence: 0.95                   │
│   Mutations: [审核通过 by reviewer]   │
├─────────────────────────────────────┤
│ 2025-RC-003 宝马 5系 [verified]      │
│   Origin: samr-recall-main           │
│   ...                                │
└───────────────┬─────────────────────┘
                │
                ▼ ⑤ 统计
┌─────────────────────────────────────┐
│ 命中率: 3/4 (75%)                    │
│ 属性覆盖: 67%                        │
│ 质量分布: verified=2, unverified=1   │
│ 存储耗时: registry=8ms              │
└─────────────────────────────────────┘
```

### 4.3 与 ontology/provenance 的关系

| 层 | 记录内容 | 粒度 |
|----|---------|------|
| `ontology/provenance.Provenance` | 单条实体的来源（Origin）和派生（Derivation） | 实体级 |
| `ontology/provenance.Mutation` | 单条实体的变更操作（审核、修正） | 操作级 |
| `harvest/trace.QueryTrace` | 一次查询的完整链路（意图→查询→结果→溯源） | 请求级 |

`QueryTrace.Results[].Provenance` 引用 `ontology/provenance.Provenance`，形成跨层关联。

---

## 5. 与周边系统的接口关系

### 5.1 接口矩阵

```
┌──────────────┐         ┌──────────────┐         ┌──────────────┐
│ dintal-km    │         │ harvest/trace│         │ dintal-claw  │
│ (RAG 入库)   │◄────────│              │────────►│ (Tool 注册)  │
└──────────────┘         └──────┬───────┘         └──────────────┘
                                │
                    ┌───────────┼───────────┐
                    ▼           ▼           ▼
            ┌──────────┐ ┌──────────┐ ┌──────────┐
            │ontology/ │ │ontology/ │ │ontology/ │
            │runtime   │ │registry  │ │provenance│
            └──────────┘ └──────────┘ └──────────┘
```

### 5.2 接口详情

| 调用方 | 被调用方 | 接口 | 数据流 |
|--------|---------|------|--------|
| `harvest/trace` | `ontology/runtime.Evolver` | `Evaluate()` / `ApplyApproved()` | 本体变更请求 → 变更结果 |
| `harvest/trace` | `ontology/runtime.Kernel` | `Current()` / `History()` | 读取当前/历史版本快照 |
| `harvest/trace` | `ontology/provenance` | `Provenance` struct | 查询结果中引用实体溯源 |
| `cmd/harvest-trace` | `harvest/trace.OntologyTracer` | `List()` / `ByEntityType()` | 可视化读取变更数据 |
| `cmd/harvest-query-trace` | `harvest/trace.QueryTracer` | `Record()` / `List()` / `Get()` | 查询溯源记录与回放 |
| `cmd/harvest-query-trace` | `intent.Router` | `Route(query)` | 意图识别 → IntentTrace |
| `cmd/harvest-query-trace` | `intent/planner.Planner` | `Plan(intent)` | 生成 ExecutionPlan → PlanTrace |
| `cmd/harvest-query-trace` | `trace.FormatOAG()` | `FormatOAG(step)` | QueryStep → OAG 表达式 |
| `schema_plan/executor` | `harvest/trace.OntologyTracer` | `RecordFromEvolution()` | 演化执行后自动记录 |
| `harvest/trace` | `dintal-km` (HTTP) | `km.KMClient` | RAG 入库时记录 RagRef |

### 5.3 与 dintal-agentops / dintal-traces 的区别

| 系统 | 追溯对象 | 用途 |
|------|---------|------|
| **dintal-agentops** (Langfuse) | LLM 调用链（prompt/completion/token） | AI 可观测性 |
| **dintal-traces** | 分布式服务调用链（HTTP/gRPC span） | 微服务 APM |
| **harvest/trace** | 数据血缘（本体演化 + 数据溯源） | 数据治理 |

三者互补，不重叠。harvest/trace 关注的是**数据从哪来、Schema 为什么变**，而非调用性能或 LLM token 消耗。

---

## 6. 可视化服务

### 6.1 部署

```bash
go run ./cmd/harvest-trace/
# http://localhost:9901
```

### 6.2 API

| 端点 | 方法 | 功能 |
|------|------|------|
| `/` | GET | 可视化页面（嵌入式 HTML） |
| `/api/graph` | GET | 返回实体图谱 + 关系边 + 变更记录 |
| `/api/timeline?entity=X` | GET | 返回指定实体的演化时间线 |

### 6.3 前端交互

**本体演化页面** (`cmd/harvest-trace`, :9901)：
- **图谱节点**: 圆形，大小 ∝ 属性数，绿色=有变更，紫色=无变更
- **时间过滤**: 6 档按钮，筛选指定时间范围内有变更的实体
- **变更列表**: 右上角面板，按时间倒序展示变更摘要
- **故事线侧栏**: 点击节点展开，展示该实体从 v1.0 到当前的完整演化历程

### 6.4 查询溯源可视化

```bash
go run ./cmd/harvest-query-trace/
# http://localhost:9902
```

| 端点 | 方法 | 功能 |
|------|------|------|
| `/` | GET | 可视化页面 |
| `/api/traces` | GET | 返回所有历史查询溯源 |
| `/api/trace/:id` | GET | 返回单条查询的完整溯源链 |
| `/api/analyze` | POST | LLM 分析结果回填（body: `{id, analysis}`) |

**前端布局**：
- **左侧**: 历史查询列表（可点击回放）
- **右侧**: 垂直流程图，展示选中查询的 7 层溯源链
  - 问题 → 意图识别 → 查询规划(OAG) → 执行链 → 结果溯源 → 回答组装 → 统计 → 规则分析 → LLM 深度分析

### 6.5 OAG 查询表达式

`trace.FormatOAG(step)` 将 `planner.QueryStep` 转为人类可读表达式：

| Storage | 示例 |
|---------|------|
| registry | `Registry.Query(VehicleRecall, {brand=宝马}, fields=[*], limit=20)` |
| graphstore | `Graph.Traverse(VehicleTrim, id=trim-001, rel=has_recall, dir=outgoing, depth=1)` |
| ragflow | `RAG.Search("宝马召回", topK=5)` |
| obs | `OBS.GetFile(url=<from s1>)` |
| rule_engine | `Rule.compare(fields=[guide_price, actual_price])` |

---

## 7. LLM 回填分析方案

### 7.1 架构约束

harvest 禁止 import LLM SDK。分析能力通过**数据开放 + 外部回填**实现：

```
harvest (数据层)                DinTalClaw (LLM 层)
                               
GET /api/traces ──────────────→ 定时扫描低分/异常 trace
                                    │
                                    ▼ 调用 LLM 分析
                                    │
POST /api/analyze ←────────────── 回填 LLMAnalysis
```

### 7.2 双层分析模型

| 层 | 触发 | 方式 | 延迟 |
|----|------|------|------|
| **规则分析** (`trace.Analyze`) | 实时，trace 记录时自动执行 | 模式匹配（置信度/命中率/耗时） | <1ms |
| **LLM 深度分析** (`LLMAnalysis`) | 异步，DinTalClaw 定时回填 | 大模型语义分析 | 秒级 |

### 7.3 LLMAnalysis 数据结构

```go
type LLMAnalysis struct {
    Summary     string    // 一句话总结
    Issues      []string  // 发现的问题
    Suggestions []string  // 改进建议
    Score       int       // 质量评分 0-100
    AnalyzedAt  time.Time // 分析时间
    Model       string    // 使用的模型 ID
}
```

### 7.4 回填接口

```
POST /api/analyze
Content-Type: application/json

{
  "id": "qt-001",
  "analysis": {
    "summary": "意图识别准确但回答缺少影响数量汇总",
    "issues": ["未聚合 affected_count 字段", "缺少时间范围限定"],
    "suggestions": ["增加聚合步骤计算总影响数", "默认限定近1年数据"],
    "score": 65,
    "model": "claude-sonnet-4-20250514"
  }
}
```

### 7.5 DinTalClaw 侧调用流程

1. 定时任务扫描 `GET /api/traces`，筛选 `llm == null` 且规则分析有 warning/error 的 trace
2. 构造 prompt：将 trace 的 question + intent + plan + results + answer 序列化为上下文
3. 调用 LLM 分析回答质量、链路效率、改进方向
4. `POST /api/analyze` 回填结果
5. 页面自动展示"🤖 LLM 深度分析"节点

---

## 8. 扩展规划

| 阶段 | 能力 | 状态 |
|------|------|------|
| Phase 1 | 本体演化追溯 + 图谱可视化 | ✅ 已实现 |
| Phase 2 | 查询溯源可视化（独立页面） | ✅ 已实现 |
| Phase 2.5 | LLM 回填分析（双层分析模型） | ✅ 已实现 |
| Phase 3 | 持久化（MySQL 存储变更记录） | 待实现 |
| Phase 4 | 与 dintal-agentops 联动（LLM 调用 → 本体变更关联） | 待规划 |
