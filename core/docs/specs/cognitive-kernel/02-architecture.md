# 02 · Cognitive 统一认知底座架构与契约规格书（Architecture & Contract Spec）

> **SDD 阶段**：Stage 2 / 4（架构、存储与接口契约基线 · v1.2 重型 PG [JSONB + AGE + PostGIS] + 双轴版本/三轨状态 + `@cognitive/protocol` 双仓协同版）<br/>
> **状态**：Baseline Locked  
> **上游依据**：[`01-requirements.md`](01-requirements.md)  
> **坐标纪律**：本规格严禁写入源码行号，所有存量代码定位一律使用可通过 `grep -n` 唯一解析的声明符号锚点。

> **2026-12-20 选型与同步契约收敛**　对齐[工程架构评审稿](../../architecture/technical/engineering-architecture.md#企业数据接入事实存储与图查询)与[内核 ActionLog 账本、openCypher Core 与图投影同步架构](../../architecture/technical/action-log-and-graph-sync.md)：权威底座保持标准 `PostgreSQL 16+`（公有云可选 Supabase 托管套件，同库向量扩展按需启用，不单独安装独立向量组件）；全量图默认同库 `Apache AGE`、超大算力可选外挂 `Memgraph`、端侧离线切片用 `CypherLite`，三端统一锁定 `openCypher Core` 并统一以四格 `ActionLog(tx_seq)` 驱动图同步。

---

## 1. 总体架构：三态分离与端云对称拓扑

```mermaid
flowchart TB
  subgraph Upper["上层交互与消费方（全 Typed JSON 中间态 · 统一绑定 @cognitive/protocol）"]
    CONSOLE["cognitive-console\n独立轻量 Web 治理台 (TS)"]
    FDE["fde-workbench (TS)\n同构 ViewSpec/OSDK 裁剪与宿主打包台"]
    SHALLOW_AGENT["浅 Copy 岗位 Agent / 构建 Agent\n(在线连平台底座)"]
    DEEP_AGENT["深 Copy 离线员工运行时\n(端侧 JSON + CypherLite .cyl\nAT TIME + H3 空间网格)"]
    BIZUI["业务确定性前端\n(停 AI 应急直连)"]
  end

  PROTO["contracts/ 权威协议源\nOpenAPI 3.1 + JSON Schema + 黄金测试卷\n单向生成 @cognitive/protocol (TS)"]

  subgraph Kernel["cognitive-kernel (纯 Go · CGO_ENABLED=0 服务内核)"]
    TRANS["双协议接入层\nREST OpenAPI (/v1/* JSON) + 原生 MCP (Streamable HTTP / stdio)"]
    VCS["TBox 对象级语义版本库 (ontology/vcs)\nJSONB Merkle CAS · 母包+Overlay · LCA Merge · 切片导出"]
    GATE["编译与发布门禁 (ontology/modelcheck)\n闭包 · lifecycle_state 单调兼容 · 轨迹红线 · 写传染检查"]
    ADMIT["写侧：核验、三轨状态机与实例 CAS 准入 (foundry/evidence + ontology/fact)\n原件字面核验 · instance_rev CAS · TransitionDef 状态跃迁"]
    PROJ["同事务时空属性图投射器 (ontology/projection/lpg + ontology/spatial)\n三元组实时折叠 AGE Vertex/Edge + PostGIS 几何与 H3 网格双写"]
    OAG["读侧：OAG 语义与时空图网关 (ontology/oag + aip/contextcompiler)\nopenCypher Core + 双时态切片 + PostGIS 空间混编 + Lazy Upcast"]
    EVAL["双轨同源求值与门禁 (aip/function + aip/logic)\nReasoningSPI 智能基线 ↔ CEL+Decimal 结晶 · dwell_duration · 1秒熔断"]
    SEAL["只读回放与封存器 (ontology/overlay + foundry/seal)\nsnapshot_id 冻结输入回放 · Ed25519 单调防回滚封存"]
  end

  subgraph PGBase["重型 PostgreSQL 16+ 一体化底座（单集群同一 ACID 事务边界）"]
    PG_VCS[("TBox 版本库\nJSONB + GIN 索引")]
    PG_TRIPLE[("写侧中间态：双时态三元组账本与实例头\nfact_assertions + object_heads + case_ledger\n*不对消费端开放读取*")]
    PG_AGE[("读侧唯一消费态：属性图引擎\nApache AGE (openCypher)\nglobal 底图 ∪ case 草稿子图")]
    PG_GIS[("同库时空投影与分区轨迹\nPostGIS (GEOGRAPHY GiST)\nentity_spatial_projection + spatial_trajectories")]
    PG_FTS[("术语与原文全文索引\nPostgreSQL FTS")]
  end

  VERIFY["bin/cognitive-verify\n零依赖离线 3 秒验真 CLI"]

  PROTO -.编译期强类型与黄金考卷绑定.-> FDE & CONSOLE & TRANS
  CONSOLE & FDE & SHALLOW_AGENT & BIZUI -->|Typed JSON| TRANS
  TRANS --> VCS & GATE & ADMIT & OAG & EVAL & SEAL
  VCS --> PG_VCS
  ADMIT -->|1. CAS 校验 object_heads & 追加三元组| PG_TRIPLE
  ADMIT -->|2. 同事务触发| PROJ
  PROJ -->|3a. MERGE 顶点与边| PG_AGE
  PROJ -->|3b. 同步空间几何与 H3| PG_GIS
  OAG -->|4. AGE 图查询 ⋈ PostGIS 空间算子| PG_AGE & PG_GIS
  VCS -.->|"深 Copy 导出 .cogslice.json<br/>(GeoJSON/H3 + 状态机 + openCypher Core)"| DEEP_AGENT
  SEAL -.->|"导出 .seal.json"| VERIFY
```

### 1.1 技术栈硬约束清单

| 层级 | 选定技术组件 | 架构约束与设计理由 |
| :--- | :--- | :--- |
| **内核语言与编译** | **Go 1.25+（强制 `CGO_ENABLED=0`）** | 纯静态编译 `bin/cognitive-kernel` 与 `bin/cognitive-verify`，零本地 C 动态库依赖 |
| **重型平台主存储** | **PostgreSQL 16+** + `github.com/jackc/pgx/v5` + 原生 **`JSONB`（GIN）** + **`btree_gist`** | 单一工业级事务引擎承载 TBox 版本库、`object_heads` 实例乐观锁、双时态 `tstzrange` 三元组账本与审计回执 |
| **平台属性图数据库（唯一消费层）** | **PostgreSQL 同库 `Apache AGE` 扩展**（原生 **openCypher**；保留 `GraphEngine` 薄接口兼容外挂 `Memgraph`） | 与三元组账本、`object_heads`、空间表共享**同一个本地 PG 事务**，彻底根治跨库双写不一致；原生支持多命名图空间 |
| **平台时空计算扩展** | **PostgreSQL 同库 `PostGIS` 扩展** + Go 内核纯 Go **RFC 7946 `GeoJSON` & `H3` 网格索引计算** | Go 内核经 `pgx/v5` 传标准 GeoJSON/EWKT 调用 `PostGIS`，保持 **`CGO_ENABLED=0`**；支持 `Apache AGE` 图遍历与 `ST_DWithin / ST_Intersects` 单 SQL 混编联查 |
| **端侧深 Copy 对位栈** | **Agent 层既有 `JSON + CypherLite`**（单文件 `.cyl` openCypher 引擎，内置 MVCC 与 `AT TIME` 时态查询） | 平台深 Copy 导出签名 `.cogslice.json`（含 `GeoJSON + H3` 网格码、状态机契约与 `openCypher Core` 种子），端侧无需编译 C++ PostGIS 即可执行同构时空图查询 |
| **跨仓契约协同层** | **`contracts/`（OpenAPI 3.1 + JSON Schema 2020-12）→ 自动生成 `@cognitive/protocol`（TypeScript）** | 为 Go 底座与 TypeScript `fde-workbench` 提供唯一协议源与共享黄金一致性测试卷，编译期杜绝双仓手抄 DTO 漂移 |
| **全文与相似度检索** | PostgreSQL 原生全文检索。相似度检索由 Supabase 按需提供 | 启动、事实写入与关系查询均不要求向量索引。相似案例和术语检索只提供候选，身份由业务规则核对 |
| **确定性结晶引擎** | `github.com/google/cel-go` + `github.com/shopspring/decimal` | 财务比率、穿透累计持股与金额勾稽**严禁使用 `float64`**；CEL 必停机、无副作用且支持静态 AST 抽属性依赖边 |
| **智能感知与语义门限** | 标准库 `net/http` 极薄 **`ReasoningSPI`**（JSON Schema 强约束输出） | 无重型 Agent 框架依赖；支持 1 秒原子熔断平滑降级为 `needs_human_review` |
| **协议、摘要与密码学** | OpenAPI 3.1 JSON + 原生 MCP + `coreos/go-oidc/v3` + **JCS (RFC 8785)** + 标准库 `crypto/ed25519` | 面向 Agent 全程 Typed JSON；按 Unicode 码点序生成跨环境一致哈希与离线可验真签名 |
| **独立轻量 Web 治理台** | `cognitive-console/`（TypeScript 轻量静态 Web 前端，直连 `/v1/*` JSON API） | 独立于 `fde-workbench` 部署，聚焦 Catalog、语义 PR 评审、拦截飞轮巡检与封存验真 |

---

## 2. 源码模块边界与存量锚点映射

遵循**“对外二进制与 API 立即正名，对内 Go 包路径稳步收敛、不盲目全仓改 import”**原则：

| 职责域 | 仓库包路径 | 存量符号锚点（`grep -n` 解析）或新增模块 | 处置动作 |
| :--- | :--- | :--- | :--- |
| **跨仓协议与黄金测试集** | `contracts`（新增） | `contracts/openapi.yaml`<br>`contracts/schemas/*.schema.json`<br>`contracts/ts-protocol/`<br>`contracts/conformance/` | **新建跨仓唯一事实源**：定义三轨状态、双轴版本、时空 `GeoJSON+H3`、OSDK 与 `.cogslice.json` Schema，单向生成 `@cognitive/protocol` TS 包供 `fde-workbench` 引用 |
| **元模型、三轨状态与时空模态** | `ontology/schema` | `^type OntologyModel struct` (`types.go`)<br>`^type PropertyDef struct` (`types.go`)<br>`^type EntityStatesDef struct` (`types.go`)<br>`^type TemporalityDef struct` (`types.go`)<br>`^func ValidateBusinessStates` (`business_state.go`)<br>`^func ValidateBusinessStateMutation` (`business_state.go`)<br>`^type LogicDef struct` (`meta_models.go`)<br>`^type FunctionSpec struct` (`solution_assets.go`) | **保留并扩展**：新增 `TransitionDef`（状态跃迁契约）、`ModalitySpatial`（`geo_point / geo_polygon / geo_linestring / spatiotemporal_trajectory_ref`）、`upcast_expr`、`ViewSpec` 与 `CogSliceBundle` |
| **对象级版本库（PG JSONB）** | `ontology/vcs`（新增） | 整合 `fde/factory/commit.go` (`^type FactoryCommitService struct`)、`diff.go`、`merge.go` 的语义算法 | **新建核心包**：基于 PG `JSONB` 实现构件 CAS、`母包+Overlay` 叠加、LCA 三方 Merge、AST 依赖图与 `.cogslice.json` 导出 |
| **编译期静态门禁** | `ontology/modelcheck` | `^func ValidateModel` (`validate.go`) | **保留并加固**：补齐 `lifecycle_state` 单调兼容（`ValidateBusinessStateMutation`）、高频轨迹禁 `carrier=inline`、有界一致性/Shape 与写能力传染检查 |
| **三元组账本、实例 CAS 头与事项权责** | `ontology/fact`<br>`ontology/caseledger`（新增） | `^type Assertion struct` (`fact/model.go`) | **写侧内部封装**：升级为 PG `JSONB` 双时态追加账本（带 `tx_seq` 与 `instance_rev`）+ `object_heads`（实例乐观锁 CAS 与三轨状态头），**收回表级消费读暴露** |
| **同事务时空属性图投射器** | `ontology/projection`<br>`ontology/spatial`（新增） | `ontology/projection/projector.go`<br>`^type Store interface` (`ontology/store/graph/types.go`) | **重构并补齐空间层**：纯 Go 校验 WGS84 `GeoJSON` 并计算 `H3` 网格码；在同一 `pgx.Tx` 中同步投射 `Apache AGE` 顶点/边与 `PostGIS` `entity_spatial_projection` |
| **OAG 语义与时空图网关** | `ontology/oag` | `^type Service struct` (`service.go`)<br>`^type TraversalPlan struct` (`traverse.go`)<br>`^type FeatureResolver interface` (`federation.go`) | **打通统一管线**：JSON 查询 / `OAG-Cypher` → TBox 展开、`ViewSpec` 鉴权与读时 `Lazy Upcast` → `Apache AGE` ⋈ `PostGIS` 时空图查询 + Decimal 图算子 → `on_demand` 水合 |
| **原件硬核验与封存器** | `foundry/evidence`<br>`foundry/seal`（新增） | `foundry/evidence/evidence.go` | **新增核心实现**：`verifier.go`（读取闭包 + 页码/表项/字面金额核验）、`seal`（`Ed25519` 单调防回滚签发与导出） |
| **双轨求值与门禁** | `aip/function`<br>`aip/logic` | `^type LogicGuard struct` (`aip/logic/guard.go`) | **重构加固**：接入 `CEL + Decimal` 与 `ReasoningSPI`；将 `LogicGuard` 无匹配默认 `allow` 修复为高风险域 **fail-closed (`deny`)** |
| **按案上下文与 MCP** | `aip/contextcompiler`（新增）<br>`aip/mcp` | `aip/mcp/server.go` | **补齐**：从 AGE 属性图装配按案 JSON 上下文；MCP 严格物理隔离“Agent 草稿工具”与“人类签批端点” |
| **主服务与离线验真 CLI** | `cmd/cognitive-kernel`<br>`cmd/cognitive-verify` | — | **新建标准入口**：剥离 Gitea、`web/` 老门户、`collector/harvestschedule`、`aip/ask`、`aip/intent` 等历史冗余包 |

---

## 3. PostgreSQL（JSONB + Apache AGE + PostGIS）核心存储契约

数据库初始化统一启用：
```sql
CREATE EXTENSION IF NOT EXISTS age;
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS btree_gist;
LOAD 'age';
```

### 3.1 TBox 事理对象级版本控制层（4 张 PG `JSONB` 表）

```sql
-- 1. 对象/构件级内容寻址池（CAS）：JSONB 原生存储与 GIN 反向依赖索引
CREATE TABLE semantic_blobs (
    digest          TEXT PRIMARY KEY,                  -- "jcs-sha256:<64hex>"
    kind            TEXT NOT NULL,                     -- entity_type | property | relation | logic | function | dictionary | view_spec | pack_meta
    object_id       TEXT NOT NULL,                     -- 如 "Enterprise" / "Enterprise.debt_ratio" / "LOGIC-DD-001"
    canonical_doc   JSONB NOT NULL,                    -- 构件完整定义（写前经 JCS 校验哈希）
    dep_refs        JSONB NOT NULL DEFAULT '[]'::jsonb,-- Schema + CEL AST 静态抽出的正向依赖构件 ID 数组
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_semantic_blobs_kind_id ON semantic_blobs(kind, object_id);
CREATE INDEX idx_semantic_blobs_deps_gin ON semantic_blobs USING GIN (dep_refs);

-- 2. 语义提交图（Merkle Commit DAG）：支撑多 Agent 并发分支演进与 Overlay 叠加
CREATE TABLE semantic_commits (
    commit_id        TEXT PRIMARY KEY,                 -- "commit-<sha256>"
    pack_id          TEXT NOT NULL,                    -- 如 "corporate-credit-dd-v1" 或 "overlay-bank-dd-v1"
    parent_ids       JSONB NOT NULL DEFAULT '[]'::jsonb,
    base_release_id  TEXT,                             -- 客户 Overlay 锁定的母包 release_id
    tree_map         JSONB NOT NULL,                   -- {"<kind>:<object_id>": "<blob_digest>"}
    author_id        TEXT NOT NULL,
    author_kind      TEXT NOT NULL CHECK (author_kind IN ('agent', 'human')),
    message          TEXT NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_semantic_commits_pack ON semantic_commits(pack_id, created_at DESC);

-- 3. 不可变整包发布记录（Release）：唯一允许进入生产求值、AGE 激活与深浅导出的闭合单元
CREATE TABLE semantic_releases (
    release_id           TEXT PRIMARY KEY,             -- "<pack_id>@<version>"
    pack_id              TEXT NOT NULL,
    version              TEXT NOT NULL,
    commit_id            TEXT NOT NULL REFERENCES semantic_commits(commit_id),
    base_release_id      TEXT,
    merged_tree_map      JSONB NOT NULL,               -- 母包 + Overlay 叠加闭合后的完整构件映射
    root_digest          TEXT NOT NULL,                -- merged_tree_map 的 jcs-sha256 根指纹
    risk_tier            TEXT NOT NULL CHECK (risk_tier IN ('L1_ASSIST', 'L2_OPERATIONAL', 'L3_HIGH_RISK_DECISION')),
    compile_gate_report  JSONB NOT NULL,
    sandbox_report_id    TEXT,
    approved_by_human    TEXT NOT NULL,                -- 强制具名人类终审人 ID（应用层与鉴权层双重禁止 agent 写入）
    ed25519_key_id       TEXT NOT NULL,
    ed25519_sig          TEXT NOT NULL,
    released_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. 分支与激活通道指针（Refs & Monotonic Heads）：乐观锁 CAS 原子切流与防回滚
CREATE TABLE semantic_refs (
    scope       TEXT NOT NULL,                         -- 租户/环境作用域
    ref_name    TEXT NOT NULL,                         -- "branch/main" 或 "channel/bank-dd-prod"
    target_id   TEXT NOT NULL,
    revision    BIGINT NOT NULL DEFAULT 1,             -- 严格递增，更新强制 WHERE revision = $expected
    updated_by  TEXT NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (scope, ref_name)
);
```

### 3.2 写侧中间本体态：三元组账本、双轴实例版本/三轨状态头与同库时空表（6 张 PG 表）

> **访问铁律**：`fact_assertions` 与 `object_heads` 仅限准入核验器、状态跃迁守卫、同事务图投射器、双时态历史快照重建器与封存导出器访问；**OAG 在线消费一律走 `Apache AGE`（按需关联同库 `entity_spatial_projection` 执行 PostGIS 空间索引过滤），严禁直接 SELECT `fact_assertions` 拼装业务对象**。

```sql
-- 5. 事项与岗位权责卡总账（Case Ledger）：与主体长期状态解耦，仅用 carrier_ref 弱关联外部宿主任务
CREATE TABLE case_ledger (
    case_id               TEXT PRIMARY KEY,
    tenant_id             TEXT NOT NULL,
    carrier_ref           TEXT,
    release_ref           TEXT NOT NULL REFERENCES semantic_releases(release_id),
    subject_object_ref    TEXT NOT NULL,               -- 如 "Enterprise:913201..."
    status                TEXT NOT NULL CHECK (status IN ('open', 'in_review', 'returned_for_evidence', 'approved', 'sealed')),
    source_read_closure   JSONB NOT NULL DEFAULT '[]'::jsonb, -- 本案已登记可信原件 [{"doc_id","sha256","pages","parsed_digest"}]
    cards                 JSONB NOT NULL DEFAULT '{}'::jsonb, -- 各岗位权责卡状态、意见与退回补证缺口明细
    pending_draft_count   INT NOT NULL DEFAULT 0,      -- 同事务维护的待核 AI 草稿计数，供 actions:guard O(1) 校验
    latest_seal_digest    TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_case_ledger_tenant_carrier ON case_ledger(tenant_id, carrier_ref);

-- 6. 对象实例修订版本头与三轨状态锚点（ABox Instance Revision CAS & State Machine Head）
CREATE TABLE object_heads (
    tenant_id              TEXT NOT NULL,
    graph_scope            TEXT NOT NULL,              -- "global" 或 "case:<case_id>"
    subject_ref            TEXT NOT NULL,              -- "<EntityType>:<ObjectID>"
    entity_type            TEXT NOT NULL,
    instance_rev           BIGINT NOT NULL DEFAULT 1,  -- 单对象单调递增修订号（写操作强制 WHERE instance_rev = $expected_rev）
    last_tx_seq            BIGINT NOT NULL,
    schema_digest          TEXT NOT NULL,              -- 写入时遵循的 EntityType blob digest（支撑读时 Lazy Upcast）
    governed_release_ref   TEXT NOT NULL,
    business_state         TEXT,                       -- 轨①：受控业务阶段（仅允许经 TransitionDef 事件跃迁更新）
    previous_state         TEXT,
    state_entered_at       TIMESTAMPTZ,                -- 进入当前业务阶段的时间戳（用于动态计算 dwell_duration）
    last_transition_event  TEXT,
    epistemic_state        TEXT NOT NULL CHECK (epistemic_state IN ('DRAFT_CANDIDATE', 'ADOPTED', 'CONTESTED', 'SUPERSEDED', 'REJECTED')),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (tenant_id, graph_scope, subject_ref)
);

-- 7. 双时态三元组/断言追加账本（Bitemporal Triple Ledger）：严禁 UPDATE/DELETE 覆盖历史业务值
CREATE TABLE fact_assertions (
    tx_seq             BIGINT NOT NULL,                -- 租户内按提交排序，同一事实事务共享
    assertion_id       TEXT PRIMARY KEY,
    tenant_id          TEXT NOT NULL,
    case_id            TEXT NOT NULL REFERENCES case_ledger(case_id),
    subject_ref        TEXT NOT NULL,                  -- "<EntityType>:<ObjectID>"
    instance_rev       BIGINT NOT NULL,                -- 本次提交对应的对象实例修订号
    predicate_ref      TEXT NOT NULL,                  -- 属性名、关系类型名或 "$state_transition"
    object_value       JSONB NOT NULL,                 -- 属性标量/GeoJSON，或目标实体引用 {"target_ref": "...", "edge_props": {...}}
    value_kind         TEXT NOT NULL CHECK (value_kind IN ('literal', 'ref', 'json', 'spatial')),
    origin_status      TEXT NOT NULL CHECK (origin_status IN ('FORMULA_COMPUTED', 'AI_DRAFT_PENDING', 'HUMAN_ADOPTED', 'HUMAN_AUTHORED', 'SUPERSEDED', 'REJECTED')),
    authority_kind     TEXT NOT NULL CHECK (authority_kind IN ('observation', 'analysis_adoption', 'customer_confirmation', 'write_approval')),
    actor_id           TEXT NOT NULL,
    actor_role         TEXT NOT NULL,
    card_id            TEXT,
    confidence         NUMERIC(5,4),
    valid_from         TIMESTAMPTZ NOT NULL,
    valid_to           TIMESTAMPTZ,
    valid_range        TSTZRANGE GENERATED ALWAYS AS (tstzrange(valid_from, valid_to, '[)')) STORED,
    recorded_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    supersedes_id      TEXT,                           -- 指向被本次采信/修订替代的前序 assertion_id
    evidence_anchors   JSONB NOT NULL,                 -- [{"doc_sha256","page","locator","literal_quote"}]
    release_ref        TEXT NOT NULL,
    content_digest     TEXT NOT NULL
);
CREATE INDEX idx_fact_assertions_case_subj ON fact_assertions(tenant_id, case_id, subject_ref, predicate_ref, tx_seq DESC);
CREATE INDEX idx_fact_assertions_bitemporal_gist ON fact_assertions USING GIST (tenant_id, subject_ref, valid_range);
CREATE INDEX idx_fact_assertions_evidence_gin ON fact_assertions USING GIN (evidence_anchors);

-- 8. 同事务空间特征投影表（PostGIS Spatial Projection）：与 Apache AGE 顶点共享 subject_ref 实现图+空间单 SQL 联查
CREATE TABLE entity_spatial_projection (
    tenant_id       TEXT NOT NULL,
    graph_scope     TEXT NOT NULL,                     -- "global" 或 "case:<case_id>"
    subject_ref     TEXT NOT NULL,                     -- "<EntityType>:<ObjectID>"
    feature_name    TEXT NOT NULL,                     -- 如 "office_location" / "park_fence" / "collateral_parcel"
    instance_rev    BIGINT NOT NULL,
    geom            GEOGRAPHY(Geometry, 4326) NOT NULL,-- 强制 WGS84 地理球面坐标（精确米级距离计算 ST_DWithin）
    geojson         JSONB NOT NULL,                    -- 标准 RFC 7946 GeoJSON（零转换直出 Agent JSON）
    h3_r7           TEXT,                              -- ~1.2km 网格码（同步投射至 AGE 顶点属性与深 Copy .cogslice.json）
    h3_r9           TEXT,                              -- ~170m 网格码（同楼宇/同园区快速邻域索引）
    h3_r11          TEXT,                              -- ~25m 精细网格码
    valid_from      TIMESTAMPTZ NOT NULL,
    valid_to        TIMESTAMPTZ,
    valid_range     TSTZRANGE GENERATED ALWAYS AS (tstzrange(valid_from, valid_to, '[)')) STORED,
    PRIMARY KEY (tenant_id, graph_scope, subject_ref, feature_name, valid_from)
);
CREATE INDEX idx_entity_spatial_geom_gist ON entity_spatial_projection USING GIST (geom);
CREATE INDEX idx_entity_spatial_temporal_gist ON entity_spatial_projection USING GIST (tenant_id, graph_scope, valid_range);
CREATE INDEX idx_entity_spatial_h3 ON entity_spatial_projection(tenant_id, h3_r9);

-- 9. 高频时空轨迹分区引用表（carrier=ref, shape=series_ref 专用）：严禁逐点拆入三元组或 AGE 图节点
CREATE TABLE spatial_trajectories (
    trajectory_id    TEXT NOT NULL,
    tenant_id        TEXT NOT NULL,
    subject_ref      TEXT NOT NULL,
    feature_name     TEXT NOT NULL,
    started_at       TIMESTAMPTZ NOT NULL,
    ended_at         TIMESTAMPTZ NOT NULL,
    track_zm         GEOMETRY(LineStringZM, 4326) NOT NULL, -- M 轴承载 epoch 秒时间戳，压缩存储连续轨迹
    summary_metrics  JSONB NOT NULL DEFAULT '{}'::jsonb,    -- 提炼出的里程/停留摘要，仅语义事件节点进 AGE 图
    PRIMARY KEY (tenant_id, trajectory_id, started_at)
) PARTITION BY RANGE (started_at);
CREATE INDEX idx_spatial_trajectories_gist ON spatial_trajectories USING GIST (track_zm);

-- 10. 可归因门禁与安全审计事件表（Attributable Audit Log）
CREATE TABLE audit_events (
    event_seq       BIGSERIAL PRIMARY KEY,
    event_id        TEXT NOT NULL UNIQUE,
    tenant_id       TEXT NOT NULL,
    case_id         TEXT,
    release_ref     TEXT NOT NULL,
    event_kind      TEXT NOT NULL,                     -- evidence_mismatch_rejected | unread_source_rejected | state_transition_denied | stale_revision_conflict | guard_allowed | guard_denied | ai_circuit_degraded | release_activated | seal_exported
    actor_id        TEXT NOT NULL,
    actor_kind      TEXT NOT NULL CHECK (actor_kind IN ('agent', 'human', 'system')),
    target_ref      TEXT NOT NULL,
    decision        TEXT NOT NULL CHECK (decision IN ('allow', 'deny', 'degraded_review')),
    reason_code     TEXT NOT NULL,
    logic_refs      JSONB NOT NULL DEFAULT '[]'::jsonb,
    not_executed    BOOLEAN NOT NULL DEFAULT TRUE,
    detail          JSONB NOT NULL,
    ed25519_sig     TEXT NOT NULL,
    occurred_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_events_case_kind ON audit_events(tenant_id, case_id, event_kind, event_seq DESC);
```

### 3.3 读侧唯一消费态：`Apache AGE` 属性图模型与同事务双轴/三轨/时空投射契约

1. **图空间与节点/边物理约定（`onto_graph`）**：
   - 每个属性图顶点（Vertex）携带业务 `EntityType` 作为 Label，必带双轴版本与三轨状态元数据属性：
     - 身份与作用域：`entity_id`、`subject_ref`、`tenant_id`、`graph_scope`（`"global"` 或 `"case:<case_id>"`）；
     - **双轴版本头**：`instance_rev`、`watermark_tx_seq`、`schema_digest`、`governed_release_ref`；
     - **三轨状态头**：`business_state`、`state_entered_at_ms`、`previous_state`、`epistemic_state`，以及各属性的有效截止戳 `<prop>__valid_to_ms`（供 OAG 实时派生 `supply_state: ACTIVE | STALE | EXPIRED | GAP`）；
     - **空间网格加速锚点**：若对象具有空间特征，顶点同步冗余投射主坐标 `h3_r7`、`h3_r9` 与标准 `geojson` 摘要；
   - 每条有向边（Edge）携带 `RelationType` 作为 Label，必带：`relation_id`、`tenant_id`、`graph_scope`、`origin_status`、`instance_rev`、`valid_from_ms`、`valid_to_ms`（对齐端侧 `CypherLite` 时态边过滤）、`weight`（高精度十进制字符串，如持股比例 `"0.5100"`）与边业务属性。
2. **同事务折叠投射规则（Same-Tx LPG + PostGIS Projection）**：
   - 在 `pgx.Tx` 同一事务中：
     - **乐观锁前置**：所有针对已有对象的写操作先锁并校验 `object_heads.instance_rev = $expected_instance_rev`（不匹配当场回滚并返回 `409 CONFLICT_STALE_REVISION`），通过后 `instance_rev + 1`；
     - **状态跃迁守卫**：任何修改 `business_state` 的请求必须匹配 TBox `TransitionDef`，通过前置 `LogicGuard` 后更新 `object_heads.state_entered_at` 并投射进 AGE 顶点（禁止通过普通 `facts:propose` 覆盖 `business_state`）；
     - **草稿与正式隔离**：`AI_DRAFT_PENDING` 落 `graph_scope = "case:<case_id>"`（同步投射 `entity_spatial_projection` 的对应 `case` 作用域）并递增 `pending_draft_count`；`facts:adopt` 实名采信后 `MERGE` 更新 `"global"` 正式顶点/边与空间投影，扣减 `pending_draft_count`；
   - **投影重建条件**　只有具备完整基线和全部提交增量的来源才能重建。按租户内 `tx_seq` 顺序消费，每次完整应用同一事务的所有断言后再推进游标，重复消费按断言标识去重。缺少版本、断言或撤权信息时停止重建并报告。当前只读基线不能代替完整账本。

---

## 4. OAG 语义图编译网关与 `openCypher Core` 公约

### 4.1 `openCypher Core` 公共交集规范（`CypherLite ∩ Apache AGE`）
为确保平台侧（浅 Copy `Apache AGE`）与端侧（深 Copy `CypherLite`）图查询 100% 语义一致，OAG 生成与接受的受控 Cypher 严格锁定在以下公共交集：
- **允许子句**：`MATCH`、`OPTIONAL MATCH`、`WHERE`（含三值 `NULL` 逻辑、比较与 `IN`）、`WITH`、`RETURN`、`ORDER BY`、`LIMIT`；
- **允许模式**：具名节点 `(a:Label)`、有向/无向边 `-[r:REL]->`、有界变长路径 `-[r:REL*1..k]->`（强制 `1 <= k <= 6`）、参数占位符 `$param`；
- **编译期硬拦截子句（消费入口物理禁用）**：`CREATE`、`MERGE`、`SET`、`DELETE`、`DETACH DELETE`、`REMOVE`、`DROP`、`CALL`、无界变长路径 `[*]`。

### 4.2 OAG 四步编译与执行管线
面向 Agent 优先接收 **Typed JSON 图查询请求（`OAGQueryRequest`）**，高级模式支持传入受控只读 `OAG-Cypher` 字符串，内部统一走四步管线：
1. **TBox 语义绑定与 `ViewSpec` 鉴权**：
   - 校验节点类型、边类型与所有访问属性均存在于当前锁定的 `ReleaseRef`，并在调用方岗位 `ViewSpec` 允许列表内（未绑定供给源的关系直接返回 `executable: false` 及原因，越权字段直接报 `403 VIEW_SCOPE_DENIED`）；
   - 自动按 TBox 公理展开子类继承（`subClassOf`）与逆关系（`inverseOf`）。
2. **安全隔离与双时态谓词强制织入（AST Weaving & Temporal Slicing）**：
   - 编译器在 AST 层对路径上每一个节点与边强制注入 `tenant_id = $__tenant` 与 `graph_scope IN ['global', $__case_scope]`（若请求指定 `confirmed_only: true` 则仅限 `'global'`），并强制封顶 `LIMIT <= 200`、单跳扇出上限 `fan_out <= 200`；
   - **双时态过滤（对齐端侧 `CypherLite` `AT TIME`）**：
     - 默认返回当前有效拓扑（自动织入 `r.valid_to_ms IS NULL OR r.valid_to_ms > $__now_ms`）；
     - `temporal_filter.as_of_valid_time` 按业务生效时点过滤。按入库时间或 `as_of_tx_seq` 追溯时必须先定位[可恢复的快照](../../architecture/technical/overlay-eval-scenario-spec.md)，校验内容、依赖和当前权限。无法精确定位时拒绝，禁止从实时图补数。1A 仅支持已冻结的指定画布。
3. **时空属性图混编执行与内建高精度图算子**：
   - 在 PostgreSQL 单条参数化 SQL 中可执行 **`SELECT * FROM cypher('onto_graph', $$ ... $$, $params)` 关联 `entity_spatial_projection` 的 `PostGIS` GiST 算子**（`ST_DWithin` 米级球面距离、`ST_Contains` 围栏落位、`ST_Intersects` 多边形交叠），单次往返完成如 *“3 跳内隐性关联且实际办公距离 `< 100m`”* 的时空图联合穿透；
   - 若请求指定内建确定性领域图算子，在捞出的局部子图上用纯 Go + `shopspring/decimal` 执行：
     - `penetration_compute`（多层股权/控制权路径乘积与分支累加计算，零浮点误差）；
     - `cycle_detect`（互保圈、循环担保环、资金回流闭环检测）；
     - `shortest_weighted_path`（两个主体间最短/最强风险传导链）。
4. **读时惰性跨版升级（Lazy Upcast）、三轨状态派生与 `on_demand` 水合**：
   - 若读取顶点的 `schema_digest` 早于当前激活 `ReleaseRef`，按 TBox 声明的默认值或 `upcast_expr` 读时无损升版；
   - 自动计算状态停留时长 `dwell_duration_hours` 与属性供给鲜度 `supply_state`（`ACTIVE / STALE / EXPIRED / GAP`），拼合外部 `on_demand` 实时字段，执行字段脱敏并在截断时强制置 `"partial": true`，最终输出遵循 `@cognitive/protocol` `ObjectEnvelope` 的纯净 **Typed JSON**。

---

## 5. 浅/深 Copy 交付契约与双仓 `@cognitive/protocol` 协同架构

### 5.1 浅 Copy 与深 Copy（端侧 `JSON + CypherLite`）导出契约
`POST /v1/views:export` 根据 `mode` 产出两种标准 JSON 制品：

1. **浅 Copy（`mode: "shallow"`）→ 输出 `ViewDescriptor` JSON**：
   - 包含平台底座地址、`view_id`、锁定的 `release_ref`（或受控 `channel` 名）、可见对象/属性/状态机/OSDK JSON Schema 摘要与 `Ed25519` 签名；
   - 线上岗位 Agent 与 `fde-workbench` 产物全程通过 JSON 接口在线访问平台 `PG + AGE + PostGIS` 底座，实现跨岗位实时协同与 `instance_rev` 并发乐观锁保护。
2. **深 Copy（`mode: "deep"`）→ 输出 `.cogslice.json` 自包含切片包（对接端侧 `JSON + CypherLite`）**：
   - 平台沿 `ViewSpec` 与 `semantic_blobs.dep_refs` 闭包裁剪后生成单一签名 JSON 包：
     ```json
     {
       "schema": "cognitive.cogslice/v1",
       "release_id": "overlay-bank-dd-v1@1.0.0",
       "root_digest": "jcs-sha256:...",
       "view_spec": { /* 裁剪后的对象、属性、三轨状态机 TransitionDef、操作门禁 JSON Schema */ },
       "crystallized_operators": [ /* 闭合的 CEL+Decimal 公式与含 dwell_duration 的确定性门限清单 */ ],
       "reasoning_rubrics": [ /* 未结晶语义门限的 Intent + Prohibitions Rubric 清单 */ ],
       "cypherlite_seed": {
         "format": "structured-graph-v1",
         "last_tx_seq": 1042,
         "nodes": [
           { "entity_id": "ent_9527", "entity_type": "Enterprise", "instance_rev": 12, "business_state": "ONBOARDED", "h3_r9": "89309a52c67ffff", "geojson": "{...}", "props": {} }
         ],
         "edges": [
           { "relation_id": "rel_301", "relation_type": "EXTERNAL_GUARANTEE", "from_id": "ent_9527", "to_id": "ent_9528", "review_state": "approved", "valid_from_ms": 1735689600000, "valid_to_ms": null, "props": {} }
         ]
       },
       "query_templates": { /* 预通过 OAG 编译校验的参数化 openCypher Core 查询模板（时点窗口与 H3 k-ring 谓词由网关统一织入） */ },
       "attestation": { "algorithm": "Ed25519", "key_id": "...", "signature": "..." }
     }
     ```
   - 端侧 Agent 运行时校验证书签名后，将 `cypherlite_seed` 中的结构化 `nodes / edges` 批量事务灌入本地 `CypherLite`（`.cyl` 文件），后续联网可凭 `since_tx_seq` 拉取增量 JSON 差量包（含新增、更新及因撤权/解除需删除的 ID），严禁反向传图（端回云仅提交受控 `Action` 提案）：空间邻近查询通过 `n.h3_r9 IN $k_ring_cells` 网格预筛 + 纯函数球面距离精算完成，**零 C++ PostGIS 依赖即可实现端云行为同构**。详见 [ActionLog 与图同步专题](../../architecture/technical/action-log-and-graph-sync.md)。

### 5.2 跨代码仓协议单一事实源（`contracts/` → `@cognitive/protocol` TypeScript 包）
为确保 `cognitive`（Go）与尽调工作台 `fde-workbench`（TypeScript）跨仓核心设计零偏差，`cognitive/contracts/` 作为唯一契约权威源：
1. **标准 Schema 资产（`contracts/schemas/` & `contracts/openapi.yaml`）**：
   - `object-envelope.schema.json`：锁定 `ObjectEnvelope`（`version: { instance_rev, last_tx_seq, schema_digest, governed_release_ref }`、`state: { business_state, state_entered_at, dwell_duration_hours, epistemic_state, supply_state }`、以及包含 `GeoJSON + h3_r9 + valid_from/valid_to` 的 `features`）；
   - `osdk-manifest.schema.json` & `view-spec.schema.json`：直接对齐并升级 `fde-workbench` 的 `get_object | traverse_link | execute_action` 工具编译协议，内置 `temporal_filter`、`spatial_filter` 与 `expected_instance_rev` 参数契约；
   - `cogslice.schema.json`、`decision-audit-seal.schema.json`、`error-envelope.schema.json`。
2. **单向自动生成 `@cognitive/protocol`（`contracts/ts-protocol/`）**：
   - 由构建脚本从 `contracts/` 一键生成零外部业务依赖的 TypeScript 协议包（含严格 Discriminated Unions 类型定义、JSON Schema 校验元数据与轻量 Typed Client 接口）；
   - `fde-workbench` 的 `@fde/ontology` 与运行时直接依赖 `@cognitive/protocol`：**工作台利用 TS 前后端同构优势在浏览器与 `packages/server` 共享 `ViewSpec`/OSDK 装配校验，将原有的本地内存表连接查询收敛为调 `@cognitive/protocol` 浅 Copy HTTP 接口或加载 `.cogslice.json` 深 Copy 切片**。
3. **跨仓黄金一致性测试卷（`contracts/conformance/corporate-credit-dd-v1/`）**：
   - 提供语言无关的输入/期望输出 JSON 测试向量集（涵盖状态非法跃迁拦截、`CONFLICT_STALE_REVISION`、双时态快照回溯、100 米同楼宇空间关联命中、封条验签），同时供 `cognitive` Go 测试与 `fde-workbench` TS 测试消费对账。

---

## 6. “智能基线 → 确定性结晶”双轨求值与对外 API 矩阵

### 6.1 双轨求值与 1 秒熔断
- **`reasoning`（智能基线）**：由 `contextcompiler` 从 `Apache AGE` 提取 `LogicDef.Reads` 声明的关联子图 JSON + 原件切片，拼合 `Intent` 与 `Prohibitions` 发往 `ReasoningSPI`，返回的 JSON 结论必须附带通过 `foundry/evidence/verifier.go` 校验的原件锚点；当 `ReasoningSPI` 处于 `AI_CIRCUIT_OPEN` 时，立即无错降级返回 `needs_human_review`。
- **`deterministic`（结晶态）**：`cel-go` 结合 `shopspring/decimal` 静态类型检查并提取 AST 写入 `semantic_blobs.dep_refs`，运行期从 AGE 节点 JSON 取值后微秒级定点求值，不受 `AI_CIRCUIT_OPEN` 影响。

### 6.2 统一 HTTP `/v1/*` JSON API 与 MCP 权限物理隔离表

| 接口路径 | 核心职责（全 JSON 请求/响应） | 允许主体 | 暴露为 Agent MCP Tool |
| :--- | :--- | :--- | :--- |
| `GET /v1/packs` · `GET /v1/releases/{id}/catalog` | 查询知识包谱系、属性图 Schema、事理结晶度与下游 View 矩阵 | Agent / Human | **是** |
| `POST /v1/packs/{id}/commits` | 提交构件级 JSON 变更或飞轮结晶提案（语义 PR 草稿） | Builder Agent / Human | **是** |
| `POST /v1/packs/{id}/diff` · `merge` | 构件级 JSON 语义 Diff、AST 爆炸半径与 LCA 三方合并 | Builder Agent / Human | **是** |
| `POST /v1/releases:compile-gate` | 静态合规、Shape/一致性、`openCypher Core` 与写传染门禁 | Agent / CI / Workbench | **是** |
| `POST /v1/sandbox:replay` | 基于 `snapshot_id` 冻结输入重放的双版本/双模型样本卷回测账单 | Builder Agent / Human | **是** |
| `POST /v1/releases` · `POST /v1/channels/{ch}:activate` | **签发不可变 Release 与生产通道乐观锁 CAS 切流** | **仅具名 Human 终审人** | **严禁暴露给 MCP** |
| `POST /v1/views:export` | 导出浅 Copy `ViewDescriptor` 或深 Copy `.cogslice.json` | Workbench / Human | 否 |
| `POST /v1/oag:query` | JSON 图查询 / 受控 `OAG-Cypher` + 双时态切片 + PostGIS 空间邻近/围栏过滤 + 穿透/环路图算子 | Role Agent / 前端 / 治理台 | **是** |
| `POST /v1/cases/{id}/context:assemble` | 从 AGE 属性图装配按案最小 JSON 上下文（含三轨状态、`instance_rev` 与缺口） | 宿主 Pre-step / 前端 | **是** |
| `POST /v1/cases/{id}/facts:propose` | Agent 提交带原件锚点的 JSON/GeoJSON 候选事实（同事务写三元组并投射 AGE + PostGIS 草稿空间） | Role / Perception Agent | **是** |
| `POST /v1/cases/{id}/states:transition` | 按 `TransitionDef` + `expected_instance_rev` CAS + `LogicGuard` 执行受控业务状态跃迁 | Role Agent / 业务前端（依策略要求人工批准） | **是** |
| `POST /v1/cases/{id}/facts:adopt` · `cards:return` | **真人实名采信（CAS 递增 `instance_rev` 并转正入 `global` 图）、手写改稿与退回补证** | **仅具名 Human 责任人** | **严禁暴露给 MCP** |
| `POST /v1/cases/{id}/logic:evaluate` | 执行确定性财务算子与事理求值（停 AI 时前端直连） | Role Agent / 业务前端 | **是** |
| `POST /v1/cases/{id}/actions:guard` | 动作/导出前硬门禁裁决（Fail-Closed + 可归因签名审计） | 宿主 Pre-exec / 前端 | **是** |
| `POST /v1/cases/{id}/seal:export` · `/v1/seals:verify` | 导出 `DecisionAuditSeal v1`（`.seal.json`）及在线核验 | 宿主归档 / 治理台 | 否 |
| `POST /v1/system/ai-circuit` | 1 秒切换 `AI_ENABLED` / `AI_CIRCUIT_OPEN` 应急熔断开关 | **仅授权风控/运维管理员** | **严禁暴露给 MCP** |

---

## 7. `DecisionAuditSeal v1` 与架构防劣化 CI 门禁

1. **`bin/cognitive-verify <file.seal.json>` 零依赖离线验真**：
   - 不连 PostgreSQL、不连大模型，3 秒内依次完成：① JCS 规范化与 `Ed25519` 签名校验；② 终稿事实无 `AI_DRAFT_PENDING` 残留且原件 SHA-256 闭合核查；③ 嵌入式 `CEL + Decimal` 引擎独立重算全部结晶财务指标与穿透比例，逐位断言零误差。
2. **六大 CI 自动化架构门禁**：
   - `check-no-host-literals`：全仓代码、PG 迁移脚本、`contracts/` 与 `model_packs/` 零特定宿主私有词汇；
   - `check-no-triple-direct-read`：静态 AST 守卫断言 `ontology/oag` 与 `aip/contextcompiler` 不导入 `fact_assertions` 直接查询方法，强制消费全经 `GraphEngine`；
   - `check-opencypher-core-compat`：所有 OAG 生成的图查询自动通过 `CypherLite ∩ Apache AGE` 语法子集校验器；
   - `check-protocol-sync-and-trajectory-redline`：校验 `contracts/` Schema 与自动生成的 `@cognitive/protocol` TS 产物零未提交漂移，且静态拦截任何 `event_stream / spatiotemporal_trajectory_ref` 违规配置 `carrier=inline`；
   - `check-mcp-no-human-authority`：反射断言 MCP 注册表永不包含 `adopt / releases / activate / ai-circuit`；
   - `check-static-nocgo` & `check-spec-anchors`：强制 `CGO_ENABLED=0` 构建通过且规格文档零源码行号硬编码。
