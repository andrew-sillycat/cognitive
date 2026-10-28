# CurrentResponsibilityQualification/1.0

```json
{
  "work_item_id": "work-item:...",
  "candidate_unit_id": "unit:...",
  "status": "qualified | ambiguous | evidence_missing",
  "current_action": "原文动作",
  "object_ref": "object:...",
  "procedure_stage": "procedure:...",
  "evidence_refs": [
    {"source_id": "...", "locator": "...", "quote": "..."}
  ],
  "knowledge_revision": "..."
}
```

资格结果只允许进入责任证据台账和后续角色裁决，不得直接改变 `lead_units` 或 `co_units`。
