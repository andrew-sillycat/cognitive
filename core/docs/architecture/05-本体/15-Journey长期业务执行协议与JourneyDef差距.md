---
title: Journey 长期业务执行协议与 JourneyDef 差距
status: Approved
version: v1.0
designed_at: 2026-12-25
last_updated: 2026-12-26
approved_at: 2026-12-26
parent: 10-最终元模型-设计基线.md
---

# Journey 长期业务执行协议与 JourneyDef 差距

[架构目录](../README.md) · [本体设计基线](10-最终元模型-设计基线.md) · [Journey 退役与业务状态迁移](13-Journey退役与业务状态迁移.md) · [Harness 底座与 Skill 管理](../09-方案运行时/09-Harness底座与Skill统一管理和发布.md)

> 2026-12-26 正式采纳。保留 Journey，取代 13 号退役方案。第 10 节记录 `15a1119e` 的改造前差距，第 11 节界定本次可执行范围。状态表和发布要求描述目标协议，不能据此推断通用调度、迁移、外部执行器已上线。
>
> 参考依据：《Sierra 的整体架构：从客户上下文到长期业务执行》（2026-08-25），以及 Sierra 公开材料 [Horizon](https://sierra.ai/product/horizon)、[Context Engineering](https://sierra.ai/blog/context-engineering-the-key-to-great-agents) 和 [Agency](https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents)。本文是面向 Cognitive 的协议整理，不把公开材料之外的内部实现推断写成 Sierra 事实。

## 1. 定义

**Journey 是围绕一个长期存在的业务对象，持续追求明确 Goal，并以可验证 Outcome 结束的一等业务对象。**

它跨越多次事件、多次唤醒和多个外部系统。一次对话、一次 Agent 运行或一次 API 调用只处理其中一次激活，不能代表整个 Journey 已经完成。

Journey 不等于下面任何一项：

- 不是流程图或阶段表。规定顺序和步骤的流程属于 Workflow。
- 不是一次性任务。Task 可以结束，Journey 仍可能在等待外部决定。
- 不是 Skill。Skill 是某次执行可用的说明和工具组合，不保存业务目标状态。
- 不是 Agent 会话。Agent Runtime 可以替换、休眠或被销毁，Journey 的目标不能随之丢失。
- 不是对象状态机。对象状态由权威业务服务和证据决定；Journey 保存自己的目标状态。

Journey 也不是非用 Agent 不可。页面办理、确定性 Workflow 和 Agent 可以使用同一份 Journey 定义、事实和权限。Agent 是可选执行器，不是 Journey 的所有者。

## 2. 分层与职责

协议沿用 Sierra 的三层职责划分。这里是 Cognitive 的目标分层，不宣称 Sierra 内部存在完全相同的调用关系。

| 平面 | 负责 | 不负责 |
|---|---|---|
| 业务平面 | Journey、Signal、Goal、Outcome、业务对象与证据契约 | Agent 内部规划、模型路由、容器调度 |
| 编排平面 | Context Block、Condition、Skill、Workflow、Rule/Policy、工具契约、渐进披露 | 持久业务状态、最终行动授权 |
| 执行平面 | Runner、消息队列、推理循环、检查点、休眠和恢复 | 定义业务目标、修改政策、决定业务完成 |

确定性约束位于 Cognitive 和权威业务系统：

- 对象事实由本体、证据和来源系统拥有。
- 资格、红线、审批和行动准入由 Rule、Policy 与 Action Guard 判定。
- 业务状态只由权威事件、成功回执和获准 Action 改变。
- Agent 可以根据授权上下文提出判断、缺证清单和行动提案，不能直接修改业务状态。

```mermaid
flowchart LR
    E["业务事件 / 计划时间 / 人工触发"] --> R["Journey Resolver"]
    R --> I[("JourneyInstance<br/>长期目标状态")]
    O["权威对象与证据"] --> C["Context Compiler"]
    I --> C
    C --> A["Activation Package<br/>本轮目标、上下文、能力、限制"]
    A --> X["可选执行器<br/>页面 / Workflow / Agent Runtime"]
    X --> P["判断、缺证清单、ActionProposal"]
    P --> G["Cognitive 规则、审批与 Action Guard"]
    G --> T["Action Gateway 执行"]
    T --> Q["回执 + 权威系统结果回读"]
    Q --> I
    Q --> M["Outcome / 只读审计"]
```

## 3. 核心对象与不变量

### 3.1 对象职责

| 对象 | 含义 | 权威归属 | 生命周期 |
|---|---|---|---|
| Business Object / Fact | 企业现实对象、属性、关系和有效时间 | 权威业务系统与本体事实层 | 业务决定 |
| JourneyDefinition | 可复用的版本化业务目标契约 | Cognitive 设计态发布库 | 不可变发布版本 |
| Context Binding | 对现有上下文资产的条件引用与只读范围 | JourneyDefinition | 随模型发布，引用原资产版本 |
| JourneyInstance | 某个业务对象上一次持续目标的当前状态 | Cognitive 运行态 | 跨事件、跨天、跨系统 |
| Activation | 一次事件、时间或人工唤醒 | Cognitive 调度与事件层 | 一次运行窗口 |
| Activation Package | 某次 Activation 的确定性编译结果 | Cognitive Context Compiler | 本轮有效，可审计 |
| Agent Run / Checkpoint | 某次推理和工具循环及恢复点 | Agent Runtime | 可休眠、重建或替换 |
| ActionProposal | 对业务世界提出一次受控变更 | 提出方生成，Cognitive 保管 | 待裁决、待审批、已拒绝或已执行 |
| ActionReceipt / Outcome | 外部系统实际结果与经核验的业务结果 | 权威系统与 Cognitive 事件层 | 追加写、不可变 |

### 3.2 必须保持的不变量

1. 一个 `JourneyInstance` 只有一个 `tracked_object_ref`。`subject_ref` 可以指向服务对象，也可以与主跟踪对象相同。
2. `JourneyDefinition` 是可复用定义；`JourneyInstance` 是真实目标状态；`Agent Run` 是一次执行。三者不能合并。
3. Journey 只保存目标进展、等待、唤醒条件和 Outcome，不复制完整业务对象状态。
4. Journey 阶段只表达目标层里程碑。强制步骤顺序属于 Workflow，不能写进 Journey 阶段。
5. 非终态实例按 `tenant_id + journey_definition_id + tracked_object_ref + concurrency_key` 唯一。
6. 状态转换必须由经核验的事件、证据、成功 Action 回执或获准人工决定触发。
7. 模型输出是候选判断或提案。没有 Action Receipt 和权威结果回读，不能判定动作成功或 Journey 完成。
8. `unknown`、`conflict`、`stale` 和 `access_denied` 必须显式返回。未知不能折叠为 false、空值或“通过”。
9. 授权、撤权和状态检查必须在每次工具调用或提议时按当前环境重新执行。编译包只缩小范围，不授予永久权限。
10. Agent Runtime 可以整体替换。移除或停机后，Journey 状态、业务办理和审计仍然存在。

## 4. Journey 与 Workflow、状态的区别

### 4.1 Journey 与 Workflow

| 维度 | Journey | Workflow |
|---|---|---|
| 主要对象 | 长期 Goal 与 Outcome | 必须按顺序完成的步骤与证据 |
| 约束对象 | 目标边界、成功条件、人工关口 | 步骤顺序、检查点、异常出口 |
| 路径选择 | 在护栏内可由规则、人或 Agent 选择下一步 | 只能执行当前步骤或合法分支 |
| 失败处理 | 等待、重规划、转人工、升级或终止 | 进入明确异常分支 |
| 运行时状态 | `JourneyInstance` | Workflow Run |
| 典型场景 | 完成预授权并预约、解决争议、完成一笔尽调 | 身份核验、合规摄入、多步审批 |

Journey 可以按 Condition 挂载一个 Workflow 作为 Context Block。Workflow 在受监管阶段把自由度收窄，不拥有 Journey 的 Goal 和 Outcome。

### 4.2 四种状态不能混用

| 状态 | 例子 | 归属 | 写入方 |
|---|---|---|---|
| 业务对象状态 | 押品已核验、合同已生效 | 本体对象与权威系统 | 获准 Action、权威回执、人工确认 |
| Journey 目标阶段 | 等待支付方决定、等待补件 | `JourneyInstance` | 由目标事件与证据推导后记录 |
| Journey 运行状态 | `active`、`waiting`、`blocked`、`completed` | `JourneyInstance` | Journey Runtime |
| Agent 运行状态 | 思考、调用工具、休眠、失败 | Agent Runtime | Agent Runtime 内部 |

Journey 阶段可以为了查询方便缓存在实例中，但它是事件和条件的投影，不是第二套可独立手工修改的业务状态。

## 5. 八类逻辑上下文

Journey 是根契约。Context Block 只表示逻辑分组，**不新增资产表、独立目录或第二份规则配置**。`context_bindings[]` 由 `block_type`、`ref`、`when` 组成；条件命中只允许缩小服务端上限。

| 分类 | 现有资产或约束 | 首期 |
|---|---|---|
| Journey | 模型快照内 `JourneyDef` | `collateral_review@1.0.0` |
| Tool | `function://id@version`、`action://id` | 函数固定版本，行动由模型锁定，仅 `validate_*` |
| Policy | `rule://id@version` | 检查已启用版本及内容 |
| Workflow | `workflow://id@version` | 预留，不启动编排器 |
| Knowledge | 案内已核验证据 | 只读，不建知识副本 |
| Memory | 案内已核验事实 | 只读，不开放记忆写入 |
| Glossary | `glossary://域/分类` | 沿用标准术语库，试点未挂载 |
| Response | `skill://id@version` | 技能已有消歧、拒止与 ResponseGuide，不重复编写 |

`skill` 是执行说明，`oag_scope` 是数据访问上限。后者只引用已有实体字段、关系两端和材料编码；排除项优先。预留类型不产生隐式数据权限，试点无法解析的命中引用阻断编译。

## 6. JourneyDefinition 协议

定义随 `OntologyModel` 一起发布。[Schema](../../../ontology/schema/journey_protocol.go) 和[授信种子](../../../scripts/testdata/credit/main.go) 是可执行形状。旧 `Stages`、`SuccessCriteria` 等仍可读；完整编辑使用 `journey_contract`，高级契约拒绝简化投影回写。

```yaml
# collateralGoal() 节选，非独立模型文件
id: collateral_review
tracked_object_type: DDCase
subject_type: CollateralAsset
concurrency_key: [case_id, collateral_asset_id]
initial_stage: evidence_collection
context_bindings:
  - block_type: tool
    ref: function://calc_collateral_ltv_bps@1.1.0
    when: {stage_in: [risk_review]}
  - block_type: policy
    ref: rule://RULE_FACILITY_COLLATERAL_LTV@1.0.0
    when: {stage_in: [risk_review]}
```

`goal_stages[].advance_when`、`context_bindings[].when`、`outcome.success/failure/escalation/cancellation` 共用有深度上限的条件树。每个节点恰有一个运算符：`all`、`any`、`not`、`fact_compare`、`evidence_present`、`stage_in`、`receipt_or_decision_state`。未取得属性、未核验、过期、冲突为 Unknown。只有最终值 True 才能推进或放行；完成还要求 `required_evidence` 全部有效、不同结局不冲突。`FailClosed=false` 不改变此规则。

`modelcheck` 校验阶段、并发键、材料、属性、关系与行动。设计器发布预检还要用当前组织的目录解析 Rule、Function 和 Skill；脱离组织的静态模型检查只验证其引用格式。编译和回调再次核对本轮命中的资产。

## 7. JourneyInstance 协议

### 7.1 权威边界

`DDCase` 管案卷、支行、主办与复核、封签；`DocumentArtifact` 管原件哈希、时效和复用授权；`IssueAlert` 与 `ChangeProposal` 管问题与人工决策。Journey 不复制上述事实。首期只读取本案原件，即使存在跨案复用授权也不自动借用材料。

[运行库](../../../foundry/journeyruntime/runtime.go) 的 `journey_instance` 只保存身份、`definition_release`、`tracked_object_ref`、`subject_ref`、`concurrency_key`、`status`、`stage_ref`、`waiting_for`、`event_cursor`、`outcome_ref`、`revision`。SQLite 和 PostgreSQL 使用相同的非终态部分唯一索引及版本条件更新。`journey_activation` 按实例和 `dedup_key` 去重；执行包、`journey_result`、提案关联和 `journey_outcome` 分表追加，执行失败也不能覆盖旧结果。

### 7.2 状态

以下为协议状态全集。首期用 `active`、`waiting` 和经回执核验的结局；`blocked` 是本轮结果，`completion_pending_sync` 是审批后待同步的 HTTP 202 响应。试点不配置独立的升级流程。

| 状态 | 含义 | 可进入的下一状态 |
|---|---|---|
| `active` | 有可执行下一步 | `waiting`、`blocked`、`escalated`、`completion_pending_sync`、`completed`、`failed`、`cancelled` |
| `waiting` | 正常等待事件、时间、人工决定或外部系统 | `active`、`blocked`、`escalated`、`cancelled` |
| `blocked` | 缺少证据、权限、有效版本或外部异常未解决 | `active`、`escalated`、`failed`、`cancelled` |
| `escalated` | 已交人工负责，等待人工处理 | `active`、`waiting`、`completion_pending_sync`、`completed`、`failed`、`cancelled` |
| `completion_pending_sync` | 外部动作已成功，状态、事件、Memory 或下游尚未完成同步 | `completed`、`blocked`、`escalated` |
| `completed` | 成功条件和必需证据已经核验 | 终态 |
| `failed` | 失败条件已核验 | 终态 |
| `cancelled` | 获准取消且已记录原因 | 终态 |

终态不能由普通更新直接改回。纠错必须走新的获准 Action 或业务事件，并保留原记录。

### 7.3 阶段与等待

- `stage_ref` 表示目标层里程碑，不表示对象权威状态，也不表示 Agent 当前步骤。
- 进入、离开阶段由经过验证的事件、证据、审批或回执满足条件后推导。
- Agent 可以建议等待或推进，Cognitive 决定是否改变实例状态。
- 等待不是保持一个 Agent 进程在线。Runtime 可以休眠或销毁，新事件到来时重新编译上下文再唤醒。
- 阶段没有独立业务含义时可以不配置，只用 `status`、`waiting_for` 和 Outcome 表达进展。

## 8. Activation 与 Agent 协议

### 8.1 最小执行包

[编译器](../../../aip/dshcompiler/activation.go) 根据实例和当前事实投影生成 `instance`、`goal`、`tools`、`skills`、`oag_scope`、`pins`。`state_snapshot_digest` 覆盖权威输入；`release_digest` 锁定定义与命中资产；`package_digest` 覆盖上述内容及游标，不含随机会话号、时间或访问令牌。

- `evidence_collection`：只有 `oag_object_query`、`oag_evidence_explain`。缺有效 M56 时保留案内材料引用和缺口，不显示另一案共享对象的审批值。
- `risk_review`：本案 M41、M56 有效且敞口、估值、顺位满足条件，才增加 `skill_collateral_ltv@1.0.0`、`query_calc_collateral_ltv_bps@1.1.0`、`rule_RULE_FACILITY_COLLATERAL_LTV@1.0.0`、`validate_confirm_collateral_ltv_margin`。`@版本` 表示锁定资产，MCP 工具名本身不含版本。
- 绑定工具不接受模型传入案号、金额或身份。服务端每次重验身份、授权、材料、实例和版本；凭证留在主机，DSH 只持本轮临时令牌。未绑定的工作区问答不挂载行动提案工具。

### 8.2 Runtime 可以做什么

Agent Runtime 可以：

- 理解当前目标与缺口。
- 提出假设和调查路径。
- 调用受控的只读查询和确定性计算。
- 比较证据、记录反面证据和不确定性。
- 说明缺少什么证据，或请求澄清。
- 提交类型化 `ActionProposal`。
- 建议等待、升级或结束当前执行轮次。

Agent Runtime 不可以：

- 修改 `JourneyInstance.status`、`stage_ref` 或 Outcome。
- 直接改变业务对象、批准自己的行动或绕过 Action Guard。
- 扩大读取范围、申请新权限或自行选择未锁定版本。
- 把模型推测写成确定事实。
- 将“没有查到”当作“不存在”，将“缺证”当作“风险为 false”。
- 仅凭工具调用成功或文字结论宣布 Journey 完成。

### 8.3 结构化结果

`result_kind` 区分缺证、发现、阻断和候选提案。`supporting_evidence_refs` 保留材料码、原件号及哈希，`counter_evidence_refs` 记录超限，`uncertainties` 标明缺口。`action_proposals` 记录目标、核定参数、规则与预检裁决，`trace_refs` 标识调用。模型文本不进入状态求值，绑定轮次不继承工作区对话。

### 8.4 Action 生命周期

```text
Agent 或人工形成 ActionProposal
  -> 重新读取当前实例、对象状态、权限、证据和版本
  -> Rule / Policy / Guard 逐项裁决
  -> 需要审批时绑定具体参数和证据进入审批
  -> Action Gateway 使用幂等键执行
  -> 保存 ActionReceipt
  -> 回读权威系统真实结果
  -> 以同案提案、回执和对象版本重算 Outcome
  -> 原子更新 JourneyInstance 并追加 Outcome
```

外部成功但本地同步失败时进入 `completion_pending_sync`。外部请求超时后先按幂等键和外部引用查询结果，不能直接重发。

### 8.5 错误与失败语义

| 情况 | 返回 | 处理 |
|---|---|---|
| 无权读取或提议 | `access_denied` | 拒绝并审计，不返回被保护内容 |
| 版本或权限在编译后变化 | `stale` | 本轮调用拒绝，重新编译或撤销 |
| 当前状态不允许 | `state_conflict` | 不执行；保留双方版本和原因 |
| 证据缺失或过期 | `missing_evidence` / `stale_evidence` | 进入等待或阻塞，不判完成 |
| 规则冲突或关键输入未知 | `review_required` | 阻止自动放行，转人工 |
| 同一事件重复到达 | `duplicate` | 返回 409；按实例查询既有执行记录，不重复创建行动 |
| Runtime 超时或崩溃 | `runtime_unavailable` | Journey 保持原状态；恢复后使用当前事实重新编译 |
| 写入结果不明确 | `result_unknown` | 先查询外部结果，不盲目重试 |

所有安全、授权、放行和完成判断默认 fail-closed。`FailClosed` 应是实现的不变量，不应依赖调用方记得填写一个布尔值。

## 9. 版本、发布、审计与回放

1. `JourneyDefinition` 发布后不可变。修改目标、阶段、条件或绑定都产生新版本。
2. 发布记录固定 JourneyDefinition、关联 Context Block、Policy、Workflow、Function、Action、Skill 和 Evaluation Suite 的版本与摘要。
3. 新实例默认使用新发布版本。已有实例默认继续使用创建时固定的版本；升级必须显式迁移并重新校验，不得后台热替换。
4. 紧急撤权、下架和禁用立即影响工具调用、行动和安全判断，即使实例仍固定在旧发布版本。
5. 每次 Activation 记录输入事件、对象快照摘要、命中 Block、条件结果、工具调用、模型与 Runtime 版本、ActionProposal、GuardDecision、Receipt 和 Outcome。
6. Agent 输出本身不承诺可重复。可回放的是业务输入、版本、规则裁决、证据和已发生的外部结果；模型输出作为运行记录审计，不冒充确定性事实。
7. Outcome 真实发生后才进入结果评估和经营指标。对话完成、计划生成或模型自述成功都不计入 Outcome。

## 10. 改造前差距（dev@15a1119e）

### 10.1 基线盘点

核对时间：2026-12-25；范围：`core/`。

当前已有：

- [`JourneyDef`](../../../ontology/schema/journey.go#L6) 已包含身份、目标、激活、上下文、决策、行动、Guard、完成、Memory、Evaluation 和多阶段字段，是一份有价值的设计草稿。
- [`JourneyInstance`](../../../ontology/schema/journey.go#L260) 已列出目标状态、等待、当前阶段、事件游标、发布引用和 Outcome 引用。
- [`checkJourneys`](../../../ontology/modelcheck/solution_asset_checks.go#L147) 已校验对象类型、事件、Logic、Guard 名称、Action、阶段转换、等待超时、Memory 基本字段、Evaluation Suite 和 Outcome Event 引用。
- [`runtime_contracts.go`](../../../ontology/schema/runtime_contracts.go#L20) 已有 `EvidenceRecord`、`FactAssertion`、`BusinessEvent`、`ActionProposal`、`GuardDecision`、`ActionReceipt` 和 `MemoryWrite` 公共类型。
- [`dshcompiler`](../../../aip/dshcompiler/compiler.go#L392) 已有版本固定、内容摘要和禁止向 Agent 暴露高权限写工具的编译基础。
- 草稿、发布、模型包快照、Evaluation Suite 和 ReleaseRecord 已提供部分发布治理基础。

当前没有形成完整协议闭环：

- `JourneyInstance` 只出现在类型定义和设计文档中，当前 `core` 没有以它为主记录的存储、Resolver、调度器或状态推进服务。
- `JourneyDef` 仍被标为“存量兼容”，试点租户的 Journey 写入被接口阻断；另一方面 `13-Journey退役` 又要求退出该模型。产品方向没有统一。
- DSH 编译只把 `JourneyKey` 写入 `journey_anchor`，没有按 JourneyDefinition、JourneyInstance、阶段或本轮 Condition 编译上下文和能力。
- DSH MCP 装配仍按整个工作区暴露工具并加载全部工作区 Skill，没有从 Journey 实例生成最小 Activation Package。
- 没有 Context Block 公共模型、渐进披露编译器、受控 Outcome 类型和可执行的完成条件求值器。

### 10.2 逐项差距

| 协议要求 | 当前代码 | 差距与风险 | 优先级 |
|---|---|---|---|
| Journey 是一等长期业务对象 | `OntologyModel.Journeys` 注释为“存量兼容”；退役草案要求退出 | 概念与实施方向相反。继续迁移会删除刚刚确认需要的长期目标层 | P0 |
| Definition 与 Instance 明确分离并持久化 | 两个类型都在 `schema/journey.go`；无运行引用或存储 | 没有可恢复的目标对象，长任务只能退化到会话或案卷附加字段 | P0 |
| 实例唯一性、并发与版本固定 | 有 `IdentityRule`、`ConcurrencyKey`、`Cardinality`、`ReleaseRef`；只校验类型存在，无唯一键或 CAS | 两笔授信共用同一押品时可能串案；重复事件可能重复创建实例 | P0 |
| Context 由独立 Block 按 Condition 编译 | 只有内嵌的 `ContextContract.Reads`、`RelatedObjectPaths`、`ExcludedData`、`SnapshotRefs`、`FreshnessLimit`；无 Context Block、Condition 或渐进披露 | 无法独立版本化规则、Workflow、知识、Memory 等，也无法验证某轮到底用了哪份上下文 | P0 |
| 每轮生成最小 Activation Package | 无此类型或编译器；DSH 读取整个工作区并挂载全部 Skill | 业务边界仍在 Agent/Prompt 侧，模型可能看到无关数据和工具 | P0 |
| 只有 Cognitive 改变目标与业务状态 | Agent MCP 工具声明为只读，行动预检生成提案；但没有从 Journey 实例到 ActionProposal、GuardDecision、ActionReceipt、Outcome 的实际运行链 | 现有类型是零件，没有装配成端到端协议 | P0 |
| 明确的 Goal、Success、Failure、Cancellation、Escalation | `Objective`、`SuccessCriterion` 和 `JourneyCompletionContract` 已存在；条件多为字符串或单字段判断 | 不能可靠计算复杂完成条件，无法处理证据缺失、冲突和未知；界面只投影首个成功字段 | P1 |
| 结构化条件与三值结果 | `JourneyCondition`、`SuccessCriterion` 和多数 Contract 字段为字符串，无统一表达式语义 | 静态检查只能查引用，不能查类型、范围、unknown 和条件冲突 | P1 |
| Activation 的入口、抑制、去重与恢复 | `JourneyActivationContract` 已定义字段；只校验 EventTriggers 引用 | 条件、去重窗口、已有实例恢复和定时唤醒都没有实现 | P1 |
| Journey 阶段与 Workflow 分离 | `JourneyStageDef` 同时含 `ActionRefs`、`LegacyScenarioPolicies`、`Orchestrations`、Transitions、WaitFor、Timeouts；同时存在 `NextStages` 和 `Transitions` | Journey 被做成工作流容器；规则、能力和逐步编排耦合；两套转换字段产生二义性 | P1 |
| Guard 在动作时按当前环境裁决 | `JourneyGuardContract` 是八个布尔加 `FailClosed`，没有绑定 Policy 或具体 Action 的裁决语义 | 布尔声明不能证明检查真的执行；零值 `FailClosed=false` 与 fail-closed 原则相反 | P1 |
| Action 事务、审批、幂等和回执 | 有 `ActionContract`、`ActionProposal`、`GuardDecision`、`ActionReceipt`；Journey 与它们尚未接线 | 阶段行动白名单容易被误当成授权；无法确认动作是否实际发生 | P1 |
| Memory 写入经证据和权限控制 | 有 `JourneyMemoryContract` 与 `MemoryWrite`；模型检查只要求 `when`、`target`、`schema_ref` 非空 | 不校验目标、证据、合并、保留期；模型推测可能被误写成长期事实 | P1 |
| 发布固定准确版本并支持回放 | 有模型包版本、Evaluation Suite 和 `JourneyRevision` 字符串；无 Activation 级固定快照与重放协议 | 同一 Journey 可能在不同时间悄悄换定义、规则或上下文，无法复现 | P1 |
| Runtime 可替换，休眠后从业务状态恢复 | Runtime 只能使用当前工作区通用智能体；Agent 循环与业务工具装配耦合 | 换 Runtime、恢复长任务和替换模型都需要改业务代码 | P1 |
| 完整编写与查看协议 | 前端 `DesignJourney` 只投影 tracked/subject、objective、reads、approval、单个成功字段和 stages；试点接口因投影无法无损往返而拒绝 Journey 写入 | 现有页面不能表达或查看完整定义；写入与读取语义不一致 | P2 |
| 语义与运行验收 | 现有测试覆盖引用检查、草稿 CRUD 和发布；没有 `JourneyInstance` 运行、等待恢复、Context 裁剪、回执或回放测试 | 测试只能证明定义能保存，不能证明长期业务协议可执行 | P1 |

### 10.3 已可复用的基础

整改不需要推翻全部现有资产。优先复用：

- 本体中的 Entity、Relation、Action、Event、Logic、Function、Evidence 和 Workflow 语义。
- `runtime_contracts.go` 的证据、事件、行动提案、Guard 裁决和回执信封。
- 模型检查器已有的引用闭合与编译期错误报告方式。
- 模型包、Evaluation Suite、ReleaseRecord 和内容摘要机制。
- DSH 编译器固定 Function/Skill 版本、生成摘要、禁止高权限写工具的做法。
- 当前 `JourneyDef` 中的身份、目标、激活、完成、Memory 和 Evaluation 字段草稿。

## 11. 第一阶段交付

`OT.20` 从待评审转入部分实现。`OT.11` 保留目录和兼容读取；`AI.14` 增加按阶段编译；`AI.03` 增加[案卷检视](../../../web/src/fde/components/JourneyInspector.vue)。[验收规格](../../../testing/specs/journey-runtime.yaml) 将八项不变量对应到测试。

| 任务 | 操作与接口 | 结果 |
|---|---|---|
| S01 绑定 | 主办在本体智能体侧栏选择已授权实例，或按案号、押品绑定。`POST /api/cognitive/journey-instances` 传 `definition_id`、`case_id`、`asset_id` | 解析或复用非终态实例；GET 同一路径只列可见实例 |
| S02 核验 | 在该根路径下 `POST /{id}/activations` 或 `POST /{id}/events`，传 `dedup_key` 与可选递增 `cursor` | 唤醒只触发回读。材料登记、复核仍在案卷服务。重复事件 409，旧游标 409 |
| K01 “核验本案押品” | 对应 S02，手选实例，`POST /api/cognitive/dsh/agent/turns` 传 `journey_instance_id` 和 `message`。缺模型时使用确定性核验 | 不从自然语言猜测案号。缺证等待，材料齐全后可产生候选，不能提交审批或自批 |
| S03 送审 | 主办显式 `POST /{id}/activations/{activation}/proposals`，请求体 `{}` | 复查当前包，以场景预检令牌创建提案，事务内关联激活并转为等待复核 |
| S04 复核 | 具名复核人 `POST /api/operational/proposals/{proposal_id}/accept`，传 `command_id`；驳回用 `/reject` | 审批事务内保留原回读。结论同步失败显示“已审批，结果待核对”，不允许再次激活；驳回后可重新核验 |
| S05 审计 | `GET /{id}` 或 `GET /{id}/activations` | 返回实例、各轮包及结果、提案编号和 Outcome。切案丢弃输入、模型答复及未完成请求 |

**复现。** 从 `core` 运行 `go test -count=1 ./cmd/cognitive -run TestJourney`。测试使用隔离的 PostgreSQL 和 `go run ./scripts/testdata/credit -journey-pilot`，为 `synthetic-credit`、`demo` 支行准备 `alice` 和 `reviewer`。两案共用 `FIN-A` 和 `ASSET-A`。01 核验 M56 后，敞口 4,500,000,000 分、评估值 6,000,000,000 分，得 7500 bps，高于 7000 bps；按 M41 送审并回读 3,150,000,000 分和 3700 bps。02 仍等待。

### 11.1 业务与执行边界

- [Journey 内核](../../../foundry/journeyruntime/runtime.go) 按定义中的 `concurrency_key` 顺序拼接适配器提供的可信值，拒绝缺值、重复字段和分隔符歧义。`case_id`、`asset_id` 是试点 API 的兼容名称，不是内核必填字段。双库测试另用订单号、行号验证。
- [授信适配器](../../../aip/creditjourney/adapter.go) 负责案卷授权、关联对象、材料、版本和阶段工具上限、候选预检、送审与[回执校验](../../../aip/creditjourney/decision.go)。HTTP 层装配试点适配器，负责请求和鉴权。新业务需提供自己的定义、可信适配器与服务装配，不在内核或 Harness 增加行业分支。
- 本案 Pipeline 原件的 URI 必须匹配来源案号和哈希，已登记的同一 URI 不允许改编号、材料或租户重新登记。通用授权复用仍引用原记录，不等于试点独立收件。先筛选当前复核人核验、未失效的原件；唯一一份再验文件及内容，多份冲突阻断。过期件保留在审计中。
- 绑定 Skill 只传 `{}`，输入由服务端投影。收件阶段不能加载风险工具。核验、预检、审批按原始整数分计算，`Value` 是取整展示，`Matched` 是规则裁决，不能以 `7500` 等值或展示值替代。`trace_refs` 中的规则运行号可在本租户与机构的规则运行库查询。模型无送审、复核、确认完成权限。

### 11.2 事件与故障恢复

`journey_event` 分开保存外部事件、动作回读和内部通知。外部激活与结果同步共用去重键及递增游标；兼查旧激活键。事件登记、实例版本条件更新和对应激活或结论在同一事务提交。内部通知不消耗外部游标。驳回后若通知中断，返回 `202 rejection_pending_sync`，补投 `/events` 回读已驳回提案，不能凭事件正文改变状态。

审批事务把回执和当时实际读到的敞口、保证金、范围写入追加记录，将 `waiting_for` 改为 `completion_pending_sync`。后续写入 Outcome 失败返回 `202`。用相同命令重试或补投事件时，必须匹配原案、原提案、原复核人、命令、执行版本、回读和完成条件。对象版本已前进但上述业务字段相同，可按原回执恢复；关键字段变化则保留待核对，不再审批。旧记录没有事务回读时只允许精确匹配原版本。补同步不依赖模型，未设后台定时重试。

**待业务裁决。** 01 降低共用授信敞口后，02 若独立补齐材料且未超限，仅返回 `findings`，不沿用 01 的回执。“无需补足”是否能成为具名复核终态尚未定义。

**边界。** 只接授信试点的已发布场景、一案一押品、两阶段单后继。M41 使用合成材料格式，M56 是原件准入依据，估值读取已发布的权威对象。未交付通用调度、历史定义跨版本迁移、自由记忆写入或完整建模编辑器。外部身份撤销时效取决于宿主验证器。定义摘要不匹配时阻断，不自动升级在办实例。

## 12. 评审裁决

1. 定义随本体发布；本轮依赖独立锁摘要。
2. 运行库只持推进游标和追加式审计，案卷服务仍是办理依据。
3. 使用结构化三值条件，不运行字符串脚本。
4. 保留旧字段，完整契约与简化编辑分开，禁止静默降级。
5. 13 号退出实施依据，保留双案反例。Harness 负责一次执行，长期恢复由 Cognitive 依据业务状态决定。
