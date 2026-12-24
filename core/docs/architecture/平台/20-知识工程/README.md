---
title: 20-知识工程 · 本体内核与查询面的契约与缺口
status: Active
version: v2.0
designed_at: 2026-08-05
last_updated: 2026-08-05
role: 自包含正文 — 元模型与查询面的唯一定义处
code: core/ontology（module github.com/andrew-sillycat/cognitive/core/ontology）
---

# 20 · 知识工程

业务知识用什么表达、由谁裁决合法、怎么版本化演进、怎么被读出来。

**这一格是全平台的依赖根** —— 类型定义一变，实例化、存储、动态触发、Agent 工具面四层跟着变。

本格承担的不变式强制点：I-2 `●`、I-5 `●`、I-6 `●`、I-7 `●`。

---

## 第一部分 · 本体内核与元模型契约

本体模块位于 `core/ontology`。Go 1.25 及以上版本可按[发布说明](../../../../ontology/README.md)引用 `github.com/andrew-sillycat/cognitive/core/ontology@v0.2.0`。

### 1. 职责与边界

**做什么**

- 元模型类型定义（`schema` 包）：实体、属性、关系、事理、供给者、能力
- 模型装载与快照（`runtime.Kernel`）：热加载、版本历史、变更钩子
- 注册期校验（`modelcheck`）：模型级一致性检查
- 实例期校验（`validation`）：属性取值合法性

**不做什么**（越界即违反依赖单向规则）

- 不持有存储实现 —— `registry.RegistryStore` 是接口，实现由消费方注入
- 不调用 LLM —— **直接依赖仅 `gopkg.in/yaml.v3`，无任何模型 SDK**
- 不承载业务规则 —— 规则是 `LogicDef` 数据，引擎只解释不内嵌

### 2. 模型内核

`runtime/kernel.go`：

```go
type Snapshot struct { ... }                          // kernel.go:15
type Kernel struct { ... }                            // kernel.go:23
type ReloadHook func(old, new *Snapshot)              // kernel.go:31

func NewKernel(model *schema.OntologyModel) *Kernel   // kernel.go:34
func (k *Kernel) Current() *Snapshot                  // kernel.go:48
func (k *Kernel) Reload(path string) error            // kernel.go:53
func (k *Kernel) Apply(model *schema.OntologyModel) error // kernel.go:62
func (k *Kernel) OnReload(hook ReloadHook)            // kernel.go:83
func (k *Kernel) History() []Snapshot                 // kernel.go:90
```

**施工要点**：`Apply` 与 `Reload` 是模型变更的唯一入口，`History()` 提供回滚依据。任何绕过 Kernel 直接改 `OntologyModel` 的代码路径都会丢掉变更历史 —— 这是 code review 必查项。

### 3. 存储接口（消费方必须实现）

`registry/store.go` 全文即契约，共 8 个方法：

```go
type EntityFilter struct {                            // store.go:6
    EntityType     string
    TenantID       string
    LifecycleState *LifecycleState
    Limit, Offset  int
}

type RegistryStore interface {                        // store.go:15
    Get(ctx, id string) (*Entity, error)
    Put(ctx, entity *Entity) error
    FindByIdentity(ctx, entityType string, identity map[string]any) (*Entity, error)
    Query(ctx, filter EntityFilter) ([]*Entity, error)
    Delete(ctx, id string) error
}

type RelationStore interface {                        // store.go:23
    GetRelation(ctx, id string) (*RelationInstance, error)
    PutRelation(ctx, relation *RelationInstance) error
    QueryRelations(ctx, filter RelationFilter) ([]*RelationInstance, error)
}
```

**`EntityFilter.TenantID` 是租户隔离的唯一入口。** 传空即无隔离 —— 见第二部分的租户断链。

### 4. 校验入口

```go
// 模型级（注册期）
func ValidateBytes(data []byte) (*ModelValidationReport, error)   // modelcheck/validate.go:58
func ValidateModel(m *schema.OntologyModel) *ModelValidationReport // modelcheck/validate.go:67
func ValidateMapping(ename string, et *schema.EntityTypeDef,
    binding *schema.SourceMappingDef) *ModelValidationReport       // modelcheck/entity_checks.go:12

// 实例级（写入期）
func ValidateEntity(entityType *schema.EntityTypeDef,
    props map[string]any) *Result                                  // validation/engine.go:33
```

`modelcheck/` 共 6 个检查文件、24 个 `check*` 函数，覆盖实体 / 属性 / 关系 / 能力 / 联邦 / 存储绑定。

### 5. 元模型类型清单

`schema/types.go` 中与施工直接相关的类型（行号即定义处）：

| 类型 | 行号 | 作用 |
|---|---|---|
| `OntologyModel` | 9 | 模型根，装载单元 |
| `DomainReleaseDef` / `DomainExportsDef` | 50 / 62 | 领域包发布与导出边界 |
| `EntityTypeDef` | 218 | 实体类型 |
| `PropertyDef`（别名 `FeatureDef`） | 329 / 357 | 属性，四轴派生的载体 |
| `SupplyDef` | 667 | 来历轴（谁有变更权威） |
| `TemporalityDef` | 401 | 时间轴 |
| `StorageBindingDef` | 427 | 存储绑定 |
| `ProjectionDef` / `ObjectViewDef` | 409 / 417 | 投影与视图 |
| `SourceMappingDef` | 714 | 源映射 |
| `ValidationDef` | 723 | 取值约束 |
| `CapabilityDef` | 185 | 业务能力 |
| `RuleSetDef` / `RuleStageDef` | 202 / 210 | 事理（Logic） |

**六类一等对象**：实体、属性、关系、事理、供给者、能力。**词汇表封闭** —— 新增场景不得新增第七类一等对象。

**两个规范化方法必须在装载后调用**，否则派生字段为空：

```go
func (e *EntityTypeDef) NormalizeObjectFeatures() error   // types.go:247
func (e *EntityTypeDef) NormalizeLifecycleState()         // types.go:288
func (p *PropertyDef) NormalizeFederatedFeature()         // types.go:476
func (p *PropertyDef) NormalizeSemanticRole()             // types.go:544
```

**这四个方法当前需手工调用**，漏调不报错、只是派生字段静默为空 —— 见缺口 G1-4。

### 6. L0 定义层持久表

当前物理表定义见 §ontology/store/supabase/migrate.go§。以下是早期逻辑分组，表名和行号以现行迁移为准。

| 表 | 行号 | 说明 |
|---|---|---|
| `schema_version` | 71 | 迁移版本 |
| `model_pack` | 79 | 领域包 |
| `entity_type_def` | 97 | 实体类型定义 |
| `property_def` | 118 | 属性定义 |
| `relation_type_def` | 147 | 关系类型定义 |
| `logic_def` | 168 | 事理定义 |
| `source_mapping_def` | 199 | 源映射 |
| `storage_binding_def` | 214 | 存储绑定 |
| `ontology_change` | 231 | **本体变更记录** |
| `action_def` | 248 | 动作定义 |
| `event_type_def` | 266 | 事件类型 |
| `interface_def` / `interface_property` / `interface_implementation` | 283 / 290 / 300 | 接口与实现 |
| `source_registry` | 310 | 源登记 |

**当前实现**　由 §store/supabase/§ 保存业务事实，§store/graph/§ 定义投影资格，§store/cypherlite/§ 负责原生图查询。

新增字段须在同一套迁移中验证新建、带数据升级和重复启动。

五种存储实现并存本身是「存储可换」这一主张的证据：抽象已就位，不是设计意图而是既成事实。

### 7. 本体侧现状核定

| 项 | 结论 | 证据 |
|---|---|---|
| 元模型类型体系 | 已实现，字段完备 | 【代码】`schema/types.go` 749 行以上定义 |
| 模型热加载与历史 | 已实现 | 【测试】`runtime/kernel_test.go` |
| 注册期校验 | 已实现，覆盖六类检查 | 【代码】`modelcheck/` 6 文件 / 24 个 `check*` 函数 |
| 实例期取值校验 | 已实现 | 【代码】`validation/engine.go:33` |
| **零框架依赖** | **已守住** | 【代码】`go.mod` 直接依赖仅 `yaml.v3` |
| 事实与图 | 已实现 | §store/supabase/§、§store/cypherlite/§ 和 §store/graph/§ |
| 测试规模 | 41 测试文件 / 144 源文件 / 23429 行 | 【代码】文件统计 |

**核定结论：本单元是全平台实现最完整的部分。** 缺口都不是 P0。

### 8. 本体侧缺口

| 优先 | # | 现状 | 目标 | 机械判据 |
|---|---|---|---|---|
| P1 | G1-2 | 多领域包共存时导出类型唯一性无强制 | 装载第二个包时冲突即拒绝 | `modelcheck` 增加跨 `DomainExportsDef` 的 apiName 唯一性检查；两个同名导出的包必须报 error |
| P3 | G1-1 | `ValidationDef` 存在但多数属性未声明约束 | 关键属性必须有取值约束 | 统计 `Validation == nil` 比例，纳入校验报告并设阈值 |
| P3 | G1-3 | Supabase 升级风险 | 旧记录完整且可重复升级 | 对隔离模式新建、升级、重跑并核对记录和版本 |
| P3 | G1-4 | `NormalizeXxx` 需手工调用 | 装载即规范化 | 在 `Kernel.Apply` 内统一调用，未调用时报错而非静默 |

**G1-2 是「一个平台支撑 N 个场景」缺失的那一维** —— 装两个领域包会不会撞类型，目前没有机制回答。它同时是返工风险最高的一条：一旦有两个包在生产共存后才补强制，已有的重名类型需要数据迁移。

---

## 第二部分 · 查询面 OAG

代码位置：`cognitive-ontology/oag` + `cognitive-backend/reasoning`

**所有对本体的读取只经一个查询面**，并让每一轮读取携带完整的可见范围约束。

### 1. 职责与边界

**做什么**

- 统一查询入口：实例、关系、图遍历、schema 元查询
- 约束校验与归一：limit、一致性、部分结果策略
- 租户与生命周期过滤
- 证据与解释输出（支撑 I-2）
- 联邦查询计划

**不做什么**

- 不做写入 —— 写只经入库与 Action 漏斗
- 不做鉴权决策 —— 只消费约束，不生产约束
- 不做意图理解 —— 归 `reasoning` 层

### 2. 查询入口

```go
func NewService(ontology *schema.OntologyModel, registryStore registry.RegistryStore,
    relationStore registry.RelationStore) *Service                  // oag/service.go:19
func (s *Service) Query(ctx context.Context, req QueryRequest) (*OAGQueryResult, error) // :23
```

四条内部分支：`queryObjects`（:84）、`queryRelations`（:187）、`queryGraphTraverse`（:292）、schema 查询（`schema_query.go`）。

**收口要求**：OAG 是本体的唯一读入口。任何绕过它直接调 `RegistryStore.Query` 的代码路径都会绕过租户与生命周期过滤。

### 3. 请求契约

```go
// oag/types.go
type QueryRequest struct {                                   // :57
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

**`AsOf` 与 `ValidAt` 双时间轴已在契约中就位** —— 这是做时序回溯查询的基础设施，属于设计上少见的前瞻处。是否真正下推到存储层未核实。

### 4. 约束归一与校验

```go
func normalizeRequest(req QueryRequest) QueryRequest         // service.go:65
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

**limit 静默截断是隐患**：超过 100 直接改成 100，不产生 warning。调用方请求 1000 条得到 100 条且无提示，会把「被截断」当成「只有这么多」。建议截断时追加一条 warning，成本极低且通道已存在。

### 5. 结果契约

```go
type OAGQueryResult struct {                                 // :106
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

**`Evidence` 是可选输出** —— 这是 I-2 在研判侧仍为 E1 的原因：证据字段存在，但不强制填充。

### 6. 过滤下推路径

```
oag.Constraints.TenantID  →  registry.EntityFilter.TenantID  →  SQL WHERE tenant_id = ?
                              （store.go:6）                     （idx_entity_type_tenant）
```

`entity` 表已有 `idx_entity_type_tenant ON entity (entity_type, tenant_id)`（`migrate.go:354`）—— **索引层面已为租户过滤准备好，缺的只是把值传下去。**

### 7. 查询面现状核定

| 项 | 结论 | 证据 |
|---|---|---|
| 四类查询分支 | 已实现 | 【代码】`service.go:84/187/292`、`schema_query.go` |
| 约束归一（含 limit 上界） | 已实现 | 【代码】`service.go:65-83` |
| 约束校验 | 已实现，**仅覆盖 2 项枚举** | 【代码】`service.go:51-63` |
| 生命周期过滤 | 已实现 | 【代码】`service.go:212`、`:226` |
| 租户过滤函数 | 已实现，**空租户放行** | 【代码】`service.go:235` |
| 证据与解释输出 | 已实现（可选） | 【代码】`types.go:158/162` |
| 联邦查询计划 | 已实现 | 【代码】`oag/federation.go` |
| 图遍历 | 已实现 | 【代码】`oag/traverse.go` |
| 双时间轴 | 已声明，下推未核实 | 【代码】`types.go` |
| 测试覆盖 | 有 | 【测试】`service_test.go`、`traverse_test.go`、`federation_test.go`、`schema_query_test.go` |
| **租户值端到端传递** | **断链** | 见下节三段证据 |

### 8. 查询面缺口

| 优先 | # | 现状 | 目标 | 机械判据 |
|---|---|---|---|---|
| **P0** | G4-2 | `tenantAllowed` 空租户放行（`service.go:235`） | 空租户拒绝 | 空 TenantID 返回 `ErrInvalidConstraint`；两租户各一实体，A 查询不得返回 B 的 |
| **P0** | G4-1 | `Engine.Ask(ctx, query string)` 无身份（`reasoning/engine.go:71`） | 身份贯穿查询链 | `planner.go:202` 与 `engine.go:406` 均填 TenantID |
| P3 | G4-3 | 校验不含租户（`:51`） | 租户为必填约束 | 加入校验，四个测试文件补例 |
| P3 | G4-5 | `PermissionScope` 仅归一不校验 | scope 与身份匹配 | 越权 scope 被拒 |
| P3 | G4-6 | 双时间轴是否下推未核实 | 时序查询真实生效 | 构造历史态数据，断言 `AsOf` 返回历史值 |

**G4-2 是全部缺口中改动最小、收益最大的一条**：一行判断从「空则放行」改为「空则拒绝」。但它必须与 G4-1 同批上线 —— 单独改 G4-2 会让所有现有查询立即失败（因为没人传租户）。**这两条是原子的。**

租户断链的三段完整证据、修复后路径与 `AuthorizationSnapshot` 定义，见 `60-支撑面/README.md` 第二部分。

### 9. 两条设计判断

**判断一：词汇表封闭是约束，不是能力。** 新增场景不得新增第七类一等对象，唯一合法扩展出口是注册表（扩展行为实现，不扩展概念词汇）。开放词汇的后果是业务知识渗回引擎。**这一条无法用测试守住，只能靠 review** —— 属于已知的强制点空缺。

**判断二：测试守的是引擎行为，不是本体内容质量。** 41 个测试文件证明「引擎按声明执行」，不证明「声明本身对业务是对的」。后者需要领域专家评审，当前无机制。**把测试数量当作本体质量证据是误读。**
