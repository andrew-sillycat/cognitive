# 华胜天成经营分析解决方案

这是基于《2026 年 H1 经营分析会》材料建立的候选领域包。当前只把材料明确出现的业务概念提取为候选对象：企业 `Enterprise`、业务群 `BusinessGroup`、战略赛道 `BusinessTrack`、客户 `Customer`、商机 `Opportunity`、项目 `Project`、合同 `Contract` 和应收账款 `Receivable`。所有指标、关系、规则和 Journey 都处在来源复核阶段，不能直接当作华胜已经确认的业务定义。

当前没有已激活的 Journey。`journeys/operating-analysis.yaml` 中的三个 Journey 只是待核对候选，用来提出后续取证问题；它们没有执行状态机，也不会进入运行时。

`datasets/` 是带来源定位的候选数据样例，`evidence/` 记录材料页码和口径冲突，`data-sources/` 描述平台如何接入 API、Excel 或 BI，并不是华胜材料对业务语义的证明。SQLite 和图索引属于构建产物，不是本方案的定义源。

业务证据边界见 `evidence/source-scope-review.json`：本方案只以华胜 H1 经营分析 PPT 为业务证据，未确认的语义保持候选状态。

完整的对象、指标、关系和 Journey 设计见 `docs/华胜天成经营分析解决方案-v2.md`；Agent 分段生成 PPT 的工作协议见 `docs/经营分析Journey-Agent构建协议.md`；本体与 Journey 引导 LLM 的执行协议见 `docs/本体与Journey引导LLM执行协议.md`。
