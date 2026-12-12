# OpenSPG Builder 算子链分析与借鉴

## 源码位置

`3RD/openspg-master/builder/`（Java 版），KAG Python builder 本地未存。

## 核心设计

### 统一抽象

所有算子实现同一接口：

```java
public abstract List<BaseRecord> process(List<BaseRecord> inputs);
```

Record 体系：`BaseRecord` → `BaseSPGRecord` → `EntityRecord / ConceptRecord / RelationRecord / EventRecord`，另有 `SubGraphRecord`（nodes + edges）和 `ChunkRecord`（非结构化文本）。

### 算子类型

| 阶段 | 类型 |
|------|------|
| Source | CSV_SOURCE, STRING_SOURCE |
| Split | PARAGRAPH_SPLIT |
| Extract | USER_DEFINED_EXTRACT, LLM_BASED_EXTRACT, LLM_NL_EXTRACT |
| Post-process | EXTRACT_POST_PROCESSOR, VECTORIZER_PROCESSOR, BUILDER_INDEX |
| Mapping | SPG_TYPE_MAPPINGS, RELATION_MAPPING |
| Sink | GRAPH_SINK, NEO4J_SINK |

### Pipeline 编排

1. JSON 描述 nodes + edges → `LogicalPlan.parse()` 构建 jgrapht DAG
2. `PhysicalPlan.plan()` 将逻辑节点转为 `BaseProcessor` DAG
3. `DefaultBuilderExecutor.eval()` 从 source 出发，深度优先串行执行

并行由外层 Runner（Flink/Spark/Local）负责，core 不管并行。

### Python 算子桥接

`OperatorFactory` + Pemja（Java→Python），通过 `OperatorConfig(modulePath, className, method)` 动态定位。注册无 SPI，硬编码 switch-case。

## Dintal 借鉴判断

### 值得搬

1. **统一 Record 接口**：算子链免类型转换。harvest 的 `RawFact`→`OntologyInstance` 流转可统一为 `ProcessRecord` 接口。
2. **Extractor 可注册替换**：同一文档可用不同策略抽取。harvest cognitive service 做 extractor 接口化，按文档类型/场景注册不同实现。
3. **SubGraph 作中间载体**：nodes+edges 统一传递子图，直接对标 ontology 的 instance batch 模型。
4. **DAG 配置编排**（远期）：Pipeline 可运行时配置，当前阶段过重，先做好接口可替换。

### 不照搬

- Java switch-case 注册 → Go 用 interface + registry map
- Pemja 跨语言桥 → 纯 Go 不需要
- 串行 DFS 无观测 → 有 task 体系可做进度追踪

## 落地优先级

**Phase 1**：harvest cognitive service 定义 `Extractor` interface + registry，extractor 可按 schema type 注册不同实现。

**Phase 2**：统一 ProcessRecord 接口，让 reader→splitter→extractor→writer 流转无需类型断言。

**Phase 3**：DAG 配置化编排（等需求涨了再做）。
