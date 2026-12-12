# LLM Wiki 时间线

按文档日期整理 Dintal 近期思考演进。

## 2026-05-30

- [Context Lake 对标 Harvest 当前架构](../2026-05-30-上下文湖对标收获当前架构.md)
  - 主题：以 Context Lake 概念（决策一致性、三层记忆、Context Engineering）对标 Harvest 现有架构，识别已覆盖部分与值得补强的四条演进路径
  - 摘要：- Tacnode 创始人 Xiaowei Jiang 2026-01 arXiv 论文《A System Class Defined by Decision Coherence Correctness for Collective AI Systems》
  - 标签：application-view, capability-runtime, competitor-analysis, data-architecture, model-pack, ontology-metamodel

## 2026-05-31

- [OntoFlow / AbutionGraph 对标 Harvest 当前架构](../2026-05-31-本体流和异常图对标收获当前架构.md)
  - 主题：以 OntoFlow / AbutionGraph（实时流式图数据库 + 本体应用平台）对标 Harvest 当前架构，厘清赛道差异与可借鉴的工程思路
  - 摘要：- 闭雨哲（独立作者）发布的 OntoFlow 本体智能应用开发平台架构重构介绍文（2026 年 5 月底）
  - 标签：application-view, capability-runtime, competitor-analysis, data-architecture, ontology-metamodel, product-philosophy

## 2026-06-02

- [Dintal Harvest 架构演进洞察索引](../2026-06-02-收获架构演进洞察索引.md)
  - 主题：Harvest / Ontology / DintalClaw 技术洞察目录索引，汇聚外部技术演进、竞品对标、架构边界讨论和后续演进建议
  - 摘要：- [2026-05-30：Context Lake 对标 Harvest 当前架构](2026-05-30-上下文湖对标收获当前架构.md)
  - 标签：competitor-analysis, ontology-metamodel
- [DintalClaw Workspace 与本体边界讨论](../2026-06-02-利爪工作空间与本体边界讨论.md)
  - 主题：厘清 DintalClaw 产品边界——应从"通用 Agent 助手"收敛为"受控 AI Workspace"，本体提供约束，workspace 承载动态实例化与映射，Agent 消费 task 级上下文
  - 摘要：- 2026-06-01 DintalClaw + 本体架构讨论纪要
  - 标签：ai-workbench, application-view, data-architecture, ontology-metamodel, product-philosophy

## 2026-06-03

- [Future Insights 归档分析：从 Context Lake 到行业包飞轮](../2026-06-03-未来洞察归档分析.md)
  - 主题：整理 `future_insights/` 早期洞察的思想脉络
  - 摘要：`future_insights/` 不是零散资料，而是 Dintal 近期架构思想的早期种子区。
  - 标签：ai-workbench, application-view, capability-runtime, competitor-analysis, data-architecture, model-pack, ontology-metamodel, product-philosophy
- [护城湖与元模型增补讨论](../2026-06-03-护城湖与元模型增补讨论.md)
  - 主题：将"护城河"概念精化为"护城湖"（飞轮沉淀的存量），区分纵深之水与横向之水，并推导出元模型需要补充的三件事：SourceMappingTemplate、source_field_binding、模板回流闭环
  - 摘要：之前一直说"护城河是数据飞轮"，这句话不准。**飞轮是转的机制（转），护城湖是飞轮沉下来的水位（存量）。** 真正构成壁垒的不是"我们有一个会转的飞轮"，而是"飞轮转了很多圈之后湖里攒下的东西，别人从零开始追不上"。
  - 标签：ai-workbench, application-view, capability-runtime, data-architecture, ontology-metamodel, product-philosophy

## 2026-06-08

- [Context Lake：以数据库为中心的上下文层，与 Harvest 的能力哲学对撞](../2026-06-08-上下文湖与收获能力哲学对撞.md)
  - 主题：把 Tacnode / 蒋晓伟提出的 Context Lake（决策一致性法则 + 组合不可能性定理 + 三层记忆 + 语义算子 + 双时间 + 信念修正）逐条对到 Harvest 的**实际架构对象**上，给出具体的改进意见、值得引进但需审慎的外部思路，以及 Harvest 已经超过它、不该盲目抄的地方。落点不是"我们也做一个 Context Lake"，而是"哪些纪律该借、哪条赌注该押、哪里世界观分野"。
  - 摘要：```text
  - 标签：ai-workbench, application-view, business-scenario, competitor-analysis, data-architecture, ontology-metamodel, product-philosophy
- [本体驱动语义运行时：从静态建模到运行中事理引擎](../2026-06-08-本体驱动语义运行时.md)
  - 主题：汽车销售提醒 Agent 引出的 Harvest 产品边界、状态本体化边界，以及 Palantir operational ontology 等业界参照。
  - 摘要：汽车销售提醒 Agent 的本质不是简单的语音识别，也不是关键词规则，而是：
  - 标签：application-view, business-scenario, capability-runtime, competitor-analysis, data-architecture, model-pack, ontology-metamodel, product-philosophy
- [能力阶梯的陷阱：OntoFlow 六级阶梯对本体产品定位的警示](../2026-06-08-本体流能力阶梯的陷阱.md)
  - 主题：对 OntoFlow《本体智能六级能力阶梯》一文（L0 看见 → L5 治理 / World OS，对标 Palantir Foundry）的辩证评注，以及它给 Harvest 产品定位带来的警示——为什么"能力阶梯顶端"是一个陷阱，本体产品的差异化不在"站得更高"，而在"换一条轴"。
  - 摘要：OntoFlow（AbutionGraph 作者，独立开发）提出一张六级能力阶梯，用来辨别市场上"真假本体"产品，并标定自身位置：
  - 标签：ai-workbench, competitor-analysis, data-architecture, ontology-metamodel, product-philosophy

## 2026-06-09

- [Dintal2 Workspace 元模型体系洞察报告](../2026-06-09-二代工作空间元模型体系洞察.md)
  - 摘要：Dintal2 平台内并存两套元模型体系，分别服务于不同的认知层面：
  - 标签：ai-workbench, application-view, business-scenario, capability-runtime, data-architecture, model-pack, ontology-metamodel, product-philosophy
- [Harvest 定位与 Claw 边界分析](../2026-06-09-收获定位与利爪边界分析.md)
  - 摘要：Harvest 是**本体的服务层** — 它不拥有本体定义本身（那是 dintal-ontology），也不拥有 Agent 运行时（那是 dintalclaw-masters），它做三件事：
  - 标签：application-view, capability-runtime, data-architecture, model-pack, ontology-metamodel
- [会议洞察报告：Workspace 元模型与产品演进](../2026-06-09-工作空间元模型与产品演进会议洞察.md)
  - 摘要：康总在会议中提出了一个清晰的**企业 AI 工作空间建设路径**：
  - 标签：application-view, capability-runtime, data-architecture, ontology-metamodel
- [洞察报告：从 Google 工程教育团队裁撤看 Workspace 学习飞轮](../2026-06-09-谷歌工程教育团队裁撤与工作空间学习飞轮.md)
  - 主题：企业 AI 时代的组织知识传承、工程教育与 Dintal Workspace 学习机制
  - 摘要：这段文字的价值，不在于验证 Google 是否真的裁撤了某个具体团队，而在于它准确捕捉了企业 AI 时代的一个组织变化：
  - 标签：application-view, business-scenario, capability-runtime, data-architecture, model-pack, ontology-metamodel, product-philosophy

## 2026-06-10

- [业务能力不是 Agent Loop：从 T 型沙发投送看 AI 时代的业务操作系统](../2026-06-10-人工智能时代的业务操作系统.md)
  - 主题：业务能力、Agent Loop、Capability Runtime、业务编排、企业 AI 决策边界
  - 摘要：讨论业务能力时，很容易出现一个误解：
  - 标签：application-view, capability-runtime, competitor-analysis, data-architecture, ontology-metamodel
- [业务运行单元：从 T 型沙发投送看企业 AI 为什么不能只靠 Agent Loop](../2026-06-10-业务运行单元.md)
  - 主题：企业 AI、履约场景、Agent Loop、业务运行单元、Capability Runtime、策略边界、证据闭环
  - 摘要：客户买了一张 T 型沙发。
  - 标签：application-view, capability-runtime, data-architecture, ontology-metamodel
- [从 FRS 到可执行业务能力：旧文档秩序与 Capability-Native 新秩序](../2026-06-10-从需求规格到可执行业务能力.md)
  - 主题：FRS 模板、DSL 覆盖、Runtime 投影、业务能力编码、Capability-Native Architecture
  - 摘要：用户给出一张 “FRS 模板结构 vs DSL 覆盖” 的分析表，核心内容如下。
  - 标签：application-view, capability-runtime, data-architecture, model-pack, ontology-metamodel, product-philosophy

## 2026-06-11

- [AI 会发货，但它知道这是什么"发货"吗？](../2026-06-11-人工智能会发货但它知道发货是什么吗.md)
  - 主题：大模型、企业 AI、Agent、业务现场、上层护城河、动作边界、证据闭环
  - 摘要：一个客户买了一张 T 型沙发。
  - 标签：capability-runtime, data-architecture, ontology-metamodel, product-philosophy
- [业务能力怎么做：从本体契约到运行时场景单元](../2026-06-11-从本体契约到运行时场景单元.md)
  - 主题：业务能力、Capability Runtime、场景路由、动作契约、本体组合声明
  - 摘要：本体契约已经定义了一套完整的对象世界：
  - 标签：application-view, capability-runtime, data-architecture, model-pack, ontology-metamodel, product-philosophy
- [业务能力涌现：从运行 trace 到能力候选的 SQL 实现](../2026-06-11-从运行追踪到能力候选的结构化查询实现.md)
  - 主题：业务能力沉淀、频繁模式挖掘、运行 trace、SQL 实现
  - 摘要：系统每次运行自然产出 trace。不需要额外埋点——推理引擎、事实入库、动作执行器已经在写这些数据。
  - 标签：ai-workbench, capability-runtime
- [业务能力涌现：模型驱动的抽象总结实施方案](../2026-06-11-业务能力涌现实施方案.md)
  - 主题：业务能力沉淀、LLM 抽象总结、实施方案
  - 摘要：```text
  - 标签：ai-workbench, capability-runtime, data-architecture, ontology-metamodel, product-philosophy
- [模型越聪明，业务边界越值钱](../2026-06-11-模型越聪明业务边界越值钱.md)
  - 主题：大模型、企业 AI、Agent、业务现场、上层护城河、属性语义、能力显影、动作边界、证据闭环
  - 摘要：**读图先行：先记住这三个层次**
  - 标签：ai-workbench, business-scenario, capability-runtime, data-architecture, model-pack, ontology-metamodel, product-philosophy

## 2026-06-12

- [AI-Native 业务建模：对象、关系与可执行语义](../2026-06-12-人工智能原生业务建模对象关系与可执行语义.md)
  - 主题：AI-Native 对象、认知层、可执行语义、文件资产集合
  - 摘要：这不是先设计出来再实现的理论，而是在把 AI 接入真实业务对象时反复撞出来的认知。
  - 标签：ai-workbench, application-view, business-scenario, data-architecture
- [业务能力不是被设计出来的，而是从运行中涌现的](../2026-06-12-业务能力从运行中涌现.md)
  - 主题：业务能力涌现、Capability Runtime、本体组合声明、认知飞轮、AI-Native 场景编排
  - 摘要：传统软件设计的思路是：先定义能力，再实现能力，最后运行能力。
  - 标签：ai-workbench, application-view, capability-runtime, data-architecture, ontology-metamodel, product-philosophy

## 2026-06-13

- [我们离 Palantir Ontology & AIP 还差多远：从 NL2Graph 到对象图技能 Runtime](../2026-06-13-我们离帕兰提尔本体和人工智能平台还差多远.md)
  - 主题：Palantir AIP 案例启发下，评估 DinTal 从“自然语言转图查询”升级为“自然语言驱动对象图技能执行”的产品与架构差距
  - 摘要：DinTal 当前讨论的主线原本是：
  - 标签：ai-workbench, application-view, business-scenario, capability-runtime, competitor-analysis, data-architecture, model-pack, ontology-metamodel, product-philosophy

## 2026-06-14

- [L2 Tenant Increment 合并加载](../2026-06-14-二层租户增量合并加载.md)
  - 摘要：客户部署后需要自行扩展对象（加 EntityType、加字段、加关系），不动 L1 solution package。
  - 标签：ontology-metamodel
- [View 层（派生视图）设计思考](../2026-06-14-视图层派生视图设计思考.md)
  - 摘要：当前数据分层：
  - 标签：application-view, capability-runtime, competitor-analysis, data-architecture, ontology-metamodel
- [关系创建三种模式 — PLM 设计约束](../2026-06-14-关系创建三种模式.md)
  - 摘要：**场景：** 源对象有个字段存了目标对象的 ID，系统自动建关系。
  - 标签：capability-runtime, ontology-metamodel
- [关系实例属性设计决策](../2026-06-14-关系实例属性设计决策.md)
  - 摘要：**关系无 business_state。** 遇到有状态的关系，建模成中间实体。
  - 标签：application-view, data-architecture, ontology-metamodel
- [存储类型声明规范](../2026-06-14-存储类型声明规范.md)
  - 摘要：```yaml
  - 标签：business-scenario, data-architecture, model-pack, ontology-metamodel

## 2026-06-15

- [督查业务闭环亮点构建洞察](../2026-06-15-督查业务闭环亮点构建洞察.md)
  - 摘要：日期：2026-06-15
  - 标签：application-view, business-scenario, data-architecture, ontology-metamodel
- [福田拟办：从长 Prompt 到可运行知识 DSL 引擎](../2026-06-15-福田拟办从长提示词到可运行知识语言引擎.md)
  - 摘要：福田拟办不是一个“提示词优化”问题，而是一个企业知识运行范式迁移问题：
  - 标签：application-view, business-scenario, capability-runtime, data-architecture, ontology-metamodel, product-philosophy

## 2026-06-16

- [AI 工作台 + 认知对话 产品架构设计](../2026-06-16-人工智能工作台与认知对话产品架构.md)
  - 摘要：日期：2026-06-16
  - 标签：ai-workbench, application-view, business-scenario, capability-runtime, competitor-analysis, data-architecture, model-pack, ontology-metamodel
- [Dintal 产品哲学：道生一，一生二，二生三，三生万物](../2026-06-16-鼎塔产品哲学.md)
  - 摘要：日期：2026-06-16
  - 标签：ai-workbench, application-view, business-scenario, capability-runtime, model-pack, ontology-metamodel, product-philosophy
- [深度洞察：Dintal 应用 Workspace 层 — 日抛型应用的知识驱动范式](../2026-06-16-应用工作空间日抛型应用知识驱动范式.md)
  - 摘要：传统 SaaS 的构建逻辑是：**先建应用，再灌数据，再跑业务。** 应用是硬壳，数据是填充物，业务被迫适配应用的形状。
  - 标签：application-view, business-scenario, capability-runtime, data-architecture, ontology-metamodel
- [福田拟办提示词到事理规则元模型扩展评审稿（PLM 修订版）](../2026-06-16-福田拟办事理规则元模型扩展评审.md)
  - 摘要：福田拟办样本里存在一批按单位沉淀的原始提示词。这些提示词不是最终可治理形态，但它们包含了大量真实业务经验：职责判断、部门匹配、人员路由、时限计算、格式约束、例外处理、证据要求和输出规范。
  - 标签：application-view, business-scenario, capability-runtime, data-architecture, model-pack, ontology-metamodel
- [福田拟办行业模型包设计：从来文事件到可解释分派决策](../2026-06-16-福田拟办行业模型包设计.md)
  - 摘要：福田拟办不应该被抽象成一个“公文详情页”或“督办任务查询页”，而应该被抽象成一个围绕 **业务事件** 运行的行业应用：
  - 标签：application-view, business-scenario, data-architecture, model-pack, ontology-metamodel
- [设计洞察：Ontology 生命周期治理与下架红线机制](../2026-06-16-本体生命周期治理与下架红线机制.md)
  - 摘要：认知中心的本体不是人预先设计好再填数据的 schema。它是从大量原始数据（数据库、API、文档）中，由 AI 辅助逐步"长出来"的业务世界描述。
  - 标签：ai-workbench, business-scenario, capability-runtime, data-architecture, ontology-metamodel, product-philosophy
