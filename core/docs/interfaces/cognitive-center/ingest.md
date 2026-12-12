# Ingest API（知识入图 T-023）

> Context: Knowledge Ingestion
> Owns: OBS inbox 文件、入图任务(IngestTask)、S0-S5 流水线、三态映射、批次
> Code: `cognitive/ingest_service.go`, `cognitive/ingest_store.go`, `cognitive/transport/handlers_ingest.go`

## Principles

- **元模型即入图之法**：内容只能映射到 active 本体已声明的对象/属性/关系；范围外或无匹配类型进候审区（不写）；不自动建类型、不裸写；每条事实回链来源(source_path + line_range)。
- 入图任务 = 编排 run 的领域应用：S1/S2/S4 deterministic、S3 llm、S5 写闸。
- 本体对象/关系列表（S0 目标范围）**复用** `GET /api/cognitive/ontology/entity-types`，本 API 不另设 model-pack/{id}/types。

## GET /api/ingest/inbox-files
OBS inbox 只读文件列表。

```json
{"inbox_files":[{"name":"局务会纪要.pdf","path":"obs://.../局务会纪要.pdf","type":"pdf","size":12048,"mtime":"2026-06-23T...","readable":true}],"total":1}
```

## POST /api/ingest/propose-models
建模路径：源结构→候选对象模型。**Phase 1 LLM 未就绪 → 降级**(degraded=true，建模路径灰置，简单路径不受影响)。

请求 `{"source_path":"obs://.../x.csv"}`，响应：
```json
{"candidate_models":[],"degraded":true,"reason":"LLM 源结构→对象模型能力 Phase 1 未就绪"}
```

## POST /api/ingest/tasks
创建入图任务（**异步**：返回 task 后前端轮询 GetTask 步进；S3 含 LLM 慢）。

请求：
```json
{"name":"局务会纪要","source_path":"obs://.../x.txt","mode":"simple","target_types":["Task","Department"],"target_relations":[],"owner":"FDE"}
```
- `mode`: `simple`（往既有对象映射）/ `modeling`（adopted_candidates 产 ChangeProposal）。
- 响应：IngestTask（含 id/status/current_step/steps）。

## GET /api/ingest/tasks
任务列表。`{"tasks":[IngestTask...],"total":N}`。

## GET /api/ingest/tasks/{id}
任务详情 + S0-S5 步进。

```json
{
  "id":"ingest-001","name":"...","source_path":"...","mode":"simple",
  "status":"awaiting_commit","current_step":"S5","progress":90,
  "steps":[{"step":"S1","label":"解析","state":"done"},{"step":"S3","label":"实体/关系识别","state":"done","confidence":0.6}],
  "ingested":{"entities":0,"edges":0}
}
```

## GET /api/ingest/tasks/{id}/recognition
S3 识别结果。`{"entities":[{"name","mapped_type","excerpt","confidence","source","triage"}]}`，triage ∈ hit/review/conflict，source 为 provenance 回链(path:Lnn)。

## GET /api/ingest/tasks/{id}/mapping-preview
S4 三态映射。
```json
{"hits":[...],"review":[...],"conflicts":[...]}
```

## POST /api/ingest/tasks/{id}/commit
S5 确认入图。请求 `{"confirmed_hits":["..."],"merge_conflicts":[...]}`，**只写 confirmed 且 triage=hit 的**（候审/未确认不写）。响应 `{"batch_id":"...","ingested":{"entities":N,"edges":M}}`。

## POST /api/ingest/tasks/{id}/rerun
从指定步重跑。`{"from_step":"S1"}`。

## POST /api/ingest/batches/{batch_id}/rollback
批次回滚。`{"batch_id":"...","rolled_back":true}`。

## 枚举（Web 据此渲染卡片状态徽标）

- IngestTask.status: `parsing` / `extracting` / `recognizing` / `mapping_preview` / `awaiting_commit` / `completed` / `failed`
- triage: `hit`（命中可入图）/ `review`（候审不写待复核）/ `conflict`（疑似重复待人工）
- steps[].state: `pending` / `running` / `done` / `failed`

## Error Semantics

| Status | Meaning |
|--------|---------|
| 200 | 成功 |
| 400 | 请求体非法 |
| 404 | task/不存在 |
| 500 | 执行失败（源文件不可读 → 任务 status=failed + fail_reason，非 HTTP 500） |
| 501 | ingest service 未装配 |

## Implementation Status

- inbox-files / tasks(create simple 异步跑 S1-S5) / task 详情步进 / recognition / mapping-preview(三态) / commit(只写确认 hit + batch + provenance source) / rerun = `implemented`（Mem store）。
- propose-models = `implemented` 但**降级**（LLM 源结构→模型能力未就绪）。
- S3 识别 = 确定性占位（按行 + active 类型名匹配）；真实 NER+LLM 经 dsl2skill 待接。
- S5 真实写 registry/graph、batch rollback 真实反写 = `planned`（依赖 OAG 批量写/删除）。
- OCR、真实 OBS adapter、task MySQL 持久化 = `planned`。
