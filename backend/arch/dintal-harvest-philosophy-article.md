# 本体之桥：从数据采集到知识联邦的架构哲学

> "We shape our tools, and thereafter our tools shape us."  
> — Marshall McLuhan, *Understanding Media* (1964)

---

## 一、引言：为什么大多数数据系统做不到跨行业复用？

在软件工程的历史中，"复用"始终是一个充满诱惑却又极易落空的承诺。从 COM 组件到 Spring Boot Starter，从低代码平台到 SaaS 多租户，每一代技术人都曾相信：这一回，我们终于找到了让软件跨越业务边界的方法。然而现实往往是——一家汽车零售公司的爬虫框架，到了医药监管领域就成了一张废纸；一个为电商平台打磨的数据清洗管道，面对政府公开文件时寸步难行。

问题的根源不在于技术栈的选择，而在于**认识论的预设**。大多数数据采集系统从"数据源"出发：看到一个网站，写一个爬虫；遇到一个 API，配一个连接器。这种"数据源驱动"的认识论，把系统的认知结构锁定在了具体的数据形态上。正如康德在《纯粹理性批判》中所指出的：

> "范畴并非来自经验，而是经验之所以可能的先天条件。"  
> — Immanuel Kant, *Critique of Pure Reason* (1781)

换言之，如果我们不在系统深处预埋一套先于具体数据而存在的"认知范畴"，那么每一次面对新的数据源，系统都不得不重新学习如何"看"世界。而人类工程师也不得不在不同项目之间反复编写语义相同但语法迥异的胶水代码。

**dintal-harvest** 的设计冲动正源于此：建造一个**不认识任何行业的数据引擎**，却能让它理解所有行业的数据。这不是通过机器学习模型的泛化能力实现的——那是另一种形式的"数据驱动"，引擎仍然被训练数据的分布所囚禁。相反，这一架构选择了一条更为古老的道路：**本体论（Ontology）优先**。

---

## 二、核心设计哲学：五重认识论转向

### 2.1 引擎无行业知识，行业知识外置

> "The map is not the territory."  
> — Alfred Korzybski, *Science and Sanity* (1933)

dintal-harvest 将自身严格限定为一套**L0 层的 DSL 解释器**。引擎内部不存在"汽车"、"药品"或"房产"的概念，它只理解更原初的范畴：Entity（实体）、Property（属性）、Relation（关系）、Rule（规则）、Connector（连接器）、Pipeline（管道）、Storage（存储路由）。行业知识被完全外置到 L1/L2 的"模型包"（Model Pack）中——一套由行业架构师编写的声明式 YAML 配置。

这种分层借鉴了计算机科学中经典的**解释器模式（Interpreter Pattern）**，但其哲学根源可以追溯到莱布尼茨的**普遍字符（Characteristica Universalis）**构想：

> "如果人类能够找到一种通用的符号系统，使得任何概念都可以被精确地表达和计算，那么所有的哲学争议都可以通过计算来解决。"  
> — Gottfried Leibniz, *Dissertatio de Arte Combinatoria* (1666)

当然，dintal-harvest 并不妄图成为莱布尼茨的普遍字符——它足够谦卑，只服务于一个特定的问题域：结构化数据的采集、校验与入库。但在问题的边界之内，它确实做到了将"行业语义"与"执行引擎"彻底解耦。引擎的代码零改动，即可从汽车零售跃迁至医药监管，仅需替换一套模型包。

这种设计的代价是：**L0 DSL 成为了系统的"认识论瓶颈"**。DSL 中预留的范畴如果不能覆盖某个行业的表达需求，整个行业包都将无法书写。正如维特根斯坦在《逻辑哲学论》中所言：

> "我的语言的界限意味着我的世界的界限。"  
> — Ludwig Wittgenstein, *Tractatus Logico-Philosophicus* (1922), §5.6

这意味着 L0 的设计者承担了一种先验责任：他们所定义的不仅是语法，而是系统能够理解的所有可能世界的边界。

### 2.2 本体驱动，而不是数据源驱动

传统采集系统的开发流程是这样的：运营人员发现一个数据源 → 工程师编写针对性的爬虫 → 提取字段映射到数据库表 → 按需添加清洗逻辑。这个过程的问题是**倒置了认知的秩序**。dintal-harvest 要求反过来：

1. **先定义本体**：一辆汽车应该有哪些属性？这些属性是什么类型？哪些来源可信？多久更新一次？
2. **再配置来源**：哪些网站/API 能提供这些属性的值？
3. **引擎自动编排**：Scheduler 根据属性的 `freshness_class` 决定采集频率；Extractor 根据属性的 `source` 决定从哪个原始页面提取；Validator 根据属性的 `validation` 规则决定值是否合法。

> "To give a reason is to give a rule."  
> — Ludwig Wittgenstein, *Philosophical Investigations* (1953), §289

本体的每一项声明，本质上都是一条规则。属性不只是"数据库里的字段"，而是携带了完整语义的生命周期对象：它有来源（`source`）、有新鲜度要求（`freshness`）、有存储路由（`storage`）、有校验逻辑（`validation`）、有可信等级（`trust`）、有索引策略（`index_hint`）、有推理约束（`inference`）、有展示方式（`display`）。

这种**语义饱和**的设计哲学，拒绝让系统中的任何字段沦为"裸数据"。每一个数据单元从诞生的那一刻起，就是可调度、可验证、可推理、可展示的知识原子。

### 2.3 多模态联邦存储：承认这个世界没有统一的居所

> "The mind is not a vessel to be filled but a fire to be kindled."  
> — Plutarch, *On Listening to Lectures*

在数据存储的选型上，dintal-harvest 拒绝了一切"大一统"的诱惑。它的 Entity Registry 并不试图成为所有知识的唯一居所。相反，它扮演的是一个**户籍系统**的角色：记录每个实体的"身份档案"，以及它的知识碎片散落在哪些"居所"之中。

| 存储系统 | 认知职责 | 放弃的职责 |
|---------|---------|-----------|
| MySQL Entity Registry | 实体身份、结构化属性、跨系统指针 | 全文内容、向量、文件 |
| ClickHouse | 高频过滤、排序、聚合 | 原始数据、事务一致性 |
| GraphStore | 关系遍历、路径推理 | 大段文本、文件、向量 |
| RAGFlow | 长文本语义检索、向量召回 | 结构化精确查询 |
| OBS | 原始文件、溯源证据 | 任何可索引查询 |

这种**认知分工**背后的哲学是：不同形态的知识需要不同的居所。试图用单一数据库承载所有认知负载，不仅违背技术现实，也违背认识的本质。正如亚里士多德在《形而上学》中区分了"形式因"与"质料因"，dintal-harvest 区分了"实体身份"（形式）与"知识全文"（质料）：身份需要强一致的事务保障，而知识全文需要语义检索的弹性。

Entity Registry 的 `rag_refs`、`graph_node_id`、`oss_refs` 字段，则是**跨居所的地址簿**。Agent 查询时，Router 根据问题的类型决定访问哪个居所：精确属性查 Registry，关系推理查 GraphStore，语义检索查 RAGFlow，溯源取证查 OBS。没有一家独大，各司其职。

### 2.4 规则优先，LLM 兜底：确定性与柔性的边界

> "The future is already here — it's just not evenly distributed."  
> — William Gibson

在人工智能狂热席卷软件工程的今天，一种危险的倾向正在蔓延：将所有推理任务都外包给大语言模型。dintal-harvest 对这种倾向保持了清醒的距离。它的推理引擎遵循严格的优先级：

1. **规则引擎**（RuleEvaluator / ScriptEvaluator）处理一切可以形式化表达的推理
2. **嵌入检索**（Embedding Retrieval）处理语义近似的快速匹配
3. **LLM** 仅用于意图兜底、语义消歧和回答生成

> "凡是能说清楚的，都必须说清楚；凡是不可以说清楚的，必须保持沉默。"  
> — Ludwig Wittgenstein, *Tractatus Logico-Philosophicus* (1922), §7

维特根斯坦的这句著名结语，在此获得了工程化的诠释：规则引擎负责"能说清楚"的部分——数值范围校验、正则匹配、跨属性推理、时间计算；LLM 负责"不能或不应说清楚"的部分——用户的口语化表达、实体别名消歧、多轮上下文指代。

这条边界不是僵死的。系统通过三层意图识别——规则匹配 → 嵌入相似度 → LLM 兜底——动态分配认知负载。但核心的设计原则是：**LLM 不能绕过规则，规则的结果拥有更高的确定性权重**。这避免了系统退化为一个成本高昂、延迟不可控、解释性匮乏的纯 RAG 问答玩具。

在更深的哲学层面，这呼应了塔勒布在《反脆弱》中提出的"选择权理论"：

> "选择权让你不必每次都正确，只需要在正确时获得巨大收益，在错误时损失有限。"  
> — Nassim Taleb, *Antifragile* (2012)

规则引擎提供了"错误时损失有限"的确定下限；LLM 兜底提供了"正确时收益巨大"的柔性上限。两者结合，系统的整体反脆弱性显著高于任一极端方案。

### 2.5 运行副产物反哺模型：数据飞轮的反身性

> "知识本身就是一种行动的力量。"  
> — Francis Bacon, *Meditationes Sacrae* (1597)

dintal-harvest 不仅仅是一个数据采集系统，它同时是一个**数据生成系统**。在运行的过程中，它持续产生多种高价值的副产物：

- **提取样本**：Extractor 对原始内容的结构化输出
- **冲突仲裁样本**：同一实体不同来源的值发生冲突时的人工裁决结果
- **审核样本**：人工对实体质量状态的判定
- **Query/Intent 样本**：Agent 查询的路由决策与实际效果
- **Trace 样本**：数据从采集到入库的完整生命周期记录
- **QA 样本**：Agent 问答的上下文与回答

这些副产物通过 Easy Dataset 工作台被加工为微调训练数据，直接对接 LlamaFactory 完成行业模型的微调闭环。

这一设计的哲学基础是**反身性（Reflexivity）**——系统既是认知的主体，也是认知的对象。乔治·索罗斯在《金融炼金术》中如此描述反身性：

> "参与者的认知函数与参与函数同时发挥作用，二者的交互形成了一个反馈回路。"  
> — George Soros, *The Alchemy of Finance* (1987)

在 dintal-harvest 中，这个反馈回路表现为：系统采集的数据越多，运营人员审核和仲裁的样本就越多；样本越多，微调后的行业模型越强；模型越强，Extractor 的提取准确率越高，系统所需的人工干预越少，从而能够以更低的成本采集更多数据。

---

## 三、架构的演进思路：从"数据源驱动"到"本体论转向"

### 3.1 第一次认识论转向：倒置因果

传统系统的因果链：

```
数据源 → 爬虫 → 字段映射 → 数据库表 → 查询
```

dintal-harvest 的因果链：

```
本体定义 → 属性声明 → 来源匹配 → 自动采集 → 校验入库
```

这是一种**先验论**对**经验论**的反叛。经验论认为知识来自感官经验，因此系统应该从数据源出发；先验论认为知识的结构先于经验，因此系统应该从范畴框架出发。dintal-harvest 选择了后者——不是因为它更"正确"，而是因为它在跨行业复用的语境下更有效。

### 3.2 第二次认识论转向：从存储到指针

早期版本的架构设计曾考虑让 Entity Registry 承担全部存储职责——甚至规划了三阶段演进：单表 JSON → 动态建表 → 完全关系化。但动态 DDL 的风险很快暴露出来：大表 `ALTER TABLE` 导致锁表、动态 SQL 拼接的注入风险、L1 升级时 schema diff 与数据回填的高复杂度。

架构的第二次重大转向，是将 Entity Registry 从"知识仓库"重新定义为"知识指针册"。

> "To be is to be perceived."  
> — George Berkeley, *A Treatise Concerning the Principles of Human Knowledge* (1710)

贝克莱的这句著名命题，在此以倒置的方式成立：在 dintal-harvest 中，**"被指"（being referenced）才是"存在"的定义**。一个实体之所以存在，不是因为它拥有一堆属性值，而是因为它在 Entity Registry 中被赋予了一个全局唯一的身份，并携带着指向其知识碎片在各处居所的指针。

存储联邦的引入，使得系统不再追求"一个大一统的数据库"，而是接受**知识的分布式本质**：GraphStore 理解关系，RAGFlow 理解语义，OBS 保全文物质料，MySQL 维护身份与事务，ClickHouse 服务分析查询。Entity Registry 则是它们的 Federated View（联邦视图）。

### 3.3 第三次认识论转向：从代码到声明

dintal-harvest 最核心的工程承诺是：**引擎代码零改动，跨行业复用**。这个承诺的实现路径不是通过框架的抽象类，而是通过一套声明式 DSL。

> "Programs must be written for people to read, and only incidentally for machines to execute."  
> — Harold Abelson & Gerald Sussman, *Structure and Interpretation of Computer Programs* (1985)

SICP 中的这句名言在 dintal-harvest 中获得了新的含义：模型包的 YAML 配置不是"写给人看"的，而是写给一个自动化的执行引擎。但这里的"执行引擎"不是一个黑盒的 LLM，而是一个白盒的规则解释器——每一行配置的行为都是确定性的、可追踪的、可审计的。

这意味着，行业架构师不必是资深程序员。他们只需要掌握这套 DSL 的语义——正如柏拉图学园门口那句铭文："不懂几何学者不得入内"，dintal-harvest 的"几何学"就是本体论的基本概念：实体、属性、关系、规则、来源、管道。

---

## 四、"坐一看二望三"：架构文档如何对齐人与 Agent

> "Architecture is the decisions that you wish you could get right early in a project."  
> — Martin Fowler, "Who Needs an Architect?" (2003)

架构文档常常面临一个尴尬的处境：写得太抽象，开发团队无法落地；写得太具体，又沦为施工图，失去了指导长期演进的能力。dintal-harvest 的架构文档试图走一条中间道路——**一套能够让架构师与 AI Agent 在同一认知水平上协作的文档体系**。

### 4.1 "坐一"：MVP 的确定性边界

架构文档明确划分了 Phase 1 的**最小闭环**：

- 本体驱动的声明式采集
- Entity Registry 的实体身份管理
- 基础校验与冲突解决
- 人工审核链路
- 极简的 Agent 查询

"坐一"意味着**先把屁股坐稳**。不是什么都做，而是让最核心的价值链路先转起来。在这个 MVP 中，GraphStore 可以退化为 MySQL 中的简单关系表，RAGFlow 可以后置，ClickHouse 可以暂缓，Easy Dataset 可以手动导出 JSONL。所有"望三"时的宏大构想，在"坐一"阶段都被诚实地标记为"暂不实现"。

> "The difference between successful people and really successful people is that really successful people say no to almost everything."  
> — Warren Buffett

巴菲特的"不"哲学在这里同样适用。一个好的架构文档必须在每一处都清楚地标明：这个我们现在不做。这种克制不是缺乏雄心，而是对复杂性的敬畏。

### 4.2 "看二"：演进路径的清晰路标

架构文档不只画蓝图，还**明确地铺垫了第二次演进的信号**：

- 当数据量超过 MySQL JSON 查询的能力边界时，ClickHouse 宽表自然接入
- 当关系推理成为查询瓶颈时，GraphAdapter 从 MySQL 实现切换到图数据库
- 当人工审核成为运营瓶颈时，审核样本积累到足以启动自动微调
- 当新行业的模型包需要规则表达能力超出 YAML 的极限时，Script Sandbox（RestrictedPython）提供受控的脚本执行能力

这些都不是临时起意的补丁，而是在架构之初就预留的"扩展点"（Extension Points）。正如 Christopher Alexander 在《建筑的永恒之道》中所描述的：

> "每一个模式都描述了一个在我们的环境中反复出现的问题，以及该问题解决方案的核心要义。"  
> — Christopher Alexander, *A Pattern Language* (1977)

"看二"的本质，是在当前的设计中为未来的模式预留空间，而不是为未来写代码。

### 4.3 "望三"：愿景的诚实表述

架构文档中的 Phase 3——多行业并行、数据飞轮闭环、复杂推理引擎、L2 租户级 overlay——被明确地表述为**愿景而非计划**。这不是逃避责任，而是一种塔勒布所说的**可选择性（Optionality）**：

> "选择权的核心在于：你不必预测未来，你只需要为未来准备好有利的非对称性。"  
> — Nassim Taleb, *Antifragile* (2012)

"望三"让团队知道方向在哪里，但不要求团队在第一天就把所有道路都修完。Agent 团队在实现 Phase 1 时，可以清楚地看到自己写的每一行代码在 Phase 2/3 中的位置——哪些会被替换，哪些会保留，哪些会被重构。

### 4.4 架构师与 Agent 的对齐

这份架构文档的独特价值在于：**它足够结构化，以至于一个经过适当训练的 AI Agent 能够从文档中推导出实现决策**。

这不是说 Agent 可以取代架构师。恰恰相反——架构师的角色被重新定义为：

- 定义 L0 DSL 的范畴边界
- 决策"做与不做"的哲学边界
- 审核 Agent 生成的模型包质量
- 在 Agent 遇到边界外的问题时，更新 DSL 或修正架构

Agent 的角色则是：

- 从架构文档解析实现规范
- 生成符合规则的行业模型包
- 在预定义的扩展点内自动完成适配
- 将运行副产物整理为训练数据

> "The real problem is not whether machines think but whether men do."  
> — B.F. Skinner

BF·斯金纳的这句话提醒我们：AI Agent 不需要"理解"本体论哲学——它只需要忠实地执行文档中编码的规则。真正需要理解哲学的是人类架构师，因为他们负责定义 Agent 可以执行什么、不能执行什么。

当两者在同一个语义层级上工作时——架构师用本体论概念思考，Agent 用 DSL 语法实现——系统就获得了**认知一致性**。不会出现"架构师想的是一回事，Agent 做的是另一回事"的经典对齐失败。

---

## 五、反思与自觉：承认边界是一种力量

### 5.1 DSL 不是万能药

任何架构文档如果不敢谈论自己的局限，就不值得信任。dintal-harvest 的架构文档在多处诚实地标明了"当前不包含"和"后续可能演进"：

- 引擎不内置行业业务规则——它执行规则，但不"理解"规则的业务含义
- 规则表达能力受限于 L0 DSL 的范畴——如果行业需要超出范畴的表达，必须更新 L0
- LLM 兜底存在成本、延迟和幻觉风险——它不是系统的真相来源
- 数据飞轮依赖人工审核质量——垃圾进，垃圾出

> "The lust for power is not rooted in strength but in weakness."  
> — Erich Fromm, *Escape from Freedom* (1941)

弗兰姆的这句话反向启示我们：一个系统展示力量的方式，不是宣称自己能做一切，而是**清晰地标记出自己的无能边界**。知道什么不做，是比知道什么做更大的智慧。

### 5.2 联邦存储的一致性代价

多模态联邦存储带来了灵活性的同时，也引入了最终一致性的复杂性。架构文档没有回避这个问题，而是设计了一套补偿机制：

- Registry 作为主记录先写，Graph/RAG/OBS 异步扇出
- 跨系统指针（`graph_node_id`、`rag_refs`）回写机制
- 周期性一致性检查器作为兜底
- RAGFlow 检索后反查 Registry 状态过滤

> "You can't have your cake and eat it too."  
> — English proverb

这句古老的英语谚语在分布式系统中获得了新的诠释：你无法同时获得强一致性和分布式灵活性。dintal-harvest 的选择是**承认取舍，然后设计机制来管理取舍的后果**。

### 5.3 本体论不是银弹

最后，必须警惕一种浪漫的误解：认为一旦建立了本体，所有的工程难题都会迎刃而解。事实是，本体的设计本身就是一项充满政治和权衡的工作：

- 属性的粒度应该多大？一辆汽车的"续航"是单一属性，还是拆分为"CLTC续航"、"WLTP续航"、"实际续航"？
- 关系的方向性如何处理？"属于"关系是否应有反向的"包含"关系？
- 版本演化如何处理？当本体升级时，已有数据如何迁移？

这些问题没有通用答案。它们需要在具体的行业语境中，由既懂技术又懂业务的人反复权衡。本体论提供的是**共同的语言**，而不是**现成的答案**。

> "Philosophy is a battle against the bewitchment of our intelligence by means of language."  
> — Ludwig Wittgenstein, *Philosophical Investigations* (1953), §109

维特根斯坦提醒我们：语言（包括本体论语言）既可以照亮思维，也可以遮蔽现实。使用这套工具的人，必须时刻保持对工具自身的反思。

---

## 六、结语：在确定性与可能性之间

dintal-harvest 的架构设计，最终指向一个古老的哲学命题：**如何在有限的形式系统中表达无限的经验世界**？

它的回答是：不追求在单一系统中穷尽一切，而是——

- 通过**本体**预埋认知的范畴，让系统"知道"如何看世界
- 通过**联邦存储**承认知识的分布式本质，让每个子系统做它最擅长的事
- 通过**规则引擎+LLM兜底**在确定性与柔性之间保持张力
- 通过**声明式配置**让行业知识外置，实现引擎的零改动复用
- 通过**数据飞轮**让运行过程本身成为改进的源泉

> "The only true wisdom is in knowing you know nothing."  
> — Socrates, as recorded by Plato in *Apology*

苏格拉底式的无知，在工程实践中体现为**对复杂性的敬畏**。dintal-harvest 没有选择成为另一个"无所不能"的平台，而是在自己的领域内做到了**结构清晰、边界明确、路径可演**。这份架构文档的价值，不在于它描述了一个完美的系统，而在于它为架构师和 AI Agent 提供了一套**可共享的认识论框架**——让人们在面对同一个问题时，能够用同一套语汇思考，用同一把尺子衡量。

这或许就是"坐一看二望三"的真正含义：不是为了预测未来，而是为了**在当下的每一个决策中，都为未来的可能性保留选择的权利**。

---

## 参考引用

1. Abelson, H., & Sussman, G.J. (1985). *Structure and Interpretation of Computer Programs*. MIT Press.
2. Alexander, C. (1977). *A Pattern Language: Towns, Buildings, Construction*. Oxford University Press.
3. Bacon, F. (1597). *Meditationes Sacrae*.
4. Berkeley, G. (1710). *A Treatise Concerning the Principles of Human Knowledge*.
5. Fromm, E. (1941). *Escape from Freedom*. Farrar & Rinehart.
6. Fowler, M. (2003). "Who Needs an Architect?" *IEEE Software*, 20(5), 11-13.
7. Gibson, W. (various interviews). Quote about the future being unevenly distributed.
8. Kant, I. (1781). *Critique of Pure Reason* (Kritik der reinen Vernunft).
9. Korzybski, A. (1933). *Science and Sanity: An Introduction to Non-Aristotelian Systems and General Semantics*. Institute of General Semantics.
10. Leibniz, G.W. (1666). *Dissertatio de Arte Combinatoria*.
11. McLuhan, M. (1964). *Understanding Media: The Extensions of Man*. McGraw-Hill.
12. Plato. *Apology* (记录苏格拉底言论).
13. Soros, G. (1987). *The Alchemy of Finance*. Simon & Schuster.
14. Taleb, N.N. (2012). *Antifragile: Things That Gain from Disorder*. Random House.
15. Wittgenstein, L. (1922). *Tractatus Logico-Philosophicus*.
16. Wittgenstein, L. (1953). *Philosophical Investigations* (Philosophische Untersuchungen).
17. 相关技术实践: Domain-Driven Design (Evans, 2003), Microservices Patterns (Richardson, 2018), DSL Engineering (Voelter et al., 2013), Ontology Engineering (Studer et al., 1998).
