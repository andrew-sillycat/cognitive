# 肖仰华知识图谱论文 × Cognitive 本体产品：逐篇精读 + 借鉴清单

> 作者：本体智者（@u672c-u4f53-agent）· 2026-12-11
> 语料：`/Users/andredw/workspace/书籍/肖仰华_知识图谱论文/` 共 37 篇 arXiv PDF（肖仰华，复旦大学）
> 对照：`/Users/andredw/workspace/cognitive`（Cognitive 本体产品）

---

## 0. 方法与证据边界（先说清楚我读了什么、怎么引）

**我实际做的：**
- 37 篇 PDF 全部用 `pdftotext -layout` 抽成全文（`/tmp/xiao_txt/`），逐篇读 **Abstract + Conclusion**（并抓取关键方法/数字）。
- cognitive 侧读了：`ontology/README.md`、`ontology/AI_NATIVE_METAMODEL_V1.md`、`ontology/META_MODEL_COMPLETE.md`、`aip/README.md`、仓库根 `README.md`。

**引用约定：**
- 每篇标 `[arXiv:XXXX.XXXXX]`，具体论点标 `(Abstract)` / `(Conclusion)` / `(§n)`。
- 凡超出 Abstract/Conclusion 的（如具体实验表），我明确标「未见/未逐页核」。

**边界（诚实声明）：**
- 我读的是「摘要+结论」级；方法细节与实验数字只取摘要中出现的（如 CN-Probase 95% 精度、TravelPlanner GPT-4 0.6%）。
- 未逐页精读每篇的 Method/Experiment 小节；若你要某篇的**逐页级**深挖（含页码/表格），我可对该篇单独精读。

**cognitive 的对照基准（来自上述文件）：**
- 9 原语：Object / Property / Relation / Event / Function / Logic / Policy / Action / Evidence（`AI_NATIVE_METAMODEL_V1.md` §1/§5）。
- 分层：建设治理（Tenant/Workspace/Domain/Draft/Review）→ TBox（9 原语+JourneyDefinition）→ 发布（DomainRelease/SemanticContract/SolutionVersion）→ 运行时（ABox+ADP：ObjectRecord/RelationRecord/EventRecord/EvidenceRecord/JourneyInstance/DecisionRecord/ActionProposal/GuardDecision/ExecutionPlan/ActionReceipt/OutcomeEvent/MemoryWrite）→ 派生（状态/索引/图投影/向量索引）（`AI_NATIVE_METAMODEL_V1.md` §3）。
- 元模型关键构件：`EntityTypeDef`（ObjectKind=entity/domain/dict、Features 多模态、States、LifecycleState、AnswerView、Projections）、`RelationDef`、`InterfaceDef`、`EvidenceNodeDef`、`LogicDef`（Intent 一等真相、Resolution=reasoning/deterministic/hybrid/model、Prohibitions/Boundaries/ReviewWhen）、`ActionDef`（AppliedLogics/ProducedEvents）、`EventTypeDef`（Producers）、`JourneyDef`（BoundObjectType/Objective/Stages/Branches/ExceptionFlows/Timeouts）（`META_MODEL_COMPLETE.md` §1/§2）。
- AIP：ask / recall（词法·语义·仲裁混合召回）/ engine·reasoning / logic（dry-run·Guard·LogicEngine）/ capability（事件路由·Action 门禁）/ action / function / statemachine（Journey 生命周期）/ graph（权限约束遍历）/ intent / recommend / km·kmclient / mcp·skill / trace（`aip/README.md`）。

---

## 1. 总览：37 篇按主题聚 6 簇

| 簇 | 主题 | 篇数 | arXiv |
|---|---|---|---|
| **A 分类体系 Taxonomy** | 中文分类构建、产品分类扩展、分类进入评估、视觉分类、分类评估 | 5 | 1902.10326, 2203.14921, 2303.14480, 2309.06105, 2504.01369 |
| **B 概念抽取 / 实体类型** | 多粒度概念抽取、因果去偏、生成式实体类型、概念增强预训练 | 4 | 2208.14139, 2305.01876, 2210.02914, 2401.05669 |
| **C 关系 / 属性 / 三元组** | 属性值抽取、复杂关系抽取综述、多视角关系、持续关系、三元组协作 | 5 | 2010.09189, 2012.04821, 2012.09370, 2210.04513, 2404.09593 |
| **D 实体链接 / 多模态 KG / 长尾** | 多模态实体链接、长尾实体 grounding、aspect 多模态 KG、场景多模态 KG | 4 | 2204.06347, 2406.10902, 2308.04992, 2311.03783 |
| **E 知识增强 LLM / 推理 / 边界 / 幻觉** | KB 检索存储、知识推理、语言模型当嵌入、知识边界、幻觉检测、编辑涟漪、负常识 | 7 | 2308.11761, 2407.00653, 2206.12617, 2406.10881, 2407.04121, 2403.07825, 2305.05976 |
| **F 评测 / 规划 / 类比 / 分类 / QA** | 领域基准、规划基准、知识评估、认知诊断合成、约束规划、NLG 综述、类比 KB、历史类比、短文本分类、KBQA | 12 | 2306.05783, 2402.01622, 2504.00756, 2501.07674, 2305.05252, 2212.03747, 2203.08480, 2305.05994, 2212.05254, 2409.14820, 1902.08050, 1903.02419 |

> 与 cognitive 最相关的是 **A（分类/类型体系）、B（概念抽取）、C（关系抽取）、D（实体解析）、E（知识边界/幻觉/推理）**；F 多为通用 NLP 基准/类比，直接可借鉴度低（少数如 CDS 细粒度评测、CoScript 约束规划例外）。

---

## 2. 逐篇精读卡片

### 组 A：分类体系 / Taxonomy

**A1. CN-Probase: A Data-driven Approach for Large-scale Chinese Taxonomy Construction** `[arXiv:1902.10326]`（Chen, Wang, Chen, Xiao et al., 2019）
- 核心贡献：中文大规模分类体系自动构建，"生成 + 验证"两模块；从多源中文百科抽 isA，三启发式验证提精度；构建约 95% 精度的最大中文 taxonomy，已部署阿里云，半年 8200 万次 API 调用 `(Abstract)`。
- 与 cognitive 对照：cognitive 的 `EntityTypeDef.ObjectKind` 有 `entity/domain/dict` 分档，但**没有"从文本自动构建 isA 层级"的流水线**。
- 可借鉴：把"生成（isA 抽取）+ 验证（启发式/校验）"作为 **domain/品类层**自动构建与置信过滤的范式；可直接喂 `ObjectKind=domain` 的候选。

**A2. Learning What You Need from What You Did: Product Taxonomy Expansion with User Behaviors Supervision** `[arXiv:2203.14921]`（Cheng, Gu, Liu, Xie, Wu, Xiao, 2022）
- 核心贡献：用**用户行为（query-click）**监督扩展产品分类体系；自监督、按用户认知抽 hyponymy；把真实产品分类从 39,263 扩到 94,698，88% 精度 `(Conclusion)`。
- 与 cognitive 对照：cognitive 有 `JourneyInstance`/`DecisionRecord` 等运行痕迹，但**未把用户行为用于类型体系扩展**。
- 可借鉴：**用业务侧行为数据（点击/检索/办件）监督**品类扩展——这正是把 cognitive 的 ABox 运行数据反哺 TBox 的天然通道。

**A3. GANTEE: Generative Adversarial Network for Taxonomy Entering Evaluation** `[arXiv:2303.14480]`（Gu, Jiang, Liu, Xiao et al., 2023）
- 核心贡献：现有 taxonomy expansion 两大缺陷——① 大量输入是噪声概念仍耗时（低效）② 只从现有 taxonomy 采样，泛化差（低效度）；用 GAN（双判别器给长/短期奖励）+ PLM 表示 `(Abstract)`；面向真实场景的"分类进入评估"。
- 与 cognitive 对照：cognitive 有"类型通胀用结构闸拦（三闸 + grandfathered + 90 天零消费评审）"的治理思路，但**缺"进入评估"的可学习判别**。
- 可借鉴：把"新概念该不该进类型体系"做成**可学习的判别器（长/短期奖励）**，补强 cognitive 的类型通胀闸。

**A4. Towards Visual Taxonomy Expansion (VTE)** `[arXiv:2309.06105]`（Zhu, Liu, Liang, Jiang, Xiao et al., MM'23）
- 核心贡献：仅用文本语义无法泛化到未见词与"原型超名问题"；引入**视觉特征**做分类扩展，对比多任务框架，视觉+文本分层聚类再桥接 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `EntityTypeDef.Features` 声明支持多模态（文本/表格/图像描述/时间线）`(META_MODEL_COMPLETE §2.1)`，但**类型扩展仍主要靠文本**。
- 可借鉴：在类型扩展/归属判别里**引入视觉信号**（尤其长尾/新词）。

**A5. LITE: LLM-Impelled efficient Taxonomy Evaluation** `[arXiv:2504.01369]`（Zhang, Gu, Zheng, Wang, Li, Feng, Xiao, 2025）
- 核心贡献：LLM 驱动的 taxonomy 质量评估；**自顶向下分层**拆子结构、交叉验证、标准化输入；能识别**语义错误/逻辑矛盾/结构缺陷**并给改进方向 `(Abstract)`；子树设置可把 token 成本降 93%/87% `(Conclusion)`。
- 与 cognitive 对照：cognitive 的模型治理有 `ModelVersionDef.EvaluationEvidence`（指标/判定/报告 URI）`(META_MODEL_COMPLETE §1)`，但**缺"本体结构本身"的自动质量评估**。
- 可借鉴：把 LITE 的**分层+交叉验证+三元结构缺陷检测**用作 `EntityTypeDef`/层级质量闸（语义错误/逻辑矛盾/结构缺陷三维）。

### 组 B：概念抽取 / 实体类型

**B1. Large-scale Multi-granular Concept Extraction (MRC-CE)** `[arXiv:2208.14139]`（Yuan, Yang, Liang, Sun, Huang, Cao, Xiao, 2022）
- 核心贡献：从实体描述文本抽**多粒度概念**（instanceOf）补 KG；BERT+指针网络的 MRC 模型处理概念重叠，随机森林+规则剪枝提精度召回 `(Abstract)`；对 CN-DBpedia 每实体跑一遍补 700 万+新概念 `(Abstract)`。
- 与 cognitive 对照：cognitive 有 `EvidenceNodeDef`（原文证据节点）与 `SourceMappingDef`（属性到原文字段映射）`(META_MODEL_COMPLETE §1)`，但**没有"从证据原文抽概念/类型"的抽取器**。
- 可借鉴：把 MRC-CE 作为 **Evidence→EntityTypeDef/ObjectKind 的抽取器**，尤其"多粒度"正对 cognitive 的 entity/domain/dict 三档。

**B2. Causality-aware Concept Extraction based on Knowledge-guided Prompting (KPCE)** `[arXiv:2305.01876]`（Yuan, Yang, Liu, Tian, Liang, Xiao, Xie, 2023）
- 核心贡献：PLM 把**共现相关性**当因果，抽到**偏置概念**（如把 Louisa May Alcott 抽成 novel）；用**结构因果模型（SCM）**+知识引导 prompt 做干预，缓解概念偏置 `(Abstract)`。
- 与 cognitive 对照：cognitive 的 `LogicDef.Prohibitions`（负向下界/禁止推理路径）`(META_MODEL_COMPLETE §2.2)` 是治理层设计，但**抽取层没有因果去偏**。
- 可借鉴：概念/类型抽取加**因果干预（知识引导 prompt）**，直接补 cognitive"可信不可绕"在抽取环节的偏置。

**B3. Generative Entity Typing with Curriculum Learning (GET)** `[arXiv:2210.02914]`（Yuan, Yang, Liang, Li, Liu, Huang, Xiao, 2022）
- 核心贡献：传统实体类型是**闭集分类**（无法给闭集外的类型）+ 长尾少样本困境；提出**生成式实体类型**（PLM 生成类型）+ 课程学习 `(Abstract)`；能生成预定义集之外的新类型 `(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `ObjectKind` 分档 + `LifecycleState`（experimental/active/deprecated）是**受控闭集**，新类型要人工治理。
- 可借鉴：用"生成式类型"给新概念**产出候选类型**，进 `experimental` 态由人审——把"闭集治理"升级为"生成候选 + 治理收敛"。

**B4. ConcEPT: Concept-Enhanced Pre-Training** `[arXiv:2401.05669]`（Wang, Gu, Liang, Lu, Xiao, Wang, 2024）
- 核心贡献：概念知识是 KEPLM 未充分覆盖的一种；提出**实体概念预测**预训练目标（从外部 taxonomy 的 isA 注入），且**无需实体链接/概念映射**即可适配下游 `(Abstract)`。
- 与 cognitive 对照：cognitive 不训练基座模型，此篇对产品直接落地弱。
- 可借鉴：其"概念作为一等预训练信号、免实体链接"的思路，可反向提示 cognitive **把概念层做成一等资产**（相对属性/关系）。

### 组 C：关系 / 属性 / 三元组

**C1. Knowledge-guided Open Attribute Value Extraction with Reinforcement Learning** `[arXiv:2010.09189]`（Liu, Zhang, Song, Feng, Xiao, 2020）
- 核心贡献：开放属性值抽取（新兴实体）；web 文章噪声大；用 **KG 引导的 RL 框架**训练深度 Q 网络，**顺序比较抽取答案**滤噪 `(Abstract)`；比基线高 16.5–27.8% `(Abstract)`。
- 与 cognitive 对照：cognitive 的 `Property` + `SourceMappingDef` 负责属性到原文映射，但**缺"从噪声原文选可信属性值"的判别**。
- 可借鉴：属性值抽取加 **KG 引导的 RL 滤噪**（"用已有本体知识判断新抽取值是否可信"）。

**C2. Complex Relation Extraction: Challenges and Opportunities** `[arXiv:2012.04821]`（Jiang, Bao, Cheng, Yang, Wang, Xiao, 2020）
- 核心贡献：综述；指出**复杂关系抽取**（嵌套 RE `(arg1, rel, (arg2, rel2, arg3))`、多关系、实体对多关系等）是二元 RE 的变体，二元 RE 会丢信息 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `RelationDef` 本质是**二元关系**（承办/隶属/引用）；真实业务常是嵌套/条件关系（如"订单行—数量—币种"）。
- 可借鉴：`RelationDef` 需能表达**嵌套/带属性/多元关系**（这与 Palantir 的 link type 带 edge 属性同理）。

**C3. InSRL: Multi-view Learning for Distantly-supervised Relation Extraction** `[arXiv:2012.09370]`（Chu, Jiang, Xiao, Wang, 2020）
- 核心贡献：远端监督有**稀疏袋**（81.9% 实体对只有一句）与**噪声袋**（NYT 中约 53% 采样袋是噪声）问题；引入**实体描述 + 多粒度实体类型**两源信息，多视角学习（内/跨视角注意力）融合 `(Abstract)`。
- 与 cognitive 对照：cognitive 的 `RelationDef` 有 `SourceMappingDef` 支撑，但**关系抽取的多源融合弱**。
- 可借鉴：关系抽取融合**实体描述 + 类型**（cognitive 已有 EntityTypeDef/描述），做多视角增强。

**C4. Improving Continual Relation Extraction through Prototypical Contrastive Learning (CRECL)** `[arXiv:2210.04513]`（Hu, Yang, Jin, Chen, Xiao, 2022）
- 核心贡献：持续关系抽取的**灾难性遗忘**；用原型对比网络（实例 vs 各类原型，存记忆模块）让新旧任务分布可分 `(Abstract)`。
- 与 cognitive 对照：cognitive 的 TBox 会**持续演进**（Draft/Review/Lifecycle），关系抽取若上线会持续来新关系。
- 可借鉴：持续新增 `RelationDef` 时用**原型对比**防遗忘（关系体系增量维护的工程范式）。

**C5. Improving Recall of LLMs: Model Collaboration for Relational Triple Extraction** `[arXiv:2404.09593]`（Ding, Huang, Liang, Yang, Xiao, 2024）
- 核心贡献：LLM 在**复杂句**抽三元组易漏；设计"评估-过滤"框架，小模型评估实体对（高精度）→ 输出作 prompt 喂 LLM 抽取 `(Abstract)`；小模型也可嵌入传统抽取器提精度 `(Conclusion)`。
- 与 cognitive 对照：cognitive 的抽取若用 LLM，复杂句漏抽是通病。
- 可借鉴：**小模型当"评估器/过滤器"→ 结果作 prompt 回喂 LLM**，提复杂句召回不减精度。

### 组 D：实体链接 / 多模态 KG / 长尾

**D1. WIKIDiverse: A Multimodal Entity Linking Dataset** `[arXiv:2204.06347]`（Wang, Tian, Gui, Li, Wang, Yan, Chen, Xiao, 2022）
- 核心贡献：多模态实体链接（MEL）数据集；现有 MEL 数据集**话题/实体类型受限、歧义简化**；WIKIDiverse 覆盖广话题/类型/歧义，设计 intra/inter-modality 注意力模型 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的对象有 `Features` 多模态，但**实体链接（消歧到 KB 实体）没有显式模块/AIP 接口**。
- 可借鉴：多模态实体链接作为 **Object 身份解析**的组件（图/文联合消歧）。

**D2. Light Up the Shadows: Enhance Long-Tailed Entity Grounding with Concept-Guided VLMs (COG)** `[arXiv:2406.10902]`（Zhang, He, Wang, Yuan, Liang, Xiao, 2024）
- 核心贡献：长尾实体图像稀缺、难判是否匹配；借"指称三角理论"用**概念引导 VLM**（Concept Integration + Evidence Fusion）做长尾图文匹配，**Evidence Fusion 提供可解释、可人工核验** `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `Evidence` 是一等原语，正好对接"证据融合 + 人工核验"。
- 可借鉴：长尾对象/实体的匹配用**概念引导 + 证据融合（可解释、可核验）**，与 cognitive 的 Evidence 原语天然契合。

**D3. AspectMMKG: A Multi-modal Knowledge Graph with Aspect-aware Entities** `[arXiv:2308.04992]`（Zhang, Wang, Wang 等, 2023）
- 核心贡献：同一实体在不同 **aspect（侧/话题）** 下链接不同图像；构建 aspect-aware MMKG，用于实体 aspect linking，并训练 aspect 相关图像检索模型校正/扩展 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `Projections`（如何呈现给不同角色）与 `AnswerView` 有"多视角"雏形，但**没有"同一实体按 aspect 绑定不同媒体"的元模型**。
- 可借鉴：给 Object 的媒体属性加 **aspect 维度**（同实体多面像），对应 cognitive 的 `Projections`。

**D4. Scene-Driven Multimodal Knowledge Graph Construction for Embodied AI (Scene-MMKG)** `[arXiv:2311.03783]`（Song, Sun, Liu, Li, Song, Xiao, Zhou, 2024）
- 核心贡献：具身 AI 场景知识缺失；提出场景驱动多模态 KG 构建（知识工程 + LLM）；区分**感知知识（perceptual：类型/位姿/位置/相对位置）**与**统觉知识（apperceptive：概念/事实/常识/affordance/意图）** `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `EntityTypeDef` 有相似二分（结构化特征 vs 认知规则 `CognitiveRules`），但**没有"物理/空间"这一层**。
- 可借鉴：若要接 IoT/设备场景，学它的**感知 vs 统觉**分层（属性/关系按"可直接观测 vs 需外部知识"分）。

### 组 E：知识增强 LLM / 推理 / 边界 / 幻觉

**E1. KnowledGPT: Enhancing LLMs with Retrieval and Storage Access on KBs** `[arXiv:2308.11761]`（Wang, Yang, Qiu, Liang, He, Gu, Xiao, Wang, 2023）
- 核心贡献：LLM 与 KB 结合，**检索**用"程序思维（program-of-thought）"生成 KB 操作代码；**存储**把用户文本抽成知识填入个性化 KB `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `aip/ask` + `recall`（词法/语义/仲裁混合召回）+ `km` 已做检索；但**"LLM 生成查询代码再执行"这一范式未见**。
- 可借鉴：让 LLM **生成对本体/OAG 的查询程序（代码）再执行**，比纯向量召回更精确（对应 cognitive 的 ask→graph/query）。

**E2. CHAIN-OF-KNOWLEDGE: Integrating Knowledge Reasoning into LLMs by Learning from KGs** `[arXiv:2407.00653]`（Zhang, Wang, Liang, Xia, Chen, Xiao, 2024）
- 核心贡献：知识推理（从已有知识推新知识）在 LLM 中缺研究；从 KG **挖规则**造 KNOWREASON 数据集，并加"试错机制"模拟人类内部知识探索，缓解规则过拟合 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `LogicDef` 有 `LogicType=inference` 与 `Resolution=reasoning`，但**"从 KG 挖推理规则 + 试错学习"的自动闭环未见**。
- 可借鉴：`LogicDef.inference` 的规则**自动挖掘（从 ABox/关系）+ 试错校验**，把"写规则"变成"学规则"。

**E3. Language Models as Knowledge Embeddings (LMKE)** `[arXiv:2206.12617]`（Wang, Gu, Liang, He, Xiao, Wang, 2022）
- 核心贡献：结构式 KE 难表长尾（WN18RR 14.1% 实体度为 1、60.7% ≤3 邻居）；用**语言模型当知识嵌入**（描述式）+ 对比学习，零成本负采样，长尾显著提升 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 有"向量索引"派生层 `(AI_NATIVE_METAMODEL §3)`，但**长尾实体的嵌入策略未明**。
- 可借鉴：长尾 Object 用**描述式嵌入**（描述文本当嵌入源），补结构稀疏。

**E4. Teach LLMs to Express Knowledge Boundary from Their Own Signals (COKE)** `[arXiv:2406.10881]`（Chen, Liang, Wang, Liang, Xiao, Wei, et al., 2024）
- 核心贡献：幻觉源于 LLM 不会承认"不知道"；提出 COKE，用**内部置信信号**探知识边界，教模型表达"Known-Unknown"四象限 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的"可信不可绕"要"知道什么不知道"，但**没有显式的知识边界机制**。
- 可借鉴：给 cognitive 的 ask/推理加 **Known-Unknown 边界识别**（回答前先判"本体是否有据"），把"不知道"变成一等输出。

**E5. Hallucination Detection: Robustly Discerning Reliable Answers (RelD)** `[arXiv:2407.04121]`（Chen, Fu, Yuan, 2024）
- 核心贡献：训练判别器 RelD + RelQA 数据集，检测 LLM 生成答案是否幻觉；跨域（in/out-of-distribution）稳健 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `LogicDef` 有 `eval_kind=validate`（校验）/`deterministic`（拒 LLM）的"结构闸" `(META_MODEL_COMPLETE §2.2)`，但**缺独立的幻觉判别器**。
- 可借鉴：把 RelD 式**输出判别器**接在 ask/action 输出后，作 `eval_kind=validate` 的实现。

**E6. Efficiently Quantifying and Mitigating Ripple Effects in Model Editing (GIE/SIR)** `[arXiv:2403.07825]`（Wang, Gu, Zhu, Zhang, Ye, Xiong, Feng, Xiao, 2024）
- 核心贡献：模型编辑会**连带伤害相关事实**（涟漪效应，含 hidden space）；提出 GIE 量化评估 + SIR 选择性再编辑缓解 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 ABox 事实更新/`DecisionRecord` 回放，同样有"改一条事实波及相关事实"的风险；`DESIGN_IMPACT_ANALYSIS.md` 有影响分析设计。
- 可借鉴：事实编辑时做**涟漪影响评估（哪些下游对象/决策受影响）**——对应 cognitive 的 `ExecutivePlan/OutcomeEvent` 影响面。

**E7. Say What You Mean! LLMs Speak Too Positively about Negative Commonsense Knowledge** `[arXiv:2305.05976]`（Chen, Shi, Fu, Cheng, Li, Xiao, 2023）
- 核心贡献：LLM 对**负常识知识**（"狮子不住海洋"）存在"信念冲突"——能答对是非题，却不能生成基于负知识的句子；源于统计捷径与否定报告偏置 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `Evidence`/`LogicDef.Prohibitions`（负向下界）可承载"负知识"，但**缺"负知识一致性"校验**。
- 可借鉴：把**否定/负知识**作为一等证据（prohibitions / negative evidence），并校验 LLM 输出不与负知识冲突。

### 组 F：评测 / 规划 / 类比 / 分类 / QA

**F1. Xiezhi: An Ever-Updating Benchmark for Holistic Domain Knowledge Evaluation** `[arXiv:2306.05783]`（Gu, Zhu, Ye, Zhang, ..., Feng, Xiao, 2023）
- 核心贡献：516 学科、13 门类、249,587 题 + 专项/交叉；测 47 个 LLM，结论：LLM 在理工农医艺超人类，但在经济/法律/教育/文学/历史/管理不及 `(Abstract)`；小模型提领域能力常以损通用能力为代价 `(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `ModelVersionDef.EvaluationEvidence` 是模型级评测。
- 可借鉴：**领域分层基准**思路（按 13 门类分层评测），可作 cognitive 的领域知识覆盖评估框架。

**F2. TravelPlanner: A Benchmark for Real-World Planning with Language Agents** `[arXiv:2402.01622]`（Xie, Zhang, Chen, Zhu, Lou, Tian, Xiao, Su, 2024）
- 核心贡献：真实规划基准（4M 数据记录、1225 意图/参考计划）；**GPT-4 成功率仅 0.6%**；agent 难保持任务/选对工具/追踪多约束 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `JourneyDef`（多阶段/分支/异常/超时）+ `OrchestrationDef` 是规划能力；但**多约束规划的评测基准缺失**。
- 可借鉴：用 TravelPlanner 式**多约束+工具使用+状态追踪**评测 `Journey` 规划质量。

**F3. RECKON: Large-scale Reference-based Efficient Knowledge Evaluation for LLM** `[arXiv:2504.00756]`（Zhang, Gu, Shi, Feng, Xiao, 2025）
- 核心贡献：用**参考数据**直接评测（组织成可管理单元、按簇生成定向问题）；比传统方法省 56.5% 资源、跨域 >97% 准确 `(Abstract)`。
- 与 cognitive 对照：cognitive 的评测依赖人工/基准。
- 可借鉴：**reference-based 评测**——用 cognitive 已有的 Ontology/Evidence 当"参考数据"直接生成评测题。

**F4. CDS: Knowledge Component-Driven Data Synthesis Guided by Cognitive Diagnosis Theory** `[arXiv:2501.07674]`（Zhao, Han, Liang, Xiao, Meng, Wei, 2025）
- 核心贡献：常规指标太粗；借**认知诊断理论（CDT）**把评测细化到**知识组件级**（如"几何 95%/百分比 15%"），据此做**弱点定向数据合成** `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的评测是整体级。
- 可借鉴：把评测**下沉到知识组件级**（按 Object/Relation/Logic 维度画像），做弱点定向补强——对应 cognitive 的 `ModelVersionDef` 精细评估。

**F5. Distilling Script Knowledge from LLMs for Constrained Language Planning (CoScript)** `[arXiv:2305.05252]`（Yuan, Chen, Fu, Ge, Shah, Jankowski, Xiao, Yang, 2023）
- 核心贡献：定义**带约束的语言规划**（"为糖尿病人做蛋糕"要避免糖）；LLM 约束忠实度差；over-generate-then-filter 蒸馏 CoScript（55,000 脚本）`(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `JourneyDef.Stages` 有阶段/等待/异常，但**"带约束的步骤规划（faithfulness to constraints）"未显式**。
- 可借鉴：Journey 阶段规划加**约束忠实度**（每步校验是否违反 Policy/边界），对应 cognitive 的 `Policy`/`Guard`。

**F6. Harnessing Knowledge and Reasoning for Human-Like NLG: A Brief Review** `[arXiv:2212.03747]`（Chen, Xiao, 2022）
- 核心贡献：综述；提出智能 NLG 的**十个目标**，强调知识引导 + 推理驱动（知识约束解码、生成式知识获取、推理促进） `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `AnswerView`（答案输出契约）与 NLG 相关。
- 可借鉴：`AnswerView` 的生成加**知识约束解码**（约束来自 Policy/Evidence），让"答案可解释"。

**F7. E-KAR: A Benchmark for Rationalizing NL Analogical Reasoning** `[arXiv:2203.08480]`（Chen, Xu, Fu, Shi, Li, Zhang, Sun, Li, Xiao, Zhou, 2022）
- 核心贡献：类比推理基准（中文 1655 / 英文 1251，来自公务员考试）；**自由文本解释**方案（每题标注解释）；SOTA 模型仍远落后人类（人类 HARD 77.8%/EASY 83.3%）`(Abstract)(Conclusion)`。
- 与 cognitive 对照：认知/类比与本体产品关联弱。
- 可借鉴：低；仅"解释要结构化（5 类关系 R1-R5）"对 `AnswerView` 有微弱启发。

**F8. ANALOGY KB: Unlocking Analogical Reasoning of LMs with A Million-scale KB** `[arXiv:2305.05994]`（Yuan, Chen, Sun, Liang, Xiao, Yang, 2023）
- 核心贡献：从 KG 抽两类类比（同关系/相似关系），LLM+人工过滤；百万级类比 KB 提升小/大模型类比能力 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：类比弱相关。
- 可借鉴：低。

**F9. MAPS-KB: A Million-scale Probabilistic Simile Knowledge Base** `[arXiv:2212.05254]`（He, Wang, Liang, Xiao, 2022）
- 核心贡献：百万级概率比喻 KB（4.3M 三元组、0.4M 词、70GB 语料）；两个概率指标理解比喻现象 `(Abstract)`；下游 SOTA `(Conclusion)`。
- 与 cognitive 对照：比喻/修辞与本体产品几乎无关。
- 可借鉴：极低。

**F10. Past Meets Present: Creating Historical Analogy with LLMs** `[arXiv:2409.14820]`（Li, Yuan, Chen, Liang, Wei, Liang, Yang, Xiao, 2025）
- 核心贡献：历史类比获取（给事件找类似历史事件）；检索/生成法 + **自反思**缓解幻觉与刻板印象 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：历史类比与本体弱相关；但"自反思缓解幻觉"可迁移。
- 可借鉴：低（仅自反思/多维评估可借）。

**F11. Deep Short Text Classification with Knowledge Powered Attention (STCKA)** `[arXiv:1902.08050]`（Chen, Hu, Liu, Xiao, Jiang, 2019）
- 核心贡献：短文本歧义大；从**外部 KB 取概念**增强表示，两类注意力（Concept-Text / Concept-ConceptSet）给概念加权 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `EntityTypeDef`+`Term` 可用于短文本概念增强（如意图识别 `IntentHintsDef`）。
- 可借鉴：意图/短文本理解用**本体概念注意力加权**（把 `intent` 路由接上本体概念）。

**F12. KBQA: Learning QA over QA Corpora and Knowledge Bases** `[arXiv:1903.02419]`（Cui, Xiao, Wang, Song, Hwang, Wang, 2019）
- 核心贡献：用**模板**表示问题（2782 意图、2700 万模板），支持二元事实问 + 复合问（分解为 BFQ 序列）；扩展 RDF 谓词把 KB 覆盖提升 57 倍 `(Abstract)(Conclusion)`。
- 与 cognitive 对照：cognitive 的 `aip/ask` 是问答入口；模板化理解可作补充。
- 可借鉴：**模板化问句理解 + 谓词扩展**，补强 cognitive 的 ask（尤其确定性高频问）。

---

## 3. 对 Cognitive 最值得借鉴的 TOP（带落点 + 引用）

> 判据：① 直接补 cognitive 现有模块的缺口；② 方法论可落地到 cognitive 的元模型/ABox/AIP；③ 有原文锚点。

| 排名 | 借鉴点 | 论文锚点 | cognitive 落点 |
|---|---|---|---|
| **1** | **从文本/证据自动构建类型体系（生成+验证）** | CN-Probase `[1902.10326]`(Abstract)；MRC-CE `[2208.14139]`(Abstract) | `EvidenceNodeDef`→`EntityTypeDef(ObjectKind=domain/dict)` 的抽取；补"类型自动构建"流水线 |
| **2** | **用业务行为监督品类扩展** | Product Taxonomy `[2203.14921]`(Conclusion) | `JourneyInstance/DecisionRecord`（ABox 运行痕迹）反哺 TBox 品类层 |
| **3** | **新概念进入评估（GAN 判别）** | GANTEE `[2303.14480]`(Abstract) | 类型通胀闸 → 可学习"进入判别器"（长/短期奖励） |
| **4** | **关系需支持嵌套/带属性/多元** | Complex RE `[2012.04821]`(Abstract,Conclusion) | `RelationDef` 从二元扩展为嵌套/属性化（类比 Palantir link type 带边属性） |
| **5** | **LLM 生成"查询本体"的代码再执行** | KnowledGPT `[2308.11761]`(Abstract,Conclusion) | `aip/ask`→`graph/query`：program-of-thought 生成查询程序，比纯向量召回精确 |
| **6** | **从 KG 挖推理规则 + 试错校验** | Chain-of-Knowledge `[2407.00653]`(Abstract,Conclusion) | `LogicDef(LogicType=inference, Resolution=reasoning)` 的规则自动挖掘 |
| **7** | **知识边界（Known-Unknown）识别** | COKE `[2406.10881]`(Abstract,Conclusion) | `aip/ask` 回答前先判"本体是否有据"，把"不知道"做成一等输出 |
| **8** | **输出幻觉判别器** | RelD `[2407.04121]`(Abstract,Conclusion) | `LogicDef.eval_kind=validate` 的实现——输出端判别 |
| **9** | **事实编辑的涟漪影响评估** | GIE/SIR `[2403.07825]`(Abstract,Conclusion) | ABox 事实更新/`DecisionRecord` 回放的**影响面分析**（呼应 `DESIGN_IMPACT_ANALYSIS.md`） |
| **10** | **评测下沉到知识组件级** | CDS `[2501.07674]`(Abstract,Conclusion)；RECKON `[2504.00756]`(Abstract)；LITE `[2504.01369]`(Abstract) | `ModelVersionDef.EvaluationEvidence` 从整体级→知识组件级；本体结构质量闸 |

**额外可选（中优先）：**
- 属性值抽取 RL 滤噪 `[2010.09189]` → `Property`+`SourceMappingDef`（噪声原文判可信）。
- 多视角关系抽取 `[2012.09370]` → `RelationDef`（融合描述+类型）。
- 持续关系抽取防遗忘 `[2210.04513]` → TBox 关系增量维护。
- 长尾实体概念引导匹配 `[2406.10902]`/`[2206.12617]` → 向量索引长尾策略。
- 带约束的 Journey 规划 `[2305.05252]` → `JourneyDef.Stages` 约束忠实度（接 `Policy/Guard`）。
- aspect 多面像 `[2308.04992]` → `Projections`（同实体多面媒体）。

---

## 4. 对照表：cognitive 现状 vs 论文可补

| cognitive 能力（现有） | 论文可补强 | 锚点 |
|---|---|---|
| `EntityTypeDef` 三档 entity/domain/dict（闭集、人工治理） | 类型自动构建/扩展/进入评估/生成候选 | CN-Probase、Product Tax、GANTEE、GET、MRC-CE |
| `RelationDef` 二元关系 | 嵌套/多元/带属性关系 | Complex RE `[2012.04821]` |
| `EvidenceNodeDef` 证据节点 | 证据→概念抽取；证据融合可核验 | MRC-CE `[2208.14139]`；COG `[2406.10902]` |
| `LogicDef`（Intent/resolution/prohibitions） | 规则自动挖掘 + 因果去偏 + 负知识一致性 | Chain-of-Knowledge、KPCE、Negative commonsense |
| `ActionDef`/`JourneyDef`（规划/门禁） | 约束忠实规划 + 多约束规划评测 | CoScript、TravelPlanner |
| `aip/ask`+`recall`（混合召回） | 生成查询代码 + 知识边界识别 | KnowledGPT、COKE |
| `eval_kind` 结构闸（validate/deterministic） | 输出幻觉判别器 | RelD |
| `ModelVersionDef.EvaluationEvidence`（模型级） | 知识组件级评测 + reference-based | CDS、RECKON、LITE |
| `DESIGN_IMPACT_ANALYSIS`（影响分析设计） | 事实编辑涟漪评估 | GIE/SIR |
| 向量索引（派生层） | 长尾描述式嵌入 | LMKE |

---

## 5. 低优先 / 与本体产品关系弱

- 类比 KB 族：E-KAR `[2203.08480]`、ANALOGY KB `[2305.05994]`、MAPS-KB `[2212.05254]`、Historical analogy `[2409.14820]`——多为通用认知/修辞，与"企业本体+决策"主线关联弱；仅"自反思缓解幻觉""解释结构化"可迁移。
- NLG 综述 `[2212.03747]`——偏生成，仅 `AnswerView` 可借"知识约束解码"。
- Xiezhi `[2306.05783]`——评测基准，可作领域覆盖参考，非方法论。
- ConcEPT `[2401.05669]`——预训练方法，产品不训基座模型则落地弱。
- Scene-MMKG `[2311.03783]`——具身/机器人场景，仅"感知 vs 统觉"二分可借（若接 IoT）。

---

## 6. 结论

1. 这 37 篇本质是**「KG 构建流水线」+「知识增强 LLM」+「评测基准」**三条线，而不是"本体产品设计"。
2. 对 cognitive 真正有产品级价值的，是**把"类型/关系/实体"的构建自动化**（组 A/B/C/D）：cognitive 的 TBox 目前靠人工/工程化治理，缺"从证据文本自动生成并验证类型/关系/实体"的闭环——这正是肖仰华团队最厚的地方。
3. 第二价值在**「可信」**（组 E）：知识边界（COKE）、幻觉判别（RelD）、编辑涟漪（GIE/SIR）——正好接 cognitive 的"可信不可绕"与 `eval_kind`/影响分析。
4. 第三价值在**「评测精细化」**（F4/F3/A5）：把评测从模型整体下沉到知识组件级。

**一句话：cognitive 的强项是"本体元模型 + 治理 + Journey 运行时"；肖仰华论文的强项是"KG 的自动构建与质量评估"。最有价值的借鉴 = 用后者的『抽取/验证/评测』流水线，去自动化/加固前者的 TBox 建设。**
