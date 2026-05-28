# Dintal Harvest

本体驱动的数据采集引擎 — Dintal 平台的行业知识供给侧基础设施。

## 设计哲学

- **本体先行**: 行业知识外化为 YAML 模型包，引擎与行业解耦
- **采集是供给**: 产品核心是行业 AI 大师，采集只是数据来源
- **溯源贯穿始终**: 每条数据都有完整的来源和推导链路
- **坐一看二望三**: Phase 1 聚焦 MVP 闭环，接口预留扩展能力

## 快速启动

```bash
# 环境准备
uv venv --python 3.11 .venv
source .venv/bin/activate
uv pip install -e ".[dev]"

# 启动基础设施 (MySQL, Redis, MinIO)
docker-compose up -d

# 数据库迁移
alembic upgrade head

# 启动 API 服务
uvicorn src.api.main:app --reload --port 8000

# 启动 Celery Worker
celery -A src.workers.celery_app worker -l info

# 运行测试
pytest tests/ -v
```

## API 端点

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /health | 健康检查 |
| GET | /entities | 实体列表 (支持 quality_state 过滤) |
| GET | /entities/{id} | 实体详情 |
| POST | /query | 自然语言查询 (意图识别 + 溯源) |
| GET | /review/queue | 待审核队列 |
| POST | /review/{id}/verdict | 提交审核结论 |
| GET | /sources | 数据源列表 |
| POST | /sources | 创建数据源 |

## 模型包

模型包定义行业本体，位于 `model_packs/` 目录：

```yaml
# model_packs/auto_retail/ontology.yaml
entity_types:
  VehicleTrim:
    identity_fields: [brand, model_series, year, trim_name]
    properties: { ... }
    sources: [ ... ]
    freshness: { ... }
    storage: { primary: registry, attachments: obs }
```

## 架构

```
采集链路: Source → Crawler → Extractor → Validator → Indexer → Registry
查询链路: Question → IntentRouter → QueryRouter → Registry → Response + Provenance
```
