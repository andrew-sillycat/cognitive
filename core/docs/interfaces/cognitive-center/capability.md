# Capability — 平台能力

> Base path: `/api/cognitive/platform-capabilities`, `/api/cognitive/capabilities/`
> 实现状态: implemented

---

## GET /api/cognitive/platform-capabilities

平台能力清单 — 把 OAG 查询面投影成业务能力视图。

**Query:** `tenant_id`

**Response 200:** 能力列表 + 运行时可用性状态。

---

## GET /api/cognitive/capabilities/{capability_id}

单个能力健康度详情。

**Path:** `capability_id`（如 `ontology-health`）

**Query:** `tenant_id`

**Response 200:** 能力健康视图（含指标、缺口、建议）。

**Response 404:** capability_id 不存在。
