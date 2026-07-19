# 解决方案证据样例

本目录把可发布的样例声明与本地受限证据分开：

```text
samples/
├── evidence-manifest.yaml       # 可跟踪：文件别名、哈希、用途和密级
├── extracted/
│   ├── runs/                    # 可跟踪但受限：完整抽取结果，可直接分析
│   ├── analysis/                # 可跟踪但受限：SQLite、CSV 与分析 SQL
│   └── *.json/jsonl             # 可跟踪：脱敏的结构与年度观察结果
└── _local/
    ├── originals/               # Git 忽略：选取的原始 PDF/DOCX
    └── runs/<run-id>/            # Git 忽略：抽取器原始运行工作区
```

本地原始文件用于证明对象设计来自真实材料，也用于表格恢复和版本迁移回归。`extracted/runs/` 保存完整抽取结果，包含报告段落和数值候选；`extracted/analysis/` 提供规范化 SQLite 和 CSV。两者只能在受限环境内分析，不得进入公开或通用解决方案分发物。

重新生成本地 Run：

```bash
python3 ../../../scripts/extract_solution_samples.py \
  samples/_local/originals \
  samples/_local/runs/<run-id> \
  [previous-run-id]
```

实际运行应使用工作区依赖环境中同时包含 `pypdf` 和 `python-docx` 的 Python。
