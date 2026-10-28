# 元模型骨架与分层设施

> 2026-10-19 · v0.2 设计提案。用户明确的顺序是：**先定义元模型骨架，再设计分层设施，最后落到 UX。** 本文提出语义边界和最小契约；代码路径仅证明已有结构，不代表对应服务已整体验收。可浏览版本见 [元模型全景](ontology-metamodel-overview.html)。

## 决策

建设顺序为：**基础类型 → 通用定义契约 → 类型间引用 → 组合边界 → 定义与实例的对应 → 支撑设施 → 页面。** 不从页面菜单、30 个注册条目或产品品牌倒推语义原语。

2026-10-19 分类补充：[ObjectTypeGroup](object-type-groups-spec.md) 采用扁平、多归属的对象类型分类元数据，服务发现与导航。它不增加业务语义原语，不承担业务关系、类型继承、领域维护责任或数据授权；业务域树仅为可选浏览投影。

本轮不改变已确认的四种角色、两个工作台与双入口；这些属于后续操作视角。企业／领域／项目是资产的归属和复用范围，同一种 Object 或 Logic 都可以属于其中之一，不是三套元模型。

归属治理详见 [本体、主数据与公司／部门／项目治理](ontology-master-data-and-scope-governance-spec.md)：主数据模型由本体表达，具体记录另按来源与身份治理；部门是责任与授权范围，可映射到一个或多个业务领域；定义归属、组织责任和可见范围分别管理。

界面命名补充：[Value Types 与本体界面命名](value-types-and-ontology-naming-spec.md)。原“数据标准”在单值语义包装与约束范围内称 Value Type；Struct Type 仍为复合结构类型，两者不合并。

## 候选

### 1. 基础骨架：八类语义定义

八类是本轮建议收敛的基础集合；它们并非八个独立存储根、八个微服务或八个全局菜单。

| 语义定义 | 唯一职责 | 最小专有契约 | 当前结构 |
|---|---|---|---|
| ObjectType 对象类型 | 定义一种可识别、可关联的业务对象或概念 | 身份字段、自然语言定义、属性集合、业务状态声明 | EntityTypeDef |
| Property 属性／特征 | 定义对象的一项值及其语义和供给方式 | 值类型、必填／基数、模态、时态、值域、来源权威 | PropertyDef；FeatureDef 是别名 |
| RelationType 关系类型 | 定义两类对象之间的一种业务关系 | 源类型、目标类型、业务含义、方向、实例基数、关系属性 | RelationDef |
| Function 函数 | 定义 Calculation 纯计算与 Ontology Query 只读查询；不产生业务副作用 | 执行模式、类型化输入／输出、本体版本、读取上限、实现引用、确定性、错误契约 | FunctionSpec |
| Logic 逻辑／事理 | 定义判断、推导或约束 | 判断意图、适用范围、输入／输出、证据要求、裁决方式、边界／转人工条件 | LogicDef |
| ActionType 动作类型 | 定义允许进行的一种业务变更 | 目标与参数、前置条件、治理要求、预期效果、产出事件、实现引用 | ActionDef |
| EventType 事件类型 | 定义一种业务发生的结构 | 事件含义、关联对象、载荷结构、产生／消费契约 | EventTypeDef |
| EvidenceType 证据类型 | 定义什么可作为证据及如何定位／约束 | 来源类型、定位结构、权威性、时效、敏感边界、留存要求 | EvidenceTypeSpec |

骨架内部再按职责理解：**结构是 Object／Property／Relation；计算、判断与变更是 Function／Logic／Action；发生与依据是 Event／Evidence。** 这是阅读分组，不引入新的继承树。

Property 当前从属于对象定义，不先增加全局独立属性仓库。关系属性已有较轻的 RelationPropDef；不能宣称它和对象 PropertyDef 已使用同一个实现。ObjectType 的业务身份与定义自身的 asset_id 分开。

### 2. 定义之间如何连接

| 源 | 连接方式 | 目标 | 必须满足 |
|---|---|---|---|
| ObjectType | 组成，1 → N | Property | 属性 key 在所属对象内唯一；身份字段存在且为 inline 单值 |
| RelationType | 每个关系定义各有一个源和一个目标 | 两个 ObjectType | 端点闭合；1:1／1:N／N:M 是实例关系基数 |
| Function | 类型化输入／输出与 reads | 值、对象、属性、关系 | 解析输入类型；声明读集合；执行不产生业务写入 |
| Logic | 输入、reads、适用范围与 governs | 对象／属性／关系、Action／Journey | 判断返回结论和依据；治理约束不自动获得写权限 |
| ActionType | 目标、参数与 applied_logics | 对象与 Logic | 前置条件、权限、审批、时效在执行时检查 |
| ActionType | produced_events | EventType | 声明预期事件；实际发生需回执和事实确认 |
| EvidenceType | 约束具体记录的定位与留存 | EvidenceRecord | 记录绑定来源版本与定位；需要稳定回溯时要求摘要或等价的不可变标识 |
| 定义、事实与判断记录 | 来源／证据引用 | EvidenceRecord | 保留原文访问边界；不复制权限 |

Function 可以被 Logic 的实现使用，但判断意图仍属于 Logic。当前 Logic 没有一个通用的 function_refs 字段，这种调用需要通过明确的实现或组合契约承接，不能把概念关系伪装成已有字段。

### 3. 统一定义契约

建议所有可发布定义在统一读取／编辑层暴露以下语义；不要求马上让所有 Go struct 继承同一基类。

| 契约 | 最小内容 | 边界 |
|---|---|---|
| 稳定身份 | asset_id、kind、namespace、name、description | namespace 是标识空间，不直接等同于资产归属；改显示名不改身份 |
| 归属 | ownership_scope、scope_ref、owner_ref | enterprise／domain／project；不与 PropertyDef.scope=instance/type 混用 |
| 修订与发布 | revision、schema_version、release_ref、content_digest | 草稿修订、结构版本与不可变发布版本分开 |
| 引用 | depends_on、类型明确的目标引用、固定包依赖 | ref 的最终编码语法待统一；禁止未解析自由字符串进入发布制品 |
| 来源 | source_refs、evidence_refs | 定义依据可以引用具体证据，但不把业务实例塞入定义载荷 |
| 生命周期 | definition_status、replaced_by 等 | 类型成熟度、审查状态、业务状态、任务状态分别保存 |

当前 DefinitionEnvelope 主要供方案资产使用，EntityType／Relation／Logic 等尚未统一。以上是适配契约提案，字段名也不等于已全部存在。

引用规则先固定语义：包内引用可用局部标识；跨包引用必须解析到固定 Release 和导出资产；发布时检查目标类型、存在性、版本、可见性和权限。计算与组合依赖检测不合法循环；业务关系中的自然循环不因此被禁止。

### 4. 组合与辅助类型：有位置，不扩大原语集合

| 类型 | 如何使用骨架 | 定位 |
|---|---|---|
| Interface | 复用属性形状，并映射到实现对象 | 结构辅助；当前不推定已有多继承或 Action 契约继承 |
| PolicyPack | 组织治理 Logic 的引用 | 治理分组；Policy 不再维护平行判断语义 |
| Journey | 绑定业务对象，组合事件、判断、动作、Guard、完成与评测契约 | 长期业务目标的组合定义；实例与运行状态另存 |
| Metric／Analysis／Report 规格 | 组合对象、Function、Logic、证据和输出要求 | 按需启用的领域扩展；某次数值或报告是实例 |
| EvidenceNode | 提供原文节点类型与证据回溯载体 | 不替代 EvidenceType 或具体 EvidenceRecord |
| Dictionary／Validation／ObjectView | 限定值域、组合有界属性视图 | 定义的辅助结构；不自动成为新业务原语 |
| BusinessResource／Binding／Manifest | 连接来源、实现与交付宿主 | 工程契约；进入后面的设施设计 |
| Workspace／ChangeSet／Release／Run | 管理构建、发布和执行 | 工程治理记录；不扩大业务语义内核 |

当前注册表的 30 个条目还包含 Property 兼容键和旧 Orchestration；注册数量不能作为原语数量或页面数量。

### 5. 同一骨架如何落到定义、实例和执行

| 元模型规定 | 业务定义 | 实例或一次执行 |
|---|---|---|
| EntityTypeDef | Contract 合同类型 | CT-001 合同 |
| PropertyDef | Contract.amount 金额口径 | CT-001 在某有效时点金额为 120 万的断言 |
| RelationDef | Contract—hasClause→Clause | CT-001 与 CL-018 的关联 |
| FunctionSpec | ComputePenaltyRatio 输入输出与算法引用 | 固定输入下的一次计算及结果 |
| LogicDef | PenaltyRiskReview 判断意图、边界与证据要求 | 一次风险判断、引用证据、待确认项 |
| ActionDef | SubmitLegalReview 可进行的业务变更 | 提案 → Guard／审批 → Harness 执行 → 回执 |
| EventTypeDef | LegalReviewSubmitted 的载荷定义 | 某次发生的 BusinessEvent |
| EvidenceTypeSpec | ContractDocumentEvidence 定位与留存要求 | 合同 v2 第 4 页第 3 段的 EvidenceRecord |

本表为合成示例。M2 是元模型、M1 是业务定义、M0 是业务实例／事实；函数执行、评审与交付记录另按运行／工程契约保存。实现可复用同一事实存储形状，但不能因此混淆语义或编辑路径。

### 6. 骨架明确后，再反推分层设施

沿用现有五层逻辑架构，不新增另一套平台分层。**语义骨架主要由③本体层定义和治理，由④能力层计算和使用，①②提供来源，⑤提供建设或外部执行入口。** 五层描述职责，不要求五个独立服务。

| 层与边界 | 骨架提出的需求 | 必要设施 | 契约边界 |
|---|---|---|---|
| ① 外部系统 | 有原件、主数据和最终业务权威 | 数据源契约、原件版本、目标系统接口 | 凭据和真实地址在环境配置；外部写入需目标系统校验 |
| ② 接入 | 把材料对齐到对象、属性、关系和证据 | 采集、解析、字段映射、来源定位、候选暂存 | 接入产出候选，不能越过定义／事实准入 |
| ③ 本体 | 稳定类型、可追溯定义与实例 | schema／注册表、定义库、引用解析、身份解析、事实账本、证据库、时态、冲突和投影 | 定义变更与事实追加分别受控；事实和原件需备份 |
| ④ 能力 | 读语义、计算、判断、形成受控提案 | 查询与召回、Function 执行、Logic 求值、评测、Guard、MCP 契约 | 不创建第二套 Agent loop；不因提供工具就拥有生产执行授权 |
| ⑤ 入口 | 让人建设，让宿主消费 | AIFDE 的 CRUD／对话构建；Manifest 编译／验证；Harness 适配器与回执接收 | 人工保存草稿；AI 候选接纳后并入草稿；生产副作用由外部 Harness 承担 |
| 横切设施 | 所有类型与调用都受治理 | 租户／权限、Workspace、Draft、ChangeSet、评审、Commit、Release、依赖锁、审计、秘密与环境管理 | 不是第六个业务语义层；建设审批与执行时授权分别实施 |

发布锁定定义和依赖，不锁定所有实时事实。一次重放还需事实快照／时点、证据版本、输入摘要、访问上下文和实现／模型信息。图、搜索、向量是派生投影，不能代替权威事实与原件保存。

Foundry 式底座、AIFDE 建设入口、AIP 消费视角只是产品职责映射；先固定上述契约，再决定品牌和菜单。Harness 负责 Agent 循环、模型路由与工具执行，平台提供语义能力、受治理制品及反馈接收。

## 实现任务

| 顺序 | 要产出的具体结果 | 完成判据 |
|---|---|---|
| 1. 骨架收敛 | 八类定义及排除项、通用身份和引用规则 | 同一语义只有一个明确归属；函数／判断／副作用边界可解释 |
| 2. schema 对齐 | 实际结构、注册表、校验、API 的差异清单与读取适配 | 不漏字段、不重复属性、PolicyPack 不重复 Logic 语义 |
| 3. 定义 CRUD | 对象／属性、关系、Logic、Function 的草稿读写与语义 Diff | 人工可独立建模；可检查引用与删除影响；共享 Release 不可原地改写 |
| 4. 发布治理 | 内容绑定审查、依赖锁、完整导出、Commit／Release 编译 | 评审与内容对应；跨包引用闭合；升级产生新草稿与新版本 |
| 5. 事实与能力 | 身份、证据、时态、准入、查询、Function／Logic、评测 | 不丢来源和历史；定义测试与模拟不触发生产副作用 |
| 6. 宿主交付 | 真正支持的 Manifest、适配器探测、交付及运行回执 | 以真实 consumer 和回执验收，不以静态“在线”卡片验收 |

设施全景用于明确职责；它不要求首期同时实现全部设施。首期产品仍优先完成第 2、3 项需要的最小建模闭环。

核对来源：[类型注册表](../../../ontology/schema/meta_registry.go)、[对象／属性与包结构](../../../ontology/schema/types.go)、[Logic／Action 等结构](../../../ontology/schema/meta_models.go)、[Function 与组合资产](../../../ontology/schema/solution_assets.go)、[事实模型](../../../ontology/fact/model.go)、[五层逻辑架构](../../20-architecture/00-纲领/2026-10-13-五层分层架构设计.md)。完整注册字段与当前差距见 [全景报告](ontology-metamodel-overview.html#catalog)。
