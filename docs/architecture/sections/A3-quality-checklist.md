## 11.0 强约束入口

设计和代码生成必须先检查：

- [数据模型可追溯性原则](../principle-model-traceability.md)
- [知识运行学习飞轮原则](../principle-knowledge-learning-flywheel.md)

新增功能如果不能说明自己如何进入“业务运行 → OperationalSignal → CapabilityGap → Action / SkillRef / ActionLog → ValueDataCandidate → 本体调整/模型提升 → ModelVersion / ModelCapabilityProfile(verified) / CapabilityInsight → 业务验证”闭环，默认不通过评审。

## 11. 质量检查清单

- [x] 四大维度齐全（应用/技术/数据/本体模型/ADR）
- [x] 所有 Mermaid 代码块语法正确
- [x] 系统边界清晰，外部依赖明确标注（GraphStore, RAGFlow, OBS, LLM）
- [x] 数据流向完整，从采集到消费无断裂
- [x] 多模态存储联邦设计完整（Registry + GraphStore + RAGFlow + OBS）
- [x] 技术选型有理由（ADR ×10 记录）
- [x] 量级匹配（中等吞吐，Celery + Redis 足够，未过度设计）
- [x] 本体模型：单层属性自描述 + 引擎投影，无交叉
- [x] 三轨状态模型：lifecycle / quality / business 职责清晰、开放性分级
- [x] 推理引擎：六种推理模式、规则优先 + LLM 兜底、置信度模型、缺口闭环
- [x] 数据飞轮：五类数据集自动构建、实例数据驱动微调、四阶段演进路径
- [x] 审核体系：实体审核触发规则 + 数据集质量门控 + AI 辅助渐进自动化
- [x] Easy Dataset 集成：独立工作台、三条数据入口、LlamaFactory 直接对接
- [x] 推理场景全链路：8 个 UC 逐一拆解本体/LLM/实例数据位置 + 架构实现清单
- [x] 数据集沉淀架构：信号产出→加工→微调→部署→飞轮闭环完整链路
- [x] 毒药查询防护：负向缓存 + 指数退避 + 人工审核兜底，防止缺口检测死循环
- [x] 术语统一：GraphStore 替代 Graphify，FalkorDB→NebulaGraph 选型明确
- [x] 安全收紧：handler 注册白名单机制，L2 禁止扩展执行能力
- [x] 写入链路收敛：所有跨系统写入归 Indexer，Extractor 不持有写入权限
- [x] 合规表述：删除反检测术语，改为 robots.txt/ToS/限流尊重
- [x] 声明式索引：属性支持 index_hint + graph_projection 声明
- [x] 模型包迁移：schema 变更分类 + migration plan + 兼容窗口 + dry-run
- [x] Redis 分级：任务可靠性分级，关键任务走 MySQL 持久队列
- [x] ES 定位：Phase 1 不引入，明确引入条件
- [x] 审核/数据集边界：Review Workbench 管线上质量，Easy Dataset 管训练数据
- [x] RAGFlow 防泄漏：检索结果后置状态校验，过滤 rejected/conflicted 数据
- [x] 事件驱动建边：新实体入库秒级消费 pending_edges，CronJob 降级为兜底
- [x] Validator 短路：latest_wins 策略跳过深度仲裁，防止高频属性撑爆 candidates
- [x] 异常阈值增强：支持 anomaly_threshold_abs（绝对值）和 min_base（基数敏感）
- [x] 模型包规范定义完整，支持跨行业验证
- [x] 微服务拆分合理，资源特征匹配部署策略
- [x] 跨系统一致性保障机制（先主后从 + 异步补偿）
- [x] 知识运行学习飞轮：新增能力必须产生或消费 OperationalSignal / CapabilityGap / ActionLog / ValueDataCandidate / OntologyChange / ModelCapabilityProfile(verified) / CapabilityInsight 中至少一种
- [x] Signal 层边界：OperationalSignal / ValueDataCandidate 是运行信号和价值候选，不是 Action 本身；Action 层只保留 Action / SkillRef / ActionLog
- [x] 代码生成准则：禁止一次性功能孤岛，禁止大而空元模型，必须满足可采集、可执行、可验证
- [x] 缺口归因分流：OntologyGap / DataGap / ReasoningGap / ModelSkillGap / ProcessGap / ToolGap / PolicyGap 必须显式区分
- [x] 本体调整与模型提升分流：DataArchitect 审核本体，Dataset Review 审核训练数据，Reviewer 审核实体数据，三者不可互相替代
- [x] 业务能力洞察：业务能力作为 AI 面向人的知识总结，不作为人工维护的 Capability Map；洞察必须回链到底层图谱事实
- [x] 模型能力治理：模型微调平台外置，Harvest/ontology 只登记 ModelVersion、ModelCapabilityProfile、EvaluationEvidence，不构建训练/部署平台
- [x] 模型能力画像：AI 只能生成 candidate，进入业务能力洞察前必须经过 EvaluationEvidence 或人工/规则门控成为 verified
- [x] AgentOps 边界：AgentOps 是技术观测事实来源，必须经 EvaluationEvidence 和本体语义绑定后才能支撑模型能力/业务能力视图
