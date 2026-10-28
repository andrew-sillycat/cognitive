# 元模型驱动的知识引擎对比:KAG/OpenSPG 与 dintal 本体

> 2026-07-09 · 深度研究 · 竞品对标
>
> 方法:**元模型驱动对比**——不比功能、不比界面,只比两套系统的"生成核"(元模型)。依据 `dao-generates-architecture-principle`:道生一(元模型)、一生二(本体+数据)、二生万物(日抛应用)。元模型是"一",是一切的生成源。比元模型,就是比两套系统各自能生成什么、生成不出什么。
>
> 素材来源(实测,非记忆):
> - OpenSPG Java 主仓库(`3RD/openspg`):`knext/schema/model/`(元模型定义)、`reasoner/kgdsl-parser`(KGDSL 语法)、`builder/core/reason`(概念推理器)、`RiskMiningSchema.java`(示例 schema)
> - KAG Python(容器内 `knext/schema/model/`、`kag/interface`、`kag/common/vectorize_model`)
> - dintal 侧:`元模型清单.md`(15 元模型)、`元模型changelog-01`(CategoryDef 决策)、`logic_engine.go`、`datasource-dataset-model-spec.md`
>
> 关联:`dao-generates-architecture-principle`、`ontology-data-layering`、`元模型十二个故事-总纲索引`、`元模型changelog-01-CategoryDef为何不复用EntityTypeDef`

---

## 0. 结论先行

KAG/OpenSPG 与 dintal 在同一赛道(知识图谱 × LLM),但两套元模型体现两种**生成论**:

- **KAG:窄类型 + 强算子 + 图原生**。类型系统只有 6 种(`SpgTypeEnum`),把可变性外移到可插拔的 builder/solver 算子和概念规则脚本;知识与文本块**互索引**是元模型级设计。
- **dintal:宽元模型 + 强治理 + 数据分离**。元模型 15 种,每个治理关注点独立一个 `Def`;推理带 `RuleTrace` 留痕与 `on_conflict` 裁决;本体与数据严格分层(道生二)。

一句话:**KAG 把"聪明"押在算子和图推理上,dintal 把"可信"押在元模型治理上。** 两者在概念归属"应由规则驱动"上英雄所见略同;最大的认知差在"index"——KAG 的 `IndexType` 是知识↔文本块互索引,dintal 曾把 `IndexDef` 理解成检索标志位而否掉,二者说的根本不是一回事。

本文的可执行产出在 §7:**该抄两个(IndexType 重审、PropertyGroup 语义槽),该坚守三个(CategoryDef 独立、RuleTrace 治理、道生二分层)。**

---

## 1. 为什么在元模型层对比

功能会过时,界面会重做,但元模型是系统的"道"——它决定了这个系统**能表达什么知识、能生成什么应用**。两个知识引擎最本质的差异,不在"谁支持 PDF 上传",而在"谁的类型系统里,一份公文的领导批示能不能被表达成一等的、可推理的知识对象"。

按 `dao-generates-architecture-principle`:元模型是道生一。比元模型 = 比生成核。生成核的表达力上界,就是整个系统能力的上界。所以本文只在这一层展开。

---

## 2. 两套元模型完整对照

### 2.1 KAG/OpenSPG 元模型(6 类型 + 3 语义层)

**类型层 `SpgTypeEnum`(根,6 种)**

| 类型 | 枚举值 | 语义 |
|---|---|---|
| `Basic` | BASIC_TYPE | 原子值:Text / Integer / Float |
| `Standard` | STANDARD_TYPE | 带约束的基础类型(见 ConstraintTypeEnum) |
| `Entity` | ENTITY_TYPE | 业务对象(有标识、进图) |
| `Concept` | CONCEPT_TYPE | 概念/分类(带上位谓词,做对齐) |
| `Event` | EVENT_TYPE | 事件(记变化) |
| `Index` | INDEX_TYPE | 索引节点(知识↔文本块互索引) |

**公共基类 `BaseSpgType`**:`name / name_zh / desc / parent_type_name(继承链) / properties / relations`。

**约束 `ConstraintTypeEnum`**:`NotNull / MultiValue / Enum / Regular`。

**属性/关系**:`Property` 与 `Relation` 共用 `BaseProperty`,核心字段 `name + object_type_name`(值类型可指向任意 SpgType,含另一 Entity 或 Concept)。

**属性语义槽 `PropertyGroupEnum`**:`Time / Subject / Object / Loc`(时间/主体/客体/地点)——给属性打语义角色,供推理。

**概念上位谓词 `HypernymPredicateEnum`**:`isA / locateAt / mannerOf`——决定概念树的语义类型(不只是 isA)。

**概念动力学**:`DynamicTaxonomySemantic`(实体 `belongTo` 概念,由 `logicalRule` 判定)+ Concept Rule MarkLang(规则脚本,含 `is_reasoning / is_priority / src→dst`)+ 两个推理器:`InductiveConceptReasoner`(实体→概念,归纳)、`CausalConceptReasoner`(概念→实体,因果传播)。

**推理语言 KGDSL**:`Define(s)-[p]->(o) { GraphStructure{图模式} Rule{规则} Action{} }`——图模式匹配派生新边/属性/概念归属。

**元模型演进 `AlterOperationEnum`**:Create/Update/Delete。

### 2.2 dintal 元模型(15 个:12 注册 + 3 管理对象)

| 类 | 元模型 | 角色 |
|---|---|---|
| structural | `EntityTypeDef` | 业务对象类型(枢纽) |
| structural | `PropertyDef` | 属性(含 searchable/filterable/sortable/vectorized) |
| structural | `RelationDef` | 关系(连两个 EntityType) |
| structural | `InterfaceDef` | 共享属性契约 |
| behavioral | `LogicDef` | 事理/规则(一等真相是 intent;deterministic/reasoning/hybrid) |
| behavioral | `ActionDef` | 行动(判完去改世界) |
| behavioral | `EventTypeDef` | 事件类型 |
| governance | `HypothesisDef` | 假设(待验证知识) |
| governance | `ModelVersionDef` | 模型/LLM 版本治理 |
| governance | `CapabilityDef` | 一等 AI 能力(组合 Logic+Action) |
| auxiliary | `SourceBindingDef` | 原始字段→对象的桥 |
| auxiliary | `AffordanceDef` | 对象可被怎么操作(风险/人审门禁) |
| 管理对象 | `CategoryDef`(proposed) | 分类树(含 membership_logic) |
| 管理对象 | `DictionaryDef` | 受控编码表 |
| 管理对象 | `SemanticDef` | 术语/语义身份 |

### 2.3 映射表(同构 / 差异 / 缺位)

| dintal | KAG/OpenSPG | 关系 |
|---|---|---|
| EntityTypeDef | Entity | ✅ 同构 |
| EventTypeDef | Event | ✅ 同构 |
| CategoryDef | Concept | ⚠️ 同职不同阶(见 §4.2) |
| RelationDef | Relation | ✅ 同构 |
| PropertyDef | Property + PropertyGroupEnum | ⚠️ KAG 多语义槽(见 §4.5) |
| DictionaryDef + PropertyDef.validation | Standard + ConstraintTypeEnum | ✅ 等价 |
| LogicDef | Concept Rule MarkLang / KGDSL | ⚠️ 治理 vs 符号(见 §4.3) |
| ModelVersionDef | (无对应元模型) | dintal 独有 |
| CapabilityDef / ActionDef / AffordanceDef / HypothesisDef | (无对应元模型) | **dintal 独有的治理/行动层** |
| SourceBindingDef | (KAG 在 builder/mapping 算子层,非元模型) | 分层位置不同(见 §4.6) |
| (显式否掉 IndexDef) | Index | ❌ **认知错位(见 §4.4)** |
| InterfaceDef | (无) | dintal 独有 |

---

## 3. 顶层哲学差异:窄类型强算子 vs 宽元模型强治理

这是全篇的主轴。

**KAG:类型系统故意做窄(6 种),把可变性放到"算子 + 规则脚本"。** 类型只回答"世界里有哪几种东西",而"怎么抽、怎么对齐、怎么推、怎么答"全部外移到可插拔的 builder 组件(reader/splitter/extractor/aligner/vectorizer/writer)和 solver 组件(planner/reasoner/retriever/generator),以及 Concept Rule MarkLang 脚本。好处:类型稳定、算子灵活、图推理强;代价:治理是隐性的(错了不容易在元模型层被发现)。

**dintal:元模型故意做宽(15 种),每个治理关注点独立一个 Def。** `LogicDef` 管判断、`ActionDef` 管改世界、`AffordanceDef` 管门禁、`HypothesisDef` 管待验证、`ModelVersionDef` 管 LLM 版本、`CapabilityDef` 管能力组合。好处:每个治理维度在元模型层显式、可审计、可版本化;代价:元模型多,学习/维护成本高。

> 一句话对照:**KAG 的智能来自算子的可编程性,dintal 的可信来自元模型的显式治理。** 这不是谁对谁错,是"押注点"不同——KAG 押研究级效果(逻辑推理、多跳问答刷 SOTA),dintal 押企业级可治理(拟办能担责、可追溯、可复核)。

一个直接证据:dintal 有 `HypothesisDef`(假设:proposed/testing/confirmed/refuted)、`ModelVersionDef`、`AffordanceDef`(human_approval/risk_level)这些**治理专用元模型**,KAG 元模型层完全没有对应物——因为 KAG 把这些当"应用逻辑"而非"知识元模型"。反过来,KAG 把 `Index` 提升为一等类型,dintal 没有——因为 dintal 把索引当"属性的检索标志"而非"知识结构"。**双方各自把对方视为一等的东西,降格处理了。** 这正是 §4.4 要展开的认知错位。

---

## 4. 六个关键轴的深度对比

### 4.1 类型开合:6 vs 15,是"少而深"对"多而专"

KAG 6 种类型里,`Basic/Standard/Index` 是基础设施,真正的业务建模只有 `Entity/Concept/Event` 三种。dintal 的 structural+behavioral 就有 7 种,再加治理 3、辅助 2、管理 3。

差异的根源:**KAG 认为"业务差异应该表达在实例和算子里",dintal 认为"业务治理差异应该上升为元模型"。** 举例:"这个动作要不要人审"——KAG 会写进 extractor/solver 的逻辑或 prompt;dintal 立了 `AffordanceDef.human_approval` 元模型字段。前者灵活,后者可被平台统一治理和渲染。

对"日抛应用"目标(道生万物):dintal 的宽元模型更有利——因为日抛应用是从元模型自动生成的,元模型里显式的治理维度越多,生成的应用自带的治理能力越强。KAG 的窄类型则要靠算子层补齐,日抛难度更高。

### 4.2 概念/分类:Concept(进图) vs CategoryDef(管理对象)

这一轴在前期讨论已深入,此处定论。

- KAG `ConceptType`:与 Entity **同级**,进关系图,带 `hypernym_predicate`(isA/locateAt/mannerOf)决定概念树语义,`taxonomic_type_name` 指向被归类的实体类型。归属由 `DynamicTaxonomySemantic.logicalRule` 判定,且有 `CausalConceptReasoner` 做概念→实例的知识下沉。
- dintal `CategoryDef`:是**管理对象**,比 EntityType **高一阶**(描述 EntityType 的元数据),不进关系图,带 `membership_logic`(挂 LogicDef)、`exclusive`(轴级互斥)、`parent`(递归树)。

**趋同**:两者都认定"分类归属 = 可编程规则",不是关键词标签。`membership_logic` ≈ `DynamicTaxonomySemantic.logicalRule`。这印证了拟办第一性结论:判断依据要从"字符匹配"升维到"语义规则映射"。

**分歧(场景决定,非对错)**:KAG 让概念进图,因为风控黑产场景**必须**沿图做因果传播;dintal 让分类保持轻量元数据,因为分类是治理元数据、不该背业务对象的治理重量(见 changelog-01 三理由)。dintal 的 `exclusive` 轴级互斥,KAG 的 `ConceptLayerConfig` 无对等物——**这一点 dintal 表达力更强**。

**dintal 唯一可借鉴**:`CausalConceptReasoner` 的"概念→实例知识下沉"。一旦"驻京信访"归入"网信科"概念,挂在该概念上的办理规范/呈阅顺序可自动传播给所有同类来文,而非每份重推。dintal 的 LogicEngine 偏 inductive(每次逐条评估),缺这个 causal 方向。

### 4.3 推理:符号图推理 vs 语义规则治理

- KAG:KGDSL(`Define + GraphStructure + Rule`)是**图上的模式匹配派生**——纯符号、可解释,擅长"从关系网络推出隐藏关系"(A 是 B 实控人:A→法人→持股→B)。但**不碰非结构化文本判断**。
- dintal:`LogicEngine` 是**规则批量执行 + 治理**——支持 deterministic/reasoning(LLM)/hybrid 三态,每条规则强制 `RuleTrace` 留痕,有 `on_conflict` 裁决和 what-if 事实替换。

对信访拟办这类"读公文 + LLM 语义判断 + 要可复现可追溯"的任务:**dintal 明确更优**。KGDSL 帮不上——它需要图里已有边,而公文进来时图还是空的。dintal 的 hybrid + RuleTrace 正是为这类场景设计的。

对"已入图后的深度关系推理":KAG 的 KGDSL 更强,dintal 目前偏文本规则,图模式推导能力弱。

**互补结论**:理想架构 = dintal 的治理型规则执行(入图前的语义判断 + 留痕裁决) + KAG 式图模式推导(入图后的关系派生)。

### 4.4 索引:最大的认知错位

这是本次对比最有价值的发现。

- KAG `IndexType`:一等类型,服务"知识↔Chunk 互索引"——图节点与原始文本块**双向指针**。图是压缩产物,但互索引让任何图节点都能回溯到出处文本块,反之亦然。这是 LLMFriSPG 的标志设计。
- dintal:`元模型清单.md §3` 明确**否掉了 `IndexDef`**,理由是"索引表达太薄,该升级 PropertyDef 的 searchable/filterable/sortable/vectorized 声明,不另立"。

**关键**:dintal 否 IndexDef 时,把"index"理解成了**检索标志位**(某属性能不能被搜/被排/被向量化)。而 KAG 的 IndexType 根本不是标志位,是**知识与文本块之间的可回溯索引结构**。两者同名不同物。dintal 的否决理由对"检索标志"成立,但**完全没有覆盖 KAG 那种互索引用途**。

为什么这对 dintal 至关重要:拟办第一性分析的核心结论是"决策点与原文之间不能有有损压缩,信息要可回溯"。KAG 的互索引正是这个结论的**元模型级工程解**——图节点永远挂着回到原文的指针。dintal 现有 `SourceBindingDef` 和 Provenance 提供了"字段→对象"的来源锚,但不一定是"图节点↔文本块"的双向、可遍历索引。

**建议**:dintal 应重新审视 IndexDef,但不是作为检索标志(那个判断仍成立),而是作为**知识↔原文互索引**的独立元模型或 EntityType 子结构。这是治"有损压缩"的元模型级武器。

### 4.5 语义槽:PropertyGroupEnum vs 无

KAG 属性有 `PropertyGroupEnum`(Time/Subject/Object/Loc),给属性打"时间/主体/客体/地点"语义角色,供推理和事件建模。dintal PropertyDef 有 `semantic`(挂 SemanticDef,词的唯一定义)但**没有这种"论元角色"槽**。

对公文场景直接有用:一份公文的"发文时间/发文主体/收文客体/涉及地点"正好对应 Time/Subject/Object/Loc 四槽。信访案里"谁(主体:市信联办)对谁(客体:区信访局)在何时(6/12)做什么"若能结构化成四槽,科室归属推理会更稳。**建议 dintal 在 PropertyDef 增加论元角色枚举**(轻量,不必新立元模型)。

### 4.6 数据与知识分层:LLMFriSPG 共存 vs 道生二分离

- KAG `LLMFriSPG`:同一知识类型上,**无 schema 约束抽取(OpenIE 式)与有 schema 约束构建共存**。冷启动可以先乱抽,再逐步 schema 化。数据与知识的界限较模糊(都在图里,靠互索引连原文)。
- dintal:道生二(本体+数据分离)+ DDD `DataSource`/`Dataset` 独立上下文 + 三阶结构:`CategoryDef(元数据) > EntityType(聚合根) > Dataset(供数底料)`。技术实体(表/API)经字段映射**向上投影**成聚合根属性,不在聚合内部。

差异:KAG 追求"先有知识、schema 后补"的敏捷,dintal 追求"物理源可变、聚合根稳定"的严格分层。KAG 更适合探索期,dintal 更适合治理期。dintal 的三阶分层是 KAG 没有的清晰度;KAG 的 schema/非 schema 共存是 dintal 的 deterministic/reasoning/hybrid 三态在另一个维度的对应。

---

## 5. 第一性:两种生成论,谁能生成"可担责的判断"

用信访拟办案做终极标尺(它要求:准确 + 可复现 + 可追溯)。

准确判断 = 无损信息 × 完备知识 × 尊重权威层级 × 可回溯依据(见 `injection-claims-require-verbatim-source` 精神与前期第一性分析)。逐条看两套元模型能不能生成:

| 要素 | KAG 元模型能否表达 | dintal 元模型能否表达 |
|---|---|---|
| 无损信息(不在决策前压缩) | ✅ IndexType 互索引让图节点回溯原文 | ⚠️ 有 Provenance,但缺双向互索引(§4.4) |
| 完备知识(科室职责/规则) | ✅ Concept + Rule MarkLang | ✅ CategoryDef.membership_logic + LogicDef |
| 权威层级(批示>正文背景) | ⚠️ PropertyGroup 有语义槽但无"权威等级"语义 | ⚠️ 需在 PropertyDef/LogicDef 显式建模,目前无 |
| 可回溯依据(结论→原文) | ✅ 互索引 | ✅ RuleTrace(甚至更强:留痕+裁决) |
| 可复现(判定稳定) | ⚠️ 图推理稳定,但抽取仍依赖 LLM | ✅ RuleTrace + on_conflict 提供可复现裁决 |

**结论**:没有任何一套现成元模型能"开箱生成"一个可担责的拟办判断——两套都各缺一块。
- KAG 缺"权威层级"和"治理留痕":它能回溯原文,但不知道批示比正文权威,也不为判断留可裁决的痕。
- dintal 缺"互索引":它有最强的治理留痕(RuleTrace),但图/原文之间可能有损。

**两套的短板恰好互补**。dintal 若补上 IndexType(互索引)+ 权威层级语义槽,就集齐了"可担责判断"的四要素——而这四要素 dintal 已经拥有其中最难的两个(完备知识的规则化 + 治理留痕)。

---

## 6. LLMFriSPG 与 dintal 的世界观交汇

KAG 的元模型世界观是 **DIKW × LLM 友好**:数据→信息→知识→智慧逐层升级,每层对 LLM 可读。dintal 的世界观是 **道生一二三**:元模型→(本体+数据)→日抛应用。

两者在"知识是分层生成的"上一致,但生成方向不同:
- KAG 从**数据往上抽**(bottom-up,OpenIE + schema 约束),重心在 builder。
- dintal 从**元模型往下生**(top-down,元模型 → 本体 → 应用),重心在元模型治理。

对企业知识治理(dintal 的目标场景),top-down 的可控性是刚需——这也解释了为什么 dintal 元模型更宽、治理元模型更多。KAG 的 bottom-up 更适合"已有大量文档、要快速构建可问答知识库"的场景。

---

## 7. 可执行产出:该抄什么,该坚守什么

### 该抄(2 项)

1. **重审 IndexType,引入"知识↔原文互索引"**(高优先)。
   不是恢复被否的检索标志位 IndexDef,而是补一个"图节点↔文本块双向可遍历索引"的元模型能力(独立 Def 或 EntityType 子结构待定)。这是治"决策前有损压缩"的元模型级解,直接服务拟办/知识溯源。走元模型 Changelog 立项。

2. **PropertyDef 增加论元角色语义槽**(中优先)。
   借 `PropertyGroupEnum(Time/Subject/Object/Loc)`,给属性打"时间/主体/客体/地点"角色。轻量(不新立元模型,加枚举字段),对公文四要素、事件建模直接有用。

### 该坚守(3 项)

1. **CategoryDef 独立分层不动摇**。KAG 让 Concept 进图是其风控场景的必然,不是普适真理。dintal 分类是治理元数据、`exclusive` 轴级互斥表达力更强,坚守 changelog-01 的判断。

2. **RuleTrace + on_conflict 治理是护城河**。KAG 元模型层无对应物。这是 dintal"可担责"的核心资产,继续强化(尤其把它接进拟办这类真实判断场景)。

3. **道生二分层(本体+数据分离)+ 三阶结构**。KAG 的 schema/非 schema 共存是敏捷取向,dintal 的严格分层是治理取向。企业场景坚守分层,不为敏捷牺牲可控。

### 可选探索(1 项)

- **概念→实例的因果传播**(借 KAG `CausalConceptReasoner`)。让概念级知识自动下沉到成员实例,减少同类判断重复计算。价值中等,视拟办等场景的"同类来文一致办理"需求决定是否立项。

---

## 8. 一页速览

```
              KAG/OpenSPG                      dintal 本体
生成论        窄类型(6)+强算子+图原生          宽元模型(15)+强治理+数据分离
押注          研究级效果(多跳/逻辑推理 SOTA)   企业级可担责(可复现/可追溯/可审计)
分类          Concept 进图,isA/locateAt/mannerOf  CategoryDef 管理对象,exclusive 互斥
推理          KGDSL 图模式派生(符号)          LogicEngine 三态+RuleTrace+裁决(治理)
索引          IndexType 知识↔文本块互索引 ★    (否掉 IndexDef,理解成检索标志)✗
语义槽        PropertyGroup(时/主/客/地)★     无
数据/知识     LLMFriSPG schema/非schema 共存    道生二分离 + 三阶(Category>Entity>Dataset)
独有治理      —                                Hypothesis/ModelVersion/Affordance/Capability ★

★ = 对方值得借鉴的一等设计     ✗ = 认知错位
```

**最终判断**:dintal 的元模型在"可担责"维度已领先(治理型元模型 + RuleTrace 是 KAG 没有的);要补的是 KAG 在"可回溯"维度的一等设计——**IndexType 互索引**。补上这一块,dintal 就同时握有企业知识治理最难的两端:可信的判断 + 可溯的知识。
