## 1. 应用架构 (Application Architecture)

### 系统上下文 (Context)

dintal-harvest 是 Dintal 平台的数据供给与业务事实入库编排层，负责把外部公开来源、企业文件、API 和人工输入转成可追溯的 `RawItem`、候选事实与 Registry 业务事实，供下游 AI Agent、审核工作台、BI、RAG 和图谱投影消费。首期覆盖汽车零售 + 1 个验证行业，日采集量 1~10 万条。

**核心用户角色**：
- 客户（租户管理员）— 声明“要什么数据”和业务使用边界。
- Agent 导师 — 绑定数据到 Agent、管理回答边界和能力缺口。
- 数据运营 — 配置来源、审核数据、处理异常。
- 平台架构师 — 设计本体、连接器、规则、投影和运行闭环。

### 容器图 (Container Diagram)

```mermaid
graph TD
    subgraph 用户层
        Customer[客户<br/>自然语言需求]
        Tutor[Agent 导师<br/>数据绑定]
        DataOps[数据运营<br/>来源配置/审核/标注]
    end

    subgraph dintal-harvest 引擎
        API[Harvest API / Tool<br/>需求入口]
        Demand[Demand Planner<br/>DataDemand / GapDetection]
        Supply[Supply Orchestrator<br/>Connector / Extractor]
        Fact[Fact Ingestion<br/>TrustGate / Registry Interface]
        Projection[Projection Jobs<br/>RAG / Search / Graph / Warehouse]
    end

    subgraph 数据集工作台
        EasyDS[Easy Dataset<br/>Next.js :1717]
        LlamaF[LlamaFactory<br/>微调训练]
    end

    subgraph 外部数据源
        GovSites[政府门户 ×36]
        BrandSites[品牌官网 ×4]
        IndustryPlatform[行业平台 ×5]
        SocialPlatform[社媒平台 ×5]
    end

    subgraph 平台已有能力
        KM[dintal-km<br/>RAG / 知识库投影]
        AgentOps[dintal-agentops<br/>观测旁路]
        Trace[dintal-traces<br/>运行追踪]
        MinerU[dintal-mineru<br/>文档解析]
        Agent[DinTalClaw Runtime<br/>AI Agent / Tool / Skill]
        Report[dintal-report<br/>BI / 数仓消费]
    end

    Customer -->|自然语言| API
    DataOps -->|配置/审核| API
    DataOps -->|标注/确认| EasyDS
    Tutor -->|绑定数据| Agent

    API -->|DataDemand| Demand
    Demand -->|CollectionTask| Supply
    Supply -->|HTTP/API/rod| GovSites
    Supply -->|HTTP/API/rod| BrandSites
    Supply -->|API/SDK| IndustryPlatform
    Supply -->|API/SDK| SocialPlatform
    Supply -->|RawItem| MinerU
    Supply -->|EntityCandidate / RelationCandidate| Fact
    Fact -->|Entity / RelationInstance / Provenance| Projection
    Fact -->|trace| AgentOps

    Agent -->|business_graph_query| Fact
    Agent -->|语义检索| KM
    Projection -->|RAG 投影| KM
    Projection -->|BI 投影| Report

    Fact -->|高质量样本| EasyDS
    AgentOps -->|QA/trace 数据| EasyDS
    EasyDS -->|Alpaca/ShareGPT| LlamaF
    LlamaF -->|微调模型| Agent
```

### 核心服务职责

| 模块 | 职责 | 技术栈 | 通信方式 |
|------|------|--------|---------|
| Harvest API / Tool | 对外接口、任务管理、来源注册、Agent Tool 入口 | Go HTTP / DinTalClaw Tool | HTTP / Tool Call |
| Demand Planner | 将 Agent、Gap、Schedule、人工触发转成 `DataDemand` / `CollectionTask`。 | Go + ontology schema | 进程内 / 队列 |
| Supply Orchestrator | 执行 `FetchTask`，获取 `RawItem`，抽取 `EntityCandidate` / `RelationCandidate`。 | Go Worker + HTTP / rod / SDK | 进程内 / 队列 |
| Fact Ingestion | 通过 ontology Registry interface 执行 Trust Gate、Identity Resolution、冲突检测、Provenance 写入。 | Go + ontology | Registry Interface |
| Projection Jobs | 从 verified / allowed facts 生成 RAG、Search、Graph、Warehouse 等用途型副本。 | Go Worker / Adapter | 异步任务 |
| Registry | 加载本体 YAML、规则、状态模型和 Registry 契约。 | Go in-memory snapshot + MySQL | 进程内 / Interface |

---

## 2. 技术架构与拓扑 (Technical & Infrastructure Architecture)

### 技术栈总览

| 层级 | 选型 | 版本 | 选型理由 |
|------|------|------|---------|
| API / Tool 层 | Go HTTP + DinTalClaw Tool | Go 1.25+ | 与 DinTalClaw runtime、Tool、Skill、观测链路对齐。 |
| 调度与任务 | Go worker + cron / queue adapter | — | Phase 1 保持单进程或轻量队列，避免过早引入分布式工作流。 |
| 动态渲染 | rod / browser adapter | — | Go 生态内的浏览器采集适配器，作为 Supply adapter 而非领域依赖。 |
| LLM 提取 | DinTalClaw Runtime 注入 | — | harvest / ontology 不直接持有 LLM SDK。 |
| 实体注册 | MySQL 8 | 8.0 | Registry / RelationInstance / Provenance 当前事实基础。 |
| 图投影 | FalkorDB → NebulaGraph | 4.x → 3.x | GraphAdapter 屏蔽底层图存储，图层是可重建投影。 |
| 文档检索 | dintal-km / RAGFlow | — | RAG 投影和语义检索能力；Harvest 不直连 RAGFlow。 |
| 对象存储 | OBS / S3 / MinIO | — | Raw Evidence 不可变证据源。 |
| 查询加速 | ClickHouse / Warehouse | 24.x | 从 Registry CDC 或投影任务生成分析副本，非事实裁决层。 |
| 全链路追踪 | OpenTelemetry + agentops / traces | 1.x | 观测旁路，不参与事实裁决。 |
| 配置管理 | YAML + Registry Snapshot | — | 本体、规则、连接器 profile 可版本控制。 |

### 部署拓扑

```mermaid
graph TD
    subgraph 接入层
        Nginx[Nginx / APISIX] --> API[Harvest API / Tool]
    end

    subgraph 应用编排层
        API --> Demand[Demand Planner]
        Demand --> Queue[(Lightweight Queue / Cron)]
        Queue --> Supply[Supply Worker<br/>Connector / Extractor]
        Supply --> Fact[Fact Ingestion Worker<br/>TrustGate / Registry Interface]
    end

    subgraph 数据层
        Supply --> Raw[(MinIO / OBS<br/>Raw Evidence)]
        Fact --> MySQL[(MySQL<br/>Registry / RelationInstance / Provenance)]
        MySQL -->|CDC / Projection| CH[(ClickHouse / Warehouse<br/>分析投影)]
        MySQL -->|Projection Job| Graph[(Graph Projection)]
        MySQL -->|Projection Job| KM[(dintal-km / RAG<br/>语义投影)]
    end

    subgraph 可观测性
        API -->|span| OTel[OpenTelemetry Collector]
        Supply -->|span| OTel
        Fact -->|span| OTel
        OTel -->|OTLP| AgentOps[dintal-agentops / traces]
    end

    subgraph 数据集与微调
        Fact -->|verified samples| EasyDS[Easy Dataset]
        AgentOps -->|trace/eval samples| EasyDS
        EasyDS -->|export| LlamaF[LlamaFactory]
    end

    subgraph 外部依赖
        Supply -->|HTTP/API/Browser Adapter| Internet[外部数据源]
        Supply -->|LLM capability| Runtime[DinTalClaw Runtime]
    end
```

### Worker 扩缩容策略

| Worker 类型 | 默认实例数 | 扩容触发 | 资源特征 |
|------------|-----------|---------|---------|
| Supply Worker | 1~3 | `CollectionTask` 积压 > 100 | I/O 密集，受来源限流约束。 |
| Extractor Worker | 1~2 | `RawItem` 积压 > 50 | LLM / 文档解析成本敏感。 |
| Fact Ingestion Worker | 1 | `Candidate` 积压 > 200 | 事务写入与 Trust Gate，默认顺序写入。 |
| Projection Worker | 0~1 | 查询 P95 或消费量触发 | 可延迟、可重建，Phase 1 可关闭。 |

---

## 10. 用户角色与 Use Case (Actor Use Cases)

### 角色总览

```mermaid
graph LR
    subgraph 用户角色
        C[客户<br/>租户管理员]
        T[Agent 导师]
        D[数据运营]
        A[平台架构师]
    end

    subgraph 系统能力
        S1[需求声明]
        S2[Agent 绑定]
        S3[来源管理]
        S4[数据审核]
        S5[数据集标注]
        S6[本体设计]
        S7[连接器开发]
        S8[模型包管理]
        S9[推理查询]
        S10[微调管理]
    end

    C --> S1 & S9
    T --> S2 & S9
    D --> S3 & S4 & S5
    A --> S6 & S7 & S8 & S10
```

---

### 角色一：客户（租户管理员）

> 声明"要什么数据"，消费推理结果，不关心技术实现。

| UC | 用户故事 | 触发 | 系统功能 | 涉及组件 |
|----|---------|------|---------|---------|
| C-1 | 我想让 Agent 能回答比亚迪汉的价格和补贴 | 自然语言输入 | 需求解析 → 自动匹配本体实体+属性 | Source API → Schema Agent |
| C-2 | 我想知道现在数据覆盖了哪些品牌 | 查询请求 | 实体维度统计 | Source API → Registry |
| C-3 | Agent 回答的数据不对，我要反馈 | 用户纠错 | 反馈写入 → 触发审核 → 形成 ValueDataCandidate，审核通过后才能进入训练/评测集 | Agent → AgentOps → Review Queue |
| C-4 | 我想看数据采集的健康状态 | 查看仪表盘 | 来源健康度、采集成功率、数据新鲜度 | Source API → Monitoring |

#### C-1 详细流程

```mermaid
sequenceDiagram
    participant C as 客户
    participant API as Source API
    participant SA as Schema Agent
    participant Reg as Registry

    C->>API: "我想让 Agent 能回答比亚迪汉的价格和补贴"
    API->>SA: 自然语言 → 意图解析
    SA->>Reg: 查找匹配的实体类型+属性
    Reg-->>SA: VehicleTrim.guide_price_yuan + SubsidyPolicy
    SA-->>API: 确认：需要采集 VehicleTrim(比亚迪,汉) 的价格属性<br/>+ 关联的 SubsidyPolicy
    API-->>C: "已为您配置数据采集：比亚迪汉价格(每24h更新) + 广东补贴政策(每7天更新)"
    Note over API: 自动创建采集任务，无需客户配置来源
```

---

### 角色二：Agent 导师

> 将数据绑定到 Agent，管理回答边界和置信度策略。

| UC | 用户故事 | 触发 | 系统功能 | 涉及组件 |
|----|---------|------|---------|---------|
| T-1 | 我要让零售大师只回答在售车型的问题 | 配置回答边界 | 设置 Agent 查询过滤条件 (sale_status=on_sale) | Agent Config → Query Router |
| T-2 | 数据未验证时，Agent 应该标注"仅供参考" | 配置置信度策略 | quality_state → Agent 回答模板映射 | Agent Config → Reasoning Engine |
| T-3 | 我要看 Agent 回答了哪些问题、用了哪些数据 | 查看 trace | Agent 交互追踪 + 数据溯源 | AgentOps → Provenance |
| T-4 | 这个回答很好，标记为训练样本 | 正向反馈 | QA 对先进入 ValueDataCandidate，经 Dataset Review / EvaluationEvidence 门控后推送 Easy Dataset | AgentOps → Dataset Pusher → Easy Dataset |

#### T-2 详细流程

```mermaid
sequenceDiagram
    participant T as Agent 导师
    participant Cfg as Agent Config
    participant RE as Reasoning Engine
    participant A as Agent

    T->>Cfg: 设置置信度策略：<br/>verified → 直接引用<br/>unverified → 标注"待验证"<br/>conflicted → 不引用

    Note over Cfg: 策略存入 Agent 回答边界配置

    A->>RE: 用户问："比亚迪汉多少钱"
    RE->>RE: 查询结果: price=209800, quality_state=unverified
    RE->>Cfg: 读取置信度策略
    Cfg-->>RE: unverified → 标注"待验证"
    RE-->>A: "比亚迪汉指导价 20.98 万元（数据待验证，仅供参考）"
```

---

### 角色三：数据运营

> 配置来源、审核数据、处理异常、标注数据集。日常操作最频繁的角色。

| UC | 用户故事 | 触发 | 系统功能 | 涉及组件 |
|----|---------|------|---------|---------|
| D-1 | 新增一个数据来源（汽车之家报价页） | 手动配置 | 来源注册 + 连接器配置 + 测试采集 | Source API → Source Registry |
| D-2 | 暂停一个异常来源（被限流或封禁） | 告警触发 | 来源状态切换 (active→paused) | Alert → Source API |
| D-3 | 审核价格异常的实体（降价 30%） | 审核队列推送 | 查看原始数据 + 对比 + 通过/拒绝/修正 | Review Workbench |
| D-4 | 批量确认某来源首批数据质量 | 审核队列 | 批量通过 + 标记来源为可信 | Review Workbench → Source Registry |
| D-5 | 在 Easy Dataset 中确认训练数据 | 标注任务 | 确认/修正 QA 对 → 导出训练集 | Easy Dataset |
| D-6 | 查看采集任务失败原因并重试 | 任务监控 | 任务详情 + 错误日志 + 手动重试 | Source API → Task Manager |

#### D-3 详细流程

```mermaid
sequenceDiagram
    participant Sys as 引擎
    participant Q as 审核队列
    participant D as 数据运营
    participant R as Registry
    participant DS as Easy Dataset

    Sys->>Q: 触发规则: price_anomaly (降价>30%)<br/>entity=比亚迪汉EV, priority=high

    Q->>D: 推送审核任务（SLA: 8小时）
    D->>D: 查看详情：<br/>原价 209800 → 新价 179800<br/>来源：汽车之家<br/>原始页面快照

    alt 通过（确认降价属实）
        D->>R: quality_state → verified
        D->>DS: 写入正样本（高价值：价格变动确认）
    else 修正（提取错误，实际未降价）
        D->>R: 修正 actual_price=209800, quality_state → verified
        D->>DS: 写入修正对（原始→修正，最高价值训练数据）
    else 拒绝（数据源错误）
        D->>R: quality_state → rejected
        D->>DS: 写入负样本
    end
```

#### D-1 详细流程

```mermaid
sequenceDiagram
    participant D as 数据运营
    participant API as Source API
    participant SR as Source Registry
    participant Sch as Scheduler
    participant C as Crawler

    D->>API: 注册新来源 {<br/>  name: "汽车之家-报价",<br/>  url: "https://www.autohome.com.cn/...",<br/>  type: "dynamic",<br/>  trust_level: "industry",<br/>  target_entity: "VehicleTrim",<br/>  freshness_class: "6h"<br/>}

    API->>SR: 写入 source_registry
    API->>C: 触发测试采集（单次）
    C-->>API: 测试结果：成功，提取 5 条实体
    API-->>D: "来源注册成功，测试采集 5 条。首批数据将进入审核队列。"
    API->>Sch: 注册定时任务（每 6h）

    Note over SR: 新来源 total_entities < 10<br/>触发 new_source_first_batch 审核规则<br/>首批数据全部进审核队列
```

---

### 角色四：平台架构师

> 设计本体、开发连接器、管理模型包、监控微调效果。技术深度最高的角色。

| UC | 用户故事 | 触发 | 系统功能 | 涉及组件 |
|----|---------|------|---------|---------|
| A-1 | 设计新行业的本体模型（房地产） | 新行业接入 | 编写实体 YAML + 属性定义 + 规则 | 本体 YAML → Registry 热加载 |
| A-2 | 开发新连接器（贝壳找房 API） | 新来源类型 | 实现 Connector 基类 + 注册 | connectors/ → Source Registry |
| A-3 | 发布模型包新版本 | 本体变更 | 模型包校验 → 灰度发布 → 热加载 | Model Pack API → Registry |
| A-4 | 查看微调模型效果，决定是否上线 | 评估完成 | 盲测对比 + 指标看板 | Easy Dataset Eval → LlamaFactory |
| A-5 | 新增一个推理规则（补贴资格判定） | 业务需求 | 在本体 YAML 中声明 inference rule | 本体 YAML → Reasoning Engine |
| A-6 | 排查推理引擎为什么回答错误 | Bug 报告 | 查看推理 trace（步骤链 + 置信度） | Reasoning Engine → Provenance |

#### A-1 详细流程

```mermaid
sequenceDiagram
    participant A as 平台架构师
    participant YAML as 本体 YAML
    participant Val as 模型包校验器
    participant Reg as Registry
    participant Sch as Scheduler

    A->>YAML: 编写 real-estate/ontology/entities/property_listing.yaml
    Note over YAML: entity: PropertyListing<br/>identity: [city, district, community, unit]<br/>properties:<br/>  total_price: {type: int, source: beike, ...}<br/>  layout: {type: string, ...}<br/>  ...

    A->>Val: 提交模型包校验
    Val->>Val: 检查：<br/>① YAML 语法正确<br/>② 所有 source 已注册<br/>③ 属性类型合法<br/>④ 规则引用的字段存在
    Val-->>A: 校验通过

    A->>Reg: 安装模型包 (灰度: 10% 流量)
    Reg->>Reg: 热加载新本体 → 构建规则索引
    Reg->>Sch: 注册新实体的采集任务

    Note over A: 观察 24h，确认无异常后全量发布
```

#### A-4 详细流程

```mermaid
sequenceDiagram
    participant A as 平台架构师
    participant EDS as Easy Dataset
    participant LF as LlamaFactory
    participant Deploy as 模型部署

    A->>EDS: 查看评估数据集结果
    EDS-->>A: 盲测报告：<br/>基座模型准确率: 68%<br/>微调模型 v1.2 准确率: 89%<br/>微调模型 v1.3 准确率: 91%

    A->>A: 决策：v1.3 提升显著，准备上线

    A->>LF: 导出 v1.3 模型权重
    A->>Deploy: 部署到 Extractor Worker（替换通用 LLM）
    Deploy-->>A: 部署完成，提取延迟从 2s→200ms

    Note over A: 持续监控 1 周：<br/>提取准确率、审核通过率、Agent 回答质量
```

---

### 角色×功能矩阵

| 系统功能 | 客户 | Agent 导师 | 数据运营 | 平台架构师 |
|---------|------|-----------|---------|-----------|
| 需求声明（自然语言→采集配置） | ✅ 主要 | | | |
| 数据覆盖度查询 | ✅ | ✅ | ✅ | ✅ |
| Agent 回答边界配置 | | ✅ 主要 | | |
| 置信度策略配置 | | ✅ 主要 | | |
| Agent trace 查看 | | ✅ | | ✅ |
| 来源注册与配置 | | | ✅ 主要 | ✅ |
| 来源健康监控 | ✅ 只读 | | ✅ 主要 | ✅ |
| 实体数据审核 | | | ✅ 主要 | |
| 数据集标注确认 | | | ✅ 主要 | |
| 采集任务管理 | | | ✅ 主要 | ✅ |
| 本体模型设计 | | | | ✅ 主要 |
| 连接器开发 | | | | ✅ 主要 |
| 模型包发布 | | | | ✅ 主要 |
| 推理规则设计 | | | | ✅ 主要 |
| 微调模型评估与上线 | | | | ✅ 主要 |
| 用户反馈/纠错 | ✅ | ✅ | | |

---

