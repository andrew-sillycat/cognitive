# 抽取数据分析入口

本目录汇集当前 5 份证据样例的两个完整抽取 Run，数据密级为 `restricted_local`，不得公开分发。

直接分析文件：

- `economic-analysis.sqlite`：两轮抽取的规范化分析库，包含历史运行和全部候选数据。
- `latest-indicator-candidates.csv`：最新 Run 的 39 条指标候选。
- `latest-indicator-values-long.csv`：最新 Run 的 429 个指标原始值单元格。
- `latest-industry-candidates.csv`：最新 Run 的 22 条行业候选。
- `examples.sql`：常用核对与分析查询。

主要表：

```text
extraction_run
source
pdf_page
docx_paragraph
docx_table
indicator_candidate
indicator_candidate_cell
industry_candidate
industry_candidate_cell
```

`latest_indicator_candidate`、`latest_indicator_value_cell` 和 `latest_industry_candidate` 视图只读取最新 Run。

打开数据库：

```bash
sqlite3 economic-analysis.sqlite
```

常用查询见 `examples.sql`。指标数值目前仍是候选单元格，表头尚未全部语义展开，不能当作已确认事实。

重新构建（SQLite 与三个 CSV 会一起更新）：

```bash
python3 ../../../../../scripts/build_sample_analysis_store.py \
  ../runs economic-analysis.sqlite
```

当前抽取范围只覆盖证据清单列出的 5 份样例。PDF 中有 67 页属于图片或文字转轮廓页面，已在 `pdf_page` 中保留页面状态和证据引用，但需要 OCR/Layout 后才能形成页面全文。
