---
title: Palantir 两段视频对 Cognitive 产品的借鉴分析
status: Draft
version: v1.0
designed_at: 2026-08-02
last_updated: 2026-08-02
scope: 产品借鉴
---

# Palantir 两段视频对 Cognitive 产品的借鉴分析

## 0. 研究范围与证据说明

本报告合并分析两段 Bilibili 视频：

1. 《19分钟揭秘 Palantir Agent 和 Ontology 如何交互》
2. 《15分钟解读 Palantir 本体设计原则和行业实践分享》

报告目的不是复述视频，而是回答：**这些方法对 Cognitive 产品世界有什么可落地的借鉴？**

证据分三类：

- **视频证据**：来自 Whisper 原始转录，原文不修改；由于自动转写存在 `Planetier / Parentier / OnTorch / Contacts / Gumless` 等误识别，正文分析统一校正为 `Palantir / Ontology / Context / Governance`。
- **产品事实**：来自 `cognitive-document`、`cognitive-ontology`、`cognitive-backend`、`cognitive-solutions` 的现行文档与代码。
- **分析判断**：由上述两类证据推导，明确标为“判断”或“建议”，不冒充视频作者或 Palantir 官方观点。

> 重要限制：两段视频是第三方讲解，不等同于 Palantir 官方产品文档。本报告把它们作为外部方法论输入，不把视频表述直接当作官方事实。

原始附件见：

- [视频一原始 TXT](原始转录/19分钟揭秘Palantir%20Agent和Ontology如何交互.txt)
- [视频一原始 SRT](原始转录/19分钟揭秘Palantir%20Agent和Ontology如何交互.srt)
- [视频二原始 TXT](原始转录/15分钟解读Palantir%20本体设计原则和行业实践分享.txt)
- [视频二原始 SRT](原始转录/15分钟解读Palantir%20本体设计原则和行业实践分享.srt)

---

# 一、核心判断

## 1.1 最值得借鉴的不是“再做一个本体模块”，而是建立统一的 Agent 运行契约

两段视频合起来讲了两件事：

1. 如何把业务世界建模成对象、关系、规则、动作；
2. 如何让 Agent 在受控范围内读取、判断、执行并留下审计记录。

视频一的核心表达是：

> “Agent是不直接訪問底層數據庫表的，也不自由掃描完整的ontology schema……通過ontology暴露的對象、關係、上下文、函數、動作等等，來完成跟業務的交互。”  
> ——视频一原始转录第 10—14 行

> “ontology就是企業、業務、世界受治理的語意接口……Agent就是通過自然語言使用這些接口的操作語言。”  
> ——视频一第 16—18 行

**产品判断：**Cognitive 现在并不缺 Entity、Relation、Logic、Action、Capability、Orchestration、OAG、Trace 这些构件；真正缺的是把它们收敛成一条面向 Agent 的、贯穿产品全域的运行契约。

建议把统一链路定义为：

```text
用户/事件
  → Runtime Envelope（身份、租户、角色、场景、对象、版本、预算）
  → Context（系统确定性装填）
  → Query（Agent 在许可范围内探索）
  → Logic（确定性规则/模型/专业函数）
  → Action（业务语义意图）
  → Approval / Dispatch / Execute / Verify
  → Evidence + Trace + Audit
  → 飞轮治理
```

这条链路应成为 Cognitive 的产品主线，而不是继续让“问答、业务能力、编排、行动、溯源、权限”分别成为互不相识的功能页。

## 1.2 Cognitive 不宜简单照搬“Ontology = Agent OS”的口号

视频说：

> “你可以把ontology理解為就是Agent的操作系統，Agent OS。”  
> ——视频一第 18—19 行

这句话适合解释价值，但不宜成为我们的精确架构定义。Cognitive 的现有分层已经明确：

```text
Cognitive Ontology：业务世界、事实、关系、语义与访问原语
Cognitive Backend：采集、推理、事理、能力、编排、治理
DinTalClaw：LLM、Tool、Skill、会话、运行时与用户入口
```

因此更准确的产品定位应是：

> **Cognitive 是数智员工可理解、可操作、可追溯的受治理业务世界；DinTalClaw 是使用这个业务世界完成任务的智能执行运行时。**

Ontology 不是整个操作系统，而是其中最稳定的**业务语义内核与操作边界**。这样既能吸收 Palantir 的“operational layer”思想，又不破坏我们已经确立的 LLM 归 Claw、Ontology 零框架依赖等架构边界。

## 1.3 我们的构件成熟度高于产品闭环成熟度

当前产品已经具备：

- 声明式 `OntologyModel`：Entity、Relation、Logic、Policy、Action、Capability、Orchestration、BusinessResource 等；
- OAG：对象查询、关系查询、邻域、多跳遍历、Schema 查询、联邦取数、部分结果语义；
- Capability Context View：include/exclude/computed/PII policy 声明；
- LogicEngine：确定性、推理、混合规则与冲突裁决；
- ActionGate：hard block、approval required、precondition；
- Orchestration：block I/O、上下文隔离、写门禁；
- Solution：领域发布、Procedure、Orchestration、Pipeline、Policy、View、Tool、Skill 的组合交付；
- Trace、Provenance、Audit、ActionLog、RuleTrace 等追溯构件。

但当前仍存在几个关键断点：

1. `/api/ask` 接收了登录用户的 `tenant_id`，但 `AskService` 调用 `reasoning.Engine.Ask(ctx, req.Query)` 时未把租户约束传入查询计划；
2. 通用 Chat fallback 可以在不经过 OAG 证据链时直接回答；
3. Capability Context 声明了 `exclude` 和 `pii_policy`，当前 Context Projector 只处理 `include`，没有看到排除与脱敏执行；
4. Action 未在 `action_contracts` 声明时，当前代码是“默认允许”；
5. ActionExecutor 目前只做到 `intent_recorded`，真正 Skill 调用、业务写回和执行后证据闭环尚未接通；
6. 本体级 RBAC、authorization snapshot、policy revision 在 PRD 中明确仍是 Gap；
7. OAG 的 `evidence_lookup`、`explain` 当前返回 unsupported。

所以，借鉴重点不是继续增加元模型，而是把这些断点闭合。

---

# 二、两段视频与 Cognitive 产品世界的对应关系

| 视频方法 | Cognitive 当前对应 | 当前状态 | 产品判断 |
|---|---|---|---|
| Semantic Elements：对象、属性、关系 | `EntityTypeDef`、`PropertyDef/FeatureDef`、`RelationDef` | 已具备且支持多模态、时态、联邦绑定 | 已超过视频概念层，应保持 |
| Kinetic Elements：Function、Action | `LogicDef`、`PolicyDef`、`ActionDef`、Skill/Tool | 构件已具备，产品分类仍需统一 | 需要明确谁判断、谁执行、谁写回 |
| Context Layer | `CapabilityDef.ContextView`、Workbench Context | 场景能力内有声明，但通用 Ask 未统一 | 应上升为全局 Runtime Envelope + Context Profile |
| Query Layer | OAG、Reasoning Planner、`business_graph_query` | 查询原语较完整 | 应强制身份、租户、版本、预算由系统注入 |
| Logic Layer | LogicEngine、deterministic/reasoning/hybrid、Policy | 较完整 | 不让 LLM 自由计算是正确方向 |
| Action Layer | ActionGate、ActionExecutor、Orchestration WriteGate | 门禁有，执行闭环未接通 | 需建立完整动作状态机与执行回执 |
| Governance Layer | OIDC、租户、Scope、Trace、Audit、Evidence | 分散存在，未贯穿 | 当前最大产品缺口 |
| Domain-first | DomainRelease、Solution、Entity/Relation/Logic | 已具备 | 需要在建模体验中强化“先业务、后数据” |
| DRY | 领域发布、公共契约、Interface | 有结构基础 | 缺重复语义检测与治理 UX |
| Open/Closed | YAML 权威、Proposal、SwitchActive、版本化发布 | 已具备且较强 | 需要扩展包和影响分析产品化 |
| Composition over inheritance | Interface、Solution 组合、Capability/Orchestration | 有基础 | 应避免深继承，强化接口与组合 |
| Golden Hammer | Pipeline/Action/Skill/Tool 等多类构件 | 类型较多但边界易混 | 应建立统一选择规则 |
| Action proliferation | ActionDef、Capability action contracts | 可表达，但缺设计检查 | 应按业务操作合并，不按 CRUD 字段拆分 |
| Time Machine | ModelVersion、DomainRelease、事实时态 | 已有版本构件 | 版本应是对象历史，不应复制类型 |
| Naming debt | Dictionary、术语、alias、domain_ref | 已具备 | 需要命名门禁和语义重复检测 |

---

# 三、对产品的具体借鉴

## 借鉴一：把“五层交互”固化为产品级 Runtime Contract

### 视频证据

> “Agent Entourage的交互，我們可以分成五層來理解。”  
> ——视频一第 67—68 行

随后分别列出 Context、Query、Logic、Action、Governance（视频一第 69—97 行）。

### 我们的现状

这五层在代码中都能找到对应构件，但属于不同模块：

- Context：`schema.CapContextViewDef`、`CapabilityEngine.projectContext`；
- Query：`reasoning.Planner`、`oag.Service`；
- Logic：`cognitive.LogicEngine`；
- Action：`CapabilityEngine.EvaluateAction`、`ActionExecutor`；
- Governance：OIDC Principal、OAG Scope、Lineage、ActionLog。

### 产品借鉴

新增一个产品级概念：**Agent Runtime Contract（数智员工运行契约）**。它不是新元模型页面，而是 Solution/Scenario 在运行时编译出的统一契约，至少包含：

```yaml
runtime_envelope:
  tenant_ref: verified_token
  principal_ref: verified_token
  role_refs: verified_token
  solution_release: solution://...@...
  ontology_release: domain://...@...
  scenario_ref: scenario://...
  focus_objects: []
  context_profile: context://...
  query_scope:
    entity_types: []
    relations: []
    max_depth: 3
    limit: 50
    evidence_required: true
  logic_scope: []
  action_scope: []
  tool_scope: []
  write_policy: deny_by_default
  trace_id: system_generated
```

每次 Agent 运行都必须有这个 Envelope。它决定 Agent 看见什么、能查什么、能调用什么、能修改什么，并把一轮运行绑定到同一个 Trace。

### 产品价值

- 把分散的五层能力变成一个可解释的运行整体；
- 让不同 Solution、角色、场景拥有不同业务世界，而不是共享全量 Schema；
- 为外部 Agent、Claw、页面内 Agent 提供同一执行边界；
- 后续可生成“为什么 Agent 看到了这些、为什么不能做那件事”的解释。

**优先级：P0。**

---

## 借鉴二：严格区分“系统确定性 Context”与“Agent 主动 Query”

### 视频证据

> “Context……系統都幫你一些背景知識準備好，這是確定性觸發的，每條消息都會自動執行，不需要LM判斷。”  
> ——视频一第 100—109 行

> “確定性的你走Contacts，允許Agent進行一些探索的，你叫做Query Layer。”  
> ——视频一第 310—313 行

### 我们的现状

`CapabilityDef.ContextView` 已能声明 include、exclude、computed、PII policy，这是很好的基础。但当前通用 `/api/ask` 主要从自然语言意图直接规划 OAG 查询，没有一个统一的、由系统先装填的 Context Profile。

更重要的是，HTTP Handler 虽然把 token 中的租户写入 `AskRequest`，`AskService` 目前只把租户用于 QA 索引和 AgentOps 上报，调用推理引擎时仍是：

```go
result, err := s.engine.Ask(ctx, req.Query)
```

而 OAG 的租户过滤语义是：请求租户为空时允许读取任意租户实体。这个组合构成明确的跨租户风险，应优先整改。

### 产品借鉴

Context 不能是“多塞一些 Prompt”，而应成为可编译、可审计的 Context Profile：

1. **身份 Context**：tenant、org、role、permission，必须来自验证后的 token；
2. **页面 Context**：用户当前打开的业务对象、任务、场景、时间范围；
3. **场景 Context**：Solution/Capability 声明的必需对象、政策、指标、规则摘要；
4. **文档 Context**：只放与当前问题相关的片段，必须带 evidence ref；
5. **函数 Context**：高频复合视图由确定性函数生成，不交给 LLM 临时拼接。

Query 则只负责 Envelope 允许范围内的临时探索。

### 红线

- tenant、role、permission、model release 不得由 Prompt、请求正文或 LLM Tool 参数提供；
- Agent 不得自己扩大 Query Scope；
- Context 的 `exclude` 和 `pii_policy` 必须在投影阶段真实执行，不能只停留在 YAML 声明；
- OAG 业务查询应拒绝空 tenant，而不是把空值解释为全局可见。

**优先级：P0。**

---

## 借鉴三：坚持 Agent 不直碰数据库，把 OAG 建成唯一业务读取面

### 视频证据

> “Agent是不直接訪問底層數據庫表的。”  
> ——视频一第 10 行

> “他查的是On-Torch與一對象和關係，而不是去寫一個Circle；Agent面對的是訂單、倉庫，而不是直接的表和字段。”  
> ——视频一第 213—218 行

### 我们的现状

这一点我们已经做对：

- `cognitive-backend/README.md` 明确“不绕 Registry”，实例通过 OAG `business_graph_query` 取数；
- 认知中心文档明确 L1 通过 OAG 读取，不直读 Registry；
- OAG 已支持对象、关系、邻域、多跳、Schema、联邦绑定、生命周期、租户、深度、数量、时态、一致性与部分结果策略。

### 产品借鉴

不需要重新设计，应把这一架构优势产品化：

1. 所有面向 Agent 的数据工具统一走 OAG/OSDK，不出现 SQL、表、JSON path；
2. UI 的“推理过程”显示业务对象查询计划，不显示底层数据库方言；
3. 外部 Agent 只拿到受控的 Query/Action Contract，不拿 Registry、数据库或任意图查询权限；
4. 联邦查询必须如实返回 partial、warning、freshness、consistency；
5. Evidence 与 Explain 未实现时明确 Gap，不能伪装成“有依据”。

### 产品表达

对用户不是说“Agent 会调用 OAG”，而是：

> **数智员工只在企业授权的业务世界中工作，它看到的是事项、部门、政策、指标和关系，不是后台表和字段。**

**优先级：P0（原则固化），实现基础已具备。**

---

## 借鉴四：Ontology 必须是“可操作业务世界”，不能退化为知识图谱或数据目录

### 视频证据

> “ontology不就是一個知識圖譜或者說數據結構的一種形式嗎？但它其實是一個operational layer……把底層技術資產翻譯成業務語言的一個操作層。”  
> ——视频一第 20—27 行

> “不是簡單把一個表換了一個名字叫做本體而已，而是把企業的名詞、關係、規則、動作、權限，都放到了一個受治理的一個語意層裡面。”  
> ——视频一第 59—65 行

### 我们的现状

我们的 `OntologyModel` 已经不只是图：它包含 Entity、BusinessResource、StorageBinding、Relation、Logic、Policy、Action、Event、Interface、Capability、Orchestration、Provenance 等。

但是前端产品仍容易把企业本体理解成“定义库 + 对象浏览 + 事实图谱”。如果用户只能建对象、看关系、查事实，就会把本体再次用成数据目录或知识图谱。

### 产品借鉴

企业本体中的每个业务对象详情，都应能回答六个问题：

1. **它是什么**：业务定义、身份、属性、关系；
2. **它从哪里来**：数据来源、映射、证据、时效；
3. **它现在是什么状态**：可信事实与业务状态；
4. **围绕它能判断什么**：Logic、Policy、Function；
5. **围绕它能做什么**：Affordance、Action、审批要求；
6. **做过什么**：CapabilityRun、RuleTrace、ActionLog、Audit。

企业本体首页也不应只展示对象数量，而应展示：

```text
业务对象覆盖 → 可回答问题 → 可执行行动 → 受控边界 → 运行证据 → 待治理缺口
```

**优先级：P1。**

---

## 借鉴五：领域驱动建模必须进入产品流程，而不是只写进方法论

### 视频证据

> “我們要基於業務領域來構建本體……本體論建模的是真實世界，而不是基於原數據直接來建模。”  
> ——视频二第 11—14 行

> “記住這個順序，我們從領域開始，然後接著到模型，然後接到數據。不要反過來說，我一開始有什麼數據，我就直接把它去建模型。”  
> ——视频二第 22—23 行

### 我们的现状

我们已经有 DomainRelease、Solution、EntityType、Relation、Logic、Policy、Action，以及“领域是治理边界字段”的产品立场；企业本体 PRD 也要求 AI 辅助设计从 design brief 和多类依据出发，而不是空白画布。

### 产品借鉴

AI 辅助设计和对象定义流程应固定为：

```text
业务任务/问题
  → 识别业务对象与业务边界
  → 建立身份、关系、状态和规则
  → 定义可回答问题和可执行行动
  → 最后绑定来源、字段、查询视图和存储
```

产品校验应拒绝以下反模式：

- 以表名直接生成 EntityType，未说明业务身份；
- 把客户、部门、事项等独立业务对象压成主对象的字符串属性；
- 对象只有来源映射，没有业务定义、关系或消费场景；
- 从数据库 CRUD 反推 Action；
- 把行业流程硬编码到平台代码，而不是 Solution/Domain 声明。

对于政府产品，建模入口应使用“事项、来文、任务、责任单位、政策依据、办理状态、督办节点”等业务语言，而不是把“表、字段、接口”放在第一层。

**优先级：P1。**

---

## 借鉴六：把 DRY、开放封闭和组合优于继承变成模型体检能力

### 视频证据

> “每一個概念只存在一個規範化的表示……一次是巧合，兩次是模式，三次就必須要重構了。”  
> ——视频二第 45—50 行

> “核心的模型上線驗證之後就應該鎖定起來了，新需求要通過擴展來添加，而不是直接往核心裡面的object去塞字段。”  
> ——视频二第 86—91 行

> “第四條原則叫組合優於深層次的繼承。”  
> ——视频二第 123 行

### 我们的现状

- YAML/Domain Release 为权威、Proposal 审批、SwitchActive 原子换 Snapshot，已经很好地支持了“已发布核心稳定、变更受控”；
- Interface、Solution 组合、领域锁定提供了组合基础；
- `modelcheck` 已有结构校验，但产品上仍缺少语义重复、上帝对象和 Action 碎片化的体检结果。

### 产品借鉴

在模型体检中增加五类设计级检查：

1. **重复对象候选**：同义名、相似身份字段、相似关系结构；
2. **重复属性候选**：不同对象重复维护同一事实，是否应改为关系或对象引用；
3. **上帝对象预警**：属性过多、空值率高、跨领域 owner 过多、变更影响面过大；
4. **深继承预警**：优先建议 Interface/组合；
5. **Action 碎片化预警**：大量单字段 CRUD Action 应合并为业务操作。

这些检查应输出“候选 + 证据 + 影响”，由 FDE/DataArchitect 确认，不能由 AI 自动重构生产本体。

**优先级：P1。**

---

## 借鉴七：统一 Function、Logic、Action、Pipeline、Orchestration、Skill、Tool 的产品语义

### 视频证据

> “需要人工判斷的，我們就把它寫成action；需要批量轉化的，我們就寫成pipeline；需要事件來驅動的就寫成automation；跨對象實時計算的，我們可以寫成function。”  
> ——视频二第 228—239 行

### 我们的现状

Cognitive 的构件更丰富，但用户容易混淆：Logic、Policy、Action、Capability、Orchestration、Pipeline、Procedure、Skill、Tool 都可以“做事情”。如果不统一产品语义，就会形成另一种 Golden Hammer：什么都叫 Skill，或什么都塞进 Orchestration。

### 建议的统一边界

| 构件 | 产品问题 | 核心边界 |
|---|---|---|
| Query | 要知道什么？ | 只读业务世界，不产生业务变更 |
| Logic | 如何判断？ | 规则/推理，输出判断，不直接写事实 |
| Policy | 什么允许、禁止、需审批？ | 治理裁决，不承担执行流程 |
| Function | 如何专业计算？ | 确定性/模型计算，结构化输入输出 |
| Action | 要改变什么业务状态？ | 业务语义意图，不等于脚本或 CRUD |
| Pipeline | 如何批量转换数据？ | 数据形态转换、抽取、校验、入库管线 |
| Orchestration | 多步任务如何协同？ | 串联 block、处理失败与写门禁 |
| Skill | 数智员工如何完成一个可复用任务？ | 运行时执行方法，可调用 Tool/Query/Action |
| Tool/MCP/API | 通过什么技术端口执行？ | 技术资源，不拥有业务语义 |
| Event/Trigger | 什么时候启动？ | 事件驱动与自动化入口 |

### 产品落点

- 资源目录展示 Skill/Tool/MCP/API，但不把它们当业务实体；
- 企业本体定义 Logic/Policy/Action；
- 业务编排组合 Action/Pipeline/Skill；
- Solution 锁定上述资源的版本组合；
- Agent Runtime Contract 决定本轮可用集合。

**优先级：P0（产品词汇和边界），P1（UX 与校验）。**

---

## 借鉴八：Action 必须“默认拒绝”，并建立执行后的验证闭环

### 视频证据

> “高風險操作……需要用戶進行確認……低風險的操作，就會自動檢測出發。”  
> ——视频一第 363—381 行

> “執行前向用戶去確認一些模糊的指令……寧可多問一句，也不在不可逆的操作上去犯錯。”  
> ——视频一第 390—397 行

### 我们的现状

我们已经有：

- `hard_block`；
- `approval_required`；
- `allowed + preconditions`；
- `EvidenceOnExecute` / `ApprovalEvidence`；
- ActionLog。

但当前代码对未在 `action_contracts` 声明的动作返回：

```text
Allowed: true
Verdict: not_declared
Reason: 动作未在能力契约中声明，默认允许
```

这与企业级“受治理行动”的方向相反。此外，ActionExecutor 明确只记录 `intent_recorded`，并未真正执行 Skill 或写回业务事实。

### 产品借鉴

#### 1. 改为闭合世界

```text
未声明 Action → denied_not_declared
已声明 hard_block → blocked
已声明 approval_required → awaiting_approval
已声明 allowed 但前置条件不足 → held / prompt_user
已声明 allowed 且条件满足 → dispatchable
```

#### 2. 建立完整状态机

```text
proposed
  → gated
  → awaiting_clarification / awaiting_approval
  → approved
  → dispatched
  → executing
  → executed
  → verified
  → completed
  ↘ failed / compensated / cancelled
```

`intent_recorded` 不能在 UI 上显示为“已执行”。只有拿到 Runtime 执行回执、业务写回结果和规定证据，才能进入 `executed/verified`。

#### 3. Action 设计围绕业务操作

不要把“修改标题、修改状态、修改负责人”分别做成 Action；应按业务语义设计“转交办理、发起督办、补充材料、变更承办单位、生成分析报告”等操作，并在 Action 内定义输入、前置条件、影响、审批和证据。

**优先级：P0。**

---

## 借鉴九：Governance 不是一个页面，而是贯穿 Context、Query、Logic、Action 的执行约束

### 视频证据

> “Gumless Layer……它不是單純的一步，而是貫穿前面全部四層的約束機制。”  
> ——视频一第 398—401 行

> “不是被告知不能說，而是根本接觸不到。這是從架構層面解決的問題。”  
> ——视频一第 445—450 行

### 我们的现状

已有 OIDC、TenantID、OrgID、Role、Permission、OAG Scope、生命周期过滤、ActionGate、Trace/Audit；但企业本体 PRD 已明确：本体级 RBAC、authorization snapshot、policy revision 尚未实现。

此外，当前推理链中角色和权限没有进入 OAG Query 计划，Context 的 exclude/PII policy 也未见真正执行。这说明 Governance 仍是“散落的构件”，不是贯穿式约束。

### 产品借鉴

建立统一 `Authorization Snapshot`，在一次 Agent Run 开始时冻结：

```text
principal + tenant + org + roles + permissions
+ ontology release + solution release
+ context visibility
+ query scope
+ function/logic scope
+ action scope
+ tool scope
+ data masking policy
+ retention/audit policy
```

所有层共享同一 Snapshot：

- Context 装填时裁剪和脱敏；
- Query 生成时限制对象、字段、关系、深度、数量；
- Logic 调用时限制专业函数；
- Action 裁决时限制动作、审批人和写入对象；
- Trace 展示时再次按权限脱敏。

权限不是在回答或执行之后再检查，而是在“世界对 Agent 可见之前”就完成裁剪。

**优先级：P0。**

---

## 借鉴十：反幻觉应通过结构和证据门禁实现，不靠 Prompt 提醒

### 视频证据

> “不是說寫一條Prompt說你不要編造數據就OK了……三層疊加之後，Agent對營收這件事情……根本接觸不到。”  
> ——视频一第 424—450 行

### 我们的现状

好的基础包括：

- OAG 返回结构化事实；
- LogicEngine 把专业判断交给规则/函数；
- Orchestration 的 LLM block 只看到自己的 input + context_view；
- AnswerView 声明“引擎做确定性翻译，LLM 只负责组织语言”；
- 文档和产品强调证据、partial、warning、Gap 如实呈现。

但当前通用 Chat fallback 在低置信或无实体时会直接调用 LLM；OAG 结果为空时也可用 LLM 整理回答。若没有严格区分“普通对话”与“业务事实回答”，就可能再次产生无依据业务结论。

### 产品借鉴

将回答分为三类：

1. **业务事实回答**：必须有 OAG/Evidence 引用；无证据就回答“当前业务世界没有足够证据”；
2. **业务判断回答**：必须有 Logic/Function 运行记录、输入摘要和规则/模型版本；
3. **一般知识对话**：可以走 LLM，但 UI 明确标记“通用知识，不代表本组织事实”。

建议为 Answer 增加机器可判定状态：

```text
grounded_fact
computed_judgment
general_knowledge
insufficient_evidence
permission_denied
partial_result
```

禁止把 `general_knowledge` 的回答显示成组织事实。

**优先级：P0。**

---

## 借鉴十一：建立端到端“执行卷宗”，而不只是分散 Trace

### 视频证据

> “誰什麼時候通過這個Agent，幹了什麼事情，結果如何，全面……實現可追溯。”  
> ——视频一第 453—458 行

### 我们的现状

我们已有 ReasoningTrace、OAGQueryTrace、RuleTrace、ActionLog、CapabilityRun、TraceRecord、AuditLog、Provenance、LineageEdge 等多个记录类型；这说明底层构件充分，但普通用户无法从一个入口理解整轮运行。

### 产品借鉴

把一轮业务运行聚合成“执行卷宗”：

```text
任务/问题
├─ 身份与授权快照
├─ 使用的 Solution / Ontology 版本
├─ 系统装填的 Context
├─ Agent 主动发起的 Query 与结果
├─ Logic / Function 输入、版本、输出
├─ Action 提案、门禁、审批
├─ Runtime 执行回执与业务写回
├─ Evidence / Citation
├─ 异常、部分结果、降级
└─ 最终结果与人工修正
```

产品上不必暴露所有底层 JSON，而应提供三级视图：

1. 业务摘要；
2. 推理与操作时间线；
3. 审计/证据详情。

执行卷宗既服务业务方解释结果，也服务 Reviewer、DataArchitect、DataOps 做飞轮治理。

**优先级：P1。**

---

## 借鉴十二：为外部 Agent 建立独立的受控访问面

### 视频证据

> “不管是哪一條路，核心原則它都是不變的，就是Agent通過受治理的Ontology接口來訪問一切，但絕不繞過Ontology直接碰底層數據。”  
> ——视频一第 541—547 行

### 我们的现状

业务资源已经统一声明 data/api/mcp/tool/skill，Solution 也可引用 Skill、MCP、Tool；这是建立外部 Agent 接入面的良好基础。

### 产品借鉴

外部接入应区分两个完全不同的面：

1. **Definition Plane（定义面）**：提交本体、映射、规则、Action 的变更提案；必须走 Proposal/Review/Pack/Activate；
2. **Runtime Plane（运行面）**：查询对象、调用 Logic/Function、提议/执行 Action；必须绑定 Runtime Envelope 和 Authorization Snapshot。

外部 Agent 不应获得：

- 任意 tenant 参数覆盖权；
- 任意 permission_scope；
- 全量 Schema；
- Registry/DB 访问；
- 未声明 Tool；
- 未声明 Action 的默认执行权。

MCP 只是技术接入协议，不是治理边界；真正边界来自 Solution、Ontology Release、Runtime Contract 和 Authorization Snapshot。

**优先级：P1。**

---

# 四、我们已经做对、应坚持的部分

## 4.1 声明与解释分离

业务语义放在 Domain/Solution/YAML 中，引擎解释执行，行业逻辑不硬编码。这比视频单纯强调本体建模更完整，应坚持。

## 4.2 YAML/Release 权威与原子激活

已发布本体不是页面直接改数据库，而是 Proposal → Review → Model Pack → SwitchActive。这是“开放扩展、关闭随意修改”的强实现。

## 4.3 OAG 作为业务查询面

Agent 和认知中心不直连 Registry/数据库，查询使用对象、关系、Schema 和证据语义，这是产品核心壁垒。

## 4.4 多模态对象与联邦绑定

`FeatureDef` 已支持 structured/text/image/audio/video/timeseries/vector，以及 inline/ref/query、时态、一致性和 partial。这超过视频基于结构化对象的示例，不应退回“每列一个属性”。

## 4.5 Logic 与 LLM 分离

专业判断交给 Logic/Policy/Function，LLM 负责意图理解和语言组织；Orchestration 甚至通过 block 上下文隔离实现结构性防幻觉。这是正确方向。

## 4.6 Action 意图与 Runtime 执行分离

Action 表达业务语义，不直接等于脚本或数据库写操作；真正执行由 Claw/Skill/Tool 完成。这个边界正确，当前需要补的是执行回执闭环，而不是把执行塞回 Ontology。

## 4.7 Solution 是组合交付边界，不是语义所有权边界

领域发布拥有语义，Solution 锁定版本组合并装配 Procedure、Orchestration、Pipeline、Policy、View、Tool、Skill。这比把所有行业能力堆进一个大本体更可治理。

## 4.8 缺口诚实呈现

企业本体 PRD 对 RBAC、Explain、Evidence Lookup、联邦写回等未实现能力明确标 Gap。这与视频强调的企业治理方向一致，应继续坚持“不伪造成功”。

---

# 五、当前产品的关键缺口

| 优先级 | 缺口 | 当前证据 | 风险 |
|---|---|---|---|
| P0 | Ask 链路没有把 verified tenant 传入推理/OAG 约束 | Handler 写 AskRequest；AskService 调 Engine 时只传 Query | 可能形成跨租户查询边界缺失 |
| P0 | 未声明 Action 默认允许 | `CapabilityEngine.EvaluateAction` 返回 `not_declared + Allowed=true` | 开放式写权限，不符合企业治理 |
| P0 | Context exclude/PII policy 声明未见执行 | schema 有字段，projectContext 只处理 include/computed | 敏感数据可能进入 Agent Context |
| P0 | 通用 Chat 与业务事实回答未硬隔离 | `chatFallback` 可直接调用 LLM | 无证据回答可能被误认成组织事实 |
| P0 | Action 只记录意图，执行闭环未通 | `ActionExecutor` 明确不跑 Skill、不写回 | UI 易把“意图已记录”误报成“已执行” |
| P0 | 本体级授权快照未落地 | 企业本体 PRD 明确 Gap | Governance 无法贯穿五层 |
| P1 | 五层能力缺统一 Runtime Contract | 构件分散在 schema/reasoning/cognitive/lineage | 产品难解释、难复用、难审计 |
| P1 | Evidence Lookup / Explain 未实现 | OAG 返回 unsupported | 证据回钻与解释不闭环 |
| P1 | 语义重复、上帝对象、Action 碎片化缺自动体检 | 当前 modelcheck 偏结构校验 | 模型长期演进产生债务 |
| P1 | Trace 类型多但缺统一执行卷宗 | 多个 Store/Trace 分散 | 业务方和审计角色无法理解一轮运行 |
| P1 | 外部 Agent 接入缺统一 Definition/Runtime 双平面 | 有 MCP/Tool/Skill 资源声明 | 容易把协议能力误当授权能力 |
| P2 | 上层本体/行业公共语义复用机制可加强 | 已有 Domain Release/Contract | 跨方案重复建模 |

---

# 六、不能直接照搬的部分

## 6.1 不把 Ontology 变成持有一切的“大平台”

视频把名词、关系、规则、动作、权限都归入 Ontology，产品表达上可以借鉴；但在我们的技术架构里，Ontology 必须继续保持纯库和稳定契约，LLM、Tool、Skill、会话、执行器归 Claw/Backend。不能因为“Agent OS”口号破坏依赖单向性。

## 6.2 不把 Capability 当成普通业务实体

Capability 可以有声明契约和运行实例，但 UI 中的“平台能稳定做到什么”仍应从场景、事实、规则、工具和运行证据中投影出来，不能建立一个脱离运行证据的静态能力目录。

## 6.3 不强制套用外部上层本体

视频建议使用 FIBO、gist、BFO 等上层本体（视频二第 351—370 行）。我们可以借用成熟概念，但政府业务中的事项、拟办、督查、指标口径等必须以真实业务语言和制度边界为准。外部本体只能作为候选来源，不能压过领域专家和本地制度。

## 6.4 不把工具分类机械一一映射

Palantir 的 Function/Action/Automation/Pipeline 与我们的 Logic/Policy/Action/Orchestration/Skill/Tool 并非完全同构。应吸收“按任务选择工具”的原则，而不是为了形式对齐重命名所有构件。

## 6.5 “核心锁定”不等于拒绝演进

已发布核心应稳定，但我们的 Proposal、Domain Release、Model Pack、原子换 Snapshot 能提供受控演进。不能把开放封闭原则理解成“上线后永远不能改”。

## 6.6 关系对象化要有判断标准

视频建议关系有元数据时使用中间对象。我们的 RelationDef 已支持关系属性，只有当关系具有独立身份、生命周期、状态、审批或被其他对象引用时，才升级为业务对象；不能所有关系都造中间实体。

---

# 七、分阶段产品建议

## P0：固化运行安全与产品真实性

### P0-1 统一 Runtime Envelope

把 verified principal、tenant、role、permissions、solution release、ontology release、scenario、focus object、tool/action scope 注入每轮 Agent Run。

### P0-2 修复 Ask → Reasoning → OAG 的租户传递

- `Engine.Ask` 接收运行上下文，而不是只接收 query；
- OAG 业务查询强制非空 tenant；
- tenant 与 permission scope 只能由服务端注入；
- Tool 参数中的 tenant/scope 不得覆盖服务端身份。

### P0-3 Action 默认拒绝

未声明 Action 返回 `denied_not_declared`；只有显式 `allowed` 且前置条件满足才可 dispatch。

### P0-4 Context 脱敏真实执行

实现 exclude、PII policy、字段级 permission 的投影门禁，并提供自动测试证明敏感字段无法进入 LLM 输入。

### P0-5 区分业务回答与一般对话

业务事实/判断必须 grounded；通用 Chat 明确标记，不得混成组织事实。

### P0-6 建立 Action 真状态机

前端区分 proposed、approved、dispatched、executed、verified；`intent_recorded` 不显示为已执行。

## P1：形成统一产品闭环

### P1-1 发布“五层 Agent 运行视图”

在 AI Workbench/Agent Chat 中显示 Context、Query、Logic、Action、Governance 的运行摘要，而不是只显示思维链或技术日志。

### P1-2 建立执行卷宗

聚合 ReasoningTrace、OAG Query、RuleTrace、ActionLog、CapabilityRun、Evidence、Audit。

### P1-3 产品化模型体检

增加重复实体、重复属性、上帝对象、深继承、Action 碎片化、模糊命名、版本对象爆炸等检查。

### P1-4 统一构件选择指南

把 Query/Logic/Policy/Function/Action/Pipeline/Orchestration/Skill/Tool/Event 的边界落实到创建入口和校验提示。

### P1-5 外部 Agent 双平面

定义 Definition Plane 与 Runtime Plane，MCP/API/Tool 统一受 Runtime Contract 和 Authorization Snapshot 管理。

## P2：增强跨方案复用与治理智能

- 上层本体/公共领域契约的选择性复用；
- 跨 Solution 的重复语义发现；
- 根据运行证据发现 Capability 候选；
- 从人工纠正、失败和重复模式生成 Logic/Policy 候选；
- 形成领域版本兼容、影响分析与迁移建议。

---

# 八、建议的产品定位与一句话表达

## 面向内部架构

> **Cognitive 以声明式企业本体构造受治理的业务世界，通过 OAG 提供可信读取，通过 Logic/Policy 提供专业判断，通过 Action/Orchestration 连接执行，并以 Evidence/Trace/Audit 保证每次认知和行动可解释、可追溯、可治理。**

## 面向客户

> **让数智员工不是“知道很多”，而是在本单位授权的业务世界里，看得到该看的、查得到可信的、按规则作判断、经审批办事情，并且全过程留痕。**

## 产品世界关系

```text
企业本体：定义业务世界
业务资源：提供数据、API、MCP、工具和 Skill
解决方案：组合领域、流程、策略、视图与资源
数智员工：在场景中理解问题并使用能力
运行契约：限定它本轮能看、能查、能算、能做什么
治理与证据：保证每一步有边界、有依据、有记录
```

---

# 九、最终结论

Palantir 两段视频对我们的最大启发，不是增加更多“本体功能”，而是让已有构件围绕一轮真实业务任务闭环。

Cognitive 已经具备比视频概念更细的模型能力：多模态对象、联邦绑定、领域发布、Solution 组合、Logic、Policy、Action、Capability、Orchestration、证据与溯源。我们的核心问题不是“有没有”，而是：

1. 是否由统一 Runtime Contract 串起来；
2. 身份与权限是否在 Context 形成之前就生效；
3. Query 是否始终受租户、角色、版本和预算约束；
4. 业务判断是否来自规则/函数及其证据；
5. Action 是否默认拒绝、审批明确、执行状态真实；
6. 每轮运行是否能形成完整执行卷宗并反哺治理。

因此，下一阶段产品建设应从“继续补页面和元模型”转向“闭合 Agent 运行链路”。只要 Context、Query、Logic、Action、Governance 五层真正贯通，Cognitive 才会从一个本体与认知平台，成长为数智员工可安全使用的业务运行底座。

---

# 附录：引用的主要产品事实位置

- `cognitive-document/20-architecture/00-纲领/认知运行闭环.md`
- `cognitive-document/40-ux-spec/spec/企业本体-PRD-20260724.md`
- `cognitive-document/40-ux-spec/business-resource-capability-spec.md`
- `cognitive-document/20-architecture/08-推理治理/溯源治理/查询边界与策略.md`
- `cognitive-ontology/schema/types.go`
- `cognitive-ontology/schema/capability.go`
- `cognitive-ontology/schema/orchestration.go`
- `cognitive-ontology/oag/types.go`
- `cognitive-ontology/oag/service.go`
- `cognitive-backend/reasoning/engine.go`
- `cognitive-backend/reasoning/planner.go`
- `cognitive-backend/cognitive/ask.go`
- `cognitive-backend/cognitive/capability_runtime.go`
- `cognitive-backend/cognitive/action_executor.go`
- `cognitive-backend/lineage/types.go`
- `cognitive-solutions/solutions/futian-economic-analysis/solution.yaml`
