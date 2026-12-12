# T-016 指标卡片 · Metric Card

> Status: draft
> Owner: PLM → Web + Backend
> Contract: [15-卡片协议] card type `metric`
> Route: 嵌入 AI 熔炉坊对话流，不作为独立页面

---

## 1. Goal

在 AI 熔炉坊对话流中，用 `metric` 卡片承载单条口径发现的结论。一张卡片回答问数的五个本原问题：是什么数、怎么算、属于谁、能信吗、能下钻吗。

## 2. Scope In

- `metric` 卡片 type 的 payload 形状、渲染组件、交互
- AI 口径发现结果（metric_discovery）→ 确认后转 `change_proposal` 的完整链路
- 四层指标谱系在卡片中的扁平表达
- 维度下钻入口（不展开完整维度分析页）

## 3. Scope Out

- 不做独立指标管理页
- 不做维度分析/交叉下钻交互
- 不做指标对比卡（2 个以上 metric 的横比属于后续）
- 不做推断层预测值展示（Phase 2）
- 不替代术语图浏览

## 4. Card Envelope

```json
{
  "id": "metric:overdue_task_count",
  "type": "metric",
  "title": "逾期任务数",
  "status": "pending",
  "summary": "聚合指标 · over Task · scope=type",
  "payload": {
    "name": "逾期任务数",
    "layer": "aggregation",
    "calculation": "COUNT(Task WHERE is_overdue = true)",
    "host_entity": "Task",
    "scope": "type",
    "confidence": 0.89,
    "source": {
      "table": "sales.csv",
      "columns": ["deadline", "completed_at"],
      "rows": "L12-18"
    },
    "dimensions": [
      { "name": "责任单位", "path": "Task → responsible_unit → Unit", "kind": "relation" },
      { "name": "时间", "path": "Task.deadline", "kind": "property" },
      { "name": "状态", "path": "Task.status", "kind": "property" }
    ],
    "evidence": [
      { "label": "口径来源", "ref": "sales.csv#L12-18", "highlight": "deadline < NOW() AND completed_at IS NULL" }
    ]
  },
  "actions": [
    { "id": "confirm", "label": "确认写入本体", "kind": "primary",
      "target": { "method": "POST", "api": "/api/ai-workbench/metrics/{id}/confirm" } },
    { "id": "edit", "label": "修正口径", "kind": "default",
      "target": { "method": "POST", "api": "/api/ai-workbench/metrics/{id}/edit" } },
    { "id": "dismiss", "label": "排除", "kind": "warn",
      "target": { "method": "POST", "api": "/api/ai-workbench/metrics/{id}/dismiss" } }
  ],
  "meta": { "source": "AI 口径发现", "collapsible": true, "deletable": false, "phase": 1 }
}
```

## 5. Payload 字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `name` | string | 指标名称（中文） |
| `layer` | enum | 原子 / 聚合 / 对比 / 推断，对应四层谱系 §3 |
| `calculation` | string | 口径表达式，自然语言或伪 SQL |
| `host_entity` | string | 主实体 type 名 |
| `scope` | enum | instance / type |
| `confidence` | float | AI 口径推断置信度 0.0-1.0 |
| `source` | object | 口径来源：table / columns / rows |
| `dimensions[]` | array | 可选下钻维度 |
| `evidence[]` | array | 证据锚点，可展开 |

## 6. ASCII UX

```text
┌─ metric 卡 ──────────────────────────────────────────────────┐
│                                                                │
│  口径 · 逾期任务数                        置信 0.89  [聚合]    │
│                                                                │
│  计算  COUNT(Task WHERE is_overdue = true)                     │
│        over Task · scope=type                                  │
│                                                                │
│  主实体  Task                                                  │
│  来源    sales.csv · L12-18                                    │
│         columns: deadline, completed_at                        │
│                                                                │
│  维度下钻                                                      │
│  [ 责任单位 ▾ ]  [ 时间 ▾ ]  [ 状态 ▾ ]                       │
│                                                                │
│  ─────────────────────────────────────────────                 │
│  [ 确认写入本体 ]  [ 修正口径 ]  [ 排除 ]                      │
└────────────────────────────────────────────────────────────────┘
```

## 7. State Matrix

| 状态 | 卡片表现 | 触发条件 |
|---|---|---|
| pending | 默认态，三个操作按钮可用 | AI 产出新口径候选 |
| confirmed | status=confirmed，卡片灰底，按钮全部 disabled + 文案变为"已写入本体" | 用户确认写入 |
| dismissed | status=dismissed，卡片缩起只显示标题 + "已排除" | 用户点击排除 |
| editing | 卡片展开内联编辑区，payload 字段可改 | 用户点击修正口径 |
| error | status=error，summary 显示错误信息 | API 失败 |

## 8. 与卡片协议的交互规则

- 确认写入：`metric` 卡 → 调用 confirm API → 后端生成 `change_proposal` 卡 → 写入本体 Property（scope=type, derived, logic_ref=...）
- 修正口径：用户编辑 `calculation`/`host_entity`/`layer` → 提交 → 生成新的 `metric` 卡（旧卡 dismissed）
- 排除：dismissed 状态，卡片折叠但不消失（`deletable=false`）
- 置信度 < 0.7 时，`confirm` 按钮加 warn 样式，提示"低置信度，建议人工复核"

## 9. Data Binding

| UI 元素 | 字段 | 来源 | Phase |
|---|---|---|---|
| 指标名称 | `payload.name` | AI 口径发现结果 | 1 |
| 层级 badge | `payload.layer` | 同上 | 1 |
| 计算表达式 | `payload.calculation` | 同上 | 1 |
| 主实体 | `payload.host_entity` | 同上 | 1 |
| 置信度 | `payload.confidence` | 同上 | 1 |
| 来源表/列 | `payload.source` | 同上 | 1 |
| 维度列表 | `payload.dimensions[]` | 同上 | 1 |
| 证据锚点 | `payload.evidence[]` | 同上 | 1 |
| 确认操作 | `actions[confirm]` | POST /api/ai-workbench/metrics/{id}/confirm | 1 |
| 修正操作 | `actions[edit]` | POST /api/ai-workbench/metrics/{id}/edit | 1 |
| 排除操作 | `actions[dismiss]` | POST /api/ai-workbench/metrics/{id}/dismiss | 1 |

## 10. 架构约束（来自 brief）

- 指标挂主实体，scope=type 的 derived Property [01-本体契约]
- 维度不进 LogicDef，查询层动态传 [13-术语指标谱系]
- 卡片 meta.deletable 恒 false [15-卡片协议]
- 写操作经 change_proposal 卡 + confirm [15-卡片协议]

## 11. Web Tasks

- 在卡片注册表 `cardRegistry` 中注册 `metric` → `MetricCard.vue`
- 实现 MetricCard 组件，渲染 payload 各字段
- 四层 badge 配色：原子=green / 聚合=blue / 对比=gold / 推断=purple
- 维度 chips 点击展开维度路径，暂不做下钻交互
- 置信度 < 0.7 时 confirm 按钮变 warn
- 实现 confirmed/dismissed/editing/error 四个状态翻转
- mock 数据渲染验证

## 12. Backend Tasks

- 确认 AI 口径发现接口的返回结构包含 metric payload 所需字段
- 实现 POST `/api/ai-workbench/metrics/{id}/confirm` —— 生成 change_proposal
- 实现 POST `/api/ai-workbench/metrics/{id}/edit` —— 更新口径后返回新 metric 卡
- 实现 POST `/api/ai-workbench/metrics/{id}/dismiss` —— 返回 status=dismissed
- 确认 ontology 写 API 可接收 scope=type + derived 属性

## 13. Acceptance

### 场景 1：AI 产出指标口径

**Given** 用户在 AI 熔炉坊拖入 sales.csv + 指标说明.docx
**When** AI 完成口径分析
**Then** 对话流中出现 `metric` 卡，展示口径名称/计算/主实体/来源/维度
**And** 卡片 status=pending

### 场景 2：确认写入本体

**Given** metric 卡 status=pending 且 confidence ≥ 0.7
**When** 用户点击"确认写入本体"
**Then** 卡片变为 confirmed，按钮 disabled
**And** 对话流中出现 change_proposal 卡

### 场景 3：低置信度提示

**Given** metric 卡 status=pending 且 confidence = 0.58
**When** 卡片渲染
**Then** "确认写入本体"按钮为 warn 样式
**And** summary 提示"置信度偏低，建议人工复核"

### 场景 4：修正口径

**Given** metric 卡 status=pending
**When** 用户点击"修正口径"
**Then** 卡片展开内联编辑区，可修改 calculation/host_entity
**And** 提交后旧卡 dismissed，新 metric 卡出现

### 场景 5：排除口径

**Given** metric 卡 status=pending
**When** 用户点击"排除"
**Then** 卡片折叠为 status=dismissed，仅显示标题 + "已排除"
**And** 卡片不消失（deletable=false）
