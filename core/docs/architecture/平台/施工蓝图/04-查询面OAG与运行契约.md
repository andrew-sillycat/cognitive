---
title: 施工蓝图 04 · 查询面 OAG 与运行契约
status: Draft
version: v0.1
created: 2026-08-05
repo: cognitive-ontology/oag + cognitive-backend/reasoning
section: 07-数据服务/本体引擎
invariant: I-2（结论必带证据）· 运行契约三件套
security: 含一处已确证的租户隔离断链，见 §4.1
---

# 04 · 查询面 OAG 与运行契约

## 1. 单元职责与边界

**职责**：所有对本体的读取只经一个查询面，并让每一轮读取携带完整的可见范围约束。

**做什么**

- 统一查询入口：实例、关系、图遍历、schema 元查询
- 约束校验与归一：limit、一致性、部分结果策略
- 租户与生命周期过滤
- 证据与解释输出（支撑 I-2）
- 联邦查询计划

**不做什么**

- 不做写入 —— 写只经 [02](02-事实入库与实体解析.md) 与 [03](03-能力运行时与Action闸门.md) 的 Action 漏斗
- 不做鉴权决策 —— 只消费约束，不生产约束
- 不做意图理解 —— 归 `reasoning` 层

## 2. 对外契约

### 2.1 查询入口

```go
func NewService(ontology *schema.OntologyModel, registryStore registry.RegistryStore,
    relationStore registry.RelationStore) *Service                  // oag/service.go:19
func (s *Service) Query(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) // :23
```

四条内部分支：`queryObjects`（:84）、`queryRelations`（:187）、`queryGraphTraverse`（:292）、schema 查询（`schema_query.go`）。

### 2.2 请求契约（`oag/types.go:57`）

```go
type QueryRequest struct {
    ReleaseRef  string
    QueryType   QueryType
    Target      Target        // :67  object_ids / entity_types / property_paths / meta_concept
    Query       Query         // :77  text / retrieval_mode / vector_fields / filters
    Constraints Constraints   // :84  ← 运行契约的落点
    Output      Output        // :99  evidence / explanation / query_plan 开关
    Traversal   *TraversalPlan
}

type Constraints struct {                                    // :84
    TenantID             string                     // ← 租户隔离唯一入口
    LifecycleStates      []registry.LifecycleState
    PermissionScope      string
    MaxDepth             int
    Limit                int
    RelationLimitPerNode int
    RelationFilter       string
    AsOf                 *time.Time                 // 系统时间
    ValidAt              *time.Time                 // 业务有效时间
    Freshness            map[string]string
    Consistency          string
    PartialResultPolicy  string
}
```

**`AsOf` 与 `ValidAt` 双时间轴已在契约中就位** —— 这是做时序回溯查询的基础设施，属于设计上少见的前瞻处。

### 2.3 约束归一与校验

```go
func normalizeRequest(req QueryRequest) QueryRequest       // service.go:65
func validateQueryConstraints(constraints Constraints) error // service.go:51
```

归一默认值（`:65-83`），施工时必须知道：

| 字段 | 空值时的默认 | 上界 |
|---|---|---|
| `Limit` | 20 | **强制截到 100** |
| `PermissionScope` | `ScopeAgentDefault` | — |
| `PartialResultPolicy` | `PartialAllowWithWarnings` | — |
| `Consistency` | `ConsistencySnapshot` | — |
| **`TenantID`** | **无默认，保持空** | — |

校验只覆盖两项：`PartialResultPolicy` 与 `Consistency` 的枚举合法性。**`TenantID` 不在校验范围内** —— 空租户是合法请求。

### 2.4 结果契约（`:106`）

```go
type OAGQueryResult struct {
    Objects      []BusinessObjectView    // :135
    Relations    []BusinessRelationView  // :146
    Traversal    *TraversalResult
    Schema       *SchemaResult           // :119
    Evidence     []EvidenceSummary       // :158  ← I-2 的载体
    Explanations []Explanation           // :162
    Warnings     []Warning               // :169
    QueryPlan    *FederatedQueryPlan
    Partial      bool
}
```

**`Partial` 与 `Warnings` 成对使用**：允许部分结果时，缺失部分必须落在 `Warnings` 里。消费方忽略 `Warnings` 直接用 `Objects` 会把不完整结果当完整结果 —— 这是调用侧最容易犯的错。

## 3. 数据模型

本单元**无自有持久表**，读的是 [01](01-本体内核与元模型契约.md) §3 与 [02](02-事实入库与实体解析.md) §3 的表。

过滤下推路径：

```
oag.Constraints.TenantID  →  registry.EntityFilter.TenantID  →  SQL WHERE tenant_id = ?
                                （store.go:6）                    （idx_entity_type_tenant）
```

`entity` 表已有 `idx_entity_type_tenant ON entity (entity_type, tenant_id)`（`migrate.go:354`），**索引层面已为租户过滤准备好** —— 缺的只是把值传下去。

## 4. 现状核定

| 项 | 结论 | 证据 |
|---|---|---|
| 四类查询分支 | 已实现 | 【代码】`service.go:84/187/292`、`schema_query.go` |
| 约束归一（含 limit 上界 100） | 已实现 | 【代码】`service.go:65-83` |
| 约束校验 | 已实现，**仅覆盖 2 项枚举** | 【代码】`service.go:51-63` |
| 生命周期过滤 | 已实现 | 【代码】`service.go:212`、`:226` |
| 租户过滤函数 | 已实现，**空租户放行** | 【代码】`service.go:235` |
| 证据与解释输出 | 已实现 | 【代码】`types.go:158/162` |
| 联邦查询计划 | 已实现 | 【代码】`oag/federation.go` |
| 图遍历 | 已实现 | 【代码】`oag/traverse.go` |
| 双时间轴契约 | 已声明 | 【代码】`types.go` `AsOf`/`ValidAt` |
| 测试覆盖 | 有 | 【测试】`service_test.go`、`traverse_test.go`、`federation_test.go`、`schema_query_test.go` |
| **租户值端到端传递** | **断链** | 【代码】三段证据，见 §4.1 |

### 4.1 租户隔离断链：三段确证

这是本蓝图核定出的最严重问题，三段代码合起来构成一条完整的越界路径。

**第一段：入口有租户。**

```go
type AskRequest struct {                     // cognitive-backend/cognitive/ask.go:52
    TenantID string `json:"tenant_id"`
    UserID   string `json:"user_id,omitempty"`
    Query    string `json:"query"`
}
```

HTTP 入口正确接收了 `tenant_id` 与 `user_id`。

**第二段：构造查询约束时没传。**

```go
// cognitive-backend/reasoning/planner.go:202
constraints := oag.Constraints{
    PermissionScope: oag.ScopeAgentDefault,
    LifecycleStates: []registry.LifecycleState{registry.LifecycleActive},
    Limit:           20,
}
// cognitive-backend/reasoning/engine.go:406 —— 同样三个字段，同样无 TenantID
```

两处构造 `oag.Constraints` 的地方都只设 `PermissionScope`、`LifecycleStates`、`Limit`。**`TenantID` 从未被赋值。** 根因是 `Engine.Ask(ctx, query string)`（`reasoning/engine.go:71`）的签名只接受一个查询字符串 —— 租户信息在 `AskService` 层就被丢弃，压根没进入 reasoning 层。

**第三段：空租户被放行。**

```go
func tenantAllowed(entityTenant, requestTenant string) bool {  // oag/service.go:235
    return requestTenant == "" || entityTenant == requestTenant
}
```

请求租户为空时**无条件返回 true** —— 所有租户的实体全部可见。

**合起来的后果**：经 `AskService` 发起的每一次本体查询，都在跨全部租户检索。这不是"缺少一个字段"，是**多租户隔离在读路径上事实上不存在**。

`validateQueryConstraints`（`:51`）也不校验 `TenantID`，因此没有任何一层会对空租户报错。这与[统一信封](../02-数据管道/采集适配/platform-治理/10-统一信封.md) §3 的红线（`tenant_id` 不得为空、不得兜底 `default`）直接冲突 —— 红线在写侧被声明，读侧无人执行。

### 4.2 一个必须澄清的旧结论

旧台账记「`Engine.Ask(ctx, query)` 不接租户，导致 `Constraints.TenantID` 恒为空或兜底 `default`」。核实后需修正一处：**代码不做 `default` 兜底，是保持空串。** 区别有意义 —— 兜底 `default` 会让查询命中一个名为 default 的租户（大概率无数据，症状明显易发现）；保持空串则触发 `tenantAllowed` 的放行分支（**返回全部租户数据，症状是"查得到"而非"查不到"**）。后者更危险，因为它不会报错。

## 5. 缺口清单

| # | 现状 | 目标 | 机械判据 |
|---|---|---|---|
| **G4-1** | `Engine.Ask(ctx, query string)` 无身份参数（`engine.go:71`） | 身份贯穿查询链 | 签名改为接受 `AuthorizationSnapshot`；`planner.go:202` 与 `engine.go:406` 均填 `TenantID` |
| **G4-2** | `tenantAllowed` 空租户放行（`service.go:235`） | 空租户拒绝 | 空 `TenantID` 时 `Query` 返回 `ErrInvalidConstraint`；测试：两租户各一实体，A 租户查询不得返回 B 的实体 |
| **G4-3** | `validateQueryConstraints` 不校验租户 | 租户为必填约束 | 加入校验；已有 4 个测试文件需相应补例 |
| **G4-4** | 无 `AuthorizationSnapshot` 类型 | HTTP 入口一次冻结身份与可见范围 | 新增类型 + 中间件；`EvaluateAction`（[03](03-能力运行时与Action闸门.md) G3-3）与 OAG 共用同一份 |
| **G4-5** | `PermissionScope` 仅归一不校验 | scope 与身份匹配 | 越权 scope 请求被拒 |
| **G4-6** | 双时间轴 `AsOf`/`ValidAt` 已声明，未核实是否下推 | 时序查询真实生效 | 构造历史态数据，断言 `AsOf` 查询返回历史值 |

**G4-2 是全部缺口中改动最小、收益最大的一条**：一行判断从「空则放行」改为「空则拒绝」。但它必须与 G4-1 同批上线 —— 单独改 G4-2 会让所有现有查询立即失败（因为没人传租户）。**这两条是原子的。**

## 6. 施工任务

| T | 任务 | 前置 | 验收判据 |
|---|---|---|---|
| T4-1 | 定义 `AuthorizationSnapshot`（身份 + 租户 + 角色 + scope），HTTP 中间件一次冻结 | — | 类型定义 + 中间件测试 |
| T4-2 | `Engine.Ask` 签名接 Snapshot，两处 `Constraints` 填 `TenantID` | T4-1 | `planner.go:202`、`engine.go:406` 均带租户；集成测试跨租户不可见 |
| T4-3 | `tenantAllowed` 空租户改拒绝 + `validateQueryConstraints` 加校验 | T4-2 | 空租户查询报 `ErrInvalidConstraint`；两租户隔离测试通过 |
| T4-4 | Snapshot 贯穿到 `ActionRequest` | T4-1 | 见 [03](03-能力运行时与Action闸门.md) T3-6 |
| T4-5 | `PermissionScope` 校验 | T4-1 | 越权 scope 被拒 |
| T4-6 | 双时间轴下推核实与补齐 | — | `AsOf` 返回历史值有测试 |

**T4-1 是全平台阻塞项**：[03](03-能力运行时与Action闸门.md) 的 G3-3、本篇的 G4-1/G4-2/G4-5 全部以它为前置。这也是[路线图](../00-纲领/附录/路线图.md)阶段 1 的全部内容。

## 7. 风险与设计判断

**判断一：这不是三个独立缺口，是一个根因。** `Exclude`/`PIIPolicy` 未执行（[03](03-能力运行时与Action闸门.md) G3-1/G3-2）、Action 无身份（G3-3）、租户不下推（G4-1）—— 三处症状不同，共同前提只有一个：**没有一个在请求入口冻结、贯穿全程的身份与可见范围对象**。分头修补三处会得到三套不一致的实现。

**判断二：读侧无边界比写侧无边界更容易被忽略。** 写侧越界会留下脏数据，迟早被发现；读侧越界不留痕迹，**表现为"查得到"，而查得到从不被当成 bug 上报**。这是 G4-2 优先级应高于其表面复杂度的理由。

**判断三：limit 强制截到 100 是好设计，但静默截断是隐患。** `normalizeRequest`（`:69`）把超过 100 的 limit 直接改成 100，不产生 warning。调用方请求 1000 条得到 100 条且无任何提示，会把「被截断」当成「只有这么多」。建议截断时追加一条 `Warning` —— 成本极低，且 `Warnings` 通道已存在。

**判断四：`matchesText` 的全属性子串匹配（`:239`）需要复核。** 文本检索遍历 `entity.Props` 全部值做小写子串匹配 —— 意味着**敏感属性（身份证号、手机号）也参与文本命中**。即使这些属性不在投影白名单里，攻击者仍可通过「查得到 / 查不到」推断其内容存在与否。这是一条侧信道，与 [03](03-能力运行时与Action闸门.md) 的 `Exclude` 缺口性质不同但同源。

## 8. 依赖与被依赖

**依赖**：[01 本体内核](01-本体内核与元模型契约.md)（`OntologyModel`、`RegistryStore`、`RelationStore`）、[02 事实入库](02-事实入库与实体解析.md)（查的是它写的数据）

**被依赖**

| 下游 | 依赖了什么 |
|---|---|
| `reasoning/planner.go`、`engine.go` | 构造 `Constraints` 发起查询 |
| [03 能力运行时](03-能力运行时与Action闸门.md) | `OAGClient` 取上下文数据 |
| `cognitive/ask.go` | HTTP 问答入口 |

**收口要求**：OAG 是本体的唯一读入口。任何绕过 `oag.Service` 直接调 `RegistryStore.Query` 的代码路径都会绕过租户与生命周期过滤 —— CI 应加检查：`reasoning` 与 `cognitive` 包不得直接 import `dintal.io/ontology/registry` 的 Store 实现。
