# T-014 AI 熔炉坊

> Status: draft
> Owner: PLM → Web + Backend
> Route: `/explore/ai-workbench`
> HTML: `ai-workbench.html`

---

## Goal

AI 熔炉坊是 FDE 生产行业认知资产的作业流界面，用对话承载目标和决策，用能力卡片承载平台能力调用、结果、提案、验证和跳转原模块。

## Scope In

- 对话式作业流
- 工作任务列表
- 当前上下文
- 工具授权状态
- 能力卡片流
- 数据接入卡可跳转「数据供给」
- ChangeProposal 提案卡
- dry-run / 发布检查 Phase 2 卡

## Scope Out

- 不替代数据供给完整管理页
- 不替代业务版图编辑页
- 不替代推理中心执行记录页
- 不做自由卡片编辑器
- 不做模型参数配置后台

## ASCII UX

```text
AI 熔炉坊                                      当前行业包：福田拟办 v0.1

┌─ 工作任务 ───────────┐ ┌─ 对话式作业流 ─────────────────────┐ ┌─ 当前上下文 / 提案 / 证据 ─┐
│ ● 数据接入             │ │ FDE: 用职责清单补齐拟办模型            │ │ 行业包 / 已加载上下文          │
│ ○ 建模提案             │ │ AI: 先选择或扫描 raw 数据源            │ │ 工具授权                     │
│ ○ 逻辑补齐             │ │                                      │ │ 待确认 ChangeProposal         │
│ ○ 能力试跑             │ │ ┌─ 数据接入卡 ──────────────────┐   │ │ 验证与证据                    │
│ ○ 发布检查             │ │ │ [从数据供给选择] [扫描新文件]    │   │ │                             │
└───────────────────────┘ │ │ [打开数据供给]                    │   │ └─────────────────────────────┘
                          │ └──────────────────────────────────┘   │
                          │ ┌─ 扫描结果卡 ──────────────────┐      │
                          │ │ 39 单位 / 187 科室 / 312 人员   │      │
                          │ │ [查看 Schema] [生成建模提案]     │      │
                          │ └──────────────────────────────────┘      │
                          │ ┌─ ChangeProposal 卡 ─────────────┐       │
                          │ │ YAML diff / validation passed     │       │
                          │ │ [打开 Diff] [确认写入] [让 AI 修改]│       │
                          │ └──────────────────────────────────┘      │
                          └──────────────────────────────────────────┘
```

## Data Binding

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 工作任务 | workbench.tasks[] | GET /api/ai-workbench/sessions/:id | 1 |
| 当前行业包 | model_pack_id / version | 同上 | 1 |
| 当前上下文 | context.loaded[] | 同上 | 1 |
| 工具授权 | tool_scope[] | 同上 | 1 |
| 能力卡片 | cards[] | GET /api/ai-workbench/sessions/:id/cards | 1 |
| 数据接入卡 | cards[type=data_access] | 同上 | 1 |
| 扫描结果卡 | cards[type=scan_result] | 同上 | 1 |
| 提案卡 | cards[type=change_proposal] | 同上 | 1 |
| dry-run 卡 | cards[type=dry_run] | CapabilityRuntime dry-run | 2 |
| 发布检查卡 | cards[type=publish_check] | ModelPack release check | 2 |

## UI Copy Translation

| 系统字段 | UI 文案 |
|---|---|
| AI Workbench | AI 熔炉坊 |
| CapabilityCard | 能力卡片 |
| DataSource | 数据源 |
| ChangeProposal | 变更提案 |
| validation_result | 校验结果 |
| evidence | 证据 |
| dry-run | 模拟验证 |
| publish check | 发布检查 |

## State Matrix

| 状态 | 触发 | UI |
|---|---|---|
| EmptySession | 新建任务 | 显示最小上下文和数据接入卡 |
| DataSelected | 从数据供给选择数据源 | 当前上下文增加数据源摘要 |
| ScanCompleted | 扫描完成 | 对话流追加扫描结果卡 |
| ProposalGenerated | 生成提案 | 右侧待确认队列和提案卡同步展示 |
| ProposalConfirmed | FDE 确认写入 | 提案队列清空，追加验证建议 |
| Phase2DryRun | 点击模拟验证 | 展示 Phase 2 dry-run 卡，不作为 Phase 1 必需链路 |

## Capability Cards

- 卡片模板由平台内置，FDE 不自由编辑卡片布局。
- 卡片实例由后端能力或 AI 熔炉坊作业状态生成。
- 卡片按钮由 card actions contract 决定。
- 深度数据源管理跳转「数据供给」。
- 深度认知资产查看跳转「业务版图」。
- dry-run 和发布检查真实执行能力为 Phase 2。

## Red Lines

1. AI 熔炉坊不复制完整数据供给，只在当前任务中消费数据供给能力。
2. 所有写操作必须先生成 ChangeProposal，不能由 AI 直接写入主线。
3. 能力卡片不是自由编辑器；用户只编辑输入、提案 diff 或确认/拒绝。
4. Phase 2 能力必须标注，不得作为 Phase 1 必需 UI。
5. 不把AI 展览坊合并进 AI 熔炉坊；AI 展览坊面向客户表达业务问题、上传材料、确认理解和查看交付进度，AI 熔炉坊只承接 FDE 专业加工。
6. Web 不能把 HTML 原型照抄成静态页面；工作任务切换、能力卡按钮、右侧上下文、提案队列必须真实联动。
7. 卡片按钮不能只弹 toast；Phase 1 可用动作必须改变作业流状态、追加卡片或更新右侧面板。

## Web Tasks

- 新增 AI 熔炉坊页面三栏布局。
- 中间对话流支持普通消息和能力卡片混排。
- 实现 data_access / scan_result / change_proposal / dry_run / publish_check 五类卡片模板。
- 点击工作任务时，必须切换当前阶段并追加对应作业流卡片。
- 数据接入卡提供「从数据供给选择」「扫描新文件」「打开数据供给」动作。
- 「从数据供给选择」必须打开数据源选择面板，选中后更新当前上下文和右侧证据。
- 「扫描新文件」必须追加扫描结果卡，并更新 Schema / evidence 摘要。
- 扫描结果卡必须能生成 ChangeProposal，并同步右侧待确认提案队列。
- 提案卡展示 diff、validation 和确认 / 拒绝 / 修改动作。
- 确认 / 拒绝 / 修改提案必须改变提案状态、队列数量和作业流。
- dry-run 卡必须能运行 mock 结果，并支持标记正确 / 标记问题。
- 发布检查卡必须读取当前未确认提案数量，并根据状态展示阻塞。
- 右侧展示当前上下文、工具授权、待确认提案、验证与证据。

## Backend Tasks
> 所有列表接口遵循分页规范：`architecture/30-interface/pagination.md`
> 请求参数：`?page=1&page_size=20&sort_by=...&sort_order=desc`
> 响应结构：`{ data: [...], pagination: { page, page_size, total, total_pages, has_next, has_prev } }`


```http
GET /api/ai-workbench/sessions/{id}
→ { session_id, model_pack, tasks, context, tool_scope, pending_proposals }
```

```http
GET /api/ai-workbench/sessions/{id}/cards?page=1&page_size=20&sort_by=created_at&sort_order=asc
→ { data: [{ id, type, title, status, source_module, summary, payload, actions }], pagination: { page, page_size, total, total_pages, has_next, has_prev } }
```

```http
POST /api/ai-workbench/proposals/{id}/confirm
→ { status, change_record, validation_result }
```

## Acceptance

| # | 验收条件 | 验证 |
|---|---|---|
| A1 | AI 熔炉坊显示工作任务、对话式作业流、右侧上下文三栏 | 视觉 |
| A2 | 对话流内能力调用以卡片展示，不只返回文本 | 交互 |
| A3 | 点击左侧工作任务会切换当前阶段，并在作业流中追加对应卡片 | 交互 |
| A4 | 数据接入卡可以打开数据源选择面板，选择后更新上下文 | 交互 |
| A5 | 数据接入卡可以跳转数据供给模块 | 路由 |
| A6 | 扫描结果卡展示 schema / 发现摘要，并可生成建模提案 | 交互 |
| A7 | ChangeProposal 卡展示 diff、校验状态和确认 / 拒绝 / 修改动作 | 数据/交互 |
| A8 | 确认提案后，右侧待确认数量减少，并追加下一步作业卡 | 交互 |
| A9 | 拒绝或修改提案后，提案状态和作业流必须变化 | 交互 |
| A10 | dry-run 卡运行后展示命中能力、输出结果和证据摘要 | 交互 |
| A11 | 发布检查卡读取当前提案队列，未确认时显示阻塞 | 交互 |
| A12 | 确认写入前不发生主线写操作 | 红线 |
| A13 | dry-run 和发布检查标为 Phase 2 | 红线 |
| A14 | 如果页面只是静态复刻 HTML，未实现状态联动，则验收失败 | 红线 |
