# T-005F 业务版图 · 业务能力

> Status: draft
> Owner: PLM → Web + Backend
> Route: `/cognitive/business-map#capabilities`
> Mock: `business-map-capability.html`

---

## Goal

业务能力子页是 GraphSkill / capability runtime 的只读验证页，用来检查一个业务能力是否能完整串起：自然语言触发词、目标对象、可见上下文、确定性统计、LLM 归因判断、输出校验、输出 schema、证据要求和 propose-only 行动出口。

它不是能力编辑器，也不是执行控制台。Phase 1 只验证已加载能力的规格是否可被产品理解和验收，并明确表达：能算的先算，需要业务理解和归因判断的部分才交给 LLM。

## Scope In

- 两字左栏命名之外新增「业务能力」入口
- 业务能力列表卡片
- 单个能力只读详情
- 展示 triggers、target object、context_view、steps、output schema、evidence、governance
- 展示能力关联的对象、属性、关系中英映射：中文名 + 英文 key 必须同时出现
- 展示 `context_view.objects` / `context_view.relations`，说明能力运行前可自动加载的对象认知和关系
- 区分 `logic_eval`、`llm_eval` 与 `validate`
- 将 `logic_eval` 产品化表达为「确定性统计 / 规则计算」
- 将 `llm_eval` 产品化表达为「归因判断 / 建议生成」
- 将 `validate` 产品化表达为「输出校验 / 证据校验」
- 显示 `governance.mode=propose_only` 与 `confirm_action`
- 显示证据要求 `evidence=required`

## Scope Out

- 不编辑 capability YAML / runtime spec
- 不执行能力
- 不做触发词测试
- 不自动写回
- 不在此页配置模型、SkillRunner 或推理节点
- 不替代推理中心 / 智能底座的运行监控
- 不把 `llm_eval.prompt` 做成可编辑提示词入口

## ASCII UX

```text
业务版图 / 业务能力  对象 10  关系 10  逻辑 4  行动 3  术语 18  业务能力 3      [只读验证]

业务能力验证触发词、目标对象、可见上下文、确定性统计、LLM 判断、输出校验、证据和行动出口。

[已加载能力 3] [Propose-only 3] [强制证据 3] [输出校验 1]

┌─ 能力列表 ─────────────────────────┐ ┌─ 能力详情 ─────────────────────────────┐
│ ● 识别滞后责任单位 v1.0            │ │ 识别滞后责任单位                         │
│   SpecialItem · 3 steps            │ │ identify-lagging-units · v1.0           │
│   logic_eval + llm_eval + validate │ │ [propose_only] [evidence required]       │
│                                    │ │                                          │
│ ○ 任务超期风险评估 v1.0            │ │ 触发词: 滞后 拖后腿 哪些单位 推进慢 催办谁 │
│ ○ 专项进度总览 v1.0                │ │                                          │
└────────────────────────────────────┘ │ 目标对象: 专项 SpecialItem required      │
                                       │                                          │
                                       │ context_view                             │
                                       │ objects: 专项 SpecialItem / 任务 Task    │
                                       │          责任单位 UnitHolder / 反馈 Feedback │
                                       │ fields: 任务名称 task_name               │
                                       │         显示状态 display_status          │
                                       │         AI 进度 ai_progress              │
                                       │ relations: 包含 contains                 │
                                       │            分配给 assigned_to            │
                                       │            接收反馈 receives             │
                                       │                                          │
                                       │ steps                                    │
                                       │ stats-by-unit   logic_eval               │
                                       │   按单位统计任务总数、未办结、逾期、临期   │
                                       │ eval-lagging    llm_eval                 │
                                       │   基于统计+反馈归因、排序、建议           │
                                       │ validate-output validate                 │
                                       │   校验 schema 和证据引用真实性            │
                                       │                                          │
                                       │ output schema                            │
                                       │ lagging_units[]                          │
                                       │ summary string                           │
                                       │ proposal string                          │
                                       └──────────────────────────────────────────┘
```

## Data Binding

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 能力列表 | capabilities[] | GET /api/capabilities | 1 |
| 能力总数 | total | GET /api/capabilities | 1 |
| 能力 ID | capabilities[].id | GET /api/capabilities | 1 |
| 名称 | capabilities[].name | 同上 / GET /api/capabilities/:id | 1 |
| 版本 | capabilities[].version | 同上 | 1 |
| 描述 | capabilities[].description | 同上 | 1 |
| 触发词 | triggers[] | GET /api/capabilities/:id | 1 |
| 目标对象 | input.target.entity_type: {key, label} | GET /api/capabilities/:id | 1 |
| 目标必填 | input.target.required | 同上 | 1 |
| 可见对象认知 | context_view.objects[]: {object_type, object_label, fields[]} | 同上 | 1 |
| 可见属性中英映射 | context_view.objects[].fields[]: {field_key, field_label} | 同上 | 1 |
| 可见关系 | context_view.relations[]: {relation_key, relation_label, source_object, target_object} | 同上 | 1 |
| 旧版关系上下文 | input.context[].relation | 同上，兼容展示 | 1 |
| 步骤 | steps[] | 同上 | 1 |
| 确定性统计步骤 | steps[type=logic_eval].description / input_refs | 同上 | 1 |
| LLM 判断步骤 | steps[type=llm_eval].prompt / input_refs | 同上 | 1 |
| 输出校验步骤 | steps[type=validate].description / rules / input_refs | 同上 | 1 |
| 查询步骤 | steps[type=oag_query].query | 同上，兼容展示 | 1 |
| 输出 schema | output.schema | 同上 | 1 |
| 证据要求 | evidence | 同上 | 1 |
| 治理模式 | governance.mode | 同上 | 1 |
| 确认行动 | governance.confirm_action | 同上 | 1 |

## UI Copy Translation

| 系统字段 | UI 文案 |
|---|---|
| capability | 业务能力 |
| target_entity_type / input.target.entity_type | 目标对象 |
| triggers | 触发词 |
| context_view | 可见上下文 |
| context_view.objects | 可见对象认知（中文名 + 英文 key） |
| context_view.objects[].fields | 可见认知字段（中文名 + 英文 key） |
| context_view.relations | 可见关系（中文名 + 英文 key） |
| context / input.context[].relation | 关系取证 |
| steps | 执行步骤 |
| oag_query | 图上取证 |
| logic_eval | 确定性统计 |
| llm_eval | 归因判断 |
| validate | 输出校验 |
| output.schema | 输出定义 |
| evidence=required | 强制证据 |
| governance.mode=propose_only | 只建议，需确认 |
| governance.confirm_action | 确认后行动 |

## State Matrix

| 状态 | 触发 | UI |
|---|---|---|
| Loading | 进入业务能力子页 | 列表和详情 skeleton |
| Ready | GET /api/capabilities 成功 | 展示能力列表，默认选中第一项 |
| SelectCapability | 点击能力卡片 | GET /api/capabilities/:id，右侧详情刷新 |
| Empty | total=0 | 空态「暂无已加载业务能力」 |
| DetailError | 详情接口失败 | 详情区错误提示 + 重试 |
| MissingContextView | 缺少 context_view | 降级展示 input.context，并标注「未声明可见上下文」 |
| UnsupportedStep | 出现未知 steps[].type | 灰色标签展示原始 type，不阻断页面 |

## Red Lines

1. 业务能力页只读，不出现「新建」「编辑」「保存」「运行」「测试触发」按钮。
2. Phase 1 不执行能力，不调用写回，不触发 `confirm_action`。
3. 必须展示 `governance.mode=propose_only`，避免用户误解为自动行动。
4. 必须展示 `evidence`，`required` 时用强制证据文案。
5. 必须展示目标对象和可见上下文，不能把能力做成孤立 Skill 列表。
6. 必须区分确定性计算和 LLM 判断，表达「能算的算，需要理解的才交给 LLM」。
7. `logic_eval` 不应被解释成 LLM 推理；它是可复核的统计、规则或逻辑计算。
8. `llm_eval` 只负责归因、排序、解释、建议等需要判断力的部分。
9. `validate` 必须展示为输出校验，不得伪装成 LLM 推理或人工审批。
10. `validate.rules` 只校验 schema、枚举、非空和上下文引用真实性，不做业务审批流。
11. `confirm_action` 只作为行动出口引用，不在此页执行。
12. 后端已提供对象、属性、关系中英元数据，Phase 1 必须展示中文名 + 英文 key；不得只显示英文 key。
13. 产品文案使用「业务能力」，不使用「技能闭环」「图上技能」。

## Web Tasks

- 新增 / 更新 `business-map-capability.html` 只读 mock / 页面。
- 在业务版图左栏加入「业务能力」入口。
- 在大标题旁展示「业务能力」计数，统计项只读，不承担跳转。
- 调用 `GET /api/capabilities` 渲染能力列表。
- 默认选择第一条能力，并调用 `GET /api/capabilities/:id`。
- 详情分区展示基本信息、触发词、目标对象、可见上下文、执行步骤、输出定义、证据要求、治理模式。
- 目标对象使用 `input.target.entity_type.label + key` 展示，例如「专项 SpecialItem」。
- `context_view.objects` 渲染为对象中文名 + 英文 key。
- `context_view.objects[].fields` 渲染为属性中文名 + 英文 key。
- `context_view.relations` 渲染为关系中文名 + 英文 key，并保留 source/target 对象。
- `steps[].type` 使用不同标签：`logic_eval` / `llm_eval` / `validate` / `oag_query`。
- `logic_eval` 文案强调确定性统计 / 规则计算。
- `llm_eval` 文案强调基于统计结果和反馈细节做归因判断。
- `validate` 文案强调输出结构合法性与上下文引用真实性。
- `output.schema` 渲染为字段表格。
- 页面所有操作保持只读。

## Backend Tasks
> 所有列表接口遵循分页规范：`architecture/30-interface/pagination.md`
> 请求参数：`?page=1&page_size=20&sort_by=...&sort_order=desc`
> 响应结构：`{ data: [...], pagination: { page, page_size, total, total_pages, has_next, has_prev } }`


```http
GET /api/capabilities
→ {
  capabilities: [{
    id,
    version,
    name,
    description,
    triggers,
    target_entity_type,
    step_count,
    governance_mode
  }],
  total
}
```

```http
GET /api/capabilities/{id}
→ {
  id,
  version,
  name,
  description,
  triggers,
  input: {
    target: { entity_type: {key, label}, required }
  },
  context_view: {
    objects: [{
      object_type,
      object_label,
      fields: [{field_key, field_label}]
    }],
    relations: [{
      relation_key,
      relation_label,
      source_object: {key, label},
      target_object: {key, label}
    }]
  },
  steps: [{
    id,
    type,
    description?,
    query?,
    logic_ref?,
    prompt?,
    rules?,
    input_refs?
  }],
  output: { schema },
  evidence,
  governance: { mode, confirm_action }
}
```

## Acceptance

| # | 验收条件 | 验证 |
|---|---|---|
| A1 | 业务版图左栏出现「业务能力」入口 | 视觉 |
| A2 | 点击「业务能力」进入只读验证页 | 路由 |
| A3 | 页面展示能力列表卡片，字段来自 GET /api/capabilities | 数据 |
| A4 | 默认展示第一条能力详情 | 交互 |
| A5 | 详情展示 triggers、target、context_view、steps、output.schema、evidence、governance | 数据 |
| A6 | `context_view.objects` 展示对象中文名 + 英文 key | 数据/视觉 |
| A6.1 | `context_view.objects[].fields` 展示属性中文名 + 英文 key | 数据/视觉 |
| A7 | `context_view.relations` 展示关系中文名 + 英文 key，并保留 source/target 对象 | 数据/视觉 |
| A8 | `logic_eval` 显示为确定性统计 / 规则计算 | 文案 |
| A9 | `llm_eval` 显示为归因判断 / 建议生成 | 文案 |
| A10 | `validate` 显示为输出校验 / 证据校验 | 文案 |
| A11 | 页面明确表达「能算的算，需要理解的才交给 LLM，输出必须校验」 | 文案 |
| A12 | `evidence=required` 显示为强制证据 | 文案 |
| A13 | `governance.mode=propose_only` 显示为只建议、需确认 | 文案 |
| A14 | `confirm_action` 只展示为行动出口，不可点击执行 | 交互 |
| A15 | 页面不出现编辑、运行、测试触发、自动写回入口 | 文案/交互 |
| A16 | 空列表时显示友好空态，不报错 | 状态 |
| A17 | 未知 step type 可展示原始值，不阻断详情 | 状态 |
