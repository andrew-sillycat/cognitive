# 架构设计强约束：本体属性边界原则

> 适用范围：dintal 全平台所有 model pack 设计、EntityType / Property 扩展、本体审批
> 约束级别：MUST（违反即打回）
> 关联原则：[principle-model-traceability.md] 数据模型可追溯性 / [principle-knowledge-learning-flywheel.md] 知识飞轮 / [principle-task-element-check.md] 任务要素

## 原则声明

**本体存语义事实，provenance 说明事实来源，桥链接保留原始细节和回钻入口。**

每一个属性进入 EntityType.properties 前，必须证明它**参与认知、规则、推理、审核、动作或合规裁决**。否则只能以 **property_ref（桥链接）** 形式存在，指向原始数据源、对象存储、时序库、检索索引或外部系统。

本体不是数据库字段集合。它是行业知识和 AI 决策的语义契约。任何不参与认知或决策的字段进入本体，都会污染语义层、提高 model pack 演进成本、并削弱知识飞轮的稳定性。

## 强制检查：两阶段准入

新增任何 Property 必须通过两个阶段的判断。**第一阶段不通过直接走桥链接；第一阶段通过后，第二阶段决定承载方式**。

### 第一阶段：价值准入（必须至少满足一条）

属性必须至少满足以下之一，才有进入本体的理由：

**V1：被 Rule / Capability / Action 引用**

```
✅ salesOrder.amount 被 Rule "金额 > 5万需审批" 消费
✅ reviewTask.status 被 Action.NotifyReviewer 触发
```

**V2：被 OAG / reasoning 用于过滤、聚合、关联、判断**

```
✅ customer.industry 用于"找同行业客户"OAG 查询
✅ employee.department 用于跨部门关联推理
❌ customer.logoURL 仅 UI 展示 → 走桥链接
```

**V3：变化会触发业务状态机或业务动作**

```
✅ reviewTask.status（pending → approved 触发派单）
✅ deviceAlarm.severity（变化触发告警 Action）
❌ deviceAlarm.rawPayload（不触发任何动作，仅回钻）→ 走桥链接
```

**V4：被审核、合规证明、身份识别、权责判断直接依赖**

```
✅ employee.legalName（合规身份识别）
✅ contract.signedBy（权责判断）
❌ employee.avatarURL（展示，无合规价值）→ 走桥链接
```

四条全否则不进本体，直接走 property_ref。

### 第二阶段：承载判断（决定如何进入）

通过第一阶段的属性，再判断**是直接进本体属性、还是只让衍生形态进本体**：

**C1：更新频率**

| 频率 | 承载 |
|---|---|
| 月级以上稳定 | 直接进本体 |
| 天级 / 小时级抖动 | 仅衍生指标进本体（最近一次时间戳、24 小时聚合数等） |
| 秒级流数据 | 原值禁止进本体；只允许衍生事件 / 状态进本体 |

```
❌ device.temperature（每秒一条）→ 桥链接到时序库
✅ device.lastAlarmAt（衍生状态，被 Rule 消费）
✅ device.alarmCountLast24h（衍生聚合，被 Capability 消费）
```

**C2：体积**

| 体积 | 承载 |
|---|---|
| 字段 / 几十字符 | 直接进本体 |
| KB 级（长文本、JSON、富文本） | 仅 AI 抽取的结构化关键信息进本体；原文走桥链接 |
| MB 级以上（PDF、图片、视频、长 log） | 原文必须桥链接；仅摘要 / 关键条款 / 衍生标签进本体 |

```
❌ contract.fullText（PDF 原文）→ MinIO + property_ref
✅ contract.summaryKeyTerms（AI 抽取的关键条款，被 Rule 消费）
✅ contract.signedBy（结构化字段，被审核依赖）
```

**C3：provenance 强制**

通过 V4（合规、审计、身份、权责）进入的属性，必须声明 `provenance: required`，并经过 TrustGate / Reviewer 治理流程。

**C4：原始对象的回钻链接**

无论属性如何承载，凡是来自外部系统或原始证据的，**都必须**额外保留一条 property_ref 用于回钻。本体只存语义事实，原始细节始终可追。

```yaml
contract:
  properties:
    summaryKeyTerms: [...]   # 进本体的衍生事实
    signedBy: "..."           # 进本体的结构化字段
  property_refs:
    fullText:                 # 桥链接：MB 级原文
      ref_type: object_storage
      ref_id: minio://contracts/{id}.pdf
```

## 决策流程图

```
新增属性
   │
   ▼
价值准入：V1/V2/V3/V4 是否至少满足一条？
   │
   ├─ 否 ──► 走 property_ref（桥链接）
   │
   └─ 是
       │
       ▼
   承载判断：
   - 高频原始值 → 仅衍生形态进本体
   - 大体积原文 → 仅摘要 / 抽取结果进本体
   - 合规相关  → provenance: required
   - 来自外部  → 必须保留回钻 property_ref
       │
       ▼
   写入 EntityType.properties + 必要的 property_refs
```

## 桥链接（property_ref）的标准格式与生命周期

不进入 EntityType.properties 的属性，统一以 `property_ref` 形式声明：

```yaml
property_ref:
  ref_type: object_storage | external_system | timeseries_db | search_index
  ref_id: minio://bucket/object_id 或 erp://api/v1/orders/{id}
  snapshot_at: 2026-05-31T12:00:00Z   # 取得 ref 的时间
  content_hash: sha256:...             # 用于检测原始数据是否漂移
  access_policy: public | tenant | role:Reviewer | role:Admin
```

**property_ref 的定位**：

property_ref 是 Entity 的**轻量外部证据索引**，不是本体语义属性。它跟随 Entity 生命周期保存，但：

- 不进入 EntityType.properties
- 不参与 Rule / OAG 语义判断
- 不进入 quality_state 状态机
- 不参与本体版本治理（版本只跟随 ref 内容 hash 变化）

**默认行为**：

property_ref **默认不参与常规 OAG 查询、规则匹配和自动推理**。

**显式回钻例外**：

只有在显式回钻、审计回放、授权提取任务中，property_ref 才能作为原始证据被读取。读取触发的任何抽取结果（关键信息、结构化字段、衍生标签），**必须以候选事实形式重新进入 [事实入库] 治理流程**——经过 skill 抽取 → Candidate → TrustGate → Reviewer → Entity，不允许从 ref 直接旁路写入 EntityType.properties。

```
property_ref（PDF 原文）
   │ 用户问"这份合同有竞业限制条款吗"
   ▼
显式回钻 → LLM 抽取候选条款
   │
   ▼
Candidate → TrustGate → Reviewer → Entity.competeRestriction
                                       (升级为本体语义属性)
```

这条边界保证：**原始内容能被 AI 阅读，但任何变成事实的信息都必须经过治理**。

## 反模式

### 反模式 1：把展示需求当本体需求

```
❌ 错误：UI 想显示客户 LOGO → 在 Customer EntityType 加 logoURL property
✅ 正确：logoURL 走桥链接，UI 通过 property_ref 拿
✅ 正确（例外）：customer.industry 影响推荐和决策 → 进本体
```

判断标准：这个字段只是给人看，还是会被规则 / 推理 / 动作消费？

### 反模式 2：把"以后可能用到"当现在的需求

```
❌ 错误：把 ERP 的全部 200 个字段都映射进 EntityType "以后可能查到"
✅ 正确：只把当前 model pack 的 Rule / Capability 实际引用的字段进本体
        其余走桥链接，等真有规则引用时再升级
```

判断标准：当前 model pack 是否有 Rule / Capability / Action 真正消费这个字段？没有则走桥链接。

### 反模式 3：把高频变化的字段塞本体

```
❌ 错误：device.currentTemperature 每秒更新一条进本体
✅ 正确：原始时序留桥链接到时序库；本体只存衍生事实：
         - device.lastAlarmAt
         - device.alarmCountLast24h
         - device.healthStatus（衍生状态）
```

判断标准：本体属性的更新频率应该和决策频率匹配。决策不发生在秒级，本体也不应该在秒级抖动。

### 反模式 4：把"好像应该是本体一部分"的字段不审就放进去

```
❌ 错误：DataArchitect 凭直觉给 EntityType 加属性
✅ 正确：每个新增属性必须过两阶段准入，给出价值准入和承载判断的答案，作为本体审批材料
```

## 属性生命周期：升级与降级

**本体不是只增不减**。属性的归属应该跟随业务消费情况动态调整。

### 升级路径（property_ref → EntityType.properties）

某个属性最初放桥链接，后续业务出现新规则 / 能力 / 审核需求时，可申请升级：

```
property_ref（原始 ref）
    │
    │ 1. 出现新的 Capability / Rule 引用需求
    ▼
DataArchitect 提出属性升级申请 + 过两阶段准入 + 提供样本
    │
    ▼
通过申请后，启动抽取链路：
    skill 抽取 → Candidate → TrustGate → Reviewer
    │
    ▼
落入 EntityType.properties（带 provenance）
    │
    ▼
原 property_ref 保留为回钻入口（不删除）
```

升级是**新增本体属性 + 保留 ref 回钻**的过程，不是替换关系。

### 降级路径（EntityType.properties → property_ref）

某个本体属性长期不再被规则、OAG、动作、审核消费时，应降级：

```
触发条件（任一）：
    - 连续 N 个版本无 Capability / Rule / Action 引用
    - OAG 查询统计显示 0 命中
    - 飞轮治理识别为"沉睡属性"
    │
    ▼
DataArchitect 提出降级申请
    │
    ▼
方案 A：转 property_ref（保留访问，但退出语义层）
方案 B：直接归档（仅历史快照保留）
    │
    ▼
model pack 版本迭代时落地
```

降级保证本体不会因为历史业务沉淀而无限膨胀。这一条与 [principle-knowledge-learning-flywheel.md] 飞轮原则联动：**飞轮不只往本体里加东西，也会把不再产生价值的东西移出来**。

### 升级 / 降级的审批材料

无论升级还是降级，必须提交：

- 触发原因（新 Capability、Rule 增删、消费统计、飞轮信号）
- 当前承载方式与目标承载方式
- 影响评估（哪些下游 OAG 查询、Rule、Action 受影响）
- 数据迁移策略（是否需要历史抽取、是否需要回填 provenance）

## 量化约束

- **单 EntityType 属性数量软上限：30**。这是**语义复杂度预警线**，不是物理字段限制。超过后必须说明：为什么不拆分 EntityType / Relation / ValueObject、为什么不下沉到 property_ref。某些主数据实体（产品规格、医疗病例、合同关键条款、设备资产台账）天然超过 30 是合理的，但必须说明理由。
- **KB 级以上字段进本体需明确审批理由**：由 DataArchitect 审，不能由 ModelOwner 自决。
- **进入本体的事实性属性 100% 带 provenance**：与 [principle-model-traceability.md] Q1/Q2 一致。
- **桥链接必须带 content_hash + snapshot_at**：用于发现原始数据漂移和确定快照时间；缺任一字段视为不可信桥。

## 与 model pack 的关系

model pack YAML 中显式区分两类字段：

```yaml
EntityType: SalesOrder
  properties:
    amount:
      type: decimal
      provenance: required
      consumed_by: [Rule.NeedsApproval, Capability.RevenueAnalysis]
    status:
      type: enum
      state_machine: [draft, submitted, approved, fulfilled]
      triggers_action: [Action.NotifyFinance]
  property_refs:
    invoice_pdf:
      ref_type: object_storage
      access_policy: role:Finance
    erp_full_record:
      ref_type: external_system
      access_policy: role:Admin
```

- `properties` 走完整本体生命周期：版本、quality_state、provenance、TrustGate、Reviewer。
- `property_refs` 走轻量化生命周期：仅 ref + hash + access_policy，不进 quality_state。

## 边界声明

本原则**不**否定其他存储形态的价值（图数据库、时序库、对象存储、向量库）。它只规定**哪些属性应该跨进本体的语义边界**。

我们不能让步的位置：**本体是认知层，不是存储层**。

把本体退化成图数据库 schema 是一种工程上更简单的选择，但它放弃的是行业知识沉淀、AI 决策可信度和飞轮治理这三条价值线。本原则的存在，就是为了在每一次属性新增时主动选择那条更难但能走更远的路。

## 审批清单

每次 EntityType 新增 / 修改属性时，DataArchitect 审批必须看到：

- [ ] 属性名 + 类型
- [ ] 六问答案（Q1–Q6 每问明确回答）
- [ ] 决策结论：进本体 / 桥链接
- [ ] 如进本体：是否需要 provenance、是否进 quality_state、是否被规则引用
- [ ] 如桥链接：ref_type、access_policy、content_hash 策略
- [ ] 对已有 EntityType 属性数量的影响（是否触及 30 上限）

未提交六问答案的属性变更直接打回。
