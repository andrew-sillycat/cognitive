---
title: [业务推理] 推理引擎架构
version: v3.0
status: Draft
author: DinTal 架构组
date: 2026-05-28
last_updated: 2026-05-28
---

# [业务推理] 推理引擎架构 (Reasoning Engine)

> [业务推理] 是 Harvest 面向 Agent 的推理编排层。它不生产事实，不裁决事实，不直接读取 Registry / GraphStore / RAG / Warehouse；它只消费 [[事实消费] OAG 可信业务[事实消费]图层](08-oag-consumption.md) 暴露的 `business_graph_query`、`ONTOLOGY_SCHEMA.md`、`KNOWLEDGE_REPORT.md` 和证据回钻能力，把用户问题转成可执行、可解释、可追溯的推理过程。

---

## 9.1 产品主旨：基于 OAG 的推理编排层

[事实消费] 回答“可信事实怎么被查、被看、被投影、被回钻”。[业务推理] 回答“用户到底想问什么、需要查哪些可信事实、如何基于事实和规则形成结论、如何把结论解释给用户”。

一句话定位：

> **[业务推理] Reasoning Engine = Intent Extraction + OAG Query Planning + Rule Evaluation + Answer Assembly。**

[业务推理] 的核心链路：

```text
User / Agent Task
  -> Intent Extraction
  -> Reasoning Plan
  -> business_graph_query
  -> Rule Evaluation / Composition
  -> Answer Assembly
  -> Evidence / Provenance Citation
  -> optional GapSignal / ActionRequest
```

```mermaid
graph TD
    User[User / Agent Task] --> Intent[Intent Extraction]
    Intent --> Plan[Reasoning Plan]
    Plan --> Query[business_graph_query]
    Query --> OAG[[事实消费] OAG]
    OAG --> Result[OAGQueryResult]
    Result --> Rule[Rule Evaluation]
    Rule --> Answer[Answer Assembly]
    Answer --> Response[Answer + Evidence + Next Action]
    Plan --> Gap[GapSignal]
```

核心原则：

| 原则 | 说明 |
|------|------|
| OAG-only | [业务推理] 只通过 `business_graph_query` 获取事实和证据，不直连底层存储。 |
| 规则优先 | 能由本体规则和确定性查询解决的问题，不调用 LLM。 |
| LLM 受控 | LLM 用于复杂意图理解、摘要、解释和自然语言组织，不拥有事实写入权。 |
| 可追溯 | 每个结论必须能回到 OAG 返回的 object、relation、evidence 和 provenance。 |
| 不裁决事实 | 冲突、质量状态、审核裁决属于 [事实入库]，不在 [业务推理] 决定。 |

---

## 9.2 与 [事实入库] / [事实消费] / [溯源治理] / [认知中心] 的边界

| 模块 | 核心问题 | 输入 | 输出 | [业务推理] 不越界 |
|------|----------|------|------|-------------|
| [事实入库] Fact Ingestion | 候选能不能成为事实？人如何审核和纠错？ | Candidate、Evidence、Provenance、ReviewTask | Entity、RelationInstance、FactProvenance、quality_state、ReviewDecision | [业务推理] 不做冲突仲裁，不改 quality_state，不能替 Reviewer 决策。 |
| [事实消费] OAG Consumption | 事实如何被消费？ | Registry、RelationInstance、Provenance、Raw Evidence | `business_graph_query`、OAG View、投影、报告 | [业务推理] 不直连 Registry / GraphStore / RAG / Warehouse。 |
| [业务推理] Reasoning Engine | 如何基于可信事实推理和回答？ | 用户问题、Agent 任务、OAG 能力 | ReasoningPlan、Answer、EvidenceCitation、GapSignal | [业务推理] 不生产事实，不写 Registry。 |
| [溯源治理] Tracing / Provenance | 如何解释事实、查询、回答和缺口的全链路？ | FactProvenance、OAG trace、ReasoningTrace | Trace 查询、回放、审计解释 | [业务推理] 只写推理过程 trace，不写事实 provenance。 |
| [认知中心] Cognitive Workbench | 系统如何运营和演进？ | 运行指标、缺口、反馈、评估 | OperationalSignal、优化建议、策略演进 | [业务推理] 只产生信号，不自动改策略。 |

[业务推理] 可以发现”答案缺数据”或”事实存在冲突标记”，但处理方式是返回 `GapSignal`、`needs_review` 提示或 `ActionRequest`。它不能绕过 [事实入库] 自行采集、写入或改状态。

---

## 9.3 Reasoning Intent：用户问题的结构化表达

Reasoning Intent 是 [业务推理] 的输入规范。它把自然语言问题转成可规划对象，但不绑定具体存储实现。

```yaml
ReasoningIntent:
  intent_id: intent_001
  user_query: "比亚迪汉在广东能拿补贴吗？"
  domain: auto_retail
  goal: eligibility_check
  target_objects:
    - entity_type: VehicleTrim
      constraints:
        brand: 比亚迪
        series: 汉
  requested_output:
    format: answer_with_evidence
    fields: [eligible, amount, policy_basis]
  constraints:
    region: 广东
    time_scope: current
  confidence: 0.92
  unresolved_slots: []
```

最小字段：

| 字段 | 说明 |
|------|------|
| `goal` | 用户想完成的业务目标，如属性查询、关系查询、资格判定、对比分析。 |
| `target_objects` | 目标业务对象，使用 ontology entity / relation 名称。 |
| `constraints` | 地区、时间、状态、筛选条件。 |
| `requested_output` | 希望返回的结构、字段和解释粒度。 |
| `unresolved_slots` | 缺失槽位；无法补齐时触发澄清问题或 GapSignal。 |

### 9.3.1 三层意图路由

[业务推理] 保留三层意图识别，但输出统一的 `ReasoningIntent`。

```mermaid
graph TD
    Q[User Query] --> L1[Layer 1<br/>Rule Matching]
    L1 -->|hit| Intent[ReasoningIntent]
    L1 -->|miss / partial| L2[Layer 2<br/>Embedding Match]
    L2 -->|hit| Intent
    L2 -->|uncertain| L3[Layer 3<br/>LLM Structured Extraction]
    L3 --> Intent
```

| 层级 | 作用 | 依赖 | 输出 |
|------|------|------|------|
| L1 Rule Matching | 高精度命中常见业务表达 | `ONTOLOGY_SCHEMA.md`、同义词、QueryView | 完整或部分 Intent |
| L2 Embedding Match | 处理模糊表达、别名和近义问题 | OAG Schema / Knowledge Report 的向量索引 | 候选 entity / field / relation |
| L3 LLM Extraction | 处理复杂、多目标、多轮上下文 | DinTalClaw LLM Runtime | 结构化 Intent + 置信度 |

约束：

- LLM 只提取 Intent，不直接回答事实问题。
- Intent 中的 entity_type、field、relation 必须能映射到 OAG Schema。
- 无法映射时返回澄清问题，不猜测底层字段。

---

## 9.4 Reasoning Plan：Intent 到 OAG 查询计划

Reasoning Plan 是 [业务推理] 的执行计划。它只能包含 OAG 查询、规则求值、结果组合和回答组织步骤。

```yaml
ReasoningPlan:
  plan_id: plan_001
  intent_id: intent_001
  steps:
    - step_id: locate_vehicle
      type: oag_query
      query:
        query_type: object_search
        entity_type: VehicleTrim
        filters:
          brand: 比亚迪
          series: 汉
    - step_id: find_policy
      type: oag_query
      depends_on: [locate_vehicle]
      query:
        query_type: object_search
        entity_type: SubsidyPolicy
        filters:
          region: 广东
          status: effective
    - step_id: eligibility_rule
      type: rule_eval
      depends_on: [locate_vehicle, find_policy]
      rule: auto_retail.subsidy_eligibility
    - step_id: assemble_answer
      type: answer_assembly
      depends_on: [eligibility_rule]
```

计划步骤类型：

| Step Type | 说明 | 是否允许访问底层存储 |
|-----------|------|----------------------|
| `oag_query` | 调用 [事实消费] `business_graph_query` | 否，只调用 OAG |
| `rule_eval` | 基于 OAG 结果执行本体规则 | 否 |
| `compose` | 合并多个 OAG 结果 | 否 |
| `answer_assembly` | 组织回答、引用证据、生成解释 | 否 |
| `gap_signal` | 标记缺口或需要补采 | 否 |

禁止的计划步骤：

```text
registry_sql
graphstore_traverse_direct
ragflow_search_direct
warehouse_sql
update_quality_state
write_entity
review_decision
```

这些能力属于 [事实消费] 实现细节、[事实入库] 入库或审核，不进入 [业务推理] plan。

---

## 9.5 OAG Query Execution：只调用 business_graph_query

[业务推理] Executor 只接受 `ReasoningPlan`，逐步调用 `business_graph_query`，并收集 `OAGQueryResult`。

```mermaid
sequenceDiagram
    participant A as Agent
    participant R as [业务推理] Reasoning Engine
    participant O as [事实消费] OAG business_graph_query

    A->>R: user_query
    R->>R: extract ReasoningIntent
    R->>R: build ReasoningPlan
    loop each oag_query step
        R->>O: business_graph_query(query_type, filters, scope)
        O-->>R: OAGQueryResult(objects, relations, evidence, warnings)
    end
    R->>R: rule_eval / compose / answer_assembly
    R-->>A: answer + evidence citations + warnings
```

`OAGQueryResult` 是 [业务推理] 的事实输入边界。[业务推理] 只能消费其中的：

| 数据 | 用途 |
|------|------|
| `objects` | 业务对象属性、质量状态、展示字段。 |
| `relations` | 关系、邻居、路径或 RelationView 结果。 |
| `evidence` | 证据摘要、raw_item_id、object_uri、locator。 |
| `source_summary` | 来源数量、来源类型、可信摘要。 |
| `warnings` | 权限不足、冲突、缺失、投影过期等提示。 |
| `trace` | 查询计划、回钻键、provenance refs。 |

当 OAG 返回 `conflicted`、`unverified`、`permission_denied` 或 `insufficient_evidence` 时，[业务推理] 必须在回答中显式标注，不能把不确定事实包装成确定结论。

---

## 9.6 Rule Evaluation：本体声明驱动的轻量规则求值

[业务推理] 可以执行规则推理，但规则来源必须是 ontology / model pack 声明，不在引擎里硬编码行业逻辑。

```yaml
rule:
  id: auto_retail.subsidy_eligibility
  input:
    vehicle: VehicleTrim
    policy: SubsidyPolicy
  when:
    - vehicle.energy_type in [纯电, 插混]
    - policy.region == request.region
    - policy.status == effective
  then:
    eligible: true
    confidence: 0.9
    evidence_required: [policy_basis]
```

执行原则：

1. 规则只消费 OAG 返回的 object / relation / evidence。
2. 规则输出是推理结论，不写回 Registry。
3. 规则命中但证据不足时，输出 `needs_evidence` 或 `GapSignal`。
4. 规则结果必须保留输入 fact refs，供回答引用和 [溯源治理] 回放。

LLM 的角色：

| 场景 | 是否用 LLM | 说明 |
|------|------------|------|
| 简单属性查询 | 否 | OAG 直接回答。 |
| 资格判定规则完整 | 否 | 规则确定性执行。 |
| 多对象对比摘要 | 可用 | LLM 组织语言，但事实来自 OAG。 |
| 政策长文解释 | 可用 | LLM 摘要 OAG / RAG 投影返回的证据片段。 |
| 事实冲突仲裁 | 不用 | 属于 [事实入库]。 |

---

## 9.7 Answer Assembly：结论、证据、置信说明、下一步动作

Answer Assembly 把 OAG 结果和规则结果组织成 Agent 可返回的结构化回答。

```yaml
ReasoningAnswer:
  answer: "比亚迪汉在广东当前符合新能源补贴条件，需以政策有效期和车型配置为准。"
  conclusion:
    eligible: true
    confidence: 0.9
  evidence:
    - object_id: policy_001
      title: 广东新能源补贴政策
      raw_item_id: raw_123
      locator: page:2#section:申请条件
    - object_id: vehicle_trim_001
      field: energy_type
      value: 纯电
  warnings:
    - "补贴金额以最新政策公告为准。"
  next_actions:
    - type: ask_user
      label: "是否需要查看申请材料清单？"
```

回答原则：

| 原则 | 说明 |
|------|------|
| 先结论 | 用户问题能回答时先给结论，再给依据。 |
| 标注不确定性 | OAG warning、低置信、冲突、证据不足必须显式说明。 |
| 引用证据 | 关键结论必须带 evidence citation 或 provenance ref。 |
| 不编造 | OAG 没返回的事实不能由 LLM 补全。 |
| 动作外置 | 需要采集、审核、订阅、导出时，输出 ActionRequest，不直接执行。 |

### 9.7.1 AnswerCitation

[业务推理] 的引用不是重新证明事实来源，而是把回答中的结论绑定到 OAG 返回的证据和查询结果。

```yaml
AnswerCitation:
  citation_id: cite_001
  answer_id: answer_001
  claim_path: conclusion.eligible
  source:
    query_id: q_002
    object_id: policy_001
    evidence_ref: raw_123#page:2#section:申请条件
    provenance_ref: prov_456
  usage: supports
```

引用粒度：

| 粒度 | 用途 |
|------|------|
| `claim_path` | 标明回答中哪一个结论被支撑。 |
| `query_id` | 回到哪次 OAG 查询。 |
| `object_id` / `relation_id` | 回到哪个 OAG object / relation。 |
| `evidence_ref` | 回到证据摘要或 raw evidence anchor。 |
| `provenance_ref` | 回到 [事实入库] 固化的 FactProvenance。 |

---

## 9.8 GapSignal 与 ActionRequest

[业务推理] 可以发现缺口，但不直接采集或写入。

```yaml
GapSignal:
  gap_id: gap_001
  gap_type: missing_fact
  intent_id: intent_001
  plan_id: plan_001
  missing:
    entity_type: VehicleTrim
    fields: [battery_warranty_policy]
  evidence_of_absence:
    - query_id: q_003
      query_type: object_lookup
      filters:
        entity_type: VehicleTrim
        field: battery_warranty_policy
      result_count: 0
  reason: "OAG 查询无结果，且 KNOWLEDGE_REPORT 未覆盖该字段。"
  suggested_action:
    type: supply_request
    target: [采集适配] Data Supply Runtime
```

常见缺口：

| 缺口 | [业务推理] 行为 | 后续归属 |
|------|----------|----------|
| 对象不存在 | 返回无法确认 + GapSignal | [采集适配] / [认知中心] 判断是否补采 |
| 字段缺失 | 返回部分回答 + 缺失字段 | [采集适配] 补采或 [事实入库] 审核补录 |
| 事实冲突 | 标注冲突，不做仲裁 | [事实入库] |
| 权限不足 | 返回权限提示 | Runtime / 权限系统 |
| 投影不可用 | 标注 OAG warning，可降级查询 | [事实消费] |

ActionRequest 只表达“建议下一步”，不在 [业务推理] 内执行有副作用操作。

GapSignal 必须带 `evidence_of_absence`。它证明“[业务推理] 按某个 OAG 查询查过，但结果为空、不足、权限不足或证据不足”，而不是主观判断缺数据。

---

## 9.9 ReasoningTrace 与 [溯源治理] Provenance

[业务推理] 负责回答过程的可解释性，不负责事实本身的来源证明。事实来源证明仍由 [事实入库] FactProvenance 和 [事实消费] EvidenceSummary 提供。

```text
[事实入库] FactProvenance
  证明：这个事实从哪来、怎么入库、谁裁决。

[事实消费] OAG Evidence / Trace
  证明：这个事实如何被消费、如何回钻到证据。

[业务推理] ReasoningTrace
  证明：这个回答为什么这样推理、查了哪些事实、哪些事实缺失、哪些规则命中。

[溯源治理] Tracing / Provenance
  统一查询、回放和解释以上链路。
```

ReasoningTrace 最小结构：

```yaml
ReasoningTrace:
  trace_id: reason_trace_001
  user_query: "比亚迪汉在广东能拿补贴吗？"
  intent:
    intent_id: intent_001
    goal: eligibility_check
    target_objects: [VehicleTrim, SubsidyPolicy]
  plan:
    plan_id: plan_001
    steps:
      - step_id: locate_vehicle
        type: oag_query
        query_ref: q_001
      - step_id: find_policy
        type: oag_query
        query_ref: q_002
      - step_id: eligibility_rule
        type: rule_eval
  oag_queries:
    - query_id: q_001
      query_type: object_search
      result_refs: [vehicle_trim_001]
      evidence_refs: [prov_001]
    - query_id: q_002
      query_type: object_search
      result_count: 0
  rule_evaluations:
    - rule_id: auto_retail.subsidy_eligibility
      status: skipped
      reason: "missing SubsidyPolicy"
  gap_signals:
    - gap_id: gap_001
      reason: missing_fact
      based_on_query: q_002
  answer:
    answer_id: answer_001
    conclusion: unable_to_confirm
    citations: [q_001]
    warnings: ["缺少广东有效补贴政策事实"]
```

[溯源治理] 应能从一个回答反查完整链路：

```text
answer_id
  -> reasoning_trace_id
  -> intent_id / plan_id
  -> business_graph_query ids
  -> OAG object / relation refs
  -> FactProvenance ids
  -> Raw Evidence refs
  -> [采集适配] SupplyRun / raw_item
```

边界：

| [业务推理] 可以写 | [业务推理] 不能写 |
|------------|------------|
| ReasoningTrace | FactProvenance |
| AnswerCitation | Entity / RelationInstance |
| GapSignal | `quality_state` |
| ActionRequest | ReviewDecision |
| OAG query trace refs | RawEvidence |

如果 GapSignal 后续触发补采，链路应是：

```text
[业务推理] GapSignal
  -> [认知中心] 运营 / 策略判断
  -> [采集适配] 创建 Supply Task
  -> [事实入库] 新[事实入库]
  -> [事实消费] OAG 可查
  -> 下一次 [业务推理] 才能回答
```

---

## 9.10 技术架构与运行形态

[业务推理] 运行在 Harvest / DinTalClaw 的编排边界内：Harvest 提供 OAG 查询和规则执行能力，DinTalClaw 提供 Agent Runtime、LLM 调用、Tool 调度和 UI 交互。

| 组件 | 职责 | 技术边界 |
|------|------|----------|
| IntentExtractor | 三层意图识别，输出 ReasoningIntent | 可调用 DinTalClaw LLM Runtime，但不直接调 LLM SDK。 |
| ReasoningPlanner | 生成 ReasoningPlan | 只生成 OAG query / rule / compose / answer steps。 |
| OAGQueryExecutor | 调用 `business_graph_query` | 不直接访问 Registry / GraphStore / RAG / Warehouse。 |
| RuleEvaluator | 执行本体声明规则 | 不硬编码行业规则，不写事实。 |
| AnswerBuilder | 组织回答和证据引用 | 可调用 LLM 做摘要，但不得编造事实。 |
| GapDetector | 产出 GapSignal | 不直接触发采集副作用。 |

```mermaid
graph TD
    Runtime[DinTalClaw Runtime<br/>Agent / LLM / Tool] --> RE[[业务推理] Reasoning Engine]
    RE --> Intent[IntentExtractor]
    RE --> Planner[ReasoningPlanner]
    RE --> Executor[OAGQueryExecutor]
    RE --> Rules[RuleEvaluator]
    RE --> Answer[AnswerBuilder]
    Executor --> Tool[[事实消费] business_graph_query]
    Tool --> OAG[OAG Query Service]
    OAG --> Facts[(Registry / Relation / Provenance via [事实消费])]
    Answer --> Runtime
```

依赖约束：

- harvest / ontology 不持有 LLM provider。
- [业务推理] 不 import LLM SDK；LLM 调用由 DinTalClaw Runtime 代理。
- [业务推理] 不直接操作数据库。
- [业务推理] 不读写 DinTalClaw statsdb。
- 所有事实访问必须经过 [事实消费] OAG。

---

## 9.11 Use Cases

### 9.11.1 单实体属性查询

```text
用户：比亚迪汉 EV 旗舰版续航多少？

1. IntentExtractor 识别 goal = property_lookup。
2. Planner 生成 object_search / object_lookup OAG 查询。
3. business_graph_query 返回 VehicleTrim.range_km、quality_state、evidence。
4. AnswerBuilder 返回续航值和来源。
```

特征：规则优先，无需 LLM 推理。

### 9.11.2 关系查询

```text
用户：比亚迪有哪些车型被召回过？

1. IntentExtractor 识别 VehicleBrand -> VehicleTrim -> VehicleRecall 关系问题。
2. Planner 生成 relation / neighborhood OAG 查询。
3. OAG 返回关系视图和召回对象摘要。
4. AnswerBuilder 输出列表、时间、影响范围和证据入口。
```

[业务推理] 不决定 GraphStore 怎么遍历；这是 [事实消费] 的实现细节。

### 9.11.3 资格判定

```text
用户：比亚迪汉在广东能拿补贴吗？

1. 定位 VehicleTrim。
2. 查询 SubsidyPolicy。
3. RuleEvaluator 执行 subsidy_eligibility。
4. AnswerBuilder 输出 eligible / amount / policy_basis。
```

规则不写 Registry，只形成当前问答结论。

### 9.11.4 对比分析

```text
用户：比亚迪汉和 Model 3 哪个更适合家用？

1. Planner 查询两个 VehicleTrim 的核心属性和证据摘要。
2. RuleEvaluator 执行可确定的维度比较，如空间、价格、续航。
3. LLM 只负责把 OAG 事实和规则结果组织成自然语言建议。
4. AnswerBuilder 标注“主观建议”和事实依据。
```

主观建议必须和事实结论分开表达。

### 9.11.5 缺口发现

```text
用户：这款车电池质保政策是什么？

1. OAG 查询无结果。
2. Planner 检查 KNOWLEDGE_REPORT 和 QueryView，确认该字段可查询但当前缺失。
3. [业务推理] 返回无法确认，并产生 GapSignal。
4. 是否补采由 [采集适配] / [认知中心] 决定。
```

[业务推理] 不能为了回答问题绕过 OAG 去搜索外网。

---

## 9.12 Phase 1 范围

Phase 1 做：

- ReasoningIntent 最小结构。
- 三层意图识别框架：规则优先，Embedding / LLM 作为可选兜底。
- ReasoningPlan：只包含 OAG query、rule_eval、compose、answer_assembly、gap_signal。
- OAGQueryExecutor：只调用 `business_graph_query`。
- 轻量 RuleEvaluator：执行本体声明的确定性规则。
- AnswerBuilder：结论、证据引用、warning、next_action。
- AnswerCitation：把回答 claim 绑定到 OAG query、object / relation、evidence 和 provenance ref。
- ReasoningTrace：记录 intent、plan、OAG query、rule evaluation、gap 和 answer 的推理过程。
- GapSignal：只产出信号，不执行采集副作用。

Phase 1 不做：

- 不直连 Registry / GraphStore / RAGFlow / Warehouse / OBS。
- 不做多源冲突仲裁。
- 不修改 `quality_state`。
- 不执行 ReviewDecision。
- 不构建 dataset / 数据飞轮。
- 不做模型包迁移。
- 不做多 Agent debate、vote、autonomous planning。
- 不让 LLM 自主决定事实真假。

---

## 9.13 验收标准

1. [业务推理] 明确站在 [事实消费] OAG 之上，只通过 `business_graph_query` 获取事实。
2. 文档中不再把 Registry / GraphStore / RAGFlow / Warehouse 作为 [业务推理] 直接依赖。
3. ReasoningIntent 能表达属性查询、关系查询、资格判定、对比分析和缺口发现。
4. ReasoningPlan 只包含 OAG query、rule_eval、compose、answer_assembly、gap_signal。
5. RuleEvaluator 只消费 OAG 结果，不写 Registry。
6. AnswerBuilder 必须引用 OAG evidence / provenance，不允许编造 OAG 未返回的事实。
7. GapSignal 只表达缺口和建议动作，不直接触发采集副作用。
8. [业务推理] 不做多源冲突仲裁，不修改 `quality_state`，不执行 ReviewDecision。
9. LLM 只用于复杂意图提取、摘要和表达组织，不拥有事实裁决或写入权。
10. [业务推理] 与 [事实入库]、[事实消费]、[溯源治理]、[认知中心] 的职责边界清晰，不重复定义其他章节的能力。
11. ReasoningTrace 能记录 intent、plan、OAG query、rule evaluation、gap 和 answer。
12. AnswerCitation 能把回答 claim 绑定到 OAG evidence / provenance。
13. GapSignal 必须包含 `evidence_of_absence`，证明缺口来自 OAG 查询结果。
14. [溯源治理] 能从 answer_id 反查 reasoning_trace、OAG query、FactProvenance 和 Raw Evidence。
