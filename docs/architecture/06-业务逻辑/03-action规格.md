# T-005D 业务版图 · 行动

> Status: draft
> Owner: PLM → Web + Backend
> Route: `/cognitive/business-map#actions`
> Mock: `business-map-action.html`

---

## Goal

行动子页展示哪些业务动作会改变对象状态、由哪些业务能力提出建议、需要谁确认以及写回影响，帮助 FDE 管理业务世界的确认型行动出口。

## Scope In

- 两字左栏命名中对应「行动」子页
- 行动搜索
- 按对象筛选
- 按确认模式筛选
- 按出口状态筛选
- 行动总览指标
- 行动索引表
- 展示改变对象、状态影响、建议来源、确认模式、出口状态
- 已连接能力包含任务风险评估、反馈质量审核、滞后单位识别。

## Scope Out

- 自动执行控制台
- 跨系统写回编排器
- 行动执行日志
- 行动参数编辑器
- 术语解释维护

## ASCII UX

```text
业务版图 / 行动

行动是改变业务世界要做的事。业务能力只能提出行动建议；真正改变对象状态前，必须看到依据、确认人和写回影响。

[已定义行动 3] [需确认行动 3] [连接业务能力 3] [未接出口 1]

[搜索行动、对象或业务能力...] [对象: 全部 ▾] [确认模式: 全部 ▾] [状态: 全部 ▾]

行动                改变对象        状态影响              建议来源        确认模式    出口状态
发送催办通知        任务 Task        执行中 → 已催办       任务风险评估    需人确认    可建议
标记任务逾期        任务 Task        执行中 → 已逾期       任务超期风险    需人确认    可建议
退回反馈补充材料    反馈 Feedback    已提交 → 已退回       反馈质量审核    需人确认    需补出口参数
自动同步库存数据    库存 Item        待同步 → 已同步       Phase 2 未供    Phase 2     未接出口
```

## Data Binding

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 已定义行动 | summary.total | GET /api/cognitive/actions | 1 |
| 需确认行动 | summary.propose_only_count | 同上 | 1 |
| 连接业务能力 | summary.connected_capabilities | 同上 | 1 |
| 未接出口 | summary.gap_count | 同上 | 1 |
| 行动名 | items[].name | 同上 | 1 |
| 改变对象 | items[].target.label / entity_type | 同上 | 1 |
| 状态影响 | items[].state_effect.from/to | 同上 | 1 |
| 建议来源 | items[].capability_refs[] 或 logic_ref | 同上 | 1 |
| 确认模式 | items[].governance.mode | 同上 | 1 |
| 出口状态 | items[].binding_status | 同上 | 1 |
| 定义行动按钮 | action.create_entry | 前端路由占位 | 2 |

## UI Copy Translation

| 系统字段 | UI 文案 |
|---|---|
| Action | 行动 |
| EntityType | 对象 |
| target_entity | 改变对象 |
| state_effect | 状态影响 |
| confirm_action | 行动出口 |
| propose_only | 需人确认 |
| capability_refs | 建议来源 |
| ready | 可建议 |
| missing_params | 需补出口参数 |
| missing_binding | 未接出口 |

## State Matrix

| 状态 | 触发 | UI |
|---|---|---|
| Loading | 进入行动子页 | 指标与表格 skeleton |
| Ready | API 成功 | 展示总览指标和行动索引表 |
| Filtered | 搜索/筛选 | 表格行过滤，指标保持全局口径 |
| Empty | 无匹配 | 展示空态「没有匹配行动」 |
| Error | API 失败 | 展示错误提示，可重试 |
| Phase2Create | 点击「定义行动」 | Phase 2 占位，不进入 Phase 1 必需链路 |

## Red Lines

1. Phase 1 不自动写回；行动页不得出现自动执行控制台。
2. 行动不是「处置」，产品文案统一使用「行动」。
3. 行动必须表达会改变哪个对象的什么状态。
4. 建议来源使用「业务能力」或「逻辑」，不再使用旧技术绑定语言作为产品文案。
5. 未接出口、需补参数必须明确显示，不能隐藏为已绑定。
6. Phase 2 自动执行、跨系统写回必须标注未供，不作为 Phase 1 必需 UI。

## Web Tasks

- 刷新 `business-map-action.html` 子 mock。
- 确保左栏使用「对象」作为产品文案。
- 渲染行动总览指标、筛选行和索引表。
- 用「改变对象」「状态影响」「建议来源」「确认模式」「出口状态」替代旧绑定表。
- 为 Phase 2 定义入口和未供能力加 `data-phase="2"` 标注。

## Backend Tasks
> 所有列表接口遵循分页规范：`architecture/30-interface/pagination.md`
> 请求参数：`?page=1&page_size=20&sort_by=...&sort_order=desc`
> 响应结构：`{ data: [...], pagination: { page, page_size, total, total_pages, has_next, has_prev } }`


```http
GET /api/cognitive/actions
→ {
  summary: { total, propose_only_count, connected_capabilities, gap_count },
  items: [{
    id,
    name,
    target: { label, entity_type },
    state_effect: { from, to },
    capability_refs: [{ id, label, phase }],
    logic_ref,
    governance: { mode: "propose_only" },
    binding_status
  }]
}
```

## Acceptance

| # | 验收条件 | 验证 |
|---|---|---|
| A1 | 左栏「行动」高亮，业务版图局部导航显示「对象」 | 视觉 |
| A2 | 页面说明行动是改变业务世界的确认型出口 | 文案 |
| A3 | 表格展示行动/改变对象/状态影响/建议来源/确认模式/出口状态 | 数据 |
| A4 | Phase 1 全部行动为需人确认，不出现自动写回 | 红线 |
| A5 | 未接出口和需补参数明确可见 | 视觉 |
