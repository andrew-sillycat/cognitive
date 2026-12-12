# T-008 — 实例图谱 · 对象详情与认知档案

> Status: draft
> Owner: PLM → Web + Backend
> Entry: `实例图谱` node selection
> Primary Mock: `cognitive-center/instance-graph.html`
> Standalone navigation: none

---

## Goal

实例对象不再作为一级「实例剖面」栏目出现；用户从实例图谱进入对象，先看右侧「主对象详情预览」，需要深挖时打开「完整对象认知档案」。

核心目标：把单个对象解释清楚，而不是提供实例数据编辑页。对象认知档案是从 ontology instance、relation instance、evidence、timeline、ontology definition 聚合出的 360° 只读视图。

---

## Scope In

- 实例图谱作为对象实例的唯一主入口。
- 点击图谱节点后，在右侧展示「主对象详情预览」。
- 主对象详情预览展示对象身份、核心属性、关键关系、治理提示、证据摘要和入口按钮。
- 从预览进入「完整对象认知档案」。
- 完整对象认知档案展示：概览、属性、关系、证据、推理、Timeline。
- 属性视图同时展示属性定义和实例值：字段语义、来源类型、证据、是否参与推理、生成逻辑。
- 关系视图区分已确认关系和候选关系。
- 证据视图展示 raw/source 引用、文件片段、行列、抽取批次和人工确认记录。
- 推理视图展示该对象参与了哪些 logic/action/decision。
- Timeline 展示导入、治理、候选采纳、关系确认、推理消费等事件。

## Scope Out

- 不提供一级「实例剖面」导航。
- 不提供全局实例列表。
- 不提供全局实例搜索。
- 不允许直接编辑 raw 数据。
- 不允许把对象实例当业务表单直接改值。
- 不在对象详情里修改 EntityType / RelationType / Logic / Action 的定义；定义修改回到业务版图/本体工作台。
- 不在 Phase 1 做无限图谱展开、时间点回放或批量治理。

---

## ASCII UX

### 1. 实例图谱主入口

```text
┌────────────────────────────────────────────────────────────────────────────┐
│ 实例图谱：福田 OA 拟办认知图谱                                              │
├───────────────┬──────────────────────────────────────┬─────────────────────┤
│ 左侧筛选       │ 中间图谱画布                         │ 主对象详情预览       │
│               │                                      │                     │
│ 对象类型       │   IncomingDocument                   │ 对象：来文 A          │
│ - 来文         │        │                             │ 类型：IncomingDocument│
│ - 部门         │        ├── 主办单位 → Department      │ 状态：已治理          │
│ - 人员         │        ├── 匹配职责 → Responsibility  │                     │
│ - 职责条目     │        └── 生成任务 → Task            │ 核心属性              │
│               │                                      │ - 标题                │
│ 关系类型       │   点击任意对象节点后，右侧打开预览      │ - 来文单位            │
│ - 主办         │                                      │ - 紧急程度            │
│ - 协办         │                                      │                     │
│ - 关联职责     │                                      │ 关键关系              │
│               │                                      │ - 主办单位            │
│               │                                      │ - 匹配职责 3 条       │
│               │                                      │                     │
│               │                                      │ [查看完整对象档案]    │
└───────────────┴──────────────────────────────────────┴─────────────────────┘
```

### 2. 主对象详情预览

```text
主对象详情预览
────────────────────────────────
对象：关于推进 xx 工作的来文
类型：IncomingDocument
治理状态：已确认
入图状态：已进入实例图谱

核心属性
- 标题：关于推进 xx 工作的来文
- 来文单位：区政府办公室
- 收文时间：2026-06-15
- 紧急程度：较急

关键关系
- 主办单位：发展改革局
- 协办单位：政务服务局、数据管理局
- 匹配职责：3 条
- 生成任务：2 个

治理提示
- 2 条候选关系待确认
- 1 个属性由规则推断
- 证据来源覆盖 5 个 raw/source 引用

[查看完整对象档案] [查看证据] [查看关联路径]
```

### 3. 完整对象认知档案

```text
对象认知档案：来文 A
────────────────────────────────
对象身份
- 对象类型：IncomingDocument
- 显示名称：关于推进 xx 工作的来文
- 身份字段：doc_no + title + issuer
- 治理状态：已确认 / 待确认 / 有冲突

Tabs:
[概览] [属性] [关系] [证据] [推理] [Timeline]
```

### 4. 属性 Tab：定义 + 实例值

```text
属性：紧急程度
────────────────────────────────
当前值：较急
属性定义：表示来文处理优先级
来源类型：sourced / derived / manual_confirmed
来源证据：来文正文第 3 段
是否参与推理：是
使用逻辑：deadline_calculation_logic
置信度：0.94

属性：拟办类型
────────────────────────────────
当前值：部门会签
属性定义：决定后续路由和动作模板
来源类型：derived
生成逻辑：routing_plan_logic
置信度：0.82
```

### 5. 关系 Tab

```text
已确认关系
- 来文 A ─主办单位→ 发展改革局
- 来文 A ─关联职责→ 产业规划职责条目 12
- 来文 A ─生成任务→ 任务 001

候选关系
- 来文 A ─协办单位→ 数据管理局
  依据：正文中出现「请数据管理局配合」
  状态：待确认
  操作：[确认候选] [驳回候选]
```

### 6. 证据 Tab

```text
来源文件
- 文件：福田职责清单.xlsx
- Sheet：部门职责
- 行：128
- 字段：职责描述
- 原始值：负责统筹推进产业规划相关工作

文档片段
- 文件：来文.pdf
- 段落：第 3 段
- 命中文本：请发展改革局牵头，数据管理局配合推进

人工确认
- 操作人：张三
- 操作：确认主办单位为发展改革局
- 时间：2026-06-15 18:20
```

### 7. 推理 Tab

```text
参与逻辑
- responsibility_match_logic
  输入：来文主题、职责条目、部门职责描述
  输出：匹配职责 3 条

- routing_plan_logic
  输入：主办单位、协办单位、紧急程度
  输出：拟办路由计划

生成动作
- 生成拟办意见
- 生成任务分解
- 发起协办流转
```

---

## Data Binding

| 区域 | 字段 | 合约来源 | 阶段 |
|------|------|----------|------|
| 图谱节点 | 对象实例节点 | `GET /api/cognitive/instance-graph` → `nodes[type=inst]` | Phase 1 |
| 图谱关系 | 对象关系边 | `GET /api/cognitive/instance-graph` → `edges[]` | Phase 1 |
| 主对象预览 | 对象身份、核心属性、关键关系、治理提示 | `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/preview` | Phase 1 |
| 完整档案-概览 | identity、状态、关键摘要 | `GET /api/cognitive/instances/{entity_type_key}/{instance_id}` | Phase 1 |
| 完整档案-属性 | 属性定义 + 实例值 + 证据摘要 | `instance.attributes[]` + ontology property definitions | Phase 1 |
| 完整档案-关系 | 已确认关系、候选关系 | `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/relations` | Phase 1 |
| 完整档案-证据 | source/file/row/chunk/rule refs | `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/evidence` | Phase 1 |
| 完整档案-推理 | logic/action/decision consumption | `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/reasoning` | Phase 1 |
| 完整档案-Timeline | import/governance/relation/reasoning events | `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/timeline` | Phase 1 |
| 候选确认 | 确认/驳回关系候选 | `POST /api/cognitive/instance-relations/candidates/{id}/decision` | Phase 1 |

---

## UI Copy Translation

| Contract Term | UI Copy |
|---------------|---------|
| instance graph | 实例图谱 |
| instance preview | 主对象详情预览 |
| instance profile | 对象认知档案 |
| entity_type_key | 对象类型 |
| instance_id | 对象实例 |
| identity_fields | 身份字段 |
| props | 实例属性 |
| relation_instance | 关系实例 |
| evidence_ref | 证据来源 |
| candidate_relation | 候选关系 |
| confirmed_relation | 已确认关系 |
| reasoning_trace | 推理参与 |

---

## State Matrix

| 状态 | 触发 | UI 表现 |
|------|------|---------|
| No Selection | 进入实例图谱但未选节点 | 右侧显示「点击图谱节点查看主对象详情预览」 |
| Node Selected | 点击对象实例节点 | 右侧展示主对象详情预览 |
| Non-instance Selected | 点击类型/属性/文件集节点 | 右侧展示对应节点摘要，不出现完整对象档案入口 |
| Preview Loading | 请求对象预览 | 右侧骨架屏 |
| Preview Loaded | 预览请求成功 | 身份、核心属性、关键关系、治理提示 |
| Profile Open | 点击「查看完整对象档案」 | 打开完整对象认知档案 |
| Profile Tab Switch | 切换档案 Tab | 渲染对应 Tab |
| Candidate Decision | 确认/驳回候选关系 | 更新候选状态，刷新图谱边状态 |
| Empty Evidence | 无证据 | 显示「暂无证据引用」 |
| Error | API 失败 | 错误提示 + 重试 |

---

## Red Lines

1. **没有一级实例剖面栏目** — 实例对象入口必须从实例图谱进入。
2. **剖面不是独立事实源** — 对象认知档案只聚合展示 ontology instance、relation instance、evidence、timeline 和 ontology definition。
3. **不直接改 raw 数据** — raw 只作为来源证据，不在对象档案中编辑。
4. **不直接改实例事实值** — 可治理的是候选采纳、关系确认、证据确认、规则/逻辑/本体描述；实例事实由 pipeline/治理流程重新生成。
5. **属性必须带定义语义** — 不允许只展示 key/value 表格。
6. **图谱仍是主入口** — 对象认知档案必须保留返回图谱上下文。
7. **关系候选需标注状态** — confirmed / candidate / rejected 不得混显。
8. **知识溯源仍是独立深链路页** — 对象档案只展示证据摘要和跳转，不替代完整知识溯源。

---

## Web Tasks

- 在实例图谱导航中移除一级「实例剖面」。
- 将未选中态文案改为「点击图谱节点查看主对象详情预览」。
- 点击对象实例节点后渲染右侧主对象详情预览。
- 主对象详情预览展示身份、核心属性、关键关系、治理提示、证据摘要。
- 将「进入实例剖面」按钮改为「查看完整对象档案」。
- 只在对象实例节点展示完整对象档案入口；类型/属性/文件集节点不展示该入口。
- 完整对象档案实现概览、属性、关系、证据、推理、Timeline Tab。
- 属性 Tab 同屏展示属性定义和实例值。
- 关系 Tab 区分已确认关系和候选关系。
- 候选关系确认/驳回后刷新右侧预览和图谱边状态。
- 保持实例图谱作为返回上下文，不新增独立一级页面入口。

---

## Backend Tasks

- `GET /api/cognitive/instance-graph` — 返回对象实例节点必须包含 `instance_id`、`entity_type_key`、`display_name`、`quality_state`。
- `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/preview` — 返回主对象详情预览。
- `GET /api/cognitive/instances/{entity_type_key}/{instance_id}` — 返回完整对象档案概览。
- `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/relations` — 返回已确认关系和候选关系。
- `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/evidence` — 返回证据摘要和知识溯源跳转锚点。
- `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/reasoning` — 返回该对象参与的 logic/action/decision。
- `GET /api/cognitive/instances/{entity_type_key}/{instance_id}/timeline` — 返回对象 timeline。
- `POST /api/cognitive/instance-relations/candidates/{candidate_id}/decision` — 确认或驳回候选关系。
- 后端不得提供直接修改 raw 数据或直接覆盖实例事实值的接口给该页面。

---

## Acceptance

| # | 验收条件 | 验证方式 |
|---|----------|----------|
| A1 | 主导航不出现一级「实例剖面」 | 视觉检查 |
| A2 | 实例图谱是对象实例入口 | 导航检查 |
| A3 | 未选中节点时右侧提示点击图谱节点查看主对象详情预览 | 视觉检查 |
| A4 | 点击对象实例节点后展示主对象详情预览 | 交互检查 |
| A5 | 主对象详情预览包含对象身份、核心属性、关键关系、治理提示 | 数据检查 |
| A6 | 只有对象实例节点展示「查看完整对象档案」入口 | 交互检查 |
| A7 | 完整对象档案包含概览、属性、关系、证据、推理、Timeline | 视觉检查 |
| A8 | 属性 Tab 同时展示属性定义和实例值 | 视觉检查 |
| A9 | 关系 Tab 区分已确认关系和候选关系 | 数据检查 |
| A10 | 证据 Tab 展示 raw/source 引用但不提供 raw 编辑 | 视觉检查 |
| A11 | 页面不出现直接编辑实例事实值的入口 | 视觉检查 |
| A12 | 候选关系确认/驳回后图谱边状态刷新 | 交互检查 |
| A13 | 对象档案保留返回实例图谱上下文 | 交互检查 |
