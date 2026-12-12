---
title: "§12 知识运行洞察工作台"
parent: dintal-harvest-architecture.md
version: v0.1
status: Draft
author: Claude
date: 2026-05-26
last_updated: 2026-05-27
---

# §12 知识运行洞察工作台

## 1. 背景与目标

当前 `harvest-query-trace` 已有本体变更、Schema、数据、查询溯源等页面，但页面之间是并列关系，缺少统一模型承载“元模型 → 本体 → 数据 → 用户问题回答 → 运行信号 → 能力缺口 → 改进动作”的闭环。用户看到的是多个列表，而不是系统如何基于本体完成回答、如何从历史问题反向推动本体演进、模型能力确认和业务能力升级。

本规格定义 **Harvest 知识运行洞察工作台**：用一张只读运行事实图谱贯通本体元模型、本体定义、版本演进、数据实例、历史用户问题、回答证据、模型能力画像、业务能力洞察、运行信号和能力缺口。

名称从“本体认知图谱工作台”升级为“知识运行洞察工作台”，是因为工作台已经不只解释“本体长什么样”，而是解释“知识运行如何产生价值数据，并如何支撑本体调整、模型能力提升和业务验证”。`CognitiveGraph` 仍作为内部视图 DTO 名称保留，不等同于产品名称。

### 1.1 设计原则

1. **关系先于页面**：先补齐图谱视图模型，再渲染页面，避免继续堆独立 HTML。
2. **查看与解释优先**：本节只做查看、解释、追溯、影响分析，不做本体编辑流程。
3. **元模型闭环**：每个本体定义、属性、关系、版本变更、查询命中都必须能追溯到元模型层。
4. **历史问题是事实**：用户问题回答页面展示已经发生的查询记录，不要求用户重新输入。
5. **业务能力是洞察，不是主数据**：工作台可以展示 AI 生成的业务能力洞察，但不要求人工维护 Capability Map；能力洞察只总结 Data / Logic / Action / Evidence / Signal 的运行事实。
6. **模型能力先候选后确认**：AI 可以生成 `ModelCapabilityProfile(candidate)`，但进入业务能力洞察的可信 Logic 支撑前，必须经 `EvaluationEvidence`、人工审核或规则门控成为 `verified`。
7. **AgentOps 是技术观测来源**：AgentOps 的 latency、token、cost、error rate、span trace 只能作为技术运行事实，必须先转化为 `EvaluationEvidence` 或运行证据链，不能直接展示成业务能力结论。
8. **洞察必须回链事实**：模型能力视图和业务能力洞察都必须能高亮到底层本体、数据、证据、信号和缺口节点，不能成为孤立报告。
9. **外科手术式整改**：优先复用 `cmd/harvest-query-trace` 与 `dintal-ontology/cmd/ontology-viewer` 的现有能力，不引入大型前端框架。
10. **Signal 是飞轮连接器**：`OperationalSignal` 和 `ValueDataCandidate` 不属于 Action 本身，而是运行事实暴露出的信号与价值候选；文档上单独表达 Signal，工程上第一阶段可先作为 L3 视图归类。
11. **避免大而空元模型**：`Assertion`、`Belief`、`ProofTrace`、`CapabilityInsightSnapshot` 等对象第一阶段不强制独立落表，优先用 `Entity` / `Provenance` / `QualityState` / `Trace` / `ReviewDecision` 组合表达。
12. **Truth Maintenance 是事实状态维护**：这里的 Truth 不是哲学上的绝对真理，而是系统当前“承认哪些事实、拒绝哪些事实、哪些事实仍有冲突”的运行状态；第一阶段只维护 `unverified / verified / rejected / conflict` 四类事实承认状态。

## 2. 应用架构 (Application Architecture)

### 2.1 系统上下文 (Context)

Harvest 知识运行洞察工作台位于 `dintal-harvest` 的溯源分析层，依赖 `dintal-ontology` 提供本体模型、实体 Registry、Provenance 数据结构与版本演进记录。主要用户是数据架构师、导师、Agent 调试人员、模型负责人和业务负责人，用于解释系统为何能回答某个问题、哪个本体版本改变了回答能力、某个模型版本在本体语义下被证明支持什么任务，以及当前业务能力靠哪些 Data / Logic / Action / Evidence / Signal 支撑。

本节不改变 `harvest → ontology` 的单向依赖边界，不让 harvest 直接操作数据库，不接入 LLM SDK，不提供本体编辑入口。本体微调、任务规划、审核与采集闭环独立放在 §03。

### 2.2 容器图 (Container Diagram)

```mermaid
graph TD
    Architect[DataArchitect] -->|HTTP| TraceApp[harvest-query-trace<br/>Go net/http Demo App]
    Mentor[导师] -->|HTTP| TraceApp
    Debugger[Agent 调试人员] -->|HTTP| TraceApp

    TraceApp -->|HTTP JSON| Workbench[Workbench HTML<br/>知识运行洞察工作台]
    TraceApp -->|read only| GraphBuilder[CognitiveGraph Builder<br/>图谱视图构建器]

    GraphBuilder -->|read| OntologyModel[OntologyModel<br/>schema.OntologyModel]
    GraphBuilder -->|read| QueryTracer[QueryTracer<br/>历史问题调用链]
    GraphBuilder -->|read| OntologyTracer[OntologyTracer<br/>本体版本变更]
    GraphBuilder -->|read| Registry[Entity Registry<br/>实体实例]
    GraphBuilder -->|read| Provenance[Provenance Tracker<br/>来源与派生]
    GraphBuilder -->|read| ModelProfile[ModelCapabilityProfile<br/>模型能力画像]
    GraphBuilder -->|read| Evaluation[EvaluationEvidence<br/>评测/运行证据]
    GraphBuilder -->|read| Signal[OperationalSignal<br/>运行信号]
    GraphBuilder -->|read| Gap[CapabilityGap<br/>能力缺口]

    OntologyModel -->|defined by| Ontology[dintal-ontology<br/>Layer 0 知识平台]
    Registry -->|interface from| Ontology
    Provenance -->|interface from| Ontology
```

### 2.3 核心服务职责

| 组件 | 职责 | 技术栈 | 边界 |
|------|------|--------|------|
| `harvest-query-trace` | 提供本地溯源分析 HTTP 服务 | Go `net/http` + embed HTML | Demo/分析入口，不做生产网关 |
| `CognitiveGraph Builder` | 从本体、版本、实体、问题记录、证据、信号和缺口构建统一图谱 | Go | 只读视图模型，不持久化 |
| `Workbench HTML` | 渲染分层图、详情面板、版本时间线、能力洞察视图 | 原生 HTML/CSS/JS | 第一阶段不引入 Vue/Vite |
| `QueryTracer` | 保存已经发生的用户问题调用链 | Go in-memory | 不接收新问题输入 |
| `OntologyTracer` | 保存本体演进记录 | Go in-memory | 后续可对接 ontology 版本存储 |
| `ModelCapabilityView` | 展示模型版本、能力画像和评测证据的关系 | 视图/报告 | 不训练模型，不管理访问配置 |
| `dintal-ontology` | 提供元模型、本体、实体、溯源结构 | Go module | Layer 0，禁止反向依赖 harvest |
| `CapabilityInsight` | AI 生成业务能力洞察摘要 | 视图/报告 | 给人看的解释层，不作为主数据 |

### 2.4 业务能力洞察 (Capability Insight)

业务能力洞察是工作台中的报告视图，用于让业务、架构、本体、模型和 Skill 负责人快速理解：当前系统在某个业务场景中能稳定完成什么任务、依赖哪些 Data / Logic / Action、证据是否足够、还有哪些缺口。

它不是人工维护的企业架构 Capability Map，也不是底层执行对象。底层真实事实仍然来自本体、实体、模型能力画像、Skill/SOP、工具、Provenance、审核、评测、QueryTrace、OperationalSignal 和 CapabilityGap。

AgentOps 与业务能力洞察的关系是事实来源与业务解释的关系：AgentOps 提供模型调用和 Agent 执行的技术观测事实；Harvest 工作台把这些事实与本体、QueryTrace、Review、EvaluationEvidence、Skill/SOP 关联后，生成模型能力画像和业务能力洞察。AgentOps 回答“调用跑得怎么样”，能力洞察回答“业务上能不能做成事”。

```mermaid
graph TD
    Facts[运行事实<br/>Data / Logic / Action / Evidence / Signal]
    AI[AI 分析归纳]
    Insight[CapabilityInsight<br/>业务能力洞察报告]
    Human[业务/架构/本体/模型/Skill 负责人]
    Change[本体 / 模型能力 / Skill 调整]

    AgentOps[AgentOps<br/>技术观测事实] --> Facts
    Facts --> AI
    AI --> Insight
    Insight --> Human
    Human -->|决策与审核| Change
    Change --> Facts
```

能力洞察回答人的问题：

| 问题 | 回答内容 |
|------|----------|
| 现在系统会做什么？ | 当前可稳定完成的业务任务 |
| 靠什么做到？ | 本体版本、模型版本、Skill/SOP、工具、数据与规则 |
| 证据是什么？ | Provenance、Review、EvaluationEvidence、QueryTrace、运行成功率 |
| 哪里还不行？ | OperationalSignal 和 CapabilityGap 暴露的缺口 |
| 最近升级了什么？ | 本体字段、模型能力画像、Skill/SOP 或数据质量变化 |

能力洞察不直接驱动执行，不替代模型路由、本体版本、审核结论或 Skill/SOP。若底层事实变化，洞察报告可以重新生成或沉淀为快照。

## 3. 技术架构 (Technical Architecture)

### 3.1 技术栈总览

| 层级 | 选型 | 版本/形态 | 选型理由 |
|------|------|-----------|----------|
| 前端展示 | 原生 HTML/CSS/JS | embed 静态资源 | 当前 demo 已采用该形态，整改成本低 |
| 图谱渲染 | SVG/Canvas 或轻量 JS 图谱库 | 本地页面引用 | 支持节点/边交互、详情面板、高亮 |
| 后端服务 | Go `net/http` | 当前 `cmd/harvest-query-trace` | 与现有 demo 一致，无框架依赖 |
| 视图模型 | `CognitiveGraph` JSON | 只读 DTO | 统一承载元模型、本体、运行事实、模型能力、业务能力洞察和缺口关系 |
| 数据来源 | in-memory seed + ontology structs | 当前实现 | 本节不做数据库迁移 |
| LLM | 不接入 | N/A | 遵守 harvest/ontology 不持有 LLM provider 约束 |

### 3.2 分层拓扑

```mermaid
graph TD
    subgraph 展示层
        WB[Workbench HTML<br/>图谱 + 详情 + 时间线]
        Legacy[旧页面<br/>query / ontology / schema / entities]
    end

    subgraph 应用层
        API[HTTP API Handlers]
        NodeAPI[Node Detail API]
        GraphAPI[Cognitive Graph API]
    end

    subgraph 视图模型层
        Builder[CognitiveGraph Builder]
        NodeResolver[Node Detail Resolver]
        TimelineAssembler[Timeline Assembler]
    end

    subgraph 领域数据层
        Model[OntologyModel]
        Traces[QueryTracer]
        Changes[OntologyTracer]
        Entities[memReg Entity Store]
        Prov[memProv Provenance Store]
        Profiles[ModelCapabilityProfile]
        Evaluations[EvaluationEvidence]
        Signals[OperationalSignal]
        Gaps[CapabilityGap]
    end

    WB -->|fetch /api/cognitive-graph| GraphAPI
    WB -->|fetch /api/node/{id}| NodeAPI
    Legacy -->|保留兼容| API

    GraphAPI --> Builder
    NodeAPI --> NodeResolver
    Builder --> TimelineAssembler

    Builder --> Model
    Builder --> Traces
    Builder --> Changes
    Builder --> Entities
    Builder --> Prov
    Builder --> Profiles
    Builder --> Evaluations
    Builder --> Signals
    Builder --> Gaps
```

### 3.3 页面布局

```mermaid
graph TD
    Page[Workbench 主页面] --> Header[顶部总览区]
    Page --> Sidebar[左侧筛选区]
    Page --> Graph[中间图谱区]
    Page --> Detail[右侧详情区]
    Page --> Timeline[底部时间线区]

    Header --> Stats[版本 / 元模型数 / 本体数 / 实体数 / 问题数 / 缺口数]
    Sidebar --> ViewFilter[全景 / 元模型→本体 / 本体→数据 / 本体→问答 / 信号缺口 / 模型能力 / 业务能力洞察 / 版本影响]
    Sidebar --> TimeFilter[1小时 / 12小时 / 1天 / 1周 / 1月 / 全部]
    Graph --> LayeredGraph[L0 元模型层<br/>L1 行业本体层<br/>L2 运行事实层<br/>L3 信号与缺口层<br/>L4 能力与洞察层<br/>L5 治理与变更层]
    Detail --> NodeDetail[节点详情]
    Timeline --> VersionEvents[版本演进与影响范围]
```

## 4. 数据架构 (Data Architecture)

### 4.1 知识运行元模型分层

评审后，工作台采用 **Data / Logic / Action / Signal / Insight / Governance** 六类元模型表达知识运行飞轮。它不是新增六套物理子系统，而是约束哪些对象属于事实、判断、推动、信号、洞察和承认。

| 分层 | 问题 | 核心对象 | 工程约束 |
|------|------|----------|----------|
| Data | 系统知道什么 | `OntologyModel`, `SchemaVersion`, `EntityType`, `PropertyDef`, `RelationType`, `Entity`, `RelationAssertion`, `Observation`, `ProvenanceEvidence`, `QualityState` | `Observation` 只表示采集阶段外部原始事实；`QualityState` 优先作为状态枚举/属性，不强制独立节点 |
| Logic | 系统如何判断 | `Rule`, `ReasoningTrace`, `QueryTrace`, `ModelVersion`, `ModelCapabilityProfile`, `EvaluationEvidence`, `CapabilityGap` | `Rule` 等同 §04 本体 Rule，不新增泛化 Rule；`QueryTrace` 是问答场景下的 `ReasoningTrace` 特化 |
| Action | 系统能推动什么 | `Action`, `SkillRef`, `ActionLog` | 只表达动作意图、外部 Skill 语义引用和执行事实；不引入 workflow / binding / invocation / runtime 对象 |
| Signal | 运行如何暴露问题和价值候选 | `OperationalSignal`, `ValueDataCandidate` | Signal 是飞轮连接器；工程第一阶段可从 `QueryTrace`、`ActionLog`、`ReviewDecision`、AgentOps 样本中聚合成视图 |
| Insight | 给人看的洞察 | `CapabilityInsight`, `CapabilityInsightSnapshot` | `CapabilityInsight` 是解释性报告，不是主数据；`CapabilityInsightSnapshot` 第一阶段作为版本化快照视图，不强制独立核心对象 |
| Governance | 谁承认、谁负责、怎么入正式域 | `ReviewDecision`, `Policy`, `OntologyChange` | `ProofTrace` 延后为组合视图，由 trace、provenance、review decision 和 ontology change 拼接表达 |

第一阶段明确不把以下概念作为核心元模型对象：

```text
EntityInstance
Belief
ProofTrace 独立持久化对象
ActionDefinition
ActionBinding
ActionInvocation
ActionOutcome
SkillRuntime
SkillStep
SkillFlow
```

`Assertion` 只作为解释“属性值可验证陈述”的逻辑概念存在，工程上优先由 `Entity` / `PropertyValue` / `ProvenanceEvidence` / `QualityState` 表达，不要求单独落成核心对象。

### 4.1.1 Truth Maintenance（事实状态维护）方案

Truth Maintenance（事实状态维护）用于回答：当前系统承认哪些事实、拒绝哪些事实、哪些事实仍处于冲突，以及事实状态变化后哪些查询、推理和 Action 资格需要失效、重算或重新门控。

这里的 Truth 不是哲学上的绝对真理，而是系统在当前证据、规则和审核结论下承认的事实状态。第一阶段不建设完整 TMS 引擎，只把事实承认状态落到 `quality_state` 与 Provenance / ReviewDecision / Trace 的组合语义中。

事实状态只维护四个值：

| quality_state | 含义 | 可进入正式查询/行动门控 | 典型来源 |
|---------------|------|--------------------------|----------|
| `unverified` | 系统采集、抽取或推理得到，但尚未被承认 | 否，最多带“待验证”标注展示 | 新采集值、低置信抽取、AI 候选 |
| `verified` | 已被规则、Reviewer 或可信来源策略承认 | 是 | 人工确认、规则校验通过、可信来源胜出 |
| `rejected` | 明确不能作为事实使用，但保留审计 | 否 | Reviewer 拒绝、规则判定无效、合规不可用 |
| `conflict` | 多个候选值互斥，尚未形成唯一当前事实 | 否，可展示多来源对比 | 多源冲突、旧 verified 被新证据挑战 |

同一实体属性的存储策略是：

```text
1 个 current value + N 个 candidate assertions
```

- `current value`：正式查询、规则推理和 Action 门控默认读取的当前值，只能来自 `verified` 候选。
- `candidate assertions`：同一属性的多个候选陈述，带来源、置信度、采集时间、ReviewDecision 和质量状态。
- `rejected / conflict` 候选不删除，只退出正式查询路径，继续用于审计、缺口归因和 ValueDataCandidate 判断。

```mermaid
graph TD
    CandidateA[候选断言 A<br/>15320 / regulator / unverified]
    CandidateB[候选断言 B<br/>12000 / media / unverified]
    Review[ReviewDecision<br/>确认 A 可信]
    Current[Current Value<br/>affected_count = 15320<br/>quality_state = verified]
    Rule[Rule<br/>only_verified_entities]
    Query[QueryTrace / ReasoningTrace]
    ActionGate[Action 门控]
    Signal[OperationalSignal]
    Gap[CapabilityGap]

    CandidateA --> Review
    CandidateB --> Review
    Review --> Current
    Current --> Rule
    Rule --> Query
    Rule --> ActionGate
    CandidateB -->|被拒绝或冲突| Signal
    Signal --> Gap
```

事实状态变化必须产生可追溯影响：

| 变化 | 引擎影响 | 飞轮输出 |
|------|----------|----------|
| `unverified → verified` | 刷新 current value，重算依赖规则、QueryTrace 缓存和 Action 资格 | 可产生 CapabilityInsight 更新 |
| `verified → conflict` | 暂停依赖该事实的正式回答和 Action 门控 | 产生 OperationalSignal / CapabilityGap |
| `conflict → verified` | 关闭冲突，恢复正式查询路径 | 产生 ReviewDecision / ActionLog 证据 |
| `unverified/conflict → rejected` | 候选退出正式路径，保留审计 | 可进入 ValueDataCandidate 的负样本或质量样本 |

`stale`、`expired`、`superseded` 不属于事实承认状态，归 `lifecycle_state` / `sync_state` / freshness 处理；`draft`、`pending_review` 是审核流程状态，归 Review Workbench 管理，不进入 Truth Maintenance 的四态枚举。

### 4.2 分层图谱模型

工作台使用统一 `CognitiveGraph` 作为前端数据入口。图谱按运行深度分为六层：前三层承载元模型、本体与运行事实，后三层承载信号缺口、能力洞察和治理变更。

| 层级 | 名称 | 节点示例 | 说明 |
|------|------|----------|------|
| L0 | 元模型 / DSL 层 | `EntityTypeMetaSchema`, `PropertyMetaSchema`, `ProvenanceMetaSchema`, `Rule`, `Policy` | 描述业务表达、规则和治理边界如何被定义 |
| L1 | 行业/租户本体层 | `VehicleRecall`, `VehicleRecall.affected_count`, `has_recall` | 当前模型包或租户 overlay 实例化出的本体定义 |
| L2 | 运行事实层 | `Entity`, `RelationAssertion`, `Observation`, `ProvenanceEvidence`, `QualityState`, `QueryTrace`, `ReasoningTrace`, `ActionLog`, `ReviewDecision` | 已经发生的数据、问答、动作和审核事实 |
| L3 | 信号与缺口层 | `OperationalSignal`, `ValueDataCandidate`, `CapabilityGap` | 从运行事实中暴露问题、归因能力缺口并沉淀价值候选 |
| L4 | 能力与洞察层 | `ModelVersion`, `ModelCapabilityProfile`, `EvaluationEvidence`, `CapabilityInsight`, `CapabilityInsightSnapshot` | 解释模型能力和业务能力如何被证据支撑 |
| L5 | 治理与变更层 | `OntologyChange`, `Policy`, `ReviewDecision` | 记录什么被承认、谁负责、哪些候选进入正式域 |

### 4.2 核心实体关系

```mermaid
erDiagram
    COGNITIVE_GRAPH ||--o{ GRAPH_NODE : contains
    COGNITIVE_GRAPH ||--o{ GRAPH_EDGE : contains
    COGNITIVE_GRAPH ||--o{ TIMELINE_EVENT : contains

    GRAPH_NODE ||--o{ GRAPH_EDGE : from
    GRAPH_NODE ||--o{ GRAPH_EDGE : to
    GRAPH_NODE ||--o{ NODE_DETAIL : resolves

    TIMELINE_EVENT }o--o{ GRAPH_NODE : affects
    TIMELINE_EVENT }o--o{ QUERY_TRACE : relates

    ONTOLOGY_MODEL ||--o{ ENTITY_TYPE_DEF : defines
    ENTITY_TYPE_DEF ||--o{ PROPERTY_DEF : has
    ENTITY_TYPE_DEF ||--o{ RELATION_DEF : participates
    ENTITY_TYPE_DEF ||--o{ REGISTRY_ENTITY : instantiated_by

    QUERY_TRACE ||--o{ ENTITY_HIT : hits
    QUERY_TRACE ||--o{ RESULT_TRACE : returns
    QUERY_TRACE ||--|| ANSWER_TRACE : produces
    RESULT_TRACE }o--|| PROVENANCE : supported_by

    ONTOLOGY_CHANGE }o--|| ENTITY_TYPE_DEF : changes
    ONTOLOGY_CHANGE }o--o{ PROPERTY_DEF : changes
```

### 4.3 视图模型定义

```go
type CognitiveGraph struct {
    Nodes    []GraphNode     `json:"nodes"`
    Edges    []GraphEdge     `json:"edges"`
    Stats    GraphStats      `json:"stats"`
    Timeline []TimelineEvent `json:"timeline"`
}

type GraphNode struct {
    ID      string         `json:"id"`
    Kind    string         `json:"kind"`
    Label   string         `json:"label"`
    Layer   string         `json:"layer"`
    RefType string         `json:"refType"`
    RefID   string         `json:"refId"`
    Summary string         `json:"summary"`
    Metrics map[string]any `json:"metrics,omitempty"`
}

type GraphEdge struct {
    From   string  `json:"from"`
    To     string  `json:"to"`
    Kind   string  `json:"kind"`
    Label  string  `json:"label"`
    Weight float64 `json:"weight,omitempty"`
}

type TimelineEvent struct {
    ID              string    `json:"id"`
    Kind            string    `json:"kind"`
    Version         string    `json:"version"`
    Title           string    `json:"title"`
    Reason          string    `json:"reason"`
    Actor           string    `json:"actor"`
    At              time.Time `json:"at"`
    AffectedNodeIDs []string  `json:"affectedNodeIds"`
    RelatedTraceIDs []string  `json:"relatedTraceIds"`
}
```

### 4.4 节点类型

| Kind | Layer | 来源 | 示例 |
|------|-------|------|------|
| `metamodel` | L0 | 静态元模型定义 / `docs/architecture/archive/previous-layout/harvest/dintal-ontology.md` §6 | `PropertyMetaSchema` |
| `ontology_type` | L1 | `schema.OntologyModel.EntityTypes` | `VehicleRecall` |
| `property` | L1 | `EntityTypeDef.Properties` | `VehicleRecall.affected_count` |
| `relation` | L1 | `OntologyModel.Relations` | `VehicleTrim -has_recall→ VehicleRecall` |
| `version` | L2 | `OntologyTracer` | `v1.1` |
| `entity` | L2 | `registry.Entity` | `2025-RC-001` |
| `question` | L2 | `QueryTracer` | `宝马X3召回数量` |
| `answer` | L2 | `AnswerTrace` | 回答文本节点 |
| `evidence` | L2 | `Provenance.Origin` / `ProvenanceEvidence` | SAMR 原始 URL / 来源定位 |
| `operational_signal` | L3 | QueryTrace / Review / Task failure / AgentOps sample | 低置信度、人工修正、字段缺失、query miss |
| `value_data_candidate` | L3 | ActionLog / ReviewDecision / QueryTrace 经过价值门控 | 可进入本体修正、评测集、微调或 Skill 改进的数据候选 |
| `capability_gap` | L3 | Gap classifier | `ModelSkillGap: affected_count 抽取不稳定` |
| `model_version` | L4 | 外部微调/评测平台登记 | `qwen3-auto-recall-extractor-v1` |
| `model_capability_profile` | L4 | AI 分析 + 证据门控 | `verified: VehicleRecall.affected_count extraction` |
| `evaluation_evidence` | L4 | eval report / trace batch / review sample | `affected_count_eval_2026_05` |
| `capability_insight` | L4 | AI 生成知识总结 | `车辆召回问答能力洞察` |
| `ontology_change` | L5 | DataArchitect 审核后的本体变更 | `add VehicleRecall.affected_count` |

### 4.5 边类型

| Kind | From | To | 语义 |
|------|------|----|------|
| `implements` | 本体定义/属性/关系 | 元模型 | 实现哪个元模型 |
| `has_property` | 本体类型 | 属性 | 类型包含属性 |
| `has_relation` | 本体类型 | 关系 | 类型参与关系 |
| `constrained_by` | 本体类型/属性 | Rule | 被规则约束 |
| `tracked_by` | 本体类型/属性 | ProvenanceMetaSchema | 被溯源元模型追踪 |
| `changed_in` | 本体类型/属性 | 版本 | 在某版本发生变化 |
| `instantiated_by` | 本体类型 | 实体 | 产生实体实例 |
| `hit_by` | 问题 | 本体类型/属性/关系 | 历史问题命中 |
| `answered_by` | 问题 | 回答 | 问题生成回答 |
| `supported_by` | 回答/结果 | 证据 | 回答由来源证据支撑 |
| `related_trace` | 版本 | 问题 | 版本变更与历史问题有关 |
| `emits_signal` | QueryTrace / ActionLog / ReviewDecision / AgentOps 样本 | OperationalSignal | 运行事实暴露出信号 |
| `generated_from_signal` | 运行信号 | 能力缺口 | 信号被归因为某类能力缺口 |
| `triggers_action` | CapabilityGap | Action | 缺口触发一个或多个改进动作 |
| `supported_by_skill` | Action | SkillRef | 动作由外部 Skill 语义支撑 |
| `produces_candidate` | ActionLog / ReviewDecision / QueryTrace | ValueDataCandidate | 运行输出经过门控后成为价值数据候选 |
| `candidate_from` | 模型能力画像 | QueryTrace / Review / AgentOps 样本 | AI 候选能力画像来自哪些运行事实 |
| `evaluated_by` | 模型版本 / 能力画像 | EvaluationEvidence | 模型能力由哪些证据评测 |
| `verified_by` | candidate 能力画像 | EvaluationEvidence / 人工审核 / 规则门控 | 候选能力被确认为 verified 的依据 |
| `supports_profile` | EvaluationEvidence | ModelCapabilityProfile | 证据支撑模型能力画像 |
| `supports_capability` | 本体 / 模型能力 / Skill / Evidence | CapabilityInsight | 底层事实支撑业务能力洞察 |
| `exposes_gap` | CapabilityInsight / QueryTrace | CapabilityGap | 洞察或查询暴露能力缺口 |

### 4.6 数据流向

```mermaid
graph LR
    Meta[元模型定义<br/>§6 MetaSchema] -->|implements edges| GraphBuilder[CognitiveGraph Builder]
    Model[OntologyModel<br/>EntityTypes / Properties / Relations] -->|ontology nodes| GraphBuilder
    Changes[OntologyTracer<br/>Version Changes] -->|timeline + changed_in| GraphBuilder
    Traces[QueryTracer<br/>Historical Questions] -->|question / answer / hit_by| GraphBuilder
    Registry[Entity Registry] -->|entity nodes| GraphBuilder
    Prov[Provenance] -->|evidence / supported_by| GraphBuilder
    Signals[OperationalSignal] -->|generated_from_signal| GraphBuilder
    Gaps[CapabilityGap] -->|exposes_gap| GraphBuilder
    Profiles[ModelCapabilityProfile] -->|model capability nodes| GraphBuilder
    Evaluations[EvaluationEvidence] -->|verified_by / supports_profile| GraphBuilder

    GraphBuilder -->|JSON| API[/api/cognitive-graph]
    API --> Workbench[知识运行洞察工作台]
    Workbench --> Detail[/api/node/{id}<br/>Node Detail]
```

### 4.7 API 设计

| API | 说明 | 返回 |
|-----|------|------|
| `GET /api/cognitive-graph` | 全量图谱 | `CognitiveGraph` |
| `GET /api/cognitive-graph?view=metamodel` | 元模型 → 本体视角 | 过滤后的 `CognitiveGraph` |
| `GET /api/cognitive-graph?view=ontology` | 本体 → 数据视角 | 过滤后的 `CognitiveGraph` |
| `GET /api/cognitive-graph?view=qa` | 本体 → 问答视角 | 过滤后的 `CognitiveGraph` |
| `GET /api/cognitive-graph?view=version&since=24h` | 版本影响视角 | 过滤后的 `CognitiveGraph` |
| `GET /api/cognitive-graph?view=model-capability` | 模型能力视角 | 过滤后的 `CognitiveGraph` |
| `GET /api/cognitive-graph?view=capability-insight` | 业务能力洞察视角 | 过滤后的 `CognitiveGraph` |
| `GET /api/capability-insights` | 业务能力洞察报告列表 | `CapabilityInsight[]` |
| `GET /api/capability-insights/{id}` | 单个业务能力洞察详情 | `CapabilityInsight` |
| `GET /api/model-capability-profiles` | 模型能力画像列表 | `ModelCapabilityProfile[]` |
| `GET /api/evaluation-evidence` | 模型能力与业务能力证据列表 | `EvaluationEvidence[]` |
| `GET /api/node/{id}` | 节点详情 | 按节点类型返回详情 DTO |

### 4.8 模型能力视图模型

模型能力视图解释“某个模型版本在本体语义下被证明会做什么”。它不展示 provider access 配置，不负责训练或部署，也不能把 AgentOps 技术指标直接当作能力结论。

```go
type ModelCapabilityView struct {
    ModelVersionID string   `json:"modelVersionId"`
    ProfileID      string   `json:"profileId"`
    Status         string   `json:"status"` // candidate, verified, rejected
    TaskType       string   `json:"taskType"`
    EntityTypes    []string `json:"entityTypes"`
    Properties     []string `json:"properties"`
    ScenarioIDs    []string `json:"scenarioIds"`
    EvidenceIDs    []string `json:"evidenceIds"`
    GapIDs         []string `json:"gapIds"`
}
```

AI 基于 QueryTrace、Review、EvaluationEvidence 和 AgentOps 样本生成的能力画像只能是 `candidate`。只有经过 EvaluationEvidence、人工审核或规则门控确认后，才能成为 `verified` 并进入业务能力洞察的可信 Logic 支撑。

### 4.9 业务能力洞察视图模型

`CapabilityInsight` 是 AI 面向人生成的知识总结，可以运行时生成，也可以定期沉淀快照。它引用底层事实 ID，不复制事实本身，不作为系统执行的唯一依据。

```go
type CapabilityInsight struct {
    ID          string            `json:"id"`
    Title       string            `json:"title"`
    Scenario    string            `json:"scenario"`
    Summary     string            `json:"summary"`
    DataSupport CapabilityData    `json:"dataSupport"`
    LogicSupport CapabilityLogic  `json:"logicSupport"`
    ActionSupport CapabilityAction `json:"actionSupport"`
    EvidenceIDs  []string          `json:"evidenceIds"`
    SignalIDs    []string          `json:"signalIds"`
    GapIDs       []string          `json:"gapIds"`
    UpdatedAt    time.Time         `json:"updatedAt"`
}
```

报告内容必须能回链到底层图谱节点：本体版本、属性、实体、模型能力画像、Skill/SOP、工具、证据和运行信号。前端展示时应支持“从洞察跳回图谱高亮”，避免报告成为孤立文本。

模型能力画像进入洞察时必须区分状态：`verified ModelCapabilityProfile` 可以作为可信 Logic 支撑；`candidate ModelCapabilityProfile` 只能作为待确认线索展示，必须显式标记“AI 分析候选 / 证据不足”，不能让业务人员误以为能力已验证。

### 4.10 对知识运行引擎的影响

知识运行洞察工作台不是单独的监控页，它反向约束 Harvest 引擎必须从“本体查询引擎”升级为 **知识运行引擎**。引擎不只回答“某个实体和属性是什么”，还要解释“为什么系统做不好、缺口归因是什么、下一步该推动什么、产生了哪些可复用价值数据”。

#### 4.10.1 Trace-first 成为引擎基础约束

没有 trace，就没有飞轮。引擎至少要稳定产生并保留以下运行事实：

```text
QueryTrace
ReasoningTrace
ActionLog
ReviewDecision
AgentOps evidence reference
```

这些 trace 不是普通日志，而是生成 `OperationalSignal`、`CapabilityGap`、`ValueDataCandidate` 和 `CapabilityInsight` 的原料。

#### 4.10.2 引擎必须支持 Gap 归因

运行信号必须被归因到能力缺口类型：

```text
OperationalSignal
  → CapabilityGap(type)
```

建议第一阶段支持以下缺口类型：

| 缺口类型 | 典型信号 | 引擎解释 |
|----------|----------|----------|
| `OntologyGap` | query miss、无 EntityType / Property 命中 | 本体表达缺失 |
| `DataGap` | 字段缺失、实体覆盖不足 | 数据采集或入库不足 |
| `ModelSkillGap` | 有数据有规则但抽取/回答错误 | 模型在该本体语义下能力不足 |
| `ProcessGap` | 多次卡在人工或审核环节 | 业务流程或责任边界不清 |
| `ToolGap` | ActionLog 多次执行失败 | 外部工具或 Skill 执行链不稳定 |
| `PolicyGap` | 数据存在但不能入集、不能执行 | 合规、权限或审核策略限制 |

#### 4.10.3 Action 是修复意图，不是流程编排

引擎不实现 workflow engine。它只负责：

```text
CapabilityGap
  → 推荐 Action
  → 找到支撑 Action 的 SkillRef
  → 记录 ActionLog
```

执行细节属于 DinTalClaw：prompt、tool chain、memory、model routing、retry、streaming、runtime config 和 Skill 健康检查都不进入 Harvest。Harvest 只记录 Action 是否被触发、输入输出是什么、产生了哪些 Evidence / Signal / Candidate。

#### 4.10.4 模型能力治理成为判断输入

引擎不能只按模型名、成本或速度选择模型。模型能力必须在本体语义下被证据证明：

```text
ModelVersion
  → ModelCapabilityProfile(candidate)
  → EvaluationEvidence / ReviewDecision / Rule gate
  → ModelCapabilityProfile(verified)
```

当引擎解释一次回答或规划一次动作时，应能回答：

- 当前模型版本是否被证明支持该 `EntityType`？
- 是否支持该 `PropertyDef` 或 `RelationType`？
- 是否在该 `Scenario` / `TaskType` 下通过评测？
- 能力画像是 `candidate` 还是 `verified`？
- 支撑证据是什么？

#### 4.10.5 AgentOps 只能进入证据链

AgentOps 对引擎的作用是提供技术观测事实：

```text
AgentOps span / latency / cost / error / prompt sample
  → EvaluationEvidence 或 OperationalSignal
  → CapabilityGap / ModelCapabilityProfile
```

禁止直接推导：

```text
AgentOps latency 低 → 业务能力强
```

必须先绑定本体语义、任务类型和评测证据，才能进入 `ModelCapabilityProfile(verified)` 或 `CapabilityInsight`。

#### 4.10.6 最小闭环落地顺序

第一阶段不要一次性把所有概念建表。优先实现最小闭环：

```text
QueryTrace / ActionLog / ReviewDecision
  → OperationalSignal
  → CapabilityGap
  → Action + SkillRef
  → ValueDataCandidate
  → CapabilityInsight
```

第一阶段核心对象：

```text
Entity
ProvenanceEvidence
QualityState
QueryTrace
Action
SkillRef
ActionLog
OperationalSignal
CapabilityGap
ValueDataCandidate
ModelCapabilityProfile
EvaluationEvidence
CapabilityInsight
ReviewDecision
OntologyChange
```

第一阶段延后：

```text
Assertion 独立对象
Belief
ProofTrace
CapabilityInsightSnapshot 独立对象
ActionDefinition / Binding / Invocation / Outcome
SkillRuntime / SkillFlow / SkillStep
```

## 5. 交互设计 (Interaction Design)

### 5.1 元模型节点详情

点击 `PropertyMetaSchema` 等元模型节点时，右侧展示：

- 元模型定义与字段说明
- 必填字段与约束
- 当前有哪些本体定义实现它
- 投影到哪些运行组件

| 元模型 | 投影目标 | 驱动能力 |
|--------|----------|----------|
| `EntityTypeMetaSchema` | Identity Matcher / Lifecycle Manager | 去重、状态转换 |
| `PropertyMetaSchema` | Validator / QueryRouter / Indexer | 校验、查询、索引 |
| `RelationMetaSchema` | GraphQuerier / Planner | 建边、遍历、路径规划 |
| `ProvenanceMetaSchema` | ProvenanceTracker / AuditLog | 来源、派生、审计 |

### 5.2 本体类型节点详情

点击 `VehicleRecall` 时展示：

- 类型名、说明、identity fields
- 属性列表与关系列表
- 当前版本
- 实例数量与质量分布
- 版本变更历史
- 命中过该类型的历史问题

### 5.3 属性节点详情

点击 `VehicleRecall.affected_count` 时展示：

- 所属本体类型：`VehicleRecall`
- 实现元模型：`PropertyMetaSchema`
- 类型、required、semantic kind、validation
- provenance 粒度
- 新增/修改版本：如 `v1.1`
- 修改原因：如“用户频繁查询召回影响数量，当前本体缺少该属性”
- 命中的历史问题：如“宝马X3召回数量”
- 具备该属性的实体实例数量

### 5.4 问题节点详情

点击历史问题时展示完整调用链：

```mermaid
graph TD
    Q[用户问题] --> Intent[意图识别]
    Intent --> Hit[命中本体 / 属性 / 关系]
    Hit --> Plan[查询计划 OAG]
    Plan --> Exec[执行链]
    Exec --> Entity[实体结果]
    Entity --> Answer[回答文本]
    Answer --> Evidence[来源证据]
```

该详情应吸收现有 `query.html` 的能力，但新增“命中元模型/本体”的显式展示。

### 5.5 版本时间线

底部时间线展示统一事件流：

```mermaid
graph LR
    V10[v1.0 系统导入本体] --> V11[v1.1 新增 affected_count]
    V11 --> V12[v1.2 新增 severity_level]
    V12 --> V13[v1.3 新增 energy_type]

    V11 -.影响.-> Q1[宝马X3召回数量]
    V11 -.改变.-> P1[VehicleRecall.affected_count]
```

点击某个版本事件时，图谱高亮：

- 变化的本体类型或属性
- 相关用户问题
- 受影响的回答
- 相关证据或实体结果

### 5.6 模型能力视图

模型能力视图展示模型版本、能力画像、评测证据和本体语义的关系，用于回答“这个模型版本被证明能支持哪些任务、实体、属性或场景”。

点击 `ModelVersion` 时展示：

- 外部 artifact、来源平台、基础模型版本和训练数据引用
- 当前状态：registered / evaluating / active / retired
- 关联的 `ModelCapabilityProfile(candidate/verified)`
- 关联的 `EvaluationEvidence`
- 支撑或影响的 EntityType / Property / Scenario

点击 `ModelCapabilityProfile` 时展示：

- 状态：candidate / verified / rejected
- 生成来源：AI / human / rule
- 适用任务、实体、属性、场景
- 证据清单和 verdict
- 仍暴露的 `ModelSkillGap`

```mermaid
graph LR
    AgentOps[AgentOps<br/>技术观测样本] --> Evidence[EvaluationEvidence<br/>评测/运行证据]
    QueryTrace[QueryTrace<br/>业务查询样本] --> Evidence
    Review[Review<br/>人工修正样本] --> Evidence
    Evidence --> Candidate[ModelCapabilityProfile<br/>candidate]
    Candidate --> Gate{证据/人工/规则门控}
    Gate -->|通过| Verified[ModelCapabilityProfile<br/>verified]
    Gate -->|不足| Pending[candidate 保留]
    Gate -->|错误| Rejected[rejected]
    Verified --> Ontology[EntityType / Property / Scenario]
    Verified --> Insight[CapabilityInsight<br/>业务能力洞察]
```

AgentOps 节点只能作为技术观测样本入口。若没有转化为 `EvaluationEvidence` 并绑定本体语义，不能连接到 `verified ModelCapabilityProfile`，也不能支撑业务能力洞察。

### 5.7 业务能力洞察报告

工作台新增“业务能力洞察”视角，展示 AI 基于图谱事实生成的知识总结。报告应使用业务语言说明当前能力状态，并提供可点击引用回到图谱节点。

报告结构固定围绕 Data / Logic / Action / Evidence / Signal / Gap 展开：

```text
车辆召回问答能力洞察

当前系统可以可信回答召回原因、厂家和影响车辆数问题。

Data 支撑：
- OntologyVersion: vehicle_recall_ontology_v1.1
- EntityType: VehicleRecall
- Property: affected_count, recall_reason, manufacturer
- Query 只使用 verified 实体

Logic 支撑：
- ModelVersion: qwen3-auto-recall-extractor-v1
- ModelCapabilityProfile: verified，支持 VehicleRecall.affected_count 抽取
- EvaluationEvidence: affected_count 评测通过率 93%，人工抽检通过
- Rule: only_verified_entities

Action 支撑：
- Skill/SOP: vehicle_recall_qa_skill_v1
- Tools: query_entities, get_provenance

Evidence：
- affected_count 评测通过率 93%
- 最近审核批次通过
- 查询溯源 q-demo-001 可回放

Signals：
- OperationalSignal: low_confidence / manual_correction / query_miss

Gaps：
- DataGap: 生产批次 production_batch 覆盖不足
- ModelSkillGap: 新能源召回影响范围抽取仍需更多评测样本

Next Actions：
- 生成采集补数任务
- 沉淀 ValueDataCandidate 进入评测集候选
```

该视角不允许用户直接编辑能力定义；如发现缺口，应跳转到 §03 的本体微调、采集任务或模型能力证据补充流程。模型能力相关缺口应进入 `ModelSkillGap → ValueDataCandidate → 外部微调/评测平台 → ModelVersion → ModelCapabilityProfile(candidate) → EvaluationEvidence → verified` 闭环，而不是在报告中手工改结论。

## 6. 整改范围

### 6.1 第一阶段做

1. 新增统一 `CognitiveGraph` 视图模型。
2. 新增 `/api/cognitive-graph` 与 `/api/node/{id}`。
3. 新增或替换主入口为 `workbench.html`。
4. 图中展示元模型、本体、属性、关系、版本、实体、问题、回答、证据。
5. 版本时间线支持高亮影响范围。
6. 历史问题详情展示“问题 → 本体命中 → 数据 → 回答 → 证据”。
7. 新增模型能力视图，展示 `ModelVersion`、`ModelCapabilityProfile(candidate/verified)` 与 `EvaluationEvidence` 的证据链。
8. 新增业务能力洞察报告视角，总结当前业务场景下 Data / Logic / Action / Evidence / Signal / Gap 共同支撑的能力状态与缺口。

### 6.2 本节不做

1. 不做本体编辑。
2. 不做导师微调草案、审核、采集任务生成；这些归 §03。
3. 不接真实 LLM。
4. 不做用户新提问入口。
5. 不做图上直接编辑正式本体。
6. 不做数据库 schema 迁移。
7. 不引入 Vue/Vite/React 等前端构建链。

## 7. 实施分期

| 阶段 | 目标 | 验证方式 |
|------|------|----------|
| Phase 1 | 构建 `CognitiveGraph` 后端视图模型 | API 返回节点、边、统计、时间线 |
| Phase 2 | 新增 Workbench 页面骨架 | 能看到四层图与基础筛选 |
| Phase 3 | 补齐节点详情 | 点击元模型/本体/属性/问题能显示对应详情 |
| Phase 4 | 接入版本时间线高亮 | 点击版本事件能高亮影响节点 |
| Phase 5 | 接入模型能力视图 | 能区分 candidate / verified 能力画像及其证据 |
| Phase 6 | 回归旧页面能力 | 旧的查询链、Schema、实体信息不丢失 |

## 8. 验收标准

1. 能在一张图里看到 **元模型 → 本体 → 数据/问题/回答 → 证据/信号/缺口/能力洞察**。
2. 点击 `PropertyMetaSchema` 能看到它约束了哪些本体属性。
3. 点击 `VehicleRecall.affected_count` 能看到：
   - 所属本体类型
   - 实现哪个元模型
   - 哪个版本新增
   - 为什么新增
   - 哪些历史问题命中过
4. 点击历史问题“宝马X3召回数量”能看到：
   - 命中 `VehicleRecall`
   - 命中 `affected_count`
   - 查询了哪些实体
   - 回答是什么
   - 来源证据是什么
5. 时间线选择某个版本时，图中高亮该版本影响范围。
6. 不出现“让用户重新输入历史问题”的交互。
7. 模型能力视图必须显式区分 `candidate`、`verified`、`rejected`，不能把 AI 分析候选直接展示为已验证能力。
8. AgentOps 指标必须先转化为 `EvaluationEvidence` 或运行证据链，并绑定本体语义，不能直接作为模型能力或业务能力结论。
9. 业务能力洞察必须能回链到图谱事实节点，不能成为孤立报告。
10. 业务能力洞察不作为人工维护的 Capability Map，不要求业务人员手工建模能力。
11. 不违反 `harvest → ontology` 单向依赖和 LLM 归属约束。

## 9. 技术决策记录 (ADR)

### [ADR-001] 采用统一 CognitiveGraph 作为页面数据入口

- **Status**: Accepted
- **Context**: 当前页面分别从 `/api/schema`、`/api/entities`、`/api/traces`、`/api/ontology-changes` 取数据，各页面自行解释关系，导致元模型、本体、数据、问答割裂。
- **Decision**: 新增 `CognitiveGraph` 只读视图模型，将节点、边、统计、时间线统一输出给工作台。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 保持多 API 页面拼接 | 改动小 | 关系继续分散，难以表达闭环 | 临时 demo |
| 统一 `CognitiveGraph` | 关系显式、一张图承载闭环 | 需要新增视图模型构建层 | 本次整改 |
| 引入图数据库 | 查询能力强 | 过度设计，需要存储迁移 | 大规模生产图谱 |

- **Consequences**:
  - 好处：前端只关心图谱渲染，关系由后端统一建模。
  - 代价：需要设计稳定的节点 ID、边类型、详情解析。
  - 后续行动：若未来接生产存储，可将 `CognitiveGraph Builder` 的数据源替换为真实 Registry/Provenance 查询。

### [ADR-002] 第一阶段使用原生 HTML 而非引入前端框架

- **Status**: Accepted
- **Context**: 当前 `harvest-query-trace` 是 Go embed HTML demo。用户目标是先把溯源设计讲清楚，而不是建设完整产品前端。
- **Decision**: 第一阶段继续使用原生 HTML/CSS/JS，实现工作台页面和图谱交互。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 原生 HTML/CSS/JS | 改动小、可快速验证 | 复杂交互可维护性一般 | 当前整改阶段 |
| Vue/Vite | 组件化强 | 引入构建链，扩大范围 | 产品化阶段 |
| 接入 dintal-app | 统一平台体验 | 跨项目改动大 | 后续正式集成 |

- **Consequences**:
  - 好处：避免前端工程化分散本次重点。
  - 代价：页面文件会承载较多 JS，需要控制复杂度。
  - 后续行动：验证成功后再迁移到正式前端项目。

### [ADR-003] 工作台只展示历史事实，不提供新问题输入

- **Status**: Accepted
- **Context**: 溯源模块的核心是查看已经发生的查询调用链，而不是新的问答入口。之前让用户输入问题会混淆“查询入口”和“溯源分析”的边界。
- **Decision**: 工作台展示 `QueryTracer` 中已有历史问题，点击问题查看调用链、命中本体、回答和证据。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 新增问题输入框 | 体验像问答系统 | 偏离溯源分析目标 | 查询产品入口 |
| 只展示历史问题 | 边界清晰，符合溯源定位 | 不能现场发起新查询 | 本次整改 |
| 两者都做 | 功能完整 | 容易继续混乱 | 后续产品化 |

- **Consequences**:
  - 好处：用户能专注分析“系统为什么这么回答”。
  - 代价：无法通过页面生成新的 trace。
  - 后续行动：如需新查询，应在查询产品入口生成 trace，再进入工作台分析。

### [ADR-004] 业务能力作为 AI 洞察报告而非人工主数据

- **Status**: Accepted
- **Context**: 业务能力如果按企业架构 Capability Map 方式人工建模，会扩大 Harvest 元模型范围，偏离 Data / Logic / Action 的可执行闭环。工作台真正需要的是让人理解系统当前能做什么、靠什么做到、证据是什么、缺口在哪里。
- **Decision**: 业务能力在 §12 中定位为 `CapabilityInsight`：AI 基于图谱事实生成的人类可读知识总结。它引用底层 Data / Logic / Action / Evidence / Signal 节点，不作为执行主数据，不替代 Skill/SOP、本体版本、模型能力画像或审核结果。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 人工维护 Capability Map | 贴近传统企业架构 | 元模型膨胀，维护成本高，容易脱离运行事实 | 大型 EA 平台 |
| Skill 上轻量 capability 标签 | 简单，可作为语义锚点 | 不能完整解释能力状态 | Skill/SOP 声明 |
| AI 生成 CapabilityInsight | 基于运行事实、给人看、可回链图谱 | 不作为强执行对象，需要底层事实完整 | 知识运行洞察工作台 |

- **Consequences**:
  - 好处：保留“能力升级”的解释能力，同时避免构建重型能力主数据平台。
  - 代价：洞察质量依赖底层 trace、evidence、model profile 和 gap 记录质量。
  - 后续行动：产品化时可增加洞察快照，但仍不得替代底层事实对象。

### [ADR-005] 工作台命名升级为知识运行洞察工作台

- **Status**: Accepted
- **Context**: “本体认知图谱工作台”能表达元模型、本体、数据、问答之间的图谱关系，但随着模型能力治理、业务能力洞察、AgentOps 证据来源、OperationalSignal 和 CapabilityGap 被纳入同一视图，该名称过于本体中心，容易让人误解为只看 schema 或 ontology graph。
- **Decision**: 产品命名升级为“知识运行洞察工作台”。`CognitiveGraph` 继续作为内部 DTO / Builder 名称保留，用于承载节点、边、时间线和详情。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 本体认知图谱工作台 | 强调本体与图谱 | 覆盖不了模型能力、业务能力、信号和缺口闭环 | 早期本体溯源 Demo |
| 能力认知图谱工作台 | 强调能力视图 | 容易被误解成人工维护 Capability Map | 能力管理产品 |
| 知识运行洞察工作台 | 覆盖运行事实、证据、缺口和改进闭环 | 名称更抽象，需要副标题解释 | Harvest 当前阶段 |

- **Consequences**:
  - 好处：名称能容纳本体视图、模型能力视图、业务能力洞察和学习飞轮。
  - 代价：需要在文档和页面中解释“知识运行”不是监控面板，而是运行事实到改进闭环的洞察层。
  - 后续行动：代码层可暂时保留 `CognitiveGraph` 命名，避免为命名调整扩大改动范围。

### [ADR-006] 采用 Data / Logic / Action / Signal / Insight / Governance 作为知识运行元模型分层

- **Status**: Accepted
- **Context**: 多模型评审认为原 Data / Logic / Action / Insight / Governance 分类整体成立，但 `OperationalSignal` 与 `ValueDataCandidate` 放在 Action 层容易误导；它们不是动作，而是运行事实暴露出的信号和价值候选。同时 `Assertion`、`Belief`、`ProofTrace` 等哲学化对象存在第一阶段过度建模风险。
- **Decision**: 文档上采用 Data / Logic / Action / Signal / Insight / Governance 六类表达。Signal 作为飞轮连接器，承载 `OperationalSignal`、`ValueDataCandidate` 和 `CapabilityGap` 的运行闭环关系；工程第一阶段可先作为 `CognitiveGraph` L3 视图归类，不要求单独建复杂持久化模型。

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|----------|
| 五层分类，把 Signal 放 Action | 简单 | 容易把运行信号误解成动作对象 | 早期草案 |
| 六类分类，单独表达 Signal | 飞轮边界清晰，便于解释信号→缺口→动作 | 文档层多一类，需要说明不是新子系统 | 本次评审后方案 |
| 全部对象独立落表 | 查询直接 | 大而空，提前固化未验证概念 | 不采纳 |

- **Consequences**:
  - 好处：Signal / Gap / Candidate 的闭环关系更清晰，Action 保持克制。
  - 代价：需要在工作台视图和引擎说明中解释概念分类与物理落地不同。
  - 后续行动：第一阶段优先实现 trace → signal → gap → action → candidate → insight 的最小闭环。

## 10. 质量检查

- [x] 四大维度齐全（应用/技术/数据/ADR）
- [x] 所有图表使用 Mermaid
- [x] 系统边界清晰，外部依赖明确标注
- [x] 数据流向完整，无断裂链路
- [x] 技术选型有理由，未引入过度设计
- [x] 表格对比方案优劣
- [x] ADR 记录重大决策
- [x] 模型能力视图区分 candidate / verified / rejected
- [x] AgentOps 只作为技术观测事实来源，不直接作为业务能力结论
- [x] 业务能力洞察回链 Data / Logic / Action / Evidence / Signal / Gap
- [x] 中文解释清晰，术语使用一致
