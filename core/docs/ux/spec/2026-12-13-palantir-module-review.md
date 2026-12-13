# Cognitive 首页与功能页如何取舍

2026-12-13 · 首批八张前端工单的评审依据。表中「建议」供排期和验收，交付状态看工单和实测记录。

**用户在做同一件事时，保留他下一步要用的入口。** 建模人员会反复切换定义，适合保留一列功能。对象使用者想回到刚才筛出的记录，需要保留查询与位置。设计页面的人需要画布和配置，使用页面的人只需要发布后的业务内容。三种任务没有理由共用同一套侧栏。

## 每个模块开工前

1. 写清谁从哪里进入、要完成哪一步、成功后回到哪里。选一个常见的失败场景。
2. 打开[原始图册](../../../../insight/competitors/palantir/screenshots/index.html)中对应的截图和官方文档，确认在操作谁的什么数据。图号按[索引](../../../../insight/competitors/palantir/screenshots/截图索引.csv)数据行计算。截图只能证明画面，权限、版本、写入和异常处理另查代码与契约。
3. 实际走一遍 Cognitive 现有入口。用一句话分别说明沿用、调整、暂缓的内容和理由。找不到相同任务时直接说明，无需为了匹配截图再造入口。
4. 实施单只附本模块的材料、文件范围、基线和验收步骤。一个工作树由一个实现者写。新执行会话只接收工单，复核者从同一份代码独立复现。主检出存在未提交依赖时，列出带入的路径和校验值，保留原文件。演示数据、只读联调、真实写入分别标注。
5. 每完成一项并通过验收，就在对应分支提交这一项。复核暂存差异，记录提交号和验证结果。分支合并、远端推送和上线单独处理。

## 八张工单的取舍

| 工单与可核对的参考 | Cognitive 起点 | 建议沿用和调整 | 暂缓的内容与验收反例 |
|---|---|---|---|
| UI-01 应用与本体功能 · [图 137](../../../../insight/competitors/palantir/screenshots/05%20本体建模与动作/ontology-manager/oma-navigation-annotated.png) [Ontology Manager](https://www.palantir.com/docs/foundry/ontology-manager/overview) | [应用切换器](../../../web/src/fde/components/CognitiveNav.vue)、[本体功能栏](../../../web/src/fde/components/OntologyNav.vue) | 顶部换应用。本体管理内放一列功能，目录进入详情时复用正文。600 像素起默认显示本体功能栏，更窄的窗口使用抽屉。助手停靠时收窄左栏。 | 暂缓全站常驻树和未接通的提案中心。搜索对象后去值类型再后退，搜索应保留。换到对象浏览不带上个定义。 |
| UI-02 本体定义 · [图 120](../../../../insight/competitors/palantir/screenshots/05%20本体建模与动作/object-link-types/create-object-type-datasource-step.png) [创建对象](https://www.palantir.com/docs/foundry/object-link-types/create-object-type)、[值类型](https://www.palantir.com/docs/foundry/object-link-types/value-types-overview) | [对象向导](../../../web/src/fde/components/ObjectTypeWizard.vue)、[属性编辑](../../../web/src/fde/components/OntologyDesignEditor.vue) | 先识别对象的主键和显示标题，再决定属性和来源。属性可直接选 Money 并就地看字段。需要跨属性共用一项约束时再去值类型管理。 | 暂缓把新建值类型设为建模必经步骤。内置 Money 无需先创建，重复主键需定位到样本行。 |
| UI-03 对象浏览 · [图 149](../../../../insight/competitors/palantir/screenshots/06%20对象探索与业务应用/object-explorer/home_general.png) [对象搜索](https://www.palantir.com/docs/foundry/object-explorer/getting-started)、[图 159](../../../../insight/competitors/palantir/screenshots/06%20对象探索与业务应用/object-views/core-object-view-panel.png) [对象详情](https://www.palantir.com/docs/foundry/object-views/standard-object-views) | [对象浏览页](../../../web/src/fde/views/ObjectExplorerView.vue) | 用搜索进入对象集，详情先展示身份与关键事实。查询、筛选、滚动和焦点随返回恢复。 | 暂缓长驻建模目录和独立分析画布。先打开 A 再选 B，A 的迟到响应不得覆盖 B。不存在的标识不能指向第一条记录。 |
| UI-04 场景视图 · [图 247](../../../../insight/competitors/palantir/screenshots/09%20应用构建与自动化/workshop/getting-started-workshop_getting_started_step_4.png) [Workshop](https://www.palantir.com/docs/foundry/workshop/getting-started)、[图 265](../../../../insight/competitors/palantir/screenshots/09%20应用构建与自动化/carbon/getting-started-end-state.png) [Carbon](https://www.palantir.com/docs/foundry/carbon/getting-started) | [场景视图](../../../web/src/fde/views/SceneViewsView.vue)已有布局预览、草稿与发布版本 | 借用列表选中项驱动详情。建设者配置字段，业务用户从独立链接进发布版。先把一种列表和详情组合用好。 | 暂缓通用低代码编辑器和独立门户产品。未发布的改动不能影响旧链接，已发布页不能露出编辑控件。 |
| UI-05 来源与映射 · [图 70](../../../../insight/competitors/palantir/screenshots/03%20数据接入与交换/data-connection/data-connection-app-portal.png) [数据接入](https://www.palantir.com/docs/foundry/data-connection/overview)、[图 88](../../../../insight/competitors/palantir/screenshots/04%20数据工程与管道/building-pipelines/pb-create-workshop-module.png) [管道输出](https://www.palantir.com/docs/foundry/building-pipelines/create-batch-pipeline-pb-media-set) | [资源目录](../../../web/src/fde/views/ResourceCatalogView.vue)、[知识入图](../../../web/src/fde/views/KnowledgeIntoGraphView.vue) | 选来源、预览字段、核对目标对象，再去对象浏览检查输出。金额和币种按一份复合值校验。 | 暂缓完整管道画布。缺币种时定位源行，不能借用旧币种或清空旧值。样例预览不能计作写入验收。 |
| UI-06 知识入库 · [图 30](../../../../insight/competitors/palantir/screenshots/01%20AIP%20智能体与助手/document-intelligence/ui_preview.png) [文档抽取](https://www.palantir.com/docs/foundry/document-intelligence/overview)、[图 42](../../../../insight/competitors/palantir/screenshots/01%20AIP%20智能体与助手/threads/document-preview-from-citation.png) [引用原文](https://www.palantir.com/docs/foundry/threads/getting-started) | [知识入图](../../../web/src/fde/views/KnowledgeIntoGraphView.vue)与[候选审核](../../../web/src/fde/views/KnowledgePipelineView.vue) | 先给文档版本和原文位置，再展示抽取候选及确认结果。从对象能回到当时采用的原文。 | 暂缓拆出单独的文档智能应用。手册换版或失去访问权时，不得将新版同页内容当成原证据。 |
| UI-07 搜索与助手 · [图 24](../../../../insight/competitors/palantir/screenshots/01%20AIP%20智能体与助手/assist/aip-sidebar-overview.png) [AIP Assist](https://www.palantir.com/docs/foundry/assist/overview)、[图 42](../../../../insight/competitors/palantir/screenshots/01%20AIP%20智能体与助手/threads/document-preview-from-citation.png) [AIP Threads](https://www.palantir.com/docs/foundry/threads/getting-started) | [全局助手](../../../web/src/fde/components/GlobalCopilot.vue)、[模型治理调研](../../../../insight/reports/2026-12-12-Palantir-LLM接入与能力治理.md) | 区分产品帮助和业务问答。全局助手显示本轮引用的对象、文档或已发布视图，引用可点回原处。服务端复核读取范围。 | 暂缓多助手入口和业务页选模型。没有接口、授权或证据时明确说明。切换对象不能沿用旧引用。 |
| UI-08 行动 · [图 122](../../../../insight/competitors/palantir/screenshots/05%20本体建模与动作/action-types/actions_wizard.png) [行动配置](https://www.palantir.com/docs/foundry/action-types/getting-started)、[图 201](../../../../insight/competitors/palantir/screenshots/07%20分析与协作/forms/map-fields-to-properties.png) [表单映射](https://www.palantir.com/docs/foundry/forms/create-a-form) | [规则与行动](../../../web/src/fde/views/BusinessMapView.vue) | 建模人员定义操作参数和条件。使用者对指定记录确认变更，提交前看见对象和后果。 | 暂缓把每种操作都做成独立应用。权限不足或版本过期时保留输入供核对，不得自动覆盖。仅有预览时不能显示执行成功。 |

## 本体资源的边界

[属性目录](../../../web/src/fde/views/OntologyPropertiesView.vue)按对象汇总共享草稿里的属性，点击属性回到所属对象。[共享属性和接口类型](../../../web/src/fde/views/OntologyInterfacesView.vue)读取生效模型，分别展示接口声明与实现对象。两种目录的版本可能不同。

[Palantir 的共享属性](https://www.palantir.com/docs/foundry/object-link-types/shared-property-overview)能在多个对象类型之间复用元数据。Cognitive 目前按接口和属性标识区分声明。相同名称不自动合并，接口的实现对象也不能证明每个属性都已绑定。独立共享属性的创建、转换、绑定和变更影响分析仍需专门契约。

资产分组使用工作区已有的分组服务。业务逻辑打开 Logic 工作台，行动类型打开绑定列表。左栏中的数量来自对应页面的读取结果，没读到时不显示数量。用 `scripts/verify-flat-nav.mjs` 检查样例导航，用 `scripts/verify-ontology-resources.mjs` 隔离验证同名声明、空数据、无权限、服务异常与刷新恢复。

## 列表分页

结果列表按页查看。对象、关系和结构体的目录各自保存筛选条件与页码。从列表进入详情再返回，恢复原页和焦点。切换工作区或模型基线时重置目录状态。详情中的属性、关联、字段和引用位置独立翻页。表单输入、导航、树、图和单条记录内的编辑步骤保持连续。

优先使用接口的总数与偏移量。完整集合先搜索和筛选，再使用 [useLocalList](../../../web/src/fde/composables/useLocalList.ts) 切页。常规页长为 10、20、50 条。窄容器显示当前页和总页数。只拿到部分记录时，标出当前可筛选的范围并保留继续加载入口。数据集目录按服务端页码读取，关键词仅筛选当前页。

[分页回归](../../../scripts/verify-list-pagination.mjs)使用独立测试数据。验证 161 条对象、43 条属性、末页缩减、跨页定位、返回与窄屏。共有数据不因前端换页产生写操作。

## 评审时交什么

提交一条可重复的正常路径和一条失败路径，注明实际访问的页面、样例或数据来源、截图、验证命令及未接通的环节。若增加常驻栏，需说明哪一项高频切换值得占用这块宽度，并展示 1366 像素、800 像素、390 像素和助手打开时的画面。没有这项需求时，从单一主工作区开始。
