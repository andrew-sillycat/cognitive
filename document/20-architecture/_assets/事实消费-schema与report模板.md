---
id: _assets/事实消费-schema与report模板
parent: 02-数据管道/事实消费
derived_from: 事实消费 §8.7
---

## 8.7 `ONTOLOGY_SCHEMA.md` 与 `KNOWLEDGE_REPORT.md`

### 8.7.1 `ONTOLOGY_SCHEMA.md`

`ONTOLOGY_SCHEMA.md` 是面向 Agent 的 OAG Schema Guide。它不是完整 API 文档，而是当前租户 / 行业模型的轻量查询说明，帮助 Agent 明确可用的 EntityType、RelationType、searchable/filterable 字段和示例查询参数。

建议结构：

```markdown
# Ontology Schema

## Entity Types
- Company
  - identity_fields: registration_no
  - display_field: company_name
  - searchable: company_name, aliases
  - filterable: industry_code, region
  - primary_props: company_name, registration_no, industry

## Relation Types
- supplier_of
  - from: Company
  - to: Company
  - derivation: explicit
- belongs_to
  - from: Employee
  - to: Department
  - derivation: property_ref(department_id)

## OAG Query Types
- object_lookup
- object_search
- relation_lookup
- neighborhood
- evidence_lookup
- review_query
- explain

## Query Hints
- 查公司：query_type="object_lookup", entity_types=["Company"], query.text="比亚迪"
- 查供应商关系：query_type="relation_lookup", relation_types=["supplier_of"]
- 查对象邻居：query_type="neighborhood", object_ids=["entity:company:byd"]
```

生成原则：

- 从 OntologyModel / QueryView / RelationView 确定性生成。
- 按租户、行业、model pack 和 ontology version 生成。
- 不包含真实业务数据，只包含 schema、字段和查询提示。
- Agent 读取它后即可构造 `business_graph_query` 参数。

### 8.7.2 `KNOWLEDGE_REPORT.md`

`KNOWLEDGE_REPORT.md` 是注入 Agent 上下文的业务知识摘要，不是全量数据导出。

建议结构：

```markdown
# Knowledge Report

## Domain Overview
当前租户/行业模型的主要 EntityType、RelationType、核心业务对象数量。

## Key Business Objects
高价值或高连接度对象，如核心客户、供应商、产品、合同、风险事件。

## Important Relations
最常见和最关键的关系类型，如 belongs_to、supplies、owns、depends_on。

## Recent Changes
最近新增、更新、冲突或审核通过的对象和关系。

## Open Review Items
低置信、冲突、高风险的候选实体和关系摘要。

## Evidence Coverage
哪些对象/关系证据充分，哪些缺证据或来源不可靠。

## Query Hints
Agent 查询时可以优先使用的 entity_types、relation_types、字段名和示例问题。
```

生成原则：

- Phase 1 使用确定性模板生成，不默认调用 LLM。
- 默认只包含 `verified / allowed` 事实。
- Review / Admin 模式可以附带 `unverified / conflicted` 摘要。
- 只放摘要，不放全量数据。
- 每条关键结论应能追溯到 provenance。
- 报告应按租户、行业和时间窗口生成。
- 生成触发为手动或定时任务；不在每次查询时实时生成。
- 报告需要设置大小上限，超出时按排序规则截断并标注 omitted count。

排序规则：

| 区块 | Phase 1 排序依据 |
|---|---|
| Key Business Objects | 关系连接度、最近更新时间、entity_type 优先级。 |
| Important Relations | relation_type 优先级、关系数量、最近更新时间。 |
| Recent Changes | `updated_at` 倒序。 |
| Open Review Items | `conflicted` 优先于 `unverified`，再按 confidence 接近阈值程度排序。 |
| Evidence Coverage | 证据数量、source_trust_score 和缺证据比例。 |

`summary` 字段不由报告生成器临时创造。Phase 1 若 Entity / RelationInstance 没有可用摘要，则报告只输出名称、类型、计数、关系和证据覆盖；LLM 摘要生成属于后续增强。
