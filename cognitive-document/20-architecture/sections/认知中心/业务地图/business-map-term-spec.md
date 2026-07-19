# T-005E 业务版图 · 术语

> Status: **retired**（2026-06-26 知识建模移除术语入口，mock 删除；术语改由源域术语库 T-029 承载，详见 `architecture/20-architecture/sections/知识平台/本体契约/术语库整改.md`）
> Owner: PLM → Web + Backend
> Route: `/cognitive/business-map#terms`
> Mock: ~~`business-map-term.html`~~ 已删除

---

## Goal

术语子页统一承载运行时可识别的词汇类对象：业务词汇、业务领域、属性别名、系统元词、操作元词。Phase 1 只允许在本页维护业务词汇和业务领域；属性别名、系统元词、操作元词只读展示，避免业务用户看到模型/YAML 契约细节。

## Scope In

- 左栏两字菜单「术语」对应的业务版图子页。
- 五个分类 tab：业务词汇、业务领域、属性别名、系统元词、操作元词。
- 顶部搜索只过滤当前分类，不做跨分类汇总页。
- 业务词汇列表、解释口径、全局标签展示。
- 新增业务词汇抽屉：词汇名称、解释口径、全局标签、AI 润色建议、草稿/启用保存。
- 业务词汇全局标签按别名维护体验处理，每个词汇最多 10 个标签。
- 业务领域列表、说明、绑定对象展示。
- 新增业务领域抽屉：领域名称、领域说明、绑定已有对象。
- 属性别名只读展示对象和属性的别名集合。
- 系统元词、操作元词只读展示。

## Scope Out

- 不维护 `source_label`，页面不出现「来源」字段。
- 不把业务词汇默认标成「人工维护」或制度类来源。
- 不在术语页新建对象、属性、关系或操作定义。
- 不在属性别名区域显示 `EntityTypeDef.*`、`SemanticDef.*` 等 YAML/模型契约文本。
- 不提供属性别名区域第二个搜索框；只保留顶部当前分类搜索。
- 不做五类词汇的全局汇总列表。
- 不暴露 RAG 技术状态或索引投影过程。
- AI 只做表达润色，不校准事实。

## ASCII UX

```text
业务版图 / 术语                                  [+ 新增业务词汇]

统一查看运行时可识别的业务词、属性别名、系统元词和操作元词。

[业务词汇 12] [业务领域 5] [属性别名 18] [系统元词 8] [操作元词 64]
[搜索当前分类...]

业务词汇：
┌ 反馈率                              业务词汇 ┐
│ 已反馈节点数 / 应反馈节点数，用于衡量任务响应及时程度。 │
│ 标签：督办 / 办理 / 指标 / 参与 RAG                  │
│ [编辑口径]                                           │
└────────────────────────────────────┘
┌ 交账                                业务词汇 ┐
│ 责任单位提交办理结果、佐证材料或阶段性说明。             │
│ 标签：督办 / 复核 / 办理闭环                         │
└────────────────────────────────────┘

新增业务词汇抽屉：
词汇名称    [交账]
解释口径    [责任单位提交办理结果、佐证材料或阶段性说明...]
全局标签    [督办 ×] [办理 ×] [复核 ×] [输入标签后回车]
AI 润色建议  [采纳建议] [重新润色]
[取消] [存为草稿] [保存并启用]

业务领域：
┌ 督办管理                            业务领域 ┐
│ 围绕任务下发、办理反馈、进展复核和销号闭环形成的业务板块。 │
│ 绑定对象：Task / Feedback / Org                     │
│ [编辑领域]                                           │
└────────────────────────────────────┘

新增业务领域抽屉：
领域名称    [督办管理]
领域说明    [围绕任务下发、办理反馈、进展复核...]
绑定对象    [Task 任务 ×] [Feedback 反馈 ×] [Org 责任单位 ×]
            [搜索并添加已存在对象]
[取消] [保存领域]

属性别名：
Task 任务                         [4 个对象别名]
别名：工单 / 待办 / 督办事项 / 审核任务
  TASK_NAME 任务名称              [3 个属性别名]
  别名：任务标题 / 事项名称 / 督办标题
  STATUS0 任务状态                [3 个属性别名]
  别名：办理状态 / 流转状态 / 任务进展

系统元词 / 操作元词：
只读卡片展示，不提供新增入口。
```

## Data Binding

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 分类统计 | kind, count | GET /api/cognitive/vocabulary/summary | 1 |
| 当前分类列表 | kind, items[] | GET /api/cognitive/vocabulary?kind={kind} | 1 |
| 业务词汇列表 | id, term, definition, tags[], status | GET /api/cognitive/terms | 1 |
| 新增业务词汇 | term, definition, tags[], status | POST /api/cognitive/terms | 1 |
| 保存业务词汇 | term?, definition?, tags?, status? | PATCH /api/cognitive/terms/{id} | 1 |
| 业务词汇润色 | term, definition | POST /api/cognitive/terms/polish | 1 |
| 业务领域列表 | id, name, description, entity_type_ids[] | GET /api/cognitive/business-domains | 1 |
| 新增业务领域 | name, description, entity_type_ids[] | POST /api/cognitive/business-domains | 1 |
| 保存业务领域 | name?, description?, entity_type_ids? | PATCH /api/cognitive/business-domains/{id} | 1 |
| 属性别名 | entity_type_id, entity_aliases[], properties[].aliases[] | GET /api/cognitive/vocabulary/domain-model-aliases | 1 read-only |
| 系统元词 | key, label, aliases[] | GET /api/cognitive/vocabulary/sys-meta-glossary | 1 read-only |
| 操作元词 | key, label, meaning | GET /api/cognitive/vocabulary/operation-keys | 1 read-only |

## UI Copy Translation

| 系统字段 / 契约 | UI 文案 |
|---|---|
| GlossaryTerm | 业务词汇 |
| BusinessDomain | 业务领域 |
| DomainModelAliases | 属性别名 |
| SysMetaGlossary | 系统元词 |
| OperationKeys | 操作元词 |
| term | 词汇名称 |
| definition | 解释口径 |
| tags | 全局标签 |
| entity_type_ids | 绑定对象 |
| polish | AI 润色 |
| draft | 草稿 |
| active | 启用 |
| disabled | 停用 |

## State Matrix

| 状态 | 触发 | UI |
|---|---|---|
| Loading | 进入术语子页 | 当前分类 skeleton |
| ReadyBusinessGlossary | 默认进入业务词汇 | 只显示业务词汇卡片，按钮为「新增业务词汇」 |
| ReadyBusinessDomain | 点击业务领域 | 只显示业务领域卡片，按钮为「新增业务领域」 |
| ReadyReadonlyKind | 点击属性别名/系统元词/操作元词 | 只显示当前只读分类，隐藏新增按钮 |
| Filtered | 输入顶部搜索 | 只过滤当前分类，不展示其他分类 |
| NewGlossary | 点击新增业务词汇 | 打开业务词汇抽屉 |
| NewDomain | 点击新增业务领域 | 打开业务领域抽屉 |
| TagEditing | 编辑全局标签 | chip 增删，最多 10 个 |
| Polishing | 点击重新润色 | 显示润色建议生成中 |
| Polished | 润色成功 | 展示建议，用户采纳后才进入解释口径 |
| SaveDraft | 点击存为草稿 | 保存 status=draft |
| SaveActive | 点击保存并启用 | 保存 status=active |
| Error | API 失败 | 当前抽屉或列表内错误提示 |

## Red Lines

1. 菜单只叫「术语」，保持两字命名。
2. 分类名使用：业务词汇、业务领域、属性别名、系统元词、操作元词。
3. 业务词汇新增按钮必须叫「新增业务词汇」。
4. 业务领域新增按钮必须叫「新增业务领域」。
5. 业务词汇不显示、不提交、不默认任何「来源」字段。
6. 业务词汇全局标签最多 10 个，体验按别名 chip 维护。
7. 属性别名只读；本页不新增、不编辑对象/属性别名。
8. 属性别名区域不显示 `EntityTypeDef.*`、`SemanticDef.*` 等契约/YAML 文本。
9. 属性别名区域不放第二个搜索框。
10. 顶部搜索只过滤当前分类，不做汇总页。
11. 系统元词和操作元词只读，不提供新增入口。
12. AI 能力叫「润色」，只改表达，不校准事实。
13. Phase 1 不要求展示后端未供字段；未供能力必须降为 Phase 2。

## Web Tasks

- 更新 `business-map-term.html` 为五分类术语页。
- 实现 tab scoped filtering：每次只显示当前分类卡片。
- 顶部搜索框只过滤当前分类。
- 业务词汇 tab 显示「新增业务词汇」按钮。
- 业务领域 tab 显示「新增业务领域」按钮。
- 属性别名、系统元词、操作元词 tab 隐藏新增按钮。
- 业务词汇抽屉渲染词汇名称、解释口径、全局标签、AI 润色建议、草稿/启用保存。
- 业务领域抽屉渲染领域名称、领域说明、绑定已有对象。
- 属性别名卡片只展示业务可读名称和别名，不展示模型契约标识。
- 页面不得出现「来源」「人工维护」「督查制度」作为业务词汇字段。

## Backend Tasks
> 所有列表接口遵循分页规范：`architecture/30-interface/pagination.md`
> 请求参数：`?page=1&page_size=20&sort_by=...&sort_order=desc`
> 响应结构：`{ data: [...], pagination: { page, page_size, total, total_pages, has_next, has_prev } }`


```http
GET /api/cognitive/vocabulary/summary
→ [{kind, count}]

GET /api/cognitive/vocabulary?kind=business_glossary
→ [{id, term, definition, tags, status, updated_at}]

GET /api/cognitive/vocabulary?kind=business_domain
→ [{id, name, description, entity_type_ids, entity_type_labels, updated_at}]

GET /api/cognitive/vocabulary?kind=domain_model
→ [{entity_type_id, entity_label, entity_aliases, properties: [{property_id, property_label, aliases}]}]

GET /api/cognitive/vocabulary?kind=sys_meta_glossary
→ [{key, label, aliases}]

GET /api/cognitive/vocabulary?kind=operation_keys
→ [{key, label, meaning}]

GET /api/cognitive/terms
→ [{id, term, definition, tags, status, updated_at}]

POST /api/cognitive/terms
← {term, definition, tags, status?: "draft"|"active"}
→ {id, term, definition, tags, status, updated_at}

PATCH /api/cognitive/terms/{id}
← {term?, definition?, tags?, status?}
→ {id, term, definition, tags, status, updated_at}

POST /api/cognitive/terms/polish
← {term, definition}
→ {suggested_definition}

GET /api/cognitive/business-domains
→ [{id, name, description, entity_type_ids, entity_type_labels, updated_at}]

POST /api/cognitive/business-domains
← {name, description, entity_type_ids}
→ {id, name, description, entity_type_ids, updated_at}

PATCH /api/cognitive/business-domains/{id}
← {name?, description?, entity_type_ids?}
→ {id, name, description, entity_type_ids, updated_at}
```

## Acceptance

| # | 验收条件 | 验证 |
|---|---|---|
| A1 | 左栏「术语」高亮，页面标题为业务版图 / 术语 | 视觉 |
| A2 | tab 文案为业务词汇、业务领域、属性别名、系统元词、操作元词 | 文案 |
| A3 | 默认只展示业务词汇，不展示其他分类卡片 | 交互 |
| A4 | 顶部搜索只过滤当前分类 | 交互 |
| A5 | 业务词汇按钮为「新增业务词汇」 | 文案 |
| A6 | 业务词汇新增抽屉不出现「来源」「人工维护」「督查制度」字段 | 文案 |
| A7 | 业务词汇全局标签以 chip 维护，并标明最多 10 个 | 视觉 / 文案 |
| A8 | 业务领域按钮为「新增业务领域」 | 文案 |
| A9 | 业务领域新增只绑定已有对象，不新建对象 | 文案 |
| A10 | 属性别名页没有第二个搜索框 | 视觉 |
| A11 | 属性别名页不显示 `EntityTypeDef.*`、`SemanticDef.*` 等契约/YAML 文本 | 文案 |
| A12 | 系统元词、操作元词只读且不显示新增按钮 | 交互 |
| A13 | AI 润色建议需用户采纳才进入解释口径 | 交互 |
