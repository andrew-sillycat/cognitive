# Cognitive 仓库最终目录方案：Claude Code 评审稿

**状态：第一阶段目录平移和第二阶段主要垂直迁移已执行；本稿作为 Claude Code 后续收敛兼容层的基线。**
**基线仓库：** `/Users/andredw/workspace/cognitive`  
**本稿覆盖此前使用 `backend`、`cognitive-app`、`web-pc` 的目标目录描述。**

**当前实现状态：**

- `backend/` 已移除；Go 模块已上移到仓库根，入口为 `cmd/cognitive/`。
- `cognitive-app/` 已移除；前端唯一入口为 `web/`，共享包为 `packages/`。
- `platform/`、`foundry/`、`aip/`、`fde/` 已接收主要垂直包；原 `cognitive/` 仍是待继续收缩的兼容包。
- 当前已进一步迁移：`platform/transport/`、`platform/errors/`、`aip/recommend/`、`aip/cluster/`、`aip/mcp` 的通用协议、`foundry/oag/`、`foundry/glossary/`；它们不再从 `cognitive/` 提供领域实现。
- 资产槽位覆盖和上传绑定已迁移到 `foundry/assets/`；`cognitive/asset_compat.go` 仅保留旧装配别名。
- 模型注册、能力绑定和健康探测已迁移到 `platform/modelcatalog/`；它不属于本体或 AIP 执行域。
- 问答入口和 QA 反查索引已迁移到 `aip/ask/`；推理本身继续由 `aip/reasoning/` 提供。
- 混合召回已迁移到 `aip/recall/`；语义召回只返回候选，不能单独终裁。
- ABox 实例事件时间线已迁移到 `foundry/instances/`；它是事实层的投影，不属于 AIP Journey 运行层。
- Logic dry-run、Guard、运行态 LogicEngine、Logic 列表和 Skill 适配器已迁移到 `aip/logic/`；旧 `cognitive/` 仅保留兼容别名。
- 数据源列表、字段 Schema 和持久化 Schema 缓存已并入 `foundry/datasupply/`；`cognitive/data_source_compat.go` 只保留旧装配别名。
- 来源覆盖聚合也已并入 `foundry/datasupply/`；`cognitive/source_supply_compat.go` 只保留旧装配别名。
- 知识、事实和推理溯源的工作台视图投影已并入 `foundry/lineage/`；`cognitive/lineage_view_compat.go` 只保留旧装配别名。
- 旧短流程 `OrchestrationService` 已并入 `aip/action/`；`cognitive/orchestration_compat.go` 只保留兼容装配。它不扩展新的业务本体编排模型，长任务统一走 Journey。
- AI 辅助语义 Builder 和项目 Copilot 已并入 `fde/factory/`；`cognitive/factory_builder_compat.go` 只保留旧 HTTP 装配和测试兼容。
- 行业方案包导入已并入 `fde/factory/pack_import.go`；`cognitive/factory_design_compat.go` 只保留旧调用方别名。
- 项目语义提交、Diff 和三方 Merge 已并入 `fde/factory/{commit,diff,merge}.go`；根包只保留旧调用方别名。
- 项目验证、数据集案例评测和 What-if 只读检查已并入 `fde/factory/validation.go`；根包只保留旧调用方别名。
- 草稿发布、语义投影和产物登记已并入 `fde/factory/release.go`；根包仅保留兼容包装，HTTP 通过最小发布契约接收两者。
- 对象/关系写入准入网关已迁移到 `foundry/gateway/`；入图管线通过公开的读校验接口使用它，不再依赖旧包私有字段。
- Pipeline 契约、文档解析、抽取运行时和入图编排已拆到 `foundry/pipeline/`；事实入账、知识演化和 IngestService 已拆到 `foundry/factingestion/`，两者通过契约单向依赖。
- 元数据治理、来源分类、字段治理建议已拆到 `foundry/governance/`；`cognitive/governance_compat.go` 只保留旧符号别名。
- drafting 族已退役；`cmd/cognitive/` 和 `platform/transport/` 当前直接装配 Foundry、AIP、FDE 公开包，领域源码不再导入兼容包。
- 这次只完成物理边界和构建边界迁移，未把所有业务文件强行塞进错误的领域目录。

## 1. 最终命名决定

删除泛化目录边界：

```text
backend       → 根级领域目录 + cmd/cognitive
cognitive-app → web
web-pc        → web
features      → 直接按领域放在 web/src 下
cognitive-server → 只作为构建产物名，不作为源码目录
```

原因：

- `backend` 只描述技术位置，不表达 Foundry、AIP、AI FDE 的职责。
- `cognitive-app` 把产品名称重复了一层；仓库本身已经是 Cognitive。
- `web-pc` 暗示还有 mobile、tablet 等客户端，但当前没有这样的产品边界。
- `features` 适合普通前端功能，不适合我们按 Foundry/AIP/FDE 划分的产品架构。

## 2. 目标目录

```text
cognitive/
├── ontology/                              # 语义内核
│   ├── schema/                             # Object/Property/Relation/Event
│   ├── metamodel/                          # 元模型契约
│   ├── loader/                             # JSON/YAML/Model Pack
│   ├── modelcheck/                         # 结构、类型、引用检查
│   ├── fact/                               # ABox 事实契约
│   ├── query/                              # 语义查询和切片
│   ├── provenance/                         # 来源、证据、派生
│   └── store/                              # MySQL/SQLite/图投影
│
├── platform/                               # Go 跨域基础服务
│   ├── modelcatalog/                        # 模型注册、绑定和健康探测
│   ├── capability/                         # 平台查询面与可用性清单
├── foundry/                                # 企业语义与事实底座
│   ├── assets/                               # 本体资产槽位、覆盖率和上传绑定
│   ├── instances/                            # ABox 实例事件和时间线
│   ├── gateway/                               # 对象/关系写入准入和变更事件
│   ├── datasupply/                          # 数据源、Schema、字段映射和数据集
│   ├── oag/                                  # 只读业务图查询适配
│   ├── glossary/                             # 术语、同义词、字典和分类
│   ├── graph/                               # 统一语义断言图（TBox/ABox）
│   ├── query/                               # 图切片和查询投影
│   ├── versioning/                          # 变更集、分支、发布快照
│   └── lineage/                             # 来源、证据、影响
├── aip/                                    # 认知编排和运行协议
│   ├── ask/                                  # 问答入口和 QA 反查索引
│   ├── recall/                               # 词法/语义/仲裁混合召回
├── fde/                                    # AI FDE 交付工作台服务
├── cmd/
│   └── cognitive/                          # 服务装配入口；产物可名为 cognitive-server
│
├── web/                                    # 唯一 Web 工作台
│   ├── src/
│   │   ├── platform/                       # 布局、导航、主题、身份、引用
│   │   ├── foundry/                        # 本体、事实、资源仓、连接、溯源
│   │   ├── aip/                            # 判断、Journey 消费、评测、推演
│   │   └── fde/                            # 我的工作、项目、调研、设计、交付
│   │       ├── workspace/
│   │       ├── research/
│   │       ├── builder/
│   │       ├── changes/
│   │       └── delivery/
│   ├── public/
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   └── index.html
│
├── packages/                               # Web 共享包
│   ├── auth/
│   ├── common/
│   ├── design-system/
│   ├── i18n/
│   ├── platform/
│   └── shared/
│
├── CognitiveFactory/                        # 领域包和上下文工程资产
│   ├── context_engine/
│   ├── cognitive_factory/
│   ├── runtime/data/industries/
│   ├── eval/
│   ├── tests/
│   └── docs/
│
├── cognitive-solutions/                     # 可复用方案资产
├── model_packs/                             # 基础模型包
├── deploy/
├── tools/onto-model/
└── docs/
```

## 3. 当前路径到目标路径

第一阶段已经完成物理迁移；下面记录当前源码边界和仍需拆分的兼容包：

| 当前路径 | 目标职责 | 状态 |
|---|---|---|
| `platform/authn/` | Platform 身份适配 | 已迁移 |
| `platform/jobcenter/` | Platform 共享作业基础设施 | 已迁移 |
| `platform/transport/` | 跨域 HTTP 适配和 JSON 路由 | 已迁移 |
| `platform/modelcatalog/` | 模型注册、能力绑定和健康探测 | 已迁移 |
| `platform/capability/` | 平台查询面与运行时可用性清单 | 已迁移 |
| `platform/card/` | 跨页面共享的卡片渲染契约 | 已迁移 |
| `platform/pagination/` | 跨域分页契约 | 已迁移 |
| `platform/errors/` | 跨域输入校验错误 | 已迁移 |
| `foundry/datasupply/` | Foundry 数据源与数据集 | 已迁移 |
| `foundry/assets/` | Foundry 本体资产槽位和覆盖率 | 已迁移 |
| `foundry/catalog/` | Foundry 外部解决方案包、业务资源目录摘要和 Solution 规则货架投影 | 已迁移 |
| `foundry/instances/` | Foundry ABox 实例事件和时间线 | 已迁移 |
| `foundry/collector/` | Foundry 原始资源采集 | 已迁移 |
| `foundry/factingestion/` | Foundry 事实入账与证据 | 已迁移 |
| `foundry/evidence/` | Foundry 证据节点与事实绑定 | 已迁移 |
| `foundry/snapshot/` | Foundry 已发布本体快照、模型包兼容、导入导出、校验与原子切换 | 已迁移 |
| `foundry/metamodel/` | Foundry 元模型只读投影 | 已迁移 |
| `foundry/oag/` | Foundry 只读业务图查询适配 | 已迁移 |
| `foundry/glossary/` | Foundry 术语、同义词、字典、分类和业务词汇 | 已迁移 |
| `foundry/harvestschedule/` | Foundry 数据采集调度 | 已迁移 |
| `foundry/lineage/` | Foundry 溯源 | 已迁移 |
| `foundry/businessmap/` | Foundry 业务版图、对象/关系/Logic/Action 只读投影 | 已迁移 |
| `foundry/entityworkbench/` | Foundry 对象工作台、字段覆盖、来源映射与对象提案投影 | 已迁移 |
| `foundry/analysis/` | Foundry 场景、质量、就绪度和本体健康投影及评分 | 已迁移 |
| `foundry/governance/` | Foundry 元数据治理、来源分类、字段建议与治理日报投影 | 已迁移 |
| `foundry/pipeline/` | Foundry 数据与语义管线、不可变 Row/Blob 制品存储 | 已迁移 |
| `foundry/supplyruntime/` | Foundry 数据接入运行工作区契约 | 已迁移 |
| `aip/engine/`, `aip/reasoning/` | AIP 判断与推理 | 已迁移 |
| `aip/logic/`, `aip/function/` | AIP 确定性 Logic/Function 原语、Guard、dry-run 和执行留痕 | 已迁移 |
| `aip/capability/` | AIP 事件路由、Action 门禁、能力运行和 dry-run | 已迁移 |
| `aip/action/` | AIP Action block、旧短流程编排兼容和结构化输出 | 已迁移 |
| `aip/statemachine/` | AIP Journey 生命周期解释器 | 已迁移 |
| `aip/graph/` | AIP 业务图遍历消费 | 已迁移 |
| `aip/intent/`, `aip/skill/` | AIP 意图与能力选择 | 已迁移 |
| `aip/recommend/` | AIP 候选指标与语义推荐 | 已迁移 |
| `foundry/cluster/` | Foundry 语义聚类与确定性分类 | 已迁移 |
| `aip/mcp/` | AIP 工具协议与最小装配契约 | 已迁移 |
| `aip/km/`, `aip/kmclient/` | AIP 上下文记忆和知识适配 | 已迁移 |
| `aip/trace/`, `aip/observability/` | AIP 运行留痕和观测 | 已迁移 |
| `fde/changeflow/`, `fde/refinement/`, `fde/review/` | FDE 变更、细化和评审 | 已迁移 |
| `fde/schema_plan/`, `fde/sopdiscovery/` | FDE 设计计划和 SOP 发现 | 已迁移 |
| `fde/workspace/` | FDE 项目空间、来源引用和项目 Journey | 已迁移 |
| `fde/factory/` | FDE Agent 配置、评审门禁和运行反馈 | 已迁移 |
| `fde/runtime/` | FDE 设计态验证适配、运行记录与 Shadow Run | 已迁移 |
| `cognitive/` | 历史兼容服务包 | 按垂直职责继续拆分 |
| `web/` | 唯一 Web 工作台 | 已迁移 |
| `packages/` | Web 共享包 | 已迁移 |

`backend/` 和 `cognitive-app/` 不再是当前源码路径；历史文档中的同名路径只表示迁移前位置。

### `backend` 词汇边界

`backend` 不得作为 Cognitive 的目录、Go module、领域包、服务名或前端产品概念。当前源码中的职责必须落在 `platform`、`foundry`、`aip`、`fde` 或 `cmd/cognitive`。

以下两类遗留名称需要单独处理，不能误认为新的架构边界：

- `tools/onto-model/backend` 是随 Onto-Model 带入的外部工具目录，暂不改动上游结构；它不参与 Cognitive 的 Go module，也不提供 Cognitive 的领域包。
- `BackendState`、`BackendGapState`、知识适配器的 `Backend` 配置字段属于迁移中的旧符号。新代码应改用 `ServiceState`、`ServiceGapState`、`Provider`；兼容层可以暂时保留旧符号，不能继续扩散。

## 4. 依赖规则

```text
ontology
   ↓
platform
   ↓
foundry
   ↓
aip
   ↓
fde
```

前端对应：

```text
web/src/platform
web/src/foundry
web/src/aip
web/src/fde
```

禁止：

```text
foundry → aip
foundry → fde
aip → fde
ontology → platform/foundry/aip/fde
领域包 → Web 页面
页面 → 数据库
```

`cmd/cognitive` 可以装配所有服务，但任何领域服务不能反向引用 cmd。

企业本体的定义和事实不拆成两套领域模型。它们都是 `ontology/fact.Statement`：通过 `layer=tbox|abox` 区分语义定义和事实实例，通过 `graph_ref` 区分企业/项目图。Foundry 负责图和发布，FDE 只提交 ChangeSet，AIP 只消费发布快照。

## 5. 页面归属

### Foundry

```text
资源仓库
企业语义
对象与关系
事实图谱
术语与数据标准
数据连接
语义溯源
版本与发布库
```

### AIP

```text
判断
Journey 消费
评测
模拟 / What-if
运行回放
Action 审计
Agent 上下文
```

### AI FDE

```text
我的工作
项目空间
调研与材料
AI 语义构建
ChangeSet / Diff
评审
交付管理
方案资产复用
```

用户界面不直接要求业务用户理解 Foundry、AIP、AI FDE。产品导航仍可使用：

```text
我的工作｜资源仓库｜资源连接｜验证推演｜交付管理｜系统设置
```

## 6. 不允许的迁移方式

Claude Code 评审时必须拒绝以下方案：

- 直接删除根 `cognitive` 兼容包。
- 直接把整个根 `cognitive` 兼容包移到某一个领域目录。
- 只改目录名，不调整 Go import 和依赖边界。
- 把所有共享类型继续堆进 `platform/types.go`。
- 新建三套数据库替代现有存储。
- 把 AIP 运行状态放入 Foundry TBox。
- 让 AIP 读取 FDE 草稿。
- 让 FDE 直接写 Foundry main。
- 让 Web 页面直接读取数据库。
- 为了改名一次性破坏所有 `/cognitive/*` 旧路由。

## 7. 建议迁移顺序

### 第一阶段：物理边界和可编译域包

已完成：

```text
根 Go module + ontology module
platform / foundry / aip / fde / cmd/cognitive
web / packages
```

验证命令：

```bash
make check
pnpm --filter @dintal/web type-check
pnpm --filter @dintal/web build:dev
```

### 第二步：服务装配拆分

将当前 `cmd/cognitive/main.go` 逐步拆为：

```text
cmd/cognitive/main.go
cmd/cognitive/foundry_wiring.go
cmd/cognitive/aip_wiring.go
cmd/cognitive/fde_wiring.go
cmd/cognitive/routes.go
```

### 第三步：后端领域切片

依次迁移：

```text
platform → foundry → aip → fde
```

每次只移动一个可编译的垂直切片，移动后运行：

```bash
make check
```

### 第四步：前端页面切片

先迁移共享布局和导航，再迁移页面：

```text
platform
  → foundry
  → aip
  → fde
```

每次迁移后运行：

```bash
pnpm --filter web type-check
pnpm --filter web build:dev
```

### 第五步：删除兼容目录

只有满足以下条件，才能删除：

- 没有 import 指向旧路径。
- 旧路由已经重定向。
- Go、前端、Python 相关测试通过。
- Docker 和 CI 已完成新路径构建。
- 用户当前工作区没有未迁移的文件。

## 8. 给 Claude Code 的评审提示词

请在 `/Users/andredw/workspace/cognitive` 评审这份目录整改方案：

```text
请审查 docs/2026-10-10-repository-layout-review-for-claude.md。

目标是把 Cognitive 单仓按以下边界整理：

- ontology：语义内核
- platform：共享服务基础层
- foundry：企业本体、事实、来源、版本和发布快照
- aip：基于 Foundry release 的判断、编排、Agent、评测和推演
- fde：项目、调研、AI 构建、变更集、审查和交付
- web/src/platform、foundry、aip、fde：前端对应领域
- packages：共享 Web 包
- CognitiveFactory：领域包、上下文工程和实验资产

请先只做评审，不要移动文件，不要删除文件，不要执行 git reset 或 git clean。

请输出：

1. 当前仓库中哪些路径会受到 backend → 根级领域目录的影响。
2. 哪些前端引用会受到旧路径 → web 的影响。
3. 当前根 cognitive 兼容包中最适合下一批迁移的 10 个文件或包。
4. 哪些文件存在循环依赖风险。
5. 哪些代码不应该归 Foundry、AIP 或 FDE。
6. Makefile、go.work、Docker、CI、启动命令需要修改的完整清单。
7. 前端 import、pnpm workspace、Vite alias 需要修改的完整清单。
8. 迁移后的最小可编译步骤。
9. 需要新增的架构测试和验收标准。
10. 如果发现目录命名或依赖方向不合理，必须给出替代方案和理由。

评审结论必须分为：

- 可以直接执行
- 需要先补充信息
- 当前不能执行

在没有输出评审报告前，不得进行大规模文件移动。
```

## 9. 评审通过后的实际第一批改动

第一批只允许做目录和装配改动：

```text
cmd/cognitive → cmd/cognitive
cognitive 领域包 → platform/foundry/aip/fde
旧前端应用 → web
旧共享包 → packages
```

不在同一个提交中混入：

- 本体模型改动。
- API 行为改动。
- UI 重新设计。
- 数据库迁移。
- Capability/Orchestration 删除。
- Keycloak 接入。

建议提交：

```text
chore(repo): move service entrypoint to cmd/cognitive
chore(repo): split first backend domain slices
chore(repo): flatten web application layout
chore(repo): move shared frontend packages to root packages
chore(repo): update build and deployment paths
```

每个提交都必须能回滚、能构建，并保留旧 API 路由兼容。
