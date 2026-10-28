# 已有能力与代码复用：保留能力，重组入口

2026-10-19 · 基于当前仓库文件静态核对。沿用 [两个工作台](roles-workbenches-and-page-ownership-spec.md) 和 [治理方案](governance-software-and-ux-spec.md)。[打开对象定义工作区](../entity-workbench.html?fixture=task-entity-workbench&ux_workbench=project&ux_scope=project&ux_demo=1)。

## 调整结论

原来的页面与代码是本轮 UX 的起点。上一版交互原型把重点放在“私有草稿／公共变更／数据纠正／依赖升级”，不能因此把已有对象工作台、完整 Logic 语义、资源接入、知识加工、实例浏览和溯源缩成几项通用字段。

**收敛的是工作台与导航；保留的是功能深度。** 产品实现应优先改造 `web/src/fde` 的现有 Vue 页面、API 客户端与 Go 服务。目录中的 HTML 用于体验和评审，不成为替代现有产品的一套运行系统。

本次核对证明相关文件和调用代码存在，没有启动产品服务或对数据库执行写入，也未证明全部端到端功能可用。名称含 `Placeholder` 的对象工作台已有实质分段与读取逻辑，不能因文件名认定为空页面；反之，有模板和 API 声明也不等于正式保存已接通。

## 能力与承接位置

以下是页面内的能力归属，不是新增全局菜单。

| 已有能力 | 现有页面／代码依据 | 新 UX 的承接位置 | 复用及调整 |
|---|---|---|---|
| 对象目录与创建 | [对象目录参考](../business-map-entity.html)、[CreateEntityView](../../../web/src/fde/views/CreateEntityView.vue)、[创建服务](../../../foundry/entityworkbench/entity_type_create.go) | 项目构建 → 资产构建 → 对象 | 保留业务边界、自治判断、稳定主身份、别名；写入当前范围的草稿，不直接改公共版本 |
| 对象完整工作台 | [实体工作台参考](../entity-workbench.html)、[现有 Vue 工作台](../../../web/src/fde/views/EntityWorkbenchPlaceholderView.vue) | 选中对象 → 定义工作区 | 保留对象边界、身份契约、属性、联邦绑定、对象视图、消费投影、发布检查七段 |
| 多模态属性 | [PropertyDef / FeatureDef](../../../ontology/schema/types.go)、[工作台投影服务](../../../foundry/entityworkbench/projection_entity_workbench.go) | 对象 → 属性定义 | 保留模态、基数、时态、承载、供给、绑定与投影信息；基础与高级字段分层展开 |
| FK / M:N 关系 | [CreateRelationView](../../../web/src/fde/views/CreateRelationView.vue)、[关系参考](../business-map-relation.html) | 资产构建 → 关系 → 端点与结构 | 保留关系名、反向业务名、端点、基数、结构来源、关联来源与历史区间；结构声明不生成关系事实 |
| Logic 判断语义 | [既有 Logic 目录](../business-map-logic.html)、[Logic 创建](../create-logic.html)、[LogicDef](../../../ontology/schema/meta_models.go) | 资产构建 → Logic → 业务定义 | 保留意图、条件、结论、作用对象、禁止推理、转人工条件、反例与召回线索；不能只剩表达式文本框 |
| Logic 实现与验证 | [既有业务定义／实现／测试／版本分段](../business-map-logic.html)、[逻辑接口](../../../platform/transport/handlers_logic.go) | Logic → 运行实现／测试／变更记录 | 保留实现绑定、正反例、三态结论与快照；真实试跑按已有服务可用性开放，不能用静态成功结果代替 |
| Function | [FunctionSpec](../../../ontology/schema/solution_assets.go)、[Function 检查](../../../ontology/modelcheck/function_checks.go) | 资产构建 → 函数 → 契约与实现 | 复用输入输出、实现引用、读取集合、错误契约；旧 calculation 表示按兼容方案演进 |
| AI 上下文与多候选 | [OntologyAiDesignView](../../../web/src/fde/views/OntologyAiDesignView.vue)、[AiWorkbenchView](../../../web/src/fde/views/AiWorkbenchView.vue)、[会话 API](../../../web/src/fde/api/aiWorkbench.api.ts)、[Go 会话处理](../../../platform/transport/handlers_ai_workbench.go) | 资产构建 → AI 辅助设计 | 保留业务资源、上传、已有本体、样例数据选择、对话与候选列表；接纳后进入相同项目草稿 |
| 业务资源与数据集 | [ResourceCatalogView](../../../web/src/fde/views/ResourceCatalogView.vue)、[DatasetCatalogView](../../../web/src/fde/views/DatasetCatalogView.vue)、[资源 API](../../../web/src/fde/api/businessResource.api.ts) | 项目 → 目标与材料中的引用；管理与设置中的源配置 | 项目选用资料，管理员管理连接；不把所有配置搬进建模首屏 |
| 知识加工与入图 | [KnowledgeIntoGraphView](../../../web/src/fde/views/KnowledgeIntoGraphView.vue)、[KnowledgePipelineView](../../../web/src/fde/views/KnowledgePipelineView.vue) | 目标与材料 → 具体加工任务 | 保留加工、候选、确认与回填能力；回到具体项目材料和来源，不新增平行工作台 |
| 实例浏览与事实图 | [ObjectExplorerView](../../../web/src/fde/views/ObjectExplorerView.vue)、[InstanceGraphView](../../../web/src/fde/views/InstanceGraphView.vue) | 对象详情 → 数据 → 列表／事实图 | 保留查询、实例关系和时态；与定义图明确切换，并携带对象、范围、Release／Snapshot 上下文 |
| 来源与溯源 | [KnowledgeLineageView](../../../web/src/fde/views/KnowledgeLineageView.vue)、[溯源 API](../../../web/src/fde/api/lineage.api.ts)、[溯源处理](../../../platform/transport/handlers_lineage.go) | 对象／属性／候选／运行记录 → 来源详情 | 沿用事实来源、设计来源、推理溯源三个视角；不因来源不足而加载另一份演示记录 |
| 项目草稿与构建 | [FactoryWorkbenchView](../../../web/src/fde/views/FactoryWorkbenchView.vue)、[workspace 客户端](../../../web/src/fde/api/factoryWorkspace.api.ts)、[builder 服务](../../../fde/factory/builder.go) | 项目构建的四个分段 | 复用已有草稿读取、保存与构建入口，逐步调整归属；不另外发明一套产品后端 |
| 验证与审查 | [ValidationCenterView](../../../web/src/fde/views/ValidationCenterView.vue)、[review 服务](../../../fde/factory/review.go) | 项目 → 变更审查 | 保留修订、摘要、stale 和历史事件能力；叠加服务端身份、自审限制与目标范围授权 |
| Commit / Release / 交付 | [workspace 客户端](../../../web/src/fde/api/factoryWorkspace.api.ts)、[release 服务](../../../fde/factory/release.go) | 项目 → 版本与交付 | 保留提交、发布、部署、制品与反馈接口；审批、发布、交付仍分开，按真实 Harness 适配器接入 |
| 共享资产与模型包 | [EnterpriseOntologyLibraryView](../../../web/src/fde/views/EnterpriseOntologyLibraryView.vue)、[ModelPackLoadingView](../../../web/src/fde/views/ModelPackLoadingView.vue)、[ModelPack API](../../../web/src/fde/api/modelPack.api.ts) | 共享资产 → 目录、引用、审查与版本 | 复用目录、模型包与引用体验，补不可变版本、固定依赖和升级差异；共享发布不替换所有消费项目 |
| 术语与数据标准 | [GlossaryView](../../../web/src/fde/views/GlossaryView.vue)、[DataStandardsView](../../../web/src/fde/views/DataStandardsView.vue) | 共享资产 → 对象／属性的术语与标准引用 | 保留词义、别名、标准的内容与编辑器，按需从定义深入，避免增加首屏噪声 |
| 成员权限与设施 | [PermissionGovernanceView](../../../web/src/fde/views/PermissionGovernanceView.vue)、[FactorySettingsView](../../../web/src/fde/views/FactorySettingsView.vue) | 右上角管理与设置 | 保留资源、角色、范围与诊断；管理员身份不直接带来业务审查权 |
| Journey / Action 定义 | [JourneyDefinitionCatalogView](../../../web/src/fde/views/JourneyDefinitionCatalogView.vue)、[ActionDef / EventTypeDef](../../../ontology/schema/meta_models.go) | 资产构建内的扩展类型，按场景显示 | 定义能力保留，首期按需进入；Agent 循环、模型路由与工具执行仍归 Harness |

## 已有代码也有接入边界

- `EntityWorkbenchPlaceholderView.vue` 已读取工作台投影与 bindings，且已有属性语义映射。新增 binding／view 的操作仍提示需要 Repository 接口，不能把七个分段都标为端到端可写。
- `factoryWorkspace.api.ts` 已有草稿、Commit、Review、Release、Deploy、Artifacts 等请求封装。`fde/factory/review.go` 已保存草稿摘要并检查过期审批。新增全局／领域治理应围绕这些服务补契约，而不是从零写第二套审查发布服务。
- `review.go` 中有 Actor 记录和状态流转，但仅凭这个文件不能证明目标范围授权与禁止自审已经覆盖全部入口；需核对身份中间件和具体 handler。原型的浏览器禁用按钮不提供正式安全保障。
- 源处理、AI 会话等 handler 会检查依赖是否已配置，可能返回服务不可用。页面应继续保留现有 `ServiceGapState` 等加载、错误和未接入状态。

## 原 HTML 整改承接

1. 对象详情改成七个定义分段。边界、身份、属性契约、绑定声明、对象视图和消费投影可保存到同一 Draft，发布检查呈现缺口。
2. Logic 恢复业务定义、运行实现、测试与反例、变更记录。判断契约包含禁止推理、转人工条件、反例和召回声明；案例保留预期，实际结果显示未运行。
3. 关系补 FK／M:N 结构声明与历史区间；函数补输入参数、读取集合、错误契约和实现引用。
4. 从既有 `business-map-logic.html` 抽出负向下界检查，放入 [共用契约代码](../ontology-modeling-contracts.js)。新工作台与旧 Logic 目录调用同一函数，既有 [负向下界检查](../verify-logic-negative-bounds.mjs) 继续验证旧目录的实际渲染。
5. 基础编辑保存保留已有高级契约，语义 Diff 同时覆盖这些新增字段。不会出现“高级编辑保存后，回到简单编辑又把契约清空”的双轨状态。

这里的共用 JavaScript 是原型层的实际代码复用；七段对象布局和 Logic 结构是从现有 Vue／HTML 借鉴并接到原型状态。正式产品继续以现有 Vue 页面和 API 为实现基线，本次没有修改 Vue、Go 服务或数据库，也没有把原有能力移入归档。


2026-10-19 调整：用户要求直接改原 HTML 工程。当前入口为 ontology-definition-library.html；entity-workbench.html 和 ontology-ai-design.html 直接承接对象和候选构建，独立 ontology-workbench 原型已停用并归档。源代码能力清单继续有效。

## Terminology 旧实现复核（2026-10-20）

结论：基础术语与词表能力可以继续复用；当前 HTML、Vue 和后端的完成度不同，尚不能认定已具备完整的版本化企业 Terminology 治理。

当前“缺少术语版本上下文”首先是原型入口漏接：共享导航没有将 `glossary.html` 映射到已存在的 `glossary-demo`。现已在共用导航补齐，覆盖侧栏、首页及 Value Types 的术语链接；传入真实 `scope_ref` 或 `glossary_snapshot_id` 的地址不注入示例数据。没有通过删除真实版本边界来替代 Repository 接入。

| 检查项 | 当前代码证据与判断 |
|---|---|
| 原术语界面 | [glossary.html](../glossary.html?fixture=glossary-demo&view=catalog&ux_workbench=project&ux_scope=project&ux_demo=1) 已有目录、搜索、分页、详情编辑抽屉、别名、分类和治理视图；应继续复用 |
| HTML 保存 | `saveTermForm` 只改 `TERM_ROWS`，同义词也仅更新数组；未写入公共 ChangeSet，刷新不保留。治理提案按钮当前只显示通知 |
| 后端术语基础写入 | [source handlers](../../../platform/transport/handlers_source_glossary.go) 已有列表／详情／创建／PATCH 更新；[SQLite store](../../../foundry/glossary/source_glossary_sqlite_store.go) 和 MySQL store 提供持久化基础。词条详情路由未实现 DELETE |
| Vue 编辑与删除 | [GlossaryView](../../../web/src/fde/views/GlossaryView.vue) 的新增调用 API；`toggleEditTerm` 只切换编辑态，删除过滤本地数组，同义词增删改也只处理本地状态，不能视作保存完成 |
| 前后端字段与路由 | 新建备注发送 `usage`，`SourceTerm` 接收 `note`；`/api/source/glossary/domains` 客户端已声明，但当前 transport 未注册该路径，另有 `/api/cognitive/business-domains`，不能按同名功能直接认定接通 |
| 作用域与版本 | [SourceTerm](../../../foundry/glossary/source_glossary_types.go) 主要是 ID、词、释义、备注、分类及更新时间；本次核对的 source glossary 请求与存储没有独立 Scope／Glossary Snapshot 解析及版本固定契约 |
| 分类与编码字典 | 分类树与采集归一已有实现；领域维护责任仍需与内容分类分开。编码字典可以保留服务能力，UX 归 Value Types 的 Code Sets，不作为术语设置子功能 |

旧客户端明确将 `/api/source/glossary` 定位为源域规范化词表。本体层独立受管的 Terminology 可以复用其编辑和存储能力，仍需明确 Term ID／别名引用、项目草稿、共享版本及权限边界；不能把源域分类路径当作本体定义归属或授权。

后续按最小顺序接入：先补现有页面真实保存与字段／路由一致性，再复用公共 ChangeSet 完成草稿与审查，最后接共享词表版本固定和升级；Scope 与 Snapshot 应由工作空间自动携带，用户无需手填底层引用。

本次修改只修复原 HTML 入口并补回归检查，未改写 Vue 或 Go 业务逻辑。`go test ./foundry/glossary` 通过，原 HTML 工程 63 项断言通过；后端单元测试不代表已完成浏览器到服务的端到端验收。

## Groups 的前后端落地

统一 [Groups](object-type-groups-spec.md) 已接入三个正式 Vue 目录及设置管理页；使用真实 SQL Repository 和 HTTP，不依赖 HTML 示例存储。新增 Value Type 草稿创建与查询、跨类型成员、按组过滤与事务式成员调整，修复正式术语编辑的 PATCH 保存。旧 SourceGlossary category/taxonomy 继续服务采集兼容，不自动迁移为 Groups。Value Type 完整发布生命周期、workspace 成员授权及完整审计账本仍未由本次改造提供。
