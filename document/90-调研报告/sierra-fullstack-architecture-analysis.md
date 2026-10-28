# Sierra AI 全栈架构深度分析

> **文档版本**：v1.0
> **日期**：2026-08-24
> **范围**：从 Horizon 业务战略到 Agency/Runner 底层运行时的完整三层架构
> **证据等级**：A=官方一手 / B=权威媒体 / C=技术社区 / D=架构推断

---

## 0. 执行摘要

Sierra 的技术栈可以清晰地分为三个平面：

| 平面 | 核心问题 | 代表组件 | 创新本质 |
|---|---|---|---|
| **业务平面** | Agent 跑什么、为什么跑、跑出什么值多少 | Horizon、Context Engine、8种 Context Type | 从"工单"到"Journey"的业务范式转移 |
| **编排平面** | 怎么把业务目标翻译成 Agent 可执行的步骤 | Agent OS、Skill/Workflow/Rule、Supervisor、MCP Gateway、LLM Proxy | 从"ReAct 循环"到"确定性契约+受控推理"的工程化 |
| **执行平面** | Agent 怎么安全、持久、可恢复地跑起来 | Agency、Runner、Hibernation、FSM、加固容器 | 从"无状态函数"到"可休眠 Durable Actor"的运行时创新 |

三个平面的关系：**执行平面让 Agent 能跑，编排平面让 Agent 跑对，业务平面让 Agent 跑出价值。** 越往下越"无聊"（基础设施），越往上越"有趣"（业务创新）。Sierra 的真正底牌不是任何单一组件，而是三层之间的**接口设计**和**原则一致性**——"最小权限+纵深防御"从 Runner 的容器安全一直贯穿到业务层的 Guardrails。

---

## 1. 三层架构全景

### 1.1 架构总览图

```mermaid
flowchart TB
    subgraph BIZ["业务平面 Business Plane"]
        direction TB
        HZ["Horizon Platform<br/>长周期 Agent 编排"]
        CE["Context Engine<br/>上下文引擎"]
        CT["8种 Context Type<br/>Journey/Tool/Rule/Workflow<br/>Knowledge/Memory/Glossary/Response"]
        ADP["Agent Data Platform<br/>客户数据平台"]
        HZ --> CE
        CE --> CT
        CE --> ADP
    end

    subgraph ORCH["编排平面 Orchestration Plane"]
        direction TB
        AOS["Agent OS<br/>Agent 操作系统"]
        SKL["Skill / Workflow<br/>技能与工作流"]
        RULE["Rule / Policy<br/>规则与政策"]
        SUP["Supervisor / Validator<br/>监管与校验"]
        MCP["MCP Gateway<br/>模型上下文协议网关"]
        LLP["LLM Proxy<br/>推理代理（密钥/计费/路由）"]
        AOS --> SKL
        AOS --> RULE
        AOS --> SUP
        AOS --> MCP
        AOS --> LLP
    end

    subgraph EXEC["执行平面 Execution Plane"]
        direction TB
        AGY["Agency Control Plane<br/>无状态控制平面"]
        RUN["Runner Fleet<br/>有状态 Runner 集群"]
        HIB["Hibernation Engine<br/>休眠引擎"]
        FSM["FSM + Checkpoint<br/>状态机与检查点"]
        SEC["Hardened Container<br/>加固容器"]
        MQ["Redis Streams<br/>消息队列"]
        AGY --> RUN
        RUN --> HIB
        RUN --> FSM
        RUN --> SEC
        AGY --> MQ
        MQ --> RUN
    end

    BIZ -->|"任务指令 + 上下文"| ORCH
    ORCH -->|"CreateRunnerInstance + 消息"| EXEC
    EXEC -->|"执行结果 + 状态变更"| ORCH
    ORCH -->|"业务结果 + 记忆沉淀"| BIZ
```

### 1.2 三层职责边界

| 维度 | 业务平面 | 编排平面 | 执行平面 |
|---|---|---|---|
| **核心问题** | 跑什么、为什么跑 | 怎么跑对 | 怎么跑起来 |
| **代表用户** | 业务负责人 / CEO | Agent 工程师 / 产品经理 | 基础设施工程师 |
| **变更频率** | 高（业务策略频繁调整） | 中（Skill/Rule 定期更新） | 低（基础设施稳定） |
| **创新类型** | 业务模式创新 | 工程化创新 | 基础设施创新 |
| **计费关联** | 按结果（outcome） | 按使用（usage） | 按资源（compute/storage） |
| **Sierra 官方定位** | "pay for results, not tokens" | "deterministic contract + controlled reasoning" | "boring software" |

---

## 2. 业务平面：Horizon + Context Engine

### 2.1 Horizon 平台架构

Horizon 是 Sierra 2026.7.16 发布的长周期 Agent 平台，Bret Taylor 称其为"自 2024 年上线以来最重要的产品扩展"。[A]

#### 2.1.1 四大功能模块

```mermaid
flowchart LR
    subgraph ORC["Orchestrate 编排层"]
        SIG["Signals 信号<br/>自动识别关键时刻"]
        PB["Playbooks 剧本<br/>目标驱动的长周期工作流"]
        SUP2["Built-in Suppression<br/>内置抑制（避免重复打扰）"]
    end

    subgraph ENG["Engage 交互层"]
        OM["Omnichannel 全渠道<br/>电话/短信/邮件/聊天/WhatsApp"]
        TW["Two-way Conversations<br/>双向对话（非广播）"]
        CAD["Consent-aware Delivery<br/>同意感知交付"]
    end

    subgraph PER["Personalize 个性化层"]
        CC["Customer Context<br/>完整客户历史"]
        PM["Persistent Memory<br/>持久记忆"]
        NBA["Next-Best-Action Decisioning<br/>最佳下一步行动决策"]
    end

    subgraph CTR["Control 控制层"]
        MSG["Messaging 消息<br/>品牌语气跨接触一致"]
        GG["Goals & Guardrails<br/>目标与护栏"]
        AUD["Auditing & Analysis<br/>审计与分析"]
    end

    ORC --> ENG --> PER --> CTR
```

**证据来源**：[A] https://sierra.ai/product/horizon

#### 2.1.2 Horizon 的核心机制：从会话级到目标级

| 维度 | 传统客服 Agent（会话级） | Horizon Agent（目标级） |
|---|---|---|
| 触发方式 | 客户主动发起对话 | Signals 自动触发（行为/事件/里程碑） |
| 生命周期 | 单次会话，结束即终止 | 跨天/周/月，直到目标达成 |
| 主动性 | 被动响应 | 主动编排入站/出站互动 |
| 成功标准 | 对话满意度 | 业务结果（预约成功/贷款发放/客户留存） |
| 计费方式 | 按席位/按 token | 按结果（outcome-based） |

**关键机制：Long-horizon Planning**

Sierra 官方明确说现有 AI 平台缺两个东西：[A]
> "What existing AI platforms are missing is **the context engine to stitch together every interaction**, and **long-horizon planning to enable the agent to reason between engagements about what actions to take to maximize the odds of the appointment getting scheduled**."

Long-horizon planning 的含义：Agent 在两次客户接触之间（如等待支付方回复的 24 小时内），不是简单等待，而是**持续推理**——评估当前状态、预测可能结果、决定下一步最优行动（继续等待/主动跟进/切换备选方案）。[D]

#### 2.1.3 完整案例：医疗预授权时间线

Horizon 产品页给出了从 Day 1 到 +45min 的完整医疗预授权案例：[A]

```mermaid
sequenceDiagram
    participant EHR as EHR 系统
    participant AG as Horizon Agent
    participant PAYER as 支付方门户
    participant PROV as 提供者(医生)
    participant PAT as 患者
    participant SCH as 预约系统

    Note over EHR,SCH: Day 1
    EHR->>AG: 信号：后续程序需要预授权
    AG->>AG: 启动预授权 Journey
    AG->>PAYER: API 检查状态和证据需求
    AG->>PAYER: 电话请求额外临床证据
    AG->>AG: 数据平台记录证据需求

    Note over EHR,SCH: +5min
    AG->>PROV: 信号路由证据请求
    AG->>EHR: 工作流打开关联证据请求
    AG->>PROV: 电话联系，提供者提供证据

    Note over EHR,SCH: Day 2
    EHR->>AG: 信号：额外证据已提交
    AG->>PAYER: API 获取更新决定
    AG->>EHR: 工作流更新程序记录
    AG->>PAYER: 电话确认批准

    Note over EHR,SCH: +45min
    EHR->>AG: 信号：预授权已批准
    AG->>AG: 应用患者偏好（短信+周四）
    AG->>SCH: 预约工作流预订周四时段
    AG->>PAT: 短信确认
    PAT-->>AG: 短信确认周四预约
    AG->>AG: 结果：日历预约已预订
```

这个案例展示了 Horizon 的核心运行模式：**信号驱动 → 记忆关联 → 多系统编排 → 跨渠道互动 → 结果交付**，整个过程跨天数、跨系统（EHR/支付方门户/数据平台/预约系统）、跨渠道（API/电话/短信）。[A]

### 2.2 Context Engine 架构

Context Engine 是 Sierra 2026.8.4 发布的产品，定位是"turns what a business knows into decisions an agent can act on"。[A]

#### 2.2.1 核心能力

| 能力 | 描述 | 证据 |
|---|---|---|
| **Continuity 连续性** | 把每次交互绑定到同一个人，跨渠道接续对话 | [A] Context Engine 产品页 |
| **Data Sovereignty 数据主权** | 客户拥有记忆层，可权限控制、可导出到自有仓库 | [A] |
| **Customer Data 客户数据** | 集成 SoR（系统记录）获取完整客户历史 | [A] |
| **Signals 信号** | 基于实时行为和洞察主动接触客户 | [A] |
| **First/Third-party Signals** | 响应客户活动（行为/交易/账户变更） | [A] |
| **Continuous Reasoning 持续推理** | 对话之间保持"清醒"，新信息到达时重新评估 | [A] |
| **Contextual Relevance 上下文相关性** | 把每个信号放在完整客户上下文中权衡，只对重要的采取行动 | [A] |
| **Next Best Action 最佳下一步** | 用 AI 自动优化结果，替代静态规则 | [A] |
| **Guardrails 护栏** | 定义不可协商项（如保护 NPS 或利润率），Agent 在护栏内自主追求结果 | [A] |
| **Compounding Outcomes 复利结果** | 每次交互学习，决策复利成竞争优势 | [A] |

#### 2.2.2 复利学习循环

Context Engine 博客描述了核心学习循环：[A]

```mermaid
flowchart LR
    SIG["Signals<br/>客户行为/事件"] --> CTX["Context Assembly<br/>上下文组装"]
    CTX --> DEC["AI Decision<br/>AI 决策"]
    DEC --> ACT["Action<br/>行动执行"]
    ACT --> OUT["Outcome<br/>业务结果"]
    OUT -->|"结果反馈"| LEARN["Learning<br/>相关性学习"]
    LEARN -->|"更新上下文权重"| CTX

    style LEARN fill:#e8f4fd,stroke:#2196F3
    style OUT fill:#fff3e0,stroke:#FF9800
```

**两个学习机制**：[A]
1. **Exploitation（利用）**：大多数决策基于"类似客户在类似场景下最有效的方法"
2. **Exploration（探索）**：少数决策故意探索有前途的替代方案

**发现新上下文规则的例子**：[A]
> "Customers with large unspent loyalty balances keep declining discounts and churning anyway. Intuition would suggest a growing balance signals loyalty, but the evidence shows it's a sign of disengagement. So the agent learns a new rule: lead with re-engagement instead of price."

#### 2.2.3 Context Snowball：27 类上下文数据

Context Engine 产品页的 "context snowball" 图列出了构成客户上下文的 27 类数据：[A]

**左侧（13 类，偏业务系统结构化数据）**：
Customer profile、Claims history、Policy & coverage、Appointments、Refill requests、Reservations、Stay preferences、Loyalty status、Watch time、Cancellation reasons、Billing changes

**右侧（14 类，偏交互和行为半结构化数据）**：
Past conversations、Product usage、Unresolved issues、Channel preferences、Past offers、Subscription tier、Cart abandons、Returns、Purchase history、Network experience、Upgrade recommendations、Device telemetry

**行业分布反推**：这 27 类数据覆盖了保险/医疗（Claims/Policy/Refill）、旅游/酒店（Reservations/Stay preferences）、媒体（Watch time）、电信（Network experience）、电商（Cart abandons/Returns）、硬件/IoT（Device telemetry）、金融（Billing changes）——这正是 Sierra 客户行业全景的数据侧投影。[A]

### 2.3 8 种 Context Type：业务知识的结构化载体

Context Engine 产品页明确列出了 8 种上下文类型，这是业务逻辑的结构化载体：[A]

| # | 类型 | 定义 | 例子 |
|---|---|---|---|
| 1 | **Journey 流程** | Agent 知道如何追求的目标，有 trigger 和 outcome | 争议费用、提交索赔、预订航班 |
| 2 | **Tool 工具** | Agent 与外部系统交互的方式 | 获取行程、查询保障范围、处理退款 |
| 3 | **Rule / Policy 规则/政策** | 以自然语言表达的防护规则与业务逻辑 | "高级持卡人免除境外交易手续费" |
| 4 | **Workflow 工作流程** | 需要特定顺序的场景的分步指导 | 合规摄入、多步验证 |
| 5 | **Knowledge 知识库** | Agent 可按需访问的帮助中心文章、产品文档、FAQ、内部政策 | — |
| 6 | **Memory 记忆** | 客户的历史记录：过往对话、偏好、之前的问题 | — |
| 7 | **Glossary 术语表** | 企业使用的术语：产品名称、计划层级、内部行话 | — |
| 8 | **Response phrasing 回复措辞** | 品牌语气与语调 | — |

#### 2.3.1 8 种类型的四功能分组

```mermaid
flowchart TB
    subgraph DEC["决策驱动组（决定做什么）"]
        J["Journey<br/>目标"]
        W["Workflow<br/>步骤"]
        R["Rule / Policy<br/>约束"]
    end

    subgraph EXE["执行能力组（决定怎么做）"]
        T["Tool<br/>外部系统交互"]
    end

    subgraph KNO["知识支撑组（决定知道什么）"]
        K["Knowledge<br/>通用知识"]
        M["Memory<br/>客户记忆"]
        G["Glossary<br/>术语定义"]
    end

    subgraph EXP["表达层组（决定怎么说）"]
        P["Response phrasing<br/>品牌语气"]
    end

    DEC --> EXE --> KNO --> EXP
```

#### 2.3.2 Journey 与 Workflow 的本质区别

| 维度 | Journey | Workflow |
|---|---|---|
| 定义 | 一个目标，有 trigger 和 outcome | 分步指导，需要特定顺序 |
| 灵活性 | 目标导向，路径可动态调整 | 步骤固定，顺序必须遵守 |
| 适用场景 | 争议费用、提交索赔、预订航班 | 合规摄入、多步验证 |
| 与 LLM 关系 | LLM 可动态规划达到目标的路径 | LLM 必须严格遵循预定义步骤 |

这个区分对应了长周期 Agent 中的两种典型场景：大部分业务场景是 Journey（目标明确，路径需根据客户反馈动态调整），受监管场景是 Workflow（步骤必须严格遵守，不能让 LLM 自由发挥）。[A][D]

#### 2.3.3 不同类型的注入时机

| 类型 | 注入时机 | 生命周期 |
|---|---|---|
| Glossary | Agent 启动时（静态注入） | 全程不变 |
| Response phrasing | Agent 启动时（静态注入） | 全程不变 |
| Knowledge | 按需检索（索引已加载） | 低频更新 |
| Journey | Journey 触发时（动态注入） | Journey 周期内 |
| Workflow | 受监管场景触发时 | 流程周期内 |
| Rule / Policy | Journey 触发时（动态注入） | Journey 周期内 |
| Memory | 每轮推理时（按需检索） | 持续更新 |
| Tool | 执行动作时调用 | 无状态 |

---

## 3. 编排平面：Agent OS + 网关体系

### 3.1 Agent OS 架构

Agent OS 是 Sierra 的核心编排平台，2024.2 首次发布，2025.11 升级到 2.0（新增 Memory + ADP）。[B]

#### 3.1.1 核心组件

```mermaid
flowchart TB
    subgraph INGEST["接入层"]
        CH["Channels<br/>全渠道接入<br/>电话/短信/邮件/聊天/WhatsApp/ChatGPT"]
    end

    subgraph CORE["核心编排层"]
        SKL2["Skill Engine<br/>技能引擎<br/>triage/respond/confirm/..."]
        WF2["Workflow Engine<br/>工作流引擎"]
        RE2["Rule Engine<br/>规则引擎（布尔资格门）"]
        SUP3["Supervisor Agent<br/>监管 Agent（二次校验）"]
        VAL["Validator Agent<br/>校验 Agent（输出与记忆交叉校验）"]
    end

    subgraph MEM["记忆与上下文层"]
        STM["Short-term Memory<br/>短期记忆（prompt/RAM）"]
        EPI["Episodic Memory<br/>情景记忆（向量数据库）"]
        SEM["Semantic Memory<br/>语义记忆（Reflection 提炼）"]
        PAG["Paging Engine<br/>分页调度（决策驱动上下文投影）"]
    end

    subgraph GATE["网关层"]
        MCP2["MCP Gateway<br/>模型上下文协议网关"]
        LLP2["LLM Proxy<br/>推理代理"]
    end

    subgraph OBS["观测与优化层"]
        SIM["Simulations / Voice Sims<br/>模拟测试"]
        LLMJ["LLM-as-Judge<br/>监控"]
        OPT["Outcome Optimization<br/>结果优化"]
    end

    INGEST --> CORE
    CORE --> MEM
    CORE --> GATE
    CORE --> OBS
```

**证据来源**：[B] https://www.agentpatternscatalog.org/compositions/sierra/ ；[C] https://www.befreed.ai/zh/podcast/sierra-and-the-rise-of-agentic-ai

#### 3.1.2 模型星座路由

Sierra 使用 15+ 模型的星座路由，不是单一模型。[B] 2025.7 博客描述了自适应路由客户端：[A]

> "we turned this bug into a feature—developing an adaptive routing client that dynamically selects providers to maximize uptime, minimize latency, and improve the overall experience."

路由决策在 LLM Proxy 层完成，Agent 代码不关心用哪个模型。

### 3.2 双重门禁：规则引擎 + Supervisor

这是 Sierra 编排平面的核心安全架构，对应我们之前分析的"确定性契约+受控推理"。[C]

```mermaid
flowchart LR
    USER["用户输入"] --> NLU["LLM 意图识别<br/>（软性语义层）"]
    NLU --> SLOT["Slot Filling<br/>语义槽填充"]
    SLOT --> RULE["确定性规则引擎<br/>（布尔资格门）"]
    RULE -->|"通过"| SUP4["Supervisor 监管<br/>（软性约束校验）"]
    RULE -->|"拒绝"| REJ["拒绝执行<br/>返回安抚话术"]
    SUP4 -->|"通过"| EXEC2["Tool 执行<br/>（确定性动作）"]
    SUP4 -->|"驳回"| FIX["修改/拦截输出"]
    EXEC2 --> RESULT["结果"]

    style RULE fill:#ffebee,stroke:#f44336
    style SUP4 fill:#fff3e0,stroke:#FF9800
```

#### 3.2.1 第一层：确定性规则引擎（底线防御）

| 特性 | 描述 |
|---|---|
| 输入绑定 | 模型抽取业务对象（Order_ID）和动作（Refund） |
| 状态查询 | 向 SoR（Shopify 等）发起查询，获取对象当前状态 |
| 硬编码阻断 | 触发硬性业务红线（if days > 30, return false） |
| 模型话语权 | 无——模型只能接收"失败"回执，转化为安抚语言 |

**本质**：纯代码编写的布尔资格门，贴近传统微服务架构。[C]

#### 3.2.2 第二层：Supervisor 监管机制（软性约束）

| 特性 | 描述 |
|---|---|
| 架构 | 独立的小参数但高度对齐的 LLM，或主模型内部的隔离验证链路（Shadow Prompting） |
| 拦截时机 | 规则引擎通过后、动作真正下发前 |
| 校验内容 | 主模型生成的"行动意图"和"回复话术" |
| 裁决依据 | 与品牌指南（Brand Policy）交叉比对 |
| 典型拦截 | 主模型为讨好客户承诺"下次免单"→ Supervisor 识别越权承诺→驳回 |

**本质**：处理无法用 if-else 写死的"品牌调性"或"复杂合规边界"。[C]

### 3.3 MCP Gateway

MCP Gateway 是 Sierra 内部的模型上下文协议网关，有专门的工程博客 "Building Sierra's MCP Gateway: An engineering iceberg"。[A]

**核心职责**：
- 统一 Agent 访问公司内部系统的接口
- 权限控制和审计
- 把内部系统的 API 封装成 Agent 可调用的 Tool
- 在 Pinecone（员工 Agent）场景下，Agent 通过 MCP Gateway 访问代码仓库、工单系统、内部文档等

**设计原则**：和 Agency 一样的"可组合原语"哲学——构建通用网关，不为特定应用特化。[A]

### 3.4 LLM Proxy

LLM Proxy 是编排平面和执行平面的共享组件，运行在 Runner 沙箱之外。[A]

```mermaid
flowchart LR
    RUNNER["Runner（沙箱内）<br/>Agent 代码发起推理请求<br/>（无 API key）"] -->|"请求"| PROXY["LLM Proxy（沙箱外）"]
    PROXY -->|"注入真实 API key"| ROUTE["路由层<br/>自适应选择提供商"]
    ROUTE --> OPENAI["OpenAI"]
    ROUTE --> ANTHROPIC["Anthropic"]
    ROUTE --> OTHER["其他提供商"]
    PROXY -->|"token 计量"| BILL["计费/成本控制"]
    PROXY -->|"安全监控"| AUDIT["审计/异常检测"]

    style PROXY fill:#e8f5e9,stroke:#4CAF50
```

**三个关键设计**：[A]
1. **API key 永远不进入 Runner**——由 Proxy 实时注入（just-in-time injection），即使 Runner 被越狱也无法窃取密钥
2. **Token 计费不依赖 Agent 配合**——Proxy 独立计量，即使 Agent 被篡改、谎报用量，计费仍然准确
3. **多提供商路由在 Proxy 层**——自适应选择提供商以最大化正常运行时间、最小化延迟

---

## 4. 执行平面：Agency + Runner

### 4.1 Agency 整体架构

Agency 是 Sierra 2026.7.29 公开的 Agent 沙箱编排层，作者 Rohith Ravi。它是 Pinecone（员工 Agent）和 Ghostwriter（客户 Agent 构建器）的底层运行时基础设施。[A]

#### 4.1.1 两层架构

```mermaid
flowchart TB
    subgraph CP["Agency Control Plane（无状态控制平面）"]
        direction TB
        EXT["External API<br/>CreateRunnerInstance<br/>DeleteRunnerInstance"]
        INT["Internal API"]
        CRD["CRD Controller<br/>K8s 原生控制器"]
        HIBLOOP["Runner Hibernation Loop<br/>休眠管理循环"]
        PREWARM["Runner Pre-warm Loop<br/>预热池管理循环"]
        IAM["IAM / STS 认证"]
        DDB["DynamoDB<br/>Runner 状态跟踪"]
    end

    subgraph RF["Runner Fleet（有状态 Runner 集群）"]
        direction LR
        R1["Runner 1<br/>Pod + PV"]
        R2["Runner 2<br/>Pod + PV"]
        R3["Runner N<br/>Pod + PV"]
    end

    subgraph INFRA["基础设施"]
        EKS["EKS / Kubernetes"]
        SECMGR["Secret Manager"]
        S3SVC["S3 存储"]
    end

    subgraph MQ["消息层"]
        REDIS["Elasticache Redis Streams<br/>Input Queue / Output Queue"]
    end

    subgraph LLM["推理层"]
        LLP3["LLM Proxy（沙箱外）"]
        INF["Inference Providers"]
    end

    CP -->|"调度 Pod"| EKS
    CP -->|"状态读写"| DDB
    CP -->|"密钥管理"| SECMGR
    CP -->|"创建/管理"| RF
    RF <-->|"消息"| MQ
    RF -->|"推理请求"| LLP3
    LLP3 --> INF
```

**证据来源**：[A] https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents （含官方架构图）

#### 4.1.2 控制平面职责

| 职责 | 实现 |
|---|---|
| API 暴露 | `CreateRunnerInstance` / `DeleteRunnerInstance` |
| 认证 | IAM / STS |
| 模板和权限管理 | Runner templates + 每种类型专用 IAM 角色 |
| 状态跟踪 | DynamoDB |
| Pod 调度 | 翻译 runner definition 为 K8s pod，通过 EKS 调度到隔离 Nodepools |
| 休眠管理 | Runner Hibernation Loop（动态休眠空闲 Runner） |
| 预热管理 | Runner Pre-warm Loop（提前创建就绪 Runner 减少启动延迟） |

### 4.2 Runner 深度架构

#### 4.2.1 Runner 的本质定位

| 描述层次 | 定位 |
|---|---|
| **计算模型** | 可休眠恢复的 Durable Actor（持久化参与者） |
| **运行时** | Stateful Execution Unit（有状态执行单元） |
| **基础设施** | Hardened Stateful Pod（加固有状态 Pod） |
| **业务视角** | Agent Workstation（Agent 工作站） |
| **一句话** | Runner = Durable Actor + Hardened Sandbox + Persistent Workstation |

**关键辨析**：Runner 不是 Subagent，不是 Agent 的封装，而是 Agent 的**运行时宿主**——它封装的是"安全、持久化、可休眠、可计费"这些生产级运行时关注点，不封装 Agent 的推理能力、目标和意图。[A][D]

#### 4.2.2 Runner 内部结构

```mermaid
flowchart TB
    subgraph POD["Runner Pod（K8s Pod，调度在隔离 Nodepool）"]
        subgraph CONTAINER["加固容器"]
            direction TB
            AGENT["Agent 代码<br/>Claude / Codex / Pi<br/>（推理循环 + 工具调用）"]
            DDBEMU["DynamoDB Emulator<br/>本地模拟数据"]
            REDISLOCAL["Redis<br/>本地缓存/队列"]
            FSM2["FSM 状态机<br/>provisioning/running/<br/>hibernating/terminated"]
        end

        subgraph SEC["安全边界"]
            NONROOT["非 root 用户"]
            NOCAP["丢弃所有 Linux capabilities"]
            ROFS["只读根文件系统"]
            NOAPIKEY["无 API key（LLM Proxy 外部注入）"]
            EGRESS["出口代理过滤互联网访问"]
            PODID["Pod 身份认证"]
        end

        PV["Persistent Volume<br/>（云块存储）<br/>代码仓库 / 构建产物 / 中间状态"]
    end

    subgraph EXT["外部依赖（Pod 外）"]
        MQ2["Redis Streams<br/>Input Queue / Output Queue"]
        LLP4["LLM Proxy"]
        MCP3["MCP Gateway<br/>（Pinecone 场景）"]
    end

    AGENT -->|"推理"| LLP4
    AGENT -->|"公司系统访问"| MCP3
    AGENT <-->|"消息"| MQ2
    FSM2 -->|"checkpoint events"| MQ2

    style SEC fill:#ffebee,stroke:#f44336
```

**资源规格**：8+ cores, 24GiB RAM, fast disk（匹配开发者笔记本体验）。[A]

#### 4.2.3 Runner 里跑的具体任务

Agency 为两个产品服务：[A]

| 产品 | 服务对象 | Runner 里的具体任务 |
|---|---|---|
| **Pinecone** | Sierra 内部员工（每人一个 Agent） | 写代码、改代码、跑构建、跑测试、查仓库、通过 MCP Gateway 访问公司系统 |
| **Ghostwriter** | Sierra 外部客户（帮客户构建 Agent） | 根据客户需求生成 Agent 代码、配置、测试、部署 |

**注意**：Agency 博客主要讲 Pinecone 和 Ghostwriter 的 Runner。Horizon 客户 Agent 的运行时可能有不同的上下文获取机制（通过 Context Engine / ADP），但底层执行环境大概率复用 Agency。[D]

### 4.3 Runner 创建完整流程

```mermaid
sequenceDiagram
    participant APP as 应用层<br/>(Pinecone/Ghostwriter/Horizon)
    participant CP as Agency Control Plane
    participant IAM as IAM/STS
    participant DDB as DynamoDB
    participant EKS as EKS/K8s
    participant POD as Runner Pod
    participant REDIS as Redis Streams

    APP->>CP: 1. CreateRunnerInstance(template_id, config)
    CP->>IAM: 2. IAM 认证请求
    IAM-->>CP: 认证通过
    CP->>CP: 3. 查找 Runner Template + 权限配置
    CP->>DDB: 4. 写入状态(provisioning)
    CP->>EKS: 5. 翻译为 K8s Pod 规格并调度
    Note over EKS: 调度到隔离 Nodepool<br/>挂载 Persistent Volume
    EKS->>POD: 6. 启动容器（非root/只读FS/无APIkey）
    POD->>CP: 7. 注册（携带 Pod 身份）
    CP->>DDB: 8. 更新状态(running)
    CP->>REDIS: 9. 建立 Input Queue + Output Queue
    POD->>REDIS: 10. 开始消费 Input Queue
    Note over APP,POD: Runner 就绪，应用通过消息队列通信
```

**每步详情**：[A]

1. **API 调用**：上层应用调用 `CreateRunnerInstance(runner_template_id, config)`
2. **IAM 认证**：控制平面用 IAM/STS 认证请求
3. **模板查找**：根据 template_id 查找预定义模板（计算规格、IAM 角色、容器镜像、安全策略、出口代理规则）
4. **DynamoDB 状态记录**：初始状态 `provisioning`
5. **翻译为 K8s Pod**：runner definition → K8s pod 规格（资源请求/限制、持久化卷挂载、安全上下文、节点选择器、出口代理配置）
6. **Pod 启动**：EKS 调度到隔离 Nodepool，K8s 启动加固容器
7. **Runner 注册**：Pod 启动后向控制平面注册，携带 Pod 身份
8. **状态更新**：DynamoDB 状态更新为 `running`
9. **消息队列建立**：为该 Runner 建立 Input Queue（应用→Runner）和 Output Queue（Runner→应用）
10. **开始消费**：Runner 进入 running 状态，开始消费 input queue

### 4.4 Hibernation：休眠机制

这是 Agency 最核心的创新，让"大量创建隔离 Runner"在经济上可行。[A]

#### 4.4.1 出发点：观察驱动

> "There is usually **2 to 4 orders of magnitude difference** between the number of active runner instances within the last 8 hours compared to the last 8 days."

翻译：8 天内创建的 Runner 总数，比 8 小时内活跃的 Runner 数，多 100 到 10000 倍。99%+ 的 Runner 在任意时刻处于空闲/等待状态。[A]

#### 4.4.2 休眠机制架构

```mermaid
stateDiagram-v2
    [*] --> Created: CreateRunnerInstance
    Created --> Running: Pod 启动 + 注册
    Running --> Hibernating: 空闲超时<br/>(Hibernation Loop 检测)
    Hibernating --> Running: 消息到达 Input Queue<br/>(唤醒 + 状态恢复)
    Running --> Terminated: DeleteRunnerInstance
    Hibernating --> Terminated: DeleteRunnerInstance
    Terminated --> [*]

    note right of Hibernating
        休眠时：
        - 释放计算资源（CPU/内存）
        - 保留 Persistent Volume
        - 保留 DynamoDB 状态记录
        - 消息在 Input Queue 等待
        - 成本 ≈ 云块存储费用
    end note

    note right of Running
        运行时：
        - 占用专用计算资源（8+ cores, 24GiB）
        - 消费 Input Queue
        - 写 Output Queue
        - 定期 emit checkpoint events
    end note
```

#### 4.4.3 透明性：消息队列解耦

为了让 Hibernation 对上层应用透明，必须解耦应用和 Runner 的通信：[A]

> "In order to make runner hibernation transparent to applications like Pinecone and Ghostwriter, we needed to **decouple communication between the runner and the application** so that the runner is not directly reachable from the application."

- 应用和 Runner **不直接同步通信**
- 通过 **Elasticache Redis Streams** 传递消息
- Input Queue：应用→Runner
- Output Queue：Runner→应用（严格有序的 append-only log）
- 性能：p50 8ms, p99 40ms（双方都在线时）

#### 4.4.4 状态恢复：FSM + Checkpoint + 事件重放

```mermaid
flowchart LR
    subgraph BEFORE["休眠前"]
        RUN["Runner 运行中"]
        RUN --> CKPT["定期 emit checkpoint events<br/>到 Output Queue"]
        RUN --> DELTA["emit delta events<br/>（状态变更增量）"]
    end

    subgraph SLEEP["休眠中"]
        PV["Persistent Volume 保留<br/>（代码/构建产物）"]
        DDB2["DynamoDB 状态=hibernating"]
        OQ["Output Queue 保留<br/>（append-only log）"]
        IQ["Input Queue 积累新消息"]
    end

    subgraph WAKE["唤醒后"]
        RESTORE["从最后一个 checkpoint 开始<br/>重放 Output Queue 事件"]
        RESTORE --> FSM3["恢复 FSM 状态"]
        FSM3 --> CONSUME["继续消费 Input Queue"]
    end

    BEFORE --> SLEEP --> WAKE
```

**关键设计**：[A]
- Runner 实例是 **singleton**，只有它自己能写 output queue
- Output queue 是**严格有序的 append-only log**
- Runner 定期 emit **checkpoint events**
- 唤醒时从最后一个 checkpoint 开始**重放事件**恢复 FSM 状态
- checkpoint 和 delta events 是**不透明的 protobuf 消息**，由应用特定的 runner 决定内容
- Agency 控制平面不解析这些消息，只负责存储和重放

### 4.5 安全架构

Agency 的安全设计遵循一个核心原则：**默认不信任 Runner 里跑的任何代码（包括被越狱的 Agent）**。[A]

| 安全措施 | 技术实现 | 目的 |
|---|---|---|
| **LLM Proxy 密钥外置** | 所有推理通过沙箱外 proxy，实时注入 API key | 防止 Agent 窃取 API key |
| **专用 IAM 角色** | 每种 runner 类型独立 IAM 角色 | 最小权限原则 |
| **加固容器** | 非 root 用户、丢弃所有 capabilities、只读根文件系统 | 容器逃逸防护 |
| **出口过滤代理** | 所有互联网流量通过过滤代理 | 控制 Agent 能访问哪些主机 |
| **隔离 Nodepools** | Runner pods 调度在隔离 K8s 节点池 | 工作负载隔离 |
| **Pod 身份认证** | 与控制平面协调携带 runner pod 身份 | 防止一个 Runner 冒充另一个 |
| **无 API key** | Runner 内默认无任何密钥 | 即使被越狱也无法窃取 |

---

## 5. 层间接口

### 5.1 业务平面 → 编排平面

| 接口 | 方向 | 内容 |
|---|---|---|
| Journey 触发 | 业务→编排 | Signals 检测到触发条件 → 创建 Journey 实例 → 下发给 Agent OS |
| 上下文注入 | 业务→编排 | 8 种 Context Type 按需注入（Journey/Rule/Policy/Knowledge/Memory/Glossary/Response phrasing） |
| 护栏定义 | 业务→编排 | Goals & Guardrails（Agent 可自主做什么、哪里需人工审批） |

### 5.2 编排平面 → 执行平面

| 接口 | 方向 | 内容 |
|---|---|---|
| CreateRunnerInstance | 编排→执行 | 创建 Runner（template_id + config） |
| DeleteRunnerInstance | 编排→执行 | 销毁 Runner |
| Input Queue 消息 | 编排→执行 | 任务指令、对话历史、用户输入、上下文 |
| Output Queue 消息 | 执行→编排 | Agent 输出、状态变更、checkpoint events、执行结果 |

### 5.3 执行平面 → 外部服务

| 接口 | 方向 | 内容 |
|---|---|---|
| LLM Proxy | 执行→推理 | 推理请求（无 key）→ Proxy 注入 key → 推理提供商 |
| MCP Gateway | 执行→公司系统 | （Pinecone 场景）访问代码仓库、工单、内部文档 |
| Tool / SoR API | 执行→业务系统 | （Horizon 场景）调用 Shopify/CRM/EHR 等业务系统 API |
| 出口代理 | 执行→互联网 | 过滤后的外部网络访问 |

---

## 6. 设计原则体系

### 6.1 执行平面原则（Runner/Agency）

| # | 原则 | 推导出来的决策 |
|---|---|---|
| 1 | **安全优先** | 加固容器、密钥外置（LLM Proxy）、出口过滤、专用 IAM、隔离 Nodepool |
| 2 | **观察驱动** | 观察到 99%+ Runner 在等待 → Hibernation 休眠释放计算资源 |
| 3 | **透明解耦** | 为了休眠透明 → 消息队列异步解耦 → FSM + checkpoint + 事件重放 |
| 4 | **张力平衡** | Powerful(专用资源) vs Cheap(便宜) → Hibernation；Secure(加固) vs Fast(快速) → Pre-warm 预热池 |
| 5 | **可组合原语** | 构建通用执行原语，不为 Pinecone/Ghostwriter 特化 |
| 6 | **无聊即美德** | 极简接口（Create/Delete + 消息队列），隐藏复杂性 |

### 6.2 编排平面原则（Agent OS）

| # | 原则 | 推导出来的决策 |
|---|---|---|
| 1 | **确定性契约** | 模型输出候选，规则层做布尔判断，裁决器做有限选择——模型不做最终决策 |
| 2 | **纵深防御** | 双重门禁（规则引擎 + Supervisor）+ Validator 交叉校验 |
| 3 | **模型无关** | 15+ 模型星座路由，LLM Proxy 层选择提供商，Agent 代码不绑定模型 |
| 4 | **业务知识结构化** | 8 种 Context Type 分类，不同类型不同注入时机和生命周期 |

### 6.3 业务平面原则（Horizon/Context Engine）

| # | 原则 | 推导出来的决策 |
|---|---|---|
| 1 | **结果导向** | 从"对话满意度"到"业务结果"，按结果计费 |
| 2 | **目标驱动** | Journey 作为一等业务原语（有 trigger + outcome），替代传统 Ticket |
| 3 | **复利学习** | 每次交互的结果反馈 → 上下文相关性学习 → 下一次决策更准 |
| 4 | **数据主权** | 客户拥有记忆层，可导出，不锁定 |
| 5 | **自主+可控** | Goals & Guardrails——Agent 在护栏内自主，越界需人工审批 |

### 6.4 跨层原则一致性

最关键的洞察：**"最小权限+纵深防御"原则从执行平面一直贯穿到业务平面**。

| 层面 | 最小权限体现 | 纵深防御体现 |
|---|---|---|
| 执行平面 | 非 root、只读 FS、无 API key、专用 IAM | 加固容器 + 出口过滤 + Pod 身份 + LLM Proxy |
| 编排平面 | 模型只输出候选不做最终决策 | 规则引擎 + Supervisor + Validator 三重校验 |
| 业务平面 | Agent 在 Guardrails 内自主，越界需审批 | Journey 目标 + Rule/Policy 约束 + Guardrails 护栏 + 人工审批点 |

这是 Sierra 架构最核心的设计哲学——**不信任任何单一层的安全性，在每一层都设置权限边界和校验机制**。

---

## 7. 关键技术决策推导链

### 7.1 Runner 架构的完整推导

```
痛点：Agent 需要长时间 unattended 运行（半开笔记本问题）
  │
  ├─→ 安全问题：不能用 danger-full-access 模式
  │     └─→ 原则：安全是架构要求不是补丁
  │           └─→ 决策：加固容器 + 密钥外置（LLM Proxy）+ 出口过滤
  │
  ├─→ 资源问题：单 VM 只能并发跑几个沙箱
  │     └─→ 原则：用观察驱动架构
  │           └─→ 观察：99%+ Runner 在等待（2-4 数量级差异）
  │                 └─→ 决策：Hibernation 休眠释放计算资源
  │                       └─→ 原则：为了透明性必须解耦
  │                             └─→ 决策：消息队列异步通信 + FSM + checkpoint + 事件重放
  │
  ├─→ 六大目标张力：Secure/Fast/Cheap/Reliable/Powerful/Scalable
  │     ├─→ Powerful + Cheap 张力 → Hibernation（专用资源但可休眠）
  │     ├─→ Secure + Fast 张力 → Pre-warm 预热池（加固容器但提前创建）
  │     ├─→ Reliable → FSM + 事件溯源恢复
  │     └─→ Scalable → K8s 原生 + 无状态控制平面 + 隔离 Nodepools
  │
  └─→ 复用性：不想为 Pinecone 和 Ghostwriter 各建一套
        └─→ 原则：可组合原语 + 无聊软件
              └─→ 决策：通用 API（Create/Delete）+ 极简接口 + 隐藏复杂性
```

### 7.2 从基础设施到业务的价值传导

```
执行平面创新（Hibernation）
  ↓ 使能
长周期 Agent 可以跑数天/数周（不丢状态、不占资源）
  ↓ 使能
业务平面创新（Journey 替代 Ticket）
  ↓ 使能
按结果计费（outcome-based pricing）
  ↓ 使能
商业范式转移（从 SaaS 席位制到 BPO 代码化）
```

**核心洞察**：没有 Hibernation，Journey 就是空中楼阁——一个能跑数周的 Agent 如果持续占用 8 cores/24GB RAM，成本不可接受。Hibernation 让长周期 Agent 在经济上可行，Journey 让长周期 Agent 在业务上有价值，按结果计费让长周期 Agent 在商业上可持续。三者是一个完整的价值传导链。

---

## 8. 信息来源

### A 级：官方一手来源

| # | 标题 | URL | 日期 |
|---|---|---|---|
| A1 | Horizon 产品页 | https://sierra.ai/product/horizon | 2026.7.16 |
| A2 | The next Horizon in agents（Horizon 发布博客） | https://sierra.ai/blog/horizon | 2026.7.16 |
| A3 | Agency: Secure, scalable sandboxes for agents | https://sierra.ai/blog/agency-secure-scalable-sandboxes-for-agents | 2026.7.29 |
| A4 | Rent the intelligence, own the relationship（Context Engine 发布博客） | https://sierra.ai/blog/context-engine | 2026.8.4 |
| A5 | Context Engine 产品页 | https://sierra.ai/product/context-engine | 2026.8.4 |
| A6 | We're excited to share that Sierra is acquiring Takeoff | https://sierra.ai/blog/sierra-acquires-takeoff | 2026.7.23 |
| A7 | A more reliable inference layer for foundation models | https://sierra.ai/blog?page=8 | 2025.7.8 |
| A8 | Building Sierra's MCP Gateway: An engineering iceberg | https://sierra.ai/blog?page=8 | 2026.7.22 |

### B 级：权威媒体

| # | 标题 | URL | 日期 |
|---|---|---|---|
| B1 | Sierra Buys Takeoff, Launches Horizon Agent Platform（CMSWire） | https://www.cmswire.com/customer-experience/sierra-buys-takeoff-launches-horizon-agent-platform/ | 2026.7.24 |
| B2 | Takeoff founder Aakash Thumaty 专访（TBPN Digest） | https://www.tbpndigest.com/story/2026-07-28/takeoff-founder-aakash-thumaty-on-going-from-0-to-near-8-figures-in-revenue-before-being-acquired-by-sierra | 2026.7.28 |
| B3 | Sierra: Long-horizon AI agents（NextFin，Bloomberg 采访总结） | https://www.nextfin.ai/en/news/sierra-clay-bavor-long-horizon-ai-agents-months-long-workflows-cef5ee1d35 | 2026.8 |
| B4 | Sierra（Contrary Research 公司档案） | https://preview.research.contrary.com/company/sierra | 2026.4.24 |

### C 级：技术社区

| # | 标题 | URL |
|---|---|---|
| C1 | Sierra and the Rise of Agentic AI（BeFreed 播客转录） | https://www.befreed.ai/zh/podcast/sierra-and-the-rise-of-agentic-ai |
| C2 | Building Production-Grade Customer Experience Agents（ZenML） | https://www.zenml.io/llmops-database/building-production-grade-customer-experience-agents-at-enterprise-scale |
| C3 | Sierra（Agent Patterns Catalog） | https://www.agentpatternscatalog.org/compositions/sierra/ |

### D 级：架构推断

标注 [D] 的内容为基于公开能力的合理架构推断，不代表 Sierra 内部模块名称或实现细节。包括：Long-horizon planning 的具体算法、Horizon 客户 Agent 与 Agency 的复用关系、Journey 与 Workflow 的技术区别等。

---

*文档结束*
