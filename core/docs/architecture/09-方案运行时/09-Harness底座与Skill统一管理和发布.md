---
title: Cognitive Harness 底座与 Skill 统一管理和发布
status: Draft
version: v0.4
designed_at: 2026-12-17
last_updated: 2026-12-25
approved_at: null
parent: ../README.md
---

# Cognitive Harness 底座与 Skill 统一管理和发布

[架构目录](../README.md) · [页面技能与全局助手](08-页面技能与全局助手.md) · [关系探索案例](../业务探索/关系探索/02-AI-Skill设计.md) · [可选外部执行器](07-DeepSeek-Harness集成-生产推理机.md)

**采用方案 C。Cognitive 统一管理技能发布，在每次运行时核验权限、记录结果和证据。** 四项关系查询继续在 Go 进程内执行。固定的只读组合由 [AIP Logic](../technical/aip-logic.md) 实现为函数。跨天等待由 Cognitive 的任务运行时负责。需要自主调查时可选 DeepSeek Harness（DSH）。

> 评审范围为平台共用机制。四个技能已经可以调用，统一目录、在线发布和外部委派仍是设计。本文不改变现有权限，不要求安装 DSH 或切换模型。

## 1. 用一次尽调检验设计

尽调员打开青川集团底稿，问「林甲到一号厂房有哪些路径？」在授信合成样例中，按全库、双向、全部关系、最多三跳查询，得到 **17 条路径，其中 3 条并列最短，均为两跳**。他点第 3 条，画布高亮「林甲 → 实际控制 → 青川制造 → 押品物权归属 → 一号厂房」。这两条边不能证明林甲本人拥有厂房。

接下来有三个不同的需求。

| 谁提出什么要求 | 由谁处理 | 成功的判断 |
|---|---|---|
| 尽调员说「改成正向」 | 本地执行器重新查图 | 同一对对象返回 9 条。点「只看最短」则复用本次结果 |
| 业务管理员说「再加一个循环持股排查」 | 在关系探索发布一个限定股权关系的环检测模板 | 复用现有技能，手选列表能区分两个模板，原互保查询口径不变 |
| 调查负责人说「查到关联企业后继续查股权和互保，缺材料就等我补」 | 固定核查由组合函数执行。经确认的跟进由 Harness 保存，需要自主决定下一步时才可委派 | 记录每一步的对象、范围、证据和缺口。恢复时重新鉴权，不能把未查到写成已排除 |

**评审关键是第二个需求。** 当算法、输入角色、证据和结果展示都已支持时，新增行业口径只需发布模板。若要识别新的风险事实或使用新的数据源，工程团队先交付可验证的工具。

## 2. 当前代码支持到哪里

核对基线为 2026-12-17 的 `core` 工作区，分支 `dev`，提交 `2db3d70c` 加本地改动。关系探索的接入代码包含未提交文件。下表描述当前实现，第 3 节起为拟议设计，标明已有行为的地方除外。

| 位置 | 当前行为 | 对设计的影响 |
|---|---|---|
| [启动装配](../../../cmd/cognitive/main.go) · [包加载](../../../aip/skill/loader.go) · [资源登记](../../../cmd/cognitive/business_resource_wiring.go) | 主引擎从 [skill_packs](../../../skill_packs/) 加载 YAML，按 ID 放入映射，登记 `skill://…@版本`。显式调用的技能不参与全局触发词匹配 | 保留现有包格式。当前同 ID 会覆盖，版本字符串不能保证有多个可回退版本 |
| [助手装配](../../../platform/transport/handler.go) · [四项注册](../../../aip/copilot/graph.go) | `WithGraph` 再建一个引擎，循环注册四个版本为 `1` 的只读技能。前两项直接列出，后两项按允许助手调用的生效模板生成 | 共用引擎代码，清单却有两套。直接共用可变映射会引入覆盖和跨页误调用 |
| [运行时](../../../aip/skill/engine.go) · [声明](../../../aip/skill/types.go) | 支持原生处理器和有序步骤。`RuntimeReady` 对无处理器的声明直接返回就绪。治理状态初始值为 `awaiting_confirmation` | 需要验证工具依赖、输出和证据。只读查询的完成状态与行动确认分开 |
| [识别](../../../aip/copilot/graph_route.go) · [参数](../../../aip/copilot/graph_query.go) · [回答](../../../aip/copilot/graph_answer.go) | 手选、常见问法和可选模型分类共存。图查询处理器通过内部 `graphCall` 携带服务和授权范围。引擎证据记录请求，回答另取关系标识 | 分离任务描述与图领域代码。调用凭据和服务对象只存在于服务端，查询请求本身不能证明事实成立 |
| [助手输入框](../../../web/src/fde/components/GlobalCopilot.vue) · [页面注册](../../../web/src/fde/composables/graphCopilot.ts) · [画布](../../../web/src/fde/views/GraphReasoningView.vue) | 已有自动注入、手选、补参和画布联动。输入框仍按图模式分支渲染 | 共用控件按参数角色生成，画布继续拥有高亮、合并和撤销 |
| [模板编辑](../../../foundry/ontologydesign/graph_templates.go) · [发布](../../../foundry/ontologydesign/publish.go) · [快照](../../../foundry/snapshot/snapshot.go) | 模板跟模型包一起预检和发布。`Live.SetModel` 切换进程内指针 | 能复用修订检查和发布入口。这个指针本身不能保证重启恢复、多副本同时生效或与技能发布原子提交 |
| [AI 编排](../../../web/public/ai-orchestration.js) · [交付声明](../../../ontology/schema/solution_assets.go) · [DSH 验证](../../../tools/deepseek-harness/README.md) | 现有 Agents、Harness、测试与评估页使用浏览器本地草稿。已有 WorkflowDefinition、HarnessBinding、DeliveryManifest 声明及独立模型调用验证 | 本地草稿、绑定声明、独立验证都不能作为生产执行授权。尚无全局助手委派并恢复图调查的验收 |

[业务能力运行时](01-业务能力运行时.md)说明结构化执行，[页面技能与全局助手](08-页面技能与全局助手.md)说明页面现场和交互。本文负责技能从定义、发布到本地或外部执行的共用规则。[早期多宿主方案](../平台/交付/03-运行时与Harness.md)中的执行记录可借鉴，部署依赖沿用[现行工程计划](../../engineering/2026-12-12-llm-capability-and-kernel-plan.md)。

## 3. Harness 负责一次任务，图模块负责事实

Harness 在本文中指**管理一次助手任务从开始到结束的运行环境**。它保存任务状态，选定已发布的技能，限制可调用工具，记录结果和证据。首期随 Cognitive 服务端部署，无需新增常驻进程。

**持续委托的边界。** [实体状态与行动](../05-本体/10-最终元模型-设计基线.md#41-entity-的状态行动和事件)决定业务能否推进。以“收到甲案承诺函后提醒我”为例，技能描述目标和工具，Harness 保存这一次的案号、补件请求、授权、截止时间与回执。任务取消只停止本次跟进。任务状态、事件恢复和权限检查以 [AIP Logic 第 6 节](../technical/aip-logic.md#62-skill-怎样表达持续委托)为准。旧定义按[迁移方案](../05-本体/13-Journey退役与业务状态迁移.md)逐项拆分。

### 调用关系

```mermaid
flowchart TB
    subgraph Channel["渠道层"]
        Admin["AI 编排与分析模板管理"]
        Chat["全局助手"]
        Page["关系探索画布"]
    end
    subgraph Access["接入层"]
        Publish{{"发布请求处理"}}
        Turn{{"会话请求处理"}}
        API{{"图查询请求处理"}}
    end
    subgraph Domain["业务层"]
        Registry["技能版本目录"]
        Runtime["任务运行时 Harness"]
        Gate["工具调用与鉴权"]
        Graph["获准函数与图查询服务"]
    end
    subgraph Data["数据层"]
        Versions[("版本与发布记录")]
        Runs[("任务与证据引用")]
        Facts[("对象与核准关系")]
    end
    subgraph External["外部系统 · 可选"]
        Agent[["DeepSeek Harness"]]
    end
    Admin -->|HTTPS 提交修订| Publish
    Chat -->|HTTPS 提交任务| Turn
    Page -->|HTTPS 提交条件| API
    Publish -->|进程内预检与激活| Registry
    Turn -->|进程内传入身份| Runtime
    Runtime -->|进程内解析发布版本| Registry
    Registry -->|事务保存发布| Versions
    Runtime -->|本地执行技能| Gate
    Runtime -->|记录执行状态| Runs
    Gate -->|调用受限图工具| Graph
    API -->|直接调用相同查询| Graph
    Graph -->|按权限读取| Facts
    Runtime -.->|拟用 HTTPS 委派目标| Agent
    Agent -.->|拟用 HTTPS 回传步骤请求| Runtime
    style Channel fill:#e6f0ff,stroke:#a1bbdb
    style Access fill:#f0ffe6,stroke:#acc698
    style Domain fill:#fff5e6,stroke:#ddbf99
    style Data fill:#f5f5f5,stroke:#b9c0ca
    style External fill:#ffe6e6,stroke:#d2a6a6,stroke-dasharray:5 4
```

图据[请求装配](../../../platform/transport/handler.go)、[图查询](../../../foundry/graphreasoning/query.go)和方案 C 绘制，展示目标模块关系。虚线为可选异步委派，协议待联调。外部不可用时，委派任务报告不可用，四项本地查询照常执行。

- 管理员发布后，目录决定某个页面有哪些候选任务。每次执行时，运行时还要检查当前身份、数据范围和依赖。
- 页面按钮继续调用原业务接口。助手只能使用登记过的工具。图模块对两种调用都执行同一套业务校验。
- 外部执行器只能请求下一步。Cognitive 决定是否执行、允许返回哪些信息以及用户能否看到结果。

### 同一组资产各管什么

| 对象 | 谁维护 | 在关系探索中代表什么 |
|---|---|---|
| Tool，工具 | 工程团队登记并部署受限操作 | 查询工具按发布版本绑定函数。按权限搜索对象、按指定模式调用 `graphreasoning.Service.Query`。模式由处理器固定，模板不能提供任意函数名、SQL 或网络地址 |
| Skill，技能 | 维护者用现有 `SkillPack` 声明任务和版本 | `graph.find_paths` 定义两端角色、缺参处理、可用工具和路径输出。名称和说明可配置，图遍历留在图模块 |
| Preset，分析模板 | 业务管理员在本体草稿中维护 | `equity_penetration`、`guarantee_cycles` 定义关系、方向、阈值、适用类型和是否允许助手使用 |
| Binding，页面绑定 | 页面维护者在技能管理中配置 | 哪个页面、模式可用哪个技能，是否允许自动识别和手选，可接哪类模板，使用哪个结果展示方式 |
| Release，发布记录 | Cognitive 在发布时生成 | 记录本次变更的技能版本或绑定修订，以及发布时核对过的依赖。模型包后续更换时保留当时的检查记录 |
| Task，委托记录 | Harness 在受理时生成 | 一次委托可等待、多次恢复和取消。保存授权、技能版本、页面绑定修订、目标、游标和交付条件。尚在补问时可以没有运行 |
| Run，函数运行 | 函数运行时在调用时生成 | 单次调用所用函数版本、模型包及模板摘要、步骤、结果和证据。一次委托可关联多次运行，页面直接调用可无委托 |

**一个技能可以对应多个菜单项。** 查找路径和展开关联无需模板。股权穿透和互保闭环以「技能标识 + 模板标识」区分业务任务。用于展示的名称从模板取得。同页有两个有向环模板时，助手必须能说明使用的是哪个模板，不能只按 `graph.cycles` 选第一项。[当前查询测试](../../../foundry/graphreasoning/service_test.go)保留了省略模板时取第一项的行为。沿用[现有助手](../../../aip/copilot/graph_route.go)的处理方式，多个候选先请用户选定，再传入明确的模板 ID。

## 4. 谁在哪里管理和发布

建议把「技能管理」放在现有[AI 编排](../../../web/src/fde/components/CognitiveNav.vue)下，和 Agents、Harness、测试与评估并列。业务人员仍从关系探索管理分析模板，开发者在资源目录查看工具来源和可用状态。下表列出拟新增的 SaaS 管理功能，并标明哪些环节可以沿用。

| 编号与操作者 | 操作 | 保存在哪里，失败时保留什么 |
|---|---|---|
| M01 开发者 | 在宿主注册工具，声明版本、所需身份、输入输出、读写性质、证据和调用限制 | 代码部署提供实现。[资源目录](../../../foundry/catalog/business_resource.go)展示就绪状态。未注册、依赖失效或返回格式不兼容时禁止启用 |
| M02 技能维护者 | 在技能目录查看来源、版本、依赖和引用页面。选择内置技能或复制为新技能，编辑用途、正反例、输入角色、可用工具和结果要求 | 服务端按所属范围和修订号保存草稿。复制生成新 ID，不继承页面授权。旧修订保存冲突时保留编辑并展示差异 |
| M03 页面维护者 | 选择「关系探索 · 事实查证」，绑定准确技能版本，设置自动识别、手选、上下文白名单和展示方式 | 绑定随待发布修订保存。可预览该页会出现哪些任务及不可用原因。页面、参数控件或结果展示不兼容时阻止发布 |
| M04 业务管理员 | 在[分析模板管理](../../../web/src/fde/components/GraphTemplateManager.vue)编辑口径，勾选「允许全局助手调用」，试运行并走现有模型包发布 | 仍由本体草稿保存。生效前显示新增、变更和移除的助手入口。技能管理里只读引用这项授权，不能另设同义开关 |
| M05 测试者与发布人 | 指定获准的测试范围，对照页面结果，查看影响清单和用例，再确认发布 | 试运行绑定候选内容摘要，不替换线上版本。每次发布保存依赖、差异、验证记录、发起人和发布人。内容变化使原验证失效 |
| M06 运维与审计人员 | 通过任务编号查失败步骤，按页面停用、下架版本或恢复上一份兼容发布 | 保留过去的版本与审计记录。撤销后旧链接和迟到的任务都要重新校验。恢复失败不影响其他可用技能 |

发布人可以只允许手选，也可以同时允许手选和自动识别。排查误识别时可先关闭自动识别，保留明确调用。**单独移除某页的绑定，不应下架其他页面正在使用的同一技能。**

### 4.1 技能、绑定与模板如何对应

下面是评审用的**发布内容示意**，表达三类配置的归属。仅 `SkillPack` 已有的字段可由当前[加载器](../../../aip/skill/loader.go)识别。新增的绑定声明、校验和发布流程尚未实现，此段不能直接导入产品。

```yaml
# 版本 2 由技能引用指定版本的函数，版本 1 的处理器在切换前保留。
id: graph.find_paths
version: "2"
name: 查找路径
description: 查两个对象间可核验的关系路径
input:
  payload:
    sourceId: {type: string, required: true}
    targetId: {type: string, required: true}
runtime:
  invocation: explicit
tools:
  - name: find_paths
    functionRef: graphFindPaths
    version: "1.0.0"
    roles: {起点: sourceId, 终点: targetId}
evidence: required
governance: {mode: read_only}
```

```yaml
# 拟议的页面绑定。匹配模板时始终检查已发布、未下架及 allow_copilot。
page: CognitiveGraphReasoning
mode: facts
activation: [automatic, manual]
bindings:
  - {skill: "skill://graph.find_paths@2", result: paths}
  - {skill: "skill://graph.expand@2", result: expansion_preview}
  - {skill: "skill://graph.penetrate@2", match_preset: penetrate, result: penetration}
  - {skill: "skill://graph.cycles@2", match_preset: cycles, result: cycles}
```

```yaml
# 现有授信模型包中一个分析模板的节选
id: equity_penetration
label: 股权穿透
algorithm: penetrate
allow_copilot: true
direction: inbound
relations: [equity_ownership, actual_control]
relation_mode: exclusive
target_types: [Organization]
```

- **技能维护者**定义如何完成任务。示例中的两个编号是解析后的必填输入。用户可以先说名称，助手负责补齐。完整发布还要声明对象角色、参数约束、输出结构、正反例与证据要求。工具权限上限由宿主处理器登记，`runtime.operations` 目前只描述操作，不能据此授予调用权限。
- **页面维护者**只绑定已登记的角色控件和结果类型。输入框按对象、对象集、枚举、数字等角色生成表单。图模块解释路径高亮、穿透表和预览。未知展示类型预检失败。不得把任意脚本或组件路径放进配置。
- **业务管理员**维护关系、金额、权重、阈值和适用对象。算法变更沿用[新建模板的规则](../../../foundry/ontologydesign/graph_templates.go)。模板启用助手是必要条件，还要有匹配的页面绑定、实现和权限。
- **模型**可以提议本页候选技能和用户给出的参数。它不能决定版本、模板授权、登录身份、调用地址或数据库查询。显式调用的 `explicit` 只禁止被通用触发词直接命中，页面在获准候选中仍可自动识别。

### 4.2 一次变更只由一个入口发起

| 哪些内容变了 | 发布入口 | 生效行为 |
|---|---|---|
| 股权穿透阈值、循环持股关系、模板是否向助手开放 | 关系探索 → 分析模板 → 本体发布 | 预检时根据已生效绑定预生成菜单差异。模型包激活后自动计算新清单，技能版本不变 |
| 技能说明、输入角色、工具组合、证据或输出契约 | AI 编排 → 技能管理 | 生成不可变的新技能版本。发布人选择升级哪些页面绑定，未选择的页面继续使用原版本 |
| 仅调整某页的自动识别、手选、范围或停用 | AI 编排 → 技能管理 → 页面绑定 | 只发布绑定修订，无需改模型包或算法 |
| 新图算法、新数据连接、新结果组件 | 工程发布 | 先部署兼容实现，再允许绑定依赖它的版本。实现已安装不等同于向用户开放 |

**什么时候值得增加第五个入口。** [授信样例](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml)的 `guarantee_cycles` 已有「股权与实控循环」变体，覆盖股权出资和实际控制。临时切换关系可用变体。只有业务要求独立命名、仅查股权、单独授权和下架时，才增加「循环持股排查」。

管理员新建 `ownership_cycles`，选择 `cycles` 算法，只选 `equity_ownership`，锁定关系范围，再勾选助手并发布。原模型支持该关系、已有兼容绑定时，菜单从四项变五项，技能实现数仍为四。执行结果按持股循环解释，不得沿用互保金额、违约风险文案或担保导出标题。若展示器只能解释担保环，预检应拒绝此次投放并指出缺失的展示能力。

### 4.3 版本和撤回如何生效

**建议持久化技能定义和页面绑定，按需计算可用清单。** 首期沿用 Supabase 服务的私有模式。`skill_packs/` 提供随工程交付的内置版本，导入后只读。用户维护的技能保存到服务端。内置与自定义使用同一套校验和查询接口，禁止以租户同名项覆盖内置实现。资源目录读取发布状态和运行就绪状态，不反向编辑定义。

1. **保存与预检。** 草稿按归属范围、ID 和修订号做并发检查。相同 ID、版本、内容摘要重复导入为幂等操作，同版本不同内容直接拒绝。新增定义拒绝未知字段，逐项检查工具可用性、参数类型、输出展示、证据、预算、循环依赖和权限上限。旧包逐个验证，未迁移的包保留原调用范围。
2. **发布与激活。** 草稿 → 预检通过 → 人工发布。使用预检时的草稿修订、当前生效修订和依赖摘要做条件更新。一次数据库事务写入不可变版本、绑定修订、活动版本指针和审计事件，冲突或失败时保持旧指针。发布请求以所属范围和请求标识去重，同标识换内容拒绝。发布与启用是两个状态，新版本可以尚未绑定到任何页面。
3. **解析与交付。** 技能发布和模型包发布各有自己的版本。运行时按已认证作用域、活动绑定修订、模型包版本及内容摘要、所绑定的函数版本生成可用清单，并给这组依赖一个可核对的标识。`match_preset` 只在解析阶段展开，每次任务锁定具体模板及内容摘要。不同输入摘要不能复用旧缓存。权限和对象访问在每次执行时重查。
4. **版本变化。** 本体发布调用同一套兼容检查。新增授权但缺少匹配绑定或处理器时阻止开放，允许管理员取消勾选后只发布业务模板。取消授权与下架必须可执行。已发布模型从其他路径切换时，依赖不兼容的绑定立即不可用，不沿用旧模板。进入页面、执行前及交付前都要核对版本。若目录与模型变化交错，重新解析或要求刷新。
5. **撤回与恢复。** 禁用绑定仅影响对应页面，下架技能版本影响其全部绑定，关闭模板授权仅移除对应模板。紧急停用优先于缓存、历史和在途任务。回滚创建新的激活记录，引用历史不可变版本并重新预检当前模型和权限，不能恢复已撤销的授权。恢复业务口径走模型包发布流程。

这里没有假设技能数据库和 `SetModel` 可以跨存储一起提交。技能版本与绑定在自己的事务内切换，菜单始终按**当前同时有效的依赖**计算。首期支持单进程，重启后从实际装载的模型与持久化发布记录重建。多副本上线前需证明模型版本一致、撤权及时传播、旧副本拒绝过期执行。缺少模型内容标识时不承诺跨进程一致性。

## 5. 技能在一次对话中如何运行

### 5.1 对调用方只提供四个动作

| 动作 | 调用方需要提供什么 | 运行时负责什么 |
|---|---|---|
| 发现可用任务 | 页面、模式、当前底稿及修订引用 | 按生效绑定、可用模板、工具就绪状态、身份和策略求交集。返回名称、提示、输入角色、结果类型和清单版本。缺少对象可补问，未授权的任务不展示 |
| 执行 | 用户原话或手选项、页面条件、请求标识 | 校验身份与版本，确定任务和参数，选择执行方式，返回需补充的角色或带证据的结果。相同请求重发不重复执行 |
| 继续 | 原任务引用、补充参数或允许的外部事件 | 检查任务归属、当前步骤和有效期，重新核对授权与依赖。只接收仍缺少的输入。变更目标、范围或版本时明确新开查询 |
| 取消 | 本人任务引用 | 停止后续调用，通知正在运行的工具或外部执行器取消。重复取消返回原状态，迟到响应不得覆盖终态或新画布 |

首期复用[总览](../../../platform/transport/handlers_graph_reasoning.go)与[会话入口](../../../platform/transport/handlers_copilot.go)。当前 `graph`、`turns[].skill` 和当轮 `preview` 保持兼容，补参和取消先复用现有交互。独立的长任务查询、恢复和事件协议随任务持久化阶段定稿。具体字段以[现有会话说明](../../../aip/copilot/README.md)为准，新增对外接口在[语义接口目录](../../interfaces/semantic-layer/README.md)评审，交互细节归[产品交互规范](../../ux/spec/)。

**进页时注入什么。** 进入关系探索时，页面注册上下文读取方式和结果展示方式，服务端返回当前可用任务。自动识别只看获准自动调用的候选，输入框只列允许手选的候选。二者指向相同版本。选中节点只更新参数，不触发查询。离开页面清除绑定和待补参数，下次发送按新页面重新发现，个人对话历史仍保留。

| 关系探索中的输入 | 应有行为 |
|---|---|
| 「查林甲到一号厂房的路径」 | 意图明确，本地识别 K01，校验端点和查询范围后执行 |
| 「查找路径怎么用」 | 说明需要哪些输入，不读图数据 |
| 手选「展开关联」却说「查股权穿透」 | 提示选项冲突，请用户切换技能，两个查询都不执行 |
| 「查一下有没有环」同时匹配互保和循环持股 | 展示两个模板的名称与关系范围，等用户选定。不能按注册顺序猜测 |
| 「选第 3 条」或「只看最短」 | 结果仍有效时只做页面定位或筛选。没有有效结果时提示先查路径 |

**哪些信息可交给模型。** 当前选区、允许的节点、底稿或对象集修订和当前查询条件供服务端构造参数。用模型识别意图时，默认只发送本轮用户原话和可用任务描述，原话可能包含对象名，仍须符合当前数据外发策略。若不允许外发，走本地识别或手选。图实例、工具凭据、受限证据和技能结果均不自动进入模型历史。

### 5.2 关系探索四项技能的迁移清单

下表沿用[关系探索编号](../业务探索/关系探索/02-AI-Skill设计.md)。查询与联动已有实现，统一目录和绑定方式待迁移。四项均为只读、首期本地执行。模板授权保留现有默认关闭规则。

| 任务与页面入口 | 绑定与对象要求 | 业务模块的职责 | 同一份结果怎样使用 |
|---|---|---|---|
| K01 查找路径，S01/S04。「林甲到一号厂房的路径」 | `graph.find_paths`，需要两个不同对象，允许搜索或用选区补缺项 | `paths` 校验方向、关系、范围和 2 至 5 跳。重名先选，空画布不扩为全库 | 按有序节点和边计算最短跳数与并列条数，保留原始边方向。选择路径只定位 |
| K02 展开关联，S01/S03。「展开林甲的一跳关联」 | `graph.expand`，明确起点、多个选中对象或获准对象集修订 | `expand` 按方向、关系、1 至 4 跳展开。限画布时先提示用户切换范围，不能擅自外查 | 展示含起点的对象及边，先预览再手工并入，取消不修改底稿。并入与保存分开 |
| K03 股权穿透，S05。「林甲在青川制造的 73% 怎么来的」 | `graph.penetrate` 绑定 `equity_penetration`。目标是青川制造，林甲是结果中的持有人 | `penetrate` 按生效模板的权重和锁定参数计算。只有林甲时补问目标企业 | 展示直接 25%、经青川集团 80% × 60% = 48%、合计 73%。单列阈值与人工核验状态 |
| K04 互保闭环，S06。「青川集团卷入了哪些互保环」 | `graph.cycles` 绑定 `guarantee_cycles`。主体用于筛选，也可明确查全部 | `cycles` 按模板限定的关系、方向和最大环长查询，按成员标识筛环 | 样例中青川集团参与 1 个环。显示完整成员、方向、已有金额与证据。林甲未命中就显示零条，不返回其他企业的环 |

**四项技能怎样共用工具。** 先按需调用 [`SearchNodes`](../../../aip/copilot/graph_route.go) 解析获准对象，再由登记的处理器固定 [`QueryRequest`](../../../foundry/graphreasoning/types.go) 的 `mode`。K01 只能查路径，不能把用户输入的 `mode` 透传给通用查询。K03、K04 还要锁定已获准的模板 ID。每次查询都走同一个 [`Service.Query`](../../../foundry/graphreasoning/query.go)，事实计算只维护一份。

### 5.3 查找路径从发问到高亮

```mermaid
sequenceDiagram
    autonumber
    box rgb(230,240,255) 渠道层
        actor U as 尽调员
        participant P as 关系探索与助手
    end
    box rgb(240,255,230) 接入层
        participant A as 会话入口
    end
    box rgb(255,245,230) 业务层
        participant H as 任务运行时
        participant G as 图查询模块
    end
    box rgb(245,245,245) 数据层
        participant D as 发布与任务记录
    end
    U->>P: 查林甲到一号厂房
    P->>A: 提交问题、页面引用与条件
    A->>H: 传入认证身份和请求标识
    H->>D: 读取生效绑定和任务状态
    D-->>H: 返回版本或不可用原因
    alt 无权、停用或版本过期
        H-->>A: 拒绝执行或要求刷新
    else 可以查询
        H->>G: 按当前范围解析两端
        G-->>H: 返回获准对象或歧义
        alt 端点不唯一
            H-->>A: 只询问缺少的端点
        else 已唯一确定
            H->>G: 执行一次双向三跳查询
            G-->>H: 返回路径、边、警告或错误
            alt 超时或权限已经变化
                H-->>A: 返回失败，不展示旧结果
            else 仍可交付
                H->>D: 保存摘要与证据引用
                D-->>H: 返回提交状态
                alt 保存冲突或失败
                    H-->>A: 返回冲突或失败，按原请求核对
                else 保存成功
                    H-->>A: 返回摘要和本次图预览
                end
            end
        end
    end
    A-->>P: 返回结果、补问或错误
    alt 成功且页面版本仍相符
        P-->>U: 显示十七条路径并高亮首条
        U->>P: 选择第三条
        P-->>U: 按本次边标识定位，不再查库
    else 页面已变化或任务未完成
        P-->>U: 保留当前画布并提示原因
    end
```

图据[实际助手调用](../../../aip/copilot/graph.go)、[图模块](../../../foundry/graphreasoning/service.go)和[集成测试](../../../cmd/cognitive/graph_skills_test.go)绘制。统一发布、任务记录及去重为目标设计。图中展示无需调用模型的路径，错误分支包括授权失效、端点歧义、超时和保存冲突。

- 显式条件优先于页面默认值，仍须满足权限和模板限制。手选与文字冲突时要求核对，不静默切换任务。对象同名只显示获准候选，检索失败要报告错误。
- 样例中起点是 `PER-A`，终点是 `ASSET-A`。仅画布且只有两端时返回 0 条，加入 `ORG-A` 后返回 3 条。双向遍历不改变事实边的起终点。
- 同一响应产生回答和画布预览。切换模块、身份、模型包、底稿修订或沙箱时撤销旧任务上下文。等待期间条件变化，迟到的结果不能覆盖新页面。进入沙箱后四项事实技能不可调用。

## 6. 本地计算、持续跟进与外部委派

**执行方式由发布配置和服务端策略决定。** 选择 Qwen、盘古或其他语言模型只影响获准的模型步骤。任务不能自行升级到权限更高的执行器。

| 路径 | 适用于 | 执行不成功时 | 阶段 |
|---|---|---|---|
| 本地 Skill 执行器 | 四项单查目前走原生处理器，目标版本通过已登记函数读取图数据 | 识别失败可手选。图查询失败显示错误，禁止由模型补写路径 | 现有能力，首期统一 |
| AIP Logic 组合函数 | 顺序、分支和结果可预先确定的只读计算 | 缺证返回缺口或失败，结束本次运行。无真实运行器时拒绝发布 | 先迁单查，再验组合 |
| 持续跟进 | 用户明确授权等待材料、到期提醒或等待审批 | 保存受理记录和订阅，唤醒时复核授权与业务事实。未知发送结果先查回执 | 需持久任务、可恢复订阅及真实行动服务 |
| 外部 Agent 执行器 | 目标明确，下一步要依据新证据动态决定 | 未接入、撤权或超出预算就停止委派，不得暗中换模型、换范围或改成本地全库查询 | 可选，单独验收 |

**固定核查。** [关联核查函数](../technical/aip-logic.md#5-用-block-实现一个关联核查函数)将查路径、提取企业、核对持股与互保、查询邻域和汇总编排为一次 `relationshipReview` 调用。内部引用四个函数版本，每个步骤保留证据。任一步截断时注明覆盖范围，不能从路径推断权属。后续若需等补件，由用户另行委托跟进。

**自主调查的例子。** 管理员先登记并探测执行器支持的协议与版本。Cognitive 为本次调查生成受限委派，包含目标、获准步骤、可见字段、时间与步骤预算、失效条件和恢复标识。外部只回传步骤建议和进度事件。每次工具请求都回 Cognitive 重新授权，外部拿不到业务库连接和通用写凭据。未通过数据外发检查时连委派请求都不发送。

- Cognitive 是业务任务状态和证据的权威来源。执行器可保留自身检查点，双方按任务、步骤和事件序号去重，拒收未知来源、乱序覆盖和终态后的回调。
- 缺材料时只保存获准的引用。补齐后核对用户权限、绑定、版本、剩余预算与数据时点。上下文变化时暂停并要求重新发起或确认新范围，不把两次数据视作同一快照。
- 委派中断先查原执行状态，已知安全的只读步骤才可有限重试。执行状态不明时停止并提示核对。停用 DSH 后本地四项仍可用。外部接入细节由[外部执行器设计](07-DeepSeek-Harness集成-生产推理机.md)维护。

## 7. 权限、任务状态与证据

### 操作权限

现有[图请求](../../../platform/transport/handlers_graph_reasoning.go)和[会话请求](../../../platform/transport/handlers_copilot.go)以已认证身份确定数据范围，读取要求 `factory:read`。现有[本体发布](../../../platform/transport/handlers_ontology_design.go)还要求写入权限、发布资格（`factory:publish` 或 `ontology:publish`）和环境支持。拟将技能编辑、试运行、发布、停用及审计查看分别授权，具体权限名称待接口评审。

- 平台管理员控制内置工具和全局策略。租户只能管理本范围内的技能与绑定，组织或工作区只能缩小上级授予的范围。试运行使用操作者本人可查数据，不能借发布人身份执行。
- 发布仅赋予任务被发现的资格。运行时从认证上下文取得租户、组织和用户，结合业务模块检查底稿、对象集、实例和字段权限。客户端传来的节点列表只可缩小范围。自动识别、手选、组合调用、恢复和委派都不能绕过检查。
- 四项技能只读。问「把这些企业保存并共享给全行」时可以提示原页面的操作入口，不能代为写入。技能管理中的发布、下架和授权也只能人工确认，首期不开放对应助手技能，避免助手修改自己的权限。以后涉及 Action 时，由原业务模块重验对象版本、确认人、幂等键和审批条件。

### 页面短查询怎样结束

| 情况 | 任务与用户看到的结果 | 恢复规则 |
|---|---|---|
| 缺少端点或同名 | 等待补参，保留有效的已解析端点 | 用户补充编号后再查。换身份或底稿即失效 |
| 查到、未命中、截断 | 命中与零条都可完成，后者附条件和依据。截断时只做部分交付并注明范围 | 选择第几条复用原结果。变更方向、跳数、授权范围或事实时点产生新查询 |
| 缺少模型或分类失败 | 提示手选，不将模型猜测写成事实 | 手选及明确指令仍使用本地执行器 |
| 超时、依赖失效、返回结构错误、无法核实来源 | 失败并指出步骤，不用上一次成功回答代替 | 保留可修改参数，校验通过后显式重试。零条结果允许没有关系边 |
| 版本过期、撤权或取消 | 拒绝、停止或取消，禁止继续分发结果 | 刷新后按新授权重新发起。已取消任务不能被回调改成成功 |

**任务记录和会话互相引用。** 以「租户、组织、用户、请求标识」防止重复提交并校验请求摘要。同标识不同参数拒绝，同一任务的补参按步骤修订递增。首次受理先登记任务，结束时保存终态和引用。结果提交与会话追加冲突时，可凭原请求核对状态，不能在后台悄悄重跑。重查历史回答须重新鉴权。

每次执行记录发布标识、技能和模板版本、有效参数与范围摘要、调用步骤、耗时、模型参与情况、警告、截断、证据引用和失败原因。涉及人员与企业的摘要按个人业务数据管理，最小化保存，不把原始图、凭据和外发内容混入通用日志。权限失效时不再展示受限历史详情。

沿用[当前回答](../../../aip/copilot/graph_answer.go)中的有限引用，现有个人会话最多保留 24 个关系记录标识，当轮图预览不入历史。目标设计区分**查询依据**和**事实证据**。前者说明查了什么、何时查、是否完整，后者引用实际边、路径和持股计算。没有不可变事实快照时只能追查当时的执行记录，不能保证再次查询得到原结果。

## 8. 结合代码怎样迁移

建议在 `aip` 下增设一个平台级任务运行模块 `aip/harness`。由启动处注入已登记的技能目录与业务工具，沿用[现有依赖方向](../../../scripts/check_layout.py)。`foundry` 负责具体业务、存储与发布，不反向引用 `aip`。首期先做本地执行，第二种执行方式有真实调用方后再抽出共用的执行器接口。

| 位置 | 保留 | 迁移目标 |
|---|---|---|
| [cmd/cognitive](../../../cmd/cognitive/main.go) 与 [platform/transport](../../../platform/transport/handler.go) | 启动装配、认证和请求处理 | 图模块完成资产和求值器装配后登记工具。创建一份只读版本目录，分别注入原推理入口和全局助手。两边只看各自获准的子集 |
| [aip/skill](../../../aip/skill/engine.go) 与 [资源登记](../../../cmd/cognitive/business_resource_wiring.go) | 原生处理器、结构化步骤、证据、就绪状态 | 按作用域、ID、版本解析，区分声明、可运行和已投放。构建不可变执行快照后切换，禁止在线直接改写运行中的映射 |
| [aip/copilot](../../../aip/copilot/service.go) 与 [图技能](../../../aip/copilot/graph.go) | 会话、模型分类、历史隔离与摘要 | 把通用发现、补参、调度、记录移到任务运行模块。删除图专用的 `skill.NewEngine()` 和固定版本。处理器注册独立于包加载，避免 `RegisterExplicit` 与同名 YAML 重复注册 |
| [图查询](../../../foundry/graphreasoning/query.go) 与 [模板发布](../../../foundry/ontologydesign/publish.go) | 原算法、模板预检、草稿和发布权限 | 在启动处接入兼容检查。图适配器保留消歧、参数映射和结果解释。服务端按调用身份生成受限请求，替代在普通参数中传 `graphCall` 的做法 |
| [本体智能体](../../../web/src/fde/components/OntologyHarnessAgent.vue) 与 [页面上下文](../../../web/src/fde/composables/graphCopilot.ts) | 替代原 `Cognitive Copilot`、展示 Cordis 执行轨迹、现场注入与画布联动 | 统一对接 `/api/cognitive/dsh/agent/*`，由真实 `@deepseek-ai/dsh` AgentLoop 调度受控 Ontology MCP 工具与编译后的 `SKILL.md` 技能包 |
| [AI 编排](../../../web/src/fde/views/AiOrchestrationView.vue) | 现有导航入口（目录优先双态） | 作为业务委托契约建模与 DeepSeek Harness 编译台：知识与委托契约留在本体平台，通过服务端转换器确定性编译输出 `dsh.config.json`（Cordis 插件树）与 `dsh-goal.contract.json` |

### 8.1 知识契约在本体平台、执行交给 DeepSeek Harness 的编译器架构

2026-12-25 架构修正决议：**Cognitive 不自研智能体运行时（不自建 Agent Loop、Session 记忆、长任务调度器或死循环状态机），智能体执行载体统一采用 DeepSeek Harness（`@deepseek-ai/dsh` / Cordis 微内核）**。同时，企业业务知识、执业规程与委托契约**绝不外流到外部脚本**，而是 100% 作为强类型契约元数据沉淀在 Cognitive 本体平台，经服务端契约编译器（`core/aip/dshcompiler`）确定性转换为 DSH 运行包：

| 层级 | 代码位置 | 核心职责与权限边界 | 状态 |
|---|---|---|---|
| **本体闭包与工具协议门禁** | [ontology/archguard_test.go](../../../ontology/archguard_test.go) · [aip/llm](../../../aip/llm) | 1）在 `go test` 中机械校验 `ontology/...` 传递依赖闭包白名单与领域叶包零存储耦合；2）`SanitizeToolSchema` 与 `PrepareToolSchemaForWire` 拦截根级 `oneOf/anyOf/allOf`、保留属性原序并消除全 `DeferLoading` 工具面错误；3）`TokenUsage.WithCanonicalTotal` 与 `HasTextualToolAttempt` 提供统一计量与伪造 `<tool_call>` 文本检测 | **Implemented**（`AC-HARNESS-H0-PROTOCOL`） |
| **Cognitive → DSH 契约编译器与回调边界守卫** | [aip/dshcompiler](../../../aip/dshcompiler) · [aip/skillplaybook/runtime.go](../../../aip/skillplaybook/runtime.go) · [platform/transport/handlers_dsh.go](../../../platform/transport/handlers_dsh.go) | 1）`CompileSkillBundle`（`GET/POST /api/cognitive/skills/{id}/dsh-bundle`）将本体技能契约、OAG 认知读取原语与锁定版本的 `Function` 编译为标准 DSH 技能包（`SKILL.md` + `manifest.json` + Cordis `dsh-mcp.patch.json`），零公式副本、零直写工具；2）`CompileTaskBundle`（`POST /api/cognitive/dsh/compile-task`）支持 `oag://`、`skill://`、`function://`、`logic://`、`action://` 契约 URI，校验模型绑定（禁止 `auto/latest` 浮动路由）与本体工具存在性，编译输出 `dsh.config.json` 与 `dsh-goal.contract.json`（强制 `can_auto_submit = false`）；3）`IsForbiddenAdminOrWriteTool`、`MCPToolRuleMatches`（双下划线服务边界）与 `ScopedContextBinding`（每次被 DSH 回调时实时复核授权与截断状态）守住服务端数据与审批门禁 | **Implemented**（`AC-DSH-COMPILER-CONTRACT`） |
| **OAG 认知访问图谱双通道向 DeepSeek Harness 统一供给** | [ontology/oag](../../../ontology/oag) · [foundry/oag](../../../foundry/oag) · [foundry/osdk/scope.go](../../../foundry/osdk/scope.go) · [aip/osdk/mcp.go](../../../aip/osdk/mcp.go) · [platform/transport/handlers_dsh_agent.go](../../../platform/transport/handlers_dsh_agent.go) | 在平台内驻本体智能体（`POST /api/cognitive/dsh/mcp`）与对外 OSDK 应用网关（`POST /api/osdk/v2/apps/{appId}/mcp`）统一收敛为 **4 类本体受控原语**：1）**OAG 认知图谱与双线证据底座**（`oag_schema_query`、`oag_object_query`、`oag_graph_traverse`、`oag_evidence_explain`——强制注入调用方租户与 `agent_default` 仅活跃事实隔离，保留 `exact_properties` 精确分/基点整数字符串、原件 `document_id`/`locator` 双线溯源及 `relation_evidence_missing` 缺证告警；OSDK 侧严格按 `objects:read` 与 `evidence:read` 权限裁剪应用可见子图与原件引用）；2）**确定性函数平面**（`query_<function_id>`）；3）**确定性规则平面**（`rule_<rule_id>`）；4）**受控行动提案预检平面**（`validate_<action_id>`，`0` 自动提交） | **Implemented**（`AC-DSH-ONTOLOGY-AGENT`） |
| **DSH Cordis 本体智能体运行时与 MCP 驻留桥接** | [aip/dshbridge](../../../aip/dshbridge) · [platform/transport/handlers_dsh_agent.go](../../../platform/transport/handlers_dsh_agent.go) · [tools/deepseek-harness/ontology-agent.mts](../../../tools/deepseek-harness/ontology-agent.mts) · [tools/deepseek-harness/server.mts](../../../tools/deepseek-harness/server.mts) | 1）由 Go `dshbridge.Supervisor` 自动拉起并监督本机回环 `@deepseek-ai/dsh`（`AgentLoop` + `SessionStore` + `SkillRegistry` + `SkillFileSystem` + `toolSkill`）进程，不挂载 `dsh-tool-bash` 与文件写入工具；2）单轮签发短效会话令牌对接 `POST /api/cognitive/dsh/mcp`；3）前端由 [OntologyHarnessAgent.vue](../../../web/src/fde/components/OntologyHarnessAgent.vue) 全面替换原 `Cognitive Copilot`，在契约面抽屉与 Cordis 执行轨迹中显式区分 `OAG`、`SKILL`、`MCP` 三类受控步骤及待审批行动提案；4）[reasoning.mts](../../../tools/deepseek-harness/reasoning.mts) 保留单次受控模型候选核验 | **Implemented**（`AC-DSH-ONTOLOGY-AGENT`） |

**前后端编译交付核对：**
- **技能工作台（[SkillBoundaryStudio.vue](../../../web/src/fde/components/logic-review/SkillBoundaryStudio.vue)）**：一屏闭环维护技能消歧/拒止护栏与锁定函数版本，右侧同时提供「契约联调实测」与「DSH 技能包产物（`SKILL.md` / `manifest.json` / `dsh-mcp.patch.json`）」在线编译与下载。
- **AI 编排（[AiOrchestrationView.vue](../../../web/src/fde/views/AiOrchestrationView.vue)）与开发者控制台（[DeveloperConsoleView.vue](../../../web/src/fde/views/DeveloperConsoleView.vue)）**：统一将运行时目标指向 `@deepseek-ai/dsh`，直接输出绑定当前应用最小权限范围与契约哈希的 Cordis MCP 挂载配置及 `dsh-goal` 目标契约。

### 哪些改动需要开发

目前 [`graphHandler.Execute`](../../../aip/copilot/graph.go) 会核对技能 ID 和图模式，处理器又从内部参数中取出整份 `graphCall`。因此复制技能声明、换个 ID 仍无法运行。迁移时先把四种只读操作登记为函数，技能工具引用函数版本。宿主按技能版本、固定模式和参数上限检查每次请求。复制技能只复制声明，必须重新取得工具授权。新的业务算法仍由工程团队开发和部署，不能用自然语言描述代替实现。

### 分期和退路

1. **P0a · 统一发现。** 盘点已有 YAML 包和四个图处理器。为四项补正式声明、角色与绑定，对比新旧可用清单和解析出的参数。沿用旧入口执行一次，避免对真实数据做双份查询。其他已有技能不自动进入全局助手。
2. **P0b · 统一执行。** 先迁移 K01 和 K02，再迁移带模板的 K03 和 K04。按租户切换，适配原总览和会话返回。保留原 `skill ID + preset ID`。旧客户端未提供足够版本信息时要求刷新。切换失败可退回兼容执行路径，前提是仍执行当前撤权和版本检查，否则关闭助手查询，保留 SaaS 页面。
3. **P0c · 统一发布。** 在服务端完成不可变快照、绑定发布、审计及重启恢复。验证新增循环持股模板、撤销授权和回滚。全部租户迁移并通过验收后移除旧注册与硬编码表单分支。
4. **P1 · 组合执行。** 先核验固定计算的证据和失败语义。用补件跟进独立验证跨天恢复、取消和对账。可选外部委派另行验收，均不阻塞四项本地查询。

## 9. 验收清单与待评审决定

验收数据为[授信合成样例](../../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml)。下表的「基线通过」指现有代码的定向测试。统一运行时、发布、恢复和外部委派仍须在实施后另测。试运行和验收均使用真实业务处理器，不允许用固定回答替代查询。

| 验收 | 操作与必须一致的结果 | 本次核对 |
|---|---|---|
| 四项技能同源 | 在同一授信样例和可读范围内，手选和自然语言的结果分别与原查询对照。比较有序路径、节点、边、穿透、环、警告与截断。林甲一跳含 4 个对象、5 条关系 | [基线通过](../../../cmd/cognitive/graph_skills_test.go)，无模型。迁移后还要重跑 |
| 补参与数据边界 | 只说林甲则补终点，青川重名需选编号。空画布不查全库，只有两端得到 0 条，加入中间企业后 3 条。跨租户、过期版本和无权限请求均不能返回图 | 基线通过。撤权与响应并发另测 |
| 页面与模板 | 输入框查路径，选第 3 条不重复查询。关闭模板授权，存草稿时仍可调用，发布后只移除对应入口 | 已有[浏览器回归](../../../scripts/verify-graph-reasoning.mjs)，本次核对脚本。统一发布待测 |
| 新增第五个任务 | 仅发布循环持股模板，四个实现产生五个入口。模板同名时明确选择，手选与自动使用相同模板。错误依赖不能上线 | 待实现。现有[多个环模板按 ID 解析](../../../foundry/graphreasoning/service_test.go)测试通过 |
| 发布与重启 | 两人同时发布同一修订只成功一次。重复请求不生成新版本。切换失败保留原版，重启后重新核对依赖。回滚不得重开已撤权模板 | 待实现，在隔离 Supabase 服务中验证 |
| 失败与取消 | 在隔离环境中取消在途查询、切底稿或撤销资格，旧响应不得覆盖新画布。超时显示失败，结果截断显示部分完成 | 待实施后验证全部分支 |
| 持续跟进 | 不启用 DSH，确认一笔收件提醒后重启。重复收件和到期信号只产生一次通知。取消后案卷状态不变 | 待实现，须核对真实通知回执 |
| 可选执行器 | 停用 DSH 后四项照常工作。委派恢复重新鉴权，重复回调只记录一次，无权的步骤不能执行 | 当前四项基线不依赖 DSH。外部委派待联调 |

复核当前基线可在 `core` 运行以下命令。测试创建临时合成库，使用实际请求处理和图查询。技能加载测试同时覆盖原有 YAML 入口。

```sh
go test -count=1 ./cmd/cognitive ./foundry/graphreasoning ./aip/skill \
  -run '^(TestGraphReasoningCredit|TestModelDrivenReasoningPresets|TestDeclaredCreditPresetsMatchLegacy|TestMultipleCyclePresetsResolveByID|TestLoadPacks|TestEngineMatch)$'
```

**建议本轮评审确定三项取舍。**

1. **谁能把模板开放给助手。** 建议由技能发布人先授权某页接收哪类模板，本体发布人在这个范围内显式开放具体模板。超出已授权类别需要补发绑定。
2. **新版本是否自动覆盖所有页面。** 建议技能版本按页面显式升级，模板内容随模型包生效。这样业务人员调整阈值只发布一次，平台调整输入和输出时可以逐页迁移。
3. **是否立即部署 DSH。** 建议用「不改助手代码上线第五个分析入口」作为首期完成标准。等确有自主调查需求且验证逐次授权、会话隔离和真实回传后，再决定外部执行器是否进入生产。
