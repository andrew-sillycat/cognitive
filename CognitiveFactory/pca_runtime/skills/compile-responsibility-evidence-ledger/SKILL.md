---
name: compile-responsibility-evidence-ledger
description: 按系统路由约束编译候选单位的当前证据、权责闭合、角色布尔资格和压制关系；确定性执行，不调用模型，不计算角色分数，不产出角色结论。
---

# 责任证据台账编译

> 本阶段由 `scripts/responsibility_ledger.py` 中的
> `build_responsibility_ledger` 确定性执行。生产编排使用
> `compile_responsibility_evidence_ledger` operator。

## 数据依赖

| 数据 | 来源 | 用途 |
|---|---|---|
| 系统路由约束 | `stage_context.discrimination_rules` | 证据等级、布尔资格、占位符压制 |
| WorkItem 候选 | `stage_context.work_item_spaces` | 候选单位、职责证据和命中概念 |
| 责任证据 | `ResponsibilityEvidencePacket` | 当前动作、对象、交付物与原文位置 |
| 单位归一表 | `stage_context.unit_normalizer` | 单位归一和区外机构识别 |

## 执行边界

1. 命中不适用条件的职责不参与角色证明，但保留候选级排除原因。
2. 同一单位的多条职责不累加；按 E1、E2、E3，当前责任闭合、权责函数证明和稳定 ID 选择代表路径。
3. 主办资格只读取 `eligible_for_lead_adjudication`。
4. 协办资格只读取 `eligible_for_co_adjudication`。
5. E3、纯检索、区外主体和无效职责不得取得角色资格。
6. 压制链只改变候选资格和展示，不创建角色。
7. 不输出 `strength`、`passes_*_gate`、角色阈值或角色结论。

## 交付

严格输出 [ResponsibilityEvidenceLedger](references/contract.md)。

