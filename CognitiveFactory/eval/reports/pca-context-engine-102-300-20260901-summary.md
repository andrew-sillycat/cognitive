# PCA ContextEngine：EventRouting 102 / 300 案测试验证

测试日期：2026-09-01

## 运行绑定

- Engine artifact：`artifact:pca-context-engine:2026-09-01.3:05785b1e52a02ad3`
- Artifact digest：`05785b1e52a02ad377f8336905b64bbe0cd460046d9a6d09e598c4b686258afc`
- Runtime bundle：`pca-runtime/2026-09-01.3`
- Runtime bundle SHA-256：`a59b5b490ff6fbe635d04823b9945bf6cd19b9967b05755d139255d011879455`
- Procedure qualifier：`shadow`（只记录观察，不改变最终裁决）
- 模型：Sensenova-compatible endpoint / `deepseek-v4-flash`
- 输入边界：只把 EventRouting source cases 注入运行时；provisional Gold 留在运行时之外。

这里的分数是本次 live-model 的 provisional evaluation，不等同于生产准确率。事实快照冻结了抽取输入；后续 LLM 裁决仍可能受模型非确定性影响。

## 结果汇总

| 测试集 | 案件执行 | 可评分分母 | 主办准确率 | 协办准确率 | 整体准确率 | 复核 | 候选数 | 闭合证明 | Token |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 102 | 102/102，0 错误 | 81 | 72/81（88.89%） | 27/81（33.33%） | 26/81（32.10%） | 74 | 13,406 | 4 | 8,921,601 |
| 300 | 300/300，0 错误 | 299 | 157/299（52.51%） | 100/299（33.44%） | 53/299（17.73%） | 196 | 23,690 | 9 | 14,790,278 |

“可评分分母”小于案件总数，是因为对应 provisional Gold 不覆盖全部案件：102 有 21 案不可评分，300 有 1 案不可评分；不可评分案件仍完成运行并计入契约/执行统计。

## 契约与运行指标

- 102：RoutingCase contract 102/102 有效；候选中主办可资格化 906、协办可资格化 612；责任证明 8 条，其中闭合 4 条。
- 300：RoutingCase contract 300/300 有效；候选中主办可资格化 1,874、协办可资格化 598；责任证明 10 条，其中闭合 9 条。
- 两个测试集的 `catalog_injected_into_prompt` 均为 `false`，程序目录没有作为隐藏答案注入 Prompt。
- 两个测试集的评测门均为 `evaluation_gate=true`，attestation 均绑定同一 artifact 和 runtime bundle。

300 案原始两个分片有 10 个抽取层异常（模型输出超长、超时或连接读不完整）。这些案件均用 runner 预留的 `direct_work_item` 长案重试成功，并在合并报告中记录为 `retry_overwrite_cases=10`；原始分片报告保留失败记录，便于追溯。

## 产物

- [102 合并评测报告](./pca-context-engine-102-20260901-merged.json)
- [102 attestation](./pca-context-engine-102-20260901-merged-attestation.json)
- [300 合并评测报告](./pca-context-engine-300-20260901-merged.json)
- [300 attestation](./pca-context-engine-300-20260901-merged-attestation.json)
- [Runtime/Artifact 绑定文件](../../runtime/artifacts/pca-context-engine/2026-09-01.3/05785b1e52a02ad377f8336905b64bbe0cd460046d9a6d09e598c4b686258afc.json)

单元回归：`80 passed in 0.85s`。
