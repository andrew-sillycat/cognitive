## 3. 数据架构与模型 (Data Architecture)

### 3.1 多模态存储联邦 (Federated Multi-Modal Storage)

dintal-harvest 的核心设计挑战：**一个业务对象的证据、事实与消费副本分布在多个系统中**。数据架构必须先区分事实源、证据源、投影层和消费层：

- **事实源**：Registry / RelationInstance / QualityState / FactProvenance，负责当前业务事实裁决。
- **证据源**：Raw Evidence Store，保存 HTML / PDF / JSON / 视频 / 转写等不可变证据。
- **投影层**：RAG、Search、Graph、ClickHouse、数仓等用途型副本，可延迟、可丢弃、可重建。
- **消费层**：Agent Query、Review、BI、Graph UI、Report，只能通过 ReviewDecision / Action 回写事实源。

```mermaid
graph TD
    subgraph Entity Registry [Entity Registry — MySQL<br/>事实源 / 统一关联层]
        ER[entity 表<br/>id + type + dims + props<br/>quality_state<br/>provenance_ref]
    end

    subgraph RawEvidence [Raw Evidence Store — OBS / S3 / MinIO<br/>证据源]
        Files[原始 HTML/PDF/JSON<br/>视频文件<br/>关键帧图片<br/>转写文本]
    end

    subgraph GraphProjection [Graph Projection — GraphAdapter<br/>关系遍历副本]
        Graph[节点: 实体实例<br/>边: RelationInstance<br/>遍历模板]
    end

    subgraph RAGProjection [RAG Projection — dintal-km / RAGFlow<br/>语义检索副本]
        RAG[知识库 → 文档 → chunks<br/>embedding 向量<br/>混合检索]
    end

    ER -->|provenance_ref / raw_item_id| Files
    ER -->|Projection Job| Graph
    ER -->|Projection Job| RAG

    Query[Agent / BI / Review 查询] --> Router[Consumption Router]
    Router -->|精确属性 / 当前事实| ER
    Router -->|关系遍历| Graph
    Router -->|语义检索| RAG
    Router -->|溯源取证| Files
```

### 3.2 各存储系统职责边界

| 系统 | 存什么 | 不存什么 | 查询特征 | 一致性要求 |
|------|--------|---------|---------|-----------|
| **Entity Registry (MySQL)** | 实体身份、当前结构化属性、`quality_state`、跨系统证据/投影引用 | 长文本全文、向量、二进制文件 | 按 ID 精确查询、事实裁决、事务写入 | 强一致 |
| **RelationInstance (MySQL)** | 当前业务关系、关系属性、关系质量状态 | 图遍历索引、大段文本 | 关系精确读写、Provenance 回钻 | 强一致 |
| **FactProvenance (MySQL)** | 事实与 raw evidence、source、method、confidence、review 的证据链 | 原始文件内容 | 审核、解释、追责 | 强一致 |
| **Raw Evidence Store (OBS / S3 / MinIO)** | 原始文件、HTML、PDF、JSON、视频、转写文本、content_hash | 当前事实裁决、可查询结构 | 按路径读取、不可变证据 | 写入即不可变 |
| **ClickHouse / Warehouse Projection** | 从事实源生成的宽表、统计表、分析副本 | 事实裁决、审核结果原件 | 高频过滤、排序、聚合、BI | 最终一致，可重建 |
| **Graph Projection** | 从 RelationInstance 生成的节点、边、遍历索引 | 原始证据、最终质量裁决 | 关系遍历、路径查询、子图匹配 | 最终一致，可重建 |
| **RAG / Search Projection** | 文档 chunk、向量、全文索引、检索元数据 | 结构化当前事实裁决 | 语义相似度、全文匹配、Rerank | 最终一致，可重建 |

### 3.3 Entity Registry 核心表设计

```mermaid
erDiagram
    SOURCE_REGISTRY ||--o{ ACQUISITION_TASK : "触发"
    ACQUISITION_TASK ||--o{ RAW_ITEM : "产出"
    RAW_ITEM ||--o| ENTITY : "提取为"
    ENTITY ||--o{ ENTITY_RELATION : "关联"
    ENTITY }o--|| SOURCE_REGISTRY : "来源于"
    MODEL_PACK ||--o{ SOURCE_REGISTRY : "包含"

    ENTITY {
        string id PK "全局唯一实体 ID"
        string entity_type "由 L1 定义(vehicle_spu|drug|...)"
        string tenant_id "租户隔离"
        string source_id FK "来源 ID"
        string content_hash "内容指纹(去重)"
        json identity_fields "身份字段值(由本体 identity.fields 决定)"
        json props "全部业务属性(灵活扩展)"
        string graph_node_id "GraphStore 节点 ID"
        json rag_refs "RAGFlow 文档引用数组"
        json oss_refs "OBS 文件引用数组"
        enum sync_state "pending|active|stale|expired"
        enum quality_state "draft|pending_review|approved|rejected"
        string business_state "业务状态(枚举值由本体定义)"
        datetime fetched_at "采集时间"
        datetime expires_at "过期时间"
        datetime created_at "创建时间"
        datetime updated_at "更新时间"
    }

    SOURCE_REGISTRY {
        string id PK
        string name
        string url
        enum type "web-static|api|dynamic|social|video"
        enum trust_level "official|industry|ugc"
        enum freshness_class "6h|24h|7d|30d"
        string connector_type
        string target_entity
        json site_config
        json rules_override "来源级规则覆盖"
        enum state "active|paused|disabled"
    }

    ACQUISITION_TASK {
        string id PK
        string source_id FK
        enum trigger_type "scheduled|on_demand|manual"
        enum status "pending|running|succeeded|failed|dead"
        int retry_count
        int raw_item_count
        datetime started_at
        datetime finished_at
    }

    RAW_ITEM {
        string id PK
        string task_id FK
        string source_id FK
        string canonical_url
        string content_hash
        string oss_path "OBS 原始文件路径"
        enum content_type "html|pdf|json|video|audio"
        enum process_status "pending|cleaned|ingested|rejected"
    }

    ENTITY_RELATION {
        bigint id PK
        string from_entity_id FK
        string relation_type
        string to_entity_id FK
        json properties
    }

    MODEL_PACK {
        string id PK
        string name
        string industry
        string version
        enum status "installed|disabled"
        datetime installed_at
    }
```

#### Registry 存储策略（MySQL KV + ClickHouse 查询加速）

**核心原则：MySQL 表结构永远固定，不做运行时动态 DDL。高频过滤/聚合查询下沉到 ClickHouse 列式存储。**

##### 设计决策：为什么放弃动态 DDL？

| 动态 DDL 的风险 | 说明 |
|----------------|------|
| 锁表 | ALTER TABLE 在百万级大表上导致长时间锁定 |
| 注入风险 | 动态拼接表名/列名需要极其严格的白名单 |
| 回填复杂度 | L1 升级时 schema diff + 数据迁移是高风险操作 |
| 运维不可控 | 引擎自动触发 DDL，DBA 无法预判和审批 |

##### 新方案：双引擎分工

```
写入路径（强一致）：
  Indexer → MySQL entity 表（固定结构，props 永远 JSON）
  
查询加速路径（最终一致，秒级延迟）：
  MySQL binlog → CDC → ClickHouse 宽表（本体声明的 index_hint 属性自动展开为列）
```

| 引擎 | 职责 | 表结构 | 一致性 |
|------|------|--------|--------|
| MySQL | 实体身份、事务写入、按 ID 精确查询 | 永远固定 | 强一致 |
| ClickHouse | 过滤、排序、聚合、统计 | 从本体自动生成 | 最终一致（<5s） |

##### RegistryAdapter 抽象

```python
class RegistryAdapter(ABC):
    """Registry 存储抽象 — 上层不感知底层是 MySQL 还是 ClickHouse"""

    @abstractmethod
    async def write(self, entity_type: str, entity_id: str, fields: dict) -> None: ...

    @abstractmethod
    async def read(self, entity_type: str, entity_id: str, fields: list[str]) -> dict: ...

    @abstractmethod
    async def query(self, entity_type: str, filters: dict, order_by: str, limit: int) -> list[dict]: ...

    @abstractmethod
    async def aggregate(self, entity_type: str, agg_func: str, field: str, group_by: str, filters: dict) -> list[dict]: ...


class MysqlJsonAdapter(RegistryAdapter):
    """写入 + 按 ID 精确查询：MySQL entity 表（固定结构）"""
    ...

class ClickHouseQueryAdapter(RegistryAdapter):
    """过滤/排序/聚合查询：ClickHouse 宽表（从本体自动生成）"""
    ...

class CompositeAdapter(RegistryAdapter):
    """组合适配器 — 自动路由写入到 MySQL，查询到 ClickHouse"""

    def __init__(self, mysql: MysqlJsonAdapter, clickhouse: ClickHouseQueryAdapter):
        self._mysql = mysql
        self._clickhouse = clickhouse

    async def write(self, entity_type, entity_id, fields):
        return await self._mysql.write(entity_type, entity_id, fields)

    async def read(self, entity_type, entity_id, fields):
        return await self._mysql.read(entity_type, entity_id, fields)

    async def query(self, entity_type, filters, order_by, limit):
        return await self._clickhouse.query(entity_type, filters, order_by, limit)

    async def aggregate(self, entity_type, agg_func, field, group_by, filters):
        return await self._clickhouse.aggregate(entity_type, agg_func, field, group_by, filters)
```

**关键约束：Phase 1 就必须实现 RegistryAdapter 抽象。** 写入始终走 MySQL，查询根据类型自动路由。本体声明、查询路由、推理引擎全部通过 adapter 接口操作。

##### ClickHouse 宽表自动生成（部署时执行，非运行时）

本体 YAML 中声明了 `index_hint` 的属性，部署时自动展开为 ClickHouse 列：

```python
class ClickHouseSchemaGenerator:
    """从本体 YAML 生成 ClickHouse DDL — 部署时执行，非运行时"""

    def generate(self, ontology: OntologyModel) -> str:
        columns = [
            "entity_id String",
            "entity_type LowCardinality(String)",
            "tenant_id LowCardinality(String)",
            "sync_state LowCardinality(String)",
            "quality_state LowCardinality(String)",
            "created_at DateTime64(3)",
            "updated_at DateTime64(3)",
        ]
        for prop in ontology.get_indexed_properties():
            ch_type = self._map_type(prop.type, prop.cardinality)
            columns.append(f"prop_{prop.name} {ch_type}")

        return f"""
        CREATE TABLE IF NOT EXISTS entity_analytics (
            {', '.join(columns)}
        ) ENGINE = ReplacingMergeTree(updated_at)
        PARTITION BY (entity_type, toYYYYMM(created_at))
        ORDER BY (entity_type, tenant_id, entity_id)
        """
```

##### CDC 同步：MySQL → ClickHouse

```mermaid
graph LR
    MySQL[(MySQL<br/>entity 表)] -->|binlog| CDC[CDC 组件<br/>Debezium/Canal]
    CDC -->|解析 props JSON<br/>展开为列| CH[(ClickHouse<br/>entity_analytics 宽表)]
    
    Note1[延迟 < 5s] -.-> CDC
```

备选方案：ClickHouse MaterializedMySQL 引擎（无需额外组件，但功能受限）。

##### 查询路由决策

```python
class StorageRouter:
    """根据查询类型自动路由到 MySQL 或 ClickHouse"""

    def route(self, query: EntityQuery) -> StorageTarget:
        if query.is_point_lookup():
            return StorageTarget.MYSQL
        if query.has_filters() or query.has_aggregation() or query.has_order_by():
            return StorageTarget.CLICKHOUSE
        if query.is_write():
            return StorageTarget.MYSQL
        return StorageTarget.MYSQL
```

##### 对本体编写者的影响

**零影响。** L1 行业架构师写的 YAML 不变：

```yaml
guide_price_yuan:
  type: int
  semantic_kind: stateful
  storage: registry          # 逻辑语义：存入 Registry
  validation: { min: 50000 }
  index_hint: range          # 声明需要范围索引 → 自动同步到 ClickHouse
```

引擎内部自动处理：
- 写入：`entity.props.guide_price_yuan`（MySQL JSON）
- 过滤/聚合查询：`entity_analytics.prop_guide_price_yuan`（ClickHouse 原生列）
- L1 升级新增属性：重新生成 ClickHouse DDL + 全量重建（无锁表风险）

本体编写者不需要知道、也不应该知道底层存储形态。

### 3.4 跨系统引用字段格式

```yaml
# entity.rag_refs — RAGFlow 文档引用
rag_refs:
  - kb_id: "36af95f4fa9811f0b967665b0c4d0aa5"
    doc_id: "a1b2c3d4"
    relation: "full_text"        # full_text | summary | chunk
    parser_id: "naive"           # naive | knowledge_graph | qa

# entity.oss_refs — OBS 文件引用
oss_refs:
  - path: "raw/gov/guangdong/subsidy-2024-03.pdf"
    type: "source_pdf"
    size_bytes: 1048576
    ttl: "permanent"
  - path: "videos/douyin/byd-han-review-20240115.mp4"
    type: "video_raw"
    ttl: "30d"
  - path: "frames/byd-han-review-20240115/"
    type: "keyframes"
    ttl: "180d"
  - path: "transcripts/byd-han-review-20240115.txt"
    type: "transcript"
    ttl: "permanent"

# entity.graph_node_id — GraphStore 节点引用
graph_node_id: "node_vehicle_trim_byd_han_ev_2024_flagship"
```

### 3.5 写入流程：事实先入库，投影后生成

> **职责约束**：Supply 只写 Raw Evidence 并产出候选；Fact Ingestion 只通过 Registry interface 写 Registry / RelationInstance / Provenance；Projection Jobs 才写 RAG / Search / Graph / Warehouse。任何 Connector / Extractor 都不能直写投影层。

```mermaid
sequenceDiagram
    participant S as Supply<br/>Connector / Extractor
    participant OBS as Raw Evidence Store
    participant F as Fact Ingestion<br/>TrustGate / Registry Interface
    participant R as Entity Registry
    participant P as FactProvenance
    participant PJ as Projection Jobs
    participant G as Graph Projection
    participant RAG as RAG Projection
    participant WH as Warehouse Projection

    S->>OBS: ① 保存 RawItem / raw evidence (不可变)
    OBS-->>S: raw_item_id / object_uri / content_hash
    S->>F: ② PutEntityRequest / PutRelationRequest<br/>候选 + evidence_ref

    F->>F: ③ Identity Resolution + Trust Gate + Conflict Detection
    F->>R: ④ 写 Entity / RelationInstance / QualityState
    F->>P: ⑤ 写 FactProvenance / evidence link

    PJ->>R: ⑥ 读取 verified / allowed facts
    PJ->>P: ⑦ 读取 provenance / evidence refs

    par 可重建投影
        PJ->>G: ⑧ 同步节点与关系边
    and
        PJ->>RAG: ⑨ 同步文档 chunk / 向量索引
    and
        PJ->>WH: ⑩ 同步宽表 / 分析表
    end

    Note over PJ: Projection 可延迟、可丢弃、可重建；事实裁决仍以 Registry 为准
```

#### 3.5.1 媒体文件处理原则（音频/视频）

> **核心原则：媒体文件先落 Claw Workspace，分析完成后再归档 OBS。分析阶段禁止从 OBS 拉取数据。**

音频/视频等大体积媒体文件的处理流程与普通文件（HTML/PDF）不同。普通文件可直接写入 OBS 后通过 oss_path 引用，但媒体文件需要经历耗时的转写、摘要、关键帧提取等分析步骤，若先存 OBS 再回拉会产生不必要的网络开销和延迟。

**设计约束**：

| # | 约束 | 说明 |
|---|------|------|
| 1 | **先落 Workspace** | 媒体文件采集后首先上传到 dintal-claw workspace 本地存储，作为分析阶段的数据源 |
| 2 | **就近分析** | 转写、摘要、关键帧提取等 AI 分析任务直接从 workspace 读取文件，零网络开销 |
| 3 | **完成后归档** | 分析完成、结构化数据提取完毕后，原始文件 + 分析产物一并上传 OBS 归档 |
| 4 | **禁止回拉** | 分析阶段严禁从 OBS 拉取媒体数据，避免重复传输和对象存储 I/O 放大 |

```mermaid
sequenceDiagram
    participant C as Crawler
    participant W as Claw Workspace
    participant A as AI 分析 (转写/摘要)
    participant OBS as OBS
    participant E as Extractor

    C->>W: ① 媒体文件上传 Workspace
    W->>A: ② 就近读取，执行分析
    A->>A: ③ 转写 / 摘要 / 关键帧提取
    A->>W: ④ 分析产物写回 Workspace
    W->>OBS: ⑤ 原始文件 + 产物归档 OBS (不可变)
    W->>E: ⑥ 结构化结果 → 进入标准提取流程
    Note over W: 归档完成后清理 Workspace 临时文件
```

**与标准写入流程的差异**：

| 步骤 | 普通文件 (HTML/PDF) | 媒体文件 (音频/视频) |
|------|---------------------|---------------------|
| 原始存储 | Crawler → OBS (直接) | Crawler → Workspace → (分析后) → OBS |
| 分析数据源 | OBS oss_path | Workspace 本地路径 |
| OBS 写入时机 | 采集即写入 | 分析完成后批量写入 |
| Workspace 角色 | 不涉及 | 临时分析缓冲区 |

### 3.6 读取流程：Query Router 跨系统编排

```mermaid
graph TD
    Query[Agent 查询] --> Router[Query Router<br/>意图识别]

    Router -->|"比亚迪汉多少钱"<br/>精确属性| Path1[Registry<br/>props.guide_price_yuan]
    Router -->|"比亚迪有哪些车被召回"<br/>关系遍历| Path2[GraphStore<br/>图遍历]
    Router -->|"广东补贴怎么申请"<br/>语义检索| Path3[RAGFlow<br/>向量检索]
    Router -->|"比亚迪汉在广东能拿多少补贴"<br/>混合查询| Path4[Registry定位<br/>→ RAGFlow检索]

    Path1 --> Merge[结果融合 + 溯源]
    Path2 --> Merge
    Path3 --> StateCheck[状态校验<br/>过滤 rejected/conflicted]
    Path4 --> StateCheck

    StateCheck --> Merge
    Merge -->|需要原文| OBS[OBS 取原始文件]
    Merge --> Response[返回 Agent]
```

> **RAGFlow 检索后置校验**：RAGFlow 的写入是异步的，实体状态变更（rejected/conflicted）不会实时同步到 RAGFlow。因此所有经过 RAGFlow 的检索结果，必须用 `rag_doc_id` 反查 Registry 的 `quality_state`，过滤掉非 `verified/unverified` 状态的结果，防止脏数据泄漏到 Agent 回答中。

```python
class RAGFlowStateFilter:
    """RAGFlow 检索结果后置状态校验 — 防止脏数据泄漏"""

    ALLOWED_STATES = {"verified", "unverified"}

    async def filter(self, rag_chunks: list[RAGChunk]) -> list[RAGChunk]:
        if not rag_chunks:
            return []

        # 批量查询关联实体的 quality_state
        doc_ids = [chunk.doc_id for chunk in rag_chunks]
        states = await self.registry.batch_get_quality_states(doc_ids)

        # 过滤掉 rejected / conflicted / pending_review 的结果
        return [
            chunk for chunk in rag_chunks
            if states.get(chunk.doc_id) in self.ALLOWED_STATES
        ]
```

**查询路由决策表**：

| 问题类型 | 识别特征 | 路由目标 | 示例 |
|---------|---------|---------|------|
| 精确属性查询 | 实体+属性明确 | Registry (SQL) | "比亚迪汉续航多少" |
| 关系推理 | 涉及实体间关系 | GraphStore (图遍历) | "比亚迪有哪些车被召回过" |
| 语义检索 | 无法结构化、需要理解 | RAGFlow (向量) | "广东补贴申请流程" |
| 混合查询 | 先定位实体再检索细节 | Registry → RAGFlow | "比亚迪汉在广东能拿多少补贴" |
| 聚合统计 | 涉及 count/sum/avg | Registry (SQL) | "今年召回最多的品牌" |
| 溯源取证 | 要求原文/出处 | Registry → OBS | "这个价格数据来源是哪里" |

### 3.7 跨系统一致性保障

写入不是原子的，采用**先主后从 + 异步补偿**策略：

```mermaid
graph LR
    subgraph 写入优先级
        W1[① OBS 写文件<br/>不可变/幂等] --> W2[② Registry 写主记录<br/>MySQL 事务]
        W2 --> W3[③ GraphStore 同步<br/>异步/可重试]
        W2 --> W4[④ RAGFlow 上传<br/>异步/可重试]
    end

    subgraph 补偿机制
        Check[一致性检查器<br/>每 5 分钟] -->|graph_node_id = NULL| Fix1[重试图谱同步]
        Check -->|rag_refs = NULL 但有 full_text| Fix2[重试 RAGFlow 上传]
        Check -->|图谱有节点但 Registry 无记录| Fix3[删除孤儿节点]
    end
```

**一致性状态机**：

| Registry 状态 | GraphStore 状态 | RAGFlow 状态 | 判定 | 动作 |
|--------------|--------------|-------------|------|------|
| ✅ 有记录 | ✅ 有节点 | ✅ 有文档 | 完全一致 | 无 |
| ✅ 有记录 | ❌ 无节点 | ✅ 有文档 | 图谱落后 | 重试图谱同步 |
| ✅ 有记录 | ✅ 有节点 | ❌ 无文档 | RAG 落后 | 重试 RAGFlow 上传（如有全文） |
| ❌ 无记录 | ✅ 有节点 | — | 孤儿节点 | 删除图谱节点 |
| ✅ 有记录(expired) | ✅ 有节点 | ✅ 有文档 | 过期未标记 | 标记图谱节点 expired + RAGFlow 文档标记不可检索（不删除） |

### 3.8 存储分层策略

| 层 | 内容 | 存储引擎 | 保留策略 | 访问频率 | 一致性 |
|----|------|---------|---------|---------|--------|
| L0 | 本体定义（entity_type、property、relation、rule） | MySQL (Ontology DB) | 永久 | 极高（常驻内存） | 强一致 |
| L1 | 实体实例 + 结构化属性 + 状态 + 溯源 | MySQL (Registry / RelationInstance / Provenance) | 跟随实体生命周期 | 高 | 强一致 |
| L1-Q | 实体属性查询加速（过滤/聚合/排序） | ClickHouse / Warehouse Projection | 可重建 | 高 | 最终一致 |
| L2 | 实体关系遍历副本 | Graph Projection | 可重建 | 中 | 最终一致 |
| L3 | 文档分块 + 向量 embedding | RAG / Search Projection | 可重建 | 高 | 最终一致 |
| L4 | Raw Evidence (HTML/PDF/JSON/视频/帧/转写) | OBS / S3 / MinIO | 永久保留或合规归档 | 低 | 写入不可变 |
| L5 | 热查询缓存、来源健康状态 | Redis / in-memory cache | TTL 自动过期 | 极高 | 弱一致 |

**L0 与 L1 的区别**：L0 存储的是"世界的定义"（有哪些实体类型、属性怎么校验、规则怎么执行），数据量小（几千条）、读多写极少；L1 存储的是"世界的实例"（具体的车、具体的政策、具体的价格），数据量大、写入频繁。二者物理隔离，互不影响。

### 3.9 全链路数据追踪 (Pipeline Tracing)

> 解决元编程架构的"调试断层"问题：当一条数据被拒绝或丢失时，运维人员能在秒级定位是哪个步骤、哪条规则导致的。

#### 设计原则

1. **每条数据一个 Trace** — 从 Supply 获取 RawItem 到 Fact Ingestion 入库，全程一个 trace_id
2. **每个处理步骤一个 Span** — demand/collect/extract/ingest/project 各自独立 span
3. **规则执行记录为 Event** — Trust Gate、identity、conflict rule 的执行结果记录为 span event
4. **与 dintal-agentops 集成** — trace 数据推送到已有的 Langfuse/AgentOps 平台
5. **结构化属性** — span 携带 entity_type、rule_id、source_id 等可过滤维度

#### Trace 数据模型

```mermaid
graph LR
    subgraph 一条数据的完整 Trace
        S1[span: crawl<br/>source_id, url<br/>status_code, raw_size]
        S2[span: extract<br/>entity_type, fields_count<br/>llm_used, confidence]
        S3[span: validate<br/>events: rule executions<br/>rule_id, passed, elapsed_ms]
        S4[span: index<br/>registry_ok, graph_ok<br/>rag_ok, oss_ok]
    end
    S1 --> S2 --> S3 --> S4
```

#### 核心实现

```python
from opentelemetry import trace
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor

tracer = trace.get_tracer("dintal-harvest")

class HarvestTracer:
    """全链路追踪 — 每条数据从采集到入库的完整生命周期"""

    def start_trace(self, task_id: str, raw_item_id: str) -> TraceContext:
        span = tracer.start_span(
            name="harvest.pipeline",
            attributes={
                "harvest.task_id": task_id,
                "harvest.raw_item_id": raw_item_id,
            }
        )
        return TraceContext(span=span, trace_id=span.get_span_context().trace_id)

    def span_crawl(self, ctx: TraceContext, source_id: str, url: str):
        return tracer.start_span("harvest.crawl", parent=ctx.span, attributes={
            "harvest.source_id": source_id,
            "harvest.url": url,
        })

    def span_validate(self, ctx: TraceContext, entity_type: str):
        return tracer.start_span("harvest.validate", parent=ctx.span, attributes={
            "harvest.entity_type": entity_type,
        })

    def record_rule_execution(self, span, rule_id: str, passed: bool,
                              evaluator: str, elapsed_ms: float):
        """记录单条规则执行结果（含脚本沙箱执行）"""
        span.add_event("rule.executed", attributes={
            "rule.id": rule_id,
            "rule.passed": passed,
            "rule.evaluator": evaluator,  # "expression" | "script"
            "rule.elapsed_ms": elapsed_ms,
        })
```

#### Trace 查询 API

```python
@router.get("/traces/{entity_id}")
async def get_entity_trace(entity_id: str):
    """查询某实体的完整处理链路 — 从采集到入库的每一步"""

@router.get("/traces/rejected")
async def list_rejected_traces(
    entity_type: str = None,
    rule_id: str = None,
    time_range: str = "24h",
):
    """查询被拒绝的数据及其拒绝原因（按规则 ID 可过滤）"""

@router.get("/traces/{trace_id}/timeline")
async def get_trace_timeline(trace_id: str):
    """获取单条 trace 的时间线视图（供前端渲染）"""
```

#### 与 dintal-agentops 集成

```yaml
tracing:
  exporter: otlp
  endpoint: ${AGENTOPS_OTLP_ENDPOINT}
  service_name: dintal-harvest
  sampling_rate: 0.1          # 生产 10%，排障时动态调到 100%
  local_store:
    enabled: true
    path: ./data/traces.db    # 本地 SQLite 离线分析
    retention_days: 7
```

#### 排障场景示例

| 场景 | 操作 |
|------|------|
| 某实体数据不对 | `GET /traces/{entity_id}` → 看完整链路 |
| 某规则误杀太多 | `GET /traces/rejected?rule_id=RULE-X` → 看被拒数据 |
| 某来源采集失败 | 按 source_id 过滤 crawl span → 看 status_code |
| 脚本超时 | 按 evaluator=script 过滤 → 看 elapsed_ms > timeout |

### 3.10 实体生命周期与状态标记

> **核心原则：过期数据不删除，只做状态标记。** 所有存储系统中的过期数据通过状态位屏蔽，不执行物理删除，保留完整数据溯源能力。

```mermaid
stateDiagram-v2
    [*] --> active: 入库
    active --> expired: expires_at 到期
    active --> superseded: 新版本覆盖
    expired --> archived: 标记归档
    superseded --> archived: 标记归档

    state archived {
        [*] --> mark_registry: ① Registry 标记 sync_state=expired
        mark_registry --> mark_graph: ② GraphStore 节点标记 expired
        mark_graph --> mark_rag: ③ RAGFlow 文档标记不可检索
        mark_rag --> [*]
    }
```

**状态标记策略**：

| 存储系统 | 过期处理方式 | 查询影响 |
|---------|------------|---------|
| Entity Registry | `sync_state` 置为 `expired` | 默认查询过滤，需显式指定才返回 |
| GraphStore | 节点添加 `expired=true` 属性 | 图遍历默认跳过，溯源查询可见 |
| RAGFlow | 文档标记为不可检索 | 语义检索排除，管理接口可见 |
| OBS | 不变，保持原路径可访问 | 通过 Registry 状态间接屏蔽 |

### 3.11 GraphStore 交互架构 (Knowledge Graph Integration)

> 注：架构中统一使用 "GraphStore" 指代图存储抽象层。实际选型为 FalkorDB（Phase 1）→ NebulaGraph（Phase 2），详见 ADR-011。早期文档中的 "Graphify" 为历史代号，已统一替换。

#### 图模型设计：本体 → 图谱映射

本体 YAML 中的 `entities` 和 `relations` 声明，由引擎自动映射为 GraphStore 的节点和边：

```yaml
# 本体声明（模型包）
entities:
  VehicleTrim:
    identity: [brand, model, year, trim_name]
    relations:
      - type: belongs_to
        target: VehicleSeries
        cardinality: N:1
      - type: has_recall
        target: VehicleRecall
        cardinality: 1:N
        properties: [recall_date, severity]
      - type: competes_with
        target: VehicleTrim
        cardinality: N:N
        properties: [overlap_score]
```

```
GraphStore 图谱映射结果：

节点 (Node):
  ┌─────────────────────────────────────────────┐
  │ label: VehicleTrim                          │
  │ id: node_{entity_type}_{identity_hash}      │
  │ props: { brand, model, year, trim_name,     │
  │          entity_id (回指 Registry) }        │
  └─────────────────────────────────────────────┘

边 (Edge):
  ┌─────────────────────────────────────────────┐
  │ type: belongs_to / has_recall / competes_with│
  │ from: node_vehicle_trim_xxx                 │
  │ to:   node_vehicle_series_yyy               │
  │ props: { recall_date, severity, ... }       │
  └─────────────────────────────────────────────┘
```

#### 模块关系：GraphSyncer 与 GraphQuerier

```mermaid
graph TD
    subgraph dintal-harvest 引擎
        Extractor[Extractor<br/>提取器]
        GraphSyncer[GraphSyncer<br/>图谱同步器]
        GraphQuerier[GraphQuerier<br/>图谱查询器]
        ReasoningEngine[Reasoning Engine<br/>推理引擎]
        QueryRouter[Query Router<br/>查询路由]
    end

    subgraph GraphStore [GraphStore 知识图谱服务]
        WriteAPI[Write API<br/>节点/边 CRUD]
        ReadAPI[Read API<br/>遍历/路径/子图]
        SchemaAPI[Schema API<br/>图谱 Schema 管理]
    end

    subgraph 本体
        OntologyYAML[模型包 YAML<br/>entities + relations]
    end

    OntologyYAML -->|启动时加载| GraphSyncer
    OntologyYAML -->|启动时加载| GraphQuerier

    Extractor -->|实体入库后| GraphSyncer
    GraphSyncer -->|创建/更新节点| WriteAPI
    GraphSyncer -->|创建/更新边| WriteAPI
    GraphSyncer -->|注册 Schema| SchemaAPI

    QueryRouter -->|关系类查询| GraphQuerier
    ReasoningEngine -->|关系遍历/多跳| GraphQuerier
    GraphQuerier -->|遍历/路径查询| ReadAPI
```

#### GraphSyncer：写入流程

```mermaid
sequenceDiagram
    participant E as Extractor
    participant R as Entity Registry
    participant GS as GraphSyncer
    participant G as GraphStore

    Note over GS: 启动时：从本体加载 relation 声明<br/>注册 node label + edge type schema

    E->>R: ① 写入实体 (entity_id=E001)
    R-->>E: 写入成功

    E->>GS: ② 异步事件: entity_created(E001, VehicleTrim)
    
    GS->>GS: ③ 读取本体 → 确定该类型需要哪些关系
    GS->>G: ④ UPSERT node(label=VehicleTrim, id=hash(identity))
    G-->>GS: node_id = "node_vt_abc123"
    
    GS->>R: ⑤ 回写 graph_node_id
    
    GS->>GS: ⑥ 查找关系目标（如 belongs_to VehicleSeries）
    GS->>R: ⑦ 查询目标实体的 graph_node_id
    R-->>GS: target_node_id = "node_vs_xyz789"
    
    GS->>G: ⑧ UPSERT edge(from=node_vt_abc123, to=node_vs_xyz789, type=belongs_to)
    G-->>GS: edge_id

    Note over GS: 失败重试：指数退避，最多 3 次<br/>最终失败 → graph_node_id=NULL → 补偿检查器修复
```

#### GraphQuerier：查询流程

```mermaid
sequenceDiagram
    participant QR as Query Router
    participant GQ as GraphQuerier
    participant G as GraphStore
    participant R as Entity Registry

    QR->>GQ: ① 关系查询(entity_id=E001, relation=has_recall, depth=2)
    
    GQ->>R: ② 获取 graph_node_id (E001 → node_vt_abc123)
    R-->>GQ: graph_node_id

    GQ->>G: ③ TRAVERSE(start=node_vt_abc123, edge_type=has_recall, depth=2)
    G-->>GQ: 子图结果 [{node_id, label, props, edges}...]

    GQ->>GQ: ④ 提取结果节点的 entity_id 列表
    GQ->>R: ⑤ 批量获取实体结构化属性
    R-->>GQ: 实体详情列表

    GQ-->>QR: ⑥ 返回：关系路径 + 实体属性 + 图谱元数据
```

#### 图谱操作类型

| 操作 | 触发时机 | 调用方 | GraphStore API | 幂等性 |
|------|---------|--------|-------------|--------|
| 注册 Schema | 引擎启动 / 模型包热加载 | GraphSyncer | `PUT /schema/labels` | 是 |
| 创建节点 | 实体入库 | GraphSyncer | `PUT /nodes/{id}` (UPSERT) | 是 |
| 创建边 | 实体入库 + 关系目标已存在 | GraphSyncer | `PUT /edges/{id}` (UPSERT) | 是 |
| 更新节点属性 | 实体属性变更 | GraphSyncer | `PATCH /nodes/{id}/props` | 是 |
| 标记节点过期 | 实体过期 | GraphSyncer | `PATCH /nodes/{id}/props` (expired=true) | 是 |
| 邻居遍历 | 关系查询 | GraphQuerier | `GET /traverse` | 只读 |
| 路径查询 | 多跳推理 | GraphQuerier | `GET /paths` | 只读 |
| 子图匹配 | 模式匹配推理 | GraphQuerier | `POST /subgraph/match` | 只读 |

#### 关系发现与延迟建边

并非所有关系在实体入库时就能建立（目标实体可能尚未入库）：

```mermaid
graph LR
    subgraph 即时建边
        A1[实体 A 入库] --> Check1{目标 B<br/>已存在?}
        Check1 -->|是| Edge1[立即创建边]
    end

    subgraph 事件驱动补建 [事件驱动补建 — 秒级]
        Check1 -->|否| Pending[记录 pending_edge<br/>in Registry]
        B1[实体 B 入库] -->|触发事件| Scan[立即扫描 pending_edges<br/>目标=B]
        Scan --> Edge2[秒级补建边]
    end

    subgraph 兜底批量建边 [CronJob 兜底 — 10分钟]
        Cron[定时任务<br/>每 10 分钟] --> ScanNull[扫描遗漏的<br/>pending_edges]
        ScanNull --> Batch[批量补建]
    end
```

**事件驱动建边机制**：

```python
class EventDrivenEdgeBuilder:
    """新实体入库时立即消费 pending_edges，秒级拓扑修复"""

    async def on_entity_created(self, entity_id: str, entity_type: str, identity: dict):
        """Indexer 写入新实体后触发（同步调用，不走 CronJob）"""

        # ① 检查是否有 pending_edge 等待这个实体作为 target
        pending = await self.registry.query(
            "SELECT * FROM pending_edges WHERE target_identity = %s AND resolved_at IS NULL",
            json.dumps(identity)
        )

        if not pending:
            return

        # ② 逐条补建边
        for edge in pending:
            from_node_id = await self.registry.get_graph_node_id(edge.from_entity_id)
            to_node_id = await self.graphstore.upsert_node(entity_type, entity_id)

            await self.graphstore.upsert_edge(
                from_node=from_node_id,
                to_node=to_node_id,
                edge_type=edge.relation_type
            )

            # ③ 标记已解决
            await self.registry.execute(
                "UPDATE pending_edges SET resolved_at = NOW() WHERE id = %s",
                edge.id
            )
```

**两级策略对比**：

| 机制 | 触发时机 | 延迟 | 覆盖场景 |
|------|---------|------|---------|
| 事件驱动 | 新实体入库时同步触发 | 秒级 | 正常并发采集（99%） |
| CronJob 兜底 | 每 10 分钟 | 分钟级 | 事件丢失/异常恢复（1%） |

**pending_edge 记录**：

```sql
-- Entity Registry 中的 pending_edges 表
CREATE TABLE pending_edges (
    id          BIGINT PRIMARY KEY AUTO_INCREMENT,
    from_entity_id  VARCHAR(64) NOT NULL,
    relation_type   VARCHAR(64) NOT NULL,
    target_identity JSON NOT NULL,       -- 目标实体的 identity 字段值
    created_at      DATETIME DEFAULT NOW(),
    resolved_at     DATETIME NULL,
    INDEX idx_target (target_identity(255))
);
```

#### 图谱与推理引擎的协作

```
┌─────────────────────────────────────────────────────────────────┐
│                    Reasoning Engine                               │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  Planner (意图识别)                                              │
│    ├─ 关系类意图 → GraphQuerier                                  │
│    ├─ 属性类意图 → Registry                                      │
│    └─ 语义类意图 → RAGFlow                                       │
│                                                                   │
│  GraphQuerier 提供的推理能力：                                    │
│    ① 邻居遍历  — "比亚迪有哪些子品牌"                            │
│    ② 路径发现  — "A 和 B 之间有什么关联"                         │
│    ③ 模式匹配  — "哪些车型同时有召回且在售"                      │
│    ④ 聚合统计  — "召回最多的品牌 TOP5"                           │
│    ⑤ 反向遍历  — "这个召回影响了哪些车型"                        │
│                                                                   │
│  GraphQuerier 不做的事：                                          │
│    ✗ 不做语义理解（交给 LLM）                                    │
│    ✗ 不存储大段文本（交给 RAGFlow）                              │
│    ✗ 不做属性精确查询（交给 Registry SQL）                       │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

---

