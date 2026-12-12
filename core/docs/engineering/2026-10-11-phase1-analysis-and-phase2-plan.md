# Cognitive 工程仓第一阶段整改核查与第二阶段（兼容层收缩）分析

**日期：** 2026-10-11
**基线仓库：** `/Users/andredw/workspace/cognitive`
**性质：** 只读分析。本文件不移动、不删除、不提交任何代码。
**依据文档：** `2026-10-10-foundry-aip-aifde-repository-remediation.md`（治理方案）、`2026-10-10-repository-layout-review-for-claude.md`（执行基线）。

> **实施状态更新（2026-10-11 晚）：§6.1 与 §6.2 已全部落地。** 基线已提交（`2e79d7e`）；层间违规五组（含治理族迁移带入的 `foundry/governance→aip/cluster`）已全部修复——`supplyruntime`→foundry、`runtime`→fde/runtime、`cluster`→foundry、lineage/engine 依赖倒置（`70d5a28`、`aedbc43`、`9ea1ca3`）；`check_layout.py` 已上线层间方向守卫（`c23b6e3`）。治理族测试已随实现迁入 `foundry/governance`（`aa5ce3b`）。下文 P0/P1 为修复前的历史记录，P3-P5 与 §4-§6 其余部分仍为当前计划。

---

## 0. 结论摘要

第一阶段"物理边界迁移"真实完成且质量高于自述：域包（foundry/aip/fde）对 `cognitive` 兼容包**零引用**、`ontology` 零反向依赖、`check_layout.py` 通过。

但有三件事自述未覆盖，按优先级：

1. **整个第一阶段未提交（P0）**。HEAD 树仍是旧结构（`backend/`、`cognitive-app/`、`cognitive-backend/`、`cognitive-ontology/`），2,997 个变更只存在于工作区。一次误操作（reset/checkout/clean）即可摧毁全部整改成果。**第二阶段开工前必须先提交基线。**
2. **存在 4 组层间依赖违规且无任何守卫拦截（P1）**。违反执行基线 §4 的 `foundry ↛ aip`、`aip ↛ fde` 规则；`check_layout.py` 只防旧边界回潮，不查层间方向。
3. **前端四域划分目前只是文档级（P2）**。真实页面代码 93 个文件全部仍在 `web/src/fde/`；`web/src/{platform,foundry,aip}` 只有 README + OWNERSHIP.md 归属映射表。

兼容层真实工作量：91 个非测试文件 / 14,932 行，其中 **55 个已是纯转发（1,850 行），36 个真实现占 13,082 行（88%）**。第二阶段的主体是这 36 个文件，其中 pipeline+businessmap+AI Workbench 三块占约 80%。

---

## 1. 治理脉络

| 日期 | 文档 | 状态 |
|---|---|---|
| 2026-09-20 | `research/cognitive-platform-boundaries-review-2026-09-20.md` | 历史。提出 Ontology/AIP/ADP 划分，基于迁移前代码 |
| 2026-09-29 | `docs/engineering/2026-09-29-cognitive-repository-redesign.md` | 已被取代。其 `runtime/ factory/ solutions/ app/` 目标未采用 |
| 2026-10-10 | `docs/engineering/2026-10-10-foundry-aip-aifde-repository-remediation.md` | **现行治理方案**：Foundry×AIP×FDE 三域、依赖方向、迁移矩阵、Phase 0-6 |
| 2026-10-10 | `docs/engineering/2026-10-10-repository-layout-review-for-claude.md` | **现行执行基线**：目录命名决定、依赖规则、迁移状态表、禁止事项 |

三域定义（治理方案 §1）：Foundry 回答"企业是什么样"（本体/事实/版本），AIP 回答"遇到这件事怎么判断、怎么做"（判断/编排/运行），FDE 回答"怎么把业务需求建设成可运行的语义方案"（项目/调研/设计/交付）。

---

## 2. 第一阶段完成度核对

### 2.1 已验证通过（本次亲验）

| 自述项 | 验证结果 |
|---|---|
| `check_layout.py` 通过 | ✅ 亲验通过（拒绝 `backend/`、`cognitive-app/`、`web/src/features/`、域包 import `cognitive`） |
| 无 `backend/`、`cognitive-app/`、`web/src/features/` | ✅ 确认 |
| 域包不依赖兼容包 | ✅ foundry/aip/fde/ontology 对 `dintal.io/harvest/cognitive` **零 import** |
| ontology 独立模块 | ✅ 130 处 `dintal.io/` import 全部指向自身，零反向依赖 |
| `go test ./...`、`go build ./cmd/cognitive`、`pnpm type-check`、`git diff --check` 通过 | 未重跑，采用自述结论（见 §7 验证边界） |

### 2.2 数字修正

| 自述 | 实测 |
|---|---|
| `cognitive/` 约 50 个非测试实现文件 | **91 个**（55 转发 + 36 真实现），另有 70 个测试文件 / 10,880 行 |
| 前端已使用 `web/src/{platform,foundry,aip,fde}` | 四个目录存在，但**真实代码全在 `fde/`（93 文件）**；其余三个是占位目录 |
| 运行记录/Shadow Run 在 `aip/runtime` | 确认存在（4 文件），但它 import `fde/factory`+`fde/workspace`，是层间违规（§3.2） |

### 2.3 各域包规模（非测试 .go 文件数）

```text
ontology/  ~90：schema(20) store/sqlite(18) store/mysql(17) projection(7) modelcheck(7)
             fact(7) loader(6) registry(5) oag(5) store/{workspace,vecstore}(3+3) ...
platform/  ~57：transport(44) jobcenter(4) authn(3) capability(2) pagination/modelcatalog/errors/card(各1)
foundry/   ~100：glossary(16) collector(14) pipeline(13) datasupply(13+3+2+1)
             entityworkbench(11) factingestion(8) lineage(7) harvestschedule(6)
             snapshot(3) catalog(3) analysis(3) gateway(2) assets(2) oag/metamodel/instances/evidence(各1)
aip/       ~95：recommend(12) reasoning(11) trace(9) logic(8) mcp(7) intent(7+4)
             capability(6) action(6) km(5+3) supplyruntime(4) runtime(4) skill(3)
             observability/agentops(3) engine(3) cluster(3) kmclient(2) statemachine/recall(各1)
fde/       ~37：factory(15) review(6) sopdiscovery(5) schema_plan(4) refinement(3)
             workspace(2) changeflow(2)
cmd/cognitive/：main.go + 7 个 wiring/adapter 文件（组合根）
```

注：`foundry/analysis/`（3 文件）在执行基线状态表中没有对应条目，属表外新增包，建议补充登记归属。

---

## 3. 发现的问题（按严重度）

### P0：第一阶段全部成果未提交

- `git status --porcelain` = 2,997 条；`git diff --stat` = 2,308 文件、-482,893 行（删除的是旧目录，新目录多为未跟踪）。
- HEAD 树仍是 `backend/ cognitive-app/ cognitive-backend/ cognitive-ontology/` 旧结构。
- 治理方案 §13.7 明确"禁止清理作为重构前准备"——反向风险同样成立：**未提交状态下任何 reset/clean/切换分支都是毁灭性的**。
- 处置：立即按治理方案 §15 的提交节奏提交基线（见 §6.1）。

### P1：4 组层间依赖违规，且无自动化守卫

执行基线 §4 禁止 `foundry→aip`、`aip→fde`。实测：

| 违规 | 位置 | 导入 |
|---|---|---|
| foundry→aip | `foundry/factingestion/{processor,evaluation,scorer,provenance}.go` + 1 测试 | `aip/supplyruntime` |
| foundry→aip | `foundry/lineage/{view,knowledge}.go` | `aip/trace` |
| aip→fde | `aip/runtime/{run,report,shadow}.go` | `fde/factory`、`fde/workspace` |
| aip→fde | `aip/engine/{collect,engine}.go` | `fde/review` |

性质分析：

- **`aip/supplyruntime` 很可能是放错层**。治理方案 §9.2 把 `backend/supplyruntime` 划给 **Foundry 数据接入**，但执行基线状态表把它登记为已迁到 `aip/`。两份治理文档不一致；依赖事实（facingestion 在 foundry 层需要它）支持治理方案的 Foundry 归属。建议下移 `foundry/supplyruntime` 或抽 `platform` 契约。
- **`aip/trace` 被 foundry/lineage 引用**：lineage 的视图投影消费 trace 类型。要么 trace 的共享类型下沉，要么 lineage 改为只依赖投影契约。
- **`aip/runtime` 定位自相矛盾**：自述称它"定位为设计态验证适配"，但设计态验证的客户是 FDE——它 import `fde/factory` 说明它实际服务 FDE 场景。选项：(a) 整体移入 `fde/`（如 `fde/runtime`），与"FDE 的项目验证/运行反馈"职责合并；(b) 把所需 `fde/factory` 类型抽成 AIP 自有契约。这是第二阶段前必须拍板的架构决策。
- **`aip/engine → fde/review`**：采集引擎消费评审类型，疑似 DTO 耦合，可抽契约解除。

守卫缺口：`check_layout.py` 只检查旧边界（backend/cognitive-app/features/cognitive 引用），**不检查新层间方向**。治理方案 §11.1 要求的 `TestFoundryDoesNotImportAIP` 等架构测试未落地。建议先在 `check_layout.py` 增加层间 import 方向断言（比 Go 架构测试成本低），再视需要补 Go 测试。

### P2：前端四域是占位，页面迁移未开始

- `web/src/fde/` = 93 个文件（api 18、views ~50、components/composables/layout/view-model 等）；`fde/README.md` 自述为"迁移兼容区"。
- `web/src/{platform,foundry,aip}` 各 1-2 个文档文件（README + OWNERSHIP.md 归属映射表）；`platform/` 连 OWNERSHIP.md 都还没有。
- 路由集中在 `web/src/router/index.ts`（hash 路由，`/cognitive/*` 约 40 条，含旧路由 redirect）。
- API 层健康：`cognitiveFetch.ts`（Keycloak token 注入 + 401 静默刷新重试一次）+ `businessMap.api.ts` 的 `requestJson*` 助手（7 个模块复用，13 个直接用 cognitiveFetch）。
- 建议：前端迁移是独立于后端的轨道，按 OWNERSHIP.md 映射表逐页切片，每片跑 `pnpm --filter web type-check`。不要和后端兼容层收缩混在同一提交。

### P3：`handler.go` 是 transport 解耦的咽喉

- `platform/transport/handler.go:26` 的 `Deps` 结构体持有 **~30 个 `*cognitive.XService` 字段**；所有 feature handler 从这里取服务。
- 其中 **~20 个字段是纯别名**（新架构等价物已验证存在，如 `Ask→aip/ask`、`DataSupply→foundry/datasupply`、`Workspace→fde/workspace`），换字段类型 + main.go wiring 即可。
- **~11 个字段指向真实现**（§4 的 36 文件族），必须先迁移实现才能换。

### P4：`cognitive/skeleton.go` 双重承重

共享别名 `OAGClient` 定义在真实现文件 `skeleton.go:15`，被 ~12 个文件引用。迁移 skeleton.go 前应先把这个别名抽到独立 compat 文件，否则牵动一片。同理，`snapshot.go` 的 `SnapshotProvider` 被 ~29 文件引用，是全包地基，**最后才能删**。

### P5：drafting 族归属待定

`drafting_{service,task,routing}.go`（583 行）是"公文拟办"领域应用，编排 aip/statemachine+capability+logic+trace，新架构无对应模块。需裁量：作为领域应用保留到 `aip/` 某处、迁入方案包（cognitive-solutions），还是退役。**不建议为它新建平台级模块。**

---

## 4. `cognitive/` 兼容层盘点（第二阶段工作清单）

91 个非测试文件 / 14,932 行。扁平单包（无子目录），import 路径裸 `dintal.io/harvest/cognitive`。全仓引用点仅两处：`platform/transport`（36 文件）+ `cmd/cognitive`（8 文件）；internal/tools/scripts 零引用。

### 4.1 55 个纯转发文件（1,850 行）—— 已完成的收缩

`type X = 新包.Y` + 委托构造，覆盖 foundry/snapshot、oag、datasupply、entityworkbench、businessmap、lineage、instances、glossary、metamodel、catalog、assets、evidence、gateway、pipeline 与 aip/action、capability、logic、trace、ask、recall、recommend、runtime、km、graph、function、statemachine 与 fde/factory、workspace 与 platform/card、capability、modelcatalog、pagination。**这部分说明"转发模式"已全面打通，剩余工作模式明确。**

### 4.2 36 个真实现文件（13,082 行）—— 第二阶段主体

| 组 | 文件数 | 行数 | 目标模块 | 置信 |
|---|---|---|---|---|
| ingest_pipeline 族 + document_command_provider | 11 | ~5,605 | `foundry/pipeline` | 高 |
| 业务版图读模型族（twin/skeleton/types/scenario/score/analysis_views/capability/engine） | 8 | ~2,487 | `foundry/businessmap`（instance/instance_graph 偏 `foundry/instances`） | 高 |
| AI Workbench 族 | 3 | 1,646 | `fde/factory`（或新 `fde/forgeworkbench`） | 高 |
| governance 治理族 | 4 | 1,260 | `foundry/entityworkbench`（写路径锚定于此） | 中 |
| IngestService S0-S5 + ingest_store/task_sql_store | 2+2 | ~1,159 | `foundry/factingestion`（与 pipeline 族强耦合，建议同批迁） | 高 |
| drafting 族 | 3 | 583 | 待定（P5） | 低-中 |
| card 产卡编排 | 2 | 342 | `foundry/businessmap` 或 `platform/card` | 中 |

### 4.3 内部依赖枢纽（决定迁移顺序）

```text
snapshot.go(SnapshotProvider) ← ~29 文件引用，全包地基，最后删
skeleton.go(OAGClient 别名)   ← ~12 文件引用，先抽离再迁 skeleton
ingest_store.go               ← ingest+pipeline 族领域根（8 文件）
ingest_pipeline.go + _run.go  ← pipeline 编排族根
entity_workbench_compat.go    ← 被 governance/ingest/orchestration 复用
logic_compat.go               ← 被 capability_runtime/drafting 引用
```

---

## 5. transport 解耦三级分类（与 §4 对应）

**A 级（纯 DTO 换 import，机械操作）**：16 个 handler 文件——factory_authorizer、gateway_handler、business_resource、asset、data_supply、dataset、evidence、factory、instance_timeline、lineage、market、model、model_pack、rule_shelf、source_glossary、workspace + ai_workbench 的 PageParams。等价物均已验证存在。

**B 级（handler.go 别名字段换类型）**：~20 个 service 字段 + main.go 对应 wiring。

**C 级（先迁实现）**：~11 个 service 对应 §4.2 的六组真实现。

已完成解耦的 16 个 handler（business_map、capability 系列、cards、cluster、data_source、entity_workbench、graph_traverse、logic、meta_model、ontology、orchestration、projection、vocabulary、ai_foundation）证明目标模式已存在且可复制。

---

## 6. 第二阶段建议

### 6.1 Step 0：提交基线（阻塞一切后续工作）

按治理方案 §15 节奏，把工作区分拆为可独立回滚的提交（至少：platform 抽取 / foundry 迁移 / aip 迁移 / fde 迁移 / web 平移 / 构建路径更新），每个提交可编译。提交前保留当前 `git status` 快照存证。

### 6.2 Step 1：修层间违规 + 立守卫

1. 决策 `aip/supplyruntime` 归属（建议下移 foundry，对齐治理方案 §9.2）。
2. 决策 `aip/runtime` 归属（建议移入 fde，或抽契约）——**这是唯一需要架构拍板的点**。
3. `aip/engine→fde/review`、`foundry/lineage→aip/trace` 抽共享类型解除。
4. `check_layout.py` 增加层间方向断言（`foundry↛aip/fde`、`aip↛fde`、`ontology↛harvest`）。
5. 每组修复单独提交。

### 6.3 Step 2：transport 机械换引用（A+B 级）

16 个 handler 的 DTO import + handler.go ~20 个别名字段 + main.go wiring。纯机械，一次提交或按域分批。完成后 `cognitive` 引用点从 44 文件降到约 15 个（只剩 C 级 handler + handler.go 残留字段 + cmd 适配器）。

### 6.4 Step 3：按组迁移 36 个真实现（C 级）

建议顺序（先易后难、先小后大，每批 `make check` + 单独提交）：

1. **card 产卡编排**（342 行）→ businessmap 或 platform/card
2. **governance 族**（1,260 行）→ foundry/entityworkbench
3. **AI Workbench 族**（1,646 行）→ fde/factory
4. **业务版图读模型族**（2,487 行）→ foundry/businessmap + instances；**先抽离 skeleton.go 的 OAGClient 别名**
5. **pipeline + factingestion 族**（~6,700 行，含 ingest_store）→ foundry/pipeline + foundry/factingestion；最大块，内部再分 2-3 片（契约/store → 编排 runtime → review/backfill/sample）
6. **drafting 族**（583 行）→ 按 P5 裁量结果处理

### 6.5 Step 4：cmd/cognitive 收敛

7 个适配器文件（evidence/timeline/rule_trace/noop/workspace/business_resource/harvest_schedule）多为别名级，retarget 到新架构类型；main.go 拆为 `foundry_wiring.go / aip_wiring.go / fde_wiring.go / routes.go`（治理方案 §7.3）。

### 6.6 Step 5：删除兼容包 + 收尾

前置条件（执行基线 §7 第五步）：无 import 指向旧路径、旧路由已重定向、全部测试通过、Docker/CI 用新路径构建。删除 `cognitive/` 后，移除 `check_layout.py` 的 transport 豁免条款，加入"cognitive 包不得存在"断言。

### 6.7 前端轨道（独立推进）

按 `web/src/{foundry,aip}/OWNERSHIP.md` 映射表逐页从 `fde/` 迁入目标域目录，补齐 `platform/OWNERSHIP.md`；每页一片，跑 type-check；旧 `/cognitive/*` 路由保留 redirect（治理方案 §8）。

---

## 7. 验证边界

- 本次分析为**只读核查**：未移动/删除/修改任何文件，未执行 git 写操作。
- 亲验：`check_layout.py`、git 状态/历史、全部 import 方向 grep、文件计数。
- 采用自述结论未重跑：`go test ./...`、`go build ./cmd/cognitive`、`pnpm type-check`（第二阶段每批迁移后必须以 `make check` 重验）。
- 行数与子模块归属判断含少量主观成分（pipeline/factingestion 两族强耦合，合计 ~6,700 行为准）。
