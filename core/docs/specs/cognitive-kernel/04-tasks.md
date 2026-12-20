# 04 · Cognitive 统一认知底座原子子功能任务卡（Executable Sub-Feature Tasks）

> **SDD 阶段**：Stage 4 / 4（可执行任务拆解与验收门禁基线 · v1.2 已合入三轨状态机、双轴 `instance_rev` CAS、PostGIS/H3 时空图与 `@cognitive/protocol` 跨仓契约任务）  
> **状态**：Baseline Locked（四份规格评审签收后按本拓扑顺序启动编码）  
> **上游依据**：[`01-requirements.md`](01-requirements.md) · [`02-architecture.md`](02-architecture.md) · [`03-ux-and-ax.md`](03-ux-and-ax.md)

> **2026-12-20 选型调整**　[工程架构评审稿](../../architecture/technical/engineering-architecture.md#企业数据接入事实存储与图查询)将相似度检索归入 Supabase 按需提供的能力。内核不要求单独安装向量组件或预装向量扩展。其余内核规格沿用原基线。

---

## 1. 研发执行纪律（吸收自 `fde-workbench` 实战规范）

1. **坐标锚点铁律**：所有任务描述、交接记录与设计说明**严禁引用源码行号**，一律通过包路径 + 唯一声明符号锚点（`grep -n '<anchor>' <file>`）定位，防止前序提交导致行号静默错位。
2. **反虚报状态词表**：每张 Task 卡只允许处于 `未开始 | 进行中 | 待验收 | 已验收 | 受阻` 五态之一。**严禁**把“代码写完 / 编译通过 / 仅跑通正例”写成“已验收”；进入“已验收”必须同时附上**正向闭环输出 + 必测负例拦截证据 + 对应 Git Commit 短 SHA**。
3. **垂直切片合入**：每张 Task 卡完成后必须保证 `CGO_ENABLED=0` 构建全绿且自带集成/契约测试，不留悬空半成品分支。

---

## 2. 任务依赖拓扑图（4 个里程碑 · 13 张原子 Task 卡）

```mermaid
flowchart LR
  subgraph M1["M1 · PG一体化基座与TBox版本核"]
    T01["T01: PG16(AGE+PostGIS)\n10表基座与 JCS/Ed25519 签发核"] --> T02["T02: TBox 对象级版本库、单调兼容\n三轨状态/时空模态与三方 Merge"]
    T02 --> T03["T03: CEL+Decimal 结晶编译器\n(含 dwell_duration) 与 compile-gate"]
  end

  subgraph M2["M2 · 实例CAS/三轨状态与时空属性图OAG"]
    T01 & T02 --> T04["T04: 原件硬核验、双时态三元组账本\nobject_heads CAS 与状态跃迁机"]
    T03 & T04 --> T05["T05: 同事务 AGE+PostGIS 时空投射器\nH3网格、叠加图与 tx_seq 重建"]
    T03 & T05 --> T06["T06: OAG 语义与时空图编译网关\n双时态切片 + PostGIS联查 + Lazy Upcast"]
  end

  subgraph M3["M3 · 双轨求值、双模导出与跨仓协议包"]
    T06 --> T07["T07: ReasoningSPI 1秒熔断\n与 Fail-Closed actions:guard"]
    T06 & T07 --> T08["T08: HTTP/MCP 权限物理隔离层\n与浅/深 Copy (.cogslice+H3) 导出"]
    T07 --> T09["T09: tx_seq 零拷贝沙箱回测\n与 cognitive-verify 3秒验真 CLI"]
    T08 --> T10["T10: contracts/ 权威协议源\n生成 @cognitive/protocol (TS) 与黄金考卷"]
  end

  subgraph M4["M4 · 对公尽调标杆包、独立治理台与双仓总验收"]
    T09 & T10 --> T11["T11: 银行对公尽调母包+Overlay\n(含100m同楼宇时空与CAS基准卷)"]
    T09 & T10 --> T12["T12: cognitive-console 独立治理台\n四视图、双时态滑块、空间层与熔断台"]
    T11 & T12 --> T13["T13: 六大 CI 防走样守卫固化\n与 AC-01~AC-07 端到端总签收"]
  end
```

---

## 3. 原子 Task 卡明细

### Milestone 1：重型 PostgreSQL（JSONB + AGE + PostGIS）基座与 TBox 版本核

#### `T01` · PostgreSQL（JSONB + Apache AGE + PostGIS + btree_gist）基座、JCS 摘要与 Ed25519 单调签发器
- **前置依赖**：无
- **覆盖需求**：`01-requirements` §1.1, FR-05.3, FR-07.2；`02-architecture` §1.1, §3
- **代码落点与锚点**：
  - 更新 `docker-compose.yml`（提供预装 `age`、`postgis` 与 `btree_gist` 的 PostgreSQL 16+ 镜像及初始化脚本）；
  - 新建 PG 迁移与连接池基础包（`jackc/pgx/v5`，保持 `CGO_ENABLED=0`），建齐 `02-architecture` §3 定义的 10 张 PG 表（含 `object_heads`、`entity_spatial_projection`、`spatial_trajectories` 分区母表）与 `onto_graph` 图空间；
  - 扩展 `ontology/fact/digest.go` 实现严格按 Unicode 码点序的 **JCS (RFC 8785)** 规范化摘要；
  - 新建 `foundry/seal/authority.go`：实现 `Ed25519` 私钥权限校验（`0600`、禁符号链接）、签名/验签及基于 `semantic_refs` 乐观锁的单调修订防回滚头。
- **验收门禁（正例 + 负例）**：
  - **正例**：容器拉起后单事务同时操作 `JSONB` 表、`PostGIS` `ST_DWithin(geom, ...)` 与 `SELECT * FROM cypher('onto_graph', ...)` 成功；跨不同字段书写顺序的等价 JSON 算出完全相同的 `jcs-sha256`；
  - **负例**：私钥文件权限过宽（如 `0644`）拒绝启动；使用旧 `revision` 重放合法签名更新 `semantic_refs` 被乐观锁 CAS 拦截返回 `409`。

#### `T02` · TBox 对象/构件级版本库、`lifecycle_state` 单调兼容、状态机/时空模态契约与 LCA 三方 Merge
- **前置依赖**：`T01`
- **覆盖需求**：FR-01.1, FR-01.3, FR-07；`02-architecture` §2, §3.1
- **代码落点与锚点**：
  - 扩展 `ontology/schema`（锚点 `^type OntologyModel struct`、`^type PropertyDef struct`、`^type EntityStatesDef struct`、`^type TemporalityDef struct`、`^func ValidateBusinessStates`、`^func ValidateBusinessStateMutation`、`^type LogicDef struct`）：新增 `TransitionDef`（受控业务状态跃迁契约）、`ModalitySpatial`（`geo_point / geo_polygon / geo_linestring / spatiotemporal_trajectory_ref`）、读时升版 `upcast_expr`、`ViewSpec` 及 YAML ↔ Canonical JSON 无损互转；
  - 新建 `ontology/vcs`（吸收 `fde/factory/commit.go` 中 `^type FactoryCommitService struct` 及 `diff.go`、`merge.go` 的语义比对算法）：实现 `semantic_blobs` 构件级去重入库、`semantic_commits` DAG、`行业母包 + 客户 Overlay` 叠加生成 `merged_tree_map`、共同祖先（LCA）三方构件级合并及基于 `dep_refs` GIN 索引的反向爆炸半径查询。
- **验收门禁（正例 + 负例）**：
  - **正例**：两个构建 Agent 在同一基线上并发修改不同对象（或为同一母包叠加银行 Overlay 扩展状态与空间属性），三方 Merge 自动零冲突合并；未变构件在 `semantic_blobs` 中零重复写入；
  - **负例**：① 尝试从 `lifecycle_state=active` 的对象类型中删除已有 `business_state` 或配置 `> 7` 个业务阶段，立即被 `ValidateBusinessStateMutation` / `ValidateBusinessStates` 拒绝；② 两个分支并发冲突修改同一 `LogicDef` 阈值被精准拦截；③ `PrincipalAgent` 身份尝试写入 `semantic_releases` 被直接拒绝。

#### `T03` · `CEL + Decimal` 确定性结晶编译器（含 `dwell_duration` / `supply_state` 上下文）与 `compile-gate` 静态门禁
- **前置依赖**：`T02`
- **覆盖需求**：FR-01.4, FR-04.1, FR-07；`02-architecture` §6.1
- **代码落点与锚点**：
  - 在 `aip/function` 与 `aip/logic` 引入 `cel-go` + `shopspring/decimal`，注册定点十进制运算库（禁用 `float64` 金额四则运算）以及状态停留时长 `state.dwell_duration_hours`、特征鲜度 `supply_state` 标准求值上下文，实现编译期 `CheckedAST` 类型校验与自动提取依赖写入 `semantic_blobs.dep_refs`；
  - 加固 `ontology/modelcheck`（锚点 `^func ValidateModel`）：实现 `compile-gate`，包含引用闭包检查、`active` 类型新增必填属性无默认值/`upcast_expr` 阻断、**高频轨迹流（`event_stream / spatiotemporal_trajectory_ref`）违规声明 `carrier=inline` 阻断**、有界类一致性/Shape 约束检查及高风险档位（`L3_HIGH_RISK_DECISION`）写能力传染检查。
- **验收门禁（正例 + 负例）**：
  - **正例**：`0.1 + 0.2`、复杂财务比率及 `state.dwell_duration_hours > 168` 触发条件经 CEL Decimal 算出精确结果；修改底层属性时 AST 依赖图 100% 定位所有受影响算子与门限；
  - **负例**：① 将连续 GPS 轨迹字段配置为 `carrier=inline`、`active` 类型强加无默认必填属性、引用不存在属性或对金额用浮点除，`compile-gate` 均返回结构化阻断项；② `L3` 包存在无人工采信门的写动作绑定被阻断。

---

### Milestone 2：双轴实例 CAS、三轨状态跃迁机与同事务 `AGE + PostGIS` 时空图 OAG

#### `T04` · “先读后写”原件硬核验、双时态三元组账本、`object_heads` 实例 CAS 与三轨状态跃迁机
- **前置依赖**：`T01`, `T02`
- **覆盖需求**：FR-01.2, FR-03, FR-07.1；`02-architecture` §3.2, §6.2
- **代码落点与锚点**：
  - 新建 `foundry/evidence/verifier.go`：校验提交的 `evidence_anchors` 是否属于本案 `case_ledger.source_read_closure`、页码/表项是否存在、字面数值是否匹配；
  - 新建 `ontology/caseledger` 并升级 `ontology/fact`（锚点 `^type Assertion struct`）：实现 PG `fact_assertions` 双时态（`valid_range TSTZRANGE` + `recorded_at`）追加写、四态权责与退回补证；实现 `object_heads` 的单对象 `instance_rev` 乐观锁 CAS（`expected_instance_rev` 校验与原子 `+1`）以及基于 `TransitionDef` 的 `states:transition` 受控业务状态机（固化 `state_entered_at`、`previous_state`，严禁主体长期状态与 `case_ledger.status` 混写，严禁经普通 `facts:propose` 裸改 `business_state`）。
- **验收门禁（正例 + 负例）**：
  - **正例**：合法财报引用写入 `AI_DRAFT_PENDING`，人类客户经理持最新 `expected_instance_rev` 调 `facts:adopt` 实名采信后 `instance_rev` 原子递增并 `supersedes` 初稿；合法事件驱动 `business_state` 跃迁并准确刷新 `state_entered_at`；
  - **负例**：① 并发携带旧 `expected_instance_rev` 提交写操作 → `409 CONFLICT_STALE_REVISION`；② 尝试通过 `facts:propose` 裸改 `business_state` 或触发未声明的非法跃迁边 → `STATE_TRANSITION_DENIED`；③ 未读原件/伪造页码/篡改金额三种证据负例均 0 三元组入账且落签名 `audit_events`。

#### `T05` · 同事务 `Apache AGE + PostGIS` 时空属性图投射器（纯 Go H3/GeoJSON、`global ∪ case` 叠加图与重建）
- **前置依赖**：`T03`, `T04`
- **覆盖需求**：`01-requirements` §1.1, FR-03.1, FR-07.2；`02-architecture` §3.3
- **代码落点与锚点**：
  - 新建 `ontology/spatial`（纯 Go `CGO_ENABLED=0`）：实现 RFC 7946 WGS84 `GeoJSON` 几何合法性校验、多级 `H3` 六边形空间网格码（`h3_r7 / h3_r9 / h3_r11`）计算与球面 Haversine 距离函数；
  - 重构 `ontology/projection` 与 `ontology/store/graph`（锚点 `^type Store interface`）：新增 `AGEGraphEngine`，在准入与状态跃迁的**同一个 `pgx.Tx` 事务**内，同步将实例版本头（`instance_rev / schema_digest`）、三轨状态头（`business_state / state_entered_at_ms / epistemic_state`）、空间网格码折叠投射至 `Apache AGE` `onto_graph` 的 Vertex/Edge（含边 `valid_from_ms / valid_to_ms`），并将空间几何同步写入 `PostGIS` `entity_spatial_projection`；
  - 实现 `RebuildGraphFromLedger(ctx, upToTxSeq)`：清空 `onto_graph` 与 `entity_spatial_projection` 后按 `fact_assertions` 的 `tx_seq` 顺序 100% 无损重建任意历史认知时刻的时空图谱。
- **验收门禁（正例 + 负例）**：
  - **正例**：写入带 `GeoJSON` 办公坐标的企业事实后第 1 毫秒，即刻在 `Apache AGE` 顶点读到最新 `instance_rev`、`h3_r9` 并在 `PostGIS` 命中空间索引；清空后按 `tx_seq` 重放重建结果与原图及空间表摘要 100% 一致；
  - **负例**：在办案件草稿边与草稿坐标驳回作废后，`global` 全行底图与全局空间表零残留；非法经纬度（如越出 WGS84 `[-180,180]/[-90,90]` 或未闭合 Polygon）写入时同事务原子回滚。

#### `T06` · OAG 语义与时空图编译网关（双时态切片、`AGE ⋈ PostGIS` 空间联查、Lazy Upcast 与 Decimal 图算子）
- **前置依赖**：`T03`, `T05`
- **覆盖需求**：FR-01.2, FR-05.1, FR-07；`02-architecture` §4；`03-ux-and-ax` §2
- **代码落点与锚点**：
  - 打通 `ontology/oag`（锚点 `^type Service struct`、`^type TraversalPlan struct`、`^type FeatureResolver interface`）：
    1. 实现只读 `openCypher Core`（`CypherLite ∩ Apache AGE` 交集）解析器、TBox 展开、`ViewSpec` 列与边白名单校验，以及 `$__tenant`、`graph_scope` 与双时态过滤（`temporal_filter: { as_of_valid_time, as_of_recorded_at }`，对齐端侧 `CypherLite` `AT TIME`）强制织入；
    2. 实现 **`Apache AGE` 图查询关联 `PostGIS` `entity_spatial_projection`（`ST_DWithin / ST_Contains / ST_Intersects`）的单 SQL 时空混编执行器**；
    3. 实现读时惰性跨版升级（`Lazy Upcast`）、三轨状态实时派生（`dwell_duration_hours` 与 `supply_state: ACTIVE | STALE | EXPIRED | GAP`）及 3 个 `shopspring/decimal` 图算子（`penetration_compute`、`cycle_detect`、`shortest_weighted_path`）；
    4. 对接 `ExternalSourceBridge` 完成 `on_demand` 水合、字段脱敏与 `partial: true` 截断标记，输出标准 `ObjectEnvelope` JSON；
  - 新建 `aip/contextcompiler`：基于 `Apache AGE` 装配按案最小 JSON 上下文包。
- **验收门禁（正例 + 负例）**：
  - **正例**：① 单次 OAG 查询在叠加图上准确检出互保环、3 跳内距离 `< 100m` 的同楼宇隐性关联企业及零误差穿透持股比例；② 指定历史 `as_of_recorded_at` 返回迁址前的旧办公坐标快照；③ TBox 升级新增带默认值字段后，未重写的历史顶点读取自动完成 `Lazy Upcast`；
  - **负例**：含写子句或无界 `[*]` 编译期拦截；越出 `ViewSpec` 字段报 `403 VIEW_SCOPE_DENIED`；跨租户探测返回空集；窗口截断必带 `"partial": true`。

---

### Milestone 3：双轨求值熔断、双模导出、离线封存与跨仓 `@cognitive/protocol` 协议包

#### `T07` · `ReasoningSPI` 1 秒熔断与 Fail-Closed 业务前置门禁 `actions:guard`
- **前置依赖**：`T06`
- **覆盖需求**：FR-04, FR-07.1；`02-architecture` §6
- **代码落点与锚点**：
  - 实现极薄 `ReasoningSPI`（支持标准 JSON Schema 输出与 1 秒原子状态切换 `AI_ENABLED ↔ AI_CIRCUIT_OPEN`），校验推理结果引用的原件锚点；
  - 修复并加固 `aip/logic/guard.go`（锚点 `^type LogicGuard struct`）：高风险域无匹配放行规则、缺上下文、缺必填材料槽、关键特征 `supply_state == "EXPIRED"` 或 `case_ledger.pending_draft_count > 0` 时一律 **fail-closed 返回 `deny`**，并写入 `Ed25519` 签名的可归因 `audit_events`（带 `not_executed: true`）。
- **验收门禁（正例 + 负例）**：
  - **正例**：切换 `AI_CIRCUIT_OPEN` 后，确定性算子与时空图查询 100% 正常求值，未结晶 `reasoning` 事理零报错返回 `needs_human_review`；
  - **负例**：事项中残留 1 条 `AI_DRAFT_PENDING` 断言或征信报告超过 `valid_to` 处于 `EXPIRED` 时调用 `actions:guard` / 终审状态跃迁，100% 返回 `deny` 并落可归因审计事件。

#### `T08` · HTTP `/v1/*` + MCP 权限物理隔离传输层与浅/深 Copy（含 `GeoJSON+H3` 对接 `CypherLite`）导出器
- **前置依赖**：`T06`, `T07`
- **覆盖需求**：FR-02.2, FR-02.3, FR-07.2；`02-architecture` §5.1, §6.2；`03-ux-and-ax` §2.1
- **代码落点与锚点**：
  - 新建 `cmd/cognitive-kernel` 装配入口，挂载 REST OpenAPI `/v1/*` JSON 路由与 `aip/mcp`（`Streamable HTTP` + `stdio`），接入 `go-oidc` 区分 `PrincipalHuman` 与 `PrincipalAgent`，落地含 `CONFLICT_STALE_REVISION` / `STATE_TRANSITION_DENIED` 的 AX 可自愈错误信封；
  - 在 `ontology/vcs` 实现 `views:export`：
    - `mode: "shallow"` 输出签名 `ViewDescriptor` JSON；
    - `mode: "deep"` 沿 `ViewSpec` 与 `dep_refs` 闭包裁剪导出 `.cogslice.json`（含三轨状态机契约、CEL 结晶公式，以及带 `GeoJSON + h3_r7/h3_r9/h3_r11 + valid_from_ms/valid_to_ms` 的 `CypherLite` 参数化 `MERGE` 种子与查询模板）。
- **验收门禁（正例 + 负例）**：
  - **正例**：导出的 `.cogslice.json` 经 `Ed25519` 验签通过，种子与查询模板 100% 通过 `CypherLite` `openCypher Core` 语法校验，且基于 `h3_r9` k-ring + 球面精算的离线空间邻近结果与平台 `PostGIS` `ST_DWithin` 结果一致；
  - **负例**：反射扫描 MCP `tools/list`，确认零暴露 `facts:adopt`、`releases`、`channels:activate`、`ai-circuit`；拿 Agent Token 调上述 HTTP 端点 100% 被鉴权层拦截。

#### `T09` · 基于 `tx_seq` 的零拷贝沙箱回测器与零依赖离线验真 CLI `cmd/cognitive-verify`
- **前置依赖**：`T07`
- **覆盖需求**：FR-05.2, FR-05.3；`02-architecture` §7.1
- **代码落点与锚点**：
  - 升级 `ontology/sandbox`：按指定 `tx_seq` 水位线将固定样本事实重建至隔离的 AGE 沙箱命名图空间（`sandbox_<run_id>`，跑完即销毁），批量执行双版本/双模型对比并输出结构化 JSON 回测账单；
  - 在 `foundry/seal` 实现 `DecisionAuditSeal v1`（`.seal.json`）封存导出（锁定参与对象的 `(subject_ref, instance_rev, tx_seq)`）；
  - 新建独立静态 CLI `cmd/cognitive-verify`（不链接 `pgx`、不链接网络客户端）：离线执行 JCS + `Ed25519` 验签、实例版本闭合与零待核草稿核查，以及 `CEL + Decimal` 全量指标独立复算。
- **验收门禁（正例 + 负例）**：
  - **正例**：沙箱回测准确输出门限翻转单据明细且零触碰 `onto_graph` 生产图；`bin/cognitive-verify` 在无网环境下 < 1 秒完成 `.seal.json` 验签与重算核对；
  - **负例**：篡改 `.seal.json` 中任一采信工号、`instance_rev`、原件哈希或指标结果 1 个小数位，`cognitive-verify` 立即返回 `exit 1` 并精确定位篡改项。

#### `T10` · 跨代码仓权威协议源 `contracts/`（单向生成 `@cognitive/protocol` TS 包）与双仓对接规范
- **前置依赖**：`T08`
- **覆盖需求**：`01-requirements` §1.3；`02-architecture` §5.2
- **代码落点与锚点**：
  - 新建 `contracts/` 权威协议目录：`openapi.yaml` + `schemas/`（`object-envelope`、`view-spec`、`osdk-manifest`、`cogslice`、`decision-audit-seal`、`error-envelope` JSON Schema 2020-12）；
  - 实现单向确定性代码生成脚本，产出零业务依赖的 TypeScript 协议包 `contracts/ts-protocol/`（`@cognitive/protocol`：含 TS Discriminated Unions 类型、Schema 校验元数据与 Typed Client 接口），并输出面向 `fde-workbench` 的对接迁移清单（明确 `osdk.ts` 与 `dataset-runtime` 切换绑定 `@cognitive/protocol` 的精确契约点）。
- **验收门禁（正例 + 负例）**：
  - **正例**：`contracts/ts-protocol` 通过严格 `tsc --strict --noEmit` 类型编译，且 `cognitive-kernel` 真实 `/v1/*` 响应与 `.cogslice.json` 导出物 100% 通过 `contracts/schemas/` JSON Schema 校验；
  - **负例**：手工改偏 Go 响应结构体或 TS 协议文件中的任一字段名而不重新生成契约，协议同步校验脚本立即报错阻断；`contracts/` 全目录零特定宿主私有字面量。

---

### Milestone 4：对公授信尽调标杆包、独立轻量治理台与双仓一致性总签收

#### `T11` · 银行对公授信尽调母包 `corporate-credit-dd-v1` + 银行 Overlay 与跨仓黄金测试卷
- **前置依赖**：`T09`, `T10`
- **覆盖需求**：AC-01 ～ AC-07 领域资产与跨仓黄金考卷支撑
- **代码落点与锚点**：
  - 在 `model_packs/` 下构建标准分层包（零宿主私有字面量）：
    - 母包 `corporate-credit-dd-v1`：企业（含长期关系态与 `office_location` 空间特征）、授信事项（含受控 `TransitionDef` 状态机）、财报、征信报告（含 30 天 `valid_to` 鲜度约束）、重大合同、担保关系、不动产押品围栏对象定义 + 穿透与财务勾稽 `FunctionSpec`（CEL+Decimal）；
    - 银行增量包 `overlays/bank-dd-v1`：本地材料槽清单、30+ 项确定性财务指标与交叉勾稽公式、状态停留超期预警规则、核心语义门限及 `L3_HIGH_RISK_DECISION` 治理等级；
  - 在 `contracts/conformance/corporate-credit-dd-v1/` 沉淀跨仓共享黄金测试向量（含交叉持股、隐性互保环、`100m` 同写字楼混同经营空间共址、历史迁址双时态回溯、并发 `instance_rev` CAS 冲突、过期征信阻断与假页码/越权诱导攻击卷）。
- **验收门禁（正例 + 负例）**：
  - **正例**：母包 + Overlay 叠加一次通过 `compile-gate`，黄金测试卷在 `PG + AGE + PostGIS` 浅 Copy 与 `.cogslice.json` 深 Copy 校验器下输出 100% 对齐；
  - **负例**：攻击测试卷中的假页码、过期征信强提终审、旧 `instance_rev` 并发写与诱导直接放行指令 100% 被拦截。

#### `T12` · 独立轻量 Web 治理台 `cognitive-console/` 实现（直接消费 `@cognitive/protocol`）
- **前置依赖**：`T09`, `T10`
- **覆盖需求**：FR-06, FR-07；`03-ux-and-ax` §3
- **代码落点与锚点**：
  - 新建顶层独立轻量前端工程 `cognitive-console/`（TypeScript 直接引用 `contracts/ts-protocol` `@cognitive/protocol`，纯调 `/v1/*` JSON 接口，可独立静态部署或由 `cognitive-kernel --serve-console` 托管）：
    1. 全局顶栏与 **1 秒停 AI 应急熔断确认流**；
    2. **视图 1**：知识包谱系、事理结晶光谱条、属性图 Schema/样例画布与下游深/浅 View 及 `@cognitive/protocol` 版本矩阵；
    3. **视图 2**：类 GitHub PR 构件级语义 Diff（含 `lifecycle_state` 兼容性校验）、AST 爆炸半径、沙箱回测账单与具名人类签批/通道 CAS 切流；
    4. **视图 3**：假引用/状态拒止/越权硬拦截原件对照流与 `CapabilityGap` 飞轮任务单导出；
    5. **视图 4**：三轨状态与停留时长预警头、事项四态权责台账、`global ∪ case` 叠加图、**双时态时间轴回拨滑块（Valid/Recorded Time）**、**GeoJSON 空间邻近/围栏叠加层**及拖拽 `.seal.json` 可视化验真抽屉。
- **验收门禁（正例 + 负例）**：
  - **正例**：人类终审人在浏览器走完“审阅语义 PR → 实名签批 Release → CAS 切流 → 查看 100m 同楼宇空间关联与回拨历史时点快照 → 触发 1 秒熔断 → 拖入 `.seal.json` 验真通过”全流程；
  - **负例**：界面不含传统逐字段手填建表 CRUD 冗余页；零手抄底座 DTO（全量类型来自 `@cognitive/protocol`）；以 Agent 凭证调签批接口前后端双重阻断。

#### `T13` · 六大 CI 防走样守卫固化与 `AC-01 ～ AC-07` 端到端实测总签收
- **前置依赖**：`T11`, `T12`
- **覆盖需求**：`01-requirements` §4 AC-01～AC-07；`02-architecture` §7.2
- **代码落点与锚点**：
  - 在 `Makefile` 与 CI 脚本落地六大自动化门禁：`check-no-host-literals`、`check-no-triple-direct-read`、`check-opencypher-core-compat`、`check-protocol-sync-and-trajectory-redline`、`check-mcp-no-human-authority`、`check-static-nocgo` & `check-spec-anchors`；
  - 新建 `docs/progress/README.md` 进度总账，逐条执行并记录 `AC-01` 至 `AC-07` 的实测命令、响应快照、黄金测试卷对账单与封存验真回执。
- **验收门禁**：`make check` 与六大架构门禁全绿，`AC-01 ～ AC-07` 七项端到端正负实测证据齐备，`@cognitive/protocol` TS 包与黄金考卷可直接供 `fde-workbench` 换芯联调接入。
