# 福田经济运行分析解决方案

本解决方案把统计内参中的年度口径、期次事实、趋势、贡献、归因、风险和建议沉淀为可加载的领域对象，并提供从文档接收到事实与报告发布的业务 SOP、数据管线、工具契约、单期闭环与历史逐期回填编排。

它不是 PDF 模板包。对象、规程、管线、编排、工具契约和测试样例可以进入方案发布物；受限原件与完整抽取归档只供本地分析和回归，不进入公开分发或激活快照。

## 交付对象

```text
经济运行分析序列
  └─ 年度分析版本
      ├─ 指标体系与方法修订
      └─ 月度、季度、年度发布
          ├─ 指标和行业事实
          ├─ 趋势、贡献和对标
          ├─ 评价、原因和风险
          └─ 建议与报告版本
```

## 可执行结构

```text
统计报告
  → MinerU / PaddleOCR 形成页、块、表证据
  → schema-bound-economic-extractor 形成四类 Schema 候选
  → report-to-facts 数据管线（只生成候选）
  → 指标与方法变化门禁
  → 数据审核
  → controlled-fact-writer 受控写入
  → monthly-economic-analysis 业务 SOP
  → evidence-bound-report-composer 组装草稿
  → 报告审核
  → 发布监测期次与报告版本
```

历史回填不是把多份文档塞进一次抽取。`0.6.1` 使用持久化 Backfill 聚合按
`period_code` 升序物化独立 Task；每一期继续拥有自己的 Pipeline Version、Run、
候选审核、选择摘要和写入回执。同一批次最多推进一个期次，待审核时停止；重启后
从子运行 Checkpoint 恢复，失败重试产生新 Run，不覆盖历史。已发布的基准期设计
可以复用到其他期次草稿，但只复制算子拓扑和配置并重绑来源；每一期仍须独立样例
试跑、发布、审核和确认写入。

- `procedures/`：月度、年度和方法演进 SOP。
- `orchestrations/`：跨工具、人工任务与 Action 的业务闭环。
- `pipelines/`：无人工任务、无业务写入的数据加工定义。
- `tools/`：生产工具契约，以及样例脚本的开发适配器声明。
- `../../scripts/`：样例抽取和分析库构建脚本，不是生产 OCR 或权威写库实现。

当前 `report-to-facts@0.5.0` 运行模板由用户锁定 `indicator-fact`、
`industry-performance`、`analysis-claim` 和 `evidence`。本地 Provider
可以确定性识别十大行业表与原因/风险/建议段落；不能稳定归类的内容保持
候选或进入问题区，不会用模型猜测后直接写入。

Solution 另外自动展开来源、地区、期间、行业、观察主体、指标定义、指标集、
分析序列、年度版本、方法修订和监测发布等 12 类支撑目标。支撑目标不占用
用户的业务目标选择，但必须经过同一 Schema 校验、候选审核和写入授权，避免
事实入库后留下无法解析的 `ref:*` 字符串。

## 样例边界

- 年度指标数量和方法变化来自已核对的 2021-2026 报告结构。
- 金标测试事实标记为 `synthetic` 或 `sanitized`，只模拟真实对象关系和计算方式。
- `samples/_local/originals/` 保存 5 份受限原件并由 Git 忽略。
- `samples/extracted/runs/` 和 `samples/extracted/analysis/` 保存受限完整抽取与分析资产，不得公开分发。
