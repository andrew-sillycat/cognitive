## 6. 技术决策记录 (ADR)

### [ADR-001] 任务队列选型：Celery + Redis

- **Status**: Accepted
- **Context**: 引擎需要分布式任务调度（定时 + 按需）、重试机制、优先级队列、Worker 水平扩展。日采集 1~10 万条，峰值并发约 50~200 个任务。
- **Decision**: 采用 Celery 5.x + Redis 作为 broker 和 result backend。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| Celery + Redis | 成熟稳定、Python 生态原生、支持定时/重试/优先级 | Redis 单点需 Sentinel | 中等吞吐、Python 技术栈 |
| Celery + RabbitMQ | 消息可靠性更高、支持复杂路由 | 运维复杂度高、资源占用大 | 高可靠性要求 |
| Dramatiq | 更轻量、API 更简洁 | 生态小、定时调度需额外组件 | 轻量级场景 |
| Temporal | 工作流编排强大、可视化好 | 重量级、学习曲线陡 | 复杂长流程编排 |

- **Consequences**:
  - ✅ 开发效率高，团队熟悉 Celery
  - ✅ 水平扩展简单（加 Worker 即可）
  - ⚠️ Redis 需配置持久化，避免任务丢失
  - 📋 后续如需 exactly-once 语义，考虑迁移到 RabbitMQ

---

### [ADR-002] 统一实体表设计：固定维度列 + JSON 扩展区

- **Status**: Accepted
- **Context**: 7+ 种实体类型，字段差异大（车型有 30+ 字段，召回只有 10 个）。需要支持快速新增字段而不做 DDL，同时保证高频维度的查询性能。
- **Decision**: 单表 `entity`，`props` JSON 列（永远固定）+ 由本体 `index_hint` 声明驱动的 ClickHouse 宽表查询加速（CDC 同步，部署时生成 DDL）。MySQL 不做运行时动态 DDL。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| 单表 dim + JSON | 无 DDL 扩展、统一查询接口、索引可控 | JSON 查询性能略低 | 多实体类型、字段频繁变化 |
| 每实体一张表 | 强类型、查询快 | DDL 频繁、表数量膨胀、代码重复 | 实体类型固定不变 |
| 纯 JSON/文档库 (MongoDB) | 极度灵活 | 关系查询弱、事务支持差 | 纯文档存储 |
| 图数据库 (Neo4j) | 关系查询强 | 运维复杂、生态小 | 关系密集型 |

- **Consequences**:
  - ✅ 新增实体类型零 DDL，只需写 YAML
  - ✅ 高频维度走索引，性能有保障
  - ⚠️ 复杂 JSON 查询需用虚拟列优化
  - 📋 属性变热门时，DBA 加虚拟列 + 索引即可

---

### [ADR-003] 本体外置为"模型包"，引擎行业无关

- **Status**: Accepted
- **Context**: 平台需要服务多个行业（汽车零售、房地产、医药等），不能为每个行业写一套引擎。需要验证"换配置即换行业"的可行性。
- **Decision**: 引擎代码不含任何业务逻辑。所有行业知识封装为"模型包"（ontology YAML + rules YAML + connector configs + seed data），通过 Registry 热加载。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| 模型包外置 + Registry 热加载 | 跨行业零代码切换、版本可控、可回滚 | 首次建模成本高（需领域专家） | 多行业平台 |
| 代码内硬编码实体 | 开发快、类型安全 | 换行业需改代码、无法热更新 | 单一行业 |
| 低代码配置平台 (UI) | 用户友好 | 开发成本高、灵活性受限于 UI | 面向非技术用户 |

- **Consequences**:
  - ✅ 新行业接入 = 编写模型包（2~3 周），不需要开发
  - ✅ 模型包可版本控制、灰度发布、回滚
  - ⚠️ 需要设计模型包的校验机制（防止无效配置上线）
  - 📋 Phase 1 交付汽车零售包 + 1 个验证行业包

---

### [ADR-004] 微服务拆分策略：按 Pipeline 阶段拆分

- **Status**: Accepted
- **Context**: 采集、提取、校验、入库四个阶段的资源特征不同（I/O 密集 vs CPU 密集），需要独立扩缩容。同时团队规模有限，不能过度拆分。
- **Decision**: 按 Pipeline 阶段拆分为 5 个服务：API + Scheduler + Crawler + Extractor + Indexer（Validator 合并到 Indexer）。

```mermaid
graph LR
    subgraph 独立部署单元
        A[Source API<br/>1 pod] 
        B[Scheduler<br/>1 pod]
        C[Crawler Workers<br/>3 pods]
        D[Extractor Workers<br/>2 pods]
        E[Indexer Workers<br/>2 pods]
    end
```

- **Consequences**:
  - ✅ Crawler 可独立扩容应对大量站点
  - ✅ Extractor 可独立配置 GPU 资源（LLM 调用）
  - ⚠️ 服务间通过 Redis MQ 解耦，需监控队列积压
  - 📋 初期可合并部署（单 docker-compose），生产环境再拆

---

### [ADR-005] 多模态存储联邦：Entity Registry + GraphStore + RAGFlow + OBS

- **Status**: Accepted
- **Context**: 实体的知识天然是多模态的——结构化属性（价格/参数）、关系（品牌→车型→配置）、非结构化文本（政策全文）、文件（视频/PDF）。没有单一存储能同时满足精确查询、关系推理、语义检索、文件溯源四种需求。
- **Decision**: 采用联邦存储架构。Entity Registry (MySQL) 作为统一关联层，持有每个实体在 GraphStore、RAGFlow、OBS 中的引用指针。Query Router 根据问题类型自动路由到对应存储。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| 联邦存储 + Entity Registry | 各系统做擅长的事、独立扩展、Agent 查询透明 | 跨系统一致性需补偿机制 | 多模态知识、多种查询模式 |
| 全部存 ES (结构化+向量+全文) | 单一系统、运维简单 | 关系推理弱、无图遍历能力 | 纯文档检索场景 |
| 全部存图数据库 | 关系推理强 | 向量检索弱、全文检索弱、文件管理无 | 关系密集型 |
| 数据湖 (Iceberg/Hudi) | 统一存储、支持时间旅行 | 查询延迟高、不适合在线服务 | 离线分析 |

- **Consequences**:
  - ✅ 精确查询走 Registry (ms 级)，关系推理走 GraphStore，语义检索走 RAGFlow，各取所长
  - ✅ 各存储独立扩展，互不影响
  - ✅ Agent 不需要知道数据在哪个系统，Query Router 透明路由
  - ⚠️ 写入需要异步扇出 + 最终一致性补偿（5 分钟检查周期）
  - ⚠️ 实体过期需要级联标记三个系统（不删除，仅状态屏蔽）
  - 📋 需要实现一致性检查器（ConsistencyChecker）作为独立后台任务

---

### [ADR-006] 三轨状态模型：lifecycle × quality × business

- **Status**: Accepted
- **Context**: 实体的 `status` 字段承载了三种不同语义：数据生命周期（过期/归档）、数据质量（可信/存疑）、业务含义（在售/停售）。混在一个字段里导致状态爆炸且语义模糊。
- **Decision**: 拆分为三轨独立状态。lifecycle_state（引擎控制，不开放）、quality_state（引擎+人工，行为可配置）、business_state（本体定义，完全开放）。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| 三轨独立状态 | 语义清晰、各自演进、开放性分级 | 查询需组合三个条件 | 多模态、多角色系统 |
| 单一 status 枚举 | 简单直接 | 状态爆炸（3×5×N 组合）、语义模糊 | 简单 CRUD |
| 状态机引擎（如 XState） | 可视化强、转换严格 | 过重、三轨交叉时配置复杂 | 复杂工作流 |
| 标签系统（多标签） | 极度灵活 | 无约束、难以做硬逻辑 | 内容管理 |

- **Consequences**:
  - ✅ lifecycle_state 引擎可硬编码优化（只查 active）
  - ✅ quality_state 支持审核工作流，Agent 可据此标注置信度
  - ✅ business_state 完全由本体定义，换行业零改动
  - ⚠️ 查询条件变为 `WHERE lifecycle_state = 'active' AND quality_state IN ('verified','unverified')`
  - 📋 需要在 Query Router 中封装三轨过滤逻辑，对 Agent 透明

---

### [ADR-007] 单层属性自描述 vs 双层分组模型

- **Status**: Accepted
- **Context**: 实体的属性来自不同来源、不同 Pipeline、不同刷新频率。需要决定是按"属性组"（PropertyGroup）分组管理，还是让每个属性自描述供给链路。双层模型（Aggregate + PropertyGroup）会产生交叉归属问题。
- **Decision**: 采用单层模型——每个属性自带 `source`、`pipeline`、`freshness`、`storage` 元数据。引擎按需投影出调度视图（相同三元组自动聚合为一个任务）。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| 单层属性自描述 + 引擎投影 | 无交叉、新增属性无需选组、引擎自动聚合 | 单个属性定义较长 | 多来源多模态 |
| PropertyGroup 分组 | 视觉上整齐、批量配置 | 属性归属交叉、新增属性需选组 | 来源和属性严格一一对应 |
| DDD Aggregate + PropertyGroup 双层 | 业务语义强 | 两层交叉、认知负担翻倍 | 传统业务系统 |

- **Consequences**:
  - ✅ 新增属性只需声明元数据，不需要决定"放哪个组"
  - ✅ 调度器自动按 `(source, pipeline, freshness)` 聚合，无需手动配置
  - ✅ 不同属性可以有完全不同的刷新频率和存储位置
  - ⚠️ 单个实体的 YAML 可能较长（属性多时）
  - 📋 可通过 YAML anchor/alias 复用相同的 source+pipeline 配置减少重复

---

### [ADR-008] 推理引擎：规则优先 + LLM 兜底的分层推理

- **Status**: Accepted
- **Context**: Agent 查询需要跨 4 个异构存储聚合实体属性并进行推理。推理场景从简单属性查询（<100ms）到复杂语义分析（2~5s）跨度大。需要在延迟、成本、准确性之间取得平衡。
- **Decision**: 采用分层推理架构——规则引擎处理确定性推理（资格判定、异常检测、关系遍历），LLM 处理语义推理（对比分析、政策解读）。规则优先，LLM 兜底。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| 规则优先 + LLM 兜底 | 确定性场景快且便宜、语义场景有 LLM 兜底 | 需维护两套推理路径 | 混合查询模式 |
| 全 LLM 推理 (RAG-only) | 实现简单、通用性强 | 延迟高、成本高、简单查询杀鸡用牛刀 | 纯语义场景 |
| 纯规则引擎 (Drools/RETE) | 确定性强、可审计 | 无法处理语义问题、规则维护成本高 | 金融/合规 |
| 知识图谱推理 (OWL/SPARQL) | 形式化推理能力强 | 学习曲线陡、不支持语义检索 | 学术/本体推理 |

- **Consequences**:
  - ✅ 80% 的查询（属性/关系/资格）走规则引擎，<300ms 响应
  - ✅ 20% 的复杂查询走 LLM，提供语义理解能力
  - ✅ 推理规则声明在本体 YAML 中，换行业零代码改动
  - ⚠️ 需要意图识别层判断走规则还是 LLM
  - 📋 Phase 1 先实现规则推理 + 单实体聚合，Phase 2 加入 LLM 语义推理

---

### [ADR-009] 数据飞轮：系统运行副产物构建行业微调数据集

- **Status**: Accepted
- **Context**: 通用 LLM 在行业垂直场景（提取、推理、问答）的准确率约 60~70%，需要行业微调提升到 90%+。但微调需要大量高质量标注数据，人工标注成本高且不可持续。
- **Decision**: 将系统运行的副产物（提取日志、审核记录、推理 trace、用户反馈）自动转化为训练数据集。通过质量门控（confidence≥0.8, verified, 多来源交叉）保证数据质量。实例数据是微调的核心燃料——本体定义 Schema，实例提供 ground truth。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| 运行副产物自动构建 | 零额外标注成本、数据量随运行自增长 | 冷启动期数据不足、需质量门控 | 持续运行的数据平台 |
| 纯人工标注 | 质量高、可控 | 成本高、不可持续、标注员需行业知识 | 一次性项目 |
| 合成数据 (LLM 生成) | 量大、快速 | 分布偏移、缺乏真实世界噪声 | 补充长尾场景 |
| 外购行业数据集 | 即买即用 | 贵、不匹配自有本体、更新滞后 | 快速验证 |

- **Consequences**:
  - ✅ 数据集随系统运行自动增长，边际成本趋近于零
  - ✅ 数据天然匹配自有本体和业务场景（无分布偏移）
  - ✅ 人工审核同时服务于质量保障和数据标注（一举两得）
  - ⚠️ 冷启动期（0~3 月）数据不足，需依赖通用 LLM
  - ⚠️ 需要 ClickHouse 存储运行日志，增加基础设施成本
  - 📋 Phase 1 只收集不微调，Phase 2 数据量达标后启动首次微调

---

### [ADR-010] 引入 Easy Dataset 作为独立数据集工作台

- **Status**: Accepted
- **Context**: 数据飞轮需要将引擎运行副产物加工为微调训练数据集。自建 Dataset Factory（collector/filter/formatter/exporter）开发成本高、缺少 GUI 标注界面、缺少 LLM 辅助 QA 生成能力。需要一个支持文档分块、问答生成、人工标注、多格式导出的数据集管理工具。
- **Decision**: 引入 Easy Dataset（开源，Next.js 14 + Prisma + SQLite）作为独立数据集工作台。dintal-harvest 引擎通过 API 推送高质量样本，数据运营在 Easy Dataset 中完成标注/QA 生成/质量评估，导出直接对接 LlamaFactory 微调。
- **Alternatives Considered**:

| 方案 | 优势 | 劣势 | 适用场景 |
|------|------|------|---------|
| Easy Dataset (独立工作台) | 开源免费、GUI 完善、内置 LLM QA 生成、直接对接 LlamaFactory、支持盲测评估 | SQLite 单机、无多租户、需 API 适配 | 中小团队、快速迭代 |
| 自建 Dataset Factory | 完全可控、深度集成 | 开发周期长（2~3 月）、缺 GUI、缺 QA 生成 | 大团队、特殊需求 |
| Label Studio | 标注功能强大、支持多种数据类型 | 不支持 LLM QA 生成、不支持 LlamaFactory 导出、偏通用标注 | 图像/NER 标注 |
| Argilla | Python 生态、支持 RLHF | 偏 NLP 标注、无文档分块能力 | RLHF/NLP 标注 |
| Langfuse Datasets (已有) | 已部署、与 Agent trace 天然集成 | 无文档分块、无 QA 生成、无 LlamaFactory 导出 | Agent 评估数据集 |

- **Consequences**:
  - ✅ 零开发即获得文档分块 + LLM QA 生成 + 人工标注 + 多格式导出全链路
  - ✅ 内置 LlamaFactory dataset_info.json 生成，微调零配置对接
  - ✅ 支持 Alpaca / ShareGPT / multilingual-thinking 三种主流格式
  - ✅ 内置盲测对比 + AI 评分，数据集质量可量化
  - ⚠️ SQLite 单机存储，大规模数据集（>100 万条）需考虑迁移 PostgreSQL
  - ⚠️ 无原生多租户，多行业需创建多个项目隔离
  - ⚠️ 需开发 Dataset Pusher 适配层（引擎格式 → Easy Dataset API）
  - 📋 Phase 1 手动上传文档 + 手动推送样本；Phase 2 开发自动推送 Pusher

### [ADR-011] 图数据库选型：弃用 GraphStore，选择纯开源图数据库

- **Status**: Accepted
- **Context**: 架构中的知识图谱组件（原名 "GraphStore"）需要支撑实体关系存储、多跳遍历、路径推理、子图匹配等能力。初始设计参考了开源项目 [safishamsi/graphify](https://github.com/safishamsi/graphify)，经源码分析后发现其定位与需求严重不匹配，需要重新选型。选型必须满足：**Apache 2.0 或同等宽松 License，完全免费，无商业版功能锁**。

#### GraphStore (safishamsi/graphify) 评估结论：不适用

**GraphStore 是什么**：AI 编码助手的 skill（Claude Code / Codex / Cursor），将代码目录转化为可查询的知识图谱，辅助开发者理解代码结构。

**核心缺陷（与 dintal-harvest 需求的差距）**：

| 缺陷 | 说明 | 影响 |
|------|------|------|
| **无运行时写入 API** | 所有 MCP 接口（query_graph/get_node/get_neighbors 等）均为只读，无 UPSERT/DELETE 端点 | 引擎无法实时推送实体到图谱 |
| **非服务化架构** | MCP stdio 协议（标准输入输出），不是 HTTP/gRPC 服务，无法被多个进程并发访问 | 无法作为共享图谱服务 |
| **纯文件存储** | 图谱存储为单个 `graph.json` 文件（NetworkX node-link 格式），无索引、无持久化引擎 | 万级实体即性能瓶颈，无法支撑生产负载 |
| **无 Schema 系统** | 节点只有 5 种 file_type（code/document/paper/image/concept），无自定义实体类型、无属性约束 | 无法映射本体声明的实体类型和关系类型 |
| **无多租户** | 单 graph.json 文件，无空间隔离 | 无法支持多行业/多模型包并行 |
| **无规则引擎** | 只做图遍历（BFS/DFS），不支持基于规则的推理 | 推理引擎的规则推理模式无法实现 |
| **无事务/一致性保障** | 文件读写无锁、无 WAL、无崩溃恢复 | 并发写入会导致数据丢失 |
| **面向代码符号** | 提取器基于 Tree-sitter AST，节点是函数/类/模块，边是 calls/imports/uses | 与业务实体（车型/政策/召回）完全不同的数据模型 |
| **离线批处理** | Pipeline 是 detect→extract→build→cluster→export，每次全量重建 | 无增量更新能力（build_merge 仅追加，不支持属性更新） |
| **查询返回纯文本** | MCP tool 输出是格式化文本（NODE ... EDGE ...），非结构化 JSON | 引擎无法程序化解析查询结果 |

**GraphStore 在 dintal 生态中的正确定位**：作为开发辅助工具，帮助开发者理解 dintal-harvest 自身的代码结构（`/graphify` skill），不参与业务运行时。

- **Decision**: 知识图谱组件采用 **两阶段演进策略**：Phase 1 使用 Neo4j Community 快速验证，Phase 2 迁移到 NebulaGraph 支撑多行业生产。引擎侧设计 `GraphAdapter` 抽象层，屏蔽底层切换。

- **Alternatives Considered**:

| 方案 | License | 优势 | 劣势 | 适用场景 |
|------|---------|------|------|---------|
| **FalkorDB** | SSPL → Apache 2.0 (v4.4+) | 基于 Redis 模块、GraphBLAS 稀疏矩阵加速（号称比 Neo4j 快 496x）、支持 openCypher、单容器部署、内置多租户（10K+ 图）、原生支持 LangChain/LlamaIndex 集成、内存占用极低 | 社区较新（RedisGraph 继承者）、生态不如 Neo4j 成熟、依赖 Redis 7+ | 高性能 GraphRAG、轻量部署、快速验证 |
| **NebulaGraph** | Apache 2.0 | 原生 Space 隔离（天然多租户）、强 Schema（Tag+EdgeType 与本体 YAML 对齐）、分布式架构（百万到十亿级）、中文社区活跃、国产团队维护 | 最少 3 容器（graphd+metad+storaged）、nGQL 与 Cypher 有差异（LLM 生成能力弱）、无 ACID 事务、学习曲线陡 | 多行业生产、大规模图谱、长期演进 |
| **Memgraph** | BSL → Apache 2.0 (3年后) | 兼容 Neo4j Bolt 协议 + Cypher 语法（可复用 neo4j-driver）、内存图数据库（极低延迟）、MAGE 图算法库、单容器部署、支持流式数据（Kafka/Pulsar） | BSL License（3 年后转 Apache 2.0）、内存限制（数据需全部放内存）、社区比 Neo4j 小 | 实时图分析、流式场景、需要 Cypher 兼容 |
| **Apache AGE (PG 扩展)** | Apache 2.0 | 零额外基础设施（PG 扩展）、ACID 事务、SQL+Cypher 混合查询、运维成本最低、Azure 官方支持 | openCypher 支持不完整（无 MERGE 部分变体）、深度遍历（>3 跳）性能差、社区小文档少、当前用 MySQL 非 PG | 已有 PG 且图谱需求简单 |
| **ArangoDB** | Apache 2.0 | 多模型（文档+图+KV 一体）、单容器部署、REST API 原生、AQL 表达力强 | 图查询性能不如原生图数据库、AQL 独有语言 LLM 生成能力弱、合并 Registry 会与 MySQL 架构冲突 | 想简化存储层（合并 Registry+图谱） |
| ~~Neo4j Community~~ | **GPLv3** ⚠️ | 生态最成熟、Cypher 标准、APOC 插件 | **GPLv3 传染性 License**、Community 版无多数据库/无集群/无在线备份、Enterprise 极贵（$65K+/年）、内存占用高 | ❌ 不推荐 — License 风险 |
| ~~GraphStore (safishamsi)~~ | MIT | 开源、零部署 | 非图数据库（见上方缺陷分析）、无写入 API、无 Schema、无服务化 | ❌ 不适用 — 仅代码理解辅助 |

- **Decision**: 知识图谱组件采用 **两阶段演进策略**：Phase 1 使用 **FalkorDB** 快速验证（单容器、Cypher 兼容、Apache 2.0），Phase 2 迁移到 **NebulaGraph** 支撑多行业生产（强 Schema、原生多租户、分布式）。引擎侧设计 `GraphAdapter` 抽象层，屏蔽底层切换。**明确排除 Neo4j**（GPLv3 传染性 License + Enterprise 版 $65K+/年）。

- **Consequences**:
  - ✅ FalkorDB 单容器 + Redis 模块，5 分钟启动，内存占用极低
  - ✅ FalkorDB 支持 openCypher，LLM 可动态生成图查询
  - ✅ FalkorDB 内置多租户（多图实例），单行业验证期即可隔离
  - ✅ FalkorDB 原生支持 LangChain/LlamaIndex，与 Agent 生态对接顺畅
  - ✅ GraphAdapter 抽象层使底层切换对引擎透明
  - ✅ Phase 2 NebulaGraph 的 Space 隔离天然对齐模型包多行业并行
  - ✅ NebulaGraph 强 Schema（Tag + EdgeType）与本体 YAML 的 entities/relations 声明一一映射
  - ✅ 全链路 Apache 2.0，无 License 风险
  - ⚠️ FalkorDB 社区较新（2023 年从 RedisGraph fork），长期稳定性待观察
  - ⚠️ Phase 1→2 迁移需 Cypher→nGQL 语法适配（差异约 20%）
  - ⚠️ NebulaGraph 最少 3 容器，运维复杂度高于 FalkorDB 单机
  - 📋 引擎侧实现 `GraphAdapter` 接口：`FalkorDBAdapter`（Phase 1）→ `NebulaAdapter`（Phase 2）
  - 📋 架构文档中 "GraphStore" 改为 "GraphStore"，表示通用图存储层
  - 📋 备选：如果 FalkorDB 稳定性不足，Phase 1 可切换为 Memgraph（Cypher 完全兼容，零迁移成本）

#### GraphAdapter 接口设计

```python
class GraphAdapter(ABC):
    """图存储抽象层 — 屏蔽底层图数据库差异"""

    # Schema 管理
    @abstractmethod
    def register_schema(self, entity_types: list[dict], relation_types: list[dict]) -> None: ...

    # 节点 CRUD
    @abstractmethod
    def upsert_node(self, node_type: str, node_id: str, props: dict) -> str: ...
    @abstractmethod
    def delete_node(self, node_id: str, cascade: bool = True) -> None: ...
    @abstractmethod
    def get_node(self, node_id: str) -> dict | None: ...

    # 边 CRUD
    @abstractmethod
    def upsert_edge(self, edge_type: str, from_id: str, to_id: str, props: dict) -> str: ...
    @abstractmethod
    def delete_edge(self, edge_id: str) -> None: ...

    # 遍历查询
    @abstractmethod
    def traverse(self, start_id: str, edge_type: str | None, direction: str, depth: int) -> list[dict]: ...
    @abstractmethod
    def shortest_path(self, from_id: str, to_id: str, max_hops: int = 6) -> list[dict]: ...
    @abstractmethod
    def match_pattern(self, pattern: dict) -> list[dict]: ...

    # 聚合
    @abstractmethod
    def count_by_type(self, node_type: str, filters: dict | None = None) -> int: ...
```

#### 演进路径

```mermaid
graph LR
    subgraph Phase 1 [Phase 1 — 验证期]
        FalkorDB[FalkorDB<br/>单容器 / openCypher<br/>Apache 2.0<br/>GraphBLAS 加速]
    end

    subgraph Phase 2 [Phase 2 — 生产期]
        Nebula[NebulaGraph<br/>3 容器 / nGQL<br/>Apache 2.0<br/>多行业并行]
    end

    subgraph 备选
        Memgraph[Memgraph<br/>单容器 / Cypher 完全兼容<br/>BSL→Apache 2.0]
    end

    subgraph 引擎侧
        Adapter[GraphAdapter<br/>抽象接口]
        FalkorImpl[FalkorDBAdapter]
        NebulaImpl[NebulaAdapter]
    end

    Adapter --> FalkorImpl
    Adapter --> NebulaImpl
    FalkorImpl --> FalkorDB
    NebulaImpl --> Nebula
    FalkorDB -.->|"稳定性不足时"| Memgraph

    FalkorDB -->|"触发条件:<br/>① 多行业并行<br/>② >500万节点<br/>③ 需要强 Schema"| Nebula
```

#### Phase 1 → Phase 2 迁移成本

| 维度 | 迁移工作 | 工作量 |
|------|---------|--------|
| 查询语法 | openCypher → nGQL（`MATCH` → `GO`/`FETCH`/`LOOKUP`） | 中（约 20% 语法差异） |
| Schema | FalkorDB 无强 Schema → NebulaGraph Tag+EdgeType 定义 | 低（本体 YAML 直接映射） |
| 数据迁移 | FalkorDB 导出 JSON/CSV → NebulaGraph Importer 导入 | 低（官方工具支持） |
| 驱动切换 | falkordb-py → nebula3-python | 低（GraphAdapter 已抽象） |
| 部署 | 单容器 → 3 容器 (docker-compose) | 低 |
| 多租户 | FalkorDB 多图 → NebulaGraph 多 Space | 低（均原生支持） |

#### FalkorDB 关键特性（Phase 1 选择理由）

| 特性 | 说明 |
|------|------|
| **GraphBLAS 加速** | 稀疏矩阵运算实现图遍历，比传统邻接表快数十倍 |
| **openCypher 兼容** | 支持 MATCH/CREATE/MERGE/DELETE/SET，LLM 可直接生成 |
| **多图实例** | 单 Redis 实例内创建多个独立图（`GRAPH.QUERY graph_name "..."`)，天然多租户 |
| **内存效率** | 稀疏矩阵存储，百万节点仅需 ~500MB（Neo4j 需 4-8GB） |
| **持久化** | 基于 Redis RDB/AOF，支持快照和增量持久化 |
| **Python 客户端** | `pip install falkordb`，API 简洁 |
| **Docker 部署** | `docker run -p 6379:6379 falkordb/falkordb` 即可 |
| **LLM 生态** | 内置 LangChain GraphCypherQAChain / LlamaIndex KnowledgeGraphIndex 支持 |

```python
# FalkorDB 使用示例 — 与 dintal-harvest 本体映射
from falkordb import FalkorDB

db = FalkorDB()
graph = db.select_graph("auto_retail")  # 按行业隔离

# 注册 Schema（本体映射）
graph.query("CREATE INDEX FOR (n:VehicleTrim) ON (n.entity_id)")
graph.query("CREATE INDEX FOR (n:VehicleRecall) ON (n.entity_id)")

# UPSERT 节点（GraphSyncer 调用）
graph.query("""
    MERGE (t:VehicleTrim {entity_id: $id})
    SET t.brand = $brand, t.model = $model, t.year = $year
""", params={"id": "E001", "brand": "比亚迪", "model": "汉EV", "year": 2024})

# UPSERT 边（关系建立）
graph.query("""
    MATCH (t:VehicleTrim {entity_id: $from_id})
    MATCH (r:VehicleRecall {entity_id: $to_id})
    MERGE (t)-[:HAS_RECALL {date: $date, severity: $severity}]->(r)
""", params={"from_id": "E001", "to_id": "R001", "date": "2024-03-15", "severity": "high"})

# 遍历查询（GraphQuerier 调用）
result = graph.query("""
    MATCH (t:VehicleTrim {brand: '比亚迪'})-[:HAS_RECALL]->(r:VehicleRecall)
    RETURN t.model, r.title, r.severity
""")
```

### [ADR-012] Redis 任务可靠性分级

- **Status**: Accepted
- **Context**: Redis 同时承担 Celery broker、分布式锁、热缓存、Pub/Sub 多个角色。不同任务类型对可靠性要求不同。
- **Decision**: 按任务类型分级，明确丢失容忍度和持久化策略。

| 任务类型 | 丢失可接受？ | 持久化方式 | 说明 |
|---------|:---:|---------|------|
| 周期采集 | ✅ | Redis broker（AOF） | 下轮可补偿 |
| 按需刷新 | ✅ | Redis lock + DB task 记录 | 可合并，不可无限重试 |
| 审核任务 | ❌ | MySQL 持久队列 | 不可丢，有 SLA |
| 模型包发布 | ❌ | MySQL workflow 表 | 不可丢，需审计 |
| 缓存/锁 | ✅ | Redis 内存（无持久化） | 丢失后自动重建 |

- **Consequences**:
  - ✅ 关键任务不依赖 Redis 持久化
  - ✅ Redis 抖动只影响采集调度，不影响审核和发布
  - 📋 审核任务和模型包发布走 MySQL 队列，Celery 只做 worker 调度

### [ADR-013] Elasticsearch 职责定位

- **Status**: Accepted
- **Context**: 系统已有 Registry（精确查询）、RAGFlow（语义检索）、GraphStore（关系遍历）。ES 的职责需要明确，避免成为第五套无明确边界的存储。
- **Decision**: **Phase 1 不引入 ES**。Registry MySQL JSON 列 + 虚拟列索引覆盖结构化查询；RAGFlow 覆盖语义检索。仅当以下条件满足时引入 ES：
  - 结构化全文搜索需求（跨字段模糊搜索）超出 MySQL LIKE 性能
  - 聚合统计需求（facet、histogram）超出 MySQL GROUP BY 性能
  - 实体数量超过 500 万且查询延迟不达标

- **Consequences**:
  - ✅ 减少一套存储的运维和一致性负担
  - ✅ 属性声明中的 `index_hint: virtual_column` 覆盖高频过滤场景
  - ⚠️ 如果未来引入 ES，需要在 Query Router 路由表中增加 ES 路径
  - 📋 服务职责表中删除 "Indexer 写 ES" 的表述

### [ADR-014] 审核工作台与 Easy Dataset 职责边界

- **Status**: Accepted
- **Context**: 两个系统都涉及"人工确认/修正"，容易职责混叠。
- **Decision**: 明确分工：

| 维度 | Review Workbench（审核工作台） | Easy Dataset（数据集工作台） |
|------|------|------|
| **目标** | 线上实体数据质量 | 训练数据集质量 |
| **时效** | 实时，有 SLA（2h~72h） | 离线，批量处理 |
| **输入** | 引擎自动触发的审核任务 | DatasetPusher 推送的 verified 样本 |
| **输出** | quality_state 变更（影响线上可见性） | 训练数据集版本（影响模型质量） |
| **用户** | 数据运营（审核员） | 数据运营（标注员）+ 平台架构师 |
| **数据流向** | 审核 verdict → 同时写入 Easy Dataset 作为训练样本 | 不回写 Registry |

- **Consequences**:
  - ✅ 数据运营不需要在两个工作台做同一类动作
  - ✅ 审核产出自动流入 Easy Dataset（单向数据流）
  - 📋 审核工作台的"修正"操作是 Easy Dataset 最高价值的训练数据来源

---

