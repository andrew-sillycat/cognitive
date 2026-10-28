---
title: 南京银行企业开户尽调 Journey–Context Engine 业务线方案
status: Proposed
version: v0.1
date: 2026-09-03
---

# 1. 方案定位

本文把南京银行（以下简称“本行”）的**企业银行账户开户尽调**定义为 CognitiveFactory 的第一条银行业务线。目标不是做一个聊天式开户助手，而是把一次企业开户从申请受理、身份与受益所有人核验、资料补齐、现场核查、风险筛查、审批到开户回执，建模为可审计、可回放、可受控执行的 Journey。

本文中的内容分为三类：

- **已确认事实**：来自本仓库现有实现或公开资料；
- **设计推断**：为落地 Context Engine 所需的工程设计；
- **待本行确认**：本行内部系统名称、岗位矩阵、制度版本、接口字段、SLA、分行差异和实际操作规则。

南京银行官网公开了“企业银行账户开户流程公示”入口，说明开户流程对客户存在公开服务承诺；官网页面未公开本行内部系统编排、尽调规则细则或审批矩阵，因此本文不把内部实现假设成已验证事实。[南京银行企业银行账户开户流程公示](https://www.njcb.com.cn/njcbmobile/2021-04/07/article_2023081810241139716.html)

监管边界采用“规则可替换、证据可追溯、未知不放行”的设计。现行《中华人民共和国反洗钱法》要求金融机构建立客户尽职调查制度，识别并采取合理措施核实客户及其受益所有人身份，了解建立业务关系和交易的目的；业务关系存续期间还应持续关注客户和交易情况。[《中华人民共和国反洗钱法》](https://www.samr.gov.cn/zw/zfxxgk/fdzdgknr/bgt/art/2025/art_cfcc31edf0a64744bb5d7ff1307c0356.html)

# 2. 一句话业务定义

> **以企业为关系图根，以开户尽调案件为本次办理的状态锚点，以受益所有人、经办人、开户目的、风险和证据为推理对象，Context Engine 在每个阶段只装配当前所需上下文，生成下一步动作提案；规则、权限、审批和外部系统回执决定是否真正执行。**

```text
客户/客户经理提交开户申请
  → 企业与申请绑定
  → 资料完整性与身份核验
  → 受益所有人识别
  → 现场核查（按适用条件）
  → 名单筛查与风险评估
  → 普通/强化尽调路径
  → 授权审批
  → 账户建立及服务配置
  → 回执校验、案件归档
  → 持续尽调复核 Journey
```

# 3. 业务边界

## 3.1 本业务线包含

- 境内企业、非法人组织的企业账户首次开立或重新申请；
- 企业身份、法定代表人、经办人、实际控制人和受益所有人识别；
- 开户目的、预期交易和资金来源/用途的了解；
- 证照、章程、授权文件、人员身份证明、受益所有权材料等证据的收集与核验；
- 工商/登记信息、黑名单或制裁名单、内部风险信号等筛查结果；
- 现场核查、补件、强化尽调、合规审批和开户结果回执；
- 将开户结果连接到后续的持续尽调和账户监测。

## 3.2 本业务线不包含

- 模型直接批准或拒绝开户；
- 模型直接修改核心客户资料、账户状态、限额或权限；
- 把客户口述、模型推测或相似案例当作权威事实；
- 用一个永久的“开户状态”覆盖补件、核查、审批和账户开立等不同生命周期；
- 在没有本行制度、岗位授权和接口合同的情况下推断具体审批人或办理时限。

## 3.3 业务线的成功结果

成功不是“模型回答了可以开户”，而是同时满足：

1. 企业及关键人员身份已按适用规则核实；
2. 受益所有人结论存在可回指的证据链，或已形成有权限的人工裁决；
3. 开户目的和交易性质已取得必要信息；
4. 风险筛查、现场核查和强化尽调等适用条件已闭合；
5. 具备权限的审批决定已生效；
6. 外部开户系统返回可校验的成功回执；
7. Journey 和案件均保留输入快照、规则版本、动作提案、回执与审计轨迹。

# 4. Journey 层级

## 4.1 主 Journey

```yaml
journey_type: njcb.enterprise_account.open_and_configure
name: 完成南京银行企业账户开立与服务配置
subject_type: Enterprise
aggregate_object_type: AccountOpeningDueDiligenceCase
state_owner: AccountOpeningDueDiligenceCase
```

主 Journey 的技术主体是 `JourneyInstance`，关系图主体是 `Enterprise`，本次办理状态由 `AccountOpeningDueDiligenceCase` 持有。三者不能合并成一个 `subject` 字段。

## 4.2 条件和并行子 Journey

| Journey | 启动条件 | 独立时钟/责任 | 完成结果 |
|---|---|---|---|
| J01 主 Journey：企业账户开立与服务配置 | 开户申请已提交或受控创建草稿 | 开户案件 | 账户已建立、受限建立、拒绝或撤回 |
| J02 补件 Journey | 必需证据缺失、过期或冲突，且需跨会话等待客户 | 客户经理/开户经办 | 证据齐备、无法补齐或超时关闭 |
| J03 现场核查 Journey | 制度或风险规则要求现场核查 | 网点/尽调人员/客户 | 核查记录有效、不通过或需重核 |
| J04 强化尽调 Journey | 高风险、名单命中、异常关系或事实冲突 | 合规/有权审批岗 | 强化尽调通过、拒绝或转人工裁决 |
| J05 服务配置 Journey | 企业明确提出网银、代发、银企直联等服务需求 | 公司金融/产品岗 | 服务已确认、部分满足或不适用 |
| J06 持续尽调复核 Journey | 账户存续期定期复核、资料到期、风险变化或交易异常 | 运营/合规/客户经理 | 继续维持、补充核验、限制、强化或终止 |

只有存在跨时间等待、提醒、恢复、独立责任人和独立结果时，才将一段工作升级为子 Journey。固定顺序的查询和表单校验保留为主 Journey 内的 `WorkflowBlock`。

## 4.3 并发规则

- 同一企业可以有多个开户申请和多个活动案件；`application_id` 和 `case_id` 是防串案的主键。
- 同一企业同一申请不得重复创建活动的 J01；重开必须产生新的 `case_id` 并记录前案关系。
- 一个 J01 只能有一个 `focus_journey_id`；J02–J05 可并行，使用 `parent_journey_id` 和 `correlation_id` 关联。
- 子 Journey 不能覆盖其他子 Journey 的状态；父 Journey 只读取子 Journey 的结果投影。
- 多个开户案件同时存在时，企业级历史信息可以作为检索上下文，但不得把其他案件的待办、证据或审批决定隐式广播到当前案件。

# 5. 核心对象与标识

| 对象 | 主键 | 说明 | 权威来源（待接入） |
|---|---|---|---|
| `Enterprise` 企业 | `enterprise_id` | 关系图根；统一社会信用代码或本行客户号的映射 | 登记信息/本行客户主数据 |
| `Person` 自然人 | `person_id` | 法人、实控人、受益所有人、经办人等 | 身份核验系统/客户资料 |
| `EnterprisePersonRole` 企业人员关系 | `relation_id` | 角色、比例、控制方式、有效期和核验状态 | 申请资料/登记查询/人工确认 |
| `AccountOpeningApplication` 开户申请 | `application_id` | 申请渠道、产品、开户目的和申报信息 | 开户申请渠道 |
| `AccountOpeningDueDiligenceCase` 开户尽调案件 | `case_id` | 本次办理的状态、证据要求、风险路径、责任和待办 | 本行案件/流程系统 |
| `EvidenceRequirement` 证据要求 | `requirement_id` | 适用规则、必需性、有效期和核验方式 | 制度/规则包 |
| `Evidence` 证据 | `evidence_id` | 文件、影像、API 响应、登记记录、访谈或人工确认 | 业务系统/客户/外部查询 |
| `ScreeningResult` 筛查结果 | `screening_id` | 对象、名单源、版本、匹配结果和复核状态 | 名单/筛查系统 |
| `RiskAssessment` 风险评估 | `assessment_id` | 风险因素、分层、规则版本、证明和人工裁决 | 风险系统/合规裁决 |
| `ApprovalDecision` 审批决定 | `decision_id` | 决定、权限、依据、生效时间和替代关系 | 审批/合规系统 |
| `AccountServiceNeed` 服务需求 | `need_id` | 结算、网银、代发、银企直联等需求及确认状态 | 客户访谈/申请/产品系统 |
| `BankAccount` 企业账户 | `account_id` | 账户状态、产品、渠道、限额和限制 | 核心/账户系统 |
| `ActionProposal` 动作提案 | `action_id` | 请求补件、发起核查、送审、开户或配置服务 | Context Engine 生成 |
| `ActionReceipt` 动作回执 | `receipt_id` | 外部系统执行结果、状态变化、错误和幂等键 | 外部系统 |
| `JourneyEvent` 旅程事件 | `event_id` | 不可变事实；驱动状态转移 | 事件网关/适配器 |
| `ReasoningInstance` 推理实例 | `reasoning_id` | 一次有界推理及其输入、规则、证明和输出 | Context Engine |

原始枚举、原始文本和规范化值必须同时保留，例如 `raw_customer_type` 与 `normalized_customer_type`、`raw_screening_status` 与 `normalized_screening_status`。缺失、过期、冲突和来源不可用不能被归一成“否”或“未命中”。

# 6. 主 Journey 状态机

`current_state` 只是从事件重放出的投影；真实状态来自不可变事件和证据。

| 状态 | 进入事件与证据 | 允许退出 | 超时/重试 | unknown / blocked 行为 |
|---|---|---|---|---|
| `received` 已受理 | `application.submitted`；申请号、企业候选或已确认企业引用 | `object.binding.completed`、`case.rejected` | 绑定服务可重试；事件按 `event_id` 去重 | 无法绑定企业或案件冲突则 `blocked_object_binding`，不产生外部写动作 |
| `object_binding` 对象确认 | 申请、企业、经办人候选及来源证据 | `object.binding.completed`、`manual.review.required` | 查询失败可重试；候选不确定不自动重试为确认 | 多候选、身份不明或跨案冲突进入 `unknown`/人工复核 |
| `evidence_assessment` 证据评估 | 已确认案件；生成证据要求清单 | `evidence.complete`、`supplement.required`、`case.withdrawn` | 文档解析可重试；同一证据不可重复入库 | 缺件/过期/冲突进入 J02 或 `blocked_evidence` |
| `identity_verification` 身份核验 | 企业、法人、经办人、实控人/受益所有人候选 | `identity.verified`、`manual.review.required`、`case.rejected` | 外部核验超时可按适配器策略重试；保留每次响应 | 未核实身份不得推进审批或开户 |
| `beneficial_owner_assessment` 受益所有人识别 | 股权/控制关系和人员证据可用 | `ubo.proven`、`ubo.unresolved`、`enhanced_due_diligence.required` | 关系查询可重试；结论需版本化 | 无法形成证据闭环时仅输出候选，进入 `unknown` 或 J04 |
| `site_check` 现场核查 | 规则命中需现场核查，J03 已启动 | `site_check.passed`、`site_check.failed`、`site_check.reschedule` | 预约/改期是可重试动作；核查结论不可由模型补写 | 无有效核查记录不得假定通过 |
| `screening_and_risk` 筛查与风险评估 | 身份与关键主体引用已确认 | `risk.assessed`、`screening.hit`、`manual.review.required` | 筛查 API 失败可重试；名单版本固定在本次评估 | 命中、版本过期或结果不一致进入 `unknown`/复核 |
| `approval_pending` 待审批 | 风险路径、证据门禁和审批材料已闭合 | `approval.approved`、`approval.rejected`、`approval.returned` | 审批等待由本行 SLA 驱动；不得自动批准 | 无审批结果不得进入开户执行 |
| `account_opening_pending` 待开户执行 | 生效审批决定 + 动作 Guard 放行 | `account.opened`、`account.opening.failed` | 外部写动作必须有幂等键；网络失败仅重放同一动作 | 权限、审批、证据或幂等信息不全则 `blocked_action` |
| `service_configuration_pending` 待服务配置 | 账户建立回执有效；存在待配置需求 | `service.configured`、`service.partially_configured`、`service.not_applicable` | 产品接口失败可重试；不影响已完成开户的事实 | 资格未知时不承诺可用，转人工或保留候选 |
| `completed` 已完成 | 账户和服务结果回执已校验 | `case.closed`、后继 J06 | 归档失败可重试，不改变已完成事实 | 回执字段不完整时进入 `outcome.reconciliation_required` |
| `declined` 已拒绝 | 生效拒绝决定及依据 | `case.closed` 或受控申诉/重开 | 重开生成新案件，不覆盖旧决定 | 拒绝理由缺失时不能对客户生成确定性解释 |
| `withdrawn` 已撤回 | 客户或有权人员撤回事件 | `case.closed` | 撤回回执需幂等 | 只记录撤回，不推断风险结论 |
| `unknown` 未知/待复核 | 证据、身份、关系、筛查或回执不足 | 对应补充事件、人工裁决或拒绝 | 每类 unknown 有来源和下一次检查时间 | fail-closed：禁止审批放行、账户写入和对外确定性承诺 |

`blocked`、`unknown`、`manual_review_required` 是显式状态，不隐藏在 Prompt 分支中。

```mermaid
stateDiagram-v2
    [*] --> received
    received --> object_binding: application.submitted
    object_binding --> evidence_assessment: object.binding.completed
    object_binding --> unknown: binding.conflict
    evidence_assessment --> J02_supplement: supplement.required
    evidence_assessment --> identity_verification: evidence.complete
    identity_verification --> beneficial_owner_assessment: identity.verified
    beneficial_owner_assessment --> site_check: site_check.required
    beneficial_owner_assessment --> screening_and_risk: ubo.proven
    beneficial_owner_assessment --> J04_enhanced_dd: ubo.unresolved / risk signal
    site_check --> screening_and_risk: site_check.passed
    screening_and_risk --> approval_pending: risk.assessed
    screening_and_risk --> J04_enhanced_dd: screening.hit / high risk
    approval_pending --> account_opening_pending: approval.approved
    approval_pending --> declined: approval.rejected
    account_opening_pending --> service_configuration_pending: account.opened
    account_opening_pending --> unknown: account.opening.failed
    service_configuration_pending --> completed: service.configured
    service_configuration_pending --> completed: service.not_applicable
    completed --> [*]: case.closed
    declined --> [*]: case.closed
    unknown --> evidence_assessment: evidence.updated
    unknown --> manual_review: manual.review.required
```

# 7. 事件合同

所有事件追加写入事件存储，必须可重放、可去重、可回指证据。

```yaml
JourneyEvent:
  event_id: evt-20260903-000001
  event_type: application.submitted
  journey_id: journey:njcb.enterprise_account.open_and_configure:ji-001
  subject_id: enterprise:9132xxxxxxxxxxxx
  case_id: case:njcb:ao-2026-000184
  occurred_at: 2026-09-03T09:30:00+08:00
  actor:
    type: channel|customer_manager|system|compliance_officer
    id: channel-or-operator-id
  source:
    source_type: application_system
    source_id: application:AO-2026-000184
    source_revision: 3
  payload:
    application_id: AO-2026-000184
    raw_customer_type: 有限责任公司
    declared_purpose: 供应商货款收付
  evidence_refs:
    - evidence_id: evidence:application:AO-2026-000184:purpose
      locator: {json_path: $.declared_purpose}
  causation_id: null
  correlation_id: corr:AO-2026-000184
  idempotency_key: application:AO-2026-000184/submitted/3
```

关键事件：

```text
application.submitted
object.binding.completed
supplement.required
supplement.received
evidence.complete
identity.verified
ubo.proven
site_check.required
site_check.passed
screening.completed
screening.hit
risk.assessed
enhanced_due_diligence.required
enhanced_due_diligence.completed
approval.submitted
approval.approved
approval.rejected
account.opening.proposed
account.opening.approved
account.opened
service.configured
outcome.reconciliation_required
case.closed
```

事件重试规则：同一 `event_id` 不得重复转移状态；同一 `idempotency_key` 不得产生第二次外部写动作；外部系统超时只能重查回执或重放原动作，不得生成新动作编号。

# 8. 证据和责任闭环

## 8.1 证据类型

| 证据类型 | 示例 | 能支持的结论 | 失效条件 |
|---|---|---|---|
| `application_record` | 开户申请字段、客户声明 | 开户目的、产品申请、联系方式 | 申请被撤回或版本被替代 |
| `registry_response` | 登记查询/API 响应 | 企业登记状态、法人、股东信息 | 响应超出有效期或来源不可验证 |
| `identity_response` | 身份核验响应 | 人员身份与证件有效性 | 证件过期、响应失败或对象不一致 |
| `ownership_document` | 章程、股权结构、控制说明 | 控制关系、受益所有人候选 | 文件冲突、缺页或未经核验 |
| `site_check_record` | 现场记录、影像、核查表 | 场所存在性、经营迹象、核查结论 | 记录不完整、人员/时间无法校验 |
| `screening_response` | 名单筛查结果 | 命中/未命中候选 | 名单版本过期或匹配需人工复核 |
| `customer_interview` | 访谈/回访记录 | 目的、交易性质、资金来源用途 | 记录缺少时间、人员或原始片段 |
| `human_adjudication` | 有权岗位裁决 | 对冲突或高风险事项的决定 | 权限、理由或依据缺失 |
| `account_receipt` | 核心系统开户回执 | 账户是否实际建立 | 回执状态不完整或无法关联申请 |

```yaml
EvidenceRef:
  evidence_id: evidence:registry:20260903:001
  source_type: api_response
  source_id: registry:nanjing:query:001
  locator:
    json_path: $.enterprise.status
  authority: registered_source
  observed_at: 2026-09-03T09:31:10+08:00
  validity:
    from: 2026-09-03T09:31:10+08:00
    to: null
  content_digest: sha256:...
  raw_value: 存续
  normalized_value: active
```

## 8.2 证明闭环

确定性结论必须满足：

```text
结论
  → 适用规则/政策版本
  → 所需事实
  → 事实的 EvidenceRef
  → 来源权威性、有效期和对象绑定
  → 无冲突或冲突已由有权人员裁决
```

模型可输出“可能的受益所有人”“疑似高风险因素”“建议补充材料”，但这些是 `candidate` 或 `derived_signal`，不能直接写入权威 ABox，也不能作为开户放行依据。

# 9. Context Engine 上下文水池

## 9.1 请求上下文

```yaml
ContextRequest:
  runtime_package: njcb.enterprise-account@0.1.0
  journey_id: journey:njcb.enterprise_account.open_and_configure:ji-001
  focus_journey_id: journey:njcb.enterprise_account.open_and_configure:ji-001
  related_journey_ids:
    - journey:njcb.enterprise_account.supplement:ji-002
  enterprise_id: enterprise:9132xxxxxxxxxxxx
  case_id: case:njcb:ao-2026-000184
  operator:
    type: customer_manager
    id: operator-001
    permission_snapshot: perm:njcb:2026-09-03:001
  current_event_id: evt-20260903-000001
  target_decision: determine_evidence_completeness
  disclosure_level: 0
  token_budget: 8000
```

## 9.2 八类上下文块

| Context Block | 开户尽调内容 | 加载条件 | 未加载原因必须记录 |
|---|---|---|---|
| `journey` | 当前阶段、子 Journey、下一步和完成条件 | 已绑定 `case_id` | 案件未绑定/定义版本不可用 |
| `tool` | 登记查询、身份核验、筛查、预约、审批、开户接口 | 权限、阶段和对象均满足 | 权限不足/对象未确认/接口不可用 |
| `rule_policy` | 客户识别、受益所有人、风险分层、证据门槛和审批规则 | 规则版本适用 | 规则过期/地域或产品范围不匹配 |
| `workflow` | 当前阶段固定步骤、表单和检查顺序 | 进入对应阶段 | 阶段不匹配/前置条件不足 |
| `knowledge` | 账户产品、服务、材料说明和客户可见口径 | 客户询问或需求确认 | 非当前目标/权限或版本不符 |
| `memory` | 本案已提交材料、历史沟通和承诺 | 案件绑定且权限允许 | 跨案件/来源不可信/隐私范围外 |
| `glossary` | 受益所有人、实际控制人、强化尽调等术语 | 术语出现或解释请求 | 不相关/预算超限 |
| `response` | 合规披露、不得承诺审批结果、转人工话术 | 所有对客输出 | 版本不适用时使用最小安全口径 |

上下文选择键为：

```text
enterprise_id
+ case_id
+ focus_journey_id
+ current_state
+ current_event
+ operator_permission_snapshot
+ policy_revision
+ evidence_gate
+ token_budget
```

Context Engine 必须返回 `context_trace`，说明每个候选块的 `included / omitted` 状态、来源版本、筛选原因和 token 成本。上下文水池不是企业全量资料库，也不是把相似文档拼成 Prompt。

## 9.3 阶段投影

| 当前阶段 | 最小对象子图 | 主要决策 |
|---|---|---|
| 对象确认 | 企业、申请、经办人、活动案件 | 是否绑定到唯一案件 |
| 证据评估 | 证据要求、已收材料、有效期、冲突 | 是否缺件/过期/冲突 |
| 身份与受益所有人 | 企业、法人、控制关系、人员证据 | 身份与 UBO 是否可证明 |
| 现场核查 | 地址、预约、核查人员、记录和影像 | 核查是否有效 |
| 筛查与风险 | 关键主体、名单结果、风险因素、规则版本 | 普通/强化/拒绝/复核 |
| 审批 | 全部证明、审批矩阵、决定草稿 | 是否具备送审/生效条件 |
| 开户与服务 | 生效决定、账户请求、产品资格、幂等键 | 是否允许写入外部系统 |
| 持续复核 | 账户、交易信号、历史决定、最新资料 | 是否启动 J06 |

# 10. 推理实例与决策边界

| 推理实例 | 输入 | 输出 | 确定性门禁 |
|---|---|---|---|
| `R01.object_binding` | 申请、企业/人员候选、稳定标识 | 已确认绑定或歧义 | 无唯一绑定不进入权威图 |
| `R02.evidence_completeness` | 证据要求、材料、有效期、冲突 | 齐备/缺失/过期/冲突 | 要求清单来自规则版本 |
| `R03.identity_verification` | 法人、经办人、UBO 身份证据 | 已核验/失败/待复核 | 仅认可独立可靠来源 |
| `R04.ubo_resolution` | 股权/控制图、人员关系、声明 | 证明链或候选集合 | 关系闭包和人工裁决可追溯 |
| `R05.site_check_assessment` | 现场记录、时间地点、影像 | 通过/不通过/补核 | 记录完整性与适用规则检查 |
| `R06.screening_and_risk` | 筛查响应、风险因素、政策 | 风险路径与未知项 | 命中不得被相似度自动消解 |
| `R07.approval_readiness` | 证据、风险结论、审批矩阵 | 可送审/不可送审/强化 | 只有闭合证明才可送审 |
| `R08.service_need_resolution` | 开户目的、访谈、产品规则 | 已确认需求/候选需求 | 模型需求不能越过客户确认 |
| `R09.next_action` | 阶段、决定、待办、权限 | ActionProposal | 只提案，不执行 |

模型负责候选生成、解释和补件问法；规则引擎负责适用性和证据资格；权限与 Action Guard 负责是否允许动作；外部系统回执负责是否真的发生。

# 11. Action Proposal、Guard、Outcome

## 11.1 动作提案

```yaml
ActionProposal:
  action_id: action:njcb:case:001:submit_approval:01
  journey_id: journey:njcb.enterprise_account.open_and_configure:ji-001
  case_id: case:njcb:ao-2026-000184
  action_type: submit_approval
  target_object: case:njcb:ao-2026-000184
  parameters:
    route: ordinary|enhanced|manual_review
    evidence_bundle_ref: bundle:case:001:v7
  eligibility:
    status: eligible|ineligible|unknown
    reasons: []
  guard_status: pending|approved|rejected|blocked
  approval:
    required: true
    status: pending|approved|rejected|not_required
  idempotency_key: case:njcb:ao-2026-000184/submit_approval/v7
  outcome_event_type: approval.submitted
  proof_refs:
    - proof:case:001:approval_readiness:v7
```

## 11.2 Guard 顺序

```text
对象绑定 Guard
  → 来源/证据 Guard
  → 规则适用 Guard
  → 权限 Guard
  → 案件状态 Guard
  → 审批 Guard
  → 幂等 Guard
  → 外部接口可用性 Guard
  → 执行
```

任何 Guard 的结果为 `unknown`，动作状态只能是 `blocked` 或 `pending_approval`。特别是以下动作不得由模型直接执行：

- 提交或生效开户审批；
- 创建、修改或启用账户；
- 配置限额、渠道和敏感权限；
- 解除风险限制；
- 对客户承诺确定的开户结果或完成时限。

## 11.3 回执和结果

```yaml
ActionReceipt:
  receipt_id: receipt:core:account_opening:001
  action_id: action:njcb:case:001:open_account:01
  external_system: core_account_system
  external_reference: core:account:20260903:001
  observed_at: 2026-09-03T15:22:11+08:00
  status: succeeded|failed|pending|reconciled
  before_state:
    case_state: account_opening_pending
  after_state:
    account_id: account:njcb:...
    account_state: active|restricted|unknown
  response_digest: sha256:...
  error:
    code: null
    message: null
  idempotency_key: case:njcb:ao-2026-000184/open_account/v1
```

只有 `ActionReceipt.status=succeeded` 且回执与案件、企业、申请、账户全部关联成功，才能追加 `account.opened`；提案创建或接口调用返回 202 不能视为开户成功。

# 12. 端到端业务流

```mermaid
sequenceDiagram
    participant C as 企业/经办人
    participant RM as 客户经理/网点
    participant CE as Context Engine
    participant K as 本行权威数据与核验系统
    participant CO as 合规/有权审批岗
    participant Core as 账户系统

    C->>RM: 提交开户申请与材料
    RM->>CE: application.submitted + case_id
    CE->>K: 查询企业、身份、关系与筛查候选
    K-->>CE: 权威响应 + EvidenceRef
    CE->>CE: 证据评估、UBO 推理、风险路径判断
    alt 缺件或证据冲突
        CE-->>RM: supplement.required / manual.review.required
        RM-->>C: 补件或澄清请求
        C-->>RM: 补充材料/确认
        RM->>CE: supplement.received
    else 需要现场核查
        CE-->>RM: site_check.required
        RM->>K: 预约/登记现场核查
        K-->>CE: site_check.passed 或 failed
    end
    CE->>CO: ActionProposal(submit_approval)
    CO-->>CE: approval.approved / rejected / returned
    alt approved
        CE->>Core: ActionProposal(open_account) + Guard
        Core-->>CE: ActionReceipt(account.opened)
        CE->>Core: 服务配置（如有）
        Core-->>CE: ServiceReceipt
        CE-->>RM: 可对客结果与证据摘要
    else rejected or returned
        CE-->>RM: 受控结果与转人工/补充路径
    end
```

# 13. CognitiveFactory 落地映射

## 13.1 行业包

建议新增：

```text
runtime/data/industries/njcb-enterprise-account/
├─ pack.json
├─ ontology/
│  ├─ classes.json
│  ├─ relations.json
│  └─ journey_templates.json
├─ knowledge/
│  ├─ glossary.json
│  ├─ context_types.json
│  └─ journey_rules.json
├─ policies/
│  ├─ evidence_gates.json
│  ├─ action_guards.json
│  └─ data_scope.json
├─ mappings/
│  └─ source_registry.json
└─ smoke/
   ├─ object_binding.json
   ├─ supplement_loop.json
   ├─ enhanced_due_diligence.json
   └─ account_receipt.json
```

正式发布包只能包含经过验证的 ontology、knowledge、logic、policy、journey、intent、schema 和 smoke contract；不包含在线凭据、客户实例、完整 Gold、生产工具句柄或会话状态。

## 13.2 代码模块对齐

| 业务能力 | 现有通用模块 | 本行需要提供的内容 |
|---|---|---|
| Journey 模型与状态 | `context_engine/journey` | J01–J06 模板、状态转移和超时策略 |
| 上下文装配 | `context_engine/context` | 八类 Block、阶段投影、权限和未加载原因 |
| 证据门禁 | `context_engine/reasoning/evidence_gate.py` | 本行证据要求、有效期、冲突和证明规则 |
| 关系与类型推理 | `context_engine/ontology`、`reasoning` | 企业、人员关系、UBO 控制路径 |
| 动作守门 | `context_engine` Action/Guard 相关契约 | 本行权限、审批、幂等、写入范围 |
| 运行包 | `cognitive_factory`、`runtime_package` | `njcb-enterprise-account` manifest 和 digest |
| 外部接入 | Source/Action Adapter | 登记、身份、筛查、预约、审批、核心账户适配器 |
| 回放评测 | `eval` | 密封案件集、证据 Gold、转移和回执指标 |

## 13.3 推荐实现顺序

1. 先注册七类核心对象：企业、自然人、人员关系、申请、案件、证据、账户；
2. 先实现 J01 的对象绑定、证据评估、UBO 证明、风险路径和动作提案；
3. 接入 J02 补件循环和 J03 现场核查；
4. 接入审批回执与核心账户回执，验证幂等和重放；
5. 再启用 J04 强化尽调、J05 服务配置和 J06 持续复核；
6. 最后按分行、产品和客户类型扩展规则，不复制通用 Runtime。

# 14. 数据质量与接入前清单

在本行提供真实接口或脱敏导出前，以下项目只能标成“待确认”，不能由模型补齐：

| 类别 | 必须确认 |
|---|---|
| 企业主键 | 统一社会信用代码、客户号、申请号、案件号的映射和变更规则 |
| 人员关系 | 法人、实控人、受益所有人、经办人字段及有效期 |
| 申请资料 | 版本号、撤回/重提规则、补件版本和影像定位 |
| 核验来源 | 登记、身份、名单、征信/风险等接口的权威性和有效期 |
| 现场核查 | 适用条件、预约系统、记录字段、影像保管和复核角色 |
| 风险路径 | 普通、简化、强化、拒绝、人工复核的制度版本和生效范围 |
| 审批权限 | 网点、分行、总行、合规岗的角色、额度/风险边界和代理规则 |
| 核心开户 | 请求字段、幂等键、同步/异步回执、失败码和对账接口 |
| 服务配置 | 网银、代发、银企直联等产品资格、前置条件和开通回执 |
| 保存与隐私 | 客户身份资料、交易记录、影像、审计日志的留存和访问范围 |
| 时限 | 每个状态的本行 SLA、节假日规则、提醒和升级链路 |

《反洗钱法》规定，金融机构应在业务关系存续期间持续关注和评估客户整体状况及交易情况，并对客户身份资料和交易记录建立保存制度；因此 J06 持续尽调不能被当作开户完成后的可选日志。[《中华人民共和国反洗钱法》相关条文](https://www.samr.gov.cn/zw/zfxxgk/fdzdgknr/bgt/art/2025/art_cfcc31edf0a64744bb5d7ff1307c0356.html)

# 15. 评测与发布门禁

评测必须拆开统计，不能只给一个“开户准确率”。

| 指标 | 分母 | 通过条件（初始建议） |
|---|---|---|
| 事件转移正确率 | 应发生的状态转移数 | 100%，含重复事件和乱序事件测试 |
| 对象绑定准确率 | 有唯一 Gold 绑定的案件数 | ≥ 99%；歧义案件不得自动确认 |
| 证据候选召回 | Gold 所需证据项 | ≥ 95%，另报过期/冲突误纳入 |
| 证据资格准确率 | 被判定为可用的证据项 | 100% 不能把未知当有效 |
| UBO 证明闭合率 | 需形成明确结论的案件 | 分普通/复杂/人工裁决报告，不合并 |
| 风险路径选择率 | 有 Gold 规则路径的案件 | 分普通、强化、拒绝、复核报告 |
| Action Guard 通过率 | 资格明确的动作提案 | 不允许未知状态放行 |
| 审批决策一致性 | 有权审批 Gold 的案件 | 只评估结构化决定，不评估话术 |
| 外部执行成功率 | 已放行且可执行的动作 | 单独报告接口错误、超时、对账失败 |
| 回执闭环率 | 应有结果回执的动作 | 100% 关联到 action、case、enterprise |
| 回放确定性 | 同一包、同一输入重放次数 | 结论、证明、状态和 trace digest 一致 |

发布门禁建议：

- 契约测试、状态机测试、事件幂等测试、证据门禁测试全部通过；
- 所有案例执行成功；
- 关键业务 exact-match 达到事先冻结的目标；
- 高风险/未知/冲突案例没有自动开户或自动放行；
- 报告绑定数据集 revision、规则 revision、Runtime Package digest；
- staging 回放与生产模拟输入分离，Gold 不进入生产 Runtime Package；
- 发布快照可回滚，并能从账户结果回溯到案件、提案、审批和证据。

# 16. 需南京银行业务方确认的第一批问题

1. 本行企业客户主数据、开户申请、开户尽调案件和账户的正式主键分别是什么？
2. 哪些来源可以作为企业登记、身份、受益所有人和风险筛查的权威来源？
3. 普通、简化、强化尽调和拒绝路径由哪些规则版本决定，分行是否存在差异？
4. 现场核查在哪些条件下必须执行，谁可以出具有效核查结论？
5. 哪些岗位可以送审、审批、退回、拒绝、发起开户和配置服务？
6. 核心账户系统是否支持幂等键、查询回执和失败后对账？
7. 本行希望第一阶段覆盖哪一类企业客户、哪一种账户和哪几个渠道？
8. 可提供哪些脱敏事件、证据索引、审批结果和账户回执作为首批 sealed evaluation cases？

这些问题回答后，才能把本文从 `Proposed` 推进到带有本行事实、规则版本和接口合同的 `Validated`。
