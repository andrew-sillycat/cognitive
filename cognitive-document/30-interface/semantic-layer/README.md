# Semantic Layer Interface Contracts

> Module: Dintal Semantic Layer
> Server: `dintal-harvest/cmd/cognitive-server`
> Base URL: `http://<host>:9902`
> Base path: `/api/cognitive/` (runtime compatibility path)
> Status: canonical DDD-governed interface contracts
> Last updated: 2026-06-13

Semantic Layer 是 Dintal 的本体语义层：它把本体模型、实例事实、数据供给、语言意图、解释知识和规则推理统一成可消费的语义接口。

接口不按页面拆分，按领域上下文、聚合根、应用服务和查询投影拆分。`cognitive-center` 只保留产品/页面历史接口语义，不作为后端模块边界。

## Context Index

| 文件 | 上下文 | 职责 | 代码对应 |
|------|--------|------|----------|
| `00-context-map.md` | Context Map | 上下文地图、依赖方向、命名规范、legacy 策略 | `cmd/cognitive-server`, `cognitive/transport` |
| `ontology-model.md` | Ontology Model | EntityType / Property / Relation / Rule / Semantic 定义 | `cognitive/meta_model.go`, `cognitive/entity_workbench_types.go`, `dintal-ontology/schema` |
| `entity-registry.md` | Entity Registry | 实例、实例关系、质量状态、计数、证据引用 | `cognitive/instance.go`, `cognitive/instance_graph.go`, `cognitive/graph_traverse.go`, `ontology/oag` |
| `source-binding.md` | Source Binding | 数据源、对象/字段映射、identity map、覆盖率、同步状态 | `cognitive/mapping.go`, `cognitive/source_supply.go`, `cognitive/data_source.go`, `cognitive/data_supply.go` |
| `intent-mapping.md` | Intent Mapping | 同义词、模板、索引状态、测试、重编译 | `intent/*`, future `cognitive/intent_*` service |
| `knowledge-context.md` | Knowledge Context | 术语解释、制度/文档检索、KM/RAG 网关 | `km/client.go`, future dintal-km retrieval proxy |
| `reasoning-semantics.md` | Reasoning Semantics | Ask、trace、规则执行、证据链、答案组装 | `reasoning/*`, `cognitive/ask.go` |
| `projections.md`, `projections/` | Query Projections | 投影规则总纲 + Business Map / Entity Workbench / Home Twin 等聚合读模型 | `cognitive/business_map.go`, `cognitive/entity_workbench.go`, `cognitive/twin.go` |
| `governance.md` | Governance | 鉴权、错误、分页、版本、兼容策略 | all transport handlers |
| `workspace.md` | Workspace | 治理/认知隔离单元:创建/生命周期、owner/scope 派生、源引用与治理认知 | `cognitive/workspace_service.go`, `cognitive/transport/handlers_workspace.go`, `dintal-ontology/store/workspace` |

## Legacy / Compatibility Docs

Product/page-driven contracts stay under `../cognitive-center/` for compatibility. They are consumers or projections of this semantic layer, not domain sources.

| Legacy file | Status | Canonical owner |
|-------------|--------|-----------------|
| `../cognitive-center/skeleton.md` | legacy | `projections.md` for business-map skeleton; `ontology-model.md` for EntityType profile |
| `../cognitive-center/entity-workbench.md` | compat projection | `projections.md`; fields owned by ontology/source/intent/registry contexts |
| `../cognitive-center/business-map.md` | compat projection | `projections.md` |
| `../cognitive-center/source-coverage.md` | compat | `source-binding.md` |
| `../cognitive-center/entity-deep.md`, `../cognitive-center/instance.md` | compat | `entity-registry.md` |
| `../cognitive-center/ask.md` | compat | `reasoning-semantics.md` |
| `../cognitive-center/meta-model.md`, `../cognitive-center/model-validate.md` | compat | `ontology-model.md` |

## Naming Rules

- `entity-types` means ontology types, never runtime instances.
- `entities` means runtime facts, never ontology types.
- `source-bindings` means data supply mappings.
- `intent` means language-to-ontology mapping.
- `knowledge` means explanatory KM/RAG retrieval.
- `reasoning` means executable orchestration over intent, facts, rules, and evidence.
- `projections` are query read models, not domain fact owners.
