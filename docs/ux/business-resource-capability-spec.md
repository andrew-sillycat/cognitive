# 业务资源跨层能力规格

> 2026-10-17 取舍：保留资源契约、真实探测与按资源组织详情；产品入口以 V3 为准。旧 capability_refs 与 CapabilityDef 仅作兼容调查，不扩张为新元模型。 [当前基线](PRODUCT-UX-MAP-V3.md)。

> 状态：active  
> 适用工程：`cognitive-app`、`cognitive-backend`、`cognitive-ontology`、`cognitive-solutions`  
> 关联生命周期：[business-resource-lifecycle-spec.md](business-resource-lifecycle-spec.md)

## 1. 目标

业务资源能力提供一个真实、可追溯的资源目录，统一观察和引用以下五类资源：

- `data`：数据库、API 数据源、消息队列、文件目录和上传数据；
- `api`：由服务或解决方案声明的 HTTP/API 契约；
- `mcp`：已装配的 MCP Server；
- `tool`：已装配的 MCP Tool 或 Pipeline Operator；
- `skill`：已加载的 SkillPack。

前台不得自行拼接资源数量或样例状态。目录数据只能来自数据源注册表、本体声明和当前运行时注册表，并在响应中保留来源。

## 2. 对象边界

`BusinessResource` 是可被连接、授权、运行和供给的技术/内容资源声明，不是业务实体类型。

```text
BusinessResourceDef                    EntityTypeDef
  stable resource_ref                   stable business identity
  version                               features / relations
  owner / access                        logic / affordances
  lifecycle stage                       instance semantics
  connector or implementation ref
```

- 数据源中的表、端点、Topic 和文件模式是 `ResourceItem`，不是新的 `BusinessResource`；
- `BusinessResourceDef` 不进入业务事实图，不代替 `EntityTypeDef`；
- `StorageBindingDef` 负责实体特征到存储的路由，`BusinessResourceDef` 负责资源目录和供给治理，二者可以通过逻辑引用关联但不得互相替代；
- 本体只保存部署中立引用，不保存 endpoint、host、token、密码或凭据。
- `cognitive-solutions` 中 `solution.yaml` 的 `skills/mcps/tools` 组件引用在装载时投影为 `BusinessResourceDef`；它们是声明态资源，只有运行时注册表匹配同一 `resource_ref` 后才可显示为 `ready`。

## 3. 本体契约

`OntologyModel.business_resources[]` 的最小契约：

| 字段 | 必填 | 说明 |
|---|---:|---|
| `id` | 是 | 模型内稳定且唯一的声明 ID |
| `name` | 是 | 人可读名称 |
| `type` | 是 | `data/api/mcp/tool/skill` |
| `resource_ref` | 是 | 稳定逻辑引用，例如 `skill://name@version` |
| `version` | 是 | 被声明资源的不可变版本 |
| `status` | 是 | `draft/active/deprecated/blocked` |
| `lifecycle_stage` | 是 | `register/acquire/parse/organize/classify/supply` |
| `owner_ref` | 是 | 责任主体的逻辑引用 |
| `access` | 是 | `public/internal/restricted` 及允许角色 |
| `connector_ref` | 否 | 数据连接器逻辑名，不得是 endpoint |
| `implementation_ref` | 否 | API/MCP/Tool/Skill 的运行时逻辑引用 |
| `capability_refs` | 否 | 已声明 `CapabilityDef.id` 引用 |
| `metadata` | 否 | 非敏感、部署中立的受控补充信息 |

装载校验必须拒绝重复 ID、重复 `resource_ref`、非法枚举、未闭合的能力引用，以及出现在引用/元数据中的 endpoint 或凭据字段。

## 4. 后台聚合契约

### 4.1 统一目录

```http
GET /api/cognitive/resources?type=data|api|mcp|tool|skill&status=ready&q=keyword
GET /api/cognitive/resources/summary
```

聚合优先级：

```text
Data Source Registry ─┐
Ontology declarations ├─ merge by resource_ref ─ ResourceCatalogItem[]
Runtime registries ───┘
```

- 同一 `resource_ref` 可以同时带 `data_registry`、`ontology`、`runtime` 来源；
- 运行时状态只由真实装配结果产生；
- 只有声明但没有运行时实现的资源显示 `unavailable`，不得显示为可使用；
- 数据源对象数、字段数和映射数来自持久化数据源注册表；
- 未提供 owner、版本或访问策略时返回空值/`unversioned` 语义，不补造默认责任人。

### 4.2 采集调度

采集调度必须持久化，并通过真实 `DataSupplyStore` 补全数据源名称、类型、连接摘要和对象清单。

```http
GET  /api/source/datasources/{id}/objects
GET  /api/harvest/schedules
POST /api/harvest/schedules
POST /api/harvest/schedules/{id}
POST /api/harvest/schedules/{id}/trigger
POST /api/harvest/schedules/{id}/toggle
```

前台范围选择器只能使用 `/objects` 返回的表、端点、Topic 或文件模式，不能用 host/type 生成占位项。

### 4.3 分类画像运行

分类总览是运行快照，不是实时拼出的演示数字。

```http
GET  /api/cognitive/projections/metadata-governance/overview/classify-report
POST /api/cognitive/projections/metadata-governance/overview/classification-runs
POST /api/cognitive/projections/metadata-governance/overview/decisions
```

数据库对象使用确定性的 `ByRule`：输入只包含真实对象名、别名、字段名和已发布本体映射；分类规则由当前本体的认知域、实体别名与来源映射派生。响应保存算法、规则/模型版本、命中证据和置信度。

文件资源在没有真实正文画像和 embedding 时只能产生 `content_required`，不得生成分类、摘要或置信度。待接入文件画像后才能使用 `ByEmbedding`。

运行与人工决策都必须持久化。日报只展示最近一次完成运行：

- 没有运行：`ready=false`，统计值不展示为推荐结果；
- 有运行：统计从运行卡片与决策记录计算；
- `confidence >= 0.9`：可标记为自动推荐；
- `0.5 <= confidence < 0.9`：待人裁；
- 无证据或 `< 0.5`：未知/待补材料；
- 确认、驳回和改分类均保留 run、item、actor、理由与时间。

## 5. 前台 UX

左侧功能栏只拥有“资源、运行”两个能力入口。用户按资源名词进入，资源类型作为列表筛选；连接、扫描、调度、画像、质量和血缘作为具体资源的详情能力，不再与资源入口平级。

### 导航与详情原则

- **资源**是添加、搜索、筛选和引用资源的唯一入口，类型筛选固定为全部、数据源、API、MCP、工具、Skill；
- 主操作统一为“添加资源”，再选择数据库、Excel/文件、API、MCP、工具或 Skill；
- **运行**是跨资源运营视图，只观察全部任务、运行中、失败和调度计划，不创建资源；
- 数据源详情按“概览、连接、数据对象、同步与调度、元数据画像、质量与血缘、权限与使用”组织；
- API、MCP、工具和 Skill 只显示“概览、实现契约、权限与使用”等适用页签，不展示空的数据源专属页签；
- 旧“数据源接入、采集调度、元数据与画像、质量与血缘”URL 可以保留为详情深链或兼容地址，但不得继续出现在二级导航。

### 资源

- 一个表格统一展示五类资源，分段控件只做类型筛选；
- 顶部明确显示数据源、本体和运行时三个真实来源是否已接入；
- 数据资源可下钻对象和权限；API/MCP/Tool/Skill 展示版本、实现引用、能力和访问边界；
- 未登记的类型显示空目录及登记入口语义，不显示“功能暂不可用”。

### 资源详情

- 每个资源详情承载该资源可执行的全部管理动作，用户不需要先判断自己处于接入、消费还是治理阶段；
- 数据源的连接和凭据只显示托管引用，不暴露敏感值；
- 数据对象必须来自真实扫描接口，画像、质量、血缘和使用关系没有服务返回时显示明确契约边界，不补造数据；
- 从详情进入运行或治理页面时必须携带稳定的资源引用，返回后仍能恢复当前资源上下文。

### 采集调度

- 新建调度必须先选择真实数据源；
- 范围列表由后台对象接口加载，加载失败与对象为空是不同状态；
- 触发失败显示具体作业错误；
- 重启服务后调度仍可查询。

全局调度列表归属“运行”；单个资源的调度配置归属该数据源详情的“同步与调度”。两者可以复用同一后台契约，但不得形成两个添加数据源入口。

### 元数据与画像

- 首次进入先展示“尚未生成分类运行”和可处理资源概况；
- 用户可发起一次真实分类画像运行；
- 日报卡片展示来源对象、建议分类、方法、证据、置信度与状态；
- `content_required` 明确说明缺少正文画像；
- 人工确认/驳回后立即读取持久化决策并更新统计。

## 6. 验收条件

1. `OntologyModel` 能解析、校验、克隆并自省 `business_resources`，非法敏感配置会被拒绝。
2. 统一目录接口同时返回真实数据源、已加载 Skill、已注册 Tool/MCP 和本体声明，并能按类型筛选。
3. 目录前台不再硬编码 API/MCP/Tool/Skill 的 Gap 页面或数量。
4. 调度的数据源信息和对象范围来自 `DataSupplyStore`，调度记录在进程重启后保留。
5. 分类运行使用真实数据源对象与当前本体生成快照；没有文件内容时不产生文件分类。
6. 分类运行和人工决策可在重启后读取；没有运行时显示诚实空态。
7. Solution 的 Skill/MCP/Tool 组件引用可进入 Ontology 资源目录，且不会携带 endpoint 或凭据。
8. 前后台类型检查、单元测试和生产构建通过；桌面与 390px 移动视口无横向页面溢出。
