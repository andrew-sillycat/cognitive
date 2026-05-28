# 架构与代码生成强约束：知识运行学习飞轮

> 适用范围：dintal-harvest、dintal-ontology、Harvest Master 声明、相关架构设计文档、AI Agent 代码生成任务
> 约束级别：MUST（违反即打回）

## 1. 核心主旨

**Harvest 的核心主旨不是单纯采集数据，也不是单纯回答问题，而是通过企业知识运行持续发现业务能力缺陷边界，并将运行中产生的价值数据沉淀为两类改进燃料：业务本体调整与模型能力提升。**

一句话表达：

```text
知识运行产生价值数据 → 识别能力缺口 → 支撑业务本体调整 → 支撑模型能力提升 → 回到业务运行验证价值。
```

任何新增设计或代码，如果只能完成一次性查询、一次性采集、一次性页面展示，却不能进入这个飞轮，默认不符合 Harvest 架构目标。

## 2. 强制闭环

所有 Harvest 能力必须能放入下面的闭环中解释自己的位置：

```mermaid
graph LR
    Runtime[业务运行事实<br/>QueryTrace / ActionLog / ReviewDecision] --> Signal[运行信号<br/>OperationalSignal]
    Signal --> Gap[能力缺口<br/>CapabilityGap]
    Gap --> Classify{缺口归因}
    Classify -->|OntologyGap| Ontology[本体调整<br/>OntologyChange]
    Classify -->|DataGap| Collection[采集补数<br/>CollectionTask]
    Classify -->|ModelSkillGap| ValueData[价值数据候选<br/>ValueDataCandidate]
    Classify -->|ProcessGap| Rule[流程/规则调整]
    Classify -->|ToolGap| Tool[工具/Skill 改进]
    Classify -->|PolicyGap| Policy[策略/审核边界调整]
    Gap --> Action[修复意图<br/>Action]
    Action --> SkillRef[外部 Skill 语义引用<br/>SkillRef]
    SkillRef --> ActionLog[执行事实<br/>ActionLog]
    ActionLog --> ValueData
    ValueData --> External[外部微调/评测平台]
    External --> ModelVersion[模型版本<br/>ModelVersion]
    ModelVersion --> Profile[AI 能力画像候选<br/>ModelCapabilityProfile candidate]
    Profile --> Evidence[评测证据 / 审核门控<br/>EvaluationEvidence]
    Evidence --> VerifiedProfile[模型能力画像<br/>verified]
    Ontology --> Capability[能力洞察<br/>CapabilityInsight]
    Collection --> Capability
    VerifiedProfile --> Capability
    Rule --> Capability
    Tool --> Capability
    Policy --> Capability
    Capability --> Runtime
```

最小闭环必须回答：

1. 运行中发生了什么？
2. 暴露了哪个业务能力缺口？
3. 缺口属于本体、数据、模型、流程、工具、策略中的哪一类？
4. 产生了哪些可复用价值数据？
5. 这些数据用于本体调整、模型微调、评测集、Prompt/Skill 改进还是流程规则优化？
6. 改进后如何回到业务运行验证？

## 3. 本体元模型增补方向

为了支撑知识运行学习飞轮，元模型必须从“业务对象建模”扩展到“企业运行学习建模”。但扩展必须可执行、可验证、可由引擎消费，禁止为了概念完整而堆空泛名词。

### 3.1 必须优先支持的最小概念

> 业务能力不是第一阶段人工维护的主数据对象。`Capability` 在当前阶段应优先理解为 AI 从 ProcessNode、Skill/SOP、Data、Logic、Action、Evidence 和 Signal 中生成的能力洞察视图，用于帮助人理解“当前系统能做什么、靠什么做到、证据是什么、缺口在哪里”。只有底层运行事实、证据和缺口需要结构化治理。

| 概念 | 作用 | 引擎最低可执行语义 |
|------|------|--------------------|
| `Capability` / `CapabilityInsight` | 面向人的业务能力洞察，说明当前系统在某个业务场景中能稳定完成什么 | 可由 AI 基于 ProcessNode、Skill/SOP、本体、模型能力画像、工具、证据和运行信号生成，并能回链到底层事实 |
| `ProcessNode` | 描述业务运行节点，如售前咨询、报价、审核、售后工单 | 可作为 trace / signal 的来源上下文，不作为第一阶段流程引擎节点 |
| `Action` | 描述系统针对缺口可推动的一类修复意图 | 可由 CapabilityGap 触发，并通过 SkillRef 找到外部执行能力 |
| `SkillRef` | 描述外部 DinTalClaw Skill 的语义引用 | 只登记 skill_id、runtime_owner、支撑的 Action、读写的本体对象和可能关闭的 Gap；不管理 prompt、tool chain、model routing、retry、streaming |
| `ActionLog` | 描述某个 Action 实际执行过一次的事实 | 可关联输入、输出、执行者、状态、trace，并产生 Evidence / OperationalSignal / ValueDataCandidate |
| `OperationalSignal` | 描述运行中暴露的事实信号，如失败、低置信度、人工修正、字段缺失 | 可聚合、可归因、可关联原始 trace |
| `CapabilityGap` | 描述能力缺陷边界 | 可分类、可分级、可生成建议动作 |
| `ValueDataCandidate` | 描述可用于本体调整或模型提升的价值数据候选 | 可标记用途、质量态、脱敏态、审核态；它是 Action/Trace 输出物，不是 Action 本身 |
| `CapabilityVersion` / `CapabilityInsightSnapshot` | 描述某一时刻能力洞察的支撑快照 | 第一阶段作为 `CapabilityInsight` 的版本化视图，不替代底层事实，暂不强制独立核心对象 |
| `ModelVersion` | 描述外部微调/评测平台产出的具体模型版本或 artifact | 可登记外部 artifact、来源平台、基础模型、训练数据引用和状态，不负责训练执行或 access 配置 |
| `ModelCapabilityProfile` | 描述某个模型版本被证明支持的任务、实体、属性或场景 | 默认由 AI 基于 QueryTrace、Review、EvaluationEvidence 分析生成 candidate，经证据门控后成为 verified |
| `EvaluationEvidence` | 描述模型能力画像的可信证据 | 可引用评测报告、query trace batch、review sample、shadow run，并提供可解释指标和 verdict |

这些概念不是要求一次性全部落库实现，而是要求任何相关设计不得与这些边界冲突。实现时应按闭环最短路径渐进落地。

### 3.2 缺口分类必须显式

`CapabilityGap` 必须至少支持以下分类，不能把所有问题都硬归因为“缺字段”：

| 类型 | 含义 | 典型处理 |
|------|------|----------|
| `OntologyGap` | 本体缺实体、缺字段、缺关系、概念边界不清 | 发起 ontology refinement |
| `DataGap` | 本体已有但数据缺失、覆盖不足、不可信 | 生成采集/审核任务 |
| `ReasoningGap` | 本体和数据都有，但推理链不足 | 调整规则、计划器或推理策略 |
| `ModelSkillGap` | 模型对某类任务能力不稳定 | 进入训练候选或评测集 |
| `ProcessGap` | 业务流程节点缺规则、缺审批、缺闭环 | 调整流程规则或 Skill Playbook |
| `ToolGap` | 工具能力不足或接口缺失 | 新增/调整工具能力 |
| `PolicyGap` | 权限、合规、审核策略不完整 | 补策略与人工审核边界 |

## 4. 代码生成强约束

AI Agent 或人类开发者生成 Harvest 代码前，必须通过以下检查。

### C1: 不允许一次性功能孤岛

新增模块、API、页面、CLI、任务类型时，必须声明其在飞轮中的位置：

```text
输入来自哪里？
输出沉淀到哪里？
是否产生 OperationalSignal / CapabilityGap / ValueDataCandidate / OntologyChange / ModelCapabilityProfile(verified) / CapabilityInsightSnapshot 中至少一种？
谁消费这些输出？
```

如果答案是“只展示一下”“只临时跑一下”“以后再接”，默认打回。

### C2: 不允许大而空元模型

新增元模型必须满足“三个可”：

| 要求 | 说明 |
|------|------|
| 可采集 | 能说明由哪个运行事件、trace、review、task 产生 |
| 可执行 | 引擎能据此做校验、路由、归因、生成任务、过滤查询或评估中的至少一种动作 |
| 可验证 | 有明确测试样例证明它影响了流程结果，而不是只存在于文档或 JSON 中 |

不满足“三个可”的概念只能留在讨论文档，不能进入正式元模型或代码。

### C3: 运行数据必须判断价值用途

凡是新增 trace、review、feedback、failure、manual correction、low confidence、query miss、task failure 等运行数据，必须判断是否需要进入 `ValueDataCandidate` 生命周期。

候选用途包括：

```text
ontology_refinement
model_finetune
eval_dataset
prompt_improvement
skill_improvement
process_rule_update
tool_improvement
```

若不进入，必须说明原因：无业务价值、不可复用、合规不可用、质量不足、重复样本。

### C4: 本体调整和模型提升必须分流

同一个运行问题可能同时产生本体调整和模型提升信号，但代码必须分流处理：

```text
OntologyGap 走 ontology refinement / DataArchitect 审核 / OntologyChange。
ModelSkillGap 走 ValueDataCandidate / Dataset Review / Evaluation / Fine-tune pipeline。
```

禁止用 Reviewer 的数据审核结论反向批准本体变更；禁止用 DataArchitect 的本体审核结论自动批准训练数据入集。

### C5: 所有闭环必须有质量门控

任何进入正式查询、正式本体、正式训练集的数据，必须经过对应质量门控：

| 目标 | 门控 |
|------|------|
| 正式本体 | DataArchitect 审核 + OntologyChange |
| 正式实体查询 | Reviewer 审核或明确 quality_state 策略 |
| 训练/微调数据 | Dataset Review + 脱敏/合规状态 |
| 评测集 | Evaluation Case 审核 + 预期答案/判分标准 |
| 能力版本 | 指标对比 + 回归验证 |

### C6: 代码必须优先落地最短闭环

实现顺序必须服务于可运行闭环，而不是先铺满概念。

推荐顺序：

1. 从现有 QueryTrace / Review / Task failure 产生 `OperationalSignal`。
2. 将信号归因为最小 `CapabilityGap`。
3. 用 `CapabilityGap → Action → SkillRef → ActionLog` 表达修复意图和外部执行事实，不引入 workflow 引擎。
4. 对 `OntologyGap` 复用现有 refinement 流程。
5. 对 `DataGap` 复用采集任务和 Reviewer 审核。
6. 对 `ModelSkillGap` 先沉淀 `ValueDataCandidate`，不急于接真实训练平台。
7. 最后再引入 `ModelCapabilityProfile(verified)`、`CapabilityInsight` 快照和效果评估。

任何跳过 1-3 直接建设“大模型训练平台”或“大而全能力图谱”的方案，默认不符合当前阶段。

### C7: 业务能力必须作为洞察视图而非重型主数据

禁止为了表达业务能力而优先建设人工维护的 Capability Map、Capability Portfolio、Capability Roadmap 等企业架构式主数据。

当前阶段只允许两类轻量表达：

```text
1. Skill / SOP / ProcessNode 上的 capability_ref 语义锚点。
2. AI 基于运行事实生成的 CapabilityInsight / CapabilityInsightSnapshot。
```

能力洞察必须回链到底层事实：本体、实体、模型能力画像、Skill/SOP、工具、Provenance、Review、EvaluationEvidence、OperationalSignal、CapabilityGap。不能把洞察报告当成唯一真实来源，也不能让它直接替代执行逻辑。

### C8: 模型能力必须先候选后确认

模型能力画像可以由 AI 基于运行事实、评测报告、人工修正、低置信度样本和失败样本自动分析生成，但生成结果只能是 `ModelCapabilityProfile(candidate)`。

只有满足以下条件之一，才能成为 `verified` 并进入 `CapabilityInsight` 的可信 Logic 支撑：

```text
1. EvaluationEvidence 指向可回放评测报告，且指标达到门槛。
2. 人工审核确认能力边界、适用场景和证据充分。
3. 规则门控确认生产 shadow run / review sample 满足质量要求。
```

Harvest / ontology 不构建模型微调平台，不管理 API key / endpoint / retry 等访问配置；外部训练平台只向 Harvest 提供 artifact、报告、指标和数据引用。训练任务成功不等于业务能力有效，必须经过证据门控。

### C9: AgentOps 是技术观测，不是业务能力本身

AgentOps 可以提供模型调用、Agent 执行、token、cost、latency、error rate、span trace、prompt / completion 等技术观测事实，但这些事实不能直接等同于模型能力或业务能力。

```text
AgentOps 说：这个模型调用跑得怎么样。
ModelCapabilityProfile 说：这个模型版本在本体语义下被证明会做什么。
CapabilityInsight 说：当前系统能帮业务完成什么，证据和缺口在哪里。
```

凡是从 AgentOps 引入的指标或样本，必须先进入 `EvaluationEvidence` 或运行证据链，再与 EntityType / Property / Scenario / TaskType 绑定，才能支撑 `ModelCapabilityProfile(candidate/verified)`。禁止把纯技术监控指标直接展示成业务能力结论。

## 5. 设计评审强制问题

每个 Harvest 新设计必须回答以下问题：

| 问题 | 必须回答 |
|------|----------|
| Q1 | 它能被哪个业务能力洞察 `CapabilityInsight` 解释？是否有 ProcessNode / Skill/SOP 作为语义锚点？ |
| Q2 | 它发生在哪个业务运行节点 `ProcessNode`？ |
| Q3 | 它产生或消费什么 `OperationalSignal`？ |
| Q4 | 它如何帮助识别或关闭 `CapabilityGap`？ |
| Q5 | 它产生的价值数据用于本体调整、模型提升、评测还是流程优化？ |
| Q6 | 它如何证明能力升级有效？ |
| Q7 | 它通过哪个现有引擎接口落地？如果需要新接口，为什么现有接口不够？ |
| Q8 | 它是否引入新元模型？若是，是否满足“可采集、可执行、可验证”？ |
| Q9 | 如果涉及模型能力，AI 生成的只是 candidate 还是已经由 EvaluationEvidence / 人工 / 规则门控确认 verified？ |
| Q10 | 如果引用 AgentOps 指标，它是否已经转化为 EvaluationEvidence，并绑定本体语义，而不是直接当作业务能力结论？ |

## 6. 反模式

| 反模式 | 为什么禁止 |
|--------|------------|
| 只建概念图，不接运行 trace | 无法证明企业运行产生价值数据 |
| 只存日志，不归因 CapabilityGap | 日志无法形成改进动作 |
| 把所有失败都归为本体缺字段 | 会误导本体膨胀，掩盖模型/流程/工具问题 |
| 未审核数据直接进入训练集 | 污染模型能力，放大错误 |
| 本体变更失败自动回滚已发布版本 | 破坏版本审计，应进入补偿/known gap |
| 为未来训练平台提前设计复杂表 | YAGNI，优先沉淀 ValueDataCandidate 最小闭环 |
| 页面只展示，不产生可消费信号 | 不是知识运行学习飞轮的一部分 |
| 人工维护 Capability Map / Portfolio / Roadmap | 会把 Harvest 推向重型企业架构平台，脱离 Data / Logic / Action 运行事实 |
| AI 生成的模型能力候选直接进入业务能力洞察 | 未经证据门控会误导业务判断，训练成功也不等于业务能力有效 |
| 在 Harvest / ontology 内建设模型微调平台 | 违反边界，模型训练、部署和 GPU 调度应由外部平台负责 |
| 把 AgentOps 技术指标直接解释为业务能力 | latency、cost、error rate 只能说明技术运行状态，必须经 EvaluationEvidence 和本体语义绑定后才能支撑能力画像 |

## 7. 与现有约束的关系

本原则不替代 `principle-model-traceability.md`，而是增加更高层的价值闭环约束：

- `principle-model-traceability.md` 要求每个数据模型说明来源、关系、层级和影响。
- 本文要求每个运行能力说明如何产生价值数据，并如何进入本体调整或模型提升闭环。

两者同时满足，新增设计才允许进入正式架构。
