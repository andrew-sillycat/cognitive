# T-005 业务版图

> Status: draft
> Owner: PLM → Web + Backend
> Route: `/cognitive/business-map`
> Mock: `mock.html`

---

## 接口契约依赖

本 Task Pack 依赖以下接口契约文件（位于 `architecture/30-interface/web-backend/`）：

| 契约文件 | 状态 | 本 Task 消费的端点 |
|---------|------|-------------------|
| `cognitive-meta-models.md` | implemented | GET /api/cognitive/meta-models — 元模型列表（逻辑/行动维度索引来源） |
| `cognitive-home-twin.md` (planned) | 待编写 | GET /api/cognitive/home-twin — nodes[]/edges[] 对象和关系索引 |
| `cognitive-source-coverage.md` (planned) | 待编写 | 对象维度的覆盖率/健康状态；类型成熟度以 `lifecycle_state` 为准 |

**待新增契约（本 Task 需要但尚未在 30-interface 中定义）：**

| 端点 | 用途 | 需写入契约文件 |
|------|------|---------------|
| GET /api/cognitive/relations | 关系维度索引 | `cognitive-relations.md` (新) |
| GET /api/cognitive/logic | 逻辑维度索引 | `cognitive-logic.md` (新) |
| GET /api/cognitive/actions | 行动维度索引 | `cognitive-actions.md` (新) |
| GET/POST/PATCH/DELETE /api/cognitive/domains | 域分组 CRUD | `cognitive-domains.md` (新) |

**约束规则：**
- Web 消费 `30-interface/web-backend/` 中定义的认知中心 API，或通过 OSDK 查询。
- 使用 OSDK 时须在 Data Binding 表中注明调用的 OSDK 方法和参数。
- 不得直接访问 MySQL、Registry、本体 Kernel 或其他底层存储。
- 接口契约文件为硬约束，响应结构以契约为准。
- 上表"待新增"端点在实现前必须先落地为契约文件。

---

## Goal

业务版图是 FDE 对客户业务世界的理解和承诺的管理入口。以六个骨架维度（对象/关系/逻辑/行动/术语/业务能力）+ 统计总览为子页面，提供检索定位能力，点击对象跳转到各自的工作台详情页，点击业务能力进入只读规格验证页。

---

## Scope In

- 版图专属左侧栏（统计/对象/关系/逻辑/行动/术语/业务能力）
- 统计子页：六维度健康度/覆盖率/缺口汇总 dashboard
- 对象检索子页：搜索 + 域筛选 + lifecycle_state 筛选 + 能力供给筛选 + 索引表 + 创建对象入口
- 关系检索子页：搜索 + 索引表 + **创建关系** + **关系详情面板**
- 逻辑检索子页：搜索 + Resolution 筛选 + 索引表
- 行动检索子页：搜索 + 确认模式筛选 + 出口状态筛选 + 索引表
- 术语子页：业务词解释口径列表 + 词条编辑 + AI 润色
- 业务能力子页：只读查看已加载能力，验证触发词、目标对象、关系取证、逻辑计算、输出 schema、证据要求和行动出口
- 域分组管理（⚙ 管理域弹窗）
- 各索引行点击跳转对应工作台或展开 inline 详情

## Scope Out

- 各维度工作台详情页（对象 = T-001，逻辑/行动 = 未来 Task）
- 术语页维护对象/属性/关系别名或同义词（别名归对象/认知/关系编辑）
- 术语页暴露 RAG 技术状态或手工编辑 RAG 文档（保存后后台投影）
- 术语页强制关联对象（系统可后台推断，但不要求用户治理）
- 图谱视图（Phase 2）
- 业务能力编辑、执行、触发测试或自动写回（Phase 2+ / runtime 控制台）
- AI 建议确认交互（不含术语润色；Phase 2）
- 实例视图（Phase 2）
- 事件 / 接口维度（Phase 2）

---

## 页面结构

```
/cognitive/business-map            → 默认进入统计子页
/cognitive/business-map#entities   → 对象检索
/cognitive/business-map#relations  → 关系检索
/cognitive/business-map#logic      → 逻辑检索
/cognitive/business-map#actions    → 行动检索
/cognitive/business-map#terms      → 术语
/cognitive/business-map#capabilities → 业务能力只读验证
```

点击索引行跳转：
- 对象行 → /cognitive/map/entity/:entityType（T-001 Entity Workbench）
- 关系行 → 展开 inline 关系详情面板（Phase 1）
- 逻辑行 → /cognitive/map/logic/:id（Phase 2）
- 行动行 → /cognitive/map/action/:id（Phase 2）
- 术语行 → 展开词条编辑面板（Phase 1）
- 业务能力卡片 → 展示只读详情（Phase 1）

---

## ASCII UX

### 整体布局

```
┌─ 全局侧栏 ─┬─ 版图左栏 ────┬─ 主区 ──────────────────────────────────┐
│  56px       │  160px        │  剩余全宽                                │
│             │               │                                          │
│  ◆ 认知中心 │  ── 业务版图 ──│                                          │
│             │               │                                          │
│  ⊙ 首页    │  ◎ 统计       │  (当前子页内容)                           │
│  ◈ 版图 ●  │  ◻ 对象       │                                          │
│  ▤ 场景    │  ◻ 关系       │                                          │
│  ◇ 元模型  │  ◻ 逻辑       │                                          │
│  ⟠ 溯源    │  ◻ 行动       │                                          │
│             │  ◻ 术语       │                                          │
│             │               │                                          │
└─────────────┴───────────────┴──────────────────────────────────────────┘
```

### 子页：统计

```
┌─────────────────────────────────────────────────────────────────────────┐
│  业务版图 · 统计总览                                                     │
│                                                                          │
│  ┌─ 对象 ─────────┐ ┌─ 关系 ─────────┐ ┌─ 逻辑 ─────────┐ ┌─ 行动 ──┐│
│  │ 27 EntityType   │ │ 41 Relation    │ │ 8 Logic        │ │ 3 Action ││
│  │ 覆盖 74%       │ │ 覆盖 68%       │ │ 结晶 25%       │ │ 绑定 67% ││
│  │ 缺口 7         │ │ 缺口 4         │ │ learned 1      │ │ 未实现 1 ││
│  └─────────────────┘ └─────────────────┘ └─────────────────┘ └──────────┘│
│                                                                          │
│  ┌─ 域分布 ──────────────────────────────────────────────────────────┐  │
│  │ 销售: 8对象 覆盖85%  │ 供应链: 12对象 覆盖62%  │ 未分组: 3       │  │
│  └────────────────────────────────────────────────────────────────────┘  │
│                                                                          │
│  ┌─ 需要关注 ────────────────────────────────────────────────────────┐  │
│  │ ! Product — 对象未接入任何数据源                                    │  │
│  │ ! Account — 对象 0 实例                                            │  │
│  │ △ supplies 关系 — learned，pending review                          │  │
│  │ △ 付款超期风险判定 — learned logic，pending review                  │  │
│  │ △ 补充库存数据 — Action skill 未实现                                │  │
│  └────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────┘
```

### 子页：对象检索

```
┌─────────────────────────────────────────────────────────────────────────┐
│  业务版图 · 对象                                                         │
│                                                                          │
│  🔍 搜索对象...    │ 域:[全部 ▾]  │ 生命周期:[全部 ▾]  │ 能力供给:[全部 ▾] │
│  ─────────────────────────────────────────────────────────────────       │
│                                                                          │
│  对象              域        生命周期   认知/关系  供给业务能力      来源           │
│  ────────────────────────────────────────────────────────────────        │
│  Customer 客户     销售       12    5    92%    ● 健康    CRM            │
│  Order 订单        销售        8    4    65%    △ 缺口    ERP            │
│  Product 产品      供应链      6    3    40%    ! 待配    —              │
│  Contract 合同     销售        9    3    88%    ● 健康    文件            │
│  Supplier 供应商   供应链      8    4    92%    ● 健康    ERP            │
│  Account 账户      财务        6    2     0%    ! 未接    —              │
│  Policy 政策       供应链      5    2    60%    △ 待确认  PDF            │
│  SalesOpp 销售机会 销售        7    3    85%    ● 健康    CRM            │
│  ...                                                                     │
│                                                                          │
│  点击行 → 跳转 Entity Workbench (T-001)                                 │
└──────────────────────────────────────────────────────────────────────────┘
```

### 子页：关系检索

```
┌─────────────────────────────────────────────────────────────────────────┐
│  业务版图 · 关系                                       [+ 创建关系]     │
│                                                                          │
│  🔍 搜索关系...    │ 发现模式:[全部 ▾]                                   │
│  ─────────────────────────────────────────────────────────────────       │
│                                                                          │
│  关系              源 → 目标               基数  发现模式  覆盖率         │
│  ────────────────────────────────────────────────────────────────        │
│  places           Customer → Order         1:N   declared   95%         │
│  contains         Order → Product          1:N   declared   60%         │
│  supplies         Supplier → Product       N:M   learned    72%  [查看] │
│  owns             Customer → Account       1:1   declared   88%         │
│  settles          Contract → Order         1:N   declared   90%         │
│                                                                          │
│  ★ 点击行展开 inline 关系详情面板                                       │
└──────────────────────────────────────────────────────────────────────────┘
```

### 关系详情面板（inline 展开）

点击关系行，下方展开详情面板。根据基数分两种视图：

#### 1:1 / 1:N / N:1 — 二部图

```
┌──────────────────────────────────────────────────────────────────────────┐
│ [← 返回列表]                                         [✎ 编辑] [删除]    │
│                                                                          │
│   ┌──────────┐           places           ┌──────────┐                  │
│   │ Customer │──────── 1:N ──────────────→│  Order   │                  │
│   │  客户    │                            │  订单    │                  │
│   │ 120 实例 │                            │ 340 实例 │                  │
│   └──────────┘                            └──────────┘                  │
│                                                                          │
│  连接键:  Customer.customer_id → Order.customer_ref                      │
│  描述:    客户下达订单                                                    │
│  AI 用途: 订单归属判定 · 客户消费行为分析 · 交易频率统计                  │
│  数据证据: CRM API (orders 表) · 外键约束                                │
│  覆盖:    95% (114/120)                                                  │
│                                                                          │
│  ┌─ 实例连接 (采样) ─────────────────────────────────────────────────┐  │
│  │  CUST-001 华为 ─────→ ORD-2024-001                                │  │
│  │  CUST-001 华为 ─────→ ORD-2024-002                                │  │
│  │  CUST-001 华为 ─────→ ORD-2024-003                                │  │
│  │  CUST-002 腾讯 ─────→ ORD-2024-004                                │  │
│  │  CUST-003 阿里 ─────→ ORD-2024-005                                │  │
│  └────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────┘
```

#### N:M — 关联实例数据表

```
┌──────────────────────────────────────────────────────────────────────────┐
│ [← 返回列表]                                         [✎ 编辑] [删除]    │
│                                                                          │
│   ┌──────────┐           supplies         ┌──────────┐                  │
│   │ Supplier │══════════ N:M ══════════════│ Product  │                  │
│   │  供应商  │                            │  产品    │                  │
│   │ 42 实例  │                            │ 85 实例  │                  │
│   └──────────┘                            └──────────┘                  │
│                                                                          │
│  连接键:  推断 — Supplier.product_line ∩ Order.product_id                │
│  描述:    供应商提供商品                                                  │
│  AI 用途: 供应链分析 · 供应商集中度风险                                   │
│  覆盖:    72% (30/42)                                                    │
│                                                                          │
│  ┌─ 关联实例数据 (156 条) ───── 📄 CSV 89 条 · 🤖 推断 67 条 · [+添加] │
│  │                                                                       │
│  │  源实例           目标实例       unit_price  lead_time  来源   置信度  │
│  │  ──────────────────────────────────────────────────────────────────   │
│  │  SUP-001 华晨     PRD-003 钢板A   12.50      7        📄 CSV   —     │
│  │  SUP-002 宝信     PRD-003 钢板A   11.80      5        📄 CSV   —     │
│  │  SUP-003 东方     PRD-012 包装箱    3.20      2        🤖 推断  0.92  │
│  │  SUP-004 金属     PRD-003 钢板A   12.10      8        🤖 推断  0.87  │
│  │  SUP-005 立邦     PRD-015 底漆    45.00     10        🔗 FK    —     │
│  │  ...                                                                  │
│  │  [展开全部 156 条 ↓]                                                  │
│  └───────────────────────────────────────────────────────────────────────┘
└──────────────────────────────────────────────────────────────────────────┘
```

N:M 数据来源标记：
- `📄 CSV` — 人工 CSV 上传的声明数据
- `🤖 推断` — Agent 从数据模式交集推断，附带置信度
- `🔗 FK` — 从同表外键自动提取

### 创建关系 Modal

```
┌─ 创建关系 ──────────────────────────────────────────────────────── [×] ┐
│                                                                          │
│  源对象: [选择▾]   关系名: [_____]   别名: [_____]   目标对象: [选择▾]   │
│                                                                          │
│  基数:  ○ 1:1   ◉ 1:N   ○ N:1   ○ N:M                                  │
│                                                                          │
│  连接键:  [源字段 ▾]  →  [目标字段 ▾]                                    │
│                                                                          │
│  ┄┄┄ N:M 选中时展开 ┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄         │
│                                                                          │
│  N:M 关系实例来源:                                                        │
│  ◉ 同表外键（一张表里同时有两对象主键）                                   │
│  ○ 交集推断（字段值交集 > 阈值）                                          │
│  ○ 人工声明（逐条维护或 CSV 导入）                                        │
│                                                                          │
│  [数据来源表: ▾]  [源主键列: ___]  [目标主键列: ___]                      │
│                                                                          │
│  关系属性（每条连接实例的认知）:                                           │
│  key          alias      type       来源                                  │
│  unit_price   供货单价   decimal    ERP → price                           │
│  lead_time    交货周期   int        ERP → lead_days                       │
│  is_primary   是否首选   boolean    专家指定                               │
│  [+ 添加关系属性]                                                         │
│  ┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄           │
│                                                                          │
│  描述:   [这个关系的业务含义...]                                           │
│  AI 用途: [AI 可以用这个关系做什么判断...]                                 │
│                                                                          │
│                                         [取消]  [创建关系]                │
└──────────────────────────────────────────────────────────────────────────┘
```

N:M 人工声明模式包含两个 Tab：逐条录入 / CSV 批量导入（拖拽上传 + 模板下载 + 校验预览）。

### 子页：逻辑检索

```
┌─────────────────────────────────────────────────────────────────────────┐
│  业务版图 · 逻辑                                                         │
│                                                                          │
│  🔍 搜索...   │ Resolution:[全部 ▾]  │ 供给:[全部 ▾]                    │
│  ─────────────────────────────────────────────────────────────────       │
│                                                                          │
│  逻辑                     适用对象     Resolution      供给               │
│  ────────────────────────────────────────────────────────────────        │
│  收入确认时点判定          Contract     deterministic   regulatory        │
│  客户信用评级              Customer     reasoning       expert            │
│  付款超期风险判定          Order        reasoning       learned  △        │
│  合同审批规则              Contract     deterministic   declared          │
│  供应商准入评估            Supplier     reasoning       expert            │
│  ...                                                                     │
│                                                                          │
│  点击行 → 跳转 Logic Workbench (Phase 2)                                │
└──────────────────────────────────────────────────────────────────────────┘
```

### 子页：行动检索

```
┌─────────────────────────────────────────────────────────────────────────┐
│  业务版图 · 行动                                                         │
│                                                                          │
│  🔍 搜索...    │ 状态:[全部 ▾]                                           │
│  ─────────────────────────────────────────────────────────────────       │
│                                                                          │
│  行动                改变对象      状态影响              确认模式            │
│  ────────────────────────────────────────────────────────────────        │
│  发送催款通知         Order        notify_overdue       ● bound          │
│  自动信用降级         Customer     credit_downgrade     ● bound          │
│  补充库存数据         Product      stock_sync           △ 未实现         │
│  ...                                                                     │
│                                                                          │
│  点击行 → 跳转 Action Workbench (Phase 2)                               │
└──────────────────────────────────────────────────────────────────────────┘
```

### 子页：术语

```
┌─────────────────────────────────────────────────────────────────────────┐
│  业务版图 · 术语                                      [+ 新增词条]      │
│                                                                          │
│  🔍 搜索术语...                                                          │
│  ─────────────────────────────────────────────────────────────────       │
│                                                                          │
│  词条          解释口径                                      来源         │
│  ────────────────────────────────────────────────────────────────        │
│  复核记录      复核人员对初审结果再次确认、退回或修正时形成的过程记录。   制度文档     │
│  销号          任务达到办理要求后，经确认关闭并形成完成记录。             人工录入     │
│  逾期反馈      超过要求反馈时间后提交或仍未提交的反馈状态。               人工录入     │
│                                                                          │
│  点击行 → 展开词条编辑面板                                                │
└──────────────────────────────────────────────────────────────────────────┘
```

词条编辑：
```
┌─────────────────────────────────────────────────────────────────────────┐
│  复核记录                                                   [关闭]      │
│                                                                          │
│  解释                                                                    │
│  [复核人员对初审结果再次确认、退回或修正时形成的过程记录……]             │
│                                                                          │
│  来源                                                                    │
│  [督查制度 / 人工录入]                                                    │
│                                                                          │
│                                          [润色] [保存]                   │
│                                                                          │
│  润色建议（仅改表达，不改事实）                                           │
│  复核记录是在复核人员再次确认、退回或修正初审结果时形成的过程记录。       │
│                                          [采纳] [取消]                   │
└──────────────────────────────────────────────────────────────────────────┘
```

---

### 域分组管理弹窗

```
┌─ 认知域管理 ──────────────────────────────────┐
│                                                │
│  域名称              对象数    操作             │
│  ─────────────────────────────────────         │
│  销售                8         [✎] [×]         │
│  供应链              12        [✎] [×]         │
│  财务                5         [✎] [×]         │
│                                                │
│  [+ 新增域]                                    │
│                                                │
│  ────                                          │
│  注: 删除域将该域下对象变为"未分组"。            │
│  对象的域在 Entity Workbench 中设置。           │
└────────────────────────────────────────────────┘
```

删除确认：
```
┌──────────────────────────────────────────┐
│  确认删除域「供应链」？                    │
│                                          │
│  该域下 12 个对象类型将变为"未分组"：     │
│  Product、Supplier、Logistics...          │
│                                          │
│  [取消]  [确认删除]                       │
└──────────────────────────────────────────┘
```

---

## Data Binding

### 统计子页

| UI 元素 | 来源 | Phase |
|---------|------|-------|
| EntityType 总数/覆盖率/缺口 | GET /api/cognitive/home-twin → nodes[] 聚合 | 1 |
| Relation 总数/覆盖率 | GET /api/cognitive/home-twin → edges[] 聚合 | 1 |
| Logic 总数/结晶率/learned数 | GET /api/cognitive/logic → 聚合 | 1 |
| Action 总数/绑定率/未实现数 | GET /api/cognitive/actions → 聚合 | 1 |
| 域分布 | nodes[].domain 聚合 | 1 |
| 需要关注列表 | 跨维度过滤: coverage<60% 或 status=pending | 1 |

### 对象检索子页

| UI 元素 | 字段 | 来源 | Phase |
|---------|------|------|-------|
| 对象名称/别名 | id, label | GET /api/cognitive/home-twin → nodes[] | 1 |
| 域 | domain | 同上 | 1 |
| 属性数 | property_count | 同上 | 1 |
| 关系数 | relation_count | 同上 | 1 |
| 覆盖率 | 计算自 quality | 同上 | 1 |
| 生命周期 | lifecycle_state | 同上 | 1 |
| 供给业务能力 | capability_refs[] | 同上或业务能力列表聚合 | 1 |
| 来源 | source_label | 同上 | 1 |

### 关系检索子页

| UI 元素 | 字段 | 来源 | Phase |
|---------|------|------|-------|
| 关系名 | relation_type | GET /api/cognitive/relations | 1 |
| 源/目标 | source, target | 同上 | 1 |
| 基数 | cardinality | 同上 | 1 |
| 发现模式 | discovery_mode | 同上 | 1 |
| 覆盖率 | coverage | 同上 | 1 |

### 关系详情面板

| UI 元素 | 字段 | 来源 | Phase |
|---------|------|------|-------|
| 源/目标对象名+别名+实例数 | entity_type, label, instance_count | GET /api/cognitive/home-twin → nodes[] | 1 |
| 连接键 | connection_key | GET /api/cognitive/relations/{id} | 1 |
| 描述/AI 用途 | description, ai_usage | 同上 | 1 |
| 数据证据 | evidence | 同上 | 1 |
| 覆盖率 | coverage | 同上 | 1 |
| 实例连接(1:N) | 采样 | GET /api/cognitive/relations/{id}/instances?limit=6 | 1 |
| N:M 数据表 | 分页 | GET /api/cognitive/relations/{id}/instances?limit=20 | 1 |
| N:M 关系属性列 | properties schema | GET /api/cognitive/relations/{id} → properties_schema | 1 |
| 来源标记 | discovery_mode per instance | instances[].discovery_mode | 1 |
| 置信度 | confidence | instances[].confidence | 1 |

### 术语子页

| UI 元素 | 字段 | 来源 | Phase |
|---------|------|------|-------|
| 词条名称 | term | GET /api/cognitive/terms | 1 |
| 解释口径摘要 | definition | 同上 | 1 |
| 来源 | source_label | 同上 | 1 |
| 状态 | status | 同上：active/draft/disabled | 1 |
| 词条详情 | term, definition, source_label, status | GET /api/cognitive/terms/{id} | 1 |
| 保存词条 | term, definition, source_label | POST/PATCH /api/cognitive/terms | 1 |
| 润色建议 | definition | POST /api/cognitive/terms/polish | 1 |

### 创建关系

| 操作 | 来源 | Phase |
|------|------|-------|
| 对象列表(源/目标下拉) | GET /api/cognitive/home-twin → nodes[] | 1 |
| 对象字段列表(连接键下拉) | GET /api/cognitive/entity-types/{id}/properties | 1 |
| 创建关系 | POST /api/cognitive/relations | 1 |
| N:M CSV 导入 | POST /api/cognitive/relations/{id}/instances/import | 1 |
| 添加单条实例 | POST /api/cognitive/relations/{id}/instances | 1 |

### 逻辑检索子页

| UI 元素 | 字段 | 来源 | Phase |
|---------|------|------|-------|
| 逻辑名/Intent | intent | GET /api/cognitive/logic | 1 |
| 适用对象 | applies_to | 同上 | 1 |
| Resolution | resolution | 同上 | 1 |
| 供给来源 | supply.kind | 同上 | 1 |

### 行动检索子页

| UI 元素 | 字段 | 来源 | Phase |
|---------|------|------|-------|
| 行动名 | name | GET /api/cognitive/actions | 1 |
| 目标对象 | target_entity | 同上 | 1 |
| 建议来源 | capability_refs 或 logic_ref | 同上 | 1 |
| 确认模式 | governance.mode | 同上 | 1 |
| 状态 | bound / unbound | 前端判定 | 1 |

### 域管理

| 操作 | 来源 | Phase |
|------|------|-------|
| 列表 | GET /api/cognitive/domains | 1 |
| 新增 | POST /api/cognitive/domains | 1 |
| 重命名 | PATCH /api/cognitive/domains/{name} | 1 |
| 删除 | DELETE /api/cognitive/domains/{name} | 1 |

---

## State Matrix

| 状态 | 触发 | UI 表现 |
|------|------|---------|
| Loading | 子页切换 | 主区 skeleton |
| Stats | 统计子页加载完成 | 四维度卡片 + 域分布 + 关注列表 |
| Index | 检索子页加载完成 | 表格渲染 |
| Filtered | 搜索/筛选操作 | 表格行过滤 |
| Domain-Modal | 点击⚙管理域 | 弹出域管理弹窗 |
| Domain-Delete | 点击删除域 | 确认弹窗 |
| Term-Edit | 点击术语行/新增词条 | 展开词条编辑面板 |
| Term-Polish | 点击润色 | 显示表达建议，用户采纳/取消 |
| Term-Disable | 点击停用 | 二次确认后状态变 disabled，不参与解释检索 |
| Term-Delete-Draft | 点击删除草稿 | 仅 draft 可删除，已保存词条不可删除 |
| Navigate | 点击索引行 | 页面跳转到对应工作台 |
| Error | API 失败 | 错误提示 |
| Empty | 当前维度无数据 | 引导提示 |

---

## Red Lines

1. **版图是检索入口不是详情页** — 对象/逻辑/行动点击跳转工作台；关系例外：inline 展开详情面板。
2. **版图左栏固定六项** — 统计/对象/关系/逻辑/行动/术语，保持两字命名。
3. **域筛选仅对象维度** — 关系/逻辑/行动无域概念。
4. **删除域必须确认** — 告知影响对象数。
5. **关系详情 N:M 必须展示数据表** — 不能只画二部图，必须看到关系属性+来源标记+置信度。
6. **N:M 来源标记三种** — 📄 CSV 上传 / 🤖 推断 / 🔗 FK，不能合并为一种。
7. **统计子页数据来自已有 API 聚合** — 不新增独立统计接口，前端从各列表 API 聚合。
8. **创建关系双入口一致** — 业务版图创建关系 Modal 与对象工作台中的 Modal 结构一致，仅源对象默认值不同。
9. **术语只管解释口径** — 不维护对象/属性/关系别名，不要求关联对象，不暴露 RAG 状态。
10. **AI 能力叫润色** — 只改表达清晰度和风格，不做事实校准，不自动保存。
11. **术语不做物理删除主操作** — 已保存词条只能停用；只有草稿可删除。

---

## Web Tasks

### W-1: 页面骨架 + 版图左栏

- 路由: `/cognitive/business-map`
- 全局侧栏 + 版图左栏（160px，统计/对象/关系/逻辑/行动/术语）
- 左栏切换 → 主区渲染对应子页
- 默认进入统计子页

### W-2: 统计子页

- 四维度摘要卡片（总数/覆盖率/关键指标）
- 域分布条
- "需要关注"列表（跨维度异常项）

### W-3: 对象检索子页

- 筛选行: 搜索 + 域下拉 + lifecycle_state 下拉 + 能力供给下拉
- 索引表: name, domain, property_count, relation_count, coverage, status, source
- 行点击 → 跳转 `/cognitive/map/entity/:entityType`

### W-4: 关系检索子页

- 筛选行: 搜索 + 发现模式下拉 + **[+ 创建关系]** 按钮
- 索引表: relation_type, source→target, cardinality, discovery_mode, coverage
- 行点击 → **展开 inline 关系详情面板**

### W-4a: 关系详情面板

- 点击关系行 → 表下方展开详情
- 顶部图形：源对象 ──[关系名]──→ 目标对象（含实例数）
- 中间元数据网格：连接键/描述/AI 用途/数据证据/覆盖
- 底部实例连接：
  - 1:1/1:N/N:1 → 二部图（左源节点、SVG 连线、右目标节点）
  - N:M → 关联实例数据表（关系属性列 + 来源标记 📄CSV/🤖推断/🔗FK + 置信度）
- [← 返回列表] 收起面板
- [✎ 编辑] 可修改描述/AI 用途
- N:M 表头有来源统计标签 + [+ 添加] 按钮

### W-4b: 创建关系 Modal

- 基本信息：源对象(选择) + 关系名 + 别名 + 目标对象(选择)
- 基数选择：1:1 / 1:N / N:1 / N:M（radio）
- 连接键：源字段 → 目标字段（动态加载对象认知列表）
- N:M 展开区：
  - 实例来源模式选择：同表外键 / 交集推断 / 人工声明
  - 人工声明 tabs：逐条录入 / CSV 批量导入（拖拽 + 模板 + 校验预览）
  - 关系属性列表：key/alias/type/来源（可动态添加）
- 描述 + AI 用途
- 确认后调用 POST /api/cognitive/relations

### W-5: 逻辑检索子页

- 筛选行: 搜索 + Resolution下拉 + 供给下拉
- 索引表: intent, applies_to, resolution, supply.kind
- 行点击 → Phase 2 工作台

### W-6: 行动检索子页

- 筛选行: 搜索 + 状态下拉
- 索引表: name, target_entity, skill_ref, status
- 行点击 → Phase 2 工作台

### W-7: 术语子页

- 左栏新增两字菜单「术语」
- 筛选行: 搜索 + [+ 新增词条]
- 列表只展示 term / definition 摘要 / source_label / status
- 行点击展开词条编辑面板
- 编辑面板字段: 词条、解释、来源
- [润色] 调用 AI 生成表达建议，用户可采纳/取消
- [保存] 保存词条后后台投影到 RAG，不在 UI 暴露 RAG 状态
- 已保存词条主操作为 [停用]，保留历史但退出解释检索
- 草稿词条允许 [删除草稿]

### W-8: 域分组管理

- ⚙管理域 → 弹窗 CRUD
- 删除确认弹窗

---

## Backend Tasks

### B-1: (已有) HomeTwin API

GET /api/cognitive/home-twin → nodes[], edges[]

### B-2: Relations CRUD API

```http
GET /api/cognitive/relations
→ [{id, relation_type, source, target, cardinality, discovery_mode, coverage, description, ai_usage}]

GET /api/cognitive/relations/{id}
→ {id, relation_type, source, target, cardinality, discovery_mode, coverage, description, ai_usage, connection_key, evidence, properties_schema[]}

POST /api/cognitive/relations
← {relation_type, source_entity, target_entity, cardinality, connection_key, description, ai_usage, nm_mode?, properties_schema[]?}
→ DA 审批队列

PATCH /api/cognitive/relations/{id}
← {description?, ai_usage?, connection_key?}

DELETE /api/cognitive/relations/{id}
```

### B-2a: Relation Instances API (N:M)

```http
GET /api/cognitive/relations/{id}/instances?limit=20&offset=0
→ {total, items: [{source_instance, target_instance, properties, discovery_mode, confidence, source_ref}]}

POST /api/cognitive/relations/{id}/instances
← {source_instance_id, target_instance_id, properties, discovery_mode}

POST /api/cognitive/relations/{id}/instances/import
← multipart/form-data (CSV file)
→ {total, valid, errors: [{row, reason}]}
```

### B-3: Logic List API

```http
GET /api/cognitive/logic
→ [{id, intent, applies_to, resolution, supply}]
```

### B-4: Actions List API

```http
GET /api/cognitive/actions
→ [{id, name, target_entity, skill_ref, status}]
```

### B-5: Terms API

```http
GET /api/cognitive/terms
→ [{id, term, definition, source_label, status, updated_at}]

GET /api/cognitive/terms/{id}
→ {id, term, definition, source_label, status, updated_at}

POST /api/cognitive/terms
← {term, definition, source_label, status?: "draft"|"active"}
→ {id, term, definition, source_label, status}

PATCH /api/cognitive/terms/{id}
← {term?, definition?, source_label?, status?}
→ 后台投影到 RAG glossary index

POST /api/cognitive/terms/{id}/disable
← {reason?}
→ {id, status: "disabled"}

DELETE /api/cognitive/terms/{id}
→ 仅 status=draft 允许；active/disabled 返回 409

POST /api/cognitive/terms/polish
← {term, definition}
→ {suggested_definition}
```

### B-6: Domain Group CRUD

```http
GET /api/cognitive/domains
POST /api/cognitive/domains         ← {name}
PATCH /api/cognitive/domains/{name} ← {name: newName}
DELETE /api/cognitive/domains/{name} → 清空该域下对象的 cognitive_domain
```

---

## Acceptance

| # | 验收条件 | 验证方式 |
|---|---------|---------|
| A1 | 版图左栏有六项（统计/对象/关系/逻辑/行动/术语），可切换 | 交互检查 |
| A2 | 统计子页展示五维度摘要卡片 | 视觉检查 |
| A3 | 统计子页"需要关注"列表展示跨维度异常项 | 数据检查 |
| A4 | 对象检索子页表格展示 name/域/lifecycle_state/认知关系/供给业务能力/来源 | 数据检查 |
| A5 | 搜索框可过滤当前子页索引 | 交互检查 |
| A6 | lifecycle_state 下拉筛选（仅对象子页）生效 | 交互检查 |
| A7 | 点击对象行跳转到 T-001 Entity Workbench | 路由检查 |
| A8 | 关系子页有 [+ 创建关系] 按钮，打开创建 Modal | 交互检查 |
| A9 | 创建关系 Modal 含基数选择，选 N:M 展开额外配置区 | 交互检查 |
| A10 | N:M 人工声明模式支持 CSV 拖拽上传 + 校验预览 | 交互检查 |
| A11 | 点击关系行展开 inline 详情面板 | 交互检查 |
| A12 | 1:N 关系详情展示二部图（源节点-连线-目标节点） | 视觉检查 |
| A13 | N:M 关系详情展示数据表含关系属性列+来源标记+置信度 | 数据检查 |
| A14 | N:M 数据表顶部有来源统计标签（CSV/推断/FK 条数） | 视觉检查 |
| A15 | ⚙管理域打开弹窗，可新增/重命名/删除域 | 交互检查 |
| A16 | 删除域弹出确认，说明N个对象将变未分组 | 文案检查 |
| A17 | 版图左栏切换不触发页面跳转（SPA内切换） | 交互检查 |
| A18 | 术语子页只展示/编辑词条、解释、来源，不出现关联对象/别名/RAG 状态字段 | 文案检查 |
| A19 | 点击术语行展开词条编辑面板，可保存解释口径 | 交互检查 |
| A20 | 术语编辑中的 AI 能力按钮叫“润色”，只产出建议，需用户采纳 | 交互检查 |
| A21 | 已保存词条提供“停用”而非删除；草稿词条才允许“删除草稿” | 交互/文案检查 |
