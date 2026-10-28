---
title: 从企业本体到可移植 Context Engine：CognitiveFactory 架构设计
status: Draft
date: 2026-08-28
---

# 从企业本体到可移植 Context Engine：CognitiveFactory 架构设计

> 企业真正需要的不是一个知道所有资料的 Agent，而是一套能够把企业本体、知识、规则、能力和业务旅程编译成可验证运行时的生产体系。

大模型已经能够理解自然语言、调用工具和生成方案，但企业业务并不会因为模型更聪明就自然变得确定。客户是谁、项目处于什么阶段、哪些事实可以采信、什么权限能够执行什么动作、结果是否真正发生，这些问题仍然需要稳定的业务语义和可审计的判断边界。

这正是 Context Engine 应当解决的问题。

它不是一个更大的 Prompt，也不是把所有企业资料塞进向量库。它以企业本体为语义骨架，以事实、知识和证据为输入，以 Logic、Policy、Function 和 Journey 为执行约束，在当前意图下生成一份有限、相关、可解释的业务上下文，并输出结论、证明、动作提案和运行轨迹。

围绕这个目标，完整体系可以归纳为四个角色：

```text
企业本体与知识控制面
          ↓
Authoring Harness + CognitiveFactory
          ↓
不可变 CognitiveRuntimePackage
          ↓
任意 Execution Harness
          ↑
企业平台注入 Intent、版本与发布策略
          ↓
Context → Reasoning → Proof → Action Proposal
          ↓
执行回执 → Outcome → Trace → 新数据集
          ↺
```

`CognitiveFactory` 是编译器和验证器，`CognitiveRuntimePackage` 是可移植制品，Harness 是 Agent 的运行底座，企业平台则负责意图、版本、实验、监控和反馈。四者不是四套重复系统，而是一条从企业语义生产到业务执行的完整链路。

本文描述的是目标架构，不代表当前代码已经具备全部生产能力；其中 `CognitiveRuntimePackage` 是目标制品名称。对 Sierra 的借鉴限于其公开能力所体现的 Context Block、Condition、渐进披露、测试和发布思想，不把未公开的内部存储或执行方式当作事实。

## 一、企业本体：不是静态模型，而是企业语义的生产源

企业本体首先是一个统一术语池。不同系统中的“客户”“账户”“项目”“机会”“负责人”和“成交”，需要被连接到相同的业务语义上。但统一术语只是入口，一套可以支撑推理和执行的本体至少还要描述八类内容：

| 原语 | 回答的问题 | 示例 |
|---|---|---|
| Object | 企业中有哪些稳定对象 | Customer、Project、Opportunity、Employee |
| Property | 对象当前具有什么事实和状态 | 阶段、金额、风险等级、更新时间 |
| Link | 对象之间是什么关系 | 客户拥有项目、员工负责机会、互动关联联系人 |
| Event | 什么变化已经发生 | 创建、跟进、报价、签约、回款、失效 |
| Function | 哪些确定性能力可以复用 | 查询、计算、校验、聚合、状态投影 |
| Policy | 什么条件和权限不能越过 | 数据范围、证据门槛、审批条件、动作限制 |
| Action / Outcome | 可以改变什么，如何判断结果 | 创建任务、发送通知、进入下一阶段、确认回款 |
| Journey / Evidence | 长期目标如何推进，结论依据什么 | 销售旅程、续约旅程、原始记录、执行回执 |

企业本体一定会不断增长和调整，因此必须区分两种状态：

```text
Authoring Ontology
= 可以新增、合并、废弃和修订的设计空间

Released Ontology Snapshot
= 经过验证后发布的不可变版本
```

在线 Runtime 不能直接读取正在修改的“最新本体”。否则同一份输入可能因为设计端刚刚改了一个关系或规则而得到不同结果。正确做法是从持续演化的企业本体中裁剪出一个有版本、有摘要、有来源的 `OntologySlice`，再把它编译进 Runtime Package。

```yaml
ontology_slice:
  id: retail.customer-journey
  revision: 2026.08.28.1
  status: released
  source_revision: enterprise-ontology@42
  objects:
    - Company
    - Person
    - Project
    - Interaction
    - Task
    - Risk
  relations:
    - Company.HAS_PROJECT.Project
    - Project.HAS_INTERACTION.Interaction
    - Employee.OWNS.Project
  evidence_policy: evidence.retail.v1
  content_digest: sha256:...
```

本体因此不是 Runtime 中一份永远不变的代码，而是企业语义经过治理、测试和发布后形成的版本化输入。

## 二、CognitiveFactory：长在 Harness 中，但不被 Harness 绑定

本体、规则和业务旅程的生产需要大量分析、生成、验证和迭代。Codex 一类 Harness 很适合承担这个作者端工作：读取数据结构，生成候选本体，补充 Logic，构造边界案例，运行回放，并根据失败结果继续修订。

但 Harness 不能成为最终正确性的来源。它负责提出和修改候选，`CognitiveFactory` 负责确定性地编译、测试、验证和发布。

```text
Authoring Harness
  ├─ 理解业务材料
  ├─ 生成本体和映射候选
  ├─ 生成 Logic / Policy / Journey
  └─ 分析失败案例
              ↓
CognitiveFactory
  ├─ validate
  ├─ build
  ├─ dataset test
  ├─ replay / simulation
  ├─ verify
  └─ release
```

这意味着 CognitiveFactory 可以“长在”Codex 里，以 Skill、Tool 和工作流的形式被使用，但它的核心契约、测试门禁和发布结果不能依赖某一个模型或 Harness。更准确地说，Codex 是 CognitiveFactory 的设计工作台，而不是 Runtime 的宿主限制。

CognitiveFactory 管理的对象包括：

- Ontology：对象、属性、关系、事件和约束；
- Knowledge：RAG、GraphRAG、Elasticsearch/OpenSearch 等全文检索及其证据来源；
- Logic：声明式推理规则和确定性 Function；
- Policy：适用条件、数据范围、证据门禁和动作边界；
- Action：动作参数、前置条件、权限和幂等契约；
- Outcome：执行回执、完成条件和评价口径；
- Journey：长期目标、阶段、等待条件和状态迁移；
- Intent：Runtime 支持的意图及其语义激活范围；
- Dataset：契约、回放、回归、边界和 Gold 数据集。

它生成的不是一次性的 Agent 配置，而是一份可以独立装载和验证的 Runtime 制品。

## 三、CognitiveRuntimePackage：可移植的企业推理制品

Runtime Package 是 Factory 的核心交付物。它应当不可变、有版本、有内容摘要、有兼容性声明，并且不携带在线凭据、会话状态或完整评测答案。

```text
runtime-package/
├─ manifest.json
├─ ontology/
│  └─ ontology-slice.json
├─ knowledge/
│  ├─ retrieval-config.json
│  ├─ documents/
│  └─ graph/
├─ logic/
├─ policies/
├─ functions/
├─ actions/
├─ outcomes/
├─ journeys/
├─ intents/
├─ schemas/
└─ smoke-tests/
```

一份 Runtime Manifest 可以这样描述：

```json
{
  "package_id": "retail.customer-journey",
  "version": "1.2.0",
  "status": "released",
  "runtime_api": "cognitive-runtime/1.0",
  "ontology_revision": "retail.customer-journey@2026.08.28.1",
  "knowledge_revision": "retail-knowledge@18",
  "policy_revision": "retail-policy@7",
  "function_runtime": "python>=3.11",
  "supported_intents": [
    "understand_customer_state",
    "advance_sales_opportunity",
    "identify_delivery_risk"
  ],
  "artifact_digest": "sha256:...",
  "verification": {
    "dataset": "retail.customer-journey.regression@2026.08.28",
    "report_digest": "sha256:...",
    "eligible": true
  }
}
```

完整 Gold、回归集和泄漏测试不能随 Runtime Package 发布，否则运行时知识可能间接获得测试答案。制品中只保留用于安装检查和协议校验的 smoke cases；完整数据集继续由 CognitiveFactory 管理。

为了让同一份制品运行在不同 Harness 上，Runtime 需要稳定的逻辑协议，而不是依赖某个 Harness 的内部对象：

```text
runtime.describe
intent.resolve
context.get
reasoning.run
reasoning.explain
action.propose
outcome.submit
trace.export
```

协议可以通过 Python API、MCP、stdio 或 HTTP 适配。Execution Harness 负责 Session、Goal Loop、模型调用、Tool 调度、审批和外部执行；Runtime 负责判断当前上下文是什么、结论是否成立、动作是否满足条件，以及依据来自哪里。

## 四、企业平台通过 Intent 管理 Runtime 的语义弹性

企业平台和 Runtime 的核心接口不是任意 Prompt，而是结构化的 `Intent Envelope`。

```json
{
  "intent_id": "intent-20260828-001",
  "intent": "advance_sales_opportunity",
  "subject": {
    "type": "Project",
    "id": "project-001"
  },
  "goal": "判断是否可以进入方案确认阶段",
  "constraints": [
    "do_not_contact_without_consent"
  ],
  "permitted_actions": [
    "create_task",
    "draft_message"
  ],
  "data_scope": [
    "customer",
    "project",
    "interaction"
  ],
  "context_budget": 8000,
  "required_evidence": [
    "customer_requirement",
    "decision_maker"
  ],
  "runtime_version": "retail.customer-journey@1.2.0"
}
```

意图注入不是向 Runtime 动态注入代码，也不是让调用方绕过权限。它控制的是一次推理工作集如何扩张和收缩：

```text
Intent
  ↓
定位 Subject 和当前 Journey
  ↓
选择 Ontology 子图
  ↓
激活相关 Context Blocks
  ↓
启用需要的 Knowledge Retriever 和 Function
  ↓
Policy 按权限、阶段和证据再次裁剪
  ↓
生成当前推理所需的有限工作集
```

这可以称为“语义弹性”。当意图从简单状态查询变成风险分析时，Runtime 可以扩展关系深度、增加证据类型、启用风险规则；当任务只需要确认下一次跟进时间时，则只装配项目、联系人和最近互动。它解决的是业务上下文的扩缩容，不等于基础设施副本数的自动伸缩。计算资源的扩缩容仍然由企业平台负责。

意图也只能激活 Runtime Package 已经声明的能力。未发布的 Function、未授权的数据域和未通过 Policy 的 Action，不能因为 Prompt 中出现了相关要求就被调用。

## 五、确定性的真正来源：概率生成，确定性裁决

企业知识进入 Context Engine，并不意味着所有推理步骤自动变成确定性的。RAG 召回、意图分类、文本抽取和 LLM 生成仍然带有概率性。真正可以形成确定性边界的是固定版本下的本体约束、Policy、证据门禁、Function、状态迁移和 Action Eligibility。

```text
LLM / RAG / GraphRAG
产生候选事实、候选关系和候选行动
              ↓
Ontology / Logic / Policy / Evidence Gate
验证类型、适用条件、证据和权限
              ↓
输出受治理的结论、Proof、Trace 和 Action Proposal
```

因此系统可以作出的严格承诺应当是：

> 在固定 Runtime Package、固定事实快照、固定 Function 版本和固定 Policy 下，资格判断、证据闭包、状态迁移和动作边界能够被确定性重放。

它不能承诺向量检索排序或 LLM 表达逐字一致，也不能把高相似度召回直接当作权威事实。概率部件适合发现候选，确定性 Runtime 负责裁决候选能否进入结论。

一次完整运行的输出至少应包含：

```json
{
  "result": "项目尚不能进入方案确认阶段",
  "context_blocks": [
    "project_state",
    "recent_interactions",
    "decision_chain"
  ],
  "proof": [
    "Project.stage = requirement_confirmation",
    "required evidence decision_maker is missing"
  ],
  "evidence_refs": [
    "source:ods_twenty__salesmasterproject/project-001",
    "source:ods_twenty__salesmastertouch/touch-018"
  ],
  "knowledge_revision": "retail-knowledge@18",
  "runtime_version": "retail.customer-journey@1.2.0",
  "trace_ref": "trace-20260828-0091",
  "action_proposals": [
    {
      "action": "create_task",
      "reason": "补充确认决策人",
      "execution_status": "not_executed"
    }
  ]
}
```

Action Proposal 不是已经执行的动作。真正的写入仍由 Harness 或企业 Action Gateway 完成，并通过 Outcome Receipt 把外部结果回传给 Runtime。

## 六、版本、在线升级和 AB：企业平台是控制面

Runtime Package 一旦进入生产，就需要像软件制品一样被管理。企业平台至少应承担：

- Runtime Registry、版本索引和签名校验；
- Package 与 Harness 的兼容性检查；
- Session 和 Journey 的版本固定；
- Shadow、Canary、AB 和分批发布；
- 运行监控、Trace 汇总和异常回放；
- 安全点升级、状态迁移和一键回滚；
- Outcome 回流以及新数据集沉淀。

“在线换轮胎”不能理解成在一次推理中途替换本体和 Policy。一个正在执行的 Session 应固定使用一个 Runtime 版本：

```text
Session A 固定 runtime@1.1
             ↓
平台发布 runtime@1.2
             ↓
新 Session 默认使用 1.2
或 Journey 到达 Safe Point 后显式迁移
             ↓
迁移失败则继续 1.1 或回滚
```

AB 也不能只比较模型回复是否更像人。企业 Context Engine 更应该比较上下文覆盖、候选召回、条件资格、证据闭包、动作合规率、结果完成率和人工接管率。涉及权限、资金、合规和不可逆动作时，应优先使用 Shadow 或 Canary，而不是让两个版本直接随机执行。

## 七、零售大师：第一个企业客户旅程验证场景

EventRouting 证明了本体、关系、证据门禁和确定性裁决可以用于政务责任路由。零售大师则可以验证同一内核能否支撑更接近 Sierra 思路的企业客户旅程。

现有数据库元数据显示，零售大师已经具备客户旅程所需的主要事实来源，包括 Company、Person、Opportunity、Project、Conversation、Message、Touch、Task、Score、Painpoint、Risk、Invoice 和 Receipt。元数据只能证明这些表和字段存在，具体业务含义仍需要通过样本、产品文档和责任人确认。

第一版不应把数百个数据库字段直接变成本体，而应先收敛为稳定对象：

```text
Company
Person
Project
Opportunity
Interaction
Task
Risk
Commitment
Employee
CommercialOutcome
```

再建立 Source Mapping：

| Source | 本体投影 | 主要用途 |
|---|---|---|
| `ods_twenty_company` / `ods_twenty_person` | Company / Person | 客户身份和联系人 |
| `ods_twenty__salesmasterproject` / `ods_twenty__opportunity` | Project / Opportunity | 当前阶段、金额、负责人和交易状态 |
| `ods_twenty__salesmasterconversation` / `ods_twenty__salesmastermessage` / `ods_twenty__salesmastertouch` | Interaction | 最近互动、意图、承诺和情绪信号 |
| `ods_twenty__salesmastertask` | Task | 下一步行动、责任人和期限 |
| `ods_twenty__salesmasterscorerecord` / `ods_twenty__painpoint` / `ods_twenty__riskandhelp` | Risk / Evidence | 风险识别和证据门禁 |
| `ods_twenty__invoice` / `ods_twenty__receipt` | CommercialOutcome | 开票、回款和最终业务结果 |

客户旅程 Runtime 可以首先支持三个意图：

```text
understand_customer_state
advance_sales_opportunity
identify_delivery_risk
```

这样既能验证 Ontology、Context Block、Condition 和 Progressive Disclosure，也能验证从客户事实到 Journey、Action Proposal 和 Outcome 的闭环，而不需要一开始就实现一个完整 Agent 平台。

## 八、工程落地：先用 Python 固化语义，再决定是否迁移 Go

当前阶段的主要风险是语义和契约不稳定，不是 CPU 不够快。因此第一版 CognitiveFactory 和 Context Engine 都适合使用 Python：

```text
Python CognitiveFactory
  ├─ Ontology / DSL 编译
  ├─ Dataset 管理
  ├─ Replay / Simulation
  └─ Verification / Release

Python Context Engine
  ├─ ABox / Graph
  ├─ Context Block / Condition
  ├─ Logic / Policy / Evidence Gate
  └─ Proof / Trace
```

SQLite 可以保存本体版本、Dataset Manifest、运行记录和本地事实索引；`sqlite-vec` 只用于相似案例召回和边界样本发现，不能改变 Gold、权限、证据或最终裁决。

当语义契约稳定，并且真实压测证明 Python 无法满足多租户并发、延迟、内存或单二进制部署要求时，再用 Go 实现执行热路径。只要 Runtime Package、Intent Envelope 和 Context Request/Response 协议保持稳定，Factory 与 Runtime 就可以独立演进。

## 九、建议的建设顺序

第一阶段先造出自己的 Context Engine，而不是先接入全部外部系统：

1. 固定 `ContextRequest`、`ContextResponse` 和 `IntentEnvelope`；
2. 实现 Ontology Registry、ABox、Graph 和 Provenance；
3. 实现 Context Block、Condition、Policy 和 Progressive Disclosure；
4. 实现 Logic、Evidence Gate、Proof 和 Trace；
5. 用合成客户旅程数据集跑通 Replay 和 Regression；
6. 由 CognitiveFactory 生成并验证第一份 Runtime Package。

第二阶段再接入零售大师：

1. 从实际表结构生成 Source Mapping 候选；
2. 用真实样本确认对象身份、关系和字段语义；
3. 建立客户、项目、互动、任务、风险和结果的本体投影；
4. 封装三个客户旅程 Intent；
5. 用脱敏回放数据集验证上下文和推理结果。

第三阶段才是 Harness 与企业平台：

1. 提供 Python、MCP 或 HTTP Runtime Adapter；
2. 接入一个 Execution Harness 验证可移植性；
3. 建立 Runtime Registry、签名、灰度、回滚和监控；
4. 接入 Outcome Receipt，让真实执行结果返回数据集和下一版本。

## 结语：确定性不是模型给的，而是企业自己生产出来的

这套架构的核心价值，不是再做一个 Agent Framework，也不是复制 Sierra 未公开的内部技术栈。它要解决的是一个更基础的问题：企业怎样把不断变化的语义、知识和业务规则，生产成可以被不同 Agent 安全消费的运行时制品。

企业本体提供统一语义，CognitiveFactory 把语义编译并验证，Runtime Package 把确定性能力带到不同 Harness，Intent 让企业平台按当前目标装配有限上下文，Policy 和 Evidence Gate 守住不可越过的边界，Outcome 和 Trace 再把真实结果送回下一轮生产。

最终形成的不是一个越来越大的 Prompt，而是一条可以持续演进的企业认知生产线：

```text
本体生产
  → 知识连接
  → Logic / Policy / Journey 组合
  → 数据集验证
  → Runtime 发布
  → Intent 驱动运行
  → Outcome 回流
  → 本体与知识继续生长
```

模型负责理解变化，Runtime 负责守住确定性，企业平台负责让两者长期运行在真实业务中。
