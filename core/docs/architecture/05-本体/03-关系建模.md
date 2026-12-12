# T-005B 业务版图 · 关系

> Status: draft
> Owner: PLM → Web + Backend
> Route: `/cognitive/business-map#relations`
> Mock: `business-map-relation.html`

---

## Goal

关系子页管理业务对象之间的连接定义，提供关系列表、关系详情查看和创建关系入口。

## Scope In

- 两字左栏命名中对应「关系」子页
- 关系搜索
- 发现模式筛选
- 关系索引表
- inline 关系详情面板
- 创建关系 Modal
- N:M 关系实例来源配置

## Scope Out

- 对象定义编辑
- 术语解释维护
- 图谱全景编辑
- 关系实例全量数据治理

## ASCII UX

```text
业务版图 / 关系

[搜索关系...] [发现模式: 全部 ▾]                         [+ 创建关系]

关系          源 → 目标            基数    发现模式    实例数   标记
包含          专项 → 任务           1:N     declared    48
分配给        任务 → 责任单位       1:N     declared    127      timeline
复核          反馈 → 复核记录       1:N     declared    31
诊治          医生 → 患者           M:N     declared    1,247    中间表
标签关联      文章 → 标签           M:N     learned     3,820    中间表

──────────────────────────────────────────────────────────────────────

点击关系行展开详情面板，根据基数类型分别展示：

── 1:N / N:1 ──────────────────────────────────────────────────────────

  专项 ──[包含]──→ 任务
  SpecialItem.GUID0 → Task.ITEM_GUID · FK 在右边 · 1:N

  连接键       SpecialItem.GUID0 → Task.ITEM_GUID
  描述         专项包含多个任务，任务通过外键字段归属于某个专项
  AI 用途      任务归属推断 · 专项完成度计算
  发现模式     declared
  Timeline     否
  实例数       48

── 1:N + timeline ──────────────────────────────────────────────────────

  任务 ──[分配给]──→ 责任单位
  Task.GUID0 → UnitHolder.TASK_GUID · FK 在右边 · 1:N · timeline

  关系属性 Schema
  属性名          中文名       类型     枚举
  role            责任角色     enum     主办 / 协办
  effective_from  生效时间     date
  effective_to    失效时间     date

  实例采样（前 3 条 / 共 127）
  源实例       目标实例         role   effective_from
  企业开办     区市场监管局     主办   2026-04-16
  企业开办     区行政审批局     协办   2026-06-01
  涉企平台     区发改委         主办   2026-04-16

── M:N（中间实体）────────────────────────────────────────────────────

  医生 ←─[就诊记录]─→ 患者
  M:N · 中间实体承载

  ┌─ 中间实体：VisitRecord · 就诊记录 ────────────────────┐
  │ 左 FK:  VisitRecord.doctor_id → Doctor.id              │
  │ 右 FK:  VisitRecord.patient_id → Patient.id           │
  │ 属性:   就诊日期、诊断编码、状态                        │
  │ 实例:   1,247 条                                       │
  └────────────────────────────────────────────────────────┘

  关系属性 Schema（中间实体字段）
  属性名          中文名       类型     枚举
  visit_date      就诊日期     date
  diagnosis_code  诊断编码     string
  status          状态         enum     已完成 / 进行中 / 取消

  实例采样（前 3 条 / 共 1,247）
  源实例            目标实例          visit_date   diagnosis_code  status
  DOC001 张医生     PAT102 李患者     2026-06-01   J06.9           已完成
  DOC001 张医生     PAT203 王患者     2026-06-03   K21.0           已完成
  DOC008 赵医生     PAT102 李患者     2026-06-04   J06.9           进行中

── M:N（dataset 导入）────────────────────────────────────────────────

  文章 ←─[dataset]─→ 标签
  M:N · dataset 导入

  ┌─ Dataset：article_tag_mapping.csv ─────────────────────┐
  │ 左列:  article_id → Article.id                          │
  │ 右列:  tag_id → Tag.id                                  │
  │ 行数:  3,820 条                                         │
  └─────────────────────────────────────────────────────────┘

  关系属性 Schema
  属性名      中文名     类型     枚举
  confidence  置信度     float    0~1
  source      标注来源   enum     人工 / AI
```

## Data Binding

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 关系列表 | relation_type, label, source, target, cardinality, discovery_mode, instance_count, timeline | GET /api/cognitive/relations | 1 |
| 关系详情 | connection_key, description, ai_usage, structural_source, timeline, instance_count | GET /api/cognitive/relations/{id} | 1 |
| 关系属性 Schema | properties_schema[] (name, label, type, values) | GET /api/cognitive/relations/{id} → properties_schema | 1 |
| M:N 中间实体 | bridge_entity, bridge_label, left_fk, right_fk, bridge_props[], instance_count | GET /api/cognitive/relations/{id} → structural.bridge | 1 |
| M:N dataset | dataset_name, left_col, right_col, row_count | GET /api/cognitive/relations/{id} → structural.dataset | 1 |
| 实例采样 | items[] (source_instance, target_instance, properties, discovery_mode, confidence) | GET /api/cognitive/relations/{id}/instances?limit=5 | 1 |
| 创建关系 | 表单 payload | POST /api/cognitive/relations | 1 |

## UI Copy Translation

| 系统字段 | UI 文案 |
|---|---|
| Relation | 关系 |
| relation_type | 关系名 |
| cardinality | 基数 |
| discovery_mode | 发现模式 |
| ai_usage | AI 用途 |
| connection_key | 连接键 |

## State Matrix

| 状态 | 触发 | UI |
|---|---|---|
| Loading | 进入关系子页 | 表格 skeleton |
| Ready | API 成功 | 关系列表 |
| Filtered | 搜索/筛选 | 表格行过滤 |
| Detail | 点击关系行 | 展开 inline 详情 |
| Create-Modal | 点击创建关系 | 打开 Modal |
| NM-Mode | 选择 N:M | 展开来源模式与关系属性 |
| Error | API 失败 | 错误提示 |

## Red Lines

1. 创建关系 Modal 与 Entity Workbench 中的关系 Modal 保持结构一致。
2. N:M 必须展示来源模式：中间实体 / dataset 导入。
3. M:N 中间实体详情必须展示中间表名、两端 FK、中间表属性和实例数量。
4. M:N dataset 详情必须展示 dataset 名称、左右列名和行数。
5. 关系预览信息量必须与创建时一致：基数、timeline、结构来源、属性 Schema、实例采样。
6. 关系别名/同义词归关系编辑，不归术语页。
7. 关系页不维护术语解释。
8. timeline 标记必须在列表和详情中可见。

## Web Tasks

- 新建 `business-map-relation.html` 子 mock。
- 渲染关系筛选行、索引表、详情面板。
- 创建关系 Modal 包含源对象、关系名、别名、目标对象、基数、连接键、描述、AI 用途。
- N:M 选择时展开来源模式和关系属性配置。

## Backend Tasks
> 所有列表接口遵循分页规范：`architecture/30-interface/pagination.md`
> 请求参数：`?page=1&page_size=20&sort_by=...&sort_order=desc`
> 响应结构：`{ data: [...], pagination: { page, page_size, total, total_pages, has_next, has_prev } }`


```http
GET /api/cognitive/relations
→ [{id, relation_type, label, source, target, cardinality, discovery_mode, instance_count, timeline}]

GET /api/cognitive/relations/{id}
→ {id, relation_type, label, source, target, cardinality, connection_key, description, ai_usage, timeline, instance_count, structural_source, properties_schema[]}

GET /api/cognitive/relations/{id}/instances?limit=20&offset=0
→ {total, items: [{source_instance, target_instance, properties, discovery_mode, confidence, source_ref}]}

POST /api/cognitive/relations
← {relation_type, source_entity, target_entity, cardinality, connection_key, description, ai_usage, nm_mode?, properties_schema[]?}
```

## Acceptance

| # | 验收条件 | 验证 |
|---|---|---|
| A1 | 左栏「关系」高亮 | 视觉 |
| A2 | 关系表展示关系/源目标/基数/发现模式/实例数/标记（timeline、中间表） | 数据 |
| A3 | 点击关系行展开详情面板 | 交互 |
| A4 | 1:N 详情展示 FK 连接键、描述、AI 用途、Timeline 状态 | 数据 |
| A5 | 1:N + timeline 关系展示关系属性 Schema 和实例采样（含属性值） | 数据 |
| A6 | M:N 中间实体展示中间表名、两端 FK、中间表属性、实例数量 | 数据 |
| A7 | M:N dataset 展示 dataset 名称、左右列名、行数 | 数据 |
| A8 | 实例采样展示源实例、目标实例和关系属性值 | 数据 |
| A9 | 创建关系按钮可打开 create-relation 页 | 交互 |
| A10 | 预览信息量不少于创建时填写的字段 | 对比检查 |
