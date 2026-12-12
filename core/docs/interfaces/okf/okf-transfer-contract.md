# OKF Transfer Contract

> Base path: 传输对象契约，不绑定 HTTP path。
> 实现状态: planned

## 目标

定义 Dintal 内部“知识出门时穿的标准外衣”。一份 OKF 可以携带单条知识，也可以携带多条 claim。多条数据必须放进 batch envelope，冲突中心按 claim 粒度处理，batch 只提供来源、生产者、可见性和传递上下文。

OKF 不是最终知识存储格式，但 OKF 运行态必须入数据库。数据库保存的是传输账本和治理过程：batch 原文、claim 拆分、intake 结果、decision、rag-kms outbox、模板版本与 lineage。组织事实仍归知识中心/规则中心/经验中心/认知中心 registry。

## KnowledgeBatch

```yaml
okf_version: dintal-okf-0.1
kind: knowledge_batch
scope: personal
id: okf-batch:claw-local:2026-06-27:8fd2
producer:
  system: dintal-claw
  agent: cognitive-plugin
  user_id: keycloak-sub-or-local-user
  display_name: 老王
source:
  source_type: chat_note
  source_ref: local-note:2026Q2-sales-notes
  title: 二季度客户沟通笔记
created_at: "2026-06-27T10:20:00+08:00"
governance_state: personal_observed
claims: []
```

| Field | Required | Description |
| --- | --- | --- |
| `okf_version` | yes | Dintal 内部 OKF profile 版本。 |
| `kind` | yes | 固定为 `knowledge_batch`。 |
| `scope` | yes | `personal`、`team`、`organization`、`external`。 |
| `id` | yes | 批次 ID，只标识一次传递，不标识知识本身。 |
| `producer` | yes | 生产系统、Agent、用户身份。 |
| `source` | yes | 批次来源，可指向文档、聊天、RAG 检索结果、人工表单。 |
| `created_at` | yes | 批次生成时间，ISO 8601。 |
| `governance_state` | yes | 批次默认治理状态，claim 可覆盖。 |
| `claims` | yes | 知识 claim 数组，可为 1..N。 |

## Claim

```yaml
id: okf-claim:claw-local:local-note-2026Q2-sales-notes:3a91
kind: claim
scope: personal
subject: 张总
candidate_type: 客户偏好
target_schema: cognitive.customer.preference
confidence: 0.82
governance_state: personal_observed
freshness: 2026-Q2
text: 张总季末好说话。
slots:
  subject: 张总
  preference: 好谈
  condition: 季末
evidence:
  - citation_id: ev-1
    source_type: chat_note
    source_ref: local-note:2026Q2-sales-notes
    quote: 张总季末好说话。
    occurred_at: "2026-06-20"
lineage:
  extraction_method: schema_constrained_llm
  candidate_recall: embedding
  model: configured-provider-model
visibility:
  owner: keycloak-sub-or-local-user
  share_policy: review_only
```

| Field | Required | Description |
| --- | --- | --- |
| `id` | yes | 稳定 claim ID。推荐由 producer、source_ref、normalized text hash 派生。 |
| `kind` | yes | 固定为 `claim`。 |
| `scope` | yes | claim 所属范围，通常继承 batch。 |
| `subject` | yes | 被陈述对象，如客户、人、字段、实体、规则。 |
| `candidate_type` | no | 候选知识类型。可为 `unknown`，不能因为未知而拒收。 |
| `target_schema` | no | 如果已匹配到组织谱/本体 schema，填其稳定 ID。 |
| `confidence` | yes | 0..1，表示抽取/归类置信度，不代表治理通过。 |
| `governance_state` | yes | claim 当前治理状态。 |
| `freshness` | no | 适用时间，如 `2026-Q2`、日期、时间区间。 |
| `text` | yes | 原始可读陈述。 |
| `slots` | no | 按候选 schema 抽取的结构化槽位。 |
| `evidence` | yes | 证据数组，至少一条。 |
| `lineage` | no | 抽取方法、模型、召回器、转换链路。 |
| `visibility` | no | 权限与共享策略。 |

## 多条数据规则

- 一个 batch 可以包含多条 claim。
- 同一个 `subject` 可以出现多条 claim，例如“张总季末好说话”“张总不喜欢长 PPT”“张总审批看预算口径”。
- 同一个 claim 可以包含多条 evidence，用来表达多个来源支持同一判断。
- 冲突中心必须按 `claims[]` 拆成独立治理单元，不能把 batch 当成一条知识。
- batch 失败不应导致全部 claim 丢弃。可接收 claim 应进入 intake，坏 claim 进入 reject/repair 队列。

## 状态枚举

| Value | Description |
| --- | --- |
| `personal_observed` | 个人直接观察，还未组织治理。 |
| `personal_inferred` | 个人侧推断，证据弱于观察。 |
| `submitted_for_review` | 已提交给组织治理队列。 |
| `accepted_as_org_candidate` | 已成为组织候选 proposal。 |
| `merged` | 已并入已有组织知识或候选。 |
| `rejected` | 已拒绝，需保留原因。 |

## 兼容性

接收方必须保留未知字段；未知字段进入 `raw_payload` 或 lineage，不参与强校验。未知 `candidate_type` 应进入 `schema_gap` 或 `low_confidence`，不是硬错误。

## 数据库持久化要求

- 每个 `knowledge_batch` 必须持久化原始 payload，用于审计和重放。
- 每条 `claim` 必须单独持久化，拥有独立状态、分类、决策、证据、rag-kms 写入状态。
- `claim_id` 和 `batch_id` 必须唯一；重复提交应幂等返回已有 intake 结果。
- raw JSON/YAML payload 必须保留，结构化列用于查询和索引。
- OKF 模板版本必须进入 lineage，保证同一条 claim 可解释“按哪个模板构建”。
