# CognitiveFactory 工程移交说明

**移交对象：** Claude Code 及后续维护者  
**基线日期：** 2026-10-08  
**仓库根目录：** `/Users/andredw/workspace/cognitive`  
**当前工作目录：** `/Users/andredw/workspace/cognitive/CognitiveFactory`  
**当前 Git 分支：** `main`  
**当前 HEAD：** `cd5690c`

这份文档是工程接手的事实基线、产品设计说明、架构说明和源码索引。它不是一次大规模重构授权。接手时必须保留现有工作区改动，不得执行 `git reset --hard`、`git clean -fd`、批量删除未跟踪文件或覆盖本地数据库。

---

## 1. 产品定位

CognitiveFactory 是一个**设计态的 AI 原生语义工程平台**。它的职责是把企业材料、数据和业务意图，整理成可审查、可验证、可版本化、可交付的语义资产包；它可以把资产包交给 Claude Code、Codex、DeepSeek Harness、企业自有 Harness 或其他运行系统，但它本身不承担生产业务运行时。

产品核心不是 CRUD 后台，也不是一个固定的 Agent。它是三部分的组合：

1. **企业资源仓**：类似 GitHub/Gitea 的企业语义资产仓，保存对象、关系、规则、动作、Journey、数据绑定、评测案例和发布清单。
2. **可视化设计层**：用 Web 界面呈现项目、语义图、来源证据、版本分支、语义 Diff、验证结果和交付目标；界面是仓库内容的投影，不产生第二份事实源。
3. **AI Builder Harness**：通过对话和文件/音频/图片等材料生成候选定义，执行上下文检索、元模型校验、影响分析、评测和人工确认，然后提交版本。

生产执行、长任务状态、工具调用、权限决策和业务数据仍属于外部 Harness 或运行时。CognitiveFactory 可以提供运行包和交付清单，但不要再次建设一个与外部运行时竞争的“运行中心”。

### 1.1 设计原则

- **AI 生成是主入口，CRUD 是修正兜底。** 用户描述目标、上传材料，系统生成候选变更；人工只确认、修改和发布。
- **生成与执行分离。** LLM 可以提出候选语义和计划，但不能直接改生产数据或绕过验证。
- **企业事实和方案草稿分离。** 企业公共资产、项目工作区草稿、个人偏好和运行时实例不能混为一个表或一个记忆库。
- **来源优先。** 每一个对象、规则、指标、Journey 和分析定义都要能回到材料、数据字段、人工确认或评测案例。
- **版本不可变。** draft 可以修改，release 一旦发布不能原地修改；新的变更必须形成新的提交、版本和摘要。
- **模型可替换。** Claude、OpenAI、DeepSeek、Gemini 是模型提供方；Harness 是执行/工程环境；CognitiveFactory 只依赖自己的 Builder 协议和校验协议。
- **先局部后扩展。** 不做全量企业大本体。围绕一个明确目标、一个项目和一组材料增量建设。
- **权限交集。** 企业授权、项目授权、个人权限和当前操作风险级别共同决定能否读取/提交/交付；当前阶段不接入 Keycloak。

---

## 2. 用户与产品对象

### 2.1 主要角色

| 角色 | 目标 | 使用方式 |
|---|---|---|
| 业务专家 | 用材料和对话描述业务目标 | 在项目空间创建调研、上传材料、确认候选语义 |
| 语义工程师/FDE | 把业务意图变成可验证定义 | 检查对象、关系、Logic、Action、Journey、绑定和证据 |
| 评审人 | 关注准确性、影响和风险 | 看语义 Diff、来源、评测失败案例和审批意见 |
| 交付负责人 | 把版本交给目标 Harness | 选择 release、生成运行包、检查兼容性和交付回执 |
| 平台管理员 | 管理仓库连接、模型和系统参数 | 配置 Gitea、模型 Gateway、数据/MCP 连接、审计策略 |
| 外部 Harness | 消费交付包 | 读取 release manifest，不直接操作设计态数据库 |

### 2.2 核心产品对象

- `Organization/Tenant`：企业边界和安全边界。
- `Workspace/Project`：一个具体业务目标的设计上下文，包含材料、候选定义、评测和提交。
- `ResearchRecord`：调研记录，主要是文本、语音、图片、文件和人工备注的资源整理，不自动等于本体或推荐结果。
- `Source` / `Evidence`：文件、接口、数据集、字段、人工确认和推理依据。
- `Object` / `Property` / `Relation` / `Event`：业务语义的基础原语。
- `Function` / `Logic` / `Policy` / `Action` / `Evidence`：计算、判断、权限、业务变化和证明原语。
- `JourneyDefinition`：长任务业务生命周期的组合定义，包含目标、激活、状态、上下文、动作、Guard、完成、记忆和评测/发布契约。
- `AnalysisDefinition` / `Metric` / `ReportSection`：特定分析或报告方案的领域资产，不自动升级为通用元模型原语。
- `Dataset` / `EvalCase` / `Simulation`：用于验证和 What-if 的输入及结果。
- `Commit` / `Branch` / `Release` / `DeliveryManifest`：语义版本和交付资产。
- `HarnessBinding` / `ResourceBinding`：连接外部 Harness、MCP、API、数据库或文件系统的引用和权限声明。

### 2.3 Journey 的边界

Journey 适合表达一个持续推进的业务生命周期，例如“合同评审”“经营分析周期”“客户机会推进”。它不是每个按钮、每个 Skill 或每张 PPT 的包装。分析报告应由 `AnalysisDefinition + Metric + ReportSection + Evidence + Logic` 驱动；只有需要跨时间推进、等待事件、受 Guard 约束或记录阶段状态时，才用 Journey。

Journey 的服务对象 `subject_ref` 和持续推进对象 `tracked_object_ref` 必须分开。客户可以是 subject，但一单合同、一个项目或一次审批通常是 tracked object。Journey 实例和运行状态属于外部运行时/ADP，不应混入本体 TBox。

---

## 3. 用户主流程

目标流程只有一条主线，其他页面都是这条线的投影：

```text
提出业务目标
  → 创建/选择项目
  → 上传材料、音频、图片、数据样例和外部链接
  → AI 对话整理上下文并生成候选语义
  → 查看来源证据和语义 Diff
  → 元模型/引用/权限/安全校验
  → 数据集、案例和 What-if 评测
  → 人工确认并提交版本
  → 生成不可变 Release
  → 选择外部 Harness / 运行包格式
  → 交付、回执、问题反馈
  → 下一轮项目变更
```

### 3.1 左侧产品导航目标

目标导航是 6 个一级入口，避免“中心”式旧后台和多层嵌套：

1. **我的工作**：项目清单、当前任务、对话、调研、材料和个人工作记忆。
2. **资源仓库**：企业/组织级资产浏览、搜索、版本、分支、提交和依赖网络。
3. **资源连接**：数据源、数据集、MCP、API、Skill、文件连接和连接质量。
4. **验证推演**：结构检查、评测数据集、模拟、What-if 和失败案例。
5. **交付管理**：Release、目标 Harness、运行包、兼容性、交付回执和回滚指针。
6. **系统设置**：模型 Gateway、仓库、连接策略、权限策略、审计和本地开发开关。

当前代码仍有 9 个过渡入口（包括“调研管理”“企业本体”“验证评测”等），迁移时不要同时删除旧路由；先建立新入口到旧页面的映射，再逐个折叠和重命名。

### 3.2 界面原则

- 顶部只保留页面标题、当前项目/资源选择器和少量操作；不使用两层英文+中文大标题，不写口号型 Hero。
- 取消大面积横线、田字格背景、五层统计卡和无数据时的伪运行状态。
- 项目采用四列小卡片，卡片只显示名称、状态、负责人、版本、最近活动和进入按钮。
- 左侧栏按业务组纵向折叠；项目、数据源、本体、资产和验证的当前实例在同一栏中可切换。
- 缩放交给浏览器，不在产品中提供页面缩放控件；日/夜模式只用图标按钮。
- 当前色彩基线：浅色 `#F3F4F6/#FFFFFF/#111827/#6B7280/#2563EB/#E5E7EB`；深色 `#111827/#1F2937/#F9FAFB/#9CA3AF/#3B82F6/#374151`。
- 可视化只展示可操作信息：语义图、依赖图、Diff、证据链和评测结果。不要为视觉完整而生成静态假数据。

---

## 4. 总体架构

```text
┌──────────────────────────────────────────────────────────────┐
│  Web Design Surface                                          │
│  我的工作｜资源仓库｜资源连接｜验证推演｜交付管理｜设置           │
└───────────────────────┬──────────────────────────────────────┘
                        │ API / SSE / file upload
┌───────────────────────▼──────────────────────────────────────┐
│  CognitiveFactory Design Services                            │
│  Workspace · Research · Semantic Builder · Diff · Eval        │
│  Repository · Release · Delivery · Copilot Context            │
└───────┬──────────────────┬─────────────────┬──────────────────┘
        │                  │                 │
        ▼                  ▼                 ▼
  Model Gateway       Ontology Kernel    Project/Collab Store
  Claude/DeepSeek/    Object/Relation/   drafts/tasks/audit/
  Gemini/OpenAI       Logic/Action/...   release metadata
        │                  │                 │
        ├──────────────┐   ▼                 ▼
        │              │  Git/Gitea       SQL/SQLite/MySQL
        ▼              ▼  definitions     projections
  External Harness   Resource Connectors
  Claude Code,       API/MCP/DB/files/
  Codex, custom      data sources
  runtime builders
```

### 4.1 语义层

语义层以声明式 JSON/YAML/manifest 为交付格式。当前 Go ontology 模块提供 schema、loader、modelcheck、provenance 和 store。不得直接让 LLM 修改数据库表；必须经过候选变更集、解析、校验、引用检查和 Diff。

### 4.2 设计服务层

- `Workspace`：项目、分支、草稿和成员上下文。
- `Research`：调研资源记录和附件索引。
- `SemanticBuilder`：把自然语言/多模态材料转成候选原语。
- `ContextBuilder`：拼装项目资料、企业资产、相关版本和来源证据。
- `SchemaValidator`：结构、类型、引用、版本和策略检查。
- `ImpactAnalyzer`：显示受影响的 Journey、指标、报告、连接和交付包。
- `EvalRunner`：测试数据集、规则案例、模拟和 What-if。
- `Repository`：提交、分支、Diff、合并、Release 和依赖。
- `Delivery`：将 Release 转成外部 Harness 能消费的运行包。

### 4.3 持久化边界

| 数据 | 推荐存储 | Git 是否保存 |
|---|---|---|
| 语义定义、Journey、规则、分析定义、manifest | Git/Gitea | 是 |
| 代码化连接器、转换器和测试脚本 | Git/Gitea | 是 |
| 原始文件、音频、图片、扫描件 | 对象/文件存储 | 保存引用、摘要和校验值 |
| 项目草稿、协作任务、对话索引、审计 | SQL/SQLite/MySQL | 否，保存关联 commit/release |
| 运行实例、动作回执、外部业务事实 | 外部运行时/业务系统 | 否，按证据引用 |
| 图谱/搜索/指标投影 | 可重建投影 | 否，不能成为第二事实源 |
| 密钥、Token、凭证 | Secret Manager/环境变量 | 绝不保存 |

版本身份建议统一为：`package_id + version + content_digest`。数据库记录当前引用和协作状态，Git 保存不可变定义内容；不能让数据库和 Git 各自成为“最新版本”的事实源。

### 4.4 Harness 边界

CognitiveFactory 需要一个稳定的 `HarnessAdapter` 协议，而不是为每个模型写一套产品分支：

```text
inspectCapabilities()
validateManifest()
prepareDelivery(release)
exportBundle(release, target)
submit(bundle)
getDeliveryStatus(id)
```

Claude Code/Codex 是工程 Harness；Claude、DeepSeek、Gemini、OpenAI 是模型提供方；企业运行平台是执行 Harness。交付页面只显示适配器能力和实际连接状态，不能把静态数组当作在线状态。

---

## 5. 当前源码结构

### 5.1 仓库级目录

```text
/Users/andredw/workspace/cognitive/
├── platform/ foundry/ aip/ fde/      Go 领域服务
├── cmd/cognitive/                   服务装配入口
├── ontology/                        Go 本体 schema、loader、store、provenance
├── web/      Vue 3 + TypeScript Web 前端
├── cognitive-solutions/             解决方案/行业包相关资产
├── CognitiveFactory/                Python 设计/上下文/行业数据/历史文档与测试
├── model_packs/                     声明式模型包
├── deploy/                          Docker/部署材料
├── tools/onto-model/                可选的 Onto-Model 工具，不是主 Cognitive 平台
├── Makefile                         Go 构建、测试、运行入口
└── go.work                          ontology + 根 Go 模块工作区
```

### 5.2 前端源码

| 路径 | 职责 |
|---|---|
| `web/src/router/index.ts` | Cognitive 路由；hash URL 的 `/cognitive/*` 页面在这里登记 |
| `.../src/fde/legacy/components/CognitiveNav.vue` | 左侧一级导航、分组折叠、当前实例/项目列表 |
| `.../src/fde/legacy/layout/CognitiveCenterLayout.vue` | 全部 Cognitive 页面共享布局 |
| `.../src/fde/legacy/views/CognitiveHomeView.vue` | 工作总览；目前仍有静态摘要和示例语义，需要改为真实统计 |
| `.../src/fde/legacy/views/FactoryProjectsView.vue` | 项目空间和项目卡片 |
| `.../src/fde/legacy/views/FactoryWorkbenchView.vue` | 项目设计工作台；当前承担过多模式，后续需拆成简洁的工作流入口 |
| `.../src/fde/legacy/views/ResearchManagementView.vue` | 调研资源管理；当前是表单式草稿，附件/音频仍未完成 |
| `.../src/fde/legacy/views/DataSourceWorkbenchView.vue` | 数据源/资源接入过渡页面 |
| `.../src/fde/legacy/views/BusinessMapView.vue` | 企业本体/语义地图投影 |
| `.../src/fde/legacy/views/EnterpriseOntologyLibraryView.vue` | 资产仓库、资源目录投影 |
| `.../src/fde/legacy/views/ValidationCenterView.vue` | 结构检查、评测、模拟和 What-if 页面 |
| `.../src/fde/legacy/views/JourneyDefinitionCatalogView.vue` | Journey 定义目录 |
| `.../src/fde/legacy/views/OntologyDefinitionLibraryView.vue` | Object/Relation/Logic/Action 等定义库 |
| `.../src/fde/legacy/components/FactoryCopilotDrawer.vue` | AI 对话抽屉；当前复用通用 Copilot API |
| `.../src/fde/legacy/api/factoryWorkspace.api.ts` | 项目、资源、版本、发布、评测、运行等 API 封装 |
| `.../src/fde/legacy/api/research.api.ts` | 调研资源 CRUD API |
| `.../src/fde/legacy/api/cognitiveFetch.ts` | Cognitive API 请求封装 |
| `packages/design-system/src/composables/useTheme.ts` | 日/夜主题状态 |
| `web/vite.config.ts` | 前端开发代理，默认后端端口 9902 |

### 5.3 后端源码

| 路径 | 职责 |
|---|---|
| `cmd/cognitive/main.go` | 服务装配、存储选择、模型包加载、路由注册和 HTTP 启动 |
| `cmd/cognitive/storage.go` | MySQL/SQLite 存储选择；SQLite 适合本地开发/测试，不代表完整生产能力 |
| `cmd/cognitive/auth_wiring.go` | API 鉴权装配；当前开发环境可关闭/使用受信 Header，Keycloak 暂不接入 |
| `cognitive/handlers_workspace.go` | workspace、cognition、sources、项目相关 HTTP 处理 |
| `cognitive/` 中 `factory*` | CognitiveFactory 的 builder、copilot、release、validation、repository、runtime 等领域服务 |
| `cognitive/` 中 `resource*` / `business_resource*` | 业务资源与外部连接注册/绑定 |
| `cognitive/` 中 `evidence*` | 证据、提取、解析和来源记录 |
| `cognitive/` 中 `journey*` | Journey 读取和构建接口；检查其运行实例边界，避免将 runtime 状态放回 TBox |
| `ontology/schema/` | 元模型 schema。基础原语和旧 Capability/Orchestration 兼容代码在这里，按迁移计划处理 |
| `ontology/loader/` | model pack、YAML/JSON、引用和使用索引加载 |
| `ontology/modelcheck/` | 本体模型结构检查和约束验证 |
| `ontology/provenance/` | 来源与溯源数据结构 |
| `ontology/store/` | MySQL、SQLite、图同步和事实存储实现 |
| `CognitiveFactory/cognitive_factory/` | Python 侧 solution manifest/catalog/runtime package 等历史/行业工程能力 |
| `CognitiveFactory/context_engine/` | Context Engine、Journey 上下文和记忆相关实验/实现 |
| `CognitiveFactory/runtime/data/` | 行业解决方案数据包；例如合同评审的 ontology、rules、eval 数据 |
| `CognitiveFactory/tests/` | Python 侧 Journey、Context Engine、Graph、Dataset、Harness 适配器测试 |

---

## 6. 关键文档索引

### 产品与架构

- `CognitiveFactory/docs/2026-09-28-CognitiveFactory-平台产品架构设计.md`：产品架构和模块设计的历史基线。
- `CognitiveFactory/docs/2026-10-08-CognitiveFactory-Harness-first-目标.md`：最新 Harness-first 目标，说明设计态与外部 Harness 边界。
- `CognitiveFactory/docs/2026-09-29-CognitiveFactory-UX设计思路.md`：早期 UX 设计，部分“中心”命名已经过时，不能覆盖本移交中的 6 个一级入口。
- `CognitiveFactory/docs/context-engine-factory-scope.md`：Factory 和 Context Engine 的边界。
- `CognitiveFactory/docs/cognitive-engine-factory.md`：早期 CognitiveFactory 设计说明。
- `docs/engineering/2026-09-29-cognitive-repository-redesign.md`：仓库/资源/版本重构记录。
- `docs/engineering/cognitive-factory-first-level-navigation.md`：旧的一级导航方案，仅作演进依据。
- `docs/engineering/fde-workbench-reference-and-mapping.md`：FDE Workbench 参考与映射。

### Journey 与本体

- `ontology/JOURNEY_DESIGN_SYNC.md`：当前最重要的 Journey 设计同步文档。
- `ontology/DESIGN_JOURNEY_MODEL.md`：旧 Journey 设计稿，包含待迁移假设。
- `ontology/schema/journey.go`：现有 Journey schema，不能直接视为最终设计。
- `ontology/schema/types.go`：基础 schema 类型。
- `CognitiveFactory/docs/2026-08-31-Journey-Centric-ContextEngine-完整方案介绍.md`：Journey 与 Context Engine 方案。
- `CognitiveFactory/docs/2026-09-05-CognitiveFactory-Journey-ContextEngine-完整设计方案.md`：完整 Journey/Context Engine 历史方案。

### 领域实践

- `CognitiveFactory/docs/huasheng-contract-review/complete-solution-design.md`：合同评审领域包的完整方案；其中客户名只用于内部工程资产，公开文章不得泄露。
- `CognitiveFactory/runtime/data/industries/huasheng-contract-review/ontology/`：对象、关系、指标、分析方法、报告章节和分析定义。
- `CognitiveFactory/runtime/data/industries/huasheng-contract-review/knowledge/rules.json`：99 条合同评审候选规则。
- `CognitiveFactory/runtime/data/industries/huasheng-contract-review/eval/datasets/huasheng_contract_review_rule_cases.json`：规则评测案例。
- `CognitiveFactory/docs/PCA-runtime-package.md`：PCA/运行包历史说明，结合最新“设计态交付”边界阅读。

### 开发与部署

- `/Users/andredw/workspace/cognitive/Makefile`：后端 build/test/vet/check/run。
- `/Users/andredw/workspace/cognitive/go.work`：Go workspace。
- `web/README.md`：Web PC 安装和启动说明。
- `CognitiveFactory/deployment/gitea/compose.yml`：可选本地 Gitea 后台，不应直接暴露给最终用户。
- `docs/archive/legacy/service-claude.md`：后端局部约束；其中部分“运行时中心”描述与最新产品边界冲突，冲突处以本移交和用户最新决策为准，但不要擅自删除代码。

---

## 7. 当前已实现、部分实现和未实现

### 已有代码（可复用，但仍需验收）

- Cognitive Web PC 的 hash 路由和共享布局。
- Workspace/project 基础 CRUD 和项目选择。
- 基于 cognition target 的调研记录持久化。
- 对象、关系、Logic、Action、Journey 等本体页面的现有投影。
- 多数 Factory API：workspace、source、dataset、semantic、commit、release、deploy、validation、evidence、runs、review、diff、merge 等。
- Go ontology loader/modelcheck/provenance/store，以及 MySQL/SQLite 双存储实现。
- Gitea 可选 release manifest 写入路径。
- Python Context Engine、Journey、Graph、Dataset、Harness adapter 的实验和测试集合。

### 部分实现/有明确缺口

- **调研**：当前是 title/subject/notes/fields 的表单记录；没有真正的音频录入、转写、图片/OCR、附件对象存储和多调研聚合。AI 排序没有把实际 `notes` 全量送入提示词；保存非草稿时强制要求字段，和“简单资源管理”目标冲突。
- **交付管理**：路由和页面已存在，但 Harness 列表是静态示例，不是实际适配器探测；版本选择、导出包和回执闭环尚未完成。
- **资源连接**：当前数据源工作台与统一资源/MCP/Skill 目录仍是过渡形态，不能宣称已完成公司级 MCP Gateway。
- **首页**：部分统计仍是静态示例或草稿计数，服务健康状态没有完全从后端派生；不能用空值渲染成“运行正常”。
- **主题**：主题变量已开始统一，但旧页面仍有硬编码颜色；必须做完整日/夜回归。
- **六入口导航**：当前代码仍保留 9 个过渡入口，需要采用兼容路由逐步迁移。
- **个人 Workspace 长记忆**：目前只有项目/调研/对话基础能力，尚未完成个人偏好、项目记忆、企业发布资产的严格隔离模型。
- **运行时**：后端包含运行、action、shadow run 等旧/实验路径，但产品目标不应把它们包装成 CognitiveFactory 的生产运行中心；需明确“设计态调用模拟”和“外部运行时执行”的边界。

### 不要误判为已完成的能力

- 不要把一个 HTTP 路由存在等同于端到端可用。
- 不要把静态 Harness 卡片等同于 Claude Code/DeepSeek/Gemini 已连接。
- 不要把 release 生成等同于可被每个外部 Harness 消费的运行包。
- 不要把图谱投影等同于完整的企业图数据库事实层。
- 不要把当前本地 mock auth 当作生产安全认证。
- 不要把 `CapabilityDef`/`OrchestrationDef` 继续扩张成新一层；目标是逐步退役为兼容字段，只有真正的业务需要才增加新抽象。
- 不要把销售大师示例和华胜合同评审行业包合并；两者是不同来源。

---

## 8. 启动与验证

### 8.1 前端

```bash
cd /Users/andredw/workspace/cognitive/web
pnpm install
VITE_WEB_PC_MOCK_AUTH=1 pnpm --filter @dintal/web-pc dev
```

默认访问：`http://127.0.0.1:5175/#/cognitive/home`。

### 8.2 后端本地 SQLite

```bash
cd /Users/andredw/workspace/cognitive
make build
HARVEST_STORE=sqlite \
HARVEST_SQLITE_DSN='file:cognitive-local.sqlite?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)' \
./bin/cognitive-server --addr :9902
```

默认后端健康检查：`http://127.0.0.1:9902/healthz`。

SQLite 是本地开发/端到端测试路径。生产 MySQL、Memgraph、外部对象存储和真正的身份系统不能因为 SQLite 能启动就被认为已经等价支持。

### 8.3 质量门禁

```bash
cd /Users/andredw/workspace/cognitive
make vet
make test
make build

cd web
pnpm --filter @dintal/web-pc type-check
pnpm --filter @dintal/web-pc build:dev
```

当前已知：前端 type-check/build 在最近一次改动后曾通过；需在接手后重新运行并记录日志。不要运行根目录 `go test ./...` 代替 Makefile，因为根目录没有单一 Go module。修改 UI 后要补一次浏览器手工回归：路由切换、实例切换、折叠导航、日/夜主题、刷新和后退。

### 8.4 接手第一天检查清单

1. `git status --short` 保存快照；不要清理工作区。
2. 确认前端、后端监听端口，避免杀掉用户已经启动的进程。
3. 运行 `make build`、前端 type-check/build；将失败分成基线失败和本次改动失败。
4. 读取本文件、`CLAUDE_START_PROMPT.md` 和 `SOURCE_MAP.md`。
5. 打开 `CognitiveNav.vue`、`FactoryWorkbenchView.vue`、`ResearchManagementView.vue`，确认实际 UI 和目标设计的差距。
6. 先做一个最小垂直切片：项目选择 → 对话生成候选 → 校验 → Diff → commit，不要同时重写整个后台。
7. 每次改动保留可回滚 commit；不把本地数据库、token、上传原文或大体积构建产物加入 Git。

---

## 9. 交接后的实现优先级

### P0：能安全接手和验证

- 把当前工作区和旧代码边界写入开发说明，建立“现状/目标”标记。
- 将 9 个旧导航入口映射到 6 个目标入口，不破坏旧链接。
- 修正调研保存规则：最小资源记录无需问题字段；明确附件、notes 和 AI 整理的输入；禁止 AI 自动发布候选语义。
- 为首页、交付页和验证页去掉静态“正常运行”假状态。
- 增加 API/前端错误显示、空态和加载态，避免把错误当成零值。

### P1：完成 AI Builder 垂直切片

- `ContextBuilder`：企业已发布资产 + 当前项目材料 + 版本 + 用户目标 + 来源证据。
- `SemanticBuilder`：输出受限候选变更集，而不是直接写 DB。
- `SchemaValidator`：元模型、引用、类型、权限和敏感动作校验。
- `SemanticDiff`：以对象/关系/Logic/Action/Journey/来源/影响为单位显示变更。
- `EvalRunner`：至少支持一个真实规则数据集和一个 What-if 案例。
- `Commit/Release`：建立 digest、父版本、作者、审查、评测摘要和交付清单。

### P2：外部 Harness 与资源连接

- 定义 `HarnessAdapter` 接口和能力发现，不在前端静态写厂商状态。
- 统一 ResourceBinding：API、MCP、Skill、数据库、文件和模型引用；凭证只放 Secret Manager/环境变量。
- 交付包包括 manifest、schema、依赖、校验、证据策略和目标 Harness 适配信息。
- 接收交付回执并关联 release；生产运行结果由外部运行时持有。

### P3：长期记忆与多项目协作

- 分离个人偏好、项目记忆、企业发布资产和运行事实。
- 让项目固定所依赖的企业 release，而不是永远读取“最新版”。
- 支持分支、语义合并、冲突提示和依赖影响图。
- 支持音频/图像/文档等多模态材料的对象存储、转写/OCR 结果和证据定位。

---

## 10. 风险与不可做事项

- 不要 reset/clean 用户当前工作区。
- 不要把 Gitea 直接暴露给最终业务用户；它应作为后台仓库实现，Web 通过 CognitiveFactory API 访问。
- 不要在当前阶段接入 Keycloak，除非有新的明确授权和登录设计；保持本地 mock auth 可用。
- 不要让 LLM 直接执行高风险 Action、变更权限、写生产数据或上传凭证。
- 不要把原始业务数据、合同全文、客户私有文件和秘密放入 Git。
- 不要把 Graph、RAG、投影表当作唯一事实源；它们必须可由 release/事实/证据重建。
- 不要把旧 `CognitiveFactory` Python runtime 与 Go Cognitive service 无审查地合并成一个运行时。
- 不要把 Onto-Model (`tools/onto-model`) 当作 CognitiveFactory 本体平台本身。

---

## 11. 完成定义

一个功能只有同时满足以下条件才算完成：

1. 有明确的产品入口和对象边界。
2. 有来源、版本和权限语义。
3. AI 生成结果先进入候选变更集，经过结构/引用/策略校验。
4. 有数据集或人工验收案例，不能只靠截图。
5. 有语义 Diff、审查记录和可回放的 release 摘要。
6. 前端错误、空态、加载态和日/夜主题都可用。
7. 后端 API 有最小集成测试，外部 Harness 有真实适配器或明确标记为未连接。
8. 运行时副作用和设计态模拟边界写清楚。
9. 文档、源码、配置和测试可以让下一位工程师在新工作区复现。

