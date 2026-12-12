# 福田拟办本体工程承载分析

## 结论

`/Users/andredw/workspace/工程项目/福田拟办` 中的两个 zip 不是单一的本体包，而是一套已经接近完整 Solution 的工程交付物：

```text
本体 TBox
+ Journey / 状态机
+ 业务知识与职责知识
+ 运行契约
+ 来源材料与溯源
+ 索引和投影
+ 评测集与评测报告
+ Python 运行插件
+ Web 管理界面
```

其中 `pca-master-web-1.2.73.zip` 里的 `knowledge-base` 是主要知识工程源码，`dintal-addon-pca-context-engine_2.4.1.zip` 是运行时适配器和工具插件。两者不应合并为同一个本体目录。

## 实际内容

解压后的 `knowledge-base` 约 39 MB，包含 179 个 JSON 文件；配置清单声明 486 个参与密封的文件。核心规模如下：

| 内容 | 规模 | 语义定位 |
|---|---:|---|
| 本体类 | 16 | Object 类型 |
| 本体关系 | 17 | Relation |
| 路由定义 | 7 | RouteDefinition / Policy |
| 路由流程 | 1 | JourneyDefinition + 状态转换 |
| 程序限定 | 26 | 业务概念和阶段限定，不是平台 ProcedureDef |
| 组织实体 | 组织目录 | Object 实例/事实 |
| 概念词表 | 160 个对象概念、145 个概念关系 | 词汇与候选召回知识 |
| 职责知识 | 1671 条记录、202 条待核实记录 | 权责事实与来源证据 |
| 裁决知识卡 | 20 张 | Logic / Policy / Evidence 规则 |
| 上下文类型 | 8 | Context Projection |
| 上下文区块 | 7 | Context Projection |
| 运行函数 | 5 | Function 声明 |

## 这个工程的本体骨架

`ontology/01-本体-类.json` 和 `ontology/02-本体-关系.json` 已经形成清晰的语义骨架：

```text
SourceDocument
EntityMention
RoutingCase
RoutingCaseEvent
ActionClaim
ResponsibilityMatter
WorkItem
EvidenceRef
ResponsibilityProof
RoleAssignment
RouteDefinition
PCAProposal
OrganizationUnit
```

主要关系是：

```text
RoutingCase ── HAS_EVENT ──> RoutingCaseEvent
RoutingCase ── USES_SOURCE ──> SourceDocument
SourceDocument ── HAS_ACTION_CLAIM ──> ActionClaim
ActionClaim ── COMPILES_MATTER ──> ResponsibilityMatter
ResponsibilityMatter ── CONTAINS_WORK_ITEM ──> WorkItem
WorkItem ── HAS_PROOF ──> ResponsibilityProof
WorkItem ── ASSIGNS_ROLE ──> RoleAssignment
RoleAssignment ── ASSIGNED_UNIT ──> OrganizationUnit
RoutingCase ── PRODUCES ──> PCAProposal
PCAProposal ── SELECTS_ROUTE ──> RouteDefinition
```

这部分可以直接映射到 Cognitive 的核心原语：

```text
类定义       → Object
字段         → Property
关系         → Relation
RoutingCaseEvent → Event
运行函数     → Function
裁决和不变式 → Logic / Policy
拟办提案     → ActionProposal / Action
证据引用     → Evidence
```

## Journey 已经存在

`ontology/04-本体-路由流程.json` 中的 `journey:pca-routing` 已经是一个完整的业务 Journey：

```text
目标：把一件来文转换为可审计的主办/协办分派建议并完成发布
对象：RoutingCase
跟踪对象：ResponsibilityMatter
```

状态包括：

```text
received
→ evidence_ready
→ matter_compiled
→ reasoning
→ adjudicating
→ proof_checked
→ proposed
→ review_required / released
```

并且每次转移都有事件：

```text
evidence.loaded
matter.compiled
reasoning.started
adjudication.started
proof.checked
proposal.created
review.required
proposal.released
```

这正是目标模型中的 `JourneyDefinition`，不需要再引入 Capability 或 Orchestration 作为上层概念。

## 运行契约和知识不是同一层

`07-契约-阶段.json` 到 `15-契约-当前责任事件.json` 不是普通本体类，而是运行边界和数据契约：

- 阶段契约：定义抽取、归一、检索、主办裁决、协办裁决、校验的输入输出。
- 事实契约：定义当前事项必须抽取哪些事实。
- 权责函数契约：定义如何由权威职责原文编译权责函数。
- 责任证明契约：定义证据闭合和角色资格。
- 上下文包契约：定义结构化权责和检索证据如何进入裁决。
- 当前责任事件契约：定义 OA 等系统注入的运行事实。

在 Cognitive 中应作为 Solution 的 `contracts/` 或 `policies/` 内容，不能全部塞进 TBox 的 `schema` 包。

## 推荐的 Cognitive 承载结构

```text
solutions/futian-pca-routing/
├── solution.yaml
├── ontology/
│   ├── objects.yaml              # 16 个类
│   ├── relations.yaml            # 17 个关系
│   ├── events.yaml               # RoutingCaseEvent 等
│   └── journey.yaml              # pca-routing
├── logic/
│   ├── responsibility.yaml       # 权责推理和证明规则
│   ├── routing.yaml              # 路由判断
│   └── procedure-qualifiers.yaml # 业务阶段限定
├── policies/
│   ├── evidence.yaml
│   ├── role-projection.yaml
│   └── human-review.yaml
├── knowledge/
│   ├── organizations.yaml        # 组织和主体知识
│   ├── responsibilities.yaml     # 1671 条职责知识
│   ├── concepts.yaml             # 概念与词面
│   ├── decision-cards.yaml       # 20 张裁决知识卡
│   └── context.yaml              # 上下文类型和区块
├── mappings/
│   ├── source-fields.yaml
│   ├── action-claims.yaml
│   └── current-assignment.yaml
├── sources/
│   ├── manifest.yaml             # 来源登记和 hash
│   └── README.md
├── bindings/
│   ├── functions.yaml
│   ├── tools.yaml
│   └── mcp.yaml
├── eval/                         # 可选，评测集和报告引用
├── tests/                        # 结构、契约、回放测试
└── releases/                     # 只登记 release，不放运行实例
```

## 两个 zip 如何放入平台

### `pca-master-web-1.2.73.zip`

应作为 Solution 源码和 App 资源拆开处理：

| 原目录 | Cognitive 归属 |
|---|---|
| `knowledge-base/ontology` | `solutions/futian-pca-routing/ontology` 和 `contracts` |
| `knowledge-base/knowledge` | `solutions/futian-pca-routing/knowledge`、`logic`、`policies` |
| `knowledge-base/functions` | `bindings/functions` |
| `knowledge-base/source` | Source Registry；原始材料放数据平面或外部存储 |
| `knowledge-base/index` | 生成投影，不能作为源码提交 |
| `knowledge-base/config` | 运行环境 Overlay，不进入可移植本体包 |
| `knowledge-base/tools` | Factory 构建工具或 Solution 专属编译脚本 |
| `pca_skill` | Action / ResourceBinding 的实现包 |
| `eval` | 可选 Dataset / Eval 资产 |
| `server.py`、Web 页面 | App 或 Runtime Adapter |

### `dintal-addon-pca-context-engine_2.4.1.zip`

它不是本体源，而是运行适配器：

```text
server.py             → Runtime Adapter / MCP Gateway
case_runner.py        → Journey 执行适配
runtime_resolver.py   → RuntimeRelease 选择
runtime_checker.py    → Artifact 完整性检查
business_store.py     → 事实、证据和 Trace 存储适配
tools.json            → ResourceBinding / Action 接口
worker_manager.py     → 运行进程管理
deployment-scope.json → 环境配置
```

它应由 Factory 产出或由 Runtime 挂载，不应复制进 Solution 的本体目录。

## 对当前 CognitiveFactory 的支撑要求

这个工程暴露出平台需要支持的最小能力：

1. **JSON/YAML 双格式加载**：当前福田工程以 JSON 为主，不能强制先转换成 YAML。
2. **本地 Solution 从 0 到 1**：不依赖企业本体或 DomainRelease。
3. **Journey 状态和事件校验**：检查状态可达性、事件证据和终止条件。
4. **契约文件作为可验证资产**：不把所有契约硬编码进 Go。
5. **来源和 Evidence 追溯**：每条职责、规则和裁决结果可以回到来源。
6. **生成索引与源码分离**：SQLite、LadybugDB、向量索引和投影只能是 build/runtime 产物。
7. **运行包与 Solution 源分离**：运行插件、MCP、密钥和环境配置不能进入本体源包。
8. **人工方案验证**：结构检查和人工验收可以完成发布，Dataset 只在需要时加入。

## 最小迁移顺序

```text
1. 保留原始 JSON，登记为 Solution source
2. 建立对象、关系、事件和 Journey 投影
3. 将运行契约拆成 contracts/，不强行转成 Object
4. 将知识记录拆成 knowledge/，保留 source_ref 和 revision
5. 用 Factory 做结构校验和人工验收
6. 生成一个不含 ABox、索引和凭据的 Runtime Artifact
7. 由 Runtime Adapter 加载并写入运行事实、事件和 Trace
```

福田拟办因此应作为一个完整的 `BusinessSolution` 接入 CognitiveFactory；它不是企业大本体，也不是单独的 App。它是一个围绕“公文拟办路由”业务目标的本体、知识、契约和运行绑定集合。
