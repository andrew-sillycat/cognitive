# EventRouting 追溯接入 Cognitive：首期契约

> 2026-10-17 取舍：项目接入样例：可复用运行回流和评测隔离机制；EventRouting 字段和流程不自动升级为通用元模型。 [当前基线](PRODUCT-UX-MAP-V3.md)。

## 1. 目标

首期不迁移 EventRouting 的执行器，也不要求 Claw 与 Cognitive 部署在同一位置。Cognitive 只接收应用产生的可观察运行事实，并把这些事实组织成可查询、可比较、可进入知识实验的追溯对象。

首期需要完整回答：

1. 哪个应用、哪个执行端、哪次运行产生了结果。
2. 输入引用、知识版本、Prompt/Skill 版本和权限快照是什么。
3. 运行经过哪些可观察动作，调用了哪些工具，引用了哪些证据。
4. 每个案例和 WorkItem 得到了什么输出，发生了什么错误。
5. 评测差异来自哪里，哪些信息只允许用于评测。
6. 人工评论形成了什么 ChangeSet，重跑后是否改善。

不接收模型隐藏思维链，不把临时 Gold、历史拟办答案或评分覆盖层写回运行知识。

## 2. EventRouting 现有输入

| 输入 | 当前来源 | 进入 Cognitive 后的对象 |
|---|---|---|
| V6 执行结果 | `eval/logs/v6-skill-eval-*.json` | `EvaluationRun`、`CaseTrace`、规范化 `ActionLog` |
| 图数据包清单 | `validation_instance_graph/out/validation-instance-graph-manifest.json` | `TraceGraphPackage` |
| 源实例图 | `validation-instance-graph.json` | 案例、WorkItem、意图、规则、知识条目、候选单位及证据边 |
| 评分覆盖层 | `validation-instance-score-overlay.json` | `EvaluationOverlay`，强制 `evaluation_only=true` |
| 主协办差异覆盖层 | `validation-instance-routing-overlay.json` | `RoutingDifferenceOverlay`，强制 `runtime_consumable=false` |

现有 V6 日志还没有独立的标准 `ActionLog` 文件。首期适配器从执行结果中的阶段输出、工具结果、错误、版本与证据引用生成规范化 ActionLog；未来由 Claw 按同一契约直接发送。

## 3. 核心对象

```text
ApplicationTraceSource
  └─ TraceIngestBatch
       ├─ EvaluationRun
       │    └─ CaseTrace
       │         ├─ ActionLog[]
       │         ├─ EvidenceBinding[]
       │         └─ PolicyDecision[]
       ├─ TraceGraphPackage
       └─ EvaluationOverlay[]

CaseTrace / ActionLog
  └─ KnowledgeFinding
       └─ KnowledgeExperiment
            └─ ChangeSet → Rerun → Comparison → ReleaseDecision
```

### ActionLog 最小字段

| 字段 | 说明 |
|---|---|
| `action_log_id`、`run_id`、`case_id`、`sequence` | 稳定身份与顺序 |
| `stage`、`action_type` | 例如文件扫描、责任证据抽取、候选编译、路由裁决、确定性验证 |
| `input_refs`、`output_refs` | 对象引用或内容哈希；大对象不直接复制进日志 |
| `evidence_refs` | 原文位置、知识条目、规则和工具证据引用 |
| `knowledge_revision`、`prompt_revision`、`skill_revision` | 可复现版本 |
| `tool_ref`、`model_ref` | 实际使用的工具与模型 |
| `status`、`started_at`、`ended_at`、`latency_ms` | 可观察执行状态 |
| `error_code`、`error_summary` | 失败原因，不包含隐藏推理 |
| `policy_decisions` | 文件排除、权限拒绝、人工门控等可审核决定 |

## 4. 首期导入方式

采用 EventRouting 文件适配器，保持对现有工程零侵入：

1. 扫描 V6 `eval/logs` 和图数据包清单。
2. 以 `application_id + source_uri + sha256` 作为幂等键，只导入新增或内容发生变化的文件。
3. 原始文件先进入隔离对象区，完成 schema、哈希、引用完整性和评测隔离检查。
4. 编译为统一 Trace 契约，写入不可变 Trace Store。
5. 从 CaseTrace 和 ActionLog 投影案例追溯图；评测覆盖层写入单独的 Eval Store。
6. 失败、争议或人工改判案例可创建 KnowledgeFinding，再由用户确认是否进入知识实验。

后续 Claw 可改为调用 Push API，但仍发送同一对象契约，Cognitive 不关心执行端是 Codex、私有 Agent 还是其他厂商。

## 5. 存储与清理

| 数据层 | 建议保留 | 清理原则 |
|---|---|---|
| 原始运行 Payload | 默认 30 天，可按应用调整 | 加密对象存储，到期自动删除；诉讼保全或审计冻结除外 |
| 结构化 EvaluationRun / CaseTrace / ActionLog | 长期 | 保留稳定字段、哈希与引用，不保留大段 Prompt 和隐藏思维链 |
| 证据正文 | 不复制 | 保存 `EvidenceRef`，按原系统 OAG 权限回源读取 |
| 图投影 | 可重建 | 按 Trace Revision 重建；旧投影可压缩清理 |
| 评测覆盖层 | 随 EvaluationSuiteRevision | 与运行知识物理隔离，不得被 Runtime、RAG 或模型上下文消费 |

## 6. 首期 UX

- 左侧 `知识工程 / 运行追溯`：以应用为筛选入口，查看全量运行批次、案例、ActionLog、图包和接入状态。
- 运行批次详情：展示模型、Prompt/Skill Revision、案例完成情况、契约错误、ActionLog 与源文件。
- 案例追溯：按 `Case → WorkItem → Intent/Scene → Rule → Candidate → Output` 查看实际生效链路。
- 评测覆盖层：清晰标记 `evaluation_only` 和 `runtime_consumable=false`。
- 从失败案例创建知识实验：引用原 Trace，不复制或篡改运行事实。

首期页面原型：`application-traces.html`。
