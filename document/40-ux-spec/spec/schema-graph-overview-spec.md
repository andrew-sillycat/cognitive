# 企业本体总览：Schema Graph 导航

2026-10-19。总览以可交互类型图为核心，中央约占工作区 70%—80%，右侧收纳最近访问、星标和定义概要。实例在深层浏览入口，不作为总览数据源。

## 图形与交互

用户确认使用圆点和力导向布局，取消方块节点。Object Types 显示为圆点，名称在节点外；Link Types 为有方向的连线。节点拖动时固定在指针，周围节点受弹簧引力、斥力和中心力重新平衡；松手后阻尼收敛。空白拖拽用于平移，滚轮／按钮缩放，适应画布恢复视角。减少动态效果时缩短收敛过程。

悬停高亮直接邻居和关系，其他内容降低透明度。点击圆点打开右侧定义概要：ID、名称、说明、属性数、关系数、同一 Groups 下的归属、属性类型和编辑入口。点击连线查看端点、基数和关系目录。支持键盘 Enter 选择节点及关系。

分组概览使用同一份 [Groups](object-type-groups-spec.md)，按当前节点成员计数；展开后显示原定义，不复制同一多归属对象。组间不生成虚构的业务 Link。类型超过 60 时默认分组概览；每次最多渲染 150 个对象并显示截断数量，鼓励搜索和按组聚焦。

## 来源与真实边界

正式后端 `GET /api/cognitive/ontology/schema-graph` 从当前 Snapshot 投影 Object Types、Properties 和 Link Types，不访问 OAG 或实例服务。缺少快照返回 503。权限沿用 ontology/factory read，分组使用可信租户／组织和 scope/workspace 的注册空间。

响应包含 version、nodes、edges、groups、unresolved_links。未知关系端点计入 unresolved_links，不制造节点。Schema Graph 是类型拓扑，不代表已经实现数据字段血缘。当前 Snapshot 的选择仍沿用宿主模型；传入 workspace_id 隔离 Groups，不自动加载该项目的独立 Schema 快照。

当前 PropertyDef 尚未声明 Value Type 绑定，面板如实展示 Property Types，并提示尚未声明 Value Type 绑定。当前实现不以 string、date 等基础类型冒充值类型。

原 HTML 的图谱只在明确 ux_demo=1 且无真实快照引用时加载。示例的 25 个对象和 24 条关系抽取自仓库 `document/50-model-packs/futian-oa-drafting-v0.2/ontology`，只含类型，不含业务实例。此来源与原 Task 编辑 fixture 不同，因此编辑链接携带精确类型引用与示例版本；未接真实 Repository 的 HTML 编辑器继续显示原有上下文门禁，不替换成另一个 Task 示例。

## 代码与复用

- [正式图形组件](../../../web/public/ontology-schema-graph.js)：原生 SVG 与 Pointer Events，无新增图形依赖。
- [正式 Vue 接口挂载](../../../web/src/fde/components/SchemaGraphPanel.vue) 与 [总览页](../../../web/src/fde/views/OntologyDefinitionLibraryView.vue)。
- [后端投影](../../../platform/transport/handlers_schema_graph.go) 与 [后端测试](../../../platform/transport/handlers_schema_graph_test.go)。
- [原 HTML 总览](../ontology-definition-library.html)、[示例来源](../schema-graph-fixture.js)、[入口装配](../ontology-schema-overview.js)。
- [HTML 分发组件](../ontology-schema-graph.js) 为正式组件的精确副本，交互检查比较两者字节，避免视觉和拖拽行为分叉。

原 HTML 右栏继续复用已有访问与星标记录；正式 Vue 图谱的访问／星标保存在浏览器，按 scope/workspace 隔离，不声称服务端同步。图谱拖动只调整本地画布坐标，不修改本体或触发 ChangeSet。

运行 `node document/40-ux-spec/verify-schema-graph.mjs` 检查圆点、拖动与重力响应、点击联动、分组、搜索、缩放、键盘、窄屏及真实引用门禁。
