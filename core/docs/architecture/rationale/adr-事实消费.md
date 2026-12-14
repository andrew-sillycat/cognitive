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

### [ADR-08-004] OAG 统一事实读取，Object Set Service 执行对象集查询

**已采纳 · 2026-12-14**

对象浏览、场景队列、地图与 AI 逻辑都需要反复查询同一批业务对象。各应用单独筛选容易产生不同的成员范围。沿用 ADR-08-001 至 003 的只读入口，在 OAG 内部引入 Object Set Service（OSS），首期复用 `ontology/query`，不新增独立部署单元或一级应用。

- **OAG** 根据可信调用身份、租户、发布版本、可读字段和事实质量限定查询范围。过滤、关系展开与聚合均须在授权范围内执行。OAG 对调用方返回允许披露的字段、来源和结果完整性。
- **对象集服务** 执行受限的对象集查询，逐步支持过滤、排序分页、关系遍历、集合运算及聚合。优先由存储层执行。服务不自行授予权限，也不写入业务事实。代码采用 `query`、`ObjectSet` 等名称，已有 `OSSRefs`、`oss_refs` 继续表示原件存储引用。
- **对象集** 是可命名、可复用的业务资产。静态集保存类型与实例标识，动态集保存查询定义。引用已发布版本时保留定义版本，每次按当前调用人的权限重新求值。共享定义不会转授创建人的数据权限。运行记录另外注明求值时点和数据版本（如可用）。
- **AIP Logic** 通过 OAG 引用对象集，按步骤请求必要的字段、统计和证据。截断或缺证时不得把未返回的记录解释为不存在。

**首个验收场景**。同一租户有企业 A、B，另一租户有 C。按名称等值查 B，返回上限为 1 和 2 都应命中 B，查 C 均应为空。必须先筛选再限制返回条数。若扫描预算耗尽仍无法确定结果，按完整性策略返回明确的部分结果或拒绝查询。

2026-12-14 本地 SQLite 验证发现，现有 `object_search` 在上限 1 时漏掉 B 且 `partial=false`。该场景作为执行器接入前的回归基线。现有 `query.ObjectSet` 仅为查询定义，不能据此声称动态对象集已发布或可跨应用共享。
