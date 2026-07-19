# 架构设计强约束：属性来历声明原则

> 适用范围：dintal 全平台所有 model pack 设计、EntityType / Property 扩展、本体审批、采集映射、属性承载决策、供给者（data source / 专家经验）注册
> 约束级别：MUST（违反即打回）
> 关联原则：[principle-property-boundary.md] 本体属性边界（本原则承接其"进本体 vs 桥链接"之后的"值怎么来"问题）/ [principle-fact-vs-reasoning.md] 事实与事理边界（本原则的红线由其推出）/ [principle-model-traceability.md] 数据模型可追溯性

## 原则声明

**属性是携带"来历声明"的一等对象，不是被动的字段描述。本体声明属性的值由谁供给、什么形状，引擎负责执行，值落事实库或实时桥接——本体不持有计算、不持有原始序列、不持有值。**

一个属性要回答三个问题，缺一不可：

1. **是什么**（语义身份）：type / validation / plasticity / natural_language_definition。
2. **来历**（supply）：值由谁供给——人、系统、引擎计算、他对象投影、还是来历待接。
3. **什么形状**（shape）：值是点、时间窗聚合，还是序列引用。

`property_boundary` 原则解决「这个字段该不该进本体语义层」；本原则解决其后一步：「进了之后，它的值由谁供给、什么时候解析、什么形状」。

## 为什么属性必须升格为对象

今天的 `PropertyDef` 是字段描述（type / searchable / sortable / vectorized），是被动槽位。但本体的认知价值恰恰在属性上——`action_text`、`correction_condition`、`weight_percent` 这些属性本身就是「销售这件事该怎么做」的行业知识。属性是一等认知单元，理应携带「这个知识从哪来、由谁维护、怎么演进」的策略，而不只是描述「值长什么样」。

> **判据：属性承载的是知识价值，不是存储槽位。所以它必须能声明自己的来历与解析策略。**

升格采用 **A 模式**：脊梁仍是实体，属性是挂在实体下的厚对象，不独立成图节点；共享属性靠 pack 级 `$property_defs` 定义池引用，运行期身份仍是 `(实体实例 × 属性 key)`。

## 一、来历（supply）：值由谁供给

**来历是属性的一等轴，是一个按 `kind` 判别的联合（tagged union）。** meta-schema 固定六个变体，pack 命中哪个填哪个。来历的本质不是溯源标签，是**变更权威**——谁有资格改这个值、通过什么路径改。属性定义层这根轴叫 `supply`（供给）；它与实例值运行期的事实溯源记录 `entity_provenance` 是两层不同的东西，命名上分开以免混淆。

| kind | 值由谁供给 | descriptor（载荷） | 变更权威 | sales-car 例子 |
|---|---|---|---|---|
| **declared** | 值直接写在 pack，无上游供给者 | `declared_value`（值即在 model pack） | pack 即权威，改 = pack 版本升级 | `action_text`、`weight_percent`、`is_must`、所有 code/name/sequence |
| **sourced** | 一个供给者（人或系统，见 §二） | `source_ref` → SourceBinding | 由该供给者的重新供给路径决定 | system: `transcript_text`、`detected_keywords`、`duration_seconds`；expert: `correction_condition`（需追溯专家时） |
| **derived** | 引擎按事理计算 | `logic_ref` → LogicDef | 依赖属性变 → 引擎重算，人不能直接写 | 销量 rollup、转化率（BI 类 pack 才有） |
| **relational** | 投影自他对象 | `relates_to` + projection | 跟随目标实体，本身无独立值 | `process_code`、`stage_code`、`belong_to` |
| **stateful** | 状态机随事件转移 | `state_machine_ref` → 实体级状态机 | 只能合法事件触发转移，不能直接赋值 | `status`、`status_flow` |
| **none** | 尚未接入（缺口） | ∅ | 已识别的知识槽位，来历待接 | 待识别的认知槽位 |

三条硬结论：

1. **`declared` 是主力，不是 `sourced` 的特例。** 知识本体里大量值（SOP 文本、权重、序号、编码）就写在 pack 里、没有上游供给者——它是骨架知识本身。把它们塞进带供给者的 `sourced` 是错的：它们无 `source_ref`、无 `provider_type`，pack 就是权威。这与「属性=计算」一样，是要警惕的 BI 思维误植。
2. **`declared` 与 `sourced+expert` 的边界 = 要不要追溯供给者。** 只是契约内容、无具名上游 → `declared`（占大头）；值是某位具名专家的判断、要追溯是谁、要能标记其经验后来被证伪 → `sourced + provider_type=expert`。判据见 §二。
3. **`none` 是诚实的一等态**：一个属性可以先作为「被承认的知识槽位」存在、来历待补。这是知识飞轮里一个显式 gap，而不是被悄悄塞个空值假装有数据（见红线 I9）。

> **descriptor 一律是指针，不是内联定义。** `derived` 持 `logic_ref` 指向一等 LogicDef、`stateful` 持 `state_machine_ref` 指向实体级状态机、`sourced` 持 `source_ref` 指向 SourceBinding——计算逻辑、状态流转、字段映射的单一真相都在被指向的对象里，属性只持引用。**严禁在属性内联 `expr` / `transitions` / `field` 形成第二套匿名事理**：那会让引擎面对「查 LogicDef 还是 parse 属性里的 expr」的二义，也绕过了事理的 `resolution`、依赖图、单测能力。

> **占比的诚实标注**：上表「例子」列的归类是站得住的设计判断，但**精确百分比不可作为实测援引**——现有 pack 的属性并无 `supply` 字段，只有正交的 `semantic_kind`（其值 structural/stateful/relational）。可数的硬数：relational 4 个、stateful 3 个、derived 0 个（70 属性中）；declared 为主力、sourced 为少数，是对 63 个 `structural` 属性的人工判断，非字段普查。真实占比待多 pack 落地后统计回填。

## 二、供给者统一为 SourceBinding：人和系统对称

`sourced` 来历的属性持有的不是供给者本身，是一个 `source_ref` 指针，指向独立的 **SourceBinding** 对象。**property 从不"拥有"供给者**——这与 `relational` 属性持 `relates_to`（指针）、EntityType 独立存在是同一模式。

> **判据：供给者会变更、有来历、被多个属性共享、需要单一地方回答「它还可信吗」。data API 与专家经验在这四点上完全同构，因此是同一类对象。**

```yaml
SourceBinding:                    # 通用"值的供给者"，不专指 data API
  key
  provider_type:  system | expert   # ★碳基/硅基的区别下沉到这里，property 不关心
  binds_entity:   EntityType        # 单对象约束：绑定到恰好一个实体（见 I1/I2）
  descriptor:
    when system:  { connector_ref, timing: materialized|on_demand }   # 接工作区 Connector
    when expert:  { expert_identity, confidence: experiential, captured_by_fde, captured_at }
  field_map:      { field → property_key }   # 单一真相在此；系统源多字段，专家源可能仅一个文本字段
  identity_map:   { field → identity_prop }  # 用哪些字段认领本实体的实例
```

两段式，别让一个对象既管语义又管连接：

- **SourceBinding（本体侧，L1，随 pack 走）**：语义契约——绑哪个实体、字段怎么映、用什么认领实例、provider 是人还是系统。可评审、可版本化。
- **Connector（工作区侧，运行时，随环境走）**：物理连接——endpoint / 认证 / 刷新调度 / 健康。`provider_type=system` 时由 `descriptor.connector_ref` 指向。

这条 `SourceBinding → connector_ref → 运行时 Connector` 的接缝，与 [A5-元模接缝] 的 `ActionDef.SkillRef → 运行时 Skill` 同构：**本体只声明「从哪个供给者取」，连接的 endpoint / 认证 / routing 归运行时管，本体不持有连接细节。**

### 统一带来的演进红利

一条 SOP 先由专家口述（`provider_type=expert`），半年后接入 CRM 能自动算（`provider_type=system`）：属性纹丝不动，换的只是它引用的 SourceBinding（或同一 binding 的 provider_type 演进）。**不搬家**——与「单轨 marker 翻转、身份/历史/版本链不断裂」是同一品味。

### 取舍诚实

统一后，「这是人的经验」在 property 层不再一眼可见，要跟着 `source_ref` 跳进 SourceBinding 看 `provider_type`。代价是「查所有专家来历属性」多一跳 join。接受此代价，换 property 层人/系统彻底同形、可无痛演进——除非未来「碳基/硅基」区别在 property 层高频到必须一眼可见，否则统一更优。

## 三、时机（timing）：值什么时候解析

**时机只对 `kind=sourced` 且 `provider_type=system` 有意义。** 专家经验、derived、relational、stateful 的值就在那儿或由引擎/状态机维护，没有 online/offline 之分。

| timing | 含义 | 对应 [采集适配] 通道 |
|---|---|---|
| **materialized** | 调度时物化落库（offline） | 离线 / 抽取型连接器 |
| **on_demand** | 读时经 Roma 实时桥接（online） | 在线 / 虚拟化型连接器 |

> **online / offline 不是顶层支柱，是 system 供给者下的时机子选项。** 把它抬到和「计算」并列，是把集成的子问题误当成全局维度。

## 四、形状（shape）：值是点、窗，还是序列

时序不是新的来历，是值的**形状**。一旦值是序列形状，它被强制导向合法归宿，不允许平铺进本体（承接 `property_boundary` C1：秒级流数据原值禁止进本体）。

| shape | 含义 | 强制耦合 |
|---|---|---|
| **point** | 单个当前值 | 任意 kind |
| **windowed** | 时间窗聚合量 | 锁定 `kind=derived`，必须带 window 声明 |
| **series_ref** | 原始时序序列（读时桥接） | 锁定 `kind=sourced + system + on_demand`，不解析值只回钻（TSDB） |
| **object_ref** | 已物化的不可变文件（采集时落 OBS） | 锁定 `kind=sourced + system + materialized`，按 ref_id 取（PDF / 视频 / 大对象） |

shape 与 kind 强耦合，不是独立自由维度，是约束传播。`series_ref` 与 `object_ref` 都用 `carrier=ref`（不直接成事实），区别在**时机**：序列是读时按需桥接（on_demand，原值在 TSDB 不物化），文件是采集时已物化（materialized，原文件在 OBS 不可变）。把两者都锁成 on_demand 会让 OBS 的 PDF/视频 ref 无家可归，故必须分列。

### 时序对象的两个合法家

```
一段随时间发生的东西
  ├─ 每个点是有业务意义的"发生"（有独立业务身份）
  │     → 建模成时间戳化的 Entity / Event 流（每点一个对象）
  │     例：SpeechEvidence（一次会话 = 一个对象）、状态转移、进店事件
  │
  └─ 每个点只是"测量读数"（无独立业务身份）
        → 原始序列下沉 TSDB（series_ref），本体只留 windowed 衍生点值
        例：每秒车速、设备温度
```

判据与 [principle-fact-vs-reasoning] 的「状态做一等公民」「停留时长是触发引擎输入」一致：**有独立业务身份 → 一等公民事件流；只是测量信号 → TSDB + 衍生量。**

**实测缺口（sales-car）**：纠偏事理本身已是结构化的一等 LogicDef（`logic.yaml`，标 `supply.kind=expert`，见 §九）。但它们读的时序信号——「对话超过 4 个轮次 / 1 分钟」「连续 2 分钟静默」「停留时长」——目前还散在事理的 `expression` 里（如 `dialog_turns > 4`、`silence_seconds >= 120`），没建成结构化属性。这些信号应是 `kind=derived, shape=windowed` 的时序衍生量，由触发引擎统一计算供事理读取，而非每条事理各自从原始字段算。

## 五、红线与不变量（MUST，违反即打回）

**本体声明来历，引擎执行，值在事实库或实时桥接。本体不持有计算、不持有原始序列、不持有值。**

| # | 不变量 |
|---|---|
| **I0** | `kind=declared` ⟺ 无 `source_ref`、值由 `declared_value` 持有、carrier=inline、引擎永不主动刷新、改 = pack 版本升级 |
| **I1** | `kind=sourced` ⟺ `descriptor.source_ref` 指向一个 SourceBinding，且其 `binds_entity` = 本属性所属实体 |
| **I2** | 一个 SourceBinding 的 `field_map` 只能落到 `binds_entity` 的属性，不得跨实体（单对象集成约束）。跨对象的聚合装配映射不在 SourceBinding 内，下沉到 [采集适配] 的装配脚本层 |
| **I3** | `shape=windowed` ⟹ `kind=derived` ∧ 其 `logic_ref` 指向的事理带 window 声明 |
| **I4** | `shape=series_ref` ⟹ `kind=sourced` ∧ `provider_type=system` ∧ `timing=on_demand` ∧ `carrier=ref`（原始时序，TSDB，读时桥接不物化） |
| **I4b** | `shape=object_ref` ⟹ `kind=sourced` ∧ `provider_type=system` ∧ `timing=materialized` ∧ `carrier=ref`（不可变文件，OBS，采集时物化按 ref_id 取） |
| **I5** | `carrier=ref` ⟹ 不进 Logic / OAG / quality_state（OAG/事理引擎/契约 diff 走统一访问器，一处过滤，而非处处自觉） |
| **I6** | `provider_type=expert` ⟹ `descriptor.expert_identity` 必填、值由 SourceBinding 的 `assertions` 持有、carrier=inline、引擎永不主动刷新、改 = FDE 重授权 + 版本升级 |
| **I7** | `property_ref ≡ {kind:sourced, provider_type:system, timing:on_demand, carrier:ref, shape:series_ref}`，是退化态，不单列独立来历 |
| **I8** | supply 的六个 kind、SourceBinding 的 provider_type 均平台固定，pack 不可新增（乌龟到底，防无限递归） |
| **I9** | `kind=none` ⟹ 它是一个**已识别但来历未接的缺口**，不得产出 verified 事实（没来历就不能当可信事实，登记为知识飞轮 gap） |

红线细则：

- `derived` 属性：本体只存 `logic_ref`——「它由哪条一等事理算出」的**声明**；事理内部的表达式 / 依赖属性 / 时间窗都在 LogicDef 里，重计算在引擎 / pipeline，本体不跑计算、不内联表达式。
- `series_ref` 属性：本体只存定位器，原始时序在 TSDB；本体不存序列。
- `object_ref` 属性：本体只存 ref_id，不可变文件在 OBS（采集时已物化）；本体不存文件内容。
- `sourced + on_demand`：值不物化，读时桥接；本体不缓存原值。回钻读取的原文若要变成事实，仍须走 Candidate → TrustGate → Reviewer，不得旁路写入（承接 [principle-property-boundary] 显式回钻例外）。

违反红线 = 本体从「认知层」退化成「计算层 / 存储层」，直接抵触总纲「本体是认知层，不是存储层」。

## 六、属性描述的完整形态

```
PropertyType = {
  # 语义身份
  type, validation, plasticity, natural_language_definition, display
      # ↑ 对 provider_type=expert 的经验属性，natural_language_definition 几乎 = 值本身

  # 来历（本原则核心，属性定义层这根轴叫 supply）
  supply:
    kind:  declared | sourced | derived | relational | stateful | none
    descriptor:                       # 按 kind 取一支，meta-schema 固定六支，一律是指针/值，不内联逻辑
      declared   → { declared_value }                       # 值即在 pack，无供给者
      sourced    → { source_ref → SourceBinding, timing? }  # 字段映射在 SourceBinding.field_map；timing 仅 system 有意义
      derived    → { logic_ref → LogicDef }                  # 计算逻辑/依赖/窗口在 LogicDef，不内联 expr
      relational → { relates_to: EntityType, projection }
      stateful   → { state_machine_ref → 实体级状态机 }       # 转移在实体级状态机，不内联 transitions
      none       → { }                                      # 缺口，来历待接

  # 值形态（与来历正交）
  carrier:  inline | ref                # inline=是事实；ref=只回钻，永不直接成事实
  shape:    point | windowed | series_ref | object_ref

  # 治理谱系（与来历无关，始终要有）
  lineage:
    property_version                    # 属性级独立版本（MM.NNNN 单轨，对齐契约版本原则）
    deprecation                         # 可弃用不删
    closes_gaps:[...]                   # 它填补哪个认知缺口，接知识飞轮
    lineage_policy: full | origin_only | none   # 实例值溯源记录深度（与 supply.kind=none 不同义，勿混淆）
}
```

authoring 与存储可分离：model pack YAML 对人可读地分段书写，loader 读入时归一为带 supply / shape 标记的统一结构。`field_map` 的单一真相在 SourceBinding，不在 property。`lineage_policy` 管「实例值要不要留审计链」，与 `supply.kind=none`（来历未接缺口）是两回事——历史上都写作 `provenance: none` 导致歧义，现已分名。

## 七、不做什么（拒绝过度设计）

| 不做 | 原因 |
|---|---|
| 把**具名专家经验**与系统拆成两个顶层 supply kind | 二者作为供给者同构，统一进 `sourced` + `provider_type`；按碳基/硅基切顶层轴是切错维度。注意：这只统一「有供给者」的二者，**不吞并 `declared`**——pack 写死、无上游的值仍是独立的 declared |
| 把 `declared` 并进 `sourced+expert` | declared 无供给者、无 source_ref，pack 即权威；硬塞进带 expert_identity 的 SourceBinding 是错的。declared 是主力来历，必须独立 |
| 在属性 descriptor 内联 `expr` / `transitions` / `field` | 会形成第二套匿名事理/状态机/映射，与一等 LogicDef / 实体状态机 / SourceBinding.field_map 双轨，引擎面对二义。descriptor 一律持 `logic_ref` / `state_machine_ref` / `source_ref` 指针 |
| 新增 TimeSeries 一等类型 | Event/Entity 流 + derived/series_ref 已覆盖全部真实场景；OT 场景真来了再说 |
| 让 timing 成为全局轴 | 只对 `sourced + system` 有意义 |
| 在本体内执行计算 | 红线：本体声明，引擎执行 |
| 把 supply kind 各态的占比写成「已实测分布」 | 当前 pack 元模型里 supply 字段尚不存在，谁是主力是**待多 pack 验证的设计假设**，不得伪装成实测数据 |

> **诚实标注**：早期草稿曾写「sales-car 实测 declared 约 70% / integrated 15% / …」。经核对，现有 pack 的属性根本没有来历字段（只有正交的 `semantic_kind`，且其值为 structural/stateful/relational），那组分布是把设计意图当成了实测。本原则不再援引该分布；supply 各态的真实占比，待多个 model pack 落地后统计回填。

## 八、semantic_kind 退役：行为由 supply × shape × type 派生

旧 `semantic_kind`（structural/stateful/relational/derived/temporal）把两件事混在一根轴上：**来历**（relational/derived/stateful——值从哪来）和**行为**（structural/temporal——怎么缓存/冲突）。本原则把来历抽进 `supply` 后，这根轴**正式退役**，不再由 pack 作者手填。

退役的理由是它与 `supply` 不正交、会逼出自相矛盾的 YAML：`semantic_kind=derived` 与 `supply.kind=derived` 必须成对出现，写错就是运行时异常。引擎需要的「缓存/冲突/存储路由」行为，改由 `[ supply.kind × shape × type ]` 的复合签名联合推导：

| 原 semantic_kind | 退役后由什么推导 |
|---|---|
| `derived` | `supply.kind=derived`（派生行为：依赖变则重算，不走人工冲突策略） |
| `relational` | `supply.kind=relational`（投影行为：跟随目标，进图库） |
| `stateful` | `supply.kind=stateful`（状态行为：只合法事件转移） |
| `temporal` | `supply.kind=sourced + shape=series_ref`（时序行为：TSDB，读时桥接） |
| `structural` | `supply.kind ∈ {declared, sourced} + shape=point`（低频结构行为：按 type 控缓存） |

L0 validator 据此推导即可，不再要 pack 作者填一个会与 supply 打架的冗余枚举。`semantic_kind` 在元模型与 schema 中删除，存量 pack 的旧字段由 loader 一次性归一后丢弃。具体落地见 [01-本体契约]。

## 九、事理也携带来历：LogicDef 与 PropertyDef 对称

属性升格为携带 `supply` 的厚对象，解决的是「**事实**的值由谁供给」。事理（LogicDef）是同一枚硬币的另一面——它同样是有来历的知识单元，理应携带对称的 `supply` 轴。这与 [principle-fact-vs-reasoning] 一致：本体存事理、事实库存事实；我们给了事实的承载者一根来历轴，事理的承载者也该有。

**事理来历的本质同样是变更权威**——谁有资格改这条事理、通过什么路径改：

| kind | 这条事理由谁供给 | descriptor（只放来历/归属，事理体仍在 intent/expression） | 变更权威 |
|---|---|---|---|
| **declared** | 架构师写死在 pack 的契约级硬约束 / 不变式（主力） | ∅ | pack 即权威，改 = pack 版本升级 |
| **expert** | 具名领域专家口述的 SOP 启发式（纠偏事理属此） | `expert_identity / confidence / captured_by_fde / captured_at`（复用 SourceBinding.expert 归属字段） | 改 = FDE 重授权 + 版本升级 |
| **learned** | 知识飞轮从运行信号学出的新事理 | `learned_from / review_status / approved_by` | 改 = 飞轮闭环重新验证；**未过 review 不可信**（对称于候选事实过 TrustGate，见 [principle-knowledge-learning-flywheel]） |
| **sourced** | 从监管 / 合规系统同步的事理（少数） | `source_ref → SourceBinding` | 改 = 供给系统重新供给 |

三条对称结论：

1. **declared 是事理的主力来历**，对称于属性。契约级不变式（「成交价≤指导价」）无具名上游，pack 即权威——不要硬塞进带 expert_identity 的来历里。
2. **declared 与 expert 的边界 = 要不要追溯供给者并把事理当可证伪判断。** 这与属性的 declared/sourced+expert 边界是同一判据。某位销售专家口述的纠偏 SOP 是 `expert`：要追溯是谁、要能在它被证伪时标记下线。
3. **事理来历集合比属性窄**：`relational/stateful` 对事理无意义，事理来历的真实集合是 `{declared, expert, learned, sourced}`。形状一样（来历 = 变更权威），枚举更窄。

> 注意区分轴的归属：`resolution.kind`（reasoning / deterministic / hybrid / model / orchestrated）说「这条事理**怎么被裁决**」，是裁决轴，默认 reasoning（智能基线，见 [principle-ai-native-design]）；`supply`说「这条事理**从哪来、谁能改**」，是来历轴。二者正交——一条 expert 供给的事理照样可以 `resolution.kind=hybrid`。

**sales-car 落地**：`logic.yaml` 里的纠偏事理（`RULE-SALES-APPOINTMENT-CHECK` 等）本就是结构化的可裁决 LogicDef，缺的只是来历轴；它们标为 `supply.kind=expert`，归属到具名销售教练。契约校验类（`RULE-SALES-MUST-ACTION-HAS-CORRECTION` 等）标为 `declared`。

## 原则总结

> 属性是携带「来历 × 形状」声明的一等对象。来历是一根一等轴 `supply`（declared / sourced / derived / relational / stateful / none）：`declared` 是值写死在 pack（`declared_value`）、无上游供给者的**主力来历**；`sourced` 把**具名专家经验和系统（data API）统一为供给者**，property 只持 `source_ref` 指向独立的 SourceBinding，碳基/硅基下沉为 binding 的 `provider_type`。`derived` 持 `logic_ref`、`stateful` 持 `state_machine_ref`，计算与状态逻辑留在一等事理/状态机里，descriptor 永远是指针不内联。declared 与 sourced+expert 的边界 = 要不要追溯供给者并把值当可证伪判断。时机（materialized / on_demand）只是 system 供给者的子选项；时序是值的形状（point / windowed / series_ref / object_ref），序列禁止平铺进本体，按「有无业务身份」分流为事件流或 TSDB 衍生，文件按 object_ref 落 OBS。`none` 是诚实的缺口态，不产 verified 事实。`semantic_kind` 已退役，引擎行为由 `supply × shape × type` 派生。红线恒定：**本体声明、引擎执行、值在事实库或桥接，本体不持有计算与原始序列。**

沉淀位置：`architecture/10-principles/principle-property-resolution.md`（MUST 级，登记于 principles.md）。

