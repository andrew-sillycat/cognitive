# KOS 分类树的 AI-Native 重做 —— 让静态分类谱变成会自我重组的运行时

> v1 · 2026-07-02
>
> 架构映射:
> - 理论:KOS(Mazzocchi 2018, ISKO 百科)语义强度光谱 / 分类视角主义 / 解释性 / 整合多元主义;详见 `70-research/2026-06-25-KOS理论对我们架构的映射.md`
> - 契约:`20-architecture/sections/知识平台/本体契约/统一分类骨架.md`、`.../术语库整改.md`
> - 原则:`10-principles/principle-object-kind.md`、`principle-knowledge-learning-flywheel.md`
> - 代码:`dintal-ontology/schema/types.go`(`CategoryDef`/`LogicDef`/`ResolutionDef`)、`schema/meta_registry_defs.go`
> - 任务:`40-task-packs/active/T-037-classification-logic`(知识化归类)、`T-029-source-glossary`(术语库)
> - 同期:`70-research/2026-07-02-元模型changelog-01-CategoryDef为何不复用EntityTypeDef.md`、`70-research/2026-07-01-分类管理-元元模型元模型模型.md`
>
> 结论:KOS 的分类树是**静态的语义强度光谱 + 视角性/解释性批判**。我们的 AI-native 架构把它重做成一个**会自我重组的运行时**:分类节点是知识对象(非文件夹),归类是 Logic 推理(intent 一等真相 + deterministic 结晶),分类在视角下加权(perspectivism 工程化),分类树被人裁飞轮增量维护(动态化 KOS 静态谱)。**KOS 给了理论谱系,我们给了它一个能跑的、会演化的系统。**

---

## 0. 这篇讲什么

KOS(Knowledge Organization Systems)把知识工具排成一条静态的"语义强度光谱":术语表 → 元数据 → 分类 → 词库 → 语义网络 → 本体,弱结构到强结构。这条谱是分类领域的学术共识。

但 KOS 的分类是**静态的**——一个 KOS 实例属于哪一档,是它的固有属性;分类树建好就放那儿,人维护,机器用。

这篇讲:**用我们的 AI-native 架构,把 KOS 的分类树重做成动态的——分类节点是可推理的知识对象,归类是 Logic 引擎跑的声明式事理,分类在多视角下加权,分类树被人裁飞轮增量维护。** 不是又造一个分类库,是把 KOS 的静态谱变成会自我重组的运行时。

---

## 1. KOS 分类树原本长什么样,哪里不够

KOS 综述(Mazzocchi 2018)给的核心骨架:

```
术语表 → 元数据 → 分类/归类 → 词库 → 语义网络 → 本体
弱结构 ────────────────────────────────→ 强结构(可逻辑推理)
"被读"                                        "被执行/推理"
```

KOS 自己也提了一组批判立场:
- **分类视角主义**(§5.3):同一对象可按不同视角分类(insects 既可是 Arthropoda,也可是农业害虫、疾病媒介),关系"非先验、非上下文无关"。
- **解释性**(§5.2.1):任何分类都具内在解释性,不是对现实的客观表征——分类隐含了构建者的世界观。
- **反本体崇拜**(§4.2.3):不应把强本体当分类的终点。
- **整合多元主义**(§5.4):逻辑(强结构)和视角(弱结构)互补,不该二选一。

KOS 的**长处**:理论完备,把分类放进了学术谱系,给了视角性/解释性这些批判武器。
KOS 的**短板**(也是我们要补的):
1. **静态**:分类树建好就不动,知识不在光谱上移动。
2. **人维护**:分类规则靠人编、靠人改,机器只读不算。
3. **视角性只是理论**:KOS 说"分类有视角",但没给视角的工程实现——同一对象多视角怎么存、怎么算、怎么治理?
4. **解释性只是批判**:KOS 说"分类非客观",但没说怎么把"谁的世界观、为什么这么分"显式化、可追溯。

这四条,正是我们架构的发力点。

---

## 2. AI-Native 重做的五条原则

用我们的架构,把 KOS 分类树重做成 AI-native 的。五条原则,每条对应 KOS 的一个短板:

| KOS 短板 | AI-native 重做 | 我们架构的落点 |
|---|---|---|
| ① 静态(树建好不动) | **分类树被人裁飞轮增量维护** | 拟办/归类裁决 → 回流补节点/边界 → changeflow |
| ② 人维护规则 | **归类是 Logic 引擎跑的声明式事理** | `LogicDef` intent 一等真相 + deterministic 结晶 |
| ③ 视角性只是理论 | **视角主义工程化:workspace 场景加权** | 同一对象多视角不同分类/权重 |
| ④ 解释性只是批判 | **分类节点是知识对象,带定义/边界/判例/来历** | `CategoryDef` + definition/boundary/examples/supply |
| ⑤ (隐含)分类是目录 | **分类是组织核心知识,不是文件夹** | 分类=管理对象,在知识建模里建 |

下面逐条展开。

---

## 3. 原则一:分类节点是知识对象,不是文件夹(KOS 解释性的工程化)

KOS 说"任何分类都具内在解释性,隐含构建者世界观"——但传统分类库只存一个 label,世界观丢了。

**AI-native 重做:分类节点本身就是知识对象,把"为什么这么分"显式化。**

`CategoryDef` 不只是 {key,label,parent},而是(对齐 T-037 §1):

```yaml
categories:
  - key: ocean_finance
    label: 海洋金融
    parent: finance_domain
    definition: "涉海洋产业的融资、信贷、基金、保险等金融活动"     # 这个类是什么
    boundary:
      includes: [海洋产业融资, 涉海信贷, 蓝色债券]                # 明确进
      excludes: [单纯商圈活动, 无金融属性的海洋科普]             # 明确不进
    examples:
      positive: [item_A, item_B]    # 判例,支撑边界 + reasoning 少样本
      negative: [item_C]
    exclusive: true                 # 本层互斥→多命中要裁决;false→多标签
    membership_logic: classify_ocean_finance   # 挂归属事理
    supply: { kind: declared }      # 分类知识来历:declared/expert/learned
```

**承载知识的不是"海洋金融"四个字,是 definition + boundary + examples + membership_logic 这套判断。** category 值只是知识的一次应用产物。

这一条直接把 KOS 的"解释性"批判工程化:分类不再是一个中性标签,而是带定义、带边界、带判例、带来历的可解释知识对象——"谁定的、为什么这么分、什么进什么不进"全可追溯。这也回应了 KOS 担心的"分类隐含世界观"——世界观不再隐含,它写进了 definition 和 boundary,可审计。

> 这条也定了分类的元模型身份:CategoryDef 独立,不复用 EntityTypeDef(理由见同期 Changelog 01)。分类是 EntityType 的**元数据**(管业务对象归类),不是业务对象的同伴;它是受控管理对象,和 DictionaryDef 同阶。

---

## 4. 原则二:归类是 Logic 推理,不是关键词匹配(KOS "被执行"的兑现)

KOS 把分类放光谱上"被读→被执行"——但传统分类库的分类动作是 `if strings.Contains`,根本没"被执行",只是被查。

**AI-native 重做:归类是一条条 `LogicDef`,intent 是一等真相,引擎执行。**

每个分类节点挂一条归属 Logic(T-037 §3):

```yaml
logic:
  - id: classify_ocean_finance
    intent: "判断材料是否属于'海洋金融'——涉海洋产业的融资/信贷/基金/保险;
             不含单纯商圈活动、无金融属性的海洋科普。"   # = 节点 definition+boundary,一等真相
    logic_type: inference
    resolution: { kind: reasoning }        # 基线:读 intent+正反例+正文判
    supply: { kind: declared }
    strength: firm
    applies_to: RawItem
    reads:  [RawItem.filename, RawItem.doc_no, RawItem.content]
    evidence: { required: true, source_span_required: true }   # 必留证据链
    priority: 10
    on_conflict: higher_priority_wins
    action_ref: assign_category
    condition:                             # 可选:边界稳定后结晶的加速层,非知识本身
      all: [{ fact: RawItem.filename, operator: contains_any, value: [海洋金融, 海洋经济] }]
      not: [{ fact: RawItem.filename, operator: contains_any, value: [商圈活动] }]
```

**关键:方向不能倒。** `intent`(自然语言判断意图)是一等真相,`deterministic` 的 `condition` 只是 intent 稳定后结晶出的加速层——不是分类知识本身。传统分类库把 `contains_any` 当主角,知识含量为零;这里知识在 intent,condition 是它的廉价快捷方式。

这兑现了 KOS 光谱的"被执行"端:分类不只是被查,是**被引擎执行**——引擎读 intent、评 condition、必要时调 LLM 做内容判,产出带证据链的归类结果。KOS 的"强结构/可逻辑推理"在这一刻真正成立。

而且 `resolution.kind` 把 KOS 的"规则判 vs 内容判"落成了声明:
- `deterministic` → 规则判(condition 谓词,亚毫秒,引擎内)
- `reasoning` → 内容判(读正文/契约,LLM,出引擎走业务推理)
- `hybrid` → 先门控后升

KOS 学界争论的"分类靠规则还是靠语义",在这里是同一条 Logic 的两种 resolution,按节点声明切换,不二选一——这正好是 KOS §5.4 整合多元主义的工程兑现。

---

## 5. 原则三:分类在视角下加权(KOS 视角主义的工程化)

这是 KOS 最精准的一个映射,也是传统分类库最缺的。

KOS §5.3 的经典例子:insects 可按生物学视角归 Arthropoda,按农业视角归害虫,按医学视角归疾病媒介——这些关系"非先验、非上下文无关"。KOS 说分类有视角,但没给视角怎么存、怎么算。

**AI-native 重做:workspace = 一个分类视角。** 同一对象在不同场景下,归类/权重不同(对齐已有 KOS 映射文档 §2.2):

- 同一份"某企业"材料,在**风控场景**被加权为"风险主体"(归风险类),在**营销场景**被加权为"客户"(归客户类)。
- 同一份政策文件,在**督察场景**归"督办件",在**检索场景**归"政策参考"。

工程上,这是 `LogicDef.scope`(domain/unit_ref/scenario) + 场景权重——同一条归类 Logic 可声明"只在某场景生效",或"在某场景下优先级提升"。KOS 的视角主义不再是论文里的批判,而是 scope 字段 + 权重矩阵的可执行实现。

KOS 还强调"好的视角主义 ≠ 所有视角都一样好"(§5.3 引 Giere)——这给我们一条纪律:**场景权重不是任意的,要由该场景的目的和概念特征决定。** 我们的"场景权重两个来源(显式声明 + 消费习得)"正是在为视角找"令人信服的理由",而非任意加权。这条纪律直接落进 Logic 的 `scope` 校验:没有合理场景依据的加权,不予 apply。

---

## 6. 原则四:分类树被人裁飞轮增量维护(KOS 静态谱的动态化)

这是我们对 KOS 最大的推进。KOS 谱是**静态的**——一个 KOS 实例属于哪一档,是固有属性,不动。我们的飞轮让分类树**动起来**。

**AI-native 重做:每一份归不进的待定项,都是分类树的一次增量机会。** 拟办/归类的人裁回流,产出分类知识增量(T-037 §6、§8):

```
事项进场 → 归类/分派推理
  ├─ 命中且证据充分 → 直接落定(分类知识的一次应用,顺带验证树还成立)
  └─ 撞空/冲突/职责缺口
       → 进冲突中心(指挥席)intake
       → 人控纠偏:修正理解 / 改候选 / 补分类知识
       → 人批准回流 → 产出 OntologyCandidate / Logic diff
            ├─ 案例判例 → 经验中心(软 LogicDef + examples)
            ├─ 分类边界修订 → 知识中心(CategoryDef.boundary)
            └─ 高频命中结晶成 condition → 规则中心(硬 LogicDef)
       → 走 changeflow(declared 直编 / learned 需审批)
       → 下次同类自动落定
```

**分类知识只增不失,且越用越自动。** 每次人裁都让某个节点的边界更准、判例更多、deterministic 覆盖率更高——reasoning 占比随时间递减,LLM 成本随时间下降。这是传统分类库(人手维护、永不变薄)做不到的。

对 KOS 谱而言,这是**让分类节点在光谱上移动**:一条分类知识从 `reasoning`(弱结构、读内容判)起步,稳定后结晶出 `condition`(强结构、规则判)——从光谱的"语义网络"档滑向"本体"档。KOS 的谱是静态站位,我们的谱是动态晋升。

> 这条也定了"人在 loop"的角色:人不是帮 AI 打标签的审核员,是组织分类知识演进的控制端(指挥席=冲突中心)。详见 T-037 §7。

---

## 7. 原则五:分类是组织核心知识,不是目录(KOS 反本体崇拜的延伸)

KOS §4.2.3 批判"语义阶梯顶端崇拜"——不该把强本体当分类终点,弱结构也有价值。我们延伸一步:**也不该把分类当目录(更弱的结构)。**

**AI-native 重做:分类是组织核心知识,在知识建模里建,作管理对象。**

分类不是源域的字段、不是 collector 的函数,是**知识建模里建出来的一类管理对象**——和术语、字典同阶,管业务对象归类:

```
知识建模(造骨架)
├─ 业务对象     EntityType(客户/任务/督办件…)   (被管)
├─ 管理对象
│   ├─ 分类树    CategoryDef(definition/boundary/examples/membership_logic)
│   ├─ 术语      SemanticDef
│   └─ 字典      DictionaryDef
├─ 关系          RelationDef
├─ 事理          LogicDef(含归类/分派/准入 logic)
└─ 行动          ActionDef
```

这呼应 KOS 的反本体崇拜:分类不是本体的简化版,也不是目录的高级版,它就是它自己——一类**管归类的知识对象**,该用比 EntityType 轻的独立结构(受控、树结构、不进关系图),不该塞进本体当业务对象,也不该降级成目录当文件夹。

---

## 8. 五原则合起来:KOS 静态谱 → AI-native 动态运行时

把五条合起来,看 KOS 的分类树被重做成什么样:

| KOS 原版 | AI-native 重做 |
|---|---|
| 分类树建好静态放着 | 飞轮增量维护,树持续长 |
| 分类规则人编人改 | 归类是 LogicDef,引擎执行 |
| 视角性是理论批判 | workspace scope + 权重,工程化 |
| 解释性是批判立场 | 节点带 definition/boundary/examples,显式化 |
| 分类是光谱上一档 | 分类是管理对象,在知识建模里建 |
| 谱是静态站位 | 知识在谱上移动(reasoning→deterministic 结晶) |

一句话:**KOS 给了分类树一条学术谱系(语义强度光谱)和一组批判武器(视角性/解释性/反本体崇拜/整合多元主义);我们的 AI-native 架构把它从静态理论变成会自我重组的运行时——分类节点是知识对象,归类是 Logic 推理,视角是 workspace 加权,树是人裁飞轮增量维护的活东西。**

---

## 9. 与已有架构的关系

- **`统一分类骨架.md`**:本文的 CategoryDef 知识字段(definition/boundary/examples)是它的增量;它的 ADR D1-D6 管"一棵树取代两套分类",本文管"这棵树怎么 AI-native 地跑"。
- **`T-037-classification-logic`**:本文是它的理论包装;它的 spec 是落地规格。两者一理论一工程。
- **`KOS理论对我们架构的映射.md`**:那篇做全景映射(我们自创词 ↔ KOS 学术词);本文聚焦分类树一个点,讲 AI-native 重做。不重复,互补。
- **`principle-knowledge-learning-flywheel.md`**:飞轮增量维护的理论根。
- **`schema/types.go`**:`CategoryDef`/`LogicDef`/`ResolutionDef`/`LogicScopeDef` 是五原则的代码落点。

---

## 10. 对外一句话

> **KOS 把知识工具排成一条从术语表到本体的静态光谱,并指出分类有视角性、有解释性。我们用 AI-native 架构把它重做成一个会自我重组的运行时:分类节点是带定义和边界的知识对象,归类是 Logic 引擎跑的声明式事理,分类在多视角下加权,分类树被人裁飞轮增量维护——KOS 给了理论谱系,我们给了它一个能跑的、会演化的系统。**

---

## 11. 遗留

- **视角权重的治理**:多视角加权怎么避免"任意加权"(KOS §5.3 的警告)?scope 校验规则待细化——见 T-037 后续。
- **分类节点的 maturity**:分类节点本身要不要 draft→active→deprecated 生命周期(对齐 KOS 谱的动态化)?倾向要,但落点待定。
- **多语言/文化偏见**:KOS 暴露的盲点(分类的文化特殊性、多语言),本文未展开,留作后续。
