---
title: dintal-harvest 三项架构改进实施方案
version: v1.0
status: Draft
date: 2026-05-20
---

# dintal-harvest 三项架构改进实施方案

> 存储部分保留当时的技术选型和实验背景。当前部署、开发与测试均以[统一存储规范](technical/supabase-cypherlite.md)为准。业务事实由 Supabase 保存，CypherLite 只读授权投影。

针对架构批判中提出的三个核心缺陷，设计落地改进方案。

---

## 改进一：脚本沙箱 (Script Sandbox)

### 问题

当前 `RuleEvaluator` 只支持简单表达式 DSL（min/max/regex/enum_values/lte_field）。
当行业规则涉及跨属性推理、全文文本判断、时间计算等复杂逻辑时，YAML 表达式无法胜任。

### 方案：受限 Python 沙箱 (RestrictedPython)

在 L0 引擎中引入 `ScriptEvaluator`，允许 L1/L2 注册受限 Python 脚本片段。

#### 设计原则

1. **沙箱隔离** — 使用 RestrictedPython 编译，禁止 import/exec/eval/open/网络
2. **超时熔断** — 单次执行上限 100ms，超时即 kill
3. **白名单内置函数** — 只暴露 math/datetime/re/json 的安全子集
4. **不可变上下文** — 脚本只能读取 entity context，不能写入任何状态
5. **审计日志** — 每次脚本执行记录输入/输出/耗时，供 Trace 系统消费

#### 架构位置

```
L0 引擎内核
├── RuleEvaluator          ← 简单表达式（保留，覆盖 80% 场景）
├── ScriptEvaluator        ← 复杂规则沙箱（新增，覆盖剩余 20%）
│   ├── RestrictedCompiler ← RestrictedPython 编译
│   ├── SafeBuiltins      ← 白名单内置函数
│   ├── TimeoutExecutor   ← 超时熔断
│   └── AuditLogger       ← 执行审计
└── InvariantEngine        ← 实体级不变式（调用上述两者）
```

#### L1 YAML 声明方式

```yaml
# 简单规则（走 RuleEvaluator，不变）
guide_price_yuan:
  validation: { min: 50000, max: 5000000 }

# 复杂规则（走 ScriptEvaluator，新增）
subsidy_eligibility:
  validation:
    script: |
      # 跨属性 + 时间 + 文本推理
      if entity.props.get("ingredient_a_mg", 0) > 10:
          if "禁忌" in entity.props.get("contraindication_text", ""):
              if entity.props.get("approval_date") < date(2020, 1, 1):
                  return False
      return True
    timeout_ms: 50
    execution_mode: engine_only
```

#### 核心实现

```python
# dintal-harvest/src/engine/script_evaluator.py
from RestrictedPython import compile_restricted, safe_globals
import signal

SAFE_BUILTINS = {
    "len", "range", "enumerate", "zip", "sorted", "min", "max",
    "abs", "round", "sum", "any", "all", "isinstance", "str",
    "int", "float", "bool", "list", "dict", "set", "tuple",
}

SAFE_MODULES = {
    "math": math,
    "datetime": datetime_module,
    "re": re_safe_subset,
    "json": json_safe_subset,
}

class ScriptEvaluator:
    def compile(self, source: str, rule_id: str) -> CompiledScript:
        """编译受限 Python，启动时执行一次"""
        code = compile_restricted(source, filename=f"<rule:{rule_id}>", mode="exec")
        return CompiledScript(code=code, rule_id=rule_id)

    def execute(self, compiled: CompiledScript, context: dict,
                timeout_ms: int = 100) -> ScriptResult:
        """在沙箱中执行，超时熔断"""
        restricted_globals = safe_globals.copy()
        restricted_globals["entity"] = FrozenEntityProxy(context)
        restricted_globals["date"] = datetime.date
        restricted_globals["datetime"] = datetime.datetime

        with timeout(timeout_ms):
            exec(compiled.code, restricted_globals)
            return ScriptResult(
                passed=restricted_globals.get("_result", True),
                rule_id=compiled.rule_id,
                elapsed_ms=elapsed,
            )
```

#### 安全边界

| 禁止操作 | 实现方式 |
|---------|---------|
| import 任意模块 | RestrictedPython 编译期拦截 |
| 文件/网络 I/O | safe_globals 不包含 open/socket |
| exec/eval/compile | 从 builtins 中移除 |
| 无限循环 | signal.SIGALRM 超时 kill |
| 修改全局状态 | FrozenEntityProxy 只读代理 |
| 访问 __dunder__ | RestrictedPython 默认禁止 |

---

## 改进二：全链路 Trace 可视化

### 问题

当前架构高度元编程化，数据在 Crawler → Extractor → Validator → Indexer 之间流转时，
排障只能靠日志 grep。一旦某条数据被拒绝或丢失，运维人员无法快速定位是哪个规则、哪个步骤出了问题。

### 方案：OpenTelemetry Trace + 自定义 Span 属性

#### 设计原则

1. **每条数据一个 Trace** — 从 Crawler 抓取到 Indexer 入库，全程一个 trace_id
2. **每个处理步骤一个 Span** — crawl/extract/validate/index 各自独立 span
3. **规则执行记录为 Event** — 每条 validation rule 的执行结果记录为 span event
4. **与 dintal-agentops 集成** — trace 数据推送到已有的 Langfuse/AgentOps 平台
5. **结构化属性** — span 携带 entity_type、rule_id、source_id 等可过滤维度

#### 架构位置

```
数据流转 Trace 架构：

Crawler ──────► Extractor ──────► Validator ──────► Indexer
  │ span:crawl    │ span:extract    │ span:validate   │ span:index
  │               │                 │                 │
  │ attrs:        │ attrs:          │ events:         │ attrs:
  │  source_id    │  entity_type    │  rule_id        │  registry_ok
  │  url          │  fields_count   │  rule_result    │  graph_ok
  │  status_code  │  llm_used       │  script_id      │  rag_ok
  │  raw_size     │  confidence     │  conflict_type  │  oss_ok
  └───────────────┴─────────────────┴─────────────────┘
                    trace_id = task_id + raw_item_id
```

#### 核心实现

```python
# dintal-harvest/src/engine/tracing.py
from opentelemetry import trace
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor

tracer = trace.get_tracer("dintal-harvest")

class HarvestTracer:
    """全链路追踪 — 每条数据从采集到入库的完整生命周期"""

    def start_trace(self, task_id: str, raw_item_id: str) -> TraceContext:
        """创建顶层 trace，贯穿整个处理链路"""
        span = tracer.start_span(
            name="harvest.pipeline",
            attributes={
                "harvest.task_id": task_id,
                "harvest.raw_item_id": raw_item_id,
            }
        )
        return TraceContext(span=span, trace_id=span.get_span_context().trace_id)

    def span_crawl(self, ctx: TraceContext, source_id: str, url: str):
        """采集阶段 span"""
        return tracer.start_span("harvest.crawl", parent=ctx.span, attributes={
            "harvest.source_id": source_id,
            "harvest.url": url,
        })

    def span_validate(self, ctx: TraceContext, entity_type: str):
        """校验阶段 span — 每条规则执行记录为 event"""
        return tracer.start_span("harvest.validate", parent=ctx.span, attributes={
            "harvest.entity_type": entity_type,
        })

    def record_rule_execution(self, span, rule_id: str, passed: bool,
                              evaluator: str, elapsed_ms: float):
        """记录单条规则执行结果"""
        span.add_event("rule.executed", attributes={
            "rule.id": rule_id,
            "rule.passed": passed,
            "rule.evaluator": evaluator,  # "expression" | "script"
            "rule.elapsed_ms": elapsed_ms,
        })
```

#### Trace 查询 API

```python
# dintal-harvest/src/api/trace_routes.py
@router.get("/traces/{entity_id}")
async def get_entity_trace(entity_id: str):
    """查询某实体的完整处理链路"""
    # 返回：采集时间、来源、经过的规则、每条规则结果、入库状态

@router.get("/traces/rejected")
async def list_rejected_traces(
    entity_type: str = None,
    rule_id: str = None,
    time_range: str = "24h",
):
    """查询被拒绝的数据及其拒绝原因"""

@router.get("/traces/{trace_id}/timeline")
async def get_trace_timeline(trace_id: str):
    """获取单条 trace 的时间线视图（供前端渲染）"""
```

#### 与 dintal-agentops 集成

```yaml
# 配置：trace 数据推送到 AgentOps (Langfuse)
tracing:
  exporter: otlp
  endpoint: ${AGENTOPS_OTLP_ENDPOINT}
  service_name: dintal-harvest
  # 采样率：生产环境 10%，排障时可动态调到 100%
  sampling_rate: 0.1
  # 额外推送到本地 SQLite 供离线分析
  local_store:
    enabled: true
    path: ./data/traces.db
    retention_days: 7
```

---

## 改进三：取消动态 DDL，重新设计存储策略

### 问题

当前架构设计了三阶段存储演进：Phase 1 单表 JSON → Phase 2 动态建表 → Phase 3 完全关系化。
Phase 2/3 要求引擎根据本体声明动态生成 DDL（ALTER TABLE），在生产环境中风险极高：
- 大表 ALTER TABLE 导致锁表
- 动态 SQL 拼接的注入风险
- L1 升级时 schema diff + 数据回填的复杂度
- 不同存储引擎对类型的不一致处理

### 方案：MySQL 做 KV + ClickHouse 做分析查询

**核心思路**：放弃"让 MySQL 承担所有查询"的假设。MySQL 只做强一致性的实体身份存储（KV），
高频过滤/聚合/排序查询下沉到 ClickHouse（列式存储，天然适合宽表 + 高基数过滤）。

#### 设计原则

1. **MySQL 永远不动态 DDL** — entity 表结构固定，props 永远是 JSON
2. **ClickHouse 做查询加速** — 本体声明的 `index_hint` 属性自动同步到 ClickHouse 宽表
3. **写入路径不变** — Indexer 写 MySQL（主），异步同步到 ClickHouse（从）
4. **查询路由透明** — QueryRouter 根据查询类型自动选择 MySQL 或 ClickHouse
5. **无 Migration 负担** — ClickHouse 宽表随时可重建，不需要 ALTER TABLE

#### 新存储架构

```
写入路径（不变）：
  Indexer → MySQL (entity 表，props JSON) → 强一致，事务保障

查询加速路径（新增）：
  MySQL binlog → CDC (Debezium/Canal) → ClickHouse 宽表
  
  ClickHouse 表结构：
  ┌─────────────────────────────────────────────────────┐
  │ entity_analytics (ReplacingMergeTree)               │
  │ ─────────────────────────────────────────────────── │
  │ entity_id        String                             │
  │ entity_type      LowCardinality(String)             │
  │ tenant_id        LowCardinality(String)             │
  │ source_id        String                             │
  │ sync_state       LowCardinality(String)             │
  │ quality_state    LowCardinality(String)             │
  │ created_at       DateTime64(3)                      │
  │ updated_at       DateTime64(3)                      │
  │ -- 以下列由本体 index_hint 声明自动展开 --          │
  │ prop_energy_type      LowCardinality(String)        │
  │ prop_guide_price_yuan Int64                         │
  │ prop_sale_status      LowCardinality(String)        │
  │ prop_range_km         Int32                         │
  │ prop_dim_region       LowCardinality(String)        │
  │ ...                                                 │
  └─────────────────────────────────────────────────────┘
```

#### 查询路由决策

```python
# dintal-harvest/src/engine/query_router.py
class StorageRouter:
    """根据查询类型路由到 MySQL 或 ClickHouse"""

    def route(self, query: EntityQuery) -> StorageTarget:
        # 按 ID 精确查询 → MySQL
        if query.is_point_lookup():
            return StorageTarget.MYSQL

        # 涉及过滤/排序/聚合 → ClickHouse
        if query.has_filters() or query.has_aggregation() or query.has_order_by():
            return StorageTarget.CLICKHOUSE

        # 写入/事务操作 → MySQL
        if query.is_write():
            return StorageTarget.MYSQL

        return StorageTarget.MYSQL  # 默认回退
```

#### ClickHouse 宽表自动生成（部署时，非运行时）

```python
# dintal-harvest/src/tools/generate_clickhouse_schema.py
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

#### 与原架构的对比

| 维度 | 原方案（动态 DDL） | 新方案（MySQL KV + ClickHouse） |
|------|-------------------|-------------------------------|
| MySQL 表结构 | 随本体变化动态 ALTER | 永远固定，props 永远 JSON |
| 查询性能 | Phase 1 差，Phase 2 好 | 始终好（ClickHouse 列式） |
| 运维风险 | 高（锁表、回填、注入） | 低（ClickHouse 可随时重建） |
| 一致性 | 强一致 | 写入强一致，查询最终一致（秒级延迟） |
| L1 升级影响 | 需要 schema diff + migration | 重新生成 ClickHouse DDL + 全量重建 |
| 成本 | 只需 MySQL | 多一个 ClickHouse 实例 |

#### CDC 同步方案

```yaml
# docker-compose.yml 新增
services:
  # MySQL → ClickHouse 实时同步
  harvest-cdc:
    image: debezium/connect:2.5
    environment:
      - BOOTSTRAP_SERVERS=kafka:9092
      - GROUP_ID=harvest-cdc
    # 监听 entity 表变更，解析 props JSON，展开为 ClickHouse 列

  # 或者轻量方案：直接用 ClickHouse MaterializedMySQL 引擎
  # 无需额外组件，但功能受限
```

#### 迁移策略

1. **Phase 1 不变** — MySQL 单表 + JSON props，满足 MVP
2. **Phase 2 改为** — 新增 ClickHouse，CDC 同步，查询路由自动切换
3. **Phase 3 取消** — 不再有"完全关系化"目标，MySQL 永远做 KV

---

## 实施阶段规划

### Phase 0：项目脚手架（1 天）

创建 `dintal-harvest/` 项目骨架：

```
dintal-harvest/
├── src/
│   ├── api/              # FastAPI 路由
│   │   ├── __init__.py
│   │   └── trace_routes.py
│   ├── engine/           # L0 引擎内核
│   │   ├── __init__.py
│   │   ├── registry.py        # 本体加载 & 注册表
│   │   ├── rule_evaluator.py  # 简单表达式求值（已有设计）
│   │   ├── script_evaluator.py # 脚本沙箱（改进一）
│   │   ├── invariant_engine.py # 不变式引擎
│   │   ├── tracing.py         # 全链路追踪（改进二）
│   │   └── query_router.py    # 查询路由（改进三）
│   ├── workers/          # Celery Workers
│   │   ├── crawler.py
│   │   ├── extractor.py
│   │   ├── validator.py
│   │   └── indexer.py
│   ├── storage/          # 存储适配层
│   │   ├── __init__.py
│   │   ├── mysql_adapter.py   # MySQL KV（固定表结构）
│   │   ├── clickhouse_adapter.py  # ClickHouse 查询加速（改进三）
│   │   └── cdc_sync.py       # MySQL → ClickHouse 同步
│   └── tools/            # 部署工具
│       └── generate_clickhouse_schema.py
├── model_packs/          # L1 行业包示例
│   └── automotive/
│       ├── ontology.yaml
│       ├── rules.yaml
│       └── connectors.yaml
├── tests/
│   ├── test_script_evaluator.py
│   ├── test_tracing.py
│   └── test_storage_router.py
├── pyproject.toml
├── docker-compose.yml
└── CLAUDE.md
```

### Phase 1：脚本沙箱实现（2-3 天）

1. 实现 `ScriptEvaluator` + RestrictedPython 编译
2. 实现 `FrozenEntityProxy` 只读上下文
3. 实现超时熔断（signal-based）
4. 在 `InvariantEngine` 中集成：expression → script fallback
5. 编写测试：正常执行、超时、禁止操作、注入攻击

**验证标准**：
- `pytest tests/test_script_evaluator.py` 全过
- 恶意脚本（import os / open / exec）全部被拦截
- 超时脚本被正确 kill

### Phase 2：全链路 Trace（2-3 天）

1. 集成 OpenTelemetry SDK
2. 在 Crawler/Extractor/Validator/Indexer 各 worker 中埋点
3. 实现 trace 查询 API（按 entity_id / rule_id / 时间范围）
4. 配置 OTLP exporter → dintal-agentops
5. 实现本地 SQLite trace 存储（离线分析）

**验证标准**：
- 一条数据从 crawl 到 index 产生完整 trace
- 通过 API 可查询某实体的完整处理链路
- 被 Validator 拒绝的数据能看到具体是哪条规则

### Phase 3：存储策略重构（3-4 天）

1. 确认 MySQL entity 表结构固定（删除动态 DDL 相关代码/设计）
2. 实现 `ClickHouseSchemaGenerator`（从本体 YAML 生成 DDL）
3. 实现 CDC 同步（MySQL binlog → ClickHouse）
4. 实现 `StorageRouter`（点查 → MySQL，过滤/聚合 → ClickHouse）
5. Docker Compose 增加 ClickHouse 服务

**验证标准**：
- MySQL 表结构在 L1 变更时不会 ALTER TABLE
- ClickHouse 宽表能从本体自动生成
- 过滤查询走 ClickHouse，延迟 < 100ms
- 数据写入 MySQL 后 < 5s 可在 ClickHouse 查到

---

## 依赖与风险

| 依赖 | 说明 | 备选方案 |
|------|------|---------|
| RestrictedPython | 脚本沙箱核心 | 备选：Lua via lupa |
| OpenTelemetry SDK | Trace 标准 | 已是行业标准，无风险 |
| ClickHouse | 查询加速 | 备选：StarRocks / DuckDB（嵌入式） |
| Debezium/Canal | CDC 同步 | 备选：ClickHouse MaterializedMySQL 引擎 |

| 风险 | 缓解措施 |
|------|---------|
| RestrictedPython 沙箱逃逸 | 双层防护：RestrictedPython + 进程级 seccomp |
| ClickHouse 运维复杂度 | MVP 可用 DuckDB 嵌入式替代 |
| CDC 延迟导致查询不一致 | 查询 API 返回 data_freshness 字段 |
| Trace 数据量过大 | 采样率可配置 + 本地 TTL 自动清理 |

---

## 对原架构文档的修订

实施后需要修改 `dintal-harvest-architecture.md` 中以下章节：

1. **§3.3 Registry 存储演进策略** — 删除 Phase 2/3 动态 DDL 描述，替换为 ClickHouse 方案
2. **§4.0 L0 规则求值器** — 新增 ScriptEvaluator 描述和 L1 声明方式
3. **§1 容器图** — 新增 ClickHouse 节点和 Trace 数据流
4. **技术栈总览表** — 新增 ClickHouse、OpenTelemetry、RestrictedPython
