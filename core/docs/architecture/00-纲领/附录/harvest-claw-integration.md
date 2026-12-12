# Harvest × Claw 集成架构规格

> 版本：1.0
> 日期：2026-06-09
> 状态：draft
> 范围：dintal-harvest（本体服务） × dintalclaw-masters（Workspace 平台）集成规格
>
> **集成形态升级（2026-06-30）**：本文档定义的"Claw 手工注册 HTTP tool"模式已升级为 **Harvest 提供 MCP Server**（依据架构红线"运行底座可替换"——Harvest 不绑 Claw，任何 MCP host 可接入）。能力映射、数据流、红线仍以本文档为准；**对外暴露形态、认证多租户、有状态会话、model_pack 动态 tool** 见 [mcp 接口规格](../../../../30-interface/mcp/README.md)。本文档作为能力背景保留。

---

## 1. 定位与边界

### 1.1 一句话定位

| 系统 | 定位 | 拥有什么 |
|------|------|---------|
| **dintal-ontology** | 本体内核（library） | 元模型定义 + 实例存储接口 + 推演沙箱 + 运行时 Kernel |
| **dintal-harvest** | 本体服务（service） | 本体建模 + OAG 访问 + 推理引擎 + 事实摄入 + 数据采集 |
| **dintalclaw-masters** | Workspace 平台 | Agent 运行时 + 工作空间管理 + LLM 接入 + 人机协同 |

### 1.2 核心边界原则

```
┌────────────────────────────────────────────────────────────────┐
│  Claw（Workspace 平台）                                         │
│  拥有：LLM · 会话 · 任务 · 技能 · 记忆 · 沙箱(进程) · IM · UI   │
│  不做：直连 Registry · 修改本体 · 确定性规则执行                  │
├────────────────────────────────────────────────────────────────┤
│  Harvest（本体服务）                                             │
│  拥有：本体生命周期 · OAG 查询 · 推理 · 事实摄入 · 采集运行时     │
│  不做：持有 LLM · 持有 UI · 持有会话状态 · 任务编排               │
├────────────────────────────────────────────────────────────────┤
│  Ontology（本体内核）                                            │
│  拥有：元模型 schema · memstore · Kernel · Projector · Sandbox  │
│  不做：知道 Harvest 和 Claw 的存在 · 网络/IO/调度                │
└────────────────────────────────────────────────────────────────┘
```

**依赖方向（不可逆）**：Claw → Harvest → Ontology → stdlib

---

## 2. 元模型映射：技术元数据 vs 业务聚合

### 2.1 层级关系

```
Workspace 数据层              Harvest 本体层
(技术元数据)                  (业务聚合对象)

CRM.contract_id     ──┐
CRM.customer_name   ──┤
CRM.payment_terms   ──┼──►  EntityType: "合同"
ERP.invoice_no      ──┤       identity_fields: [contract_id]
ERP.amount          ──┤       properties: {所有聚合后的业务属性}
Doc.签约主体        ──┘       bound_sources: [{key: crm_api}, {key: erp_db}]

N 个技术字段 → 聚合成 → 1 个业务对象
```

### 2.2 各层精确映射

| Workspace 层 | 本体对应 | 关系性质 | 说明 |
|---|---|---|---|
| **数据层**（技术元数据） | `SourceBindingDef.FieldMap` | N:1 | 多个技术字段映射到一个业务属性 |
| **工具层**（执行能力） | `ActionDef` 的执行承载 | 1:1 | 本体声明 Action 意图，工具提供实现 |
| **知识层**（规则/经验） | `LogicDef` 结构化收编 | N:M | 知识文档经萃取后成为结构化 Logic |
| **技能层**（场景编排） | 跨实体的复合 Action 序列 | 1:N | 一个技能可能编排多个 Action |
| **任务层**（有状态执行） | `EventTypeDef` 触发 | 触发关系 | 事件是无状态声明，任务是有状态执行容器 |

### 2.3 Task vs Event 精确区分

| 维度 | Workspace Task | 本体 EventTypeDef |
|------|---------------|-------------------|
| 本质 | 执行实例（有状态工作单元） | 类型声明（定义"什么事可以发生"） |
| 状态 | pending → active → done → archived | 无状态 — 纯定义 |
| 实例化 | 每次创建一个 Task 实例 | 事件发生时产生 Event Instance |
| 生命周期 | 有 progress / findings / conclusion | 无 — 发生即结束 |
| 触发关系 | Event 发生 → 可能创建 Task | Task 执行 → 可能产生 Event |

**正确的关联方式**：

```
EventTypeDef（本体声明"合同签订事件"存在）
    │ 事件实例发生
    ▼
Task 被创建（"处理福田合同#2026-001"）
    │ Task 执行过程中
    ▼
调用 LogicDef 做裁决
    │ 裁决需要行动
    ▼
调用 ActionDef → Workspace 工具层执行
    │ 执行完成
    ▼
可能产生新 Event（"收入已确认"）→ 触发下游 Task
```

### 2.4 SourceBindingDef 作为数据层桥梁

```yaml
# 本体中的 SourceBinding 定义了"技术元数据如何聚合成业务属性"
entity_types:
  Contract:
    bound_sources:
      - key: crm_contract_api
        provider_type: system
        binds_entity: Contract
        field_map:
          # 技术字段 → 业务属性
          contract_no: contract_id
          cust_name: customer_name
          pay_terms: payment_terms
        identity_map:
          contract_no: contract_id
      - key: erp_invoice_db
        provider_type: system
        binds_entity: Contract
        field_map:
          inv_number: invoice_no
          total_amt: amount
```

Workspace 数据层注册的是 `crm_contract_api`、`erp_invoice_db` 这些**技术数据源**。
本体通过 SourceBinding 的 `field_map` 把它们**聚合成业务对象**。

---

## 3. 集成接口定义

### 3.1 接口总览

```
Claw → Harvest HTTP API
────────────────────────

/api/cognitive/             — OAG 访问（查询本体知识）
/api/cognitive/meta-models  — 元模型自省（结构定义查询）
/api/ask                   — 推理服务（自然语言 → 结构化回答）
/api/factingestion/        — 事实摄入（候选事实写入）
/api/changeflow/           — 本体变更（提议/审批/应用）
/api/sandbox/              — 推演沙箱（what-if 分析）
/api/model/                — 模型元信息（ModelPack 状态）
```

### 3.2 元模型自省接口（Meta-Model Introspection）

Claw 通过元模型自省理解"本体的结构定义是什么"，用于 Setup 时自动配置和运行时结构查询：

```
GET /api/cognitive/meta-models
Response:
  { "meta_models": [
      { "name": "entity_type", "alias": "实体类型", "category": "structural",
        "field_count": 12, "ref_count": 3, "instance_count": 5, "has_lifecycle": false },
      { "name": "logic", "alias": "事理", "category": "behavioral",
        "field_count": 12, "ref_count": 3, "instance_count": 8, "has_lifecycle": false },
      ...
    ],
    "total": 12,
    "model_version": "1.0" }

GET /api/cognitive/meta-models/{name}
Response:
  { "name": "entity_type", "alias": "实体类型",
    "description": "业务聚合对象的类型定义...",
    "category": "structural",
    "fields": [
      { "name": "alias", "type": "string", "required": true, "description": "..." },
      { "name": "cognitive_domain", "type": "enum", "enum_values": [...] },
      ...
    ],
    "references": [
      { "field": "properties", "target": "property", "cardinality": "1:N" },
      ...
    ],
    "constraints": [...],
    "instance_count": 5,
    "topology": [...],
    "statistics": { "total": 5, "by_domain": {"business_operation": 3, ...} } }

GET /api/cognitive/meta-models-topology
Response:
  { "nodes": [...],
    "edges": [
      { "from": "entity_type", "to": "property", "field": "properties", "cardinality": "1:N" },
      { "from": "logic", "to": "entity_type", "field": "applies_to", "cardinality": "N:1" },
      ...
    ] }
```

**Claw 集成模式**：
- **Setup 阶段**：Claw 调用 `GET /api/cognitive/meta-models` + `GET /api/cognitive/meta-models-topology`
  - 根据元模型清单了解本体有哪些概念
  - 根据 `source_binding` 实例知道有哪些技术数据源需要注册到工具层
  - 根据 `action` 实例知道有哪些行动需要映射到工具
  - 根据拓扑图配置知识层（哪些 Logic 关联哪些 Entity）
- **运行时**：Agent 查询 `GET /api/cognitive/meta-models/{name}` 理解结构定义
  - 在执行任务前了解"合同有哪些属性、来历是什么"
  - 在知识萃取时对照元模型定义做结构化收编

### 3.3 OAG 访问接口

Workspace Agent 通过 OAG 查询获取业务事实：

```
POST /api/cognitive/oag/query
Request:  oag.QueryRequest
Response: oag.OAGQueryResult

查询类型：
  object_lookup    — 按 ID 取实体
  object_search    — 按类型+过滤搜索
  relation_lookup  — 取关系
  neighborhood     — 图遍历
  evidence_lookup  — 溯源
```

**Claw 侧封装**：Workspace 工具层注册一个 `harvest_oag_query` tool，Agent 通过 tool call 间接调用。

### 3.4 推理服务接口

```
POST /api/ask
Request:
  { "query": "福田合同是否满足收入确认条件？",
    "tenant_id": "t_001",
    "context": { ... } }
Response:
  { "answer": { "answer": "...", "conclusion": {...}, "citations": [...] },
    "trace": { "intent": {...}, "plan": {...}, "oag_queries": [...], "rule_evaluations": [...] } }
```

**裁决回调**：当 reasoning engine 遇到 `resolution=reasoning` 的 Logic 时，返回 `needs_llm` 标记。Claw 侧补充 LLM 裁决后可通过以下接口回注：

```
POST /api/ask/supplement
Request:
  { "trace_id": "reason_trace_001",
    "logic_id": "revenue_timing_check",
    "llm_verdict": { "satisfied": true, "confidence": 0.92, "reason": "..." } }
```

### 3.5 事实摄入接口

Claw Agent 从文档/对话中萃取候选事实后，推送到 Harvest：

```
POST /api/factingestion/handoff
Request:
  { "run_id": "claw_extract_001",
    "task_id": "task_contract_read_001",
    "candidates": [
      { "entity_candidate": {
          "entity_type": "Contract",
          "identity_fields": { "contract_id": "FT-2026-001" },
          "properties": { "customer_name": "福田", "payment_terms": "30天" },
          "confidence": 0.95 },
        "provenance_context": {
          "origin": { "source_id": "claw_doc_extract", "raw_item_id": "doc_001" },
          "derivation": { "pipeline": "claw_llm_extract", "model_id": "deepseek-v4" } }
      }
    ] }
Response:
  { "durable": true, "accepted": 1, "needs_review": 0, "rejected": 0 }
```

### 3.6 本体变更接口

```
POST /api/changeflow/draft
Request:
  { "kind": "add_property",
    "entity_type": "Contract",
    "field": "warranty_period",
    "field_type": "integer",
    "description": "质保期(月)",
    "reason": "合同解读发现需要该字段",
    "source": { "type": "sandbox", "id": "sandbox_001" } }
Response:
  { "flow_id": "cf_001", "status": "draft_created", "plan": {...} }

POST /api/changeflow/{flow_id}/approve
POST /api/changeflow/{flow_id}/reject
POST /api/changeflow/{flow_id}/apply
```

### 3.7 推演沙箱接口

```
POST /api/sandbox/fork
Request:
  { "id": "sandbox_revenue_test_001",
    "seed_entity_types": ["Contract"],
    "seed_limit": 50 }
Response:
  { "sandbox_id": "sandbox_revenue_test_001", "base_version": "1.0", "entity_count": 50 }

POST /api/sandbox/{id}/hypothesize
Request:
  { "type": "add_property",
    "entity_type": "Contract",
    "field": "revenue_recognition_date",
    "new_value": { "type": "string", "required": true },
    "reason": "测试收入确认时点字段" }

POST /api/sandbox/{id}/deduce
Request:
  { "logic_id": "revenue_5step_check",
    "entity_type": "Contract",
    "entity_id": "ent_ft_001",
    "props": { "contract_id": "FT-2026-001", "payment_terms": "30天" } }
Response:
  { "logic_id": "revenue_5step_check",
    "satisfied": true,
    "confidence": 1.0,
    "reason": "expression evaluated: ...",
    "duration": "2ms" }

POST /api/sandbox/{id}/simulate
Request:
  { "event_type": "contract_signed",
    "payload": { "contract_id": "FT-2026-001", "amount": 500000 } }
Response:
  { "event_type": "contract_signed",
    "effects": [
      { "effect_type": "trigger_logic", "target_id": "revenue_5step_check", "triggered": true },
      { "effect_type": "trigger_logic", "target_id": "risk_assessment", "triggered": false, "result": "needs_llm" }
    ] }

GET /api/sandbox/{id}/diff
POST /api/sandbox/{id}/commit
DELETE /api/sandbox/{id}
```

---

## 4. Workspace ↔ Harvest 集成模式

### 4.1 Workspace 配置时（Setup）

```
安装 ModelPack 到 Harvest
    │
    ▼
Claw 查询 GET /api/cognitive/meta-models
    │ 获取 12 种元模型清单 + 各自实例数
    ▼
Claw 查询 GET /api/cognitive/meta-models-topology
    │ 获取元模型引用拓扑图
    ▼
Claw 查询 GET /api/cognitive/meta-models/entity_type
    │ 获取所有 EntityType 定义 + SourceBinding 列表
    ▼
自动配置 Workspace：
    ├── 数据层：注册 SourceBinding 中声明的技术数据源
    │     (crm_api, erp_db, doc_parser ... 每个注册为一个 tool)
    ├── 工具层：为每个 ActionDef 注册对应的 tool
    │     (ActionDef.SkillRef.skill_id → tool 映射)
    ├── 知识层：加载 LogicDef 摘要到 Memory L2
    │     (每条 Logic 的 intent + resolution 写入知识文件)
    ├── 任务模板：基于 EventTypeDef.Triggers 生成任务模板
    │     (每种事件类型 → 一个可实例化的任务模板)
    └── 元模型缓存：缓存拓扑图供 Agent 运行时结构查询
          (避免每次推理都回调 Harvest 取元模型定义)
```

### 4.2 Workspace 运行时（Runtime）

```
┌─────────────────────────────────────────────────────────────┐
│  Claw Workspace (Agent 运行时)                               │
│                                                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐    │
│  │ Soul     │  │ Memory   │  │ Task     │  │ Skill    │    │
│  │ (角色)   │  │ (记忆)   │  │ (任务)   │  │ (技能)   │    │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘    │
│       │              │              │              │          │
│       │   ┌──────────┴──────────────┴──────────────┘          │
│       │   │  Tool Registry (工具注册表)                        │
│       │   │  ├── harvest_oag_query     → POST /api/cognitive  │
│       │   │  ├── harvest_ask           → POST /api/ask        │
│       │   │  ├── harvest_handoff       → POST /api/factingest │
│       │   │  ├── harvest_sandbox_fork  → POST /api/sandbox    │
│       │   │  ├── crm_api_read         → (直接技术数据源)      │
│       │   │  ├── erp_db_query         → (直接技术数据源)      │
│       │   │  └── calc_interest.py     → (确定性脚本)          │
│       │   └──────────────────────────────────────────────────  │
└───────┼────────────────────────────────────────────────────────┘
        │
        │  HTTP
        ▼
┌─────────────────────────────────────────────────────────────┐
│  Harvest (本体服务)                                           │
│  cognitive-server :9902                                       │
│  ├── OAG Service (查询)                                      │
│  ├── Reasoning Engine (推理)                                  │
│  ├── FactIngestion Processor (摄入)                          │
│  ├── ChangeFlow StateMachine (变更)                          │
│  └── Sandbox Manager (推演)                                   │
│       │                                                       │
│       │  library call                                         │
│       ▼                                                       │
│  ┌────────────────────────────────┐                          │
│  │  dintal-ontology (内核)         │                          │
│  │  Kernel · Schema · Registry    │                          │
│  │  Projector · Sandbox · OAG     │                          │
│  └────────────────────────────────┘                          │
└─────────────────────────────────────────────────────────────┘
```

### 4.3 关键交互序列

#### A. Agent 执行业务任务

```
1. Claw 创建 Task（"核验福田合同收入确认"）
2. Skill 触发 → 调 tool: crm_api_read 获取合同原始字段
3. Skill 调 tool: harvest_handoff 推送候选事实到 Harvest
4. Harvest factingestion 评估 → 写入 Registry
5. Skill 调 tool: harvest_ask 问"该合同是否满足确认条件"
6. Harvest reasoning 执行：
   - 确定性规则 pass → 返回结论
   - 或 needs_llm → Claw LLM 补充裁决 → 回注
7. Task 记录 findings，更新 progress
8. Task done
```

#### B. Agent 探索性推演

```
1. Claw 创建 Task（"分析新增质保期字段的影响"）
2. Skill 调 tool: harvest_sandbox_fork 创建沙箱
3. Skill 调 tool: harvest_sandbox_hypothesize 添加字段
4. Skill 调 tool: harvest_sandbox_deduce 跑现有规则看影响
5. Skill 调 tool: harvest_sandbox_simulate 模拟事件连锁
6. Agent 评估结果 → 决定是否 commit
7. 如果 commit → 生成 EvolutionRequest → 走审批
8. Task 记录 findings + outputs
```

#### C. 知识萃取飞轮

```
1. 用户上传法规文档 → Claw 接收
2. Claw LLM 萃取规则（结构化为 LogicDef 候选）
3. 调 tool: harvest_sandbox_fork 创建沙箱
4. sandbox.Hypothesize(add_logic: 新规则)
5. sandbox.Deduce() 用现有数据验证新规则效果
6. 如果效果好 → sandbox.Commit() → EvolutionRequest
7. 审批通过 → Kernel.Apply() → 生产本体更新
8. Claw Memory 更新 L2（新规则摘要写入知识文件）
```

---

## 5. 推演沙箱集成

### 5.1 沙箱在架构中的位置

```
┌────────────────────────────────────────────────┐
│  Claw Workspace                                 │
│                                                 │
│  Agent 发起推演需求（假设/验证/模拟）            │
│       │                                         │
│       │ tool: harvest_sandbox_*                  │
└───────┼─────────────────────────────────────────┘
        │ HTTP
        ▼
┌────────────────────────────────────────────────┐
│  Harvest — Sandbox Manager                      │
│                                                 │
│  管理多个并发沙箱实例的生命周期                   │
│  ├── Fork()      → 创建沙箱                    │
│  ├── Get(id)     → 获取沙箱引用                 │
│  ├── List()      → 列出活跃沙箱                 │
│  └── GC()        → 超时回收                    │
│       │                                         │
│       │ library call                            │
│       ▼                                         │
│  ┌──────────────────────────────────────┐      │
│  │  ontology/sandbox.Sandbox             │      │
│  │                                       │      │
│  │  base (只读 Snapshot 引用)            │      │
│  │  overlay (可写 OntologyModel)         │      │
│  │  registry (memstore, 临时实例)        │      │
│  │  trace (推演轨迹)                     │      │
│  │                                       │      │
│  │  Hypothesize / Deduce / Simulate      │      │
│  │  Diff / Commit / Discard              │      │
│  └──────────────────────────────────────┘      │
└────────────────────────────────────────────────┘
```

### 5.2 沙箱与 Claw 进程沙箱的区别

| 维度 | Claw 进程沙箱 (internal/sandbox) | 本体推演沙箱 (ontology/sandbox) |
|------|----------------------------------|--------------------------------|
| 隔离对象 | 操作系统进程 (文件/网络) | 本体模型 + 实例数据 |
| 隔离方式 | Docker / seatbelt / seccomp | Fork-on-Write + memstore |
| 用途 | 安全执行 shell/脚本 | 安全推演规则/假设/模拟 |
| 生命周期 | 单次命令执行 | 可持续多次操作后 Commit/Discard |
| 状态 | 无状态（每次独立） | 有状态（累积假设和推演轨迹） |
| 安全保证 | 不逃逸主机 | 不污染生产本体 |

### 5.3 Claw 对沙箱的使用模式

**模式 A：验证型**（先验证再提交）
```
fork → hypothesize → deduce(N次) → 满意? → commit : discard
```

**模式 B：对比型**（A/B 规则对比）
```
fork(sandbox_a) → hypothesize(规则A)
fork(sandbox_b) → hypothesize(规则B)
deduce(sandbox_a, 同一批数据)
deduce(sandbox_b, 同一批数据)
compare results → 选更优的 → commit
```

**模式 C：模拟型**（事件连锁分析）
```
fork → simulate(event_A) → 看 effects → simulate(event_B) → 看 effects → report
```

---

## 6. Harvest 向 Claw 暴露的工具注册规范

### 6.1 工具定义格式

Claw 的 Tool Registry 需要以下格式注册 Harvest 提供的能力：

```json
{
  "tools": [
    {
      "name": "harvest_oag_query",
      "description": "查询本体知识图谱（实体/关系/证据）",
      "category": "data_access",
      "endpoint": "POST /api/cognitive/oag/query",
      "parameters": {
        "query_type": { "type": "string", "enum": ["object_lookup","object_search","neighborhood","evidence_lookup"] },
        "entity_types": { "type": "array", "items": { "type": "string" } },
        "object_ids": { "type": "array", "items": { "type": "string" } },
        "filters": { "type": "object" },
        "limit": { "type": "integer", "default": 50 }
      }
    },
    {
      "name": "harvest_ask",
      "description": "基于本体推理回答业务问题（带溯源）",
      "category": "reasoning",
      "endpoint": "POST /api/ask",
      "parameters": {
        "query": { "type": "string", "required": true },
        "tenant_id": { "type": "string" }
      }
    },
    {
      "name": "harvest_handoff",
      "description": "将萃取的候选事实推送到本体事实摄入管道",
      "category": "data_write",
      "endpoint": "POST /api/factingestion/handoff",
      "parameters": {
        "candidates": { "type": "array", "required": true }
      }
    },
    {
      "name": "harvest_sandbox_fork",
      "description": "创建本体推演沙箱（what-if 分析）",
      "category": "sandbox",
      "endpoint": "POST /api/sandbox/fork"
    },
    {
      "name": "harvest_sandbox_deduce",
      "description": "在沙箱中执行规则演绎",
      "category": "sandbox",
      "endpoint": "POST /api/sandbox/{id}/deduce"
    },
    {
      "name": "harvest_sandbox_simulate",
      "description": "在沙箱中模拟事件连锁效果",
      "category": "sandbox",
      "endpoint": "POST /api/sandbox/{id}/simulate"
    }
  ]
}
```

### 6.2 工具层 vs 本体 ActionDef 的映射

```
本体 ActionDef                      Workspace 工具层
──────────────                      ─────────────────

ActionDef {                         Tool Registration {
  id: "contract_risk_check"           name: "contract_risk_check"
  skill_ref: {                        description: "合同风险检查"
    skill_id: "risk_eval"             category: "action"
    runtime_owner: "harvest"          endpoint: POST /api/action/execute
  }                                   parameters: { entity_id, entity_type }
  target_entity: "Contract"         }
  preconditions: [...]
  effects: [...]
}

→ Harvest 负责执行确定性部分（preconditions 校验 + deterministic 规则）
→ Claw 负责补充 LLM 裁决部分（resolution=reasoning 的 logic）
```

---

## 7. 数据流全景

```
                    ┌─────────────────────────┐
                    │  外部数据源               │
                    │  CRM · ERP · 文档 · API  │
                    └───────────┬─────────────┘
                                │
                    ┌───────────┼─────────────┐
                    │           │             │
               直接工具      Claw LLM       SupplyRuntime
               (API/DB)      萃取           (自动采集)
                    │           │             │
                    ▼           ▼             ▼
        ┌─────────────────────────────────────────┐
        │        Harvest: factingestion            │
        │  TrustGate → 去重 → 合并 → Registry     │
        └─────────────────────┬───────────────────┘
                              │
                              ▼
        ┌─────────────────────────────────────────┐
        │        Harvest: OAG (事实查询层)         │
        │  object_lookup · search · neighborhood   │
        └─────────────────────┬───────────────────┘
                              │
              ┌───────────────┼───────────────┐
              │               │               │
         cognitive        reasoning        sandbox
         (视图投影)       (推理裁决)       (推演模拟)
              │               │               │
              └───────────────┼───────────────┘
                              │
                              │ HTTP API
                              ▼
        ┌─────────────────────────────────────────┐
        │        Claw: Workspace                   │
        │  Tool Registry → Agent → Task → Skill   │
        │       │                                  │
        │       ├── LLM (裁决/萃取/生成)           │
        │       ├── Memory (知识记忆)              │
        │       ├── IM (飞书/卡片)                 │
        │       └── UI (应用界面)                  │
        └─────────────────────────────────────────┘
```

---

## 8. 架构红线

| # | 红线 | 违反后果 |
|---|------|---------|
| 1 | Harvest 不持有 LLM provider | Agent 行为不可控 |
| 2 | Claw 不直连 MySQL Registry | 数据一致性被破坏 |
| 3 | Claw 不修改本体定义（必须走 ChangeFlow） | 本体版本管理失控 |
| 4 | Ontology 不 import Harvest/Claw | 循环依赖，无法独立测试 |
| 5 | 推演沙箱不写生产 Registry | 推演污染生产数据 |
| 6 | 沙箱 Commit 必须走 Evolver 审批 | 未审批变更进入生产 |
| 7 | 技术元数据通过 SourceBinding.FieldMap 聚合，不直接暴露给 Agent | Agent 看到原始表结构，违反抽象 |
| 8 | Task 不等于 Event — Task 有状态，Event 是声明 | 混淆导致状态管理错乱 |
