---
id: rationale/adr-事实消费
parent: 02-数据管道/事实消费
derived_from: 事实消费 §8.12
---

## 8.12 技术决策记录

### [ADR-08-001] [事实消费] 采用 OAG 定位，而不是普通投影同步器

- **Status**: Accepted
- **Context**: 原设计把 [事实消费] 同时描述为投影与消费，容易让读者误以为 [事实消费] 负责业务实例写入，或只是把事实同步到 RAG / Graph / BI。
- **Decision**: [事实消费] 定位为 OAG：Ontology-grounded Agent Graph。OAG 是可信业务[事实消费]图层，负责查询、视图、证据回钻、报告和投影策略；业务事实实例仍由 [事实入库] 写入。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|---|---|---|---|
| 投影同步器 | 实现边界简单 | 容易忽略 Agent 查询、证据回钻和 Review 视图 | 单纯数据工程同步 |
| 多工具集合 | 每个工具职责清晰 | Agent 工具爆炸，Schema 发现复杂 | 后期成熟平台 |
| OAG | 产品主旨清楚，能统一 Agent / Review / Projection | 需要定义 OAG 概念和主入口 | Harvest Phase 1+ |

- **Consequences**:
  - 好处：[事实入库] / [事实消费] / [业务推理] 边界清晰：[事实入库]、[事实消费]、Agent 推理分离。
  - 代价：需要维护 OAG 术语、QueryView / RelationView 和 query_type 语义。
  - 后续行动：以 `business_graph_query` 作为 Phase 1 主入口，后续按真实消费压力拆分专用接口。

### [ADR-08-002] `business_graph_query` 是 OAG 主入口，而不是很多独立工具

- **Status**: Accepted
- **Context**: Agent 需要查询对象、关系、邻居、证据、审核项和解释。如果拆成大量工具，会增加工具选择复杂度和权限面。
- **Decision**: Phase 1 只提供一个主入口 `business_graph_query`，通过 `query_type` 支持七类 OAG 查询能力。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|---|---|---|---|
| 多工具拆分 | 单工具参数少 | 工具数量膨胀，Agent 难选，权限复杂 | Phase 2+ 局部能力成熟后 |
| 单自然语言工具 | Agent 使用简单 | 可控性差，难限制查询类型和成本 | Demo |
| 单入口 + query_type | 统一权限、统一返回、能力边界清楚 | 参数结构需要清晰设计 | Phase 1 |

- **Consequences**:
  - 好处：Phase 1 查询面可控，便于实现和验收。
  - 代价：`business_graph_query` 需要明确 query_type、target、constraints、output 四类参数。
  - 后续行动：当 Search / Graph / Evidence / Review / BI 形成独立产品需求时，再拆分专用接口。

### [ADR-08-003] OAG 只写投影记录，不写事实实例

- **Status**: Accepted
- **Context**: [事实入库] 包含新实例、关系实例、multi-source 归并和 provenance 追加；如果 [事实消费] 也能写事实，会破坏事实状态机和审核闭环。
- **Decision**: OAG 中的写入只表示写入可重建消费投影，不表示写入业务事实。Entity、RelationInstance、FactProvenance、quality_state、identity resolution 和 multi-source 归并均由 [事实入库] 完成。
- **Consequences**:
  - 好处：事实源唯一，投影可丢弃、可延迟、可重建。
  - 代价：消费端发现错误不能直接改数据，必须走 ReviewDecision / ActionRequest。
