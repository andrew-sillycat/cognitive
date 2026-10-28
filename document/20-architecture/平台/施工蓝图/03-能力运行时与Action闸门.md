---
title: 施工蓝图 03 · 能力运行时与 Action 闸门
status: Draft
version: v0.1
created: 2026-08-05
repo: cognitive-backend/cognitive
section: 07-数据服务
invariant: I-6（未声明的写动作默认拒绝）
security: 含一处已确证的「声明未执行」安全缺口，见 §5 G3-1
---

# 03 · 能力运行时与 Action 闸门

## 1. 单元职责与边界

**职责**：把「本体里声明的业务能力」变成一轮可裁决、可审计的运行 —— 事件匹配 → 选中能力 → 投影上下文 → 裁决动作。

**做什么**

- 能力路由：事件 → 匹配 `CapabilityDef`
- 上下文投影：按 `CapContextViewDef` 决定「AI 这一轮能看到什么」
- Action 闸门：裁决每个写动作，8 种 verdict
- 运行实例管理：`CapabilityRun` 生命周期

**不做什么**

- 不执行动作 —— 闸门只裁决，执行归 `action_executor.go` 与外部系统
- 不做鉴权 —— **当前也确实做不了，见 §4.1**
- 不持有 LLM —— 由 `orchestration_executors.go` 注入

## 2. 对外契约

### 2.1 引擎与两个开关

```go
type CapabilityEngine struct {                        // capability_runtime.go:41
    snapshot SnapshotProvider
    oag      OAGClient
    runs     CapabilityRunStore
    undeclaredMode     UndeclaredActionMode      // 默认 UndeclaredObserve
    undeclaredObserver UndeclaredActionObserver  // 可为 nil
}

func (e *CapabilityEngine) SetUndeclaredActionMode(mode UndeclaredActionMode)          // :54
func (e *CapabilityEngine) SetUndeclaredActionObserver(obs UndeclaredActionObserver)   // :59

type UndeclaredActionObserver interface {              // :37
    ObserveUndeclaredAction(ctx context.Context, capabilityID, action string)
}

type CapabilityRunStore interface {                    // :63
    Create(ctx, run *schema.CapabilityRun) error
    Get(ctx, id string) (*schema.CapabilityRun, error)
    UpdateStatus(ctx, id string, status schema.CapRunStatus) error
    ListActive(ctx) ([]*schema.CapabilityRun, error)
}
```

### 2.2 裁决入口

```go
func (e *CapabilityEngine) EvaluateAction(ctx context.Context,
    req ActionRequest) (*ActionVerdict, error)         // capability_runtime.go:265

type ActionRequest struct {                            // :448
    RunID   string
    Action  string
    Context map[string]any    // 用于 precondition 评估
}

type ActionVerdict struct {                            // :455
    Allowed            bool
    Verdict            string   // 8 种取值，见下表
    Reason             string
    Approver           string
    EvidenceRequired   []string
    UnmetPreconditions []string
    OnFail             string   // hold_until_satisfied / reject / prompt_user
}
```

**`ActionRequest` 只有三个字段，没有调用方身份。** 这不是遗漏描述，是当前签名的事实 —— 详见 §4.1。

### 2.3 八种 verdict 与判定顺序

`EvaluateAction` 的判定顺序（短路，前者命中即返回）：

| 序 | verdict | 触发条件 | 行号 |
|---|---|---|---|
| 1 | — (error) | snapshot 为 nil | :267 |
| 2 | — (error) | run 不存在 | :277 |
| 3 | `run_not_active` | run 状态非 active | :280 |
| 4 | — (error) | capability 不在模型中 | :296 |
| 5 | `hard_block` | 契约声明禁止 | 契约分支 |
| 6 | `approval_required` | 契约要求审批 | 契约分支 |
| 7 | `precondition_unmet` | 前提未满足 | 契约分支 |
| 8 | `allowed` | 契约允许且前提满足 | 契约分支 |
| 9 | `denied_not_declared` | 未声明 **且** Enforce 模式 | :348-353 |
| 10 | `not_declared_observed` | 未声明 **且** Observe 模式（放行） | :355-361 |

**施工要点**：第 3 步 `run_not_active` 意味着**所有动作裁决都必须先有一个 active 的 run**。无 run 的裸动作调用会拿到 error 而非 deny —— 调用方必须区分「error」与「拒绝」，把 error 当拒绝处理会掩盖配置问题。

### 2.4 I-6 强制点的分级实现

```go
type UndeclaredActionMode int                          // :26
const (
    UndeclaredObserve UndeclaredActionMode = iota      // :30 默认 — 放行但标记
    UndeclaredEnforce                                  // :32 目标态 — 未声明即拒绝
)
```

代码注释（`:17-23`）明确记录了这个设计的理由：历史实现是开放边界，直接翻转会影响所有未补齐 `action_contracts` 的能力，因此分两级上线，Observe 用于过渡期采集白名单，**「不得长期停留」**。

**这是全平台目前唯一一处「不变式强制点已按分级方案落地」的实现**，并且有双向测试覆盖（`capability_undeclared_action_test.go:80` 断言 Observe 得 `not_declared_observed`，`:104` 断言 Enforce 得 `denied_not_declared`）。

### 2.5 上下文投影契约

本体侧声明（`cognitive-ontology/schema/capability.go:38`）：

```go
type CapContextViewDef struct {
    Include   map[string][]string  // entity_type → 可见属性列表
    Exclude   map[string][]string  // entity_type → 不可见属性列表（PII 等）
    Computed  []CapComputedField   // 运行时计算字段
    PIIPolicy string               // masked / redacted / omit
}
```

后端侧执行（`capability_runtime.go:223`）：

```go
func (e *CapabilityEngine) projectContext(_ context.Context,
    cap *schema.CapabilityDef, event CapabilityEvent,
    model *schema.OntologyModel) *CapabilityContextView

type CapabilityContextView struct {                    // :440
    CapabilityID string
    RunFacts     map[string]any
    Missing      []string
    Policy       []string
}
```

投影产物只有三段：`RunFacts`（可见属性值）、`Missing`（声明了但事件里没有的属性）、`Policy`（从 `action_contracts` 生成的禁止/需审批摘要）。

**`Missing` 的设计值得保留**：声明可见但实际缺失的属性被显式列出，而不是静默省略。这让「AI 没看到某字段」与「该字段本来就没值」可区分 —— 符合 I-7 不确定性显式。

## 3. 数据模型

本单元自身**无持久表**。依赖：

| 依赖 | 来源 | 说明 |
|---|---|---|
| `CapabilityRun` | `CapabilityRunStore` 接口 | 运行实例，实现在外部注入 |
| `CapabilityDef` | `SnapshotProvider.CurrentModel()` | 从本体快照读，不落库 |
| 未声明动作白名单 | `UndeclaredActionObserver` 接口 | **实现方负责去重与持久化**（`:36` 注释），引擎不管 |

**施工要点**：`undeclaredObserver` 为 nil 时不采集（`:355` 条件判断）。这意味着 Observe 模式若不配 observer，就是**纯放行且无记录** —— 过渡期最差的状态。上线 Observe 模式必须同时配 observer，否则不如直接 Enforce。

## 4. 现状核定

| 项 | 结论 | 证据 |
|---|---|---|
| 能力路由与事件匹配 | 已实现 | 【代码】`capability_runtime.go:141` |
| 上下文投影 include / computed | 已实现 | 【代码】`:232`、`:245` |
| `Missing` 显式列出 | 已实现 | 【代码】`:237` |
| Policy 摘要生成 | 已实现 | 【代码】`:251-258` |
| Action 闸门 8 种 verdict | 已实现 | 【代码】`:265-361` |
| **I-6 分级强制点** | **已实现，有双向测试** | 【测试】`capability_undeclared_action_test.go:80,104` |
| I-6 默认态 | **Observe（放行）** | 【代码】`:30` `iota` 首值 |
| 生产是否已切 Enforce | **未核实** | 无部署配置证据 |
| **`ContextView.Exclude` 执行** | **未执行** | 【代码】`projectContext` `:223-260` 全文只读 `Include`/`Computed`，无 `Exclude` 分支 |
| **`PIIPolicy` 执行** | **未执行** | 【代码】全仓 grep `PIIPolicy` 仅命中 `schema/capability.go:42` 一处声明 |
| **调用方身份** | **契约中不存在** | 【代码】`ActionRequest` `:448` 仅 RunID/Action/Context；`CapabilityEngine` `:41` 无身份字段 |

### 4.1 三条必须直说的核定结论

**结论一：I-6 的状态需要从台账上调。** 旧台账记 I-6 为 E1 且列 P0「未声明写动作默认值未知」。核实后：**默认值是明确的（Observe = 放行），且已有分级强制机制与双向测试。** 这不再是「未知」，而是「已知为过渡态」。

真实待决问题换成了两个更具体的：

1. 生产环境当前跑在哪个 mode？（无配置证据，需运维确认）
2. Observe 模式是否配了 observer？未配即无记录，过渡期白名单收集不到。

**结论二：`Exclude` 与 `PIIPolicy` 是确证的「声明未执行」，属安全缺口。**

`CapContextViewDef` 提供了 `Exclude`（不可见属性）与 `PIIPolicy`（masked/redacted/omit）两个字段，领域包作者据此声明脱敏意图。`projectContext` 的实现（`:223-260`）逐行读下来只处理 `Include`、`Computed` 和 `Policy` 三段 —— **两个字段被完整忽略**。

后果分三层，逐层加重：

- 声明了 `Exclude` 的属性，只要不在 `Include` 里，事实上也不会进 `RunFacts`（因为投影是白名单驱动）—— 所以**多数情况下不会真的泄露**；
- 但若某属性**同时**出现在 `Include` 与 `Exclude`（作者用 Include 声明大类、Exclude 剔除敏感项），该属性会被投进上下文 —— 这是真实泄露路径；
- `PIIPolicy` 完全无执行，意味着「masked」声明不产生任何掩码行为。**声明脱敏而实际未脱敏，上层会按已脱敏的假设使用数据。**

这比「未声明」更危险，因为它通过了 schema review。

**结论三：Action 闸门当前无法做身份鉴权，只能做契约鉴权。** `ActionRequest` 无调用方身份，`CapabilityEngine` 无身份字段，`EvaluateAction` 全程不接触任何 principal。当前所有裁决都是「这个动作在这个能力的契约里允许吗」，不是「这个人此刻有权做这个动作吗」。

`ActionVerdict.Approver` 只是**声明谁该审批**，不校验实际操作者是不是那个人。这一层的缺失使 [04](04-查询面OAG与运行契约.md) 的 AuthorizationSnapshot 成为前置依赖 —— 不是可选增强。

## 5. 缺口清单

| # | 现状 | 目标 | 机械判据 |
|---|---|---|---|
| **G3-1** | `projectContext` 不读 `Exclude`（`:223-260`） | Exclude 属性物理上无法进投影 | 构造 `Include` 与 `Exclude` 同时含属性 `id_card` 的能力；断言 `RunFacts` 不含 `id_card` |
| **G3-2** | `PIIPolicy` 无任何执行路径 | masked/redacted/omit 三态各有行为 | 三个 testdata 各断言：masked→值被掩码；redacted→值替换为占位；omit→键不存在 |
| **G3-3** | `ActionRequest` 无调用方身份 | 裁决基于运行时身份 | 增加 `Principal` 字段；断言 `Approver` 与实际操作者不符时返回拒绝 |
| **G3-4** | 生产 mode 未知 | 显式配置且可观测 | 启动日志打印 undeclaredMode；配置项进 `config.yaml` |
| **G3-5** | Observe 模式可无 observer 静默放行（`:355`） | 无 observer 时拒绝启动 Observe | `SetUndeclaredActionMode(Observe)` 且 observer 为 nil 时返回 error 或启动期 fatal |
| **G3-6** | `Computed` 字段只填 Description（`:245`） | 真正求值 `Expression` | 构造带 `Expression` 的 computed 字段，断言 `RunFacts` 得到计算结果而非描述文本 |

**G3-1 与 G3-2 是同一处代码的两个缺口，应一次改完。** 它们是本蓝图唯一被标为安全类的缺口。

**G3-6 值得单独说**：`CapComputedField` 有 `Expression` 字段，而实现是 `cv.RunFacts["_computed_"+comp.Key] = comp.Description` —— **把「计算逻辑的说明文字」当成了「计算结果」塞进 AI 上下文**。AI 会看到一段描述而不是数值。这不是安全问题，但会让依赖 computed 字段的能力得到无意义输入。

## 6. 施工任务

| T | 任务 | 前置 | 验收判据 |
|---|---|---|---|
| T3-1 | `projectContext` 实现 Exclude 剔除 | — | Include∩Exclude 的属性不进 RunFacts |
| T3-2 | `PIIPolicy` 三态执行 | T3-1 | 三态各有断言测试 |
| T3-3 | Observe 模式强制要求 observer | — | 无 observer 配 Observe 时启动失败 |
| T3-4 | undeclaredMode 进配置并打日志 | — | 启动日志含当前 mode |
| T3-5 | `Computed.Expression` 求值 | — | computed 返回值而非描述 |
| T3-6 | `ActionRequest.Principal` 贯穿 | [04](04-查询面OAG与运行契约.md) T4-1 | 身份不符时拒绝，有测试 |
| T3-7 | 生产切 `UndeclaredEnforce` | T3-3、T3-4，且白名单已补齐 | 全量 `action_contracts` 覆盖率 100% 后切换 |

T3-1 ~ T3-5 无外部依赖，可立即开工。**T3-6 依赖 04 的 Snapshot，T3-7 是 I-6 达到 E3 的最后一步。**

## 7. 风险与设计判断

**判断一：Observe 模式的过渡期风险被代码注释低估了。** 注释写「不得长期停留」，但没有任何机制阻止长期停留 —— 没有超时、没有告警、没有覆盖率门禁。**过渡态如果没有退出机制，它就是终态。** T3-4 加日志是最低成本的对冲，真正的解法是给 `action_contracts` 覆盖率设门禁。

**判断二：白名单驱动的投影是好设计，抵消了 Exclude 缺失的大部分风险。** 因为 `RunFacts` 只从 `Include` 填充，未声明的属性根本不会出现。这让 G3-1 的实际暴露面小于它看起来的样子。**但不能因此降级 G3-2** —— `PIIPolicy` 的失效与白名单无关，声明 masked 的属性只要在 Include 里就是明文。

**判断三：闸门与执行分离是对的，但当前分离得不彻底。** `action_executor.go:82` 调 `EvaluateAction` 再执行，顺序正确。风险在于这是**调用约定而非结构强制** —— 任何新的执行路径都可以不调闸门直接干活。要变成结构强制，执行器必须只接受携带 verdict 的入参，而不是自己去查 verdict。这是 I-6 从 E1 升到 E3 的真正含义，比切 Enforce 模式更根本。

## 8. 依赖与被依赖

**依赖**

| 上游 | 依赖了什么 |
|---|---|
| [01 本体内核](01-本体内核与元模型契约.md) | `schema.CapabilityDef`、`CapContextViewDef`、`CapabilityRun` |
| [04 查询面](04-查询面OAG与运行契约.md) | `OAGClient`（取上下文数据）、**AuthorizationSnapshot（未实现，G3-3 的前置）** |

**被依赖**

| 下游 | 依赖了什么 |
|---|---|
| `action_executor.go:82` | 执行前取 verdict |
| `orchestration_engine.go:106,177` | 按 block 投影上下文 |
| `dsl2skill.go:63` | 把 ContextView 渲染进 Skill 提示 |

**`dsl2skill.go:15` 的注释值得引用**：「上下文隔离：只用 in.Data + in.ContextView 渲染，物理上渲不进越界数据」。这条设计意图是对的 —— 但它的正确性完全依赖 ContextView 本身已正确剔除敏感项，而这正是 G3-1/G3-2 缺失的部分。**隔离机制没问题，被隔离的内容筛错了。**
