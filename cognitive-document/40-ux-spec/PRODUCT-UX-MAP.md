# Cognitive 产品 UX 信息架构基线

> 状态：Canonical<br>
> 生效时间：2026-07-20<br>
> 适用范围：`40-ux-spec` HTML 原型、`cognitive-app` Vue 路由与页面、前后端接口命名

## 1. 唯一一级信息架构

Cognitive 只保留两组一级入口：三个资产中心和六个智能工作台。旧的“认知世界 / 源域 / 探索世界 / AI 熔炉坊”等分组不再作为产品导航。

### 资产中心：组织已经拥有什么

| 图标 | 一级入口 | 用户问题 | 管理对象 | 核心产物 |
|---|---|---|---|---|
| ▥ | 知识中心 | 有哪些可检索、可引用的知识？ | Wiki、知识文档、证据、来源与血缘 | 可检索、可引用、可溯源的知识 |
| ⌁ | 规则中心 | 有哪些已经发布、可以执行的规则能力？ | Logic、Policy、Action、业务服务及版本依赖 | 可验证、可执行、可下架的正式执行资产 |
| ↺ | 经验中心 | 哪些实践和方法值得复用？ | 个人经验、团队实践、案例、SOP 与方案候选 | 可复用经验和待形式化方法 |

### 智能工作台：用户正在做什么

| 图标 | 一级入口 | 用户任务 | 工作对象 | 核心产物 |
|---|---|---|---|---|
| ⛁ | 业务资源 | 接入并管理平台可调用的技术资源 | 数据、API、MCP、工具、Skill | 有权限、版本与运行状态的资源引用 |
| ◇ | 知识工程 | 通过对话确权、通过 Pipeline 批量生产知识 | 知识项目、KOS Slice、Release、Pipeline、Run、证据与候选 | 可检索文档知识，以及经过确认的对象、关系、事实和规则资产 |
| ◈ | 企业本体 | 定义企业领域语义并持续演进 | 领域、术语、数据标准、分类、对象、关系、Logic、Policy、Action、事实 Schema 与授权策略 | 可发布的领域语义契约、事实投影与跨领域链接 |
| ⋈ | 业务设计 | 定义业务判断，并在无生产副作用的场景中验证变化与后果 | LogicImplementation、VertexRevision、Experiment、EvalSet | 可调用 Logic、推演结果与改进 Proposal |
| ▦ | 解决方案 | 管理累计形成的行业解决方案 | Solution、领域依赖、Pipeline、Skill、MCP、工具、版本锁 | 可声明加载、升级和回退的解决方案 |

## 2. 二级能力目录与页内视图

左侧导航保留 8 个一级中心，并以手风琴展开当前中心的稳定二级能力。页面内容区不再复制二级能力导航；资源类型、观察视角和任务状态属于当前能力的局部控制，统一收进列表或画布工具栏，以紧凑分段控件、筛选器或菜单呈现。

| 一级入口 | 二级入口 |
|---|---|
| 知识中心 | 搜索与问答、Wiki 知识、知识文库、来源血缘 |
| 规则中心 | 规则货架、版本与依赖、发布记录 |
| 经验中心 | 我的经验、团队实践、SOP 与案例 |
| 业务资源 | 资源目录、数据源接入、采集调度、元数据与画像、质量与血缘；资源目录工具栏以分段筛选切换数据、API、MCP、工具、Skill，并在名称中显示数量，例如 `API（3）` |
| 企业本体 | AI 辅助设计、定义库、对象浏览、事实图谱、权限治理。定义库以类型筛选统一承载术语、数据标准、对象、关系、Logic 与 Action；领域仍是每项 KOS 资产必填的治理边界字段 |
| 知识工程 | 知识项目、Pipeline；知识发现降为项目内对话能力，Run、质量、冲突和审核回到项目或 Pipeline 详情 |
| 业务设计 | 业务逻辑、场景推演；Logic Eval 属于具体业务逻辑工作区，场景内部按概览、设计、发布、推演、复盘流转且禁止生产副作用 |
| 解决方案 | 方案目录、当前环境、版本与回退 |

## 3. 产品闭环

```text
业务资源 ─────────────→ Pipeline（批量生产）──────┐
问题 / 材料 / 运行反馈 ─→ 项目对话（探索与修正）────┼─→ 当前 Release 草稿
企业本体 ─────────────→ KOS Slice（语义契约）─────┘          │
                                                          ├─ 文档检索投影：通过文档准入与 Citation 门禁
                                                          └─ 结构化候选：对象 / 关系 / 事实 / 规则人工确权
                                                                       │
                                                                       ↓
                                                                  发布 Release
                                   ┌───────────────────────────────────┼──────────────────────────┐
                                   ↓                                   ↓                          ↓
                                知识中心                            企业本体 / 规则中心           经验中心
                                   └───────────────────────────────────┼──────────────────────────┘
                                                                       ↓
                                             业务设计（业务逻辑 / 场景推演） → 解决方案
                                                                       │
                                                                       └─→ 反馈原知识项目或 Pipeline Run
```

知识工程的第一性目标不是“画一条 Pipeline”，而是把来源不一、可信度不一的材料，持续转化为一个可审计、可发布、可检索、可演进的知识 Release。项目对话和 Pipeline 是两种生产方式：前者适合探索、解释和人机共同修正，后者适合稳定规则下的批量加工；它们不是前后替代关系，也不是两套孤立产品。

企业本体不是资产货架。它是语义定义、事实观察与治理工作台；领域不单独建模，而作为术语、数据标准、分类、对象、关系、Logic、Policy、Action 的语义所有权字段。跨领域关系只能引用已公开的对象契约，不能复制定义。对象定义负责回答“对象是什么”，对象浏览和事实图谱负责回答“当前有哪些对象与事实”，两类页面不得互相替代。

### 真实操作矩阵

| 中心 | 用户从什么开始 | 核心操作 | 必须门禁 | 完成后的去向 |
|---|---|---|---|---|
| 知识中心 | 搜索问题、打开 Wiki、选择知识文档 | 搜索、问答、查看证据、记录 Wiki、报告过期、提出改进 | 权限、来源版本、证据引用 | 改进建议进入知识项目；文档导入进入 Pipeline |
| 规则中心 | 查找已发布的 Logic / Policy / Action / 业务服务 | 查看契约、版本、依赖、验证证据、引用到场景推演 | 只能消费已发布版本 | 定义返回企业本体；Logic 使用进入业务设计的场景推演 |
| 经验中心 | 真实 Task、人工改判、复盘、AI 候选 | 本人确认、补边界、申请团队共享、形成 SOP 或案例 | 来源 Task、本人确认、隐私边界 | SOP 进入业务设计；规则候选进入知识项目 |
| 业务资源 | 数据源、API、MCP、工具、Skill | 登记、连接、测试、授权、版本与停用 | 连通性、权限、密钥引用、运行健康 | 以 `resource_ref` 被发现、Pipeline、编排和推演引用 |
| 企业本体 | 从术语、标准、结构、行为或已发布事实进入 | 选择所属领域，维护术语与分类、数据标准、对象、关系、Logic、Action、投影和授权策略；浏览已发布对象与事实 | Domain Owner、引用闭合、兼容性、投影完整性、验证证据与授权快照 | 发布 KOS Release；形成对象与事实投影；供知识工程、规则中心和解决方案引用 |
| 知识工程 | 一段对话、已有知识项目或 Pipeline | 项目内固定 KOS Slice、证据、候选和本次 Release；Pipeline 负责批量加工、样本试跑、运行和回填 | 文档准入、权限、Citation；结构化知识增加 Schema、冲突和人工确认 | Release 进入知识中心、KOS 或规则中心；成熟项目进入解决方案 |
| 业务设计 | 一个输入对象、业务判断、业务问题或已有 Logic | 定义与评测 Logic；或创建 Vertex，并按概览、设计、发布、推演、复盘管理独立 Experiment | 类型化输入输出、VertexRevision、证据与评测门禁；场景生产副作用关闭 | Logic 进入规则中心；推演偏差形成参数、关系、Logic 或数据改进候选 |
| 解决方案 | 累计形成的 Solution 声明 | 查看客户对象和样例、解析依赖、绑定环境输入、预检、激活与回退 | Manifest、DomainRelease、工具可用性、验收样例、Snapshot | 激活到环境；场景进入业务设计的场景推演；运行反馈回知识工程 |

## 4. 知识工程主链

```text
知识项目
  ├─ 对话发现：问题、来源、证据、缺口与候选
  ├─ KOS Slice：本项目绑定的对象、关系、Logic 与 Action
  ├─ 当前 Release：文档知识、结构化知识、待确认问题与变更差异
  └─ 知识检索服务：检索范围、证据策略、测试问答与发布状态

Pipeline
  ├─ 结构化数据 Pipeline：数据源 → Schema / 字段映射 → 结构化候选
  └─ 文档 Pipeline
      ├─ 共享解析：Media → Profile → OCR / Layout / VLM → Normalized Document
      ├─ 检索分支：document.chunk@1 → sink.knowledge-rag@1 → 检索投影
      └─ 结构化分支：SemanticUnit → KOS 对齐 → CandidateGate → CandidateSink → KnowledgeCandidateBatch

Pipeline 详情
  └─ 定义、样本验证、版本、运行记录、失败重跑和历史回填
```

约束：

- 传统 RAG 属于知识工程的“可检索知识”产物：保存 DocumentVersion、Chunk、Span、ACL 与 Citation 的可重建检索投影，并进入知识中心供搜索、问答和引用。
- 已批准 DocumentVersion 的 Chunk 不要求逐条人工审核；文档准入、版本、权限、解析与 Citation 完整后即可形成项目检索投影。
- 检索 Chunk 不是 KOS 的正式对象、关系或事实，不进入候选审核和语义冲突队列；未确权结构化候选不得被正式问答当作事实。
- 工程项目测试可以检索草稿，但必须标明“测试模式 · 包含未发布知识”；知识中心只读取 Release。
- 项目通过稳定业务 ID、Namespace、Release 与 ACL 逻辑隔离，不要求每个项目部署独立物理向量库或图实例。
- “质量”回到具体 Run：页面展示 OCR、版面恢复、Chunk、引用完整性和检索评估，可从失败阶段重跑。
- “冲突”回到知识项目中的具体结构化候选，只有与既有 KOS 事实发生语义矛盾时才打开裁决详情。
- “历史逐期回填”是 Pipeline 详情中的运行方式，不是独立二级入口。
- 文档源和结构化数据源都在 Pipeline 内配置，不在创建表单重复定义业务目标。
- 新建文档 Pipeline 时先选择文档处理 Profile，由 Profile 生成初始 DAG；进入设计页后不再切换或重复套用 Profile。
- 算子来自随平台版本发布的只读 Operator Registry；Pipeline 只引用、拖入、移动、连接、编辑和删除算子，不在设计器声明新算子。
- 结构化分支只能通过 `sink.knowledge_candidate@1` 输出候选批次；Pipeline 不执行 Graph Upsert、不创建正式 KOS Object，也不替代知识项目确权与 Release 发布。
- 连接不设独立模式；用户从算子右侧输出端口直接拖到目标算子，系统即时校验端口类型、重复边与循环依赖。
- 算子库默认可关闭；节点详情只在选中节点时打开。
- 数据检查器默认关闭，以覆盖层或可调高度浮层呈现，不永久切割画布。
- 样本试跑、正式运行、审核写入和版本发布是不同状态，不能用同一张静态样例表代替。

### 4.1 业务设计主链

```text
业务逻辑目录（默认入口）
  ├─ 查看：LogicDef 名称、Repository 路径、函数接口、实现版本、状态
  ├─ 新建：名称 + 用途 + 命名空间 + 存放目录 + 起始模板
  └─ 进入设计：打开选定 LogicDef 的 Implementation 工作区

业务逻辑设计
  ├─ Logic 标识：业务逻辑名称 + LogicDef 引用 + Implementation Revision
  ├─ Inputs：Variable name + Type + Required / Optional + Description
  ├─ Add a block：Use LLM / Semantic search / Control flow / Ontology
  ├─ Use LLM（主 Agent Block）
  │    ├─ Description + System prompt + Task prompt
  │    ├─ `/变量`：引用 Function Input 或前序 Block Output
  │    ├─ Tools：OAG / RAG / Function / API / MCP / Skill；OAG 显式选择 Object 与属性
  │    ├─ Model + Prompting strategy
  │    └─ Output type + Structured output mode + Validators
  ├─ 辅助 Block：检索、条件和 Ontology 作为固定纵向 Block，不使用自由画布
  │    └─ Ontology Block：确定性查询 ObjectSet，声明 Release / Object / 属性 / Filter / Limit，输出供后续 Block 复用
  ├─ Output：变量名 + 类型 + 来源 Block Output + 业务说明
  └─ 右侧工作台：Config / Preview / Bulk Test / Evals / Runs / Versions / Usage；Preview 后打开 Debugger 与 Trace

场景推演
  ├─ VertexDefinition / VertexRevision：组织分析目标、对象角色、关系、Logic 与输入契约
  ├─ 生命周期：概览 → 设计 → 发布 → 推演 → 复盘
  ├─ Experiment：从已发布 VertexRevision 创建本次数据、变量和分支
  └─ 边界：关闭生产副作用，不承载人工任务、等待事件或 Action 长事务
```

约束：

- 业务逻辑目录是业务设计的第一入口。它管理 LogicDef 与存放路径，不引入“业务项目”；新建 LogicDef 后直接进入实现设计，也不要求先填写 PRD。
- Logic 的类型化 Inputs / Output 是函数接口；不单独设置前置“服务契约”页面。
- Use LLM 是完整 Agent 型 Block：Prompt、Tools、Model、Strategy、Output 与 Validator 都在 Block 内部；Semantic Search、Control Flow、Ontology 是固定辅助 Block。
- Block 按纵向顺序追加。Prompt 使用 `/变量`引用 Function Input 或前序 Block Output，不通过自由端口画布制造技术 DAG。
- OAG 与 RAG 优先作为 Use LLM Tool 加载。OAG 必须选择 Ontology Object、属性和查询边界；独立 Ontology Block 用于预先确定性生成可复用 ObjectSet 变量。二者全部继承调用者 ACL 并锁定 Release。
- 空白 Function 提供 RAG 与 Entity Extraction 模板；Add Block 按“链”放置，根链、THEN、ELSE 和 Loop body 只在各自最后一个 Block 后显示一次，不在中间步骤重复出现。
- Block 支持单独折叠；顶栏“全部折叠 / 全部展开”递归控制所有根级与嵌套 Block。
- Conditional 的 THEN / ELSE 默认呈现 Case 摘要，每个 Case 选择“直接返回已有变量”或“Define a path”。Path 是条件命中后才执行的局部 Logic 子链，使用全宽聚焦编辑，完成后只通过 Path Return 收敛到 Conditional 输出。
- 右侧 Preview 从 Inputs 自动生成表单；运行后展示 Function Output、逐 Block Debugger、Token/延迟摘要和 Trace 时间轴。
- Bulk Test、Evals、Runs、Versions、Usage 与当前 Logic 共处一个工作区；当前阶段不提供独立全局 Eval 模块。
- Evals 从 Inputs、Function Output、Prompt 和 Validators 自动生成测试用例与评估器；只展示结构化选择依据，不暴露原始思维链。
- AI Logic 只输出业务判断，不直接执行正式 Action。
- 流程编排、人工任务、等待事件、Action 长事务与 Agent 自主执行暂不进入当前产品；相关原型不作为导航入口或生产能力承诺。
- 知识 Pipeline 的 Operator 与 Logic 实现的 LogicBlock 是两套不同组件，不得统一称为 Block。
- Logic 只能查询声明过的 KOS Object 类型与属性；Block 运行中间值执行结束即销毁；正式 Object 写入只能通过绑定 ActionDef 和 Policy 的 Apply Action。
- Logic 多版本 Eval 只有在输入数据集快照、EvalSet Revision、权限、运行资源和测量窗口一致时才可比较。
- “业务逻辑”“场景推演”是业务设计当前仅有的两个二级入口。

## 5. HTML 与代码的职责

| 层级 | 职责 | 验收方式 |
|---|---|---|
| HTML UX | 页面结构、视觉密度、交互流程、状态呈现 | 逐页走查操作是否成立 |
| Vue 实现 | 将 HTML 交互转换为组件、路由和真实状态 | 与 HTML 页面结构和交互逐项对照 |
| 后端接口 | 提供资源、任务、Pipeline、Run、Review 与 Version 状态 | 不把后端对象结构直接暴露成页面结构 |
| Solution / KOS | 提供领域对象、算子配置、规则与流程声明 | 页面按当前 Solution 动态加载，不硬编码行业内容 |

HTML 是 UX 基线，不是生产运行时；Vue 不要求复制 HTML 内联代码，但必须保持页面职责、操作顺序、信息密度和关键交互一致。新增后端能力不能未经 UX 归位就直接成为新的一级页面或大区块。

## 6. 页面归属

| 页面 / 能力 | 归属 | 说明 |
|---|---|---|
| `ai-workbench.html` | 知识工程 / 知识项目 | 对话发现、KOS Slice、当前 Release、待确认问题与知识检索服务 |
| `knowledge-into-graph.html` | 知识工程 / Pipeline | Pipeline 定义列表与创建入口；运行、质量和回填从具体 Pipeline 进入 |
| `knowledge-graph-detail-struct.html` | 知识工程 / Pipeline 设计 | 结构化数据 Pipeline 设计器 |
| `knowledge-graph-design-doc.html` | 知识工程 / Pipeline 设计 | 文档 Pipeline 设计器 |
| 历史逐期回填 | Pipeline 详情 / 运行记录 | Pipeline 批量协调动作 |
| `knowledge-governance.html` | 知识项目 / 兼容候选详情 | 旧地址兼容；不作为导航入口，候选确认由项目对话卡片承载 |
| `conflict-center.html` | 知识项目 / 候选裁决详情 | 从某个结构化候选按需打开，不作为独立二级入口 |
| `business-logic-builder.html` | 业务设计 / 业务逻辑 | 用一等 Intent、Inputs、Logic Blocks 与 Output 定义可调用业务判断；Intent 是调用说明、Prompt 源头和 Eval 判据 |
| `capability-orchestration.html` / `capability-evaluation.html` | 暂缓原型 / 无导航入口 | 保留历史 UX 文件，不作为当前产品能力；等待 Workflow 或 Agent Runtime 底座明确后重新设计 |
| `data-context.html` | 业务资源 / 资源目录 | 统一发现和引用 Data / API / MCP / 工具 / Skill；资源类型是工具栏筛选，不是跨能力导航 |
| `metadata-base.html` | 业务资源 / 数据源接入 | 登记 Connector、凭据引用与扫描范围；不嵌入采集调度或元数据治理页面 |
| `harvest-schedule.html` | 业务资源 / 采集调度 | 独立维护 per-source 采集与画像任务；触发方式和任务状态是列表筛选 |
| `metadata-catalog.html` | 业务资源 / 元数据与画像 | 总览、来源、分类和拓扑是同一治理能力的观察视角，使用工具栏分段控件 |
| `ontology-definition-library.html` | 企业本体 / 定义库 | 以六张能力卡进入术语、数据标准、对象、关系、Logic 与 Action；首页不重复聚合列表，具体资产在对应确定性目录中检索和编辑 |
| `glossary.html` / `business-map-category.html` | 企业本体 / 定义库 / 术语 | 维护词条、同义归一、分类边界与领域设置；编码字典归数据标准码表 |
| `business-map-data-standard.html` | 企业本体 / 定义库 / 数据标准 | 定义数据元素的类型、长度、格式、值域、口径和来源，通过 `term_ref` 引用术语，不复制同义词 |
| `business-map-entity.html` / `create-entity.html` / `entity-workbench.html` | 企业本体 / 定义库 / 对象 | 创建页只确认业务自治与最小主身份；工作台固定按“对象边界 → 身份契约 → 属性定义 → 联邦绑定 → 对象视图 → 消费投影 → 发布检查”推进 |
| `business-map-relation.html` | 企业本体 / 定义库 / 关系 | 创建和治理 RelationDef，维护端点、方向、基数、时间语义、关系属性和跨领域契约引用 |
| `business-map-logic.html` | 企业本体 / 定义库 / Logic | 按领域治理 LogicDef、Policy 引用、冲突、优先级、测试验证和变更记录 |
| `business-map-action.html` | 企业本体 / 定义库 / Action | 定义 ActionDef 的目标对象、输入输出、副作用、授权门禁和实现绑定 |
| `object-view.html` | 企业本体 / 对象浏览 | 统一检索全部已发布对象类型和可见实例；支持类型探索、实例详情和保存探索；不承担 Schema 编辑 |
| `instance-graph.html` | 企业本体 / 事实图谱 | 直接进入事实画布，围绕 Release / Snapshot 查看事实网络、证据、来源、时间态和变更记录；节点详情按需打开右侧检查器，不复制对象浏览入口 |
| `permission-governance.html` | 企业本体 / 权限治理 | 管理本体授权快照、Policy Revision、对象与属性可见范围、行级权限和例外审计 |
| 已发布 Logic、Policy、Action、业务服务 | 规则中心 | 只陈列正式版本，不承担建模 |
| SOP 抽取结果 | 经验中心 | 未形式化前保持为经验；当前不自动进入流程或 Agent 执行 |
| Pipeline、Skill、MCP、工具依赖锁 | 解决方案 | Solution 的声明式组成部分 |

## 7. 导航交互

- 展开宽度 `176px`；收缩宽度 `58px`。
- 一级功能字号 `12px`。
- 左侧显示 8 个一级产品中心，并为每个中心提供稳定的二级能力目录。
- 当前中心默认展开；点击一级功能右侧箭头展开，展开一个中心时自动收起其他中心。
- 点击一级入口进入该中心默认能力；点击二级入口进入具体能力页，并在左侧保持当前项高亮。
- 内容区不得复制“AI 辅助设计 / 定义库 / 对象浏览 / 事实图谱 / 权限治理”五个功能级入口；这些切换只发生在左侧二级目录。
- 定义库中的术语、标准、对象、关系、Logic、Action 是资产类型筛选，不是全局功能导航；进入某类定义后再使用该编辑器自己的任务 Tab、筛选器与抽屉。
- 列表/画布、全部/我的、时间粒度、布局模式等局部选项可以使用工具栏分段控件、筛选器或菜单；它们不是页面导航，不放在页面标题上方。
- 收缩状态只显示 8 个一级功能图标。
- 页面只保留当前功能的纵向工作区、局部视图、工具条、步骤条和按需抽屉；不得再出现一套与左侧二级目录同构的导航。
- HTML 预装业务内容时必须在首屏明确标记“可编辑样例”，说明状态只在本地原型中变化；不能把静态数据呈现成已连接 Repository、生产环境或真实运行结果。

## 8. HTML UX 能力验收

| 一级入口 | 已完成的可操作闭环 | HTML 状态 |
|---|---|---|
| 知识中心 | 可编辑检索样例 → 有依据问答 → 证据抽屉；Wiki 草稿 → 发布版本；改进建议 → 知识项目；文档导入 → Pipeline | 已闭环 |
| 规则中心 | 正式资产货架 → 契约/依赖/验证证据；不可变 Logic 引用 → 场景推演；下架提案 → 审核状态 | 已闭环 |
| 经验中心 | 记录个人经验 → 团队共享评审；AI 候选 → 本人确认；稳定 SOP → 业务设计；复盘 → 验证用例 | 已闭环 |
| 业务资源 | Data / API / MCP / 工具 / Skill 动态数量；登记 → Registry 检查 → 可使用；选择引用 → 知识项目；停用 → 保留依赖审计 | 已闭环 |
| 企业本体 | AI 形成 Proposal → 定义库统一检索并进入确定性编辑器 → KOS 发布；对象浏览检索已发布类型和实例 → 事实图谱查看 Snapshot、证据与变更 → 权限治理冻结授权快照 | 已闭环 |
| 知识工程 | 对话形成项目和 KOS Slice → 固定来源与证据 → Pipeline 批量加工 → 项目内确认结构化候选 → 预览并发布 Release → 内嵌检索服务测试正式知识 | 已闭环 |
| 业务设计 | 定义并局部评测业务逻辑；场景列表 → 概览 / 设计 / 发布 / 推演 / 复盘 → Logic、关系或数据改进 Proposal | 已闭环 |
| 解决方案 | 目录筛选 → 查看对象、场景、样例和依赖 → 生成启用计划 → 环境预检 → 原子激活 / 版本回退 | 已闭环 |

以上“已闭环”只表示 `40-ux-spec` 的交互基线已经可走通，不表示生产 API 已实现。Vue/后端实现必须逐项对照本表，不得把本节的样例状态、内存存储或静态数据当成生产完成证据。
