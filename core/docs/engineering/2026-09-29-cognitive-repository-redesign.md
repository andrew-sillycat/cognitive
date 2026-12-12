# Cognitive 代码仓重构设计

## 结论

当前仓库确实偏复杂。主要问题不是文件数量，而是同一件事有多套实现：

- `ontology/`、`backend/`、`CognitiveFactory/` 都有自己的包、方案、运行和发布概念。
- `CognitiveSolution/` 与 `cognitive-solutions/` 同时存在，历史包和当前包没有明确边界。
- 前端、Go 运行时和 Python Factory 对 Solution 的职责不完全一致。
- `Workspace` 目前只是注册表和数据源引用，还没有成为知识工程项目的主容器。

目标不是再增加抽象，而是让每个目录只负责一件事。

## 目标目录

```text
cognitive/
├── ontology/                 # Go module: 语义内核与知识包格式
│   ├── schema/               # Object/Property/Relation/Event/...
│   ├── loader/               # YAML、Solution、模型包加载
│   ├── validation/           # 引用、类型、状态、策略检查
│   ├── provenance/           # 来源和证据追溯
│   ├── store/                # 定义、版本和 Workspace 存储
│   └── runtime_contract/     # 运行时只读契约
├── runtime/                  # Go module: cognitive-server 和运行时服务
│   ├── api/                  # HTTP API
│   ├── facts/                # Fact/Event/Evidence
│   ├── journey/              # JourneyInstance 和推进
│   ├── actions/              # Proposal/Guard/Receipt
│   ├── projections/          # 查询投影和看板
│   └── auth/                 # 身份、权限、对象范围
├── factory/                  # Python package: 构建、测试、验证、发布
│   ├── build/                # source → artifact
│   ├── verify/               # structural/manual/dataset gates
│   ├── release/               # immutable release manifest
│   └── cli/                   # factory 命令行
├── solutions/                # 业务方案仓库，每个方案可独立从 0 到 1
│   ├── templates/
│   ├── shared/                # 可选共享定义，不是前置依赖
│   └── examples/
├── app/                      # Vue 产品界面
├── deploy/                   # 镜像、配置、迁移
├── docs/                     # 产品、架构、UX、迁移记录
├── tools/                    # Onto-Model 等开发工具
├── go.work
└── Makefile
```

这里的 `factory/` 是控制面，`runtime/` 是运行面。Factory 不执行生产 Action，Runtime 不负责构建测试。

## 最小职责边界

### ontology

只负责语义和定义生命周期：

```text
Object / Property / Relation / Event
Function / Logic / Policy / Action / Evidence
JourneyDefinition
Workspace definition storage
Solution source loading
```

不要放入 JourneyInstance、ActionReceipt、生产事实、运行日志和 Agent Loop。

`CapabilityDef`、`OrchestrationDef` 和 `ProcedureDef` 不进入新的核心模型。Capability 作为查询派生视图，动态编排由 Runtime 生成执行计划。

### runtime

只负责加载已发布产物和处理运行数据：

```text
Fact → Event → Journey decision → ActionProposal
→ GuardDecision → ActionReceipt → OutcomeEvent → Evidence/MemoryWrite
```

运行时不修改源定义，所有定义变更通过新版本发布。

### factory

只保留一条流水线：

```text
load → validate → build → test(optional) → verify → release
```

数据集是可选验证资产。纯人工方案至少做结构检查和人工验收，不需要伪造数据集。

### solutions

每个目录就是一个可读、可构建、可发布的知识工程仓库：

```text
solutions/sales-growth/
├── solution.yaml
├── ontology/
├── journeys/
├── logic/
├── policies/
├── actions/
├── mappings/
├── tests/                    # 可选
└── releases/                 # 生成或登记的版本，不放生产实例数据
```

方案可以从空白开始，也可以引用共享定义。共享定义是可选上游，不是创建方案的前置条件。

### app

只呈现工作流，不暴露代码层级：

```text
工作台
企业知识
业务方案
验证
发布
运行
管理
```

原语、Journey、规则和映射在当前业务方案内部呈现，不再作为左侧二级目录。

## Workspace、Solution 和企业知识

建议采用类 GitHub 的模型：

```text
Workspace = 一个知识工程项目/仓库
Solution = 仓库中围绕业务目标形成的交付定义
SolutionRelease = 一个不可变版本或 Tag
Enterprise shared definitions = 可选共享上游
```

如果一个 Workspace 只承载一个业务方案，前端不需要再显示两个独立对象；底层仍保留 Solution 标识，用于构建、发布、复用和多 App 绑定。

企业知识不应被设计成所有方案的根。方案可以从 0 到 1 构建，成熟定义再晋升到共享定义库。

## 迁移映射

| 当前路径 | 目标位置 | 动作 |
|---|---|---|
| `ontology/schema`, `loader`, `validation`, `provenance` | `ontology/` | 保留并收敛职责 |
| `backend/cognitive`, `transport`, `reasoning`, `factingestion` | `runtime/` | 按运行职责分组，去掉泛化的 backend 名称 |
| `CognitiveFactory/context_engine`, `cognitive_factory`, `eval` | `factory/` | 保留现有 Factory 内核，统一入口 |
| `cognitive-solutions/` | `solutions/` | 作为当前方案目录 |
| `CognitiveSolution/` | `archive/solutions-legacy/` | 先只读归档，确认无引用后再移除 |
| `cognitive-app/` | `app/` | 只做目录命名收敛，内部路由另行简化 |
| `cognitive-document/` | `docs/` | 合并产品和架构文档，研究材料单独归档 |
| `tools/onto-model/` | `tools/onto-model/` | 保留为可选建模工具 |

## 分阶段实施

### 阶段 1：先收口入口，不搬文件

1. 统一根目录命令：`make build`、`make test`、`make factory`、`make run`。
2. 统一 Solution 清单格式，保留旧格式只读兼容。
3. 为 Solution 增加“本地定义可独立加载”的路径，取消强制领域依赖。
4. 明确 Go 运行时只加载已构建产物或定义快照。

### 阶段 2：按职责移动

1. `backend` 重命名为 `runtime`，先保持 Go import 兼容，再逐包迁移。
2. `CognitiveFactory` 重命名为 `factory`，只保留一套 Python 入口。
3. 合并 `cognitive-solutions` 和经过筛选的历史方案，旧 `CognitiveSolution` 只读归档。
4. 文档集中到根 `docs/`，删除重复设计稿和过期名词。

### 阶段 3：删除兼容层

在所有方案迁移并通过构建、校验和运行验证后，再删除：

- 旧 `model_pack` 入口
- `CapabilityDef` / `OrchestrationDef` 的方案字段
- Factory 的重复别名
- `CognitiveSolution` 历史路径
- 前端二级导航和无实现页面

## 目前不做的事

- 不把企业本体做成所有方案的强制父工程。
- 不把 Dataset 做成所有方案的必填目录。
- 不新增 `ProcedureDef`、`CapabilityDef`、`OrchestrationDef` 替代层。
- 不把生产事实、JourneyInstance、凭据打进 Solution artifact。
- 不在一次改造中同时重写 Go、Python 和前端所有代码。

## 迁移验收标准

重构完成后，以下路径应该可以独立工作：

```text
空白 Solution
→ 只写本地 ontology + Journey
→ validate
→ build
→ manual verify
→ release sandbox
→ runtime load
```

同时，已有引用共享定义的 Solution 仍能：

```text
lock shared revision
→ build
→ verify
→ release
```

这两条路径都通过后，才说明仓库真正支持“从 0 到 1”和“共享知识复用”，而不是只换了目录名称。
