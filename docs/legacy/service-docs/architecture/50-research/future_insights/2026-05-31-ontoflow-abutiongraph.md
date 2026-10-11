# OntoFlow / AbutionGraph 对标 Harvest 当前架构

> 洞察时间：2026-05-31  
> 来源聚合：`arch/dintal-harvest-architecture_future_insights.md`

## 洞察来源

- 闭雨哲（独立作者）发布的 OntoFlow 本体智能应用开发平台架构重构介绍文（2026 年 5 月底）
- AbutionGraph：自研原生本体数据库（首发 2019 年，曾开源两年），核心能力为时序图谱 / 向量图谱 / 静态图谱 / 动态图谱 / 子图权限隔离
- OntoFlow：架在 AbutionGraph 之上的可视化本体智能应用开发平台，本轮升级把工作流引擎从“事件触发批量”改成“流式端到端 1 秒闭环”
- 自我定位：对标 Palantir，但走“实时流式 + 行动函数”路线
- 核心叙事：每秒百万级数据接入 → 实时 candidate → 增量写入图谱 → 同步触发 Action

## 洞察结论

OntoFlow / AbutionGraph 在表面词汇（“本体”“Action”“AI 辅助”）上和我们高度重合，但**底层哲学是传统大数据 + 实时图数据库的延伸**，不是 AI Native 决策栈。它把“本体”退化为图数据库 schema，把“实时”作为核心 KPI，没有解决 AI 生成内容的可信、行业知识的沉淀、治理飞轮这三个真正难的问题。和我们**赛道不同、客户不同、底座哲学不同**。少量工程思路可借（流式接入、datasource 抽象、Action 一等公民、AI 助手交互分层），其余多为反面教材。

## 已经覆盖的（不必新增）

| OntoFlow / AbutionGraph 概念 | 当前实现 |
|---|---|
| 本体 = EntityType + Property + Relation | OSDK Core `[本体契约]` + 我们额外有 Rule / Action / Capability + version |
| Action 作为本体能力 | 09 认知中心已规划 action 行为投影；本体契约可声明 ActionDef |
| AI 助手 Ask/Agent/Plan/Team 四模式 | reasoning router L1/L2/L3 + 多 Agent 协作；intent extractor + Plan |
| 可视化建模 | 09 认知中心业务版图骨架视图（2.3.4–2.3.8）+ AI 建议确认流程 |
| 数据源接入 | `[采集适配]` SupplyRun / SkillRunTrace |

## 值得借鉴的（按优先级）

### P1：datasource 即接即换的工程化抽象

OntoFlow 把 datasource 节点做成“配置类型 + 连接信息”的统一接入组件，开发用 WebSocket 注入测试数据、上线切 Kafka 不改工作流。我们当前 datasource 切换还要改配置和重启。

问题暴露场景：销售样例本地开发用 mock 数据，部署到客户现场切到客户实际 CRM API，流程要重跑。

具体动作：

- 在 `[采集适配]` 增加 datasource 抽象层：类型 + 连接信息 + 统一格式输出
- skill 链路下游不感知 datasource 类型，只消费 RawEvidence
- 落到 `arch/sections/04-采集适配.md`（当前为空文件，正好补完）

### P2：流式接入作为长期演进目标（不冲短期 KPI）

OntoFlow 把“1 秒闭环”作为核心 KPI 是 IoT 思维，对我们企业 AI 场景大多数情况下没意义——一条 unverified 的事实入库再快，也要等 Reviewer 审核才能被消费。但工程上的“接入即计算、增量写入”思路本身是对的。

问题暴露场景：未来 Phase 2/3 接入实时数据流（OA 系统事件、销售对话流、设备数据）时，当前批 / 异步流模式吞吐不足。

具体动作（不在 Phase 1 做）：

- 在架构里明确“事实入库的延迟目标”按数据源类型分级（批量历史数据 = 小时级、流式事件 = 分钟级、实时告警 = 秒级）
- 不为了快把 TrustGate 和 Reviewer 跳过——治理链路不能让步
- 长期：candidate 生成走流式管道，TrustGate 走规则 + 异步审核分层

### P3：Action 一等公民的同步触发设计

OntoFlow 把 Action 挂在本体上、入库时同步触发的工程设计值得参考——它至少证明了一种实现路径。我们 09 章规划的 action 行为投影还没实现细节。

具体动作（在 09 章 action 设计落地时参考）：

- Action 注册到 EntityType 上，由 ontology engine 维护
- 同步触发 vs 异步触发：高优先级业务动作（派单、审批）同步；记录类动作（消息通知、审计）异步
- 治理边界：Action 必须经过 quality_state 检查（unverified fact 不触发动作），这是它没做的，我们必须做

## 暂不跟进

- **AbutionGraph 作为图数据库选型**：我们底层用 MySQL Registry + OAG projection 方案已稳定，没有理由切换到一款国产闭源、单作者维护的图数据库。社区生态、企业级运维、合规支持都是劣势。如未来确实需要原生图存储，候选是 NebulaGraph / TigerGraph / Neo4j，不是 AbutionGraph。
- **“本体退化为图 schema”的简化路线**：OntoFlow 把本体收窄为 EntityType + Property + Relation 是性能驱动的简化，牺牲了 Rule 语义、Action 治理、版本、quality_state。我们 OSDK Core 三件套是反方向，不能让步。
- **“1 秒端到端”作为产品 KPI**：IoT / 态势 / 风控场景下成立，企业 AI 决策栈下伪命题。我们的 KPI 是事实可信度和决策一致性，不是延迟。
- **“独立作者一人公司”叙事**：1 人能做图数据库雏形，做不出企业级治理、协作、合规、运维。这是它的天花板，也是我们绝对不能被卷走的位置。

## 一句话总结

> OntoFlow / AbutionGraph 验证了“图数据库 + 实时 ETL + Action 触发”在 IoT / 态势 / 风控这类“数据即真相”场景的可行性，但它没解决 AI Native 决策栈的三个核心问题（生成内容可信、行业知识沉淀、治理飞轮）。值得借的是 datasource 抽象、流式接入工程思路、Action 同步触发的实现路径；不能借的是“本体 = 图 schema”和“1 秒延迟 = 核心 KPI”这两条路线判断。
