---
title: [采集适配] 数据源接入与本体映射架构
version: v0.1
status: Draft
author: DinTal 架构组
date: 2026-06-02
last_updated: 2026-06-02
---

# [采集适配] 数据源接入与本体映射架构 (Supply Adaptation)

> [采集适配] 是外部数据源进入本体世界的唯一入口。它不爬取网页、不裁决事实、不直接操作数据库；它在 setup 期建立**数据源到业务对象的映射**，在运行期通过两种通道（离线抽取 / 在线虚拟化）把源数据装配成 `EntityCandidate / RelationCandidate`，并 handoff 给 [事实入库]。映射是声明式资产，运行期由确定性脚本执行，不依赖 LLM。

---

## 4.1 模块定位与设计哲学

[采集适配] 回答一个问题：**这家公司千变万化的数据源，怎么变成本体定义的业务对象？**

一句话定位：

> **[采集适配] = 源元数据探索 + 聚合装配映射 + 双通道取数 + 候选交接。**

它的上游是外部数据源（API / 数据库 / 文件 / 流 / 人工录入），下游是 [事实入库]。它**不**做以下事情：不实现网页爬虫（见总纲核心约束「不做爬虫，只做接入」）、不裁决候选真假（归 [事实入库]）、不直接写 Registry（归 [本体引擎]）、不持有 LLM provider（归运行底座）。

### 4.1.1 设计哲学一：映射是数据设定，不是知识

外部数据源的字段字典、字段语义、转换脚本——这些是**数据设定**，不是行业知识。它们千变万化、租户相关、setup 期高频改。

> **判据：能不能称为知识？不能 → 不进本体语义层。**

这条判据贯穿全章。源字段描述、映射规则、装配脚本一律待在 [采集适配] 的连接器元数据层，**绝不进 `EntityType.properties`、不进 `quality_state`、不进契约版本治理**。本体永远只描述「业务对象是什么」，连接器永远描述「这家公司怎么把它拼出来」。

> **辨析：映射模板进方案包 ≠ 映射进契约。** [本体封装] 的 `SourceMappingTemplate` 是把"这一类源通常怎么映"沉淀成随包交付的复用配方——它和包里的 Connector / Skill 同级，是**包资产**，不是本体契约。进版本治理的是本体（实体/属性/关系/事理），映射模板只是横向复用的数据设定。判据不变：模板仍是"数据设定不是知识"，只是它的复用价值值得随包携带（见 [本体封装] 与 [4.5.3] 回流闭环）。

### 4.1.2 设计哲学二：单轴管理，业务对象为核心

系统只有**一根**组织 / 导航 / 管理轴：**业务对象（本体）**。技术维度（连接器、字段映射、源元数据）是从属的，挂在业务对象上，从业务对象**下钻**才可见。

> **没有「映射管理」这样的顶级入口和「业务版图」并列。映射只能从某个业务对象下钻进去看。**

这与 [认知中心] 的「殊相不可枚举」公理同源：没有「凭空浏览所有映射」的合法入口。一旦按数据源 / 连接器组织导航，平台就退化成数据集成工具（ETL / 数据目录），放弃了「本体是认知层，不是存储层」这条不让步的立场。

### 4.1.3 设计哲学三：人做规则，脚本做搬运

setup 期由 LLM 辅助、**人工校验**定版一份确定性映射；运行期这份映射由程序执行，不再跑 LLM、不再要人。

> **人是 setup 期的质检员和签字人，不是运行期的搬运工。**

这与 [事实入库]「能力 Skill 化，不变式平台化」和「indexer is sole writer」一脉相承：LLM 可以辅助生成映射建议，但映射定版必须人工签字，运行期执行是确定性的、可重放的。

### 4.1.4 模块边界

| 模块 | 负责 | 不负责 |
|------|------|--------|
| [采集适配] | 源元数据探索、聚合装配映射、双通道取数、Raw Evidence 存证、候选 handoff | 不裁决事实、不写 Registry、不爬网页、不持 LLM provider |
| [事实入库] | 接管候选、TrustGate、Review、写 Registry / Provenance | 不采集、不建映射 |
| [本体契约] / [本体引擎] | 定义业务对象（EntityType / Relation / property）、Registry 写入 | 不知道数据源存在 |
| Roma（对外接入网关） | 管理外部系统访问权限、API 通道、虚拟化桥接 | 不做业务语义映射 |
| 运行底座 | 执行映射建议 Skill、LLM / Tool 能力 | 不拥有映射定版权 |

---

## 4.2 源元数据与本体的分离

「元数据」一词在讨论中被混用，必须先拆成两类——它们和本体的关系正好相反：

| | 元数据-A：本体元模型 | 元数据-B：数据源元数据 |
|---|---|---|
| 指什么 | EntityType / Property / Relation 的定义 | 外部系统的 schema 字典 + 字段语义 + 映射 |
| 例子 | 「SalesActivity 有 action_text 字段」 | 「金蝶 order 表第 3 列叫 amount，含义成交价」 |
| 归属 | **就是本体，不能拆** | **必须和本体分开** |
| 生命周期 | 稳定契约、版本发布、跨租户复用 | 每租户不同、setup 期高频改、人工校验 |
| 所有权 | DataArchitect / 大师发版 | FDE + 人工校验，租户级 |

> **要拆的是数据源元数据（B），坚决不拆本体元模型（A）。**

合法拆分理由（对齐 [principle-model-traceability]）：生命周期不同 + 所有权不同 + 规模差异。把租户级、千变万化的源描述塞进跨租户的稳定本体契约，直接违反「本体不做元模型升级治理」和属性边界原则反模式 2。

### 4.2.1 现状：物理上已拆一半

数据源元数据的物理载体**已经存在**——`source_registry` 表（`store/mysql/migrate.go`）带 `connector_type / target_entity / site_config / rules_override / trust_level / health_state / freshness_class`。它和本体定义表（`entity_type_def` / `property_def`）物理隔离。

所以「拆不拆表」这件事已经发生。真正要决策的是下面这个残留耦合点。

### 4.2.2 一刀：抽走 `EntityTypeDef.Sources`

现状 `schema/types.go` 的 `EntityTypeDef` 内联了 `Sources []SourceDef`——把「数据源绑定」写进了**本体类型定义**。这是错误耦合：

- 本体是**租户无关**的稳定契约，但「这个 EntityType 接哪个源」是**租户相关**的 setup 决策。
- A 公司的 SalesActivity 接金蝶、B 公司接用友——同一个本体类型，源不同。把 `Sources` 钉在 EntityType 定义里，逼着本体为每个租户分叉。

**修正：依赖方向单向——连接器知道本体，本体不知道连接器。**

```mermaid
flowchart BT
    SR["source_registry / 映射<br/>(连接器元数据层, 每租户)"]
    ET["EntityTypeDef<br/>(本体契约, 租户无关)"]
    SR -- "target_entity 反向引用" --> ET
    ET -. "不持有任何源信息" .-> SR
```

`source_registry.target_entity` 已经预留了这个反向指针，方向正确。要做的是**移除正向的 `EntityTypeDef.Sources`**，由连接器元数据层用 `target_entity` 单向指向本体。落地影响见 [4.7 落地差距]（`projection/projector.go` 当前读 `et.Sources`，抽走需同步调整）。

---

## 4.3 聚合装配映射：从字段对照到对象装配

映射的真正单位不是「源字段 → 本体属性」的 1:1 对照。一个业务对象通常铺在多张表、甚至多个数据源上：

```
一个业务对象 (聚合根 SalesOrder)
  = orders 表 (根)
  + order_items 表 (子实体, 1:N)
  + address 字段组 (值对象, 嵌入)
  + 金蝶另一库的 customer_ref (跨源引用)
```

存在一对多表、一对多源、多对一（一张宽表塞多个对象）等错配。所以映射单位是：**如何从一组源装配出一个业务对象**。

### 4.3.1 借 DDD 的分层词汇（只借词汇，不借机制）

DDD 的聚合分层正好对上本体已有结构：

| DDD | 本体对应 | 映射中的角色 |
|---|---|---|
| 聚合根 (Aggregate Root) | 主 EntityType（有 identity_fields，被导航） | 映射的目标主体 |
| 内部 Entity (1:N) | 关系另一端 EntityType + RelationInstance | 装配关系边 |
| 值对象 (ValueObject) | EntityType 上的结构化 property（嵌入，无独立 identity） | 装配内嵌属性 |
| 聚合边界 | 一起读写、一起治理的范围 | 一致性单位 |

> **只借 DDD 描述映射结构的语言，不借它的运行时机制。** 聚合一致性边界、领域事件、仓储模式一律不引入——一致性仍走总纲约束的「MySQL UPSERT 隐式串行化 + 单进程顺序写 + 异步审核」，不搞领域驱动的重型事务。

### 4.3.2 装配逻辑劈两半：边界是知识，脚本是数据设定

这是防混乱的命门。聚合的「装配」有两种，归属相反：

**A. 业务侧聚合边界（是知识）→ 本体**
「SalesOrder 包含 OrderItem、嵌入 Address、引用 Customer」是业务概念结构，跨租户成立，用本体的 Relation + property 表达，与数据源无关。

**B. 技术侧装配脚本（不是知识）→ 连接器映射层**
「金蝶的 order_items 靠 order_id join、address 三字段拼成嵌入值对象、customer 跨库取 ref」是这家公司怎么把零件拼出来，租户相关、setup 期人工校验。

```mermaid
flowchart TB
    subgraph ONT["本体侧 (跨租户, 知识)"]
        AR["SalesOrder (聚合根)"]
        IT["OrderItem (子实体)"]
        AD["shipTo: Address (嵌入值对象)"]
        AR -- contains (Relation) --> IT
        AR -- property --> AD
    end
    subgraph CONN["连接器侧 (每租户, 数据设定)"]
        M1["OrderItem ← 金蝶.order_items JOIN ON order_id"]
        M2["Address ← addr_line1 + city + zip 拼接"]
    end
    M1 -. 装配映射 .-> IT
    M2 -. 装配映射 .-> AD
```

本体定义聚合**长什么样**，连接器定义这家公司**怎么把它拼出来**。两边都做装配，但一个装「概念结构」，一个装「取数脚本」。

### 4.3.3 三级映射结构

映射是分层的，字段级只是最底层的叶子：

| 级别 | 映射什么 | 产出 |
|---|---|---|
| **对象级** | 聚合根由哪些源（表 / 视图 / API）装配 | 主源 + join 源 + 跨源引用 |
| **关系级** | 聚合内 1:N 子实体靠什么键 join | 装配成哪条 RelationInstance |
| **字段级** | 每个源字段落到哪里 | 根 property / 子实体 property / 嵌入值对象 / property_ref |

字段级映射的目标自动分流到 `property` 或 `property_ref`（见 [4.4]）。

### 4.3.4 装配方案（AssemblyPlan）：三级映射结晶成的命名资产

上面三级映射一直被描述为"装配脚本层"，但**从未结晶成一个命名对象**——这是数据生命线第③环（Entity 聚合：碎片记录 → 业务对象）在元模型里的缺口。本节把它补上：**`AssemblyPlan` 是承载三级映射的一等版本化资产**。

为什么必须是独立对象、不能塞进 SourceBinding：SourceBinding 受单对象绑定约束（I1/I2），只表达"同一实体的字段级映射"。但装配一个业务对象往往要**多个 SourceBinding 协同**（主源 + join 源 + 跨源引用）再加**关系装配规则**。承载这种"多绑定 → 一对象"协同的，就是 AssemblyPlan：

```yaml
AssemblyPlan:                    # 采集侧资产，租户级，版本化；不进本体契约
  plan_id: string
  target_root: string            # 装配出的聚合根 EntityType（被导航的主体）
  bindings:                      # 引用一组 SourceBinding（各自单对象，见 1.7）
    - source_ref: string         #   每个 binding 供给根/子实体的字段
      role: [root, child, ref]   #   在装配里的角色：根源 / 子实体源 / 跨源引用
  relation_assembly:             # 关系级：聚合内 1:N 子实体靠什么键装配成 RelationCandidate
    - relation_type: string
      join_on: map               #   装配键（源字段 → 源字段）
      target_child: string       #   子实体 EntityType
  consistency_unit: [per_root]   # 一致性单位：一次装配产出一个根 + 其关系边
  signed_off_by: string          # setup 期人工签字定版
  schema_version: string
```

**N 绑定 → 1 候选的装配语义**：一次 AssemblyPlan 执行，输入是 `target_root` 的一组源行，输出是 **1 个 EntityCandidate（聚合根）+ N 个 RelationCandidate（装配出的关系边）+ 内嵌值对象**，handoff 给 [事实入库]。SourceBinding 管"单实体字段怎么填"，AssemblyPlan 管"多源怎么拼成一个对象 + 它的边"。

| 对象 | 管什么 | 约束 | 归属 |
|---|---|---|---|
| **SourceBinding**（[本体契约] 1.7） | 单实体的字段映射 + identity | I1/I2 单对象，不跨实体 | 本体侧建议（L1）/ 采集侧实例（L2） |
| **AssemblyPlan**（本节） | 多 SourceBinding + 关系规则 → 1 聚合根 + 边 | 不进契约、不裁决事实、版本化签字 | 采集侧（L2 配置 / L4 执行台账） |

边界守恒：AssemblyPlan 是"这家公司怎么把对象拼出来"的取数脚本（数据设定，不是知识，[4.1.1]），**绝不进本体契约**——业务对象的概念结构（含哪些子实体、嵌哪些值对象）由本体的 Relation + property 表达，AssemblyPlan 只描述"用哪些源、靠什么键、怎么拼"。它运行期由确定性脚本执行，不跑 LLM。

---

## 4.4 字段归宿：property 与 property_ref 单轨标记

字段级映射的每个目标，落到本体的两种归宿之一。这两者是**同一字段经两阶段准入后的两种待遇**，不是父子关系：

| 维度 | `property`（进语义层） | `property_ref`（桥链接） |
|---|---|---|
| 本质 | 参与认知 / 决策的语义事实 | 指向原文的轻量证据索引 |
| 参与 Rule / OAG / 推理 | 是 | 否（默认不参与） |
| 进 quality_state | 是 | 否 |
| 进契约版本治理 | 是 | 否（只跟 content_hash 漂移） |
| 数量约束 | 软上限 30 | 不限 |

连接器描述的几百个源字段，绝大多数没有任何 Rule 消费 → 落 `property_ref`，进不了那 30 个语义名额。**连接器描述得越多，本体收口越稳**——海量源字段的归宿是桥链接泄洪口，不是本体灌水管。

### 4.4.1 决策：单轨 Carrier 标记，不拆两个结构

`property_ref` 目前在代码里**尚未实现**（`schema/types.go` 的 `EntityTypeDef` 只有 `Properties`，无 `PropertyRefs`）。因此现在选「单结构 + 标记」是零迁移成本，且符合「坚决不搞双轨解耦」的一贯取向（见 [entity_type_contract_versioning]）。

```go
type PropertyDef struct {
    Type         string
    Required     bool
    Supply       SupplyDef   // 来历轴: kind + descriptor（取代已退役的 SemanticKind）
    Shape        string      // "point" | "windowed" | "series_ref" | "object_ref"
    // ...
    Carrier      string   // "inline" | "ref"  ← 判别标记
    // 下列仅当 Carrier=="ref" 时有效:
    RefType      string   // object_storage(object_ref) | timeseries_db(series_ref) | external_system
    RefID        string
    SnapshotAt   string
    ContentHash  string
    AccessPolicy string
}
```

> `RefType` 与 `shape` 对齐：`series_ref` → `timeseries_db`（读时桥接），`object_ref` → `object_storage`（采集时物化）。`SemanticKind` 已退役，引擎行为由 `Supply.Kind × Shape × Type` 派生（见 [本体契约]）。

`Carrier` 与 `supply.kind` 是两个正交的轴：`supply.kind` 说「值由谁供给」，`Carrier` 说「进没进语义层」，勿混用。

### 4.4.2 单轨比双结构更优：升降级是状态翻转，不是搬家

- **拆两个 map**：降级 = 从 `Properties` 删 + 插进 `PropertyRefs`，字段的身份 / 历史 / 溯源链断裂。
- **单结构 + marker**：降级 = `X.Carrier` 从 `inline` 翻成 `ref`，字段行不动，身份 / 历史 / 溯源全保留。

属性边界原则的升降级路径，在单轨下变成一次干净的状态迁移。

### 4.4.3 不变量：ref 绝不流进 Rule / OAG / quality_state

合并丢失了「编译器用两个类型物理隔离」的兜底。解法不是退回双轨，而是**把隔离从散落的 if 收敛到一个边界**：

> OAG / 规则引擎 / 契约 diff 不直接遍历 `Properties`，而是走统一访问器，在那一处过滤掉 `Carrier=="ref"`。一处守门，而非处处自觉。

ref 的原文被回钻读取后，任何抽取结果**不能直接写回 property**，必须重新走 Candidate → TrustGate → Reviewer（对齐属性边界原则「显式回钻例外」）。保证「原文能被 AI 看，但变成事实必须经治理」。

### 4.4.4 authoring 与存储分离

人写 model_pack YAML 时仍可保留 `properties:` 和 `property_refs:` 两段（对人清晰）；loader 读入时合并成一个 map 并打 `Carrier`。**YAML 双段给人看，内存 / MySQL 单表 + marker 给机器用。**

### 4.4.5 字段映射的目标：属性是携带来历声明的对象

`Carrier` 只回答「进不进语义层」。它的上游是一个更根本的问题：**字段映射的目标——property——的值究竟由谁供给？** 这由 [属性来历声明原则](../../10-principles/principle-property-resolution.md)（MUST 级）统一约束，本章的映射设计是它在采集侧的落地。

属性是携带「来历 × 形状」声明的一等对象，不是被动字段槽位。各轴在映射中的落点：

| 轴 | 取值 | 在 [采集适配] 的体现 |
|---|---|---|
| **supply.kind** | declared / sourced / derived / relational / stateful / none | 字段映射只对 `sourced` 且 `provider_type=system` 的属性有意义；declared 值写死在 pack、derived 在引擎、relational 走关系投影、stateful 在状态机、sourced+expert 是专家经验、none 是待接缺口，均不经连接器取数 |
| **timing**（sourced+system） | materialized / on_demand | materialized = 离线抽取落库；on_demand = 在线虚拟化（见 [4.5.2]） |
| **shape** | point / windowed / series_ref / object_ref | series_ref 锁 `sourced+system+on_demand`（TSDB 读时桥接），object_ref 锁 `sourced+system+materialized`（OBS 不可变文件），二者都是 `Carrier=ref`；windowed 锁 derived，不经连接器 |

供给者统一为 **SourceBinding**（[本体契约] 的供给者元模型）：data API 是 `provider_type=system`，专家经验是 `provider_type=expert`，二者同构。**字段映射只服务 system 供给者**——专家经验、derived、relational、stateful 根本不进取数通道。一个 data API 受单对象绑定约束（[本体契约] I1/I2），其字段被装配映射拆解、分发到**同一实体**的多个 sourced 属性。

> **跨对象聚合装配住在本层，不在 SourceBinding。** SourceBinding 受单对象绑定约束（I1/I2），只表达「同一实体的字段级映射」。当一次物理查询要同时填充聚合根 + 子实体 + 嵌入值对象（[4.3] 的对象级/关系级/字段级三级映射）时，这层跨对象装配由本章的 setup 装配脚本承担，本体侧的 SourceBinding 保持单对象语义映射——这是「简单好用」的收口：本体不背聚合复杂度，装配脚本是确定性的版本化资产。

> 各来历的真实占比待多个 model pack 落地后统计。早期草稿曾援引「sales-car 实测 declared 约 70%」——经核对该 pack 属性并无来历字段，那是把设计意图当成了实测，本章不再援引。

两个直接推论，约束本章设计：

1. **`property_ref` 不是独立来历，是 sourced 的退化情形**：`property_ref ≡ { kind: sourced, provider_type: system, timing: on_demand, carrier: ref, shape: series_ref }`——系统供给 + 读时桥接 + 不解析值只回钻。所以 [4.4] 用单轨 `Carrier` 标记而非新结构，与来历模型自洽。已物化的不可变文件（PDF/视频）是另一支退化态 `object_ref`（`timing: materialized`），落 OBS 按 ref_id 取。
2. **时序对象按业务身份分流，不平铺进本体**：有独立业务身份的「发生」建成时间戳化 Event/Entity 流（每点一对象，如 SpeechEvidence、状态转移）；只是测量读数的（每秒车速类）原始序列下沉 TSDB（series_ref），本体只留 `kind=derived, shape=windowed` 衍生量。红线恒定：**本体声明、引擎执行，值在事实库或桥接，本体不持有计算与原始序列。**

---

## 4.5 setup 映射流程与双通道取数

### 4.5.1 setup 期：建映射（一次性，人工签字）

```mermaid
flowchart LR
    TPL["映射模板预填<br/>(命中 source_archetype<br/>则复制方案包配方)"]
    EXP["源元数据探索<br/>(发现表/字段/类型)"]
    SEM["字段语义描述<br/>(LLM 辅助建议)"]
    IDR["identity 先定<br/>(认领同一对象的规则)"]
    IDV["identity 预览验证<br/>(样例: 匹配/重复/冲突)"]
    FM["字段映射 + 对象装配<br/>(field_map / AssemblyPlan)"]
    CHK["人工校验<br/>(质检 + 签字定版)"]
    SCR["确定性映射脚本<br/>(版本化资产)"]
    TPL --> EXP --> SEM --> IDR --> IDV --> FM --> CHK --> SCR
```

setup 的第一步是**命中复用**：装方案包时若带了匹配此源类型（`source_archetype`）的 `SourceMappingTemplate`（[本体封装]），先把模板的 `field_map` / `identity_map` 复制成租户实例的初值，FDE 在已有配方上微调，而非从零映射。命中模板时 FDE 工作量从"建映射"降为"核映射"。LLM 在探索和语义描述阶段提供**建议**，但映射定版必须人工校验签字。说话人原话量级参照：500 字段两天可映射完；**标准应用/命中模板可预置映射，非标企业数据走完整 setup**。

#### identity 先行：认领同一对象是 setup 的第一裁决

注意流程里 **identity 排在 field_map 之前**——这不是顺序偏好，是结构必然。identity_map 决定"源里哪些行算同一个业务对象"，它界定的是**事实库里一个对象的边界**，是事实存储的主键完整性约束。identity 错 = 事实库里对象被拆开或被并错，是结构性损坏，不是字段质量小瑕疵；此时字段映射再准也落在错误的对象上。所以必须先把对象认出来，再谈给它的属性填值。

identity 在 setup 期是一条**预览验证回路**，不是填一个 `identity_map` 字段就完：

```mermaid
flowchart LR
    R["① 定 identity 规则<br/>(选哪些源字段认领)"]
    T["② 样例试跑<br/>(拿真实样例数据匹配)"]
    D["③ 看结果<br/>(命中 / 重复 / 漏配 / 冲突)"]
    F["④ 调规则 or 签字"]
    R --> T --> D --> F
    F -. 不通过回调 .-> R
```

FDE 在签字定版前，必须用真实样例数据看到：这套 identity 规则把多少行认成同一对象、有没有把两个对象并成一个（过度合并）、有没有把一个对象拆成两个（漏认）、跨源记录能不能对齐（如 CRM 的 `lead_id` 和试驾系统的 `phone+store+time` 指向同一销售机会）。这些是 setup 期就要暴露、人工裁决的，不能拖到运行期。

**与 [事实入库] 的关系：同一把钥匙，两个时刻用。** identity 规则的**裁决逻辑**归 [事实入库] 的 Identity Resolution（运行期对入库候选做去重与合并裁决）——本章不复制、不另立一套。本章只多用它一次：在 setup 期拿样例数据**预跑**同一套 Identity Resolution，把裁决结果提前展示给 FDE 看、供其调规则。setup 预览与运行裁决共用一套规则与一套解析器，差别只是"拿样例试"还是"对真实候选裁"。这样 identity 规则一次定版、两处一致，不会 setup 配一套、运行又是一套。

### 4.5.2 运行期：两种通道，共用同一份映射

映射表是同一张，区别只在数据怎么流过来：

```mermaid
flowchart TB
    MAP["确定性映射脚本"]
    subgraph OFF["离线 / 抽取型 (offline)"]
        SCH["调度触发"] --> EXT["抽取 → RawEvidence"] --> CAND1["Candidate"]
    end
    subgraph ONL["在线 / 虚拟化型 (online)"]
        TASK["task 执行时"] --> ROMA["经 Roma/API 实时拉"] --> CAND2["即时装配 (不落盘)"]
    end
    MAP --> OFF
    MAP --> ONL
    CAND1 --> FI["[事实入库]"]
    CAND2 --> FI
```

| 通道 | 何时取数 | 是否落盘 | 适用 |
|---|---|---|---|
| **离线 / 抽取型** | 周期调度灌入 | 是，落 RawEvidence → 沉淀 Entity | 相对稳定、要沉淀、要溯源的数据 |
| **在线 / 虚拟化型** | task 执行时实时拉 | 否，数据不复制进来 | 实时、量大不宜拷盘、合规上不能落地 |

两者都**先过同一份映射**，差别仅是取数动作是「调度时灌」还是「用时拉」。

### 4.5.3 映射回流：模板 ↔ 实例 ↔ 候选

setup 命中模板（[4.5.1]）是"配方 → 实例"的下行；要让配方库**越攒越厚**，必须有"实例 → 配方"的上行回流，否则每个租户的映射劳动都蒸发，方案包的横向资产永远不增厚。

```mermaid
flowchart TB
    TPL["方案包 SourceMappingTemplate<br/>(出厂配方, 跨租户)"]
    INST["租户 source_field_binding<br/>(实例, FDE 微调签字)"]
    RUN["运行验证<br/>(命中率 / 纠错次数 / 人工干预度)"]
    CAND["MappingTemplateCandidate<br/>(模板候选)"]
    TPL -->|安装时复制| INST
    INST --> RUN
    RUN -->|高质量绑定| CAND
    CAND -->|治理审批| TPL
```

- **下行（复制）**：装包命中 `source_archetype` 时，模板 `field_map` 复制成租户实例初值。
- **上行（沉淀）**：运行期表现好的租户实例（高命中、低纠错、低人工干预）经治理审批，沉淀为模板候选回流方案包——或提升既有模板的 `confidence`，或新增覆盖一个此前没有配方的 `source_archetype`。
- **不新建治理机制**：上行复用 [认知中心] 飞轮治理与 [事实入库] 的候选→审批姿态（异常 inbox → 候选 → 审批），FDE 现场贡献走 declared 自审批坍缩流（留审计、跳重型 gate，见 [本体契约] declared 直编）。
- **边界不破**：回流的是**映射配方**（数据设定），进的是**方案包资产**，不是本体契约。这与 [4.1.1] 铁律一致——配方进方案包不等于映射进契约。

### 4.5.4 Roma：对外接入的最小权限网关

对**内**「不直连数据库」已被 Registry 边界解决（harvest 禁止直接操作数据库）。对**外**数据源访问需要一个对应的边界组件——Roma：

- 所有外部访问经 Roma / API，**不开数据库 socket 给 Agent**。
- 数据是**虚拟桥接**，不全量拷盘（在线通道尤其如此）。
- Roma 管权限：用户授权 → 连接器 / API 权限 → workspace 内可见资源 → task 上下文裁剪 → Agent 消费。
- **否决虚拟表（Trino 类）直连方案**——它开了过多权限；真实运作应少开权限，只允许授权范围内的 API 访问。

> Roma 是把「harvest 不直连 DB」这条既有铁律**外延到外部数据源**：Agent 不碰 DB socket，只走 Roma 管控的 API。详见 [A2-架构决策] 的 Roma ADR。

---

## 4.6 与既有铁律的对齐

这次设计**不推翻**现有架构，反而验证并延续了多条核心边界：

| 设计点 | 对齐的既有约束 |
|---|---|
| 映射不进本体、只描述源 | 属性边界原则、「本体是认知层不是存储层」 |
| 运行期不跑 LLM、确定性脚本 | 「indexer is sole writer」、[事实入库]「不变式平台化」 |
| Roma 对外网关 | 「harvest 禁止直接操作数据库」的对外延伸 |
| 单轴管理、映射下钻可见 | [认知中心]「殊相不可枚举」 |
| 「动态 / 越用越聪明」归位 | 不是新开可编辑全能层；动态指数据飞轮回写策略 + L4 生成候选升 L1，契约变更仍走治理 |
| 只接入不爬取 | 总纲「不做爬虫，只做接入」 |
| 不引入 DDD 重型机制 | 「容忍时延，拒绝复杂」 |

**关键澄清**：讨论口语的「L0 不可见 / L1 动态层」与本体注册表的 L1、数据分层的 L0–L6 **不是**一一对应。「workspace 动态层」对应的是 L5 策略配置 + 方案市场租户实例化，**不是**让用户自由编辑本体契约。本体（业务对象）始终是唯一契约源，下层不得私改。

---

## 4.7 落地差距

诚实记录现状与目标的距离：

| # | 项 | 现状 | 目标 |
|---|---|---|---|
| 1 | `property_ref` / `Carrier` | 代码零实现，仅原则文档概念 | `PropertyDef` 加 `Carrier` + ref 字段；loader 解析 `property_refs:` 段；store 持久化 |
| 2 | 统一访问器 | 无 | OAG / 规则引擎 / 契约 diff 经统一访问器过滤 `Carrier=="ref"` |
| 3 | `EntityTypeDef.Sources` | 残留耦合，`projection/projector.go` 仍读 | 抽走；改由 `source_registry.target_entity` 反向引用；同步调整投影逻辑 |
| 4 | 字段级映射表 | `source_registry` 只到源粒度 | 新增三级映射载体 `source_field_binding`（对象 / 关系 / 字段），带 source_field、target、transform、channel、校验签字、版本；初值可从方案包 `SourceMappingTemplate` 复制（见 [4.5.1]/[4.5.3]） |
| 5 | Roma 网关 | 架构无落点 | 立 ADR；定义权限模型与虚拟化桥接接口 |
| 6 | 升降级治理管道 | 无 | property_ref ⇄ property 经 Candidate → TrustGate → Reviewer，禁止旁路 |

> 注意：现状代码里的 `PropertyDef.SemanticKind` / `SourceDef` / `StorageDef` 是旧的「来源 / 存储路由」提示，**不等于** property_ref 桥链接，勿误当已实现。新设计已用 `supply` 取代 `SemanticKind`（见 [本体契约]），存量字段由 loader 一次性归一后丢弃。

---

## 4.8 Phase 1 最小闭环

上面的对象（SourceBinding / AssemblyPlan / source_field_binding / SourceMappingTemplate）拼起来是完整能力，但第一版**不全做**，否则会做成一个半成品低代码 ETL。Phase 1 只收口**一条端到端可签字的单源闭环**，从业务对象下钻进入（不设映射顶级入口，[4.1.2]）：

```mermaid
flowchart LR
    A["选 EntityType<br/>(从业务版图下钻)"]
    B["看供给需求<br/>(哪些属性/关系待供给)"]
    C["identity 先定<br/>(预览: 匹配/重复/冲突)"]
    D["配单源 field_map"]
    E["样例 preview<br/>(生成 EntityCandidate)"]
    F["人工签字"]
    G["只读 mapping 资产<br/>+ 来源覆盖/缺口"]
    A --> B --> C --> D --> E --> F --> G
```

| Phase 1 做 | 说明 |
|---|---|
| 单源 → 单 EntityType 映射 | 一个 SourceBinding 的 identity_map + field_map，覆盖最常见情形 |
| identity 预览回路 | 样例数据试跑 Identity Resolution（[4.5.1]），暴露重复/冲突，签字前必看 |
| 样例 preview EntityCandidate | 用样例源数据走一遍确定性映射，看候选长什么样，不入库 |
| 签字定版为只读资产 | 定版后 mapping 变只读，改要重新签字 |
| 来源覆盖 + 缺口展示 | 读 [事实消费] SourceSupplyView，看这个对象供给到哪、缺什么 |

| Phase 1 不做 | 推迟到 | 原因 |
|---|---|---|
| 跨源 join / 多源 AssemblyPlan 编辑器 | Phase 2 | 复杂装配先由采集侧脚本提供，前端只读展示"还依赖哪些源、由装配脚本生成" |
| 拖拽式 ETL 编排 | 不做 | 会把产品打回数据集成工具，违背单轴原则 |
| 全自动 AI mapping | Phase 2+ | LLM 只在 setup 出建议，定版必须人工签字（[4.1.3]） |
| 映射模板回流审批 | Phase 2 | `MappingTemplateCandidate` 上行（[4.5.3]）先留接口，不接全流程 |
| 多版本 diff / 复杂血缘图 | Phase 2 | 先单版本可用，diff 是治理增强 |

收口判据：**Phase 1 让一个 FDE 能对一个业务对象、接一个源、认对身份、映对字段、看到候选、签字定版，并看到这个对象还缺什么。** 这条单源闭环跑通，AssemblyPlan 的多源装配、模板回流、健康传导再按 gap 清单（[4.7]）逐项加。

---

## 4.9 本质结论

> [采集适配] 的核心是一份**聚合装配映射**：业务对象（聚合根）可能跨多表多源，由根 + 子实体（Relation）+ 值对象（嵌入 property）拼成。setup 期 LLM 辅助、人工校验定版成确定性脚本；运行期接两种通道——离线抽取（落盘沉淀）或在线虚拟化（经 Roma 实时拉、不复制）。映射的每个目标分流到 `property`（进语义层）或 `property_ref`（桥链接，单轨 Carrier 标记）。
>
> 贯穿全章的判据只有一条：**映射是数据设定，不是知识 → 不进本体。** 系统单轴管理，业务对象为核心，技术维度（映射 / 连接器 / 源元数据）从属、下钻可见、绝不抬成平行管理轴。本体永远描述「业务对象是什么」，连接器永远描述「这家公司怎么把它拼出来」，依赖单向。
