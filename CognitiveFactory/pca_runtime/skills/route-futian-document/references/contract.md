# KnowledgeSlice / StrengthLedger / RoutingResult 契约

## KnowledgeSlice

父 Skill 必须先生成知识切片，再调用任何模型 Skill：

```json
{
  "schema_version": "knowledge-slice-runtime/1.0",
  "knowledge_fingerprint": "sha256",
  "ontology_contract": {
    "contract_id": "runtime-contract:extraction",
    "ontology_fingerprint": "sha256",
    "schema_fingerprint": "sha256",
    "contract_fingerprint": "sha256"
  },
  "knowledge_revisions": {
    "权威原文库": "2026-08-05.2",
    "概念层": "2026-08-05.1",
    "职责证据字典": "2026-08-05.2",
    "判别规则": "2026-08-05.2"
  },
  "concept_activation": {},
  "extraction_contract": {},
  "unit_normalizer": {},
  "discrimination_rules": {},
  "work_item_spaces": [],
  "knowledge_sources": ["pca_runtime/data/knowledge/xxx.json", "pca_runtime/data/ontology/xxx.json", "pca_runtime/data/schema/xxx.json"]
}
```

报文继续使用 `ontology_contract` 作为兼容字段名，避免破坏既有调用方；运行时
内部 API 使用 `runtime_contract`。该回执同时绑定 TBox 本体指纹与 L2 Schema
指纹，不得把字段名误解为“本体直接给出业务答案”。

约束：

- `knowledge_sources` 只能指向 `pca_runtime/data/knowledge/`、`pca_runtime/data/ontology/` 或 `pca_runtime/data/schema/`，不得指向评测集、gold 或历史版本聚合缓存。
- 抽取、归一、召回、主办、协办和校验阶段必须携带各自的运行契约回执；同一次运行的 `ontology_fingerprint`、`schema_fingerprint` 和 `contract_fingerprint` 必须一致。
- `unit_normalizer` 是 L1 ABox 组织实体、词面和组织关系的投影；单位归一只能走已发布组织知识。
- `discrimination_rules` 是 L3 策略的投影，必须包含资格门、强度排序与占位符压制链。
- 抽取阶段只使用 `extraction_contract`；抽取完成后必须按 WorkItem 重新编译
  `work_item_spaces`，再进入判别打分与裁决。
- 知识切片不包含 Gold、历史拟办答案或案例最终角色。
- 子 Skill 不得绕过切片直接加载整库。

## ResponsibilityEvidenceLedger

L4 运行层判别阶段的确定性产出。**保留全部候选，不做删除**：

```json
{
  "schema_version": "responsibility-evidence-ledger/2.0",
  "work_item_id": "string",
  "rules_revision": "2026-08-05.2",
  "rows": [
    {
      "unit": "规范单位简称",
      "evidence_grade": "E1|E2|E3",
      "evidence_grade_basis": "当前文明确责任|当前职责闭合|仅召回",
      "是否有效": true,
      "responsibility_relation": "string",
      "responsibility_ids": [],
      "matched_conditions": [],
      "unmatched_conditions": [],
      "role_eligibility": ["主办", "协办"],
      "eligible_for_lead_adjudication": true,
      "eligible_for_co_adjudication": false,
      "suppressed_by": "string|null",
      "suppression_reason": "string|null",
      "forced_review": false,
      "external_org": false
    }
  ],
  "gate_snapshot": {
    "lead": {"mode": "boolean_v1", "资格依据": "当前主办责任布尔闭合"},
    "co": {"mode": "boolean_v1", "资格依据": "当前独立贡献布尔闭合"}
  }
}
```

约束：

- 不计算或传输角色分数，不设置主办、协办数值阈值。
- 同一单位多条职责命中时按证据等级、当前责任闭合、权责证明和稳定 ID
  选择代表路径，不累加职责条数。
- 主办、协办是否进入模型裁决分别由
  `eligible_for_lead_adjudication`、`eligible_for_co_adjudication` 表示。
- 未过资格候选必须保留并标注相应字段为 `false`，不得从台账删除。
- `suppressed_by` 非空时说明该占位符被更高 `specificity_rank` 的集合或具体单位压制。
- 静态职责投影不包含治理状态；运行时只接受 `是否有效=true` 的记录。候选是否可以进入
  角色裁决由当前 WorkItem 证据、`eligible_for_*_adjudication` 和本次派生的
  `evidence_grade` 决定，不能从静态知识状态推断角色。
- `external_org` 为 `true` 的行不得产出角色，只保留召回痕迹。
- 本阶段不产出 `role` 字段——角色由裁决 Skill 决定。

## RoutingResult

```json
{
  "schema_version": "routing-result-runtime/1.0",
  "case_id": "string",
  "status": "confirmed|pending|blocked",
  "lead_units": [],
  "co_units": [],
  "decisions": [],
  "responsibility_ledgers": [],
  "lead_responsibility_ledgers": [],
  "co_responsibility_ledgers": [],
  "unresolved": [],
  "knowledge_versions": {},
  "stage_hashes": {},
  "can_auto_submit": false
}
```

约束：

- `can_auto_submit` 固定 `false`。
- `decisions[]` 结构见 `adjudicate-routing-responsibility/references/contract.md`。
- `lead_responsibility_ledgers` 和 `co_responsibility_ledgers` 分别保留两条推理分支的完整台账。
- `responsibility_ledgers` 是两套台账的审计联合视图，不得作为生产召回输入。
- 任一纳入单位的当前责任证据必须能在对应台账里找到同名行。
- 纳入无资格候选进入复核建议时，`decisions[].reasoning_steps` 必须给出依据。
- 候选集含 `candidate` 状态职责时 `status` 不得为 `confirmed`。

