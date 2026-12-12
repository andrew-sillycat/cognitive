# 01 · Cognitive 统一认知底座需求规格说明书（Requirements Spec）

> **SDD 阶段**：Stage 1 / 4（需求基线 · v1.2 已合入对象三轨状态、双轴版本 CAS、PostGIS/GeoJSON+H3 时空能力与双仓 `@cognitive/protocol` 契约协同）  
> **状态**：Baseline Locked（与 `02-architecture`、`03-ux-and-ax`、`04-tasks` 共同构成编码前置门禁）  
> **首轮贯穿标杆**：银行对公授信尽调（通用母包 `corporate-credit-dd-v1` + 银行增量 `overlays/bank-dd-v1`）  
> **遵循元原则**：[`principle-ai-native-design.md`](../../principles/principle-ai-native-design.md) · [`principle-fact-vs-reasoning.md`](../../principles/principle-fact-vs-reasoning.md) · [`principle-property-resolution.md`](../../principles/principle-property-resolution.md) · [`principle-knowledge-learning-flywheel.md`](../../principles/principle-knowledge-learning-flywheel.md)

---

## 1. 产品定位、三态分离与系统协同边界

`cognitive` 是跨岗位、跨宿主的**企业统一语义版本库、AI-Native 双轨求值（Agent 感知/推理 → 确定性结晶）、三元组准入溯源与属性图统一消费底座**。

### 1.1 核心数据形态“三态分离”原则
1. **交互中间态（面向 Agent 与 `fde-workbench`）= Typed JSON + `openCypher Core`**：
   - Agent 读写一律采用结构化 JSON（JSON 对象/子图上下文、JSON 图查询契约、JSON 候选事实提案、JSON 语义变更 PR）；绝不让 Agent 直接拼接或消费零碎三元组，也绝不暴露底层物理数据库方言。
2. **治理溯源态（底座内核写侧）= 双时态三元组/断言账本（PostgreSQL `JSONB`）**：
   - 三元组仅作为内核准入、原件页码证据锚定、四态权责流转、`supersedes_id` 历史演进与审计封存的**内部中间本体态**；**严禁消费侧直接查询三元组表获取业务对象**。
3. **在线消费态（底座内核读侧 & 端侧深 Copy）= 属性图引擎（平台侧 `PostgreSQL + Apache AGE` ↔ 端侧 `CypherLite`）**：
   - 平台侧在**同一个 PostgreSQL 本地 ACID 事务**内将已准入三元组折叠投射为 `Apache AGE` 属性图（富属性顶点 Vertex + 有向边 Edge）；所有 OAG 消费（单对象读取、股权穿透、互保环路检测、邻域上下文装配）100% 从属性图获取；
   - 端侧深 Copy 模式下，平台按 `ViewSpec` 导出签名的 **JSON 契约切片 + `openCypher Core` 子图种子**，直灌端侧 Agent 层的 **`JSON + CypherLite`** 嵌入式图引擎离线运行。

### 1.2 四方系统协同边界

| 系统单元 | 核心角色 | 负责什么 | 明确不负责什么 |
| :--- | :--- | :--- | :--- |
| **`cognitive`（平台底座内核 · Go）** | **重型 PG+AGE+PostGIS 语义与时空事实底座** | 知识包（母包 + Overlay）TBox 对象级版本控制与整包发布；ABox 实例修订版本（`instance_rev` CAS）与三轨正交状态机；三元组原件核验准入与同事务 `Apache AGE + PostGIS` 时空属性图投射；OAG 语义/时空图查询编译与上下文裁剪；语义门限（`reasoning`）与确定性结晶算子（`deterministic`）同轨求值；沙箱回测、深/浅 Copy 视图导出、离线封存验真及 `@cognitive/protocol` 权威契约导出 | 不做员工人设与业务操作页生成、不托管外部业务系统连接器密钥、不做自由多轮聊天壳、不掺入特定宿主私有协议词汇 |
| **`cognitive-console`（独立轻量 Web 治理台）** | **人类语义 PR 终审与审计台** | 独立部署的轻量 Web 控制台：浏览底座知识包、属性图拓扑与下游 View 引用矩阵（Catalog）；审批 Agent 提交的语义 PR（语义 Diff + 爆炸半径 + 沙箱回测账单）；巡检门禁拦截与缺口飞轮信号；查看事项三轨状态、双时态时间轴与空间围栏关联图，核验办结封存包与控制 1 秒停 AI 应急熔断开关 | **绝不做**逐字段手工填表录入的传统 SaaS 主数据/本体 CRUD 后台 |
| **`fde-workbench`（外部协同工坊 · TypeScript）** | **岗位 View 裁剪与宿主打包台** | 直接引用 `@cognitive/protocol` 契约包：从 `cognitive` 选取不可变 `ReleaseRef` 并利用前后端同构 TS 纯函数裁剪单岗位 `Role View`（`ViewSpec` + OSDK 清单）；绑定连接器、编制宿主作业书与员工界面；按目标环境编译为**浅 Copy 在线引用包**或面向端侧 `JSON + CypherLite` 的**深 Copy 自包含切片包** | 不在 TS 侧维护第二套企业本体存储或内存多跳图查询引擎、不手抄底座 DTO、不双写财务/风控算子 |
| **Agent 宿主与端侧运行时（`DinTalClaw` / `DinTal 2.0` / `DSH`）** | **View 执行环境与端侧 `JSON + CypherLite`** | 运行岗位 Agent 会话循环、托管外部连接凭据、提供通用模型调用通道；浅 Copy 时经 JSON 调平台底座 OAG/门禁，深 Copy 时在本地 `JSON + CypherLite`（支持 `AT TIME` 时态查询与 H3 空间网格过滤）承载导出的视图切片 | 不充当跨岗位企业语义版本与全局合规事实的权威源 |

### 1.3 跨代码仓设计协同硬机制（`cognitive` Go ↔ `fde-workbench` TypeScript）
针对双仓异构语言协作，强制通过以下四道机制杜绝双真值分裂与协议漂移：
1. **单一真值切分**：`cognitive`（Go）独占元模型、状态机、双轴版本、时空图与封条内核；`fde-workbench`（TypeScript）发挥前后端同构编排优势专注 `ViewSpec`/OSDK 装配与宿主交互，退掉本地内存模拟的本体查询内核。
2. **契约即代码（`contracts/` 单向生成 `@cognitive/protocol`）**：由 `cognitive/contracts/` 维护唯一权威 OpenAPI 3.1 与 JSON Schema（覆盖对象三轨状态、双轴版本、时空 `GeoJSON + H3` 结构、OSDK 原语、`.cogslice.json` 与封条），自动生成零业务依赖的 TypeScript 协议包 `@cognitive/protocol` 供工作台引用，**严禁双仓手工复制类型定义**。
3. **跨仓黄金一致性测试卷（Shared Conformance Vectors）**：`cognitive` 输出语言无关的对公尽调标准 JSON 测试向量集，同时挂载到 `cognitive` Go CI（验 `PG + AGE + PostGIS` 浅 Copy）与 `fde-workbench` TS CI（验工作台编译产物与 `.cogslice.json -> CypherLite` 深 Copy）。
4. **运行期不可变锚定与 Fail-Closed 握手**：工作台产物编译期锁死 `(release_ref, root_digest, view_spec_digest)`（禁止绑定浮动 `latest`）；运行期写操作必带 `expected_instance_rev` 乐观锁，终审出件必验 `DecisionAuditSeal`。

---

## 2. 角色与权责模型（Agent-First）

遵循 **“构建、感知、门限调优以 Agent 为主操作者；版本准入、事实采信、终局责任由具名人类承担”** 的原则：

1. **构建与飞轮智能体（Builder / Flywheel Agent）**
   - 读取制度材料、数据源结构快照与线上运行缺口信号（`OperationalSignal`），通过 JSON 中间态起草或修订对象、属性、关系、语义门限，并将成熟事理从 `reasoning` 结晶为 `deterministic` 表达式；调用沙箱回测自检后提交语义 PR（`CandidateChangeSet`）。
2. **感知与岗位智能体（Perception / Role Agent）**
   - 运行在受控岗位 `View` 内：从非结构化原件（财报、合同、纪要）按感知契约提取 JSON 候选观测并提交 `facts:propose`；通过 JSON / 受控 `openCypher Core` 调用 OAG 读取属性图与算子；发起业务动作提案。**物理无权**将事实标为真人已采信，也无权批准语义 PR 发布。
3. **语义与风控终审人（Semantic Approver，具名人类）**
   - 在 `cognitive-console` 审阅语义 PR 的结构化 Diff、下游员工影响半径和历史样本回测账单，本人实名签批 `Release` 发布与生产通道（Channel）切流（Agent 代理提交不计入正式签发）。
4. **业务持牌责任人（Accountable Business Actor，具名人类，如客户经理 / 风险审查员）**
   - 对事项中的 `AI_DRAFT_PENDING` 断言执行实名**分析采纳**（`HUMAN_ADOPTED`）、手工编纂（`HUMAN_AUTHORED`）、保留跨岗独立分歧意见，或发起绑定具体证据缺口的**退回补证**。
5. **内审与监管核查员（Auditor，人类）**
   - 在治理台抽检门禁拦截事件，或持零依赖 CLI 工具 `cognitive-verify` 在断网环境下对办结案件封存包做 3 秒重算验真。

> **核心权责区分红线**：必须严格区分 **客户确认**（外部主体有原件证据支撑的认可）、**分析采纳**（内部岗位认可某版分析内容，记录工号/岗位/修改 Diff/原件锚点）、**写入批准**（有权角色授权修改外部业务系统或推进正式状态）、**任务验收**（交付结果满足验收条件）。任何状态不得混同或相互冒充。

---

## 3. 核心功能需求（Functional Requirements）

### FR-01 · TBox×ABox 双轴版本控制与 `母包 + Overlay` 整包发布
1. **轴 A · TBox 类型契约版本（内层构件级 JSONB 寻址 + 成熟度演进约束 + 外层整包快照）**：
   - 每个 `EntityType`、`PropertyDef`、`RelationDef`、`LogicDef`、`FunctionSpec` 均具备稳定业务 ID、内容摘要 `schema_digest`（基于规范化 JSON JCS 计算）以及类型级成熟度 `lifecycle_state`（`experimental` 自由修改 → `active` 单调兼容演进：状态枚举只增不删、新增必填属性须附默认值或读时升版表达式 `upcast_expr` → `deprecated` 结构冻结）；
   - 支持多 Agent 并发在分支上修改不同构件并执行**基于共同祖先（LCA）的对象级三方语义 Merge**（不同构件或非重叠变更自动合并，同构件冲突精准定位至字段/表达式）；
   - 严禁生产环境“单对象散装上线”：所有发布必须锁定为引用闭合的整包快照 `ReleaseRef { pack_id, version, root_digest }`。
2. **轴 B · ABox 对象实例修订版本（`instance_rev` 乐观锁 CAS + 惰性跨版升级）**：
   - 每个对象实例维护单调递增修订号 `instance_rev`（`1, 2, 3...`）、最新账本水位线 `last_tx_seq`、写入时遵循的 `schema_digest` 与 `governed_release_ref`，在三元组准入的**同一 PG 事务内**同步投射至属性图顶点；
   - **并发防覆盖（Optimistic CAS）**：Agent 或业务端发起状态跃迁、属性采信或受控写动作时必须携带读取到的 `expected_instance_rev`，版本过期立即返回 `409 CONFLICT_STALE_REVISION` 及变更摘要；
   - **读时惰性升版（Lazy Upcast）**：TBox 升级后无需锁表刷写历史存量节点，OAG 读取旧 `schema_digest` 顶点时按新 `ReleaseRef` 的兼容规则动态补齐返回。
3. **`行业母包 + 客户 Overlay` 叠加机制**：
   - 支持在不动行业母包（如 `corporate-credit-dd-v1`）的前提下，通过客户增量包（如 `overlays/bank-dd-v1`）扩展本地材料槽、本地指标公式、更严门限阈值与字典项；通用能力经语义 PR 评审后可反向晋升回母包。
4. **编译期静态门禁（`compile-gate`）**：
   - 校验类型/关系/属性/算子引用闭包、`lifecycle_state` 演进兼容性与有界一致性（如互斥子类、基数/必填类型 Shape 冲突、高频轨迹严禁 `carrier=inline`，对不支持的约束显式报错，严禁静默跳过）；
   - **写能力传染与合规分级检查**：策略不可读时一律 fail-closed；高风险等级（如金融授信决策档）若存在绕过人工采信直通终稿的路径，拒绝生成可发布 `Release`。

### FR-02 · 端云对称的浅 Copy 与深 Copy 双模视图交付
1. **岗位视图裁剪契约（`ViewSpec`）**：
   - 支持针对指定 `ReleaseRef` 定义岗位视图：声明可见节点类型与属性子集（含字段脱敏策略）、允许遍历的图边白名单、可调用的算子与受控动作集合。
2. **浅 Copy 模式（在线挂载平台 `PostgreSQL + Apache AGE` 底座）**：
   - 导出轻量签名 JSON 凭证 `ViewDescriptor`，支持**强锁定版本（Pinned Digest）**与**受控激活通道（Governed Channel，切流前强制校验不破坏下游活跃 `ViewDescriptor` 签名）**；
   - 多个岗位 Agent 通过 JSON 窄接口实时共享平台底座的 `Apache AGE` 企业图谱与同一事项账本。
3. **深 Copy 模式（导出签名 JSON + `openCypher Core` + `GeoJSON/H3` 切片包对接端侧 `CypherLite`）**：
   - 平台按 `ViewSpec` 依赖闭包稀疏导出（Tree-shake）签名的静态制品 `.cogslice.json`（含裁剪后的 JSON 本体与状态机契约、结晶算子表达式、带双时态区间与预计算 `H3` 六边形空间网格码的 `openCypher Core` `MERGE` 种子语句，不含企业未授权全局数据）；
   - **方言与时空公共契约**：平台 OAG 编译生成的图模式查询严格收敛在 **`CypherLite ∩ Apache AGE` 的 `openCypher Core` 公共交集**，且时间切片参数（`temporal_filter` ↔ `CypherLite` `AT TIME`）与空间邻近参数（平台 `PostGIS` ↔ 端侧 `H3` 网格邻域 + 球面距离精算）保持上层 JSON 语义 100% 一致。

### FR-03 · Agent 底层感知凝固、三元组准入与同事务属性图投射
1. **JSON 感知提案 → 三元组准入 → 同事务 `Apache AGE` 属性图折叠**：
   - 底层感知 Agent 从财报、合同、访谈转写等非结构化材料中按 Schema 提取 JSON 候选观测；
   - 核验通过后，写侧记录为追加式双时态三元组断言（记录 `valid_from / valid_to` 与 `recorded_at`、`supersedes_id` 链，永不物理覆盖），并**在同一个 PostgreSQL 本地事务内**折叠更新为 `Apache AGE` 属性图的富属性节点与有向边。
2. **“先读后写”原件读取闭包与字面硬核验**：
   - Agent 针对某事项（`case_id`）提交带引用的 JSON 候选事实时，内核必须校验：① 引用的原件 SHA-256 属于本事项已登记的受控读取闭包（严禁跨案串读或未读盲写）；② 原件页码/章节/表项真实存在；③ 断言声称的字面金额/关键数值与原件解析结构一致。核验失配当场拒收并写入安全拦截日志。
3. **事项权责账本（`CaseLedger`）与“全行底图 ∪ 本案草稿图”叠加隔离**：
   - 以唯一外部关联键 `carrier_ref` 对接任意宿主任务 ID，内部独立维护 `主体(Entity) ↔ 办理事项(Case) ↔ 岗位权责卡(Card)`；
   - 每条断言与图元素携带权责态：`FORMULA_COMPUTED`、`AI_DRAFT_PENDING`、`HUMAN_ADOPTED`、`HUMAN_AUTHORED`；
   - 在 `Apache AGE` 属性图中，全行已采信正式事实标为 `graph_scope = "global"`，在办案件草稿边/节点标为 `graph_scope = "case:<case_id>"`——支持在**不污染全行正式底图**的前提下，叠加本案新抽出的草稿担保/关联边执行互保环路与穿透推演；支持多岗位独立分歧意见并存及绑定缺口的**退回补证**。

### FR-04 · “智能基线 → 确定性结晶”双轨求值与 Fail-Closed 动作门禁
1. **双轨同源事理求值（`Logic` & `Function`）**：
   - **`reasoning` / `hybrid`（智能基线）**：基于 `LogicDef` 的正向 `intent` 与负向下界（`prohibitions`、`boundaries`、`review_when`）从属性图抽取受控 JSON 上下文，经标准 `ReasoningSPI` 完成语义门限判断，强制返回 JSON 结构化结论与原件证据锚点；
   - **`deterministic`（结晶态）**：对已固化的财务公式、账龄勾稽、数值阈值及局部图算子（穿透累计持股比例计算），采用高精度十进制（禁用 `float64` 浮点算金额）与必停机强类型表达式求值，无需重编译内核即可随知识包热加载，并支持静态 AST 提取属性依赖图。
2. **1 秒停用 AI 应急熔断与平滑降级**：
   - 当运行时关闭或熔断 `ReasoningSPI` 时，所有已结晶的 `deterministic` 算子、`Apache AGE` 图查询与人工采信写链 **100% 零报错直通运行**；未结晶的 `reasoning` 门限自动返回 `needs_human_review` 交由人工岗位卡裁决。
3. **业务语义级前置门禁（`actions:guard`）**：
   - 发起状态流转、正式报告定稿导出或外部系统受控写操作前，必须经过门禁裁决；
   - **默认拒绝（Fail-Closed）**：缺少上下文、缺少权限、高风险域无匹配放行策略、必备材料槽未齐备，或目标输出中仍残留任一条 `AI_DRAFT_PENDING` 断言时，一律返回 `deny` 并持久化**可归因拒权审计事件**（绑定操作者、规则引用、拒绝原因码与 `not_executed: true`）。

### FR-05 · OAG 属性图消费网关、沙箱回测与办结离线验真
1. **基于属性图的 OAG 语义网关与按案上下文装配（`context:assemble`）**：
   - OAG 面向 Agent 接收 **JSON 图查询请求（点查、路径展开、聚合、穿透/环路图算子）或受控只读 `OAG-Cypher`**（严禁裸数据库端口直连与写语句注入）；
   - OAG 对照 `ReleaseRef` 与岗位 `ViewSpec` 完成概念/子类/逆关系展开、强制织入租户与 `global ∪ case_id` 图空间隔离谓词后，在 `Apache AGE` 执行查询并按需拼合外部 `on_demand` 实时字段，输出干净的业务 JSON；有界窗口截断时强制标 `partial: true`，未绑定供给源的关系返回 `executable: false` 及原因；
   - `context:assemble` 从属性图按 `员工身份 ∩ 岗位卡职责 ∩ 本案已收材料` 动态裁剪已核事实 JSON、待补缺口、适用事理切片与最小工具集。
2. **零拷贝快照沙箱回归（`Sandbox`）**：
   - 基于账本事务水位线 `tx_seq` 零拷贝还原测试时点图景，支持在固定样本卷（如 20 套脱敏尽调卷）上执行 **版本 A vs 版本 B** 或 **模型 A vs 模型 B** 批量对比，输出算子一致率、门限翻转案件明细与越权拦截率签收证据。
3. **办结封存与零依赖离线验真（`DecisionAuditSeal` + `cognitive-verify`）**：
   - 事项定稿办结时导出 `Ed25519` 签名、带单调修订防回滚头的自包含 JSON 封存包 `DecisionAuditSeal v1`；
   - 独立极小命令行工具 `cognitive-verify` 在不连数据库、不连大模型的任意机器上 **3 秒内完成验签、重算全部确定性指标并输出采信核对表**。

### FR-06 · 独立轻量 Web 治理台（`cognitive-console`）
独立部署、直连 `cognitive` 标准 JSON 接口，仅承载人类必须介入的 **4 个高密度治理视图**（加全局顶栏 **1 秒停 AI 熔断开关**）：
1. **知识包与属性图总览（Pack & Graph Catalog）**：查看母包/Overlay 版本谱系、属性图 Schema 与样例拓扑画布、事理结晶比例（`reasoning` vs `deterministic`）及下游各岗位 `View`（浅 Copy / 深 Copy `CypherLite` 切片）引用矩阵。
2. **语义 PR 评审台（Semantic PR & Sandbox Review）**：类 GitHub Pull Request 体验——并排查看构件级 JSON 语义 Diff、AST 算出的下游影响爆炸半径、沙箱样本卷回测对比账单，由具名终审人执行签批发布与生产通道原子切流/回滚。
3. **门禁拦截与飞轮缺口台（Guard & Gap Inspector）**：聚合展示线上原件假页码打回、越权/未核草稿拦截审计事件，以及高频人工改稿/退回暴露出的 `CapabilityGap` 信号（支持一键触发飞轮构建 Agent 起草结晶 PR）。
4. **事项账本与封存验真台（Case Ledger & Seal Verifier）**：查看事项三轨状态（含状态停留时长预警与过期特征徽标）、四态权责分布、`global ∪ case` 叠加关联子图（支持双时态时间轴回拨与空间邻近/围栏微地图叠加高亮），上传或抽检任意 `.seal.json` 可视化核验重算结果。

### FR-07 · 对象三轨正交状态机与端云同构时空能力（State & Spatiotemporal）
1. **三轨正交对象状态与“长期实体态 ≠ 并行事项态”红线**：
   - 严禁将不同维度的状态混入单一 `status` 字符串，每个对象实例在运行时严格维护三条正交状态轨：
     1. **业务阶段轨（`business_state`）**：只表达对象所处业务生命周期阶段（治理硬上限 `MaxValues <= 7`，不表达原因、优先级或标签）；**物理禁止裸 `SET` 修改**，必须经由具名业务事件驱动状态机迁移契约（`TransitionDef: from_states -> event -> guard_logic_refs -> to_state`）并通过 `LogicGuard` 与 `expected_instance_rev` CAS 校验；每次跃迁自动固化 `state_entered_at`、`previous_state`、`last_transition_event`，并在读取与求值时动态派生 **`dwell_duration`（停留时长）** 作为时序触发器的一等输入；
     2. **认知准入轨（`epistemic_state`）**：标识事实可信度阶段（`DRAFT_CANDIDATE` 仅驻留 `case:<id>` 草稿空间 → `ADOPTED` 正式采信入 `global` 图 / `CONTESTED` 多源冲突待裁决 / `SUPERSEDED` / `REJECTED`）；
     3. **供给鲜度轨（`supply_state`）**：按外部特征同步周期与 `valid_to` 硬有效期自动计算 `ACTIVE | STALE | EXPIRED | GAP`（如企业征信或评估报告处于 `EXPIRED` 时，`LogicGuard` 自动阻断授信终审）。
   - **实体态与事项态解耦**：主体对象（如 `Enterprise`）维护与组织的长期关系状态，单笔业务事项（如 `CreditCase` / `case_ledger`）维护独立办理流转状态；单笔事项驳回绝不终结主体长期状态，同一主体支持多笔在途事项并行挂载。
2. **端云同构时空能力（Spatiotemporal Object）与高频轨迹存储红线**：
   - **面向 Agent 的统一时空 JSON 契约**：空间特征统一使用标准 **RFC 7946 `GeoJSON`（强制 WGS84 `SRID=4326`，支持 `geo_point / geo_polygon / geo_linestring`）** + 写时自动计算的 **`h3_r7 / h3_r9 / h3_r11` 多级六边形空间网格码** + 双时态区间（业务有效时间 `[valid_from, valid_to)` 与系统认知时间 `[recorded_at, superseded_at)`）；
   - **平台侧同库时空图联查（`PostgreSQL + Apache AGE + PostGIS`）**：空间投影与三元组账本、`Apache AGE` 图节点共享同一本地 PG 事务；OAG 支持在单次查询内组合 **多跳图关系穿透 + 时间切片（`as_of_valid_time / as_of_recorded_at`）+ 空间谓词（`within_distance` 半径邻近、`within_polygon` 围栏包含、`intersects` 区域交叠）**；
   - **高频连续时空流红线（严守 `carrier × shape` 边界）**：秒级/高频连续轨迹（如押品车辆 GPS、物流或外勤移动流）**严禁逐点拆成三元组或内联进属性图顶点**，必须声明为 `carrier=ref, shape=series_ref` 落入独立时间分区空间轨迹表；仅将提炼出的窗口聚合指标（`shape=windowed`）或具有独立业务身份的时空异常事件节点（如 `StayEvent`、`GeofenceBreachEvent`）投射进入属性图驱动事理裁决。

---

## 4. 首轮 MVP 端到端验收标准（银行对公授信尽调标杆）

- **AC-01 · 母包 + 银行 Overlay 语义 PR 闭环**：构建 Agent 基于 `corporate-credit-dd-v1` 母包提交 JSON 形态的 `overlays/bank-dd-v1`，在 `cognitive-console` 完整呈现构件级语义 Diff、影响半径与脱敏样本卷回测报告；测试 Agent 代签被系统拒绝，具名人类终审人签批后成功激活新 `ReleaseRef`。
- **AC-02 · 原件感知凝固、同事务入图与假引用 100% 拦截**：输入真实脱敏财报与合同解析件，合法 JSON 提案在同一 PG 事务内写入三元组账本并投射进 `Apache AGE` 属性图（标为 `AI_DRAFT_PENDING` 及本案 `graph_scope`），紧接着 OAG 查询 0 延迟可读；注入伪造页码、篡改金额或跨案未读原件时 100% 被拒收并落签名拦截事件。
- **AC-03 · 叠加图穿透/互保环检测与正负双证 Guard**：在 `Apache AGE` 的 `global ∪ case` 叠加图上准确算出多层穿透累计持股比例（Decimal 零误差）并检出本案新增担保构成的互保环；只要残留 1 条 `AI_DRAFT_PENDING` 断言，`actions:guard` 必返回 `deny` 并落可归因拒权事件；经客户经理实名采信（转正合入 `global` 图）+ 审查岗退回补证闭环后放行，产出同一 `ReleaseRef` 下的 `allow + denied` 成对证明。
- **AC-04 · 1 秒停用 AI 应急直通**：运行时一键关闭 `ReasoningSPI`，客户经理通过 HTTP JSON 接口直连 OAG 查图、重算全部已结晶财务勾稽指标并导出终稿，未结晶语义门限平滑转为人工复核项，全程零系统异常。
- **AC-05 · 平台 `PG+AGE`（浅 Copy）与端侧 `JSON+CypherLite`（深 Copy）契约同构**：平台导出的深 Copy `.cogslice.json`（含 JSON 契约与 `openCypher Core` 种子）符合 `CypherLite` 语法子集校验，同一套 OAG 核心模式查询在平台 `Apache AGE` 与端侧 `CypherLite` 子集规范下无方言冲突、确定性算子结果逐字节一致。
- **AC-06 · 零依赖离线 3 秒验真**：盲抽办结案件导出的 `DecisionAuditSeal` 文件（锁定参与对象的 `instance_rev` 与 `tx_seq`），断网断库运行 `bin/cognitive-verify`，3 秒内验签通过、确定性指标重算 100% 吻合，完整还原 AI 初稿→真人采信链。
- **AC-07 · 三轨状态机、并发 CAS、100 米同楼宇时空图联查与双仓契约对账**：① 未通过 `LogicGuard` 或携带过期 `expected_instance_rev` 发起状态跃迁/采信时，100% 返回 `STATE_TRANSITION_DENIED` 或 `409 CONFLICT_STALE_REVISION`；外部征信特征过 `valid_to` 自动标 `EXPIRED` 并阻断终审放行；② 在对公尽调叠加图上单次 OAG 时空图查询准确检出“3 跳内隐性关联且实际办公坐标距离 `< 100m`（同写字楼疑似混同经营）”的风险主体，并支持按历史 `as_of_recorded_at` 回溯当时图谱快照；③ `@cognitive/protocol` TS 协议包与黄金测试向量集在 `cognitive` 与 `fde-workbench` 两侧校验零偏差通过。

---

## 5. 明确非目标（Non-Goals · 防范围蔓延红线）

1. **禁止三元组直接暴露给消费端**：任何业务读取、Agent 上下文装配与前端展示均不得绕过 OAG / 属性图去直接查 `fact_assertions` 三元组表。
2. **不做传统填表式本体 CRUD 后台**：`cognitive-console` 只做目录检视、语义 PR 评审、拦截飞轮巡检与封存验真，不做逐字段手工建表填表器。
3. **零宿主私有字面量**：源码、PG 表/图结构、JSON 协议与 `model_packs/` 中严禁出现特定宿主私有词汇，统一仅通过 `carrier_ref` 关联外部事项载体。
4. **不托管外部连接器密钥与自由聊天壳**：不在内核中保存外部业务库连接密钥，不内置多轮自由聊天助手或员工业务表单生成器。
5. **禁止高频连续轨迹流直接塞入三元组与属性图顶点**：秒级 GPS/IoT 原始采样点严禁 `carrier=inline` 入图，防止高频测点污染语义图谱与撑爆三元组账本。
