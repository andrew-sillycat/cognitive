---
title: Cognitive 运行时与 Harness 设计
status: Draft
version: v0.1
designed_at: 2026-08-04
last_updated: 2026-08-04
parent: delivery/00-交付架构总览.md
---

# Cognitive 运行时与 Harness 设计

## 1. 边界

Cognitive 不拥有唯一 Runtime。它编译和发布可移植的 Logic Skill；Claw 负责 Agent 循环、模型选择、MCP 调用和本地执行。

~~~text
Cognitive
  本体 + LogicDef + ActionDef + PipelineDef
       │ 编译、校验、发布
       ▼
Logic Skill
  manifest + DAG + IO 契约 + evaluator + MCP schema
       │ adapter 加载
       ▼
Claw
  Agent loop + 模型 + MCP client + Action gate
       │
       ▼
ActionLog / Evidence / EvaluationReport
~~~

### 1.1 多 Claw 的最小要求

每个 Claw adapter 必须支持：

1. 加载 Skill manifest 和不可变 revision。
2. 声明 capability requirements。
3. 按 DAG 执行确定性节点和模型节点。
4. 通过 MCP 调用对象查询、Logic 求值和工具。
5. 遵守输入输出契约和 Action 审批门。
6. 生成标准 ActionLog 和 CaseRun。
7. 在同一回归集上通过一致性门禁。

## 2. Logic Skill 包

~~~text
skill/
  manifest.yaml
  SKILL.md
  ontology/
    release.json
    slice.json
  orchestration/
    dag.json
  logic/
    evaluators.json
    rules.json
  actions/
    action-contracts.json
  tools/
    mcp-schemas.json
  tests/
    dataset-ref.json
    gold-ref.json
  policies/
    permissions.json
    red-lines.json
  checksums/
    sha256sums
~~~

### 2.1 Manifest 最小字段

~~~yaml
skill_id: skill://event-routing/v6
revision: sha256:...
domain_pack: event-routing@0.1.0
base_kos_release: kos://government-oa@0.2.0
entrypoints:
  - name: evidence_routing
    input: DocumentPackage
    output: RoutingSummary
requires:
  - object_query
  - logic_evaluate
  - mcp
  - action_approval
  - trace_v1
determinism:
  deterministic_nodes: [select_files, validate_contract, aggregate_metrics]
  model_nodes: [extract_evidence, adjudicate_responsibility]
  max_retries: 1
~~~

Manifest 是跨 Claw 的共同契约。SKILL.md 只能补充人类可读策略，不能替代 DAG、schema 和 gate。

## 3. 三类执行节点

| 节点 | 例子 | 允许模型 | 结果 |
|---|---|---:|---|
| Deterministic | 文件挑选、Schema 校验、哈希、排序、聚合 | 否 | 可复现结果 |
| Bounded Model | 证据抽取、候选排序、冲突解释 | 是 | 候选 + 证据 + 置信度 |
| Action | 写回、通知、生成外部任务 | 可选 | 受权限/审批/幂等门控制 |

模型节点只能把不确定性暴露出来；Action 节点不能将不确定性静默写入事实。

## 4. Harness 六步漏斗

~~~mermaid
flowchart LR
    Q["Query<br/>对象查询 / 输入"]
    C["Context<br/>权限过滤 / 版本固定"]
    P["Plan<br/>读取与 Action 计划"]
    V["Validate<br/>契约 / 证据 / 红线"]
    A["Approve<br/>人或策略审批"]
    X["Execute<br/>调用 MCP / 外部工具"]
    L["Log<br/>ActionLog / Evidence"]

    Q --> C --> P --> V --> A --> X --> L
    L -->|"新事实 / 反馈"| Q
    V -->|"拒绝"| L
    A -->|"拒绝"| L
~~~

### 4.1 眼和手

- **眼**：对象查询、图谱遍历、事实检索、证据定位。
- **手**：Action 和 MCP 工具执行。

眼可以读到什么由 OAG、权限和时间约束决定；手能做什么由岗位、ActionDef、审批策略和 capability requirement 决定。

## 5. 一条受控写路径

所有由 Agent、Logic 或外部 Action 产生的新事实统一走：

~~~text
Action result
  → output contract validation
  → provenance/evidence attach
  → candidate or TrustGate
  → identity/hash/idempotency
  → review policy
  → fact registry
  → projections / indexes / subscriptions
~~~

禁止：

- Agent 直接调用数据库写入。
- 业务代码用另一个入口绕开 Action。
- 用最新时间戳覆盖不同来源的事实。
- 用模型输出覆盖已冻结对象。

确定性哈希和冻结清单可以 FAIL；感知哈希、向量相似度和模型置信度只能 WARN 或进入人工确认。

## 6. ActionLog 规范

一次执行至少产生三类记录：

| 记录 | 内容 | 用途 |
|---|---|---|
| Invocation | Claw、Skill、模型、工具和时间 | 重放和兼容性分析 |
| ActionLog | Action、输入输出引用、审批、状态、错误 | 审计和权限追责 |
| EvidenceLink | 结论与来源/事实/规则的连接 | 用户解释和知识沉淀 |

日志清理采用分层策略：

1. 热数据：最近运行的完整输入、输出和调用链。
2. 温数据：压缩后的 CaseRun、ActionLog 摘要和证据索引。
3. 冷数据：原始报告和 payload 进入对象存储，内容寻址，保留哈希。
4. 永久审计：主体、时间、版本、Action、状态、错误和哈希不可删除。

删除只改变可见性和存储层级，不改变审计事实。

## 7. OAG 与确定性 Logic 服务

Logic Engine 不作为 Cognitive 的顶层 Agent Runtime，而作为可被任意 Claw 调用的确定性服务：

~~~text
MCP tool: object_query
  input: object_type, filter, kos_revision, principal
  output: objects + evidence_refs + policy_decision

MCP tool: logic_evaluate
  input: logic_revision, facts, principal
  output: verdict + derived_facts + rule_trace

MCP tool: action_validate
  input: action_revision, arguments, principal
  output: allowed|denied + reasons + required_approval
~~~

同一个 Logic Skill 在不同 Claw 上运行时，确定性 Logic 结果必须一致；模型节点允许存在差异，但必须落入评测方差门。

## 8. 部署模式

| 模式 | Cognitive | Claw | 适用 |
|---|---|---|---|
| 同机 | 本地控制面 | Codex/自研 Claw | 开发和小型试点 |
| 同网 | 中央 Cognitive | 私有 Agent 集群 | 企业内部生产 |
| 云边协同 | 云端设计/发布 | 边缘 Claw 执行 | 断链自治、设备场景 |
| 外部只读 | Cognitive 只读投影 | EventRouting 自己运行 | 评测接入和知识回流 |

断网时 Claw 只执行已签名、已发布、已缓存的 Skill；不能产生新的正式定义。重新联网后回传 Trace 和候选。

## 9. 安全与权限

- Skill 包、KOS Release、MCP schema 和策略文件必须签名或内容寻址。
- Claw 启动时校验 capability requirements，不满足则快速失败。
- 权限主体至少区分 user、agent、system、pipeline、external。
- Action 审批记录谁批准，不把 Agent 当作审批人。
- 输入输出敏感字段按资源和字段策略脱敏；ActionLog 中保留引用和哈希。
- 取消、超时、重试和补偿都是显式状态，不以成功结果覆盖失败记录。

## 10. 验收标准

1. 同一个 Skill 可以被两个 adapter 加载。
2. 两个 Claw 对确定性节点输出完全一致。
3. 每次 Action 都有主体、审批、版本、输入输出哈希和状态。
4. 越权、缺能力、缺 revision、契约不匹配会在执行前失败。
5. 断网只允许执行已发布 Skill，禁止无审计写入。

