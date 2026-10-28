---
title: DeepSeek Harness 集成与生产推理机
status: Draft
version: v0.1
designed_at: 2026-08-27
last_updated: 2026-08-27
source: /Users/andredw/workspace/harness/deepseek-harness
---

# DeepSeek Harness 集成与生产推理机

## 1. 结论

Cognitive 的产品核心不是再做一个聊天式 Agent 平台，而是构建一台**本体驱动的生产推理机**。`deepseek-harness` 不是被动调用的外部工具，而是这台推理机的第一执行底座：它本身就是一个可持续运行的 Agent，负责加载推理包、维护目标和会话、调用工具、等待外部事件并记录执行事实。

```text
TBox：对象、属性、关系、约束
ABox：事实、观测、状态、证据
Logic：指标、规则、归因、资格、推演
OAG：受权限控制的数据访问
        │
        ▼
生产推理机：查询、验证、推导、归因、模拟、追溯
        │
        ▼
ReasoningResult + Proof + Trace + ActionProposal
        │
        ▼
DeepSeek Harness / 其他兼容 Claw
```

本体和知识确定，并不意味着所有模型输出天然确定。可承诺的确定性是：在同一份 TBox、ABox 快照、Logic 版本、权限上下文和输入下，确定性推理结果可复现；模型只负责事实候选、意图理解和歧义处理，不能绕过证明条件直接制造结论。

这里的“推理机”不是一个孤立的规则库，而是一份可以装载到 Agent 底座的生产方案：

```text
Reasoning Package
  ├─ ontology/   TBox：对象、关系、约束、版本
  ├─ knowledge/  已发布知识与规则实例
  ├─ sources/    不可改写的原文、数据和证据锚点
  ├─ logic/      Python/声明式 Logic、推理函数和投影
  ├─ schemas/    输入、输出、Proof、Action 契约
  ├─ tests/      合同测试、回放样例和回归集
  └─ manifest    依赖、能力、入口和发布指纹
```

## 2. 为什么 Harness 是生产底座

`deepseek-harness` 已经提供一套适合作为生产推理机 Agent 底座的执行原语：

| Harness 能力 | 在 Cognitive 中的用途 |
|---|---|
| Cordis 插件树与可替换 Service | 连接不同模型、工具和执行后端 |
| 会话事件日志 | 保存模型可见上下文、工具调用和回放事实 |
| Goal Domain | 持久化目标、阶段、暂停、恢复和继续运行 |
| Agent Loop | 消费推理上下文并提出下一步请求 |
| Tools Pipeline | 将 OAG 查询、推理调用和 Action Proposal 暴露为工具 |
| Approval | 执行前的人工确认和策略拦截 |
| Session Fork / Replay | 在同一知识版本上复现实验和失败案例 |

这些能力解决“推理方案如何持续、安全、可恢复地运行”，但推理包自己定义企业对象、职责、指标、事实和业务规则。Harness 不应替代这些资产，而应成为它们的 Agent 宿主。

## 3. 总体装载结构

```text
┌──────────────────────────────────────────────────────────────┐
│ Reasoning Package：可移植生产推理机                            │
│ ontology · knowledge · sources · Python/Logic · schemas · eval │
└──────────────────────────┬───────────────────────────────────┘
                           │ package loader / MCP tools
                           ▼
┌──────────────────────────────────────────────────────────────┐
│ DeepSeek Harness：默认 Agent 底座                              │
│ Session · Goal · Agent Loop · Tool · Approval · Replay         │
└──────────────────────────┬───────────────────────────────────┘
                           │ Claw capability contract
                           ▼
┌──────────────────────────────────────────────────────────────┐
│ 其他 Claw：兼容执行宿主                                       │
│ 只要支持包装载、Context、Reasoning、Action、Trace 即可替换     │
└──────────────────────────┬───────────────────────────────────┘
                           ▼
                    外部业务系统与人工操作
```

`Cognitive` 是推理包的设计、编译、发布和治理控制面；运行时可以由 DeepSeek Harness 承载，也可以由其他 Claw 承载。这里的“可运行在任何 Claw 上”指的是推理包契约可移植，不是要求不同 Claw 自动拥有相同的会话、沙箱和审批实现。

### Cognitive / 推理包负责

- 定义 TBox 和发布版本；
- 接收、治理和查询 ABox 事实；
- 编译 Mapping；
- 执行 Python/声明式 Logic、关系查询和推演；
- 生成带证据的推理结果；
- 校验权限、版本、快照和 Action 前置条件；
- 接收执行结果并形成可审计的回流事实。

### DeepSeek Harness 负责

- 装载并运行推理包；
- 管理会话和长期目标；
- 领取下一轮任务并组装模型请求；
- 调用 Cognitive 工具；
- 处理模型输出、工具结果、暂停和恢复；
- 执行审批流程和 Claw 本地工具；
- 记录 SessionEvent、GoalEvent、ToolEvent 和模型轨迹。

### 推理包与 Harness 的共同边界

- Harness 保存运行事件和会话投影，但不成为企业权威知识源；
- Cognitive 不把模型循环、本地工作区和 Agent 状态机重新实现一遍；
- 模型不能直接写 ABox、修改 Logic 或提交外部 Action；
- ActionLog 不能替代业务事实，也不能作为权责证明。

## 4. 推理包的生产接口

### 4.1 推理请求

```json
{
  "request_id": "reason:2026-08-27:001",
  "ontology_revision": "ontology:finance:1.4.0",
  "knowledge_release": "knowledge:finance:2026-08-27.3",
  "fact_snapshot": "abox:finance:2026-08-27T10:00:00Z",
  "subject": {"object_type": "经营分析任务", "object_id": "task:001"},
  "goal": "解释本季度利润下降原因",
  "allowed_logic": ["logic:profit-attribution:v2"],
  "permission_context": "principal:analyst-007"
}
```

### 4.2 推理结果

```json
{
  "status": "confirmed",
  "conclusions": [
    {
      "type": "归因结论",
      "value": "华东事业部回款周期延长是利润下降的主要原因",
      "evidence_refs": ["fact:revenue:881", "fact:cash-cycle:219"],
      "logic_ref": "logic:profit-attribution:v2"
    }
  ],
  "proof": {
    "tbox_revision": "ontology:finance:1.4.0",
    "abox_snapshot": "abox:finance:2026-08-27T10:00:00Z",
    "steps": ["查询收入", "查询回款周期", "执行归因规则", "检查排除条件"]
  },
  "action_proposals": [],
  "trace_ref": "trace:reason:2026-08-27:001"
}
```

若事实缺失、版本冲突、权限不足或规则无法闭合，推理机返回 `review` 或 `blocked`，不得用模型猜测补齐。

## 5. Harness 如何装载并运行推理包

Harness 的 Agent 不应直接读取整套知识库，而是通过推理包声明的窄接口获取当前任务所需的上下文：

```text
用户目标
  ↓
Harness Goal Domain 恢复目标状态
  ↓
调用 context.get
  ↓
Cognitive 按 TBox + ABox + 权限生成 Context Package
  ↓
调用 reasoning.run
  ↓
Cognitive 返回结论、证明和待处理缺口
  ↓
Harness 解释结果、追问或提出 Action Proposal
  ↓
Cognitive 校验 Action 前置条件和权限
  ↓
Harness 执行审批后的外部动作
  ↓
执行结果回传 Cognitive，形成 Outcome / ExecutionEvent
```

Harness 的记忆是会话和目标的运行记忆；推理包的知识是受版本和证据治理的企业语义。两者不能混用。

### 5.1 Python/Logic 的位置

Python 不是 Harness 的提示词脚本，也不是散落在 Agent 里的临时代码。它属于推理包的 `logic/`，通过 manifest 声明入口、输入输出 schema、读写对象和确定性要求：

```text
logic/finance_attribution.py
  ├─ 输入：ABox 快照 + TBox 引用
  ├─ 计算：指标、关系闭合、归因或资格判断
  ├─ 输出：结论 + proof steps + evidence refs
  └─ 禁止：直接调用模型、绕过 OAG、直接写外部系统
```

Harness 只负责调用该 Logic，并把调用过程写入 Trace；它不改变 Logic 的业务含义。

## 6. 稳定性的定义

生产推理机的稳定性由以下不变量保证：

```text
相同输入事实
+ 相同 TBox revision
+ 相同 ABox snapshot
+ 相同 Logic revision
+ 相同权限上下文
        ↓
相同的确定性查询、规则结果和证明链
```

允许出现模型差异的部分包括：

- 自然语言意图识别；
- 原文事实抽取；
- 候选对象和关系映射；
- 多个合法解释之间的排序；
- 面向人的表达方式。

模型只能产生候选或调用受限工具。事实确权、权限判断、版本选择、证明闭合、外部写入和审计由 Cognitive 的确定性服务完成。

## 7. ActionLog 与回流

Harness 产生的 `ActionLog` 记录执行事实：

```text
session_id
goal_id
step_id
tool_name
input_ref
output_ref
approval_ref
started_at / finished_at
status
```

它回到 Cognitive 后有两种去向：

```text
执行过程、模型调用、审批记录 → Trace / Audit
外部系统确认后的业务变化       → ABox ExecutionEvent / Outcome
```

只有外部系统确认的结果才可以进入业务事实。模型说“已经完成”不能直接写入 ABox。

## 8. 分阶段接入

### 第一阶段：DeepSeek Harness 装载只读推理包

- Harness 装载 manifest 后只调用 `context.get`、`reasoning.run`、`reasoning.explain`；
- 不允许外部写入；
- 用 EventRouting 和财务分析样例验证证明链、版本和回放；
- Cognitive 继续保持 `can_auto_submit = false`。

### 第二阶段：受控 Action Proposal

- Harness 可以提出 Action，但不能直接执行；
- Cognitive 校验对象、权限、前置条件和 Logic 版本；
- 由人工审批后才进入 Action Gateway；
- 执行回执形成 Outcome。

### 第三阶段：多 Claw 兼容

- DeepSeek Harness、Codex、企业自研 Agent 均实现同一推理包装载和工具契约；
- 同一个 TBox、ABox 快照和 Logic 版本进行一致性回归；
- Claw 之间可以更换模型和循环实现，但不能改变企业事实和证明规则。

## 9. 验收标准

1. Harness 无法绕过 `reasoning.run` 直接访问权威 ABox；
2. 相同知识版本和事实快照能够重放出相同确定性结论；
3. 任何结论都能定位到 TBox、ABox、Logic 和证据；
4. 模型输出只能进入候选、解释或 Action Proposal；
5. 未经审批的 Action 不得改变外部系统；
6. 外部执行结果能够通过 `trace_ref` 和 `outcome_ref` 回到 Cognitive；
7. 更换 Harness 或模型后，结构化结论仍通过同一套回归门禁。

## 10. 最终定位

```text
Cognitive = 推理包的设计、治理与发布控制面
Reasoning Package = 本体、知识、Source、Python/Logic 的生产推理机
DeepSeek Harness = 推理机的默认 Agent 执行底座

本体决定世界如何表达
知识和 Source 决定哪些事实可以采信
Python/Logic 决定事实如何推导
推理包决定结论是否成立
Harness 决定 Agent 如何持续消费推理机并继续工作
Action Gateway 决定现实是否被改变
```

这条边界比“把所有能力都写进 Agent”更稳定。Cognitive 的核心资产是可复用的推理包：本体、知识、Source、Logic、证明和回归集。DeepSeek Harness 与其他 Claw 都是执行宿主；它们可以替换，但必须接受同一套装载、推理、Trace 和发布门禁。
