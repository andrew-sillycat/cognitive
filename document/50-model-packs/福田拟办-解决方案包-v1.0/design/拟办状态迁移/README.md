---
title: [拟办状态迁移] 文档驱动的拟办件 Task 状态机与审批链路应用
version: v1.0
status: Draft
author: DinTal 架构组
date: 2026-06-18
last_updated: 2026-06-18
---

# [拟办状态迁移] 文档驱动的拟办件 Task 状态机与审批链路应用

> Document-Driven Drafting Task: State Machine & Approval-Chain Application

[拟办状态迁移] 定义认知中心一个完整的业务应用：把一份拟办来文（docx / ofd / pdf）抽象成一个可追溯、可流转的 **Task**，由 AI 提炼摘要、计算路由，生成**串行多人审批链路**，并以**状态机**驱动从「待处理」到「完毕 / 退回」的全过程。每一次状态迁移、每一个审批人的处理与原因，都留痕可查。

它是 [业务能力运行时]（§11）的一个具体落地实例：复用 LogicEngine（路由规则执行）、CapabilityRuntime（编排）、RuleTrace / ActionLog（留痕）、[卡片协议]（§15）的卡片底座、[数据权限]（§14）的身份接缝，新增 **Task 聚合根 + 状态机 + 审批链路**这一层业务模型。

核心判断（本文锁定）：

- 这是一个**状态迁移应用**，状态机是承重结构，不是附属字段。
- **退回 = 全部打回重办**（退回到起点，不退回上一环）——故状态机为线性流转 + 整体重置，无回退栈。
- 审批链路是**串行多人**：部门 → 部门，每部门内审批人有序，每人带 状态 / 原因 / 时间。
- 文档解析与人员身份是**外部接缝**，不在 harvest 闭环（见 §16.8）。

---

## 16.1 定位与边界

### 16.1.1 一句话定位

> [拟办状态迁移] 是「来文 → Task → AI 路由 → 串行审批链 → 状态流转」的端到端拟办应用，以 Task 聚合根承载状态机与审批链路，全程留痕。

### 16.1.2 负责什么

| 能力 | 说明 |
|---|---|
| Task 聚合根 | 把一份来文抽象成带唯一编码的 Task，聚合来源、提炼、路由链、状态。 |
| 状态机 | 待处理 → 处理中 → 完毕 / 退回；退回即整体重置回待处理。 |
| 审批链路 | 串行多部门、部门内多审批人，每人带状态/原因/时间。 |
| AI 提炼 | 摘要、要点、识别承办单位（调用归外部 runtime，本应用消费结果）。 |
| 路由计算 | 复用 LogicEngine + 职责清单匹配，算出审批链路。 |
| 卡片投影 | 来源卡 / 提炼卡 / 审批链路卡 / 审批步骤卡（§16.6）。 |
| 全程留痕 | 每次迁移、每次审批写 ActionLog，可追溯（复用 §11 运行时）。 |

### 16.1.3 不负责什么

| 不负责 | 归谁 |
|---|---|
| 文档解析（docx/ofd/pdf → 文本） | 外部解析服务（dintal-mineru）或 DinTalClaw skill（§16.8） |
| AI 调用本身（LLM 提炼/摘要） | DinTalClaw 运行时（harvest 不持有 LLM） |
| 登录身份 → person 实体映射 | Keycloak + [数据权限] 身份接缝（§16.8） |
| 审批人能否登录/有无权限进应用 | 外部身份系统（[数据权限] §14.1.3） |

---

## 16.2 端到端流程

```text
①来文文档            ②抽象 Task           ③AI 提炼+路由         ④串行审批            ⑤归档
docx/ofd/pdf   ──▶   Task(taskid)   ──▶   摘要+审批链路   ──▶   逐环审批   ──▶   完毕
   │                    │                     │                  │ 任一环退回         │
   │                    │                     │                  ▼                   │
   │                    │                     │              全部打回重办 ──────▶ 待处理(重置)
   └─ 来源卡            └─ (聚合根)           └─ 提炼卡+链路卡    └─ 审批步骤卡
```

分步：

1. **接入来文**：外部解析（mineru/skill）把 docx/ofd/pdf 转文本 + 元信息，POST 给本应用。
2. **建 Task**：生成 taskid（§16.3），落库，状态 = 待处理，挂来源卡。
3. **提炼 + 路由**：调 AI 提炼摘要（外部 runtime）；调 LogicEngine + 职责清单算出审批链路（§16.5）。状态 → 处理中，挂提炼卡 + 链路卡。
4. **逐环审批**：cursor 指向链路当前待批人。审批人 通过 → cursor 前移；退回 → 整体重置（§16.4）。每次审批写 ActionLog + 挂审批步骤卡。
5. **归档**：cursor 走完链路尾 → 状态 = 完毕。

---

## 16.3 Task 聚合根与编码

### 16.3.1 taskid 编码

> 格式：`Task-{index}-{yyyyMMddHHmmss}`，index 为当天序号（当天第 N 个 Task，从 1 起，跨天归零）。

示例：`Task-3-20260618143022`（2026-06-18 14:30:22 当天第 3 个）。

| 段 | 含义 | 来源 |
|---|---|---|
| `Task` | 固定前缀 | — |
| `index` | 当天序号 | 当天已建 Task 数 + 1（按 created_at 的日期分组计数） |
| 时间戳 | yyyyMMddHHmmss | 建 Task 时刻 |

> 当天序号 + 时间戳双保险：序号给人读（「今天第3件」），时间戳保唯一与可排序。并发建 Task 时序号由 DB 事务内 `COUNT(当天)+1` 取，避免重号。

### 16.3.2 Task 结构

```json
{
  "task_id": "Task-3-20260618143022",
  "title": "6月8日福田区工作例会交办任务督查落实清单",
  "status": "processing",
  "source": {
    "files": [ { "name": "...docx", "type": "docx", "size": 99250 } ],
    "received_at": "2026-06-18T14:30:22+08:00",
    "parse_summary": "外部解析提取的正文摘要/锚点"
  },
  "extract": {
    "summary": "AI 提炼的一句话摘要",
    "points": ["要点1", "要点2"],
    "recognized_unit": "深圳市医疗保障局福田分局"
  },
  "routing_chain": [ "...见 §16.5..." ],
  "cursor": { "dept_index": 0, "approver_index": 0 },
  "created_at": "2026-06-18T14:30:22+08:00",
  "updated_at": "2026-06-18T14:31:05+08:00"
}
```

| 字段 | 说明 |
|---|---|
| `status` | 状态机当前态：pending / processing / completed / returned（§16.4） |
| `source` | 来源文档元信息 + 解析摘要（不存原始二进制，存引用 + 摘要） |
| `extract` | AI 提炼结果（摘要 / 要点 / 识别承办单位） |
| `routing_chain` | 串行审批链路（§16.5） |
| `cursor` | 处理中时指向当前待批人（第几部门第几人）；其余态忽略 |

---

## 16.4 状态机（声明式）

> 遵循 [架构纲领] §0.2：状态机不写死在 Go，是一份声明数据（`StateMachineDef`），由通用状态机引擎解释。拟办、督查、整改各声明各的状态机，引擎不变。

### 16.4.1 状态机声明（数据，不是代码）

状态机是本体里的一份声明，挂在 Task 实体或能力上：

```yaml
state_machine:
  id: drafting_task_sm
  initial: pending
  states: [pending, processing, completed, returned]
  transitions:
    - { from: pending,    on: route_ready, to: processing }
    - { from: processing, on: chain_done,  to: completed }
    - { from: processing, on: any_return,  to: returned, effect: reset_all }
    - { from: returned,   on: auto,        to: pending }   # returned 是瞬时态，自动回 pending
  terminal: [completed]
```

| 字段 | 含义 |
|---|---|
| `initial` | 建 Task 时的初始态 |
| `states` | 全部合法状态 |
| `transitions` | 迁移规则：from + 触发事件 on → to，可带 effect（副作用算子） |
| `effect` | 迁移时执行的命名副作用，如 `reset_all`（§16.4.3）；引擎按名调，不在声明里写逻辑 |
| `terminal` | 终态，到此不再迁移 |

### 16.4.2 通用状态机引擎解释这份声明

引擎只认 `StateMachineDef`，不认「拟办」：

```text
Apply(sm, currentState, event) →
  1. 在 sm.transitions 找 (from=currentState, on=event) 的迁移
  2. 找不到 → 拒绝（非法迁移，留痕拒绝原因）
  3. 找到 → 执行 effect（按名查副作用算子）→ 返回 to 状态
  4. to 是瞬时态（有 on:auto 出边）→ 立即再 Apply 一次
```

换督查闭环：换一份 `StateMachineDef` YAML，引擎一行不改（纲领 §0.2 判据二）。

### 16.4.3 退回 = 全部打回重办（本文核心裁决）

退回是一个**声明的迁移 + 一个命名 effect**，不是写死的 if：

```text
transition { from: processing, on: any_return, to: returned, effect: reset_all }
```

`reset_all` 是注册在引擎里的命名副作用算子（命令式只存在于引擎，纲领 §0.1 例外条款）：

```text
reset_all(task):
  - 记录退回事件到 ActionLog（who / reason / 第N环 / when）—— 先留痕
  - 清空 routing_chain 全部审批状态（所有人 → pending）
  - cursor 归零
  - （returned 的 on:auto 迁移随即把状态带回 pending）
```

理由不变：拟办退回意味着方向错了，逐环回退无意义，整体重办最干净。声明式下，这条裁决体现为「一条带 reset_all effect 的迁移」，而非 Go 里的 switch 分支。

> 退回历史留在 ActionLog，不随 reset_all 清空：可查被退回几次、谁退的、为什么。effect 只清审批链**当前**状态，不清历史事件。

---

## 16.5 审批链路结构

串行多部门、部门内多审批人有序。对应你的 `部门<审批人→审批人> → 部门<审批人→审批人>`。

```json
"routing_chain": [
  {
    "dept_id": "dept_medical_office",
    "dept_name": "办公室",
    "order": 0,
    "approvers": [
      { "person_id": "person_yue_zengpeng", "name": "岳增鹏", "order": 0,
        "status": "approved", "reason": "同意承办", "acted_at": "2026-06-18T14:35:00+08:00" },
      { "person_id": "person_leng_xuelian", "name": "冷雪莲", "order": 1,
        "status": "pending", "reason": "", "acted_at": "" }
    ]
  },
  {
    "dept_id": "dept_medical_supervision",
    "dept_name": "医疗监督科",
    "order": 1,
    "approvers": [ "..." ]
  }
]
```

| 层 | 字段 | 说明 |
|---|---|---|
| 链路 | `routing_chain[]` | 按 order 串行的部门列表 |
| 部门 | `dept_id/name/order/approvers[]` | 部门内审批人按 order 串行 |
| 审批人 | `person_id/name/order/status/reason/acted_at` | 单人审批态 |

审批人 `status`：`pending`（待批）/ `approved`（已批）/ `returned`（此人触发退回）。

### 16.5.1 cursor 推进规则

```text
当前 cursor = (dept_index, approver_index)，指向唯一的待批人。
审批人 approved：
  - 同部门还有下一人 → approver_index++
  - 本部门批完 → dept_index++, approver_index=0
  - 越过最后一个部门 → Task completed
审批人 returned：
  - 触发 §16.4.2 整体重置
```

### 16.5.2 链路怎么算出来（复用现有路由）

链路由 **LogicEngine + 职责清单匹配**算出，不是人工配：

1. AI 提炼出 `recognized_unit`（承办单位）+ 关键词。
2. LogicEngine 跑路由规则（职责关键词匹配 → 部门），复用 §11 能力运行时与福田 structured-data（units/departments/persons/responsibilities）。
3. 命中的部门按职责清单 order 串成链；部门内审批人按 persons.order 串行。
4. 链路计算全程写 RuleTrace（哪条规则把任务路由到哪个部门），可追溯（[溯源治理] §08）。

> 路由准确性是本应用第一价值点。链路的每一环都能反查「为什么路由到这个部门/人」——靠 RuleTrace，不是黑箱。

---

## 16.6 卡片（复用 [卡片协议] §15）

四种卡，新增 CardType，挂 Task 各部分。卡片信封、操作协议、不可删规范全复用 §15。

| 卡 | CardType | payload | 关键 actions |
|---|---|---|---|
| 来源卡片 | `task_source` | source（文件元信息 + 解析摘要） | 查看原文 |
| 提炼卡片 | `task_extract` | extract（摘要 / 要点 / 识别单位） | 重新提炼 |
| 审批链路卡片 | `approval_chain` | routing_chain + cursor | 查看路由依据（钻 RuleTrace） |
| 审批步骤卡片 | `approval_step` | 单个审批人 + 操作入口 | 通过 / 退回（带原因） |

- `approval_step` 卡的「通过 / 退回」是**唯一的状态迁移写入口**，走 ActionLog 留痕。
- 「退回」action 必须带 reason（PRD 红线：人工干预必须写原因，不静默）。
- 卡片不可删（§15 / PRD 红线 4）：退回重办后，历史卡片保留，新一轮卡片追加。

---

## 16.7 接口

| 方法 | 路径 | 用途 |
|---|---|---|
| POST | `/api/cognitive/drafting/tasks` | 接入来文（已解析文本+元信息），建 Task，返回 taskid |
| GET | `/api/cognitive/drafting/tasks/{id}` | 取 Task 全貌（状态/链路/cursor） |
| GET | `/api/cognitive/drafting/tasks/{id}/cards` | 取该 Task 的卡片流（4 种卡按阶段） |
| POST | `/api/cognitive/drafting/tasks/{id}/route` | 触发提炼+路由，生成链路，状态→processing |
| POST | `/api/cognitive/drafting/tasks/{id}/approve` | 当前 cursor 审批人通过（body: person_id, reason?） |
| POST | `/api/cognitive/drafting/tasks/{id}/return` | 退回（body: person_id, reason 必填）→ 整体重置 |
| GET | `/api/cognitive/drafting/tasks/{id}/history` | 退回/审批历史（来自 ActionLog，不随重置清空） |

写入口红线：状态迁移只能经 approve / return 两个端点，各自校验 cursor（只有当前待批人能操作），全部落 ActionLog。

---

## 16.8 外部接缝（不在 harvest 闭环）

| 接缝 | 谁做 | 说明 |
|---|---|---|
| 文档解析 docx/ofd/pdf → 文本 | dintal-mineru 或 DinTalClaw skill | **ofd 是国产公文格式，Go 无成熟库**；harvest 不自己解析，接已解析结果。POST `/tasks` 时传文本+元信息。 |
| AI 提炼 / 摘要 | DinTalClaw 运行时 | harvest 不持有 LLM（CLAUDE.md 红线）；提炼调用归 runtime，本应用消费结果填 extract。 |
| 人员集成（登录身份 → person 实体） | Keycloak + [数据权限] §14 | 「当前登录人是不是这一环的审批人」需身份映射。**依赖 Keycloak realm 扩出 person/org claim**（§14 同一前置）。Phase 1 可用 person_id 显式传参占位。 |

> 这三个接缝任一未就位，应用可降级：解析未接 → 手填文本；提炼未接 → 留空 extract；身份未接 → approve/return 显式传 person_id（不校验登录态）。降级不阻塞状态机主链路跑通。

---

## 16.9 持久化

| 表 | 内容 | 复用/新增 |
|---|---|---|
| `drafting_task` | Task 聚合根（taskid/status/source/extract/routing_chain/cursor，后四者 JSON 列） | 新增（store/mysql） |
| `rule_trace` | 路由计算留痕（哪条规则路由到哪个部门） | 复用 §11 |
| `action_log` | 审批/退回事件（who/reason/when/第几环） | 复用 §11 |

依赖方向同 §11：cognitive 定义 store 接口，ontology/store/mysql 实现（自有 row，不 import harvest），cmd 适配器翻译。

---

## 16.10 红线

1. 状态迁移只经 approve / return 端点，校验 cursor（仅当前待批人可操作），全部 ActionLog 留痕。
2. 退回必带 reason，不静默（人工干预留原因）。
3. 退回 = 全部打回重办；重置只清审批链当前状态，**不清 ActionLog 历史**（退回可追溯）。
4. 路由链每一环可反查 RuleTrace 依据，不做黑箱路由。
5. harvest 不解析文档、不调 LLM、不持有身份系统——三者皆外部接缝。
6. 卡片不可删（§15 / PRD 红线 4）。
7. taskid 当天序号由 DB 事务内取，防并发重号。

---

## 16.11 实现步骤

> 后端可闭环部分（纯 Go，复用现有引擎）先做；三个外部接缝留桩降级。

| 步 | 做什么 | 文件 | 依赖 |
|---|---|---|---|
| 1 | `StateMachineDef` 声明结构（schema）+ 通用状态机引擎（Apply + 命名 effect 注册表） | `ontology/schema` + `cognitive/state_machine.go` | 纲领 §0.2 |
| 2 | Task 聚合根 + 审批链路 struct + taskid 编码（状态机引用声明，不内嵌迁移逻辑） | `cognitive/drafting_task.go` | 1 |
| 3 | DraftingTaskStore 接口 + Mem 实现 | `cognitive/drafting_task_store.go` | 2 |
| 4 | 拟办服务（建/路由/approve/return/cursor 推进；状态迁移一律走状态机引擎 Apply） | `cognitive/drafting_service.go` | 1,2,3，复用 LogicEngine/ActionLog |
| 5 | `reset_all` 等命名 effect 算子注册到引擎 | `cognitive/drafting_service.go` | 1,4 |
| 6 | 4 种卡构造器（task_source/extract/approval_chain/approval_step） | `cognitive/card_builders.go`（追加）+ §15 加 type | §15 |
| 7 | transport 7 端点 + 路由 + main 装配 | `transport/handlers_drafting.go` | 4,6 |
| 8 | drafting_task 表 DDL + MySQL store + cmd 适配器 | `ontology/store/mysql/drafting_task.go` | 3 |
| 9 | 测试：状态机引擎解释声明、非法迁移拒绝、退回 reset_all、cursor 推进、taskid 当天序号、卡片形状 | `*_test.go` | 全部 |
| 10 | 外部接缝留桩：解析/提炼/身份降级路径 | 各 handler | — |

验证：`go build ./... && go vet && go test ./cognitive/`；端到端 POST 来文→route→approve 跑到 completed、return 跑回 pending。

---

## 16.13 与 [架构纲领] 的对齐

本应用是纲领（§00）三原理的第一个完整落地实例，逐条对应：

| 纲领原理 | 本应用如何体现 |
|---|---|
| 声明式（§0.1） | 状态机是 `StateMachineDef` 声明，路由是规则声明，卡片是 type 声明——无一写死业务流程 |
| 数据表达一切（§0.2） | Task / 状态机 / 审批链路 / 卡片全是数据；换督查闭环换数据，引擎不变 |
| 向上 what / 向下 how（§0.3） | what：状态机/规则/链路/卡片在 harvest 声明层；how：文档解析、AI 提炼、reasoning 裁决在外部 runtime（§16.8） |

命令式只存在于两处通用引擎：**状态机引擎**（解释 StateMachineDef）与 **LogicEngine**（解释 rule_set）。它们不认「拟办」，只认声明——这是纲领 §0.1 例外条款允许的唯一命令式落点。

---

## 16.12 这是「状态迁移应用」的范式价值

本应用是认知中心第一个完整的**有状态业务应用**，它示范了一套可复用的范式：

```
文档/事件 → 聚合根(编码) → AI 提炼+规则路由 → 状态机驱动的多人流转 → 全程留痕
```

督查闭环、整改任务、诉求办理等场景同构，未来可按此范式派生——聚合根 + 状态机 + 链路 + 卡片 + 留痕，换的是本体（实体/职责/规则），不换骨架。


