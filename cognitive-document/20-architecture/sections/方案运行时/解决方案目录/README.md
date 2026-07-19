---
title: 声明式解决方案目录与激活运行时
status: Draft
version: v0.1
designed_at: 2026-07-18
last_updated: 2026-07-18
parent: ../../../dintal-harvest-architecture.md
---

# 声明式解决方案目录与激活运行时

## 1. 核心决策

平台新增与 `cognitive-ontology`、`cognitive-backend`、`cognitive-app` 平级的第四个工程：

```text
cognitive-solutions/
```

该工程是持续积累的领域与行业解决方案**内容源**，不承载服务进程。解决方案采用 Skill 式声明发现：产品启动时扫描 `solution.yaml`，用户从目录中启用，不通过 zip、上传或路径输入导入。

```text
不是：上传 → 导入数据库 → 安装复制 → 激活
而是：发现 → 校验 → 解析依赖 → 锁定版本 → 激活引用
```

“模型包”保留为底层组合制品名称；面向用户统一称为“解决方案”。

## 2. 为什么不放在现有三个工程

| 工程 | 应保留职责 | 不应承载解决方案内容的原因 |
|---|---|---|
| `cognitive-ontology` | DSL、契约校验、快照编译 | 本体引擎不应拥有行业内容，解决方案也不限于本体 |
| `cognitive-backend` | 扫描、解析、激活、审计 API | 后端版本不应决定行业方案内容版本 |
| `cognitive-app` | 目录与环境管理 UX | UI 构建物不能成为模型和管线的事实源 |
| `cognitive-solutions` | 声明内容、版本锁、测试和文档 | 可独立累计、评审、发版与复用 |

## 3. 两层内容结构

领域与解决方案必须分开：

```text
DomainRelease                         SolutionRelease
语义所有权与演进边界                  场景组合与交付边界
├─ Object / Relation                  ├─ DomainRelease refs
├─ Logic / Policy                     ├─ Pipeline / Mapping
├─ Action / Capability                ├─ Skill / MCP / Tool refs
├─ Fact Schema                        ├─ View / default Policy
└─ SemanticContract                   └─ Tests / Docs / Activation inputs
```

- `DomainRelease` 拥有对象、关系、Logic、Policy、Action。
- `SolutionRelease` 引用多个不可变领域版本，不能取得语义所有权。
- 跨领域组合必须经过 `SemanticContract`，不能因装载方案而复制对象。
- 客户差异以 overlay 存在；变成通用语义后回流领域并重新发布。

## 4. 物理目录

```text
cognitive-solutions/
├── catalog.yaml
├── schemas/
├── domains/
│   └── <domain-id>/
│       ├── domain.yaml
│       ├── releases/
│       ├── contracts/
│       └── tests/
├── solutions/
│   └── <solution-id>/
│       ├── solution.yaml
│       ├── domains.lock.yaml
│       ├── overlays/
│       ├── pipelines/
│       ├── mappings/
│       ├── policies/
│       ├── views/
│       ├── tests/
│       └── docs/
└── templates/
```

`solution.yaml` 是唯一发现入口。扫描器不得依据任意目录名猜测方案内容。

## 5. Solution Manifest

```yaml
api_version: cognitive.io/v1alpha1
kind: Solution

metadata:
  id: economic-operation-analysis
  name: 经济运行分析
  version: 0.1.0
  status: preview
  industry: government-economic-analysis
  scenarios: [月度经济运行分析, 行业对比, 原因归因]
  owners: [economic-solution-team]

spec:
  compatibility:
    platform: ">=0.1.0"
    metamodel_epoch: cognitive-center-v0.2
  domains:
    - ref: domain://economic-monitoring
      version: 0.3.0
      contract: public
    - ref: domain://common-region
      version: 2.1.0
      contract: region-core
  components:
    pipelines: [pipelines/monthly-report-extraction.yaml]
    mappings: [mappings/futian-statistical-report.yaml]
    policies: [policies/assessment-boundary.yaml]
    views: [views/economic-analysis-workbench.yaml]
    skills:
      - ref: skill://extract-indicator-table
        version: "^1.2"
    mcps: []
    tools: []
  activation:
    mode: reference
    required_inputs: [document_source, target_storage]
    health_checks: [tests/smoke.yaml]
  tests: [tests/monthly-report-regression.yaml]
```

Manifest 只能声明引用与配置，不携带二进制插件、任意脚本、密钥或客户事实数据。可执行能力必须引用经过治理的 Skill、MCP、Tool 或平台算子。

## 6. 声明式发现

### 6.1 Roots

Phase 1 支持多个只读 root，优先级从低到高：

```text
1. 产品内置 root        cognitive-solutions/solutions
2. 组织扩展 root        配置的 solutions.d 目录
3. 工作区预览 root      当前 FDE 工作区，仅开发/预览环境
```

同一 `solution_id + version` 出现在多个 root 时，内容摘要必须一致；不一致视为供应链冲突，禁止覆盖。更高优先级 root 只能提供新版本，不能静默替换同版本内容。

### 6.2 发现流程

```text
Scan roots
  → Parse descriptors
  → Schema validation
  → Resolve Domain/Skill/MCP/Tool refs
  → Verify lock and content hashes
  → Compatibility and security checks
  → CatalogIndex atomic swap
```

扫描失败不能破坏当前目录索引。新索引全部验证成功后再原子替换；无效方案作为诊断项展示，不进入可激活列表。

### 6.3 刷新方式

- 开发环境：启动扫描 + 文件变化去抖刷新。
- 生产环境：随制品发布扫描，或管理员执行“刷新目录”。
- Phase 1 不做远程拉取；后续可将同一目录发布为 Git tag/OCI artifact，仍沿用相同 Manifest。

## 7. 激活而不是导入

激活是环境选择，不是内容复制：

```text
SolutionActivation
├─ environment_id
├─ solution_id / version
├─ lock_digest
├─ resolved_components[]
├─ snapshot_id
├─ activated_by / activated_at
├─ previous_activation_id
└─ status: validating | active | failed | rolled_back
```

流程：

1. 选择目录中的解决方案版本。
2. 补齐连接、目标存储等环境输入；密钥写 Secret Store。
3. 生成依赖和数据影响分析。
4. 在隔离上下文编译并运行 smoke/regression checks。
5. 生成不可变 Snapshot。
6. 原子切换环境 active 指针；失败保留旧指针。

数据库只保存激活记录、环境参数引用、校验报告和快照索引，不保存一份被“安装”的方案源码。

## 8. 核心运行时接口

```text
SolutionCatalog
  Scan(roots) -> CatalogIndex
  List(filter) -> SolutionDescriptor[]
  Get(id, version) -> SolutionDescriptor
  Diagnose(id, version) -> Diagnostic[]

SolutionResolver
  Resolve(solutionRef, environment) -> ResolvedSolution
  Diff(fromLock, toLock) -> DependencyDiff

SolutionActivator
  Plan(resolved, environment) -> ActivationPlan
  Activate(plan) -> SolutionActivation
  Rollback(activationID) -> SolutionActivation
```

建议 API：

| API | 用途 |
|---|---|
| `GET /api/solutions/catalog` | 已发现解决方案及版本、状态、诊断 |
| `POST /api/solutions/catalog/refresh` | 重新扫描配置 roots |
| `GET /api/solutions/{id}/{version}` | Manifest、依赖、能力、测试摘要 |
| `POST /api/solutions/{id}/{version}/plan` | 环境适配、依赖与影响计划 |
| `POST /api/solution-activations` | 校验并激活 |
| `GET /api/solution-activations/current` | 当前环境激活项 |
| `POST /api/solution-activations/{id}/rollback` | 回退到前一不可变快照 |

删除 `/import`、`/pull` 作为主路径。将来的远程同步属于制品供应链，不暴露为业务用户上传包。

## 9. 管理 UX

管理入口名称为“解决方案”，不再叫“模型包装载”。页面包含：

1. **方案目录**：紧凑列表，按行业、场景、状态筛选；数量只放在筛选 Tab。
2. **当前环境**：当前激活方案、锁摘要、健康状态和最近激活时间。
3. **方案详情**：业务场景、引用领域、组件依赖、必填环境输入、测试结果。
4. **启用计划**：依赖 diff、数据影响、兼容检查、缺失输入；全部通过后才允许启用。
5. **版本与回退**：版本历史、变更说明、锁差异、前一快照回退。

页面不提供 zip 上传、本地路径输入或“导入成功”状态。FDE 新建方案属于创作流程，产物进入 `cognitive-solutions` 评审，而不是在租户运行时随手上传。

## 10. 安全与治理红线

- 方案目录只读；运行时不得回写或修改源文件。
- 同 ID 同版本内容不可变；内容变化必须升版本。
- 锁文件和内容摘要不一致时禁止激活。
- 方案不得携带任意可执行脚本；执行引用必须经过资源治理。
- 连接密钥、客户事实、涉密文档和人工审核结果禁止进入方案仓。
- 方案激活不能绕过 DomainRelease、SemanticContract 或数据影响分析。
- 当前激活失败时必须保留旧快照，不能出现半切换状态。

## 11. 旧内容迁移

| 旧位置 | 目标 |
|---|---|
| `cognitive-document/50-model-packs/*` | 成熟内容迁至 `cognitive-solutions/domains` 或 `solutions`；文档仓留索引 |
| `cognitive-backend/model_packs/*` | 内容迁出；后端实现 scanner/resolver/activator |
| `cognitive-ontology/modelpack/loader` | 拆出通用 manifest validator 与 domain snapshot compiler |
| `model_pack` 安装表 | 迁为 `solution_catalog_entry`（投影）和 `solution_activation`（环境状态） |
| `/model-packs/import` | 废弃，替换为 `/solutions/catalog/refresh` 与 activation API |

现有内容先保持只读，逐包迁移并校验内容摘要；在新激活链路通过回归前，不直接删除旧目录。

## 12. Phase 1 验收

- [ ] `cognitive-solutions` 可独立版本化，不依赖三个运行时工程发布节奏。
- [ ] 后端能从配置 root 扫描 `solution.yaml`，无上传/导入步骤。
- [ ] 同 ID 同版本内容冲突会被阻断并给出诊断。
- [ ] 解决方案只引用 DomainRelease，不成为对象/Logic/Action owner。
- [ ] 依赖解析结果有 lock 和 content digest，激活不发生版本漂移。
- [ ] 激活通过预检后原子切换，失败保留上一快照。
- [ ] 管理页只有目录、启用、升级、回退，没有 zip 与本地路径导入。

