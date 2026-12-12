# Cognitive Center Interface Legacy

> Status: product/page compatibility directory
> Canonical semantic contracts: `../semantic-layer/README.md`
> Product name: 认知中心 / Cognitive Center

本目录保留历史页面驱动接口与兼容契约。它不是后端领域模块边界，也不是新增领域字段的事实源。

新增或变更接口必须先进入 `../semantic-layer/` 的对应语义上下文：

| Semantic Layer Context | Canonical file |
|------------------------|----------------|
| Ontology Model | `../semantic-layer/ontology-model.md` |
| Entity Registry | `../semantic-layer/entity-registry.md` |
| Source Binding | `../semantic-layer/source-binding.md` |
| Intent Mapping | `../semantic-layer/intent-mapping.md` |
| Knowledge Context | `../semantic-layer/knowledge-context.md` |
| Reasoning Semantics | `../semantic-layer/reasoning-semantics.md` |
| Query Projections | `../semantic-layer/projections.md` |
| Governance | `../semantic-layer/governance.md` |

## Legacy / Compatibility Docs

| 文件 | 状态 | 归属 |
|------|------|------|
| `skeleton.md` | legacy | Business Map skeleton projection；不得扩展实体认知字段 |
| `entity-workbench.md` | compatibility projection | Entity Workbench 聚合视图 |
| `business-map.md` | compatibility projection | Business Map 聚合视图 |
| `source-coverage.md` | compatibility | Source Binding coverage |
| `entity-deep.md`, `instance.md` | compatibility | Entity Registry |
| `ask.md` | compatibility | Reasoning Semantics |
| `meta-model.md`, `model-validate.md` | compatibility | Ontology Model |
| `conflict-center.md` | compatibility/app service | Governance + OKF Transfer |
| `home-twin.md`, `scenario.md`, `capability.md` | compatibility projection/app service | Projections or future app-service contracts |

## Rule

页面可以消费 projection，但不能定义领域边界。字段进入页面前，必须先明确它在 Semantic Layer 中的 owning context。
