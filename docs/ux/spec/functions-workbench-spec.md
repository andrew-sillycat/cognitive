# Functions：按契约管理的计算资产

更新：2026-10-20。

## 执行模式与边界

Function 有两种模式，语言与模式分开管理。

| 模式 | 契约边界 | 当前执行能力 |
|---|---|---|
| Calculation | 显式输入、显式输出；不读对象库、不写业务状态、不访问外部 API、不取隐式当前时间 | 标量 Value Types + 受限 Expression 可运行 |
| Ontology Query | 声明允许读取的对象、属性、关系及其本体版本；不写业务状态 | 可保存并校验契约，查询执行器尚未接入 |

`as_of`、随机种子等影响结果的值由调用者显式传入。纯计算的确定性不能代替 Action 写入的幂等与并发控制。查询模式目前没有可回放的数据快照，必须声明 `deterministic=false`；固定本体版本只固定类型结构，不固定实例数据。

Logic 组合计算结果形成判断；Action 承接受控业务状态变更；Harness 编排调用。注册实现不因一个 URL 自动成为纯函数。本期 Python 与 Registered 均只保存实现内容或引用，不运行代码、不调用远程服务。

## 页面与渐进式配置

入口：[Functions](../functions.html?ux_workbench=shared&ux_scope=domain&workspace_id=demo-supervision&ux_mode=change&ux_demo=1)。正式 Vue 路由为 `/cognitive/ontology/functions`。两处共用同一套控制器与 CSS。

目录列独立展示：名称/API 标识、I/O Signature、执行模式、实现方式、版本/修订、发布状态、Groups。Calculation 使用蓝色模式徽章，Ontology Query 使用紫色徽章。未绑定实现使用灰色状态，同时保留 Python / Registered 标签。搜索、模式、实现及统一 Groups 筛选可组合。

测试通过是一次测试结果，不能替代发布状态。当前仅保存 Draft；页面不虚构 Verified、Published 或引用数量。

详情保留三个标签页：

- **定义**：两张模式选择卡；基础信息；分组类型选择器；仅本体查询显示 Allowed Data Scope。
- **实现与测试**：左侧实现、右侧 Test Console；宽屏分栏，窄屏上下排列。
- **引用与版本**：左侧真实保存版本时间线；右侧选中版本的只读契约快照与依赖覆盖说明。切换历史预览不覆盖当前编辑内容。

读取范围采用可搜索的 Object Types 列表。选择类型后逐项勾选 Properties 与 Links，默认不自动授权所有字段。不允许直接把带有动态对象引用/读取声明的查询切成 Calculation，必须先清理不兼容契约。

目录返回的是宿主已装载模型的类型定义，不是实例权限列表；`factory:read` 只代表可以查看建模元数据。读取白名单是函数的上限声明，不授予数据访问权限。未来查询执行必须再与调用者权限求交集，并记录实际读路径。当前不声称已实现行/属性级数据授权或 Query Trace。

## 类型绑定与代码编辑

类型选择器分为：

| 类型分组 | 当前状态 |
|---|---|
| 标量 · Value Types | 可绑定已注册的 ID 与固定版本，基础类型由服务解析 |
| 结构化 · Struct Types | 当前没有注册表；不可选，不接受任意字符串冒充已注册类型 |
| Ontology References | 可保存 ObjectRef / ObjectSet / ObjectSnapshot 与 Object Type 绑定；执行待接入 |

Calculation 可以声明固定 ObjectSnapshot 参数，不接受动态 ObjectRef / ObjectSet。所有对象类型依赖固定到 `ontology_version`，只验证当前已装载版本；旧版本本体目录的存储与解析尚未接入。版本过期时拒绝保存/测试，不自动升级依赖。

Python 顶部签名为只读预览，从 API 标识及 I/O 契约生成。标准类型提示使用 `Annotated` 携带 Value Type ID/版本或本体对象类型信息。用户只编辑函数体，后台在保存新函数体时将入口规范为 Function ID。尚未生成可运行的本体 SDK。

兼容原有 Python `source`：历史完整实现内容保留在折叠区，不猜测性解析或覆盖；新函数体单独存放 `implementation.body`。Python Runner 未来必须根据契约重新生成入口，并验证/编译函数体，不能把 UI 的只读签名当作运行隔离。

切换实现方式若会清空已有内容，明确提示并允许取消；切换模式时保留既有实现内容。页面不用浏览器 eval，也不引入 IDE 或新运行时依赖。

## 测试体验

默认显示按 I/O 动态生成的参数表单：字符串、数值、布尔、日期和受控枚举。保留 JSON 编辑方式，两种方式共享同一份输入。日期不自动填当前时间。对象参数可先手工填写 Object ID / Snapshot ID；对象集可通过 JSON 填写句柄。实际实例搜索与句柄解析尚未连接，不伪造实体搜索结果。

测试使用真实 HTTP 接口。输入与输出都要经过已固定 Value Types 的运行期校验。填写预期时并排显示预期/实际结果与是否匹配；未填写预期只显示执行完成。

修改契约、代码、输入或预期使旧结果失效，清除旧的通过色与输出。失败不保留原来的成功展示；运行中内容发生改变不接受旧请求结果作为当前结果。测试不自动保存，保存也不自动发布。

查询模式提供 Query Trace 容器，但明确显示未连接。Python、对象参数和本体查询不支持当前标量表达式执行器，运行按钮禁用，直接调用测试 API 返回 501 或契约校验错误。精确 decimal 执行同样待接入。

## 版本保护与覆盖范围

保存是追加 SQL 修订。已过期修订返回 409，界面保留输入。新版本草稿建议递增次版本，保留原版本。当前 API 不创建 Published 状态；若发布/导入宿主提供已发布记录，编辑器禁用其契约与实现字段，修改操作引导创建新版本。后台同样禁止把已发布行改回 Draft 后覆盖。

历史面板显示每个版本的最新保存修订；不会把可编辑 Draft 的保存记录称为不可变 Release。Logic / Action / Harness 统一引用索引未接入，依赖面板明确说明覆盖缺口，不将空白解释为零调用者，不提供发布或停用操作。

## 后台与 API

`FunctionSpec` 增加 `mode`、`ontology_version`、`allowed_reads`。老数据缺少模式时按 Calculation 兼容。`FunctionPort` 增加 `kind`、`object_type_ref`，保留 Value Type 引用字段。`FunctionReadScope` 记录对象类型及属性/关系清单。

`foundry/functions` 复用现有 snapshot.Provider 校验本体版本、Object Type、属性及关联关系；声明不能通过任意名称绕过校验。SQL 表 `ontology_function_revision` 保存组织命名空间下 `(id, version, revision)` 历史。Scope 用于分区，不凭 URL 自动授予工作空间成员权限。

所有路径携带 `scope`；project/domain 另需 `workspace_id`：

| 方法与路径 | 行为 |
|---|---|
| `GET /api/cognitive/functions` | 列表，支持 keyword / mode / group |
| `GET /api/cognitive/functions/catalog` | 当前本体版本、Object Types、属性和 Links；披露不可用运行能力 |
| `GET /api/cognitive/functions/{id}?version=...` | 某版本最新修订 |
| `POST /api/cognitive/functions` | 创建版本草稿 |
| `PATCH /api/cognitive/functions/{id}` | 携带当前 revision 追加修订 |
| `POST /api/cognitive/functions/test` | 校验并运行显式草稿，不保存定义 |

纯计算测试只需读取权限，保存仍需写权限。组织隔离使用验证身份派生的 namespace；函数修改校验负责人/管理员。

受限表达式复用 `aip/logic.EvalExpression`；实际计算不读数据库。支持 regex / min / max / min_length / max_length / enum，未知约束拒绝。字符串结果、表达式长度和括号数量有上限；整数限制安全数值范围。IEEE 浮点表达式不冒充精确金额运算。

## 原型与实际运行

- HTML 显式 `ux_demo=1` 使用命名空间隔离的 localStorage，保存同时进入已有本地变更审查；合成目录只用于原型，示例对象类型元数据取自现有福田模型包，数据版本为 0.2.0。
- HTML 无 demo 参数与 Vue 使用真实 HTTP/SQL，不回退示例。静态 55268 无 API 时，运行测试报告未连接并保留输入。
- `cmd/cognitive` 装配 Functions 与当前本体快照。验证宿主使用临时 SQL 和真实 API，不更换用户静态服务器，不修改已有数据库。
- Python Runner、对象实例搜索、结构化类型注册、查询权限与读路径追踪、统一引用索引、发布/测试报告持久化及 CI 门禁仍需后续实现。

验证：Go 的 `TestFunctionWorkbenchTypedPersistentWorkflow` 与 `TestFunctionModesAndOntologyReadContracts`；[Functions 浏览器检查](../verify-functions.mjs) 覆盖真实表达式或静态降级、分模式契约、对象绑定、读取范围、只读签名、版本保护及移动布局。

## 对象能力反查与寻址

目录增加“关联对象”筛选，仅匹配 Ontology Query 的 `allowed_reads.object_type`；输入输出的对象引用不被视为读取。`object_type` 可预设筛选，`function_id` 与 `version` 可直达注册库版本。对象详情中的 Queries 标签使用同一匹配规则，列出声明的属性和关系。见[对象能力聚合](object-capabilities-workbench-spec.md)。
