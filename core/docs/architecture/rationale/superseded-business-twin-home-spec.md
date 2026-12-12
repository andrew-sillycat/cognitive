# T-003 — 认知中心首页与业务版图

**状态：** draft  
**负责人：** PLM → Web + Backend  
**来源：** `architecture/` + 2026-06-09 设计会话  
**Mock：** `mock.html`  
**Evidence：** `evidence.md`

## 1. 背景与目标

认知中心是 Dintal 面向业务对象、业务场景、元模型和知识来源的统一入口。T-003 负责定义认知中心首页与「业务版图」首屏体验，并明确它与 `T-001 Entity Workbench`、`T-002 File Asset Processing` 的边界。

本任务的目标是：

> 让用户进入认知中心后，可以先看到业务认知全局入口，再进入业务版图查看业务对象关系、业务场景过滤和数据源供给；点击业务对象可进入 T-001 Entity Workbench 查看单个对象的属性、关系、逻辑和来源详情。

T-003 的核心页面不是建模器，也不是流程编排器。它是认知中心的首页与业务版图入口：

- 顶层：业务场景过滤。
- 中层：业务本体 / 业务版图图谱。
- 底层：数据源指向本体。

中间业务版图是主视觉。图谱采用 Obsidian 式力导向布局：节点可临时拖拽重排、关系线实时跟随、滚轮可缩放、hover 高亮一跳邻居；不支持空白处拖动整体图。拖拽仅影响当前页面状态，不保存到后端或本地存储，刷新后恢复默认布局。

## 2. 认知中心信息架构

认知中心一级板块如下：

```text
/cognitive                      首页
/cognitive/business-map         业务版图
/cognitive/scenarios            业务场景
/cognitive/metamodel            元模型底座
/cognitive/lineage              知识溯源
/cognitive/map/entity/:entityType
                                T-001 Entity Workbench
/cognitive/map/entity/:entityType/sources/file/:assetId
                                T-002 File Asset Processing
```

### 2.1 首页

首页是认知中心的总览与入口，不承载复杂编辑能力。

首页应提供：

- 业务孪生健康总览。
- 关键业务对象覆盖情况。
- 最近缺口 / 待配置项。
- 数据源供给概览。
- 快捷进入：业务版图、业务场景、元模型底座、知识溯源。

首页不应成为所有功能堆叠的仪表盘。它只负责帮助用户理解当前认知建设状态，并进入对应板块。

### 2.2 业务版图

业务版图是业务人员查看业务对象关系的主页面，也是 T-003 的核心图谱页面。

业务版图应提供：

- 业务对象节点，例如 Customer、Order、Product、Contract。
- 业务对象之间的关系线，例如 `places`、`contains`、`owns`。
- 业务场景过滤。
- 数据源对本体节点的供给关系。
- 节点健康 / 缺口状态。
- 节点临时拖拽。
- 点击业务对象进入 T-001：

```text
/cognitive/map/entity/:entityType
```

业务版图关注：**业务现在长什么样，以及哪些数据正在供给这张图。**

### 2.3 业务场景

业务场景是按业务目标组织认知对象的板块。

示例场景：

- 销售增长。
- 订单履约。
- 售后服务。
- 财务对账。
- 风险预警。

每个业务场景可关联：

- EntityType。
- Relation。
- 数据源。
- 知识资产。
- 缺口项。

业务场景点击后，可进入业务版图的过滤态或高亮态。若当前没有场景 membership 合约，则业务版图只展示 `全部`，不得伪造场景归属。

业务场景关注：**某个业务目标需要哪些对象、关系、数据和知识。**

### 2.4 元模型底座

元模型底座是业务孪生结构定义的底层图谱。

元模型底座应展示：

- EntityType。
- RelationType。
- Property。
- Logic。
- Action。
- Event。
- 对象、属性、关系、逻辑、动作之间的结构关系。
- 哪些结构是平台内置。
- 哪些结构是企业配置。
- 哪些结构已经进入业务版图。
- 哪些结构尚未接入数据源。

点击 EntityType 时，也进入 T-001 Entity Workbench：

```text
/cognitive/map/entity/:entityType
```

元模型底座关注：**业务孪生的结构是如何定义出来的。**

### 2.5 知识溯源

知识溯源解释认知结果、属性值和结论的来源。

知识溯源应展示：

- 数据源列表。
- 文件 / 媒体 / 文档来源。
- DerivedArtifact。
- 属性来源。
- 证据链。
- 数据源 → 处理产物 → 本体属性。

文件 / 媒体来源可进入 T-002：

```text
/cognitive/map/entity/:entityType/sources/file/:assetId
```

知识溯源关注：**系统为什么知道这件事、来自哪里、可信度如何。**

### 2.6 T-001 与 T-002 的定位

`T-001 Entity Workbench` 不是认知中心一级导航。它是从以下位置进入的对象详情工作台：

- 业务版图中的业务对象节点。
- 元模型底座中的 EntityType 节点。
- 知识溯源中的属性 / 对象来源入口。

`T-002 File Asset Processing` 也不是认知中心首页的一部分。它是从知识溯源或数据源供给入口进入的文件 / 媒体处理能力。

## 3. T-003 范围

### 3.1 Scope In

T-003 包含：

- 认知中心一级导航结构：
  - 首页。
  - 业务版图。
  - 业务场景。
  - 元模型底座。
  - 知识溯源。
- 业务版图三层首屏：
  - 顶层：业务场景过滤。
  - 中层：业务本体图谱。
  - 底层：数据源指向本体。
- 业务场景 chips：
  - 默认 `全部`。
  - 场景 membership 有合约时，可过滤 / 高亮相关节点。
  - 无场景合约时，只展示 `全部`。
- 业务本体图谱：
  - 只展示 EntityType / 业务实体类型节点，不展示属性 / 属性值节点。
  - 有合约时展示关系线。
  - 节点可临时拖拽。
  - 拖拽刷新后恢复默认布局。
  - 支持滚轮缩放。
  - 支持 hover 高亮一跳邻居，非相关节点弱化。
  - 不支持空白处拖动整体图。
- 数据源供给：
  - 数据源节点指向本体节点。
  - 只展示真实可追踪的数据源。
  - 无数据源合约时展示 `数据源待接入`。
- 搜索业务对象 / 数据源。
- 只看有缺口。
- 本体节点点击进入 T-001 Entity Workbench。
- 缺口节点点击打开 Coverage Drawer。
- `mock.html` 保持生产页面可见样式，不出现设计说明语言。
- `mock.html` 保留 `data-contract`、`data-phase` 等机器可读标注。

### 3.2 Scope Out

T-003 不包含：

- 大块卡片式图谱节点。
- 3D 立体栈视觉。
- 将 Agent/App 作为 Phase 1 顶层。
- 伪造 Agent / App 节点。
- 伪造数据源节点。
- 伪造业务关系线。
- 保存拖拽后的布局。
- 后端 layout 保存接口。
- 图谱编辑器。
- 元模型拖拽编辑。
- DAG / Workflow Canvas。
- Agent 编排页。
- 应用市场。
- T-001 中的完整属性映射 UI。
- T-002 中的文件 / 媒体处理配置。

## 4. 页面结构

### 4.1 认知中心导航

```text
┌────────────────────────────────────────────────────────────────────┐
│ Dintal Cognitive Center                                             │
│ [首页] [业务版图] [业务场景] [元模型底座] [知识溯源]                 │
└────────────────────────────────────────────────────────────────────┘
```

当前 T-003 mock 的 active section 是 `业务版图`。

### 4.2 业务版图首屏

```text
┌──────────────────────────────────────────────────────────────────────────────┐
│ Dintal Business Twin                                                         │
│ 企业业务孪生首页：通过业务场景筛选业务本体图谱，并展示数据源供给关系。        │
│ 搜索业务对象 / 数据源...                       正常 12 · 有缺口 4 · 待配置 3 │
├──────────────────────────────────────────────────────────────────────────────┤
│ 认知中心导航                                                                  │
│ [首页] [业务版图] [业务场景] [元模型底座] [知识溯源]                          │
├──────────────────────────────────────────────────────────────────────────────┤
│ 业务场景                                                                      │
│ [全部] [销售增长] [订单履约] [售后服务] [财务对账] [只看有缺口]               │
├──────────────────────────────────────────────────────────────────────────────┤
│ 业务版图（上层：实体关系图；节点可拖拽，不能进入下层）                           │
│                                                                              │
│                    Customer ─── places ───▶ Order                            │
│                       │                     │                                │
│                       │ owns                │ contains                       │
│                       ▼                     ▼                                │
│                    Account              Product                              │
│                         ╲                 ▲                                  │
│                          ╲ related        │                                  │
│                           SalesOpportunity ─── Contract                       │
│                                                                              │
├──────────────────────────────────────────────────────────────────────────────┤
│ 数据源供给（下层：数据源节点；不能进入上层）                                  │
│ CRM API ───────────────▶ Customer                                             │
│ ERP Order Table ───────▶ Order                                                │
│ File Artifact ─────────▶ Product                                              │
│ 数据源待接入 ─ ─ ─ ─ ─▶ stock_status gap                                      │
└──────────────────────────────────────────────────────────────────────────────┘
```

## 5. 交互规则

### 5.1 业务场景过滤

**Given** 用户进入业务版图  
**And** 当前无业务场景 membership 合约  
**When** 页面加载完成  
**Then** 业务场景层只展示 `全部` 作为有效过滤项  
**And** 不伪造任何业务场景与本体节点的绑定关系

**Given** 用户进入业务版图  
**And** 后端或批准配置提供业务场景 membership  
**When** 用户点击某个业务场景  
**Then** 图谱高亮或过滤该场景相关的本体节点  
**And** 相关数据源供给线保持可见  
**And** 无关节点弱化或隐藏

### 5.2 业务本体图谱拖拽与缩放

**Given** 用户进入业务版图  
**And** 图谱中存在本体节点与数据源供给节点  
**When** 用户拖拽某个节点  
**Then** 该节点在当前页面中移动  
**And** 已知关系线 / 供给线随节点位置更新  
**And** 系统不写入后端  
**And** 系统不写入 localStorage

**Given** 用户拖拽过图谱节点  
**When** 用户刷新页面  
**Then** 节点恢复默认布局

**Given** 用户滚动鼠标滚轮  
**When** 鼠标位于图谱区域内  
**Then** 图谱以鼠标位置为中心缩放

**Given** 用户在图谱空白区域拖动  
**When** 鼠标移动  
**Then** 整体图不发生平移

### 5.2a 上下层硬约束

**Given** 图谱包含实体节点和数据源供给节点  
**When** 自动力导向布局运行或用户拖拽节点  
**Then** 实体节点必须保持在上层业务版图区  
**And** 实体节点不得越过中间分割线进入数据源供给层  
**And** 数据源节点必须保持在下层数据源供给区  
**And** 数据源节点不得越过中间分割线进入实体层

### 5.3 本体节点进入 T-001

**Given** 用户在业务版图中看到本体节点  
**When** 用户点击非缺口状态的本体节点  
**Then** 系统进入 T-001 Entity Workbench  
**And** 路由为：

```text
/cognitive/map/entity/:entityType
```

### 5.4 缺口节点打开 Coverage Drawer

**Given** 用户在业务版图中看到有缺口的本体节点  
**When** 用户点击该节点  
**Then** 页面打开 Coverage Drawer  
**And** Drawer 展示关系覆盖、属性覆盖、绑定 key 和进入 Entity Workbench 的按钮

### 5.5 数据源进入 T-002 或来源详情

**Given** 用户在数据源供给层看到数据源节点  
**When** 用户点击真实表 / API binding 节点  
**Then** 系统进入来源映射或 binding 详情入口

**Given** 用户在数据源供给层看到文件 / 媒体来源节点  
**When** 用户点击该节点  
**Then** 系统进入 T-002 File Asset Processing 入口  
**And** 路由建议为：

```text
/cognitive/map/entity/:entityType/sources/file/:assetId
```

**Given** 数据源没有真实合约  
**When** 页面展示数据源层  
**Then** 页面只展示 `数据源待接入`  
**And** 不提供假导航

## 6. 数据绑定

| 区域 | 字段 | 合约来源 | 阶段 | UI 规则 |
|---|---|---|---|---|
| 认知中心导航 | 一级板块 | 前端路由配置 | Phase 1 | 首页 / 业务版图 / 业务场景 / 元模型底座 / 知识溯源 |
| 业务场景 | 场景名称 | 场景合约或批准配置 | Phase 1 / gap | 默认 `全部`；无合约时只展示 `全部` |
| 业务场景 | 场景节点关系 | `scenario.entity_types[]` 或批准映射 | 仅合约供给时 | 不伪造 membership |
| 业务版图 | 节点 code | `GET /api/cognitive/home-twin · nodes[].id` | Phase 1 | 节点 code / tooltip |
| 业务版图 | 节点 label | `nodes[].label` | Phase 1 | 节点主文案 |
| 业务版图 | domain | `nodes[].domain` | Phase 1 | 弱元信息 |
| 业务版图 | instance count | `nodes[].instance_count` | Phase 1 | `0` 是结构已定义，不是错误 |
| 业务版图 | property count | `nodes[].property_count` | Phase 1 | tooltip / 摘要 |
| 业务版图 | relation count | `nodes[].relation_count` | Phase 1 | tooltip / 摘要 |
| 业务版图 | health / quality | `nodes[].quality` 或 coverage fallback | Phase 1 / gap | 转成业务文案 |
| 业务版图 | 关系线 | `home-twin.edges[]` 或明确 relation contract | 仅合约供给时 | 无 `edges[]` 不画线 |
| 业务版图 | 关系 label | `edges[].label` / `edges[].type` | 仅合约供给时 | 展示业务词，如 places / contains / owns |
| 业务版图 | 拖拽位置 | 前端内存状态 | Phase 1 | 临时状态，不保存；实体约束在上层，数据源约束在下层 |
| 业务版图 | 缩放状态 | 前端内存状态 | Phase 1 | 滚轮缩放临时状态，不保存；不支持空白处平移 |
| Coverage Drawer | 健康状态 | `GET /api/cognitive/entity-types/{entityType}/source-coverage · health.status` | Phase 1 | Drawer 主状态 |
| Coverage Drawer | 属性覆盖 | `source-coverage · properties[]` | Phase 1 | 展示属性来源与缺口 |
| 数据源供给 | 真实来源节点 | `GET /api/cognitive/model/{entity_type}/bindings · bindings[]` join by key | 有合约时 | 只展示可追踪来源 |
| 数据源供给 | 数据源 → 本体线 | binding / source coverage trace | 有合约时 | 只画真实供给线 |
| 数据源供给 | 文件 / 媒体入口 | T-002 FileAsset / DerivedArtifact 合约 | Phase 1 / T-002 | 有 assetId 时可进入 T-002 |
| 数据源供给 | 空来源 | — | 缺失 | 展示 `数据源待接入` |

## 7. 状态矩阵

| 区域 | 默认 | Loading | Empty | Error | Partial |
|---|---|---|---|---|---|
| 认知中心首页 | 总览 + 入口 | 骨架屏 | 暂无认知数据 | 加载失败 + 重试 | 显示已知数据与缺口 |
| 业务版图 | 场景 + 图谱 + 数据源 | 图谱骨架 | 尚未生成业务孪生 | 业务孪生加载失败 | 缺关系 / 缺来源时显示诚实缺口 |
| 业务场景 | `全部` | 禁用 | `全部` | 保持 `全部` | 有合约时展示真实场景 |
| 本体节点 | 小节点 + 健康状态 | 节点骨架 | 不渲染 | 弱错误标记 | `instance_count=0` 为结构已定义 |
| 关系线 | label + health | 线骨架 | 不渲染 | 弱错误标记 | 无 `edges[]` 时显示图谱缺口 |
| 拖拽 / 缩放 | 节点可临时拖拽，滚轮可缩放 | 禁用 | 禁用 | 禁用 | 关系线/供给线随节点更新；不支持整体平移 |
| Coverage Drawer | 覆盖摘要 | Drawer 骨架 | 暂无覆盖信息 | 覆盖加载失败 | 展示已知属性，未知 join 标缺口 |
| 数据源供给 | 真实来源 | 来源骨架 | 数据源待接入 | 来源加载失败 | 已知来源渲染，未知来源汇总 |

## 8. Mock 规范

`mock.html` 是正式页面视觉参考，不是注释文档。

可见页面必须遵守：

- 只能出现正式产品文案。
- 不出现 `设计说明`、`mock only`、`正式代码不要渲染`、`implementation note` 等设计 / 实现注解。
- 不出现面向开发者的解释性句子。
- 如需保留实现提示，只能放 HTML 注释、隐藏 metadata 或 `data-*` 标注中。
- `data-contract`、`data-phase` 可保留，供实现和验收识别。
- 生成 Vue / 产品代码时，必须忽略任何 `data-mock-only="true"`、`data-implementation="omit"`、`.design-note` 内容。

## 9. 红线

- 首页是认知中心入口，不是建模编辑器。
- 业务版图是业务对象网络，不是大卡片 dashboard。
- 顶层是业务场景过滤，不是 Agent/App 消费层。
- 中间业务本体图谱是主视觉。
- 业务孪生首页只展示实体节点和数据源供给节点，不展示属性 / 属性值节点。
- 实体节点必须停留在上层业务版图区，不得拖入数据源供给层。
- 数据源节点必须停留在下层数据源供给区，不得拖入实体层。
- 节点默认小而清晰，不使用大方块卡片。
- 节点拖拽只临时生效，不保存到后端或 localStorage。
- 没有 `home-twin.edges[]` 或明确 relation contract 时，不画关系线。
- 没有真实 binding/source 数据时，不展示具体数据源名称。
- 没有 Agent/App 合约时，不展示具体 Agent/App 名称。
- `instance_count=0` 不是错误。
- State 不能成为一级根维度。
- T-001 是对象详情工作台，不是认知中心一级导航。
- T-002 是文件 / 媒体处理能力，不是认知中心首页的一部分。
- 不添加 DAG / Workflow Canvas / 元模型拖拽编辑能力。

## 10. Web 任务

- 创建或校验认知中心一级导航。
- 创建或校验业务版图路由：`/cognitive/business-map`。
- 首页路由 `/cognitive` 提供认知中心总览和板块入口。
- 业务版图实现三层结构：业务场景、业务本体图谱、数据源供给。
- 中间业务本体图谱为主视觉。
- 图谱采用 Obsidian 式力导向交互：节点拖拽、关系线实时跟随、滚轮缩放、hover 高亮邻居。
- 禁止空白处拖动整体图。
- 实体节点约束在上层；数据源节点约束在下层。
- 本体节点绑定 `home-twin.nodes[]`。
- 关系线只绑定 `home-twin.edges[]` 或批准的 relation contract。
- 无 `edges[]` 时展示 `业务关系图谱待补全`，不画假线。
- 实现节点临时拖拽，不做持久化。
- 实现场景 chips，默认 `全部`。
- 无场景 membership 合约时，不伪造场景归属。
- 实现搜索和只看缺口。
- 本体节点进入 T-001 Entity Workbench。
- 缺口节点打开 Coverage Drawer。
- 数据源节点和供给线只来自真实 binding/source trace。
- 文件 / 媒体来源有 assetId 时可进入 T-002。
- 实现 mock 可见页面的正式产品样式，不渲染设计说明。
- 将实现、验证命令、剩余 gap 写入 `evidence.md`。

## 11. Backend 任务

- 确认 `/api/cognitive/home-twin` 返回 `nodes[]` 所需字段。
- 确认 `/api/cognitive/home-twin` 是否返回 `edges[]`。
- 如有 `edges[]`，确认 source、target、label/type、health 字段。
- 确认是否存在业务场景合约；若无，Web 仅展示 `全部`。
- 确认 source coverage 可驱动 Coverage Drawer。
- 确认 binding/source join 可生成真实数据源节点和供给线。
- 确认文件 / 媒体来源是否能通过稳定 assetId 进入 T-002。
- Phase 1 不需要 layout 持久化接口。
- 不新增会诱导伪造 UI 的字段。

## 12. 验收标准

### 场景 1：首页展示认知中心入口

**Given** 用户进入 `/cognitive`  
**When** 页面加载完成  
**Then** 用户可以看到认知中心首页  
**And** 用户可以进入首页、业务版图、业务场景、元模型底座、知识溯源五个一级板块

### 场景 2：业务版图默认展示全部业务对象

**Given** 用户进入 `/cognitive/business-map`  
**When** 页面加载完成  
**Then** 业务场景层默认选中 `全部`  
**And** 中间展示业务本体图谱  
**And** 底层展示数据源供给区域

### 场景 3：点击业务对象进入 T-001

**Given** 业务版图中存在本体节点 `Order`  
**When** 用户点击 `Order` 节点  
**Then** 系统进入 Entity Workbench  
**And** 路由为 `/cognitive/map/entity/Order`

### 场景 4：无关系合约时不画假线

**Given** `/api/cognitive/home-twin` 未返回 `edges[]`  
**When** 业务版图渲染  
**Then** 页面不绘制业务关系线  
**And** 页面显示 `业务关系图谱待补全`

### 场景 5：节点拖拽不保存

**Given** 用户在业务版图中拖拽过本体节点  
**When** 用户刷新页面  
**Then** 节点恢复默认布局  
**And** 系统没有写后端  
**And** 系统没有写 localStorage

### 场景 6：无数据源合约时不展示假来源

**Given** 当前没有可追踪 binding/source 数据  
**When** 数据源供给层渲染  
**Then** 页面显示 `数据源待接入`  
**And** 页面不展示 CRM、ERP、PDF 等具体来源名称

### 场景 7：mock 可见页面不包含设计说明

**Given** 设计人员打开 `mock.html`  
**When** 查看页面可见内容  
**Then** 页面呈现正式产品样式  
**And** 可见区域不出现 `设计说明`、`mock only`、`正式代码不要渲染` 等说明性文字

### 场景 8：图谱上下层拖拽约束

**Given** 业务版图中存在实体节点和数据源节点  
**When** 用户拖拽实体节点  
**Then** 实体节点不能越过中间线进入数据源供给层

**Given** 业务版图中存在数据源节点  
**When** 用户拖拽数据源节点  
**Then** 数据源节点不能越过中间线进入实体层

### 场景 9：业务孪生图谱交互

**Given** 用户进入业务孪生首页  
**When** 用户拖拽图谱节点  
**Then** 节点位置临时变化且关系线实时跟随

**Given** 用户滚动鼠标滚轮  
**When** 鼠标位于图谱区域  
**Then** 图谱缩放

**Given** 用户在图谱空白处拖动  
**Then** 整体图不发生平移
