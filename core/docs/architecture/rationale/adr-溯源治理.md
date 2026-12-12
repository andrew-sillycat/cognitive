---
id: rationale/adr-溯源治理
parent: 08-推理治理/溯源治理
derived_from: 溯源治理 §11.18
---

## 11.18 ADR

### ADR-001：[溯源治理] 定位为事实血缘治理引擎，而不是单纯日志系统

**决策**：[溯源治理] 同时承担 trace、provenance、audit、lineage 和 lineage health check。

**原因**：Harvest 的核心是可信业务事实。只记录日志无法回答事实来源、证据支撑、人工审核、投影来源、回答消费链等问题，也无法发现数据断层。

**影响**：[溯源治理] 需要统一 ObjectRef、LineageEdge 和 FactProvenance，不应退化为运行日志表。

### ADR-002：[溯源治理] 不生成 [认知中心] 的飞轮洞察

**决策**：[溯源治理] 可以发现链路断点，但不分析断点对业务能力的影响。

**原因**：断层检测是追溯完整性问题，能力缺口和治理建议是知识飞轮分析问题。混在一起会导致 [溯源治理] 膨胀成工作台和 BI。

**影响**：[溯源治理] 输出 LineageHealthFinding；[认知中心] 聚合这些 finding 并生成 OperationalSignal、CapabilityGap、FlywheelDataset。

### ADR-003：verified fact 必须具备 provenance

**决策**：默认可消费的 verified fact 必须有 FactProvenance，且 provenance 必须有 source_refs 或明确的 manual assertion audit。

**原因**：没有 provenance 的 verified fact 无法解释、无法审计、无法被 Agent 安全消费。

**影响**：缺失 provenance 时生成 `missing_fact_provenance` 或 `missing_evidence` finding，[事实消费] 默认消费应降级或排除。

### ADR-004：大 payload 不进入 trace

**决策**：TraceRecord、AuditLog、LineageEdge 只保存 ref、hash、summary 和必要 metadata，不保存 raw evidence body、完整 prompt、完整 tool output。

**原因**：追溯数据增长快，且可能包含敏感信息。大 payload 应由 OBS、trace store 或专用存储按权限回钻。

**影响**：所有查询默认返回 summary；raw 展开必须显式请求并通过权限校验。
