# FileSelection

```json
{
  "schema_version": "file-selection-runtime/1.0",
  "case_id": "string",
  "primary_document": {"file_id": "string", "reason": "string"},
  "files": [
    {
      "file_id": "string",
      "decision": "included|excluded|blocked",
      "artifact_type": "string|null",
      "reason": "string"
    }
  ],
  "blocked_reason": "string|null"
}
```

约束：

- `files` 必须覆盖来文包内全部文件，数量一致，不得遗漏或抽样。
- `primary_document` 为空时 `blocked_reason` 必须非空。
- `artifact_type` 必须来自 `stage_context.artifact_catalog`。
- `reason` 不超过 60 字，只说取舍依据。
- 本契约不含单位、角色或责任字段。出现即违约。

