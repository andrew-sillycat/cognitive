# Cognitive 知识工程平台 — 产品需求文档 (PRD)

版本：1.1.0 | 日期：2026-07-20 | 产品代号：Cognitive

---

## 1. 产品概述

### 1.1 产品定位

Cognitive 是面向政企客户的**企业语义驱动知识工程平台**。它将企业的业务知识从碎片化文档、数据和个人经验中提炼为可治理、可执行、可演进的数字资产，并通过知识项目对话持续发现和确认知识增量。

### 1.2 核心能力

**三中心（Asset Centers）**— 受治理的知识资产存储：

| 中心 | 定位 | 内容 |
|---|---|---|
| 知识中心 | 知识与证据 | Wiki、知识文库、来源血缘。可检索和引用，不能直接执行 |
| 规则中心 | 可执行资产 | 已发布的 Logic、Policy、Action、业务服务。携带版本、依赖和验证证据 |
| 经验中心 | 实践与方案 | 个人经验、团队实践、解决方案候选。未经形式化不进入受控执行 |

**六工作台（Intelligent Workbenches）**— 行动导向的生产界面：

| 工作台 | 定位 |
|---|---|
| 业务资源 | 数据、API、MCP、工具、Skill 的接入与治理 |
| 知识工程 | 知识项目通过对话确权当前 Release；Pipeline 批量生产检索知识和结构化候选 |
| 企业本体 | 以术语与数据标准统一语言，分别定义对象、关系、Logic、Action，并治理对象事实投影与权限 |
| 业务构建 | 直接定义业务 Logic；需要长流程时再编排人工任务、等待与 Action，并经多版本 Eval 发布 |
| 解决方案 | 声明式行业方案目录：依赖解析、环境启用、回退 |
| 数字推演 | 场景图设计、分支实验、结果归因与历史校准 |

**数字推演**面向终端用户：
- 场景库：管理可复用场景资产及其不可变修订
- 场景图：以业务目标为边界，组织跨领域对象、关系、Logic、Process、Action 和变量
- 推演实验：从场景图快照创建基线与分支，以手工、对话、规则或仿真模式运行
- 结果归因：区分数量贡献、原因主张和证据，解释不同分支之间的差异
- 验证校准：用历史真实结果回放并生成参数、关系或 Logic 修订 Proposal

### 1.3 技术架构分层

| 层级 | 语义 | 核心模块 | 主操作角色 |
|---|---|---|---|
| L1 本体注册 | "理" — 世界应该如何 | 本体契约、封装(OSDK)、引擎、方案市场 | DataArchitect |
| L2 事实治理 | "事" — 静态事实 | 采集适配、事实入库(TrustGate)、事实消费(OAG)、溯源 | DataOps + Reviewer |
| L3 语义运行时 | "痕" — 事实运动 | 业务推理、规则/行动/事件/状态机运行时 | System + ModelOwner |
| L4 认知中心 | "问+转" — 发问与演进 | 知识项目对话、治理飞轮、数字推演 | FDE + 业务方 |

### 1.4 关键差异化

1. **本体是唯一 Schema 来源** — 下游所有层通过本体快照工作，不允许自建 Schema
2. **AI 发现受本体约束** — 只能发现已定义 concept 的增量版本，不能凭空创造新概念
3. **知识飞轮闭环** — L1 定义可能性 → L2 积累现实 → L3 运行现实 → L4 发现差异回写 L1
4. **声明式方案目录** — 方案从代码仓声明中发现和激活，不通过上传导入

---

## 2. 用户与角色

### 2.1 角色定义

| 角色 | Keycloak 角色 | 核心职责 | 典型工作台 |
|---|---|---|---|
| 业务方 | `ROLE_USER` | 查看问题、确认属性定义、使用数字推演 | 数字推演 |
| FDE (交付工程师) | `ROLE_DESIGN_USER` | 治理全链路、驱动知识飞轮、校准业务版图 | 全部工作台 |
| DataArchitect | `ROLE_DATA_ARCHITECT` | L0 本体治理、血缘健康、变更审计 | 企业本体 |
| Reviewer | `ROLE_REVIEWER` | 裁决候选 fact 的 quality_state | 知识工程 |
| DataOps | `ROLE_DATA_OPS` | 源头配置、采集监控、数据质量 | 业务资源 |
| ModelOwner | `ROLE_DESIGN_USER` | 模型/Skill 能力证据与改进 | 业务构建 |
| System (导师) | — | Agent 自动提案本体变更草案 | — |

Claw 灵魂包 → 平台角色映射：数智员工导师→业务方、产品经理→FDE+Reviewer、架构师→DataArchitect、工程师→DataOps。未识别→业务方（最低权限）。JWT `realm_access.roles` 优先于灵魂包推断。

### 2.2 角色 × 功能矩阵

| 功能 | 业务方 | FDE | DataArchitect | Reviewer | DataOps | ModelOwner |
|---|---|---|---|---|---|---|
| 数字推演 | 使用 | 配置+使用 | — | — | — | — |
| 知识中心（读） | R | R | R | R | R | R |
| 企业本体 | — | 编辑 | 审批 | — | — | — |
| 知识工程 | — | 操作 | — | 裁决 | — | — |
| 业务资源 | — | 配置 | — | — | 操作 | — |
| 业务构建 | — | 构建/评测 | — | — | — | 注册 |
| 规则中心（读） | R | R | R | R | R | R |
| 解决方案 | 查看 | 启用/回退 | — | — | — | — |

### 2.3 典型用户旅程

**旅程 A：FDE 驱动知识飞轮**

```
知识中心 → 搜索证据 → 建立知识项目 → 对话发现候选
→ 绑定 KOS Slice 与 Pipeline → 项目内确认 Release → 规则中心上架
→ 企业本体 → 领域版本发布 → 消费方方案锁定
```

**旅程 B：月度经济监测闭环（编排驱动）**

```
source artifact received → extract candidates → methodology gate
→ human review (data steward) → commit facts → assemble release
→ execute analysis SOP → compose report → human review (approver)
→ publish release + report
```

**旅程 C：终端用户数字推演**

```
选择场景资产 → 查看或修订跨领域场景图 → 冻结基线快照
→ 创建情景分支 → 选择运行模式并执行 → 比较结果与生成归因图
→ 用历史真实结果回放 → 形成校准 Proposal
```

---

## 3. 业务规则

### 3.1 知识飞轮核心规则

```
L1 定义可能性 → L2 积累现实 → L3 运行现实 → L4 发现差异 → 回写 L1
```

任何层级发现的新知识必须经过 L4 候选生成 → 对应模块审批 → 模块执行，不允许旁路。

### 3.2 本体生命周期

```
draft → active → retired
```

- `declared`（FDE 构建）：FDE 可直接在工作台编辑
- `learned`（飞轮发现）：候选 → 审批 → ApplyChange
- 变更分级：
  - 轻量微调（语义标签、显示名、信任优先级）= FDE 确认，立即生效
  - 结构增量（新属性/关系/规则）= FDE 确认 → DataArchitect 审批 → 自动应用

### 3.3 数据层隔离

| 层 | 内容 | 写入方 |
|---|---|---|
| L0 | 本体元模型 (EntityTypeDef, PropertyDef) | OSDK |
| L1 | 本体实例 / 主数据 (Entity, RelationInstance) | Registry |
| L2 | 候选数据 (quality_state pending) | 采集适配 / AI 发现 |
| L3 | 原始证据 (RawItem, 对象存储) | 采集适配 |
| L4 | 运行时数据 (SupplyRun, SkillRunTrace) | Runtime |
| L5 | 策略配置 (信任阈值, 路由规则) | 管理面 |
| L6 | 投影数据 (RAG 分块, 图节点, BI 表) | 投影引擎 |

**跨层写入严禁。** 每个模块只能写入其声明的数据层。投影层（RAG/搜索/图/仓库）不能裁决事实或回写 Registry。

### 3.4 架构边界约束

1. L1 是唯一契约来源 — L2/L3/L4 基于 L1 快照工作，不允许自建 Schema
2. L4 不能旁路治理 — 任何变更必须走候选 → 审批 → 执行流程
3. L3 必须通过 L2 写入事实 — 推理产出的"新事实"走 Candidate → TrustGate → Registry
4. 溯源治理是 L2 的横切面 — 不是独立服务

### 3.5 领域治理规则（5 条策略）

| ID | 名称 | 核心规则 |
|---|---|---|
| `published-release-immutability` | 已发布快照不可覆盖 | 修订必须创建新 revision 并引用 supersedes_release_id |
| `cross-edition-comparability` | 跨年度口径可比性 | direct 要求定义/范围/单位/期间/状态一致；broken 须显示断点 |
| `analysis-evidence-required` | 分析结论必须有证据 | confirmed claim 至少引用一个 verified fact；model_hypothesis 不进 report |
| `methodology-change-governance` | 年度方法变化治理 | 变化时生成 change candidate；人工确认后发布新 methodology revision |
| `solution-sample-data` | 解决方案样例数据边界 | 样例标记 synthetic/sanitized；涉密明细不进入方案仓 |

### 3.6 编排不变量

1. 数据 Pipeline 只生成候选，不执行人工任务和业务写入
2. 方法变化未裁决时不得提交事实
3. 事实审核必须发生在 confirm-indicator-facts 之前
4. 报告审核必须发生在 publish-analysis-report 之前
5. 重试不得生成重复事实、重复期次或重复报告版本

---

## 4. 功能需求

### 4.1 三中心

#### 知识中心 (`knowledge-center.html`)

| 功能 | 说明 |
|---|---|
| 搜索与问答 | 全文检索 + 语义搜索，结果来自 RAG 索引 |
| Wiki 知识 | 结构化 Wiki 文档管理 |
| 知识文库 | 按领域组织的知识资产库 |
| 来源血缘 | 知识到原始证据的溯源链路 |
| 提出改进 | 将来源证据与问题带入知识项目的当前 Release |

#### 规则中心 (`rule-center.html`)

| 功能 | 说明 |
|---|---|
| Logic 货架 | 分页列表，展示 ID/来源域/版本/表达式形式/输入输出 |
| Policy 货架 | 分页列表，展示 ID/治理条件/适用范围 |
| Action 货架 | 分页列表，展示 ID/触发条件/前置条件/状态变迁 |
| 来源追溯 | 每条规则标注来自哪个领域的哪个 release 版本 |
| 消费方锁定 | 展示哪些 Solution 锁定了该规则的哪个版本 |

#### 经验中心 (`experience-center.html`)

| 功能 | 说明 |
|---|---|
| 个人经验 | 个人笔记与判断记录 |
| 团队实践 | 团队共享的最佳实践 |
| 解决方案候选 | 未经形式化的方案草案 |
| 隐私边界 | 安全区（可公开）与止步区（仅个人可见）的显性标注 |

### 4.2 六工作台

#### 业务资源 (`data-context.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| 资源注册 | 创建资源条目、配置连接 | 外部 API/文件/Webhook |
| 采集调度 | 配置采集频率、监控运行状态 | SupplyRun 表 |
| 资源目录 | 分页浏览、按类型筛选 | L3 原始证据 |
| 连接健康 | 连接状态仪表盘 | Runtime 心跳 |
| 6 阶段生命周期 | Register→Acquire→Parse→Organize→Classify→Supply | 各阶段状态 |

#### 企业本体 (`business-map-entity.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| 术语管理 | 维护词条、同义归一、编码字典、分类边界和领域目录；分类管理与领域治理使用页内纵向工作区 | Glossary + CategoryDef + Domain Catalog |
| 数据标准 | 定义数据元素的类型、长度、格式、值域、口径和来源；通过 `term_ref` 复用术语命名 | DataStandardDef + CodeSet |
| 对象定义 | 创建和治理 EntityDef Schema；业务界面仍称“属性”，底层以 Feature 表达数据形态、数量、时间变化、取得方式和用途投影；身份使用字段集合 | EntityDef + FeatureDef + ProjectionDef |
| 关系定义 | 创建和治理 RelationDef；维护端点、方向、基数、关系属性、时间语义和跨领域引用 | RelationDef |
| 逻辑定义 | 按领域维护 LogicDef、Policy 引用、优先级、测试验证和变更记录 | LogicDef + PolicyDef |
| 行动定义 | 定义目标对象、输入输出、副作用、授权门禁和实现绑定 | ActionDef |
| 对象浏览 | 检索全部已发布对象类型与可见实例；按类型进入实例探索、查看详情并保存探索 | KOS Release + Object Index |
| 事实图谱 | 围绕 Release / Snapshot 查看事实网络、证据、来源、版本差异和变更记录 | Fact Snapshot + Evidence |
| 权限治理 | 维护本体授权快照、Policy Revision、对象与属性可见范围、行级权限和例外审计 | Authorization Snapshot + Policy Revision |

#### 知识工程 (`ai-workbench.html` / `knowledge-into-graph.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| 知识项目 | 对话中组织问题、来源、EvidenceSnapshot、KOS Slice 和当前 Release | 业务资源 + KOS Release + 用户确认 |
| 当前 Release | 展示文档知识、结构化事实、规则变更、待确认项和发布门禁 | KnowledgeReleaseDraft |
| 知识检索服务 | 只查询已发布 Release；测试模式可显式包含草稿；配置范围、证据和 Citation 策略 | KnowledgeStore + KOS Fact Snapshot |
| Pipeline | 选择文档 Profile 和知识产物，拖拽、连接、编辑、删除算子，样本试跑后发布版本 | 业务资源 + Operator Registry |
| 可检索知识分支 | `document.chunk@1 → sink.knowledge-rag@1`，发布可重建检索投影 | DocumentVersion + Chunk + Span + ACL + Citation |
| 结构化知识分支 | 语义单元抽取、KOS 对齐、CandidateGate 路由，并由 CandidateSink 形成 KnowledgeCandidateBatch；禁止正式 Object 写入 | Normalized Document + KOS Release |
| Pipeline 详情 | Run 详情、阶段质量、失败重试、历史逐期回填 | PipelineVersion + CorpusSnapshot |

知识发现不再是独立工作台，而是知识项目的对话能力。检索知识与结构化知识共用文档解析底座，但不混淆治理等级：已批准 DocumentVersion 的 Chunk 在文档准入、版本、ACL 和 Citation 完整后即可形成检索投影，不需要逐 Chunk 人工审核；对象、关系、事实、Logic 和 Action 候选必须在当前 Release 中确认。解析、Chunk 和检索质量在具体 Run 内查看；语义冲突只从具体候选进入裁决详情。

#### 业务构建 (`business-logic.html` / `business-logic-builder.html` / `capability-orchestration.html` / `capability-evaluation.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| Logic 目录 | 浏览既有 LogicDef、Repository 路径、Intent、函数接口、实现版本和状态；新建时先声明名称、Intent、命名空间、存放目录与起始模板 | LogicDef Repository + LogicImplementation Index |
| 业务逻辑 | 以文件化 Logic Function 管理一等 Intent、Inputs、有序固定 Blocks 与 Output；支持 Preview、Debugger、Bulk Test、面向 Intent 的 Evals、Runs、Versions 和 Publish | LogicDef + LogicImplementation Revision |
| Use LLM Block | 完整 Agent 型 Block；内部配置 System / Task Prompt、Tools、Model、Prompting Strategy、Output Type、Structured Mode 与 Validators，并支持从 Logic Intent 生成/对齐 Prompt | KOS / Knowledge Release / Resource refs |
| 业务编排入口 | 仅在需要人工任务、等待事件、跨 Logic / 服务或长事务时使用；支持空白编排、可选 PRD 草案和复制已有流程 | 可选 PRD Revision + 已发布资产目录 |
| 业务编排 | 以 ServiceGraph 组织输入事件、Logic、服务、人工任务、条件、等待、Action 与输出；节点自由拖动，输出端口连接输入端口，条件提供“是 / 否”分支并可汇合；支持编辑、删除、IO 校验、单步调试、版本 Diff 和 AI 建议 | ServiceGraph + KOS / Logic / Action / resource refs |
| 运行边界 | 从 Logic 接口和 ServiceGraph 推导 KOS Object、权限、副作用、人工门禁和 API / MCP / Skill / 工具依赖；作为发布制品冻结，不做前置填写页面 | ServiceContract Revision |
| 调试抽屉 | 运行时追踪和单步调试 | SkillRunTrace |
| Eval 评测 | 冻结同一 EvalSet / Dataset Snapshot，对生产基线、候选与历史版本生成准确率、性能、成本和安全对比报告 | EvalSet + Orchestration Versions + Eval Runs |
| 业务服务发布 | Eval 无回归后锁定 PRD、编排、数据集、评测集和报告，发布 Business Service / Capability Release | Release Proposal |

业务逻辑页面必须遵守以下交互边界：

1. 进入设计器前先经过 Logic 目录；创建 LogicDef 时必须填写名称、用途、命名空间和 Repository 存放路径。`LogicDef` 与 `LogicImplementation Revision` 分离，Save 生成新实现版本，Publish 激活指定版本。
2. Function Inputs 声明 Variable、Type、Required 和 Description；Function Output 声明返回变量、类型、来源与说明。
3. Add a block 只提供平台固定类型：Use LLM、Semantic Search、Control Flow、Ontology；不允许用户声明 Block 类型，也不使用自由拖线画布。
   每条有序链只在末尾显示一个 Add Block 工具栏；根链、Conditional 的 THEN / ELSE、Loop body 分别拥有自己的末尾入口，中间 Block 之间不重复显示。
4. Use LLM 是完整 Agent 型 Block，必须包含 Description、System Prompt、Task Prompt、Tools、Model、Prompting Strategy、Output Type、Structured Output Mode 与 Validators。
5. Prompt 通过 `/变量`引用 Function Input 或前序 Block Output；辅助 Block 通过显式输出变量加入相同顺序链。
6. OAG/RAG、Function、API、MCP、Skill 作为 Tools 加载。OAG 必须选择 Ontology Release、Object Type、允许读取的属性、返回上限和关系深度；未选择属性不得进入 LLM 上下文。
7. 独立 Ontology Block 是确定性只读预查询：在 LLM 前按 Object、属性、Filter、Limit 形成 ObjectSet 输出，可被多个后续 Block 复用；OAG Tool 则只供单个 Use LLM 在运行时按需调用。二者不得混为一个空白“Ontology context”。
8. 右侧工作台包含 Config、Preview、Bulk Test、Evals、Runs、Versions、Usage。Preview 成功后打开逐 Block Debugger 与 Trace。
9. Evals 从当前 Inputs、Output、Prompt 和 Validators 自动选择 Evaluator 并生成测试用例；只展示结构化选择依据，不暴露原始思维链。
10. AI Logic 只形成业务判断，不直接写入正式 Object。ActionDef、Policy、人工门禁和外部副作用由业务编排负责。
11. 每个 Block 可以单独折叠或展开；编辑器顶栏提供“全部折叠 / 全部展开”，并递归作用于条件分支和循环体内的 Block。
12. Conditional 的 Case 默认不内嵌缩小版 Block 泳道。每个 Case 可以二选一：直接返回一个上游变量，或 `Define a path`。Path 是只在该 Case 命中时执行的局部 Logic 子链，点击后在 Conditional 内进入全宽聚焦编辑；返回主视图时仅显示 Block 数量和 Path Return 摘要。Path 内部变量不得直接成为 Function Output，只有 Path Return 经 Conditional 收敛后对外可见。

业务编排页面必须遵守以下交互边界：

1. 步骤库只提供平台已实现的 ServiceNode 类型，不能在画布中声明新的节点类型。
2. Logic 节点只选择 `LogicDef / LogicImplementation` 版本；Prompt、Ontology 查询与 LLM Tool 配置回到业务逻辑页面维护。
3. 条件节点只使用受控表达式读取输入、Object 属性或 Logic 输出；“是 / 否”分别连接后续步骤，不能把两条路径伪装成线性列表。
4. 人工任务声明责任角色、完成要求与超时；等待节点声明 Object Event 与超时策略；二者都能挂起并恢复流程实例。
5. Action 节点必须绑定 `ActionDef + Policy`，高风险副作用必须有人工作业门禁。调试只生成 Action 沙箱提案。
6. 节点详情和调试器共享按需右侧抽屉，默认关闭，不永久遮挡或切割画布。
7. 发布门禁从 ServiceGraph 自动推导输入输出、KOS Object、权限、副作用、人工门禁及 API / MCP / Skill / Tool 依赖，不要求用户提前填写技术契约。

#### 解决方案 (`model-pack-loading.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| 方案目录 | 从 cognitive-solutions 声明中发现方案 | solution.yaml |
| 依赖解析 | 领域锁 + 能力/工具依赖解析 | domains.lock.yaml |
| 环境启用 | 按环境激活指定版本 | 环境配置 |
| 版本回退 | 一键回退到上一版本 | 版本历史 |
| 升级计划 | 版本差异比对和影响分析 | release diff |

### 4.3 数字推演

| 核心功能 | 说明 |
|---|---|
| 场景库 | 管理场景资产、版本、领域依赖和运行统计 |
| 场景图 | 用对象角色、关系、Logic、流程与治理边界定义跨领域 Vertex Graph |
| 推演实验 | 从不可变场景图快照创建基线与分支；对话和孪生仿真均为实验运行模式 |
| 结果归因 | 比较基线与分支，分别展示确定性贡献、解释主张、证据和风险 |
| 验证校准 | 历史回放、命中评估、偏差分类、参数比较和修订 Proposal |

---

## 5. 原型说明

### 5.1 页面索引

| 一级入口 | 页面文件 | 规格文档 | 核心产物 |
|---|---|---|---|
| 知识中心 | `knowledge-center.html` | — | Wiki、知识文档和来源证据 |
| 规则中心 | `rule-center.html` | — | Logic、Policy、Action、业务服务 |
| 经验中心 | `experience-center.html` | — | 个人经验、团队实践、方案候选 |
| 业务资源 | `data-context.html` | `metadata-base-spec.md` | 资源注册、连接、采集状态 |
| 企业本体 | `glossary.html` / `business-map-data-standard.html` / `business-map-entity.html` / `business-map-relation.html` / `business-map-logic.html` / `business-map-action.html` / `object-view.html` / `instance-graph.html` / `permission-governance.html` | `domain-modeling-spec.md` | 术语与数据标准、EntityDef / RelationDef Schema、Logic / Action、对象实例、事实快照与授权治理；领域是治理边界字段 |
| 知识工程 | `ai-workbench.html` / `knowledge-into-graph.html` | `ai-workbench-spec.md` / `knowledge-into-graph-spec.md` | 知识项目、当前 Release、内嵌检索服务与 Pipeline |
| 业务构建 | `business-logic-builder.html` / `capability-orchestration.html` / `capability-evaluation.html` | `capability-orchestration-spec.md` | 业务 Logic、业务编排、Eval 报告与业务服务 |
| 解决方案 | `model-pack-loading.html` | `model-pack-loading-spec.md` | 方案目录、环境启用、回退 |
| 数字推演 | `rehearsal-scenarios.html` / `scenario-graph.html` / `task-workspace.html` / `attribution-results.html` / `rehearsal-calibration.html` | — | 场景资产、场景图、实验分支、归因图和校准 Proposal |

### 5.2 导航结构

```
┌─────────────────────────────────────────────────────┐
│ 顶栏：产品 Logo | 全局搜索 | 通知 | 用户头像       │
├───────────┬─────────────────────────────────────────┤
│ 左侧导航  │ 工作区内容                              │
│ 176px     │                                         │
│           │ 资产中心                                │
│ 知识中心  │ 页面标题 + 当前项目 / Release 上下文     │
│ 规则中心  │                                         │
│ 经验中心  │ 知识项目：对话 + Release 状态面板        │
│           │ Pipeline：目录 + 按需全页设计器          │
│ 智能工作台│                                         │
│ 业务资源  │ 页面内部只保留同一能力的视图和抽屉       │
│ 知识工程  │                                         │
│  知识项目 │                                         │
│  Pipeline │                                         │
│ 企业本体 │                                         │
│ 业务构建  │                                         │
│ 解决方案  │                                         │
│ 数字推演  │                                         │
└───────────┴─────────────────────────────────────────┘
```

企业本体二级目录固定按以下顺序排列：术语管理、数据标准、对象定义、关系定义、逻辑定义、行动定义、对象浏览、事实图谱、权限治理。九个入口全部使用四字中文；分类管理和领域治理归入术语管理的页内纵向工作区。对象浏览与事实图谱是独立入口，不使用对象定义的属性列表代替。

页面内容区不得再用顶部横向 Tab 复制这九项功能。一个功能包含多个持续工作区时使用内容区左侧的纵向工作区导航；列表/画布、全部/我的、时间粒度和布局模式等局部选择可以使用工具栏分段控件、筛选器或菜单，但不得伪装成功能导航。

FDE 侧边栏底部有"切换到终端用户工作台"入口。终端用户只看到数字推演入口。

### 5.3 关键页面交互流

**企业本体 — 领域发布流程**

```
选择领域 → 查看 objects/relations/logic → 编辑（draft 状态）
→ 运行 validate.rb 验证 → 创建 release draft → 设置 version/guarantees
→ 确认发布 → 生成不可变 release → 通知消费方更新 lock
```

**企业本体 — 对象定义、探索与事实治理分流**

```
创建对象 → 业务边界 + 自治判断 + 最小主身份 → 生成 Experimental 草稿
对象定义 → 对象边界 → 身份契约 → 属性定义 → 联邦绑定 → 对象视图 → 消费投影 → 发布检查 → 冻结 Schema Revision
关系定义 → 编辑 RelationDef、端点、基数和时间语义 → 校验并随 KOS Release 发布
对象浏览 → 搜索已发布对象类型或实例 → 类型探索 → 实例详情 → 保存探索
事实图谱 → 选择 Release / Snapshot → 查看事实网络、证据、差异与变更记录
权限治理 → 选择授权快照 / Policy Revision → 检查对象、属性和行级权限 → 发布授权修订
```

对象定义中的对象行主点击目标必须是 `entity-workbench.html`，用于编辑 EntityDef Schema；“浏览实例”使用独立操作进入对象浏览。工作台用纵向流程组织七项对象契约，界面继续称“属性”，底层映射为 `FeatureDef`。关系、Logic、Action 使用独立目录和创建页，不作为对象定义的顶部 Tab，也不在对象工作台内重复编辑；这里只展示不可变引用和发布影响。实例详情不得以属性定义列表作为首屏，避免用户误判仍停留在对象定义。

每项属性至少声明 `type/modality`、`cardinality`、`temporality`、`carrier`、`supply` 与消费用途。`ref/query` 属性必须引用 `StorageBindingDef`；绑定只包含逻辑 Connector、非敏感 Locator、Freshness、Consistency 与 Capabilities，部署地址和凭据由运行环境解析。对象视图声明角色、任务、属性集合和完整性要求。图谱投影禁止直接携带原始时序、文档正文、图片音视频或向量，只接收稳定身份、关系、当前摘要及经确认的物化事实。

**知识工程 — 知识项目与 Pipeline 闭环**

```
建立知识项目 → 对话确认来源、KOS Slice 与本次 Release
→ 选择或创建 Pipeline → 样本试跑 → 正式 Run
├─ 已批准文档：Chunk + Span + ACL + Citation → 项目检索投影
└─ 结构化候选：Schema 抽取 + KOS 对齐 → CandidateSink → 项目待确认卡片
   → 查看证据 / 修改 / 确认 / 排除
   → 发布不可变 KnowledgeRelease
   → 项目检索服务激活新 Release → 知识中心消费
```

**月度监测编排 — 10 步流程**

```
trigger: 收到已批准来源文件
→ [Pipeline] 抽取候选 → [CandidateSink] 输出候选批次
→ [Knowledge Project] 方法变化检测 → [Human] 数据管家审核事实
→ [Action + Policy] 提交已确认事实
→ [Deterministic] 组装 release draft → [Procedure] 执行分析 SOP
→ [LLM Guarded] 撰写报告 → [Human] 报告审核
→ [Write] 发布 release → [Write] 发布报告
```

### 5.4 UX 设计原则

1. **列表必须分页** — 默认每页 10 条，可选 10/20/30。服务端分页，请求携带 page/page_size/筛选/排序
2. **导航唯一** — 左侧栏唯一承载功能级导航；页面标题、上下文与操作紧凑排列，不出现功能级顶部横向 Tab
3. **分页可交互** — 搜索/筛选/新增后重新计算并回到第一页，翻页保留筛选条件
4. **工作区纵向** — 当前功能有多个持续工作区时使用纵向导航；局部模式仅使用工具栏分段控件、筛选器或菜单

---

## 6. 权限模型

### 6.1 双轴权限架构

| 轴 | 控制范围 | 实现层 |
|---|---|---|
| OAG PermissionScope | 控制谁能看到非 active 状态的本体（draft/deprecated） | OAG 查询层 |
| Data Permission | 控制哪些数据行会返回（行级过滤） | OAG 查询层 |

两轴在 OAG 查询层叠加执行 — 这是所有读操作的单一控制点。前端无法绕过。

### 6.2 Keycloak 角色映射

| 平台角色 | Keycloak Role | 权限范围 |
|---|---|---|
| 业务方 | `ROLE_USER` | 读取 active 本体 + 自身数据行 |
| FDE | `ROLE_DESIGN_USER` | 读写 declared 本体 + 全部工作台操作 |
| DataArchitect | `ROLE_DATA_ARCHITECT` | 审批本体结构变更 + 血缘审计 |
| Reviewer | `ROLE_REVIEWER` | 裁决 fact quality_state |
| DataOps | `ROLE_DATA_OPS` | 源头配置 + 采集监控 |
| ModelOwner | `ROLE_DESIGN_USER` | 模型/Skill 能力注册 |

### 6.3 Permission Axis 声明

在本体属性定义上声明权限轴：

```yaml
IncomingDocument:
  properties:
    承办科室:
      type: string
      permission_axis:
        claim: org_unit          # Keycloak token claim key
        match: equals            # equals / in / prefix
        on_missing: deny         # fail-closed
```

- 多轴 AND 叠加 — 一个实体上声明多个 axis 时，全部必须满足
- 权限轴在 model pack 继承中自动传递 — 应用不能禁用继承的轴
- 过滤绑定到"读取实体"，不是"显示字段" — 即使前端隐藏字段，过滤仍生效

### 6.4 数据写入权限

| 资产类型 | 写入规则 |
|---|---|
| `declared` 定义（FDE 构建） | FDE 可直接编辑回写（FDE 是 pack 权威） |
| `learned` 定义（飞轮发现） | 只读 + 候选提案 → 治理审批 → 模块执行 |
| L1 事实 | 只能通过 TrustGate 写入（Candidate → 审核 → Registry） |
| L6 投影 | 投影引擎自动同步，不接受外部写入 |

### 6.5 Fail-Closed 语义

当必需 claim 缺失时，查询返回空结果 + 显式错误：

```json
{
  "code": "permission_axis_unsatisfied",
  "missing_claim": "org_unit",
  "entity_type": "IncomingDocument",
  "hint": "token 缺少 org_unit claim，无法满足数据权限过滤"
}
```

明确区分"没有权限"和"没有数据"— 前端据此显示不同提示。

### 6.6 角色 × 页面访问矩阵

| 页面 | 业务方 | FDE | DataArchitect | Reviewer | DataOps | ModelOwner |
|---|---|---|---|---|---|---|
| 数字推演 | ✓ 使用 | ✓ 配置 | — | — | — | — |
| 知识中心 | ✓ 读 | ✓ 读+提取 | ✓ 读 | ✓ 读 | ✓ 读 | ✓ 读 |
| 规则中心 | ✓ 读 | ✓ 读 | ✓ 读 | ✓ 读 | ✓ 读 | ✓ 读 |
| 经验中心 | ✓ 读写(自己) | ✓ 读写 | — | — | — | — |
| 业务资源 | — | ✓ 配置 | — | — | ✓ 操作 | — |
| 企业本体 | — | ✓ 编辑 | ✓ 审批 | — | — | — |
| 知识工程 | — | ✓ 项目与 Pipeline | ✓ KOS Slice 审批 | ✓ 候选确认 | ✓ Run 运维 | — |
| 业务构建 | — | ✓ 构建/评测 | — | — | — | ✓ 注册 |
| 解决方案 | ✓ 查看 | ✓ 启用/回退 | — | — | — | — |
| 治理总览 | — | ✓ | ✓ | ✓ | ✓ | — |

---

## 附录：术语表

| 术语 | 定义 |
|---|---|
| 本体 (Ontology) | 领域的形式化语义定义，包括对象、关系、Logic、Policy、Action |
| KOS | Knowledge Organization System，知识组织体系 |
| Logic | 确定性计算规则（expression/decision_table/pipeline 三种形式） |
| Policy | 治理约束，声明什么被禁止或必须满足 |
| Action | 状态变迁操作，有触发条件和前置条件 |
| Capability | 可复用的平台级能力，跨方案边界 |
| Domain Release | 领域的不可变版本快照，消费方通过契约锁定 |
| Semantic Contract | 语义契约，声明领域对外导出哪些资产 |
| domains.lock | 方案级锁文件，锁定依赖的领域版本 + SHA 摘要 |
| TrustGate | 事实入库网关，执行身份解析、冲突检测和质量判定 |
| OAG | Ontology-Aware Gateway，本体感知查询网关 |
| FDE | Field Delivery Engineer，交付工程师 |
| LUI | Language User Interface，对话式用户界面 |
| Claw | 平台的 Agent 运行时（灵魂包 + 工具 + 技能） |
| OSDK | Ontology SDK，本体开发工具包 |
| cognitive-solutions | 声明式知识方案仓库（Domain + Solution + Script + Test） |
