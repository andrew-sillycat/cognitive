# 本体驱动语义运行时：从静态建模到运行中事理引擎

> 主题：汽车销售提醒 Agent 引出的 Harvest 产品边界、状态本体化边界，以及 Palantir operational ontology 等业界参照。

## 一、问题起点

汽车销售提醒 Agent 的本质不是简单的语音识别，也不是关键词规则，而是：

```text
建模支撑的语音实时事件匹配 + 状态迁移 + 规则判断 + 动作建议
```

它包含：

```text
语音 / ASR / 说话人识别
→ 业务事件抽取
→ 会话状态更新
→ 规则判断
→ 缺失点识别
→ 提醒动作
→ 反馈回写
→ 复盘治理
```

这带来一个关键产品边界问题：

> 如果我们把这个应用用本体或 model pack 描述了，但又不构建完整应用，Harvest 到底是在做什么？是 DSL2App 吗？还是只是静态建模平台？

结论是：

> **Harvest 不应该是 DSL2App，也不应该停留在静态本体建模平台，而应该演进为面向 Agent 应用的本体驱动语义运行时。**

---

## 二、不是 DSL2App，而是 DSL2SemanticRuntime

错误边界之一是把 Harvest 定位成：

```text
Ontology DSL → 自动生成完整销售提醒 App
```

这会让平台吞掉：

```text
ASR 接入
硬件耳机
实时音频流
提醒 UI
销售工作台
门店部署
权限运营
客户定制流程
```

最终变成低代码应用生成器或行业应用工厂，边界失控。

另一个错误边界是只做：

```text
建模 → 导出 model pack → 应用拿走自己跑
```

这样 Harvest 会退化为静态建模平台，运行起来后与应用关系很弱。

更准确的定位应该是：

```text
Model Pack / Ontology DSL
→ Semantic Runtime Contract
→ Event / State / Rule / Action Runtime
→ Governance Loop
→ Cognitive Projection
```

也就是：

> **DSL 不生成完整应用，而是生成应用背后的业务世界运行规则、事件契约、状态语义、规则判断和动作建议能力。**

可以命名为：

```text
DSL2SemanticRuntime
Model Pack to Agent Runtime Contract
Ontology-driven Agent Runtime
Operational Ontology Runtime
```

---

## 三、分层边界：硬件、应用、语义运行时、本体治理

汽车销售提醒 Agent 可以分为四层：

```text
感知层：硬件和外部系统
事件适配层：把外部信号转成标准事件
语义运行时：本体驱动的状态和规则判断
应用交互层：提醒、看板、复盘、运营动作
```

### 感知层

负责接触真实世界：

```text
耳机
麦克风
门店设备
销售 App
CRM
试驾系统
```

它们只产生原始信号，不拥有行业事理。

### 事件适配层

负责把原始信号变成标准事件：

```text
音频片段 → ASRUtteranceCreated
文本意图 → IntentDetected
客户问动力 → CustomerAskedQuestion
销售回答动力 → SalesAnsweredQuestion
客户说先走了 → CustomerLeavingSignalDetected
```

这一层可以由应用或连接器完成，但输出必须符合 model pack 的 EventType 契约。

### 语义运行时

这是 Harvest 可以形成差异化的平台层。它根据 model pack 维护：

```text
SessionState
StageState
CoverageState
OpportunityState
RiskState
ReminderState
```

并动态判断：

```text
现在处于哪个阶段
哪些动作已完成
哪些机会窗口打开
哪些缺失成立
哪些提醒还来得及
哪些提醒应该抑制
哪些结果需要沉淀
```

### 应用交互层

负责触达用户：

```text
耳机播报
手机弹窗
销售工作台
主管复盘页
训练建议
评分更新
```

应用层消费运行时输出，但不应该硬编码完整行业事理。

---

## 四、状态的第一性边界：状态语义进本体，状态实例进运行时

引入运行时后，最容易出现的边界风险是：把状态数据塞进本体。

需要明确：

> **状态数据一般不属于事理 ontology。状态进入本体的价值，不是保存“当前状态值”，而是定义“哪些状态对业务世界有意义”。**

可以分成三层：

```text
状态语义：属于本体 / model pack
状态实例：属于运行时 State Store
状态结果：经过治理后可沉淀为事实
```

### 状态语义

例如：

```text
SalesStage
OpportunityWindow
CoverageState
ExpectationGap
RiskState
ReminderState
CompliancePreconditionState
```

这些表达业务过程中的重要局势类型，参与规则判断、动作触发、风险评估和治理沉淀。

### 状态实例

例如：

```text
session_123.currentStage = product_intro
session_123.activeWindow = invite_test_drive
session_123.reminderHistory = [...]
```

这些是高频、临时、上下文相关、可由事件重放恢复的运行态数据，应进入 Runtime State Store，不进入长期本体。

### 状态结果

例如：

```text
本次接待在高意向窗口内未邀约试驾
本次缺失点被提醒后补救
本次需求探寻覆盖不足
本次试驾协议签署提醒有效
```

这些可以经过 Candidate → TrustGate → Reviewer 后沉淀为治理事实。

一句话：

> **本体定义“什么状态有业务意义”，运行时保存“当前状态是什么”，治理层决定“哪些状态结果值得沉淀为事实”。**

---

## 五、状态进入本体的合格样例：OpportunityWindow

`OpportunityWindow` 是一个合格的状态本体化样例。

它不是应用状态，而是业务世界里的真实事理：

> 当客户释放某类高意向信号后，业务上会出现一个短暂的可承接窗口；如果销售在窗口内完成规范动作，机会被承接；如果没有完成，就形成缺失点和业务风险。

例如客户问：

```text
这车动力怎么样？
```

在汽车销售事理里，它意味着：

```text
客户对驾驶体验产生兴趣
→ 打开“试驾邀约机会窗口”
→ 期待销售顺势邀约试驾
→ 如果销售只回答动力但不邀约试驾
→ 形成“高意向未转体验”的缺失点
```

### 本体层定义

```yaml
EntityType: OpportunityWindow
description: 由客户信号触发的、要求业务主体在有限时间内承接的可补救业务窗口。

properties:
  code:
    type: string
    description: 机会窗口编码
    provenance: required

  name:
    type: string
    description: 机会窗口名称
    provenance: required

  triggerSignal:
    type: ref(CustomerSignal)
    description: 打开该窗口的客户信号
    provenance: required

  expectedAction:
    type: ref(NormAction)
    description: 窗口内期待发生的规范动作
    provenance: required

  recoverableDuration:
    type: duration
    description: 该窗口通常仍可补救的时间范围
    provenance: required

  businessRisk:
    type: ref(BusinessRisk)
    description: 窗口未被承接时产生的业务风险
    provenance: required

relations:
  - CustomerSignal opens OpportunityWindow
  - OpportunityWindow expects NormAction
  - OpportunityWindow mayCause BusinessRisk
  - OpportunityWindow canEmit ExpectationGap
```

### model pack 实例定义

```yaml
OpportunityWindow:
  code: invite_test_drive_after_power_question
  name: 动力问题后的试驾邀约窗口
  triggerSignal: customer_asks_power
  expectedAction: invite_test_drive
  recoverableDuration: PT90S
  businessRisk: high_intent_not_converted_to_experience
```

这表达的是行业事理，不是某个 App 页面状态。

### 运行时状态实例

```json
{
  "sessionId": "session_123",
  "stateType": "OpportunityWindow",
  "windowCode": "invite_test_drive_after_power_question",
  "openedAt": "2026-06-01T10:21:30Z",
  "expiresAt": "2026-06-01T10:23:00Z",
  "status": "open",
  "triggerEventId": "event_456",
  "expectedAction": "invite_test_drive"
}
```

这个不进入长期本体，属于 Runtime State Store。

### 治理结果事实

```yaml
ExpectationGap:
  gapType: invite_test_drive_missing
  session: session_123
  causedByWindow: invite_test_drive_after_power_question
  missingAction: invite_test_drive
  risk: high_intent_not_converted_to_experience
  recovered: false
  evidence:
    - customer_asked_power_event
    - sales_answered_power_event
    - no_invite_test_drive_detected
```

这个结果可在审核后沉淀为治理事实。

---

## 六、应用状态不能进入本体

管理状态很容易滑向“管理应用建模”。因此必须区分：

```text
应用状态：为了让 App 跑起来
业务语义状态：为了让业务过程被理解、判断、行动和治理
```

不应进入本体的状态：

```text
HeadsetConnectionState
AudioBufferState
ReminderPopupState
WebSocketState
PageNavigationState
```

它们只是设备、前端、网络或技术运行状态。

可以进入本体语义层的状态：

```text
SalesStage
OpportunityWindow
ExpectationGap
CoverageState
RiskState
CompliancePreconditionState
ReminderEffectState
```

判断问题是：

> **没有这个具体应用，这个状态在业务世界里还成立吗？**

如果答案是否，通常是应用状态。  
如果答案是是，并且它参与规则、动作、风险、合规或治理，才有本体价值。

---

## 七、与业界产品的关系

当前业界很少有产品完整使用“本体驱动语义运行时”这个名字，但相邻能力分布在多个赛道中。

```text
传统本体平台：建模强，运行弱
规则引擎：判断强，本体弱
流处理 / CEP：实时强，语义治理弱
BPM / 工作流：显式流程状态强，动态证据状态弱
数字孪生：对象状态 + 事件 + 动作强，多偏物理资产
Process Mining：事后过程分析强，实时干预弱
Agent Framework：状态机运行强，企业本体治理弱
```

因此这个方向不是凭空发明，而是多个成熟方向的交汇：

```text
Ontology
+ Event
+ Runtime State
+ Rule
+ Action
+ Governance
+ Agent
```

可以称为：

```text
Operational Ontology Runtime
Ontology-driven Agent Runtime
Semantic Runtime for Business Agents
```

---

## 八、Palantir operational ontology 参照

Palantir Foundry / AIP 的 Ontology 是最接近的业界参照之一。它不是传统静态知识图谱，而更像：

```text
Ontology as operational layer
```

它将企业业务对象、关系、属性、动作、权限、工作流、分析和 AI 操作连接起来，让本体对象参与运营决策。

### 航空公司航班运营 / 飞机维护样例

业务对象：

```text
Aircraft
Flight
Airport
Crew
MaintenanceTask
Part
```

关系：

```text
Aircraft operates Flight
Flight departsFrom Airport
Flight assignedCrew Crew
Aircraft requires MaintenanceTask
MaintenanceTask needs Part
```

如果只是这样，就是知识图谱。

Operational ontology 更进一步，会把业务状态和动作纳入运营层。

例如定义：

```text
AircraftAvailabilityState
```

状态空间：

```text
AVAILABLE
UNDER_MAINTENANCE
WAITING_FOR_PARTS
CREW_UNAVAILABLE
DELAYED_INBOUND
GROUND_HOLD
```

这不是 UI 状态，而是航空运营中的核心业务状态。它会影响：

```text
是否能执飞下一班
是否需要换机
是否触发维护协调
是否影响后续航班链
是否通知旅客
是否需要重新排班
```

事件进入运行时：

```text
InboundFlightDelayed
MaintenanceTaskOpened
PartUnavailable
TechnicianAssigned
AircraftReleased
CrewTimeoutRiskDetected
WeatherGroundStopIssued
```

状态迁移：

```text
MaintenanceTaskOpened
→ AircraftAvailabilityState = UNDER_MAINTENANCE

PartUnavailable
→ AircraftAvailabilityState = WAITING_FOR_PARTS

AircraftReleased
→ AircraftAvailabilityState = AVAILABLE
```

规则判断：

```text
如果 AircraftAvailabilityState = WAITING_FOR_PARTS
且 nextScheduledFlight.departureTime < estimatedAvailableAt
则触发 AircraftSwapRecommendation
```

动作建议：

```json
{
  "recommendedAction": "SwapAircraft",
  "affectedFlight": "AA102",
  "currentAircraft": "N123AA",
  "recommendedAircraft": "N456BB",
  "reason": "current aircraft waiting for maintenance part",
  "impact": {
    "delayAvoidedMinutes": 80,
    "downstreamFlightsProtected": 3
  }
}
```

这说明本体对象不是只用来查询，而是参与：

```text
业务事件
→ 业务语义状态
→ 规则判断
→ 动作建议
→ 人/系统执行
→ 结果回写
→ 治理和优化
```

### 对汽车销售提醒的类比

航空运营：

```text
PartUnavailable
→ AircraftAvailabilityState = WAITING_FOR_PARTS
→ FlightRiskDetected
→ Recommend SwapAircraft
→ 调度员确认
→ Flight assignment changed
→ 结果回写
```

汽车销售提醒：

```text
CustomerAskedPower
→ OpportunityWindow = OPEN
→ InviteTestDriveMissing
→ Recommend VoicePrompt
→ 销售补救
→ GapRecovered
→ 结果回写
```

二者结构一致：

```text
业务事件
→ 业务语义状态
→ 规则判断
→ 动作建议
→ 执行反馈
→ 治理飞轮
```

Palantir 的启发不是“把所有状态都存进本体”，而是：

> **Ontology 可以成为业务运营的操作层，而不是静态建模层。**

---

## 九、对 Harvest 的产品启发

Harvest 如果只做：

```text
model pack 管理
EntityType / RelationType
事实入库
OAG 查询
认知中心展示
```

它会接近传统知识图谱 / 本体平台。

如果增加 Semantic Runtime，差异会变成：

```text
传统本体平台：建模后供查询
Harvest Semantic Runtime：建模后参与运行
```

建议 Harvest 内部分成四个平面：

```text
Ontology Plane
本体平面：模型、类型、关系、规则定义、动作契约

Runtime Plane
运行平面：事件流、会话状态、规则评估、动作建议

Governance Plane
治理平面：候选事实、溯源、审核、质量状态、模型演进

Projection Plane
投影平面：认知中心、覆盖率、缺失分布、规则效果
```

其中，状态属于 Runtime Plane，不属于 Ontology Plane；但 Runtime Plane 被 Ontology Plane 驱动。

核心边界是：

> **状态不属于本体，但状态结构和状态迁移语义由本体定义。**

---

## 十、一句话结论

传统本体平台回答：

```text
业务世界如何被描述？
```

本体驱动语义运行时回答：

```text
业务世界正在如何变化，以及现在应该做什么？
```

Harvest 的机会不在于把本体建得更像静态知识图谱，而在于让本体成为 Agent 应用运行时的事理引擎：

> **本体定义状态为什么有意义、事件如何改变状态、状态何时触发动作、动作结果如何沉淀为知识。**

最终边界可以写成：

> **Harvest 不建模应用如何运行，只建模业务为什么这样运行；不管理应用状态，只管理能被业务解释、规则消费、动作依赖、治理沉淀的语义状态；不生成完整应用，而是提供应用运行中的语义判断和治理飞轮。**
