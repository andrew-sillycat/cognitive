# Value Types 与本体界面命名

> 在原 HTML 工程内改造。本文记录界面约定及当前原型能力，不声明已接通 Repository、校验引擎、审批或发布服务。

## 元模型命名

目录使用复数，单项详情与创建使用单数。业务名称、描述、操作提示仍可用中文。英文命名用于类型身份，不要求翻译业务词表。

| 原界面 | 目录命名 | 单项定义 |
|---|---|---|
| 术语管理 | Terminology | Term |
| 数据标准 | Value Types | Value Type |
| 对象定义 | Object Types | Object Type |
| 关系定义 | Link Types | Link Type |
| 逻辑定义 | Logic | Logic |
| 函数 | Functions | Function |
| 行动定义 | Action Types | Action Type |
| 统一资产分组 | Groups | Group |
| 对象内属性 | Properties | Property |

Logic 保留本平台独立规则与判断的语义；不因命名统一而合并进 Function。Functions 已接入目录、契约与实现测试工作台，见 [Functions 规格](functions-workbench-spec.md)。Struct Type、Interface 等未有编辑器的类型，本轮不增加可点击的虚假功能。

Value Type 表达单值的语义包装：业务含义引用 Terminology，技术表示使用 Base Type，校验规范使用 Constraints；多个 Object Types 的 Properties 可引用同一固定版本。Struct Type 表达复合字段结构，后续单独设计，不作为 Value Types 的分类。此处是自研产品的设计约定，不意味着完整复制某个厂商的元模型或运行行为。

## 页面与寻址

原页面 [business-map-data-standard.html](../business-map-data-standard.html?fixture=data-standard-registry-demo&ux_workbench=project&ux_scope=project&ux_demo=1) 保持地址兼容，展示标题为 Value Types。

采用「全局导航 + 可收起业务域／主题目录 + 白色表格」。桌面目录 200px，超宽屏 220px，中等屏 180px；手机首次访问默认收起，可手动展开。用户收起偏好保留。Object Types 继续全宽两段式和顶部扁平 Groups 筛选，不引入此分类树。

业务域／主题只是浏览元数据，不继承权限，不决定维护组织，也不改变项目／领域／企业的发布范围。Code Set、Range、Regex 等是值域约束，不能用作业务域分类树。

表格展示 Value Type / API Name、ID / Version、Base Type、Constraints、Terminology、状态及收藏。Base Type 和 Length、Scale 等参数分开展示；历史 enum 记录以 string + Code Set 呈现。原始 DS 编号和已有存储记录保持兼容。

搜索包含名称、API Name、编号、关联术语及同义词；分类、约束类型和状态组合过滤，分页与筛选写入 URL。详情和返回列表保留上下文。目录搜索只过滤可见分类，不偷偷改变数据筛选。

## 详情、草稿与共享

详情保留 Base Type、Constraints、业务规则、来源、安全级别、Terminology、同义词和 Property Bindings。Code Set 展示码值与含义；范围、正则按原定义显示。资产收藏进入同范围首页，并返回具体 `code@version`。

创建表单填写显示名、API Name、术语、主题、Base Type、可选 Max Length / Decimal Scale、约束及来源。编号唯一，正则语法、长度和小数位参数按支持范围检查，码表只能选择已登记条目。范围输入保存为声明，本原型不解析表达式或执行运行时校验；不显示虚假的检查通过。

保存进入共用 ChangeSet，类型为 `ValueType`；读取时兼容已有 `DataStandard`。历史无范围本地草稿仅在项目上下文读取，原记录保留；共享领域和企业分别使用自己的草稿空间。已有已批准定义只读，使用顶部「提出变更」进入独立草稿。当前仅支持新增和编辑本地草稿，批准定义的结构修改与服务端版本差异继续按治理规格接入。

本页不修改属性绑定，也不自动升级其他项目引用。浏览器本地提交仅记录审查状态；正式批准、发布、权限和并发合并依赖后端实现。

## 验证

运行 `node document/40-ux-spec/verify-value-types.mjs` 验证英文入口、目录折叠与组合筛选、详情、码表、收藏回访、约束表单、草稿恢复、审查及范围隔离；设置 `UX_BASE_URL` 可验证本地 HTTP 预览。原始页面检查和 Object Type Groups 检查同时保留。

统一分类采用 [跨类型 Groups](object-type-groups-spec.md)：Terminology、Value Types、Object Types 共用同一注册空间和维护入口，不再分别维护业务分类树。
