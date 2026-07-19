---
title: [卡片协议] 认知中心通用卡片信封与渲染契约
version: v1.0
status: Draft
author: DinTal 架构组
date: 2026-06-18
last_updated: 2026-06-18
---

# [卡片协议] 认知中心通用卡片信封与渲染契约

> Universal Card Envelope & Rendering Contract for the Cognitive Center

[卡片协议] 定义认知中心所有场景（AI 工作台 S1 本体建模 / S4 探索诊断 / S3 应用配置 / S2 指标设计）共享的卡片数据结构与前后端渲染契约。它是「卡片底座」的契约层——后端按此产卡，前端按此渲染，一份契约同时约束两端。

核心思路（借鉴 NocoBase schema-component，但刻意克制）：

- **卡片是带类型声明的纯数据**。后端只声明卡片 `type` + 给 `payload`，不关心长什么样。
- **前端按 `type` 查组件注册表渲染**。新增一种卡 = 后端加一个 type 枚举 + 前端注册一个组件，渲染器零改动。
- **不抄 NocoBase 的重量**：type 一层映射预制组件，不做任意深度 schema 递归解释；payload 扁平，不做响应式 schema 树。详见 §15.6 性能约束。

---

## 15.1 定位与边界

### 15.1.1 一句话定位

> [卡片协议] 是认知中心对话流中所有卡片的统一信封与前后端渲染契约，让「新增卡片」成为加一个 type + 注册一个组件的增量操作，而非改渲染器。

### 15.1.2 负责什么

| 能力 | 说明 |
|---|---|
| 统一信封 | 所有场景的卡片共用一个 `Card` 结构（id/type/title/status/payload/actions/meta）。 |
| 类型词典 | `type` 是前后端共享的枚举 key，前端据此查组件渲染。 |
| 操作协议 | `actions` 统一描述按钮（调 API 或路由跳转），前端一套逻辑处理所有卡的交互。 |
| 通用规范 | `meta` 编码 PRD §五规范：数据来源、可折叠、不可删、分期。 |

### 15.1.3 不负责什么

| 不负责 | 归谁 |
|---|---|
| 卡片长什么样（视觉） | 前端各 type 的预制组件 |
| 卡片里的业务数据怎么算 | 各场景的后端 service（产卡时填 payload） |
| 任意 UI 的动态拼装（NocoBase 式全动态 schema） | 不做，见 §15.6 |

---

## 15.2 卡片信封

```json
{
  "id": "lineage:obj:IncomingDocument",
  "type": "lineage",
  "title": "知识溯源 · 来文",
  "status": "done",
  "summary": "对象来文的来源链路与字段级 provenance。",
  "payload": { "asset": { "...type 专属数据..." } },
  "actions": [
    { "id": "open_business_map", "label": "跳转业务版图", "kind": "link",
      "target": { "route": "/cognitive/business-map" } }
  ],
  "meta": { "source": "认知世界 / 知识溯源", "collapsible": true, "deletable": false, "phase": 1 }
}
```

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | string | 卡片唯一标识，同一对话流内不重复 |
| `type` | enum | 渲染词典 key，见 §15.3 |
| `title` | string | 卡片标题 |
| `status` | enum | pending/done/confirmed/rejected/error/phase2，操作后翻转 |
| `summary` | string | 一句话摘要（可选） |
| `payload` | object | type 专属数据，**扁平**，组件自读，形状见 §15.4 |
| `actions` | array | 操作按钮，见 §15.5 |
| `meta` | object | 通用规范，见 §15.5 末 |

---

## 15.3 CardType 词典

`type` 是前后端共享的枚举。新增 = 后端加枚举 + 前端注册组件，渲染器不动。

| type | 场景 | 用途 | 状态 |
|---|---|---|---|
| `error` | 通用 | API 失败/超时/权限不足 | 已实现 |
| `empty` | 通用 | 查询无结果 | 已实现 |
| `next_step` | 通用 | 关键节点后推荐 2-3 个下一步 | 已实现 |
| `data_access` | S1 | 选/扫数据源 | 已实现 |
| `scan_result` | S1 | 扫描结果摘要 | 已实现 |
| `context_model_pack` | S1 | 已加载模型包上下文 | 规划 |
| `context_asset` | S1 | 已加载本体资产上下文 | 规划 |
| `diagnosis` | S1 | 缺口诊断结果 | 规划 |
| `change_proposal` | S1 | 变更提案（唯一写入口） | 已实现 |
| `dry_run` | S1 | 能力 dry-run 投影 | Phase 2 占位 |
| `release_check` | S1 | 发布前检查 | Phase 2 占位 |
| `lineage` | S4 | 知识溯源（挂 T-010 fact-asset） | 已实现 |
| `gap` | S4 | 缺口报告 | 规划 |
| `trace` | S4 | 推理追踪（挂 T-020 trace） | 已实现 |
| `stats` | S4 | 统计摘要 | 规划 |

> S2（指标设计）/ S3（应用配置）的卡片 type 待对应 spec 落定后追加；不提前泛化（PRD 红线 7）。

---

## 15.4 各 type 的 payload 形状

payload 扁平，每个 type 的字段在此固定，前端组件据此读取。已实现的 type：

**`lineage`** — payload.asset = T-010 FactAsset（id/type/name/summary/origin/fields[]…）
**`trace`** — payload.trace = T-020 ReasoningTraceView（id/name/facts[]/rules[]/conflict/routing…）
**`change_proposal`** — payload: `{ proposal_id, summary_rows[], diff[], validation_result }`
**`dry_run`** — payload: `{ trace, opinion, routing }`（投影成功）或 `{ rows[] }`（占位）
**`scan_result`** — payload: `{ metrics: [{label, value}] }`
**`next_step`** — 无 payload，推荐项在 actions[]
**`error`** — 无 payload，错误信息在 summary

> 规划中的 type（diagnosis/gap/stats/context_*）payload 形状在实现时补入本节，不预先臆造。

---

## 15.5 操作协议与通用规范

### CardAction

```json
{ "id": "confirm", "label": "确认写入", "kind": "primary",
  "target": { "method": "POST", "api": "/api/ai-workbench/proposals/{id}/confirm" } }
```

| 字段 | 说明 |
|---|---|
| `kind` | `primary`（绿色主操作，每卡至多一个）/ `default` / `warn` / `link`（路由跳转） |
| `target` | `{method, api}` 调后端，或 `{route}` 前端跳转，二选一 |
| `disabled` | 灰置（如 Phase 2 未启用） |

前端统一处理：点击 → 调 `target.api`（或跳 `target.route`）→ 按返回**翻转 status**（卡不消失，PRD §五）。前端无需为每种卡写交互。

### CardMeta

| 字段 | 约束 |
|---|---|
| `source` | 数据来自哪个系统（PRD §五要求标注来源） |
| `collapsible` | 可折叠，默认 true |
| `deletable` | **恒 false**（PRD 红线 4：卡片操作历史不可删） |
| `phase` | 1/2，标占位卡 |

---

## 15.6 性能约束（关键设计决策）

本协议**借鉴 NocoBase 的思路，但明确拒绝其实现重量**。前端实现必须遵守：

| 做 | 不做（NocoBase 的性能债来源） |
|---|---|
| `type` 一层映射预制 Vue 组件（`<component :is="registry[card.type]">`） | ❌ 任意深度 schema 递归解释（NocoBase RecursionField） |
| payload 扁平，组件自读字段 | ❌ Formily 响应式 schema 树 |
| 卡片是 plain JSON，必要时 `shallowRef` | ❌ 深层响应式包裹每个节点 |
| 未知 type → 兜底 error 组件 | ❌ context provider 层层嵌套 |

理由：认知中心是单用户工具台，一屏卡片量级为几张到几十张，Vue 3 一层动态组件绰绰有余。NocoBase 慢不是因为 React/Vue，是因为其全动态递归 schema 解释器 + Formily 响应式树过度通用。我们只需「有限 type → 预制组件」的轻量映射，既得可扩展性，又无递归开销。卡片多时（不会发生在认知中心）可加虚拟滚动，但不引入递归 schema 机制。

> 真正的性能瓶颈在后端（OAG 查询、MySQL 往返、数据权限行过滤），不在前端卡片渲染。

---

## 15.7 实现映射

| 层 | 位置 | 语言 |
|---|---|---|
| 卡片信封 + 枚举 | `dintal-harvest/cognitive/card.go` | Go |
| 卡片构造器 | `dintal-harvest/cognitive/card_builders.go`、`ai_workbench.go` | Go |
| 卡片渲染器 + 组件注册表 | `dintal-app/apps/web-pc/src/features/cognitive/cards/` | Vue 3 |

前端渲染器范式（给 web-pc 的实现建议，非本仓代码）：

```ts
// registry.ts — 对应 NocoBase 的 components={{...}}，但只是一张静态表
export const cardRegistry = { lineage: LineageCard, trace: TraceCard, change_proposal: ChangeProposalCard, /* ... */ }
```
```vue
<!-- CardRenderer.vue — 对应 NocoBase SchemaComponent，但一层不递归 -->
<component :is="cardRegistry[card.type] || cardRegistry.error" :card="card" @action="onAction" />
```

---

## 15.8 红线

1. 不引入 NocoBase 代码（PRD 红线 6）；只借「type 作 key + 注册表 + 后端下发」思路。
2. 不做 NocoBase 式全动态递归 schema 解释（§15.6）。
3. `meta.deletable` 恒 false（PRD 红线 4）。
4. 写操作必须经 `change_proposal` 卡 + confirm（PRD 红线 1）；卡片协议本身不开新写入口。
5. 不提前为 S2/S3 臆造 type 和 payload，做到再加（PRD 红线 7）。

