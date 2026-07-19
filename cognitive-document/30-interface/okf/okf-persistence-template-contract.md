# OKF Persistence and Template Retrieval

> Base path: `/api/cognitive/conflict-center/...`
> 实现状态: planned

## 目标

OKF 是传递协议，不是最终知识存储格式；但冲突中心需要数据库保存 OKF 的运行态账本。同时，OKF 构建所需模板不应硬编码在提示词里，模板应作为知识文档进入 rag-kms，由构建器按场景召回。

一句话：**OKF payload 入 DB 做追溯与治理，OKF 模板入 rag 做构建约束。**

## 入库边界

入库的是 OKF 运行态，不是把 OKF 当组织事实库。

| 数据 | 是否入 DB | 目的 |
| --- | --- | --- |
| `knowledge_batch` raw payload | yes | 审计、重放、幂等 |
| `claims[]` 结构化行 | yes | 队列、查询、裁决 |
| `evidence[]` | yes | 证据追溯、引用展示 |
| intake classification | yes | 冲突治理 |
| decision/proposal mapping | yes | 上升路径追踪 |
| rag-kms outbox | yes | 写入幂等、重试 |
| OKF template metadata | yes | 构建版本追溯 |
| 组织事实 | no | 写入知识/规则/经验中心自己的 registry |

## 建议表模型

### `okf_batches`

| Column | Description |
| --- | --- |
| `id` | batch ID，唯一。 |
| `okf_version` | OKF profile version。 |
| `scope` | personal/team/organization/external。 |
| `producer_system` | 生产系统。 |
| `producer_agent` | 生产 Agent。 |
| `producer_user_id` | 用户 ID。 |
| `source_type` | 来源类型。 |
| `source_ref` | 来源引用。 |
| `governance_state` | batch 默认状态。 |
| `raw_payload` | 原始 JSON/YAML。 |
| `created_at` | 创建时间。 |

### `okf_claims`

| Column | Description |
| --- | --- |
| `id` | claim ID，唯一。 |
| `batch_id` | 所属 batch。 |
| `subject` | 陈述对象。 |
| `candidate_type` | 候选类型，可 unknown。 |
| `target_schema` | 匹配 schema。 |
| `confidence` | 抽取置信度。 |
| `governance_state` | 当前治理状态。 |
| `freshness` | 适用时间。 |
| `text` | 原始陈述。 |
| `slots_json` | 槽位 JSON。 |
| `lineage_json` | lineage JSON。 |
| `template_id` | 使用的模板 ID。 |
| `template_version` | 使用的模板版本。 |
| `created_at` | 创建时间。 |
| `updated_at` | 更新时间。 |

### `okf_evidence`

| Column | Description |
| --- | --- |
| `id` | evidence ID。 |
| `claim_id` | 所属 claim。 |
| `citation_id` | OKF citation ID。 |
| `source_type` | 来源类型。 |
| `source_ref` | 来源引用。 |
| `quote` | 摘录。 |
| `occurred_at` | 发生时间。 |
| `locator_json` | 页码、段落、URL、chunk 等定位。 |

### `okf_intake_items`

| Column | Description |
| --- | --- |
| `id` | intake ID。 |
| `claim_id` | claim ID。 |
| `classification` | duplicate/complement/value_conflict/schema_gap/low_confidence/out_of_scope。 |
| `decision` | accept_as_proposal/merge_into_existing/request_more_evidence/open_schema_gap/reject。 |
| `matched_schema` | 匹配 schema。 |
| `matched_existing_json` | 命中的已有知识/claim。 |
| `proposal_id` | 生成的 proposal。 |
| `reason_json` | 裁决原因。 |

### `okf_ragkms_outbox`

| Column | Description |
| --- | --- |
| `id` | outbox ID。 |
| `claim_id` | claim ID。 |
| `kb_id` | 目标 KB。 |
| `external_id` | `okf:<claim_id>`。 |
| `content_hash` | 上传内容 hash。 |
| `remote_doc_id` | rag-kms 文档 ID。 |
| `status` | pending/uploading/uploaded/indexing/indexed/failed_retryable/failed_terminal。 |
| `attempts` | 尝试次数。 |
| `last_error` | 最近错误。 |

## OKF 模板用 rag-kms

OKF 模板不是代码里的固定 prompt，而是可治理知识。模板进入 rag-kms 的专用 KB，例如：

```json
{
  "kb_id": "kb-okf-templates",
  "name": "OKF 模板库",
  "purpose": "为 OKF 构建器提供 schema 约束、示例、字段解释和反例"
}
```

模板文档建议按类型拆分：

```text
okf-template/customer-preference.md
okf-template/sales-playbook.md
okf-template/rule-candidate.md
okf-template/schema-gap.md
```

模板文档结构：

```markdown
---
template_id: okf-template.customer-preference
template_version: 1.0.0
candidate_type: 客户偏好
target_schema: cognitive.customer.preference
required_slots:
  - subject
  - preference
  - condition
negative_rules:
  - 不要把个人隐私直接上升为组织知识
  - 不要自创 candidate_type
---

# 客户偏好 OKF 模板

## 适用场景

客户在特定条件下表现出的沟通、材料、时机或决策偏好。

## 输出形状

必须输出 `knowledge_batch.claims[]`，每条 claim 单独表达一个判断。

## 正例

原话：张总季末好说话。
candidate_type：客户偏好
slots：subject=张总, preference=好谈, condition=季末

## 反例

不要输出新的类型名“沟通时机”。
```

## 构建流程

```mermaid
flowchart TD
  A["原始个人观察/任务留痕"] --> B["候选 schema 召回"]
  B --> C["rag-kms 检索 OKF 模板"]
  C --> D["LLM structured output 构建 OKF"]
  D --> E["schema 校验"]
  E --> F["okf_batches / okf_claims 入库"]
  F --> G["冲突中心 intake"]
```

## TemplateRetriever

建议内部抽象：

```go
type OKFTemplateRetriever interface {
    RetrieveTemplates(ctx context.Context, req TemplateQuery) ([]OKFTemplate, error)
}
```

`TemplateQuery`：

```yaml
candidate_types:
  - 客户偏好
  - 拜访打法
domain: sales
source_type: chat_note
question: 张总季末好说话。
top_k: 3
```

返回模板必须写入 claim lineage：

```yaml
lineage:
  template_id: okf-template.customer-preference
  template_version: 1.0.0
  template_kb_id: kb-okf-templates
  template_doc_id: doc-okf-customer-preference
  template_chunk_id: chunk-001
```

## 失败策略

- 模板召回为空：允许使用内置最小模板，但 claim 标记 `template_fallback: true`。
- 模板版本变化：新 claim 使用新版本；旧 claim 不重写，只保留 lineage。
- 模板冲突：进入 `schema_gap` 或模板治理队列，不直接入组织知识。
- rag-kms 不可用：OKF 构建降级为本地模板；写入 `lineage.template_source=local_fallback`。
