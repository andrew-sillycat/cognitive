# DocumentRoleProjection/1.0

```json
{
  "document_id": "document:...",
  "lead_units": [
    {"unit_id": "unit:...", "work_item_ids": ["work-item:..."], "evidence_refs": []}
  ],
  "co_units": [],
  "suppressed_roles": [],
  "review_required": false,
  "artifact_revision": "...",
  "trace_ref": "trace:..."
}
```

该契约只接受已确认的 WorkItem 角色，不允许文档投影阶段创造新的角色结论。
