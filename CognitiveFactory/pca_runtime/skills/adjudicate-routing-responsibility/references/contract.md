# RoutingDecision / RoleClaim

```json
{
  "schema_version": "routing-decision-runtime/1.0",
  "case_id": "string",
  "status": "confirmed|pending|blocked",
  "lead_units": [],
  "co_units": [],
  "lead_confirmation": {
    "status": "confirmed|pending",
    "lead_units": [],
    "decisions": [],
    "unresolved": []
  },
  "co_confirmation": {
    "status": "confirmed|pending",
    "co_units": [],
    "decisions": [],
    "unresolved": []
  },
  "decisions": [
    {
      "unit": "规范单位简称",
      "role": "lead|co|excluded|review",
      "work_item_id": "string",
      "event_ids": [],
      "gate_deviation": "string|null",
      "current_responsibility_claim": {
        "basis": "OWNS_CURRENT_CORE_ACTION|OWNS_CURRENT_CORE_DELIVERABLE|FORMALLY_AGGREGATES_OR_SUBMITS|EXPLICIT_CURRENT_LEAD|EXTERNAL_CURRENT_LEAD|EXTERNAL_CURRENT_CO",
        "action": "当前 WorkItem 动作",
        "object": "当前 WorkItem 对象",
        "deliverable": "当前 WorkItem 交付物|null",
        "duty": "当前责任说明",
        "jurisdiction_match": true
      },
      "evidence_refs": [],
      "responsibility_ids": [],
      "responsibility_sources": [],
      "matched_concept_ids": [],
      "reasoning_steps": [],
      "exclusion_reason": "string"
    }
  ],
  "unresolved": [],
  "can_auto_submit": false
}
```

约束：

- 每个最终单位必须有同角色、当前事件和证据对应的 `decisions[]`。
- `lead_confirmation` 是事项级（文档级）主办集合确认，汇总全部 WorkItem 的主办证据，可以包含一个或多个主办。
- `co_confirmation` 只能在 `lead_confirmation.status=confirmed` 后启动；一次输入全部 WorkItem、全部协办台账和已确认主办。协办 Claim 必须绑定自己的 `work_item_id` 及其动作或交付物证据，禁止跨项借用。
- `decisions[]` 是两个确认阶段纳入或复核的 RoleClaim 并集；阶段内的 `excluded` 留在对应 confirmation 块中供审计。运行时仅验证引用的 WorkItem、证据、职责与角色资格是否真实存在。
- 只有单位越界、非法角色、候选无资格、候选知识未审批、区外机构越权、职责或证据引用不存在等硬契约失败，RoleClaim 才转为 `review`；运行时不得自行补充新单位。
- `unit` 必须已归一到 L2 `单位归一表` 的简称。
- `responsibility_ids` 必须来自当前 WorkItem 召回的职责，且 `responsibility_sources`
  必须回连 L1 锚点。
- `matched_concept_ids` 必须来自 L2 概念层，且在台账 `matched_conditions` 里有对应。
- 主办候选必须有 `eligible_for_lead_adjudication=true`；每个 `lead` 必须提交
  `current_responsibility_claim`，其动作、对象和非空交付物必须回到同一 WorkItem。
- `current_responsibility_claim` 的缺项、同义表达差异、WorkItem 词面绑定差异或内部召回路径差异只生成审计 warning；Python 不得据此把模型主办降级或改写为其他角色。
- 主办的静态职责关系不得通过 `gate_deviation` 升级或否决主办。
- 协办纳入 `eligible_for_co_adjudication=false` 的候选进入复核建议时，
  `gate_deviation` 必须非空并说明新增的当前独立贡献依据。
- 静态职责投影不包含治理状态；运行时只接受 `是否有效=true` 的记录。候选是否可以进入
  角色裁决由当前 WorkItem 证据、`eligible_for_*_adjudication` 和本次派生的
  `evidence_grade` 决定，不能从静态知识状态推断角色。
- `external_org` 为 `true` 的单位只能是 `excluded`，且 `exclusion_reason` 须标注归口单位。
- 每个「候选单位 + WorkItem」最多一条终态 `decisions[]`；同一单位可在不同 WorkItem
  分别输出 `lead` 与 `co`，但同一 WorkItem 内不得角色冲突。
- 同一复合 WorkItem 存在两个以上彼此不可替代的核心动作或共同核心交付物时，可输出多个
  `lead`；每个主办必须分别绑定当前事件与职责证据，不得仅因主题相关而并列。
- 主办确认前，协办阶段不得调用；主办 E1 点名主体未被显式判为纳入、排除或复核时，主办阶段必须为 `pending`，不得由 Runtime 自动补成角色。
- 纳入单位的证据、职责数组各最多保留两个最高证据层级锚点；排除单位可省略这些数组，只留排除原因。
- `reasoning_steps` 最多两条，每条不超过 60 字，只记录可审计业务依据。
- Runtime 将 `lead` claim 的 `work_item_id`、单位和职责 ID 编译为逐 WorkItem
  主办事项映射传给协办阶段；模型不得额外预测协办单位。
- 业务准确率按事项级主办集合和协办集合同时完全一致计算；协办另按 `work_item_id + unit + evidence_refs` 检查责任绑定。
