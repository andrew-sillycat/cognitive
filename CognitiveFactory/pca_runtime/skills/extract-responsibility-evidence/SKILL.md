---
name: extract-responsibility-evidence
description: 一次读取来文全文，抽取全部 WorkItem 的责任事实、程序上下文与主体关系，并保留逐字原文证据。用于责任判断前的事实固化与概念归一；本阶段不判断单位，不输出主办协办。
---

# 责任证据抽取 runtime

> 本 Skill 只固化事实并归一到 L2 概念，不做任何单位判断。

## 数据依赖声明

| 数据 | 来源 | 用途 |
|---|---|---|
| 主文与获准附件 | 上游 `$select-routing-files` 结果 | 抽取来源，原文不可改写 |
| 当前办理范围 | `routing_scope` | 限定哪些事项属于本次办理 |
| 抽取契约 | `stage_context.extraction_contract` | 必须抽哪些事实、值类型与原文证据要求 |
| 概念层 | `stage_context.concept_activation` | 动作、领域、事件类型概念与词面，用于归一 |

## 执行

1. 一次读取全文并切分全部 WorkItem：一个独立办理义务一个 WorkItem，背景叙述与已完成事项不切。不得把 WorkItem 作为多次模型调用的边界。
2. 按 `stage_context.extraction_contract.事项定义` 抽取责任事项、办理意图、动作、对象、业务范围、交付成果、办理性质、办理阶段、责任主体、责任辖域、约束条件、时限和当前适用性。动作可空：原文只有事项描述、征求意见、阅知、报告时不强行提取动作；「推进、落实、加强、开展」等无明确对象的通用动词不提取。
3. `requested_change`、`purpose`、`constraints.funding_investment` 只有原文明确出现时才填写；不得按主题猜测。`requested_change.text` 开放保留原词，分类不上时标记 `unmapped`，不得为了匹配分类而改写原文。
4. 每条事实必须带逐字 `evidence_refs`（原文定位 + 引文），引文不超过契约上限字数。
5. 把动作、意图、领域和事件类型归一到 L2 概念 ID；`matched_concepts` 由运行时从这些字段确定性编译，Skill 不重复输出。
6. 区分当前义务与背景信息：只有当前义务进入 `work_items`。
7. 主体只做身份识别与写法归一，**不判断该主体是否承办**。

## 禁止事项

- 不改写原文。
- 不判断主办协办，不输出任何单位角色。
- 不在 Skill 内保存动作词表、领域词表或机构名单——这些在 L2 概念层。
- 不读取 Gold、历史拟办答案或案例最终角色。
- 不用推测填补缺失事实；缺失就标注缺失。
- 不把「形成材料/报告/方案/清单」当成对象变化；这些是交付成果。
- 不输出顶层 `object_class`、`procedure_signals` 或 `inherited_scope`；前两者分别并入对象类型和约束条件，继承范围由运行时从全文与父 WorkItem 派生。

## 交付

严格输出 [ResponsibilityEvidencePacket](references/contract.md)。

