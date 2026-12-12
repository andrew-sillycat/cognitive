# Cognitive 五层目标架构差距与未来交付清单

日期：2026-10-13（按本次请求日期）  
分析基线：`9b6f161`；目标：用户提供的《Cognitive 五层分层架构设计》Draft v0.2。  
性质：只读源码对照及未来目标建议，不修改该草稿、不将目标契约视为已批准实现，不恢复已归档的旧执行路径。

## 1. 总结

当前工程已有本体类型、校验、数据接入、Gateway、查询、确定性求值、来源/证据、设计态评审/发布和身份认证的基础。与五层目标的主要距离是这些基础尚未形成贯穿以下边界的完整契约：

1. **可信身份 → 租户/项目/对象授权**。
2. **候选 → 统一准入 → 持久逐条回执 → 历史事实 → 当前态投影**。
3. **ChangeSet/基线/评审 → 不可变制品 → 作用域内原子激活**。
4. **固定定义 + 固定事实/外部读取 + 权限/引擎版本 → 可解释重放**。
5. **外部 Harness → 有效执行授权 → 目标系统 → 可验证、幂等回执**。
6. **投影输入检查点 → 重建、恢复与结果核对**。

不建议按五层再搬一次目录，也不建议因为某个同名符号搜索不到就新增一套模型。优先复用现有语义类型与服务，通过少量真实垂直切片补齐契约和验收。

## 2. 实现状态与归档状态必须分开

- 根 `cognitive/` 兼容包已经退役：`abfb944`。
- FDE 本地 Run/提案批准执行/Shadow/动态 HTTP 绑定已完整归档：`9b6f161`。旧运行 endpoint 不再提供功能，不是 Guard 缺陷已经修好。
- 旧 Action/Orchestration 执行闭包正在后续归档任务中；本报告以固定提交分析，不把未完成工作写成完成。
- 旧 Capability、Logic reasoning/hybrid 执行、MCP 服务和直接演化写链按已批准计划继续归档。未来具备类似架构能力，不等于复活这些实现。
- 普通知识问答、词法/语义混合召回、确定性表达式/Function、定义契约和历史审计不因名字中含 reasoning/hybrid/runtime 而整体归档。
- 原 Draft 中 G4/G5 的路径已归档，D1 的“兼容迁移”建议与本轮“完整下线”决定不同。未来文档可记录决策结果，但本报告不自动改写用户草稿。

## 3. 已有基础：不应重复建设

| 已有基础 | 证据 | 保留意义与边界 |
|---|---|---|
| OIDC 验证及可信身份上下文 | `platform/authn/oidc.go:102–124`；`platform/transport/identity.go:60–75` | 已验证身份/tenant 不能被请求体覆盖；身份验证不等于项目成员和对象范围授权。 |
| Gateway 结构、身份和属性检查 | `foundry/gateway/object_gateway.go:147–217` | 不是无闸写入；但当前写入准入与 Processor 的信任/冲突规则不同，尚未统一为五层要求的政策。 |
| Processor 三态及候选端点映射 | `foundry/factingestion/processor.go:111–224` | accepted/rejected/needs-review 与 candidate→entity 映射已有库内逻辑；未在当前主装配找到完整对外交接链。 |
| 事实、快照与摘要契约/存储 | `ontology/fact/{model,store,snapshot,digest}.go`；`ontology/store/mysql/{fact_store,snapshot_store}.go` | 不必再造一套事实模型；需要明确权威地位、服务装配、范围过滤及实际写入者。 |
| Release/Commit 摘要、过期审批检查 | `fde/factory/release.go:473–477,557–558`；`commit.go:147–149`；`review.go:213–223` | 内容摘要绑定和 stale 批准失效已有价值，不应被替换成另一套名义审批；需串接明确的 ChangeSet/基线/影响对象。 |
| 固定 Release Compare 和三方 Merge | `fde/factory/diff.go:54–172`；`merge.go:54–120` | 不是只有草稿对草稿比较。差距是完整依赖影响、审批消费和范围内激活，不是从零重写 Diff/Merge。 |
| 候选变更/语义差异/审查类型 | `ontology/schema/governance_contracts.go:5–42` | CandidateChangeSet、SemanticDiff、ReviewRecord 已存在；类型存在不意味着各阶段有统一生产者/消费者。 |
| Builder/Workbench 设计态边界 | `fde/factory/ai_workbench.go:526–578`；`builder.go`及其测试 | 候选不直接成为发布主线；未来补持久化和授权，不能把内存丢失误称执行 fail-open。 |
| 确定性计算、查询与留痕 | `aip/function/runtime.go`；`aip/logic/expression.go`；`aip/graph`、`aip/recall`、`aip/trace` | 已有可复用基础。不同 trace/store 的持久性不同，不能笼统说“全部 trace 都只在内存”。 |

## 4. 关键差距及未来最小交付

优先级含义：**P1** 为当前活跃数据/授权/发布路径的重点；**P2** 为能力闭环补齐；**上线门槛**表示允许外部真实业务执行之前必须通过，不等同于当前已发现可利用的生产漏洞。

### 4.1 安全与作用域（横切五层）

| 目标/编号 | 当前差距与证据 | 未来交付 | 验收 |
|---|---|---|---|
| **P1：Workspace 租户与项目授权，R9** | Workspace 模型和服务签名未包含完整 tenant/project/member 边界；存储按 workspace id 查询。`ontology/store/workspace/workspace.go:11–20`、`mysql_store.go:67–100`；`fde/workspace/workspace_service.go:19–113`。Factory 权限检查主要是 read/write/publish 字符串，非资源归属校验。 | 将 Workspace 的可信租户与项目归属贯穿仓储、服务和每个读取/修改/发布入口；复用 Principal，不从 body 接收可信 tenant。管理员权限也须有明确可访问范围。 | 两租户、同租户两项目：已知其他项目 ID 也不能读取、修改、发布；角色权限正确但无成员资格仍拒绝；公开定义可见不授予业务数据读取权限。 |
| **P1：设计会话归属与持久性，⑤a/R9** | `MemAIWorkbenchStore` 是内存；会话与候选重启恢复未实现，handler 未串入完整项目授权。`fde/factory/ai_workbench_store.go:9`、`platform/transport/handlers_ai_workbench.go`。 | 持久设计会话/候选/材料引用，绑定 tenant/project/subject，读写都校验归属；维持候选不写 main 的现有测试。 | 重启后恢复同一候选；他人/其他项目 session id 不可访问；确认不会修改已发布定义或产生外部副作用。 |
| **P1/P2：查询及缓存的范围语义，R9** | 多个查询接口已有 TenantID；intent cache 仅按 query/span hash。`aip/intent/cache.go:24–42`。无 tenant key 不自动证明业务数据泄漏，但 scope/release 变化时的正确性未形成统一约定。 | 分类公共定义缓存与授权数据缓存；涉及私有数据或版本相关结果的 key 固定 tenant/project/data_scope/release/权限版本/模型版本等必要维度。 | 相同 query 在不同租户、项目、Release 和权限下不误用旧结果；权限撤回/定义更新触发失效。 |
| **P2：配额与并发** | 存在模型 max_tokens、工作区预算或采集 quota 等局部控制，不等于统一租户×项目配额。`foundry/collector/types.go`、`fde/factory/builder.go`、`cmd/cognitive/main.go`。 | 接入服务端预算、任务并发和资源占用计量；按可信 scope 分配。 | 一个项目耗尽预算不影响另一个；拒绝/排队可解释；重启后预算计量一致。 |

注：`trusted_header` 的安全性取决于是否只部署在可信、已认证桥之后；默认配置不是匿名攻击已复现的证据。生产边界应明确验证，而非靠代码注释假设。

### 4.2 接入、准入与事实（②→③）

| 目标/编号 | 当前差距与证据 | 未来交付 | 验收 |
|---|---|---|---|
| **P1：共享事实准入政策，D5/G1/R1** | Gateway 校验类型/身份/属性后 upsert，并设 active；Processor 使用 TrustGate、人工待审与字段冲突。`object_gateway.go:147–217`；`processor.go:144–245`。不能认定“所有写入都无检查”，但入口间政策不一致。 | 统一政策和最终写接口，人工/API与批量 adapter 复用，而非强制合并包。接入和计算模块只持候选提交端口；明确受控投影写接口。 | 同一候选经两种入口取得一致的授权、校验和冲突判决；绕过准入的权威写尝试失败。 |
| **P1：事实权威及当前态关系，D2/G2/R6** | 运行写链是 Pipeline→Gateway→Registry；Assertion/快照有实现，但未在当前 cmd 主装配找到统一事实写生产者。`processor.go:182–203`；`ontology/fact`；`ontology/store/mysql/fact_store.go`。 | 先批准 D2：推荐以追加断言作为历史依据，Entity 作为可重建当前态。制定旧数据迁移/读取兼容，不在 Registry 再建立第二套独立时态权威。 | 修订形成 supersedes 链；历史查询和当前态一致；迁移前后身份/来源保留，错误修订不能抹掉旧事实。 |
| **P1/P2：持久、逐条候选交接，②→③** | Processor 与候选 ledger 已有库/单测，但未见主入口装配；handoff ack 总体返回 Durable，默认内存 ledger 不足以证明跨重启持久。`processor.go:111–141`；`ledger.go`；`types.go`。 | 新建/收敛公开候选准入契约，逐条返回 candidate id、状态、理由、entity id、持久确认；不复活旧争议 Sidecar 执行链。幂等覆盖可信 tenant/source/content/process version/定位。 | 一个材料多个候选分别有结果；部分拒绝不伪装整批成功；重复/并发/进程重启后结果可查询且不双写。 |
| **P1/P2：提交与事件一致性，R1/R6** | Gateway upsert、provenance、事件监听顺序执行；`emit` 是内存 listener。`object_gateway.go:201–217,483–486`。未见持久 outbox 与权威写在同一事务中的主链。 | 同事务保存准入结果、历史记录和待发布事件；跨系统副作用采用可恢复幂等，不宣称分布式单事务。 | 提交后立刻宕机仍能补发；提交失败不发成功事件；重复投递不重复业务修改。 |
| **需决策：实体身份版本与旧 ID 兼容** | Gateway 使用 sha256 前16，Registry.ComputeEntityID 使用 md5 全32，分别用于现有不同入口。`object_gateway.go:489–492`；`ontology/registry/identity.go:12–26`。 | 固定身份计算/租户域契约，版本化并保留旧 ID 映射；不直接改 hash 漂移历史键。CandidateID 与 EntityID 不要求相等，现有 resolved 映射可保留。 | 同一权威身份跨入口解析一致，既有引用不会失效，不同 scope 不能合并错对象。 |

### 4.3 定义治理与发布（⑤a→③）

| 目标/编号 | 当前差距与证据 | 未来交付 | 验收 |
|---|---|---|---|
| **P1：统一基线变更及评审消费，D3/R1/R3** | 变更/差异/审查类型已有；审批已有 draft digest 和 stale 检查，但未形成统一的 BaseRelease→明确变更集合→影响→评审→发布链。`governance_contracts.go:5–42`；`review.go:213–223`。 | 复用 CandidateChangeSet 和现有状态机，把固定基线、实际变更内容、摘要、来源及评测/影响结果串为一个审查对象。摘要相等本身不是错误，差距是被审批对象与前后阶段的统一引用。 | 修改内容或基线使批准失效；审批者可定位具体差异/证据；合法空影响与“未完成影响计算”区别可见。 |
| **P1：作用域内原子激活与 CAS，R3/R9** | Deploy 两次写 deployment 与 active release；Rollback 先读后写，未见事务与 expectedCurrent CAS。`fde/factory/release.go:897–925,942–981`。 | 发布引用按明确 scope 管理，激活在事务中校验预期基线并更新记录。Workspace+env 已有键，不等于已完成 tenant/资产包/项目依赖范围。 | 注入第二次写失败时当前版本不变；并发同scope激活仅一个成功；项目A升级不改变项目B固定依赖。 |
| **P2：可消费的依赖影响，R4/D3** | Compare 和三方 Merge 存在；AffectedJourneys/AffectedAnalyses 等完整消费链未见。`diff.go:54–172`、`merge.go:54–120`、`governance_contracts.go:19–31`。 | 构建版本化定义依赖图，计算直接/间接受影响项并把结果提供给评审、评测选择和投影刷新。 | 改一个共享属性可定位相关Journey/分析/项目依赖；不影响的项目不被全量更新；循环和悬空引用明确失败。 |
| **需决策：Git/Gitea 权威归属** | Gitea CommitRelease 是基础设施镜像，当前权威写在 Workspace cognition。`fde/factory/commit.go:67`；`repository_gitea.go:123–190`。 | 明确权威存储和备份策略。只有将Git切为权威时，才增加其提交校验/回读/签名/同步完整性闸门；不为目标五层强推换存储。 | 可从规定的权威数据恢复同一个Release和来源记录；镜像失败不会被错误标为双边一致成功。 |

### 4.4 计算、记录重放与派生投影（③↔④）

| 目标/编号 | 当前差距与证据 | 未来交付 | 验收 |
|---|---|---|---|
| **P2：统一计算/重放信封，R3/R7** | 有事实 Snapshot、摘要、trace，以及确定性 Function；尚未形成同一条请求对 release/fact checkpoint/input/permission/engine 的完整绑定。`ontology/fact/snapshot.go`；`aip/reasoning/types.go:141–158`。 | 定义基于现有契约的计算记录信封：可信范围、定义与事实版本、输入摘要、引擎/模型版本、证据和结果。避免每个服务自行发明第二套Run原语。 | 固定输入确定性重算一致；模型历史回放不触发新模型调用；授权撤回后查看历史仍做当前权限检查。 |
| **P2：联邦读取证据与重放输入，G11/R7** | 有联邦resolver和 AsOf 请求字段；当前结果没有贯穿保存查询/绑定/读取时点/结果摘要和不可变输入。`ontology/oag/federation.go`。 | 在查询执行边界保存读取证据、result digest 和结果快照/不可变源版本；无法保存则明确重算限制，摘要不是结果数据本身。 | 外源更新/离线后，历史输出可从保存结果恢复；证据绑定正确；超时/拒绝/结果未知不伪成功。 |
| **P2：模型记录完整性与持久性** | ReasoningTrace/ReadValues 等可解释字段存在；QueryTracer 与当前 ReasoningLineage store 是内存。FullQueryTrace.LLMAnalysis 已有 Model 字段，但不能代表所有判断已记录模型版本。`aip/trace/query_trace.go:111–125`。`ontology/store/mysql/rule_trace.go` 与 `cmd/cognitive/rule_trace_store.go` 已有 SQL 适配，不应否认持久留痕与历史输出查询。 | 区分历史展示、记录回放与重新计算；补齐每次模型调用的真实输入/配置/模型版本/输出及事实证据绑定，统一保留与查询接口。 | 重启后恢复记录；回放返回原输出并标识当时版本；新的模型调用产生新记录，不覆盖旧判断。 |
| **P2：显式设计模拟契约，R2/R3** | `fde/factory/validation.go` 已有 `WithSnapshot(snapshot.Provider)`、`WithLogicDryRun` 和候选引用解析基础，不是完全不能评测候选。差距是显式 mode/toolset/不可写契约未贯穿；争议执行适配正在退役，不能将其当作未来合规模拟接口。 | 未来计算端显式接经过校验的候选快照、scope和工具集合；只读数据/隔离输出/生产写拦截由执行边界强制保证。 | 与发布模型不同的候选可正确评估；越scope读取/写入/生产工具调用拒绝；失败不产生成功Eval记录。 |
| **P2：投影检查点与恢复，R8/D4** | 图同步与向量缓存存在；schema向量缓存不是事实实例投影，完整checkpoint/版本/恢复操作链尚不足。`ontology/store/graph/sync.go`、`ontology/store/vecstore/vecstore.go`。 | 记录范围、Release、事实snapshot、模型/构建版本及检查点；按依赖选择重建。备份权威记录/原证据，投影从输入恢复。 | 删除投影后按检查点重建并核对摘要；模型版本改变可区分旧索引；备份恢复证明来源证据不丢。 |

**投影边界特别说明：** `rag_refs` 是派生索引回查引用，embedding入RAGFlow属于派生投影写，不应自动要求经过权威事实的Assertion/TrustGate。只有把分析/聚类结果采信为业务事实时，才提交独立候选进行准入。

### 4.5 外部 Harness（⑤b）

| 目标/编号 | 当前差距与证据 | 未来交付 | 验收 |
|---|---|---|---|
| **上线门槛：执行授权，R10/G6** | ActionProposal/GuardDecision 类型存在，本地FDE执行已下线。类型尚未表达/串接完整参数摘要、固定版本、执行主体、有效期和风险策略。`ontology/schema/runtime_contracts.go:60–86`。未在当前cmd主装配看到新的统一执行授权服务。 | 在现有契约上收敛可签发/可验证的授权；仅有效allow可继续，执行前重查当前权限与业务状态。计算/提案与外部执行分别授权，不恢复旧nil-guard路径。 | 缺上下文、权限、风险声明/Guard、过期、参数变化、版本不匹配一律不能执行；人工批准不能无条件覆盖硬约束。 |
| **上线门槛：可信回执与幂等，G13/R1/R6/R10** | ActionReceipt 有 ProposalRef、IdempotencyKey、结果/证据，但缺完整receipt/attempt区分和接收持久化闭环。`runtime_contracts.go:88–96`。 | 真实签发身份/完整性校验、独立receipt id和attempt id、逐条持久确认；Harness断网后补传；unknown结果先查询/对账再决定重试。 | 重复/乱序/伪造回执不改业务事实；同proposal多次尝试可解释；提交后宕机恢复无重复副作用。 |
| **P2：发布制品消费闭环** | DeliveryManifest/HarnessBinding及校验存在，不代表外部宿主已经完成授权和回执消费。`ontology/schema/solution_assets.go:202`附近。 | 选择一个真实Harness和测试系统，验证固定依赖/制品摘要、数据授权、执行授权、回执准入和业务证据关联。制品签名不替代执行授权。 | 固定Release→提案→授权→测试系统执行→回执→事实准入全链通过，并有至少越权、超时未知、重复补传三个负例。 |

## 5. 建议实施顺序（未来目标，不是本次自动实现授权）

### M0：完成争议实现隔离

当前已批准归档工作先闭合：旧运行链、路由、模型包不再成为可达替代路径。确定性新包、定义/事实与设计构建发布保持可用。记录每项“已归档/尚未实现新契约”，不以归档完成宣称治理实现完成。

### M1：批准三个基础决策，再做一个可信写入切片

先确定 D2事实权威、D3变更评审对象、D5共享准入政策。以现有一个领域对象为最小场景，打通身份/scope→候选逐条准入→持久回执→历史修订→当前态。同步补Workspace成员授权与审计。**不过早引入新的通用运行框架。**

### M2：作用域内发布与依赖固定

实现基线冲突、摘要批准失效、事务/CAS激活、项目依赖锁定、影响分析与选择性评测。检查失败不变当前发布引用，跨项目升级隔离。

### M3：确定性查询、读取证据与恢复

固定定义+事实检查点+输入/权限/引擎版本；先完成确定性重算和模型历史记录查询。再打通联邦输入留存、投影重建、权威/证据备份恢复。设计模拟只使用独立授权输入与隔离输出。

### M4：一个真实外部 Harness 闭环

补完整执行授权和回执契约，接测试目标系统，不在FDE重建生产运行中心。只有缺授权/过期/参数变化/结果未知/重复补传测试全部通过，才允许真实业务副作用上线。

## 6. 衡量进度的方法

不要再用目录数、类型数、文件存在或构建通过作为五层达成率。每个交付采用四种状态：

- **已有基础**：实现和用例存在，但不能覆盖完整目标。
- **决策已批准**：权威/作用域/失败语义有明确选择。
- **链路已接通**：生产装配、持久化、权限和失败处理闭合。
- **验收已通过**：正向场景、跨scope负例、并发/宕机/恢复证据齐全。

另外维护独立的归档状态，不把“旧风险入口已下线”计为“新目标实现已验收”。

## 7. 验证与研究边界

- 本报告主要基于指定源码与装配静态核查，没有对外部系统发请求，没有做攻击复现或真实跨租户访问试验，没有调用模型/生产Harness。
- “未见装配”指本仓当前 `cmd/cognitive` 主链未找到相应生产者/消费者，不等于否认所有工具、库或未来外部实现。
- OIDC的可信身份基础确认不等于其所有部署拓扑安全；trusted-header依赖外部桥的边界需单独验证。
- 一部分建议涉及未来契约选择，未获用户批准前不更改生产写链、存量ID算法或历史数据。
- 原Ingest内存任务竞态由独立会话处理，本报告不改实现、不宣称全仓race-clean。
- 归档工作继续并可能使路径/能力状态变化；以 `9b6f161` 固定分析基线，实施时需复核后续commit与归档清单。
