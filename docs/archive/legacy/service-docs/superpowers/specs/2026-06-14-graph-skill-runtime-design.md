# GraphSkill Runtime 最小闭环 — 设计规格

> 日期: 2026-06-14
> 状态: Draft
> 范围: dintal-harvest (skill engine) + dintal-ontology (entity state)

## 1. 目标

将"事理/技能节点"从概念变为可执行的运行单元：

- 可被自然语言命中
- 可编排执行（OAG 查询 + Logic 计算）
- 可输出结构化结果（judgment + basis + proposal）
- 可留下证据链
- 可治理（propose_only，人确认后才触发 Action）

第一阶段只做 read/propose 模式，不做自动写回。

## 2. 整体定位

```
Layer 2 (Claw)     调用 Graph Skill 作为 tool
                      │
Layer 1 (Harvest)  ┌──▼─────────────────────────────┐
                   │  推理引擎 (reasoning.Engine)     │
                   │    ├─ 意图路由 → 命中 Skill      │
                   │    ├─ SkillEngine 加载+执行      │
                   │    └─ 输出 SkillResult (propose) │
                   └──────────────────────────────────┘
                      │
Layer 0 (Ontology)  OAG 查询 / Logic 计算 / Entity 状态读写
```

GraphSkill 不是 Claw Skill，是推理中心的结构化执行单元：可复现、有证据链、输出有 schema。

**与 Claw Skill 的关系：**

| | Claw Skill | Graph Skill |
|---|---|---|
| 归属 | DinTalClaw 运行时 (Layer 2) | dintal-harvest 推理中心 (Layer 1) |
| 本质 | LLM prompt + tool 组合 | 对象图上的结构化推理单元 |
| 触发 | 用户对话 → LLM 选 skill | 意图命中 → 引擎调度 |
| 执行者 | LLM 编排 tool 调用 | 推理引擎按声明步骤执行 |
| 输出 | 自由文本回复 | 结构化结果 (judgment + basis + proposal) |
| 可验证性 | 弱 (LLM 黑盒) | 强 (每步有数据源和规则引用) |

Claw Skill 可调用 Graph Skill 作为 tool，Graph Skill 是 Claw 的能力供给。

## 3. 技能规格 (SkillPack)

### 3.1 存放位置

独立 YAML 文件，放在 `skill_packs/` 目录：

```
dintal-harvest/
└── skill_packs/
    ├── assess-task-overdue-risk.yaml
    ├── check-feedback-quality.yaml
    └── overview-special-item-progress.yaml
```

### 3.2 规格结构

```yaml
# === 元信息 ===
id: assess-task-overdue-risk        # 全局唯一
version: "1.0"
name: 任务超期风险评估
description: 评估督办任务是否存在超期风险

# === 意图触发 ===
triggers:                            # 注入 intent.Router synonym index
  - "超期"
  - "逾期"
  - "到期"
  - "风险"

# === 输入要求 ===
input:
  target:
    entity_type: Task                # 需要一个目标对象
    required: true
  context:                           # 可选：需要哪些关系上下文
    - relation: assigned_to
    - relation: receives

# === 执行步骤（顺序执行）===
steps:
  - id: step-id
    type: oag_query | logic_eval     # 步骤类型
    query: { ... }                   # oag_query 参数
    logic_ref: logic-id              # logic_eval 引用
    input_refs: [prior-step-ids]     # logic_eval 的数据来源

# === 输出 schema ===
output:
  schema:
    field_name: { type: enum|number|boolean|string|array, ... }

# === 证据要求 ===
evidence: required | optional

# === 治理模式 ===
governance:
  mode: propose_only                 # 第一阶段唯一模式
  confirm_action: action-id          # 人确认后触发的 ActionDef
```

### 3.3 与本体的关系

- `triggers` → 注入 intent.Router
- `steps[].logic_ref` → 指向本体 LogicDef
- `governance.confirm_action` → 指向本体 ActionDef
- SkillPack 是执行规格，本体是领域声明，互为引用

## 4. 对象状态改造

### 4.1 核心原则

- 业务状态由业务人员在本体建模时定义
- Logic 计算状态（只读、判断"应该是什么"）
- Action 变更状态（写入，需人确认）
- 系统只负责承载和执行

### 4.2 本体声明 (EntityTypeDef 扩展)

```yaml
entity_types:
  - name: Task
    states:
      values: [未下发, 执行中, 已催办, 已逾期, 已办结, 已销号]
      default: 未下发

  - name: Feedback
    states:
      values: [待提交, 已提交, 审核通过, 已退回]
      default: 待提交
```

### 4.3 存储改造 (Entity 表)

```sql
ALTER TABLE entity ADD COLUMN business_state VARCHAR(64) DEFAULT '';
ALTER TABLE entity ADD COLUMN state_changed_at DATETIME NULL;
ALTER TABLE entity ADD COLUMN state_basis JSON NULL;
```

### 4.4 读写分离

```
Logic (只读): task-overdue-risk → 判断出"应为已逾期"
Action (写入): mark-task-overdue → 写入 business_state = "已逾期"
                                → propose_only 模式下需人确认
```

## 5. 执行闭环

### 5.1 端到端流程

```
1. 用户："落实XX政策这个任务有超期风险吗"
       │
2. intent.Router
       ├─ L0 synonym 命中 "超期" → 匹配 skill: assess-task-overdue-risk
       ├─ 解析 target: Task "落实XX政策"
       │
3. SkillEngine.Execute(skillID, target)
       ├─ 加载 skill_packs/assess-task-overdue-risk.yaml
       ├─ 校验 input (target 存在、类型匹配)
       │
4. 逐步执行 steps:
       ├─ fetch-task     → OAG.Lookup  → 任务详情
       ├─ fetch-feedback → OAG.Search  → 反馈记录列表
       ├─ fetch-reminders→ OAG.Search  → 催办记录列表
       ├─ eval-risk      → Logic.Eval  → risk_level=high
       │
5. 组装 SkillResult:
       ├─ output: { risk_level, days_remaining, basis, proposal }
       ├─ evidence: 每个 basis 关联到具体查询结果
       ├─ governance: { mode: propose_only, pending_action, status }
       │
6. 返回 (纳入 ReasoningTrace)
       ├─ → 推理引擎 → API → 前端展示
       └─ → 或 Claw Skill tool 调用 → LLM 组织回复
```

### 5.2 确认后写回流程（第一阶段）

```
SkillResult (status: awaiting_confirmation)
       │
       ├─ 人确认 → ActionEngine.Execute(confirm_action)
       │            ├─ 校验 preconditions (Logic 再算一次确认)
       │            ├─ 执行 effects (写 state / 创建记录)
       │            └─ 记录执行证据
       │
       └─ 人拒绝 → 记录拒绝原因 → 结束
```

## 6. 推理引擎改造

### 6.1 新增 SkillExecutor 接口

```go
// reasoning/skill.go

type SkillExecutor interface {
    // Execute 执行指定技能，返回结构化结果
    Execute(ctx context.Context, skillID string, target SkillTarget, params map[string]any) (*SkillResult, error)
    // Match 检查查询是否命中某个技能
    Match(query string) (skillID string, confidence float64, ok bool)
}

type SkillTarget struct {
    EntityID   string
    EntityType string
}

type SkillResult struct {
    SkillID    string
    Target     SkillTarget
    Output     map[string]any      // 按 output.schema 校验
    Evidence   []EvidenceItem
    Governance GovernanceState
    Steps      []StepTrace         // 每步执行记录
}

type EvidenceItem struct {
    StepRef string         // 关联到哪个 step
    Field   string         // 具体字段
    Value   any            // 值
    Source  string         // 数据来源
}

type GovernanceState struct {
    Mode          string   // propose_only
    PendingAction string   // confirm_action ID
    Status        string   // awaiting_confirmation | confirmed | rejected
}
```

### 6.2 Engine.Ask 扩展

```go
// Engine.Ask 中新增 skill 分支
func (e *Engine) Ask(ctx context.Context, req AskRequest) (*AskResponse, error) {
    intent := e.extractIntent(req)

    // 优先检查是否命中 Graph Skill
    if skillID, conf, ok := e.skill.Match(intent.Query); ok && conf > threshold {
        target := resolveTarget(intent)
        result, err := e.skill.Execute(ctx, skillID, target, nil)
        // 纳入 trace，格式化输出
        return formatSkillResponse(result), err
    }

    // 原有逻辑: OAG query / rule eval / chat fallback
    // ...
}
```

### 6.3 新增 StepSkillExec 步骤类型

与已有 `StepOAGQuery`、`StepRuleEval` 并列：

```go
const (
    StepOAGQuery  = "oag_query"
    StepRuleEval  = "rule_eval"
    StepSkillExec = "skill_exec"   // 新增
)
```

## 7. SkillEngine 实现

### 7.1 核心结构

```go
// harvest/skill/engine.go

type Engine struct {
    packs   map[string]*SkillPack   // 从 skill_packs/ 加载
    oag     OAGClient               // OAG 查询
    logic   LogicEvaluator          // Logic 计算
    router  *intent.Router          // 注入 triggers
}

func NewEngine(oag OAGClient, logic LogicEvaluator, router *intent.Router) *Engine
func (e *Engine) Load(dir string) error
func (e *Engine) Execute(ctx context.Context, skillID string, target SkillTarget, params map[string]any) (*SkillResult, error)
func (e *Engine) Match(query string) (skillID string, confidence float64, ok bool)
```

### 7.2 加载流程

1. 扫描 `skill_packs/*.yaml`
2. 解析为 `SkillPack` 结构
3. 把每个 pack 的 triggers 注入 intent.Router synonym index
4. 建立 skillID → pack 映射

### 7.3 执行流程

1. 查找 pack by skillID
2. 校验 input (target entity_type 匹配)
3. 遍历 steps 顺序执行：
   - `oag_query`: 调 OAG 查询，结果存入 step context
   - `logic_eval`: 调 Logic 计算，input_refs 从前序 step 取数据
4. 按 output.schema 校验并组装结果
5. 附加 evidence (从每步查询结果提取)
6. 设置 governance 状态

## 8. 督办业务样例

### 8.1 任务超期风险评估

**触发:** "落实XX政策这个任务有超期风险吗"

**SkillPack:** `skill_packs/assess-task-overdue-risk.yaml`

```yaml
id: assess-task-overdue-risk
version: "1.0"
name: 任务超期风险评估
description: 评估督办任务是否存在超期风险，输出风险等级+依据+建议

triggers:
  - "超期"
  - "逾期"
  - "到期"
  - "风险"
  - "来得及吗"

input:
  target:
    entity_type: Task
    required: true

steps:
  - id: fetch-task
    type: oag_query
    query:
      type: object_lookup
      entity_id: "$target.id"

  - id: fetch-feedback
    type: oag_query
    query:
      type: object_search
      entity_type: Feedback
      filter: { TASK_GUID: "$target.id" }

  - id: fetch-reminders
    type: oag_query
    query:
      type: object_search
      entity_type: Reminder
      filter: { TASK_GUID: "$target.id" }

  - id: eval-overdue-risk
    type: logic_eval
    logic_ref: task-overdue-risk
    input_refs: [fetch-task, fetch-feedback, fetch-reminders]

output:
  schema:
    risk_level: { type: enum, values: [high, medium, low] }
    days_remaining: { type: number }
    basis: { type: array, items: string }
    proposal: { type: string }

evidence: required
governance:
  mode: propose_only
  confirm_action: send-reminder
```

**执行结果:**

```json
{
  "skill_id": "assess-task-overdue-risk",
  "target": { "id": "task-001", "type": "Task", "name": "落实XX政策" },
  "output": {
    "risk_level": "high",
    "days_remaining": 2,
    "basis": [
      "距销号日期仅剩2天",
      "责任单位「市发改委」最近一次反馈在15天前",
      "已催办2次未见进展"
    ],
    "proposal": "建议立即发送催办函"
  },
  "evidence": [
    { "ref": "fetch-task", "field": "XIAOHAO_DATE", "value": "2026-06-16", "source": "督查编码系统" },
    { "ref": "fetch-feedback", "count": 3, "latest": "2026-05-30", "source": "督查编码系统" },
    { "ref": "fetch-reminders", "count": 2, "latest": "2026-06-01", "source": "督查编码系统" }
  ],
  "governance": {
    "mode": "propose_only",
    "pending_action": "send-reminder",
    "status": "awaiting_confirmation"
  }
}
```

### 8.2 反馈质量审核

**触发:** "市发改委的反馈合格吗"

```yaml
id: check-feedback-quality
version: "1.0"
name: 反馈质量审核
description: 审核责任单位提交的反馈是否达标

triggers:
  - "反馈合格"
  - "审核"
  - "反馈质量"
  - "达标"

input:
  target:
    entity_type: Feedback
    required: true

steps:
  - id: fetch-feedback
    type: oag_query
    query:
      type: object_lookup
      entity_id: "$target.id"

  - id: fetch-measures
    type: oag_query
    query:
      type: neighborhood
      entity_id: "$target.id"
      relation: includes_measure

  - id: fetch-implementations
    type: oag_query
    query:
      type: neighborhood
      entity_id: "$target.id"
      relation: includes_impl

  - id: eval-quality
    type: logic_eval
    logic_ref: feedback-quality-check
    input_refs: [fetch-feedback, fetch-measures, fetch-implementations]

output:
  schema:
    qualified: { type: boolean }
    issues: { type: array, items: string }
    proposal: { type: string }

evidence: required
governance:
  mode: propose_only
  confirm_action: mark-feedback-status
```

### 8.3 专项进度总览

**触发:** "XX专项整体进度怎么样"

```yaml
id: overview-special-item-progress
version: "1.0"
name: 专项进度总览
description: 汇总专项下所有任务的执行状态

triggers:
  - "进度"
  - "总览"
  - "整体情况"
  - "完成率"

input:
  target:
    entity_type: SpecialItem
    required: true

steps:
  - id: fetch-tasks
    type: oag_query
    query:
      type: neighborhood
      entity_id: "$target.id"
      relation: contains

  - id: eval-progress
    type: logic_eval
    logic_ref: special-item-progress
    input_refs: [fetch-tasks]

output:
  schema:
    total_tasks: { type: number }
    completed: { type: number }
    at_risk: { type: number }
    overdue: { type: number }
    completion_rate: { type: number }
    risk_tasks: { type: array, items: { task_name: string, risk: string } }
    proposal: { type: string }

evidence: required
governance:
  mode: propose_only
```

## 9. 目录结构

```
dintal-harvest/
├── skill/
│   ├── engine.go          # SkillEngine 加载+执行
│   ├── pack.go            # SkillPack YAML 结构定义
│   ├── loader.go          # YAML 加载器
│   ├── executor.go        # 步骤执行 (dispatch oag/logic)
│   └── result.go          # SkillResult + Evidence 类型
├── skill_packs/
│   ├── assess-task-overdue-risk.yaml
│   ├── check-feedback-quality.yaml
│   └── overview-special-item-progress.yaml
├── reasoning/
│   ├── engine.go          # 扩展 skill 分支
│   └── skill.go           # SkillExecutor 接口 + 集成
└── cognitive/
    └── transport/
        └── handlers_skill.go  # HTTP 端点 (可选，先走 /api/ask)
```

ontology 侧改动：

```
dintal-ontology/
├── schema/types.go        # EntityTypeDef 加 States 声明
└── store/mysql/
    └── migrate.go         # entity 表加 business_state 列
```

## 10. 边界和红线

- SkillEngine 不持有 LLM — 纯规则 + OAG 驱动
- 不自动写回 — 第一阶段只 propose
- 不替代 Claw Skill — 互为补充，Claw 可调 GraphSkill 作为 tool
- Logic 只读、Action 只写 — 职责不混
- 证据必须关联数据源 — 没有 evidence 的 output 不合法
- 不引入外部队列或消息中间件 — goroutine 内执行

## 11. 验收标准

最小闭环跑通的标志：

1. 能从 `skill_packs/` 加载一个技能 YAML
2. 用户说"落实XX政策有超期风险吗" → 意图命中该技能
3. 引擎按 steps 执行 OAG 查询 + Logic 计算
4. 返回结构化 SkillResult (judgment + basis + proposal)
5. ReasoningTrace 记录完整执行过程
6. governance 状态为 awaiting_confirmation
7. Entity 表能存储 business_state 字段
8. 确认后能触发 Action 写入状态变更

## 12. 后续演进（不在第一阶段）

- `auto_execute` 模式：置信度超阈值自动执行 Action
- `require_approval` 模式：指定审批人
- `batch_propose`：批量建议一次确认
- Object State Snapshot：标准化快照对象传给技能
- 技能编排：一个技能调用另一个技能（SkillPack 组合）
- 技能版本管理和热加载
- 技能执行指标监控
