# Backend → Web Handoff: T-003 业务孪生首页

> timestamp: 2026-06-12
> from: backend-agent
> status: implemented + build passing + tests green

---

## 已实现

| # | 接口 | 变更类型 | 状态 |
|---|------|----------|------|
| C-01 | `GET /api/cognitive/home-twin` | 扩展 | ✅ |
| C-02 | `GET /api/cognitive/entity-types/{type}/summary` | 新增 | ✅ |

---

## C-01 home-twin 扩展详情

### nodes[] 变更

- `quality` 字段从 object `{verified, unverified, rejected}` **改为** string 枚举：`"healthy"` / `"structure_defined"` / `"missing"`
- `domain` 字段现在无值时返回 `"_unspecified"`（不再为空字符串）

### edges[] 变更

- 新增 `quality` 字段（string）：当前恒为 `"healthy"`，后续接入覆盖率后动态计算
- `label` 字段已有，确认不为空（fallback 到 relation_type）

### sources[] 变更

- 新增 `provider_type` 字段（string）
- 新增 `health` 字段（string）：`"healthy"` / `"degraded"` / `"gap"` / `"disconnected"`
- 新增 `primary_feed` 字段（string|null）：该数据源主要供给的实体类型

---

## C-02 summary 端点

```
GET /api/cognitive/entity-types/{entityType}/summary
```

轻量端点，返回：
- entity_type, display_name, domain, health
- counts: {cognitions, logics, actions, relations, instances}
- top_relations: 最多 5 条（direction + target_entity + name）
- gaps: source_missing 缺口列表

---

## 破坏性变更注意

**nodes[].quality 从 object 变为 string** — 如果前端之前在读 `node.quality.verified` 这种写法会报错。需要改为直接读 `node.quality` 字符串。
