# EventRouting capability adapter

EventRouting 的可发布领域定义现在位于
`runtime/data/industries/pca-context-engine`，通过
`CognitiveFactory.load_pack("pca-context-engine")` 加载。迁移后的完整运行包位于
仓库根目录的 `pca_runtime/`，由 `context_engine.adapters.pca.PCAContextEngine`
绑定；它不依赖 EventRouting 的工作树。

ContextEngine reuses the following domain-neutral ideas from EventRouting:

- source-side provenance on every graph node and edge;
- deterministic node/edge projection with stable IDs;
- evidence gating and quarantine for unsupported candidates;
- allow-listed, bounded (maximum two-hop) subgraph retrieval;
- mechanical trace output instead of opaque scores.

The generic Factory still does not import EventRouting modules. PCA 的领域运行包保留
当前可用的 39 个运行脚本、L1-L4 本体/知识/Schema 和 proof-v2 权责函数索引，并在
artifact 的 `runtime_binding` 中记录入口、版本和 SHA-256。评测 source 与 Gold
仍在外部数据集，凭证和外部副作用不进入运行包。
