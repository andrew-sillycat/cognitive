# Orchestration API

> Context: Capability Orchestration
> Owns: orchestration definition (list/detail/export), draft lifecycle (import/edit/publish), run instances (run/halt/rewind/rerun)
> Code: `cognitive/orchestration_service.go`, `cognitive/orchestration_engine.go`, `cognitive/orchestration_executors.go`, `cognitive/orchestration_draft_store.go`, `cognitive/transport/handlers_orchestration.go`

## Principles

- 仿 Palantir AIP：capability/action = block（原子可执行单元），orchestration = block 的线性管道串接。
- **防幻觉是结构性保证**：block 按 `eval_kind`（deterministic/llm/validate）路由到不同 executor；deterministic/validate 引擎不给 LLM 通路；llm block 上下文隔离（只见上游 output + context_view）。
- **声明驱动**：编排定义事实源是 pack 的只读 `orchestrations.yaml`。编辑走草稿层（不动 pack），发布产 ChangeProposal（审批后写回，红线：不即时生效）。
- 运行实例复用 `schema.CapabilityRun`，`ContextSnapshot` 承载 pipeline 步进状态。

## 读：列表 / 统计 / 详情 / 导出

### GET /api/cognitive/orchestrations
编排列表。

```json
{
  "items": [
    {"id": "oa_drafting_pipeline", "name": "政务公文拟办流水线", "block_count": 7, "run_count": 0, "trigger": "work_event_received", "write_gate": "change_proposal"}
  ],
  "total": 1
}
```

### GET /api/cognitive/orchestrations/stats
顶部统计栏。

```json
{"orchestration_count": 1, "capability_count": 1, "run_count": 12, "success_count": 9}
```

### GET /api/cognitive/orchestrations/{id}
编排详情（blocks 含 eval_kind + I/O schema）。

```json
{
  "id": "oa_drafting_pipeline",
  "name": "政务公文拟办流水线",
  "trigger": "work_event_received",
  "write_gate": "change_proposal",
  "blocks": [
    {"step": 1, "block": "action_understand_document", "label": "S1 来文理解", "eval_kind": "llm", "in_schema": "IncomingDocument", "out_schema": "DocumentUnderstanding"}
  ]
}
```

### GET /api/cognitive/orchestrations/{id}/export
导出 YAML 文本（`Content-Type: application/x-yaml`）。pack 编排或草稿均可导出。

## 写：导入 / 改草稿 / 发布

### POST /api/cognitive/orchestrations/import
Body 为 YAML 文本。校验 block 闭合后存为草稿（**不入 pack**）。

```json
{"id": "draft-orch-001", "base_orchestration_id": "oa_drafting_pipeline", "status": "draft", "spec": {...}}
```

### PUT /api/cognitive/orchestrations/drafts/{id}
Body 为 `OrchestrationDef` JSON，改草稿 spec（重新校验 block 闭合）。

### POST /api/cognitive/orchestrations/drafts/{id}/publish
发布草稿 → **产 ChangeProposal**（审批后写回 pack）。

```json
{"approval_id": "approval-mem-001"}
```

## 运行实例：跑整条 / 中断 / 查询

### POST /api/cognitive/orchestrations/{id}/run
Body `{"input": {...}}`。逐 block 执行落库，返回运行实例（`ContextSnapshot.steps` 含每步 resolved_by + 产出）。

```json
{
  "id": "orch-run-001",
  "capability_id": "oa_drafting_pipeline",
  "status": "completed",
  "context_snapshot": {
    "steps": [
      {"step": 1, "block": "action_understand_document", "eval_kind": "llm", "resolved_by": "llm", "status": "done"}
    ]
  }
}
```

- `on_block_fail=halt` 时某步失败 → run `status=held`，保留已完成 step 产出（不让错误产出往下游传）。

### POST /api/cognitive/orchestrations/runs/{runId}/halt
中断运行 → `status=held`。

### GET /api/cognitive/orchestrations/runs/{runId}
运行实例详情（步进状态）。

## Error Semantics

| Status | Meaning |
|--------|---------|
| 200 | 成功 |
| 404 | orchestration / draft / run 不存在 |
| 500 | 执行/校验失败（含 import 解析失败、block 未声明） |
| 501 | orchestration service 未装配 |

## Implementation Status

- 列表/统计/详情/导出/导入/改草稿/发布/跑整条/中断/run查询 = `implemented`（Mem store）。
- rewind / rerun-step = `planned`（引擎 ExecuteStep 已备，service 方法待补）。
- BlockExecutor：deterministic（CSV 解析/字段映射通用框架 + 透传占位）、validate（非空校验）、llm（框架 chatClient）= `implemented`；futian 特有路由/时限规则、真实 schema 校验 = `planned`。
- 草稿/run MySQL 持久化 = `planned`（接口与 Mem 一致）。
- 发布 ChangeProposal 审批后写回 pack 文件 = `planned`（owning 流程接）。
