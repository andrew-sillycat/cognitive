# T-001 — 对象工作台 Entity Workbench

> Status: ready (V5 — 对象命名 + 类型生命周期 + 业务能力入口)
> Owner: PLM → Web + Backend
> Route: `/cognitive/map/entity/:entityType`
> Mock: `cognitive-center/entity-workbench.html`, `cognitive-center/create-entity.html`

---

## Goal

对象工作台是单个 EntityType 的完整孪生画像——展示 AI 对该业务对象的全部认知、关联关系、逻辑边界、可确认行动、业务能力和知识来历。FDE 在此校准 AI 的理解是否正确、是否完整，以及该对象类型是否已经达到 Active 生产可用状态。

---

## Scope In

- 对象 Header（名称、`lifecycle_state`、健康度、描述、meta 指标）
- 对象 Header 术语摘要（只展示解释口径摘要 + 打开词条，不编辑长解释）
- 七个 Tab：状态 / 认知 / 关联 / 逻辑 / 行动 / 业务能力 / 来历
- 认知 Tab：知识卡片三栏布局 + 按数据源分组 + 管理操作 + 新增认知
- **关联 Tab：关系卡片列表 + 创建关系 Modal（含 N:M 全量配置）**
- 来历 Tab：PK 画布可视化（SVG 连线 + 数据源卡片）+ 添加数据源
- **创建对象流程：基本信息 → 数据源画布 → 认知定义（双栏治理）**
- 返回业务版图入口；保持版图框架

## Scope Out

- 实例视图（Phase 2）
- AI 建议确认/修正交互（Phase 2）
- 文件处理配置详情（T-002）
- 逻辑/行动的编辑操作（Phase 2）

---

## 对象状态分层

对象工作台必须区分 EntityType 级成熟度和实例级业务阶段。

```text
EntityType.lifecycle_state
  Experimental → Active → Deprecated
  管类型成熟度、可见性、依赖关系和业务能力供给资格。

Entity.business_state
  由业务对象定义枚举，例如任务：未开始 / 进行中 / 风险中 / 已完成 / 已关闭。
  管单个实例处在什么业务阶段。建议 3–5 个，最多 7 个；状态不表达原因、标签、责任方或细分流程。
```

| 层级 | 字段 | 作用范围 | UI 位置 |
|---|---|---|---|
| 类型级 | lifecycle_state | EntityType | 对象 Header、状态 Tab、对象索引、依赖治理 |
| 实例级 | business_state | Entity instance | 状态 Tab 定义、实例剖面、实例图谱、业务能力执行结果 |

### lifecycle_state 语义

| 状态 | 语义 | 规则 |
|---|---|---|
| Experimental | 试验中，可能变化 | 开发者/FDE 可见，不出现在终端用户界面 |
| Active | 生产可用，稳定 | 可建依赖、可查询、可供业务能力使用 |
| Deprecated | 废弃，不再使用 | 冻结，警告现有依赖方迁移，不允许新建依赖 |

### 状态 Tab UX

```text
状态

对象生命周期
Active
生产可用 · 终端可见 · 可建关系 · 可供业务能力使用

Experimental → Active → Deprecated
[切换为 Deprecated]

生命周期变更预检
✓ 已定义对象主键
✓ 已接入数据源
✓ 已定义业务状态
△ 仍有 2 个业务能力引用此对象
影响：不允许新建关系依赖 / 不允许新业务能力引用 / 现有实例仍可查看

业务状态
建议 3–5 个，最多 7 个。实例只保存当前 business_state。

未开始 → 进行中 → 风险中 → 已完成
           └────────→ 已关闭

状态名      key           类型   终态  使用中
未开始      not_started   初始   否    12
进行中      in_progress   中间   否    84
风险中      at_risk       风险   否    9
已完成      completed     终态   是    31
已关闭      closed        终态   是    4
```

**规则：**
- `lifecycle_state` 只能在固定三态中切换，切换前展示预检与影响。
- `business_state` 是对象类型上的用户配置枚举，UI 显示为「状态」。
- 推荐 3–5 个业务状态，最多 7 个；超过 7 个提示拆分为原因、优先级、标签、关系或事件。
- 已被实例使用的业务状态 key 不能删除或改语义，只能改展示名、颜色、排序或标记废弃。
- 「已催办」「已退回」优先作为行动记录或事件，不默认建议做业务状态。

### 迁移映射

| 原 quality_state | 新 lifecycle_state |
|---|---|
| unverified | Experimental |
| verified | Active |
| rejected | Deprecated |

---

## 业务能力 Tab

业务能力 Tab 展示当前对象已经供给哪些可执行认知单元，以及缺少哪些逻辑、行动或证据。

```text
┌──────────────────────────────────────────────────────────────────────┐
│  业务能力 · Task                                                     │
├──────────────────────────────────────────────────────────────────────┤
│  任务风险评估      Active       取证: 任务/反馈/催办    行动: 发送催办 │
│  反馈质量审核      Active       取证: 反馈/附件/措施    行动: 退回反馈 │
│  任务销号建议      Experimental 缺逻辑: 销号条件        缺行动出口     │
└──────────────────────────────────────────────────────────────────────┘
```

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 能力名 | capabilities[].name | GET /api/cognitive/capabilities?entity_type={id} | 1 |
| 生命周期 | capabilities[].lifecycle_state | 同上 | 1 |
| 取证对象 | capabilities[].evidence_scope[] | 同上 | 1 |
| 关联逻辑 | capabilities[].logic_refs[] | 同上 | 1 |
| 行动出口 | capabilities[].action_refs[] | 同上 | 1 |
| 缺口 | capabilities[].gaps[] | 同上 | 1 |

业务能力只在对象 `lifecycle_state=Active` 时可正式供给终端用户；Experimental 对象上的业务能力只对开发者/FDE 可见。

---

## 认知 Tab — 知识卡片

### 三栏布局

```
┌──────────────────────────────────────────────────────────────────────┐
│ 左列(72px)       中间(主体)                     右列(160px)     ··· │
│  ✓              name 客户名称                   CRM 同步            │
│  100%           客户法定全称，用于合同签署...     sourced             │
│                 AI用途: 身份识别·合同匹配        覆盖 120/120        │
│                                                  每日增量            │
└──────────────────────────────────────────────────────────────────────┘
```

右列"每日增量"等频率信息继承自数据源调度，不在认知级别单独配。

### 新增认知 Modal

```
┌─────────────────────────────────────────────────────────────────┐
│  新增认知 · Customer                                        [×] │
├─────────────────────────────────────────────────────────────────┤
│  [ 名称(key) ]  [ 别名 ]  [ 类型 ▾ ]                            │
│  [ 业务描述 ]                                                    │
│                                                                  │
│  ☐ 设为主识别键（identity_field）        当前: customer_id       │
│    ↑ 仅 int/string 可勾选                                       │
│                                                                  │
│  数据源: [ CRM API ▾ ]                                           │
│  ┌ 身份映射 ──────────────────────────────────────────────────┐  │
│  │ [ cust_id ▾ ]  →  customer_id（主识别键）  [ 精确 ▾ ]     │  │
│  └────────────────────────────────────────────────────────────┘  │
│  源字段: [ cust_name ▾ ]                                         │
│  映射模式: ◉直接映射 ○时序追加 ○计算                             │
│                                                                  │
│  调度（继承自数据源 · 来历 Tab 配置）                             │
│  触发: 每日增量 · 只读                                           │
│                                                                  │
│                          [取消]  [提交 → DA 审批]                 │
└─────────────────────────────────────────────────────────────────┘
```

**规则：**
- 主识别键仅 `int` / `string` 可勾选；`asset_set`/`float`/`enum`/`bool`/`date` 禁用
- 选数据源后出现身份映射行（数据源字段 → 对象主键，精确/模糊）
- `asset_set` 类型不出现身份映射；需已有主键才能创建
- 调度只读展示，修改去来历 Tab

---

## 来历 Tab — 来源图谱

```
┌──────────────────────────────────────────────────────────────────┐
│  来源图谱                                    [+ 添加数据源]      │
├──────────────────────────────────────────────────────────────────┤
│  ┌ CRM API ──────────────── system · 自动同步 ──────────────┐   │
│  │ 身份映射: cust_id → customer_id（精确）                   │   │
│  │ 供给认知: name, region, industry... — 覆盖 5/12          │   │
│  │ 调度: 每日增量 · 最近同步: 2h 前                          │   │
│  └───────────────────────────────────────────────────────────┘   │
│                                                                   │
│  ┌ 合同 PDF ───────── file · 萃取 · 待确认 ─── ⚠ ──────────┐   │
│  │ 身份映射: buyer_name → name（模糊 ≥0.85 · 需 FDE 确认）  │   │
│  │ 调度: 按需 · 文件上传触发                                 │   │
│  └───────────────────────────────────────────────────────────┘   │
│                                                                   │
│  credit_level 尚无来历 — 需在建模时为该认知配置数据源映射        │
└──────────────────────────────────────────────────────────────────┘
```

- 每张卡片只读展示：身份映射 + 供给认知 + 调度
- `[+ 添加数据源]` 配置新数据源：连接 + identity_map + 调度频率
- 调度统一在数据源级别设定

---

## 关联 Tab — 对象关系

### 关系卡片布局

```
┌──────────────────────────────────────────────────────────────────────┐
│  共 5 条关系 · 4 declared · 1 learned (pending)     [+ 创建关系]     │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  ┌ Customer ──[places]──→ Order ─────────────────────────────────┐   │
│  │ 基数: 1:N        描述: 客户下达订单                            │   │
│  │ 连接键: Customer.customer_id → Order.customer_ref             │   │
│  │ AI 用途: 订单归属判定 · 客户消费行为分析                       │   │
│  │ 数据证据: CRM API (orders 表) · 外键约束                      │   │
│  │ 覆盖: 95%                                     [declared]       │   │
│  └────────────────────────────────────────────────────────────────┘   │
│                                                                       │
│  ┌ Supplier ══[supplies]══ Customer ─────── ⚠ learned ───────────┐   │
│  │ 基数: N:M        描述: (AI 推断) 供应商提供商品               │   │
│  │ 连接键: 推断 — Supplier.product_line ∩ Order.product_id       │   │
│  │ 关系属性: unit_price · lead_time · is_primary                 │   │
│  │ 覆盖: 72%                                                     │   │
│  │ ⚠ 待确认                [确认] [拒绝] [编辑]    [learned]      │   │
│  └────────────────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────────────┘
```

- 1:N 用单线 `──`，N:M 用双线 `══`
- learned 关系黄色边框 + pending 操作区（确认/拒绝/编辑）
- N:M 额外展示关系属性列表
- **创建关系 Modal** 同业务版图（T-005），但源对象锁定为当前对象

---

## 创建对象流程

Route: `/cognitive/business-map/create-entity`
Mock: `cognitive-center/create-entity.html`

### Step 1: 基本信息

```
┌─────────────────────────────────────────────────────────────────────┐
│ ① 基本信息                                                          │
│  对象名称(key): [_____]   别名: [_____]   认知域: [— 不选择 — ▾]    │
│  业务描述: [__________________________________________]              │
└─────────────────────────────────────────────────────────────────────┘
```

- 认知域默认为空（可不选），选项来自 GET /api/cognitive/domains

### Step 2: 数据源 & 认知选择（画布）

```
┌─────────────────────────────────────────────────────────────────────┐
│ ② 数据源 & 认知选择                            [+ 添加数据源]        │
│                                                                      │
│            ┌─ ★ customer_id  int · 主识别键 ─┐                      │
│            └───────┬────────────────┬─────────┘                      │
│                    │(精确)          │(精确)                           │
│         ┌─ CRM API ───┐    ┌─ 工商数据 ──────┐                      │
│         │ ★ cust_id PK │    │ 🔗 reg_id 映射PK│                      │
│         │ ☑ cust_name  │    │ ☑ founding_date │                      │
│         │ ☑ region_cd  │    │ ☑ legal_person  │                      │
│         │ ☑ monthly_amt│    │                  │                      │
│         └──────────────┘    └──────────────────┘                      │
│                                                                      │
│  ★ 主键定义  🔗 映射到主键  ☑ 普通认知                               │
└──────────────────────────────────────────────────────────────────────┘
```

### 添加数据源 Popover

```
┌─ 添加数据源 ────────────────────────────────────────────────────┐
│  ⛁ 普通数据源           │  📁 文件资产数据源                     │
├───────────────────────────────────────────────────────────────────┤
│  ① 选择数据源: [搜索...]  [ERP] [MQ 订单流] [HR 系统] [物流平台] │
│                                                                    │
│  ☑ 设为主表  (主表字段作为对象主键，其他数据源映射到此主键)        │
│                                                                    │
│  ② 选择字段 → 认知映射                                            │
│  ⚠ 当前已有主键 customer_id (int) — 选同类型字段映射主键          │
│  ┌ order_id      int      [🔗 映射主键] ┐                         │
│  │ customer_ref  int      [🔗 映射主键] │  ← 单选互斥             │
│  │ amount        decimal               │                          │
│  │ status        varchar               │                          │
│  └──────────────────────────────────────┘                          │
│  ※ 勾选"设为主表"时按钮变为 [★ 主键]                              │
│                                                                    │
│  ③ 调度: 触发方式[▾] 间隔[▾] 超时[___]                            │
│                                                                    │
│                                   [← 返回]  [确认添加]             │
└────────────────────────────────────────────────────────────────────┘
```

### Step 3: 认知定义（双栏治理）

```
┌─────────────────────────────────────────────────────────────────────────┐
│ ③ 认知定义                                              [+ 新增认知]   │
│ 左侧为数据源原始字段（只读），右侧填充业务元数据。点 🤖 可 AI 推荐填充│
│                                                                          │
│ ┌── CRM API · 4 字段 · ★ 主键定义 ─────────────────────────────────────┐│
│ │ 原始 (只读)           │ 业务治理 (可编辑)                       │ 🤖 ││
│ │──────────────────────│──────────────────────────────────────────│─── ││
│ │ ★ cust_id            │ 属性名:[customer_id]  中文名:[客户ID]    │ 🤖 ││
│ │ int · PRIMARY KEY    │ 描述: [客户唯一标识，贯穿全生命周期]     │    ││
│ │ CRM.customers        │ AI 用途: [对象身份识别·多源融合主键]     │    ││
│ │──────────────────────│──────────────────────────────────────────│─── ││
│ │ cust_name            │ 属性名:[cust_name]  中文名:[客户名称]    │ 🤖 ││
│ │ varchar(100)         │ 描述: [客户的法定全称，用于合同签署]     │    ││
│ │ NOT NULL             │ AI 用途: [对象身份识别·合同主体匹配]     │    ││
│ └───────────────────────────────────────────────────────────────────────┘│
│                                                                          │
│ ┌── 工商数据 · 2 字段 + 🔗 映射主键 ────────────────────────────────────┐│
│ │ 🔗 reg_id            │ 🔒 继承主键定义 customer_id · 客户ID     │    ││
│ │ int · UNIQUE         │    (不可编辑)                            │    ││
│ │──────────────────────│──────────────────────────────────────────│─── ││
│ │ founding_date        │ 属性名:[founding_date] 中文名:[成立日期] │ 🤖 ││
│ │ date · NULLABLE      │ 描述: [客户公司注册成立日期]             │    ││
│ │                      │ AI 用途: [企业资质判定·风险评估]         │    ││
│ └───────────────────────────────────────────────────────────────────────┘│
│                                                                          │
│ ┌── 专家经验 · 2 项 · 类型级知识 ──────────────────────────────────────┐ │
│ │ 🧠 人工定义          │ 属性名:[credit_level] 中文名:[信用等级]  │ 🤖 ││
│ │ enum · 无数据源      │ 描述: [客户信用评级标准(A/B/C/D)]        │    ││
│ │ 类型级               │ AI 用途: [信用评级规则核心输入]          │    ││
│ └───────────────────────────────────────────────────────────────────────┘│
│                                                                          │
│ 共 8 项 · 已治理: 6 ✓ · 待治理: 2 ⚠ · 主键: customer_id (int)         │
└──────────────────────────────────────────────────────────────────────────┘
```

**规则：**
- 按数据源分组，组头显示数据源名 + 字段数 + 主键角色
- 每行三栏：左只读（字段名/类型/来源表/约束）、中可编辑（属性名+中文名并排、描述、AI 用途 = 3 行）、右 🤖 AI 推荐按钮
- 映射主键行锁定态：显示"🔒 继承主键定义"，不可编辑
- 🤖 AI 推荐：一键填充该行所有业务字段（属性名/中文名/描述/AI 用途）
- 底部 summary 显示治理进度

---

## Red Lines

1. **认知不叫属性** — UI 中统一用"认知"
2. **不用表格展示认知** — 必须用知识卡片三栏布局
3. **调度在数据源级别** — 认知不单独配调度
4. **asset_set 需要已有主键** — 未设主键禁止创建
5. **主键仅 int/string** — 其他类型不可做主识别键
6. **管理操作 hover 出现** — 默认态不展示操作按钮
7. **删除认知不可做** — 不暴露删除入口
8. **缺口卡片必须说明影响**
9. **文件来源认知必须有链接** — 跳转 T-002
10. **映射主键行不可编辑** — 锁定态，继承主键定义
11. **认知定义左栏只读** — 原始技术元数据不允许修改
12. **AI 推荐一行一个按钮** — 不是每个字段一个
13. **认知域可为空** — 创建对象时认知域默认不选
14. **添加数据源有"设为主表"开关** — 主表选 ★ 主键，非主表选 🔗 映射主键
15. **创建关系双入口** — 对象工作台源对象锁定；业务版图可自由选
16. **Property alias 优先于 synonyms** — 后端不返回 alias 则前端不展示 synonyms 编辑入口
17. **Property/Relation synonyms 编辑不单独出** — 必须和"认知编辑"/"关系编辑"功能一起交付（Phase 2）
18. **Entity synonyms 可轻量编辑** — 对象查看页 Header 允许直接编辑对象级同义词，保存后触发匹配索引重建

---

## 对象 Header — 术语摘要

对象查看页可展示当前对象名称对应的术语解释摘要，但不在此处维护长解释。

```
┌─────────────────────────────────────────────────────────────┐
│ Task · 任务  [98%]                                           │
│ 同义词: [工单 ×] [待办 ×] [督办事项 ×] [输入...] [保存]       │
│                                                             │
│ 术语                                                        │
│ 任务是督办体系中可跟踪、可反馈、可销号的业务动作单元……        │
│ [打开词条]                                                   │
└─────────────────────────────────────────────────────────────┘
```

**边界：**
- 对象页只展示术语摘要 + 打开词条入口
- 长解释在 `业务版图 / 术语` 维护
- 对象页不维护术语解释，不暴露 RAG 状态
- 对象页同义词仍归 EntityType synonyms 轻量编辑

---

## 语义注解 — 同义词 & Property Alias（分 Phase 实施）

### 元模型增量

| 对象 | 新增字段 | 类型 | 必填 | 用途 |
|------|---------|------|------|------|
| EntityType | `synonyms` | list[string] | 可选 | L1 keyword / L2 向量 / L3 候选窗口 |
| Property | `alias` | string | 可选 | 中文展示名（当前只有 name 如 BIANMA_NUMBER） |
| Property | `synonyms` | list[string] | 可选 | 意图识别召回词 |
| Relation | `synonyms` | list[string] | 可选 | 意图识别召回词 |

> Property alias 优先级高于 synonyms。没有 alias，认知卡片中文名无法展示，synonyms 加了也无意义。

### Phase 1 — 展示 + 对象同义词轻量编辑

**Backend:**
- 元模型加字段（synonyms on EntityType/Relation，alias + synonyms on Property）
- GET /api/cognitive/entity-types/{id}/properties 返回带 `alias`、`synonyms`
- GET /api/cognitive/entity-types/{id} 返回带 `synonyms`
- PATCH /api/cognitive/entity-types/{id} 支持更新 `synonyms`，保存后触发 MatchIndex/SemanticIndex 重建

**Web:**
- 认知 Tab 知识卡片中间列：用 `alias` 替代 `name` 展示（fallback 到 name）
- Entity Header 区域展示并编辑对象级 synonyms（tag 输入 + 保存）

```
认知卡片 Phase 1 变化：
┌──────────────────────────────────────────────────────────────────────┐
│ 左列(72px)       中间(主体)                     右列(160px)     ··· │
│  ✓              alias 客户名称                  CRM 同步            │
│  100%           ↑ 优先用 alias，无则 fallback    sourced             │
│                 AI用途: 身份识别·合同匹配        覆盖 120/120        │
└──────────────────────────────────────────────────────────────────────┘

Entity Header Phase 1 变化：
┌─────────────────────────────────────────────────────────────┐
│ Task · 任务  [98%]                                           │
│ 同义词: [工单 ×] [待办 ×] [todo ×] [审核任务 ×] [输入...] [保存] │
│ 任务是可追踪的业务动作单元...                                 │
└─────────────────────────────────────────────────────────────┘
```

### Phase 2 — 编辑驱动（随"认知编辑"一起出）

**Backend:**
- PATCH /api/cognitive/entity-types/{id}/properties/{key} 扩展支持 `alias`、`synonyms`
- PATCH /api/cognitive/relations/{id} 扩展支持 `synonyms`

**Web:**
- 认知卡片 inline 编辑 alias + synonyms（tag 输入组件）
- 创建对象 Step 3 认知定义行从 3 行变 4 行（属性名+中文名 / 描述 / AI 用途 / 同义词）
- 关系编辑/创建表单支持 relation synonyms
- 🤖 AI 推荐输出扩展：`{ attribute_name, chinese_name, description, ai_usage, synonyms }`

### 三层消费（独立后端任务，Phase 2+）

```
synonyms 变更
    │
    ├──→ L1 MatchIndex: keywords["主办单位"] = "UnitHolder"
    │
    ├──→ L2 SemanticIndex: encode("责任单位 主办单位 协办单位")
    │
    └──→ L3 LLM context: 只注入 L1+L2 topK 召回的候选对象的 synonyms
```

用户只维护一处同义词，系统自动分发到三层索引。

---

## Backend Tasks
> 所有列表接口遵循分页规范：`architecture/30-interface/pagination.md`
> 请求参数：`?page=1&page_size=20&sort_by=...&sort_order=desc`
> 响应结构：`{ data: [...], pagination: { page, page_size, total, total_pages, has_next, has_prev } }`


### B-1: 创建对象

```http
POST /api/cognitive/entity-types
← { key, label, description, cognitive_domain?, identity_field, sources: [{source_id, is_primary, identity_map, fields[], schedule}] }
→ DA 审批队列
```

### B-1a: AI 推荐认知元数据

```http
POST /api/cognitive/entity-types/suggest-metadata
← { source_id, field_name, field_type, entity_context }
→ { attribute_name, chinese_name, description, ai_usage, synonyms }
```

### B-1b: 元模型语义注解扩展（Phase 1）

```http
# Property 返回增加 alias + synonyms
GET /api/cognitive/entity-types/{id}/properties
→ [{ name, type, required, supply, alias?, synonyms? }]

# EntityType 返回增加 synonyms
GET /api/cognitive/entity-types/{id}
→ { ..., synonyms? }

# Phase 1: 对象级同义词轻量编辑
PATCH /api/cognitive/entity-types/{id}
← { synonyms? }
→ 触发 MatchIndex/SemanticIndex 重建

# Phase 2: Property 编辑
PATCH /api/cognitive/entity-types/{id}/properties/{key}
← { alias?, synonyms? }

# Phase 2: Relation 编辑
PATCH /api/cognitive/relations/{id}
← { synonyms? }
```

### B-2: 新增认知（含主键 + 身份映射）

```http
POST /api/cognitive/entity-types/{entity_type_id}/properties
← { key, label, description, type, is_identity_field, source_binding_key, identity_map, field_map }
→ DA 审批队列
```

### B-3: 添加数据源（含调度）

```http
POST /api/cognitive/model/{entity_type}/bindings
← { key, provider_type, descriptor, identity_map, is_primary, schedule }
```

### B-4: 轻微调

```http
PATCH /api/cognitive/entity-types/{entity_type_id}/properties/{key}
← { description, display_order }
```

### B-5: 创建关系

```http
POST /api/cognitive/relations
← { relation_type, source_entity, target_entity, cardinality, connection_key, description, ai_usage, nm_mode?, properties_schema[]? }
```

---

## Acceptance

| # | 验收条件 | 验证方式 |
|---|---------|---------|
| A1 | 保持版图框架 | 视觉 |
| A2 | 认知 Tab 知识卡片三栏布局，按数据源分组 | 视觉 |
| A3 | [+ 新增认知] 含主键勾选，int/string 可选，其他禁用 | 交互 |
| A4 | 选数据源后出现身份映射行 | 交互 |
| A5 | asset_set 需已有主键，否则提示 | 逻辑 |
| A6 | 来历 Tab PK 画布可视化（SVG 连线到数据源卡片） | 视觉 |
| A7 | 来历 Tab 有 [+ 添加数据源] | 视觉 |
| A8 | 调度来自数据源级别，认知 modal 只读 | 逻辑 |
| A9 | UI 不出现"属性"二字 | 文案 |
| A10 | 缺口卡片说明影响场景 | 文案 |
| A11 | 关联 Tab 展示关系卡片列表（含图形 A──[rel]──→B） | 视觉 |
| A12 | 关联 Tab learned 关系有 pending 操作区（确认/拒绝/编辑） | 交互 |
| A13 | [+ 创建关系] 弹出 Modal，源对象锁定当前对象 | 交互 |
| A14 | 创建关系选 N:M 展开三种来源模式 + 关系属性配置 | 交互 |
| A15 | 创建对象 Step 3 双栏布局：左只读/右可编辑 | 视觉 |
| A16 | 创建对象认知定义属性名+中文名并排（3 行布局） | 视觉 |
| A17 | 映射主键行锁定态显示"继承主键定义" | 视觉 |
| A18 | 🤖 AI 推荐按钮一行一个，点击填充整行业务元数据 | 交互 |
| A19 | 添加数据源有"设为主表"开关 | 交互 |
| A20 | 认知域默认为空（可不选） | 逻辑 |
| A21 | 认知卡片中间列用 alias 展示中文名，无 alias fallback 到 name | 视觉 |
| A22 | Entity Header 展示并编辑对象级 synonyms（tag 输入 + 保存） | 交互 |
| A23 | Phase 2: 认知卡片 inline 编辑 alias + synonyms（tag 输入） | 交互 |
| A24 | Phase 2: 创建对象 Step 3 认知定义增加同义词行 + AI 推荐覆盖 | 交互 |
| A25 | Entity Header 展示术语摘要 + [打开词条]，不编辑长解释、不显示 RAG 状态 | 视觉/文案 |
