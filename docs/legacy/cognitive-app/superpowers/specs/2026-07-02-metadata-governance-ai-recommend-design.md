# 元数据中心 · AI 推荐设计

> 日期：2026-07-02
> 范围：`dintal-harvest-app/apps/web-pc/src/features/cognitive` 元数据中心（MetaGovernanceView + EntityDetailPanel）
> 红线：只在 dintal-harvest-app 改；不用 mock，全部真实后端能力；推荐不确认不保存

## 1. 背景与目标

元数据中心来源视角的实体详情面板（EntityDetailPanel）字段表当前只有人工编辑中文名/同义词。mock（`metadata-catalog.html`）设计了"AI 推荐中文名"区，但 mock 实现是前端查 `AI_BIZ_MAP` 字典启发式，属伪造。

目标：实现**真 AI 推荐**——把当前元数据上下文喂给 AI，让 AI 只为空白字段推荐中文名，已中文化的跳过。四项能力：
1. 空白中文名的 AI 推荐（核心）
2. AI 推荐指标（复用 discover-metrics，一次性返回该实体指标候选）
3. 样本值展示
4. 同义词来源标注

**关键原则（用户明确）：**
- AI 要"知道推荐什么" → 前端必须把当前元数据上下文作为 input 喂给 AI
- 已添加中文的字段不推荐 → input 标注哪些已命名，AI 只推空白
- 推荐不确认不保存 → 仅临时展示，点采纳才写入
- **推荐数量限 1-3 个** → 字段中文名推荐每个字段最多展示 3 个建议；指标推荐按 confidence 降序取前 3，不堆砌

## 2. 后端能力实测（事实源）

已对本地后端（127.0.0.1:9902，经 vite proxy localhost:5175）实测：

### 2.1 无 AI 推荐中文名接口 —— 需后端新增
探测候选路径，全部失败：

| 路径 | 方法 | 响应 |
|---|---|---|
| `/api/cognitive/entity-types/{type}/cognitions/suggest` | POST | `method not allowed or unknown subpath` |
| `/api/cognitive/projections/metadata-governance/entities/{id}/recommend` | POST | `method not allowed` |
| `/api/cognitive/projections/entity-workbench/{type}/cognitions/recommend` | POST | `method not allowed` |
| `/api/cognitive/ai-foundation/suggest` | POST | (无响应) |

**结论：后端当前没有"AI 推荐字段中文名"接口。** 需后端新增。前端先设计 input/output 契约（见 §4），后端按契约实现。

### 2.2 ai-workbench 会话 —— 字段命名不适用，指标推荐可用
- `POST /api/ai-workbench/sessions` 仅接受特定 scenario（如 `metric_design`），`metadata_governance` 返回 400
- 对"请为字段推荐中文名"请求，返回 `intent.type=chitchat`、`cards=[]`，寒暄文本 → **字段命名不走会话**
- `POST /sessions/{id}/discover-metrics` 实测：带 `{entity_ids, document_ids}` 一次性返回 `candidates[]`（多个指标候选，含 name/term_type/layer/confidence/aggregation/calc/bound_entity/match）+ `proposal_id` → **指标推荐已一次性返回，可直接复用**
- **结论**：字段命名需后端新增接口（§4）；指标推荐复用 discover-metrics（§4a）

实测 discover-metrics 返回示例（entity_ids=["Department","Evidence"]）：
```json
{"candidates":[
  {"name":"部门","term_type":"dimension","layer":"atomic","confidence":0.95,"match":"...","group_field":"Department → 部门路由顺序 → Department"},
  {"name":"人员","term_type":"dimension","layer":"atomic","confidence":0.78,...},
  {"name":"部门route_sequence数","term_type":"measure","layer":"aggregation","confidence":0.35,"aggregation":"COUNT","calc":"COUNT(Department.route_sequence)","bound_entity":"Department",...}
],"proposal_id":"prop_xxx"}
```

### 2.3 现有真实数据接口（input 来源）
- `GET /api/cognitive/projections/metadata-governance/entities/{id}` → `fields[]`，每字段含：
  - `name`（原字段名）、`type`（数据类型）、`biz`（当前中文名）、`top_vals`（高频样本）、`null_pct`/`unique_count`（统计）、`synonyms`、`mapped_to`、`status`
- `GET /api/cognitive/entity-types/{type}/cognitions?group_by=source` → `CognitionItemContract`，含 `description`（静态中文说明）、`suggestion`（预留位，当前 null）

### 2.4 已中文化判定（实测）
实测多个实体，字段 `biz` 当前全部等于 `name`（如 `task_type` 的 biz 也是 `task_type`），即**全未中文化**。
判定规则：`biz !== name` → 已中文化（跳过推荐）；`biz === name` → 空白（需推荐）。

## 3. 推荐流程设计

```
EntityDetailPanel（字段表上方"AI 推荐中文名"区）
  │  用户点 trigger 按钮
  ▼
MetaGovernanceView.recommendBizNames()
  │  1. 从 detailResult.data.fields 构造 input（见 §4）
  │     - 已中文化字段(biz!==name)→ 跳过，不进 input
  │     - 空白字段(biz===name)→ 进 input.candidates，带 name/type/top_vals/null_pct/unique_count
  │  2. POST /api/cognitive/.../recommend  (后端待实现)
  ▼
后端 AI 返回 { suggestions: [{ field, biz, confidence }] }
  │
  ▼
EntityDetailPanel 展示推荐列表（临时，未保存）
  │  用户点"采纳"
  ▼
emit('patchField', field, { alias: 建议 }, msg)
  → 现有 patchCognition PATCH 写入后端
```

**保存边界：** 推荐结果仅临时展示在前端，不点采纳不调 PATCH。刷新页面推荐消失（重新点 trigger 才再生成）。

## 4. 接口 input/output 契约（前端定义，待后端实现）

### 4.1 Request — POST 推荐接口

路径建议：`POST /api/cognitive/projections/metadata-governance/entities/{entity_id}/recommend-biz`

> 路径可由后端调整，前端按最终契约对接。input shape 由前端按"AI 需要知道的上下文"设计：

```ts
interface RecommendBizRequest {
  entity_id: string                 // 实体 ID
  entity_biz: string                // 实体当前中文名（AI 上下文，理解实体语义）
  // 已中文化的字段（作为 AI 的已命名参考，不要求推荐）
  named_fields: { name: string; biz: string }[]
  // 待命名的空白字段（AI 只为这些推荐）
  candidates: RecommendCandidate[]
}

interface RecommendCandidate {
  name: string                      // 原字段名，如 "task_type"
  type: string                      // 数据类型，如 "string" / "integer" / "text" / "list"
  top_vals: { v: string; pct: number }[]  // 高频样本值（AI 判断字段语义的关键依据）
  null_pct: number | null           // 空值率
  unique_count: number | null       // 唯一值数
  mapped_to: string | null          // 本体映射（若有）
}
```

**设计要点：**
- `named_fields` vs `candidates` 分离 —— AI 明确知道哪些已命名（参考语义）、哪些要推荐
- `top_vals` 必带 —— 样本值是 AI 判断字段含义最关键的依据（看值就知道是手机号/日期/金额）
- `entity_biz` 必带 —— 让 AI 在实体语义上下文里命名（部门实体的 name 字段→"部门名称"）
- 不带 `synonyms`/`description` —— 避免冗余；description 是静态说明，AI 推荐应基于真实数据特征

### 4.2 Response

```ts
interface RecommendBizResponse {
  suggestions: RecommendSuggestion[]
}
interface RecommendSuggestion {
  name: string                      // 对应 candidate.name
  biz: string                       // 推荐中文名
  confidence: number                // 0-1
  reason?: string                   // 可选：推荐依据简述
}
```

### 4.3 前端 input 构造逻辑

```ts
function buildRecommendInput(entity, fields): RecommendBizRequest {
  const named: { name: string; biz: string }[] = []
  const candidates: RecommendCandidate[] = []
  for (const f of fields) {
    if (f.biz && f.biz !== f.name) {
      named.push({ name: f.name, biz: f.biz })  // 已中文化
    } else {
      candidates.push({                         // 空白，待推荐
        name: f.name, type: f.type,
        top_vals: f.top_vals, null_pct: f.null_pct,
        unique_count: f.unique_count, mapped_to: f.mapped_to,
      })
    }
  }
  return { entity_id: entity.id, entity_biz: entity.biz, named_fields: named, candidates }
}
```

candidates 为空时（全部已命名）→ 前端不调接口，trigger 按钮提示"没有待命名字段"。

### 4.4 推荐数量限制（1-3 个）
- 字段中文名推荐：后端若返回多建议，前端每字段最多展示 3 个（按 confidence 降序）
- 指标推荐：见 §4a，前端按 confidence 降序取前 3
- 不堆砌长列表，保持页面清爽

## 4a. AI 推荐指标（复用 discover-metrics）

**能力：** 在实体详情面板加"AI 推荐指标"区，一次性返回该实体的指标候选，按 confidence 降序取前 3 展示。

**数据流：**
```
EntityDetailPanel（"AI 推荐指标"区 trigger 按钮）
  │  用户点 trigger
  ▼
MetaGovernanceView.recommendMetrics()
  │  1. 复用/创建 ai-workbench session（scenario=metric_design）
  │  2. discoverAiForgeMetrics(sessionId, { entity_ids: [当前实体id], document_ids: [] })
  │  3. 按 confidence 降序排序，取前 3
  ▼
EntityDetailPanel 展示指标候选卡片（临时，未保存）
  │  用户点"采纳"（可选：走 proposal confirm 写入指标体系）
  ▼
（采纳流程：复用 confirmAiForgeProposal(proposal_id)，或本期仅展示不写入）
```

**复用已有接口，无后端缺口：**
- `createAiForgeSession({ scenario: 'metric_design' })` — 已有
- `discoverAiForgeMetrics(sessionId, { entity_ids, document_ids })` — 已有，一次性返回 candidates[]
- `confirmAiForgeProposal(proposalId, { decision, selected_candidates })` — 已有（采纳写入）

**展示（参照 AiForgeMetricCandidate）：** 每个指标卡片显示
- `name`（指标名）+ `term_type`（dimension/measure）+ `layer`（atomic/aggregation）+ confidence
- `calc`（计算式，如 `COUNT(Department.route_sequence)`）或 `group_field`（维度路径）
- `bound_entity`（绑定实体）
- 采纳按钮

**1-3 限制：** `candidates.sort((a,b)=>b.confidence-a.confidence).slice(0,3)`

**session 复用策略：** 元数据中心进入时创建一个 metric_design session 缓存，切换实体复用同一 session 发 discover-metrics（避免每次新建）。

## 5. 样本值展示（已实现，无需改）

字段表"样本值"列显示 `top_vals[0]?.v`，空则 `—`。当前 top_vals 多为空则显示 `—`，不伪造。

## 6. 同义词来源标注

字段表"同义词"列每个 chip 根据 `MetadataGovernanceSynonym.source` 标注：
- `governance` → "治理"标签
- `ontology` → "本体"标签
- `locked === true` → 灰显只读
- synonyms 为空 → `—`

不前端生成同义词，当前多为空如实显示。

## 7. 改动文件

| 文件 | 改动 |
|---|---|
| `api/metaGovernance.api.ts` | 新增 `recommendBizNames(entityId, body)` 调字段推荐接口（后端实现后生效，未实现返回 Gap） |
| `api/aiWorkbench.api.ts` | 复用现有 `createAiForgeSession` + `discoverAiForgeMetrics` + `confirmAiForgeProposal`，无需新增 |
| `views/MetaGovernanceView.vue` | 新增 `recommendBizNames`（§4.3 构造 input 调字段推荐）+ `recommendMetrics`（§4a 创建/复用 session 调 discover-metrics 取前 3）；建议/指标传入 panel |
| `components/metadata/EntityDetailPanel.vue` | 字段表上方加"AI 推荐中文名"区；下方加"AI 推荐指标"区（trigger + 卡片列表 + 采纳）；同义词 chip 加 source 标签 |
| `packages/i18n/src/locales/{zh-CN,en-US}/cognitive.ts` | 补字段推荐/指标推荐/同义词来源 i18n key |

## 8. 后端缺口（如实呈现，不伪造）

- **字段中文名推荐接口未实现** → trigger 点击后显示 Gap（BackendGapState "AI 推荐接口待实现"），不伪造；接口实现后前端零改动生效
- **指标推荐无缺口** → discover-metrics 已可用，一次性返回，前端取前 3
- `top_vals` 当前空 → 字段推荐 input 里 candidates 仍带空 top_vals，AI 基于字段名/类型推荐（置信度可能低）；后端补样本统计后推荐质量提升

## 9. 验收

1. `cd apps/web-pc && npx vue-tsc --noEmit` 通过
2. **字段中文名推荐**：选中实体，"AI 推荐中文名"按钮显示待命名字段数（仅 biz===name）
   - 点 trigger：接口未实现 → Gap；实现 → 建议列表（字段名→建议+置信度+采纳），每字段最多 3 个
   - 点采纳 → biz 更新 + toast + 已采纳（真实 PATCH）；不点采纳刷新即消失
   - 已中文字段(biz!==name)不进列表
3. **指标推荐**：实体详情下方"AI 推荐指标"按钮
   - 点 trigger → 调 discover-metrics，按 confidence 降序取前 3 展示（name/term_type/layer/confidence/calc 或 group_field/bound_entity）
   - 采纳（如本期实现）→ confirmAiForgeProposal 写入；否则仅展示
4. 同义词 chip 显示来源标签（治理/本体），空显示 —
5. 样本值列：top_vals 空显示 —，非空显示首值

## 10. 不做

- 不走 ai-workbench 会话做字段命名（实测无结构化输出）
- 不前端查字典伪造推荐
- 不自动/批量保存推荐
- 不调不存在的同义词生成接口
- 指标推荐不堆砌（限 1-3 个），不逐个发现
- 不改 dintal-app（红线）

## 11. 待用户/后端确认

- **字段推荐接口路径**：建议 `POST /api/cognitive/projections/metadata-governance/entities/{id}/recommend-biz`，后端可调整
- **字段推荐 input 契约**：§4.1 是否符合后端 AI 服务预期？是否需补字段（如 entity domain、数据源类型）？
- **字段推荐后端排期**：前端先 Gap 态呈现，接口就绪后生效
- **指标推荐采纳**：本期是否实现 confirmAiForgeProposal 写入，还是仅展示候选？（discover-metrics 已返回 proposal_id，可对接）
- **指标推荐 session**：元数据中心是否复用 AiWorkbenchView 已有 session，还是独立创建？
