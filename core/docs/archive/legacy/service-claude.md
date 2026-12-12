# CLAUDE.md — dintal-harvest

## 当前工程布局（2026-09-21）

本目录为统一 Cognitive 仓库的 `backend/`，兄弟目录 `ontology/` 保留独立 Go module。根目录 `go.work` 和 `Makefile` 统一开发、测试与构建，只产出一个 cognitive-server。模型包在根目录 `model_packs/`。下文旧 dintal 目录名属于历史架构描述，路径以根目录 README 为准；backend → ontology 的依赖方向继续有效。

## 定位

DinTalClaw 平台的**意图编排与采集推理引擎**（对标 Palantir AIP）。
依赖 DinTalClaw 运行时 + dintal-ontology 知识平台。

## 系统分层

```
DinTalClaw (Layer 2: 运行时 — LLM/Tool/Skill/UI)
    │
    ├── dintal-harvest (Layer 1: 编排 — 采集/调度/推理/Gap)
    │       │
    │       └── dintal-ontology (Layer 0: 知识平台 — 本体/实体/溯源)
    │
    ├── RnDMaster (研发管理)
    └── 未来 Master...
```

## 架构约束（强制）

详见 `docs/architecture/archive/previous-layout/principles.md`

### 依赖方向

```
harvest → ontology → 标准库 + DB driver（零框架依赖）
harvest → DinTalClaw interfaces
```

- **ontology 禁止 import DinTalClaw 或 harvest**
- **harvest 禁止反向依赖 ontology 的调用方**
- 依赖方向必须单向，违反即架构腐化

### 语言与工程

- **Go**，纯 Go，**禁止 CGo 依赖**
- ontology: 独立 Go module (`github.com/dintal/ontology`)
- harvest: DinTalClaw 内部包 (`internal/harvest/`)
- 遵循 DinTalClaw 质量门禁：`gofmt` + `go vet ./...` + `go test ./...`

### LLM 归属

- **harvest 和 ontology 均不持有 LLM provider**
- 所有 LLM 调用由 DinTalClaw 框架完成
- **禁止在 harvest/ontology 代码中 import LLM SDK 或直接调用 LLM API**

### 模块职责边界

| 能力 | dintal-ontology | dintal-harvest |
|------|:-:|:-:|
| Model pack 加载（YAML → schema） | ✅ | |
| Entity Registry（CRUD、去重） | ✅ | |
| Provenance 记录 | ✅ | |
| Validation 规则引擎 | ✅ | |
| Conflict resolution | ✅ | |
| Quality state 状态机 | ✅ | |
| 查询原语 | ✅ | |
| Crawler（rod、HTTP） | | ✅ |
| Scheduler（cron 调度） | | ✅ |
| Extraction 编排 | | ✅ |
| Gap detection | | ✅ |
| Tool 注册 | | ✅ |
| Soul / Skill 定义 | | ✅ |

### 存储

- **harvest 禁止直接操作数据库**，必须通过 ontology Registry 接口
- **存储是逻辑种类 + adapter 切分**：registry/graphstore/tsdb/ragflow/obs 是稳定的逻辑种类（由本体四轴派生），物理实现由 ontology 的 StorageRegistry adapter 绑定，按规格可换。小规格按"该用什么底座做什么"切分：**SQLite**（结构化本体实例数据——点值/时序/关系，JSON-first，纯 Go `modernc.org/sqlite`）+ **RAGFlow**（RAG，经 dintal-km）+ **OBS/数据湖**（文件）；中大规格升级为 MySQL/分布式向量库/S3 等。**换规格只换 adapter 注册，本体契约与派生规则零改动**。RAG 不降级成全文、文件不塞本地 FS——不假装单库通吃
- Registry 接口用**语义操作**定义（写事实 / 按身份取 / 邻居查询 / 范围查询 / 全文检索），**禁止泄漏 SQL / JSON path / FTS5 等存储方言**到引擎层
- 各 adapter 的连接与 migration 归 ontology 管（小规格 SQLite 文件、中大规格 MySQL/MinIO）
- **强校验不依赖存储**：type/required/validation/invariants 一律在本体引擎 Validator 执行，与底层是 JSON 还是列无关；JSON-first 不等于少校验
- **禁止读写 DinTalClaw statsdb**

### 调度

- goroutine + cron（robfig/cron）
- **禁止引入 Redis/Celery/外部队列**

### 浏览器采集

- rod（Chrome DevTools Protocol）
- **禁止 Playwright/Puppeteer**

### 代码分层

```
dintal-ontology/                   # github.com/dintal/ontology — 独立 module
├── model.go                       # OntologyModel, EntityTypeDef
├── entity.go                      # Entity, Query, QualityState
├── registry.go                    # Registry interface + impl
├── provenance.go                  # Provenance tracking
├── validator.go                   # Schema-driven validation
├── conflict.go                    # Conflict strategies
└── loader.go                      # YAML model pack loader

dintal-harvest/                    # github.com/dintal/harvest — 独立 module
├── go.mod                         # require ontology + dintalclaw interfaces
├── cognitive/                     # 认知中心 业务版图 服务层（骨架视图 + 实例视图）
└── cmd/cognitive-server/          # 唯一的常驻 Web 入口（MySQL 后端）
```

**保持 cmd 目录纯净。** 新增 demo / 调试入口前先确认是否真的需要独立进程，否则合到 cognitive-server 子路由。

## 反模式清单

| 禁止 | 原因 |
|------|------|
| harvest/ontology 自己调 LLM | LLM 归框架管 |
| ontology import DinTalClaw | 知识平台必须框架无关 |
| harvest 直接操作数据库 | 必须通过 ontology 接口 |
| 启动独立 HTTP 服务 | 函数调用，不走网络 |
| 引入 CGo 依赖 | 跨平台约束 |
| 引擎代码放 master 包 | 声明与实现分离 |
| 行业逻辑硬编码 | 必须走本体模型包 |
| Redis/Celery 做调度 | goroutine + cron 内化 |
| 读写 DinTalClaw statsdb | 存储边界隔离 |
| ontology 反向依赖 harvest | 依赖方向单向 |
| 新增数据模型不声明全局关系 | 孤岛模型禁止 |

### 数据模型可追溯性（强约束）

**新增任何数据模型（表/集合/节点），必须回答 5 个问题，否则打回：**

1. **实现了哪个元模型？** — 物理表必须追溯到概念层元模型（§6.x）
2. **和哪些模型有关系？** — 显式声明 FK/引用，禁止让读者猜
3. **在全局存储分层的位置？** — L0/L1/L2 归属 + 理由
4. **如果是孤岛（无 FK），为什么不合并？** — 必须给出合法理由（生命周期不同/访问模式不同/所有权不同/规模差异）
5. **引入后对已有模型的影响？** — 写入流程、事务边界、一致性保障的变化

详见 `docs/architecture/archive/previous-layout/harvest/principle-model-traceability.md`

## Key Patterns

1. **Ontology-first**: 所有行为从 `model_packs/*/ontology.yaml` 派生
2. **Indexer is the sole writer**: Crawler 不直接写 Registry，通过 ontology 接口
3. **Quality state filtering**: 查询过滤 `quality_state`（rejected 不可见）
4. **Provenance always**: 每条入库实体必须有 origin + derivation 溯源
5. **RAG via dintal-km**: harvest 通过 dintal-km API 入 RAG，禁止直连 RAGFlow
6. **审核不阻塞入库**: 数据先入 Registry(unverified)，审核异步改状态
7. **两类审核分离**: 数据审核(Reviewer) vs 本体审核(DataArchitect)，禁止混用

## Conventions

- 中文注释和文档；代码标识符英文
- Commit messages: Conventional Commits (`feat(scope): description`)
- 状态机用枚举（QualityState, SyncState, TaskStatus）
