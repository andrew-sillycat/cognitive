# 元模型 Changelog · 01 — 为什么 CategoryDef 不复用 EntityTypeDef

> v1 · 2026-07-02 · **元模型 Changelog 系列开篇**
>
> 架构映射:
> - 契约:`20-architecture/sections/知识平台/本体契约/统一分类骨架.md`(CategoryDef 提案 + ADR D1-D6)、`.../本体契约/术语库整改.md`(DictionaryDef 先例)
> - 原则:`10-principles/principle-object-kind.md`(六种 object_kind,关系只在 entity 之间)
> - 代码:`dintal-ontology/schema/types.go`(`EntityTypeDef`/`CategoryDef`/`DictionaryDef`)、`schema/meta_registry_defs.go`(12 元模型注册表)
> - 系列:本文是"元模型 Changelog"系列第 1 篇;与"元模型十二个故事"系列(纵向元类型)正交,见 `2026-06-25-元模型十二个故事-总纲索引.md`
>
> 结论:`CategoryDef` 必须独立,不复用 `EntityTypeDef`。**Category 是 EntityType 的元数据(描述 EntityType 归哪类),不是 EntityType 的同伴;它是受控、树结构、被多方挂载的管理对象,该用比 EntityType 更轻的独立结构,与 `DictionaryDef` 同阶。** 用 EntityTypeDef 会:① 元模型/模型混阶;② 丢树+互斥语义;③ 让受控值背上业务对象的治理重量。

---

## 0. 这个系列是干什么的

"元模型十二个故事"系列讲的是**每个元类型是什么**(纵向,逐个讲 entity_type / property / logic …)。这个 Changelog 系列讲的是**元模型决策的演进史**——每一次"为什么是 A 不是 B""为什么加这个字段/拆这个类型",作为一条条带版本、带理由、带影响的变更记录。

两条主线:
- **十二个故事**:有哪些元类型,各自什么痛、什么设计、什么护城河。
- **Changelog**:这些元类型怎么演进的,每次演进背后的取舍。

本篇是 Changelog 第 1 条,记录一个反复被问到的决策:**分类节点为什么是独立的 `CategoryDef`,而不是复用 `EntityTypeDef`?**

---

## 1. 问题从哪来

`统一分类骨架.md` 提出用一棵 `CategoryDef` 递归树取代 `CognitiveDomain` + `BusinessDomain` 两套分类。紧接着一个自然的问题:

> `EntityTypeDef` 已经能表达"一个有属性、有标识的东西",分类节点(客户域/督办域/海洋金融)也是一个有属性(key/label/definition/boundary)的东西。**那为什么不再用一次 EntityTypeDef,要新造一个 CategoryDef?**

这个问题站得住,因为机制上 `EntityTypeDef` **确实能表达**分类节点——把 Category 建成一个 EntityType,properties 放 definition/boundary/exclusive,parent 用一个自引用关系,跑得通。所以"能不能"的答案是能。但"该不该"的答案是不该。下面三个差距,每一个都让"复用 EntityTypeDef"站不住。

---

## 2. 差距一:Category 是 EntityType 的元数据,不是它的同伴(最根本)

这是最根本的一点,也是最容易看漏的一点。

`统一分类骨架.md` §2.2 里,实体引用分类是这么挂的:

```
EntityTypeDef(客户) ──.category──→ Category(客户域)
EntityTypeDef(任务) ──.category──→ Category(督办域)
```

**Category 出现在 EntityType 的字段里——它是描述 EntityType 的属性,和 EntityType 同阶但角色不同:它是 EntityType 的元数据。**

如果复用 EntityTypeDef 来表达 Category,等于"用一个 EntityType 当别的 EntityType 的字段类型"。这在建模上叫**把元模型层和模型层混成一阶**,层级塌了。类比:你不能用"客户"这个 EntityType 当"订单"的字段类型吗?能,但你不会这么干——因为客户和订单是同伴的业务对象,不是一个是另一个的元数据。

而"计量单位""状态枚举""分类节点"这些,是**描述业务对象的受控值/元数据**,该用更轻的结构(Dictionary/Enum/Category),不该和业务实体抢同一阶。Category 就是这一类:它是**管业务实体归类的元数据**,不是业务实体本身。

> 一句话:EntityType 描述业务对象,Category 描述 EntityType。把描述者建成被描述者的同伴,层级就乱了。

---

## 3. 差距二:Category 有 EntityType 没有的树结构 + 互斥语义

即便忽略"混阶"问题,EntityTypeDef 也表达不了分类节点特有的三个语义:

| 分类节点特有的 | 是什么 | EntityTypeDef 有没有 |
|---|---|---|
| **递归 parent 树** | Category 任意深度自引用(parent 指父节点),`统一分类骨架` §2 校验无环/parent 闭合/L0 至少一个 | 没有,EntityType 无内建"我是某类型的子类型"自引用树语义;硬用 relation 表达,校验全要自造 |
| **exclusive 互斥性** | 这是**分类轴的属性**(这层节点互不互斥),不是某实例的属性 | 没有,EntityType 没有"我这层互斥"这种轴级语义 |
| **被多方挂载** | 实体挂它、术语挂它(`SemanticDef.Category`)、未来指标也可能挂它 | EntityType 不该被这么广地当挂载点 |

互斥性这条尤其值得展开——它不是某个分类节点实例的属性,而是**这一层分类轴**的属性(客户域和督办域互斥,但"海洋金融"和"政策文件"可以多标签)。这种"轴级"语义,EntityType 的实例级模型根本装不下。`统一分类骨架` §1 的 D4"实体和术语都挂同一棵 Category"已经把"被多方挂载"定死了, EntityType 当这个挂载点不合适。

---

## 4. 差距三:Category 的实例是受控值,不是被 CRUD 的业务对象

EntityType 的实例是业务对象——张三、task#123,有 `lifecycle_state`、走 write-admission、进关系图、吃 contract_version 全套治理。

Category 的"实例"(客户域/督办域/海洋金融)是**受控值**——它更像 Dictionary 的 entry:声明在模型包里,随包加载,不被业务流程 CRUD,不进 Registry,不进关系图。

把受控值建成 EntityType,会带来一堆不该有的重量:

- 它进 Registry(但分类节点不该有实例级 Registry 生命周期);
- 它进关系图(但 `principle-object-kind` 第 5 条"关系只在 entity 之间",分类节点不该参与图遍历);
- 它吃 contract_version 全套(但分类节点是 L1 契约数据,版本随包走,没有实例级版本);
- 它走事实入库裁决(但分类节点是 FDE 声明的,不经事实入库)。

**一个分类节点不该享受业务对象的治理重量。** 术语、字典之所以不建成 EntityType,同理——它们都是受控管理对象。

---

## 5. 反向印证:平台已有 DictionaryDef 先例

这一点不需要新立理论,平台已经做过同样的选择。

`术语库整改.md` §3.2 里,受控编码表 `DictionaryDef`(行政区划码、证件类型、状态码)就是**独立顶层结构**,没有复用 EntityTypeDef。理由完全一样:字典是受控值,是属性引用的对象,不是业务实体。

`DictionaryDef` 和 `CategoryDef` 是**同类**——都是"管业务对象取值/归类的受控管理对象":

| | DictionaryDef | CategoryDef |
|---|---|---|
| 是什么 | 受控编码表 | 分类树 |
| 实例形态 | 受控值(110000=北京市) | 受控值(客户域/督办域) |
| 被谁引用 | property.validation.enum | entity_type.category / semantic.category |
| 存储 | L1 模型包,随包加载 | L1 模型包,随包加载 |
| 进 Registry? | 否 | 否 |
| 进关系图? | 否 | 否 |

既然字典独立,分类也该独立。一致性上,CategoryDef 该有。

---

## 6. 那 CategoryDef 到底该怎么实现(别过度设计)

承认 CategoryDef 独立,不等于给它重造一套存储/校验/run-time。它该是轻的,和 Dictionary 同阶:

| 层 | CategoryDef 该有的 | 不该有的 |
|---|---|---|
| schema | 独立 struct(`key/label/parent/definition/boundary/examples/exclusive/membership_logic/supply`) | — |
| 校验 | 挂 modelcheck(无环/parent 闭合/L0 至少一个,`统一分类骨架` §3 已定) | — |
| 存储 | 随模型包 L1 加载 | 不进 Registry、不进关系图 |
| 查询 | 一个拼树 API(`/api/cognitive/categories`,`统一分类骨架` §2.3 已定) | 不走 OAG 实例查询 |
| run-time | 声明 + 校验 + 拼树,无实例生命周期 | 不走 write-admission、不经事实入库 |

**它是声明 + 校验 + 拼树,没有 run-time 实例生命周期。** 这点和 Dictionary 完全一致,正是它该有的重量。`统一分类骨架` §6 第 3 问"全局存储分层位置? L1(模型包),随包加载,不入 L3 实例"已经定了这个调子。

---

## 7. 一张表收口:EntityTypeDef vs CategoryDef

| 维度 | EntityTypeDef | CategoryDef |
|---|---|---|
| 角色 | 业务对象(被管) | 管理对象(管别人归哪) |
| 阶 | 模型层 | 模型层,但作 EntityType 的元数据 |
| 实例形态 | 业务对象(张三、task#123) | 受控值(客户域/督办域) |
| 树结构 | 无内建 | 递归 parent,任意深度 |
| 互斥语义 | 无 | exclusive(轴级) |
| 被挂载 | — | 实体 / 术语 / 指标 多方挂 |
| 存储 | Registry(L3 实例) | L1 模型包,不入 L3 |
| 进关系图 | 是 | 否 |
| 走 write-admission | 是 | 否 |
| 吃 contract_version 全套 | 是 | 随包版本 |
| 同阶伙伴 | — | DictionaryDef、SemanticDef |

---

## 8. Changelog 记录

| 字段 | 值 |
|---|---|
| 变更 ID | MM-001 |
| 日期 | 2026-07-02 |
| 类型 | 新增元模型决策(独立 CategoryDef,不复用 EntityTypeDef) |
| 影响 | `schema/types.go` 新增 `CategoryDef`;`EntityTypeDef` 加 `Category` 字段;`统一分类骨架.md` ADR 补 D7 |
| 状态 | 待签署(`统一分类骨架.md` 本身状态=待确认) |
| 理由 | 见 §2-§5:元数据非同伴 / 树+互斥语义 / 受控值不背业务治理重量 / DictionaryDef 先例 |
| 反对意见 | "EntityTypeDef 机制上够用"(已驳回:能表达 ≠ 该用,见 §1) |

---

## 9. 与已有架构的关系

- **`统一分类骨架.md`**:本文为它的 ADR 补一条 D7"为什么独立 CategoryDef 而非复用 EntityTypeDef"。原 D1-D6 讲"一棵树取代两套分类",D7 讲"这棵树为什么是独立元模型"。
- **`术语库整改.md`**:DictionaryDef 是 CategoryDef 的同阶先例,两者都是受控管理对象。
- **`principle-object-kind.md`**:第 5 条"关系只在 entity 之间"佐证"Category 不进关系图"——它不是 entity。
- **`schema/meta_registry_defs.go`**:12 元模型注册表里目前没有 category(现状是 `entity_type.cognitive_domain` 字段);`统一分类骨架` 落码后,category 是否进注册表(作 structural 类)待定,但至少 `CategoryDef` 是顶层独立 struct。

---

## 10. 遗留

- **Category 是否进 `MetaModelRegistry`**:注册表 12 元模型里目前无 category。落码时决定它是作 structural 类注册,还是仅作顶层 struct(像 DictionaryDef 那样不在 12 之列)。倾向后者——它是受控管理对象,和 Dictionary 同阶,不进 12 元类型。
- **CategoryDef 的 knowledge 字段(definition/boundary/examples)是否进 Phase 1**:`统一分类骨架` 现提案只有 {key,label,parent};T-037 §1 提议加知识字段。两者落码顺序待协调:先上薄版(三件套),再加知识字段。
