# OAG 穿透与混合架构：为什么头部厂商都不拿“纯虚拟联邦”直接扛运行态本体

> 日期：2026-12-30
> 架构映射：
> - 原则与边界：[01-事实消费-读模型与存储边界.md](../../core/docs/architecture/02-数据管道/01-事实消费-读模型与存储边界.md)、[04-事实入库-写入规则.md](../../core/docs/architecture/02-数据管道/04-事实入库-写入规则.md)、[supabase-cypherlite.md](../../core/docs/architecture/technical/supabase-cypherlite.md)、[17-Ontology-Core职责与公共接口.md](../../core/docs/architecture/05-本体/17-Ontology-Core职责与公共接口.md)
> - 代码基线：[core/ontology/schema/types.go](../../core/ontology/schema/types.go)（`CarrierInline` / `CarrierRef` / `CarrierQuery`、`StorageBindingDef`）、[core/ontology/oag/federation.go](../../core/ontology/oag/federation.go)（`FederatedQueryPlan`、`FeatureResolver`）、[core/ontology/oag/traverse.go](../../core/ontology/oag/traverse.go)、[core/ontology/modelcheck/federation_checks.go](../../core/ontology/modelcheck/federation_checks.go)
> - 研究口径：基于截至 2026-12-30 的各厂商官方公开文档、架构指南与开源仓库契约，未在商业闭源租户内做压测；下文严格区分**公开契约/可观测事实**、**技术推断与失效边界**及**对 Cognitive 的架构建议**，本轮不修改 `core/` 与 `solutions/` 代码或功能台账。
>
> **核心结论**：纵观 Palantir、Databricks、Snowflake、Salesforce、Stardog/Ontop、Glean 与蚂蚁 OpenSPG/KAG 七套代表性体系，**没有任何一家厂商用“数据库层零拷贝联邦（FDW / OBDA SQL 直查）”直接充当运行态本体（Operational Ontology）的主脊**。行业演进高度收敛于同一条铁律：**主身份、关系图、权限锚点与受控变更（Action Overlay）必须物化在低延迟操作型主库；“穿透”被严格限制在按主键受控挂载的外部特征/实时 API 工具层；“混合检索”则普遍收拢为同一权限边界内的“词法 + 向量 + 图结构双向互索引”，消灭孤立向量库双写税。**

---

## 1. 要做的架构决策与问题起源

在对公授信尽调、风险监测与企业业务操作系统场景下，Cognitive 的 OAG（Ontology-Augmented Generation / 对象增强图检索）面临两个核心追问：

1. **穿透（Zero-Copy Pass-through / Federation）怎么做、做到哪一层？**
   银行与大型企业已有核心信贷库、数仓宽表（StarRocks / ClickHouse / Iceberg）、实时外部接口（工商、司法涉诉、征信、押品行情）与海量流水时序。OAG 能否不搬数据直接穿透查询？该用数据库层 `Supabase Wrappers (FDW)`，还是应用内核层 `Go FeatureResolver`，还是引入独立联邦查询引擎？
2. **混合（Hybrid Assembly & Hybrid Retrieval）怎么做？**
   - **数据混合装配**：同一个业务对象（如 `CreditFacility` 或 `Organization`），一部分属性是已核实的平台内联事实（含人工修订与审批状态），另一部分属性来自外部数仓指标或实时接口，如何在同一视图里安全拼装、过滤与降级？
   - **多模态混合检索**：精确编码/企业全称匹配（Lexical）、长文本语义召回（Vector）与多跳股权/担保穿透（Graph + Decimal 精确计算）如何融合，且不破坏案件权限与证据溯源？

---

## 2. 第一性分析：为什么“分析型零拷贝穿透”与“运行态本体”天然冲突

许多架构误区源于把 **BI/湖仓联邦查询** 与 **Operational Ontology（可交互、可推理、可写回的业务本体）** 混为一谈。两者受四条完全相反的物理与治理不变量支配：

| 核心不变量 | BI / 数据湖联邦直查 | 运行态本体与 Agent OAG（如授信尽调/审批） | 纯虚拟穿透（FDW / OBDA）的失效点 |
|---|---|---|---|
| **1. 延迟放大律** | 单次报表容忍 2~15 秒扫描 | 页面 360 视图、多跳图探索与 Agent 单步工具调用需 **50~300ms** | 一笔 3 跳关联担保核查若每跳触发一次跨网远程 SQL，尾部抖动呈乘法放大，直接拖垮会话 |
| **2. 读写叠加（Action Overlay）** | 只读消费源表，不回写业务状态 | 人工采信、风险缓释提案、缺口开关必须与源数据在**同一主键上原子叠加（Read-Your-Writes）** | 外部只读视图无法承载本平台未落外部库的修订日志、乐观锁版本与幂等回执 |
| **3. 细粒度权限与安全标记** | 粗粒度库表账号或离线脱敏 | 必须同时满足**租户、案件参与人、对象行级策略、属性列级策略与质量状态（`verified`）** | 外部数仓的库表权限无法自动映射为案件级/岗位级 ACL；跨源过滤极易在未下推时发生内存侧越权或全表拉取 |
| **4. 时点可重放与评测隔离** | 总是看源库“此刻最新值” | 审批签封、事后审计与 Evals 反事实评测要求**锁住决策当时的事实快照与沙箱分支（Overlay）** | 直接穿透生产动表会导致昨天通过的审批或评测用例今天无法重现 |

正是这四条硬约束，迫使所有头部厂商在“物化”与“穿透”之间划出了清晰的楚河汉界。

---

## 3. Palantir Foundry 深度拆解：主脊必入 OSv2，穿透严格走四条专用通道

市场宣传常将 Palantir 的 `Virtual Tables` 误读为“本体对象已经不需要入库索引，可以直接零拷贝建在外部数仓上”。核查 Palantir Foundry 官方架构文档后，其真实工程分层如下：

### 3.1 本体主脊与列级多源混合（MDO）：在 `Funnel → OSv2` 索引层预拼装，而非查询时跨库 Join

- **【公开契约】`Object Storage v2 (OSv2)` 与 `Object Data Funnel`**：
  - 根据 [Object indexing overview](https://palantir.com/docs/foundry/object-indexing/overview/) 与 [Data restrictions](https://palantir.com/docs/foundry/object-indexing/data-restrictions/)，支撑 Workshop、Object Explorer、Search Around 关系跳转与 Actions 的对象类型，其底层数据由微服务 **Object Data Funnel（Funnel）** 校验主键唯一性与类型一致性后，**增量索引至专用对象存储层 `OSv2`**（取代早期单表限制较多的 Phonograph / OSv1）。
  - 用户执行 **Action** 产生的对象编辑（User Edits）直接发往 Funnel 并实时写入 `OSv2` 活跃索引，由 `OSv2` 维护事务偏移量（transactional offsets）保证后续查询立即读到最新人工修改，随后再异步刷回持久化数据集（见 [How edits are applied](https://palantir.com/docs/foundry/object-edits/how-edits-applied/)；另可对照专利 [US12417240B2 与 US12670204B2 技术洞察](../competitors/palantir/技术洞察.md)）。
- **【公开契约】多数据源对象（`Multi-datasource Object Types, MDO`）的真实边界**：
  - 根据 [Multi-datasource objects](https://palantir.com/docs/foundry/object-permissioning/multi-datasource-objects/)，OSv2 独家支持 **按列拼装的多数据源对象（Column-wise MDO）**——同一个对象类型（例如“企业”或“设备”）的不同属性列可以来自不同的 Foundry 数据集或受限视图（Restricted Views），按共享主键对齐，主要解决**跨部门分列治理与列级权限隔离（Column-level security）**。
  - **三项硬限制（公开文档明示）**：① 单个 MDO 最多同步 **70 个**底层数据源到对象存储；② 仅支持 Foundry 数据集与受限视图，**不支持与流式数据源（Streaming object types）混用**；③ 行级合并（Row-wise union）不在 MDO 做，须在上游用受限视图完成。
- **【技术推断】**：Palantir 的“多源混合对象”本质是 **Write-time / Index-time Materialized Stitching（写入/索引期增量缝合）**，绝非在前端每次读对象时去 10 个外部异构数据库做实时分布式 SQL Join。

### 3.2 `Virtual Tables` 的真实位置：管道层零拷贝下推，而非绕开 OSv2 承载运行态交易

- **【公开契约】**：根据 [Virtual tables](https://palantir.com/docs/foundry/data-integration/virtual-tables/)，虚拟表是指向外部平台（Snowflake、Databricks、BigQuery 或云存储上的 Apache Iceberg）的零拷贝引用，支持在 Pipeline Builder、Contour 分析与代码仓库中做 **计算下推（Compute Pushdown）**，无需把原始海量明细全量复制进 Foundry 数据集；虚拟表的是否支持分支等高级特性完全取决于外部源（例如 Iceberg 原生表支持，普通外部库不会因注册为虚拟表而自动获得事务分支能力）。
- **【公开契约】与时序/本体的衔接**：如 [Time series syncs](https://palantir.com/docs/foundry/time-series/time-series-syncs/) 所示，若原始遥测/流水表通过 Virtual Table 挂在外部数仓，要成为本体对象上毫秒级可交互的时序属性（TSP），标准路径仍是：由 Pipeline Builder 读取虚拟表（将粗过滤/聚合下推给外部数仓）→ 产出标准三元组（`seriesId`, `timestamp`, `value`）→ 经 `Time Series Sync` 建立专用投影索引，而本体对象主表仅保存轻量的 `seriesId` 字符串属性。
- **【技术推断】**：`Virtual Tables` 解决的是 **“不搬运 TB/PB 原始底座表”**，而不是取消 `OSv2` 运行态对象索引。

### 3.3 真正的实时外部穿透：`Data Connection Webhooks` + `External Functions` / `Compute Modules`

当业务确实需要“此刻不落盘直查外部系统实时状态”或“动作提交时同步改外部 ERP/核心系统”时，Palantir 走的是**受控函数与 Webhook 通道**：

- **【公开契约】实时读穿透与逻辑编排**：根据 [External functions](https://palantir.com/docs/foundry/data-connection/external-functions/)，管理员先在 Data Connection 配置外部 REST API 源（统一托管域名白名单、网络出口策略 Egress Policy、凭据与限流），再将其导入 TypeScript/Python Functions 仓库。应用（如 Workshop）或 OSDK 可按需调用该函数，实时拉取外部系统瞬态数据（Ephemeral read-only queries）直接渲染或参与计算，无需落为批处理数据集。复杂长驻推理或私有协议容器则通过 [Compute Modules](https://palantir.com/docs/foundry/compute-modules/overview/) 托管。
- **【公开契约】实时写穿透的两种事务契约**：根据 [Action webhooks](https://palantir.com/docs/foundry/action-types/webhooks/)，Action 绑定外部调用时明确拆为两类：
  1. **`Writeback Webhook`（前置同步写回）**：在本体对象变更正式提交**之前**同步调用外部接口；**一旦外部系统报错，整笔 Action 中止，本体不产生虚假落账**（但注意：若外部成功而后续环节极端故障，跨系统仍需幂等键与补偿机制，平台不承诺跨外部 REST 的两阶段分布式回滚）。
  2. **`Side Effect Webhook`（后置异步副作用）**：在本体编辑提交成功**之后**异步触发，用于发通知或下游触发，不阻塞主事务。

### 3.4 OAG 混合检索：`OSv2` 原生向量属性 + 对象集过滤 + 图跳转

- **【公开契约】**：在官方 [Ontology-Augmented Generation (OAG)](https://palantir.com/docs/foundry/ontology/ontology-augmented-generation/) 架构下，Palantir 没有外挂一套脱离权限体系的裸向量库，而是在对象类型（常为与主业务对象建立 Link 的文档切片 `Chunk` 对象或主对象自身）上定义 **`Vector` 基础类型属性**，同样经 Funnel 索引进入 `OSv2`。
- 查询时通过 `Objects.search()` 或 Workshop KNN 对象集，在**同一个对象权限上下文**中串联：结构化属性过滤 → `nearestNeighbors`（KNN 向量召回）→ `orderByRelevance()` → `Search Around` 沿本体关系跳转到关联业务对象、规则函数与可执行 Action；批量分析侧另提供 [Ontology SQL](https://palantir.com/docs/foundry/sql-warehousing/ontology-sql/) 将 Spark SQL 映射到本体对象与关系。

---

## 4. 横向对标：五大流派厂商如何解决“穿透”与“混合”

把视野从 Palantir 扩展到整个企业数据与 AI 基础设施市场，可以清晰看到五种代表性流派的真实取舍与踩坑教训：

| 流派与代表厂商 | 核心穿透机制 | 核心物化/加速机制 | 混合检索（词法+向量+图）方式 | 官方已验证的硬边界与踩坑教训 |
|---|---|---|---|---|
| **1. 湖仓巨头反向补操作库**<br>Databricks | `Unity Catalog Lakehouse Federation`（跨库 SQL 与 Join 下推） | 废弃旧版 Online Tables，新建 **`Lakebase`（托管操作型 Postgres）+ `Synced Tables`** | Vector Search（绑定 Delta CDF）+ AI/BI Genie 语义视图 | 联邦 Join 下推对 PG/MySQL/Oracle 仍处 Public Preview，且**子分支含 `LIMIT` / `OFFSET` / `AGGREGATE` 即无法下推**；证明湖仓引擎扛不住毫秒级业务点查与事务，必须往 Postgres 同步热工作集（连续同步最低间隔 **15s**，单表占最多 16 个 PG 连接） |
| **2. 云数仓内置行存与同擎混检**<br>Snowflake | `Apache Iceberg` 开放表零拷贝 + 外部表 | **`Hybrid Tables`（Unistore 行存事务引擎）** 与列存同库共存 | **`Cortex Search`**：同一服务并发跑 `TEXT INDEXES`（词法）+ `VECTOR INDEXES`（向量）+ 语义重排 | 为解决业务应用点读写与 RAG 同步税，直接在平台内补齐行存 ACID 表与“词法+向量+重排”一体化引擎，明确拒绝外挂独立向量库 |
| **3. 纯语义虚拟化（OBDA）**<br>Stardog / 开源 Ontop | `Virtual Graphs` / W3C `R2RML`：将 SPARQL 本体查询实时改写为源库 SQL 下推 | **Stardog 12 废弃虚拟图分布式缓存**，官方改推 `virtual import` 本地物化 | 图遍历 + 向量/全文扩展（虚拟图全文下推受限） | **纯虚拟本体的教科书级天花板**：① 多跳路径触发 `UNION + JOIN`（UCQ）爆炸与宽表数十次自连接；② 映射含 `GROUP BY`/窗口函数即退化为黑盒视图阻断下推；③ 跨源 Join 退化为内存拉取；④ **纯只读，无法支持 Action 编辑叠加** |
| **4. CRM + Agent 数据面**<br>Salesforce Data Cloud | `Zero-Copy Data Federation`（直查 Snowflake / Databricks / BigQuery） | **`Data Graphs`**（将主对象与子关系预物化为扁平 JSON 供 `Agentforce` 毫秒读取） | Data Cloud Vector Database + Hybrid Search + Data Graphs | **Agent 直连零拷贝的典型反例**：直查外部仓导致对话首字延迟（TTFT）劣化、跨云流量与扫描行计费激增、外部库 RLS 不自动继承；物化 `Data Graphs` 虽救了延迟，但 Schema 固化不可删字段、单租户上限约 25 张图 |
| **5. AI 搜索代理 & 领域推理图谱**<br>Glean & 蚂蚁 OpenSPG/KAG | **Glean `Live Access`**：仅对高变动实时状态或写操作在工具调用时走实时 REST API | **Glean `Indexed Access`**：预抓取内容、协作图与源系统 ACL 镜像入库；**KAG**：强 Schema 知识图物化 | **Glean**：查询时强制 ACL 过滤的词法+向量混检；**KAG**：**图节点 ↔ 原文证据块双向互索引** + `Logical Form Solver` | Glean 证明“检索与权限索引必须预物化，实时穿透只做点状 Tool API”；OpenSPG/KAG 证明严肃金融/法律场景必须靠 **Schema 约束图 + 符号逻辑算子 + 证据原文互索引** 克服纯向量 RAG 与无约束 GraphRAG 的幻觉 |

### 关键一手出处核对

1. **Databricks 联邦下推限制与 Lakebase 演进**：
   - [Lakehouse Federation performance recommendations](https://docs.databricks.com/gcp/en/query-federation/performance-recommendations) 明确列出：不匹配的远程函数（如特定方言表达式）无法下推；Join Pushdown 仅支持 `INNER` / `LEFT OUTER` / `RIGHT OUTER`，且 Join 节点下方任何子分支只要出现 `LIMIT`、`OFFSET` 或 `AGGREGATE`，Join 下推立即失效并回退本地计算。
   - [Lakebase Postgres 同步机制](https://www.databricks.com/blog/practical-guide-cost-optimization-lakebase-postgres) 印证了湖仓厂商对低延迟业务底座的妥协：必须依赖 Delta Change Data Feed 将缩减后的工作集物化到托管 Postgres（`Lakebase`），连续模式最低同步周期 15 秒，单 CU 吞吐约 150 行/秒（快照模式约 2,000 行/秒）。
2. **Snowflake 同库行存与同擎混合检索**：
   - [Hybrid Tables](https://docs.snowflake.com/en/user-guide/tables-hybrid) 用行存引擎承接主键点查、唯一约束与行锁事务，异步同步列存供分析；[Cortex Search](https://www.snowflake.com/en/blog/engineering/cortex-search-and-retrieval-enterprise-ai/) 在同一张表/Iceberg 视图上同时执行词法匹配（精准命中代码、编号、专有名词）与向量召回并做语义重排。
3. **Stardog 与 Ontop 的虚拟图边界**：
   - [Stardog Virtual Graphs](https://docs.stardog.com/virtual-graphs/) 与 [Cache Management 废弃说明](https://docs.stardog.com/high-availability-cluster/operating-the-cluster/cache-management) 显示：跨源 `Service Joins` 或本地图与虚拟图混查难以整体下推；**Stardog 12 起正式弃用旧版虚拟图缓存组件**，要求对延迟敏感的数据直接物化入图。
   - 开源标准引擎 [Ontop Mapping Language](https://ontop-vkg.org/guide/advanced/mapping-language.html) 同样证明：R2RML 映射若包含复杂 SQL 聚合或缺少显式主外键约束声明，优化器无法消解冗余自连接，多跳展开极易冲垮源数据库查询计划器。
4. **Salesforce、Glean 与 OpenSPG/KAG**：
   - [Salesforce Data 360 Interoperability Architecture Guide](https://architect.salesforce.com/docs/architect/decision-guides/guide/data-360-interoperability.html) 区分了零拷贝联邦与本地摄取/加速的适用边界，指出高频对话式交互必须规避跨网联邦长尾延迟与重复扫描计费。
   - [Glean Connectors Architecture](https://docs.glean.com/connectors/about) 明确将预抓取 ACL 镜像索引（Indexed）与查询时实时 API 拉取（Live）双轨分离。
   - [OpenSPG / KAG 开源架构](https://github.com/openspg/kag) 提出 **Knowledge & Chunk Mutual Indexing（知识节点与原文切片双向互索引）** 与 **Logical Form-guided Hybrid Solver**，将符号图游走、精确数值推理与向量检索统一到同一求解计划中。

---

## 5. 对照 Cognitive 现状：我们的底座选型恰在收敛点上，缺口在哪？

核查本地 `core/` 代码与运行环境（`supabase/postgres:17.6.1.136` + `CypherLite`），Cognitive **不需要推翻现有存储底座**，原因有三：

1. **主脊选型与行业终局完全一致（已实现）**：
   - Cognitive 采用 **Supabase PostgreSQL（中心模式 `cognitive` / `credit_dd` 私有 Schema）+ SQLite（单机模式）** 作为权威操作账本，配合嵌入式原生图引擎 **`CypherLite`** 与 Go 十进制精确算子执行多跳穿透、股权计算与互保环检测（见 [supabase-cypherlite.md](../../core/docs/architecture/technical/supabase-cypherlite.md) 与 [oag/traverse.go](../../core/ontology/oag/traverse.go)）。这恰恰是 Databricks 新建 `Lakebase`、Snowflake 补齐 `Hybrid Tables` 想要达到的操作型事务底座。
2. **属性级联邦路由与降级契约已在内核就位（已实现内核骨架，待接生产适配器）**：
   - [schema/types.go](../../core/ontology/schema/types.go) 已定义 `CarrierInline`（内联事实）、`CarrierRef`（外部引用指针）与 `CarrierQuery`（查询时联邦解析），且 `StorageBindingDef.ValidateDeploymentNeutral()` 已强制拦截任何 URL、IP、账号密码混入本体模型包。
   - [oag/federation.go](../../core/ontology/oag/federation.go) 已实现完整的两步计划器 `BuildQueryPlan`（`PlanStepRegistry` 读权威账本 + `PlanStepBinding` 调 `FeatureResolver.Resolve`），具备按 `MatchedObjectIDs` 求谓词交集，以及按 `PartialAllowWithWarnings` / `PartialRequireComplete` 控制外部源故障降级或硬阻断的能力。
   - **当前真实缺口**：生产进程尚未注册具体的外部 `FeatureResolver` 实现（如 REST/Webhook 连接器、外部只读 SQL 批查连接器），前端本体与数据连接界面也尚未开放属性级 `carrier: query` 绑定配置与超时/缓存策略。
3. **混合检索预装扩展齐全，但运行时双路召回尚未接线（部分已声明，待实现运行时）**：
   - 本机及标准 `supabase/postgres:17.6.1.136` 容器已预装 **`vector 0.8.2`（pgvector HNSW）**、**`pgroonga 3.2.5`（原生支持中文词法与全文索引）**、**`wrappers 0.6.1`（含 Postgres/MySQL/ClickHouse/DuckDB/Iceberg/S3/BigQuery/Wasm 等 18 类 FDW）**、**`supabase_vault 0.3.1`** 与 **`pg_cron 1.6.4`**。
   - [01-事实消费-读模型与存储边界.md](../../core/docs/architecture/02-数据管道/01-事实消费-读模型与存储边界.md) §8.5.2 已明确规定“向量/混合召回只返回候选 ID，必须回 OAG Registry 校验 `tenant_id`、`quality_state`、案件权限与 `provenance`”的两段式铁律，但尚未在 Go 存储层落地 `pgroonga + pgvector` 融合查询。

### 为什么不能直接拿 `Supabase Wrappers (FDW)` 充当 OAG 运行态穿透层？

虽然 Supabase 镜像自带 `wrappers 0.6.1`，但经核查 [Supabase Wrappers 官方文档](https://supabase.com/docs/guides/database/extensions/wrappers/bigquery) 与 Cognitive 双库架构约束，**绝不能把 FDW 外部表直接放进 OAG 在线查询热路径**：

1. **备份炸弹（官方明示限制）**：Supabase 官方文档明确警告——*“Materialized views using these foreign tables may fail during logical backups (`pg_dump`)”*（引用 FDW 外部表的物化视图在 `pg_dump` 逻辑备份时可能直接失败），威胁核心账本灾备。
2. **连接池级联雪崩**：FDW 在 Postgres 工作进程内同步阻塞执行远程 I/O；一旦外部数仓或第三方 API 变慢，会迅速占满 Cognitive 事务连接池，拖死正常的审批 Action 与案卷写入。
3. **下推黑盒与双库契约破坏**：复杂过滤未命中 FDW 下推规则时会静默退化为拉全表回 PG 内存过滤；且 `standalone` 单机模式使用 SQLite，根本没有 Supabase FDW，直接依赖 FDW 会破坏 `Ontology Core` 单机与中心一致的核心契约。

---

## 6. 决策矩阵：三条可选路线对比与推荐架构

### 6.1 三条候选技术路线

| 评估维度 | 路线 A：数据库层虚拟穿透<br>（重度依赖 `Supabase Wrappers FDW` 直连外部源） | 路线 B：全量重物化入库<br>（禁止查询时穿透，所有外部数据一律先跑 ETL 落主库） | 路线 C（推荐）：主脊物化 + Go `FeatureResolver` 受控轻穿透 + 同库三路混合检索 |
|---|---|---|---|
| **多跳图与审批事务性能** | 差（外部抖动直接传染主库事务池） | 极高（纯本地读取） | **极高**（主脊与关系图 100% 本地毫秒级，外部慢源隔离在独立 Go 协程池并可超时降级） |
| **Action 编辑叠加与权限安全** | 难以与外部只读行原子合并，RLS 易漏 | 完整支持 | **完整支持**（身份锚点与权限均由主脊 Registry 裁决，外部特征仅按获准 `ObjectIDs` 挂载） |
| **实时外部状态获取（征信/行情/ERP）** | 脆弱（Wasm REST FDW 无熔断与快照固化） | 差（分钟/小时级批延迟，且高频轮询撑爆主库） | **优秀**（按需点查 + 短 TTL 软缓存 + 审批/封签时刻一键固化为证据快照） |
| **单机 SQLite / 中心 Supabase 双模一致** | ❌ 破坏（SQLite 无此能力） | ✅ 一致 | **✅ 100% 一致**（`FeatureResolver` 与两段式召回均收敛在 Go `Ontology Core` 接口层） |
| **备份安全与运维复杂度** | ❌ 存在 `pg_dump` 备份失败隐患 | 中（需维护大量同步管道与宽表） | **高安全、低冗余**（不污染 PG 逻辑备份，也不新引入独立向量库或 Trino 集群） |

### 6.2 推荐的 Cognitive OAG“铁三角”目标架构

```text
                       页面 / 场景视图 / AIP Logic / Agent Harness
                                           │
                                           ▼
                      ┌─────────────────────────────────────────┐
                      │         Ontology Core · OAG 服务         │
                      │  权限裁决 · 版本锚定 · 两步联邦计划器     │
                      └───────┬─────────────────────────┬───────┘
                              │                         │
         ① 候选召回与主脊精算（同库事务边界）              │ ② 按获准 ObjectIDs 受控轻穿透（独立熔断池）
                              ▼                         ▼
        ┌───────────────────────────────────┐   ┌───────────────────────────────┐
        │   权威主脊 + 同库混合检索投影       │   │  Go FeatureResolver 连接器层   │
        │  Supabase (Server) / SQLite (Edge)│   │  (carrier: query / ref)       │
        │                                   │   │                               │
        │  • Registry 主身份 / 内联事实      │   │  • REST / Webhook 实时状态连接器│
        │  • Action 修订叠加 / FactProvenance│   │  • 外部数仓只读 SQL 批查连接器  │
        │  • pgroonga 词法 + pgvector 向量   │   │  • 对象存储原件 / 时序窗口连接器│
        │    (RRF 融合 → 回主脊验权与质量)   │   │                               │
        │  • CypherLite 多跳图 + Decimal 算子│   │  护栏：WHERE id IN (?) 批查    │
        └───────────────────────────────────┘   │       超时熔断 · TTL 软缓存    │
                         ▲                      │       签封/评测时固化证据快照   │
                         │                      └───────────────────────────────┘
                         │ ③ 准入同步侧（离线/准实时入图，非在线热路径）
                         ┴───────────────────────────────────────────────────────
                           CDC / ETL / OpenLineage 水位 / 可选 pg_cron 轻量拉取
```

### 6.3 落地时的四条硬工程护栏（`[proposed]` 实施约束）

1. **只允许“主脊先行、按主键批查挂载”，禁止“无锚点跨外部库大海捞针”**：
   - `FeatureResolver` 只接收经主脊鉴权和首轮过滤后的有限 `ObjectIDs`（例如单批上限 `<= 200` 个实体主键，转成参数化 `WHERE ext_key IN ($1, ...)` 或批量 API 请求），不允许外部连接器在没有主脊身份锚点的情况下做全表扫描。
2. **独立超时预算、熔断与显式部分结果标记**：
   - 在 Go 连接器层配置独立 HTTP/DB 连接池、单步超时（如 `800ms`）与并发上限：
     - 探索浏览态默认 `PartialAllowWithWarnings`：外部源超时仍返回主脊事实，将 `BusinessObjectView.Partial = true` 并下发 `feature_resolve_failed` 警告与数据时效水印；
     - 规则门禁、审批提交与红线校验强制 `PartialRequireComplete`：外部必查特征不可达时直接阻断，绝不把“没查回来”当成“0 风险”。
3. **审批签封与评测的“穿透值转快照”（Snapshot Pinning）**：
   - 借鉴 Palantir Evals 模拟隔离与我们自己的封签机制：当某次实时穿透读取的外部指标（如“当日核心系统敞口余额”或“实时涉诉计数”）被用于正式采信、风险签批或评测回归集录制时，必须将该次返回的原始载荷写入 `FactProvenance` 证据链固化，保证事后 100% 可重放、可审计。
4. **同库三路混合检索（消灭独立向量库）**：
   - 中心模式直接在 Supabase 内使用独立的 `oag_search_chunks` 可重建投影表（携带 `tenant_id`、`object_id`、`relation_id`、`provenance_ref`、`pgroonga` 全文索引与 `pgvector` HNSW 索引；单机模式退化为 SQLite FTS5 + 轻量向量/词法检索）。
   - 执行 **RRF（Reciprocal Rank Fusion）词法+向量混合召回 → 回 Registry 过滤权限与 `quality_state in (verified, allowed)` → 送入 `CypherLite` 展开关联子图**，对齐 Snowflake Cortex Search 与蚂蚁 KAG 双向互索引的最佳实践。

---

## 7. 建模判断准则（`if ... then ...` Checklist）

后续业务建模师与研发在决定一个字段/数据源用“物化”还是“穿透”时，按以下 6 条规则机械裁决：

1. **`if` 该字段是对象主键、外键关系端点、权限裁决依据，或参与 `CypherLite` 多跳图遍历**
   → **`then` 必须物化为 `carrier: inline`**（经数据入图管道进入 Registry，并由 `业务脉络` 监控 OpenLineage 水位）。严禁做成查询时穿透。
2. **`if` 该字段允许被平台 `Action` 修改、人工采信覆盖、提案纠偏或进入 `Log Object Type` 状态留痕**
   → **`then` 必须物化为 `carrier: inline`**；若需联动外部系统修改，在 `Action` 上配置前置 `Writeback Webhook` 或后置补偿投递，不得直接裸写外部视图。
3. **`if` 该字段属于外部高变动实时状态（如实时征信查询、当日账户冻结状态、外部工单实时进度），且仅在打开单对象详情、执行专项核查工具或提交前预检时读取**
   → **`then` 建模为 `carrier: query` + `StorageBindingDef`（走 Go `FeatureResolver` 实时穿透）**；若参与审批裁决，必须在提交事务中将返回值固化为 `Provenance` 证据快照。
4. **`if` 该数据是海量时序明细或外部大宽表聚合指标（如近 36 个月每日账户流水、企业月度纳税明细）**
   → **`then` 采用“混合双层”**：将高频用于筛选排序的核心汇总指标（如“近 12 个月营收总额”）通过上游 ETL 物化为 `carrier: inline`；将下钻明细曲线声明为 `carrier: query` 或 `carrier: ref`，仅在单对象下钻窗口时按主键+时间窗穿透外部数仓查询。
5. **`if` 该数据是 PDF 尽调底稿、合同扫描件、音视频等大体积非结构化原件**
   → **`then` 原件存受控文件库/OBS 并声明为 `carrier: ref`（账本只存不可变哈希与引用）**；切片与向量进入同库可重建混合检索投影表，且每条切片必须反向绑定 `object_id` 与 `provenance_ref`。
6. **`if` 有人提议用 `Supabase Wrappers (FDW)` 挂载外部库**
   → **`then` 仅允许放在离线/准实时“供数同步侧”**（配合 `pg_cron` 定时抽取落入本地暂存表，且严禁在 FDW 外部表上直接建立业务物化视图），**禁止暴露给在线 OAG 查询热路径**。

---

## 8. 不适用场景、代价与最小验证实验

### 代价与不适用场景

- **不替代企业级离线 MPP 数仓**：`Ontology Core` 的联邦查询器只服务于“围绕确定业务对象集合（几十至几百个对象）的特征装配与决策”，**不承担**跨十亿行明细表的即席全表 OLAP 报表联接（这类工作仍应留在银行原有 StarRocks / Spark / Snowflake 中跑完，经 OpenLineage 登记水位后供给本体）。
- **连接器维护成本**：放弃数据库层 FDW 捷径、改走 Go `FeatureResolver` 意味着我们需要自己实现 2~3 类标准连接器（REST/Webhook、只读 SQL 批查、对象/时序引用）的超时熔断、批量拼参、凭据从 Vault 读取与审计指标。这是换取主账本稳定性、备份安全与双库一致性的必要工程投入。

### 决策前的最小可证伪实验（拟议）

在正式大规模铺开外部连接器前，可在隔离测试环境中用一组 4 用例实验验证架构护栏：

| 实验编号 | 注入条件 | 预期行为（通过标准） | 推翻结论的条件 |
|---|---|---|---|
| **EXP-01 批量挂载延迟** | 主脊查询命中 50 家授信企业，挂载 1 个外部只读 SQL 特征（模拟 60ms 网络 RTT） | `FeatureResolver` 合并为 **1 次** `WHERE credit_code IN (...)` 批量查询，总耗时 `< 150ms` | 若退化为 N+1（50 次串行远程查询，耗时 `> 3s`），则批处理协议设计不合格 |
| **EXP-02 慢源熔断隔离** | 模拟外部特征接口挂起 `5s`，同时并发执行案卷审批 `Action` 与 360 页面查看 | 探索页在 `800ms` 熔断降级返回主脊数据 + `Partial=true` 警告；并发审批 `Action` 延迟无劣化（`< 100ms`） | 若外部慢接口拖慢或阻塞本地审批事务，则连接池隔离失败 |
| **EXP-03 门禁硬阻断** | 同一慢源故障下，发起依赖该实时特征的授信放款预检（`PartialRequireComplete`） | 明确返回 `ErrBindingUnavailable` 并阻断通过，绝不默认填 `0` 放行 | 若因降级容错导致缺失外部冻结状态被误判为“无冻结”，立即叫停上线 |
| **EXP-04 混检权限不越界** | 同一企业存在 A 案（有权限）与 B 案（无权限/状态为 `rejected`）两条风险摘要切片，执行混合语义搜索 | `pgroonga + pgvector` 召回后经 OAG Registry 过滤，100% 剔除 B 案与 `rejected` 记录，且命中项可回跳原件依据 | 只要返回任意一条跨案未授权或已驳回切片，即阻断混合检索发布 |

---

## 一页研究卡

~~~text
主题 / 日期 / 研究者：OAG 穿透与混合架构厂商对标洞察 / 2026-12-30 / Cognitive 架构组
要做的决定：Cognitive OAG 如何落地外部数据穿透（Zero-Copy/Federation）与混合装配/混合检索，是否直接采用 Supabase FDW 或外挂引擎
可选方案：A. Supabase Wrappers FDW 直查穿透；B. 全量 ETL 物化禁穿透；C. 主脊物化 + Go FeatureResolver 受控轻穿透 + 同库(pgroonga+pgvector+CypherLite)三路混合检索
使用者 / 场景 / 失败代价：信贷尽调员、风控审批官、Agent Harness / 关联风险穿透与授信核查 / 慢源拖垮审批库、备份失败、越权泄密或审批依据不可重放
证据 E01：Palantir Object Indexing / MDO / Virtual Tables / Action Webhooks / OAG 官方文档（2026-12 核查）— MDO 限 70 源且进 OSv2 索引，实时外部交互走 Webhooks & External Functions
证据 E02：Databricks Lakehouse Federation & Lakebase Postgres 官方文档（2026-12 核查）— 联邦 Join 下推受限，反向新建操作型 Postgres（最低 15s CDF 同步）承载低延迟业务读取
证据 E03：Snowflake Hybrid Tables & Cortex Search 官方文档（2026-12 核查）— 同库行存事务 + 同擎词法/向量/重排混合检索，免除独立向量库同步
证据 E04：Stardog 12 Virtual Graphs & Ontop R2RML 官方文档（2026-12 核查）— 多跳 UCQ/自连接瓶颈且只读，Stardog 12 正式废弃虚拟图缓存改推物化
证据 E05：Salesforce Data 360、Glean Connectors、OpenSPG/KAG、Supabase Wrappers 官方文档（2026-12 核查）— Zero-Copy 直供 Agent 延迟与计费失控；FDW 物化视图存在 pg_dump 备份失败风险
结论：建议采用方案 C（主脊物化 + Go FeatureResolver 按主键批查轻穿透与快照固化 + Supabase 同库 pgroonga/pgvector/CypherLite 混合检索），放弃将 FDW 放入在线 OAG 热路径
什么结果会推翻结论：若单次业务查询普遍需要对外部未入库明细表做无主键锚点的跨源百亿行即席 OLAP Join（此时应将计算前置到外部 MPP 数仓，仅把结果投影进 OAG）
~~~
