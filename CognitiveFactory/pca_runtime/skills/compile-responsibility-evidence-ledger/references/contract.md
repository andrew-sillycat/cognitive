# ResponsibilityEvidenceLedger

输入为一个 WorkItem 的候选单位、职责证据和匹配事实。输出结构见父 Skill
[contract.md](../../route-futian-document/references/contract.md#responsibilityevidenceledger)。

不变式：

- 保留全部候选单位，不按资格删除。
- E1、E2 可进入对应角色的布尔资格判定；E3 仅召回。
- 同单位多职责不累加，按证据层级和稳定 ID 选代表路径。
- `eligible_for_lead_adjudication`、`eligible_for_co_adjudication` 是唯一角色资格字段。
- `suppressed_by` 非空时必须给出 `suppression_reason`。
- 不含 `strength`、`passes_*_gate` 或 `role` 字段。

