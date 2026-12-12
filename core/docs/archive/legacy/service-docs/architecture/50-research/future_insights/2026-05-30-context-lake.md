# Context Lake 对标 Harvest 当前架构

> 洞察时间：2026-05-30  
> 来源聚合：`arch/dintal-harvest-architecture_future_insights.md`

## 洞察来源

- Tacnode 创始人 Xiaowei Jiang 2026-01 arXiv 论文《A System Class Defined by Decision Coherence Correctness for Collective AI Systems》
- 核心概念：决策一致性（Decision Coherence）、组合不可能性定理（Composition Impossibility Theorem）、三层记忆（Episodic / Semantic / State）
- 周边生态：Mem0、Zep/Graphiti、Letta、Cognee、Tacnode、Port、上下文图（Context Graph）

## 洞察结论

Context Lake 把“为 AI Agent 决策服务的上下文栈”明确命名为一个新的系统类别。Harvest 当前架构在多条路径上已经长在这条路上（Ontology 作 Semantic Memory、agentops trace 作 Episodic Memory、reasoning router 作 Context Engineering），但有四条具体补强值得排入后续演进。

## 已经覆盖的（不必新增）

| Context Lake 概念 | 当前实现 |
|---|---|
| Episodic Memory（不可变追加写）| agentops trace（不缓存本体）+ `qa_entity_index` 反向索引 |
| Semantic Memory（受治理可变层）| Ontology Registry + provenance + quality_state + DataArchitect / Reviewer 双角色 |
| 组合不可能性原则 | “Harvest 不直接操作数据库，必须走 Ontology Registry”是同一原则的另一种表述 |
| Context Engineering（非 RAG）| reasoning router L1/L2/L3 + intent extractor + Plan + OAG 已经是主动准备上下文 |
| 平台代码 vs 行业模型 | 行业逻辑必须进 model pack，平台只负责机制 |

## 值得借鉴的（按优先级）

### P0：决策一致性作为新的正确性维度

当前质量门禁是事实级（quality_state、provenance、TrustGate 审核单条事实是否可信）。Context Lake 提出的决策一致性是决策级——并发不可逆决策在决策瞬间是否针对现实的连贯表示评估。

具体动作：

- `reasoning.Engine.Ask` 入口拿明确 `decision_at` 时间戳，写入 trace
- 同一次 ask 的所有 OAG 查询走同一事务或 snapshot
- 长期：审核维度增加“决策一致性”——不只审事实，还审基于这条事实的决策是否和别的决策冲突

### P1：Bi-temporal（双时间模型）

Zep / Graphiti 用 `valid_time`（业务有效期）+ `transaction_time`（系统记录时间）。Harvest 当前 entity 只有 created_at / updated_at，是单时间。

问题暴露场景：销售 SOP 2026-Q1 v1.2、2026-Q2 v1.3，回查“2026-03 的销售记录用的是哪版 SOP”答不上来。

具体动作：

- EntityType 加 `effective_from` / `effective_to`（业务时间）
- Registry 查询接口加 `as_of_time` 参数
- model pack 安装记录的 content_hash 之外补 effective_window
- 与“流程版本”天然契合，不是凭空加字段

### P2：State Memory 显式建层

当前两层清晰：Semantic（Ontology）+ Episodic（agentops trace）。State Memory 没有显式层——Agent 任务中间状态散在 Plan、reasoning context、handler 里。

具体动作：

- 短期：架构图上把 State Memory 作为第三层标出来，留接口；Agent working memory 集中到一处
- 长期：多 Agent 协作时（采集 + 审核 + 答复并行），State Memory 走 Redis 或 MySQL 快表，与 Ontology 读写分离

### P3：MCP-as-Context-Service

`/api/cognitive/*` 当前是 HTTP API。Dintal-tools 已有 MCP 基础。MCP 化后，认知中心从“Web 工作台”变成“上下文服务”，DinTalClaw / Cursor / 其他 IDE 可统一消费。

具体动作：

- 把 `/api/cognitive/objects`、`/api/ask`、`qa_entity_index` 反查包成 MCP server
- 这是 Context-as-a-Service 的最小切入

### P4：决策痕迹作为本体一等公民（Context Graph 思路）

reasoning trace 当前按 trace_id 索引，`qa_entity_index` 提供 entity → traces 反查。这是动词中心思路的雏形，但“决策痕迹”还没建模成一等公民。

具体动作：

- model pack 增加 `DecisionTrace` 类型，关联 Process / Activity / Action
- 决策记录从日志升格为带语义的图节点，可参与 OAG 查询
- 让事理与决策在数据上贯通

## 暂不跟进

- **自构建 Context Lake / Self-Discovery**：AI 自动发现数据关系并建议建模——Phase 1 还在让 DataArchitect 手工对齐行业本体，自构建会搞乱 model pack 治理边界。
- **统一 SQL + Vector + Text 查询接口**（Tacnode 路线）：Vector 还没接，先让 OAG 和 Registry 跑稳，未来加 Vector 时再考虑统一查询。
- **企业级 Context Governance 面板**（DQLabs Prizm）：属于认知中心 UI 演进的事，不是新模块。

## 一句话总结

> Context Lake 给我们的最大价值不是“原来还有这么多东西要做”，而是把我们已经在走的那条路命名了：从“为人类分析服务的数据栈”转向“为 AI 决策服务的上下文栈”。补强重心在决策时点一致性、双时间模型、State Memory 显式分层、MCP 化暴露。前两条对企业系统可信性影响最大，应排进下一阶段架构演进待办。
