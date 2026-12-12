---
title: 03 能力与嵌入页
status: Draft
version: v0.1
designed_at: 2026-10-16
last_updated: 2026-10-16
approved_at: null
upstream:
  - README.md
  - 01-shell-and-ia.md
---

# 03 能力与嵌入页

对话之外，平台被使用的方式只有两种：在对话中**调用能力**，在侧板中**打开嵌入页**。A 部分规定能力，B 部分规定嵌入页。

---

## A. 能力

### A1. 能力调用在对话中的样子

每次调用都在对话中显示为一行，可以展开查看参数和完整结果：

```text
⚙ 查询子图      读   proc-2.3.0 · 采购合同 及其 2 跳        → 14 个对象、3 条规则      [展开]
⚙ 运行校验      算   草稿 r7                                → 2 项阻断                 [查看]
⚙ 运行推演      推演 检查点 proc-2.3.0 @ 2026-06-30 · 1 条假设 → 差异 37 项            [查看]
◇ 提交          过门 草稿 r7                                → 已生成「提交」卡
⊘ 发送审批通知  外部写 模拟中已拦截                          → 记录为"会发生"
✕ 读取供应商明细 读   无权限：缺少 supplier.read                                     [申请]
```

| 符号 | 类别 | 作用 | 产生什么 |
|---|---|---|---|
| ⚙ | 读 | 读取已发布定义、获授权事实、溯源 | 结果摘要；长结果在嵌入页打开 |
| ⚙ | 算 | 校验、评测、Diff、影响分析、执行已发布 Logic | 结果摘要；失败项可定位 |
| ⚙ | 推演 | 建检查点、施加假设、运行、对照、回放 | 推演设定卡、推演结果卡（06） |
| ⚙ | 写草稿 | 生成候选，写入项目草稿 | 候选卡（`change_proposal`） |
| ◇ | 过门 | 提交、评审、发布、事实纠正、交付 | **只生成卡片**，不在对话中直接执行 |
| ⊘ | 外部写 | 通知、审批、付款等改变外部系统的操作 | **本产品中永远不执行**；模拟中记为"会发生" |
| ✕ | — | 被拒绝的调用 | 拒绝原因；有申请途径时给出入口 |

### A2. 能力目录

下表列出对话需要的能力，以及它们在现有后端中的位置。"项目内"指 `/api/workspace/{id}/…`（`platform/transport/handlers_workspace.go`）。

| 能力 | 类别 | 现有后端 | 作为对话能力的现状 |
|---|---|---|---|
| 问答（带溯源） | 读 | `/api/ask`（`handler.go:204`）；MCP `harvest_ask` | **已有工具** |
| 元模型清单与拓扑 | 读 | `/api/cognitive/meta-models*`（`:166-168`）；MCP 资源 | **已有**（资源） |
| 查子图 / 图遍历 | 读 | `/api/cognitive/graph/traverse`（`:180`） | 缺工具 |
| 查对象与实例 | 读 | `/api/cognitive/objects*`、`/instance/`（`:126-129`） | 缺工具 |
| 事实时间线 | 读 | `/api/cognitive/instance-graph/timeline`（`:134`） | 缺工具；按时点恢复整个事实范围尚不支持（G25） |
| 查定义与规则 | 读 | `/api/cognitive/business-map/*`、`/logic`、`/rule-shelf`（`:170-179`） | 缺工具 |
| 溯源 | 读 | `/api/cognitive/lineage/*`、`/evidence/*`（`:193-207`） | 缺工具 |
| 执行已发布 Logic | 算 | MCP 按模型包动态生成（`aip/mcp/tools_logic.go:58`）；`/api/cognitive/logic/`（`:169`） | **已有工具**（按模型包） |
| 模型校验 | 算 | `/api/cognitive/model/validate`（`:130`）；项目内 `validation` | 缺工具 |
| 语义 Diff | 算 | 项目内 `diff` | 缺工具 |
| 影响分析 | 算 | 未找到独立接口 | 缺 |
| 推演与回放 | 推演 | `ontology/sandbox` 内核，无任何入口（G28） | 缺 |
| 生成候选 | 写草稿 | 项目内 `candidates`、`copilot`；熔炉坊会话 | 有接口，不是工具；项目对话只回文字，不调用任何能力（`fde/factory/copilot.go:27-36`） |
| 提交、评审、发布、回滚 | 过门 | 项目内 `commits`、`review`、`release`、`rollback` | 有接口；身份与职责分离未在服务端成立（G20–G22） |
| 事实确认、事实纠正 | 过门 | 无接口；事实人工队列只在内存中 | 缺 |
| 交付 | 过门 | 项目内 `deploy`、`deployments` | 有接口 |

**不得成为能力的接口**：`POST /api/objects`、`PUT /api/objects/{id}`、`POST /api/relations` 直接经对象网关写实例和关系，且没有任何权限检查（`platform/transport/gateway_handler.go:11-60`）。对话外壳不调用它们；事实的修改只经事实纠正卡（05 §7）。这两个接口本身的处置见 10 C9。

### A3. 规则

1. **调用可见。**每次调用都显示能力名、类别、作用的版本或范围和结果摘要。不做"静默调用"。
2. **拒绝和拦截也可见。**被拒绝的调用显示原因；模拟中被拦截的外部写调用显示为"已拦截"，并计入推演报告的"会发生的动作"。
3. **过门只生成卡片。**提交、评审、发布、纠正、交付这几类能力，调用的结果是一张卡片，由有权责的人在卡片上决定。
4. **外部写永不执行。**本产品是设计态平台，生产执行属于外部 Harness（V2 §1）。
5. **可用能力由范围和权限共同决定。**顶栏"能力 N ▾"列出本线程可用的能力，以及不可用能力的原因：不在本范围、缺少权限、尚未接通。
6. **权限在服务端按能力检查。**界面上的禁用只是显示服务端结论。MCP 权限轴目前只声明、未使用（`aip/mcp/auth.go:18`，G8），这是开放写草稿和过门类能力的前提（08 §6）。
7. **外部工程环境用同一套能力。**FDE 在 Codex、Claude Code 等环境中工作时，通过 MCP 调用同一组能力，受同一套权限约束；提交同样落成卡片（04 §1）。

---

## B. 嵌入页

### B1. 三种打开方式

| 方式 | 何时 | 说明 |
|---|---|---|
| 侧板 | 默认 | 从对话、卡片"展开"、来源角标打开；携带线程上下文 |
| 全屏 | 侧板放不下时 | 侧板右上角"全屏打开"；顶栏仍显示上下文，可一键回到线程 |
| 直达 | 从资产入口、分享链接进入 | 以浏览范围打开；页面中"在对话中讨论"会新开一个浏览线程，并把当前焦点作为 `@` 引用带入 |

### B2. 嵌入协议

宿主向页面传入上下文，页面向宿主发出事件。页面不直接改变企业资产。

**宿主 → 页面**

```json
{
  "scope_ref":   "project:proc-rules",
  "release_ref": "proc-2.3.0",
  "draft_ref":   "r7",
  "as_of":       "latest",
  "mode":        "browse | design | simulate",
  "focus_ref":   "logic:approval.level2",
  "readonly":    true,
  "locale":      "zh-CN"
}
```

**页面 → 宿主**

| 事件 | 含义 | 宿主的处理 |
|---|---|---|
| `select(ref)` | 用户选中一个对象 | 在对话输入区准备 `@ref` |
| `open_source(ref)` | 追问"凭什么" | 侧板切换到来源抽屉 |
| `propose_change(ref, kind)` | 提出修改 | 在对话中生成对应卡片（01 §8） |
| `draft_saved(ref, digest)` | 编辑器类页面保存了项目草稿 | 在对话中生成候选卡 |
| `request_context(patch)` | 页面希望切换版本、时点或焦点 | 由宿主决定是否切换；切换后重新下发上下文 |
| `back` | 用户结束 | 关闭侧板，回到对话 |

**页面必须遵守**：

1. 页头显示收到的版本、时点和模式。嵌入时不显示自己的一级导航。
2. 不自行切换版本或时点，只能发 `request_context`。
3. 只读页面没有编辑按钮，只有"提出修改"。
4. 编辑器类页面只写项目草稿；不调用提交、评审、发布、交付接口。
5. 收到的上下文是页面能看到的全部范围；页面不另行扩大数据访问。

**传输**：平台自己的页面以组件方式挂载，上下文作为属性传入，事件作为组件事件发出。外部或案例页面放在隔离的 iframe 中，通过 postMessage 收发同样的 JSON。案例已有的协议用适配器转换，不另起一套：开户案例的 `window.initHtml(config)` 对应"宿主 → 页面"，`page.back_home` 对应 `back`（开户场景文档 §7）。

### B3. 嵌入页登记

这是本套件唯一的新概念。宿主需要知道有哪些页面可以嵌入，每个页面接收什么、发出什么、能写什么。

```yaml
id: niban.experiment-compare
title: 实验比较
entry: <组件名或 URL>
accepts: [scope_ref, release_ref, focus_ref, mode]
emits: [select, open_source, propose_change, back]
writes: none            # none | project_draft
registered_by: project:niban-routing   # 或 platform
```

```yaml
id: onboarding.dual-preview
title: 两端预览（客户 / 业务员）
entry: <案例页面 URL>
accepts: [scope_ref, release_ref, focus_ref, mode]
emits: [select, back]
writes: none
adapter: init-html      # 案例协议适配：initHtml / back_home
registered_by: project:onboarding
```

| 规则 | 说明 |
|---|---|
| 两级登记 | 平台页面由平台登记；项目专属页面由项目登记，作为项目资产随项目版本管理 |
| 登记不授予权限 | 页面能看到什么，只取决于宿主传入的上下文 |
| 写入上限 | `writes` 最多是 `project_draft`；没有更高的级别 |
| 可发现 | 项目范围内，`/` 和"能力 N ▾"会列出可打开的嵌入页 |

不同项目对界面的不同要求，由这一层承接：拟办登记"实验比较"，开户登记"两端预览"。平台不为任一场景做专用工作台，也不提供可配置布局。

### B4. 现有页面的去向

`web/src/fde/views/` 共 40 个页面文件（另有一个临时文件 `CognitiveHomeView.vue.tmp`）。括号中是文件数，合计 40。

| 去向 | 页面 | 说明 |
|---|---|---|
| **资产·只读嵌入页**（15） | BusinessMapView 语义地图、OntologyDefinitionLibraryView 定义库、GlossaryView 术语、DataStandardsView 数据标准、JourneyDefinitionCatalogView Journey 定义、ObjectExplorerView 对象浏览、InstanceGraphView 事实图谱、KnowledgeLineageView 语义溯源、EnterpriseOntologyLibraryView 企业本体库、RuleCenterView 规则货架、BusinessScenariosView 经验与方案、ResourceCatalogView 资源目录、DatasetCatalogView 数据集、MarketCatalogView 资产市场、ModelPackLoadingView 模型包 | 去掉编辑入口，只留"提出修改"；DatasetCatalogView 目前没有挂路由 |
| **项目内嵌入页**（4） | FactoryWorkbenchView 拆为六个：概览、构建（候选）、材料与证据、语义预览、验证、版本；ResearchManagementView 并入"材料与证据"；ValidationCenterView 拆为"校验结果""评测"；FactoryProjectsView 项目列表 | 原页签变成按需打开的嵌入页；What-if 页签由推演线程取代（06） |
| **项目内编辑器**（8） | CreateEntityView、CreateRelationView、DataSourceWorkbenchView（含已重定向的 CollectionScheduleView、MetaGovernanceView）、FileDirectoryCollectorView、KnowledgeIntoGraphView、KnowledgePipelineView | `writes: project_draft`；保存后由宿主生成候选卡 |
| **运行明细嵌入页**（2） | GraphFormationDetailView、PipelineBackfillDetailView | 从采集结果卡展开 |
| **并入外壳**（4） | AgentChatView、AiWorkbenchView、OntologyAiDesignView、CognitiveHomeView | 前三者是对话面，合并为一个外壳；CognitiveHomeView 由"需要我"取代 |
| **设置**（4） | FactorySettingsView、AiFoundationView、PermissionGovernanceView、MetamodelBaseView | MetamodelBaseView 目前没有挂路由，作为元模型只读参考 |
| **占位**（3） | EntityWorkbenchPlaceholderView、PropertyDetailPlaceholderView、FileProcessingPlaceholderView | 保持"未开放"状态说明，或随功能落地替换 |

### B5. 不做

- 不做可配置工作台，不允许嵌入页组合成固定布局。
- 嵌入页不带自己的一级导航，不在页面之间直接跳转执行写操作。
- 不为单个场景开平台级入口；场景页面一律通过项目登记嵌入。
