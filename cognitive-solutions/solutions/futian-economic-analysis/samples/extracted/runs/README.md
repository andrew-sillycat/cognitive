# 完整抽取归档

这里保存当前两个完整抽取 Run，数据密级为 `restricted_local`，用于对象分析、抽取器回归和知识工程演进验证。

每个 Run 包含：

| 文件 | 内容 |
|---|---|
| `source-manifest.jsonl` | 来源哈希、文件类型、页数和解析 Profile |
| `pdf-pages.jsonl` | 逐页文本、版式、旋转和证据引用 |
| `docx-paragraphs.jsonl` | DOCX 全部非空段落 |
| `docx-tables.jsonl` | DOCX 全部表格及完整单元格网格 |
| `indicator-candidates.jsonl` | 39 条核算指标数值候选 |
| `industry-performance-candidates.jsonl` | GDP/行业表候选行 |
| `metrics.json` | 本轮数据规模和解析类型统计 |
| `run.json` | 版本、时间、前序 Run、变更原因和限制 |
| `decisions.md` | 可读的工程决策和已知限制 |

分析时优先使用最新的 `v0.1.1`。`v0.1.0` 用于验证程序升级没有改变既有抽取内容，并保留进化过程。

