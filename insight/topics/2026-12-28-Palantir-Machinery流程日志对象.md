# Palantir Machinery 流程日志对象：一条记录代表什么

> 2026-12-28 · 查阅 Palantir Foundry 官方公开文档，未在厂商租户实测。相关研究：[Agent 与业务执行边界](2026-12-28-Palantir-Agent与业务执行边界.md)。授信例子为虚构数据。

**一条日志记录一个业务对象的某个状态属性发生的一次变化。** [流程对象](https://www.palantir.com/docs/foundry/machinery/connect-data#process-objects)回答“申请现在在哪一步”，[日志对象][log]回答“哪笔申请何时从哪一步走到哪一步”。[每个日志对象类型只跟踪一个属性](https://www.palantir.com/docs/foundry/machinery/core-concepts#process-log)，所以一笔申请可有多条日志，条数取决于发生了多少次状态变化。

## 定义和数据分别放在哪里

假设给 `CreditApplication.status` 配置一种 `CreditApplicationStatusLog`。100 万笔申请平均各变更 10 次，就有 1,000 万个日志对象，仍然只有一个日志类型。下表按 [Machinery 标准安装][log] 和 [Foundry 本体后端架构][backend] 区分职责，示例名称不是产品预置类型。

| 内容 | 位置 | 例子 |
|---|---|---|
| 类型定义 | 本体元数据服务（OMS）管理对象类型、字段与关联类型 | 一种日志类型，按 `Process ID` 关联申请 |
| 变更来源 | 外部变更数据集，或在 Foundry 中把对象编辑历史物化成的数据集 | `C-17` 在 09:30 进入待补件 |
| 可查询的日志实例 | Pipeline Builder 算出迁移明细；在 Object Storage v2 架构中，Funnel 把数据索引到对象数据库 | `L-22` 是一次具体迁移，有独立主键 |
| 查询 | 对象集服务（OSS）负责检索、过滤和聚合 | 查一笔申请的历史，或统计各环节耗时 |

在安装时选择的文件夹里可以找到部署的流程日志资源。文件夹是资源的管理位置，不能据此推断具体的数据库引擎、磁盘布局或统一的历史保留期限。

## 日志对象的字段（官方）

下表沿用 [Log objects][log] 的属性标签和类型，供映射时核对。

| 属性 | 类型 | 要求 | 含义 |
|---|---|---|---|
| Log ID | `string` | 必填 | 日志对象主键，唯一标识这一次变化 |
| Process ID | `string` | 必填 | 被跟踪的流程对象主键，用于建立本体关联；多条日志可指向同一对象 |
| Old state | `string` | 必填 | 离开的状态 |
| New state | `string` | 必填 | 进入的状态 |
| Timestamp | `timestamp` | 必填 | 进入新状态的时刻 |
| isLatest | `boolean` | 可选 | 是否为该流程对象的最新一条日志 |
| Duration | `long` | 可选 | 在旧状态停留的毫秒数 |
| Path | `string` | 可选 | 截至本次、含新状态的历次状态列表，须序列化为 JSON 字符串 |
| Action type RID | `string` | 可选 | 引起变化的动作类型标识；外部变更通常为 `NULL` |
| Owning RID | `string` | 可选 | 发起动作的应用标识，不是操作人；外部变更为 `NULL` |

## 授信申请补件（自拟示例）

申请 `C-17` 在 09:00 进入“已提交”。以下截取同日其后的三次变更，时间仅显示时分。

| Log ID | Process ID | Old state | New state | Timestamp | Duration（毫秒） | isLatest |
|---|---|---|---|---|---:|---|
| L-21 | C-17 | 已提交 | 审核中 | 09:10 | 600000 | false |
| L-22 | C-17 | 审核中 | 待补件 | 09:30 | 1200000 | false |
| L-23 | C-17 | 待补件 | 审核中 | 10:15 | 2700000 | true |

只看申请，10:15 的状态是“审核中”。看日志才知道这是第二次进入审核，刚结束的 **45 分钟是等补件的时间**。用申请号，甚至用“申请号 + 新状态”当日志主键，都会把 `L-21` 和 `L-23` 混为一条。只改授信金额而审批状态不变，也不算这个属性的一次迁移。

## 怎样接入（官方）

1. **选对象和属性。** 从主工具箱或流程容器打开[本体配置面板](https://www.palantir.com/docs/foundry/machinery/connect-data)，先选流程对象类型，再选一个[取值可枚举的字符串状态属性](https://www.palantir.com/docs/foundry/machinery/core-concepts#state)。
2. **选变更来源。** 标准[安装向导](https://www.palantir.com/docs/resources/foundry/machinery/install-object-log-type.png?width=350)可选外部变更表、平台编辑历史，或两者同时使用。
   - [外部变更表][log]必填 `processId: string`、`state: string`（新状态）、`timestamp: timestamp`。可选 `isDeleted: boolean`，最新记录为 `true` 时该对象不在本体中显示。这里无需提供完整日志结构，Machinery 可[推导旧状态、停留时长和路径](https://www.palantir.com/docs/foundry/machinery/core-concepts#process-log)。
   - [平台编辑][log]需启用流程对象的编辑历史，Machinery 自动生成编辑历史的物化数据集。多数据源或启用行级权限的对象类型目前不支持这条追踪路径。
3. **安装或手动映射。** [标准安装][log]通过 Marketplace 部署 Pipeline Builder 管道、日志对象类型及其到流程对象的关联。首次构建和索引完成后可用；后续源数据变更触发构建，通常滞后 2 至 5 分钟。已有符合最低字段要求的自定义日志类型可手动映射；实时更新需自行维护。

**两个容易混淆的选择。** [流程挖掘](https://www.palantir.com/docs/foundry/machinery/process-mining#settings)可以只选流程对象、只选日志对象或两者一起选；只选流程对象只能挖掘最新状态，无法还原补件往返。另一个常见误区是把流程日志当作 [Action Log](https://www.palantir.com/docs/foundry/action-types/action-log#action-log-ontology)：启用后，一次成功提交的动作即使修改多个对象也只生成一条动作日志，计数单位与状态迁移不同。

## 数据量大时会怎样

- **存储成本。** [本体容量说明](https://www.palantir.com/docs/foundry/ontologies/volume-usage)按索引占用衡量，受对象数、属性数和属性长度等影响，可能大于源数据集。在 Resource Management 可查看对象及关联用量。[OSv2][backend] 默认支持增量索引，文档描述的单类型索引规模达数百亿级，不是单次查询或绘图能力承诺。
- **统计口径。** [Machinery 监控组件](https://www.palantir.com/docs/foundry/machinery/analyze-and-monitor#process-conformance-filtering)默认只对符合流程定义的实例计算指标。图中任一日志类型超过 100 万个对象时，组件关闭这项过滤，指标与输出对象集覆盖全部输入。这个数字不是日志保存上限。
- **空间估算（推导）。** 可选的 `Path` 若每行都重复保存从初始状态起的完整路径，发生 100 次迁移的对象会累计保存 `2 + 3 + ... + 101 = 5,150` 个状态值。长期反复补件时，路径的总长度可能比记录条数增长快得多。实际空间还受编码和索引影响。

**对 Cognitive 的建议。** 审批时读取权威对象的当前状态和版本。对已经生效的变更保留可追溯事件，从中生成精简的状态迁移明细，按案卷查时间线、按时间段汇总耗时。原件和模型会话单独保存，按需引用。验收时让一笔申请两次进入审核，并暂缓更新分析数据：业务操作应以最新状态为准，历史补齐后能算出 45 分钟的补件等待时间。

[log]: https://www.palantir.com/docs/foundry/machinery/connect-data#log-objects
[backend]: https://www.palantir.com/docs/foundry/object-backend/overview
