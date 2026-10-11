---
title: "本体引擎"
parent: dintal-harvest-architecture.md
version: v1.0
status: Draft
author: DinTal 架构组
date: 2026-05-26
last_updated: 2026-05-29
---

# 本体引擎

## 目录

- [1. 主旨与边界](#1-主旨与边界)
- [2. 契约对象](#2-契约对象)
- [3. 契约版本](#3-契约版本)
- [4. 变更闭环](#4-变更闭环)
- [5. 治理引擎](#5-治理引擎)
- [6. 本体引擎能力](#6-本体引擎能力)
- [7. 数据生命周期](#7-数据生命周期)
- [8. 状态模型](#8-状态模型)
- [9. 页面与接口](#9-页面与接口)
- [10. 阶段范围](#10-阶段范围)
- [11. 验收标准](#11-验收标准)
- [12. 架构决策](#12-架构决策)
- [13. 质量检查](#13-质量检查)

---

## 1. 主旨与边界

> [本体引擎] 是 Harvest 的本体契约运行时，也是未来 OSDK 的核心内核。它加载和解释 [本体契约]，把 EntityType、Property、Relation、Rule、Action、Lifecycle 和 Trust Policy 转成事实写入校验、关系校验、规则执行、投影生成、影响分析和契约演进能力。

[本体引擎] 承接来自 [认知中心]、[业务推理]、[事实入库]、[采集适配] 和 [方案市场] 的契约变更请求，也为 [事实入库] 提供 Entity / Relation 写入前的语义校验和正式写入接口；但不允许任何入口直接覆盖正式本体，也不允许任何模块绕过 [事实入库] 的审核与 TrustGate 直接调用写入接口。

核心原则：**本体契约必须由引擎解释后运行；本体不能被直接覆盖，事实必须经 [事实入库] 裁决后再由 [本体引擎] 写入。**

### 1.1 模块定位

| 模块 | 职责 |
|---|---|
| [本体契约] | 定义合法本体、版本、差异、兼容性规则和应用接口。 |
| [方案市场] | 提供标准本体包、行业模板、版本说明和升级建议。 |
| [本体引擎] | 加载契约、合并增量、校验写入、提供 Registry / RelationInstance / Provenance 写入接口、执行规则、分析影响、治理判断、审批门控、编排应用和迁移。 |
| [事实入库] | 提供候选事实队列、事实统计、质量状态、审核任务，并在审核与 TrustGate 后调用 [本体引擎] 完成可信事实写入。 |
| [事实消费] | 消费 [本体引擎] 生成的查询视图、消费投影和 OAG 视图。 |
| [业务推理] | 提供场景、问题、推理链路和缺口影响。 |
| [溯源治理] | 判断证据链、血缘链和审计链是否可保留。 |
| [认知中心] | 展示变更影响、审批入口和治理进度，不做底层判断。 |

### 1.2 不做什么

| 不做 | 归属 |
|---|---|
| 定义底层本体元模型 | [本体契约] |
| 直接写 Registry / GraphStore | [事实入库] 审核和 TrustGate 通过后调用 [本体引擎] 写入接口；[本体引擎] 不自行发起事实写入 |
| 裁决候选事实是否可信 | [事实入库] |
| 直接清理事实数据 | 数据生命周期治理流程 |
| 记录原始证据、血缘和审计 | [溯源治理] |
| 展示业务页面和审批 UI | [认知中心] |
| 方案包发布和分发 | [方案市场] |

---

## 2. 契约对象

[本体引擎] 同时处理两类运行时对象：一类是正式本体及租户增量层的契约变化，另一类是事实写入前需要按契约解释和校验的 Entity / Relation / Property 数据。它不裁决事实值是否真实，但必须判断事实形态是否满足当前契约。

| 对象 | 说明 | 典型来源 |
|---|---|---|
| 实体类型 | 新增、扩展或调整业务对象类型。 | [方案市场]、DataArchitect 草案。 |
| 属性 | 新增属性、调整业务定义、调整展示名或信任优先级。 | [认知中心] AI 建议、业务方反馈。 |
| 关系 | 新增关系、调整关系语义、补充关系方向和基数。 | [业务推理] 缺口、关系模式发现。 |
| 规则 | 新增判断规则、校验规则或调整规则参数。 | 推理失败归因、审核反馈。 |
| 查询视图 | 调整可消费的业务查询视图。 | 场景运行失败、OAG 消费缺口。 |

### 2.1 变更等级

| 等级 | 变更类型 | 审批要求 | 数据影响 |
|---|---|---|---|
| 语义校准 | 修改显示名、自然语言定义、来源说明。 | FDE 确认即可。 | 不影响旧事实。 |
| 结构增量 | 新增属性、新增关系、新增规则。 | FDE 确认后需 DataArchitect 审批。 | 旧事实保留，新字段待采集。 |
| 兼容升级 | 同一包小版本升级，可保持旧数据可解释。 | DataArchitect 审批。 | 需要投影重建或补采。 |
| 破坏性变更 | 删除属性、改关系语义、改 identity、改数据类型。 | 治理引擎评估后审批。 | 需要冻结、归档或迁移。 |
| 换包重置 | 切换行业包或显式重置租户本体。 | 显式确认和高风险审批。 | 旧活跃域归档或清理。 |

---

## 3. 契约版本

### 3.1 设计哲学

本体版本不是为了记录“改过几次”，而是为了回答一个运行时问题：

> 当前引擎能否用这套定义，正确存储、索引、查询和推理已有业务实例？

EntityType 的意义不在定义文本本身，而在运行时引擎如何使用它解释实例。一个对象类型定义只有在被用于写入、索引、关联、投影、查询和推理时，才真正成为系统契约。

因此，版本的主要消费者不是人，而是引擎。引擎要判断：

- 这条实例能不能直接读？
- 这条实例能不能参与当前 QueryView？
- 这条实例能不能进入图谱、宽表、向量或搜索投影？
- 这条实例能不能和新版实例一起参与推理？
- 如果不能，它应该重算、重投影、重采、归档，还是删除重建？

如果这些问题无法回答，版本号就只是文档标签；如果能回答，版本号才是运行时契约边界。

本设计采用三层分离：

| 层 | 变化频率 | 角色 |
|---|---|---|
| 平台元模型 | 极低频，年级别 | 定义存储、索引、投影和推理的能力语言。 |
| EntityType 契约 | 中频，随业务本体调整 | 定义某类业务对象在平台能力语言中的语义。 |
| 解决方案包 | 交付节奏 | 分发行业本体资产，不直接决定契约版本。 |

平台元模型是语言，EntityType 契约是在这套语言中表达出来的业务语义，解决方案包只是交付渠道。契约版本从内容派生，不从交付渠道继承。同一个包升级可能不改变任何 EntityType 契约；同一个 EntityType 契约变化也不必等价于整包升级。

业务本体为什么会变？本质上是因为之前的业务理解、字段设计、身份规则、关系约束或推理方式不够准确。多数场景下，旧版本不是一个需要长期并存的合理世界，而是一个待修正状态。因此系统不追求复杂的多版本并存，而追求快速判断、快速重建、快速回到一个正确运行态。

设计原则：

1. **意义来自使用**：EntityType 的版本边界由引擎如何使用它决定，而不是由文档、包名或发布渠道决定。
2. **版本服务运行**：版本用于判断实例能否被当前引擎解释、存储、投影和推理。
3. **实例引用契约**：版本属于 EntityType 契约，实体实例只记录自己写入或重建时参照的契约版本；关系实例记录声明方 EntityType 契约版本。
4. **内容驱动递增**：只有影响业务字段、身份、关系、规则或视图的内容变化才递增版本。
5. **不兼容即重建**：早期不设计复杂迁移矩阵、懒迁移、多版本长期共存；不兼容实体实例进入重采、归档或删除重建流程，不兼容关系实例重建边。

### 3.2 版本格式

契约版本展示为：

```text
vMM.NNN
```

系统内部存储不带 `v` 前缀：

```text
MM.NNN
```

| 段 | 含义 | 递增条件 |
|---|---|---|
| `MM` | 解释纪元，两位数字 | 平台存储、索引、投影或推理的解释方式发生代际变化时递增。 |
| `NNN` | EntityType 业务契约序号，三位数字 | 该类型的业务字段、身份、关系、规则或视图变化时递增。 |

示例：

```yaml
EntityTypeDef:
  type_id: VehicleModel
  contract_version: "01.001"
```

展示为：

```text
v01.001
```

容量估算：

- `MM` 两位可表达 99 个解释纪元；半年一次可支撑约 49 年。
- `NNN` 三位可表达 999 次 EntityType 业务契约变化；每周一次可支撑约 19 年。
- 对业务本体而言，业务字段、身份、关系、规则和视图的契约变更不会高频到突破该范围；如果单个对象类型在一个元模型纪元内接近 999 次契约变化，说明业务对象边界本身需要重新评估。

### 3.3 实例引用

实体实例必须记录自己写入、重建或最后一次契约对齐时参照的 EntityType 契约版本：

```yaml
Entity:
  entity_id: vehicle_001
  entity_type: VehicleModel
  entity_type_contract_version: "01.001"
```

这个字段用于判断：

- 当前引擎能否直接读取该实例；
- 是否需要重建索引或投影；
- 是否需要重算派生字段；
- 是否能参与当前 QueryView；
- 是否能和新版本实例一起推理；
- 是否应进入重采、归档或删除重建流程。

### 3.4 版本对象边界

Phase 1 运行时只认 EntityType 契约版本，不给 Property、Relation、Rule、QueryView 引入独立运行时版本。

| 对象 | 是否独立版本 | 设计取舍 |
|---|---|---|
| EntityType | 是 | 实体实例的最小解释边界，决定业务字段、身份、关系、规则和视图。 |
| Property | 否 | 属性不能独立解释实例，字段变化并入所属 EntityType 契约差异。 |
| Rule | 否 | 规则变化影响推理结果，但不单独形成运行时版本组合，并入所属 EntityType 契约差异。 |
| QueryView | 否 | 查询视图是消费接口，变化并入所属 EntityType 契约差异；审计和回放可保留快照或哈希。 |
| Relation | 否 | 关系定义归属于声明方 EntityType 契约；关系实例记录声明方契约版本，不引入 Relation 独立版本。 |

关系连接两个 EntityType，不能简单把版本同时打到两端。否则一条关系变化会让源类型和目标类型的所有实体实例都变旧，造成不必要的重建；如果只打到一端又不记录边版本，推理时会丢失解释依据。

本设计采用声明方归属规则：

- 关系定义是声明方 EntityType 契约的一部分。
- 关系定义变化时，只递增声明方 EntityType 契约版本。
- 关系实例记录创建时参照的声明方 EntityType 契约版本。
- 关系不兼容时重建关系实例，也就是重建边，不重建两端实体实例。

示例：

```yaml
RelationInstance:
  relation_type: supplies
  source_entity: company_001
  target_entity: part_042
  declaring_entity_type: Company
  declaring_entity_type_contract_version: "01.003"
```

这保证运行时仍然只有一个主版本对象：EntityType 契约版本；同时关系变更可以精确落到边的重建，不把节点实例无谓废弃。

### 3.5 递增规则

| 变化 | 是否递增 |
|---|---|
| 新增、删除、重命名字段 | 是 |
| 字段类型、单位、枚举、可空性变化 | 是 |
| 身份规则变化 | 是 |
| 关系规则或基数约束变化 | 是 |
| 索引提示、投影声明、查询视图变化 | 是 |
| 推理规则、派生规则变化 | 是 |
| 描述文本、展示名称、帮助文案变化 | 否 |
| 解决方案包元信息变化但类型内容不变 | 否 |

### 3.6 不兼容策略

不引入迁移矩阵、懒迁移或多版本长期共存。

| 情况 | 动作 |
|---|---|
| 兼容新增 | 旧实例保留，按新契约继续写入，必要时重建投影。 |
| 影响推理但不破坏存储 | 旧实例保留，重算派生字段、查询视图或推理缓存。 |
| 不兼容实体契约变更 | 删除重建、重采或归档旧实体实例，不做复杂迁移。 |
| 不兼容关系契约变更 | 重建关系实例，不重建两端实体实例。 |

---

## 4. 变更闭环

### 4.1 端到端流程

```text
运行缺口 / 业务反馈 / 方案包更新
  → OntologyCandidate (draft)
  → FDE 确认 (confirmed)
  → 治理引擎生成 GovernanceReport
  → DataArchitect 审批 (approved)
  → [本体契约] ApplyChange (applied)
  → 采集任务 / 投影重建 / 审核抽检
  → 闭环 (completed)
```

### 4.2 变更来源

| 来源 | 生成逻辑 |
|---|---|
| [认知中心] | AI 从页面运行缺口中发现属性、关系、规则缺失。 |
| [业务推理] | GapSignal 归因到缺对象、缺关系、缺规则或查询不可回答。 |
| [事实入库] | 冲突字段、审核修正、候选失败模式反复出现。 |
| [采集适配] | 抽取出高频但本体未定义的字段或关系。 |
| [方案市场] | 行业本体包升级、重置、换包。 |
| DataArchitect | 主动提交结构调整或迁移计划。 |

所有来源统一产出 `OntologyCandidate`，通过 `source` 字段区分来源。

### 4.3 OntologyCandidate 结构

`OntologyCandidate` 是本体变更的唯一载体。它从 draft 状态开始，随流程推进逐步补充影响分析和治理决策。

```yaml
OntologyCandidate:
  candidate_id: candidate_001
  tenant_id: tenant_001
  source: cognitive_center | reasoning_gap | ingestion_signal | collection_overflow | package_market | data_architect
  change_type: semantic_tuning | structural_increment | upgrade | rollback | reset | switch_pack
  target_ontology_version: automotive_risk_v1_4

  # 业务描述（人可读）
  business_description: 补充供应关系证据来源定义

  # 本体差异（机器可读）
  ontology_diff:
    add_properties: []
    add_relations:
      - Company supplies Part
    update_rules: []

  # 来源证据
  source_refs:
    - gap_signal_017
    - query_trace_128

  # 影响分析（治理引擎填充）
  impact:
    risk_level: low | medium | high | critical
    affected_entity_count: 2100
    affected_scenarios: [供应商风险识别]
    affected_query_views: [qv_supplier_risk]
    collection_feasibility: true

  # 后处理计划（审批通过后执行）
  post_actions:
    collection_tasks: [collect_supplier_relation_evidence]
    projection_rebuild: [business_graph_query]
    review_requirements: [sample_supplier_relation_review]

  # 元数据
  created_by: system | fde_user_id
  confirmed_by: fde_user_id
  approved_by: architect_user_id
```

---

## 5. 治理引擎

治理引擎负责在本体导入、升级、回退、重置和换包前，判断当前租户是否可以安全切换到目标本体。它属于 [本体引擎] 的契约演进能力，不属于 [认知中心] 页面，也不属于 [方案市场]。

治理引擎不直接清理事实数据。它输出治理决策、数据生命周期建议和后续动作，由 [本体引擎] 状态机编排执行。

### 5.1 触发场景

| 场景 | 含义 | 默认治理要求 |
|---|---|---|
| 导入 | 从方案市场首次导入行业本体包。 | 生成影响分析和初始化计划。 |
| 升级 | 同一行业包版本升级。 | 判断结构兼容性和数据可解释性。 |
| 回退 | 撤销某次本体增量或回到历史版本。 | 冻结受影响字段、关系或规则。 |
| 重置 | 重新导入同一包或回到标准模板。 | 默认保留事实数据，只重置租户增量层；如需清空必须显式确认。 |
| 换包 | 切换到另一行业或另一套本体包。 | 高风险操作，旧活跃域整体归档，需 DataArchitect 显式审批。 |

核心原则：本体结构变化不等于事实数据必须删除。系统先判断新本体是否还能理解旧数据，再决定活跃、冻结、归档或待迁移。

### 5.2 治理判断项

| 判断项 | 要回答的问题 | 输出 |
|---|---|---|
| 结构兼容性 | 新旧实体、属性、关系、规则能否映射？ | compatible / breaking / unknown |
| 数据可解释性 | 旧事实在新本体下是否仍可解释？ | active / frozen / archived / migration_required |
| 身份影响 | identity 规则变化是否导致实体合并、拆分或重复？ | identity_risk |
| 查询影响 | QueryView 和业务场景问题是否还可回答？ | query_breakage |
| 血缘影响 | Provenance、Lineage、Review、Audit 是否仍能回钻？ | lineage_preserved / lineage_orphan |
| 治理风险 | 是否需要审批、迁移、重采、抽检或重建投影？ | required_actions |

### 5.3 治理决策

| 条件 | 决策 |
|---|---|
| 只新增属性、规则或可选关系，且不影响 identity。 | allow |
| 新增关系、可选字段或需要补采，但不破坏旧事实。 | allow_with_migration |
| 删除属性、修改关系语义、修改 QueryView 或影响核心场景。 | require_approval |
| 修改 identity 规则、换行业包、大量事实不可解释。 | require_explicit_reset |
| Provenance、Lineage 或 Audit 无法保留。 | block |
| 影响核心业务场景且没有迁移计划。 | block |

治理决策必须随 `GovernanceReport` 一起进入 DataArchitect 审批。审批人看到的不只是本体 diff，还包括数据影响、场景影响、血缘影响和推荐动作。

### 5.4 治理报告

治理报告是影响评估 + 治理决策的合体。一个 `OntologyCandidate` 对应一份治理报告。

```yaml
GovernanceReport:
  candidate_id: candidate_001
  change_type: import | upgrade | rollback | reset | switch_pack
  decision: allow | allow_with_migration | require_approval | require_explicit_reset | block
  risk_level: low | medium | high | critical

  compatibility:
    structure: compatible | breaking | unknown
    identity: no_risk | high_risk
    query: no_breakage | partial_breakage
    lineage: preserved | preserved_with_archival | orphan

  data_impact:
    active: [Company.legal_name]
    frozen: [Company.legacy_score]
    archived: [OldSupplierRiskEvent]
    migration_required: [Company -> Supplier]

  scenario_impact:
    - scenario: 供应商风险识别
      impact: degraded
      reason: 供应关系定义变化，部分查询不可回答

  required_actions:
    - DataArchitect 审批
    - FDE 确认场景影响
    - Reviewer 抽检迁移后事实
    - 重建 OAG 投影
```

### 5.5 运行驱动治理能力

运行驱动治理原则必须落成具体功能。进入审批的本体变更不能只是裸 diff，而必须形成最小治理单元，说明影响、证据、优先级和反馈闭环。

| 治理能力 | 回答的问题 | 产物 |
|---|---|---|
| 影响评估器 | 这个变更会影响什么？ | GovernanceReport 的影响字段 |
| 变更审计链 | 谁在什么时候基于什么证据做了什么决定？ | AuditTrail（OntologyCandidate 子文档） |
| 反馈数据集 | 人对 AI 建议的确认、修改、拒绝如何反哺系统？ | FeedbackRecord |
| 治理优先级排序器 | 多个治理建议先处理哪个？ | PriorityScore |

#### 4.5.1 影响评估器

在本体变更执行前回答"这个改动会影响什么"。纯查询聚合 + 规则判断，不需要 LLM，不需要状态机。

**触发时机：**

| 时机 | 场景 | 面向谁 |
|---|---|---|
| AI 生成 OntologyCandidate 时 | 自动附带影响摘要，帮 FDE 判断值不值得确认 | FDE / 业务方 |
| DataArchitect 审批时 | 展示完整影响详情，辅助审批决策 | DataArchitect |
| 方案市场包升级时 | L1 新版本要安装，需要知道对当前租户数据的影响 | 租户管理员 |

**回答的问题：**

| 问题 | 具体内容 | 数据来源 |
|---|---|---|
| 影响多少数据？ | 目标 EntityType 当前实例数 | [事实消费] OAG 统计 |
| 影响哪些场景？ | 哪些 Scenario 引用了该 EntityType/Property | [认知中心] WorkbenchSnapshot ScenarioView |
| 影响哪些查询？ | 哪些 QueryView 会因新字段而变化 | [事实消费] QueryView |
| 需要补采什么？ | 新属性需要哪个数据源供给、当前有无连接器 | [采集适配] ConnectorProfile |
| 风险等级？ | 低（语义校准）/ 中（结构增量）/ 高（超出微调范围，拒绝） | 规则判断 |

**实现逻辑：**

```
输入：OntologyCandidate（变更类型 + 目标 EntityType + 目标 Property）
  → 查 [事实消费]：该 EntityType 实例数
  → 查 [认知中心] WorkbenchSnapshot：关联 Scenario 列表
  → 查 [事实消费]：引用该 Property 的 QueryView
  → 查 [采集适配]：是否有数据源能供给新属性
  → 规则判断风险等级
输出：填充 GovernanceReport 影响字段
```

中高风险变更没有影响评估，不允许进入审批。

**输出结构：**

影响评估器的输出直接填充 `GovernanceReport` 的 `data_impact`、`scenario_impact`、`compatibility` 和 `risk_level` 字段。不产生独立产物。

**UI 消费方式（由 [认知中心] 展示）：**

| 位置 | 形式 |
|---|---|
| AI 建议卡片底部 | 一行摘要："影响 2,100 个企业实例 · 关联 3 个场景 · 有数据源可供给" |
| DataArchitect 审批面板 | 完整 GovernanceReport + YAML diff |
| 方案市场升级预览 | 租户级影响汇总 |

#### 4.5.2 变更审计链

记录一次本体变更从发现到闭环的完整决策事件链。回答"谁在什么时候基于什么证据做了什么决定"。没有审计链的变更不能应用。

**触发时机：**

| 时机 | 场景 | 面向谁 |
|---|---|---|
| 每个状态迁移时 | 系统自动追加事件，不需要人触发 | 系统 |
| DataArchitect 审批时 | 审批面板展示完整决策历史，辅助判断 | DataArchitect |
| 事后审计/合规检查时 | 回溯某次变更的完整决策链路 | 审计员、DataArchitect |
| 变更回退时 | 确认回退影响范围和原始审批依据 | DataArchitect |

**回答的问题：**

| 问题 | 具体内容 | 数据来源 |
|---|---|---|
| 谁发起的？ | AI 自动发现 还是 人主动提交 | OntologyCandidate.source |
| 基于什么证据？ | 触发该建议的 GapSignal / 采集溢出 / 冲突模式 | source_refs |
| 谁确认的？ | FDE 确认语义、修改了什么 | FeedbackRecord |
| 谁审批的？ | DataArchitect 批准/驳回、理由是什么 | 审批事件 |
| 什么时候应用的？ | apply 时间、目标版本 | 系统事件 |
| 后续发生了什么？ | 采集是否成功、数据是否 verified、是否回退 | 后处理事件 |

**实现逻辑：**

```
每次状态迁移时自动追加一条 AuditEvent：
  → 记录 event_type、actor、timestamp、reason、evidence_refs
  → 追加到 AuditTrail.events 数组
  → 不可修改已有事件（append-only）
```

不需要独立存储 — 作为 OntologyCandidate 的子文档存储。每次状态变化时 append 一条记录。

**输出结构：**

```yaml
AuditTrail:
  candidate_id: candidate_001
  events:
    - type: ai_suggested
      actor: system
      timestamp: 2026-05-29T08:00:00Z
      reason: 查询失败频次升高（30 天内 47 次）
      evidence_refs: [gap_signal_017, query_trace_128]
    - type: fde_confirmed
      actor: fde_user_id
      timestamp: 2026-05-29T09:15:00Z
      reason: 业务确认该关系成立
      modification: null
    - type: data_architect_approved
      actor: architect_user_id
      timestamp: 2026-05-29T14:30:00Z
      reason: 结构兼容，风险可控，有数据源可供给
      impact_report_ref: report_001
    - type: applied
      actor: system
      timestamp: 2026-05-29T14:31:00Z
      version: ontology_v1_4
      l2_overlay_ref: overlay_042
    - type: collection_triggered
      actor: system
      timestamp: 2026-05-29T14:32:00Z
      task_ref: collect_task_078
    - type: data_verified
      actor: system
      timestamp: 2026-05-30T10:00:00Z
      verified_count: 1850
```

**UI 消费方式（由 [认知中心] 展示）：**

| 位置 | 形式 |
|---|---|
| DataArchitect 审批面板 | 时间线视图：每个事件一行，展示 actor + reason + 时间 |
| 业务本体 → 属性详情 | "变更历史"折叠区：该属性的所有变更审计链 |
| 可信链路 → 审计回放 | 完整事件链回放，支持按时间范围和 actor 筛选 |

#### 4.5.3 反馈数据集

FDE、业务方、Reviewer、DataArchitect 对建议的确认、修改和拒绝都必须记录为反馈数据，用于改进推荐排序、候选阈值和治理样本。

```yaml
FeedbackRecord:
  candidate_id: candidate_042
  action: confirmed | modified_confirmed | dismissed
  actor: fde_user
  reason: 业务方确认供应关系需要单独建模
  original_suggestion:
    type: add_relation
    name: 企业-供应-零部件
  final_change:
    type: add_relation
    name: 供应关系
```

#### 4.5.4 治理优先级排序器

治理队列默认按运行价值排序，不按创建时间排序。排序维度包括场景影响、风险等级、复用范围、证据缺口和用户反馈频次。

```yaml
PriorityScore:
  candidate_id: candidate_042
  score: 86
  factors:
    scenario_impact: 30
    risk_level: 20
    reuse_scope: 15
    evidence_gap: 12
    feedback_frequency: 9
```

### 5.6 审批视图

DataArchitect 审批时看到的是完整治理上下文，而不是裸本体差异：

- `OntologyCandidate`：变更内容和业务描述
- `GovernanceReport`：影响分析和治理决策
- `AuditTrail`：决策事件链
- `PriorityScore`：治理优先级
- `FeedbackRecord`：FDE 确认/修改记录

---

## 6. 本体引擎能力

[本体引擎] 是 [本体契约] 的运行时解释器，也是未来 OSDK Core 的主要打包对象。它不直接裁决事实是否可信，也不直接维护底层存储；它负责把契约定义解释为可执行的校验、规则、投影、影响分析和演进编排能力，并把具体写入、重建、采集、消费和推理动作交给 [事实入库]、[事实消费]、[业务推理] 和 [采集适配]。

从 OSDK 维度看，[本体引擎] 至少包含以下可独立打包的内核能力：

| 能力 | OSDK 价值 | 平台调用方 |
|---|---|---|
| 契约加载与增量合并 | 加载 L1 行业包和 L2 租户增量包，形成可运行本体快照。 | [方案市场]、[认知中心] |
| Schema 校验 | 校验 EntityType、Property、Relation、Rule、Action、Lifecycle 声明是否合法。 | [方案市场]、[本体契约] |
| 写入准入校验 | 在 Entity / Relation / Property 写入前校验类型、身份、关系基数、生命周期、不变式和规则。 | [事实入库] |
| 规则与生命周期运行时 | 执行 invariants、validation、lifecycle transitions、engine_only rules。 | [事实入库]、[业务推理] |
| 投影生成 | 生成 Registry、Graph、OAG、Search、Warehouse、表单和 API 投影。 | [事实消费]、[认知中心] |
| 影响分析 | 判断契约变化影响哪些实例、关系、场景、投影、证据和后处理动作。 | [认知中心]、DataArchitect 审批 |
| 契约演进协调 | 把候选变更转成版本、兼容等级、审批门控和后处理计划。 | [认知中心]、[方案市场] |
| 扩展注册 | 注册类型、校验操作符、管道、存储、冲突策略和规则执行器。 | 行业包、OSDK 使用方 |

### 6.1 写入准入校验器

写入准入校验器负责在 [事实入库] 接收 Entity、Property 或 Relation 候选时，按当前本体快照判断其形态是否可被系统解释。它不判断事实是否真实，真实性、可信度和人工裁决仍归 [事实入库]。

| 校验项 | 说明 |
|---|---|
| EntityType 存在性 | 候选事实声明的 EntityType 必须存在于当前有效本体快照。 |
| 属性合法性 | 属性名、类型、semantic_kind、枚举值、必填约束和 validation 表达式必须符合契约。 |
| 身份规则 | identity 字段必须齐备，可用于去重或匹配。 |
| 关系合法性 | RelationInstance 的 source、target、type 和 cardinality 必须符合声明方 EntityType 契约。 |
| 生命周期迁移 | sync_state、quality_state、business_state 的变化必须符合 lifecycle transitions。 |
| 不变式约束 | 跨属性 invariants 必须执行；error 拒绝写入，warning 进入审核或风险标记。 |
| 证据引用形态 | 写入候选必须携带 EvidenceRef / TraceRef 的合法引用形态；证据可信度由 [事实入库] 和 [溯源治理] 裁决。 |

```yaml
WriteAdmissionResult:
  candidate_id: candidate_fact_001
  entity_type: VehicleSPU
  admitted: false
  violations:
    - field: price_range
      reason: validation_failed
      severity: error
  routing:
    next: reject_or_review
    owner: fact_ingestion
```

### 6.2 契约版本判定器

契约版本判定器负责在本体变更应用前判断哪些 EntityType 需要生成新契约版本。

| 能力 | 说明 |
|---|---|
| 契约内容归一化 | 将 EntityType 的业务字段、身份、关系、规则、视图归一化为可比较结构。 |
| 版本递增判断 | 判断本次变化是否需要递增 `NNN`。 |
| 解释纪元判断 | 当平台存储、索引、投影或推理解释方式代际变化时，进入新 `MM`。 |
| 版本差异输出 | 生成 `from_version`、`to_version`、`changed_aspects`。 |

```yaml
ContractVersionDecision:
  entity_type: Company
  from_version: "01.003"
  to_version: "01.004"
  changed_aspects:
    - identity_rule
    - relation_rule
  version_bumped: true
```

### 6.3 契约差异分类器

契约差异分类器负责把同一个 EntityType 的 `from_version → to_version` 差异折叠成一个兼容等级。兼容等级不是另一套版本体系，而是契约版本变化后的处理判定。

| 兼容等级 | 含义 | 默认动作 |
|---|---|---|
| compatible | 旧实例仍可被当前契约解释。 | 直接应用。 |
| refresh_required | 旧实例可解释，但索引、投影、查询视图或推理缓存需要刷新。 | 重建投影或重算。 |
| rebuild_required | 旧实例或旧关系不能被当前契约安全解释。 | 删除重建、重采、归档或重建边。 |

```yaml
ContractCompatibility:
  entity_type: Company
  from_version: "01.003"
  to_version: "01.004"
  level: refresh_required
  reasons:
    - relation_rule_changed
    - query_view_changed
  actions:
    - rebuild_relation_edges
    - rebuild_query_view
```

### 6.4 实例影响评估器

实例影响评估器负责把契约差异映射到当前租户已有数据，回答“影响多少实体、多少关系、哪些场景”。

| 能力 | 说明 |
|---|---|
| 实体影响统计 | 统计引用旧 EntityType 契约版本的实体实例数量。 |
| 关系影响统计 | 统计引用声明方旧契约版本的关系实例数量。 |
| 场景影响统计 | 查找受影响的 QueryView、业务场景和推理链路。 |
| 生命周期建议 | 输出 active、frozen、archived、migration_required 建议。 |

关系变更只影响边，不自动废弃两端实体节点。

```yaml
InstanceImpact:
  entity_type: Company
  affected_entities: 1200
  affected_relations: 8600
  entity_action: keep
  relation_action: rebuild_edges
```

### 6.5 后处理计划生成器

后处理计划生成器负责把兼容等级和实例影响转成跨模块可执行动作。

| 影响 | 后处理动作 | 执行模块 |
|---|---|---|
| 新增字段 | 生成补采任务。 | [采集适配] |
| 新增关系 | 生成关系候选采集任务。 | [采集适配] / [事实入库] |
| 关系不兼容 | 重建关系实例边。 | [事实入库] |
| 投影变化 | 重建 OAG、Graph、Search、Warehouse 投影。 | [事实消费] |
| 查询视图变化 | 重建 QueryView。 | [事实消费] |
| 推理规则变化 | 重算派生字段或推理缓存。 | [业务推理] |
| 实体不兼容 | 重采、归档或删除重建。 | [事实入库] / [采集适配] |

```yaml
PostActionPlan:
  candidate_id: candidate_001
  actions:
    - type: rebuild_relation_edges
      owner: fact_ingestion
    - type: rebuild_oag_projection
      owner: fact_consumption
    - type: recompute_reasoning_cache
      owner: reasoning
```

### 6.6 关系边重建规划器

关系边重建规划器专门处理 RelationDef 变化。关系定义归属于声明方 EntityType 契约，但重建粒度是 RelationInstance 边。

| 能力 | 说明 |
|---|---|
| 边影响定位 | 找出引用旧声明方契约版本的 RelationInstance。 |
| 边处理决策 | 判断保留、重判、冻结、重采或删除重建。 |
| 节点保护 | 不因为关系定义变化废弃 source / target Entity 节点。 |
| 投影联动 | 为 [事实消费] 生成 OAG / Graph / Search 投影刷新任务。 |

```yaml
RelationRebuildPlan:
  relation_type: supplies
  declaring_entity_type: Company
  from_contract_version: "01.003"
  to_contract_version: "01.004"
  affected_edges: 8600
  action: rebuild_edges
```

### 6.7 本体应用编排器

本体应用编排器负责在审批通过后调用 [本体契约] 的 ApplyChange 接口，并把治理结果转成实际运行状态。

| 能力 | 说明 |
|---|---|
| 应用变更 | 调用 [本体契约] ApplyChange，不直接操作数据库。 |
| 版本落盘 | 写入新的 EntityType 契约版本和有效本体快照。 |
| 后处理派发 | 根据 PostActionPlan 派发采集、入库、消费和推理任务。 |
| 状态推进 | 推动 OntologyCandidate 从 approved 进入 applied，再进入 completed。 |

```yaml
ApplyResult:
  candidate_id: candidate_001
  applied_versions:
    Company: "01.004"
  snapshot_id: snap_20260529_001
  post_actions:
    - rebuild_relation_edges
    - rebuild_oag_projection
```

### 6.8 审计与回放记录器

审计与回放记录器负责解释“为什么版本变了、为什么实例被冻结、为什么关系边被重建”。

| 能力 | 说明 |
|---|---|
| 版本审计 | 记录 `from_version`、`to_version`、变化原因和审批人。 |
| 动作审计 | 记录后处理动作、执行模块和完成状态。 |
| 回放支持 | 支持 [溯源治理] 和 [认知中心] 回看治理决策。 |
| 反馈闭环 | 把确认、驳回、修改和后处理结果沉淀为 FeedbackRecord。 |

```yaml
ContractAuditEvent:
  entity_type: Company
  from_version: "01.003"
  to_version: "01.004"
  reason: relation_rule_changed
  approved_by: architect_user_id
  post_actions:
    - rebuild_relation_edges
```

### 6.9 不纳入 Phase 1 的能力

| 不纳入 | 原因 |
|---|---|
| 字段级版本引擎 | 会制造字段版本组合爆炸。 |
| Relation 独立版本引擎 | 图遍历时需要处理源类型、目标类型和关系三套版本。 |
| 规则级版本引擎 | 推理运行时会出现规则版本组合。 |
| 多版本兼容矩阵 | 与“不兼容即重建”原则冲突。 |
| 懒迁移执行器 | 会让旧实例长期处于半解释状态。 |
| 跨解释纪元自动迁移 | 解释纪元变化默认重建，不做复杂迁移。 |

---

## 7. 数据生命周期

[本体引擎] 不能把“本体结构变化”简单等同为“数据删除”。数据是否继续有效，取决于目标本体是否还能解释它。

| 状态 | 含义 | 是否参与查询 | 是否参与推理 | 是否可回钻 |
|---|---|---:|---:|---:|
| active | 当前本体仍能解释的数据。 | 是 | 是 | 是 |
| frozen | 字段、关系或规则已回退或删除，但历史值仍有审计价值。 | 否 | 否 | 是 |
| archived | 旧本体包、旧行业域或已退出活跃域的数据。 | 否 | 否 | 是 |
| migration_required | 新旧本体之间存在映射计划，迁移完成前不得默认消费。 | 限制性 | 否 | 是 |

不可理解的数据不能继续参与推理；但不能因为不可理解就直接删除。只有租户显式清空或完全换行业包并完成审批时，才允许清理活跃域。即便清理活跃域，也应保留必要的审计摘要和操作记录。

### 7.1 操作策略

| 操作 | 数据策略 |
|---|---|
| 语义校准 | 不影响事实数据。 |
| 新增属性 | 旧数据保留，新字段为空或待采集。 |
| 新增关系 | 旧数据保留，新关系进入候选采集和审核。 |
| 删除属性 | 历史值冻结，不参与查询和推理。 |
| 修改关系语义 | 旧关系实例待迁移或冻结。 |
| 修改 identity | 必须生成拆分、合并或重建计划。 |
| 回退版本 | 受影响数据冻结，保留证据链。 |
| 重置同包 | 默认保留事实数据，只清理租户增量层。 |
| 换行业包 | 旧活跃域归档，目标行业域重新初始化。 |

---

## 8. 状态模型

### 8.1 主流程状态

```text
draft → confirmed → approved → applied → completed
```

| 状态 | 含义 | 允许动作 |
|---|---|---|
| draft | AI 或人生成候选，尚未确认业务语义。 | 修改、确认、撤销。 |
| confirmed | FDE 确认业务语义，治理引擎已生成 GovernanceReport。 | 提交审批、要求补充。 |
| approved | DataArchitect 审批通过。 | 调用 [本体契约] ApplyChange。 |
| applied | 本体版本已应用，后处理执行中。 | 采集、投影重建、抽检。 |
| completed | 变更闭环完成。 | 归档。 |

异常终态：`rejected`（审批驳回）、`blocked`（治理引擎阻断）。

### 8.2 审核分离

本体审核和数据审核必须分离：

| 审核类型 | 裁决对象 | 角色 | 结果 |
|---|---|---|---|
| 本体审核 | schema 是否允许变化。 | DataArchitect | OntologyChange 审批结果。 |
| 数据审核 | 候选事实是否可信。 | Reviewer | ReviewDecision / quality_state。 |

---

## 9. 页面与接口

### 9.1 认知中心页面

[认知中心] 只展示本体引擎的影响分析结果和审批入口，不执行底层变更。

| 页面区域 | 展示内容 |
|---|---|
| 本体审批队列 | 待审批候选、风险等级、提交人、提交时间。 |
| 变更详情 | 本体 diff、业务说明。 |
| 治理报告 | 决策、风险、数据影响、场景影响、血缘影响。 |
| 审批操作 | 批准、驳回、要求补充、要求显式重置确认。 |
| 治理进度 | 应用状态、采集任务、投影重建、抽检进度。 |

### 9.2 主要接口

```text
POST /ontology-evolution/candidates
POST /ontology-evolution/candidates/{id}/confirm
POST /ontology-evolution/candidates/{id}/governance-check
POST /ontology-evolution/candidates/{id}/submit-approval
POST /ontology-evolution/candidates/{id}/approve
POST /ontology-evolution/candidates/{id}/reject
POST /ontology-evolution/candidates/{id}/apply
GET  /ontology-evolution/candidates/{id}
GET  /ontology-evolution/candidates/{id}/governance-report
```

接口实现必须遵守单向依赖：harvest 调用 ontology 暴露的接口，不能直接操作数据库；harvest 和 ontology 都不能持有 LLM provider 或直接调用 LLM SDK。

---

## 10. 阶段范围

| 阶段 | 范围 | 验收点 |
|---|---|---|
| Phase 1 | 语义校准、新增属性、新增关系、新增规则。 | 能生成候选、治理报告、审批和应用记录。 |
| Phase 2 | 治理报告最小闭环。 | 能输出数据影响、场景影响、风险等级。 |
| Phase 3 | 数据生命周期标记。 | 能冻结或归档受影响事实，不破坏证据链。 |
| Phase 4 | 同包升级和回退。 | 能生成迁移计划和投影重建任务。 |
| Phase 5 | 换包和显式重置。 | 高风险操作必须显式审批并归档旧活跃域。 |
| Phase 6 | 与 [认知中心] 联动。 | 页面能展示治理报告、审批入口和治理进度。 |

---

## 11. 验收标准

1. AI 或 FDE 能从运行缺口生成 `OntologyCandidate`，但不能直接生成正式版本。
2. `GovernanceReport` 能展示本体差异、影响分析、风险等级和治理决策。
3. 治理报告必须包含结构兼容性、数据可解释性、身份影响、查询影响和血缘影响。
4. DataArchitect 审核通过后才允许调用 [本体契约] 应用新版本。
5. 删除、回退、重置和换包不得默认物理删除事实数据。
6. 不能被目标本体解释的数据必须进入 frozen、archived 或 migration_required。
7. 采集结果若为 unverified / conflict，必须进入 Reviewer 数据审核队列。
8. 本体审核任务与数据审核任务状态、角色、裁决动作分离。
9. [认知中心] 只能展示影响、承接审批和跟踪进度，不得直接迁移事实、清理数据或补写血缘。
10. 本体已支持但数据未闭环时，查询侧必须解释”暂无可信数据”的原因。
11. 全链路不得违反单向依赖、不得直接操作数据库、不得持有 LLM provider。

---

## 12. 架构决策

### ADR-001 候选与审核门控

| 维度 | 决策 |
|---|---|
| 问题 | AI 和 FDE 最了解业务语义，但本体变化会影响采集、校验、存储、查询和推理。审批 gate 该加在哪、对谁。 |
| 决策 | 按变更权威（`supply`）分流：`learned`（飞轮/AI 自动提议）的正式变更必须先生成 OntologyCandidate，经治理引擎评估后由 DataArchitect 审批；`declared`（FDE 在建模平台亲手建的定义）走作者自审批的坍缩流——直接编辑写回，留审计与版本，不设额外审批 gate（FDE 即 pack 权威）。详见 [本体契约] 的 declared 直编写回。 |
| 理由 | 审批的价值在于拦住"低信任的自动提议"破坏 schema/采集/历史一致性；对 FDE 自建的 declared 内容强加自审批只是官僚开销。把 gate 留在它真正值钱的地方。 |
| 代价 | learned 流多一个审批步骤；declared 直编需写 API 强制契约版本语义、对不兼容变更触发删重建（P15）。 |

### ADR-002 本体审核与数据审核分离

| 维度 | 决策 |
|---|---|
| 问题 | 本体审核决定 schema 能不能变，数据审核决定事实能不能被消费，两者风险和责任不同。 |
| 决策 | 本体审核由 DataArchitect 裁决，数据审核由 Reviewer 裁决。 |
| 理由 | 避免角色混淆，保证 schema 治理和事实质量治理各自闭环。 |
| 代价 | [认知中心] 需要展示跨队列关联和端到端状态。 |

### ADR-003 采集任务只能由已批准变更生成

| 维度 | 决策 |
|---|---|
| 问题 | 草案阶段触发采集会导致字段未被正式 schema 接纳但数据已进入审核或索引。 |
| 决策 | 采集任务只能由 approved / applied 状态的 OntologyCandidate 生成。 |
| 理由 | 保证采集字段、校验和入库状态都有正式本体依据。 |
| 代价 | 端到端闭环多一步等待。 |

### ADR-004 采用显式状态机

| 维度 | 决策 |
|---|---|
| 问题 | 本体变更需要经过发现、确认、审批、应用和后处理的完整生命周期。 |
| 决策 | 使用 5 态状态机管理 OntologyCandidate：draft → confirmed → approved → applied → completed。 |
| 理由 | 每个状态迁移都有明确角色、守卫条件和审计记录，同时避免过度设计。 |
| 代价 | 需要为状态迁移补充测试，避免非法跳转。 |

### ADR-005 本体重置默认不删除事实数据

| 维度 | 决策 |
|---|---|
| 问题 | 本体重置、回退或换包会让部分旧事实无法被新本体解释，但直接删除会破坏证据链和审计链。 |
| 决策 | 默认通过 active、frozen、archived、migration_required 管理数据生命周期；只有显式清空或换包审批通过后才允许清理活跃域。 |
| 理由 | 本体决定数据是否还能被理解，不决定数据是否应该被删除。 |
| 代价 | 需要治理报告、迁移计划和页面影响解释。 |

---

## 13. 质量检查

- [x] 明确 [本体引擎] 归属和边界。
- [x] 明确本体变更治理引擎归属 [本体引擎]。
- [x] 明确 [认知中心] 只展示影响和承接审批。
- [x] 明确本体审核与数据审核分离。
- [x] 明确本体重置、导入、升级、回退、换包的数据生命周期策略。
- [x] 明确治理决策、治理报告和执行边界。
- [x] 明确 Phase 1 范围和后续演进。
- [x] 术语统一：OntologyCandidate、GovernanceReport、AuditTrail、FeedbackRecord、PriorityScore。
- [x] 状态机简化为 5 态。
- [x] 所有图表使用 Markdown 可读文本，不生成二进制图。
