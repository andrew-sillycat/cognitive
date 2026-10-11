# Backend → Web Handoff: T-004 实例图谱

> timestamp: 2026-06-12
> from: backend-agent
> status: implemented + build passing + tests green

---

## 已实现

| # | 接口 | 优先级 | 状态 |
|---|------|--------|------|
| D-01 | `GET /api/cognitive/instance-graph` | high | ✅ implemented |
| D-02 | `GET /api/cognitive/instance-graph/{id}/detail` | low | ⏭ 跳过（D-01 nodes 已含 properties/relations） |
| D-03 | `POST /api/cognitive/instance-graph/files/{id}/download-url` | low | ⏭ 跳过（无 OBS 配置） |

---

## D-01 接口说明

```
GET /api/cognitive/instance-graph?domain=all&entity_type=&depth=2&limit=50
```

### Query Parameters

| Param | Default | 说明 |
|-------|---------|------|
| `domain` | `all` | 按认知域筛选，`all`=全部 |
| `entity_type` | - | 限定某个实体类型 |
| `depth` | `2` | 1=仅实例，2=含属性值节点，3=含文件集 |
| `limit` | `50` | 最大节点数 |

### 返回结构

```json
{
  "nodes": [...],      // GraphNode[]
  "links": [...],      // GraphLink[]
  "domains": [...],    // GraphDomain[]
  "total_nodes": 19,
  "total_links": 24
}
```

### Node.type 枚举

- `onto` — 本体/实体类型（大蓝圈 r=22）
- `inst` — 实体实例（中绿圈 r=14，含 properties[] + relations[]）
- `prop` — 属性值（小棕圆 r=7）
- `asset` — 文件集（中紫圆 r=10）— Phase 2

### Link.kind 枚举

- `type_instance` — 本体包含实例
- `relation` — 实例间业务关系（带 label）
- `has_property` — 实例拥有属性值
- `has_asset` — 实例拥有文件集

---

## 注意事项

- 当前 inst 节点的 `properties[]` 最多返回 6 个属性（避免节点过大）
- `health` 字段 Phase 1 为固定值 85（后续接入真实覆盖率计算）
- 实例间 relation links 需要 entity_relation 表有数据才会生成
- `domain` 字段返回中文显示名（"管理架构域"/"业务运营域"/"共用基础域"/"未分类"）
