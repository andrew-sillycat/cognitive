# AI-native 本体反思：Agent 的核心内核到底是什么

## 一、先打掉一个陷阱

AI-native 本体不是“给 Agent 用的 Schema”，也不是“让 Agent 能查数据的语义层”。

如果沿着传统路线想，本体会被理解成：

```text
对象定义
字段定义
关系定义
规则定义
权限定义
存储映射
查询投影
```

这些东西当然有用，但它们本质上仍然是：

```text
给确定性软件系统准备的世界模型
```

而 Agent-native 本体要面对的是另一个问题：

```text
一个不稳定、会推理、会犯错、会行动、会学习的智能体，
如何在现实世界中形成可靠判断，并把判断转化为可验证行动？
```

所以 AI-native 本体的核心不是“描述世界”，而是：

> 约束、支撑、校正、审计一个 Agent 的认知与行动过程。

---

## 二、反诘当前设计：我们是不是还在旧架构延长线上？

### 2.1 它是不是只是 Schema Registry + Provenance？

当前 `dintal-ontology` 的强项是：

```text
EntityType
Property
Relation
Rule
Registry
Provenance
Mutation
Projection
```

这很像一个可信数据注册表。

它解决的是：

```text
数据是什么？
字段是否合法？
数据从哪里来？
是否可信？
怎么存？
怎么查？
```

但 Agent 真正痛苦的问题不是这些。

Agent 痛苦的是：

```text
我现在该相信什么？
我不知道什么？
我该问谁？
我能不能行动？
行动前要验证什么？
行动后怎么知道自己错了？
错了以后怎么修正认知？
```

如果本体只告诉 Agent “世界里有哪些对象”，那它只是 Agent 的词典。

但 Agent 需要的不是词典，而是：

```text
认知操作系统
```

### 2.2 它是不是仍然把事实当成中心？

传统本体系统默认：

```text
世界由事实组成。
事实可以被建模。
事实可以被查询。
事实可以被治理。
```

但 Agent-native 世界不是这样。

Agent 面对的世界更多是：

```text
不完整事实
冲突事实
过期事实
推测事实
未验证事实
人类口头承诺
工具返回结果
历史经验
上下文暗示
风险判断
```

所以 AI-native 本体不能只建模：

```text
Fact
```

还要建模：

```text
Uncertainty
Assumption
Hypothesis
Evidence
Confidence
Attention
Intent
Capability
Consequence
Feedback
```

否则 Agent 仍然只能“查知识”，不能“形成判断”。

### 2.3 它是不是把 Agent 当成消费者，而不是系统主体？

现在的设计隐含了一个假设：

```text
Ontology 是底层能力；
Agent 是上层消费者。
```

但 AI-native 架构里，Agent 不是普通消费者。

Agent 是一个会循环运行的主体：

```text
感知 → 理解 → 计划 → 行动 → 观察结果 → 修正认知
```

所以本体不应该只被 Agent 读取。

本体应该参与 Agent 的每一轮认知循环：

```text
它告诉 Agent：
- 你现在看到的东西属于什么对象
- 哪些信息是缺失的
- 哪些结论只是猜测
- 哪些行动是允许的
- 哪些行动需要证据
- 哪些后果必须验证
- 哪些失败应该沉淀为经验
```

这才是 Agent-native。

---

## 三、什么不是 AI-native 本体

### 3.1 不是低代码元模型

低代码本体关注：

```text
页面怎么生成
表单怎么绑定
按钮怎么配置
流程怎么编排
权限怎么控制
```

它的中心用户是：

```text
业务人员 / 应用开发者
```

Agent-native 本体不是为了让人拖页面，而是为了让 Agent 理解、判断、行动。

它的中心用户是：

```text
智能体运行时
```

所以 Interface / SharedProperty 如果要保留，也不是为了低代码组件复用，而是为了 Agent 的语义泛化：

```text
Locatable
RiskScored
Approachable
Verifiable
Actionable
Observable
```

这些不是 UI 契约，而是 Agent 认知能力契约。

### 3.2 不是 BI / 数据治理延伸

BI / 数据治理关注：

```text
指标口径
血缘
质量
权限
报表
审计
```

它问的是：

```text
这个数据准不准？
这个指标怎么算？
这个报表谁能看？
```

Agent-native 本体问的是：

```text
基于这些不完整、不确定、带风险的信息，
Agent 下一步应该怎么想、怎么问、怎么做？
```

这不是 Data Governance，而是：

```text
Cognitive Governance
```

不是治理数据，而是治理智能体的认知和行动。

### 3.3 不是知识图谱

知识图谱关注：

```text
实体
关系
属性
路径
推理
```

它适合回答：

```text
A 和 B 有什么关系？
从 A 到 C 有什么路径？
某类对象有哪些相似对象？
```

但 Agent-native 本体还要回答：

```text
这条路径是否足够支撑行动？
这段关系是否过期？
这个推理是否只是类比？
这个结论缺哪个证据？
我现在是否应该停止并询问人类？
```

所以知识图谱是底座之一，但不是 Agent 核心内核。

### 3.4 不是工具注册表

很多 Agent 系统把工具描述成：

```json
{
  "name": "search_customer",
  "description": "Search customer by name",
  "parameters": {}
}
```

这太浅。

工具注册表只告诉 Agent：

```text
有什么工具。
```

Agent-native 本体要告诉它：

```text
为什么能用这个工具
什么时候不能用
输入从哪里来
调用前要验证什么
调用后会改变什么
失败后如何恢复
这个工具结果能否成为事实
```

所以 Tool Schema 不是本体。

Tool Contract 才接近本体。

---

## 四、什么是 AI-native 本体

更激进的定义是：

> AI-native 本体是 Agent 的认知—行动协议。它不是描述世界的静态模型，而是规定 Agent 如何感知、相信、怀疑、计划、行动、验证和学习的运行时语义内核。

它至少包含六层：

```text
World Model        世界对象层
Evidence Model     证据可信层
Cognition Model    认知状态层
Intent Model       意图目标层
Capability Model   行动能力层
Feedback Model     验证学习层
```

这六层才构成 Agent 的核心内核。

---

## 五、Agent 核心内核到底是什么

如果把 Agent 看成一个生命体，它需要的不只是数据。

它需要五个内核。

### 5.1 感知内核：我看见了什么？

传统系统看到的是：

```text
row
document
event
message
api response
```

Agent 需要把它们变成：

```text
Observation
```

Observation 不是事实。

Observation 是：

```text
某个来源在某个时间，以某种方式，提供了某个关于世界的信号。
```

建议核心对象：

```yaml
Observation:
  id: string
  source: string
  observed_at: time
  raw_ref: string
  extracted_claims:
    - claim_id: string
  confidence: float
  noise_level: low|medium|high
  context: map
```

这能打破旧的 Entity-first 思维。

AI-native 不应从 Entity 开始，而应从 Observation 开始。

因为 Agent 首先面对的不是对象，而是信号。

### 5.2 信念内核：我相信什么？

传统系统把数据入库后就当事实。

Agent-native 不能这样。

它需要区分：

```text
Observation 观察
Claim       声称
Fact        已确认事实
Hypothesis  假设
Belief      当前信念
```

这是关键突破。

当前 `dintal-ontology` 有 Entity 和 Provenance，但还缺 Belief 层。

建议：

```yaml
Claim:
  id: string
  subject: entity_ref
  predicate: property_or_relation
  object: value
  source_observation: string
  evidence_refs: []
  confidence: float
  status: observed|supported|conflicted|verified|rejected|expired

Belief:
  id: string
  claim_id: string
  belief_strength: float
  reason: string
  competing_claims:
    - claim_id
  last_verified_at: time
```

这样 Agent 不会直接说：

```text
价格是 100。
```

而是说：

```text
我当前相信价格是 100，因为有三个来源支持，
其中一个来源冲突但可信度较低，最近验证时间是昨天。
```

这才是 Agent-native。

### 5.3 注意力内核：我现在该关注什么？

这是传统本体几乎没有的东西。

人类智能不是因为知道所有事实，而是知道现在该关注什么。

Agent-native 本体需要建模：

```text
Attention
Salience
Risk
Unknown
Priority
```

否则 Agent 会陷入两个问题：

```text
知道很多，但不知道什么重要；
能做很多，但不知道先做什么。
```

建议：

```yaml
AttentionSignal:
  id: string
  target: entity|claim|event|capability
  reason: string
  priority: low|medium|high|critical
  trigger:
    type: conflict|missing_evidence|stale_data|high_risk|user_goal|tool_failure
  suggested_next_step: ask|verify|act|ignore|escalate
```

这可能比 Relation 更重要。

因为 Agent 的智能很大一部分来自：

```text
选择下一步注意力
```

而不是拥有更多字段。

### 5.4 意图内核：我要达成什么？

传统本体通常没有 Goal / Intent。

它默认系统只是响应请求。

但 Agent 是目标驱动的。

所以本体要区分：

```text
UserIntent
SystemGoal
TaskGoal
SubGoal
Constraint
SuccessCriteria
StopCondition
```

否则 Agent 会无限执行，或者错误理解目标。

建议：

```yaml
Goal:
  id: string
  description: string
  target_entities: []
  success_criteria:
    - expression: string
  constraints:
    - rule_id: string
  risk_tolerance: low|medium|high
  stop_conditions:
    - expression: string
  owner: user|system|agent
```

这不是工作流。

工作流是假设路径已知。

Goal 是路径未知时的导航锚点。

Agent-native 本体应该从 workflow thinking 转向 goal thinking。

### 5.5 行动内核：我能做什么？

这里不是 Palantir Action Runtime。

也不是普通 tool registry。

Agent 的行动内核应该包含：

```text
Capability
Affordance
Precondition
Effect
Risk
Verification
Rollback
HumanBoundary
```

关键概念是 Affordance。

也就是：

> 在当前状态下，这个对象允许我做什么？

例如同一个 `Lead`：

```text
未验证手机号 → 不能发营销短信
已确认意向 → 可以创建跟进任务
高风险客户 → 需要人工审批
信息不足 → 应先补充资料
```

建议：

```yaml
Affordance:
  entity_type: string
  capability: string
  available_when:
    - condition: string
  unavailable_reason:
    - condition: string
      message: string
  required_evidence:
    - property_or_claim: string
  risk_level: low|medium|high
  human_approval_required: bool
```

这比 ActionType 更 AI-native。

因为 Agent 不只是查“有哪些动作”，而是判断：

```text
在当前上下文中，哪些动作对这个对象是可供采取的？
```

### 5.6 验证内核：我怎么知道自己做对了？

这可能是最关键的。

当前很多 Agent 架构失败，不是因为不会行动，而是因为：

```text
行动后不知道自己是否成功；
失败后不知道为什么失败；
无法把失败转成下一次经验。
```

所以 Verification 应该成为一等公民。

```yaml
Verification:
  id: string
  target:
    type: claim|goal|capability_execution|hypothesis
    id: string
  method: query|rule|tool_result|human_review|external_signal
  expected: string
  actual: string
  result: pass|fail|inconclusive
  confidence_delta: float
  learned_rule_candidate: string
```

这会把 Agent 从“生成答案”推进到“闭环行动”。

---

## 六、AI-native 本体的第一性原理

### 6.1 Observation before Entity

传统：

```text
先定义 Entity，再把数据填进去。
```

AI-native：

```text
先接收 Observation，再逐步形成 Entity / Claim / Belief。
```

因为 Agent 面对的是流动世界，不是静态数据库。

### 6.2 Belief before Fact

传统：

```text
入库即事实。
```

AI-native：

```text
事实是被证据支撑、被验证、被版本化的信念。
```

这会改变整个架构。

`quality_state` 不应只是数据质量状态，而应变成信念状态：

```text
observed
claimed
supported
conflicted
verified
rejected
stale
```

### 6.3 Goal before Workflow

传统：

```text
设计流程，然后执行流程。
```

AI-native：

```text
定义目标、约束和成功条件，让 Agent 在受控能力空间中找路径。
```

这不是让 Agent 自由发挥，而是：

```text
目标明确
边界明确
能力明确
验证明确
```

### 6.4 Affordance before Action

传统：

```text
系统有哪些 Action？
```

AI-native：

```text
在当前上下文中，某个对象允许 Agent 做什么？
```

Action 是静态能力。

Affordance 是能力与上下文结合后的可行动性。

这才接近智能体。

### 6.5 Verification before Automation

传统自动化问：

```text
能不能自动执行？
```

AI-native 应该先问：

```text
执行后能不能验证？
```

不能验证的自动化是危险的。

所以每个 Capability 都必须绑定 Verification Contract。

### 6.6 Trace before Trust

不要因为 Agent 给出答案就信任它。

要因为它能展示：

```text
观察了什么
引用了什么证据
形成了什么假设
排除了什么路径
调用了什么工具
产生了什么结果
如何验证
是否更新了信念
```

才信任它。

ReasoningTrace 不是日志，而是信任接口。

### 6.7 Learning after Failure

传统系统把失败当异常。

AI-native 系统应该把失败当学习材料。

所以本体要能记录：

```text
哪类假设经常失败
哪类证据不可靠
哪类工具调用容易误判
哪些人工纠正应该变成规则候选
哪些字段缺失经常阻塞任务
```

这才是 Agent 变聪明的路径。

---

## 七、我们能为 Agent 带来什么

### 7.1 给 Agent 一个可怀疑的世界

不是所有数据都是事实。

我们让 Agent 能区分：

```text
看到的
声称的
相信的
验证的
冲突的
过期的
拒绝的
```

这会极大降低幻觉式行动。

### 7.2 给 Agent 一个可行动的世界

不是所有对象都只是被查询。

对象应该暴露：

```text
当前可做什么
为什么可做
为什么不可做
做之前缺什么
做完如何验证
```

这让 Agent 从问答系统变成行动系统。

### 7.3 给 Agent 一个可解释的世界

每个结论都能回到：

```text
Observation
Claim
Evidence
Belief
ReasoningTrace
Verification
```

这让 Agent 的回答不是“模型说的”，而是“系统有证据链”。

### 7.4 给 Agent 一个可纠错的世界

错误不是覆盖掉。

错误应该成为：

```text
RejectedClaim
FailedHypothesis
FailedCapabilityExecution
HumanCorrection
LearningCandidate
```

这让 Agent 能积累组织经验。

### 7.5 给 Agent 一个可泛化的世界

通过 Interface / SharedProperty / Semantic Role，让 Agent 不依赖具体字段名。

它能知道：

```text
这个东西是可定位的
这个东西是可审批的
这个东西是有风险分数的
这个东西是可分派的
这个东西是可验证的
```

这比低代码复用更深。

这是 Agent 的概念迁移能力。

### 7.6 给 Agent 一个可停下来的世界

这是很多 Agent 系统缺的。

真正安全的 Agent 不只是知道怎么做，还知道什么时候不做。

Ontology 应该显式表达：

```text
证据不足 → 停止
风险过高 → 升级人工
目标不清 → 追问
验证失败 → 回滚或重新计划
权限不足 → 不调用工具
冲突未解决 → 不生成最终结论
```

这就是 Agent 的刹车系统。

---

## 八、重新定义 dintal-ontology：Agent Cognitive Kernel

建议把 `dintal-ontology` 的内核定位改成：

```text
Agent Cognitive Kernel
```

它不是：

```text
Ontology-driven Registry SDK
Knowledge Graph SDK
Low-code Metadata Engine
Data Governance Layer
```

而是：

```text
支撑 Agent 可信认知与受控行动的本体内核
```

核心职责可以定义为：

```text
1. 将外部信号转成 Observation
2. 将 Observation 归纳为 Claim
3. 将 Claim 聚合为 Belief
4. 将 Belief 映射为 Entity State
5. 将 Entity State 暴露为 Affordance
6. 将 Affordance 绑定到 Capability
7. 将 Capability 执行结果写成 Event
8. 将 Event 反馈为 Verification
9. 将失败和人工修正沉淀为 Learning
```

这条链比当前的：

```text
Schema → Entity → Registry → Query → Provenance
```

更 AI-native。

---

## 九、可能的新元模型

如果打破当前设计，新的核心元模型不应从 Entity 开始，而应是：

```text
Observation
Claim
Evidence
Belief
Entity
Interface
Affordance
Capability
Goal
Plan
Execution
Verification
Learning
```

关系如下：

```text
Observation 产生 Claim
Claim 由 Evidence 支撑
Claim 聚合为 Belief
Belief 投影为 Entity State
Entity 实现 Interface
Entity 在当前上下文暴露 Affordance
Affordance 指向 Capability
Goal 选择 Capability 组成 Plan
Plan 产生 Execution
Execution 产生 Event
Event 触发 Verification
Verification 更新 Belief
失败与人工修正进入 Learning
```

这才像 Agent 的本体内核。

---

## 十、对当前文档的具体反诘

### 10.1 Entity 是不是放得太早？

现在一开始就是 EntityType。

但 Agent 的真实输入往往不是实体，而是：

```text
一段网页
一份 PDF
一个工具返回
一次对话
一个异常日志
一个外部事件
```

这些首先是 Observation，不是 Entity。

所以可以考虑：

```text
Observation-first ingestion
Entity-as-projection
```

Entity 不是世界本身，而是 Agent 对世界当前最稳定的投影。

### 10.2 Provenance 是不是还停留在数据血缘？

当前 Provenance 很强，但更像：

```text
这个值怎么来的？
```

Agent-native 还要问：

```text
这个判断怎么来的？
这个行动为什么发生？
这个失败如何被解释？
这个人工修正如何改变后续行为？
```

所以 Provenance 要扩展成：

```text
Cognitive Provenance
```

包括：

```text
data provenance
reasoning provenance
action provenance
verification provenance
learning provenance
```

### 10.3 Rule 是不是还太像校验器？

当前 Rule 主要是：

```text
validation
calculation
inference
risk
trigger
```

但 Agent-native 的 Rule 更应该包括：

```text
when_to_ask
when_to_stop
when_to_verify
when_to_escalate
when_to_forget
when_to_trust
```

这些不是业务规则，而是认知规则。

例如：

```yaml
CognitiveRule:
  name: stop_if_conflicting_high_trust_claims
  condition: two_claims_conflict && both_trust_level >= high
  action: escalate_to_human
```

这比普通 validation 更重要。

### 10.4 StorageView 是不是过早暴露了工程视角？

Agent 不应该关心 MySQL、ClickHouse、Vector、Graph。

Agent 应该看到的是：

```text
我需要事实
我需要证据
我需要相似经验
我需要关系路径
我需要当前可行动性
```

所以 Projection 不应只是给 Scheduler / Validator / StorageRouter。

还应有：

```text
AgentMemoryView
EvidenceView
BeliefView
AffordanceView
VerificationView
LearningView
```

### 10.5 Conflict 是不是只处理值冲突？

当前 Conflict Strategy 关注字段值冲突。

但 Agent-native 有更多冲突：

```text
事实冲突
目标冲突
规则冲突
证据冲突
行动后果冲突
人类反馈冲突
历史经验冲突
```

例如：

```text
用户目标要求快速处理；
合规规则要求人工审批；
历史经验显示类似场景容易失败。
```

这不是字段合并能解决的。

需要：

```text
Conflict-as-first-class cognitive object
```

---

## 十一、一个更激进的架构图

可以把 AI-native Ontology Kernel 看成这样：

```mermaid
graph TD
    Goal[User Goal] --> Belief[Belief]

    Observation[Observation] --> Claim[Claim]
    Claim --> Belief
    Observation --> Evidence[Evidence]
    Claim --> Conflict[Conflict]
    Evidence --> Belief
    Conflict --> Belief

    Belief --> EntityState[Entity State]
    EntityState --> Affordance[Affordance]
    Affordance --> Capability[Capability]
    Capability --> Execution[Execution]
    Execution --> Verification[Verification]
    Verification --> Belief
    Verification --> Learning[Learning]
    Learning --> Attention[Attention Signal]
    Attention --> Goal
```

这个图里，Entity 不再是唯一中心。

中心变成：

```text
Agent 如何从观察形成信念，并把信念转为可验证行动。
```

---

## 十二、Phase 1 如何落地而不失控

不要一下子重写成大而全模型。

但方向可以调。

### Phase 1：可信事实内核

当前设计可以保留，但命名和边界调整：

```text
EntityType
Property
Registry
Provenance
Mutation
QualityState
Projection
```

同时增加最小：

```text
Observation
Claim
Evidence
BeliefStatus
```

不做复杂推理。

只要求：

```text
一个字段不是直接成为事实，而是从 Observation → Claim → VerifiedFact。
```

### Phase 2：Agent 认知视图

增加：

```text
AgentMemoryView
EvidenceView
BeliefView
ConflictView
AttentionSignal
```

让 Agent 能问：

```text
我现在相信什么？
有哪些冲突？
哪些事实缺证据？
哪些对象需要优先关注？
```

### Phase 3：受控行动内核

增加：

```text
Affordance
Capability
Precondition
Effect
Verification
HumanBoundary
```

让 Agent 能安全行动。

### Phase 4：学习闭环

增加：

```text
FailedHypothesis
HumanCorrection
LearningCandidate
RuleCandidate
ExperiencePattern
```

让系统从每次失败中变聪明。

---

## 十三、最终结论：AI-native 本体不是世界地图，而是智能体的认知器官

AI-native 本体不是给 Agent 查的对象模型，而是 Agent 用来形成信念、约束行动、验证结果、积累经验的认知内核。

它和传统本体最大的区别是：

| 传统本体 | AI-native 本体 |
|---|---|
| 描述对象 | 管理观察、信念和行动 |
| 以事实为中心 | 以不确定性中的判断为中心 |
| 服务查询 | 服务认知循环 |
| 关注 Schema | 关注 Evidence / Belief / Verification |
| 关系是核心 | Affordance 是核心 |
| Provenance 是数据血缘 | Provenance 是认知信任链 |
| Action 是 API 封装 | Capability 是受控行动空间 |
| Rule 是业务校验 | Rule 也是认知刹车 |
| 错误是异常 | 错误是学习材料 |

所以，`dintal-ontology` 真正能为 Agent 带来的，不是一个“小 Palantir”，也不是一个“知识图谱 SDK”，而是：

```text
让 Agent 不再只是会回答，
而是会怀疑、会求证、会停下、会行动、会复盘。
```

这才是 Agent 的核心内核。

如果要把当前设计往这个方向拧，最关键的不是继续加 Palantir 式模块，而是把中心从：

```text
Entity / Property / Registry
```

移动到：

```text
Observation / Claim / Belief / Affordance / Verification / Learning
```

这一步是范式变化。

不是在现有架构上加几个字段，而是重新定义本体的使命：

> 不是建模世界，而是建模 Agent 如何在不确定世界中变得可靠。
