# CognitiveFactory 一级目录与建设目标

外部工作台参考与归属映射见：[FDE Workbench 参考与 CognitiveFactory 映射](./fde-workbench-reference-and-mapping.md)。参考重点是项目上下文、内部页签、AI 协作、文件版本和治理方式；一级目录和企业语义模型仍以本文为准。

## 设计原则

左侧只保留一级工作域。一级目录回答“现在要完成哪类工作”，页面内部再用页签、筛选器和上下文导航承载细节，不再把对象、规则、流水线等功能继续堆成二级菜单。

## 一级目录

| 一级目录 | 主要功能 | 主要产物 | 建设目标 |
| --- | --- | --- | --- |
| **工作总览** | 查看全局认知地图、项目进度、待处理事项、验证反馈、最新发布 | 全局状态、待办、风险提示、语义地图入口 | 让用户进入系统后立即知道“哪里有变化、下一步做什么” |
| **项目空间** | 以业务目标为入口，上传材料，生成对象/关系/指标/Logic/Action/Journey 候选；查看证据、语义 Diff、影响分析并提交变更 | 项目草稿、候选定义、证据包、变更集 | 把 AI 辅助构建作为主流程，人工 CRUD 只用于修正 |
| **数据中心** | 接入 API、数仓、BI、文件和人工数据；管理数据集、批次、字段、样例、质量、权限和采集任务 | 数据源、不可变数据集版本、数据质量结果、评测样例 | 让每个定义和评测结果都能绑定明确的数据来源与版本 |
| **企业本体** | 浏览语义地图、术语、分类、对象、属性、关系、指标、分析定义、Function、Logic、Policy、Action、Journey 和溯源 | 企业语义模型、事实、事件、证据、推理链 | 维护企业统一语义；事实和推理结果通过来源与证据可回放 |
| **资产仓库** | 浏览方案文件，查看提交、分支、语义 Diff、评审、依赖、模板、导入导出和 Release | 版本化方案、评审记录、不可变 Release、发布清单 | 用类 Git 的方式管理 JSON/YAML 语义资产，确保可审查、可回滚 |
| **验证中心** | 结构检查、来源检查、关系端点检查、规则评测、Journey 模拟、What-if、基线比较、人工案例和发布前检查 | 验证记录、评测结果、模拟步骤、差异结果 | 让“能运行”之前先证明“结构完整、来源明确、结果可解释” |
| **交付管理** | 选择 Release、目标 Harness 和交付清单，生成运行包并接收外部 Harness 的状态反馈 | 交付包、目标环境、反馈记录 | CognitiveFactory 只负责设计态交付；外部 Harness 负责生产执行 |
| **系统设置** | 管理成员、角色与范围、模型提供方、环境、Gitea、连接凭据、存储、审计、保留策略和配额 | 权限策略、环境配置、审计记录 | 把平台级治理集中管理，不污染业务语义工作区 |

## 各目录内部的组织方式

- **工作总览**：总览卡片、认知地图、最近项目、待办与反馈；首页读取项目、Journey、评审、Release 和外部 Harness 反馈形成的构建任务，动态显示“继续上次构建、待评审、需要重审、反馈待处理”和最近项目；不直接编辑定义，也不创建第二套任务数据。
- **项目空间**：项目列表 → 项目上下文 → AI 构建对话 → 候选定义 → 证据与 Diff → 验证 → 提交。材料与证据页签可直接选择数据中心的不可变数据集版本，项目只保存引用。这里是建设主入口。
- **数据中心**：数据源、采集调度、元数据画像和数据集使用同一页面内的页签切换；数据集页签展示不可变 profile 的 revision、digest、字段绑定和有限样例。带 `case_id` 与 `expected_status`（或 `expected`）的行会显示为“评测样例 / 标准答案”，没有标准答案的普通数据只用于字段和绑定预览。
- **企业本体**：用对象类型筛选和语义地图切换浏览，不把每一种原语做成左侧目录。
- Journey 定义现在在企业本体的定义库内独立筛选；旧的 `capability-orchestration` 路由仅保留兼容跳转，不再展示 Capability / Orchestration 编辑器。
- **资产仓库**：以仓库、分支、提交、评审和 Release 为主线；文件预览和语义视图并列展示。项目空间提供同一条版本流程的快捷入口。
- **验证中心**：评测、模拟、What-if 使用同一验证上下文，区别只由模式标签和输入面板体现。
- **交付管理**：按 Release、目标 Harness 和交付状态筛选，展示交付包、反馈入口和回到项目空间的构建任务；不承载生产运行实例。
- **系统设置**：设置项按“访问、模型、连接、存储、审计”分组显示在内容区。

## 构建目标

### G1：统一构建上下文

项目、企业语义、来源材料、数据集版本和历史变更进入同一 `ContextBuilder`。AI 每次生成都必须知道当前项目、目标、证据和版本边界。

### G2：原语与版本持久化

对象、属性、关系、事件、Function、Logic、Policy、Action、Evidence、Journey 等均以规范化 JSON/YAML 资产保存；通过设计提交、语义 Diff、评审和不可变 Release 管理版本。提交是可比较的设计检查点，Release 才是可部署版本。

方案层的 `Metric` 与 `AnalysisDefinition` 也进入同一候选、Diff 和 Release 链路。它们是由 Function、Property、Logic、Evidence、Journey 和报告模板组合出来的可复用分析资产，不会因此扩展底层元模型原语。

项目评审状态也由服务端持久化：`GET/POST /api/workspace/{id}/review` 支持草稿、待评审、通过、驳回和重审。评审记录绑定当前草稿的修订号与摘要；草稿内容变化后，旧批准自动失效。生产发布必须同时满足服务端验证通过和当前草稿评审通过，浏览器状态不能绕过发布闸门。

### G3：AI 生成候选变更

用户以业务目标和材料描述需求，`SemanticBuilder` 生成候选原语、来源引用、依赖关系和影响范围；`SchemaValidator` 负责结构校验，AI 不直接写生产定义。

### G4：语义地图与资产视图

工作总览和企业本体展示对象、关系、Journey、规则、证据和项目引用；资产仓库展示文件版本、提交和 Release，两者共享同一语义资产而不是维护两份数据。

### G5：评测、模拟和 What-if

数据中心提供可绑定的数据集版本和有界样例；验证中心运行规则评测、Journey 只读模拟和基线/假设比较。没有数据集时仍允许人工案例，但必须标记为人工验证。

### G6：交付与反馈闭环

验证通过后生成不可变 Release，交付管理将 Release 固定到目标 Harness 并生成运行包；外部 Harness 负责事实、事件、Action 回执、证据和报告产物。Harness 反馈形成候选变更，回到项目空间重新验证和发布。

## 一条完整主路径

```text
工作总览
  → 项目空间：提出目标并生成候选语义
  → 数据中心：选择数据源、数据集和样例版本
  → 企业本体：检查语义关系与证据
  → 验证中心：评测 / 模拟 / What-if
  → 资产仓库：语义 Diff、评审、提交、Release
  → 交付管理：选择 Harness、生成运行包、接收反馈
  → 外部 Harness：执行 Journey、保存运行状态与产物
  → 项目空间：根据反馈生成下一版变更
```

## 当前工程落点

- 前端一级导航：`web/src/fde/components/CognitiveNav.vue`
- 验证中心：`web/src/fde/views/ValidationCenterView.vue`
- 交付管理：`web/src/fde/views/FactoryWorkbenchView.vue` 的 `mode=delivery` 视图
- 数据集目录接口：`GET /api/cognitive/datasets`
- SQLite 本地运行会将数据集目录和不可变 profile 写入 `cognitive_factory_dataset`，验证引用 `dataset_id`、`revision`、`digest`；MySQL 装配暂时继续使用内存适配器，待数据集迁移方案确定后切换同一端口。
- 版本发布与交付绑定：`fde/factory/release.go`；资产仓库版本视图：`web/src/fde/views/EnterpriseOntologyLibraryView.vue`
- 设计提交与提交 Diff：`cognitive/factory_commit.go`、`cognitive/factory_diff.go`；项目空间的“提交检查点”会把当前草稿保存到 `main` 分支，资产仓库展示分支、父提交、摘要和定义数量。
- 设计态推演与运行包：`fde/runtime/` 仅作为可选的本地/宿主适配器，用于验证和联调，不是 CognitiveFactory 的产品运行中心；生产 Journey、Action、运行状态和 HTML/PPT 产物由外部 Harness 负责，CognitiveFactory 只登记交付包与反馈。
- 无数据集项目的人工案例接口：`GET/POST /api/workspace/{id}/validate/cases`。验证中心的“补充案例”只保存输入、事实和预期状态，不写入正式本体；之后仍需运行结构、引用和发布检查。
- 项目语义投影：`GET /api/workspace/{id}/semantic`；项目 Journey 状态：`GET /api/workspace/{id}/journey`；交付包和反馈：`GET/POST /api/workspace/{id}/deployments`、`GET/POST /api/workspace/{id}/feedback`
- 验证、评测、模拟和 What-if：`fde/factory/validation.go`
- 行业方案包导入：`POST /api/workspace/{id}/import-pack`。当前本地首个垂直切片为 `huasheng-contract-review`，将 59 个对象、55 个关系、81 个指标、20 个分析定义、3 个 Journey 和 99 条候选 Policy 导入项目草稿；候选保持 `pending`，关系的 `domain/range` 同时投影为项目语义图端点。包内 14 个规则案例会保存为项目测试案例，验证中心可在接受候选后执行只读评测。
- 合同规则评测目前对样例中已有确定性执行器的规则运行通过/失败判断；没有执行器的规则不会被猜测，会保留为人工复核。这使“14 条案例全部通过”代表可回放的真实结果，而不是把未知规则误报成通过。

### 首个真实方案包的 G5/G6 验收记录（2026-10-06）

在本地 SQLite 运行时创建了独立验收项目 `FDE参考闭环验收`，没有修改生产模型包或既有发布版本。通过 `huasheng-contract-review` 行业包导入后，项目草稿包含 317 个候选资产：59 个对象、55 个关系、81 个指标、20 个分析定义、3 个 Journey 和 99 条 Policy；包内 14 条测试案例被保存为项目测试集。

实际调用链如下：

```text
导入行业包
  → 接受候选并保存草稿修订
  → eval：14/14 通过，0 失败，0 待人工复核
  → submit review → approve review
  → 生成 staging 不可变 Release
  → 生成交付包并交给外部 Harness
  → Harness 执行并回传反馈
  → 创建项目构建任务，状态为 candidate
```

本次 Release 固定了草稿修订、草稿摘要和验证修订；交付包绑定 Release digest，并由外部 Harness 负责运行。反馈仍回到项目建设链，符合“设计态只交付 Release、问题回到项目空间”的边界。未知规则继续保持人工复核，不因通过样例而被自动放行。

## 工作台的基础交互

工作台的基础不是某个模型提供方，也不是一组 CRUD 表单，而是一个可回放的变更闭环：

```text
业务目标 + 材料
  → AI 生成候选原语
  → 证据与项目语义预览
  → 人工接受 / 修正 / 跳过
  → 结构、来源、关系、运行契约检查
  → 语义 Diff 与版本提交
  → 不可变 Release
  → 生成运行包并交给外部 Harness
  → 接收反馈，回到项目空间继续构建
```

因此页面上最重要的是“目标、候选、证据、质量闸、版本状态”五块信息。对象、关系、Logic、Action 和 Journey 仍然是底层原语，但不再分别占据左侧菜单；它们在项目上下文中由 AI 一次生成、逐项审查，并在企业本体中以统一语义地图呈现。模型网关可以替换 OpenAI、DeepSeek、Claude 或 Gemini，`ContextBuilder`、元模型校验、评测、Diff 和发布边界必须由 CognitiveFactory 自己控制。

当前交付配置要求发布请求先拥有与草稿修订匹配的服务端验证记录；纯人工方案可以走只读模拟和人工校验，不必强制绑定数据集，但数据集评测一旦选用，就必须同时锁定 `dataset_id`、`revision`，并可校验 `digest`。

当前交付管理读取项目 Journey、Release 和目标 Harness 配置；设计态模拟结果可以登记为验证产物，生产 HTML/PPT 由外部 Harness 或专用渲染器生成后通过反馈/产物接口回传，页面不会用演示数据冒充真实产物。

## 版本比较的当前实现（2026-10-06）

资产仓库的「版本历史」支持按项目选择基线 Release，与另一个 Release 或当前草稿比较；展开差异可查看新增、移除或修改定义的前后内容及来源。查询从所选项目的持久化 manifest 读取，历史比较不依赖当前草稿或最新发布指针。

- `GET /api/workspace/{id}/diff?base_release_id=…&target_release_id=…`：比较两个固定发布版本。
- `POST /api/workspace/{id}/commits`：将当前草稿保存为指定分支上的不可变设计提交。
- `GET /api/workspace/{id}/commits?branch=…`：读取项目提交历史。
- `POST /api/workspace/{id}/merge`：以共同基线执行三方语义合并；先预览冲突，确认无冲突后才可将结果写回项目草稿。
- `GET /api/workspace/{id}/diff?base_commit_id=…&target_commit_id=…`：比较两个设计提交。
- `POST /api/workspace/{id}/deployments`：固定 Release、目标 Harness 和交付包；生产执行与运行实例由外部 Harness 管理。
- `POST /api/workspace/{id}/feedback`：接收 Harness 反馈并自动生成项目级 `build_task`；`GET /api/workspace/{id}/tasks`：读取待处理构建任务。任务只引用反馈和不可变 Release，不直接修改生产规则。
- `GET /api/cognitive/factory/repository`：系统设置读取 Gitea 发布仓库的非敏感状态（提供方、仓库、分支和是否已配置）；token 只留在服务端，不返回浏览器。
- `GET /api/cognitive/datasets/{id}`：读取单个不可变数据集 profile，返回字段、绑定状态和最多 20 行设计态样例；不会返回全量生产数据。
- `POST /api/cognitive/datasets/import`：从 CSV/JSON 文件创建 `parsed` 数据集版本；Excel 文件会保留为 `parsing`，直到配置真实解析器，不会被误用于评测。上传内容只生成受限样例，原始文件通过来源锚点追溯。
- 仅传 `base_release_id`：比较指定版本和当前草稿；不传参数：保持原有“最近发布 → 草稿”行为。
- 版本缺失或其他项目下的版本不能被视为空基线；接口返回错误。页面区分加载中、读取失败、没有版本和筛选无匹配。
- 现在同时支持项目内设计提交比较、三方语义合并/冲突预览、Release 定义比较和固定 Release 运行回放；这仍不是任意 Git PR 的完整替代，远端分支同步、PR 审查和 Gitea 原生冲突解决仍待接入。
- Release manifest 同时记录通过评审的草稿修订/摘要，以及验证修订；验证记录同时绑定 `draft_digest`，所以同一修订号下的人工修改、AI 修改或合并写回也会使旧验证失效。如果验证选择了数据集，还会记录 `dataset_id`、`dataset_revision` 和 `dataset_digest`，运行回放可以定位发布依据。

企业本体的对象详情同时读取对象的 source mapping，展示连接器、字段映射数量和部分“业务属性 ← 源字段”关系；没有绑定时明确提示去数据中心补充。这样数据中心负责建立绑定，企业本体负责解释绑定，避免两处维护一份映射。

测试覆盖历史版本不受损坏草稿影响、定义前后值、新增/移除、相同版本、缺失版本、项目隔离及 HTTP 查询参数。实页检查了历史空状态和对象/关系筛选；本地暂无已发布 Release，不将空页面检查当作真实历史数据验收。
