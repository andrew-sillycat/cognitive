# 熔炉坊（AI Forge）应用服务接口契约

> 版本：v1.0
> 状态：draft（待 Backend 评审落地）
> 产品名：熔炉坊 / AI Forge（原 AI 工作台）
> Base URL：`http://<host>:9902`
> Base path：`/api/ai-workbench/`（保持代码兼容，产品名改但路径不变）
> 关联规格：`40-task-packs/active/cognitive-center/ai-workbench-spec.md`、`ai-workbench-scenarios-prd.md`

---

## 定位

熔炉坊是 FDE 的**设计态应用服务**，不是领域上下文。它**编排**语义层的能力，自身不拥有领域事实：

```
熔炉坊 application service
  → 消费 Ontology Model（实体类型、属性、关系定义）
  → 消费 Intent Mapping（对话子意图识别）
  → 消费 Knowledge Context（文档解析、口径检索）
  → 产出 ChangeProposal（唯一写入口）→ 经确认后写入 Ontology / 术语库
```

依赖方向（不可逆）：

```
熔炉坊 session 编排
  → cognitive application services（ontology / intent / km / reasoning）
  → 写操作一律生成 ChangeProposal，确认后由对应 owning context 执行写入
```

禁止：

- 熔炉坊直接写 Ontology / 术语库主线（必须经 ChangeProposal）。
- 把 `/api/ai-workbench/` 当成第二个 EntityType / Term 定义 API（它只消费和编排）。
- 指标口径发现直接落库（必须产出候选 → 提案 → 确认）。

---

## 聚合根

| 聚合根 | 说明 |
|--------|------|
| `WorkbenchSession` | 一个工作任务，绑定一个 scenario（建模/指标/应用/诊断），持有上下文、卡片流、待确认提案 |
| `WorkbenchCard` | 会话中的卡片实例（Context/Diagnosis/Proposal/Metric/Table/...），由消息或能力调用生成 |
| `ChangeProposal` | 唯一写入口，确认后由 owning context 执行写入 |

---

## 场景（scenario）

会话创建时确定 scenario，决定 AI 注入的知识、底部工具栏、可用卡片类型：

| scenario | 说明 |
|----------|------|
| `ontology_modeling` | 本体建模：对象 / 关系 / Logic / Action |
| `metric_design` | 指标设计：拖表标注维度度量，生成指标建议 |
| `app_config` | 应用配置：配置发布到展览坊的应用 |
| `exploration` | 探索诊断：只读分析，诊断本体缺口 |

scenario 不可在会话中途切换；切换 = 新建会话。

---

## 接口清单

### 1. 创建会话

```http
POST /api/ai-workbench/sessions
```

**Request**

```json
{
  "scenario": "metric_design",
  "title": "督办管理指标设计",
  "model_pack_id": "pack_futian"
}
```

**Response 200**

```json
{
  "session_id": "sess_01HX...",
  "scenario": "metric_design",
  "title": "督办管理指标设计",
  "model_pack": { "id": "pack_futian", "name": "福田拟办解决方案包", "version": "0.1" },
  "status": "active",
  "opening_message": "📊 指标设计模式。请拖入原始数据表，或描述你要设计的指标体系。",
  "tool_scope": ["upload_table", "view_terms"],
  "created_at": "2026-06-19T09:00:00Z"
}
```

---

### 2. 获取会话信息

```http
GET /api/ai-workbench/sessions/{session_id}
```

**Response 200**

```json
{
  "session_id": "sess_01HX...",
  "scenario": "metric_design",
  "title": "督办管理指标设计",
  "model_pack": { "id": "pack_futian", "name": "福田拟办解决方案包", "version": "0.1" },
  "status": "active",
  "context": {
    "loaded": [
      { "type": "model_pack", "id": "pack_futian", "summary": "对象 10 / 关系 8 / 逻辑 6" }
    ]
  },
  "tool_scope": ["upload_table", "view_terms"],
  "pending_proposals": 0,
  "stats": { "cards": 0, "tokens": 1800 }
}
```

> 顶栏「当前包：福田拟办 v0.1」取自 `model_pack`。

---

### 3. 发送消息（对话闭环核心）

```http
POST /api/ai-workbench/sessions/{session_id}/messages
```

FDE 自由输入。后端识别**会话内子意图**（不是大类场景，scenario 已定），编排返回消息 + 卡片。

**Request**

```json
{
  "content": "帮我从这几张表里梳理督办管理的指标口径",
  "attachments": ["doc_01HX..."]
}
```

**Response 200**

```json
{
  "message": {
    "id": "msg_01HX...",
    "role": "ai",
    "content": "我已分析上传的表结构，识别到 3 类候选指标，请确认字段标注。"
  },
  "intent": {
    "type": "discover_metrics",
    "confidence": 0.88
  },
  "cards": [
    {
      "id": "card_01HX...",
      "type": "annotation",
      "title": "字段标注 · task.csv",
      "status": "pending",
      "payload": { "...": "见 §6 discover-metrics 输出结构" },
      "actions": [
        { "key": "confirm_annotation", "label": "确认标注" },
        { "key": "reannotate", "label": "让 AI 重新建议" }
      ]
    }
  ]
}
```

**intent.type 枚举**（会话内子意图，供卡片编排，非用户可见）：

| intent.type | 适用 scenario | 触发卡片 |
|-------------|---------------|----------|
| `diagnose` | ontology_modeling / exploration | Diagnosis Card |
| `generate_proposal` | ontology_modeling | ChangeProposal Card |
| `discover_metrics` | metric_design | Annotation / Metric Card |
| `config_app` | app_config | App Info / Flow Card |
| `lookup` | 全部 | Stats / Lineage Card |
| `chitchat` | 全部 | 纯文本，无卡片 |

> 子意图识别复用 Intent Mapping 上下文的索引能力（`intent/*`），但语义不同：这里是「FDE 工作意图 → 卡片编排」，不是「客户问句 → 本体目标」。两者共用底座、不共用语义。

---

### 4. 会话可用实体

```http
GET /api/ai-workbench/sessions/{session_id}/entities
```

返回当前 session 模型包里可参与编排的 EntityType（**消费 Ontology Model，非新定义**）。

**Response 200**

```json
{
  "data": [
    { "id": "Task", "label": "任务", "domain": "督办管理", "property_count": 38, "relation_count": 6 },
    { "id": "Feedback", "label": "反馈", "domain": "督办管理", "property_count": 24, "relation_count": 4 },
    { "id": "Unit", "label": "责任单位", "domain": "督办管理", "property_count": 12, "relation_count": 8 }
  ],
  "pagination": { "page": 1, "page_size": 20, "total": 10, "total_pages": 1, "has_next": false, "has_prev": false }
}
```

> `property_count` 等字段真相在 Ontology Model（`ontology-model.md`），此处为编排便捷查询投影。遵循分页规范 `pagination.md`。

---

### 5. 文档上传

```http
POST /api/ai-workbench/sessions/{session_id}/documents
Content-Type: multipart/form-data
```

上传口径说明文档 / 原始数据表（Excel / CSV / PDF / Word）。

**Response 200**

```json
{
  "document_id": "doc_01HX...",
  "filename": "指标口径说明.docx",
  "kind": "spec_doc",
  "status": "parsed",
  "extracted_summary": "包含逾期、达标率、完成率三类口径定义",
  "columns": null
}
```

数据表类（CSV/Excel）额外返回 `columns`：

```json
{
  "document_id": "doc_01HX...",
  "filename": "task.csv",
  "kind": "data_table",
  "status": "parsed",
  "row_count": 1240,
  "columns": [
    { "name": "deadline", "sample": "2026-06-10", "suggested_role": "dimension_time" },
    { "name": "status", "sample": "done", "suggested_role": "dimension" },
    { "name": "completed_at", "sample": "2026-06-12", "suggested_role": "measure_basis" }
  ]
}
```

> `status` ∈ `parsing / parsed / failed`；失败返回 `error_reason`，不静默丢失。

---

### 6. 指标口径发现（核心）

```http
POST /api/ai-workbench/sessions/{session_id}/discover-metrics
```

输入选中实体 + 已上传文档，输出**候选指标口径**（度量 / 维度）。候选**不直接落库**，需经 §7 提案确认写入术语库。

**Request**

```json
{
  "entity_ids": ["Task", "Unit"],
  "document_ids": ["doc_01HX...", "doc_02HX..."]
}
```

**Response 200**

```json
{
  "candidates": [
    {
      "name": "逾期任务数",
      "term_type": "measure",
      "layer": "L2",
      "confidence": 0.92,
      "aggregation": "COUNT",
      "calc": "deadline < NOW() AND status != 'done'",
      "bound_entity": "Task",
      "source_doc": "doc_01HX...",
      "dimensions": ["责任单位", "所属专项", "时间"],
      "match": "文档第 3 条 + task.deadline/status 字段"
    },
    {
      "name": "责任单位",
      "term_type": "dimension",
      "layer": "L1",
      "confidence": 0.95,
      "bound_entity": "Unit",
      "group_field": "unit_id",
      "display_field": "unit_name",
      "levels": []
    }
  ],
  "proposal_id": "prop_01HX..."
}
```

> 一次发现产出一个 `proposal_id`，打包所有候选。术语 `term_type` ∈ `measure / dimension`，对齐 `business-map-term-spec.md`。`layer` 对齐知识等级（L0-L4）。

---

### 7. 提案确认（唯一写入口）

```http
POST /api/ai-workbench/proposals/{proposal_id}/confirm
```

确认后由 owning context 执行写入（指标 → 术语库；对象/关系 → Ontology）。

**Request**

```json
{
  "decision": "confirm",
  "selected_candidates": ["逾期任务数", "责任单位"]
}
```

**Response 200**

```json
{
  "status": "written",
  "change_record": {
    "proposal_id": "prop_01HX...",
    "written": [
      { "term": "逾期任务数", "term_type": "measure", "target": "term_registry" },
      { "term": "责任单位", "term_type": "dimension", "target": "term_registry" }
    ]
  },
  "validation_result": { "passed": true, "warnings": [] }
}
```

`decision` ∈ `confirm / reject / revise`。`reject` 不写入；`revise` 返回修改后的候选并保持 pending。

---

### 8. 卡片流

```http
GET /api/ai-workbench/sessions/{session_id}/cards
  ?page=1&page_size=20&sort_by=created_at&sort_order=asc
```

会话恢复时拉取已有卡片。遵循分页规范 `pagination.md`。

**Response 200**

```json
{
  "data": [
    {
      "id": "card_01HX...",
      "type": "metric",
      "title": "指标建议 · 3 个",
      "status": "confirmed",
      "source_module": "discover-metrics",
      "summary": "逾期任务数 / 任务完成率 / 平均处理周期",
      "payload": { "...": "卡片专属结构" },
      "actions": [],
      "created_at": "2026-06-19T09:05:00Z"
    }
  ],
  "pagination": { "page": 1, "page_size": 20, "total": 5, "total_pages": 1, "has_next": false, "has_prev": false }
}
```

**card.type 枚举**：`context / diagnosis / change_proposal / dry_run / release_check / table / annotation / metric / wide_table / etl / governance / app_info / flow / publish / lineage / gap / trace / stats / next_step / error / empty`（对齐 PRD §卡片清单）。

`card.status` ∈ `pending / confirmed / rejected / done`。卡片不可删除（保留操作历史）。

---

### 9. 上下文管理

```http
GET /api/ai-workbench/sessions/{session_id}/context
```

返回 6 分类已加载项。

**Response 200**

```json
{
  "categories": [
    { "key": "model_pack", "label": "解决方案模型包", "loaded": [ { "id": "pack_futian", "label": "福田拟办 v0.1" } ] },
    { "key": "data_link",  "label": "数据链接", "loaded": [] },
    { "key": "skills",     "label": "工具 / Skills", "loaded": [ { "id": "skill_read", "label": "本体读取" } ] },
    { "key": "docs",       "label": "文档", "loaded": [ { "id": "doc_01HX...", "label": "指标口径说明.docx" } ] },
    { "key": "ontology",   "label": "我的本体", "loaded": [] },
    { "key": "functions",  "label": "函数", "loaded": [] }
  ],
  "tool_scope": ["upload_table", "view_terms"]
}
```

**加载 / 卸载上下文项：**

```http
POST   /api/ai-workbench/sessions/{session_id}/context
body: { "category": "docs", "ref_id": "doc_01HX..." }
→ { "loaded": true, "context": { ... } }

DELETE /api/ai-workbench/sessions/{session_id}/context/{ref_id}
→ { "loaded": false, "context": { ... } }
```

> 未加载的资源 AI 不使用（上下文优先原则）。`category.key` ∈ `model_pack / data_link / skills / docs / ontology / functions`。

---

## 错误与状态

| 状态码 | 场景 |
|--------|------|
| 400 | scenario 非法 / 分页参数非法 / 中途切换 scenario |
| 404 | session / proposal / document 不存在 |
| 409 | 向已归档 session 发消息 / 重复确认同一 proposal |
| 413 | 上传文档超限 |
| 422 | 文档解析失败（返回 `error_reason`） |

错误响应遵循 `governance.md` 标准格式。

---

## 与现状对照

| 接口 | 代码已有 | 契约已定（本文档前） | mock 已接 |
|------|---------|---------------------|-----------|
| 1 创建会话 | — | — | ❌ |
| 2 会话信息 | ✅ getAiWorkbenchSession | ✅ spec Backend Tasks | ❌ |
| 3 发消息→卡片 | — | ❌（原摘要误为 intent/understand） | ❌ |
| 4 实体列表 | ⚠️ businessMap 部分 | ⚠️ ontology-model | ❌ |
| 5 文档上传 | — | — | ❌ |
| 6 指标口径发现 | — | — | ❌ |
| 7 提案确认 | ✅ confirmAiWorkbenchProposal | ✅ spec Backend Tasks | ❌ |
| 8 卡片流 | ✅ getAiWorkbenchCards | ✅ spec Backend Tasks | ❌ |
| 9 上下文管理 | ⚠️ session 内嵌 | ⚠️ | ❌ |

**本文档新增契约（需 Backend 落地）：** 1 创建会话、3 发消息、4 实体列表、5 文档上传、6 指标口径发现、9 上下文管理。

**核心闭环（指标设计场景）：**

```
创建会话(1) → 上传表/文档(5) → 发消息(3) → 指标口径发现(6) → 候选 proposal
  → 提案确认(7) → 写入术语库 → 卡片流(8) 留痕
```
