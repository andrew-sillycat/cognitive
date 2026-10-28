---
name: qualify-current-responsibility
description: 在已有候选台账无法闭合当前责任时，针对一个 WorkItem 和一个候选单位补全当前动作、对象、程序阶段与权责函数的资格证据；只输出资格结果，不直接产出主办协办角色。
---

# 当前责任资格补全 SOP

> 本 Skill 是受边界约束的资格补全步骤，不是角色裁决。它只能把候选送入后续裁决，不能替代 `adjudicate-routing-responsibility`。

## 何时启用

仅当 `runtime.json` 的当前责任补全条件命中，且该 WorkItem 没有足够的主办可资格化候选时启用。已有闭合主办候选的 WorkItem 不重复调用。

## 输入

- 一个 WorkItem 的当前动作、对象、交付成果、办理阶段和原文证据；
- 一个候选单位的职责证据台账；
- 本体中的对象、动作、程序阶段和权责函数；
- 当前责任资格补全的判别规则。

## 执行步骤

1. 只处理当前 WorkItem 和当前候选，不跨 WorkItem 拼接证据。
2. 判断职责证据是否能绑定当前动作、对象、交付成果、程序阶段和辖域。
3. 为每个结论保留原文定位、职责来源和知识版本。
4. 输出 `qualified`、`ambiguous` 或 `evidence_missing`；证据不足时不得猜测。
5. 将资格结果返回给责任证据台账和后续角色裁决，禁止直接生成 `lead_units` 或 `co_units`。

## 禁止事项

- 不读取 Gold、历史拟办答案或评测结果。
- 不把静态职责关系直接升级为当前角色。
- 不跨候选或跨 WorkItem 合并动作、对象和证据。
- 不计算角色分数，不做主办协办排序。

## 交付

输出 `CurrentResponsibilityQualification/1.0`，每条结果必须带 `work_item_id`、`candidate_unit_id`、`status`、`evidence_refs` 和 `knowledge_revision`。
