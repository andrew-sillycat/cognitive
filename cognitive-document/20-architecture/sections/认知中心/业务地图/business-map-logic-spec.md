# T-005C 业务版图 · 逻辑

> Status: draft
> Owner: PLM → Web + Backend
> Route: `/cognitive/business-map#logic`
> Mock: `business-map-logic.html`

---

## Goal

逻辑子页展示对象发生状态变化前必须遵守的业务经验、规约和底线，帮助 FDE 管理哪些变化边界已经可被业务能力复用，哪些仍缺证据或行动出口。

## Scope In

- 大标题旁展示业务版图只读统计，不再单独占一行或承担跳转
- 逻辑搜索
- 按业务能力 / 业务场景 / 治理状态 / 来源分组
- 按状态、强度、来源筛选
- 高密度逻辑列表
- 右侧固定逻辑预览
- 预览展示 Intent、适用范围、对象绑定状态、Reads / Writes、证据要求
- 预览内支持试跑输入、提示信息和运行结果
- 未绑定对象、未归属能力的逻辑必须可见

## Scope Out

- 逻辑详情编辑器
- 规则表达式编辑器
- 业务能力编排器
- 行动执行或确认
- 术语解释维护

## ASCII UX

```text
业务版图 / 逻辑  对象 10  关系 10  逻辑 6  行动 3  术语 18  业务能力 3      [+ 沉淀逻辑]

[搜索逻辑、能力、场景、来源...] [分组: 按业务能力 ▾] [状态: 全部 ▾] [强度: 全部 ▾] [来源: 全部 ▾]

┌──────────────────────────────────────────────────────────────┬──────────────────────────────────────────────┐
│ 逻辑列表                                                       │ 逻辑预览                                      │
├──────────────────────────────────────────────────────────────┼──────────────────────────────────────────────┤
│ 拟办意见生成 · 2 条逻辑                                        │ 明确反馈日期生成时限                          │
│ ● 明确反馈日期生成时限        计算   强约束    可运行  专家经验 │ 状态: 可运行  强度: 强约束  来源: 专家经验     │
│   来文出现明确日历日期时生成办理时限                          │ 归属能力: 拟办意见生成                        │
│ ● 普发阅知不拆任务            约束   强约束    已固化  专家经验 │ 业务场景: 来文拟办                            │
│                                                              │ 对象绑定: 来文                                │
│ 责任匹配 · 1 条逻辑                                            │                                              │
│ ● 主办单位职责匹配            推理   默认遵守  需复核  样例试跑 │ Intent                                       │
│                                                              │ 来文明确要求按日历日期反馈时，生成办理时限；  │
│ 未归属能力 · 1 条逻辑                                          │ 仅出现“收到后 X 日内”但无明确日期时不生成。   │
│ ● 姓名显示格式                格式   默认遵守  待验证  人工声明 │                                              │
│   还没有对象绑定，不影响先沉淀和试跑                          │ Reads / Writes                               │
│                                                              │ IncomingDocument.content → RoutingDecision   │
│                                                              │                                              │
│                                                              │ 试跑逻辑                                     │
│                                                              │ [输入样本 textarea]                           │
│                                                              │ 提示: 输入来文正文片段，最好包含动作词和日期。│
│                                                              │ [运行] [编辑] [绑定能力/对象]                 │
└──────────────────────────────────────────────────────────────┴──────────────────────────────────────────────┘
```

## Data Binding

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 逻辑总数 | summary.total | GET /api/cognitive/logic | 1 |
| 搜索 | query | 前端状态 | 1 |
| 分组方式 | group_by: ability/scenario/status/source/none | 前端状态 | 1 |
| 逻辑名 | items[].name | GET /api/cognitive/logic | 1 |
| 逻辑类型 | items[].logic_type | 同上 | 1 |
| 归属能力 | items[].ability_ref.label / unassigned | 同上 | 1 |
| 业务场景 | items[].scenario | 同上 | 1 |
| 对象绑定 | items[].applies_to[] / empty | 同上 | 1 |
| 状态 | items[].status | 同上 | 1 |
| 强度 | items[].strength | 同上 | 1 |
| 来源 | items[].supply.kind | 同上 | 1 |
| Intent | items[].intent | 同上 | 1 |
| Reads | items[].reads[] | 同上 | 1 |
| Writes | items[].writes[] | 同上 | 1 |
| 证据要求 | items[].evidence_requirements[] | 同上 | 1 |
| 试跑输入 | preview.test_input | 前端状态 | 1 |
| 试跑结果 | preview.test_result | POST /api/cognitive/logic/{id}/dry-run | 2 |
| 绑定能力/对象 | logic.bind_entry | 前端路由占位 | 2 |

## UI Copy Translation

| 系统字段 | UI 文案 |
|---|---|
| Logic | 逻辑 |
| ability_ref | 归属能力 |
| scenario | 业务场景 |
| applies_to | 对象绑定 |
| unassigned | 未归属能力 |
| logic_type | 逻辑类型 |
| reads | 读取 Reads |
| writes | 写入 Writes |
| evidence_requirements | 证据要求 |
| ready | 可运行 |
| solid | 已固化 |
| review | 需复核 |
| draft | 待验证 |

## State Matrix

| 状态 | 触发 | UI |
|---|---|---|
| Loading | 进入逻辑子页 | 列表和预览 skeleton |
| Ready | API 成功 | 展示分组列表，默认选中第一条逻辑并打开预览 |
| Filtered | 搜索/筛选 | 列表行过滤，右侧预览保持当前选中；若选中项消失则选第一条 |
| Empty | 无匹配 | 列表展示空态「没有匹配逻辑」，右侧提示选择逻辑 |
| Preview | 点击列表行 | 右侧刷新 Intent / 范围 / Reads / Writes / 证据 / 试跑 |
| DryRun | 点击运行 | 展示试跑结果和证据定位；Phase 2 接真实接口 |
| Error | API 失败 | 展示错误提示，可重试 |
| Phase2Bind | 点击「绑定能力/对象」 | Phase 2 占位，不进入 Phase 1 必需链路 |

## Red Lines

1. 逻辑不是单次「判断」，不得把 Logic 文案缩窄成判断规则。
2. 逻辑不强制绑定对象；无对象映射的逻辑必须能在「未归属能力」或场景分组中被找到。
3. 默认入口不得使用对象目录作为主轴；能力 / 场景 / 状态 / 来源才是分组主轴。
4. 逻辑页不直接执行行动；试跑只验证逻辑命中和证据，不写回业务结果。
5. 业务用户不需要理解 reasoning / deterministic / hybrid；技术字段只能在高级区展示。
6. Phase 2 未供能力必须标注 `data-phase="2"` 或等价状态，不作为 Phase 1 必需 UI。

## Web Tasks

- 刷新 `business-map-logic.html` 为两栏工作台：左侧高密度列表，右侧固定预览。
- 移除业务版图左侧小栏，改为顶部横向子导航。
- 列表支持搜索、分组、状态筛选、强度筛选、来源筛选。
- 分组行嵌入列表，默认按业务能力分组，并支持「未归属能力」。
- 点击列表行后刷新右侧预览。
- 右侧预览展示 Intent、适用范围、对象绑定、Reads / Writes、证据要求和试跑输入。
- 试跑结果可用前端 mock，真实 dry-run 接口标为 Phase 2。
- 为 Phase 2 的绑定能力/对象和生成结晶条件加 `data-phase="2"` 标注。

## Backend Tasks
> 所有列表接口遵循分页规范：`architecture/30-interface/pagination.md`
> 请求参数：`?page=1&page_size=20&sort_by=...&sort_order=desc`
> 响应结构：`{ data: [...], pagination: { page, page_size, total, total_pages, has_next, has_prev } }`


```http
GET /api/cognitive/logic
→ {
  summary: { total, runnable_count, review_count, unassigned_count },
  items: [{
    id,
    name,
    intent,
    logic_type,
    ability_ref: { id, label } | null,
    scenario,
    applies_to: [{ id, label, kind }],
    status,
    strength,
    supply: { kind, label },
    scope,
    reads: [string],
    writes: [string],
    evidence_requirements: [string],
    priority,
    on_conflict,
    sample_input,
    hint
  }]
}

POST /api/cognitive/logic/{id}/dry-run   # Phase 2
→ { matched, result, evidence_refs, review_flags }
```

## Acceptance

| # | 验收条件 | 验证 |
|---|---|---|
| A1 | 大标题旁展示业务版图统计，统计项只读，不出现独立横向跳转行 | 视觉 |
| A2 | 页面说明逻辑可按能力/场景沉淀，不强制绑定对象 | 文案 |
| A3 | 列表展示逻辑名、类型、强度、状态、来源，并支持嵌入分组行 | 数据 |
| A4 | 点击列表行后，右侧预览展示 Intent、适用范围、对象绑定、Reads / Writes 和证据要求 | 交互 |
| A5 | 未绑定对象或未归属能力的逻辑可见，不被隐藏 | 数据 |
| A6 | 试跑区提供输入框、提示信息和运行结果，不直接写回业务结果 | 红线 |
