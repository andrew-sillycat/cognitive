# Cognitive 工程仓整改计划：Foundry × AIP × AI FDE

**日期：** 2026-10-10  
**仓库：** `/Users/andredw/workspace/cognitive`  
**目标：** 将当前混杂的 Cognitive 单仓，按 Foundry、AIP、AI FDE 三个架构域重新组织，形成清晰的依赖方向、代码边界、数据边界和交付边界。

> **路径状态说明（2026-10-10）：** 本文早期章节中的 `backend/`、`cognitive-app/` 是整改前路径。当前源码已平移到仓库根级 `platform/`、`foundry/`、`aip/`、`fde/`、`cmd/cognitive/` 和 `web/`；后续实施以 [`repository-layout-review-for-claude`](2026-10-10-repository-layout-review-for-claude.md) 为准。
>
> **命名硬规则：** `backend` 不得作为 Cognitive 的目录、Go module、领域包、服务名或产品概念。本文迁移矩阵中出现的 `backend/...` 只表示历史来源位置；它不是目标路径，也不允许在新代码或新文档中继续扩散。外部 Onto-Model 自带的 `tools/onto-model/backend/` 属于第三方工具边界，单独例外。

**2026-10-13 代码核对：** `foundry/pipeline/` 的契约与运行编排、`foundry/factingestion/` 的 IngestService 与知识入图、`fde/factory/` 的 AI Workbench、`foundry/businessmap/` 与 `foundry/instances/` 的读模型族已经迁移。drafting 族已退役，governance Handler 已直接引用 `foundry/governance/`，`cmd/cognitive/` 和 `platform/transport/` 已不再导入 `cognitive/`。兼容包及其存量测试尚待后续收敛。

---

## 1. 先确定三块分别是什么

这次整改不是把三个产品简单改成三个目录，而是把三个不同的责任边界落实到代码、接口、存储和权限上。

```text
Foundry
企业本体、事实、来源、版本与发布快照
回答：企业是什么样？

AIP
基于已发布本体快照的判断、编排、行动、评测与运行记录
回答：遇到这件事怎么判断、怎么做？

AI FDE
项目、调研、AI 设计、变更集、评审和交付
回答：怎么把业务需求建设成可运行的语义方案？
```

依赖方向固定为：

```text
ontology kernel
      ↑
Foundry
      ↑
AIP
      ↑
AI FDE
```

更准确地说：

```text
platform ───────────────┐
ontology ────────────────┼──> Foundry ───> AIP ───> AI FDE
                         │
                         └──> shared contracts
```

实现上可以让 FDE 调用 Foundry 和 AIP 的公开接口，但不允许直接引用 AIP 的内部运行实现，也不允许 Foundry 反向依赖 FDE。

### 1.1 三块不是三个仓库

当前继续使用一个 monorepo。`backend` 不再作为 Cognitive 的目录、模块或业务边界名称：

```text
ontology/       独立 Go module，语义内核
platform/       共享基础服务
foundry/        企业本体、事实和版本资产
aip/            判断、编排、评测和运行契约
fde/            项目、调研、设计和交付
cmd/cognitive/  HTTP/API 装配入口
web/            Web 前端
CognitiveFactory/ Python 实验、上下文工程、领域包和历史资产
```

不要现在拆成 `foundry.git`、`aip.git`、`fde.git` 三个仓库。当前代码和数据库迁移很多，先拆包边界比拆仓库更安全。等三个团队拥有独立发布节奏、独立权限和独立部署单元后，再考虑拆仓库。

---

## 2. 目标代码仓结构

目标结构如下：

```text
cognitive/
├── ontology/                              # 语义内核，Foundry 的基础库
│   ├── schema/                             # Object/Property/Relation/Event 等定义
│   ├── metamodel/                          # 元模型契约
│   ├── loader/                             # YAML/JSON/model pack 加载
│   ├── modelcheck/                         # 结构、引用和约束检查
│   ├── provenance/                         # 来源、派生和证据模型
│   ├── query/                              # 语义查询与切片契约
│   ├── fact/                               # ABox 事实契约
│   ├── validation/                         # 基础语义校验
│   └── store/                              # MySQL/SQLite/图投影存储实现
│
├── platform/                               # 跨域基础服务
├── foundry/                                # 企业本体、事实、来源和版本资产
├── aip/                                    # 判断、编排、评测、Journey 消费和留痕
├── fde/                                    # 项目、调研、AI 设计、评审和交付
├── cmd/cognitive/                          # HTTP/API 装配入口，不放领域逻辑
├── web/                                    # 唯一 Web 工作台
│   └── src/
│       ├── platform/                       # 布局、导航、主题、身份和命令面板
│       ├── foundry/                        # 本体、事实、资源仓、连接和溯源
│       ├── aip/                            # 判断、Journey 消费、评测和推演
│       └── fde/                            # 我的工作、项目、调研、设计和交付
├── packages/                               # Web 共享包
├── CognitiveFactory/                       # Python 领域包和上下文工程资产
├── cognitive-solutions/                    # 可复用方案资产
├── model_packs/                            # 声明式基础包
├── deploy/                                 # 容器和部署
└── docs/                                   # 架构、迁移、ADR 和领域说明
```

### 2.1 必须避免的目标结构

不要演变成（这是禁止的旧写法）：

```text
backend/foundry/所有代码
backend/aip/所有代码
backend/fde/所有代码
```

当前正确写法是仓库根级的 `platform/`、`foundry/`、`aip/`、`fde/` 和
`cmd/cognitive/`。这里的 `backend/` 只在“整改前路径”或外部工具路径中出现，
不代表当前架构允许继续使用这个目录名。

如果三个目录只是把原来的平铺文件移动进去，但仍共享同一个 `types.go`、同一套全局 store 和任意调用关系，目录看起来分开，架构实际上仍然混乱。

必须使用接口和依赖检查真正限制方向。

---

## 3. 三块的模块归属

### 3.1 Foundry：本体底座

Foundry 独立回答企业语义和事实问题，不依赖 AIP 或 FDE。

| Foundry 模块 | 当前代码来源 | 目标职责 |
|---|---|---|
| 数据接入 | `backend/collector`、`backend/pipeline`、`backend/factingestion`、`backend/harvestschedule`、`backend/supplyruntime` | 数据源注册、采集、调度、转换、入库 |
| 本体定义 | `ontology/schema`、`ontology/loader`、`ontology/modelcheck`、`backend/cognitive/entity_type*`、`entity_workbench*` | TBox、对象、关系、Logic/Action/Journey 定义 |
| 词汇标准 | `backend/cognitive/vocabulary*`、`dictionary*`、`source_glossary*`、`synonym*` | 术语、同义词、字典、数据标准 |
| 事实与实例 | `backend/cognitive/instance*`、`object_gateway`、`oag_adapter`、`ontology/fact`、`ontology/query` | ABox、实例、事实、时间线、语义查询 |
| 版本发布库 | `factory_commit.go`、`factory_merge.go`、`factory_release.go`、`factory_repository_gitea.go` | Branch、Commit、Release、main 保护 |
| 血缘与权限 | `backend/lineage`、`ontology/provenance`、`backend/cognitive/governance*`、`authn` | 来源、影响分析、权限范围和审计 |

Foundry 对外提供的核心能力：

```text
GetOntologyRelease(releaseRef)
GetObjectDefinition(objectRef, releaseRef)
QueryFactSlice(sliceSpec)
GetEvidence(assertionRef)
GetImpact(ref)
CreateBranch(...)
CreateCommit(...)
CreateRelease(...)
```

Foundry 不负责：

- 具体 Agent 如何选择工具。
- 某个 Journey 当前运行到哪一步。
- 业务 Action 是否立即执行。
- FDE 项目的私有草稿如何组织。

### 3.2 AIP：认知编排和运行

AIP 只消费 Foundry 的已发布快照，不能读取 FDE 的草稿，也不能直接改变 Foundry 的 main。

| AIP 模块 | 当前代码来源 | 目标职责 |
|---|---|---|
| 判断执行 | `backend/reasoning`、`backend/engine`、`logic_*`、`function_runtime` | 执行 Logic/Function、产生判断结果 |
| 决策与留痕 | `rule_trace`、`backend/trace`、`decision` 相关代码 | 决策候选、证据、解释和回放 |
| Journey | `journey*`、`capability_runtime` 中的 Journey 部分 | 使用 JourneyDefinition，管理实例/状态/等待 |
| Action | `action_executor.go`、`action_log.go`、`action_block_executor.go` | Proposal、Guard、Receipt、Outcome |
| Agent | `intent`、`planner`、`skill`、`mcp` | 根据状态和授权选择语义能力与工具 |
| 评测推演 | `factory_shadow_run*`、`factory_runtime_report*`、`backend/observability` | Eval、Shadow Run、What-if、运行回放 |
| 知识访问 | `backend/km`、`hybrid_recall`、`query` | 受限检索和上下文构建；不拥有企业定义 |

AIP 的所有运行请求必须带：

```text
release_ref
agent_or_user_ref
tenant_ref
journey_instance_ref（如有）
input_slice_ref
risk_policy_ref
```

AIP 不能使用“当前最新本体”这种隐式指针。它必须使用明确的 `release_ref`，否则运行结果不可回放。

AIP 对外提供：

```text
BuildContext(releaseRef, sliceSpec)
Evaluate(logicRef, contextRef)
PlanAction(journeyRef, contextRef)
CheckGuard(actionProposal)
ExecuteAction(actionProposal)       # 只在外部运行授权存在时
RunEvaluation(evalSet, releaseRef)
RunSimulation(baseSnapshot, assumptions)
GetRunTrace(runRef)
```

### 3.3 AI FDE：交付工作台

AI FDE 是唯一面向“把客户业务建设出来”的工作区。它可以读取企业已经发布的资产，但只能在项目分支上形成 ChangeSet。

| AI FDE 模块 | 当前代码来源 | 目标职责 |
|---|---|---|
| 项目 | `handlers_workspace.go`、workspace service、`FactoryProjectsView.vue` | 项目、目标、成员、当前依赖版本 |
| 调研诊断 | `ResearchManagementView.vue`、`research.api.ts`、`sopdiscovery`、`factory_source_evidence` | 多模态材料、访谈、业务诊断和来源整理 |
| AI 设计 | `factory_copilot.go`、`factory_builder.go`、`ai_workbench*`、`recommend*`、`refinement` | 候选 Object/Relation/Logic/Action/Journey |
| 变更审查 | `factory_diff.go`、`factory_review.go`、`changeflow`、`review` | ChangeSet、Diff、影响、评审和合并请求 |
| 项目验证 | `fde/factory/validation.go`、`ValidationCenterView.vue` | 调用 AIP 的 Logic dry-run 和数据集适配，不重复实现运行时评测引擎 |
| 项目发布 | `fde/factory/release.go`、`ReleaseCenterView.vue` | 固化不可变 Release、语义投影和产物血缘；运行时绑定交给外部 Harness |
| 交付 | `factory_pack_import.go`、`factory_resource_binding.go`、`factory_feedback.go`、`model_pack_service` | 运行包、资源绑定、Harness 适配和交付反馈 |
| 资产复用 | `market_catalog`、`platform_capability`、`cognitive-solutions` | 方案包、模板、已发布资产复用 |

FDE 可以做：

- 创建项目分支。
- 上传和整理材料。
- 通过 AI 生成候选变更。
- 调用 AIP 做验证和模拟。
- 发起审查。
- 提交 ChangeSet。
- 请求 Foundry 合并和发布。
- 生成面向外部 Harness 的交付包。

FDE 不能做：

- 直接写 Foundry main。
- 在没有 release 的情况下让 AIP 读取草稿。
- 直接写生产事实。
- 绕过权限、评测或风险 Guard。

---

## 4. 共享层设计

三块之间允许共享协议，但不能共享所有实现。

### 4.1 `platform` 放什么

只放跨域的稳定基础能力：

- `authn`：身份解析、当前开发 mock、未来 OIDC 接口。
- `tenant`：租户、项目、用户、角色范围。
- `refs`：`object_ref`、`relation_ref`、`release_ref`、`evidence_ref` 解析。
- `transport`：HTTP、错误格式、分页、序列化和 request context。
- `audit`：统一审计接口，不实现业务事件。
- `files`：文件存储和附件引用。
- `secrets`：Secret 引用和注入接口。
- `contracts`：跨块 DTO 和端口接口。

### 4.2 不能放到共享层

以下内容不得为了避免 import 问题全部塞进 `platform`：

- `LogicEvaluator` 的业务实现。
- Journey 运行状态。
- 方案包的项目状态。
- Gitea 业务合并策略。
- 某个领域的对象结构。
- Agent 的提示词和工具选择规则。
- FDE 的页面专用 DTO。

共享层是最容易重新变成“万能垃圾桶”的地方。只允许稳定、跨域、有两个以上调用方的契约进入。

---

## 5. 依赖与权限边界

### 5.1 Go 包依赖规则

目标规则：

```text
ontology
  └── platform/contracts
        └── foundry
              └── aip
                    └── fde

cmd/cognitive 可以装配全部模块，不能被任何领域模块反向依赖。
```

更严格的要求：

- `ontology` 不导入 `backend`。
- `foundry` 不导入 `aip` 或 `fde`。
- `aip` 不导入 `fde`。
- `fde` 只能导入 AIP 的公开端口，不导入 AIP 内部 store、executor 和 runtime 实现。
- Handler 不直接读数据库，必须调用对应领域服务。
- Web API DTO 不直接作为领域模型复用。
- `main.go` 是唯一允许装配具体实现的地方之一。

可以在 CI 中增加简单的 import graph 检查，禁止：

```text
foundry → aip
foundry → fde
aip → fde
ontology → platform → foundry → aip → fde
领域服务 → cmd
```

### 5.2 写权限规则

| 操作 | Foundry | AIP | AI FDE |
|---|---:|---:|---:|
| 读取已发布本体 | ✓ | ✓ | ✓ |
| 读取 FDE 草稿 | ✗ | ✗ | ✓ |
| 写项目分支 | ✗ | ✗ | ✓ |
| 合并到 main | ✓（受审查） | ✗ | 请求，不直接执行 |
| 发布语义版本 | ✓（受策略保护） | ✗ | 请求发布 |
| 执行 Logic | 定义/查询 | ✓ | 调用评测 |
| 执行生产 Action | ✗ | 受授权执行 | ✗ |
| 建立运行包 | 提供 release | 消费 | ✓ |
| 写生产事实 | 按数据接入策略 | 通过受控 Action/回执 | ✗ |

当前暂不接 Keycloak，但接口设计要保留 OIDC 迁移位。开发环境使用 mock/trusted header 时，必须标明只限本地或隔离测试。

---

## 6. 数据和版本边界

### 6.1 Foundry 的事实

Foundry 保存或访问：

```text
TBox：定义、约束、关系和版本
ABox：对象实例、事实和事件
Evidence：来源、证据、处理活动
Release：不可变语义快照
```

AIP 消费 `release_ref`，不消费 `branch_ref`。

### 6.2 FDE 的变更

FDE 保存：

```text
workspace_id
project_id
branch_id
source_refs
candidate_change_set
review_state
eval_run_refs
commit_ref
```

候选变化不等于企业事实，不等于发布资产。

### 6.3 Git/Gitea 的职责

Git/Gitea 保存：

- 规范化后的语义定义。
- Journey、Logic、Policy、Action 定义。
- Connector schema 和 mapping。
- Eval manifest 与测试案例。
- Release manifest 和依赖摘要。
- 生成代码和适配器代码。

Git/Gitea 不保存：

- 密钥和 Token。
- 企业全量业务数据。
- 生产运行实例。
- 大型原始音视频。
- 仅用于临时协作的聊天内容。

### 6.4 Release 不可变

`release` 需要至少包含：

```text
release_id
package_id
parent_release_id
content_digest
tbox_refs
binding_refs
policy_refs
eval_summary
author/reviewer
created_at
```

AIP 的运行记录必须能回答：

```text
这次判断使用了哪个 release？
读取了哪些数据切片？
调用了哪个 Logic/Function 版本？
使用了哪些证据？
是否发生了 Action？
结果能否重新回放？
```

---

## 7. API 重组策略

### 7.1 不要第一阶段修改公开 API 前缀

当前 API 已经大量使用 `/api/cognitive/*`。第一阶段保留路径，按模块整理 handler：

```text
/api/cognitive/foundry/*
/api/cognitive/aip/*
/api/cognitive/fde/*
```

旧路径继续保留兼容：

```text
/api/workspace/*                  → /api/cognitive/fde/workspaces/*
/api/cognitive/factory/*          → /api/cognitive/fde/* 或 foundry/versioning/*
/api/cognitive/datasets/*         → /api/cognitive/foundry/datasets/*
/api/cognitive/runs/*             → /api/cognitive/aip/runs/*
/api/cognitive/validate/*         → /api/cognitive/aip/evaluations/*
```

兼容层只做路由转换，不复制业务逻辑。

### 7.2 API 归属建议

| API 领域 | 归属 |
|---|---|
| workspace、project、research、copilot、builder | FDE |
| object definitions、relations、facts、sources、vocabulary | Foundry |
| branches、commits、releases、main protection | Foundry |
| logic evaluate、journey run、action proposal、guard | AIP |
| datasets、eval cases、simulation、trace | AIP |
| review、diff、merge request | FDE 发起，Foundry 执行合并 |
| delivery、harness、pack export、feedback | FDE 调度，Foundry提供 release，AIP 提供兼容性/运行协议 |

### 7.3 HTTP Handler 层

当前 `main.go` 过重，需要拆出：

```go
foundry_wiring.go
foundry_routes.go

aip_wiring.go
aip_routes.go

fde_wiring.go
fde_routes.go
```

`main.go` 只做：

1. 读取配置。
2. 初始化数据库和基础服务。
3. 初始化 ontology snapshot。
4. 装配 Foundry、AIP、FDE。
5. 注册路由。
6. 启动 HTTP 服务。

---

## 8. 前端重组策略

架构三块和产品 UX 六个入口不是一一对应关系。

| 产品入口 | 架构归属 |
|---|---|
| 我的工作 | AI FDE |
| 资源仓库 | Foundry |
| 资源连接 | Foundry + FDE 配置 |
| 验证推演 | AIP，FDE 发起 |
| 交付管理 | AI FDE，消费 Foundry release 和 AIP 协议 |
| 系统设置 | Platform |

目标前端结构：

```text
src/features/
├── platform/
├── foundry/
│   ├── repository/
│   ├── ontology/
│   ├── facts/
│   ├── sources/
│   ├── vocabulary/
│   └── lineage/
├── aip/
│   ├── decisions/
│   ├── journeys/
│   ├── evaluations/
│   ├── simulations/
│   └── runs/
└── fde/
    ├── workspaces/
    ├── research/
    ├── builder/
    ├── changes/
    └── delivery/
```

路由目标：

```text
/foundry/repository
/foundry/ontology
/foundry/sources
/aip/evaluations
/aip/simulations
/aip/runs
/fde/workspaces
/fde/research
/fde/builder
/fde/delivery
/platform/settings
```

旧 `/cognitive/*` 保留重定向，不在第一次整改中全部删除。

UI 中不直接暴露“Foundry/AIP/FDE”作为业务用户必须理解的术语。架构上使用这三个域，产品上使用“我的工作、资源仓库、资源连接、验证推演、交付管理、设置”。

---

## 9. 当前文件迁移矩阵

> 本节的“来源”代码块保留 `backend/...`，只用于定位尚未迁完的历史文件；“目标”代码块必须使用当前根级领域目录。任何新文件、新包和新接口都不得创建 `backend` 命名。

### 9.1 第一批：公共层

从以下位置抽取真正共享的部分：

```text
backend/cognitive/authn
backend/cognitive/transport
backend/cognitive/compat.go
backend/cognitive/handlers_workspace.go 中的通用 request/context 逻辑
backend/cognitive/types.go 中的跨域引用、ID、分页、错误类型
```

目标：

```text
platform/authn
platform/transport
platform/refs
platform/contracts
platform/tenant
```

注意：不要把整个 `types.go` 直接复制到 platform。先按调用者拆成小文件，并保留类型别名兼容一段时间。

### 9.2 第二批：Foundry

优先迁移：

```text
ontology/schema
ontology/loader
ontology/modelcheck
ontology/provenance
ontology/query
ontology/fact
ontology/store

backend/collector
backend/pipeline
backend/factingestion
backend/harvestschedule
backend/supplyruntime
backend/lineage
backend/cognitive/data_source*
backend/cognitive/data_supply*
backend/cognitive/entity_type*
backend/cognitive/entity_workbench*
backend/cognitive/dictionary*
backend/cognitive/vocabulary*
backend/cognitive/source_glossary*
backend/cognitive/instance*
backend/cognitive/object_gateway*
backend/cognitive/factory_commit.go
backend/cognitive/factory_merge.go
backend/cognitive/factory_release.go
backend/cognitive/factory_repository_gitea.go
```

`factory_commit/release/repository` 目前由 Factory 命名，但其核心是版本仓库职责，应属于 Foundry；FDE 只调用其端口。

### 9.3 第三批：AIP

迁移：

```text
backend/engine
backend/reasoning
backend/trace
backend/observability
backend/cognitive/action_*
backend/cognitive/capability_runtime*
backend/cognitive/capability_dryrun*
backend/cognitive/factory_runtime_run*
backend/cognitive/factory_runtime_report*
backend/cognitive/factory_shadow_run*
backend/cognitive/journey*
backend/skill
backend/mcp
backend/km
backend/intent/planner
```

`CapabilityDef` 和 `OrchestrationDef` 不再扩展成新模型。现有兼容代码先保留，逐步让 Journey、Logic、Policy、Action 和 ExecutionPlan 取代其职责。

`backend/km` 若只是知识检索适配，应作为 AIP 的 context provider；若只是企业文档索引基础设施，则可以移动到 platform 的 data/search adapter，但不能让它成为第二个事实源。

### 9.4 第四批：AI FDE

迁移：

```text
fde/factory/builder.go
fde/factory/copilot.go
fde/factory/commit.go
fde/factory/diff.go
fde/factory/merge.go
fde/factory/review.go
fde/factory/feedback.go
fde/factory/pack_import.go
backend/cognitive/factory_resource_binding.go
fde/factory/validation.go               # 项目验证编排；旧 backend/cognitive/factory_validation.go 已迁移
fde/factory/release.go                  # 项目 Release 和产物登记；旧 backend/cognitive/factory_release.go 已迁移
fde/factory/agent_profile.go
backend/cognitive/handlers_workspace.go  # 按职责拆分
backend/sopdiscovery
backend/refinement
backend/review
backend/changeflow
backend/cognitive/ai_workbench*
backend/cognitive/drafting*
backend/cognitive/recommend*
```

其中 `builder.go`、`copilot.go` 和 `pack_import.go` 已经迁移到 `fde/factory/`；表中其余路径仍表示待迁移的旧实现位置。

`fde/factory/validation.go` 中的项目门禁只负责项目上下文、选择数据集、展示结果和生成只读验证记录；Logic 试跑通过 `aip/logic` 注入，规则执行不归 FDE 自己实现。

### 9.5 Python 与方案包

暂不把所有 Python 代码搬入 Go：

| 当前路径 | 目标边界 |
|---|---|
| `CognitiveFactory/context_engine` | AIP/外部运行时实验；通过 API/契约消费 Foundry release |
| `CognitiveFactory/cognitive_factory` | FDE 方案包构建、manifest 和交付实验 |
| `CognitiveFactory/runtime/data/industries` | 领域方案包数据，不是平台源码 |
| `CognitiveFactory/pca_runtime` | 外部运行时/兼容资产，单独标记 |
| `CognitiveSolution/*` | 解决方案资产，逐步统一到 solution package 格式 |
| `tools/onto-model` | 可选建模工具，不并入 CognitiveFactory 核心 |

先做包内边界和契约，再决定哪些 Python 组件要服务化、删除或保留。

---

## 10. 迁移实施顺序

### Phase 0：冻结基线和建立事实清单

目标：不破坏当前工作区。

动作：

1. 记录当前 `git status --short`、HEAD、启动命令和端口。
2. 保存当前编译、前端构建和测试结果。
3. 统计每个文件的调用方和 import 关系。
4. 给代码标记 `foundry/aip/fde/platform/unknown`，不移动文件。
5. 列出所有 `factory_*`、`capability_*`、`orchestration_*` 的调用关系。

验收：

- 有一份文件归属清单。
- 没有执行 reset/clean。
- 现有启动方式仍然可用。

### Phase 1：抽公共层

动作：

1. 提取 ID、Ref、错误、分页、租户上下文和鉴权端口。
2. 保留旧包路径的类型别名或转发函数。
3. 增加 import 依赖检查。
4. 拆出 `main.go` 中的基础装配。

验收：

```text
ontology 不依赖 backend
platform 不依赖 foundry/aip/fde 业务实现
foundry/aip/fde 都只依赖 platform contracts
```

### Phase 2：迁移 Foundry

动作：

1. 迁移 ontology 访问、事实查询和数据来源。
2. 把版本仓库服务正式命名为 Foundry Versioning。
3. 增加 branch/main/release 权限检查。
4. 固定 AIP 只能读取 release。
5. 将语义地图和资源仓库前端改用 Foundry API。

关键修复：当前历史代码存在“有写权限即可合并 main”的风险，必须新增 `factory:publish` 或等价的发布权限，且 merge 和 publish 必须经过审查状态。

验收：

- 创建 branch 不影响 main。
- AIP 无法读取 branch 草稿。
- release digest 可重新读取。
- 事实和定义的来源可查。

### Phase 3：迁移 AIP

动作：

1. 提取 Logic/Function 执行。
2. 将 Action 统一成：

```text
ActionProposal
→ GuardDecision
→ ActionReceipt
→ OutcomeEvent
→ Evidence/MemoryWrite
```

3. Journey runtime 引用 `release_ref`。
4. Eval/Simulation 只读基线快照和假设覆盖。
5. 将 runtime trace 和 observability 放到 AIP。

验收：

- 同一 release 和同一输入可以回放。
- 模拟不改变生产事实。
- 高风险 Action 没有 Guard 不能执行。
- AIP 无法写 FDE 项目草稿。

### Phase 4：迁移 AI FDE

动作：

1. 将项目、调研、材料和个人工作区收拢到 FDE。
2. AI Builder 只输出 ChangeSet。
3. Diff 以对象、关系、逻辑、行动、Journey、来源和影响为单位。
4. 调用 AIP Eval，不在 FDE 重写规则执行引擎。
5. 交付页选择 Foundry release 和目标 Harness。

验收：

- AI 不能直接修改企业 main。
- 项目能固定依赖某个 release，而非永远读取最新版。
- 调研只是材料资源，不自动生成或发布本体。
- 交付包可以被一个真实 Harness 消费。

### Phase 5：前端按架构域迁移

动作：

1. 新增 `/foundry/*`、`/aip/*`、`/fde/*` 路由。
2. 保留 `/cognitive/*` 重定向。
3. 页面组件移动到 `features/foundry`、`features/aip`、`features/fde`。
4. 产品菜单仍使用用户可理解的六个入口，不要求用户理解 Foundry/AIP/FDE。
5. 删除大 Hero、重复卡片和静态运行状态。

验收：

- 旧链接可跳转。
- 当前项目/资源/版本切换稳定。
- 空态、加载态和错误态不再伪装成零值。
- 日夜主题一致。

### Phase 6：交付与拆分评估

只有下列条件同时满足，才评估拆仓库：

- 三个域有稳定的公开 API。
- 有独立测试、发布和回滚流程。
- 数据迁移不依赖另一个域的内部表。
- 团队权限和维护责任已经分开。
- 单仓构建和部署已经成为明显瓶颈。

否则继续单仓，使用 Go package 和前端 feature 边界解决问题。

---

## 11. 测试和质量门禁

### 11.1 包边界测试

增加架构测试：

```text
TestOntologyDoesNotImportBackend
TestFoundryDoesNotImportAIP
TestFoundryDoesNotImportFDE
TestAIPDoesNotImportFDE
TestHandlersDoNotAccessStoreDirectly
```

### 11.2 Foundry 测试

- TBox 加载、引用和继承。
- ABox 事实写入、修订和双时间查询。
- 来源、证据和冲突。
- branch/commit/release 不可变性。
- main 发布权限。
- Gitea/local repository 适配器。

### 11.3 AIP 测试

- release snapshot 读取。
- Logic/Function deterministic evaluation。
- Journey state transition。
- Action Guard 和风险级别。
- simulation 不写生产。
- eval、shadow run 和 trace 回放。

### 11.4 AI FDE 测试

- project/workspace 隔离。
- research 资源和多模态附件。
- LLM 输出 schema validation。
- candidate ChangeSet 和 semantic diff。
- 审查后才允许提交。
- 交付包内容和 Harness capability check。

### 11.5 最小端到端验收

必须至少打通一个真实领域场景：

```text
材料上传
→ AI 生成候选对象/规则/Journey
→ 来源定位
→ Semantic Diff
→ Eval dataset
→ 人工审查
→ Commit
→ Release
→ 生成 Harness delivery manifest
```

生产 Action 不在该测试中执行。

---

## 12. 数据库与迁移策略

第一阶段不做大规模表重命名，避免把目录重构和数据迁移混在一起。

新增/明确以下逻辑表或前缀即可：

```text
foundry_branches
foundry_commits
foundry_releases
foundry_release_dependencies
foundry_sources
foundry_evidence
foundry_fact_versions
foundry_quality_events

aip_eval_runs
aip_simulation_runs
aip_action_proposals
aip_action_receipts
aip_journey_instances
aip_runtime_traces

fde_workspaces
fde_projects
fde_research_records
fde_change_sets
fde_reviews
fde_delivery_requests
fde_delivery_receipts
```

实际迁移时可以继续使用现有表，通过 `domain`、`release_ref`、`project_id` 和统一 ID 逐步增加约束。不要在第一阶段为三块复制三套用户、权限、文件和审计表。

数据库记录引用 Git/Gitea 的 commit/release；Git 内容记录数据库对象的稳定 ID。两边通过 `content_digest` 和 `release_ref` 对齐。

---

## 13. 当前高风险问题

1. `backend/cognitive` 平铺包有大量跨域调用，不能只做文件移动。
2. `factory_*` 同时承担版本仓库、FDE 页面、运行时和交付，必须按职责拆。
3. `capability_runtime` 和 `orchestration_*` 仍可能诱导继续增加旧抽象；先兼容、后退役。
4. `main.go` 装配逻辑过重，领域模块不应依赖 cmd。
5. 现有 `/api/cognitive/*` 路由含义混杂，第一阶段保留兼容，内部先分组。
6. 当前 SQLite、MySQL、Memgraph 功能并不完全等价，文档和 UI 不能宣称全部支持。
7. 当前 Worktree 有大量未提交和未跟踪改动，禁止清理作为“重构前准备”。
8. Gitea 是后台仓库实现，不应直接暴露给业务用户。
9. 当前不接 Keycloak；mock auth 只适合本地隔离开发。
10. 经营分析、合同评审、销售大师等领域包必须保持来源隔离，不要把示例规则升级成通用 Foundry 本体。

---

## 14. 第一阶段建议只做一个垂直切片

不要先搬完 144 个后端文件。先选择“合同评审”或“经营分析”中的一个场景，实现：

```text
AI FDE 项目
  └─ 读取项目材料
      └─ 生成候选 Object / Relation / Logic / Action / Journey
          └─ Foundry branch + ChangeSet
              └─ 调用 AIP Eval
                  └─ Diff + Review
                      └─ Foundry Commit/Release
                          └─ FDE Delivery Manifest
```

这个切片成功后，再按同样的端口扩展其他文件和领域。

第一阶段完成的标准不是“目录看起来分成了三块”，而是：

- AIP 只能读发布快照。
- FDE 只能写分支变更集。
- Foundry 是版本和事实的权威源。
- 评测只有一套实现。
- 旧 API 仍然可用。
- 新旧页面可以并行迁移。
- 同一份 release 能被外部 Harness 消费。

---

## 15. 推荐提交节奏

每个阶段单独提交，不要把文件搬迁、业务改动和 UI 改造混在一次提交：

```text
chore(platform): extract shared refs and transport contracts
refactor(foundry): move ontology and versioning services
refactor(aip): isolate snapshot evaluation and runtime contracts
refactor(fde): isolate workspace and change-set workflow
feat(api): add domain grouped routes with legacy aliases
feat(web): migrate cognitive routes to domain feature folders
feat(delivery): publish harness delivery manifest
chore(architecture): enforce foundry-aip-fde import boundaries
```

每个提交都要能够单独编译、测试或明确说明只做文件移动。不要在尚未建立边界测试前删除旧包路径。

---

## 16. 最终产品形态

用户看到的是一个简单的工作台：

```text
我的工作
资源仓库
资源连接
验证推演
交付管理
系统设置
```

架构内部是三块：

```text
Foundry：企业语义与事实的权威底座
AIP：已发布语义上的判断、编排与运行协议
AI FDE：面向项目的 AI 建设、审查与交付工作台
```

三块之间通过明确的 release、change set、evidence、eval run 和 delivery manifest 协作；不通过共享可变内存、全局最新模型或跨模块数据库直写协作。

