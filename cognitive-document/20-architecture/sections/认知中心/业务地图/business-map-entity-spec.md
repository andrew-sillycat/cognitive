# T-005A 业务版图 · 对象

> Status: draft
> Owner: PLM → Web + Backend
> Route: `/cognitive/business-map#entities`
> Mock: `business-map-entity.html`

---

## Goal

对象子页是业务版图中的 EntityType 检索与入口页，帮助 FDE 查看业务对象覆盖情况、类型成熟度和业务能力供给情况，并进入单个对象工作台。

## Scope In

- 两字左栏命名中对应「对象」子页
- 搜索对象名称
- 按认知域筛选
- 按 `lifecycle_state` 筛选
- 按业务能力供给筛选
- 类型成熟度总览：Experimental / Active / Deprecated
- 对象索引表
- 展示对象、域、生命周期、认知/关系、供给业务能力、来源
- 来源列按 `source_labels[]` 展示多个数据源；多个来源用 tag 并排呈现
- 创建对象入口：只创建对象壳（对象 Key、中文名、主键、主键类型、主键中文名、主键描述、认知域、业务描述、可选对象/主键同义词）
- 创建后进入 Entity Workbench 继续补充数据源、字段映射、认知定义和关系配置

## Scope Out

- 对象详情编辑（在 Entity Workbench）
- 对象同义词编辑（在 Entity Workbench Header）
- 实例业务状态管理（实例级 `business_state`）
- 术语解释维护（在「术语」子页）
- 图谱视图

## ASCII UX

```text
业务版图 / 对象

对象定义业务世界的本源。
这里管理 EntityType 级成熟度；实例业务阶段由 business_state 表达。

[实验中 Experimental 3 · 仅 FDE/开发者可见]
[正式可用 Active 6 · 可查询、可建依赖]
[已废弃 Deprecated 1 · 冻结并提示迁移]

[搜索对象名称...] [域: 全部 ▾] [生命周期: 全部 ▾] [能力供给: 全部 ▾] [+ 创建对象]

对象              域        生命周期        认知/关系   供给业务能力              来源
任务 Task         督办管理  Active          38 / 6      风险评估 / 进度总览      督查编码系统 / 营商平台任务库
反馈 Feedback     督办管理  Active          24 / 4      质量审核                  督查编码系统 / 反馈附件表
复核记录          审核      Experimental    9 / 1       待补逻辑                  督查编码系统
附件 Attachment   资产      Deprecated      10 / 2      迁移中                    —
```

## 创建对象 ASCII UX

```text
┌──────────────────────────────────────────────────────────────────────┐
│ ← 返回对象列表                                                        │
│                                                                      │
│ 创建对象                                                             │
│ 先创建业务世界中的一个对象入口，并定义它用什么主键聚合同一实例。     │
│ 数据接入、字段映射、认知定义、关系配置，进入对象详情页后逐步补齐。     │
│                                                                      │
│ 基本信息                                                             │
│ ┌──────────────────────────────────────────────────────────────────┐ │
│ │ 对象 *                         中文名 *                           │ │
│ │ [ UnitHolder____________ ]      [ 责任单位__________________ ]     │ │
│ │                                                                  │ │
│ │ 业务领域                                                          │ │
│ │ [ 督办管理 ▾ ]                                                    │ │
│ │                                                                  │ │
│ │ 对象别名 / 同义词（可选）                                         │ │
│ │ [ 主办单位 ] [ 承办单位 ] [ 责任部门 ] [ 输入后回车添加... ]       │ │
│ │                                                                  │ │
│ │ 对象描述 *                                                        │ │
│ │ [ 这个对象在业务世界中代表什么？______________________________ ]   │ │
│ └──────────────────────────────────────────────────────────────────┘ │
│                                                                      │
│ 主键信息                                                             │
│ ┌──────────────────────────────────────────────────────────────────┐ │
│ │ 主键 *              主键名称 *             主键类型 *              │ │
│ │ [ unit_code____ ]   [ 责任单位编码____ ]   [ string ▾ ]            │ │
│ │                                                                  │ │
│ │ 主键别名 / 同义词（可选）                                         │ │
│ │ [ 单位编码 ] [ 组织代码 ] [ 责任单位ID ] [ 输入后回车添加... ]     │ │
│ │                                                                  │ │
│ │ 业务描述 *                                                        │ │
│ │ [ 用于聚合同一个责任单位在不同系统、表或文件中的实例记录... ]      │ │
│ └──────────────────────────────────────────────────────────────────┘ │
│                                                                      │
│ 提醒：主键先在创建页定义；数据源字段到该主键的映射在详情页配置。     │
│                                                                      │
│ 创建后可在对象详情页继续补充：                                        │
│   ○ 数据源   ○ 字段映射   ○ 认知定义   ○ 关系配置                    │
│                                                                      │
│ 创建页回答：这个对象叫什么、代表什么、用哪个主键聚合实例。             │
│ 详情页回答：数据从哪里来、字段如何映射到主键、有哪些认知和关系。       │
│                                                                      │
│                                      [取消] [创建并进入详情补充]       │
└──────────────────────────────────────────────────────────────────────┘
```


| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| Experimental 数 | summary.lifecycle.experimental | GET /api/cognitive/entity-types/summary | 1 |
| Active 数 | summary.lifecycle.active | 同上 | 1 |
| Deprecated 数 | summary.lifecycle.deprecated | 同上 | 1 |
| 对象列表（分页） | data[], pagination | GET /api/cognitive/entity-types?page=1&page_size=20&sort_by=updated_at&sort_order=desc | 1 |
| 对象名称 | label, id | 同上 → data[].label | 1 |
| 域 | domain | 同上 → data[].domain | 1 |
| 生命周期 | lifecycle_state | 同上 → data[].lifecycle_state | 1 |
| 认知数 | property_count | 同上 → data[].property_count | 1 |
| 关系数 | relation_count | 同上 → data[].relation_count | 1 |
| 供给业务能力 | capability_refs[] | 同上 → data[].capability_refs[] | 1 |
| 来源 | source_labels[] | 同上 → data[].source_labels[] | 1 |
| 分页控件 | pagination.page / page_size / total / total_pages | 同上 → pagination | 1 |
| 过滤：域 | domain | 查询参数 filter[domain]=xxx | 1 |
| 过滤：生命周期 | lifecycle_state | 查询参数 filter[lifecycle_state]=Active | 1 |
| 过滤：能力供给 | capability_status | 查询参数 filter[capability_status]=supplied | 1 |
| 搜索 | keyword | 查询参数 q=xxx | 1 |

### 创建对象

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 创建对象 | key, label, domain?, description, synonyms[]?, primary_key: {key, label, type, description, synonyms[]?}, lifecycle_state(default=Experimental) | POST /api/cognitive/entity-types | 1 |
| 创建后跳转 | id/key | POST 返回对象标识，跳转 Entity Workbench | 1 |
| 数据源接入 | data_sources[] | Entity Workbench 详情页治理 | Phase 1 / 详情页 |
| 字段映射 | identity_field, source_field_mapping | Entity Workbench 详情页随数据源配置 | Phase 1 / 详情页 |

## UI Copy Translation

| 系统字段 | UI 文案 |
|---|---|
| EntityType | 对象 |
| lifecycle_state | 生命周期 |
| Experimental | Experimental / 试验中 |
| Active | Active / 正式可用 |
| Deprecated | Deprecated / 已废弃 |
| property_count | 认知 |
| relation_count | 关系 |
| capability_refs | 供给业务能力 |
| Object Shell | 业务对象壳 |
| EntityType.key | 对象 Key |
| EntityType.label | 中文名 |
| EntityType.description | 业务描述 |
| EntityType.primary_key.key | 主键 |
| EntityType.primary_key.label | 主键名称 |
| EntityType.primary_key.type | 主键类型 |
| EntityType.primary_key.synonyms | 主键别名 / 同义词 |
| EntityType.synonyms | 别名 / 同义词 |
| identity_field | 来源字段映射 |

## Lifecycle Semantics

| lifecycle_state | 类型级语义 | 可见性 / 依赖规则 |
|---|---|---|
| Experimental | 试验中，定义可能变化 | 开发者/FDE 可见，不出现在终端用户界面 |
| Active | 生产可用，定义稳定 | 正式可查询，可新建依赖，可供业务能力使用 |
| Deprecated | 废弃，不再推荐使用 | 冻结，警告现有依赖方迁移，不允许新建依赖 |

### 迁移映射

| 原 quality_state | 新 lifecycle_state |
|---|---|
| unverified | Experimental |
| verified | Active |
| rejected | Deprecated |

### 类型级 / 实例级分层

```text
EntityType.lifecycle_state
  管类型成熟度：是否可见、是否可依赖、是否可供业务能力使用。

Entity.business_state
  管实例业务阶段：由业务定义枚举表达，例如未下发 / 执行中 / 已催办 / 已逾期 / 已办结。
```

两层不得混用。`lifecycle_state` 不表达某个任务是否逾期，`business_state` 不表达 Task 这个对象类型是否生产可用。

## State Matrix

| 状态 | 触发 | UI |
|---|---|---|
| Loading | 进入对象子页 | 指标和表格 skeleton |
| Ready | API 成功 | 展示生命周期总览和对象索引表 |
| Filtered | 搜索/筛选 | 表格行过滤，指标保持全局口径 |
| Empty | 无匹配对象 | 展示空态「没有匹配对象」 |
| Error | API 失败 | 展示错误提示，可重试 |
| Navigate | 点击对象行 | 跳转 `/cognitive/map/entity/:entityType` |

## Red Lines

1. 对象子页只做索引入口，不做详情编辑。
2. 产品文案使用「对象」，技术契约可保留 EntityType。
3. 「认知」不叫「属性」。
4. 类型成熟度只使用 `lifecycle_state: Experimental | Active | Deprecated`。
5. 不再使用 `quality_state: unverified | verified | rejected` 作为产品或契约字段。
6. `lifecycle_state` 只属于 EntityType 级别，不属于实例级别。
7. 实例级只使用 `business_state`，且枚举由业务对象定义。
8. Deprecated 对象必须显示冻结/迁移提示，不允许新建依赖。
9. Experimental 对象不得进入终端用户界面。
10. 术语解释不在对象子页维护。
11. 行点击进入 Entity Workbench，不展开 inline 详情。
12. 创建对象入口跳转 `create-entity.html` 或对应路由。
13. 创建对象页只创建对象壳，不接入数据源、不配置来源字段映射、不治理认知定义、不配置关系。
14. 创建页必须定义主键，因为对象本质是多源信息聚合；来源字段到主键的映射进入 Entity Workbench 详情页配置。
15. 创建成功后进入 Entity Workbench，继续补充数据源、字段映射、认知定义和关系配置。

## Web Tasks

- 刷新 `business-map-entity.html` 子 mock。
- 保持业务版图全局侧栏 + 左栏视觉一致。
- 渲染生命周期总览、对象筛选行和索引表。
- 生命周期总览卡片压缩为两行：第一行中文状态 + 英文码，第二行数量 + 短说明。
- 新增 `lifecycle_state` 筛选。
- 新增「供给业务能力」列，展示对象被哪些业务能力使用或缺什么。
- 来源列使用 `source_labels[]`，多个数据源必须全部展示，不能压缩成单个来源。
- 对 Deprecated 显示冻结/迁移提示。
- 点击对象行跳转 `entity-workbench.html`。
- 点击「+ 创建对象」跳转 `create-entity.html`。
- `create-entity.html` 只展示两个框：
  - 基本信息：对象、中文名、业务领域、对象别名/同义词、对象描述。
  - 主键信息：主键、主键名称、主键类型、主键别名/同义词、业务描述。
- 创建页底部必须说明：创建页回答对象叫什么、代表什么、用哪个主键聚合实例；详情页回答数据从哪里来、字段如何映射到主键、有哪些认知和关系。
- 创建页不得出现生命周期选择、数据源画布、字段映射画布、认知治理表、文件资产配置、关系配置。
- 创建提交按钮文案使用「创建并进入详情补充」，成功后跳转 Entity Workbench。

## Backend Tasks

> 分页规范详见 `architecture/30-interface/pagination.md`，所有列表接口必须遵守。

```http
GET /api/cognitive/entity-types/summary
→ {
  lifecycle: {
    experimental: 3,
    active: 6,
    deprecated: 1
  }
}
```

```http
GET /api/cognitive/entity-types
  ?page=1
  &page_size=20              # 枚举：10 / 20 / 50
  &sort_by=updated_at        # 可选：label / domain / lifecycle_state / updated_at
  &sort_order=desc
  &filter[domain]=督办管理   # 可选
  &filter[lifecycle_state]=Active  # 可选：Experimental / Active / Deprecated
  &filter[capability_status]=supplied  # 可选：supplied / missing / partial
  &q=任务                    # 可选：模糊搜索对象名称

→ {
  data: [{
    id,
    label,
    domain,
    lifecycle_state,
    property_count,
    relation_count,
    capability_refs: [{id, label, status}],
    source_labels: [string],
    updated_at
  }],
  pagination: {
    page: 1,
    page_size: 20,
    total: 10432,
    total_pages: 522,
    has_next: true,
    has_prev: false
  }
}
```

```http
POST /api/cognitive/entity-types
body: { key, label, domain?, description, synonyms[]?, primary_key: {key, label, type, description, synonyms[]?}, lifecycle_state(default=Experimental) }
→ { id, key, label }
```

### Migration

- 将 EntityType 级 `quality_state` 替换为 `lifecycle_state`。
- 数据迁移：`unverified → Experimental`，`verified → Active`，`rejected → Deprecated`。
- 保留实例级 `business_state`，不参与上述迁移。
- 原 `GET /api/cognitive/home-twin` 不再用于对象列表，改为专用列表接口。

## Acceptance

| # | 验收条件 | 验证 |
|---|---|---|
| A1 | 左栏「对象」高亮 | 视觉 |
| A2 | 顶部展示「实验中 / 正式可用 / 已废弃」三档统计，卡片高度压缩为两行 | 数据/视觉 |
| A3 | 表格展示对象/域/生命周期/认知关系/供给业务能力/来源 | 数据 |
| A3.1 | 对象接入多个数据源时，来源列展示 `source_labels[]` 全量来源 tag，不只显示第一个来源 | 数据/视觉 |
| A4 | 生命周期筛选生效 | 交互 |
| A5 | Deprecated 对象显示冻结/迁移语义 | 视觉 |
| A6 | 页面不出现 `quality_state`、unverified、verified、rejected | 文案/契约 |
| A7 | 页面明确 `lifecycle_state` 是类型级，`business_state` 是实例级 | 文案 |
| A8 | Experimental 不作为终端用户可见对象呈现 | 逻辑 |
| A9 | 点击对象行进入 Entity Workbench | 路由 |
| A10 | 页面不出现「属性」作为业务文案 | 文案 |
| A11 | 创建对象页只包含两个框：基本信息（对象、中文名、业务领域、对象别名/同义词、对象描述）和主键信息（主键、主键名称、主键类型、主键别名/同义词、业务描述） | 视觉/文案 |
| A12 | 创建对象页底部明确说明创建页/详情页分别回答什么问题 | 文案 |
| A13 | 创建对象页不出现生命周期选择、数据源画布、字段映射画布、认知治理表、文件资产配置、关系配置 | 视觉 |
| A14 | 创建提交按钮为「创建并进入详情补充」，成功后进入 Entity Workbench | 交互/路由 |
