# Cognitive Ontology 元模型体系（改造后完整版）

## 一、核心元模型层次结构

```
OntologyModel (本体模型包)
├── 结构层 (Structure Layer)
│   ├── EntityTypeDef          - 业务对象类型（客户、订单、合同、文件）
│   ├── RelationDef            - 对象间关系（承办、隶属、引用）
│   ├── InterfaceDef           - 跨类型共享属性（可识别、可审批）
│   └── EvidenceNodeDef        - 原文证据节点（非结构化内容块）
│
├── 事理层 (Logic Layer)
│   ├── LogicDef               - 业务规则/判断逻辑（校验、计算、推理、风险、触发、约束）
│   └── PolicyDef              - 治理策略（约束 Logic/Action 使用，不可执行）
│
├── 行为层 (Action Layer)
│   ├── ActionDef              - 改进意图/修复动作（绑定 Skill，声明前置条件和效果）
│   │   ├── AppliedLogics      - 【改造新增】应用哪些规则（pre/during/post）
│   │   └── ProducedEvents     - 【改造新增】产生哪些事件（always/on_success/on_failure）
│   └── EventTypeDef           - 业务事件类型（文件到达、审批完成、超时）
│       └── Producers          - 【改造新增】由加载器自动从 Action.ProducedEvents 推导
│
├── 能力层 (Capability Layer)
│   ├── LegacyScenarioPolicyDef          - 业务能力（事件驱动激活，包含规则集和动作契约）
│   │   ├── Activation         - 激活条件（触发事件 + 状态条件）
│   │   ├── Participants       - 参与实体（主体 + 关联对象）
│   │   ├── ContextView        - 上下文视图（可见属性 + 计算字段）
│   │   ├── ActionContracts    - 动作契约（允许/禁止/需审批）
│   │   ├── EvidenceSpec       - 证据规格（各阶段必须产出什么）
│   │   ├── RuleSet            - 规则集（包含哪些 Logic，分段编排）
│   │   └── Learning           - 学习配置（经验沉淀）
│   │
│   ├── OrchestrationDef       - 确定性管道（线性 Action 串接，output→input）
│   │   ├── Pipeline           - 步骤序列（引用 ActionDef blocks）
│   │   └── Governance         - 编排治理（写入门控）
│   │
│   └── JourneyDef             - 【改造新增】业务场景（围绕业务对象持续推进目标）
│       ├── BoundObjectType    - 绑定业务对象（不是客户！）
│       ├── Objective          - 目标与成功标准
│       ├── Participants       - 参与主体
│       ├── Stages             - 阶段（引用 Capability 和 Orchestration）
│       │   ├── Capabilities   - 阶段内激活的能力
│       │   ├── Orchestrations - 阶段内执行的管道
│       │   └── WaitFor        - 等待条件（事件/人工/外部系统）
│       ├── Branches           - 备选流程（条件分支）
│       ├── ExceptionFlows     - 异常流程（超时/失败/补偿）
│       └── Timeouts           - 超时与升级
│
├── 模型层 (Model Layer)
│   ├── ModelVersionDef        - 模型版本登记（外部训练产出的 artifact）
│   │   ├── CapabilityProfiles - 能力画像（适用场景、边界、置信度）
│   │   └── EvaluationEvidence - 评测证据（指标、判定、报告 URI）
│   └── HypothesisDef          - 假设与验证（待证伪的业务假设）
│
├── 资源层 (Resource Layer)
│   ├── BusinessResourceDef    - 业务资源（配额、状态、依赖）
│   ├── StorageBindingDef      - 存储绑定（实体到数据源映射）
│   └── SourceMappingDef       - 源映射（属性到原文字段映射）
│
├── 辅助层 (Auxiliary Layer)
│   ├── CognitiveDomainDef     - 认知域（领域分类）
│   ├── DictionaryDef          - 受控编码表（行政区划码、证件类型）
│   ├── IntentHintsDef         - 意图识别配置（意图候选、归因边界）
│   ├── ProvenanceEntry        - 知识追溯台账（规则由哪些原始材料支撑）
│   └── GovernanceDef          - 治理配置（业务状态上限、关系属性上限）
│
└── 元数据层 (Metadata Layer)
    └── ModelSourceDef         - 模型来源（solution/domain release/digest）
```

## 二、关键元模型详解

### 1. EntityTypeDef（实体类型）

**定位**：业务对象的结构定义，包含属性、状态、生命周期、答案视图。

**核心字段**：
- `ObjectKind` - 对象分档：`entity`（业务对象）/ `domain`（领域类目）/ `dict`（惰性受控值）
- `Features / Properties` - 多模态特征定义（自动归一到 Properties）
- `States` - 业务状态机（不同状态下的可用动作）
- `LifecycleState` - 类型成熟度：`experimental` / `active` / `deprecated`
- `BoundMappings` - 数据源绑定
- `Affordances` - 可执行动作
- `CognitiveRules` - 认知规则（推理、发现）
- `AnswerView` - 答案输出契约（如何被人看懂）
- `Projections` - 投影定义（如何呈现给不同角色）

**设计原则**：
- 类型级定义 vs 实例级数据分离
- 支持多模态（文本、表格、图像描述、时间线）
- 分档治理（entity 全量、domain 受控、dict 惰性）

### 2. LogicDef（事理）

**定位**：业务规则/判断逻辑的元模型，AI-native 设计，智能是基线。

**核心字段**：
- `Intent` - 【一等真相】自然语言判断意图
- `LogicType` - 规则类型：`validation` / `calculation` / `inference` / `risk` / `trigger` / `constraint`
- `Resolution` - 裁决方式：`reasoning`（智能基线）/ `deterministic`（确定性结晶）/ `hybrid` / `model` / `orchestrated`
- `Supply` - 来历轴：`declared` / `expert` / `learned` / `sourced`
- `Scope` - 适用边界（domain / unit / scenario）
- `Inputs / Output` - 类型化输入输出契约
- `Reads / Writes` - 读写声明（透明副作用）
- `Condition` - 结晶态条件（仅 deterministic/hybrid 时有意义）
- `Priority / Strength` - 冲突裁决（优先级 + 约束刚性）
- `Evidence / Trace` - 证据要求 + 运行留痕
- `Prohibitions` - 【负向下界】禁止推理路径
- `Boundaries` - 边界与反例
- `ReviewWhen` - 转人工条件
- `ExclusiveWith` - 互斥规则
- `Retrieval` - 【召回态触发】RAG 召回线索

**设计原则**：
- Intent 是一等真相，Expression 是结晶产物
- reasoning 型事理的语义完整性依赖 Prohibitions/Boundaries/ReviewWhen（区别于 deterministic 靠 expression）
- 适用范围、读写声明、证据要求、运行留痕 = 治理四要素

### 3. ActionDef（改进意图/修复动作）

**定位**：本体语义下的改进意图，Skill 运行时归外部管理。

**核心字段**：
- `SkillRef` - 绑定 Skill（skill_id + runtime_owner + reads/writes）
- `TargetEntity` - 目标实体类型
- `Parameters` - 参数定义
- `Preconditions` - 前置条件
- `Effects` - 效果声明
- `Governance` - 治理（requires_approval + audit_level）
- `IO` - block I/O 契约（input/output schema + eval_kind）
- **`AppliedLogics`** - 【改造新增】应用哪些规则（stage: pre_validation / execution / post_validation）
- **`ProducedEvents`** - 【改造新增】产生哪些事件（condition: always / on_success / on_failure）

**设计原则**：
- 本体层只管"改什么、为什么、如何治理"，不管"怎么执行"
- eval_kind 防幻觉结构闸：`deterministic`（默认，拒 LLM）/ `llm`（归因判断）/ `validate`（校验）
- AppliedLogics 支持反向查询和影响分析
- ProducedEvents 支持事件驱动编排

### 4. EventTypeDef（事件类型）

**定位**：业务事件的结构定义，支持事件驱动架构。

**核心字段**：
- `Category` - 事件分类
- `RelatedEntities` - 关联实体（role + entity_type）
- `Properties` - 事件属性
- `Triggers` - 【保留向后兼容】触发者（被 Producers 替代）
- **`Producers`** - 【改造新增】由加载器从所有 ActionDef.ProducedEvents 自动推导

**设计原则**：
- 单一真相来源：Action 声明产生什么 Event
- 加载器自动推导 Event.Producers，无需手写
- 支持双向查询：Action → Events / Event → Actions

### 5. LegacyScenarioPolicyDef（业务能力）

**定位**：场景级可执行语义声明，事件驱动激活，包含规则集和动作契约。

**核心字段**：
- `Activation` - 激活条件（trigger_event + conditions + routing_priority + conflicts_with）
- `Participants` - 参与实体（primary + related）
- `ContextView` - 上下文视图（include/exclude + computed + pii_policy）
- `Actions` - 动作契约（action + verdict + preconditions + approver + evidence）
- `Evidence` - 证据规格（on_activation / on_ai_recommendation / on_completion / on_failure）
- `RuleSet` - 规则集（rules + stages）
- `Learning` - 学习配置（on_human_override / on_failure / on_repeated_pattern）

**设计原则**：
- 能力 = 场景级组合，不是新的原子单元
- 事件驱动激活，条件化路由
- 动作契约：hard_block / approval_required / allowed
- 规则集支持分段编排（同一批规则的裁决流水线）

### 6. OrchestrationDef（确定性管道）

**定位**：线性 Action 串接，output→input 对接，无等待、无分支。

**核心字段**：
- `Trigger` - 触发事件
- `Pipeline` - 线性步骤（block + label）
- `OnBlockFail` - 失败处理：`halt`（默认）/ `continue`
- `Governance` - 编排治理（write_gate: change_proposal / none）

**设计原则**：
- 用于确定性任务（解析→归因→输出）
- 失败默认停止，保留已完成产出
- 写操作经 ChangeProposal 确认（红线）

### 7. JourneyDef（业务场景）【改造新增】

**定位**：围绕业务对象持续推进目标的多阶段流程，区别于 Capability（单次激活）和 Orchestration（确定性管道）。

**核心字段**：
- **`BoundObjectType`** - 绑定业务对象（合同、订单、项目，**不是客户**）
- `Objective` - 目标（自然语言描述）
- `SuccessCriteria` - 成功标准（字段检查）
- `Participants` - 参与主体（业务角色）
- **`Stages`** - 主流程阶段
  - `Conditions` - 阶段激活条件
  - `Capabilities` - 引用 LegacyScenarioPolicyDef
  - `Orchestrations` - 引用 OrchestrationDef
  - **`WaitFor`** - 等待条件（event / human_decision / external_system）
  - `CompletionCriteria` - 完成标准
  - `NextStages` - 下一阶段（支持条件分支）
- `Branches` - 备选流程（条件分支）
- `ExceptionFlows` - 异常流程（timeout / validation_failure / external_error → rollback / compensate / escalate / manual_intervention）
- `Timeouts` - 超时与升级（stage + duration + action + escalate_to）
- `Preconditions / Postconditions` - 前后置条件

**设计原则**：
- Journey 是**持续推进的执行框架**，不仅是上下文投影
- 绑定具体业务事项，有持续身份和推进需求
- 编排 Capability 和 Orchestration，而非替代
- WaitFor/Timeouts/ExceptionFlows 是设计时声明，运行时需要持久化支持（逐步实现）

**与其他模型的关系**：
- `EntityDef` - BoundObjectType 引用
- `LegacyScenarioPolicyDef` - Stage 引用，阶段内激活能力
- `OrchestrationDef` - Stage 引用，阶段内执行管道
- `EventTypeDef` - WaitFor 引用，等待特定事件

### 8. JourneyInstance（场景执行实例）【改造新增】

**定位**：Journey 的运行时执行记录（不在 schema 层持久化定义，类型放 schema 供运行时使用）。

**核心字段**：
- `JourneyDefID` - 引用场景定义
- `BoundObjectID` - 绑定对象实例（entity_type:entity_id）
- `CurrentStage` - 当前阶段
- `Status` - 执行状态：`active` / `waiting` / `completed` / `failed` / `cancelled` / `escalated`
- `WaitingFor` - 等待状态（wait_type + waiting_since + timeout_at）
- `ExecutionLog` - 执行历史（stage_entered / stage_completed / capability_activated / decision_made / escalated）
- `Decisions` - 决策记录（approve / reject / escalate / modify + rationale + evidence）
- `SubTasks` - 子任务（引用其他 JourneyInstance 或 TaskID）
- `ContextSnapshot` - 上下文快照
- `StartedAt / CompletedAt / LastUpdatedAt` - 时间戳

## 三、跨模型影响分析（UsageIndex）【改造新增】

**定位**：反向引用索引，回答"谁在用这个元素，修改会影响什么"。

**索引结构**：
- `LogicUsage` - Logic 被哪些 Action、Capability 使用，直接触发哪些 Action
- `ActionUsage` - Action 被哪些 Orchestration、Journey、Capability 使用，产生哪些 Event，应用哪些 Logic
- `EventUsage` - Event 被哪些 Action 产生，被哪些 Capability、Journey 订阅，触发哪些 Orchestration
- `EntityUsage` - Entity 被哪些 Relation、Action、Capability、Journey、Logic 使用
- `CapabilityUsage` - Capability 被哪些 Journey 使用，订阅哪些 Event，包含哪些 Logic
- `OrchestrationUsage` - Orchestration 被哪些 Journey 使用，由哪些 Event 触发，包含哪些 Action
- `JourneyUsage` - Journey 绑定哪个 Entity，使用哪些 Capability/Orchestration，等待哪些 Event

**查询能力**：
- `GetLogicImpact(logicID)` - 直接影响（被哪些 Action/Capability 使用）+ 间接影响（通过 Action 影响的 Orchestration/Journey）
- `GetActionImpact(actionID)` - 被哪些 Orchestration/Journey/Capability 使用
- `GetEventImpact(eventType)` - 被谁产生、被谁订阅、触发什么
- 风险等级评估：`low` / `medium` / `high` / `critical`
- 修改建议生成

**构建时机**：加载期扫描所有引用关系，一次性构建，运行时只读。

## 四、元模型分类（MM-002）

### Reasoning 类（推理侧）
进图、可挂关系、参与运行时推理：
- `EntityTypeDef`
- `RelationDef`
- `EvidenceNodeDef`
- `LogicDef`
- `ActionDef`
- `EventTypeDef`
- `LegacyScenarioPolicyDef`
- `JourneyDef` 【改造新增】

### Governance 类（治理型）
假设验证、模型版本管理：
- `HypothesisDef`
- `ModelVersionDef`
- `PolicyDef`

### Inert 类（惰性辅助）
不进推理图、纯声明/映射/门控：
- `FeatureDef`
- `StorageBindingDef`
- `InterfaceDef`
- `SourceMappingDef`
- `AffordanceDef`
- `BusinessResourceDef`

## 五、设计原则总结

### 1. AI-native 设计
- Intent 是一等真相，Expression 是结晶产物
- reasoning 是基线，deterministic 是优化
- 召回态触发（RAG）是第五种 trigger mode

### 2. 关系显式化
- Action—Logic 关系（应用哪些规则，在哪个阶段）
- Action—Event 关系（产生哪些事件，在什么条件下）
- 双向可查，支持影响分析

### 3. 场景模型完整化
- Journey 围绕业务对象，不围绕客户
- Journey 是持续推进的执行框架，不仅是观察视角
- 编排 Capability 和 Orchestration，而非替代

### 4. 设计时与运行时分离
- 设计时声明（WaitFor、Timeouts、ExceptionFlows）
- 运行时能力（持久化、事件关联、恢复机制）逐步支持
- 不因为 YAML 写了就自动生效

### 5. 向后兼容
- 所有新增字段都是 `omitempty`
- 现有模型包无需修改即可加载
- 增量采纳，不破坏存量

### 6. 单一真相来源
- Action 声明产生 Event（不在 Event 端重复声明）
- 加载器自动推导反向关系（Event.Producers）
- 避免手写双向关系带来的不一致

## 六、与外部概念的对应关系

| 外部概念 | Cognitive 对应 | 说明 |
|---------|---------------|------|
| Onto-Model Rule | LogicDef | 我们的定义更丰富（Intent、Resolution、Evidence、Prohibitions） |
| Onto-Model Behavior | ActionDef | 我们增加了 AppliedLogics 和 ProducedEvents |
| Onto-Model Scenario | JourneyDef | 我们是持续推进的执行框架，不仅是设计模板 |
| Sierra Journey | JourneyDef + JourneyInstance | 设计模板 + 执行实例分离 |
| Sierra Context Blocks | LegacyScenarioPolicyDef.ContextView | 我们还需要增加条件化和优先级（第二批） |
| Palantir AIP Block | ActionDef + ActionIODef | input/output schema + eval_kind |
| Palantir Pipeline | OrchestrationDef | 线性 block 串接 |

## 七、元模型注册表

所有元模型的自描述信息在 `MetaModelRegistry` 中注册：
- `entity_type`
- `feature` / `property`
- `storage_binding`
- `business_resource`
- `relation`
- `logic`
- `policy`
- `action`
- `event_type`
- `interface`
- `hypothesis`
- `model_version`
- `capability`
- `orchestration`
- **`journey`** 【待注册】
- `source_mapping`
- `affordance`
- `evidence_node`

每个元模型包含：
- `Name / Alias / Description`
- `Category` - reasoning / governance / inert
- `Fields` - 字段清单（name / type / required / description / enum_values / ref_target）
- `References` - 对其他元模型的引用关系
- `Lifecycle` - 生命周期定义（可选）
- `Constraints` - 结构约束描述

---

**这就是改造后的完整元模型体系**。核心增强是：
1. 关系显式化（Action—Logic、Action—Event）
2. 场景模型完整化（Journey）
3. 影响分析能力（UsageIndex）

所有改造都保持向后兼容，映射到现有元模型，不引入平行的权威模型。
