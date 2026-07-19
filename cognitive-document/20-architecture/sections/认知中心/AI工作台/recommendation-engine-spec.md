# 推荐引擎规格 · Recommendation Engine（指标探查为首个能力）

> Status: draft
> Owner: Backend Agent → PLM 评审
> 关联：`ai-workbench.md §6`（discover-metrics 接口）、`metric-card-spec.md` T-016（指标卡渲染）、`business-map-capability-spec.md`（能力清单）
> 模块：`dintal-harvest/cognitive/recommend/`（新建子包）

---

## 0. 为什么要这份规格

当前 `DiscoverMetrics`（指标推荐）是埋在 `cognitive/ai_workbench_metrics.go` 里的一堆确定性 if-else：只看上传文档列名、confidence 写死、没用上本体语义轴、没用已有指标关联、不可发现、不可追溯、不可换实现。

而**推荐能力未来会有很多**（指标推荐、关系推荐、缺口推荐、口径补全、维度推荐…），它们共享同一套问题：从哪取信号、用什么算法、实时还是周期算、结果怎么落库。若每个都像现在这样埋成 service 函数，必然架构腐化。

本规格定义一个**统一推荐引擎框架**：推荐 = 探针（Probe）按信号产出候选 → 引擎编排 → 经 ChangeProposal 确认落库。**指标探查（Metric Exploration）是第一个落地能力**，用它验证框架。

---

## 1. 核心概念（三层）

```
RecommendationEngine（引擎：编排 + 缓存 + 可追溯）
   │  按 capability 调度一组 Probe，合并/去重/排序候选
   ▼
Probe（探针：一个推荐算法单元）
   │  输入 RecommendContext（数据+本体+已有定义），输出 []Candidate
   │  声明自己是 realtime 还是 batch、resolved_by(structural/analogy/data/llm)
   ▼
Candidate（候选：带 confidence + evidence + resolved_by，不落库）
      → 打包 ChangeProposal → confirm → owning context 写入
```

| 概念 | 职责 | 例子 |
|---|---|---|
| `RecommendationEngine` | 按 capabilityID 选 probe 集、并发跑、合并去重排序、缓存 batch 结果 | 单例，跨能力复用 |
| `Probe` | 一个算法单元，纯函数式：`Run(ctx, RecommendContext) []Candidate` | 数值列聚合探针、术语类比探针、基数分析探针 |
| `RecommendContext` | 探针的统一输入：本体快照 + 实例数据访问 + 已有定义 + 上传文档 + 目标(实体/文档 ids) | — |
| `Candidate` | 统一候选信封：kind + payload + confidence + resolved_by + evidence | metric / relation / gap 候选 |
| `Recommender`(capability) | 一类推荐 = 一组 probe + 一个候选 kind + 一个落库目标 | 指标探查 = 度量/维度探针 → term_registry |

**关键：指标推荐 = 一个 Recommender 能力**，注册进平台技术能力清单（与对象查取/推理解释同级，跨行业通用），不是某行业包的业务能力。

---

## 2. 数据访问面（推荐能查什么）

探针通过 `RecommendContext` 拿到**只读**数据访问，三个来源，全部走现有接口，不新开 DB 连接：

| 来源 | 接口 | 取什么 | 现状 |
|---|---|---|---|
| **本体定义** | `SnapshotProvider.CurrentModel()` | EntityType/Property(Type/Supply/Shape/Scope)/Relation/已有 Capability | ✅ 已有 |
| **实例数据** | `OAGClient.BusinessGraphQuery` | object_search 取样本、neighborhood 取关系、evidence_lookup 取溯源 | ✅ 已有（无聚合原语，见下） |
| **已有定义** | `VocabularyService` + model.Logic | 已确认的指标/术语、derived property 的 logic_ref | ✅ 已有 |
| **上传文档** | session documents（§5） | CSV 列+样本、spec_doc 正文 | ✅ 已有 |

**缺口**：OAG 无聚合/range/timeseries 原语（只有 lookup/search/neighborhood/traverse）。所以"读数据算分布/基数"这类**需要扫全量实例**的探针，只能：
- (a) 用 object_search 取**样本**做近似（实时，置信度标"采样估计"）；
- (b) 走**周期预计算**，结果缓存（见 §5）。

---

## 3. 算法清单（按信号源 + 确定性分层）

每个算法 = 一个 Probe。分四层，越往下越依赖外部/越不确定，`resolved_by` 据实标注。

### L0 结构挖掘（确定性，无 LLM，无需读实例数据）—— 必做

| # | 算法 | 输入信号 | 产出 | confidence 依据 |
|---|---|---|---|---|
| L0-1 | **派生属性收编** | property `Supply=derived` + logic_ref | 已知指标（直接收编，非新推） | 0.95（本体已声明） |
| L0-2 | **数值列聚合** | property `Type∈{int,float,number}` 或文档列 measure_basis | COUNT/SUM/AVG 度量候选 | 0.6 基线 +主实体0.15 +时间维0.1 |
| L0-3 | **时序度量** | property `Shape∈{windowed,series_ref}` | 可聚合度量 + 同环比候选 | 0.8 |
| L0-4 | **类型级知识落点** | property `Scope=type` | 指标挂载点（T-016 §10：scope=type derived） | 0.85 |
| L0-5 | **关系维度路径** | model.Relations（source=选中实体） | 下钻维度 `{name,path,kind=relation}` | 0.9 |
| L0-6 | **聚合方式推断** | 列名规则（率→AVG/金额→SUM/默认COUNT） | 度量的 aggregation 字段 | 规则级 |
| L0-7 | **文档列补充** | 本体没有、仅文档有的列 | 列名规则推 suggested_role | 0.6（弱信号） |

### L1 类比与关联（确定性，读已有定义，不读实例）—— 做

| # | 算法 | 输入 | 产出 |
|---|---|---|---|
| L1-1 | **术语类比推荐** | 术语库已有 metric + 结构相似实体 | "A 有逾期数 → 结构相似的 B 也建议逾期数"，附 `based_on` |
| L1-2 | **共现挖掘** | 多文档/多实体共同出现的列模式 | 跨实体复用的指标模板 |
| L1-3 | **谱系扩展** | 已有原子指标 | 派生对比/推断层指标（同比/环比/占比） |

### L2 数据探查（确定性，**读实例数据**，重）—— 周期算或采样

| # | 算法 | 读什么 | 产出 | 计算模型 |
|---|---|---|---|---|
| L2-1 | **基数分析** | 列 distinct 值数 | 区分维度 vs 枚举 vs 度量（高基数→ID/度量，低基数→维度） | 采样实时 / 全量周期 |
| L2-2 | **分布分析** | 列值分布 | 选聚合方式（偏态→中位数，均匀→均值） | 周期 |
| L2-3 | **空值率/质量** | 列 null 率 | 候选可信度下调 + 缺口提示 | 周期 |
| L2-4 | **相关性** | 列间相关 | 提示可能的对比/比率指标 | 周期 |

### L3 语义精修（LLM，**归框架**，harvest 不调）—— 实时（依赖会话输入），接口预留

| # | 算法 | 做什么 |
|---|---|---|
| L3-1 | **口径文本解析** | 读 spec_doc 正文，抽口径定义 → 校准候选 calc |
| L3-2 | **人话命名** | 候选指标名润色 |
| L3-3 | **候选排序去重** | 语义层面合并近义候选、排优先级 |

> L3 由 harvest 产出 L0/L1/L2 候选 + 结构化上下文，**经接口**交框架 LLM 精修。harvest 不 import LLM SDK（CLAUDE.md 红线）。
> **计算模型**：L3 虽调 LLM（成本高），但输入是本次上传文档 + 本次候选 → **属实时**（`ProbeRealtime`），不进批。见 §5。

---

## 4. 算法放哪（模块归属）

**新建子包 `dintal-harvest/cognitive/recommend/`**，自包含、可被任意能力复用：

```
cognitive/recommend/
├── engine.go            # RecommendationEngine：编排 + 合并去重排序 + 缓存读
├── probe.go             # Probe 接口 + RecommendContext + Candidate + ProbeRegistry
├── context.go           # RecommendContext 构造（包装 snapshot/oag/vocab/docs 只读访问）
├── probes_metric_l0.go  # L0 结构挖掘探针（7 个）
├── probes_metric_l1.go  # L1 类比关联探针（3 个）
├── probes_metric_l2.go  # L2 数据探查探针（4 个，batch）
├── refiner.go           # L3 Refiner 接口（LLM 归框架，nil 时退化）
├── store.go             # RecommendationStore：batch 探针结果缓存（内存，可换）
└── scheduler.go         # 周期探针调度（goroutine + cron，见 §5）
```

**依赖方向（守 CLAUDE.md 单向）：**
```
recommend → ontology/schema + cognitive 的 OAGClient/SnapshotProvider 接口
recommend ✗ 不 import LLM SDK（L3 走 Refiner 接口，实现在框架侧）
ai_workbench → recommend（调用，把 Candidate 适配成 T-016 metric 卡）
```

**为什么独立子包不放 ai_workbench**：推荐引擎跨能力复用（关系推荐/缺口推荐未来都用它），不该耦合在熔炉坊会话逻辑里。`ai_workbench_metrics.go` 退化为**适配层**：调 `recommend.Engine.Recommend(metricCapability, ctx)` → 把 `Candidate` 转成 T-016 metric 卡 + §6 candidates。

**能力注册**：指标探查作为技术能力注册进 `PlatformCapabilityService`（新增 category `analysis`），T-012 推理中心能观测到它、看它的执行记录。

---

## 5. 实时计算 vs 周期计算（核心架构决策）

**两者都要，按 Probe 自声明的 `Kind` 分流。**

```go
type ProbeKind int
const (
    ProbeRealtime ProbeKind = iota // 同步算，请求时返回（L0/L1：只读本体+已有定义，毫秒级）
    ProbeBatch                     // 周期预计算，结果入缓存，请求时读缓存（L2：扫全量实例，秒级以上）
)
```

**两者都要，分流轴 = 「输入是否依赖本次会话意图」，不是「成本轻重」。**

判定：候选的输入若依赖**本次会话**（这次上传的文档 + 这次选中的实体），缓存救不了，必须**实时**当场算——哪怕它调 LLM 有秒级延迟。候选的输入若是**跨会话稳定的实例总体事实**（某列在全量实例里的基数/分布），则**周期**预计算入缓存，实时取用。

```go
type ProbeKind int
const (
    ProbeRealtime ProbeKind = iota // 输入依赖本次会话 → 触发即算（L0 结构 / L1 类比 / L3 语义精修）
    ProbeBatch                     // 输入是跨会话稳定的实例总体事实 → 周期预计算入缓存（L2 数据画像）
)
```

| | 实时探针（L0 / L1 / **L3**） | 周期探针（L2 数据画像） |
|---|---|---|
| 输入依赖 | 本次上传文档 + 本次选中实体（会话独有） | 实例总体（跨会话稳定，与本次上传无关） |
| 触发 | FDE 点「发现指标」即时跑 | 调度器按 cron 预跑，写 `RecommendationStore` |
| 延迟 | L0/L1 毫秒级；L3 调 LLM 秒级（交互式发现可接受，像对话） | 扫全量实例，重，不能塞进交互请求 |
| 返回 | 同步，当场出候选 | 读最近一次缓存（标 `computed_at`）；语义分析实时**取用**画像 |
| 缺数据时 | 直接算 | 缓存未命中 → 标 "pending，下次周期产出"，不阻塞实时候选 |

> 注意：**L3 语义精修虽调 LLM（成本高），仍属实时**——因为它针对本次上传的口径说明文档和本次候选，没有缓存可命中。切分轴是「依赖会话输入与否」，不是成本。

**调度基建（当前 harvest 没有，需新建）：**
- `RecommendationScheduler`：`goroutine + robfig/cron`（CLAUDE.md 指定，禁 Redis/Celery）
- 启动时注册所有 batch 探针的 cron 表达式（如基数分析每日一次）
- 每次跑：遍历活跃 model_pack 的实体 → 跑 batch 探针 → 结果写 `RecommendationStore`
- 装配在 `cmd/cognitive-server`：随服务起一个调度 goroutine

**引擎合并逻辑**：`Recommend()` = 实时探针同步结果 + batch 探针缓存结果，按 confidence 合并去重排序，统一返回。实时与周期结果在候选里用 `resolved_by` + `computed_at` 区分，前端可见。

---

## 6. 端到端流程

```
FDE 熔炉坊点「发现指标」(选实体 + 文档)
   │
   ▼ ai_workbench_metrics.go（适配层）
RecommendContext{snapshot, oag(只读), vocab, docs, entityIDs}
   │
   ▼ recommend.Engine.Recommend("metric_exploration", ctx)
   ├── 实时探针 L0/L1 同步跑 ──────────┐
   ├── 读 RecommendationStore 缓存(L2) ─┤→ 合并/去重/排序 → []Candidate
   └── (可选) Refiner.Refine(候选,上下文) ┘   每条带 resolved_by + confidence + evidence
   │
   ▼ 适配成 T-016 metric 卡 + §6 candidates（一卡一指标）
   │
   ▼ 打包 ChangeProposal（pending，不落库）
   │
   ▼ confirm → owning context（VocabularyService）写术语库
   
旁路：RecommendationScheduler（cron）周期跑 L2 探针 → 写 RecommendationStore
```

---

## 7. 接口契约（Go）

```go
// Probe 一个推荐算法单元。
type Probe interface {
    ID() string
    Kind() ProbeKind                                  // realtime | batch
    ResolvedBy() string                               // structural | analogy | data | llm
    Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error)
}

// RecommendContext 探针统一只读输入。
type RecommendContext struct {
    Model     *schema.OntologyModel  // 本体定义
    Query     ReadOnlyQuery          // 实例数据只读访问（包 OAGClient）
    Vocab     TermLookup             // 已有术语/指标
    Documents []*WorkbenchDocument   // 上传文档
    EntityIDs []string               // 目标实体
    Cache     RecommendationStore    // batch 结果读
}

// Candidate 统一候选信封。
type Candidate struct {
    Kind       string         // metric | dimension | relation | gap ...
    Payload    map[string]any // kind 专属（metric 即 T-016 MetricCardPayload 字段）
    Confidence float64
    ResolvedBy string         // 可追溯：哪个探针/哪层产出
    Evidence   []Evidence
    ComputedAt string         // batch 候选带计算时间；realtime 为空
}

// Recommender 一类推荐能力 = 一组探针 + 候选 kind + 落库目标。
type Recommender struct {
    CapabilityID string
    Probes       []Probe
    WriteTarget  string  // term_registry | ontology ...
}

// Refiner L3 语义精修，实现在框架侧（LLM）。nil 时引擎退化到 L0/L1/L2。
type Refiner interface {
    Refine(ctx context.Context, cands []Candidate, rc *RecommendContext) ([]Candidate, error)
}
```

---

## 8. 红线（守 CLAUDE.md + 既有契约）

1. **LLM 归框架**：recommend 子包不 import LLM SDK；L3 走 `Refiner` 接口，实现在 DinTalClaw runtime。
2. **不直接落库**：候选只产出，经 ChangeProposal → confirm 写入；引擎/探针结构上不持有 Registry 写接口。
3. **数据只读**：`RecommendContext.Query` 只暴露 OAG 查询，无写原语。
4. **调度内化**：周期计算用 goroutine + robfig/cron，禁 Redis/Celery/外部队列。
5. **可追溯**：每条候选带 `resolved_by` + `confidence`（+ batch 的 `computed_at`），T-012 推理中心可观测。
6. **可换实现**：探针是 adapter，新算法 = 加 Probe 注册，引擎零改动；规格化能力（指标探查）的探针集可按 model_pack 配置。

---

## 9. 落地阶段（每步可独立验证、可回退）

| 阶段 | 范围 | 验证 |
|---|---|---|
| **P1 框架骨架** | `recommend/` 子包：Probe/Context/Candidate/Engine/Registry 接口 + 空引擎 | 单测：注册 probe → Recommend 返回合并结果 |
| **P2 L0 结构挖掘** | 7 个 L0 探针；ai_workbench_metrics 改为调 Engine；指标质量从"列名拼接"→"读本体语义轴" | 单测：derived 收编 / 数值列聚合 / 关系维度 / 动态 confidence |
| **P3 能力注册** | 指标探查注册进 PlatformCapabilityService（category=analysis），带 resolved_by | T-012 能力清单能看到 |
| **P4 L1 类比** | 3 个 L1 探针，接 VocabularyService，实现"原有指标推新指标" | 单测：术语类比 + based_on |
| **P5 调度 + L2** | RecommendationScheduler(cron) + RecommendationStore + 4 个 L2 探针；cmd 装配调度 goroutine | 单测：batch 探针写缓存 → 实时合并读缓存 |
| **P6 L3 接口预留** | 定义 Refiner 接口，引擎 nil 退化；等框架接 LLM | 单测：nil Refiner 退化到 L0/L1/L2 |

**P1+P2 是地基**，先做；P3 让它成一等公民；P4 补类比；P5 才引入周期计算复杂度；P6 等框架。

---

## 10. 待 PLM 拍板

1. **layer 语义**：T-016 四层谱系（atomic/aggregation/comparison/inference）vs ai-workbench.md §6 知识等级（L0-L4）—— 本规格用 T-016，请确认废弃 §6 的 L 等级。
2. **confirm 粒度**：现走 `/proposals/{id}/confirm` 批量 + selected_candidates 按条。T-016 §12 想要 `/metrics/{id}/confirm` 单条。二选一。
3. **batch 探针 cron 频率**：基数/分布分析多久跑一次（日/周）？依赖实例数据更新频率。
4. **能力 category**：`analysis` 作为平台能力新分类是否合适，还是并入既有分类。
