# UX 规范与交互参考目录

2026-12-16 · [场景视图如何让人办完一件事](spec/2026-12-16-scene-views/prd.md)。产品评审稿，含 Workshop 详情和动作配置图、押品筛选复现及分期验收条件。

2026-12-14 · [图谱、地域、时间变化与多模态证据](spec/2026-12-14-graph-map-analysis.md)。讨论存档，Graph 尚在联调，Map 暂缓开发。

2026-12-13 · [首批八个模块如何借鉴 Palantir](spec/2026-12-13-palantir-module-review.md) · [本体管理功能栏](../../web/src/fde/components/OntologyNav.vue)。每张新工单先列对应截图、当前入口、保留和暂缓的能力，再写一条失败路径。

2026-12-13 · [复合值第二轮交互评审与截图](spec/2026-12-13-struct-review.md) · [打开本机 Vue 评审页](http://127.0.0.1:5317/#/cognitive/ontology/design?review=money)。来源映射使用隔离样例服务，整列解析、租约分组、多源判断和实体版本冲突可在浏览器中演示。

2026-12-12 · **平台设计从这里开始**　[本体稳定性与页面边界](spec/2026-12-12-ontology-stability.md) · [全站视觉规范](spec/2026-12-12-cognitive-visual-system.md) · [Palantir 界面与设计取舍](spec/cognitive-palantir-atlas.html)。先按通用模型检查对象与关系、复合属性、视图发布和全局助手。页面入口与交互应独立于行业包。

### 行业样例与历史原型

2026-12-12 · [尽调场景设计说明](spec/2026-12-12-cognitive-workspace.md) · [尽调工作区](prototypes/cognitive-workspace.html) · [复合值核验推演](prototypes/cognitive-workspace.html#model/lab)。样例用于验证同一对象能否支持多个场景，业务角色、材料编号和规则仅在样例内适用。

2026-12-12 · [页面骨架与首批交付顺序](spec/2026-12-12-cognitive-shell.md) · [从抵质押物进入两个尽调场景](prototypes/cognitive-shell.html)。这份离线样稿用于评审页面层级和跳转，正式产品导航保持原状。

2026-12-12 · [全站视觉整改与场景视图](spec/2026-12-12-cognitive-visual-system.md) · [四页交互样稿](prototypes/cognitive-style-review.html) · [尽调场景试用](../../foundry/sceneview/README.md)。当前产品已移除「工作」分组。下方旧工作台与岗位流程作为设计参考保留。

早期探索稿包括[本体交互](prototypes/本体UX趋势体验.html)、[知识治理协作首页](prototypes/知识治理协作首页.html)、[销售上下文](prototypes/ai-native-sales-context-engine.html)和[销售对象关联](prototypes/ai-native-sales-people-events-objects.html)。

> 下方是 2026-10-17 整理的历史设计和参考原型。旧文中的工作台、角色与菜单沿用当时的提案。当前本体交互以本页开头的规范和产品实现为准。

## 当前 HTML 工程入口

直接在原来的 HTML 页面上整改，保留原专业编辑区，当前整改为白灰与蓝色视觉；Object Types 使用全宽列表，Value Types 与 Terminology 使用可收起的统一 Groups 目录。独立暗色工作台已停用，源码放入 [历史归档](../archive/ux/bak1017/retired-workbench-20261019/README.md)。

- [本体建模 · 项目构建](ontology-definition-library.html?ux_workbench=project&ux_scope=project&ux_demo=1)：圆点力导向 Schema Graph，拖拽、分组聚焦、右侧定义概要与最近／星标；[图谱规格](spec/schema-graph-overview-spec.md)。
- [原有 Task 七段对象工作区](entity-workbench.html?fixture=task-entity-workbench&ux_workbench=project&ux_scope=project&ux_demo=1)：边界、身份、属性、绑定、视图、投影和检查保持完整。
- [共享批准版本](entity-workbench.html?fixture=task-entity-workbench&ux_workbench=shared&ux_scope=domain&ux_demo=1)：默认只读，提出变更后编辑独立草稿。
- [原有 AI 构建页](ontology-ai-design.html?ux_workbench=project&ux_scope=project&ux_demo=1)：保留上下文选择、对话、证据与候选确认。
- [Terminology](glossary.html?view=catalog&ux_workbench=project&ux_scope=project&ux_demo=1)：与 Value Types、Object Types 共用 Groups、紧凑表格与状态标签；保留词条抽屉、同义词治理与设置。
- [Value Types](business-map-data-standard.html?fixture=data-standard-registry-demo&ux_workbench=project&ux_scope=project&ux_demo=1)：Base Type 与 Constraints 分列、统一分组、详情、收藏、范围隔离与 ChangeSet；[命名与设计说明](spec/value-types-and-ontology-naming-spec.md)。
- [Groups · 分组管理](groups.html?ux_workbench=project&ux_scope=project&ux_demo=1)：统一维护三类资产的扁平分组，按类型查看成员；[前后端实现与边界](spec/object-type-groups-spec.md)。

[本次整改与体验说明](spec/ontology-workbench-walkthrough.md) · [原代码复用清单](spec/existing-capability-reuse-map.md)。ontology-workbench.html 仅作旧地址兼容跳转；不再使用其独立页面。

- [Object Type · 360 能力视图](entity-workbench.html?fixture=task-entity-workbench&ux_workbench=shared&ux_scope=domain&workspace_id=demo-supervision&ux_mode=change&ux_demo=1&tab=actions&ux_rev=20261020-consistency)：Schema、Action Types、Functions、Logic 四标签聚合；[实现与边界](spec/object-capabilities-workbench-spec.md)。

本体建模各目录与编辑页已统一字体、字号、白灰蓝色板、操作命名和状态标签；原 HTML 与 Vue 共用 [样式代码](ontology-modeling.css) 与[统一规范](spec/ontology-modeling-pages-and-style-spec.md#当前实现的统一规范)。

## 复用已有能力

[已有能力与代码复用清单](spec/existing-capability-reuse-map.md)：按现有 Vue 页面、API 与 Go 服务核对对象七段工作台、完整 Logic、FK／M:N 关系、资源、知识加工、实例、溯源、验证发布等能力。两个工作台用于重组入口，保留原有功能深度。当前整改沿用原 HTML 对象与 Logic 定义分段，新旧 Logic 目录共用 [治理契约代码](ontology-modeling-contracts.js)。

## 决策

先读 [元模型骨架与分层设施定义](spec/metamodel-skeleton-and-facilities-spec.md)（2026-10-19）：先明确八类基础语义、通用定义契约、类型引用和组合边界，再反推分层设施。可浏览的 [全景报告](spec/ontology-metamodel-overview.html) 采用相同顺序；30 个注册条目与字段移到附录。这是上游设计提案，不是产品原型或功能验收说明。

归属与治理随后阅读 [本体、主数据与公司／部门／项目治理](spec/ontology-master-data-and-scope-governance-spec.md)：区分定义与具体记录，公司公共核心、部门／领域与项目的落位，责任／可见性分离，以及定义变更、数据维护和共享晋升三条流程。

软件与页面落地阅读 [治理方案的软件与 UX 变更](spec/governance-software-and-ux-spec.md)：六处页面改造、按钮与保存目标、三种审查、固定依赖升级，以及复用现有服务的四个实施切片。

先读 [PRODUCT-UX-MAP-V3.md](PRODUCT-UX-MAP-V3.md)。原 V1、V2 与“只有一个对话外壳”的完整方案已归档，V2 原地址只保留迁移说明。用户已要求保留独立 CRUD 入口，因此不再由聊天垄断创建、编辑和草稿保存。

1. [双入口与类型编辑器](spec/hybrid-asset-building-spec.md)：结构化编辑与 AI 构建可独立使用，互相切换；补函数体验。
2. [变更审查与共享晋升](spec/changeset-review-and-promotion-spec.md)：人工和 AI 汇入相同 ChangeSet，评审、发布、晋升分开。
3. [首页与平台协作概览](spec/platform-home-and-collaboration-spec.md)：默认我的工作，可选类 3D；Foundry 底座、AIFDE 设计、AIP 运行。
4. [公共机制](spec/shared-mechanisms/README.md)：卡片、接纳、事实、推演、交付、权限与审计。
5. [角色、工作台与页面归属](spec/roles-workbenches-and-page-ownership-spec.md)：四种角色、两个工作台、管理入口、专项授权、功能矩阵及 54 个参考原型的主要归属。
6. [本体 CRUD 建模页面与样式](spec/ontology-modeling-pages-and-style-spec.md)：2026-10-19 首期范围，五类页面、两段式目录、类型编辑器、白灰蓝色板与 CRUD 主路径。

2026-10-19 优先级补充：当前先做好传统本体 CRUD、可视化与管理建模。项目建模的页面和样式以第 6 项为本轮提案；Agent 运行由 Harness 承担，知识加工和高级交付按后续阶段补充，不新增 Agent 配置或应用组装平台。

2026-10-20 导航补充：构建资产下并列「本体建模」与 [AI 编排](ai-orchestration.html?ux_workbench=project&ux_scope=project)。本体建模保留八个直接入口，用「结构与语义」「规则与行为」两个静态小标题区分；AI 编排内部使用 Agents、Harness、测试与评估三个标签，不增加左侧层级。当前编排支持按 Scope 与 workspace_id 隔离的浏览器草稿及格式检查，尚未连接 Harness 运行、服务端权限校验或发布。此项替代上方“不新增 Agent 配置”的阶段约束，未恢复旧的编排引擎。

产品入口收敛为公共首页“我的工作”、左下角工作空间切换“项目构建 / 企业本体”和侧栏底部“管理与设置”。项目内固定四个分段：目标与材料、资产构建、变更审查、版本与交付。评测、审查、发布、交付不各占全局入口；业务运行进入 AIP。下方六类是资料分类，不是产品菜单。

共同引用：[ENGINEERING_HANDOFF](../handoff/claude-code-2026-10-08/ENGINEERING_HANDOFF.md)、[SOURCE_MAP](../handoff/claude-code-2026-10-08/SOURCE_MAP.md)、[CLAUDE_START_PROMPT](../handoff/claude-code-2026-10-08/CLAUDE_START_PROMPT.md)。当前 UX 决策以 V3 为准，历史工程“现状”需复核。

## 候选

以下原型只保留可借鉴部分。共享侧栏已在原 HTML 工程内接入两个工作台及管理入口；旧页的业务示例、发布、连接和运行仍以页面真实性声明为准。

### 结构化资产编辑

保留类型编辑与确定性操作；Functions 已补目录、契约与实现测试工作台，属性在对象内编辑。

| 页面 | 可借鉴原型 |
|---|---|
| 定义库 | [ontology-definition-library.html](ontology-definition-library.html) |
| Object Types | [business-map-entity.html](business-map-entity.html) |
| 创建对象 | [create-entity.html](create-entity.html) |
| 对象定义 · Task | [entity-workbench.html](entity-workbench.html) |
| Link Types | [business-map-relation.html](business-map-relation.html) |
| 新建关系定义 | [create-relation.html](create-relation.html) |
| Logic | [business-map-logic.html](business-map-logic.html) |
| 沉淀逻辑 | [create-logic.html](create-logic.html) |
| 自己写一条规则 | [create-logic-simple.html](create-logic-simple.html) |
| 业务逻辑 | [business-logic.html](business-logic.html) |
| 业务逻辑 | [business-logic-builder.html](business-logic-builder.html) |
| Functions | [functions.html](functions.html) · [实现边界](spec/functions-workbench-spec.md) |
| Action Types | [business-map-action.html](business-map-action.html) |
| Terminology | [glossary.html](glossary.html) |
| 业务版图 · 分类 | [business-map-category.html](business-map-category.html) |
| Value Types | [business-map-data-standard.html](business-map-data-standard.html) |
| Groups | [groups.html](groups.html) |

### 对话构建与候选审查

借鉴材料引用、候选预览、证据和批量审查；所有保存/发布语义按新规范校正。

| 页面 | 可借鉴原型 |
|---|---|
| AI 辅助设计 | [ontology-ai-design.html](ontology-ai-design.html) |
| 知识项目 | [ai-workbench.html](ai-workbench.html) |
| Pipeline | [knowledge-into-graph.html](knowledge-into-graph.html) |
| 文档知识管线设计 | [knowledge-graph-design-doc.html](knowledge-graph-design-doc.html) |
| 结构化知识构建管线 | [knowledge-graph-detail-struct.html](knowledge-graph-detail-struct.html) |
| 供应商合规审查报告 2026-Q1.pdf | [knowledge-graph-detail-doc.html](knowledge-graph-detail-doc.html) |
| 候选审查详情 | [knowledge-pipeline.html](knowledge-pipeline.html) |
| 候选裁决详情 | [conflict-center.html](conflict-center.html) |
| 记住这条判断 | [confirm-logic.html](confirm-logic.html) |
| 数据草图 | [assembly-canvas.html](assembly-canvas.html) |

### 资产浏览与证据

借鉴浏览、来源、引用、版本与权限；已发布资产创建变更进入草稿。

| 页面 | 可借鉴原型 |
|---|---|
| 对象浏览 - Cognitive | [object-view.html](object-view.html) |
| 事实图谱 | [instance-graph.html](instance-graph.html) |
| 知识溯源 | [knowledge-lineage.html](knowledge-lineage.html) |
| 知识中心 | [knowledge-center.html](knowledge-center.html) |
| 规则中心 | [rule-center.html](rule-center.html) |
| 经验中心 | [experience-center.html](experience-center.html) |
| 解决方案 | [model-pack-loading.html](model-pack-loading.html) |

### 资源接入与治理

按资源组织目录、连接、运行和质量，配置与事实确认分开。

| 页面 | 可借鉴原型 |
|---|---|
| 业务资源 | [data-context.html](data-context.html) |
| 数据源接入 | [metadata-base.html](metadata-base.html) |
| 数据目录 | [metadata-catalog.html](metadata-catalog.html) |
| 资源运行 | [harvest-schedule.html](harvest-schedule.html) |
| 知识源资源工作台 | [business-resource-knowledge-source.html](business-resource-knowledge-source.html) |
| 权限治理 | [permission-governance.html](permission-governance.html) |
| AI 模型管理 | [ai-foundation.html](ai-foundation.html) |

### 验证、推演与回流

借鉴输入版本、对照、来源、失败案例；原型按钮不代表已接通推演内核。

| 页面 | 可借鉴原型 |
|---|---|
| 逻辑与编排评测 | [capability-evaluation.html](capability-evaluation.html) |
| 数字推演 · 验证工作区 | [knowledge-validation-space.html](knowledge-validation-space.html) |
| 推理中心 | [inference-center.html](inference-center.html) |
| 推理溯源 | [reasoning-trace.html](reasoning-trace.html) |
| 孪生推演 | [twin-simulation.html](twin-simulation.html) |
| 运行追溯 | [application-traces.html](application-traces.html) |

### 项目样例：资源与知识实验

仅借鉴局部交互；客户名、数量、规则、实验字段不构成通用平台默认值。

| 页面 | 可借鉴原型 |
|---|---|
| 福田 OA 公文库 · 业务资源 | [business-resource-futian-oa.html](business-resource-futian-oa.html) |
| 福田智库 · 业务资源 | [business-resource-futian-thinktank.html](business-resource-futian-thinktank.html) |
| 资源内容 | [business-resource-object-viewer.html](business-resource-object-viewer.html) |
| 福田智库 · 采集与加工 | [file-directory-collector.html](file-directory-collector.html) |
| 知识实验 | [rehearsal-scenarios.html](rehearsal-scenarios.html) |
| 知识实验 · CASE-037 | [scenario-graph.html](scenario-graph.html) |
| 场景推演 | [task-workspace.html](task-workspace.html) |
| 实验结果分析 | [attribution-results.html](attribution-results.html) |
| 场景复盘 | [rehearsal-calibration.html](rehearsal-calibration.html) |

### 继续保留的专项规格

| 规格 | 采用范围 |
|---|---|
| [对象联邦](spec/object-federation-ux-refactor-spec.md) | 身份、属性、绑定、查询、视图与投影；不自动开放生产写回 |
| [元模型与图谱](spec/metamodel-and-graph-visualization-spec.md) | 元模型/定义/实例区分、线型、Diff、规模处理 |
| [领域边界](domain-modeling-spec.md) | 语义 owner、固定契约与跨域引用；导航由 V3 规定 |
| [资源能力](business-resource-capability-spec.md) | 资源目录、真实连接、运行与权限；旧 Capability 引用仅作兼容 |
| [资源生命周期样例](business-resource-lifecycle-spec.md) | 阶段门禁可借鉴；客户盘点事实仅在项目生效 |
| [回流接入样例](eventrouting-trace-contract.md) | EventRouting 回执与评测隔离，不升级成全局 schema |
| [五层 UX 参考](spec/five-layer-overall-ux-spec.md) | 上下文条、来源抽屉与边界；旧入口描述服从 V3 |
| [用户旅程参考](spec/user-journey-driven-ux-spec.md) | 用户、角色、职责分离；补人工建模路径 |
| [交互原则](ux-design-principles.md) | 内容优先、真实分页、双入口、诚实状态 |

## 实现任务

本轮新增规格，尚需对应原型/产品实现：函数编辑与测试、统一 ChangeSet 审查、共享晋升、工作首页与协作概览、真实适配器交付。分期与验收见 V3 §8，各原型已有按钮不算完成证据。

归档取舍：[整理记录](RECONCILIATION-2026-10-17.md)、[逐文件清单](ux-inventory-2026-10-17.json)、[bak1017 说明](../archive/ux/bak1017/README.md)。不删除历史原文；旧原型内部链接可能依赖原目录，仅用于历史查证。

本轮检查命令：`node docs/ux/verify-ux-spec.mjs`（文件、链接、脚本语法与归档保全），`node docs/ux/verify-logic-negative-bounds.mjs`（沿用 Logic 负向边界检查）。历史失败记录保留在整理记录中，未以移动文件宣称历史问题修复。
