# 零售大师 `sit_retail_master` 数据分析报告

> 分析时间：2026-09-01  
> 访问方式：PostgreSQL `de_read`，只读  
> 目标数据库：`sit_retail_master`  
> 说明：本报告记录上次数据体检结果，不包含密码等凭据。

## 1. 执行摘要

`sit_retail_master` 不是单一知识库，而是一个零售业务应用库，混合保存了门店主数据、客户 CRM、录音转写、SOP 评估、导购教练、学习材料和通知数据。

它适合作为“零售大师知识增强引擎”的 SIT 数据源，但当前不应直接作为生产事实库或训练金标准。首要工作是建立数据血缘、实体规范化、状态机和证据链。

需要特别区分：同一实例中的 `db_cognitive_lake` 可以登录，但当时只有约 8 MB、没有业务表；实际业务数据在 `sit_retail_master`，约 92 MB。

## 2. 数据盘点

| 数据层 | 主要表 | 数量 | 说明 |
|---|---|---:|---|
| 门店与主数据 | `smc_stores`、`smc_salespersons`、`smc_products` | 6 店、33 导购、11 产品 | 组织、人员、车型和价格 |
| 业务事实 | `smc_reception_records`、`smc_sales_records`、`salesperson_targets` | 68、11、187 | 接待、成交、目标 |
| 客户经营 | `customers`、`customer_followup_records` | 2,351、1,455 | 客户画像、意向和跟进 |
| 对话证据 | `recordings`、`recording_segments` | 4,945、1,833 | 音频、转写和分段 |
| 服务评估 | `sop_reports`、`sop_intervention_alerts` | 1,852、408 | SOP 评估和告警 |
| 教练学习 | `work_strategies`、`coach_reports`、`learning_materials` | 2,335、465、919 | 日策略、教练报告、课程材料 |
| 身份通知 | `user_profiles`、`messages` | 24、4,272 | 用户档案和提醒 |

## 3. 关键数据发现

### 3.1 数据是演示/筹备期数据

`smc_files` 中的 8 个导入文件均带有“筹备期数据”或“演示版本”字样，全部显示导入成功、已上架。必须保留环境、来源文件、快照和版本信息，不能将其直接当作生产经营事实。

### 3.2 录音处理链只有部分完成

`recordings` 共 4,945 条：

- 转写完成 3,437 条（约 69.5%）
- 转写失败 1,505 条（约 30.4%）
- 分析完成 1,112 条（约 22.5%）
- SOP 完成 1,000 条（约 20.2%）
- 句子审计完成 3,060 条（约 61.9%）

因此“存在录音”不能等同于“存在可用知识”。

### 3.3 录音分段血缘不完整

`recording_segments` 的 1,833 条记录全部使用 `recording_uuid`，`recording_id` 全部为空；830 个不同 UUID 中只有 237 个能够匹配 `recordings.id`，约 1,596 条分段无法通过当前键回溯到录音主表。

这会影响 SOP 证据定位、时间轴回放、客户关联和训练集构造。

### 3.4 SOP 报告有多种结构

`sop_reports` 共 1,852 条：

- `report_data` 为对象：957 条
- `report_data` 为数组：511 条
- `report_data` 为空：384 条
- 1,771 个不同录音有报告
- 29 个录音存在多份报告，共多出 75 条
- 240 条报告的 `customer_id` 无法匹配客户
- 10 条报告的 `recording_id` 无法匹配录音

对象形态中的 `totalScore` 与表字段 `total_score` 当时一致，但数组和空值形态不能直接作为统一标签。

### 3.5 客户状态存在枚举漂移

意向字段同时使用英文和中文：

- `high / medium / low`：2,297 条
- `高意向 / 中意向 / 低意向`：54 条

`followup_status` 同时出现 `pending`、`done` 和空值；`active_stages` 还混用了“到店、留资、试驾、下定、心愿单、报价洽谈”等不同粒度的状态。

### 3.6 用户关联依赖字符串，且存在孤儿记录

当前数据库没有数据库级外键约束：

- 客户涉及 37 个 `user_id`，其中 16 个无法匹配 `user_profiles`
- 录音涉及 44 个 `user_id`，其中 22 个无法匹配用户档案
- `coach_reports` 有 85 条用户无法匹配
- `work_strategies` 有 1,337 条用户无法匹配，占约 57%

关联结果应显式标记为 `matched`、`ambiguous` 或 `unmatched`，并保存匹配置信度。

### 3.7 静态知识仍不完整

- SOP 规则：32 条，8 个阶段，13 个指标
- SOP 配置：7 条，涉及 3 个门店
- 产品：11 个
- 服务产品：0 个
- 营销活动：2 个
- 产品价格字段存在，但 `selling_points` 全部为空，`store_code` 全部为空

当前可以支撑 SOP 检索、基础车型和价格匹配，但还不能支撑完整的卖点、库存和服务产品推荐。

## 4. 对知识增强引擎的含义

引擎不应把所有 JSON 直接向量化，而应先建立稳定对象：

```text
Store / Salesperson / Product / Offer / SOPVersion
Customer / CustomerJourney / FollowupTask
Recording / Transcript / TranscriptSegment / EvidenceSpan
Observation / Assessment / Recommendation / ActionProposal / Outcome
```

推荐采用：

```text
事件
→ Journey 状态
→ 上下文投影
→ 知识检索与规则判断
→ 带证据的建议
→ 权限与业务 Guard
→ 行动提案/人工确认
→ 执行回执
→ 下一事件
```

第一期最适合实现：

```text
录音
→ 转写
→ 客户需求抽取
→ SOP 证据定位
→ 客户 Journey 更新
→ 下一步跟进建议
```

所有建议都应能回指录音、时间段、SOP 指标、知识版本和规则版本。

## 5. 建议的治理优先级

1. 建立 `recording` 与 `recording_segment` 的规范关联表。
2. 统一 `intent_level`、`followup_status`、`journey_stage` 等枚举，同时保留原始值。
3. 建立 `SourceSnapshot` 和导入文件版本，隔离 SIT/演示数据与生产数据。
4. 将 SOP 报告拆分为阶段、指标、动作、证据和评分对象。
5. 对用户、导购、门店、客户做实体解析，保存匹配置信度。
6. 为每个派生结论保存来源、证据、模型/规则版本和生成时间。
7. 以“证据召回、资格判断、裁决、执行错误、结果成功率”分别评估，不能只看一个总分。

## 6. 结论

`sit_retail_master` 可以作为零售大师知识增强引擎的 SIT 语料和业务对象来源，但它当前更像“应用运行数据 + 演示知识 + 模型产出”的混合库。

最优先的不是扩大 RAG，而是把客户、录音、SOP 评估和跟进动作串成可回放的 Journey 证据链。完成这一步后，才能可靠地回答：当前客户处于什么阶段、导购做了什么、缺了什么、为什么建议下一步动作，以及这个建议是否真的产生了结果。
