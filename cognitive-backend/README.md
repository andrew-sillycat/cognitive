# Dintal Harvest

本体驱动的采集、推理、Gap、Review、Refinement 编排引擎。

## 当前工程状态

当前主实现是 **Go**：

- module: `dintal.io/harvest`
- 依赖：`dintal.io/ontology`
- 本地替换：`replace dintal.io/ontology => ../dintal-ontology`

历史 Python / FastAPI / Celery 入口仍可能残留在部分文件中，但不作为当前主运行入口。当前工程约束以 `CLAUDE.md` 为准：Harvest 使用 Go，调度以内置 goroutine / cron 为主，不引入 Redis/Celery 作为正式调度层。

## 设计哲学

- **本体先行**：行业知识外化为模型包，采集和推理围绕本体运行。
- **采集是供给**：产品核心是行业 AI 能力，采集是可信知识供给链路。
- **溯源贯穿始终**：查询、事实、审核、本体演化都必须可解释、可追溯。
- **工程先闭环**：优先保证最小端到端主链路可运行，再扩展页面和复杂资产。

## 快速验证

```bash
cd /Users/tianxufeng/Workspace/dintal2/dintal-harvest

# 单元与集成测试
go test ./...

# 验证：本体演化 → 查询行为变化 → 溯源可见
go run ./cmd/engine-verify

# 本地端到端页面 demo，默认 http://localhost:9900
go run ./cmd/harvest-e2e

# 查询溯源 / 认知工作台 / §09 Reasoning demo，默认 http://localhost:9902
# 可用 HARVEST_QUERY_TRACE_ADDR=127.0.0.1:19902 覆盖监听地址
go run ./cmd/harvest-query-trace

# §09 Reasoning Engine Phase 1A demo API
curl -fsS -X POST "http://127.0.0.1:9902/api/reasoning/ask" \
  -H 'Content-Type: application/json' \
  -d '{"query":"比亚迪汉在广东能拿补贴吗？"}'

# §11 Lineage Governance Phase 1A demo API
curl -fsS "http://127.0.0.1:9902/api/lineage/health"
curl -fsS --get "http://127.0.0.1:9902/api/lineage/fact" \
  --data-urlencode 'id=VehicleTrim:brand=比亚迪:model_series=汉:trim_name=EV 旗舰版'
```

## 主要可运行入口

| 命令 | 端口 | 说明 | 状态 |
|---|---:|---|---|
| `go run ./cmd/engine-verify` | - | 命令行验证本体演化、查询变化、溯源对比 | 当前推荐验收入口 |
| `go run ./cmd/harvest-cli` | - | 交互式导师 CLI | demo / memory store |
| `go run ./cmd/harvest-e2e` | `9900` | 采集、查询、溯源、审核的 Web demo | demo / memory store |
| `go run ./cmd/harvest-query-trace` | `9902` | 查询溯源、认知图谱、Workbench、§09 Reasoning 和 §11 Lineage Governance Phase 1A demo | 当前推荐页面入口 |
| `go run ./cmd/demo-review-server` | - | Review 相关 demo | demo |
| `go run ./cmd/refinement-demo` | - | 本体 refinement demo | demo |
| `go run ./cmd/schema-plan-web` | - | Schema plan Web demo | demo |

## 与 Ontology 的关系

Harvest 依赖 `dintal-ontology`，不反向依赖调用方：

```text
harvest → ontology → 标准库 + DB driver
```

当前 demo 中大量使用 memory store / mock client。正式端到端收口需要逐步补齐 MySQL Registry、Provenance、Review、WorkbenchSnapshot 的持久化路径。

## 与 DinTalClaw 的关系

Harvest 不直接持有 LLM provider。LLM 调用、工具执行、Skill、UI Runtime 归 DinTalClaw 承担。Harvest 负责本体驱动的编排、采集、Gap detection、Review、Refinement 和 Tool 包装。

## 本地脚本

```bash
# 启动当前推荐页面 demo：http://localhost:9902
./scripts/dev.sh

# 兼容外部 loader 的启动 wrapper
./scripts/start_backend.sh
```

## 当前端到端缺口

1. demo 使用 memory store / mock client，尚未全面切到 MySQL 模式。
2. 汽车召回样例尚未整理成标准 model pack + seed 数据包。
3. 第 11 章 Lineage Governance 当前是 memory-store deterministic MVP，尚未包含 MySQL lineage tables、完整图查询、完整 UI、OpenTelemetry 和自动修复。
4. 第 12 章 Workbench 的正式 API/DTO 尚需收口。
5. Harvest trace、平台 trace、AgentOps 的边界需要在工程运行层面进一步明确。
6. 顶层 E2E 验收脚本位于 `../scripts/verify-e2e.sh`，用于固定当前可运行主链路。
