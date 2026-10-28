# RoutingSummary

```json
{
  "schema_version": "routing-summary-runtime/1.0",
  "case_id": "string",
  "summary_text": "拟办意见正文",
  "opinion": "按 WorkItem 和冻结责任确定性生成的拟办意见",
  "lead_units": [],
  "co_units": [],
  "work_item_assignments": [],
  "used_names": [],
  "pending_notes": [],
  "char_count": 0
}
```

约束：

- `lead_units` 与 `co_units` 必须与 `RoutingDecision` 完全一致，不得增删改。
- `summary_text` 字数不超过 `stage_context.summary_contract` 上限，`char_count` 须如实填写。
- `RoutingDecision` 含 `review` 或 `status != confirmed` 时 `pending_notes` 必须非空，
  且 `summary_text` 里要点出待复核事项。
- 事项表述用词必须能在主文找到对应；不得引入原文没有的判断或修饰。
- 不输出强度分、闸门参数或内部判别过程。
- `opinion` 只能使用 `work_item_assignments` 中冻结的主办、协办、任务和时限；
  不得新增单位。`used_names` 只列 runtime 组织元数据中实际写入 opinion 的完整姓名。

