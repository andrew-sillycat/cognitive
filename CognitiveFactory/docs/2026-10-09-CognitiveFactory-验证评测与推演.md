# CognitiveFactory｜验证评测与推演

## 模块定位

验证评测与推演是 CognitiveFactory 的质量控制面，负责回答三个问题：当前方案结构是否有效、规则在已知案例上是否正确、候选变更在假设或真实样本下会带来什么变化。所有结果都绑定方案版本、数据集版本和内容摘要，验证过程保持只读，不修改生产 Release，也不执行 Action。

## 能力边界

| 能力 | 输入 | 输出 |
| --- | --- | --- |
| 结构校验 | 工作区 draft、企业快照、候选定义 | 引用、来源、闭包和约束检查 |
| 规则评测 | Dataset 或人工 `FactoryValidationCase` | 通过、失败、待复核及逐案例详情 |
| 模拟试跑 | 沙箱版本、输入事实、Journey/Logic | 只读步骤、状态和证据 |
| What-if 推演 | 基线事实、假设事实、候选版本 | 基线/假设对比、变化原因 |
| 基线快照 | 不可变 Release、固定输入样本 | shadow run 记录、差异和摘要 |
| 结果比较 | baseline 与 candidate | changed 字段、阈值判断和反馈项 |
| 回归测试 | Golden Dataset、失败案例 | 可重放的回归结果和门禁状态 |

## 统一验证上下文

一次验证至少记录以下字段：

- `workspace_id`、`revision`、`draft_digest`
- `mode`：`eval`、`simulation` 或 `what-if`
- `dataset_id`、`dataset_revision`、`dataset_digest`（若使用数据集）
- `checked_at`、`read_only`
- 结构检查 `checks`、步骤 `steps`、比较 `comparisons`
- 规则评测 `evaluation.total/passed/failed/review`

数据集采用不可变批次引用。没有外部数据集时，可在项目空间保存人工案例；重复案例 ID 会确定性更新，单案例最多 100 个事实，项目最多 1000 条人工案例。

## 三种运行模式

### 评测验证（Eval）

对选定 Dataset 或人工案例逐条执行规则 dry-run，并比较 `expected_status` 与实际状态。结果分为 `passed`、`failed`、`review`，失败案例保留 `case_id`、`logic_id`、期望值、实际值和详情，支持后续回归。

### 模拟试跑（Simulation）

在沙箱中按只读步骤检查 Journey、Logic、工具计划和外部写入边界。Action 只生成计划，不批准、不执行；每个步骤记录 `planned/passed/unmatched/review/warning` 等状态及证据。

### What-if 推演

以当前基线事实运行一次，再叠加假设事实运行一次，按稳定的比较键输出 `before`、`after`、`changed` 和变化原因。该模式用于评估阈值、状态、责任归属和 Journey 分支变化，不改变 draft 或 active release。

## 基线与 Shadow Run

Shadow Run 将同一个输入分别交给两个已发布的不可变 Release，记录两次运行的 digest、run ID、证据和差异。批量模式限制为最多 100 个去重输入、总大小 512 KiB；可配置最大变化比例和最大变化样本数。超过阈值时创建候选反馈项，仍不自动部署或修改 Release。

## 门禁与回归

验证通过条件由结构检查、数据集锁定状态和评测结果共同决定：无效引用、缺失来源、失败规则或超过 Shadow 阈值的候选不得生成交付包。通过的结果应冻结为基线快照；后续每次语义变更都使用同一数据集和 Golden Case 重放，并保留失败切片、差异和证据链接。

## 界面与实现映射

- 后端验证服务：`/Users/andredw/workspace/cognitive/backend/cognitive/factory_validation.go`
- 后端 Shadow Run：`/Users/andredw/workspace/cognitive/backend/cognitive/factory_shadow_run.go`
- 验证中心界面：`/Users/andredw/workspace/cognitive/cognitive-app/apps/web-pc/src/features/cognitive/views/ValidationCenterView.vue`
- 仓库测试：`eval/tests`、`tests/test_pca_eval_gates.py`、`tests/test_pca_ab_compare.py`
- 行业评测资产：`runtime/data/industries/*/eval`

验证中心的核心交互是“选择项目 → 锁定数据集版本 → 选择模式 → 运行只读检查 → 查看逐项结果 → 固化基线或修复失败案例”。
