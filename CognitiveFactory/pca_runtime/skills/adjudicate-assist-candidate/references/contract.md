# AssistCandidateEnvelope

```json
{
  "schema_version": "assist-candidate-runtime/1.0",
  "work_item_id": "string",
  "unit": "规范单位简称",
  "verdict": "independent_obligation|no_independent_obligation|review",
  "action_layer": "核心动作|独立子动作|必要输入|正式审核|属地实施|null",
  "responsibility_ids": [],
  "evidence_refs": [],
  "reason": "string"
}
```

约束：

- 一个信封只对应一个 `unit` 与一个 `work_item_id`。
- `verdict` 默认 `review`；证据不足不得给 `independent_obligation`。
- `verdict` 为 `independent_obligation` 时 `action_layer` 必须非空。
- `evidence_refs` 只能引用该单位自己的证据，不得引用其他候选。
- `reason` 不超过 60 字。
- 本契约不含 `role`、`lead_units`、`co_units`。出现即违约。

