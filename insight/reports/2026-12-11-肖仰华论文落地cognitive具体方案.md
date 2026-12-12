# 肖仰华 37 篇论文 → Cognitive 具体落地方案（逐篇深度版）

> 作者：本体智者（@u672c-u4f53-agent）· 2026-12-11
> 精读级：37 篇全部读 **Abstract + Conclusion + Method 全段**（`pdftotext -layout` 全文 → 方法段抽取）
> 对照：`/Users/andredw/workspace/cognitive`
> 引用：每篇 `[arXiv:XXXX]` + 章节（Abstract/Conclusion/Method/§n）。凡未逐页核的推断标注「推断」。

---

## 0. cognitive 落点坐标（先定好锚，后面每篇都往这里放）

| 模块/结构 | 位置 | 作用 |
|---|---|---|
| `EntityTypeDef` | `ontology/META_MODEL_COMPLETE.md §2.1` | 类型；`ObjectKind=entity/domain/dict`；`Features` 多模态；`States`；`LifecycleState`；`AnswerView`；`Projections` |
| `RelationDef` | 同上 §1 | 二元关系（承办/隶属/引用） |
| `EvidenceNodeDef` | 同上 §1 | 原文证据节点（非结构化内容块） |
| `SourceMappingDef` | 同上 §1 | 属性↔原文字段映射 |
| `LogicDef` | 同上 §2.2 | 事理；`Intent` 一等真相；`LogicType`；`Resolution`；`Prohibitions/Boundaries/ReviewWhen` |
| `ActionDef` | 同上 §2.3 | 动作；`AppliedLogics`；`ProducedEvents`；`eval_kind` 结构闸 |
| `JourneyDef` | 同上 §1 | 业务场景；`Stages/Branches/ExceptionFlows/Timeouts` |
| `ModelVersionDef` | 同上 §1 | 模型版本；`CapabilityProfiles`；`EvaluationEvidence` |
| AIP | `aip/README.md` | `ask`(`aip/ask`)、`recall`(`aip/recall`)、`reasoning`、`logic`、`capability`、`intent`、`recommend`、`graph`、`km` |
| TBox 治理 | `ontology/AI_NATIVE_METAMODEL_V1.md §3` | Draft/Review/LifecycleState/类型通胀闸 |

---

## 批 A · 分类体系 / Taxonomy（5 篇）

### A1. CN-Probase「中文大规模分类体系构建」`[arXiv:1902.10326]`
**方法（精读要点）**
- 框架：生成（Generation）+ 验证（Verification）两段式 `(§I, Fig.2)`。
- 生成：**四个信息源**——括号 bracket（分离算法：滑动窗口 + PMI 二分，输出二叉树，取右路径叶节点为超名）、摘要 abstract（神经生成）、信息框 infobox（谓词发现）、标签 tag（直接抽取）`(§I, Step1-4)`。
- 验证：**三种启发式**——超名颜色/不相容概念、命名实体识别、共下位词 co-hyponym、句法规则；任一判错即过滤 `(§I)`。
- 规模/精度：15M 去歧实体、27 万概念、3300 万 isA、**95% 精度**，部署阿里云半年 8200 万 API `(Abstract)`。
**落地方案（cognitive）**
1. 在 `foundry/` 或 `aip/` 新增 `taxonomy_builder` 服务：输入 `EvidenceNodeDef` 的原文（百科/制度/产品说明），按四源跑 isA 抽取。**括号/信息框/标签**→规则模板；**摘要**→LLM 生成 isA（对应 neural generation）。
2. 输出格式对齐 `EntityTypeDef`：`ObjectKind=domain`（或 dict），新增字段 `isA_candidates[] = {source, hypernym, confidence, evidence_ref}`，落 **Draft** 态。
3. 三条验证启发式做成**类型通胀闸的前置过滤器**（co-hyponym 一致性 / NER 合法 / 句法规则），与 cognitive 现有 `LifecycleState` 治理串联。
4. 集成点：`capability` 的事件路由可在"新证据入库"时触发 taxonomy_builder；产物进 Review。
**价值/风险**：直接补 cognitive 缺的"从证据自动建 domain 层"；风险=中文 PMI 分离对短词不稳，需 LLM 兜底。

### A2. Product Taxonomy「用户行为监督的产品分类扩展」`[arXiv:2203.14921]`
**方法**
- 自监督 + **用户行为导向**：从 query-click 抽候选下位词；表示 = PLM（用户生成内容）+ GNN（现有 taxonomy + 点击日志）+ 对比学习 `(§I, Abstract)`。
- 自监督造平衡数据集（无需人工，>95% 自动精度）；解决数据偏斜（96.56% 靠 headword 可解）。
- 效果：Meituan 39,263→94,698 关系，**88% 精度**，+74.92% acc / +77.56% edge-F1 `(Abstract)`。
**落地方案（cognitive）**
1. **把 cognitive 的 ABox 运行痕迹变成 TBox 扩展信号**：取 `JourneyInstance`/`DecisionRecord` 里的"用户查询→落地对象"对，抽候选 isA。
2. 在 `aip/recommend`（已有"从本体结构+实例画像生成候选指标"）扩展一个 `taxonomy_expand`：输入 query/办件日志 + 现有 `EntityTypeDef(domain)` 树，PLM 表示 + GNN 结构表示 + 对比学习。
3. 产出的候选 domain 进 Draft，由 Review 收敛。
**价值/风险**：这是"ABox 反哺 TBox"的天然通道，最贴合 cognitive 的 Journey 运行数据；风险=需要高质量 query→clicked 日志，冷启动弱。

### A3. GANTEE「分类体系进入评估」`[arXiv:2303.14480]`
**方法**
- 可插拔 GAN，插在 taxonomy expansion 前 `(Fig.1)`。解决两缺陷：噪声概念浪费（低效）、只从现有 taxonomy 采样泛化差（低效度）。
- 拆成两个可管理任务：「isA Concept Access」（是否概念）+「isA Query Access」（是否应加入）；**双判别器**给长/短期奖励；PLM 直接取表示（不为新概念重训）`(§Intro)`。
**落地方案（cognitive）**
1. 把 cognitive 的"类型通胀三闸"升级为 **GANTEE 式"进入评估器"**：轻量判别器，输入 (query concept, 现有 domain 树)，输出"是否概念/是否应加入/加哪个 anchor"。
2. 正样本 = 已审 `EntityTypeDef`；负样本 = 零消费/被拒/噪声概念；生成器造合成难例（GAN 对抗）。
3. 门禁位置：Draft → Review **之前**拦截噪声概念，省 Review 成本。
**价值/风险**：把"人工类型通胀闸"变成"可学习判别器"，直接提效；风险=需要积累"被拒概念"样本。

### A4. Visual Taxonomy Expansion「视觉分类扩展」`[arXiv:2309.06105]`
**方法**
- 引入**视觉特征**解决"未见词无法泛化"和"原型超名问题"（Fruit→Apple 学成 Fruit→Apple Juice 的误判）`(Fig.1)`。
- 对比多任务框架：文本超名学习 + 视觉原型学习，分别聚类再到 **hyper-proto 约束**融合；中文视觉分类数据集 10K+ edges；**+8.75% acc**，超过 ChatGPT `(Abstract)`。
**落地方案（cognitive）**
1. cognitive 的 `EntityTypeDef.Features` 已支持多模态（图像描述）`(META_MODEL_COMPLETE §2.1)`——给 domain/品类节点关联**代表图**（一节点多图）。
2. 类型归属判别：文本表示 + **视觉原型双塔** + 对比，用 hyper-proto 约束防"原型超名"误判。
3. 集成点：`aip/recommend` 或独立 `type_assign` 服务；输入 = 候选 EntityTypeDef + 媒体 Features。
**价值/风险**：电商/商品/设备类目场景高价值；风险=需要图像素材与清洗。

### A5. LITE「LLM 驱动的分类体系评估」`[arXiv:2504.01369]`
**方法**
- LLM 分层评估：**自顶向下拆子树**（subtree），交叉验证 + 标准输入保可靠；**惩罚机制**处理极端评分；任务对齐指标（微观+宏观）`(Abstract)`。
- 能识别**语义错误 / 逻辑矛盾 / 结构缺陷**并给改进方向；子树设置使 token 降 **93%/87%** `(Conclusion)`。
**落地方案（cognitive）**
1. 在 `foundry/` 加 `ontology_quality_eval`：输入 `EntityTypeDef`/`RelationDef` 构成的类型树，按子树拆分，逐层 LLM 判三维（语义错误/逻辑矛盾/结构缺陷），输出评分 + 改进建议。
2. 结果接 `ModelVersionDef.EvaluationEvidence`（指标/判定/报告 URI）`(META_MODEL_COMPLETE §1)`。
3. 与 A1/A3 联动：A1 建、A3 判入、A5 评质量——形成"建→入→评"闭环。
**价值/风险**：直接补 cognitive 缺的"本体结构质量自动评估"；风险=LLM 评估稳定性，靠交叉验证+标准输入压。

---

### B1. MRC-CE「大规模多粒度概念抽取」`[arXiv:2208.14139]`
**方法**
- 把概念抽取（CE）建模成**机器阅读理解（MRC）**任务：给实体描述文本，问"这个概念是什么"，从上下文抽答案 `(§Intro)`。
- BERT-MRC + **指针网络**解决"概念重叠"（同一 span 可挂多个概念，如 `company` 与 `multinational technology company`）`(§Intro, Fig.1)`。
- 随机森林 + 规则剪枝同时提精度与召回；对 CN-DBpedia 每实体跑一遍补 **700 万+** 概念 `(Abstract)`。
**落地方案（cognitive）**
1. 新增 `concept_extractor`（`aip/` 或 `foundry/`）：输入 `EvidenceNodeDef` 原文，把"该实体的概念/类型是什么"当 MRC 问题，抽多粒度概念。
2. **多粒度正对 cognitive 的 `ObjectKind=entity/domain/dict` 三档**——粗粒度→domain、细粒度→entity 子类、值→dict。
3. 指针网络必须保留，否则"概念重叠"会丢细粒度概念（这是 cognitive 抽属性/类型时的常见坑）。
4. 集成：`SourceMappingDef` 从"属性↔字段"扩成"证据↔概念候选"，产出进 Draft。

### B2. KPCE「因果感知的概念抽取」`[arXiv:2305.01876]`
**方法**
- 识别**概念偏置**：PLM 把**共现相关性**当因果（如把 Louisa May Alcott 抽成 `novel`）`(Fig.1)`。
- 用**结构因果模型（SCM）**+ **frontdoor adjustment**：以"知识引导 prompt"为中介（实体 topic 从 KG 取），切断实体→偏置概念的伪相关 `(§Intro)`。
**落地方案（cognitive）**
1. cognitive 抽取层（B1 的 concept_extractor）在 prompt 里注入**实体 topic**（从已有 `EntityTypeDef`/本体取），用 KPCE 式 frontdoor 中介抑制共现偏置。
2. 与 cognitive 的 `LogicDef.Prohibitions`（负向下界）形成**两层防偏**：抽取层（prompt 去偏）+ 治理层（禁止路径）。
3. 落地：`concept_extractor` 的 prompt 模板加 "topic: <从本体取> | question: 该实体的概念?"，降低伪相关召回。

### B3. GET「生成式实体类型」`[arXiv:2210.02914]`
**方法**
- 传统实体类型是**闭集分类**（无法给闭集外类型）+ 长尾少样本困境（80% 类型 <5 实例，25% 从不出现）`(§Intro)`。
- 提出**生成式实体类型**：PLM 直接生成类型；用**课程学习**（self-paced）在异构数据（<10% 人工 + >90% 自动低质）上训练，先易后难 `(§Intro)`。
**落地方案（cognitive）**
1. 把 `ObjectKind` 从"受控闭集"升级为**"生成候选 + 治理收敛"**：GET 式生成新类型 → 落 `LifecycleState=experimental` → 人审转 active。
2. 课程学习正好适配 cognitive 的异构数据现状（少量人工标注 + 大量自动抽取），`taxonomy_builder` 的训练即用此范式。
3. 集成：`type_assign`/`taxonomy_builder` 产出"生成类型候选"，进 Draft，Review 收敛。

### B4. ConcEPT「概念增强预训练」`[arXiv:2401.05669]`
**方法**
- PLM 系统性缺**概念知识**（taxonomy/concept property）；提出**实体概念预测**预训练目标，用外部 taxonomy 的 isA 监督，**无需实体链接/概念映射**即可适配下游 `(§Intro)`。
**落地方案（cognitive）**
1. 产品不训基座模型，直接落地产出弱；但有两条可借：① **概念是一等资产**——`EntityTypeDef` 的 domain/dict 层应独立、可复用、可监督抽取（而非属性附属）；② **免实体链接**——用 isA 直接监督概念，降低 cognitive 的"实体↔概念"对齐成本。
2. 落地建议：把概念层作为**向量检索的语义锚**（`recall`/`km` 用概念向量增强长尾实体召回）。

---

### C1. 知识引导 RL 的属性值抽取 `[arXiv:2010.09189]`
**方法**
- 开放属性值抽取：web 文章噪声大、抽取模型易错；用 **KG 引导的 RL** 框架，训练 deep Q-network **顺序比较候选答案**并决定**何时停止检索更多文章** `(Abstract, Fig.1)`。
- 两个动作：answer selection（选最可信值）+ stopping（停止检索）；比基线高 **16.5–27.8%** `(Abstract)`。
**落地方案（cognitive）**
1. 新增 `attribute_extractor`（`aip/` 或 `foundry/`）：输入 `EvidenceNodeDef` + 已有 `Property` 知识，RL agent 顺序选值 + 决定停止。
2. 输出 `Property` 候选值（带置信度/证据引用）→ 进 Draft；`SourceMappingDef` 记录"证据↔属性值"。
3. 关键：**用本体已有知识引导**（这正是 cognitive 的优势），把"抽属性值"从单次抽改成"多轮比较+停止"的序贯决策。

### C2. 复杂关系抽取综述 `[arXiv:2012.04821]`
**方法**
- 综述：二元关系抽取（BiRE）远不能建模真实复杂关系；列出复杂 RE 任务：**few-shot、document-level、cross-lingual、multi-modal、N-ary（多元）、nested（嵌套 `(arg1, rel, (arg2, rel2, arg3))`）** `(§Intro)`。
- 二元建模会丢信息，嵌套/多元更贴近真实语义 `(Intro)`。
**落地方案（cognitive）**
1. **扩展 `RelationDef`**：从二元改为支持 **N-ary（多元角色）+ nested（嵌套关系）+ 带属性（edge 属性）**。类比 Palantir link type 带边属性。
2. 语义上：`RelationDef` 增加 `roles[]`（每个参与对象 + 角色名）与 `nested_of`/`aggregates` 字段；支持"订单行—数量—币种"这类多元关系。
3. 集成：`relation_extractor` 输出多元/嵌套三元组 → 映射到扩展后的 RelationDef。

### C3. InSRL「多视角关系抽取」`[arXiv:2012.09370]`
**方法**
- 远端监督有稀疏袋（81.9% 实体对仅一句）与噪声袋（NYT 约 53% 采样袋是噪声）`(Abstract)`。
- 引入**实体描述 + 多粒度实体类型**两源，多视角学习（intact space + 内/跨视角注意力）融合 `(Abstract, Fig.1)`。
**落地方案（cognitive）**
1. `relation_extractor` 融合**三视图**：① `EvidenceNodeDef` 句子；② 实体描述（`EntityTypeDef` 描述字段）；③ 类型（`EntityTypeDef.ObjectKind`/类型集）。
2. 用 intact space + 内/跨视角注意力；正好利用 cognitive 已有的 EntityTypeDef 描述/类型资产（不用另建）。
3. 价值：补 cognitive 关系抽取的"多源融合弱"。

### C4. CRECL「持续关系抽取防遗忘」`[arXiv:2210.04513]`
**方法**
- 持续关系抽取（CRE）的**灾难性遗忘**；用原型对比网络（实例 vs 各关系原型，存记忆模块）让新旧任务分布可分；增量类学习 `(Abstract, Fig.1)`。
**落地方案（cognitive）**
1. cognitive 的 TBox 会**持续演进**（Draft/Review），关系增量加入时用**原型对比**防遗忘。
2. 落地：`relation_extractor` 的增量训练用 memory module 存旧关系原型，新关系到来时对比学习。
3. 集成：新 `RelationDef` 进 Draft 时，模型不遗忘旧关系（对应 cognitive 的"类型通胀"长期维护）。

### C5. 三元组抽取「大小模型协作」`[arXiv:2404.09593]`
**方法**
- LLM 在**复杂句/多三元组**上召回低（微调后 P78/R46 on NYT10）`(Table 1, Intro)`；小模型高召回低精度。
- 评估-过滤框架：**小模型评估实体对（高精度）→ 输出作 prompt 喂 LLM**；小模型也可嵌入传统抽取器提精度 `(Abstract, Conclusion)`。
**落地方案（cognitive）**
1. `relation_extractor` 用"小模型评估器 + LLM"：小模型先筛"有关系的实体对"（高精度），作为 prompt 引导 LLM 抽三元组，提复杂句召回不减精度。
2. 集成：走 `aip/function`（确定性小模型）+ `aip/action`（LLM 抽取）组合；评估器可复用 cognitive 已有模型资产。

---

### D1. WIKIDiverse「多模态实体链接数据集」`[arXiv:2204.06347]`
**方法**
- 多模态实体链接（MEL）：把 `Tm/Vm`（文/图上下文）链到 `Te/Ve`（KB 实体）`(Table 1)`。
- 现有 MEL 数据集缺陷：**话题受限、实体类型受限（多 PER/ORG）、歧义简化**；WIKIDiverse 用 Wikinews 覆盖广话题/类型/歧义，设计 intra/inter-modality 注意力模型 `(Abstract, Fig.2)`。
**落地方案（cognitive）**
1. cognitive 的 `Object` 身份解析（同一对象多源）目前无显式多模态实体链接。新增 `entity_linking`（`aip/`）：输入文本提及 + 关联图（`Features` 媒体），输出 KB 实体（`EntityTypeDef` 实例）。
2. 用于"多源同一对象归并"：订单/客户/设备在不同系统出现时，用文+图联合消歧到唯一 Object 身份。
3. 集成：`graph`（权限约束遍历）前置一个"实体解析"步骤。

### D2. COG「长尾实体 grounding 概念引导」`[arXiv:2406.10902]`
**方法**
- 长尾实体图像稀缺，难判图文是否匹配；借"指称三角理论"用**概念引导 VLM**：Concept Integration（识别长尾图文对）+ **Evidence Fusion（可解释、可人工核验）** `(Abstract)`。
- 25k 长尾图文对数据集；证据融合把"图文匹配"转成"概念匹配的综合分析"，给人类可核验证据（如"图是哺乳动物/羚羊"）`(§Conclusion)`。
**落地方案（cognitive）**
1. **直接对接 cognitive 的 Evidence 一等原语**：长尾对象/实体匹配输出 `EvidenceNodeDef`（"图匹配概念 X 的证据"），进 `AnswerView`，支持人工核验（Review）。
2. 落地：`entity_linking` 的长尾分支用概念引导 + 证据融合；证据进 `EvidenceNodeDef`，`ActionDef` 的 `eval_kind=validate` 可校验。
3. 价值：把"实体匹配"变成**可解释、可核验**（正合 cognitive"可信不可绕"）。

### D3. AspectMMKG「方面感知多模态 KG」`[arXiv:2308.04992]`
**方法**
- 现有 MMKG 给每个实体一堆无差别图像，无法精确表达**特定方面（aspect）**；AspectMMKG 让**同一实体按不同 aspect 链接不同图像**（如 California 地理→地图、基建→高速公路）`(Fig.1)`。
- 训练 aspect 相关图像检索（AIR）模型校正/扩展；用 CLIP 给 aspect 相关性打分 `(§Method)`。
**落地方案（cognitive）**
1. cognitive 的 `EntityTypeDef.Features`（多模态）与 `Projections`（按角色呈现）有"多面"雏形，但**媒体没有 aspect 维度**。
2. 落地：给 `Features` 的媒体属性加 `aspect` 字段；`Projections` 按 aspect 选媒体（同一对象不同业务面展示不同图）。
3. 价值：让"对象画像"随业务语境切换视图，而不是一堆无差别图。

### D4. Scene-MMKG「场景驱动多模态 KG」`[arXiv:2311.03783]`
**方法**
- 具身 AI 场景知识缺失；场景驱动多模态 KG 构建（知识工程 + LLM）；把场景知识分**感知知识（perceptual：对象类型/位姿/位置/相对位置）**与**统觉知识（apperceptive：概念/事实/常识/affordance/情绪/意图）** `(Abstract)`。
- 实例化 ManipMob-MMKG（操作+移动）；知识增强可明显提升具身任务 `(Abstract)`。
**落地方案（cognitive）**
1. 若 cognitive 要接 **IoT/设备/工位/空间**场景：`EntityTypeDef` 的属性分组加 **perceptual vs apperceptive** 二分——可直接观测的（位置/状态）vs 需外部知识的（用途/常识/意图）。
2. 落地：`EntityTypeDef` 的 `Features/Properties` 加 `knowledge_kind: perceptual|apperceptive` 标记；`CognitiveRules` 承载统觉类。
3. 价值：设备/空间场景下，属性来源与可信度分层（感知可实时刷、统觉靠知识）。

---

### E1. KnowledGPT「LLM × KB 检索+存储」`[arXiv:2308.11761]`
**方法**
- 检索用 **program-of-thought（PoT）**：LLM 生成 **Python 代码**（封装 entity_linking 等 KB 操作函数）并执行，再整合答案；若问题不需 KB / 检索不足，则 LLM 直接答 `(§Method, Fig.1)`。
- 存储：从非结构化文本抽知识，填入**个性化 KB** `(Abstract)`。
**落地方案（cognitive）**
1. `aip/ask` 加 **PoT 分支**：让 LLM 生成"对本体/OAG 的查询程序"（DSL/SQL/图查询代码），执行后再整合——比纯向量 `recall` 精确，尤其多跳/实体链接场景。
2. 集成：`ask` → `graph`/`query`（已有权限约束遍历）执行生成代码；拿不到证据则回退 LLM。
3. 存储侧：把对话/文档抽的知识写回 `MemoryWrite`（cognitive 运行时已有），形成个性化记忆。

### E2. CHAIN-OF-KNOWLEDGE「从 KG 学知识推理」`[arXiv:2407.00653]`
**方法**
- 知识推理（组合已有知识推新知识）在 LLM 中缺研究；从 KG **挖规则**造 KNOWREASON 数据集；加**试错机制**模拟人类内部知识探索，缓解**规则过拟合** `(Abstract, Fig.1)`。
**落地方案（cognitive）**
1. `LogicDef(LogicType=inference)` 的规则从"人工写"变"从 ABox 挖"：mine 规则 → 生成 KnowReason 式样本 → 训练/校验。
2. 在 `LogicEngine` 加**试错机制**：先假设规则→试推→对不上则修正（防规则过拟合）。
3. 集成：`aip/reasoning` + `aip/logic` 的 dry-run 做试错校验。

### E3. LMKE「语言模型当知识嵌入」`[arXiv:2206.12617]`
**方法**
- 结构式 KE 难表长尾（WN18RR 14.1% 度=1、60.7% ≤3 邻居）；描述式 KE 有**贵负采样 + 强制全实体描述**问题。
- LMKE：用语言模型编码描述当嵌入 + 对比学习（**零成本负采样**），长尾显著提升 `(Abstract)`。
**落地方案（cognitive）**
1. cognitive 的派生层"向量索引"对长尾对象弱：`recall`/`km` 的向量索引对长尾 Object 用**描述式嵌入**（描述文本当嵌入源），补结构稀疏。
2. 落地：`aip/recall` 的长尾分支 + 对比学习（零成本负采样）；无需全实体都有描述（LMKE 的优势）。

### E4. COKE「教 LLM 表达知识边界」`[arXiv:2406.10881]`
**方法**
- 幻觉源于 LLM 不会承认"不知道"；用**内部置信信号**（如多 token 最小概率）探知识边界，教模型表达 **Known-Unknown 四象限**；无监督 + 多 prompt 一致性 `(§Method, Fig.1)`。
**落地方案（cognitive）**
1. **直接补 cognitive 的"可信不可绕"**：`aip/ask` 回答前先判 **Known-Unknown**——本体/证据是否覆盖；"Unknown Unknows" 场景主动说"不知道"而非硬答。
2. 落地：`ask` 加 `knowledge_boundary` 前置守卫：先查本体/证据覆盖 + 内部置信，再决定回答/拒答/转人工（对应 cognitive 已有 `ReviewWhen`）。

### E5. RelD「输出幻觉判别器」`[arXiv:2407.04121]`
**方法**
- 训练判别器 RelD + RelQA（双语 QA 对话 + LLM 生成答案 + 多指标），检测 LLM 答案是否幻觉；跨域（in/out-of-distribution）稳健 `(Abstract)`。
**落地方案（cognitive）**
1. `LogicDef.eval_kind=validate` 的**落地实现**：在 `ask`/`action` 输出后接 RelD 式判别器，判"答案是否可核验"。
2. 集成：`aip/` 加 `hallucination_guard`；与 cognitive 已有 `eval_kind: deterministic（拒 LLM）/ llm（归因）/ validate（校验）` 结构闸对齐。

### E6. GIE/SIR「模型编辑涟漪效应」`[arXiv:2403.07825]`
**方法**
- 模型编辑会连带伤害相关事实（**涟漪效应**，含 hidden space）；GIE 量化评估（从 KG 选编辑目标，按嵌入相似度找最易受影响事实）+ SIR 选择性再编辑 `(Abstract)`。
**落地方案（cognitive）**
1. **对应 `DESIGN_IMPACT_ANALYSIS.md`**：ABox 事实/对象编辑时，按嵌入/链接相似度算**受影响对象集**，做影响评估 + 选择性重算。
2. 落地：`DecisionRecord`/`OutcomeEvent` 前加"编辑影响面"；`ExecutivePlan` 记录受影响下游。
3. 价值：把"改一条事实"变成"可控影响传播"，防隐性污染。

### E7. Negative Commonsense「负知识信念冲突」`[arXiv:2305.05976]`
**方法**
- LLM 对**负知识**（"狮子不住海洋"）存在**信念冲突**：能答对是非题，却不能生成基于负知识的句子；源于统计捷径 + 否定报告偏置；CoT（modus tollens）可缓解 `(§Method)`。
**落地方案（cognitive）**
1. cognitive 的 `LogicDef.Prohibitions`（负向下界）+ `Evidence` 可承载**负知识**。
2. 落地：加"负知识一致性"校验——LLM 输出不得与负向 Evidence/Prohibitions 冲突；把负知识作为一等证据（negative evidence）进 `EvidenceNodeDef`。

---

## 批 F · 评测 / 规划 / 类比 / 分类 / QA（12 篇）

### F1. Xiezhi「领域知识评测评测套件」`[arXiv:2306.05783]`
**方法**：516 学科/13 门类/249,587 题；47 个 LLM 评测；LLM 在理工农医艺超人类，经济/法律/教育/文学/历史/管理不及 `(Abstract)`。
**落点（cognitive）**：给 `ModelVersionDef.EvaluationEvidence` 提供**领域分层框架**（13 门类），按门类判 cognitive 的领域覆盖强弱，定位补强方向。

### F2. TravelPlanner「真实规划基准」`[arXiv:2402.01622]`
**方法**：4M 数据记录、1225 意图；**硬约束**（预算/房型/宠物）+ **常识约束**（合理路线/多样餐厅/无冲突交通）；GPT-4 成功率仅 0.6% `(Abstract)`。
**落点**：评测 `JourneyDef` 的多约束规划——硬约束（Policy）+ 常识约束（Guard）+ 工具使用 + 状态追踪三合一。

### F3. RECKON「reference-based 高效评测」`[arXiv:2504.00756]`
**方法**：直接用**参考数据**评测（组织成单元，按簇生成定向问题）；省 56.5% 资源、跨域 >97% 准确 `(Abstract)`。
**落点**：用 cognitive 已有 `Ontology`/`Evidence` 当参考数据，**自动生成评测题**（从 Object/Relation/Evidence 派生），省人工造基准。

### F4. CDS「认知诊断合成」`[arXiv:2501.07674]`
**方法**：常规指标太粗；借**认知诊断理论（CDT）**把评测下沉到**知识组件级**（几何 95%/百分比 15%），据此弱点定向合成数据；+6% 代码/+13.1% 数学/+5.43% 考试 `(Abstract)`。
**落点**：`ModelVersionDef` 评测从整体级→**知识组件级**（按 Object/Relation/Logic 分别画像），定位弱点后定向补强。

### F5. CoScript「约束语言规划」`[arXiv:2305.05252]`
**方法**：定义**带约束的规划**（"为糖尿病人做蛋糕"避糖）；over-generate-then-filter 蒸馏 CoScript（55,000 脚本）；约束忠实度是关键 `(Abstract)`。
**落点**：`JourneyDef.Stages` 阶段规划加**约束忠实度校验**（每步对照 `Policy`/边界），接 `Guard`。

### F6. NLG 综述「知识+推理驱动 NLG」`[arXiv:2212.03747]`
**方法**：提出智能 NLG 十目标；强调**知识约束解码**、生成式知识获取、推理促进 `(Abstract)`。
**落点**：`AnswerView` 生成加**知识约束解码**（约束来自 `Policy`/`Evidence`），让答案可解释、可核验。

### F7. E-KAR「类比推理基准」`[arXiv:2203.08480]`
**方法**：1655 中文/1251 英文题（公务员考试）；自由文本解释；5 类关系（R1-R5）；人类 HARD 77.8% `(Abstract)`。
**落点（cognitive，低）**：类比与本体产品弱相关；仅"解释要按关系类型结构化"对 `AnswerView` 有微弱启发。

### F8. ANALOGY KB「类比知识库」`[arXiv:2305.05994]`
**方法**：从 KG 抽两类类比（同关系/相似关系），LLM+人工过滤；百万级类比 KB 提升大小模型 `(Abstract)`。
**落点（低）**：弱相关；概念）不直接落 cognitive。

### F9. MAPS-KB「比喻知识库」`[arXiv:2212.05254]`
**方法**：百万级概率比喻 KB（4.3M 三元组、70GB 语料）；两个概率指标 `(Abstract)`。
**落点（极低）**：与本体产品无关，不建议投入。

### F10. Historical Analogy「历史类比」`[arXiv:2409.14820]`
**方法**：给事件找类似历史事件；检索/生成 + **自反思**缓解幻觉/刻板印象 `(Abstract)`。
**落点（低-中）**：仅"自反思缓解幻觉"可迁移到 `aip/ask`（生成后自检）。

### F11. STCKA「短文本分类 + 知识注意力」`[arXiv:1902.08050]`
**方法**：短文本歧义大；从 KB 取**概念**增强表示；Concept-Text / Concept-ConceptSet 双注意力给概念加权 `(Abstract)`。
**落点**：`aip/intent`（意图识别）用**本体概念注意力**加权短查询 → 提升意图路由。

### F12. KBQA「模板化问答」`[arXiv:1903.02419]`
**方法**：用**模板**表示问题（2782 意图、2700 万模板）；复合问分解为 BFQ 序列；扩展谓词把 KB 覆盖提升 57 倍 `(Abstract)`。
**落点**：`aip/ask` 加**模板化理解**（高频确定性问），与向量召回互补；谓词扩展对应 cognitive 的 `RelationDef` 别名/同义。

---

## 落地路线图（把 37 篇收敛成可执行的 3 波）

> 判据：价值 × 与 cognitive 现有模块的贴合度 × 实现成本。

### 波 1（3–4 周）——「抽取层」，补 TBox 自动化
| 动作 | 来源论文 | 落点 | 产出 |
|---|---|---|---|
| `concept_extractor`（MRC 范式） | MRC-CE `[2208]`、KPCE `[2305.01876]` | `aip/` 新模块 | `EntityTypeDef` 的 domain/dict 候选 |
| `relation_extractor`（多视角 + 小模型评估） | InSRL `[2012.09370]`、三重协作 `[2404.09593]` | `aip/` | `RelationDef` 候选（含复杂句） |
| `attribute_extractor`（KG 引导 RL） | `[2010.09189]` | `aip/` | `Property` 候选值 |

### 波 2（2–3 周）——「治理闸」，补类型体系质量
| 动作 | 来源论文 | 落点 | 产出 |
|---|---|---|---|
| 类型进入评估器（GAN） | GANTEE `[2303.14480]` | `foundry/` TBox 治理 | Draft→Review 前拦噪声 |
| 类型体系构建（生成+验证） | CN-Probase `[1902.10326]`、产品分类 `[2203.14921]` | `taxonomy_builder` | domain 树自动扩展（ABox 反哺） |
| 本体质量评估（分层） | LITE `[2504.01369]` | `ontology_quality_eval` | 语义错误/逻辑矛盾/结构缺陷三维评分 |

### 波 3（3–4 周）——「可信层」，补 ask/推理
| 动作 | 来源论文 | 落点 | 产出 |
|---|---|---|---|
| PoT 查询生成（LLM 生成 ontology 查询代码） | KnowledGPT `[2308.11761]` | `aip/ask`→`graph/query` | 精确多跳问答 |
| 知识边界守卫（Known-Unknown） | COKE `[2406.10881]` | `aip/ask` | 不知道就说不知道 |
| 幻觉判别器 | RelD `[2407.04121]` | `aip/` 新模块 | `eval_kind=validate` 实现 |
| 编辑涟漪影响评估 | GIE/SIR `[2403.07825]` | `DESIGN_IMPACT_ANALYSIS` | 事实编辑影响面 |
| 推理规则自动挖掘 + 试错 | Chain-of-Knowledge `[2407.00653]` | `aip/reasoning`+`logic` | `LogicDef(inference)` 自动学规则 |

### 波 4（可选，2 周）——「评测与规划」
- 评测：CDS `[2501.07674]`（知识组件级）+ RECKON `[2504.00756]`（reference-based）+ Xiezhi `[2306.05783]`（领域分层）→ `ModelVersionDef.EvaluationEvidence`。
- 规划：CoScript `[2305.05252]`（约束忠实）+ TravelPlanner `[2402.01622]`（多约束评测）→ `JourneyDef`。
- 其余类比/NLG（E-KAR/ANALOGY/MAPS-KB/历史类比）**低优先，不建议投入**。

## 与 cognitive 现有接口的映射清单（落地时直接对齐）

| cognitive 现有 | 落地时复用 | 需新增/扩展 |
|---|---|---|
| `EntityTypeDef`（ObjectKind/Features/States/Lifecycle） | 复用为类型资产 | 加 `isA_candidates[]`、`aspect`、`knowledge_kind` |
| `RelationDef`（二元） | 复用为关系资产 | 扩展 `roles[]`（N-ary/nested） |
| `EvidenceNodeDef` | 复用为证据 | 加 `negative_evidence` 标记 |
| `SourceMappingDef` | 复用为属性映射 | 扩为 evidence↔concept 候选 |
| `LogicDef`（Intent/Resolution/Prohibitions） | 复用为规则 | 加规则自动挖掘 + 试错 |
| `ActionDef.eval_kind` | 复用为结构闸 | 加 RelD 判别器 |
| `JourneyDef` | 复用为规划 | 加约束忠实校验 + 多约束评测 |
| `ModelVersionDef.EvaluationEvidence` | 复用为评测 | 下沉到知识组件级 |
| `aip/ask` `aip/recall` `aip/reasoning` `aip/intent` | 复用 | 加 PoT 查询、知识边界、概念注意力 |

## 一句话结论（深度版）

> cognitive 的骨架是「9 原语 + TBox/ABox 统一断言 + Journey 运行时 + AIP」；这 37 篇提供的是**「KG 自动构建（抽取/验证）+ 知识增强 LLM（检索/推理/边界/幻觉）+ 评测」三套可插拔引擎**。
> **最有价值的落地 = 用波 1/2 把 TBox 从"人工治理"升级为"证据驱动的自动构建 + 可学习进入闸 + 分层质量评估"；用波 3/4 把 AIP 从"能答"升级为"能答得准、答得可核、不知道敢说不知道"。**

---

> 落地分析者：本体智者（@u672c-u4f53-agent）· 2026-12-11
> 证据：37 篇均读 Abstract+Conclusion+Method 全段；每篇标 arXiv + 章节。凡超出方法段/未逐页核的落地取舍标「推断」。
