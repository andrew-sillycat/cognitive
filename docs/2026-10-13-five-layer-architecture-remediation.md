# 五层架构缺陷整改单（Codex 执行）

日期：2026-10-13
基线 HEAD：`abfb944`（refactor(architecture): 退役 cognitive 兼容层并收紧布局守卫）
上位设计：`document/20-architecture/00-纲领/2026-10-13-五层分层架构设计.md`（v0.2，§8 约束 R1–R10、§9 差距 G1–G17、§10 待决 D1–D6）

本文列出已在基线 HEAD 上用代码证据复核的架构缺陷，并拆成可执行任务。缺陷编号沿用设计文档的 G1–G17，新增 G18、G19；2026-10-14 根据用户旅程设计追加 G20–G22（T14、T15）。

> **2026-10-14 基线变化**：提交 `9b6f161` 已把 `fde/runtime`（Run、Shadow、批准执行）整体归档到 `old_argue/`。因此：
> - T1、T2a 的目标文件 `fde/runtime/run.go` 不再存在；`NewLogicGuard` 目前没有任何装配点。T1 只保留 `aip/logic/guard.go` 内的部分（作用域三态判断、无匹配规则时的默认处理）；调用方的修复改为 `BLOCKED: D10`，等确定新的执行授权入口后再做。
> - 执行前必须按第 0 节第 1 条，在新的 HEAD 上重新复核。

---

## 0. 执行规则

1. **先复核再动手。**开工前在当前 HEAD 重跑每条缺陷的"复核命令"。证据不再成立的，在任务下标注 `不适用` 并附命令输出，不要硬改。
2. **先红后绿。**每个改代码的任务先写失败测试并贴出 RED 输出，再实现到 GREEN。
3. **一个任务一个 commit。**提交信息沿用仓库风格，例如 `fix(aip): Guard 缺少作用域上下文时转人工`，中文描述。
4. **每个任务都要跑通 `make check`（exit 0）**，并报告 `go test -count=1 -json ./ontology/... ./...` 的 run/pass 计数，与基线对比。
5. **标了 `BLOCKED: Dx` 的任务只做盘点，不改代码。**这些任务等待人工决策，只交付盘点表。
6. **不做的事**：
   - 不调整目录结构，不拆服务。
   - 不修改 `document/` 下的上位设计文档；唯一例外是 T12 明确列出的文件。
   - 不碰 Ingest 已知竞态（由其他会话处理）。
   - 主检出不得执行 reset 或 clean。
7. **拿不准就停。**把任务标成 `BLOCKED` 并写明原因，不要猜。
8. **回写结果。**每个任务完成后，在本文件对应任务卡末尾追加"结果"段，内容包括 commit、RED/GREEN 测试名、`make check` 结果，以及仍然存在的问题。

---

## 1. 缺陷总表

级别含义：**P0** 执行正确性；**P1** 权限或写入边界；**P2** 能力缺失；**P3** 文档一致性。

| ID | 缺陷 | 证据（HEAD `abfb944`） | 级别 | 依赖决策 | 任务 |
|---|---|---|---|---|---|
| **G4** | Guard 调用未传 Domain/UnitRef/Scenario/Facts，声明了 `scope` 的约束规则匹配不上、被**静默跳过** | `fde/runtime/run.go:496-501` 只传 4 个字段；`aip/logic/guard.go` 的 `logicScopeMatches` 在 `scope.Domain != "" && in.Domain == ""` 时返回 false | **P0** | — | T1 |
| **G5** | Guard 默认放行：未命中规则时 allow；未装配时整段跳过 | `aip/logic/guard.go:83-87`；`fde/runtime/run.go:491` 的 `if s.logicGuard != nil` | **P0** | 未命中时的默认值依赖 D6 | T2 |
| **G18** | **新发现**：结构化管线的 GraphUpsert 节点经 `ObjectGateway` 直接 upsert 实体和关系，绕过 factingestion 的 TrustGate、候选台账和人工队列；与 `document/20-architecture/README.md` 中"02-数据管道 不放：Graph Upsert、正式化确权"冲突 | `foundry/pipeline/ingest_runtime.go:21,367,454,529`；`ingest_runtime_exports.go:7` | P1 | D5 | T3 |
| G1 | ABox 有两个写入口：gateway 自称"所有写入操作的统一入口"，factingestion 却直接持有存储写接口，不经 gateway | `foundry/gateway/object_gateway.go:16-18`；`foundry/factingestion/processor.go:3-11,45-59`；factingestion 中没有任何 import `foundry/gateway` 的文件 | P1 | D5 | T4 |
| G2 | ABox 两种存储模型并存：可变的 `registry.Entity` upsert 与只追加的 `fact.Assertion`（`SupersedesID`） | `object_gateway.go:82-87`；`ontology/fact/model.go:25-52` | P1 | D2 | T4 |
| G3 | TBox 有三套变更模型 | `fde/changeflow/types.go:61-67`（DraftChangeKind）；`ontology/runtime/evolution.go`（EvolutionRequest）；`ontology/schema/governance_contracts.go`（CandidateChangeSet） | P1 | D3 | T4 |
| **G7** | modelcheck 只要求非 constraint 类型的 reasoning 规则必须有 Prohibitions，**而 Guard 只评估 constraint 类型**，守门的规则恰好被豁免；Prohibitions 仅作为提示词注入 | `ontology/modelcheck/checks.go:73`（`l.LogicType != schema.LogicTypeConstraint`）；`aip/logic/dryrun.go:631` | P1 | — | T5 |
| **G8** | MCP 权限轴只声明、从未使用：所有已认证调用方都能调用全部工具 | `aip/mcp/auth.go:18` 是 `Permissions` 在 `aip/mcp` 中唯一出现的位置 | P1 | 默认授权策略（见 T6） | T6 |
| G6 | 运行态执行授权接口**不存在**：MCP 只暴露 `harvest_ask`、`ducha_task`，没有提案或执行授权工具；Guard 只装配在设计态的 `fde/runtime` | `aip/mcp/*.go` 工具清单；`cmd/cognitive/main.go:725` 是 `WithLogicGuard` 的唯一装配点 | P1 | D6 | T7 |
| G13 | `schema.ActionReceipt` 只有定义、**零使用**；外部 Harness 回执没有接收端。`fde/runtime` 另定义了 `FactoryRuntimeActionReceipt`，只记录人工决策 | `ontology/schema/runtime_contracts.go:88`；全仓 grep `ActionReceipt` 只命中该定义和 `fde/runtime/run.go:61,131,232` | P2 | D2 | T8 |
| G10 | DecisionRecord 全仓未定义；规则留痕按 `capability_run_id` 组织，与将要退役的 Capability 耦合 | 全仓 grep `type DecisionRecord` 为空；`ontology/store/mysql/rule_trace.go:104` 的 `ListByRun(capabilityRunID)` | P2 | D1、D2 | T9 |
| **G19** | **新发现**：`ExecutionPlan` 有两个同名类型，且都不是元模型 v1 定义的运行时动作计划 | `foundry/pipeline/plan.go:22`；`aip/intent/planner/types.go:29` | P3 | — | T9 |
| **G11** | 联邦查询会调用外部 resolver，但不产生任何读取证据（无查询摘要、读取时点、结果摘要） | `ontology/oag/federation.go:345` 调用 resolver；文件中没有 evidence/trace 字样 | P2 | 持久化依赖 D2 | T10 |
| G12 | 向量投影只按 `model_version` 分区，缺少定义版本、数据范围和来源摘要；图投影没有找到版本字段 | `ontology/store/vecstore/vecstore.go:38-42`；`sqlite_store.go:32-37`（PK = model_version, kind, item_key） | P2 | — | T11 |
| G9 | Capability/Orchestration 定义仍在 TBox 中，并被 15 个非测试文件引用 | `ontology/schema/orchestration.go`、`capability.go`；`aip/action/orchestration_engine.go` 等 | — | **D1** | T4（盘点） |
| G15 | `platform/README.md` 声称包含"审计、文件、凭证"，但不存在对应的包 | `platform/README.md:3`；`ls platform/` 只有 authn、capability、card、errors、jobcenter、modelcatalog、pagination、transport | P3 | — | T12 |
| G16 | `fde/README.md` 仍然说服务"在根 cognitive/ 兼容包内"，而该目录已删除，并被 `check_layout` 拒绝 | `fde/README.md:16` | P3 | — | T12 |
| G17 | 本体功能清单与代码不一致（包数、漏列 `fact/` 等，C1–C11） | `document/20-architecture/00-纲领/2026-10-09-本体三层架构与功能清单.md` | P3 | — | T12 |
| ~~G14~~ | ~~AIP 直接写权威存储~~ **按 import 复核未发现**：aip 中没有任何文件 import `ontology/store`、`foundry/gateway`、`foundry/factingestion` | grep 结果为空 | 关闭 | — | T13 加守卫防止回退 |
| **G20** | **2026-10-14 追加**：评审没有职责分离。提交与通过评审都只检查 `factory:write`；`Act` 不比较操作者与提交者 | `platform/transport/handlers_workspace.go:548`；`fde/factory/review.go:134-209` | **P0** | — | T14 |
| **G21** | **2026-10-14 追加**：评审操作者取自请求体，而不是已验证身份。评审 handler 没有像回滚、证据、Agent handler 那样注入 `UserID(ctx)`；actor 为空时记为 `"cognitive-factory"` | `handlers_workspace.go:551-556`（对照 `:159-161,198-200,296-298`）；`review.go:145-148` | **P0** | — | T14 |
| **G22** | **2026-10-14 追加**：默认认证模式下权限检查全部放行。`COGNITIVE_AUTH_MODE` 默认为 `trusted_header`；该模式下没有 Principal，`factoryPermissionOK` 直接返回 true；身份取自客户端请求头 `X-User-Id` | `cmd/cognitive/auth_wiring.go:24,42-44`；`platform/transport/identity.go:17-19,66-69` | **P0** | 生产认证模式（见 T15） | T15 |

---

## 2. 执行批次

| 批次 | 任务 | 说明 |
|---|---|---|
| **第一批：不依赖决策，立即执行** | T14、T1、T2a、T5、T10、T12、T13 | 按顺序执行；T14、T1、T2a 优先 |
| 第二批：需要一个小决策（本文已给出提议） | T6、T2b、T15（先盘点） | 人工确认提议后再执行 |
| 第三批：`BLOCKED`，只做盘点 | T3、T4、T7、T8、T9、T11 | 交付盘点表，供 D1/D2/D3/D5/D6 决策使用 |

---

## 3. 任务卡

### T1（G4）Guard 缺少作用域上下文时不得静默跳过 —— P0

**目标**：声明了 scope 的约束规则，在调用方没有提供对应维度时，判定为 `review`（原因：上下文缺失），而不是跳过。调用方尽量补全上下文。

**复核**：

```bash
sed -n 491,510p fde/runtime/run.go
grep -n 'func logicScopeMatches' -A8 aip/logic/guard.go
```

**步骤**：

1. **RED（aip/logic）**：构造一条 `LogicTypeConstraint`、`Scope.Domain="d1"` 并且 `Governs` 当前 Action 的规则；`GuardInput.Domain=""`。断言 `Decision != "allow"`，并且 reason 中含"上下文缺失"。对 UnitRef、Scenario 各加一条同样的用例。
2. **RED（aip/logic）**：`GuardInput.Domain="d1"` 时规则被评估；`Domain="d2"` 时规则不适用。这一条保持现有语义。
3. **实现**：把 `logicScopeMatches` 改为三态：匹配 / 不匹配 / 上下文缺失。scope 某一维非空、而输入该维为空，即为"上下文缺失"，按 `review` 计入 worst。
4. **调用方（fde/runtime）**：在 `run.go:496` 尽量补全 Domain、UnitRef、Scenario、Facts。来源可以是 release、solution、journey 或运行输入，具体从哪里取由你在代码中确认。**取不到就留空**，交给第 3 步的保守语义处理，不要编造。
5. **RED/GREEN（fde/runtime）**：运行一个带 scoped constraint 的场景，断言提案被标记为 `blocked_by_logic_guard` 或 review 状态。

**验收**：

```bash
go test -count=1 ./aip/logic/... ./fde/runtime/...
make check
```

报告中要列出因语义收紧而被改动预期的既有测试，并逐条说明理由。

**不做**：不改 Guard 未命中规则时的默认值（属于 T2b）。

### T2a（G5）Guard 未装配时提案不可执行 —— P0

**目标**：`FactoryRuntimeRunService` 没有装配 Guard 时，提案不能保持 `proposed` 可执行状态。

**步骤**：

1. **RED**：构造不调用 `WithLogicGuard` 的服务并产生提案，断言提案的 `GuardStatus == "guard_unavailable"`，并且状态不可执行。
2. **实现**：在 `run.go:491` 补上 `logicGuard == nil` 分支。
3. **RED/GREEN（cmd 装配）**：增加一个测试，断言 `cmd/cognitive` 装配出的运行服务确实带有 Guard。如果 main 的结构不便于测试，就提取一个可测的装配函数，但不要改变行为。

**验收**：`make check`；列出改动了预期的既有测试。

### T2b（G5）Guard 未命中规则时的默认值 —— `BLOCKED: D6`

**只做盘点**：

1. `schema.ActionDef` 中是否已有风险、副作用或影响范围类字段（列出字段名和行号）。
2. `cognitive-solutions/` 中所有 ActionDef 的清单，以及每条是否声明了风险。
3. 当前有哪些 Action 会因为"未命中规则"而被放行（基于测试数据或示例包）。

**提议，供人工确认**：ActionDef 必须显式声明风险等级；未声明的按高风险处理，未命中规则时判 `review`；只有显式声明为低风险的才允许 allow。

### T3（G18）结构化管线 GraphUpsert 绕过 TrustGate —— `BLOCKED: D5`

**只做盘点**，交付一张对比表：

| 检查项 | gateway 写入（`ObjectGateway`） | factingestion 写入（`Processor.Handoff`） |
|---|---|---|
| schema 校验 | ? | ? |
| 身份解析 | ? | ? |
| 字段策略与冲突 | ? | ? |
| 置信度 / TrustGate | ? | ? |
| 候选台账、拒绝理由 | ? | ? |
| 人工队列 | ? | ? |
| provenance | ? | ? |
| 变更事件 | ? | ? |
| 幂等键 | ? | ? |

另外列出：哪些管线模板或测试使用了 GraphUpsert 节点（`executePipelineGraphUpsert`），以及 `executePipelineQualityGate` 实际做了哪些检查。

### T4（G1/G2/G3/G9）写入口与变更模型盘点 —— `BLOCKED: D1/D2/D3/D5`

**只做盘点**，交付：

1. **ABox 写调用点清单**：全仓所有调用 `UpsertEntity`、`UpsertRelation`、`ObjectGateway.Write*`、fact store 追加接口、`Processor.Handoff` 的非测试位置，标注调用方所属层（按设计文档 §7 的映射）。
2. **两种存储模型的读方清单**：哪些代码读 `registry.Entity`，哪些读 `fact.Assertion`；两者是否同步，在哪里同步。
3. **三套变更模型的生产者、消费者与转换点**：DraftChange → ? → EvolutionRequest / CandidateChangeSet；谁调用 `runtime.Evolver.ApplyApproved`。
4. **D1 盘点**：引用 CapabilityDef、OrchestrationDef、LegacyScenarioPolicyDef 的 15 个非测试文件逐一列出用途；`cognitive-solutions/` 中声明了 orchestrations 或 capabilities 的包清单。

### T5（G7）取消 constraint 规则的 Prohibitions 豁免 —— P1

**步骤**：

1. **RED（ontology/modelcheck）**：一条 resolution 为 reasoning（或为空）、类型为 constraint、没有 Prohibitions 的规则，校验应报错。
2. **实现**：删除 `checks.go:73` 中的 `&& l.LogicType != schema.LogicTypeConstraint`。
3. **兼容检查**：用加载器校验 `cognitive-solutions/` 下所有领域包和方案包，以及仓库内 testdata 与示例包。**如果有真实包因此失败，不要修改这些包**，也不要把规则降级；列出失败的包和规则 ID，并把本任务标为 `BLOCKED`，等包的负责人补 Prohibitions。
4. **留痕**：Guard 评估 reasoning 型约束时，在 `GuardCheck` 中记录本次是否注入了 Prohibitions（例如在 reason 中带上计数），便于审计。

**验收**：`go test -count=1 ./ontology/modelcheck/... ./aip/logic/...`；`make check`。

### T6（G8）MCP 工具级权限 —— 需确认默认授权策略

**提议，供人工确认**：

- 每个 MCP 工具注册时声明所需权限，默认取工具名。
- 分发前检查 `AuthContext.Permissions`，缺少权限即拒绝（新错误码，fail-closed）。
- `StaticTokenVerifier` 的权限来自部署配置。现有部署配置需要显式列出 `harvest_ask` 和 `ducha_task`，否则调用会被拒绝。

**确认后执行**：先写 RED 测试（无权限被拒、有权限放行、未配置时全部拒绝），再实现，并同步更新部署配置与 `document/30-interface/mcp/README.md` 中的 AUTH-3 状态。

**顺带核实**：`ducha_task` 工具是否产生外部副作用。如果有，在报告中单独标出来。

### T7（G6）运行态执行授权接口 —— `BLOCKED: D6`

**只做盘点**：

1. `platform/transport` 与 `aip/capability` 中是否存在提案读取、执行授权或执行相关的 HTTP 端点（列出路由和 handler）。
2. 外部 Harness 现在通过什么接口拿到可执行内容（MCP、HTTP、制品），列出调用链。
3. 设计文档 §4.5.2 的执行授权契约（绑定提案、参数摘要、发布版本、执行主体、有效期、幂等键）与现有类型 `ActionProposal`、`GuardDecision` 之间的字段差距。

### T8（G13）执行回执接收端 —— `BLOCKED: D2`

**只做盘点**：`schema.ActionReceipt` 的字段与设计文档 §4.5.2（`receipt_id`、`attempt_id`、提案引用、目标结果、证据）之间的差距；`fde/runtime.FactoryRuntimeActionReceipt` 与它的关系，判断是否应当合并。

### T9（G10/G19）推理记录与 ExecutionPlan 命名 —— G10 为 `BLOCKED: D1/D2`，G19 可执行

1. **G19（可执行，P3）**：盘点两个 `ExecutionPlan` 各自的使用范围。如果 `foundry/pipeline.ExecutionPlan` 只在包内或少量位置使用，重命名为 `PipelinePlan`，或其他不与元模型冲突的名字。`aip/intent/planner.ExecutionPlan` 同样处理，重命名为 `IntentPlan`。改名属于纯机械重构，`make check` 必须保持全绿。如果引用面过大，就只做盘点并标为 `BLOCKED`。
2. **G10（只做盘点）**：`aip/trace` 和 `aip/observability` 当前怎样持久化判断与规则留痕，经由哪个接口、由谁注入；`rule_trace` 中与 `capability_run_id` 耦合的读写点。

### T10（G11）联邦查询返回读取证据 —— P2

**目标**：联邦查询每执行一次外部 resolver 步骤，就在结果中附带读取证据。**本任务不做持久化**（持久化依赖 D2）。

**步骤**：

1. **RED**：注册一个假的 resolver，执行一次包含 binding 步骤的查询，断言结果中带有 `ReadEvidence{connector_ref, release_ref, query_digest, as_of, result_digest, error}`；相同输入得到相同的 `query_digest` 和 `result_digest`；resolver 出错时也要产生带 `error` 的证据。
2. **实现**：在 `executeFederatedPlan` 中生成证据。两个摘要都对规范化 JSON 计算 sha256。`as_of` 优先使用 resolver 报告的时间，没有就用请求时间，并在证据里标明来源。
3. 现有返回结构如果需要扩展，只做向后兼容的增量字段。

**验收**：`go test -count=1 ./ontology/oag/...`；`make check`。

### T11（G12）投影构建元数据 —— `BLOCKED`，只做盘点

列出 vecstore 与 graph 写入的调用方，以及这些调用方手头已经有、但没有传入存储的信息（release_ref、数据范围、来源摘要）。如果需要做 schema 迁移，给出迁移草案，**不要执行**。

### T12（G15/G16/G17）文档一致性 —— P3

只允许修改以下文件：

1. `fde/README.md`：删除第 16 行对已删除 `cognitive/` 兼容包的引用，改为如实描述当前状态。
2. `platform/README.md`：第 3 行区分"已实现"（列出现有包）与"规划中"（审计、文件、凭证）。
3. `document/20-architecture/00-纲领/2026-10-09-本体三层架构与功能清单.md`：
   - 删除"18 个包"这类硬编码数字；
   - 补充 `fact/`（snapshot、digest、lineage、validate）、`semantic/`、`modelpack/`、`internal/memstore`；
   - modelcheck 补充 `function_checks.go`、`solution_asset_checks.go`；
   - store/mysql 补充 `fact_store`、`lineage_store`、`snapshot_store`、`rule_trace`、`schema_store`、`storage_binding`；
   - schema 补充 `governance_contracts.go`、`runtime_contracts.go`；
   - runtime 补充 `evolution.go`；journey.go 的描述补充 `JourneyGuardContract`；
   - 把 `registry/`、`provenance/`、`conflict/`、`source/` 从"L2 实例（Git）"表移到"服务于 L2 的代码"；
   - capability.go 和 orchestration.go 的"退役中"标注改为"迁移待决（D1）"，因为代码中没有任何退役标记。
   - 每处修改都要先用 `ls` 或 `grep` 核实，不要照抄本单。

**验收**：所有路径都实际存在；文档 frontmatter 的 `last_updated` 按 `document/20-architecture/README.md` 的时间字段规范更新。

### T13（R1 守卫）把已经满足的写边界写进 `check_layout` —— P1

**目标**：G14 已经复核为当前不存在。用守卫防止回退。**只加当前树上为绿的规则。**

**规则**：

| 来源前缀 | 禁止 import |
|---|---|
| `aip/` | `dintal.io/ontology/store`、`dintal.io/harvest/foundry/gateway`、`dintal.io/harvest/foundry/factingestion` |
| `foundry/pipeline`、`foundry/collector`、`foundry/datasupply`、`foundry/harvestschedule`、`foundry/supplyruntime` | `dintal.io/ontology/store` |

注意：`foundry/pipeline → foundry/gateway` 当前**存在**（G18），本任务**不得**加这条规则，留待 D5 决策后处理。

**步骤**：

1. 现有的 `layer_forbidden` 按顶层目录组织，需要新增"按子路径前缀"的规则机制，复用 `go_import_paths` 和 `_matches`。
2. **RED**：在 `scripts/test_check_layout.py` 中用 `tempfile.TemporaryDirectory` 植入违规探针，每条规则至少一个正例、一个负例，包括子路径以及别名、dot、raw 字符串形式的 import。
3. **GREEN**：在真实仓库上运行 `python3 scripts/check_layout.py` 必须通过。如果真实仓库为红，说明复核结论有误，立即停下并报告，**不要加豁免**。

**验收**：`python3 scripts/test_check_layout.py`；`make check`。

### T14（G20/G21）评审四眼原则在服务端成立 —— P0

来源：`document/40-ux-spec/spec/user-journey-driven-ux-spec.md` §6 J1、J2。

**复核**：

```bash
sed -n 531,565p platform/transport/handlers_workspace.go
sed -n 134,209p fde/factory/review.go
```

**步骤**：

1. **RED（platform/transport）**：带已验证 Principal（Subject=`alice`）的 POST 评审请求，请求体中 `actor="bob"`；断言保存的事件 `Actor == "alice"`，即请求体中的 actor 被忽略。
2. **实现**：在 `handleWorkspaceReview` 的 POST 分支，与回滚 handler（`:159-161`）相同，用 `UserID(r.Context())` 覆盖 `req.Actor`。
3. **RED（fde/factory）**：`alice` 提交 → `alice` 批准，返回错误（例如 "approver must differ from submitter"）；`alice` 提交 → `bob` 批准，成功。驳回同样适用这条规则。
4. **实现**：`Act` 在处理 approve 和 reject 时，从 `History` 中找到当前 revision 最近一次 submit 事件的 actor，与当前操作者比较，相同即拒绝。
5. **RED**：操作者为空（无身份）时 approve 和 reject 必须失败，不得回退为 `"cognitive-factory"`。submit 是否允许匿名，按现有测试的期望处理，并在报告中写明。
6. 列出因此改动了预期的既有测试，逐条说明理由。

**验收**：`go test -count=1 ./fde/factory/... ./platform/transport/...`；`make check`。

**不做**：不新增评审专用权限点。权限点拆分属于 G8/T6 一类的授权模型问题，另行决策。

### T15（G22）默认认证模式下的权限放行 —— 先盘点，再按决策执行

**只做盘点，不改代码**，交付以下内容：

1. `deploy/`、`docker-compose.yml`、`.github/workflows/`、`config*.yaml` 中 `COGNITIVE_AUTH_MODE` 的实际取值，以及各部署形态（本地、SIT、生产）分别使用哪种模式。
2. `trusted_header` 模式下，Nexus 网关是否会剥离客户端自带的 `X-User-Id`、`X-Org-Id` 请求头。如果仓库内找不到证据，就写"仓库内无证据"。
3. `factoryPermissionOK` 的所有调用点数量，以及 `trusted_header` 模式下这些检查实际是否生效。

**提议，供人工确认**：

- `factoryPermissionOK` 在没有已验证 Principal 时，**只在 `disabled` 模式下**放行；`trusted_header` 模式按网关注入的权限头检查，如果没有权限头就拒绝。
- 默认模式由 `trusted_header` 改为必须显式配置：未配置时启动失败，而不是静默采用兼容模式。

确认后，再按先红后绿的方式实现。

---

## 4. 交付物

1. 第一批每个任务各一个 commit，任务卡下追加结果段。
2. 第三批的盘点表直接追加在对应任务卡下。
3. 末尾追加一张汇总表：任务、状态（完成 / 不适用 / BLOCKED）、commit、测试计数变化、遗留问题。
4. 不得宣称"架构整改完成"。本单只覆盖列出的缺陷；D1–D6 仍然待人工决策。
