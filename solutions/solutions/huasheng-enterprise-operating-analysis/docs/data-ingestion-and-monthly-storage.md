# 数据接入与月度存储规则

## 1. 接入方式

API、Excel 和 BI 都是数据接入方式，不改变本体。三者统一形成 `SourceReceipt` 和不可变 `DataSnapshot`，再经过质量校验、字段映射和事实审核。

第一阶段使用受控 Excel 上传快速启动；数仓和 CRM/ERP API 接入后，只替换 `DataSource` 的 adapter，不改变对象、指标、Journey 或报告逻辑。

## 2. 月度数据目录

每个数据集按业务期间分区，接收时间单独记录：

```text
object://cognitive-raw/
  {tenant_id}/{source_id}/{dataset_id}/
  {period}/{revision}/{content_sha256}
```

例如：

```text
tenant-huasheng/controlled-excel-upload/metric-facts/
2026-09/r02/sha256-...xlsx
```

`period` 表示数据属于哪个月，`received_at` 表示什么时候上传或拉取，不能混用。

## 3. 上传规则

- 文件名：`{dataset_id}_{period}_{revision}.{ext}`。
- 一个文件只允许一个业务期间。
- 同一个文件内容哈希不能重复导入。
- 缺少期间、模板版本不匹配、必填列缺失或数值无法解析时进入隔离区。
- 上传文件永不覆盖，修订通过新 revision 追加。
- 原始文件保留，标准化记录和本体事实分别保存。

## 4. 月度生命周期

```text
uploaded
  → staged
  → quality_checked
  → mapped
  → awaiting_review
  → verified
  → period_released
  → superseded（出现修订时）
```

月度关闭以 `tenant_id + dataset_id + period` 为键。关闭后生成 `PeriodRelease`，绑定快照、映射版本、质量结果和事实版本。后续发现错误时重新生成 revision，并通过 `supersedes` 指向旧发布，不修改历史发布。

## 5. 三类数据的发布权限

| 来源 | 默认状态 | 是否可直接进入正式事实 |
|---|---|---|
| 数仓权威表 | verified candidate | 通过质量门禁后可以进入审核或按授权自动发布 |
| Excel 上传 | candidate | 必须人工审核 |
| BI 查询结果 | derived | 只生成查询快照，不能覆盖权威事实 |

华胜的 H1 样例数据仍属于结构验证数据。接入正式数仓后，要为每个指标绑定来源字段、口径版本、期间、单位、快照和证据回执。
