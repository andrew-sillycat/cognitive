# 业务能力 API 数据格式（PLM 参考）

## 1. 列表接口

### GET /api/capabilities

返回所有已加载的业务能力摘要。

```json
{
  "capabilities": [
    {
      "id": "assess-task-overdue-risk",
      "version": "1.0",
      "name": "任务超期风险评估",
      "description": "评估督办任务是否存在超期风险，输出风险等级+依据+建议",
      "triggers": ["超期", "逾期", "到期", "风险", "来得及吗"],
      "target_entity_type": "Task",
      "step_count": 5,
      "governance_mode": "propose_only"
    },
    {
      "id": "overview-special-item-progress",
      "version": "1.0",
      "name": "专项进度总览",
      "description": "汇总专项下所有任务的执行状态，识别风险任务",
      "triggers": ["进度", "总览", "整体情况", "完成率", "专项"],
      "target_entity_type": "SpecialItem",
      "step_count": 3,
      "governance_mode": "propose_only"
    }
  ],
  "total": 2
}
```

---

## 2. 详情接口

### GET /api/capabilities/:id

返回单个业务能力的完整规格。

#### 示例: GET /api/capabilities/assess-task-overdue-risk

```json
{
  "id": "assess-task-overdue-risk",
  "version": "1.0",
  "name": "任务超期风险评估",
  "description": "评估督办任务是否存在超期风险，输出风险等级+依据+建议",
  "triggers": ["超期", "逾期", "到期", "风险", "来得及吗"],
  "input": {
    "target": {
      "entity_type": "Task",
      "required": true
    },
    "context": [
      { "relation": "assigned_to" },
      { "relation": "receives" },
      { "relation": "reminded_by" }
    ]
  },
  "steps": [
    {
      "id": "fetch-task",
      "type": "oag_query",
      "description": "查询目标任务详情",
      "query": {
        "type": "object_lookup",
        "entity_id": "$target.id"
      }
    },
    {
      "id": "fetch-feedback",
      "type": "oag_query",
      "description": "查询任务的反馈记录",
      "query": {
        "type": "neighborhood",
        "entity_id": "$target.id",
        "relation": "receives"
      }
    },
    {
      "id": "fetch-reminders",
      "type": "oag_query",
      "description": "查询任务的催办记录",
      "query": {
        "type": "neighborhood",
        "entity_id": "$target.id",
        "relation": "reminded_by"
      }
    },
    {
      "id": "fetch-unit",
      "type": "oag_query",
      "description": "查询任务的责任单位",
      "query": {
        "type": "neighborhood",
        "entity_id": "$target.id",
        "relation": "assigned_to"
      }
    },
    {
      "id": "eval-overdue-risk",
      "type": "logic_eval",
      "description": "计算超期风险等级",
      "logic_ref": "task-overdue-risk",
      "input_refs": ["fetch-task", "fetch-feedback", "fetch-reminders", "fetch-unit"]
    }
  ],
  "output": {
    "schema": {
      "risk_level": { "type": "enum", "values": ["high", "medium", "low"] },
      "days_remaining": { "type": "number" },
      "basis": { "type": "array", "items": "string" },
      "proposal": { "type": "string" }
    }
  },
  "evidence": "required",
  "governance": {
    "mode": "propose_only",
    "confirm_action": "send-reminder"
  }
}
```

#### 示例: GET /api/capabilities/overview-special-item-progress

```json
{
  "id": "overview-special-item-progress",
  "version": "1.0",
  "name": "专项进度总览",
  "description": "汇总专项下所有任务的执行状态，识别风险任务",
  "triggers": ["进度", "总览", "整体情况", "完成率", "专项"],
  "input": {
    "target": {
      "entity_type": "SpecialItem",
      "required": true
    },
    "context": [
      { "relation": "contains" }
    ]
  },
  "steps": [
    {
      "id": "fetch-special-item",
      "type": "oag_query",
      "description": "查询目标专项详情",
      "query": {
        "type": "object_lookup",
        "entity_id": "$target.id"
      }
    },
    {
      "id": "fetch-tasks",
      "type": "oag_query",
      "description": "查询专项下所有任务",
      "query": {
        "type": "neighborhood",
        "entity_id": "$target.id",
        "relation": "contains"
      }
    },
    {
      "id": "eval-progress",
      "type": "logic_eval",
      "description": "计算整体进度和风险任务",
      "logic_ref": "special-item-progress",
      "input_refs": ["fetch-special-item", "fetch-tasks"]
    }
  ],
  "output": {
    "schema": {
      "total_tasks": { "type": "number" },
      "completed": { "type": "number" },
      "at_risk": { "type": "number" },
      "overdue": { "type": "number" },
      "completion_rate": { "type": "number" },
      "risk_tasks": { "type": "array", "items": "string" },
      "proposal": { "type": "string" }
    }
  },
  "evidence": "required",
  "governance": {
    "mode": "propose_only",
    "confirm_action": "batch-reminder"
  }
}
```

---

## 3. 前端展示建议

### 卡片列表视图
每个能力一张卡片：
- 标题：name
- 副标题：description
- 标签组：triggers（可点击触发测试）
- 底部：target_entity_type + step_count + governance_mode

### 详情展示（只读）
点击卡片进入详情，分区块展示：

| 区块 | 内容 |
|------|------|
| 基本信息 | name, version, description |
| 触发词 | triggers 标签组 |
| 输入要求 | target (实体类型 + 是否必填) + context (关系列表) |
| 执行步骤 | steps 流程图或竖向步骤条，区分 oag_query(蓝) 和 logic_eval(绿) |
| 输出定义 | output.schema 表格（字段名 / 类型 / 可选值） |
| 治理模式 | governance.mode 标签 + confirm_action 按钮名 |
| 证据要求 | evidence 标签（required = 强制 / optional = 可选） |

### 步骤流程图建议
```
[fetch-task] → [fetch-feedback] → [fetch-reminders] → [fetch-unit]
                                                          ↓
                                                   [eval-overdue-risk]
```
实际是顺序执行，但 input_refs 表达了数据依赖关系。
前端可以简单画成竖向步骤条，每步显示 id + type + description。

---

## 4. 字段说明

| 字段 | 类型 | 说明 |
|------|------|------|
| id | string | 能力唯一标识，对应 YAML 文件名 |
| version | string | 语义版本 |
| name | string | 中文名称 |
| description | string | 一句话描述 |
| triggers | string[] | 自然语言触发词，命中任意一个即激活该能力 |
| input.target.entity_type | string | 目标对象类型（必须存在于本体中） |
| input.context[].relation | string | 执行时需要的关系上下文 |
| steps[].id | string | 步骤唯一标识 |
| steps[].type | "oag_query" \| "logic_eval" | 步骤类型：数据查询 or 逻辑计算 |
| steps[].query | object | OAG 查询参数（仅 oag_query 类型） |
| steps[].logic_ref | string | 引用的逻辑定义 ID（仅 logic_eval 类型） |
| steps[].input_refs | string[] | 依赖的前序步骤 ID（仅 logic_eval 类型） |
| output.schema | object | 输出字段定义 |
| evidence | "required" \| "optional" | 是否要求输出带证据 |
| governance.mode | "propose_only" | 治理模式（当前仅 propose_only） |
| governance.confirm_action | string | 人确认后触发的行动 ID |
