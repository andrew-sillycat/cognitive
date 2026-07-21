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
| ◈ | 企业本体 | 定义企业领域语义并持续演进 | 领域、分类、术语、对象、关系、Logic、Policy、Action、事实 Schema | 可发布的领域语义契约与跨领域链接 |
| ⋈ | 业务构建 | 定义业务判断，按需编排跨步骤流程，并以 Eval 驱动发布 | LogicImplementation、ServiceGraph、EvalSet、Business Service / Capability Release | 可调用的业务 Logic 与可执行、可回归的业务服务 |
| ▦ | 解决方案 | 管理累计形成的行业解决方案 | Solution、领域依赖、Pipeline、Skill、MCP、工具、版本锁 | 可声明加载、升级和回退的解决方案 |
| ▷ | 数字推演 | 在真实执行前验证场景和后果 | 场景、角色、变量、规则、分支、实验 | 推演结果、验证证据、比较归因与校准反馈 |

## 2. 二级能力目录与页内视图

左侧导航保留 9 个一级中心，并以手风琴展开当前中心的稳定二级能力。横向 Tab 只用于同一能力内部的资源类型、观察视角或任务状态，不再承担跨能力导航。

| 一级入口 | 二级入口 |
|---|---|
| 知识中心 | 搜索与问答、Wiki 知识、知识文库、来源血缘 |
| 规则中心 | 规则货架、版本与依赖、发布记录 |
| 经验中心 | 我的经验、团队实践、SOP 与案例 |
| 业务资源 | 资源目录、数据源接入、采集调度、元数据与画像、质量与血缘；资源目录内部以 Tab 切换数据、API、MCP、工具、Skill，并在名称中显示数量，例如 `API（3）` |
| 企业本体 | 术语、分类、对象与关系、对象与事实、Logic / Policy、Action；领域不是独立建模对象，而是每项 KOS 资产必填的治理边界字段 |
| 知识工程 | 知识项目、Pipeline；知识发现降为项目内对话能力，Run、质量、冲突和审核回到项目或 Pipeline 详情 |
| 业务构建 | 业务逻辑、业务编排、Eval 评测；业务逻辑是第一入口，业务编排只承载跨 Logic、人工任务、等待事件与 Action 的长流程 |
| 解决方案 | 方案目录、当前环境、版本与回退 |
| 数字推演 | 对话推演、验证工作区、孪生仿真 |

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
                                                              业务构建 → 解决方案 → 数字推演
                                                                       │
                                                                       └─→ 反馈原知识项目或 Pipeline Run
```

知识工程的第一性目标不是“画一条 Pipeline”，而是把来源不一、可信度不一的材料，持续转化为一个可审计、可发布、可检索、可演进的知识 Release。项目对话和 Pipeline 是两种生产方式：前者适合探索、解释和人机共同修正，后者适合稳定规则下的批量加工；它们不是前后替代关系，也不是两套孤立产品。

企业本体不是资产货架。它是语义定义与演进工作台；领域不单独建模，而作为术语、分类、对象、关系、Logic、Policy、Action 的语义所有权字段。跨领域关系只能引用已公开的对象契约，不能复制定义。

### 真实操作矩阵

| 中心 | 用户从什么开始 | 核心操作 | 必须门禁 | 完成后的去向 |
|---|---|---|---|---|
| 知识中心 | 搜索问题、打开 Wiki、选择知识文档 | 搜索、问答、查看证据、记录 Wiki、报告过期、提出改进 | 权限、来源版本、证据引用 | 改进建议进入知识项目；文档导入进入 Pipeline |
| 规则中心 | 查找已发布的 Logic / Policy / Action / 业务服务 | 查看契约、版本、依赖、验证证据、加入编排或推演 | 只能消费已发布版本 | 定义返回企业本体或业务构建；使用进入业务构建或数字推演 |
| 经验中心 | 真实 Task、人工改判、复盘、AI 候选 | 本人确认、补边界、申请团队共享、形成 SOP 或案例 | 来源 Task、本人确认、隐私边界 | SOP 进入业务构建；规则候选进入知识项目 |
| 业务资源 | 数据源、API、MCP、工具、Skill | 登记、连接、测试、授权、版本与停用 | 连通性、权限、密钥引用、运行健康 | 以 `resource_ref` 被发现、Pipeline、编排和推演引用 |
| 企业本体 | 选择一种 KOS 资产并创建草稿 | 选择所属领域，定义术语、分类、对象关系、Logic / Policy、Action 及跨领域引用 | Domain Owner、引用闭合、兼容性、验证证据 | 发布 KOS Release；供知识工程、规则中心和解决方案引用 |
| 知识工程 | 一段对话、已有知识项目或 Pipeline | 项目内固定 KOS Slice、证据、候选和本次 Release；Pipeline 负责批量加工、样本试跑、运行和回填 | 文档准入、权限、Citation；结构化知识增加 Schema、冲突和人工确认 | Release 进入知识中心、KOS 或规则中心；成熟项目进入解决方案 |
| 业务构建 | 一个输入对象、一段业务判断、SOP / PRD 或已有 Logic | 在 `Inputs → Logic Blocks → Output` 中直接定义 Logic；需要长流程时再组织 Logic、人工任务、等待事件与 Action；在同一 EvalSet 上比较多版本 | 类型化输入输出、显式 Object 属性、Action Policy、数据集快照与 Eval 回归门禁 | Logic Release 进入规则中心；流程通过后发布业务服务并进入推演或解决方案 |
| 解决方案 | 累计形成的 Solution 声明 | 查看客户对象和样例、解析依赖、绑定环境输入、预检、激活与回退 | Manifest、DomainRelease、工具可用性、验收样例、Snapshot | 激活到环境；场景进入数字推演；运行反馈回知识工程 |
| 数字推演 | 一个业务问题、场景模板或已发布 Capability | 明确目标与角色、改变变量、推进分支、比较结果、查看 Trace | 固定事实、规则版本、证据、禁止未经门禁的生产副作用 | 结果沉淀为经验、缺口、测试用例或改进候选 |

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

### 4.1 业务构建主链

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

业务编排（仅在需要跨步骤运行时使用）
  ├─ ServiceGraph：输入事件、Logic 调用、服务调用、人工任务、条件、等待、Action、输出
  ├─ 画布：节点自由拖动；从输出端口连接输入端口；条件节点提供“是 / 否”双端口
  ├─ 属性：选中节点才打开右侧抽屉，配置 IO、KOS Object、资产版本、权限和副作用
  ├─ 调试：样本 Object Snapshot、安全单步、分支路径与 Action 沙箱提案
  ├─ 创建：空白人工编排 / 可选 PRD 生成草案 / 复制已有流程
  └─ 运行边界：从 Logic 接口和流程推导 KOS Object、权限、副作用、门禁与资源依赖

Eval 评测
  │    ├─ 冻结同一 EvalSet / Dataset Snapshot
  │    ├─ 运行生产基线、候选版本和指定历史版本
  │    └─ 比较准确率、证据完整率、拒答正确率、延迟、吞吐、Token、成本与 Action 安全
  └─ 产物：Logic Release 或业务服务 / Capability Release
```

约束：

- 业务逻辑目录是业务构建的第一入口。它管理 LogicDef 与存放路径，不引入“业务项目”；新建 LogicDef 后直接进入实现设计，也不要求先填写 PRD。
- Logic 的类型化 Inputs / Output 是函数接口；不单独设置前置“服务契约”页面。
- Use LLM 是完整 Agent 型 Block：Prompt、Tools、Model、Strategy、Output 与 Validator 都在 Block 内部；Semantic Search、Control Flow、Ontology 是固定辅助 Block。
- Block 按纵向顺序追加。Prompt 使用 `/变量`引用 Function Input 或前序 Block Output，不通过自由端口画布制造技术 DAG。
- OAG 与 RAG 优先作为 Use LLM Tool 加载。OAG 必须选择 Ontology Object、属性和查询边界；独立 Ontology Block 用于预先确定性生成可复用 ObjectSet 变量。二者全部继承调用者 ACL 并锁定 Release。
- 空白 Function 提供 RAG 与 Entity Extraction 模板；Add Block 按“链”放置，根链、THEN、ELSE 和 Loop body 只在各自最后一个 Block 后显示一次，不在中间步骤重复出现。
- Block 支持单独折叠；顶栏“全部折叠 / 全部展开”递归控制所有根级与嵌套 Block。
- Conditional 的 THEN / ELSE 默认呈现 Case 摘要，每个 Case 选择“直接返回已有变量”或“Define a path”。Path 是条件命中后才执行的局部 Logic 子链，使用全宽聚焦编辑，完成后只通过 Path Return 收敛到 Conditional 输出。
- 右侧 Preview 从 Inputs 自动生成表单；运行后展示 Function Output、逐 Block Debugger、Token/延迟摘要和 Trace 时间轴。
- Bulk Test、Evals、Runs、Versions、Usage 与当前 Logic 共处一个工作区；全局 Eval 页面只承担跨 Logic、多版本报告。
- Evals 从 Inputs、Function Output、Prompt 和 Validators 自动生成测试用例与评估器；只展示结构化选择依据，不暴露原始思维链。
- AI Logic 只输出业务判断，不直接执行正式 Action。人工任务、等待和 Action 回到业务编排中处理。
- 只有出现人工任务、等待事件、跨 Logic/服务协作或长事务时，才进入业务编排；编排节点调用 Logic，不在 ServiceNode 中重复填写 Prompt。
- 空白人工编排、PRD 生成和复制已有流程是业务编排的三种创建方式；PRD 不是开始定义 Logic 或编排的前置门槛。
- ServiceGraph 的连接是业务控制流，不是数据 Pipeline：条件节点的“是 / 否”路径可分叉，多个路径可汇合到同一个 Action；每条边校验上游 Output 与下游 Input。
- 业务步骤库由平台定义，业务用户可以拖入、移动、连接、配置和删除节点，但不能在编排页面声明新的节点类型。
- 节点属性与调试器默认关闭：选择节点后才显示属性；调试时右侧抽屉切换为运行轨迹，避免长期压缩画布。
- 调试只读取冻结样本 Object Snapshot。Logic 绑定不可变实现版本；Action 在调试中只生成沙箱提案，不执行正式写入。
- 发布时冻结 ServiceGraph、LogicImplementation、KOS Object 类型、Action / Policy、权限、资源依赖、EvalSet 与 Dataset Snapshot；运行实例只引用这组发布锁。
- 知识 Pipeline 的 Operator、业务编排的 ServiceNode / BusinessStep、Logic 实现的 LogicBlock 是三套不同组件，不得统一称为 Block。
- Logic 只能查询声明过的 KOS Object 类型与属性；Block 运行中间值执行结束即销毁；正式 Object 写入只能通过绑定 ActionDef 和 Policy 的 Apply Action。
- 多版本 Eval 只有在输入数据集快照、EvalSet Revision、权限、运行资源和测量窗口一致时才可比较。
- Eval 报告必须同时给出业务准确率、质量/安全指标和性能/成本指标，并明确相对当前生产基线的提升或回归。
- 发布提案锁定 Business Scenario Revision、可选 PRD Revision、ServiceContract Revision、ServiceGraph Version、LogicImplementation Version、Resource Dependency Lock、Dataset Snapshot、EvalSet Revision、EvalReport 与回退锚点；任一项变化都必须重新评测。
- “业务逻辑”“业务编排”“Eval 评测”是业务构建的三个二级入口；“业务服务”是通过 Eval 后对外发布和复用的最终产物，不是定义业务逻辑的页面名称。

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
| `business-logic-builder.html` | 业务构建 / 业务逻辑 | 用一等 Intent、Inputs、Logic Blocks 与 Output 定义可调用业务判断；Intent 是调用说明、Prompt 源头和 Eval 判据 |
| `capability-orchestration.html` | 业务构建 / 业务编排 | 组合 Logic、人工任务、等待事件和 Action；不重复定义 Logic 内部 Prompt |
| `capability-evaluation.html` | 业务构建 / Eval 评测 | 冻结数据集并比较 Logic、Service 和 Release 多版本质量、性能、成本与安全 |
| `business-map-entity.html` / `entity-workbench.html` | 企业本体 / 对象与关系 | 创建和治理 EntityDef / RelationDef Schema；维护属性、关系端点、约束、领域归属与兼容性；对象行默认进入工作台，浏览实例进入对象与事实 |
| `object-view.html` | 企业本体 / 对象与事实 / 对象浏览 | Object & Fact Explorer 入口统一检索全部已发布对象类型和全量实例；支持类型探索、实例详情和保存探索；对象卡片默认进入浏览实例 |
| `instance-graph.html` | 企业本体 / 对象与事实 / 事实图谱 | 围绕 Release / Snapshot 查看事实图谱、证据、来源、版本差异和变更记录；与对象浏览共用“对象与事实”二级入口 |
| Logic、Policy、Action 定义 | 企业本体 | 按领域内聚，而非分散到多个资产中心 |
| 已发布 Logic、Policy、Action、业务服务 | 规则中心 | 只陈列正式版本，不承担建模 |
| SOP 抽取结果 | 经验中心 | 未形式化前是经验；进入编排后成为 Procedure / Capability |
| Pipeline、Skill、MCP、工具依赖锁 | 解决方案 | Solution 的声明式组成部分 |

## 7. 导航交互

- 展开宽度 `176px`；收缩宽度 `58px`。
- 一级功能字号 `12px`。
- 左侧显示 9 个一级产品中心，并为每个中心提供稳定的二级能力目录。
- 当前中心默认展开；点击一级功能右侧箭头展开，展开一个中心时自动收起其他中心。
- 点击一级入口进入该中心默认能力；点击二级入口进入具体能力页，并在左侧保持当前项高亮。
- 横向 Tab 仅用于能力内部视图，例如“对象与关系”中的“对象 / 关系”，以及资源目录中的“数据 / API / MCP / 工具 / Skill”。
- 收缩状态只显示 9 个一级功能图标。
- 不再在内容区复制同一组中心能力 Tab 或第三条局部侧栏；稳定能力统一进入左侧二级目录，页面只保留本地视图、工具条、步骤条和按需抽屉。
- HTML 预装业务内容时必须在首屏明确标记“可编辑样例”，说明状态只在本地原型中变化；不能把静态数据呈现成已连接 Repository、生产环境或真实运行结果。

## 8. HTML UX 能力验收

| 一级入口 | 已完成的可操作闭环 | HTML 状态 |
|---|---|---|
| 知识中心 | 可编辑检索样例 → 有依据问答 → 证据抽屉；Wiki 草稿 → 发布版本；改进建议 → 知识项目；文档导入 → Pipeline | 已闭环 |
| 规则中心 | 正式资产货架 → 契约/依赖/验证证据；不可变资产引用 → 编排或推演；下架提案 → 审核状态 | 已闭环 |
| 经验中心 | 记录个人经验 → 团队共享评审；AI 候选 → 本人确认；稳定 SOP → 业务构建；复盘 → 验证用例 | 已闭环 |
| 业务资源 | Data / API / MCP / 工具 / Skill 动态数量；登记 → Registry 检查 → 可使用；选择引用 → 知识项目；停用 → 保留依赖审计 | 已闭环 |
| 企业本体 | 对象与关系定义 EntityDef / RelationDef Schema → KOS 发布；对象与事实检索对象类型和已发布实例 → 类型探索 / 实例详情 / 保存探索 / Snapshot 图谱 / 证据与变更；已发布 Logic / Policy / Action → 规则中心或解决方案依赖 | 已闭环 |
| 知识工程 | 对话形成项目和 KOS Slice → 固定来源与证据 → Pipeline 批量加工 → 项目内确认结构化候选 → 预览并发布 Release → 内嵌检索服务测试正式知识 | 已闭环 |
| 业务构建 | Inputs → Logic Blocks → Output 定义业务逻辑；需要时再以 ServiceNode 编排人工任务、等待与 Action → 同数据集多版本 Eval → Logic / 业务服务发布提案 | 已闭环 |
| 解决方案 | 目录筛选 → 查看对象、场景、样例和依赖 → 生成启用计划 → 环境预检 → 原子激活 / 版本回退 | 已闭环 |
| 数字推演 | 空白场景或规则资产进入 → 定义问题、角色和假设 → 推进分支 → 结构化状态；结果进入验证、经验或知识改进，禁止直接触发生产 Action | 已闭环 |

以上“已闭环”只表示 `40-ux-spec` 的交互基线已经可走通，不表示生产 API 已实现。Vue/后端实现必须逐项对照本表，不得把本节的样例状态、内存存储或静态数据当成生产完成证据。
