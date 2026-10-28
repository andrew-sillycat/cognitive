# Gold annotations

人工确认的 Journey 阶段、步骤、意图、关系和结果放在这里，仅供评测程序使用。
Gold 数据不能复制到 `runtime/data/source` 或 `runtime/data/derived`，避免运行时答案泄漏。
Gold 文件必须由 `DatasetManifest(kind=gold)` 管理，并和被评测的 fixture/replay
数据集通过 `source_refs` 绑定；发布报告记录 Gold 的 dataset revision 和摘要，而不把
Gold 内容打进 Context Engine artifact。
