# 11 — 业务能力运行时（GraphSkill Runtime）

配套设计：[SOP发现能力](SOP发现能力.md)说明如何从文档、模板、访谈和修改记录发现带证据的 Procedure 候选，并通过人工门禁沉淀为领域规程。

> 状态: Draft
> 日期: 2026-06-14
> 范围: dintal-harvest (skill engine) + dintal-ontology (entity state)

## 1. 定位

业务能力（GraphSkill）是推理中心的**结构化执行单元**：
- 可被自然语言命中
- 按声明式步骤执行（OAG 取数 + LLM 推理）
- 输出结构化结果（judgment + basis + proposal）
- 强制证据链
- propose_only 治理（人确认后才触发 Action）

与 Claw Skill 的区别：

| | Claw Skill (L2) | 业务能力 (L1) |
|---|---|---|
| 归属 | DinTalClaw 运行时 | dintal-harvest 推理中心 |
| 本质 | LLM prompt + tool 组合 | 对象图上的结构化推理 |
| 执行者 | LLM 自由编排 | 引擎按声明步骤执行 |
| 输出 | 自由文本 | 结构化 schema 约束 |
| 可验证 | 弱 | 强（每步有数据源） |

Claw Skill 可调用业务能力作为 tool。

## 2. SkillPack 规格

每个业务能力是一个独立 YAML 文件，放在 `skill_packs/` 目录。

### 2.1 完整结构

```yaml
id: assess-task-overdue-risk        # 全局唯一
version: "1.0"
name: 任务超期风险评估
description: 评估督办任务是否存在超期风险

# 意图触发词 — 注入 L0 SynonymIndex
triggers:
  - "超期"
  - "逾期"

# 输入要求
input:
  target:
    entity_type: Task              # 目标对象类型
    required: true
  context:                         # 需要的关系上下文
    - relation: assigned_to
    - relation: receives

# 执行步骤（顺序执行）
steps:
  - id: fetch-task
    type: oag_query                # 数据查询
    query:
      type: object_lookup
      entity_id: "$target.id"
      select: [TASK_NAME, STATUS0, XIAOHAO_DATE]  # 属性投影

  - id: eval-risk
    type: llm_eval                 # LLM 推理
    prompt: |
      你是风险评估专家...
      ## 任务信息
      {{fetch-task}}
    input_refs: [fetch-task]

# 输出 schema
output:
  schema:
    risk_level: { type: enum, values: [high, medium, low] }
    basis: { type: array, items: string }
    proposal: { type: string }

# 证据要求
evidence: required

# 治理模式
governance:
  mode: propose_only
  confirm_action: send-reminder
```

### 2.2 步骤类型

| type | 用途 | 关键字段 |
|------|------|---------|
| `oag_query` | 从对象图取数据 | query (type/entity_id/relation/filter/select) |
| `logic_eval` | 纯规则计算（确定性） | logic_ref, input_refs |
| `llm_eval` | LLM 推理 | prompt, input_refs |

### 2.3 属性投影 (select)

`oag_query` 步骤可声明 `select` 字段列表，运行时只保留声明的属性。未声明则返回全部。

目的：控制进入 LLM prompt 的上下文量，避免 token 浪费。

### 2.4 prompt 模板

`llm_eval` 的 prompt 支持 `{{step-id}}` 占位符，运行时替换为前序步骤的查询结果。

## 3. 执行流程

```
用户: "这个任务有超期风险吗"
     │
意图路由 (L0 synonym 命中 "超期")
     │
SkillEngine.Match → assess-task-overdue-risk
     │
SkillEngine.Execute:
     ├─ fetch-task      → OAG.Lookup (投影 select 字段)
     ├─ fetch-feedback  → OAG.Neighborhood
     ├─ fetch-reminders → OAG.Neighborhood
     ├─ fetch-unit      → OAG.Neighborhood
     └─ eval-risk       → LLM.Eval (渲染 prompt + schema 约束)
     │
SkillResult:
     ├─ output: { risk_level, days_remaining, basis, proposal }
     ├─ evidence: 每步关联数据来源
     └─ governance: { mode: propose_only, status: awaiting_confirmation }
     │
→ 推理引擎 → API → 前端展示 + 确认按钮
```

## 4. 对象状态

### 4.1 类型生命周期 (lifecycle_state)

平台级，管理对象类型成熟度：

```
Experimental → Active → Deprecated
```

对应 Palantir 的 Object Type Status。

### 4.2 实例业务状态 (business_state)

业务定义，声明在 EntityTypeDef.States：

```yaml
entity_types:
  Task:
    states:
      values: [未下发, 执行中, 已催办, 已逾期, 已办结, 已销号]
      default: 未下发
```

系统只记录状态迁移（entity_state_history 表），不做 track_changes / 关键属性追踪。

### 4.3 设计原则

- 业务能定义状态枚举就够了
- 系统自动记录状态迁移
- 不奢求业务定义"什么是关键变化"
- Snapshot 只含 identity + state + valid relations + 最近迁移记录

## 5. 引擎集成

```go
// reasoning.EngineConfig
type EngineConfig struct {
    ...
    Skill *skill.Engine  // 业务能力引擎（可选）
}

// Ask 方法优先匹配 skill
func (e *Engine) Ask(ctx, query) {
    if skillID, conf, ok := e.skill.Match(query); ok && conf > 0.5 {
        return e.executeSkill(ctx, query, skillID, intent)
    }
    // 原有逻辑...
}
```

SkillPack 的 triggers 在启动时注入 SynonymIndex（Priority=7），命中后走 skill 分支。

## 6. 治理模式

第一阶段只有 `propose_only`：

```
SkillResult.governance.status = "awaiting_confirmation"
     │
人确认 → ActionEngine.Execute(confirm_action)
     │     ├─ 校验 preconditions
     │     ├─ 执行 effects
     │     └─ 记录证据
     │
人拒绝 → 记录拒绝原因 → 结束
```

## 7. 目录结构

```
dintal-harvest/
├── skill/
│   ├── engine.go      # Engine: Load / Match / Execute
│   ├── loader.go      # YAML 加载器
│   └── types.go       # SkillPack / SkillResult / interfaces
├── skill_packs/
│   ├── assess-task-overdue-risk.yaml
│   └── overview-special-item-progress.yaml
└── reasoning/
    └── engine.go      # skill 分支集成

dintal-ontology/
├── schema/types.go    # EntityTypeDef.States (EntityStatesDef)
├── registry/entity.go # LifecycleState 枚举
└── store/mysql/
    ├── migrate.go     # entity_state_history DDL
    └── registry.go    # UpdateBusinessState + QueryStateHistory
```

## 8. 红线

- SkillEngine 不持有 LLM — LLM 由框架层注入
- 不自动写回 — 第一阶段只 propose
- 证据必须关联数据源 — 没有 evidence 的 output 不合法
- 不引入外部队列 — goroutine 内执行
- 不做 track_changes — 只靠状态迁移
- select 投影是能力声明的一部分 — 不允许运行时扩大范围
