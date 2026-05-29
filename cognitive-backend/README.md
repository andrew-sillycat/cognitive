# Dintal Harvest

本体驱动的认知中心服务。**仅保留**业务版图（认知中心）的常驻 Web 服务，事实层从 MySQL 取数，不再保留任何内存版 demo。

## 工程

- module: `dintal.io/harvest`
- 依赖：`dintal.io/ontology`
- 本地替换：`replace dintal.io/ontology => ../dintal-ontology`
- 唯一可运行入口：`cmd/cognitive-server`

## 设计哲学

- **本体先行**：行业知识外化为模型包，业务版图骨架视图直接消费 model_pack。
- **不绕 Registry**：实例视图通过 [事实消费] OAG `business_graph_query` 取 L1 数据，OAG 背后是 MySQL `entity` / `entity_relation` 表。
- **殊相不可枚举**：实例视图不暴露全局浏览，必须带 ObjectID 上下文。

## 启动

```bash
cd /Users/tianxufeng/Workspace/dintal2/dintal-harvest

# 单元测试
go test ./...

# 启动业务版图工作台（默认 :9902）
go run ./cmd/cognitive-server

# 自定义参数
go run ./cmd/cognitive-server \
  --dsn "ontology:ontology@tcp(127.0.0.1:3306)/dintal-ontology?parseTime=true" \
  --addr ":9902" \
  --model-pack model_packs/auto_retail/ontology.yaml

# 也可以用环境变量
HARVEST_MYSQL_DSN=... HARVEST_LISTEN_ADDR=:9902 HARVEST_MODEL_PACK=... \
  go run ./cmd/cognitive-server
```

打开 http://localhost:9902/ 进入业务版图。

## API

| 路径 | 用途 |
|---|---|
| `GET /api/cognitive/objects?domain=...` | 业务对象总览（§2.3.4） |
| `GET /api/cognitive/objects/{entity_type}` | 实体详情（§2.3.5）+ Top 5 实例预览 |
| `GET /api/cognitive/instance/{object_id}` | 单实例 360° 概览（§2.3.11） |
| `GET /healthz` | MySQL ping |

## 数据通路

| 层 | 物理来源 | 服务通路 |
|---|---|---|
| L0 EntityType / Property / Relation / Rule | model_pack ontology.yaml | `loader.LoadYAML` → `cognitive.StaticSnapshot` |
| L1 Entity / RelationInstance | MySQL `entity` / `entity_relation` | `mysqlstore.NewRegistryStore` → `oag.Service` → `cognitive.ServiceOAGClient` |

启动时会自动 `mysqlstore.Migrate` 建表（幂等）。如不需要可加 `--migrate=false`。

## 与 Ontology 的关系

Harvest 依赖 ontology，不反向依赖：

```text
cognitive-server → cognitive (服务) → ontology (loader / oag / store/mysql)
```

## 与 DinTalClaw 的关系

Harvest 不持有 LLM provider。LLM、Tool、Skill、UI Runtime 归 DinTalClaw。
