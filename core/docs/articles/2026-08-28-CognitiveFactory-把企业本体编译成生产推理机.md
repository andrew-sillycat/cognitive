---
title: CognitiveFactory：把企业本体编译成可移植的生产推理机
status: Final
version: v1.0
date: 2026-08-28
---

# CognitiveFactory：把企业本体编译成可移植的生产推理机

很多企业把本体项目做成了一张大词表：统一几个名称，补一批同义词，再把字段挂到分类树上。项目验收时对象数量、关系数量和文档数量都在增长，Agent 真正回答业务问题时却没有明显变化。

一个很常见的脏场景是这样的：财务系统把“客户”按结算主体记录，CRM 把“客户”按联系人记录，合同系统又把同一个词用于签约单位。Agent 从三套数据里抽出一条“客户—负责—合同”的关系，文字看起来顺畅，实际既无法确定关系两端，也无法证明谁有权执行下一步。问题不在模型不会说话，而在系统没有给它一个可以核验的业务世界。

术语统一只是入口。生产推理还要知道对象怎样关联，事实从哪里来，什么条件下可以采信，规则如何计算，行动能改变什么，以及结果如何被验证。

我们更愿意把这件事拆成两个产品面和两个运行对象：

```text
企业平台
  负责本体、知识、版本、权限、发布和运行观察
             │
             ▼
CognitiveFactory（运行在 Harness 中的设计与验证 Agent）
  负责从业务材料生成并验证推理制品
             │
             ▼
Reasoning Package（可移植生产推理包）
  本体子图 + 知识索引 + Function/Logic + Policy/Action
  + Outcome/Journey + Intent + 验证集
             │
             ▼
DeepSeek Harness、Codex 或其他兼容 Harness
```

这不是把企业知识再包装成一个 Prompt。它是把企业语义编译成一个有版本、有输入输出契约、可回放、可替换执行宿主的推理制品。

本文讨论的是一条产品边界：CognitiveFactory 负责设计、编译和验证，CognitiveRuntime 负责按包执行，Harness 负责维持 Agent 的会话与目标，企业平台负责权限、发布和运行治理。名称可以变化，边界不能混在一起。

## 一、企业本体从哪里开始，又应该长成什么

企业本体可以从一个统一术语池开始。不同部门对“客户”“收入”“完成”“逾期”的叫法和口径被收拢到同一个语义注册表，Agent 才不会把同名词当成同一件事，也不会把同一件事拆成几个名字。

从产品入口看，它确实像一个不断增长的术语池；从工程实现看，术语池还要连接对象结构、来源映射和事实版本。要让它参与推理，至少要继续长出以下几层：

| 层 | 记录什么 | 对推理的作用 |
|---|---|---|
| 词汇 | 术语、同义词、编码、定义和口径 | 让不同来源说同一种业务语言 |
| TBox | 对象类型、属性、关系、约束、生命周期 | 规定业务世界允许怎样表达 |
| ABox | 对象实例、属性观测、关系事实、状态和证据 | 记录现实世界当前发生了什么 |
| Logic | 指标、判断、归因、资格和推演函数 | 规定事实如何产生结论 |

TBox 和 ABox 之间还需要 `SourceBinding/Mapping`。它说明外部表、文档、消息或 API 的字段如何映射到对象和属性，身份如何合并，证据如何定位。没有这层，TBox 只是漂亮的结构图，ABox 也无法解释自己从哪里来。

本体是否落在数据库里，不是语义问题。小规模领域可以用 JSON/YAML 加 Git 管理作者态，再由 Factory 编译成带摘要的发布包；需要高并发查询、权限过滤或历史追溯时，再把同一份定义索引到注册库或图存储。存储形式可以替换，ID、版本、约束和证据引用不能随存储迁移而改变。

因此，企业本体不是一次性交付的“模型图”，而是一座持续增长的语义池。新业务会增加术语，新系统会带来新的事实来源，新的案例会暴露原有关系的缺口，业务规则也会随着制度和经营口径变化而调整。

持续增长不等于直接往生产库追加字段。作者态可以增删改，发布态应当冻结为带摘要的 Release Snapshot；每次增加或修改都应当留下：

```text
变更原因
来源证据
影响对象和关系
兼容性判断
验证样例
版本与回退点
```

没有这些信息，所谓“本体持续进化”只是不可审计的配置漂移。

## 二、为什么需要 CognitiveFactory

传统本体工具把设计者放在表单和画布前面，要求他先知道该建什么对象、关系和规则。真实业务恰好相反：业务专家通常先拿着制度、表格、接口、失败案例和一组问题来讨论。

CognitiveFactory 的入口放在 Harness 里，原因不是为了让模型替人点击页面，而是让设计过程本身成为一次可回放的 Agent 工作。在具体实现中，它可以以 Harness 的 Skill、工具和项目文件组合出现；Skill 只负责引导操作，不能承载权威业务定义，最终仍要编译成独立的推理包：

```text
用户意图
  + 业务文档 / 数据样例 / API 契约
  + 现有本体
  + 验证数据集
        ↓
Harness 中的 CognitiveFactory
        ↓
草案 → 编译 → 运行验证 → 失败解释 → 修订
        ↓
可发布 Reasoning Package
```

Factory 可以通过对话完成这些工作：

- 从制度和业务材料中识别候选术语、对象、关系和约束；
- 把同义表达归一到已有概念，标出无法归一的词面；
- 根据样例数据生成映射和事实候选；
- 将自然语言规则转换为声明式 Logic 或 Python Function；
- 为 Policy、Action、Outcome 和 Journey 生成结构草案；
- 用验证集运行整个推理链，定位失败发生在抽取、映射、规则还是行动回读；
- 将被确认的修订编译成不可变版本。

Factory 生成的是候选和制品，不拥有企业最终事实。来源、权限、版本和发布门禁仍由企业平台控制。
Factory 也不直接替企业发起外部写操作；它验证 Action 契约，运行时只产生受约束的提案，是否执行由权限、审批和外部系统回执决定。

## 三、Factory 验证的不是一个 Prompt

一个 Agent 能回答样例问题，不代表它可以进入生产。CognitiveFactory 需要同时验证一组相互连接的对象。

### 1. Ontology Validator

检查对象类型、属性类型、关系的 domain/range、基数、生命周期、引用完整性和版本兼容性。关系两端不存在，或者一个关系在不同文件里有两个含义，必须在编译阶段失败。

### 2. Dataset Validator

验证集不能只是几条漂亮的成功案例。它要包含正常样例、边界样例、缺失事实、冲突事实、权限隔离、负例和历史版本样例，并且 Gold 不能被注入运行上下文。

### 3. Logic Validator

Logic 必须声明输入、输出、读取对象、依赖关系、版本和证据要求。能用确定性代码完成的判断，不交给模型自由发挥；不能闭合的判断返回 `review`，不强行给出结论。

### 4. Policy Validator

检查允许与禁止条件是否冲突，权限范围是否能落到对象和属性，敏感数据是否会通过上下文或工具泄露。Policy 不是写在系统提示词里的一段提醒，而是运行时可执行的边界。

### 5. Action Validator

Action 要明确目标对象、参数 schema、前置条件、效果、幂等键、审批要求和失败回读。模型可以提出 Action，不能凭一句“已完成”就改变企业事实。

### 6. Outcome Validator

Outcome 记录外部系统实际返回的结果：成功、拒绝、部分完成、超时或需要人工处理。Outcome 必须能够回到具体 Action 和输入快照，才能反过来验证 Logic 是否有效。

### 7. Journey Validator

Journey 用来表示跨轮次、跨时间的目标。验证器检查阶段、等待条件、允许动作、超时、重入和完成条件，避免把长任务写成一段永远不会恢复的长 Prompt。

这七类验证器共同回答一个问题：制品能不能在一个真实业务闭环里稳定运行，而不是只在演示页面上给出漂亮答案。

## 四、Reasoning Package 里面究竟有什么

Factory 的交付物不是一堆散落的 JSON。它应该是一个有 manifest 的推理包：

```text
reasoning-package/
├── manifest.yaml
├── ontology/
│   ├── tbox.yaml                 # 对象、关系、约束、生命周期
│   └── slice.yaml                # 当前意图需要的本体子图
├── knowledge/
│   ├── release.yaml              # 知识版本和状态
│   ├── rag/                      # 文档与语义检索索引的引用/配置
│   ├── graphrag/                 # 图关系与路径索引的引用/配置
│   └── ess/                      # 其他企业语义检索索引的引用/配置
├── sources/
│   ├── source-manifest.yaml      # 原始来源、位置、时间和权限
│   └── evidence/                 # 不可改写的证据快照
├── functions/
│   ├── *.py                      # 确定性 Function / Logic
│   └── schemas/                  # 输入输出与 Proof 契约
├── policies/
├── actions/
├── outcomes/
├── journeys/
├── intents/
├── validation/
│   ├── cases/
│   ├── gold/                      # 封存评测引用或摘要，不放未治理原集
│   └── replay-manifest.yaml
└── signature.json
```

这里有几条容易混淆的边界。

**Ontology 子图不是全部企业本体。** 一次任务只需要其中一段对象、关系和约束，运行时按 Intent 投影出最小相关子图；全量企业本体留在平台的语义注册表中。

**Knowledge 不是 Ontology 的替代品。** RAG、GraphRAG、ESS 负责保存和检索内容、路径与证据；它们不能自行决定一个关系是否具有业务含义，也不能把相似度当成权威事实。

**Function 不是 Harness Skill 的散文步骤。** Function 有输入输出和副作用声明，可以由 Python 或其他执行语言实现，必须通过同一套 schema、权限和 Trace 契约。

**Intent 不是一段 Prompt。** Intent 是一个有类型的运行请求，声明目标对象、需要的能力、允许的知识范围、约束和结果形式。

一个简化的 manifest 可以这样写：

```yaml
name: futian-responsibility-routing
version: 1.3.0
artifact_digest: sha256:...
ontology: ontology/tbox.yaml
ontology_slice: ontology/slice.yaml
knowledge_release: knowledge/release.yaml
runtime_api: reasoning-package/1.0
functions:
  - id: responsibility-proof
    entrypoint: functions/responsibility_proof.py:run
    input_schema: functions/schemas/proof-input.json
    output_schema: functions/schemas/proof-output.json
policies:
  - policies/role-boundary.yaml
actions:
  - actions/route-document.yaml
intents:
  - intents/route-document.yaml
validation:
  manifest: validation/replay-manifest.yaml
verification:
  status: passed
  report: validation/report.json
capability_requirements:
  - context_projection
  - structured_tool_call
  - trace_replay
```

签名和内容指纹使包可以被不同 Harness 识别、缓存、比较和回滚。

运行时要把三类资产分开看：

```text
包内静态定义：TBox/Logic/Policy/Intent 目录、Function manifest、校验规则
平台挂载数据：ABox、Source、Knowledge corpus 与检索索引（按权限和快照读取）
Harness 状态：Session、Goal、Memory、ActionLog（按会话保存和回放）
```

Reasoning Package 可以携带知识发布的摘要、索引配置和内容寻址引用，但不应把全量在线 ABox、会话记忆、凭据或未封存的 Gold 数据集打进包里。这样既能保持制品可移植，也能让事实按企业自己的存储和权限策略更新。

其中 `functions/` 与 `intents/` 是两件不同的事：前者是可装载的 Function Runtime 及其输入输出契约，后者是告诉运行时“这次要解决什么问题、允许使用哪些能力”的意图目录。一个包可以支持多个 Intent，也可以让同一 Function 被多个意图复用；它们都通过 manifest 锁定版本，而不是藏在某个 Agent 的上下文里。

这里还要区分三个经常被混用的词：Source 是不可改写的原始依据，Knowledge 是经过整理、分段和索引后可检索的内容，Fact 是经过映射与裁决、带有来源引用的业务事实。相似度检索可以帮助找到候选内容，却不能单独把候选内容变成 Fact。

## 五、为什么它可以运行在不同 Harness 上

DeepSeek Harness、Codex 或企业自研 Agent 都可以作为执行宿主，但推理包不能依赖某个宿主的内部对象名。两者之间需要稳定的能力契约：

```text
Package Loader
  读取 manifest、校验签名和能力要求

Context Provider
  按 Intent、对象、权限和阶段提供上下文

Reasoning Function
  调用包内 Function，返回 Result + Proof

Action Gateway
  校验前置条件、审批、幂等和外部执行

Trace Sink
  回收模型请求、工具调用、规则、证据和 Outcome
```

Harness 仍然是一个真正的 Agent：它管理会话、目标、记忆、下一步请求、工具调用、暂停和恢复。推理包提供的是这个 Agent 所处的业务世界和可执行语义。

一次运行大致如下：

```text
用户目标
  ↓
Harness Goal / Session 恢复当前状态
  ↓
提交 Intent Envelope
  ↓
装载器选择推理包和版本
  ↓
Cognitive 投影 Context、ABox 快照和允许的 Function
  ↓
Harness Agent 进行理解、追问和规划
  ↓
调用确定性 Reasoning Function
  ↓
返回结论、Proof、证据缺口和 Action Proposal
  ↓
Policy / Action Gateway 校验
  ↓
执行或转人工
  ↓
Outcome 回传，更新 Trace 和事实投影
```

“可运行在任何 Harness 上”有一个前提：每个 Harness 都要实现装载、Context、结构化调用、Action、Trace 和回放契约。可移植的是推理包和接口，不是某个宿主的内部状态机实现。

实际接入通常只需要一层窄适配器，接口可以收敛为：

```text
runtime.describe   → 能力、协议和包版本协商
context.get        → 按 Intent 投影上下文
reasoning.run      → 结论、Proof 和证据引用
reasoning.explain  → 规则、路径和缺口解释
action.propose     → 受门禁的动作提案
outcome.submit     → 外部执行回执
trace.export       → 追加式运行轨迹
```

适配器负责协议转换、可信身份注入、超时重试和 Trace 关联，不复制企业规则。当前可以先用 DeepSeek Harness 做参考接入，再为 Codex 或自研 Harness 实现同一协议；“兼容”要靠真实回放和一致性回归证明，不能只靠接口名称宣布。

## 六、企业平台如何通过 Intent 管理运行时扩缩

企业应用不应该把一整套知识和工具一次性塞给 Agent。平台接收一个受约束的 Intent，再决定本轮需要加载什么。

```json
{
  "intent_id": "intent:finance:explain-margin-drop",
  "application": "finance-workbench",
  "principal": "user:analyst-007",
  "subject": {
    "object_type": "BusinessUnit",
    "object_id": "bu:east"
  },
  "goal": "解释 2026 年第二季度利润下降原因",
  "requested_capabilities": ["metric.query", "attribution.run"],
  "knowledge_scope": ["finance:published"],
  "constraints": {
    "period": "2026-Q2",
    "max_hops": 3
  }
}
```

平台根据 Intent 做四件事：

1. 解析目标对象和当前 Journey 阶段；
2. 从企业本体中投影相关对象、关系和属性；
3. 激活对应的知识索引、Function、Policy 和 Action；
4. 在阶段结束、权限变化或外部事件到达后收回不再需要的能力。

这就是语义工作集的“扩容和收缩”。它改变的是当前 Agent 能看到和能调用的 Context 与 Capability，不修改已经发布的推理包，也不允许模型自行加载新的工具。进程副本、CPU 和队列的基础设施扩缩容仍由平台调度器负责，两者不是同一个动作。

可以把它表示为：

```text
Intent
  ↓
Package Resolver
  ↓
Ontology Slice + Knowledge Slice + Function Set + Policy Set
  ↓
Context Budget / Permission Filter
  ↓
当前 Agent Runtime
```

Intent 需要有来源、主体、范围、版本和生命周期。没有这些字段的“动态注入”只是 Prompt 拼接，无法审计，也无法证明为什么某次运行看到了某项知识。

## 七、版本管理就是生产推理机的换轮胎机制

推理包发布后不能原地修改。企业平台应当把每次上线当作一次可回放的版本切换：

```text
Draft
  ↓
Compile
  ↓
Static Validators
  ↓
Sealed Replay Set
  ↓
Shadow Run / A-B Run
  ↓
Approval
  ↓
Atomic Pointer Switch
  ↓
Observe / Rollback
```

### 在线升级

“高速换轮胎”不是让运行中的 Agent 直接改内存里的规则，而是：

- 新版本先完整编译并签名；
- 新会话指向新版本；
- 进行中的会话继续使用它开始时锁定的版本；
- 旧版本进入排空状态，保留回放和回退能力；
- 发现异常时只切换版本指针，不重写事实和历史 Trace。

### A/B 对比

A/B 不应只比较自然语言是否好看，而要固定同一批输入，分别记录：

```text
事实抽取完整率
规则闭合率
结构化结论一致率
证据完整率
Action 拒绝率
延迟、Token 和成本
人工复核比例
```

如果新版本只提高了模型回答的流畅度，却降低了证据闭合率，就不能称为升级。

### 回滚

回滚的是包版本和运行指针，不是删除已经发生的业务结果。外部系统已经确认的 Outcome 必须保留；新的版本只能在后续运行中重新解释或提出修正建议。

### 从设计到生产的四个阶段

这套架构不需要一开始就把所有企业数据搬进图数据库。更稳妥的落地顺序是：

1. 先用小型 TBox、封存验证集和只读 Function 跑通本地回放，确认结论和 Proof 能重现；
2. 再接入企业自己的 ABox、Source 和检索服务，补齐身份解析、权限过滤、快照和幂等；
3. 然后接入一个 Harness 的只读适配器，验证真实会话、暂停恢复和 Trace 回传；
4. 最后开放 Action Proposal、审批和外部回执，再做多 Harness 的一致性回归。

这样做的好处是每一步都有可验收的边界。是否使用 SQLite、图数据库、向量库或消息系统，是运行时适配器的选择，不应反过来决定企业本体的含义。

## 八、EventRouting 是一份很好的垂直样板

以政务公文分拨为例，推理包可以这样组织：

```text
Ontology
  事项、动作、对象、组织、职责、权责单元、证据、角色

Knowledge
  政府官网职责原文、组织关系、概念词表、路由规则

Source
  来文、附件、原文定位、发布时间和权限

Function
  ActionClaim 编译、WorkItem 拆分、责任证明、角色投影

Policy
  主办与协办边界、集合主体限制、证据门禁

Action
  生成拟办建议、提交人工复核或发送到外部办理系统

Outcome
  confirmed、review、blocked、外部办理回执

Journey
  装载来文 → 事实抽取 → 责任证明 → 角色裁决 → 复核/发布

Intent
  route_document、explain_gap、compare_release、rebuild_knowledge
```

一份来文运行时，模型可以负责识别当前办理事项和原文事实；本体和知识负责提供对象、职责与证据；Function 负责证明链和确定性校验；Harness 负责多轮处理、追问和暂停恢复；平台最后把结果和 Trace 收回来。

这里尤其不能把 `ActionLog` 当成业务事实。Harness 的日志只说明某个会话在某个时间调用了什么工具、提交了什么参数、审批是否通过；只有外部办理系统返回可验证的回执，才形成 `Outcome` 或 `ExecutionEvent`，再按映射规则回写 ABox。模型在对话里说“已经发送”并不等于公文真的被送达。

这套结构的价值不在于把所有部门都提前写成答案，而在于每个结论都能说明：当前事项是什么、使用了哪个职责版本、哪条原文支持它、哪一个证明条件没有闭合。

同一套工厂也可以生成财务经营分析包：对象换成组织、产品、合同、收入和成本，知识换成指标口径和财务制度，Function 换成预算偏差和利润归因，Harness 的会话与目标机制不需要重写。

## 九、稳定性来自哪里

“本体确定、知识确定，所以推理确定”需要补上几个条件。可重复的不是所有自然语言输出，而是受契约保护的业务计算：

```text
相同 TBox revision
+ 相同 Knowledge Release
+ 相同 Source 快照
+ 相同 ABox snapshot
+ 相同 Function / Logic revision
+ 相同 Policy 和权限上下文
+ 相同 Intent
        ↓
相同的结构化查询、规则结果和 Proof
```

可以把它写成一个更严格的工程约束：

```text
ReasoningResult = F(
  TBox revision,
  ABox / Source snapshot,
  Knowledge index revision,
  Logic / Function revision,
  Policy revision,
  Intent envelope,
  actor / scope
)
```

只有这些输入都被固定，类型检查、图查询、规则求值、证明链和 Action eligibility 才能回放。索引重建、权限上下文变化或外部数据更新，都会使同一个问题得到不同的合法结果。

以下环节仍可能带有模型差异：

- 从文档中抽取事实；
- 将陌生词映射到已有对象；
- 在多个合法解释之间选择追问路径；
- 生成给人的说明文字。

工程上不需要假装这些环节完全确定。正确做法是给它们明确的输出等级：`candidate`、`review`、`confirmed`、`blocked`。没有证据闭合的候选不能进入正式业务结果，模型也不能通过改写文字把它变成确定事实。RAG、GraphRAG 和向量召回同样需要锁定索引与检索配置版本；可回放的是结构化裁决，不承诺每次自然语言措辞逐字相同。

## 十、平台最终要经营什么

Cognitive 平台的核心资产不是某个模型，也不是一套漂亮的 Agent 页面，而是可以持续编译、验证和运行的推理制品：

```text
企业本体
  定义业务世界的共同语言

企业知识
  保存有来源、时间和权限的事实与内容

CognitiveFactory
  把业务材料变成经过验证的推理包

Reasoning Package
  把本体、知识、Function、Policy、Action、Outcome、Journey 和 Intent 装在一起

Harness
  让 Agent 能够持续消费这个业务世界

企业平台
  管理版本、权限、发布、在线切换、A/B、回放和结果回流
```

最终的产品形态不是“一个更聪明的聊天机器人”，而是一台可以被不同 Agent 宿主装载的生产推理机。它把企业的语义和知识固定在可验证的契约中，把模型留在适合它的地方：理解、候选生成、追问和解释。

当一个新的业务意图到来时，平台不需要重新造一个 Agent。它只需要解析 Intent，选择正确的本体子图、知识索引、Function 和 Policy，再让 Harness 在这个受约束的世界里继续工作。

这就是 CognitiveFactory 的意义：把持续变化的企业本体，变成可以快速生成、严格验证、在线替换，并运行在不同 Harness 上的生产推理能力。

这条路有明确的工程代价。企业要维护术语和 TBox 的版本，要为事实保留来源和快照，要维护索引、Function 沙箱、适配器和回放集；每增加一个 Harness，都要做协议适配和一致性回归。换来的不是“模型永远不会错”，而是错误能被定位，结论能被重放，权限和行动有边界，业务可以在不重写 Agent 的情况下更换知识和规则。

因此，平台的职责可以压缩成一句话：企业本体定义可表达的世界，Source 与 Knowledge 限定可采信的材料，Logic 和 Function 规定如何推出结论，CognitiveFactory 把它们编译成不可变制品，Harness 让 Agent 持续工作，企业平台用 Intent 选择工作集并管理版本；只有经过 Policy、证据和外部回执确认的 Action，才可以改变现实。
