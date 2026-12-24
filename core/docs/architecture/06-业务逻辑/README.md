# 业务逻辑模块设计

2026-12-24 新增 [AIP Logic 工作台产品与工程评审稿](aip-logic-studio/prd.md)：交互、节点调试、评测、部署、回退与追溯。使用合成数据，未批准生产切换。

> 2026-12-17 评审请先读 [AIP Logic v0.4](../technical/aip-logic.md) 和[本体元模型 v2.0](../05-本体/10-最终元模型-设计基线.md)。业务事项由对象或案卷持有状态，行动受规则约束，事件记录结果。Function 统一发布计算，AIP Logic 编排函数内部步骤。Skill 描述委托目标，Harness 记录每次执行和等待。四项图查询的迁移见技术稿第 4、7 节。旧业务旅程按[专项方案](../05-本体/13-Journey退役与业务状态迁移.md)迁移。
>
> 下文保留早期由 Skill 编排流程的设计，仅供追溯。

> 本文档定义 cognitive 平台的**业务逻辑模块**，是平台行为能力的核心。
> 业务逻辑模块包含 Function（纯计算）、Action（副作用操作）、Skill（编排流程）三类资产。
> 对标 Palantir AIP Logic + Workshop，提供 AI 辅助生成与手工编排能力。

## 1. 概述

### 1.1 定位

业务逻辑模块承载 cognitive 平台的**动态行为定义**，与企业本体（静态结构）形成完整的业务语义层。

本文档聚焦：
- Function/Action/Skill 的定义与边界
- AI 辅助生成与手工编排的工作流程
- 多种执行引擎的支持（JEXL/API/Serverless/MCP）
- 与企业本体的引用关系
- 测试与追溯机制

**业务逻辑不是什么：**不是应用层 UI，不是数据管道，不是规则引擎。它是业务行为的声明与实现。

### 1.2 设计目标

| 目标 | 说明 |
|------|------|
| AI 驱动生成 | 自然语言描述 → 结构化定义，对标 AIP Logic |
| 声明与实现分离 | Function 可以有多种执行体（JEXL/API/Serverless/MCP） |
| 可复用组合 | Function/Action 可被 Skill 引用，Skill 可调用其他 Skill |
| 可测试可追溯 | 测试用例管理，运行日志完整记录 |
| 分层清晰 | Function（无副作用）vs Action（有副作用）vs Skill（编排） |

### 1.3 系统架构约束

业务逻辑模块基于以下架构特征：

- **三层架构**：本体层（结构）→ 业务逻辑层（行为）→ 应用层（交互）
- **引用本体**：Function/Action 引用 Object/Relation，不定义新对象
- **暴露能力**：Skill 注册为 MCP Tool，供 Agent 调用
- **Palantir 对齐**：Function ≈ Palantir Function，Skill ≈ Workshop 编排
- **无 Shared Property/Interface**：暂不实现，用 Trait + 命名约定替代

---

## 2. 核心概念

### 2.1 三类资产

```
┌────────────────────────────────────────────────────┐
│ Function（函数）                                    │
│ 纯计算，无副作用，幂等                              │
├────────────────────────────────────────────────────┤
│ • 输入 → 计算 → 输出                               │
│ • 可以有多种执行体（JEXL/API/Serverless/MCP）      │
│ • 例：逾期判定、风险评分、年龄计算、货币格式化      │
└────────────────────────────────────────────────────┘
                      ↓ 被引用
┌────────────────────────────────────────────────────┐
│ Action（行动）                                      │
│ 副作用操作，改变数据，需权限审计                    │
├────────────────────────────────────────────────────┤
│ • 输入 → 执行 → 副作用 + 输出（可选）              │
│ • 可以引用 Function 作为前置条件                   │
│ • 例：创建项目、发送提醒、更新状态、删除供应商      │
└────────────────────────────────────────────────────┘
                      ↓ 被引用
┌────────────────────────────────────────────────────┐
│ Skill（技能）                                       │
│ 编排流程，组合 Function + Action，可被 Agent 调用  │
├────────────────────────────────────────────────────┤
│ • 多步骤：查询 → 循环 → 判定 → 操作                │
│ • 可以调用其他 Skill（组合）                       │
│ • 注册为 MCP Tool，暴露给 Agent                    │
│ • 例：检查逾期并提醒、生成报告、批量更新数据        │
└────────────────────────────────────────────────────┘
```

### 2.2 Function 的声明与实现

**声明层：**
```yaml
functions:
  isOverdue:
    name: 逾期判定
    description: "判断项目是否逾期"
    input:
      - name: project
        type: Object
        object_type: Project
      - name: current_date
        type: Date
    output:
      type: Boolean
    tags: [判定, 时间相关]
```

**实现层（四种方式）：**

```yaml
# 方式 1: 内嵌表达式（JEXL）
isOverdue:
  implementation:
    type: jexl
    expression: "project.due_date < current_date && project.status != 'completed'"
```

```yaml
# 方式 2: API 调用
isOverdue:
  implementation:
    type: api
    method: POST
    endpoint: "https://api.example.com/check-overdue"
    timeout: 5000
    request_mapping:
      projectId: "$.project.id"
      date: "$.current_date"
    response_mapping:
      result: "$.isOverdue"
```

```yaml
# 方式 3: Serverless 函数
isOverdue:
  implementation:
    type: serverless
    provider: aliyun_fc
    function: "overdue-checker"
    region: "cn-hangzhou"
    timeout: 10000
```

```yaml
# 方式 4: MCP Tool
isOverdue:
  implementation:
    type: mcp_tool
    tool_ref: "overdue_checker_v1"
    server: "business-logic-mcp"
```

### 2.3 Action 的定义

```yaml
actions:
  sendAlert:
    name: 发送提醒
    description: "向责任人发送项目逾期提醒"
    target_object: Project          # 作用对象
    input:
      - name: project
        type: Object
        object_type: Project
      - name: message
        type: String
    output:
      type: Object
      properties:
        success: Boolean
        message_id: String
    permissions: [project.alert]    # 权限要求
    auditable: true                 # 需要审计
    precondition:
      function: isOverdue           # 前置 Function
      condition: "result == true"
    implementation:
      type: backend_service
      service: notification-service
      endpoint: POST /alerts
```

### 2.4 Skill 的定义

```yaml
skills:
  checkOverdueAndAlert:
    name: 检查逾期项目并提醒
    description: "自动检查所有进行中的项目，对逾期项目发送提醒"
    input:
      - name: check_date
        type: Date
        default: "{{now}}"
    output:
      type: Object
      properties:
        total_checked: Number
        alerts_sent: Number
    steps:
      - id: query_projects
        type: query
        action: QueryObjects
        params:
          object_type: Project
          filter: "status == 'in_progress'"
          
      - id: check_each
        type: loop
        source: query_projects.result
        steps:
          - id: is_overdue
            type: function
            function: isOverdue
            input:
              project: "{{$loop.item}}"
              current_date: "{{$input.check_date}}"
              
          - id: send_alert
            type: action
            condition: "{{is_overdue.result}} == true"
            action: sendAlert
            input:
              project: "{{$loop.item}}"
              message: "项目逾期，请尽快处理"
              
      - id: summary
        type: return
        value:
          total_checked: "{{query_projects.result.length}}"
          alerts_sent: "{{check_each.sent_count}}"
```

---

## 3. 用例图

### 3.1 参与者与场景

```
┌─────────────────────────────────────────────────────┐
│ 参与者                                               │
├─────────────────────────────────────────────────────┤
│ • 业务分析师    用自然语言描述业务规则                │
│ • 本体设计师    手工定义 Function/Action             │
│ • AI 生成器     将自然语言转换为结构化定义            │
│ • 流程编排师    手工编排 Skill                       │
│ • Function 引擎 执行 Function（JEXL/API/...)         │
│ • Action 执行器 执行 Action（后端服务调用）          │
│ • Skill 引擎    解释执行 Skill 定义                  │
│ • Agent         通过 MCP 调用 Skill                  │
│ • 测试工程师    编写测试用例，验证正确性              │
└─────────────────────────────────────────────────────┘

用例 1: AI 生成 Function
参与者: 业务分析师 + AI 生成器
流程:
  1. 在业务逻辑工作台点"AI 生成"
  2. 输入自然语言："判断项目是否逾期"
  3. AI 识别为单个判定逻辑
  4. 生成 Function 定义（签名 + JEXL 表达式）
  5. 人工审核表达式
  6. 添加测试用例
  7. 发布到业务逻辑层
前置: AI 生成器已训练，本体层有 Project 定义
后置: Function 可被 Action/Skill 引用

用例 2: AI 生成 Skill
参与者: 业务分析师 + AI 生成器
流程:
  1. 在业务逻辑工作台点"AI 生成"
  2. 输入自然语言："检查所有进行中的项目，如果逾期就发送提醒"
  3. AI 识别为多步骤流程
  4. 生成 Skill 定义（步骤序列 + 引用 Function/Action）
  5. 人工审核步骤逻辑
  6. 运行测试用例
  7. 发布并注册为 MCP Tool
前置: Function "isOverdue" 和 Action "sendAlert" 已定义
后置: Agent 可通过 MCP 调用 Skill

用例 3: 手工编排 Skill
参与者: 流程编排师
流程:
  1. 在业务逻辑工作台点"手工编排"
  2. 从组件库拖拽 Query/Loop/Function/Action
  3. 连接步骤，定义数据流
  4. 配置条件分支和循环
  5. 运行测试
  6. 发布
前置: 图形化编排器已实现
后置: Skill 注册为 MCP Tool
```

---

## 4. 流程图

### 4.1 AI 生成 Function/Skill 流程

```mermaid
flowchart TD
    START[用户输入自然语言] --> A{AI 意图识别}
    A -->|单个判定/计算| B[生成 Function]
    A -->|多步骤流程| C[生成 Skill]
    
    B --> D[生成签名]
    D --> E[生成执行体]
    E -->|JEXL| F[内嵌表达式]
    E -->|复杂逻辑| G[建议 API 实现]
    F --> H[人工审核]
    G --> H
    
    C --> I[分解步骤]
    I --> J[识别需要的 Function/Action]
    J --> K[生成步骤定义]
    K --> L[生成数据流]
    L --> H
    
    H -->|修改| M[编辑器]
    M --> H
    H -->|通过| N[添加测试用例]
    N --> O[运行测试]
    O -->|失败| M
    O -->|通过| P{发布类型}
    P -->|Function/Action| Q[写入业务逻辑层]
    P -->|Skill| R[注册 MCP Tool]
    Q --> END[完成]
    R --> END
```

### 4.2 Skill 执行流程

```mermaid
flowchart TD
    START[Agent 调用 Skill] --> A[Skill 引擎]
    A --> B[解析步骤定义]
    B --> C{步骤类型}
    
    C -->|query| D[QueryObjects]
    C -->|function| E[Function 引擎]
    C -->|action| F[Action 执行器]
    C -->|loop| G[循环处理]
    C -->|condition| H[条件判断]
    
    D --> I[获取结果]
    E --> I
    F --> I
    G --> I
    H --> I
    
    I --> J{还有下一步?}
    J -->|是| C
    J -->|否| K[返回输出]
    
    C -->|error| L[异常处理]
    L --> M[记录日志]
    M --> N[回滚事务]
    N --> O[返回错误]
    
    K --> P[记录执行日志]
    O --> P
    P --> END[完成]
```

---

(文档未完，继续写入...)

## 5. 与企业本体的关系

### 5.1 引用关系

```
企业本体（Ontology）
├─ 对象（Object）     ← Function/Action 的输入输出类型
├─ 关系（Relation）   ← Skill 可以查询关联对象
└─ Trait              ← Function 按 role Trait 取字段

业务逻辑（Business Logic）
├─ Function           → 引用 Object 作为参数类型
├─ Action             → 引用 Object 作为 target_object
└─ Skill              → 编排 Function + Action
```

### 5.2 Function 如何引用本体

```yaml
# Function 定义
calculateRiskScore:
  input:
    - name: project
      type: Object
      object_type: Project      # 引用本体层的 Project
    - name: budget_history
      type: Array
      object_type: Budget       # 引用本体层的 Budget
  output:
    type: String
    enum: [low, medium, high, critical]
```

**类型检查：**
- 加载期检查 `object_type` 是否存在于本体层
- 运行期检查传入值是否为指定类型的实例
- 若类型不匹配，Function 引擎报错

### 5.3 Action 如何作用于对象

```yaml
# Action 定义
updateProjectStatus:
  target_object: Project        # 作用对象
  input:
    - name: project_id
      type: String
    - name: new_status
      type: String
      enum: [in_progress, completed, cancelled]
  implementation:
    type: backend_service
    service: project-service
    endpoint: PATCH /projects/{{project_id}}/status
```

**权限检查：**
- Action 声明 `permissions: [project.update_status]`
- 执行前检查当前用户是否有权限
- 无权限则拒绝执行

### 5.4 Skill 如何查询对象

```yaml
# Skill 步骤中的 query
steps:
  - id: query_suppliers
    type: query
    action: QueryObjects
    params:
      object_type: Supplier      # 引用本体层
      filter: "credit_rating >= 'B' && status == 'active'"
      relations:                 # 查询关联对象
        - type: SUPPLIES
          direction: incoming
```

---

## 6. 实现机制

### 6.1 Function 执行引擎

**引擎选择矩阵：**

| 执行体类型 | 适用场景 | 优点 | 缺点 |
|-----------|---------|------|------|
| JEXL | 简单表达式 | 零部署，快速 | 表达力有限 |
| JavaScript | 复杂计算 | 灵活，生态丰富 | 需要沙箱隔离 |
| API | 外部服务 | 复用已有服务 | 网络延迟，依赖外部 |
| Serverless | 重计算 | 弹性扩展 | 冷启动延迟 |
| MCP Tool | cognitive 工具 | 平台集成 | 仅限内部工具 |

**初期实现：只支持 JEXL，未来扩展。**

### 6.2 Action 执行机制

```go
// logic/action_executor.go
func ExecuteAction(ctx context.Context, actionDef *ActionDef, input map[string]interface{}) (*ActionResult, error) {
    // 1. 权限检查
    if !hasPermission(ctx.User, actionDef.Permissions) {
        return nil, ErrPermissionDenied
    }
    
    // 2. 前置条件检查（调用 Function）
    if actionDef.Precondition != nil {
        result, err := ExecuteFunction(ctx, actionDef.Precondition.Function, input)
        if err != nil || !evaluateCondition(result, actionDef.Precondition.Condition) {
            return nil, ErrPreconditionFailed
        }
    }
    
    // 3. 执行实现
    var result *ActionResult
    switch actionDef.Implementation.Type {
    case "backend_service":
        result, err = callBackendService(ctx, actionDef.Implementation, input)
    case "custom_logic":
        result, err = executeCustomLogic(ctx, actionDef.Implementation, input)
    default:
        return nil, ErrUnsupportedImplementation
    }
    
    // 4. 审计日志
    if actionDef.Auditable {
        auditLog(ctx, actionDef, input, result)
    }
    
    return result, err
}
```

### 6.3 Skill 流程引擎

```go
// logic/skill_engine.go
func ExecuteSkill(ctx context.Context, skillDef *SkillDef, input map[string]interface{}) (*SkillResult, error) {
    engine := &SkillEngine{
        ctx:       ctx,
        skillDef:  skillDef,
        variables: make(map[string]interface{}),
    }
    
    // 初始化输入变量
    engine.variables["$input"] = input
    
    // 执行步骤序列
    for _, step := range skillDef.Steps {
        result, err := engine.executeStep(step)
        if err != nil {
            return nil, fmt.Errorf("step %s failed: %w", step.ID, err)
        }
        engine.variables[step.ID] = result
    }
    
    // 返回输出
    return &SkillResult{
        Output: engine.evaluateOutput(skillDef.Output),
        Trace:  engine.trace,
    }, nil
}

func (e *SkillEngine) executeStep(step *StepDef) (interface{}, error) {
    switch step.Type {
    case "query":
        return e.executeQuery(step)
    case "function":
        return e.executeFunction(step)
    case "action":
        return e.executeAction(step)
    case "loop":
        return e.executeLoop(step)
    case "condition":
        return e.executeCondition(step)
    default:
        return nil, fmt.Errorf("unknown step type: %s", step.Type)
    }
}
```

---

## 7. 测试与追溯

### 7.1 测试用例管理

```yaml
# Function 测试用例
functions:
  isOverdue:
    tests:
      - name: 项目未逾期
        input:
          project: {id: "P001", due_date: "2026-12-31", status: "in_progress"}
          current_date: "2026-08-01"
        expected:
          result: false
          
      - name: 项目已逾期
        input:
          project: {id: "P002", due_date: "2026-07-31", status: "in_progress"}
          current_date: "2026-08-01"
        expected:
          result: true
          
      - name: 项目已完成不算逾期
        input:
          project: {id: "P003", due_date: "2026-07-31", status: "completed"}
          current_date: "2026-08-01"
        expected:
          result: false
```

### 7.2 运行追溯

**执行日志结构：**
```json
{
  "execution_id": "exec-20260815-001",
  "skill": "checkOverdueAndAlert",
  "started_at": "2026-08-15T10:00:00Z",
  "finished_at": "2026-08-15T10:00:05Z",
  "input": {"check_date": "2026-08-15"},
  "output": {"total_checked": 15, "alerts_sent": 3},
  "steps": [
    {
      "step_id": "query_projects",
      "type": "query",
      "started_at": "2026-08-15T10:00:00.100Z",
      "finished_at": "2026-08-15T10:00:00.500Z",
      "result": {"count": 15}
    },
    {
      "step_id": "check_each",
      "type": "loop",
      "iterations": 15,
      "steps": [
        {
          "iteration": 1,
          "item": {"id": "P001"},
          "steps": [
            {
              "step_id": "is_overdue",
              "type": "function",
              "result": true
            },
            {
              "step_id": "send_alert",
              "type": "action",
              "result": {"success": true, "message_id": "M001"}
            }
          ]
        }
      ]
    }
  ]
}
```

---

## 8. 与 Palantir 的对应关系

| Palantir | cognitive |
|----------|-----------|
| Function | Function（纯计算） |
| Action | Action（副作用操作） |
| AIP Logic | 业务逻辑 / AI 生成（Function + Skill） |
| Workshop | 业务逻辑 / Skill 手工编排 |
| - | Skill（编排流程，暴露给 Agent） |

**关键差异：**
- Palantir 没有显式的 "Skill" 概念，我们加了这层（对应 MCP Tool）
- Palantir Workshop 更重 UI 构建，我们的 Skill 更重逻辑编排

---

## 9. 实施路径

| 阶段 | 工作内容 | 产出 |
|------|---------|------|
| 1 | 定义 Function/Action/Skill schema | Go struct + JSON schema |
| 2 | 实现 JEXL Function 引擎 | function_engine.go |
| 3 | 实现 Action 执行器 | action_executor.go |
| 4 | 实现 Skill 流程引擎 | skill_engine.go |
| 5 | 实现 AI 生成接口 | 调用 LLM API，生成定义 |
| 6 | 实现测试框架 | 运行测试用例，记录结果 |
| 7 | 实现 MCP Tool 注册 | Skill → MCP Tool schema |
| 8 | 前端工作台 | Function/Action/Skill 列表与编辑 |

---

## 10. 待明确事项

| # | 问题 | 建议 |
|---|------|------|
| 1 | Function 初期只支持 JEXL，何时扩展其他引擎 | 按需，有复杂计算需求时 |
| 2 | Skill 是否支持调用外部 API（非 MCP） | 支持，通过 HTTP step type |
| 3 | Action 的事务处理机制 | 依赖后端服务的事务，Skill 层不保证 |
| 4 | Skill 的并发控制（多个 Agent 同时调用） | 流程引擎无状态，支持并发 |
| 5 | 测试用例是否支持 mock | 支持，测试模式下可 mock Function/Action |

---

**Bottom line: 业务逻辑模块通过 Function（纯计算）、Action（副作用）、Skill（编排）三层，提供 AI 驱动 + 手工编排的业务能力定义，对标 Palantir AIP Logic + Workshop。**
