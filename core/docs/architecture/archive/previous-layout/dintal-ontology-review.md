# dintal-ontology 架构评审：从 Palantir 对标转向 AI-native Ontology Kernel

## 一、总体判断

`dintal-ontology.md` 不能简单按“是否复刻 Palantir Foundry / OSDK”来评价。

更准确的判断是：

> `dintal-ontology` 不是一个低代码平台，也不是一个企业级集中式 Operational Ontology；它更像是面向 AI Agent 运行时的嵌入式 Ontology Kernel，是 Agent 的本地认知底座。

如果用 Palantir 的完整平台形态来打分，它会显得缺少 Interface、Action、Application Binding、Simulation、企业级 Policy 等能力。但这不是它当前阶段的真正问题。

它真正应该回答的问题不是：

```text
它离 Palantir 还差哪些模块？
```

而是：

```text
它是否能让 AI Agent 在本地运行时中更稳定地理解世界、查询事实、判断可信度、规划动作、验证结果、沉淀经验？
```

从这个 AI-native 视角看，`dintal-ontology.md` 的方向是成立的，而且比“把 Palantir 缩小成 Go library”的表述更有价值。

当前评分建议：

| 评价视角 | 分数 | 说明 |
|---|---:|---|
| Palantir 完整平台对标 | 7.2 / 10 | Data / Registry / Provenance 很强，但缺 Operational Ontology 的 Action、Interface、Application、Simulation 闭环 |
| AI-native Ontology Kernel | 8.0 / 10 | 作为 Agent 本地认知内核，边界克制、低延迟、可嵌入、溯源意识强，方向更合理 |

更推荐采用第二种评价坐标。

---

## 二、评价坐标转换：从低代码平台到 Agent 认知内核

### 2.1 不应把 Palantir 当成唯一目标形态

Palantir Foundry 的 Ontology 是企业级平台中的“行动语义层”：

```text
Data → Logic → Action → Decision
```

它服务的对象包括：

- 企业数据治理；
- 低代码应用；
- Action Runtime；
- 多租户权限；
- 审计与合规；
- 工作流；
- AI Agent 安全执行；
- What-if 推演。

而 `dintal-ontology` 的更合理定位是：

```text
Observe → Understand → Plan → Act → Verify → Learn
```

它服务的第一用户不是低代码开发者，而是 AI Agent。

所以它不应该在 Phase 1 追求：

- 低代码 Application Binding；
- 企业级 Action Runtime；
- 复杂 Policy Engine；
- 多租户组织治理；
- 大型可视化应用生态；
- Palantir 式完整 Simulation 系统。

这些能力如果过早进入，会把一个清晰的 Agent 内核拖成一个半成品平台。

### 2.2 正确的核心问题

AI-native 视角下，`dintal-ontology` 应该优先回答五个问题：

| Agent 问题 | Ontology 应提供的能力 |
|---|---|
| 我面对的是什么对象？ | EntityType / Property / Relation |
| 这个事实可信吗？ | Provenance / Evidence / Confidence / QualityState |
| 我应该查哪里？ | Projection / StorageView / Query Contract |
| 我可以做什么？ | Capability / Tool Contract |
| 做完以后如何验证和学习？ | Event / ReasoningTrace / Verification |

这比“是否有 Palantir 的全部元对象”更关键。

---

## 三、设计哲学重评

### 3.1 本体即 Agent 的认知契约

文档中“本体 YAML 是系统中所有模块的唯一真相源”这个判断是正确的。

但从 AI-native 角度，它不只是工程配置契约，而是 Agent 的认知契约：

```text
Ontology = Agent 理解世界、约束行动、解释答案的语义边界
```

它不应该只驱动：

- EntityID 计算；
- Validator；
- Scheduler；
- Storage Router；
- Conflict Resolver；
- Provenance Tracker。

它还应该逐步驱动：

- Agent 可以理解哪些对象；
- Agent 可以泛化哪些语义能力；
- Agent 可以调用哪些工具；
- Agent 需要什么证据才能回答；
- Agent 执行动作后如何验证；
- Agent 的推理过程如何被审计。

这是比 Palantir 对标更原生的 AI 架构问题。

### 3.2 嵌入式 Go library 是优势，不是简化版 Palantir

文档把 Palantir 类比为 MySQL，把 `dintal-ontology` 类比为 SQLite。这个类比有启发，但容易误导。

更准确的说法是：

```text
Palantir Foundry Ontology = 企业级操作语义平台

dintal-ontology = Agent Runtime 内部的认知内核
```

嵌入式架构的价值不是“以后可以替换 Store 升级成 Palantir”，而是：

- Agent 高频查询 Schema 时不需要远程 RPC；
- Agent 推理循环可以低延迟访问实体、规则、来源和状态；
- 本体可以随 Agent 模型包一起分发；
- 单 Agent / 小团队场景更容易落地；
- 工程边界清晰，不被平台化复杂度拖垮。

因此，Phase 1 选择 embedded library 是正确的。

但文档需要弱化“未来服务化只需替换 Store interface”的表述。服务化不是存储替换，而是权限、版本、审计、Action、Projection、缓存一致性等边界的重新设计。

### 3.3 Provenance 是最强设计点

当前文档最成熟的部分仍然是 Provenance。

它区分：

| 概念 | 含义 |
|---|---|
| Origin | 数据从哪里来 |
| Derivation | 数据如何被抽取、推理或生成 |
| Mutation | 数据被谁修改过、为什么修改 |
| Confidence | 系统为什么相信这个值 |
| Evidence | 可回查的证据位置 |

这非常适合 AI Agent。

因为 Agent 需要的不是单纯字段值，而是：

```text
value + source + evidence + extraction method + confidence + review state + mutation history
```

没有 Provenance，Agent 的回答会退化为“看起来合理”；有 Provenance，Agent 才能回答：

```text
我为什么相信这个事实？
这个事实来自哪里？
是否被人工审核？
是否有冲突版本？
如果我基于它行动，风险是什么？
```

这一点应该被提升为 `dintal-ontology` 的核心卖点。

### 3.4 状态模型需要从数据状态扩展到认知状态

当前文档已有：

```text
quality_state
sync_state
business_state
```

这对可信数据内核是足够的。

但如果面向 Agent 原生架构，还需要逐步补齐认知过程状态：

```text
hypothesis_state
verification_state
reasoning_state
action_state
learning_state
```

注意，这不是要求马上实现复杂工作流，而是要在元模型中承认：

> Agent 不只是读取实体状态，也会形成假设、执行验证、调用工具、记录失败、沉淀经验。

---

## 四、真正需要补的 AI-native 元模型

原先如果按 Palantir 对标，会说缺 Interface、Event、Action、Scenario、Application Binding。

但按 AI-native 视角，应该换一种说法。

真正需要补的是四类更小、更贴近 Agent 的元模型：

```text
Interface / SharedProperty
Capability / ToolContract
Event / ReasoningTrace
Hypothesis / Verification
```

### 4.1 Interface / SharedProperty：不是低代码组件契约，而是 Agent 语义泛化契约

Interface 和 SharedProperty 仍然重要，但原因不是“要支持低代码应用”。

它们对 Agent 的意义是：

> 让 Agent 不必为每个行业实体重新学习一套字段名，而是能面向稳定语义能力进行推理和编排。

例如不同领域可能有：

```text
Dealer.latitude
Store.geo_lat
Warehouse.location.lat
Hospital.position.latitude
```

如果没有 SharedProperty，Agent 只能记住具体字段。

如果有 Interface / SharedProperty，可以抽象为：

```text
Locatable.latitude
Locatable.longitude
```

这使 Agent 能形成跨实体、跨行业的能力泛化。

建议补充轻量元模型：

```yaml
InterfaceType:
  name: string
  description: string
  shared_properties:
    - name: string
      type: string
      semantic_role: string
      required: bool

InterfaceImplementation:
  entity_type: string
  interface: string
  property_bindings:
    shared_property: entity_property
```

Phase 1 不需要做低代码 UI 绑定，只需要让 Agent Projection 能回答：

```text
哪些实体是 Locatable？
哪个字段代表 latitude？
哪个字段代表 risk_score？
哪个实体可以被 assigned / approved / ranked？
```

### 4.2 Capability / ToolContract：不是企业 Action Runtime，而是 Agent 工具调用边界

原先说缺 ActionType，但更准确的是：

> Dintal 不应该一开始复制 Palantir 的 Action Runtime，而应该先定义 Agent 可调用能力的契约。

AI Agent 最危险的地方不是不能查数据，而是会在语义不清、权限不清、输入不清、后果不清的情况下调用工具。

因此需要的是：

```yaml
CapabilityType:
  name: string
  description: string
  target_entity: string
  tool_name: string

  inputs:
    - name: string
      type: string
      source: user_input|entity_property|constant|inferred
      required: bool

  preconditions:
    - rule_id: string

  effects:
    - type: update_entity|emit_event|external_call|create_task
      target: string

  verification:
    success_condition: string
    failure_condition: string

  governance:
    requires_reason: bool
    requires_approval: bool
    audit_level: none|basic|full
```

这比完整 Action Runtime 更轻，也更适合 Agent-native 架构。

Ontology 不负责执行工具，但要定义：

- 这个工具在语义上做什么；
- 输入从哪里来；
- 调用前必须满足什么条件；
- 调用后如何验证；
- 是否需要人工确认；
- 需要记录哪些审计信息。

这样 Agent 的行动就不是 prompt 自由发挥，而是在 Ontology 声明的 Capability Boundary 内完成。

### 4.3 Event / ReasoningTrace：不是只有业务事件，还包括 Agent 认知事件

原先说缺 EventType，这个判断仍然成立，但需要扩展。

在 AI-native 架构中，Event 不只是业务世界发生了什么，还包括 Agent 的认知过程发生了什么。

建议区分：

```text
WorldEvent       业务世界事件
DataEvent        数据变化事件
ToolEvent        工具调用事件
ReasoningEvent   推理过程事件
ReviewEvent      人工审核事件
LearningEvent    经验沉淀事件
```

这比单纯的 Provenance Mutation 更完整。

Provenance Mutation 说明：

```text
某个值如何变化
```

Event / ReasoningTrace 说明：

```text
Agent 为什么形成这个判断
Agent 基于哪些事实调用了哪个工具
工具执行结果如何影响世界状态
这个过程是否被验证或人工确认
```

轻量元模型可以是：

```yaml
EventType:
  name: string
  category: world|data|tool|reasoning|review|learning
  occurred_at: string
  related_entities:
    - entity_type: string
      role: string
  payload_schema: map
  provenance: full|origin_only|none

ReasoningTrace:
  trace_id: string
  goal: string
  observations:
    - entity_id: string
      property: string
      evidence_id: string
  hypotheses:
    - hypothesis_id: string
  selected_capability: string
  verification_result: string
```

这会让 Agent 的“想过什么、信了什么、做了什么、验证了什么”变成可审计对象。

### 4.4 Hypothesis / Verification：不是重型 Simulation，而是轻量不确定性闭环

Palantir 的 what-if / Simulation 很强，但 Dintal 不应该早期复制。

Agent-native 架构更需要的是轻量的假设与验证模型：

```text
Hypothesis → Candidate Plan → Verification → Learning
```

建议补：

```yaml
Hypothesis:
  id: string
  statement: string
  based_on:
    - evidence_id: string
  confidence: float
  status: draft|testing|verified|rejected

Verification:
  id: string
  hypothesis_id: string
  method: rule_check|query_check|tool_result|human_review
  expected: string
  actual: string
  result: pass|fail|inconclusive
```

这样 Agent 不需要一开始就拥有复杂仿真能力，但可以具备最关键的闭环：

```text
我认为 X 可能成立 → 我用 Y 方式验证 → 结果支持 / 不支持 → 记录下来
```

这才是 AI-native 的“在不确定性中寻找确定性路径”。

---

## 五、设计漏洞：按 AI-native 标准重评

### 5.1 文档标题和定位容易误导

当前文档如果强调“对标 Palantir OSDK”，读者会自然期待：

- Object SDK；
- Interface；
- Action；
- Policy；
- Application Binding；
- Workflow；
- Simulation。

这会导致评价坐标偏移。

建议改成：

```text
dintal-ontology：面向 AI Agent Runtime 的嵌入式 Ontology Kernel
```

副标题可以说明：

```text
借鉴 Palantir 的 Ontology-as-Contract 和 Provenance 思想，但不复制 Foundry 的低代码平台形态。
```

### 5.2 Agent 认知循环还没有被显式建模

文档目前更像：

```text
本体加载 → 实体注册 → 校验 → 溯源 → 查询
```

这对数据内核是够的，但对 Agent 原生架构还差一层：

```text
Observe → Understand → Plan → Act → Verify → Learn
```

建议在架构文档中增加一张 Agent 认知循环图，明确 Ontology 在每一步提供什么：

| Agent 阶段 | Ontology 作用 |
|---|---|
| Observe | 将外部数据映射为 Entity / Event |
| Understand | 通过 Schema / Interface 理解对象语义 |
| Plan | 基于 Rule / Capability 形成可行动方案 |
| Act | 在 ToolContract 边界内调用工具 |
| Verify | 用 Verification 检查行动结果 |
| Learn | 将 Trace / Mutation / Review 写回经验层 |

### 5.3 Query / ObjectSet 仍然偏弱

当前 `EntityFilter + RegistryStore.Query` 足够做 MVP，但对 Agent 来说，查询不是简单 CRUD。

Agent 常问的是：

```text
找出满足条件的一组对象
沿关系找影响路径
按证据可信度排序
过滤掉过期或未审核事实
解释为什么这些对象被选中
```

因此需要轻量 ObjectSet / QueryPlan 概念，但不一定要做复杂查询引擎。

建议定义：

```go
type ObjectSet struct {
    EntityType  string
    Filters     []Filter
    Traversals  []Traversal
    Projection  []string
    Quality     QualityFilter
    Explain     bool
}
```

重点不是性能，而是让 Agent 查询具备可组合语义和可解释性。

### 5.4 RuleMetaSchema 中 LLM 规则边界需要更清楚

文档允许：

```text
engine_only
llm_only
llm_with_verify
```

这在 AI-native 架构里可以保留，但必须明确：

- Ontology 可以声明 LLM 参与的规则；
- Ontology 不直接执行 LLM；
- `llm_only` 不能作为硬约束直接写入正式事实；
- LLM 结果必须带 Evidence、Confidence、ReviewState；
- 高风险场景必须进入 Verification 或 HumanReview。

建议规则分级：

| 规则类型 | 自动写入 | 是否需要验证 |
|---|---|---|
| engine_only | 可以 | 常规校验即可 |
| llm_with_verify | 可写候选 | 必须经过规则或证据验证 |
| llm_only | 只能写 draft | 必须人工或工具验证 |

### 5.5 PropertyMetaSchema 仍有过重风险

当前 Property 同时承载：

- 业务语义；
- 采集策略；
- 存储策略；
- 展示策略；
- 推理策略；
- 索引策略；
- 图投影；
- 溯源策略。

从 Agent 角度看，这会让一个字段变成过度配置中心。

建议保留核心属性，其他维度拆成 profile：

```yaml
PropertyMetaSchema:
  type:
  semantic_kind:
  validation:
  display:

SupplyProfile:
  source:
  freshness:
  trust:

StorageProfile:
  storage:
  index_hint:

ReasoningProfile:
  queryable:
  comparable:
  aggregatable:
  evidence_required:

GovernanceProfile:
  visibility:
  provenance:
  lifecycle:
```

这样更利于 Agent Projection 按需读取，不必每次把所有字段配置都暴露给 Agent。

### 5.6 L0 / L1 / L2 命名仍需整理

文档中存在两套 L0 / L1 / L2：

```text
系统层：dintal-ontology / harvest / DinTalClaw
数据层：本体定义 / 实体实例 / 运行时执行
```

这容易混淆。

建议改成：

```text
系统层：
- Ontology Kernel
- Harvest Orchestration
- Agent Runtime

认知层：
- Schema Layer
- Instance Layer
- Reasoning / Execution Layer
```

---

## 六、落地可行性

### 6.1 Phase 1 可行，但必须收敛为可信数据内核

Phase 1 不应该追求完整 Agent-native 元模型，也不应该追求 Palantir 平台能力。

最小闭环应是：

```text
一个模型包
→ 加载 Ontology
→ 校验 Entity
→ 计算 stable ID
→ 写入 RegistryStore
→ 写入 Provenance
→ 冲突时记录 Mutation
→ 查询时按 QualityState 过滤
→ Agent 读取 Projection
```

这条闭环跑通，`dintal-ontology` 就已经成立。

Phase 1 必须实现：

- EntityType；
- Property；
- Basic Relation；
- Loader；
- ValidatorView；
- StorageView；
- RegistryStore；
- MemoryStore；
- EntityID / ContentHash；
- Provenance origin_only；
- Mutation append-only；
- Basic quality_state；
- Agent Projection。

Phase 1 不要实现：

- 企业级 Action Runtime；
- 低代码 Application Binding；
- 复杂 Policy Engine；
- Full GraphStore；
- Heavy Simulation；
- 多模型包复杂合并；
- 热重载治理；
- LLM rule auto-write。

### 6.2 Phase 2 应补 Agent 语义泛化和工具契约

Phase 2 推荐补：

```text
Interface / SharedProperty
ObjectSet / QueryPlan
Capability / ToolContract
EventType / ReasoningTrace
Policy placeholder
```

目标不是做平台，而是让 Agent 能回答：

- 哪些实体具备某种语义能力？
- 某个通用语义字段绑定到哪个实体字段？
- 我可以调用哪些工具？
- 调用工具前需要哪些事实？
- 调用后如何验证？
- 本次推理链路如何审计？

### 6.3 Phase 3 才考虑更完整的行动与推演

Phase 3 可以再考虑：

```text
ActionType
Workflow
DecisionRecord
Scenario
Simulation
Application Binding
Advanced Policy
```

但这些应当从真实 Agent 使用反馈中长出来，而不是为了对标 Palantir 一次性设计进去。

---

## 七、与 Palantir 的关系：吸收哲学，不复制形态

`dintal-ontology` 最值得吸收 Palantir 的不是产品形态，而是几条设计哲学：

### 7.1 Ontology-as-Contract

Palantir 的核心不是“数据湖”，而是把数据、逻辑、行动、权限变成统一语义契约。

Dintal 应吸收的是：

```text
行业知识不能散落在代码、Prompt、配置、采集器和 UI 中，而应沉淀为可加载、可验证、可投影、可演进的本体契约。
```

### 7.2 Provenance-first

Palantir 强调治理、审计、可追溯。

Dintal 在这点上已经抓得很准。对 Agent 来说，Provenance 比低代码 UI 更重要。

### 7.3 Action under governance

Palantir 的 Action 不是普通 API 调用，而是带权限、前置条件、审计、后果的业务动作。

Dintal 不需要早期复制 Action Runtime，但应该吸收这个思想，转化为：

```text
Capability / ToolContract under ontology governance
```

### 7.4 What-if as uncertainty discipline

Palantir 的 what-if 工具体现的是：

```text
在不确定环境中，用规则、事实和行动候选寻找可解释路径。
```

Dintal 不需要一开始做重型 Simulation，但应该先做轻量：

```text
Hypothesis / Verification / ReasoningTrace
```

---

## 八、最终评分

### 8.1 如果按 Palantir 完整平台打分：7.2 / 10

原因：

- Data / Registry / Provenance 很扎实；
- Projection 思路清晰；
- Embedded library 边界克制；
- 但缺 Interface、Action、Event、Application、Simulation、Policy 等完整 Operational Ontology 能力。

这个分数不能作为最终判断，因为评价坐标不完全合适。

### 8.2 如果按 AI-native Ontology Kernel 打分：8.0 / 10

理由：

- 定位适合 Agent 本地运行时；
- 不做 HTTP/gRPC、不做 LLM、不做采集，边界清晰；
- Store interface 外置，工程克制；
- Provenance 一等公民，非常适合可信 Agent；
- Projection 能让不同消费者读取不同视图；
- 状态显式声明，有利于 Agent 判断事实质量；
- Phase 1 具备落地可能。

扣分点：

- 文档标题仍容易把读者带向 Palantir / OSDK / 低代码对标；
- Agent 认知循环没有显式建模；
- Interface / SharedProperty 缺失，影响 Agent 语义泛化；
- Capability / ToolContract 缺失，影响 Agent 安全行动边界；
- Event / ReasoningTrace 缺失，影响 Agent 推理审计；
- Hypothesis / Verification 缺失，影响不确定性闭环；
- Query / ObjectSet 语义偏弱；
- “替换 Store 即可服务化”的判断过于乐观。

---

## 九、建议的改写方向

建议将原文中的定位从：

```text
对标 Palantir OSDK 的本体驱动知识访问与管理平台
```

改为：

```text
面向 AI Agent Runtime 的嵌入式 Ontology Kernel
```

并补一句：

```text
它借鉴 Palantir 的 Ontology-as-Contract、Provenance-first、Action-under-governance 思想，但不复制 Foundry 的企业级低代码平台形态。
```

建议新增一节：

```text
AI Agent 认知循环中的 Ontology Kernel
```

内容围绕：

```text
Observe → Understand → Plan → Act → Verify → Learn
```

展开。

建议把后续路线调整为：

```text
Phase 1：可信数据本体内核
Phase 2：Agent 语义泛化与工具契约
Phase 3：行动验证与轻量推演
Phase 4：必要时平台化服务治理
```

---

## 十、最终判断

`dintal-ontology.md` 不是一个失败的 Palantir 简化版，也不应该被设计成低代码平台的后端元模型。

它真正有价值的方向是：

> 为 AI Agent 提供一个足够小、足够快、足够可信、足够可组合的本地认知内核。

它已经抓住了几个关键点：

- Ontology-as-Contract；
- Embedded Kernel；
- Store interface 外置；
- Projection 隔离消费者；
- Provenance-first；
- 显式状态；
- Phase-aware 设计。

它下一步不应该盲目补齐 Palantir 的所有平台对象，而应该补齐 Agent-native 的四个缺口：

```text
Interface / SharedProperty：让 Agent 泛化理解对象
Capability / ToolContract：让 Agent 在受控边界内行动
Event / ReasoningTrace：让 Agent 推理与行动可审计
Hypothesis / Verification：让 Agent 在不确定性中形成验证闭环
```

一句话总结：

> 如果按 Palantir 低代码平台来评价，`dintal-ontology` 还不完整；但如果按 AI-native Agent 认知内核来评价，它的方向是对的，当前设计可以给 8.0 / 10，前提是继续保持克制，不把自己过早做成一个小型 Foundry。
