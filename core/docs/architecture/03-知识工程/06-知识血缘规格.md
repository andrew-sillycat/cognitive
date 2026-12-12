# 知识溯源 — 双追溯体验规格

**状态：** draft  
**负责人：** PLM  
**Mock：** `knowledge-lineage.html`

## 0. 定位

知识溯源是 Dintal 的可解释性中心，采用「太极双追溯」：

- **知识追溯**回答：这个对象字段、关系、逻辑候选凭什么存在，来自哪些 raw fragment，经过哪条 pipeline，如何合并与确认。
- **推理追溯**回答：一次业务结论怎么产生，读取了哪些事实，命中了哪些逻辑，如何裁决，输出了什么结果和证据。

两者不是两个孤立页面，而是一对互相穿透的追溯能力：推理读取的事实可以跳到知识追溯；知识资产被哪些推理使用，可以跳回推理追溯。

## 1. Scope In

- 顶部「知识追溯 / 推理追溯」模式切换。
- 太极式双追溯解释区。
- 知识资产列表：对象字段、关系、逻辑候选。
- 推理结果列表：一次 capability runtime / dry-run / 决策输出。
- 字段级知识来源详情：raw source、pipeline run、merge strategy、confidence。
- 推理过程详情：event、capability、reads、logic eval、decision、timeline。
- 知识追溯与推理追溯双向跳转。
- 跳转数据供给原始位置、查看 pipeline run 的动作占位。

## 2. Scope Out

- 不做通用数据血缘 BI。
- 不做任意图查询。
- 不直接修改事实、关系、逻辑或推理结果。
- 不展示无权限 raw evidence body。
- 不替代推理中心运行观测页。
- 不替代数据供给 source / schema 管理。

## 3. ASCII UX

```text
知识溯源                                      [知识追溯] [推理追溯]

太极双追溯
┌─ 知识追溯 ──────────────────┐ ┌─ 推理追溯 ─────────────────────┐
│ 事实从哪里来                  │ │ 结论怎么推出来                    │
│ raw → pipeline → asset        │ │ event → rule → decision          │
│ 例：字段值来自哪个 raw 片段     │ │ 例：为什么分给疾控科               │
└──────────────────────────────┘ └────────────────────────────────┘

[搜索对象、字段、关系、逻辑、决策结果...] [类型: 全部 ▾] [状态: 全部 ▾]

┌─ 知识资产 / 推理结果 ───────────────┐ ┌─ 追溯详情 ──────────────────────────────┐
│ ● Department / 疾控科 · keywords     │ │ Department / 疾控科                       │
│   来源 3 · pipeline 2 · confirmed    │ │ field: keywords                            │
│                                     │ │ current: 传染病防控、疾控、应急处置        │
│ ○ 拟办路由结果 / 分给疾控科          │ │                                          │
│   reads 4 · rules 3 · passed         │ │ Raw Source → Pipeline Run → Merge → Asset │
│                                     │ │                                          │
│ ○ Logic / 传染病防控职责匹配         │ │ [打开数据供给原始位置] [查看 Pipeline Run] │
└─────────────────────────────────────┘ │                                          │
                                        │ 连接推理追溯：该字段被职责匹配逻辑读取。   │
                                        │ [查看相关推理]                            │
                                        └──────────────────────────────────────────┘
```

## 4. Data Binding

| UI | 字段 | 来源 | Phase |
|---|---|---|---|
| 模式切换 | trace_mode: knowledge/reasoning | 前端状态 | 1 |
| 知识追溯列表 | knowledge_assets[] | GET /api/lineage/knowledge/assets | 1 |
| 推理追溯列表 | reasoning_traces[] | GET /api/lineage/reasoning/traces | 1 |
| 字段级来源 | value_provenance | GET /api/lineage/knowledge/{asset_id} | 1 |
| 关系来源 | relation_provenance | GET /api/lineage/knowledge/{relation_id} | 1 |
| 逻辑候选来源 | logic_provenance | GET /api/lineage/knowledge/{logic_id} | 1 |
| 推理详情 | rule_trace | GET /api/lineage/reasoning/{trace_id} | 1 |
| 推理读取事实 | rule_trace.reads[] | 同上 | 1 |
| 逻辑评估结果 | rule_trace.logic_evals[] | 同上 | 1 |
| 决策输出 | rule_trace.outputs[] | 同上 | 1 |
| 知识 ↔ 推理跳转 | linked_trace_refs / linked_asset_refs | 同上 | 1 |
| 原始位置跳转 | source_refs[].data_source_id/raw_ref | 数据供给 | 1 |
| Pipeline run 跳转 | pipeline_run_id | Pipeline 运行记录 | 2 |

## 5. UI Copy Translation

| 系统字段 | UI 文案 |
|---|---|
| value_provenance | 字段级来源 |
| source_refs | 来源片段 |
| pipeline_run | Pipeline Run |
| merge_strategy | 合并策略 |
| winner / candidate / supporting | 胜出来源 / 候选来源 / 支撑来源 |
| rule_trace | 推理追溯 |
| reads | 读取事实 |
| logic_evals | 逻辑评估 |
| matched | 命中 |
| not_matched | 未命中 |
| blocked | 阻断 |
| decision | 决策结果 |
| confidence | 置信度 |
| review_flag | 复核标记 |

## 6. State Matrix

| 状态 | 触发 | UI |
|---|---|---|
| KnowledgeMode | 默认进入 | 左侧显示知识资产，右侧显示 raw → pipeline → asset |
| ReasoningMode | 点击推理追溯 | 左侧显示推理结果，右侧显示 event → rule → decision |
| SearchFiltered | 搜索/筛选 | 列表过滤，详情保持当前选中或切第一条 |
| Empty | 无匹配 | 列表空态，详情提示调整筛选 |
| KnowledgeToReasoning | 点击「查看相关推理」 | 切到推理追溯并展示相关 trace |
| ReasoningToKnowledge | 点击「看知识来源」 | 切到知识追溯并展示相关 asset |
| SourceOpen | 点击打开数据供给原始位置 | 跳转数据供给定位 source/raw_ref |
| PipelineOpen | 点击查看 Pipeline Run | Phase 2，占位或跳运行记录 |

## 7. Red Lines

1. 知识追溯不能被做成对象到 raw 表的一对一映射；必须支持字段级、关系级、逻辑级多源 provenance。
2. 推理追溯不能被混进知识追溯；它追的是一次决策过程，不是事实来源。
3. 推理追溯必须展示 reads、logic eval、decision，不得只展示最终答案和证据。
4. 两种追溯必须能互相穿透：推理读到的事实可反查来源，知识资产可查看被哪些推理使用。
5. 页面只做追溯和路由，不直接修改事实、不重跑 pipeline、不执行行动。
6. Pipeline run 详情如后端未供，必须标 Phase 2，不作为 Phase 1 必需 UI。
7. raw evidence body 需权限控制，Phase 1 默认只展示摘要和定位信息。

## 8. Web Tasks

- 更新 `knowledge-lineage.html` 为知识追溯 / 推理追溯双模式页面。
- 顶部增加模式切换和太极双追溯解释区。
- 知识追溯列表展示对象字段、关系、逻辑候选。
- 推理追溯列表展示业务结果 / dry-run / capability runtime trace。
- 知识详情展示 raw source、pipeline run、merge strategy、confidence。
- 推理详情展示 event、capability、reads、logic eval、decision、timeline。
- 实现知识 ↔ 推理的双向跳转交互。
- 数据供给原始位置与 Pipeline Run 动作先作为路由/占位。

## 9. Backend Tasks

```http
GET /api/lineage/knowledge/assets
→ { assets: [{ id, type, name, description, status, source_count, pipeline_count }] }
```

```http
GET /api/lineage/knowledge/{asset_id}
→ {
  asset,
  value_provenance?: { field_path, current_value, source_refs[], pipeline_run_id, merge_strategy, confidence },
  relation_provenance?: {...},
  logic_provenance?: {...},
  linked_trace_refs: []
}
```

```http
GET /api/lineage/reasoning/traces
→ { traces: [{ id, event_summary, capability_ref, decision_summary, status, confidence }] }
```

```http
GET /api/lineage/reasoning/{trace_id}
→ {
  trace_id,
  event,
  capability_ref,
  reads: [{ asset_type, asset_id, field_path, value }],
  logic_evals: [{ logic_id, matched, reason, evidence_refs }],
  decision,
  outputs,
  review_flags,
  linked_asset_refs: []
}
```

## 10. Acceptance

| # | 验收条件 | 验证 |
|---|---|---|
| A1 | 页面明确展示知识追溯和推理追溯是两种模式 | 视觉/文案 |
| A2 | 知识追溯展示字段级 source_refs、pipeline_run、merge_strategy | 数据 |
| A3 | 推理追溯展示 event、reads、logic eval、decision | 数据 |
| A4 | 推理读取事实可跳到知识追溯 | 交互 |
| A5 | 知识资产可跳到相关推理追溯 | 交互 |
| A6 | 页面不直接修改事实、不执行行动 | 红线 |
| A7 | Pipeline Run 详情未供时不作为 Phase 1 必需 UI | Phase |
