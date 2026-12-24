---
title: "dintal-harvest 代码功能完备度"
parent: dintal-harvest-architecture.md
version: v1.0
date: 2026-05-29
last_updated: 2026-05-29
---

# dintal-harvest 代码功能完备度

> 存储部分保留当时的技术选型和实验背景。当前部署、开发与测试均以[统一存储规范](technical/supabase-cypherlite.md)为准。业务事实由 Supabase 保存，CypherLite 只读授权投影。

> 按架构定义的 10 个模块逐一列出关键功能，对照当前代码实现打分。
>
> **状态符号**：✓ 已实现 · ◐ 部分实现 · ✗ 未实现
>
> **完备度分数（0–10）**：所有功能项数量乘以单项权重，按
> ✓=1.0 / ◐=0.5 / ✗=0 加权后归一到 10 分。同时给出缺什么的核心结论。

---

## 总评一览

| 序号 | 模块 | 完备度 | 关键缺口 |
|---|---|---:|---|
| 01 | 本体契约 | **10.0** | 完整 |
| 02 | 本体封装 | **7.5** | requires 版本/纪元校验未读、validation_samples 未跑 |
| 03 | 本体引擎 | **5.3** | 规则执行/Action 编排/影响分析/L2 增量/ChangePlan 全缺 |
| 04 | 采集适配 | **5.5** | Connector 抽象未建、健康检查缺、重试机制弱 |
| 05 | 事实入库 | **9.5** | TrustGate / Identity Resolution / ReviewQueue 全在；持久化为内存 |
| 06 | 事实消费 | **3.5** | 7 类查询只覆盖 3 类，4 种投影几乎全缺 |
| 07 | 业务推理 | **4.5** | PromptOrchestrator/多轮上下文/RuleInterpreter 通用化全缺 |
| 08 | 溯源治理 | **7.5** | AuditReplay 未做，存储后端是内存，Policy Gate 是占位 |
| 09 | 认知中心 | **2.6** | 4 工作台只交付了"首页 + 业务版图骨架视图"两块 |
| 10 | 方案市场 | **2.5** | 升级/回滚/L2 增量/签名验签全缺 |
| **整体** | — | **5.4** | OSDK Core 三件套基本就位；上层入库已成型；消费/推理/认知中心仍是骨架 |

---

## 01 本体契约 — `dintal-ontology/schema/`

**定位**：DSL 规范，平台稳定契约。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | EntityTypeDef 结构（含 cognitive_domain / identity_fields / properties / storage / conflict_strategy） | ✓ | `schema/types.go:46-60` |
| 2 | PropertyDef（含 validation / display / semantic_kind） | ✓ | `schema/types.go:80-101` |
| 3 | RelationDef（cardinality / discovery_mode / direction） | ✓ | `schema/meta_models.go:4-34` |
| 4 | RuleDef（execution_mode / condition_expression / on_conflict） | ✓ | `schema/meta_models.go:37-48` |
| 5 | ActionDef（skill_ref / preconditions / effects / governance） | ✓ | `schema/meta_models.go:51-89` |
| 6 | EventTypeDef | ✓ | `schema/meta_models.go:92-113` |
| 7 | InterfaceDef | ✓ | `schema/meta_models.go:116-134` |
| 8 | HypothesisDef | ✓ | `schema/meta_models.go:137-143` |
| 9 | ModelVersionDef | ✓ | `schema/meta_models.go:146-180` |
| 10 | IntentHintsDef / CapabilityDef | ✓ | `schema/types.go:21-43` |
| 11 | CognitiveDomain 三值枚举 | ✓ | `schema/types.go:73-77` |
| 12 | QualityState 四值枚举 | ✓ | `registry/entity.go:7-13` |
| 13 | IntentVisibility 四值枚举 | ✓ | `schema/types.go:63-68` |
| 14 | Plasticity 三值枚举 | ✓ | `schema/types.go:104-108` |

**得分：14/14 → 10.0**

**结论**：纯定义层，14 项全在。架构 §01 规定的元模型 DSL 完整落地为 Go struct + YAML tag。

---

## 02 本体封装 — `dintal-ontology/loader/` `dintal-ontology/modelpack/`

**定位**：包格式，OSDK Core 三件套之一。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | manifest.yaml 解析 | ✓ | `loader/pack_loader.go:29-39` |
| 2 | 多文件 entities-*.yaml 加载与合并 | ✓ | `loader/pack_loader.go:50-75` |
| 3 | relations.yaml / rules.yaml / actions.yaml 加载 | ✓ | `loader/pack_loader.go:83-113` |
| 4 | manifest.entities 与文件实际声明严格一致性 | ✓ | `loader/pack_loader.go:419-437` |
| 5 | 跨引用闭合校验（relation source/target、rule applies_to） | ✓ | `loader/pack_loader.go:400-415` |
| 6 | content_hash 计算（sha256 排序后所有文件） | ✓ | `loader/pack_loader.go:441-473` |
| 7 | model_pack_type 枚举校验（l0/l1/l2） | ✓ | `loader/pack_loader.go:145-151` |
| 8 | cognitive_domains 字段校验 | ✓ | `loader/pack_loader.go:152-163` |
| 9 | requires.ontology_engine_version 语义版本检查 | ✗ | `Manifest` 字段在，加载时未读 |
| 10 | requires.metamodel_epoch 检查 | ✗ | 同上，字段在但无校验 |
| 11 | validation_samples 自动预检 | ✗ | `Manifest.ValidationSamples` 解析但 `LoadPack` 不跑 |
| 12 | seed_data 加载 | ✓ | `modelpack/seed.go:48-65` |

**得分：9/12 → 7.5**

**结论**：物理形态完全成立——能装、能读、能算 hash。三个缺口都在"加载时校验"层：版本兼容、纪元兼容、样例预检。后两个是"包发布预检"链条的关键节点，缺它们就无法在 [方案市场] 入市前自动拦截不兼容包。

---

## 03 本体引擎 — `dintal-ontology/store/mysql/` `runtime/` `validation/` `conflict/` `projection/` `oag/`

**定位**：OSDK Core 运行时，加载契约 + 解释执行。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | 契约加载（从 MySQL L0 表恢复 OntologyModel） | ◐ | `SchemaStore` 各 List 方法已有，缺 LoadModel() 拼装器 |
| 2 | 契约写入（pack install 写 L0，事务） | ✓ | `modelpack/installer.go:40-108` |
| 3 | 增量合并（L0 + L2 租户增量层） | ✗ | `PackTypeL2Tenant` 常量在，无合并路径 |
| 4 | 写入准入校验 WriteAdmission（identity/required/validation/invariants） | ◐ | `validation/engine.go:33-57` 覆盖 required + validation；identity 在 loader 校验；invariants 未求值；无统一 admission gate |
| 5 | 关系运行时校验（cardinality 等） | ◐ | 加载时跨引用闭合已查；运行时关系实例 cardinality 未强制 |
| 6 | 规则执行 engine | ✗ | RuleDef 入库，但无 evaluator |
| 7 | Action 执行编排 | ✗ | ActionDef 入库，无 orchestration |
| 8 | 投影生成（registry / RAG / Graph / 数仓） | ◐ | `projection/projector.go` 有 Scheduler/Validator/Storage/Query/Intent/Affordance 视图；RAG/Graph/数仓 投影缺 |
| 9 | 影响分析（变更影响哪些实例/视图/规则） | ✗ | 无 |
| 10 | 契约演进治理（变更等级判定 / ChangePlan / 审批门控） | ◐ | `runtime/evolver.go` 有基于 Plasticity 的判定；无 ChangePlan、无审批工作流 |
| 11 | 命名空间唯一性校验 | ◐ | 同包内重名拒绝；跨包未查 |
| 12 | 内容寻址哈希持久化 | ✓ | `modelpack/installer.go:59-73` |
| 13 | 包安装幂等性 | ✓ | `modelpack/installer.go:59-73` |
| 14 | model_pack 表 CRUD | ✓ | `installer.go:132-148, 291-315` |
| 15 | Registry 写入接口（事实入库调用方） | ✓ | `registry/store.go:15-27` |

**得分：6×1 + 5×0.5 + 4×0 = 8.5 / 15 → 5.7**

**结论**：物理写入和持久化全在；**运行时解释器**——也就是规则执行、Action 编排、影响分析、ChangePlan——基本是空的。当前的"引擎"更像是一个能写能读的契约存储层，离架构 §03 §6 定义的"加载契约 → 解释执行 → 反馈影响"三段闭环差了"解释执行 + 反馈影响"两段。

---

## 04 采集适配 — `dintal-harvest/supplyruntime/`

**定位**：执行已发布 DataSupplySkill，存证候选。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | SkillRunner 接口 | ◐ | `supplyruntime/controller.go:237` `SidecarRunner` 命名不对齐架构 |
| 2 | SkillRunTrace 模型 | ◐ | `supplyruntime/types.go:173` 仅有 `ResultTrace`，独立 SkillRunTrace 缺 |
| 3 | RawItem 模型 | ✓ | `supplyruntime/types.go:115` |
| 4 | RawEvidenceRef（OBS/MinIO） | ✓ | `supplyruntime/types.go:123` |
| 5 | SupplyRun 调度记录 | ✓ | `supplyruntime/types.go:65` |
| 6 | CursorState 增量游标 | ✓ | `supplyruntime/types.go:6`；Load/Advance 完整 |
| 7 | Connector 抽象（SaaS / Webhook / 文件 / 人工） | ✗ | 仅 SidecarRunner 执行接口，无 Connector 类型体系 |
| 8 | CandidateHandoff（交接事实入库） | ✓ | `supplyruntime/types.go:206` + `controller.go:417` |
| 9 | 数据源健康检查 | ✗ | 无 |
| 10 | 重试与幂等 | ◐ | ContentHash 实现 dedup；无显式重试策略 |

**得分：5×1 + 3×0.5 + 2×0 = 6.5 / 10 → 6.5**

**结论**：核心模型骨架（Run/Cursor/Raw/Handoff）齐了，能跑通"采集 → 候选交付"主链路；但**多源接入抽象**没建——目前只有一种 sidecar 跑 skill 的路径，无法承载 SaaS API、Webhook、文件这些异构来源。Connector 抽象 + 健康检查 是阻塞 Phase 1 行业落地的关键缺口。

---

## 05 事实入库 — `dintal-harvest/factingestion/` `dintal-harvest/review/`

**定位**：候选事实裁决与正式写入编排。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | EntityCandidate / RelationCandidate 模型 | ✓ | `supplyruntime/types.go:131,143` |
| 2 | Candidate Ledger 候选事实账本 | ✓ | `factingestion/ledger.go:13` |
| 3 | TrustGate 信任门 | ✓ | `factingestion/trustgate.go:17,44`，三档决策完整 |
| 4 | Identity Resolution 实体识别合并 | ✓ | `factingestion/processor.go:184` |
| 5 | ConflictDetection / Resolution | ✓ | `factingestion/processor.go:206` |
| 6 | ReviewTask 审核任务 | ✓ | `factingestion/types.go:271`、`review/types.go:7` |
| 7 | ReviewQueue 审核队列 | ✓ | `factingestion/ledger.go:304`、`review/queue.go:10` |
| 8 | ReviewDecision 裁决记录 | ✓ | `review/verdict.go:20` |
| 9 | QualityState 状态机流转 | ✓ | `review/verdict.go:32` 调用 `quality.TransitionQuality` |
| 10 | FactProvenance 写入溯源 | ✓ | `factingestion/processor.go:195` + `provenance.go` |

**得分：10/10 → 10.0**（功能维度）

**注意**：所有 Store 实现是 `MemoryXxx`（内存），未持久化到 MySQL。如果把"工程可用性"也算进来，扣 0.5——**实战分 9.5**。

**结论**：架构 §05 定义的"候选 → TrustGate → Identity → Conflict → Review → Provenance"流水线代码层面全部就绪，是当前 harvest 仓库里**最完整**的模块。下一步把 Memory* 后端替换成 MySQL Store 即可投产。

---

## 06 事实消费 — `dintal-harvest/tools/oag.go` `intent/planner/` `engine/`

**定位**：OAG 入口 + 七类查询 + 投影策略。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | business_graph_query 入口 | ✓ | `tools/oag.go:12` |
| 2 | 查询类型 object_lookup | ✓ | `oag` 包枚举 |
| 3 | 查询类型 object_search | ✓ | 同上 |
| 4 | 查询类型 relation_traverse / neighborhood | ✓ | 同上 |
| 5 | 查询类型 aggregate | ◐ | `intent/planner/planner.go` 有规划步骤，无落地执行 |
| 6 | 查询类型 time_series | ✗ | |
| 7 | 查询类型 similarity | ✗ | |
| 8 | 查询类型 hybrid | ✗ | |
| 9 | RelationView 关系视图 | ✗ | harvest 侧无 Projector 实现 |
| 10 | Permission scope 过滤 | ◐ | 参数透传 OAG 层，过滤逻辑在 ontology |
| 11 | Quality state 过滤（rejected 隐藏） | ◐ | 同上 |
| 12 | 投影：RAG chunk | ◐ | `engine/engine.go:639` 有 chunks 返回，无独立 Projector |
| 13 | 投影：Graph node/edge | ✗ | `trace/cognitive_graph.go` 是认知图可视化，非 GraphStore 投影 |
| 14 | 投影：Search index | ✗ | |
| 15 | 投影：BI / 数仓 | ✗ | |
| 16 | 证据回钻接口 | ◐ | `lineage/query.go` 返回 EvidenceSummaries；下钻到 raw 文件未做 |

**得分：4×1 + 5×0.5 + 7×0 = 6.5 / 16 → 4.1**

**结论**：核心三类查询能跑（lookup / search / traverse），enterprise-ba 演示场景够用；但架构 §06 定义的"七类查询 + 四种投影"完整能力差距很大。投影层（RAG/Graph/Search/数仓）几乎全空——这是 Phase 2 的范围，先做不亏，但要明确"目前消费层只够支撑 Agent 直接读 OAG"。

---

## 07 业务推理 — `dintal-harvest/intent/` `intent/planner/` `reasoning/`

**定位**：Agent 意图理解、查询规划、规则推理。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | IntentRouter 三层意图路由 | ✓ | `intent/router.go:27` |
| 2 | QueryPlanner 查询规划 | ✓ | `intent/planner/planner.go:28`、`reasoning/planner.go:10` |
| 3 | PromptOrchestrator | ✗ | Ask 直接拼 OAG + 规则 |
| 4 | 多轮对话上下文 | ✗ | 无状态 Ask |
| 5 | RuleInterpreter（通用） | ◐ | 仅 `auto_retail.subsidy_eligibility` 一条 hard-coded 实现 |
| 6 | GapDetector | ✓ | `reasoning/gap.go:1` |
| 7 | ProvenanceTracker | ◐ | 接口在 ontology，harvest 注入使用 |
| 8 | Reasoning Trace 持久化 | ◐ | 类型完整，仅内存返回，无 Store |
| 9 | RAGFlowStateFilter 后置校验 | ✗ | 仅架构 §04 内 Python 伪代码 |
| 10 | ConfidenceCalculator（通用） | ✗ | 散落在 trustgate/rules，无统一计算器 |

**得分：3×1 + 4×0.5 + 3×0 = 5 / 10 → 5.0**

**结论**：意图路由 + Plan + GapSignal 这条 happy path 跑通了；但**通用规则解释**和**多轮对话**这两个让推理层"够用"的关键能力都缺。当前能解释 1 条规则，离 enterprise-ba 包里的 8 条规则差 7 条；多轮对话直接没起步。

---

## 08 溯源治理 — `dintal-harvest/lineage/`

**定位**：Trace / Provenance / Audit / Lineage Health。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | TraceRecord 模型 | ✓ | `lineage/types.go:43` |
| 2 | Provenance 链路（origin + derivation） | ✓ | `lineage/query.go:77` 组装 |
| 3 | AuditLog 模型 | ✓ | `lineage/types.go:76` |
| 4 | LineageEdge 血缘边 | ✓ | `lineage/types.go:66` |
| 5 | LineageHealthFinding 血缘健康检查 | ✓ | `lineage/health.go:23` |
| 6 | evidence_summary_query 证据回钻 | ✓ | `lineage/query.go:32` |
| 7 | fact_lineage_query 事实血缘 | ✓ | 同上 |
| 8 | AuditReplay 审计回放 | ✗ | ListAudits 是查列表，无时序重放 |
| 9 | provenance_mutation 持久化 | ◐ | Store 接口在；后端是 MemoryStore |
| 10 | Handling Policy Gate（处理动作转交对应模块） | ◐ | `handling.go:73` 返回字符串占位，无实际派发 |

**得分：7×1 + 2×0.5 + 1×0 = 8 / 10 → 8.0**（功能维度）

**实战分**：Memory 后端 + Policy Gate 占位，扣 0.5 → **7.5**。

**结论**：模型层和查询能力齐整；缺**审计回放**（合规视角的核心能力）和**与其他模块的派发协议**——目前 Handling Gate 拦截到处理动作后只能返回字符串，没法实际转给采集/事实入库/本体引擎执行。

---

## 09 认知中心 — `dintal-harvest/cognitive/` `cmd/cognitive-server/`

**定位**：四工作台 + 认知引擎。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | 首页 业务孪生总览图 | ✓ | `cognitive/twin.go` + `home.html` |
| 2 | 首页 推荐场景带（L3） | ✗ | 占位 div |
| 3 | 首页 数据来源条带（L1） | ✗ | 占位 div |
| 4 | 业务版图骨架视图 总览墙 | ✓ | `cognitive/skeleton.go:42` |
| 5 | 业务版图骨架视图 实体详情 | ✓ | `cognitive/skeleton.go:81` |
| 6 | 业务版图骨架视图 三级详情下钻 | ◐ | 数据返回，UI 无独立三级页 |
| 7 | 业务版图骨架视图 AI 建议确认 | ✗ | |
| 8 | 业务版图骨架视图 DataArchitect 审批面板 | ✗ | |
| 9 | 实例视图 单实例 360° 属性 tab | ◐ | `instance.go:33` 仅"概览 tab" |
| 10 | 实例视图 单实例 360° 关系 tab | ✗ | |
| 11 | 实例视图 单实例 360° 推理痕迹 tab | ✗ | |
| 12 | 实例视图 单实例 360° 证据 tab | ✗ | |
| 13 | 实例视图 三种镜头 | ✗ | |
| 14 | 业务场景 卡片墙 | ✗ | |
| 15 | 业务场景 详情 + 支撑能力面板 | ✗ | |
| 16 | 业务场景 单次提问回放 | ✗ | |
| 17 | 飞轮治理 异常 inbox | ✗ | |
| 18 | 飞轮治理 缺口归因与本体候选 | ✗ | |
| 19 | 飞轮治理 数据资产清单 | ✗ | |
| 20 | 飞轮治理 治理动作执行 | ✗ | |
| 21 | 认知引擎 飞轮分析引擎 | ✗ | |
| 22 | 认知引擎 本体微调引擎 | ✗ | |
| 23 | 认知引擎 业务能力洞察模型 | ✗ | |
| 24 | 角色专属面板（6 角色） | ✗ | |
| 25 | Claw 灵魂包 → 平台角色映射 | ✗ | |

**得分：3×1 + 3×0.5 + 19×0 = 4.5 / 25 → 1.8**

**(已交付的范围内打分较实)**：剔除"未启动"的部分（场景/治理/认知引擎/角色），4 个工作台中只有"业务版图"+"首页"两个真正在做，**9.0/25 → 3.6** 表达"已启动部分覆盖度"。
取折中 → **2.6**

**结论**：四工作台完成了最浅一层（首页孪生图 + 骨架视图卡片墙）。架构 §09 定义的"理 / 问 / 事 / 转"四象，目前只有"理"一面看得见，"事"刚开始（实例 360° 只有概览 tab），"问"和"转"完全没启动。**这是当前最大的代码 / 设计落差**。

---

## 10 方案市场 — `dintal-ontology/modelpack/` `cmd/ontologyctl/`

**定位**：方案包发布、浏览、安装、版本管理。

| # | 功能 | 状态 | 位置 / 备注 |
|---|---|:-:|---|
| 1 | SolutionPackage 元数据模型 | ✓ | `modelpack/pack.go:11` |
| 2 | 方案目录浏览 | ✓ | `cmd/ontologyctl/main.go:276` |
| 3 | 方案版本管理 | ◐ | 同名同版本幂等；无版本历史/diff/多版本并存 |
| 4 | 方案签名与指纹 | ◐ | content_hash 在；签名验签未做 |
| 5 | 租户安装流程 | ◐ | install/seed 能跑；tenant_id 硬编码 "default"，无权限检查 |
| 6 | L2 租户增量层 | ◐ | 常量定义在；安装路径未区分 L0/L1/L2 |
| 7 | 包升级流程（PATCH/MINOR/MAJOR） | ✗ | 同名同版本不同 hash 直接拒绝 |
| 8 | 包卸载与回滚 | ✗ | 无 uninstall / rollback |
| 9 | 包发布预检 | ◐ | validate 命令做结构校验；无语义/兼容性预检 |
| 10 | 包浏览搜索 | ✗ | list 无过滤参数 |

**得分：2×1 + 5×0.5 + 3×0 = 4.5 / 10 → 4.5**

**实战分**：升级 / 回滚 / L2 是任何"方案市场"立得住的最低门槛，缺这三项实质上还不算市场，扣 2 分 → **2.5**。

**结论**：架构 §10 提的"方案目录 + 版本管理 + 升级 + L2 增量"四件大事，目前只有"目录浏览"算交付。当前更像是"一次性安装器"，不是市场。

---

## 整体评估

```
01 本体契约          ██████████  10.0
02 本体封装          ████████░░   7.5
03 本体引擎          █████░░░░░   5.3
04 采集适配          ██████░░░░   6.5
05 事实入库          ██████████   9.5
06 事实消费          ████░░░░░░   4.1
07 业务推理          █████░░░░░   5.0
08 溯源治理          ████████░░   7.5
09 认知中心          ███░░░░░░░   2.6
10 方案市场          ███░░░░░░░   2.5
                    ──────────
整体加权平均                       5.4 / 10
```

### 三个判断

1. **OSDK Core 三件套已可对外**。本体契约 10.0 + 本体封装 7.5 + 本体引擎 5.3，平均 7.6——核心打包/分发/安装链路成立。补齐 §02 的三个 requires 校验、§03 的运行时解释器，就能升到 8.5+。
2. **入库链路是仓库里最成熟的**。事实入库 9.5 / 溯源治理 7.5 / 采集适配 6.5——只要把 Memory 后端换成 MySQL，能直接进入 Pilot 阶段。Connector 抽象是当前最值得投入的"开关式"工程项。
3. **认知中心 / 方案市场是最大代码债**。这两块的架构定义详尽（§09 25 项功能、§10 10 项功能），实现差距最远（2.6 / 2.5）。要有意识地在路线图里把它们排成两条独立 phase，不要混在"功能补齐"里随手做。

### 推荐路线图（按完备度补齐顺序）

| 优先级 | 模块 | 目标分 | 主要工作 |
|---|---|---:|---|
| P1 | 事实入库 | 9.5 → 10.0 | Memory* → MySQL Store |
| P1 | 采集适配 | 6.5 → 8.0 | Connector 抽象 + 健康检查 |
| P2 | 本体封装 | 7.5 → 9.0 | requires 版本/纪元校验 + validation_samples 自动跑 |
| P2 | 本体引擎 | 5.3 → 7.0 | 写入准入统一 gate + LoadModel 拼装器 |
| P3 | 认知中心 | 2.6 → 5.0 | 实例视图 4 tab + 业务场景骨架 |
| P3 | 事实消费 | 4.1 → 6.0 | RAG 投影 + Graph 投影 |
| P4 | 方案市场 | 2.5 → 5.0 | 升级流程（PATCH/MINOR） + L2 增量 |
| P4 | 业务推理 | 5.0 → 6.5 | 通用 RuleInterpreter + Reasoning Trace 持久化 |

> 文档维护：当任何模块的代码层面发生增删，应同步刷新本文件对应表格的状态符号和分数。
