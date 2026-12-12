# Backend → Web Handoff: T-005 数据供给

> timestamp: 2026-06-12
> from: backend-agent
> status: implemented + build passing + tests green

---

## 已实现

| # | 接口 | 优先级 | 状态 |
|---|------|--------|------|
| E-01 | `GET /api/cognitive/datasources/summary` | high | ✅ implemented |
| E-02 | `GET /api/cognitive/datasources` | high | ✅ implemented |
| E-03 | `GET /api/cognitive/datasources/{id}/detail` | high | ✅ implemented |
| E-04 | `GET /api/cognitive/datasources/{id}/permissions` | medium | ✅ implemented |
| E-05 | `POST /api/cognitive/datasources` | medium | ✅ implemented |
| E-06 | `POST /api/cognitive/datasources/{id}/test-connection` | low | ✅ implemented |
| E-07 | `POST /api/cognitive/datasources/{id}/refresh-schema` | low | ✅ implemented (202) |

---

## 注意事项

### 路径约定

新端点全部在 `/api/cognitive/datasources` 下（注意：不带连字符）。与已有 B-01/B-02 的 `/api/cognitive/data-sources` 并存——前者是完整数据源管理页面用，后者是建模工具选择数据源时的精简列表。

### 种子数据

Phase 1 使用内存 store + 预填种子数据，包含 6 个示例数据源覆盖全部 4 种 category：
- s1: ERP 订单库 (db/MySQL) — status=ok
- s2: CRM 系统 (api/REST) — status=ok
- s3: 车型图库 API (api/REST) — status=ok
- s4: 订单事件流 (mq/Kafka) — status=ok，含 consumer_groups
- s5: 供应商数据湖 (file/S3) — status=ok，含 directory 信息
- s6: DMS 经销商管理 (db/MySQL) — status=err

### E-06/E-07 行为

- `test-connection`: Phase 1 基于当前 status 模拟（ok → 45ms 成功，err → Connection refused）
- `refresh-schema`: 返回 HTTP 202 + "refreshing" 状态，Phase 1 不执行实际刷新

### 响应结构完全对标契约

响应 JSON 字段名和结构严格按照 `T-005-data-supply-contract.md` 中的示例。前端可直接按契约对接。

---

## 新增文件

```
dintal-harvest/cognitive/data_supply.go           — 类型定义 + DataSupplyService (E-01~E-07)
dintal-harvest/cognitive/data_supply_mem_store.go  — MemDataSupplyStore (种子数据)
dintal-harvest/cognitive/transport/handlers_data_supply.go — HTTP handlers
```

## 修改文件

```
dintal-harvest/cognitive/transport/handler.go     — Deps 加 DataSupply, 注册路由
dintal-harvest/cmd/cognitive-server/main.go       — 装配 MemDataSupplyStore + DataSupplyService
```
