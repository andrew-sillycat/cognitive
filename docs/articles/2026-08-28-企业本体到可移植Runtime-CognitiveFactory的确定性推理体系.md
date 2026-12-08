---
title: 高速换轮胎：从企业本体到可移植 Runtime 的 CognitiveFactory
status: Final
date: 2026-08-28
---

# 高速换轮胎：从企业本体到可移植 Runtime 的 CognitiveFactory

> 企业 AI 的下一步，不是把更多资料放进 Prompt，而是把企业不断生长的语义，生产成可以被不同 Agent 安全加载和验证的推理 Runtime。

企业已经拥有大量系统、文档、流程、指标和历史交互，但这些信息通常分散在不同应用中。CRM 使用一套术语，客服使用另一套术语，销售团队又用自己的简称。相同的客户、项目和行动，在不同系统里可能拥有不同的身份、状态和含义。

大模型可以帮助我们理解这些材料，却不能单独解决一个更根本的问题：

```text
什么是企业中的对象？
对象之间有什么关系？
哪些事实可以采信？
什么条件下可以进入下一阶段？
什么动作可以执行？
怎样证明这个结论成立？
```

因此，我们需要的不是一个越来越大的 Agent，而是一条从企业本体到可运行推理制品的生产链。

```
企业本体
   ↓
CognitiveFactory
   ↓
CognitiveRuntimePackage
   ↓
任意 Harness Agent
   ↓
Intent 驱动的上下文和推理
   ↓
Outcome / Trace 回流
```

这套设计可以概括为四个判断：

1. 企业本体是持续增长和调整的统一语义池；
2. CognitiveFactory 是长在 Harness 中的本体与推理包生产、测试和发布工具；
3. 企业平台通过注入 Intent，控制 Runtime 当前需要加载多少语义和能力；
4. Agent Runtime 可以替换，业务语义和推理制品不应被某一个 Agent Runtime 绑死。

本文描述的是目标架构，不把 Sierra 未公开的内部实现当作事实。借鉴的是它公开呈现的 Context、Condition、渐进披露、评测和发布思想。

## 一、企业本体：统一术语池，也是企业的语义骨架

企业本体可以从“统一术语池”开始理解，但它不能只是一份 Glossary。真正能够支撑 Context Engine 的本体，还必须把术语连接成可执行的语义结构。

```
Object       企业中稳定存在的对象
Property     对象的事实和状态
Link         对象之间有方向的关系
Event        对象状态发生的变化
Function     可复用的确定性能力
Policy       条件、权限和适用边界
Action       改变业务世界的动作契约
Outcome      动作是否完成的结果定义
Journey      跨时间推进的业务目标
Evidence     事实和结论的来源
```

以企业客户旅程为例，本体可能包含：

```
Company      客户组织
Person       联系人和决策人
Project      项目或业务机会
Interaction  会话、邮件、电话、触达和会议
Task         下一步行动
Risk         风险、阻塞和缺口
Commitment   客户或内部团队的承诺
Outcome      签约、回款、续约、交付等结果
```

企业本体必然会不断增长和调整。新的产品会出现，组织会变化，销售方法会演进，原来的一对关系可能需要拆成多种更精确的关系。因此本体需要两个层次：

```
Authoring Ontology
= 持续新增、修订、合并和废弃的语义空间

Released Ontology Snapshot
= 经过验证、带版本和摘要的不可变运行快照
```

设计端可以持续修改本体，生产 Runtime 只能加载已经发布的 Snapshot。这样，运行时事实、推理结果和审计轨迹才能绑定到明确的本体版本，而不是漂移中的“最新状态”。

本体也不是数据库的替代品。数据库保存事实，企业本体解释事实的类型、关系和含义；Context Engine 在一次推理中从这些持久化事实构造当前任务需要的内存工作集。

### 动态本体：运行时组合，而不是实时改写本体

这里所说的“动态本体”，不是每次请求都去修改企业的权威本体。企业本体仍然需要经过治理、验证和发布；动态发生在运行时：系统根据当前 Intent，从企业本体中选择一个子图，再组合相关 Knowledge、Function、Policy 和 LLM，形成当前任务的语义工作集。

```text
Enterprise Ontology Pool（受治理、持续增长）
                ↓ Intent
Ontology Slice + Knowledge View + Function Set + Policy
                ↓
       LLM 理解、候选生成和路径选择
                ↓
        当前任务的 Reasoning Engine
```

可以用一个更准确的工程表达来描述：

```text
Working Context
  = Compose(Intent,
            Ontology Slice,
            Knowledge View,
            Function Set,
            Policy,
            LLM)
```

严格来说，LLM 不是本体的一部分，而是参与语义解释和候选生成的概率组件；“动态本体”指的是本体子图与知识、函数和模型能力的动态组合。最终的类型约束、证据门禁、权限判断和动作资格，仍由版本化的 Ontology、Logic 和 Policy 决定。

企业 Agent 也不必只有一个巨大的推理引擎。更自然的形态是由多个专用推理引擎组合而成：

```text
Enterprise Agent Framework
  ├─ Customer Identity Engine
  ├─ Opportunity / Journey Engine
  ├─ Interaction and Memory Engine
  ├─ Risk and Evidence Engine
  ├─ Policy / Eligibility Engine
  └─ Action / Outcome Engine
```

每个推理引擎都可以是一个独立的 Runtime Package，拥有自己的 Ontology 子图、Knowledge、Function、Policy、Journey、Intent 和测试集。企业 Agent Framework 通过 Intent Router 选择一个或多个引擎，并用类型化事实、证据引用和 Trace 连接它们，而不是靠模型生成的一段自由文本完成跨引擎传递。

## 二、CognitiveFactory：长在 Harness 中的语义生产线

本体设计、数据集整理、规则生成和边界验证，需要大量探索性工作。Codex 一类 Harness 很适合作为作者端环境：它可以阅读业务材料、理解数据库结构、提出本体候选、生成 Logic、构造测试案例，并根据失败结果继续修订。

但 Harness 不应成为业务正确性的来源。它负责设计和生成候选，CognitiveFactory 负责把候选编译成可验证的推理包。

```
Authoring Harness（如 Codex）
  ├─ 读取企业材料和数据结构
  ├─ 设计本体与 Source Mapping
  ├─ 快速生成 Logic / Policy / Journey
  ├─ 生成测试数据集和边界案例
  └─ 分析失败原因
                ↓
CognitiveFactory
  ├─ 本体契约验证
  ├─ 数据集和来源验证
  ├─ Logic / Policy / Action / Outcome / Journey 组合验证
  ├─ Context / Reasoning / Replay / Regression 测试
  ├─ Trace / Proof / Release Gate
  └─ 生成可移植 Runtime Package
```

CognitiveFactory 管理的不是单个 Prompt，而是一组可以组合和验证的企业语义资产：

| 资产 | 作用 |
|---|---|
| Ontology | 统一对象、关系、事件和状态 |
| Knowledge | RAG、GraphRAG、全文检索或 ESS 等知识来源 |
| Logic | 声明式规则和确定性判断 |
| Function | 查询、计算、校验、聚合等可复用能力 |
| Policy | 数据暴露、证据门槛、权限和动作约束 |
| Action | 可执行动作的参数、前置条件和权限契约 |
| Outcome | 如何确认动作产生了业务结果 |
| Journey | 跨阶段、跨时间的业务目标 |
| Intent | Runtime 支持哪些业务意图，以及意图需要哪些上下文 |
| Dataset | 契约、回放、回归、边界和 Gold 数据集 |

这里的“快速生成”并不意味着把业务逻辑写死在模型生成的 Python 代码里。Logic 应优先使用声明式规则和受治理的配置；只有查询、计算、文件解析和系统适配等确定性能力，才由注册过的 Function 实现。

## 三、Runtime Package：把企业语义变成可装载的推理制品

CognitiveFactory 的核心交付物是一份可移植的 CognitiveRuntimePackage。它包含某一次发布真正需要的语义子图、知识索引、函数运行时、意图包和验证结果，而不是把整个企业数据库复制进去。

```
CognitiveRuntimePackage
├─ manifest
├─ ontology-slice
├─ knowledge
│  ├─ RAG
│  ├─ GraphRAG
│  └─ full-text / ESS index config
├─ logic
├─ policies
├─ functions-runtime
├─ actions
├─ outcomes
├─ journeys
├─ intent-package
├─ schemas
└─ verification-summary
```

一份制品至少需要记录：

```yaml
package:
  id: retail.customer-journey
  version: 1.2.0
  status: released
  ontology_revision: enterprise-ontology@42
  knowledge_revision: retail-knowledge@18
  policy_revision: retail-policy@7
  supported_intents:
    - understand_customer_state
    - advance_sales_opportunity
    - identify_delivery_risk
  artifact_digest: sha256:...
  verification:
    dataset: retail.customer-journey.regression@2026.08.28
    eligible: true
```

Runtime Package 不应包含在线凭据、会话状态或完整 Gold 答案。在线事实通过受信任的 Source/Storage Adapter 注入，完整评测数据由 CognitiveFactory 继续管理。这样既可以保护测试集，又能让同一份制品在不同环境中被重放和比较。

为了让同一份制品运行在不同 Harness 上，Runtime 需要稳定的逻辑协议，而不是依赖某个 Harness 的内部对象：

```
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

企业平台与 Runtime 的主要接缝不是任意 Prompt，而是结构化 Intent。Intent 表达当前业务目标、对象范围、数据范围、允许的动作和证据要求。

```json
{
  "intent": "advance_sales_opportunity",
  "subject": {
    "type": "Project",
    "id": "project-001"
  },
  "goal": "判断是否可以进入方案确认阶段",
  "data_scope": ["customer", "project", "interaction"],
  "permitted_actions": ["create_task", "draft_message"],
  "required_evidence": ["customer_requirement", "decision_maker"],
  "context_budget": 8000,
  "runtime_version": "retail.customer-journey@1.2.0"
}
```

Runtime 根据 Intent 管理一次推理的语义工作集：

```
Intent
  ↓
定位主体和当前 Journey
  ↓
选择 Ontology 子图
  ↓
激活相关 Context Blocks
  ↓
启用需要的 Knowledge Retriever 和 Function
  ↓
Policy 按权限、阶段和证据再次裁剪
  ↓
生成当前任务的有限推理上下文
```

这是一种语义层面的扩张和收缩。

当意图是“了解客户状态”时，Runtime 可能只需要客户、项目和最近互动；当意图变成“判断交付风险”时，它可以扩展到任务、承诺、历史阻塞和回款状态；当意图只是“创建下一步跟进任务”时，又可以收缩到最小必要上下文。

语义扩缩容不等于基础设施扩缩容。前者由 Intent、Condition、Policy 和 Context Budget 控制；后者由企业平台决定副本数、队列和计算资源。两者可以协同，但不能混为一谈。

Intent 也不能直接注入代码或绕过权限。它只能激活 Runtime Package 已经发布并声明的能力。未授权的数据域、未通过证据门禁的结论和未注册的 Function，不能因为模型或调用方提出要求就被执行。

## 五、确定性知识推理：概率候选，确定性裁决

“有了确定性知识，推理就确定了”需要精确理解。企业 AI 中仍然存在概率部件：意图识别、文本抽取、RAG 召回、GraphRAG 排序和模型生成都可能产生不同候选。

确定性的来源在于后续的语义裁决层：

```
LLM / RAG / GraphRAG
  → 产生候选事实、候选关系和候选动作

Ontology / Logic / Policy / Evidence Gate
  → 验证类型、关系、条件、证据和权限

Context Engine
  → 输出结论、Proof、Trace 和 Action Proposal
```

在以下输入固定时，Runtime 可以提供确定性重放：

```
Runtime Package 版本固定
事实快照固定
Function 版本固定
Policy 版本固定
输入 Intent 固定
```

此时，资格判断、证据闭包、状态迁移和动作边界应当得到相同结果。系统不必承诺向量召回顺序或 LLM 表达逐字一致，但必须能够回答：

- 这个结论使用了哪些事实；
- 事实来自哪个 Source 和版本；
- 哪条规则和 Policy 使结论成立；
- 缺少什么证据会阻止结论；
- 哪些动作被允许、拒绝或转人工。

这也是 Context Engine 和普通 RAG 系统的区别：RAG 负责找到可能相关的内容，Context Engine 负责把内容放进业务语义、权限和证据约束中，再形成可审计的判断。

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

## 六、Agent Runtime 可以替换，但企业语义不能跟着替换

Agent Runtime 的职责是维持 Session、调用模型、执行工具、处理审批和接收外部回执。它可以是 Codex，也可以是企业自有 Agent、客服系统、销售工作台或其他 Harness。

```
任意 Agent Runtime
        ↓ 标准协议
ContextEngine Runtime
        ↓
Ontology / Knowledge / Logic / Policy / Journey
```

只要 Runtime Package 和协议稳定，Agent Runtime 就可以替换，而不必重写企业本体和业务 Logic。Agent Runtime 是可替换的执行外壳，Context Engine 才是企业确定性知识和业务判断的核心。

## 七、高速换轮胎：Runtime 发布和企业运行治理

企业平台当然可以在 Runtime 之上继续提供更强的管理能力：

- 版本注册和兼容性检查；
- 签名、摘要和发布审批；
- 在线升级和安全点切换；
- Shadow、Canary 和 AB 对比；
- 运行轨迹、指标和异常回放；
- 一键回滚；
- Outcome 回流和新数据集沉淀。

“高速换轮胎”不应该意味着在同一个推理过程中无条件替换本体、Policy 或 Function。一次正在运行的 Session 应固定在一个 Runtime 版本上：

```
Session A → retail.customer-journey@1.1
                         ↓
平台发布 @1.2
                         ↓
新 Session 使用 @1.2
或 Journey 到达 Safe Point 后迁移
                         ↓
迁移失败则继续 @1.1 或回滚
```

AB 对比也不能只看回复是否更自然。企业应该比较上下文覆盖率、证据闭包、条件资格、动作合规率、人工接管率和最终 Outcome。对于资金、权限、合规和不可逆动作，应优先使用 Shadow 或 Canary，避免未经验证的版本直接改变业务世界。

## 八、从零售客户旅程开始验证 Context Engine

EventRouting 可以证明本体、职责关系、证据门禁和确定性裁决适合政务场景；企业客户旅程则更接近 Sierra 所展示的 Context Engine 思路。两者不是两套引擎，而是同一通用内核下的不同 Reasoning Package。

零售客户旅程可以从以下链路开始：

```
Company / Person
       ↓
Project / Opportunity
       ↓
Conversation / Message / Touch
       ↓
Task / Commitment / Risk
       ↓
Proposal / Contract / Invoice / Receipt
       ↓
Outcome
```

第一个可验证的 Intent 不需要覆盖所有销售流程，只需要回答几个确定的问题：

```
understand_customer_state
advance_sales_opportunity
identify_delivery_risk
```

模型可以从会话和项目记录中提出“客户已确认需求”“某人可能是决策人”“项目存在交付风险”等候选；Context Engine 再根据本体关系、阶段条件、证据要求和 Policy 判断：哪些候选可以进入当前上下文，哪些只能作为待核实信号，哪些不能支持下一步动作。

这就是从“CRM 字段查询”到“客户旅程推理”的转变：数据库提供事实，本体连接事实，Intent 指定当前目标，Runtime 生成有限上下文，Proof 说明判断依据，Outcome 再反馈真实结果。

## 九、建设顺序：先造自己的 Context Engine

这套架构不要求一开始就接入完整 Agent 平台。最稳妥的建设顺序是：

1. 固定 ContextRequest、ContextResponse 和 IntentEnvelope；
2. 实现 Object、Property、Link、Event、Evidence 的本体和事实模型；
3. 实现 Context Block、Condition、Policy 和渐进披露；
4. 实现 Logic、Function、Evidence Gate、Proof 和 Trace；
5. 用合成客户旅程数据集跑通 Replay、Regression 和 Boundary 测试；
6. 由 CognitiveFactory 生成第一份可加载 Runtime Package；
7. 再通过一个标准 Adapter 接入任意 Agent Runtime；
8. 最后接入零售大师真实数据和企业平台的版本治理。

Agent Runtime 可以替换，所以不应成为第一阶段的阻塞项。第一阶段真正需要稳定的是企业本体、Runtime Package、Intent 协议和确定性裁决边界。

## 结语：企业 AI 的核心资产是可持续生产的语义

企业本体不是一次建模项目，而是持续增长的语义资产。CognitiveFactory 不是一个 Prompt 生成器，而是把本体、知识、Logic、Policy、Action、Outcome、Journey 和数据集组合成可验证 Runtime 的生产线。

企业平台通过 Intent 控制 Runtime 在当前目标下加载哪些对象、关系、知识和能力；不同 Agent Runtime 只负责把这份推理能力带入具体执行环境。模型可以帮助企业理解变化，RAG 可以发现候选，Harness 可以持续执行，但最终的业务边界、证据要求和判断一致性，必须由版本化的 Context Engine 守住。

最终的系统形态不是：

```
Prompt + Model + Tools
```

而是：

```
企业本体
  → CognitiveFactory
  → Runtime Package
  → Intent 驱动的 Context Engine
  → 任意 Agent Runtime
  → Outcome / Trace
  → 下一轮本体和知识生产
```

这是一条企业自己的确定性知识推理生产线。
