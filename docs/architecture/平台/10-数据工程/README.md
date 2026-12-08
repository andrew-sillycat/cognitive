---
title: 10-数据工程 · 采集到入库的契约与缺口
status: Active
version: v2.0
designed_at: 2026-08-05
last_updated: 2026-08-05
role: 自包含正文 — 数据链路的唯一定义处
code: cognitive-backend/{supplyruntime,collector,factingestion}
---

# 10 · 数据工程

外部内容变成可信事实的全链路：**采集 → 抽取 → 归一 → 入库 → 消费**。

本格承担的不变式强制点：I-1 统一信封 `●`、I-2 结论必带证据 `●`、I-3 接入即纳管 `●`、I-4 观测≠实体 `●`、I-8 模态契约 `●`。

---

## 第一部分 · 采集与供给运行时

代码位置：`cognitive-backend/supplyruntime` + `collector`

### 1. 职责与边界

**做什么**

- 采集任务调度与游标推进（增量）
- Sidecar Skill 执行（抽取由外部技能完成）
- 原始证据留存
- 输出契约校验（候选必须带可定位证据）
- 溯源上下文构造（origin + derivation 双段）
- 文件目录采集与分类画像

**不做什么**

- 不做身份解析与冲突裁决 —— 归第二部分，**两处裁决点不得互相代偿**
- 不做爬虫 —— 源必须是被授权的系统或文件
- 不直接写本体 —— 只经交接客户端

### 2. 控制器与六个注入接口

```go
// supplyruntime/controller.go
type SkillManifestStore interface { ... }   // :10
type SidecarRunner interface { ... }        // :14  外部抽取技能执行器
type RawEvidenceStore interface { ... }     // :18  原始件留存
type FactHandoffClient interface { ... }    // :22  → 事实入库
type CursorStore interface { ... }          // :26  增量游标
type RunStore interface { ... }             // :31  运行实例

func NewController(manifests, runner, rawStore, handoff,
    cursors, runs, cfg ControllerConfig) *SupplyRuntimeController   // :51
func (c *SupplyRuntimeController) Run(ctx context.Context,
    task CollectionTask) (SupplyRun, error)                          // :58
```

**`Run` 是唯一入口**，内部顺序固定（行号即执行序）：

| 序 | 步骤 | 行号 |
|---|---|---|
| 1 | `precheck(task)` | :125 |
| 2 | `validateManifest(task, manifest)` | :150 |
| 3 | `buildRequest(...)` 构造 Skill 请求（含游标） | :160 |
| 4 | Sidecar 执行 | :58 内 |
| 5 | `persistRawEvidence(...)` **先落原始件** | :182 |
| 6 | `buildHandoff(...)` 组装交接 | :194 |
| 7 | `buildProvenanceContext(...)` 逐候选构造溯源 | :208 |
| 8 | 失败则 `failRun(...)` | :222 |

**第 5 步在第 6 步之前，这个顺序是 I-2 的基础**：原始件先落库拿到引用，候选的证据引用才有可解析的目标。颠倒顺序会产生指向不存在对象的证据链。

### 3. 证据锚点契约

```go
// supplyruntime/types.go
type EvidenceRef struct {                        // :156
    FieldPath        string
    RawItemID        string
    EvidenceLocation EvidenceLocation
}

type EvidenceLocation struct {                   // :162
    MediaType      string
    CSSSelector    string   // 网页
    JSONPath       string   // 结构化 API
    PageBBox       string   // PDF / 图像版面
    TimestampRange string   // 音视频
    CellRef        string   // 表格
    TextSpan       []int    // 纯文本
}
```

**六种模态锚点各有独立字段，且校验强制至少命中一种**：

```go
// supplyruntime/validator.go
type ContractValidator struct{}                                    // :5
func (v ContractValidator) Validate(req SkillRunRequest,
    result SkillRunResult) error                                   // :7
func validateEntityCandidate(index int, cand EntityCandidate,
    rawItems map[string]RawItem, contract OutputContract) error    // :49
func validateRelationCandidate(...)                                // :69
func validateCandidateEvidence(prefix, rawItemID string,
    refs []EvidenceRef, rawItems map[string]RawItem,
    contract OutputContract) error                                 // :89
func hasAnchor(loc EvidenceLocation) bool                          // :119
```

**这是全平台目前最接近 E3 的一处不变式强制点。** I-2 不是靠流程约定，而是**契约校验器在交接前拦下无锚点的候选**。`rawItems` 映射校验保证引用的原始件真实存在。

### 4. 溯源双段结构

```go
type ProvenanceContext struct {       // :179
    Origin     ProvenanceOrigin      // 从哪来
    Derivation ProvenanceDerivation  // 怎么得出的
}

type ProvenanceOrigin struct {        // :184
    SourceID, RawItemID, OSSPath string
    EvidenceLocation EvidenceLocation
    CollectedAt time.Time
}

type ProvenanceDerivation struct {    // :192
    Pipeline, ExtractorVersion, OntologyVersion string
    ModelID, PromptHash string
    Confidence float64
    TraceID string
    InputHash, OutputHash string
    DerivedAt time.Time
}
```

**`Derivation` 含 `ModelID` + `PromptHash` + `InputHash` + `OutputHash`** —— 这四项合起来使 LLM 抽取结果可复现审计：同一模型同一提示同一输入应得同一输出哈希。**这是把非确定性抽取纳入确定性审计的正确做法**，也是本平台少见的、比战略材料主张更扎实的实现。

必须区分清楚：**AST 解析是确定性的，LLM 语义抽取是非确定性的。** 本结构不消除非确定性，它做的是让非确定性结果可被审计与复现校验。

### 5. 交接契约

```go
type HandoffCandidate struct {                   // :205
    EntityCandidate   *EntityCandidate
    RelationCandidate *RelationCandidate
    ProvenanceContext ProvenanceContext   // 必填，非指针
}

type HandoffRequest struct {                     // :211
    RunID      string
    TaskID     string
    Candidates []HandoffCandidate
}

type HandoffAck struct {                         // :217
    Durable   bool     // ← 交接是否已持久
    HandoffID string
}
```

**`ProvenanceContext` 是值类型而非指针 —— 结构上无法省略。** 这是好设计：候选可以是实体或关系（两个指针二选一），但溯源永远必填。

**`HandoffAck.Durable` 是背压与重试的依据**：为 false 时上游必须重投，不得推进游标。

**`HandoffRequest` 没有 tenant_id** —— 见第 7 节缺口 G5-1。

### 6. 候选结构

```go
type EntityCandidate struct {                    // :130
    CandidateID    string
    EntityType     string
    Props          map[string]any
    Confidence     float64
    RawItemID      string
    EvidenceRefs   []EvidenceRef
    EntityID       string
    LifecycleState string
    ReviewDecision string
}
```

**`EntityCandidate` 没有声明哪些字段是身份字段** —— 这是下游默认身份提取器用全属性的根因，见第二部分缺口 G2-4。**修法应在本单元补身份声明，而不是在下游猜得更聪明。**

### 7. 采集侧现状核定

| 项 | 结论 | 证据 |
|---|---|---|
| 采集编排八步 | 已实现 | 【代码】`controller.go:58-238` |
| 原始件先落再交接 | 已实现，顺序正确 | 【代码】`:182` 在 `:194` 之前 |
| **证据锚点强制校验** | **已实现，六模态** | 【代码】`validator.go:7/49/69/89/119` |
| 溯源双段（含模型/提示哈希） | 已实现 | 【代码】`types.go:179-203` |
| 交接持久确认 | 已实现 | 【代码】`types.go:217` |
| 增量游标 | 已实现 | 【代码】`types.go:5/16`、`controller.go:160` |
| 契约校验测试 | 有 | 【测试】`controller_test.go` |
| 文件采集与分类画像 | 已实现 | 【代码】`collector/service.go:88/169/184` |
| 采集器规则（命名/排除/增量） | 已实现 | 【代码】`collector/types.go:71/94/126` |
| **交接携带租户** | **缺失** | 【代码】`types.go:211` 仅三字段 |
| I-3 四件套的登记副作用 | **部分** | 【代码】仅登记可核实，血缘/权限/质量未核实 |

---

## 第二部分 · 事实入库与实体解析

代码位置：`cognitive-backend/factingestion`

承担 I-4（观测 ≠ 实体）—— 八条中唯一违反后不可逆的一条。

### 1. 职责与边界

**做什么**

- 身份解析：候选 → 已有实体匹配
- 信任裁决：三分支（接受 / 待复核 / 拒绝）
- 候选账本：7 态流转全程留痕
- 评估轨迹：每次裁决的输入与结论可复现
- 字段级观测：多源同字段按策略合并或追加
- 复核队列：待复核项出队给人

**不做什么**

- 不做抽取（第一部分的事）
- 不做轻量裁决兜底 —— 接入侧只如实搬运，裁决点必然分叉，两处不得互相代偿
- 不直接改权威值绕过账本

### 2. 唯一入口与内部编排

```go
func (p *Processor) Handoff(ctx context.Context,
    req supplyruntime.HandoffRequest) (supplyruntime.HandoffAck, error)  // processor.go:111

func (p *Processor) processEntity(...)        // processor.go:144
func (p *Processor) handleExistingEntity(...) // processor.go:227
func (p *Processor) processRelation(...)      // processor.go:255
func (p *Processor) saveTrace(...)            // processor.go:314
func (p *Processor) enqueueReview(...)        // processor.go:318
```

### 3. 五个存储接口

```go
// factingestion/ledger.go
type CandidateLedger interface {                    // :9
    Save(ctx, entry CandidateLedgerEntry) error
    Get(ctx, candidateID string) (CandidateLedgerEntry, error)
    ListByHandoff(ctx, handoffID string) ([]CandidateLedgerEntry, error)
}
type EvaluationTraceStore interface { ... }          // :15
type ReviewQueue interface { Enqueue(...) error }    // :20
type RelationStore interface { Upsert / Get }        // :24
type ObservationStore interface {                    // :29
    Append(ctx, obs FieldObservation, policy FieldPolicy) error
    ListByEntity(ctx, entityID, fieldPath string) ([]FieldObservation, error)
}
```

**五个接口全部只有 Memory 实现**：`ledger.go:34/81/109/128/182`。无 sqlite / mysql 实现 —— 进程重启即全部丢失。这是本格 P0 的直接成因。

### 4. 两个可插拔策略点

```go
type IdentityExtractor interface { ... }      // processor.go:13
type FieldPolicyResolver interface { ... }    // processor.go:17

type AllPropsIdentityExtractor struct{}       // processor.go:21 — 默认：全属性参与身份
type StaticFieldPolicyResolver struct{ ... }  // processor.go:31 — 默认：静态策略表
```

**`AllPropsIdentityExtractor` 是危险的默认值**：全部属性参与身份计算意味着任一属性变化都可能被判为新实体。生产必须替换为按身份字段计算的实现。

### 5. 信任闸门

```go
// factingestion/trustgate.go
type TrustPolicy struct {
    SourceTrust         map[string]float64
    AutoVerifyThreshold float64   // 默认 0.85（NewTrustGate 兜底）
    RejectThreshold     float64   // 默认 0.30
}

func (g *TrustGate) Decide(input TrustGateInput) TrustGateResult
```

**裁决公式**（`trustgate.go:39`）：

```
trustScore = SourceTrust[sourceID] × ExtractionConfidence × EvidenceScore

trustScore ≥ 0.85  → accepted     → LifecycleActive
trustScore < 0.30  → rejected     → （不置 LifecycleState）
其余                → needs_review → LifecycleExperimental
```

**三个施工要点**：

1. **乘积形式意味着任一因子为 0 则整体为 0。** `SourceTrust` 未配置的源默认取 map 零值 0.0，结果恒为 rejected —— 新接入源必须先登记信任分，否则全量拒绝且原因显示为「低于拒绝阈值」，排查方向容易被误导。
2. `rejected` 分支不设 `LifecycleState`，取零值空串。消费方不得假设该字段非空。
3. 阈值兜底在 `NewTrustGate` 而非 `Decide`，直接构造 `TrustGate{}` 会绕过兜底得到 0/0 阈值 —— **必须走构造函数**。

**乘积式信任分在多源场景下会系统性偏低**：三个各自 0.8 的因子相乘得 0.512，落在待复核区间。**三个「良好」的因子合成后需要人工复核，意味着复核队列会成为吞吐瓶颈。** 这不是 bug，但阈值需要用真实分布重新标定，而非沿用直觉值。

### 6. 候选状态机

```
received → validated → gated → ┬→ accepted
                               ├→ needs_review → （复核后）accepted / rejected
                               └→ rejected

accepted → superseded   （被更可信的后续候选取代）
```

7 态定义在 `factingestion/types.go:9`。`DecisionMethod`（`:28`）记录「这一步是谁裁的」，四种：`trust_gate` / `evaluation_skill_merge` / `review_decision` / `duplicate_skip`。

**任何状态迁移都必须同时写入 `DecisionMethod` 与 `DecisionReason`**，否则事后无法区分「自动接受」与「人工放行」。

注意：`superseded` 只表达「候选被取代」，**不表达「已合并的实体被拆回两个」** —— 拆分操作在全仓不存在。

### 7. 字段合并策略

`FieldPolicy`（`types.go:52`）决定字段级合并行为：

| 策略 | 语义 | 观测保留 |
|---|---|---|
| `canonical` | 单一权威值，新值覆盖 | 由 `MaxObservations` 限制 |
| `observation` | 多值并存，全部保留 | 全量追加 |

`MaxObservations` 是**有界追加**。这与 I-4「观测只追加」存在张力：超界后的丢弃策略必须明确，否则「可拆分」的前提（支撑观测仍在）会在不知不觉中失效。

### 8. 四张持久表

表定义在 `cognitive-ontology/store/sqlite/migrate.go`：

| 表 | 行号 | 主键 / 关键列 | I-4 相关性 |
|---|---|---|---|
| `entity` | 330 | `id`；含 `content_hash`、`seq`、`lifecycle_state`、`sync_state` | 权威实体层 |
| `entity_provenance` | 361 | `id AUTOINCREMENT`；`entity_id` + `property_name` + `origin` + `derivation` | 溯源，追加式 |
| `property_cell` | 373 | **主键 `(entity_id, prop)`**；含 `revision`、`carrier`、`provenance_id`、`lifecycle_state` | **权威值层，每字段一行** |
| `property_observation` | 391 | `id AUTOINCREMENT`；`entity_id` + `prop` + `value` + `source_id` + `observed_at` + `trust_score` | **观测层，追加式** |

**这套表结构本身完全符合 I-4**：`property_cell` 持权威值（可覆盖，带 revision），`property_observation` 持原始观测（AUTOINCREMENT 追加，带 `observed_at` 与 `trust_score`），两者分离且观测侧有 `(entity_id, prop, observed_at)` 时序索引。

**设计上没有问题。问题在写入路径。**

### 9. 入库侧现状核定

| 项 | 结论 | 证据 |
|---|---|---|
| 候选账本 7 态流转 | 已实现 | 【代码】`types.go:9-19`、`processor.go:111` |
| 信任闸门三分支 | 已实现，阈值 0.85 / 0.30 | 【代码】`trustgate.go:38-48` |
| 评估轨迹留痕 | 已实现 | 【代码】`processor.go:314`、`types.go:90` |
| 关系候选处理 | 已实现 | 【代码】`processor.go:255` |
| 复核入队 | 已实现 | 【代码】`processor.go:318` |
| 观测/权威表结构分离 | **表已建，设计正确** | 【代码】`migrate.go:373`、`:391` |
| **观测表写入路径** | **全仓未找到** | 【代码】全仓 grep `property_observation` 仅命中建表语句 |
| **五个存储接口的持久实现** | **仅 Memory** | 【代码】`ledger.go:34/81/109/128/182` |
| 测试覆盖 | 有 | 【测试】`processor_test.go` |

### 10. I-4 的真实成因

**I-4 当前是 E0（拦不住），但成因与常见理解不同。**

常见说法是「观测表是否只追加、有无拆分操作未核实」。核实结果：**表结构完全正确**，`property_observation` 是 AUTOINCREMENT 追加式且带时序索引，设计层面 I-4 成立。

真实缺口是两条，都比「设计错误」好修，但都必须修：

1. **观测表建了但没人写。** 入库侧走 `ObservationStore` 接口，唯一实现是 `MemoryObservationStore`（`ledger.go:128`）—— 进程重启即全部丢失。这意味着当前**没有任何持久化的支撑观测**，因此「实体可拆分」在生产环境不成立：拆分需要原始观测，而原始观测只在内存里活过一次。
2. **拆分操作本身不存在。** 全仓无拆分实体的操作入口。

**这两条合起来的后果是不可逆的**：在补上持久化之前，每一次自动合并都在产生无法回溯的既成事实。

**这类「结构就位、路径缺失」的缺口比完全没有更危险**，因为读 schema 的人会合理推断观测已在留存，而它通过了 schema review。

---

## 第三部分 · 本格缺口清单

| 优先 | # | 现状 | 目标 | 机械判据 |
|---|---|---|---|---|
| **P0** | G2-1 | 观测仅 Memory 存储（`ledger.go:128`），重启即失 | 观测持久化到 `property_observation` | 新增 sqlite 实现；写入后重启进程，按实体查询仍返回全部观测；表内行数 == 写入次数 |
| P1 | G5-1 | `HandoffRequest`（`types.go:211`）无 tenant_id | 交接协议携带租户 | 加字段并设为必填；空租户交接返回 error |
| P1 | G2-5 | 账本与轨迹亦仅 Memory 实现 | 账本与轨迹持久化 | 重启后按交接 ID 可查完整链路 |
| P1 | G5-5 | `Durable=false` 未强制阻止游标推进 | 未持久不得推进游标 | 构造 Durable=false，断言游标未推进且任务重投 |
| P2 | G2-2 | 无实体拆分入口 | 已合并实体可按支撑观测拆回 | 合并两源→拆分→两实体各持原观测，溯源可追 |
| P2 | G2-4 | 默认全属性参与身份（`processor.go:21`） | 按身份字段计算 | 非身份属性变化不产生新实体 |
| P2 | G2-6 | 未登记源恒被拒且原因误导（`trustgate.go:39`） | 未登记源显式报错 | 区分「未登记」与「低分」，两种文案有测试 |
| P2 | G5-3 | I-3 四件套仅登记可核实 | 四项均为接入副作用 | 接入新源后断言：登记有行、血缘可查、权限已建、质量基线已算 |
| P3 | G2-3 | `MaxObservations` 超界丢弃策略未定义 | 丢弃必须留痕 | 超界时写溯源记录 `observation_evicted` |
| P3 | G2-7 | 跨源异构归一误关联率无实测 | 有基线数字 | 带标注双源样本集输出误关联率，纳入回归 |
| P3 | G5-2 | 新源无信任分即全量拒绝 | 登记时即写信任分 | 无信任分的任务预检失败 |
| P3 | G5-4 | 抽取复现校验未接入 | 哈希可用于回归 | 同输入同模型重跑，输出哈希一致；不一致告警 |
| P3 | G5-6 | LLM 画像结果无锚点要求（`collector/service.go:50`） | 画像结论亦需证据或明确定性 | 纳入契约校验，或明确标注为非事实类输出，不得进候选 |

**硬依赖链**：`G2-1 → G2-5 → G2-2`。**G2-1 未完成前 G2-2 无法实现** —— 没有持久观测就无从拆分。这是全平台唯一「越晚做代价越大」的一条链。

G2-4、G2-6、G5-2、G5-5 独立且成本低，可先做。
