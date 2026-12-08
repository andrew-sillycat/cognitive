# rag-kms Knowledge Write Adapter

> Base path: claw 内部适配器；远端 KMS/RAG 写接口待联调固化。
> 实现状态: planned

## 目标

`rag-kms` 要接入 OKF 流程，作为企业知识库写入目标。它不替代认知中心 registry，也不绕过冲突中心治理；它负责把已允许写入的 OKF claim 转成企业知识库可检索的文档，上传到指定 KB，并触发解析/索引。

当前 claw 代码中的 `rag-kms` 已具备：

- KMS 可见知识库列表读取。
- RAG `retrieval_v2` 检索。
- `rag_search` 工具注册。

缺口是写链路：缺少 `Create/Upload/Run/Upsert` 一类接口封装，以及 OKF claim 到知识库文档的转换和幂等记录。

## 位置

```mermaid
flowchart LR
  A["个人知识/Agent 观察"] --> B["OKF knowledge_batch"]
  B --> C["冲突中心 intake"]
  C --> D["proposal / merge / schema_gap"]
  D --> E["治理通过或允许个人写入"]
  E --> F["rag-kms KnowledgeWriteSink"]
  F --> G["KMS/RAG 知识库文档"]
  G --> H["rag_search / RAG 检索"]
```

## 写入原则

- 默认不直接写。`personal_observed` 只能进入 review/outbox；只有 `accepted_as_org_candidate`、`merged` 或显式允许的个人 KB 写入策略才能进入 rag-kms。
- 写入粒度是 claim，不是 batch。一个 batch 内多条 claim 要拆成多份文档写入，便于幂等、更新、删除和检索引用。
- batch 可以额外写一份 manifest 文档，但 manifest 不承载主要知识。
- rag-kms 文档是检索视图，不是事实源。事实源仍是 OKF lineage、冲突中心 proposal、组织认知中心。
- 上传文档必须带 OKF 元数据，至少包含 `claim_id`、`batch_id`、`governance_state`、`subject`、`candidate_type`、`source_ref`。

## KnowledgeWriteSink

建议 claw/cognitive plugin 内部抽象：

```go
type KnowledgeWriteSink interface {
    WriteClaim(ctx context.Context, req WriteClaimRequest) (WriteClaimResult, error)
}
```

```yaml
target:
  sink: rag-kms
  kb_id: kb-sales-playbook
  mode: upsert
  visibility: organization
batch_id: okf-batch:claw-local:2026-06-27:sales-note-002
claim:
  id: okf-claim:claw-local:sales-2026-q2:zhang-season-end
  subject: 张总
  candidate_type: 客户偏好
  governance_state: accepted_as_org_candidate
  text: 张总季末好说话。
```

## Claim 到文档的转换

每条 claim 转成一份 Markdown 文档，frontmatter 保存机器可读元数据，正文保存人和 RAG 都容易消费的内容。

```markdown
---
okf_version: dintal-okf-0.1
document_type: okf_claim
batch_id: okf-batch:claw-local:2026-06-27:sales-note-002
claim_id: okf-claim:claw-local:sales-2026-q2:zhang-season-end
subject: 张总
candidate_type: 客户偏好
target_schema: cognitive.customer.preference
confidence: 0.82
governance_state: accepted_as_org_candidate
freshness: 2026-Q2
source_ref: local-note:sales-2026-q2
---

# 张总 - 客户偏好

## Claim

张总季末好说话。

## Slots

- subject: 张总
- preference: 好谈
- condition: 季末

## Evidence

- 张总季末好说话。
```

## 幂等规则

| Key | Description |
| --- | --- |
| `external_id` | 固定为 `okf:<claim_id>`。 |
| `document_name` | 建议为 `<subject>-<candidate_type>-<short_hash>.md`。 |
| `content_hash` | 由 normalized markdown 内容计算。 |
| `target_kb_id` | 目标知识库 ID。 |

写入前先查本地 outbox/mapping：

- 同 `claim_id + kb_id + content_hash` 已成功：直接返回已有 `doc_id`。
- 同 `claim_id + kb_id` 但 hash 变化：执行 update/upsert。
- 无记录：执行 create/upload/run。
- 远端不支持 upsert 时：以本地 mapping 决定 create 或 update；update 失败再进入人工修复队列。

## Outbox

本地需要一张写入 outbox/mapping，避免网络失败造成重复写。

```yaml
id: outbox-20260627-0001
sink: rag-kms
kb_id: kb-sales-playbook
claim_id: okf-claim:claw-local:sales-2026-q2:zhang-season-end
batch_id: okf-batch:claw-local:2026-06-27:sales-note-002
external_id: okf:okf-claim:claw-local:sales-2026-q2:zhang-season-end
content_hash: sha256:...
remote_doc_id: doc-xxx
status: indexed
attempts: 1
last_error: ""
created_at: "2026-06-27T10:40:00+08:00"
updated_at: "2026-06-27T10:41:00+08:00"
```

状态枚举：

| Value | Description |
| --- | --- |
| `pending` | 待写入。 |
| `uploading` | 正在上传。 |
| `uploaded` | 远端已接收文档。 |
| `indexing` | 已触发解析/索引。 |
| `indexed` | 可检索。 |
| `failed_retryable` | 可重试失败。 |
| `failed_terminal` | 不可重试失败，需人工处理。 |

## 远端接口适配

具体 KMS/RAG 写端点以联调为准，adapter 内部至少需要表达四类能力：

| Capability | Purpose |
| --- | --- |
| `ListWritableKnowledgeBases` | 获取当前用户可写 KB，不等同于可读 KB。 |
| `UploadDocument` | 上传 OKF claim markdown。 |
| `UpdateDocument` | 根据 `remote_doc_id` 或 `external_id` 更新文档。 |
| `RunIndexing` | 触发文档解析、切片、向量化或图谱索引。 |

如果远端只提供“上传新文档”，则 adapter 必须通过本地 outbox 防重复，并把更新语义降级为“新版本文档 + 旧文档标记待清理”。

## 权限

- 读取 KB 列表仍走 Keycloak token。
- 写入必须区分 `readable_kb` 与 `writable_kb`。
- Agent 自动写入默认需要工具审批或治理状态允许。
- `cognitive:write` 只能提交写入请求；`cognitive:admin` 才能配置默认目标 KB、失败重放和批量迁移。

## 错误处理

| Error | Handling |
| --- | --- |
| 未登录/401 | 返回 `ErrNotLoggedIn`，不入队或保持 pending。 |
| 无写权限/403 | `failed_terminal`，提示换 KB 或申请权限。 |
| KB 不存在/404 | `failed_terminal`。 |
| 限流/429 | `failed_retryable`，指数退避。 |
| 5xx/网络错误 | `failed_retryable`。 |
| 文档解析失败 | `failed_terminal` 或 `failed_retryable`，取决于远端错误码。 |

## 与冲突中心的关系

冲突中心输出 decision 后，只有以下结果可以进入 rag-kms write outbox：

| Decision | Write behavior |
| --- | --- |
| `accept_as_proposal` | 可写入 proposal KB，标注为候选知识。 |
| `merge_into_existing` | 可更新已有知识文档的 evidence/notes。 |
| `request_more_evidence` | 不写正式 KB，可写入个人暂存 KB。 |
| `open_schema_gap` | 不写正式 KB，可写入 schema-gap KB 供治理检索。 |
| `reject` | 不写。 |

## 配置建议

扩展 `knowledge_sources.json` 中 rag-kms 配置：

```json
{
  "enabled": true,
  "sync_metadata": true,
  "tool_enabled": true,
  "write_enabled": true,
  "default_write_kb_id": "kb-sales-playbook",
  "proposal_kb_id": "kb-cognitive-proposals",
  "schema_gap_kb_id": "kb-cognitive-schema-gaps",
  "write_requires_approval": true,
  "kms_endpoint": "https://...",
  "rag_endpoint": "https://..."
}
```

`write_enabled` 默认必须为 `false`。没有 `default_write_kb_id` 时，写入工具只能接收显式传入 `kb_id` 的请求。
