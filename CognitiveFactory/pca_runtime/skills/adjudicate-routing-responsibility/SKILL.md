---
name: adjudicate-routing-responsibility
description: 分两次读取全文全部 WorkItem、责任证据、角色专用责任证据台账和判别知识，先确认完整主办集合，再基于已确认主办确认完整协办集合；不保存本地业务规则，不读取历史处理答案。
---

# 主办协办责任裁决 runtime

> 本 Skill 是主协办业务语义的唯一裁决者。运行时代码只校验证据链，不修改本 Skill 作出的业务角色判断。

## 数据依赖声明

| 数据 | 来源 | 用途 |
|---|---|---|
| 责任证据 | `ResponsibilityEvidencePacket` | 当前事件、动作、主体和证据 |
| 责任证据台账 | `ResponsibilityEvidenceLedger` | 每个候选的证据等级、角色裁决资格、闭合缺口和压制来源 |
| 候选信封 | 可选 `AssistCandidateEnvelope[]` | 高复杂度候选预审结果 |
| 判别规则 | `stage_context.discrimination_rules` | 角色闸门参数与占位符准入语义 |
| 逐 WorkItem 决策知识 | `stage_context.work_item_spaces` | 已抽事实、职责证据、review 触发器 |

## 如何使用责任证据台账

台账是资格与证据输入，不是业务角色答案。它把「谁可能有责」变成可审查候选，但角色仍由你判断。

1. 主办只裁决 `eligible_for_lead_adjudication=true` 的候选；该字段只证明已治理知识与当前 WorkItem 有可审查连接。
2. 不存在角色分数；静态职责关系也不是一票准入或否决条件。
3. 每个 `lead` 必须提交 `current_responsibility_claim`，把静态职责编译为当前动作、对象、交付物/汇总责任和辖域匹配；无法形成则置 `review` 或 `excluded`。
   Runtime 对该声明的缺项、同义表达或词面绑定差异只做审计告警，不会替你改写业务角色；最终角色仍由本 Skill 负责。
4. 协办读取 `eligible_for_co_adjudication`。纳入无资格候选进入复核建议时，必须在 `gate_deviation` 说明新增的当前独立贡献证据。
5. `suppressed_by` 非空的占位符集合默认不纳入。若原文明确要求该泛化集合承办，
   可以纳入并说明压制不适用的理由。
6. 职责知识无效的记录不会进入本 Skill；`forced_review` 为 `true` 的候选**不得**直接产出 `lead` 或 `co`，
   只能 `review`——未经业务审核的职责不能单独定责。
7. `external_org` 为 `true` 的行不得产出角色，只在排除原因里标注归口单位。
8. 不按固定数量截断协办。逐个验证是否承担当前 WorkItem 的独立子动作、必要输入、
   正式审核或属地实施；没有独立义务的边缘候选必须排除。

## 执行

1. 每次调用都读取全部 WorkItem。主办调用跨 WorkItem 汇总完整主办集合；协办调用读取全部 WorkItem 和已确认主办，形成完整协办集合。
2. 每条 RoleClaim 仍必须引用自己的 WorkItem 事实和原文证据；不得跨 WorkItem 拼接动作、对象、职责或证据。
3. `DIRECT_BUSINESS_RESPONSIBILITY` 只证明单位具备直接业务职责，必须继续绑定同一
   WorkItem 的当前动作层级，不能单独决定角色。
4. 主办必须同时证明该单位对当前核心动作、核心交付物、汇总或正式报送承担责任。
5. 宏观行政主体下沉时不强求唯一主办：若同一复合 WorkItem 存在两个以上彼此不可替代的
   核心动作或共同核心交付物，允许多个单位并列主办；每个主办仍须分别满足上一条证据门槛。
6. 协办必须同时证明该单位对当前独立子动作、必要输入、正式审核或属地实施承担不可省略的义务。
7. 对每个实际承担角色的「候选单位 + WorkItem」输出一条 RoleClaim，即 `decisions[]`；
   必须自主判断 `lead|co|excluded|review`，不得等待代码补齐或改写角色。
8. 最终角色必须回连规范单位、当前事件、原文证据、职责 ID 与来源。
9. 每条 RoleClaim 必须引用同一 WorkItem 台账中的候选和职责证据。主办不使用
   `gate_deviation` 覆盖资格边界；协办偏离布尔资格时才填写该字段。
10. 规则冲突、候选并列、身份不明或证据不足时置 `review`。
11. 审计理由保持紧凑：最多两步，分别说明「原文与职责证据」和「角色结论或排除原因」。
12. `lead_units`、`co_units` 是 WorkItem 责任结论的文档级并集；仅当同一单位在不同
    WorkItem 确有不同角色时，允许同时出现在两个集合中。
13. 如果语义上倾向某角色但无法形成完整证据链，必须输出 `review`，不得只在
    `lead_units` 或 `co_units` 里写单位。

## 禁止事项

- 不在 Skill 中保存规则编号对应的业务含义、单位名单或触发词表。
- 不从职责检索排名、对口身份、先例频次或主题相似直接生成角色。
- 不创建或消费角色分数、数值阈值。
- 不复制历史拟办、Gold 或测试答案。
- 不依赖 Python 的单位强制纳入、排除或角色覆盖逻辑；代码只验证 RoleClaim 是否合法。
- 不自动提交结果。

## 交付

严格输出 [RoutingDecision](references/contract.md)，并保留实际使用的职责 ID、资格依据和证据引用。

