---
title: Ontology + AIP 产品架构：数据虚拟化、事件处理与可回放推理
status: Draft
date: 2026-08-15
---

# Ontology + AIP 产品架构：数据虚拟化、事件处理与可回放推理

企业 AI 项目最容易被低估的部分，是数据访问和状态管理。模型调用只占执行链的一小段：系统还要决定从哪里读数据、读哪个时间点的数据、按哪个本体版本解释、哪些事件可以触发判断，以及哪些结果可以改变生产状态。

以制造业为例。一批轴承的硬度检测不合格，企业希望回答四个问题：

1. 这批轴承在不同系统中是不是同一批物料？
2. 它进入了哪些工单、成品、订单和客户？
3. 这是一次抽检异常，还是供应商批次性缺陷？
4. 应该隔离、返工、召回，还是只发出预警？

数据湖可以保存 MES、ERP、PLM、质检、供应商和设备系统的数据，但它本身不提供跨系统身份、事件顺序和动作权限。系统需要一套同时描述对象、事实、判断和动作的语义契约，运行时还要有数据虚拟化、事件处理、图查询和状态回放能力。

本文把 Ontology + AIP 看作一组可执行的技术组件：Ontology 保存语义类型和关系，数据虚拟化层负责取数，CEP 负责从事件流形成状态，图查询负责多跳路径，推演引擎负责在隔离状态上重放规则，AIP 负责把这些能力暴露给 Agent 和业务应用。

## 一、数据融合架构：五种集成路径共同工作

企业数据进入 Ontology 之前，首先面对的是物理访问问题。关系库、文件、业务 API、消息流和时序数据不能只靠一种管道处理。数据虚拟化、数据集成、批量集成、API 集成和消息集成分别解决不同的时效、复制和一致性要求。

图 1 展示五条集成路径如何汇入统一的语义与治理平面：

```text
┌──────────────────────────── 企业数据源 ────────────────────────────┐
│  ERP / MES / CRM  │ 数据仓库 │ 文件与对象存储 │ 业务 API │ CDC / 消息总线 │
└──────────┬────────┴────┬────┴──────┬────────┴────┬────┴──────┬──────┘
           │             │           │             │           │
┌──────────▼─────────────▼───────────▼─────────────▼───────────▼──────┐
│                         融合集成平面                               │
│                                                                    │
│  数据虚拟化      联邦查询、谓词下推、查询时 Join、不复制源数据      │
│  数据集成        ETL / ELT、CDC 同步、清洗、质量校验、持续物化      │
│  批量集成        文件交换、定时抽取、全量快照、大批量回灌           │
│  API 集成        同步查询、业务服务调用、超时、限流、熔断           │
│  消息集成        业务事件、异步解耦、分区顺序、重试、事件回放       │
└──────────┬─────────────┬───────────┬─────────────┬───────────┬──────┘
           │             │           │             │           │
           └─────────────┴───────────┼─────────────┴───────────┘
                                     ▼
┌────────────────────────── 语义与治理平面 ──────────────────────────┐
│ SourceBinding │ Mapping │ Identity Resolution │ Policy │ Snapshot │
│ TBox / ABox   │ Provenance │ Quality State     │ Schema Revision  │
└──────────────────────────────────┬──────────────────────────────────┘
                                   ▼
┌──────────────────────────── 执行与消费层 ──────────────────────────┐
│ OAG 查询 │ 多跳图查询 │ CEP │ Logic │ 推演模拟 │ Action Gateway │
└────────────────────────────────────────────────────────────────────┘
```

五条路径汇聚到同一个语义与治理平面，但不会被改造成同一种物理机制。它们的输入输出关系如下：

| 集成方式 | 是否复制数据 | 典型时效 | 主要产物 | 适用场景 |
|---|---:|---|---|---|
| 数据虚拟化 | 否 | 查询时 | 虚拟对象视图、临时结果 | 跨库查询、敏感数据原地访问 |
| 数据集成 | 是 | 秒级到小时级 | 标准化表、物化 ABox、增量投影 | 高频查询、持续质量治理 |
| 批量集成 | 是 | 小时级到天级 | ResourceSnapshot、批量候选事实 | 文件、历史回灌、评测与审计 |
| API 集成 | 视调用而定 | 毫秒到秒级 | 同步业务响应、Action 回执 | 在线查询、交易和业务动作 |
| 消息集成 | 事件副本 | 毫秒到秒级 | Event Log、Derived Event | 状态变化、CEP、异步协作 |

产品需要同时支持这五类集成，因为“是否复制”“延迟要求”“一致性”和“能否回放”无法由一个引擎同时做到最好。源数据访问策略应由场景选择：能联邦查询就不急于复制，需要稳定重算就生成快照，需要持续低延迟就物化，需要响应状态变化就接入事件流。

### 1. 数据不能简单地全部搬到一个地方

制造数据有不同的物理特征：

| 数据 | 特征 | 全量搬运的问题 |
|---|---|---|
| MES / ERP 表 | 结构化、持续变化 | 复制延迟、主数据漂移 |
| SCADA 时序 | 体量大、实时性强 | 存储成本和网络压力 |
| 质检图像 | 二进制、保留周期长 | 数据驻留和权限复杂 |
| PLM 图纸 | 版本严格、敏感 | 复制后难以保证版本一致 |
| 供应商文件 | 格式不稳定 | 解析失败和证据丢失 |

因此，第一项产品选择是建立**数据虚拟化层**。源数据继续留在原系统，平台登记连接器、字段映射、访问策略、快照索引和证据引用；对稳定计算、脱敏或低延迟查询，再生成物化投影。

联邦访问会带来网络延迟、源系统不可用和跨库一致性问题。平台需要明确三种读取方式：

```text
实时读取       适合低延迟、可容忍源端变化的查询
快照读取       适合推理、评测和审计
物化投影       适合高频查询、报表和脱敏数据服务
```

### 2. 数据虚拟化的执行路径

数据虚拟化不能简化成把不同数据库接到一个 API 后面。一次语义查询至少经过以下步骤：

```text
业务查询
  → TBox 解析与类型检查
  → 语义查询编译器
  → 逻辑执行计划
  → 连接器适配与谓词下推
  → 权限过滤 / 脱敏投影
  → 对象身份合并
  → 结果与证据返回
```

例如“查找近 30 天内出现硬度异常、且已经装配进已发货产品的批次”，编译器需要把 `Batch`、`Inspection`、`WorkOrder`、`Product` 和 `Shipment` 之间的关系展开，再把时间条件尽可能下推到质检库和订单库。跨库 Join 无法下推时，执行器要选择锚点表、限制候选集，并把中间结果放进短期缓存或临时列存。

连接器至少要声明四类能力：

```yaml
connector:
  source: mes-production
  capabilities:
    predicate_pushdown: [id, status, occurred_at]
    projection_pushdown: true
    snapshot_read: true
    change_stream: false
  consistency: read_committed
```

查询计划还要记录实际使用了哪些来源版本。源系统在查询中途发生变化时，平台只能保证“读取到的结果符合声明的读取级别”，不能凭连接器自动获得全局一致快照。需要可重放的任务时，必须先生成 `ResourceSnapshot`，再基于快照查询。

### 3. 物理字段不能代表业务对象

同一批轴承可能在三个系统中有三个编号：

```text
MES             LOT_20260801_A
质检系统         2026080100327
供应商对账单      V-AX-0801-32
```

数据库只能告诉我们这些值不同，不能告诉我们它们是否指向同一个批次。身份解析需要规则、来源优先级、人工确认和历史证据。SQL 条件和向量相似度都只能提供候选，不能单独承担身份裁决。

### 4. 读取和改变的风险不同

查询一个错误的供应商名称，通常可以重新查询；错误地召回一批产品，代价完全不同。

因此，产品必须把“读取对象”和“改变状态”拆成两条路径：

```text
读取：语义查询 → 快照 → 结果和证据
改变：动作意图 → 权限 / 前置条件 / 审批 → 状态变更
```

这构成 AIP 采用本体的第一性原因：本体把业务语义和动作风险写成运行时可以检查的约束。

## 二、本体到底解决什么问题

### 2.1 TBox、ABox 和 Mapping

企业知识系统至少要分开三类东西：

```text
TBox       业务世界允许有什么结构
ABox       现实世界在某个时间点有哪些事实
Mapping    外部数据如何映射到 TBox，并产生候选 ABox
```

以项目为例：

```yaml
entity: Project
properties:
  - name: project_id
    type: identifier
  - name: planned_finish_date
    type: date
  - name: status
    type: enum
    values: [进行中, 已完工, 已暂停]
relations:
  - name: managed_by
    target: Organization
    cardinality: one
```

这段定义没有告诉我们某个具体项目的日期，它只是规定“项目是什么”。某条数据库记录经过 Mapping、身份解析和事实裁决后，才会形成 ABox 实例：

```yaml
instance: Project:P-2026-001
values:
  planned_finish_date: 2026-07-01
  status: 进行中
provenance:
  source: mes.project$row=128
  observed_at: 2026-08-15T09:00:00+08:00
```

### 2.2 本体的运行定义

把本体理解成“对象和关系画布”仍然不够。对象和关系提供查询骨架，Logic 和 Action 负责判断口径与状态变更约束。

企业需要至少五类定义：

| 定义 | 解决的问题 |
|---|---|
| Entity / Object | 世界里有什么对象 |
| Property | 对象有哪些特征，值的类型是什么 |
| Relation | 对象之间有什么业务关系 |
| Logic | 什么条件下得出什么判断 |
| Action | 允许怎样改变对象状态 |

Logic 和 Action 是否放入本体，有不同的工程做法。它们不一定必须与 Entity 存在同一张物理表，但必须引用同一个语义版本、同一套对象和关系定义，否则“判断”和“行动”会逐渐脱离业务世界。

### 2.3 本体的价值和边界

本体可以让“批次—装配进→工单—产出→成品—发货给→客户”成为统一关系路径，减少每个应用重复写 Join 和业务解释。

但它不能消灭三类复杂性：

- 源系统之间的身份不一致；
- 业务口径变化和历史版本兼容；
- 多源事实冲突和证据质量不确定。

本体的产品价值体现在契约化：身份、关系、口径和证据都能被复用、审查和版本化。源系统差异、历史兼容和事实冲突仍然存在，只是被放进了可管理的结构中。

## 三、数据如何进入本体：从来源到候选事实

### 3.1 SourceBinding：登记来源并固定映射

每个数据源至少要登记：

```yaml
source_binding:
  id: binding-mes-project@3
  source: mes-production
  dataset: project
  owner: manufacturing-data-team
  access_policy: policy:mes-read@5
  fields:
    project_code: Project.project_id
    finish_plan: Project.planned_finish_date
```

这里的字段绑定是候选映射的起点，不能直接视为事实。平台要保留 `source_binding` 的版本，因为字段含义、来源系统和业务口径都会变化。

### 3.2 Snapshot：推理不能依赖“当前最新值”

一次推理、评测或 What-if 必须固定输入：

```yaml
snapshot:
  id: snapshot-quality-20260815-0900
  tbox_revision: ontology-manufacturing@2.1
  source_releases:
    - mes@scn-1882
    - inspection@20260815
    - supplier-docs@20260814
  valid_at: 2026-08-15T09:00:00+08:00
  checksum: sha256:...
```

快照可以是多个物理存储的联合清单，不要求复制所有原始数据。关键是重跑时能够复原当时的输入范围。

### 3.3 Candidate：模型输出必须先是候选

图像模型识别出裂纹，文档模型抽取出公差，实体匹配模型判断两个编号可能属于同一批次。这些结果都只是候选：

```yaml
candidate:
  id: candidate-001
  target_type: Batch
  proposed_key: Batch:2026080100327
  values:
    hardness_result: below_limit
  confidence: 0.88
  evidence_refs:
    - image:inspection-001#crop=2
  state: pending_review
```

候选事实至少经过以下状态：

```text
extracted
  → schema_validated
  → identity_resolved
  → conflict_checked
  → accepted / rejected / needs_review
```

只有 `accepted` 的候选才可以写入权威 ABox。模型可以提高召回率，不能决定事实的最终状态。

### 3.4 为什么“规则确认一次、后续复用”成立

逐条人工确认会让高吞吐数据无法处理；完全自动入库会让错误身份和错误映射污染整个知识库。

可行的折中是确认映射规则，再对异常行进行人工复核：

```text
第一次：人工确认“MES 这类批次记录如何映射到 Batch”
后续：按规则执行 + 哈希幂等 + 异常样本送审
```

这个设计有前提：源结构稳定、规则版本可追溯、异常分布可观测。一旦字段类型变化、主键变化或冲突率超过阈值，规则必须自动降级为 `needs_review`，不能继续静默复用。

## 四、存储设计：统一对象身份，接受物理异构

### 4.1 多引擎存储的职责分工

图数据库适合关系遍历，时序数据库适合高频观测，对象存储适合原文和图片，关系库适合事务与索引。强行统一物理存储，通常意味着牺牲其中一类能力。

更实际的架构是：

```text
Object Registry       对象身份、属性索引、生命周期
Graph Store            关系和路径查询
Time-series Store     设备和指标观测
Object Store           原文、图片、音视频和证据
Vector Index           语义召回索引
```

上层统一 `object_id`、语义类型、权限和证据引用；物理存储仍由各自的引擎负责。

### 4.2 多模态属性如何挂到对象上

“对象属性支持多模态”不能理解为把图片二进制塞进对象表。正确做法是让属性保存类型、值引用和证据：

```yaml
property_observation:
  object_id: Batch:2026080100327
  property: hardness_result
  value:
    type: enum
    value: below_limit
  evidence:
    - uri: image:inspection-001
      locator: crop=2
      modality: image
  observed_at: 2026-08-14T16:20:00+08:00
  quality_state: candidate
```

时空属性同理：

```yaml
property: vibration_observation
value:
  series_ref: ts://bearing/line-03/bearing-12
  coordinate_ref: geo:factory-a/line-03
  time_range: [2026-08-14T16:00:00, 2026-08-14T17:00:00]
```

对象保存语义引用，物理内容留在合适的存储里。优势是对象视图统一，代价是查询服务必须处理跨存储一致性和权限投影。

### 4.3 事实和推断必须分开存

“质检报告记录硬度 58 HRC”是观测事实；“这批轴承属于批次性缺陷”是 Logic 或模型产生的判断；“建议召回”是行动建议。

至少要有三个状态空间：

```text
Observed Fact       有来源的观测
Derived Result      根据规则或模型计算的结果
Proposed Action     尚未执行的建议
```

把三者都写进一个 `status` 字段，后续一定会出现“建议被当成事实”的污染。

## 五、知识工程：本体作为版本化运行契约

### 5.1 建模入口应该做什么

本体工作台不应该先让用户填几十个元数据字段。它应该围绕一个业务对象完成最小闭环：

```text
对象：批次
  ├─ 属性：批次号、供应商、检验状态
  ├─ 关系：装配进工单、来自供应商
  ├─ Logic：批次性缺陷判定
  ├─ Action：隔离、返工、召回建议
  └─ 证据：哪些制度、记录和样例支持该定义
```

业务专家通常围绕一个对象判断“它是什么、和谁有关、能做什么”。内部可以拆成不同 Definition 表和接口，前端工作面应保留对象上下文。

### 5.2 AI 辅助建模为什么只能产草案

面对大量表、制度和历史文档，纯人工建模成本过高；但模型会把同义词、历史字段和临时概念误认为正式对象。

因此 AI 建模应输出：

- 候选对象和关系；
- 术语归一建议；
- 可能的身份键；
- 来源证据片段；
- 与现有定义的冲突。

草案不能直接发布 TBox。发布仍要经过：

```text
AI 草案 → 结构校验 → 影响分析 → 人工审核 → 新版本发布
```

人工审核承担实际的兼容性检查。删除一个关系、改变一个枚举值或修改身份规则，都可能改变 Agent 的查询结果和 Action 前置条件。

### 5.3 版本为什么必须不可变

如果本体定义可以原地修改，历史报告就无法解释：当时的“高风险”到底依据什么定义？

因此每个运行必须绑定：

```text
tbox_revision
mapping_revision
logic_revision
action_revision
snapshot_id
```

当前版本可以有别名，但历史运行只引用不可变的 revision。版本升级应生成新 revision，完成影响分析，再重新编译查询和动作契约。

## 六、Logic 与 Action：为什么本体要连接判断和行动

### 6.1 Logic 解决口径一致性

“批次性缺陷”可以由抽检比例、缺陷类型、供应商历史和时间窗口共同决定。如果每个 Agent 在 Prompt 中各自描述这条规则，最后会得到多个口径。

Logic 应该是独立的、版本化的、可测试的：

```yaml
logic: batch-defect
inputs:
  - Batch.inspection_results
  - Supplier.defect_history
  - Batch.received_at
rule:
  defect_rate >= 0.05
  and same_failure_mode == true
output:
  classification: batch_defect
  reason_codes: [rate_over_limit, repeated_mode]
```

确定性计算不需要模型。模型适合做文本抽取、图像判断和证据归纳，但结果必须进入 Logic 的输入槽，并带置信度和证据定位。

### 6.2 Action 的副作用和责任边界

Action 必须声明：

```yaml
action: isolate-batch
inputs:
  batch_id: Batch.id
  reason: EvidenceBackedText
preconditions:
  - Batch.quality_state == candidate_or_verified
  - caller.can: quality-isolation-write
effects:
  - Batch.operational_state = isolated
side_effects:
  - notify: production-control
idempotency: required
approval: quality-manager
```

隔离在制品、修改工艺参数、召回产品的风险等级不同，不能都暴露为一个 `run_tool`。产品上应根据风险决定：自动执行、待批执行、只生成建议或完全禁止。

### 6.3 CEP：从事件流形成可计算状态

CEP（Complex Event Processing）处理的是事件序列和时间窗口。它把“某次质检结果”变成可供 Logic 消费的状态，例如：同一供应商在 24 小时内有三个批次出现同一种缺陷，或者设备振动在 10 分钟窗口内连续超过阈值。

典型执行路径如下：

```text
Source CDC / Message Bus
  → 事件标准化
  → 按 object_id 分区
  → Watermark 处理乱序
  → Window / Pattern 匹配
  → Keyed State Store 更新状态
  → 产生 Derived Event
  → Logic / Action 前置条件消费
```

CEP 需要一个事件模型，而不能直接把任意数据库变更当作业务事件。事件至少要有对象身份、发生时间、观测时间、来源版本和幂等键。窗口状态要有 TTL 和 checkpoint；状态处理器升级时，旧状态要按 handler revision 迁移或重新计算。

例如批次性缺陷检测可以定义为：

```yaml
pattern: repeated-defect-by-supplier
partition_by: Supplier.id
window:
  type: tumbling
  duration: 24h
match:
  - event: InspectionCompleted
    where: defect_mode != null
aggregate:
  count_distinct: Batch.id
threshold: 3
output: SupplierDefectClusterDetected
```

这类模式适合流处理器执行，不能交给 Agent 在每次对话中临时计算。模型可以解释事件含义，不能替代窗口、去重、乱序和状态恢复机制。

### 6.4 事件回放和状态恢复

事件处理至少需要：

```text
event_id             去重
occurred_at          业务发生时间
observed_at          平台接收时间
source_version       来源版本
snapshot_ref         可回放输入
handler_revision     处理逻辑版本
```

事件日志保留原始事件，状态存储保留 checkpoint，Derived Event 记录输入事件集合和处理器版本。出现误报时，系统可以在同一个 snapshot 上重建窗口状态，比较不同 handler revision 的结果。没有这组信息，所谓实时处理只能得到一个当时的输出，无法说明为什么触发、为什么重复触发，也无法安全升级规则。

## 七、执行技术：OAG、多跳查询、推演与行动

### 7.1 OAG 的查询编译链

Agent 不应直接生成 SQL、Cypher 或跨库 Join。OAG 把 TBox 编译成受约束的业务查询能力：

```text
TBox revision
  → Entity / Relation / Filter Schema
  → 查询计划
  → 存储适配器
  → 权限投影
  → Fact + Evidence 返回
```

查询必须带 `snapshot_id` 或 `as_of`，关系必须来自已发布 TBox，结果必须带事实身份、质量状态和证据引用。

一个查询响应应该像这样：

```json
{
  "items": [
    {
      "id": "Batch:2026080100327",
      "relations": {
        "assembled_into": ["WorkOrder:WO-1098"]
      },
      "evidence_refs": [
        "inspection:20260814-003#record=12"
      ],
      "quality_state": "verified"
    }
  ],
  "snapshot_id": "snapshot-quality-20260815-0900"
}
```

### 7.2 多跳查询如何执行

多跳查询解决的是跨对象的路径问题，例如“找出进入已发货订单的异常批次，并返回对应供应商和质检证据”。它不能依赖模型在文本中拼接多个查询，应该由语义查询编译器生成有边界的图执行计划。

```text
Batch
  ──assembled_into──▶ WorkOrder
  ──produced──▶ Product
  ──shipped_in──▶ Order
  ──supplied_by──▶ Supplier
```

执行器需要处理四个问题：

1. **路径边界**：由 TBox 允许的关系和最大 hop 数限制遍历，避免无限递归。
2. **锚点选择**：优先从选择性最高的条件开始，例如先按异常批次 ID 或时间窗口过滤，再扩展关系。
3. **中间结果控制**：每一跳限制候选数量，必要时把关系过滤下推到图存储或关系库，避免笛卡尔积。
4. **证据随路径传播**：每条边保留来源、版本和质量状态，最终结果能回到具体的关系事实。

图存储可以使用邻接索引和路径缓存；关系数据库可以使用递归 CTE 或预计算闭包表；跨存储场景需要查询编排器拆分计划，再合并对象身份。三种实现的性能和一致性不同，平台不应把某一种数据库当作本体的必然实现。

PageRank、连通分量和社区发现属于批处理图分析，输出的是中心度、分群和结构信号。它们通常运行在独立的 Graph Analytics Worker 上，结果写入带有 `algorithm_revision` 和输入快照的 `DerivedResult`，再由业务 Logic 解释为风险、优先级或候选关系。

### 7.3 Action Gateway 只接受 ActionIntent

Agent 只能提交意图：

```json
{
  "action": "isolate-batch",
  "inputs": {
    "batch_id": "Batch:2026080100327",
    "reason": "批次性缺陷规则命中"
  },
  "evidence_refs": ["inspection:20260814-003#record=12"],
  "idempotency_key": "trace-001/action-01",
  "mode": "propose"
}
```

Gateway 负责输入校验、权限判断、前置条件、幂等、事务和副作用。邮件、消息等外部副作用通过 Outbox 发送，不能和模型的工具重试绑在一起。

### 7.4 推演与模拟：在状态覆盖层运行

What-if 和模拟都需要修改输入状态，但不能直接修改生产 ABox。平台可以采用“基准快照 + Delta Overlay”的实现：基准事实保持只读，干预变量和新增事件写入场景层，查询时由状态解析器合并两层。

```text
Base Snapshot (ABox@2026-08-15)
  + Scenario Delta
      - Batch:... quality_state = isolated
      - Supplier:... defect_rate += 0.02
      - Event: InspectionCompleted@t+1h
  → State Resolver
  → Logic / CEP / Graph Query
  → Scenario Result + Trace
```

不同类型的推演需要不同引擎：

| 类型 | 计算方式 | 适用问题 |
|---|---|---|
| 规则推演 | Logic 重算受影响对象 | 状态改变后哪些条件会命中 |
| 图推演 | 多跳路径和关系增删 | 哪些订单、供应商和工单会被波及 |
| 离散事件模拟 | 按时间顺序重放事件和资源状态 | 延迟、排队、产能变化的影响 |
| 蒙特卡洛模拟 | 对不确定参数重复采样 | 风险区间和概率分布 |

推演运行要固定 `base_snapshot_id`、`tbox_revision`、`logic_revision`、输入变量和随机种子。结果写入 `ScenarioResult`，其中区分假设、计算结果、置信区间和证据；生产 ABox 只在后续人工确认或 Action 执行后发生变化。

### 7.5 Trace 和 ActionLog 的分工

一次运行至少要能回到：

```text
结论
  ← Logic / 模型判断版本
  ← TBox / Mapping 版本
  ← ABox Snapshot
  ← Context / 权限决定
  ← 原始证据
  ← ActionLog / 审批 / 状态变化
```

`Trace` 记录推理过程，`ActionLog` 记录状态变化。临时模型输出可以按 TTL 清理，但成功动作、审批记录、影响对象和证据索引不能被普通日志清理任务删除。

## 八、AIP 的产品形态：技术组件映射为工作面

AIP 的页面数量应由运行时边界决定，界面不按每张 Definition 表各做一个菜单。一个可落地的映射如下：

| 工作面 | 直接调用的技术组件 | 用户看到的结果 |
|---|---|---|
| 对象工作面 | Definition Registry + Schema Compiler | 对象、属性、关系和版本 |
| 数据视图 | OAG + Data Virtualization | 统一对象、来源、快照和证据 |
| 事件中心 | CEP + Event Log + State Store | 告警、模式命中和状态变化 |
| 推演实验 | Scenario Store + State Resolver + Logic/Graph Engine | 假设输入、影响范围和结果 |
| 行动中心 | Action Gateway + Policy + Outbox | 待批动作、执行结果和 ActionLog |

用户看到的是五个工作面，系统内部仍然可以拆成连接器、编译器、存储和执行器。这样既避免把技术服务暴露成菜单，也不会把技术边界藏到一个无法排查的黑盒里。

### 8.1 以领域和对象为工作锚点

从技术上看，Entity、Relation、Logic、Action 都可以有独立的定义表；在工作面上，业务专家通常围绕“批次”或“项目”工作。

所以产品入口应以领域和对象为锚点：

```text
企业本体
  └─ 制造质量
       └─ 批次
            ├─ 属性与证据
            ├─ 关系
            ├─ 判断 Logic
            ├─ 可用 Action
            └─ 变更与版本
```

全局的 Definition Registry 仍然存在，但它是架构师和平台管理员使用的治理入口，不应该成为普通用户的第一屏。

### 8.2 AI 辅助设计应该嵌入工作面

AI 辅助建模最有价值的使用位置，是用户已经选定对象、来源或变更上下文的工作面：

```text
当前对象：批次
当前任务：从质检报告补充属性

AI 建议：
  发现候选属性 hardness_result
  证据：质检报告第 4 页
  冲突：已有 hardness_status 定义
  影响：2 个 Logic、1 个 Action

[采纳为草案] [查看证据] [忽略]
```

这样设计是因为 AI 的建议需要上下文。脱离对象、版本、证据和影响范围的通用聊天，很难形成可审核的工程结果。

### 8.3 场景 Workbench 展示业务闭环

业务用户不需要先理解 TBox、ABox 和 OAG。Workbench 应让他完成：

```text
提出问题
  → 查看对象和证据
  → 查看判断依据
  → 提交或审批动作
  → 查看 ActionLog 和后续结果
```

高级用户可以展开版本、查询计划、权限决定和 Trace；普通用户默认看到业务对象、证据和待处理事项。复杂度保留在系统中，界面按责任层级展开。

## 九、从数据接入到运行时的部署链

以质量追溯为例，生产部署至少包含以下组件：

```text
MES / Inspection / ERP
  → Connector Gateway
  → Snapshot Builder / CDC Consumer
  → Mapping + Candidate Store
  → ABox / Graph / Time-series / Object Store
  → OAG Query Service
  → CEP State Processor
  → Logic / Graph Analytics / Simulation Workers
  → Action Gateway / Outbox
```

组件之间通过版本和事件契约连接。一次运行至少要携带：

```yaml
run_context:
  tbox_revision: ontology-manufacturing@2.1
  mapping_revision: mapping-mes@3
  logic_revision: batch-defect@5
  action_revision: isolate-batch@2
  snapshot_id: snapshot-quality-20260815-0900
  model_revision: model-provider-x@2026-08-01
```

部署时要把“实时路径”和“可重放路径”分开：

```text
实时路径：CDC / Event Bus → CEP → Logic → ActionIntent
回放路径：Snapshot / Event Log → Replay Worker → 同一 Logic revision
```

实时路径追求延迟，回放路径追求确定性。两者共享事件模型和版本信息，不能共用一套没有 checkpoint 的临时内存状态。

每个技术组件都有独立验收：

| 组件 | 验收问题 |
|---|---|
| Connector / Virtualization | 源系统不可用、字段变化和权限拒绝是否可观察 |
| Snapshot Builder | 同一输入清单是否生成相同快照指纹 |
| Mapping / Candidate | 候选事实能否回到来源和证据 |
| Graph / OAG | hop 上限、路径爆炸和权限过滤是否受控 |
| CEP | 乱序、重复、迟到事件和 checkpoint 恢复是否正确 |
| Logic / Simulation | 相同版本和随机种子能否重现结果 |
| Action Gateway | 重试是否幂等，失败是否没有未授权副作用 |
| Release | 版本升级是否产生影响分析和回放结果 |

## 十、这套架构的优势和代价

### 10.1 优势

**语义复用。** 对象和关系定义一次，多个查询、Logic、Action 和 Agent 共享同一口径。

**数据不必集中。** 原文和敏感数据可以留在源系统，平台通过快照、映射和证据引用完成受控使用。

**动作可治理。** Agent 不拥有写权限，所有改变通过 ActionIntent、策略和 ActionLog 进入企业流程。

**结果可重放。** TBox、Mapping、Logic、Snapshot 和模型版本都被固定，问题可以回到当时的输入分析。

**场景可迁移。** 业务能力发布为版本化 Skill，执行端可以是不同模型和不同 Agent 环境。

### 10.2 代价

**建模成本。** 企业必须处理对象身份、关系语义、术语口径和生命周期，不能把这些决定推给模型。

**版本成本。** TBox、Mapping、Logic 和 Action 不能原地覆盖，需要发布、兼容性检查和历史保留。

**运行成本。** 快照、权限投影、跨存储查询和 Trace 会增加延迟和存储费用。

**适配成本。** 每接入一种 Claw，都要验证工具 Schema、ActionIntent、Trace 和一致性结果。

**治理成本。** 高风险 Action 要求审批，低置信度事实要复核，系统不会像一个没有边界的脚本那样“马上给答案”。

这些代价来自企业系统的责任要求。只做模型接入，会把成本转移到错误数据、错误动作和事后追责上。

## 十一、结语：产品选择应从责任和可重放性出发

Ontology + AIP 由语义定义、数据访问、事件处理、推演计算和动作执行几部分组成，模型只是其中一个可替换的判断组件。企业数据也不需要全部搬到一个新平台。

它的核心是建立一条受约束的转换链：

```text
外部数据
  → Mapping 产生候选
  → 事实裁决形成 ABox
  → TBox 和 Logic 解释事实
  → OAG 提供语义读取
  → ActionIntent 申请改变
  → Action Gateway 执行与审计
```

本体位于产品架构中心，原因在于它同时承载三项运行时约束：统一跨系统身份、固定业务判断口径、限制 Agent 的行动范围。

AIP 的产品价值也不在于增加一个聊天入口，而在于把这条链路包装成业务用户可以理解、工程团队可以实现、审计人员可以复核的工作面。

如果一条结论无法指出依据的快照、版本和证据，如果一个动作无法说明权限、前置条件和责任人，那么系统即使回答得很流畅，也还没有成为企业 AI 系统。
