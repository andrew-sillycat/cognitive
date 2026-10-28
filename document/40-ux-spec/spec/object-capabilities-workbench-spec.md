# Object Type：对象能力聚合工作台

更新：2026-10-20。原 HTML 与正式 Vue 共用 `object-capabilities.js` 和 CSS；接口为真实 Go 读投影。

## 四个主标签

| 标签 | 内容 | 维护入口 |
|---|---|---|
| Schema · 属性与关系 | 原有边界、身份、Properties、联邦绑定、视图、投影、发布检查；增加 Link Types | 保留原对象编辑器 |
| Action Types · 行动与状态流转 | 反查改变当前对象的 Action，显示匹配依据和显式状态转换 | Action Types 目录；此处只查看定义 |
| Functions · 本体查询 | Ontology Query 的 `allowed_reads.object_type` 精确匹配当前对象；列出属性、关系与固定本体版本 | Functions 对应版本 |
| Logic · 业务规则 | 适用对象、结构化读写引用、治理 Action 及 Action 绑定的规则 | Logic 目录 |

纯计算接收 `ObjectSnapshot<T>`、查询返回 `ObjectRef<T>`，都不自动证明它读取了 T；Calculation 不加入该对象的 Functions 查询视图。Action 读取 T 也不自动证明它改变 T。所有匹配使用对象标识，而非中文名、前缀或描述文本。

Schema 保留原有编辑功能。真实原 HTML 页面可以通过 `entity_type_ref=object://SupervisionTask` 从接口读取当前 Schema；该路径展示只读属性与关系，编辑仍使用已有正式 Vue 工作台。无法加载时保持未连接状态，不回退到 Task 样例。

## 后端契约

`GET /api/cognitive/entity-types/{objectType}/capabilities?scope=project&workspace_id=...`

返回 `object_type`、`ontology_version`、`schema`、`states`、`relations`、`actions`、`queries`、`logics` 与 `coverage`。资产包含 ID、版本、状态、来源和匹配依据。查询额外包含声明读取的属性、关系及固定本体版本；一个 ID 的不同版本、快照定义与注册库定义保留各自来源。

- Action 匹配：`target_entity`、`skill_ref.writes`、`effects.target`、完整的 `state_transitions`。字段引用按 `Object` 或 `Object.property` 匹配。
- Logic 匹配：`applies_to`、`reads`、兼容历史模型的 `writes`、`governs` 和反向 `Action.applied_logics`。发现历史 `writes` 不代表授予 Logic 新的写权限。
- Query 匹配：当前本体快照的 Functions，以及组织身份与 Scope 隔离的 Function SQL 注册库。旧自由文本 `reads` 不被猜测成结构化读取契约。
- `factory:read` 权限与已有组织验证适用；未知对象返回 404，非法 Scope 返回 400。注册库不可用时明确 `function_registry_available=false`。
- 可传 `ontology_version`；与当前快照不同返回 409，当前不支持历史本体版本的能力查询。Function 绑定的版本独立显示，不能当作已适配当前对象契约。
- `coverage.complete=false`：范围为当前已装载本体快照与当前 Scope 注册库，不包含代码内隐式调用、外部系统、完整传递依赖或实际运行访问记录。

此接口聚合定义，不查询实例、不执行计算或行动、不修改权限。不能据此断言“只有这些资产能访问对象”。

## 显式状态转换

`ActionDef` 新增可选声明：

```yaml
state_transitions:
  - object_type: Task
    property: status
    from: open
    to: closed
```

状态转换仅用于建模展示与关联发现，不自动生成执行代码，不替代运行时前置条件、Effects 或授权。未声明完整转换时显示缺口，不通过任意表达式推断生命周期；同一对象的不同状态字段分别标识，不合并成一套隐含状态机。

## 双向寻址

Functions 目录增加“关联对象”筛选，HTML 与 Vue 使用同样的 `allowed_reads` 精确匹配；后端 `GET /api/cognitive/functions?object_type=Task` 同样支持。目录还保留模式、实现与 Group 筛选。

`function_id` 与 `version` 可以直达注册库中的具体版本；不存在时显示错误。对象工作台跳转保留 Scope、workspace 与变更模式。Action 目录支持 `object_type` 精确筛选，后端在分页前过滤。

原 HTML 的 Task 样例沿用原 Action 目录两条显式转换与关系目录两条 Link 声明，明确标识“交互样例”；不伪造查询资产。新增 Action 草稿记录 workspace ID。历史未绑定 workspace 的草稿保留在存储中，不擅自归属到某个项目，也不计入能力反查。

## 验证

后端测试覆盖：精确关联、读取与变更区分、Action 与 Logic 间接绑定、不同工作空间隔离、权限、版本冲突与缺少注册库。浏览器脚本 `verify-object-capabilities.mjs` 覆盖四标签、Schema 原功能、状态声明、目录过滤、具体版本跳转、响应式与真实 API Schema。Functions 原验证继续运行。
