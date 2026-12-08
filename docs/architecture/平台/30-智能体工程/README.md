---
title: 30-智能体工程 · 能力运行时与 Action 闸门
status: Active
version: v2.0
designed_at: 2026-08-05
last_updated: 2026-08-05
role: 自包含正文 — 能力运行时的唯一定义处
code: cognitive-backend/cognitive
security: 含两处已确证的「声明未执行」安全缺口
---

# 30 · 智能体工程

AI 这一轮**能看到什么**、**能做什么**、**凭什么这么答**。三个问题分别对应上下文投影、Action 闸门、推理溯源。

本格承担的不变式强制点：I-6 `●`、I-7 `●`。

---

## 1. 职责与边界

**职责**：把「本体里声明的业务能力」变成一轮可裁决、可审计的运行 —— 事件匹配 → 选中能力 → 投影上下文 → 裁决动作。

**做什么**

- 能力路由：事件 → 匹配 `CapabilityDef`
- 上下文投影：按声明决定「AI 这一轮能看到什么」
- Action 闸门：裁决每个写动作，8 种 verdict
- 运行实例管理：`CapabilityRun` 生命周期

**不做什么**

- 不执行动作 —— 闸门只裁决，执行归执行器与外部系统
- 不做身份鉴权 —— **当前也确实做不了，见第 6 节**
- 不持有 LLM —— 由编排层注入

## 2. 引擎与两个开关

```go
type CapabilityEngine struct {                        // capability_runtime.go:41
    snapshot SnapshotProvider
    oag      OAGClient
    runs     CapabilityRunStore
    undeclaredMode     UndeclaredActionMode      // 默认 UndeclaredObserve
    undeclaredObserver UndeclaredActionObserver  // 可为 nil
}

func (e *CapabilityEngine) SetUndeclaredActionMode(mode UndeclaredActionMode)        // :54
func (e *CapabilityEngine) SetUndeclaredActionObserver(obs UndeclaredActionObserver) // :59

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

## 3. 裁决入口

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

**`ActionRequest` 只有三个字段，没有调用方身份。** 这不是遗漏描述，是当前签名的事实。

## 4. 八种 verdict 与判定顺序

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

**施工要点**：第 3 步意味着**所有动作裁决都必须先有一个 active 的 run**。无 run 的裸动作调用会拿到 error 而非 deny —— 调用方必须区分「error」与「拒绝」，把 error 当拒绝处理会掩盖配置问题。

## 5. I-6 强制点的分级实现

```go
type UndeclaredActionMode int                          // :26
const (
    UndeclaredObserve UndeclaredActionMode = iota      // :30 默认 — 放行但标记
    UndeclaredEnforce                                  // :32 目标态 — 未声明即拒绝
)
```

代码注释（`:17-23`）记录了设计理由：历史实现是开放边界，直接翻转会影响所有未补齐 `action_contracts` 的能力，因此分两级上线，Observe 用于过渡期采集白名单，**「不得长期停留」**。

**这是全平台目前唯一一处「不变式强制点已按分级方案落地」的实现**，且有双向测试覆盖：

| 测试断言 | 位置 |
|---|---|
| Observe 模式得 `not_declared_observed` 且被采集 | `capability_undeclared_action_test.go:80` |
| Enforce 模式得 `denied_not_declared` | `capability_undeclared_action_test.go:104` |
| 已声明动作不受模式影响 | 同文件 |

**三个待决问题**：

1. 生产环境当前跑在哪个 mode？无配置证据，启动日志不打印。
2. Observe 是否配了 observer？为 nil 时不采集（`:355` 条件判断）—— **未配即纯放行且无记录**，过渡期最差状态。
3. 「不得长期停留」**无任何机制保证**：无超时、无告警、无覆盖率门禁。**过渡态若无退出机制，它就是终态。**

## 6. 上下文投影契约

本体侧声明（`cognitive-ontology/schema/capability.go:38`）：

```go
type CapContextViewDef struct {
    Include   map[string][]string  // entity_type → 可见属性列表
    Exclude   map[string][]string  // entity_type → 不可见属性列表（PII 等）
    Computed  []CapComputedField   // 运行时计算字段
    PIIPolicy string               // masked / redacted / omit
}

type CapComputedField struct {                         // :47
    Key         string
    Type        string
    Description string
    Expression  string   // 计算表达式
}
```

后端侧执行（`cognitive-backend/cognitive/capability_runtime.go:223`）：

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

投影产物只有三段：`RunFacts`（可见属性值）、`Missing`（声明了但事件里没有的属性）、`Policy`（从动作契约生成的禁止/需审批摘要）。

**`Missing` 的设计值得保留**：声明可见但实际缺失的属性被显式列出，而不是静默省略。这让「AI 没看到某字段」与「该字段本来就没值」可区分 —— 符合 I-7 不确定性显式。

## 7. 数据模型

本格**无自有持久表**。依赖：

| 依赖 | 来源 | 说明 |
|---|---|---|
| `CapabilityRun` | `CapabilityRunStore` 接口 | 运行实例，实现在外部注入 |
| `CapabilityDef` | `SnapshotProvider.CurrentModel()` | 从本体快照读，不落库 |
| 未声明动作白名单 | `UndeclaredActionObserver` 接口 | **实现方负责去重与持久化**（`:36` 注释），引擎不管 |

**施工要点**：`undeclaredObserver` 为 nil 时不采集（`:355` 条件判断）。这意味着 Observe 模式若不配 observer，就是**纯放行且无记录** —— 上线 Observe 必须同时配 observer，否则不如直接 Enforce。

## 8. 现状核定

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
| **`ContextView.Exclude` 执行** | **未执行** | 【代码】`:223-260` 全文只读 Include/Computed，无 Exclude 分支 |
| **`PIIPolicy` 执行** | **未执行** | 【代码】全仓 grep 仅命中 `schema/capability.go:42` 一处声明 |
| **调用方身份** | **契约中不存在** | 【代码】`:448` 仅三字段；`:41` 引擎无身份字段 |

## 9. 三条必须直说的结论

**结论一：`Exclude` 与 `PIIPolicy` 是确证的「声明未执行」，属安全缺口。**

`CapContextViewDef` 提供两个字段供领域包作者声明脱敏意图，`projectContext`（`:223-260`）逐行读下来只处理 `Include`、`Computed`、`Policy` 三段 —— **两个字段被完整忽略**。

后果分三层，逐层加重：

- 声明了 `Exclude` 的属性，只要不在 `Include` 里，事实上也不会进 `RunFacts`（投影是白名单驱动）—— 多数情况下不会真的泄露；
- 但若某属性**同时**出现在 `Include` 与 `Exclude`（作者用 Include 声明大类、Exclude 剔除敏感项），该属性会被投进上下文 —— **这是真实泄露路径**；
- `PIIPolicy` 完全无执行，**声明 masked 不产生任何掩码行为**，上层会按已脱敏的假设使用数据。

**这比「未声明」更危险，因为它通过了 schema review。**

**结论二：Action 闸门当前只能做契约鉴权，做不了身份鉴权。** `ActionRequest` 无身份，`CapabilityEngine` 无身份字段，`EvaluateAction` 全程不接触任何 principal。当前所有裁决都是「这个动作在这个能力的契约里允许吗」，不是「这个人此刻有权做这个动作吗」。`ActionVerdict.Approver` 只是**声明谁该审批**，不校验实际操作者是不是那个人。

**结论三：`Computed.Expression` 未被求值。** 实现是 `cv.RunFacts["_computed_"+comp.Key] = comp.Description`（`:245`）—— **把「计算逻辑的说明文字」当成「计算结果」塞进 AI 上下文**。AI 会看到一段描述而不是数值。不是安全问题，但依赖 computed 字段的能力会得到无意义输入。

## 10. 本格缺口清单

| 优先 | # | 现状 | 目标 | 机械判据 |
|---|---|---|---|---|
| **P0** | G3-2 | `PIIPolicy` 全仓无执行路径 | masked/redacted/omit 三态各有行为 | 三个 testdata 各断言：masked→值被掩码；redacted→值替换为占位；omit→键不存在 |
| P1 | G3-1 | `projectContext` 不读 `Exclude`（`:223-260`） | Exclude 属性物理上无法进投影 | 构造 Include 与 Exclude 同时含 `id_card` 的能力；断言 `RunFacts` 不含 `id_card` |
| P1 | G3-3 | `ActionRequest` 无调用方身份（`:448`） | 裁决基于运行时身份 | 增加 `Principal` 字段；`Approver` 与实际操作者不符时返回拒绝 |
| P2 | G3-5 | Observe 模式可无 observer 静默放行（`:355`） | 无 observer 时拒绝启动 Observe | 配 Observe 且 observer 为 nil 时返回 error 或启动期 fatal |
| P2 | G3-6 | `Computed` 只填 Description（`:245`） | 真正求值 `Expression` | 构造带 Expression 的字段，断言得到计算结果而非描述文本 |
| P3 | G3-4 | 生产 mode 未知 | 显式配置且可观测 | 启动日志打印 undeclaredMode；配置项进 `config.yaml` |
| P3 | G3-7 | 生产未切 `UndeclaredEnforce` | I-6 达 E2 | `action_contracts` 覆盖率 100% 后切换，有门禁 |

**G3-1 与 G3-2 是同一处代码的两个缺口，应一次改完。** 它们是本文档唯一被标为安全类的缺口。

**G3-3 依赖 `AuthorizationSnapshot`**（定义见 `60-支撑面/README.md` 第二部分），不能独立完成。

## 11. 三条设计判断

**判断一：白名单驱动的投影是好设计，抵消了 Exclude 缺失的大部分风险。** 因为 `RunFacts` 只从 `Include` 填充，未声明的属性根本不会出现。这让 G3-1 的实际暴露面小于它看起来的样子。**但不能因此降级 G3-2** —— `PIIPolicy` 的失效与白名单无关，声明 masked 的属性只要在 Include 里就是明文。

**判断二：闸门与执行分离是对的，但分离得不彻底。** 执行器（`action_executor.go:82`）调 `EvaluateAction` 再执行，顺序正确。风险在于这是**调用约定而非结构强制** —— 任何新的执行路径都可以不调闸门直接干活。要变成结构强制，执行器必须只接受携带 verdict 的入参，而不是自己去查 verdict。**这是 I-6 从 E1 升到 E3 的真正含义，比切 Enforce 模式更根本。**

**判断三：上下文隔离机制没问题，被隔离的内容筛错了。** 提示渲染层（`dsl2skill.go:15`）的注释写明「只用 in.Data + in.ContextView 渲染，物理上渲不进越界数据」—— 这条设计意图是对的。但它的正确性完全依赖 ContextView 本身已正确剔除敏感项，而这正是 G3-1/G3-2 缺失的部分。

## 12. 依赖与被依赖

**依赖**

| 上游 | 依赖了什么 |
|---|---|
| 本体内核（20 格） | `schema.CapabilityDef`、`CapContextViewDef`、`CapabilityRun` |
| 查询面（20 格） | `OAGClient` 取上下文数据 |
| 运行契约（60 格） | **AuthorizationSnapshot（未实现，G3-3 的前置）** |

**被依赖**

| 下游 | 依赖了什么 |
|---|---|
| `action_executor.go:82` | 执行前取 verdict |
| `orchestration_engine.go:106,177` | 按 block 投影上下文 |
| `dsl2skill.go:63` | 把 ContextView 渲染进 Skill 提示 |
