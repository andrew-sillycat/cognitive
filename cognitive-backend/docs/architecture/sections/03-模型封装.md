## 7. 模型包规范 (Model Pack Specification)

### 目录结构

```
model-pack-{industry}-v{X.Y}/
├── manifest.yaml                 # 包元信息
├── ontology/
│   ├── entities/*.yaml           # 实体定义
│   ├── relations.yaml            # 实体间关系
│   └── seed/*.yaml               # 主数据种子
├── rules/
│   ├── scheduling.yaml           # 调度频率
│   ├── validation.yaml           # 字段校验
│   ├── conflict.yaml             # 冲突解决
│   ├── trust.yaml                # 信任层级
│   ├── alerting.yaml             # 告警规则
│   ├── lifecycle.yaml            # 生命周期
│   └── compliance.yaml           # 合规约束
├── connectors/
│   ├── {connector-type}/
│   │   ├── sites.yaml            # 站点列表
│   │   └── selectors.yaml        # 提取规则
│   └── ...
└── prompts/
    ├── extract_{entity}.md       # LLM 提取提示词
    └── answer_boundary.md        # Agent 回答边界
```

### manifest.yaml 格式

```yaml
name: automotive-retail
version: "1.0.0"
industry: 汽车零售
description: 覆盖车型价格、补贴政策、召回公告、投诉、安全评级、UGC 六大实体
author: DinTal 架构组

requires:
  engine_version: ">=1.0.0"
  connectors:
    - gov-portal
    - gov-bulletin
    - brand-official
    - industry-platform
    - social-platform
    - complaint-platform

entities:
  - vehicle_trim
  - subsidy_policy
  - vehicle_recall
  - complaint
  - safety_rating
  - ugc_content

sources_count: 58
seed_data_count: 630
```

---

## 8. 项目目录结构

> **拆分原则**：单仓库、模块化代码、进程按需拆。5 个子系统（core/ingest/reasoning/review/dataset）import 边界明确，初始 2 个进程（API + Workers），遇到瓶颈再拆进程。

```
dintal-harvest/
├── docker-compose.yml             # 本地开发编排
├── Dockerfile                     # 生产镜像
├── pyproject.toml                 # Python 项目配置（uv/poetry）
│
├── src/
│   ├── core/                      # ═══ 共享内核（本体、类型系统、注册表）═══
│   │   ├── ontology/              # 本体加载与运行时模型
│   │   │   ├── loader.py          #   OntologyLoader — YAML → 内存模型
│   │   │   ├── match_index.py     #   MatchIndex — Trie + 别名 + 拼音
│   │   │   ├── rule_compiler.py   #   RuleCompiler — YAML → CompiledRule
│   │   │   ├── projector.py       #   Projector — 投影为各组件视图
│   │   │   └── hot_reload.py      #   热更新 — 影子副本 + 原子切换
│   │   │
│   │   ├── registry/              # 注册表（类型/管道/存储/策略）
│   │   │   ├── type_registry.py   #   TypeDefinition + 内置类型
│   │   │   ├── pipeline_registry.py  # PipelineRegistry + 白名单
│   │   │   ├── storage_registry.py   # StorageRegistry + 适配器
│   │   │   ├── conflict_registry.py  # ConflictStrategyRegistry
│   │   │   └── connector_registry.py # ConnectorRegistry
│   │   │
│   │   ├── models/                # SQLAlchemy 数据模型
│   │   │   ├── entity.py          #   Entity + EntityCandidate
│   │   │   ├── source.py          #   Source + SiteConfig
│   │   │   ├── task.py            #   AcquisitionTask
│   │   │   ├── review.py          #   ReviewTask + ReviewVerdict
│   │   │   └── model_pack.py      #   ModelPack + Migration
│   │   │
│   │   └── types.py               # 共享数据类（Intent, EntityView, etc.）
│   │
│   ├── ingest/                    # ═══ 采集子系统（离线、高吞吐）═══
│   │   ├── scheduler.py           #   Celery Beat — 定时调度 + 按需触发
│   │   ├── crawler.py             #   Crawler Worker — 调度连接器执行采集
│   │   ├── extractor.py           #   Extractor Worker — CSS + LLM 提取
│   │   ├── validator.py           #   Validator Worker — Schema 校验 + 冲突仲裁
│   │   ├── indexer.py             #   Indexer Worker — 跨系统写入编排（唯一写入者）
│   │   ├── graph_syncer.py        #   GraphSyncer — 图谱节点/边同步
│   │   ├── edge_builder.py        #   EventDrivenEdgeBuilder — 事件驱动建边
│   │   └── lifecycle_manager.py   #   过期/归档/级联清理
│   │
│   ├── reasoning/                 # ═══ 推理子系统（在线、低延迟）═══
│   │   ├── intent/                # 三层意图路由
│   │   │   ├── router.py          #   IntentRouter — 三层调度
│   │   │   ├── rule_match.py      #   L1 规则匹配
│   │   │   ├── embedding_match.py #   L2 Embedding 语义匹配
│   │   │   └── llm_classify.py    #   L3 LLM 兜底分类
│   │   │
│   │   ├── planner.py             #   Planner — 意图→推理模式→DAG
│   │   ├── aggregator.py          #   Aggregator — 跨通道属性聚合
│   │   ├── rule_engine.py         #   RuleInterpreter — 规则求值器
│   │   ├── graph_engine.py        #   GraphQuerier — 图遍历/路径搜索
│   │   ├── llm_engine.py          #   LLMEngine — 语义推理 + 回答生成
│   │   ├── confidence.py          #   ConfidenceCalculator — 置信度模型
│   │   ├── gap_detector.py        #   GapDetector — 缺口检测 + 负向缓存
│   │   ├── provenance.py          #   ProvenanceTracker — 溯源链
│   │   └── rag_filter.py          #   RAGFlowStateFilter — 检索后置校验
│   │
│   ├── review/                    # ═══ 审核子系统（人机协同）═══
│   │   ├── triggers.py            #   审核触发规则引擎
│   │   ├── queue.py               #   审核队列管理（优先级/SLA）
│   │   ├── assignment.py          #   审核员分配策略
│   │   ├── ai_assist.py           #   AI 辅助预判
│   │   ├── verdict.py             #   裁决处理 + 状态流转
│   │   ├── dataset_audit.py       #   数据集审核 Pipeline
│   │   └── metrics.py             #   审核指标统计
│   │
│   ├── dataset/                   # ═══ 数据集子系统（离线、批量）═══
│   │   ├── pusher.py              #   DatasetPusher — 定时推送到 Easy Dataset
│   │   ├── factory.py             #   DatasetFactory — ClickHouse 聚合 + 格式化
│   │   ├── transformer.py         #   格式转换（内部格式 → Alpaca/ShareGPT）
│   │   ├── exporter.py            #   从 Easy Dataset 拉取导出
│   │   └── quality_gate.py        #   质量门控（自动检查 + 发布条件）
│   │
│   ├── connectors/                # ═══ 连接器插件（可插拔）═══
│   │   ├── base.py                #   BaseConnector 基类
│   │   ├── gov_portal.py          #   政府门户（HTTP + CSS）
│   │   ├── gov_bulletin.py        #   政府公告（HTTP + PDF）
│   │   ├── brand_official.py      #   品牌官网（Playwright）
│   │   ├── industry_platform.py   #   行业平台（Playwright + 登录态）
│   │   ├── social_platform.py     #   社媒平台
│   │   ├── video_platform.py      #   视频平台（下载 + 转写）
│   │   └── rss_feed.py            #   RSS/Atom 订阅
│   │
│   ├── api/                       # ═══ 统一 API 层（FastAPI）═══
│   │   ├── source_api.py          #   来源管理、任务管理
│   │   ├── query_api.py           #   Agent 查询入口（→ reasoning）
│   │   ├── review_api.py          #   审核工作台 API
│   │   ├── admin_api.py           #   模型包管理、监控、健康检查
│   │   └── deps.py                #   依赖注入（DB session, Redis, etc.）
│   │
│   └── adapters/                  # ═══ 外部系统适配器 ═══
│       ├── mysql.py               #   MySQL (Entity Registry)
│       ├── graphstore.py          #   FalkorDB / NebulaGraph
│       ├── ragflow.py             #   RAGFlow API
│       ├── obs.py                 #   OBS (华为云对象存储)
│       ├── redis_client.py        #   Redis (锁/缓存/Pub-Sub)
│       ├── clickhouse.py          #   ClickHouse (信号日志)
│       └── easy_dataset.py        #   Easy Dataset API
│
├── model-packs/                   # 内置模型包（可独立版本控制）
│   ├── automotive-retail/         # 汽车零售（首期）
│   │   ├── manifest.yaml          #   包元信息 + 版本
│   │   ├── ontology/              #   实体/关系/属性 YAML
│   │   ├── rules/                 #   推理规则 YAML
│   │   ├── connectors/            #   来源配置 (sites.yaml)
│   │   ├── prompts/               #   LLM prompt 模板
│   │   ├── seed/                  #   种子数据
│   │   └── migrations/            #   版本迁移脚本
│   └── real-estate/               # 房地产（验证行业）
│
├── tests/
│   ├── unit/                      # 按模块组织
│   │   ├── core/
│   │   ├── ingest/
│   │   ├── reasoning/
│   │   └── review/
│   ├── integration/               # 跨模块集成测试
│   └── fixtures/                  # 测试数据
│
└── docs/
    ├── architecture/              # 本文档
    └── api/                       # API 文档（自动生成）
```

### 模块依赖关系

```mermaid
graph TD
    API[api/] --> Reasoning[reasoning/]
    API --> Review[review/]
    API --> Ingest[ingest/]

    Reasoning --> Core[core/]
    Reasoning --> Adapters[adapters/]

    Ingest --> Core
    Ingest --> Adapters
    Ingest --> Connectors[connectors/]

    Review --> Core
    Review --> Adapters

    Dataset[dataset/] --> Core
    Dataset --> Adapters

    Core --> Adapters
```

**依赖规则**：
- `core/` 不依赖任何其他 src 模块（只依赖 `adapters/`）
- `ingest/`、`reasoning/`、`review/`、`dataset/` 都依赖 `core/`，互不依赖
- `api/` 是入口层，可以调用任何子系统
- `connectors/` 只被 `ingest/` 使用
- `adapters/` 是最底层，封装所有外部系统 SDK

### 进程部署映射

| 进程 | 包含模块 | 资源特征 | 扩缩容策略 |
|------|---------|---------|-----------|
| **API Server** | api/ + reasoning/ + core/ + adapters/ | CPU 轻量，内存中等（本体索引） | 按 QPS 水平扩展 |
| **Ingest Workers** | ingest/ + connectors/ + core/ + adapters/ | CPU/GPU 密集（LLM 提取） | 按队列积压自动扩缩 |
| **Scheduler** | ingest/scheduler.py + dataset/pusher.py | 极轻量 | 单实例 |

初始阶段 API Server 和 Reasoning 在同一进程内（共享本体内存索引，零网络开销）。当推理延迟被采集 CPU 影响时，再拆为独立进程。

---

