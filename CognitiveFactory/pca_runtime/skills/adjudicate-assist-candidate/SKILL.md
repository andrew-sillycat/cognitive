---
name: adjudicate-assist-candidate
description: 在候选数量超过技术门槛时对单个候选单位做隔离预审，判断其是否对当前 WorkItem 承担独立义务。用于降低多候选相互干扰；本阶段一次只看一个单位，不产出文档级主办协办集合。
---

# 单候选隔离预审 runtime

> 本 Skill 一次只看**一个**候选单位。隔离的目的是防止候选之间相互干扰导致误判。

## 何时启用

仅当 `runtime.json` 的 `candidate_isolation_threshold` 命中时启用。候选少时跳过，
直接进最终裁决。

## 数据依赖声明

| 数据 | 来源 | 用途 |
|---|---|---|
| 单个候选 | `ResponsibilityEvidenceLedger` 的一行 | 该单位的证据闭合、资格、命中条件和职责 ID |
| 该单位相关事件 | `ResponsibilityEvidencePacket` 投影 | 只含与本单位相关的事件与证据 |
| 判别规则 | `stage_context.discrimination_rules` | 角色闸门参数 |

## 执行

1. 只判断当前这一个单位对当前 WorkItem 是否承担**独立义务**。
2. 输出 `verdict`，默认 `review`——证据不足时不要倾向纳入。
3. 说明该单位承担的具体动作层级：核心动作、独立子动作、必要输入、正式审核或属地实施。
4. 引用该单位自己的职责证据与原文定位，不引用其他候选的证据。
5. 不使用角色分数；预审结论必须由原文与职责证据支撑。

## 禁止事项

- 不看其他候选，不做候选间比较排序。
- 不输出 `lead_units` / `co_units` 文档级集合。
- 不产出最终角色——最终角色由 `$adjudicate-routing-responsibility` 决定。
- 不读取 Gold、历史拟办答案或案例最终角色。

## 交付

严格输出 [AssistCandidateEnvelope](references/contract.md)。

