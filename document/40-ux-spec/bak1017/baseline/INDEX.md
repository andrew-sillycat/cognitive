# Cognitive UX 索引

> 当前产品信息架构以 [PRODUCT-UX-MAP-V2.md](PRODUCT-UX-MAP-V2.md) 为唯一基线(2026-10-08 起)。<br>
> 一级导航分三组：工作（我的工作/验证推演/交付管理）+ 企业资产（企业本体/资源网关）+ 外部资产（资产市场），外加系统设置；导航最多三层，第三层仅为当前实例的稳定分段。旧 V1 基线([PRODUCT-UX-MAP.md](PRODUCT-UX-MAP.md),三资产中心+六工作台)已退役,仅作历史参考。
>
> **待批准草案（2026-10-16）**：[对话优先 UX 套件](spec/conversation-first/README.md)，交互原型 [conversation-shell.html](conversation-shell.html)。产品不再有 FDE 工作台，只有一个对话外壳；平台以能力、卡片和推演的形式被使用，已有页面降为嵌入页。批准后取代 V2 的 §2.1、§2.5、§2.6、§3 和 §8 第 1 条；批准前 V2 仍为基线。

# Task Packs

Task Pack replaces legacy inbox / action-ledger startup flow. Agents read this index first, then only the assigned task pack.

## 目录结构

```
40-ux-spec/
  {slug}.html          — HTML UX page
  spec/
    {slug}-spec.md     — UX 规格与跨页面设计决策
  T-xxx-slug/
    evidence.md        — 实现证据（如有）
```

## 产品结构（资产中心与智能工作台）

```
资产中心                         智能工作台
├─ 知识中心：知识与证据          ├─ 业务资源：接入、盘点与治理
├─ 规则中心：可执行资产          ├─ 知识工程：对话确权与 Pipeline
└─ 经验中心：实践与方案          ├─ 企业本体：知识组织与持续演进
                                 ├─ 业务设计：业务逻辑与场景推演
                                 └─ 解决方案：行业方案目录与环境启用

知识中心
  Wiki 知识、知识文库、来源与血缘。内容可以检索和引用，但不能直接执行。

规则中心
  已发布 Logic、Policy、Action、业务服务的正式货架，管理版本、依赖、验证证据、上架与下架。

经验中心
  个人经验、团队实践和解决方案。未经知识工程与规则形式化，不进入受控执行。

业务资源
  管理数据、API、MCP、工具和 Skill 等技术资源，为知识工程与场景推演提供受控调用能力。
  跨层对象、接口与真实性约束见 `business-resource-capability-spec.md`；内容型资源的六阶段门禁见 `business-resource-lifecycle-spec.md`。

企业本体
  左侧只保留 AI 辅助设计、定义库、对象浏览、事实图谱、权限治理五个稳定入口。AI 辅助设计从业务问题与设计依据形成可审阅 Design ChangeSet，只产生 Proposal；定义库统一管理术语、数据标准、对象、关系、Logic 与 Action 六类可发布定义，以类型筛选进入各自的确定性编辑器。术语内部保留“术语目录 / 治理待办 / 术语设置”三个任务 Tab，编码字典归入数据标准的码表。对象浏览读取已发布对象与实例，事实图谱观察事实网络，权限治理冻结授权范围与审计证据。
  对象的多模态与联邦数据访问统一遵循 [对象联邦建模 UX 改造方案](spec/object-federation-ux-refactor-spec.md)：查询视图归业务资源，对象定义只维护身份、属性与映射，对象浏览负责按权限组合，事实图谱只保存稳定语义投影。

知识工程
  只保留知识项目与 Pipeline 两个入口。知识发现降为项目内对话能力；项目绑定 KOS Slice、来源和当前 Release，Pipeline 批量生产检索知识与结构化候选，Run、质量、冲突、审核和回填均回到具体项目或 Pipeline。

业务设计
  默认进入业务逻辑目录，查看已有 LogicDef、存放位置和实现版本；新建时声明名称、用途、命名空间与 Repository 路径，再用类型化 Inputs、有序 Blocks 和 Output 定义判断。Logic 的测试与 Eval 保留在具体 Logic 工作区。
  场景推演以 Vertex 组织局部分析世界，始终关闭生产副作用。流程编排、人工任务、等待事件和长事务暂不进入当前产品，待 Workflow 或 Agent Runtime 底座明确后再设计。

解决方案
  从 `cognitive-solutions` 声明目录发现累计形成的行业方案；解析领域、Pipeline、Skill、MCP 与工具依赖，按环境启用、升级和回退，不通过上传导入。

场景推演
  “场景”是业务设计的一个二级入口。场景列表管理可复用的 Vertex 定义；进入详情后按“概览 → 设计 → 发布 → 推演 → 复盘”流转。推演从不可变 VertexRevision 创建独立 Experiment，复盘把当时结果与后来实际对照并形成改进 Proposal。孪生仿真只是 Experiment 的可选执行器。

五个工作台会读取三个资产中心，并把本体、治理、编排和推演反馈持续回写到相应环节。
```

### 页面入口

| 一级入口 | 页面 | 核心产物 |
|---|---|---|
| 知识中心 | `knowledge-center.html` | Wiki、知识文档和来源证据 |
| 规则中心 | `rule-center.html` | Logic、Policy、Action 与业务服务 |
| 经验中心 | `experience-center.html` | 个人经验、团队实践和解决方案候选 |
| 业务资源 | `data-context.html` | 数据、API、MCP、工具和 Skill 资源及其连接、权限与运行状态 |
| 企业本体 | `ontology-ai-design.html` / `ontology-definition-library.html` / `object-view.html` / `instance-graph.html` / `permission-governance.html` | AI 设计会话和 ChangeSet、六类定义的统一目录与确定性编辑器、对象实例浏览、事实快照和授权治理 |
| 知识工程 | `ai-workbench.html` / `knowledge-into-graph.html` | 知识项目、当前 Release、内嵌检索服务与 Pipeline |
| 业务设计 | `business-logic.html` / `business-logic-builder.html` / `rehearsal-scenarios.html` / `scenario-graph.html` / `task-workspace.html` / `rehearsal-calibration.html` | 业务 Logic、Logic Eval、场景 Vertex、实验与复盘 |
| 解决方案 | `model-pack-loading.html` | 声明式方案目录、依赖锁、环境启用与回退 |

## 历史任务索引（不作为产品导航）

以下任务名称保留用于查找既有规格与证据，其中“认知世界 / 源域 / 探索世界 / AI 熔炉坊”等标题均为旧项目分类，不得继续出现在全局导航或新页面的信息架构中。

### Cognitive 孪生

| Task | 规格 | Mock | Evidence | Status |
|------|------|------|----------|--------|
| T-003 Cognitive 孪生首页 | `business-twin-home-spec.md` | `cognitive.html` | - | draft |
| T-025 解决方案目录 | `model-pack-loading-spec.md` | `model-pack-loading.html` | — | draft |

### 认知世界

| Task | 规格 | Mock | Evidence | Status |
|------|------|------|----------|--------|
| T-001 对象工作台 | `active/cognitive-center/entity-workbench-spec.md` | `active/T-001-entity-workbench/mock.html` | `active/T-001-entity-workbench/evidence.md` | ready |
| T-005 业务版图 | `business-map-spec.md` | ~~`business-map.html`~~ retired | — | retired |
| T-005A 业务版图 · 对象 | `business-map-entity-spec.md` | `business-map-entity.html` | — | draft |
| T-005B 业务版图 · 关系 | `business-map-relation-spec.md` | `business-map-relation.html` | — | draft |
| T-005C 业务版图 · 逻辑 | `business-map-logic-spec.md` | `business-map-logic.html` | — | draft |
| T-005D 业务版图 · 行动 | `business-map-action-spec.md` | `business-map-action.html` | — | draft |
| T-005E 业务版图 · 术语 | `business-map-term-spec.md` | ~~`business-map-term.html`~~ retired | — | retired |
| T-005F 业务版图 · 业务能力 | `business-map-capability-spec.md` | `business-map-capability.html` | — | draft |
| T-009 业务场景 | `business-scenarios-spec.md`（待建） | `business-scenarios.html` | — | draft |
| T-008 实例工作台 | `instance-workbench-spec.md` | — | — | draft |
| T-006 专家经验 | `expert-knowledge-spec.md` | — | — | draft |
| T-010 知识溯源 | `knowledge-lineage-spec.md` | `knowledge-lineage.html` | — | draft |
| T-004 本体中枢 | `metamodel-base-spec.md` | `metamodel-base.html` | — | draft |
| T-040 领域边界与跨域引用 | `domain-modeling-spec.md` | `business-map-entity.html` | `domain-modeling.html` 仅兼容跳转 | active |
| T-031 旧知识工程待办 | `knowledge-governance-spec.md` | `knowledge-governance.html` 仅兼容跳转 | — | retired |
| T-032 知识演进 | `knowledge-pipeline-spec.md` | `knowledge-pipeline.html` | — | draft |
| T-033 知识包 | `knowledge-pack-spec.md`（待建） | `knowledge-pack.html` | — | draft |

### 源域

| Task | 规格 | Mock | Evidence | Status |
|------|------|------|----------|--------|
| T-007 数据供给 | `metadata-base-spec.md` | `metadata-base.html` | — | draft |
| T-026 元数据采集连接器与调度器 | `active/T-026-metadata-connector-scheduler/spec.md` | `active/T-026-metadata-connector-scheduler/mock.html` | `active/T-026-metadata-connector-scheduler/evidence.md` | draft |
| T-027 字段语义标注 → 对象草案生成 | `active/T-027-field-semantics-object-draft/spec.md` | `active/T-027-field-semantics-object-draft/mock.html` | `active/T-027-field-semantics-object-draft/evidence.md` | draft |
| T-029 术语库 Glossary | `active/T-029-source-glossary/spec.md` | `glossary.html` | `active/T-029-source-glossary/evidence.md` | draft |
| T-030 装配画布 Assembly Canvas | `active/T-030-assembly-canvas/spec.md` | `assembly-canvas.html` | `active/T-030-assembly-canvas/evidence.md` | draft |
| T-039 能力库 · 工具/脚本/技能 | `ability-library-spec.md`（待建） | `ability-library.html` | — | draft |
| T-028 作业中心 Job Center | `active/T-028-job-center/spec.md` | `job-center.html` | `active/T-028-job-center/evidence.md` | draft |
| T-021 元数据治理 | `active/T-021-metadata-governance/spec.md` | `metadata-governance.html` | `active/T-021-metadata-governance/evidence.md` | ready |
| T-034 福田文档分拣 · 命名画像与规则路由 | `active/T-034-futian-doc-triage/spec.md` | `active/T-034-futian-doc-triage/mock.html` | — | draft |
| T-037 分类管理 · 职责缺口纠偏 | `active/T-037-classification-logic/spec.md` | `active/T-037-classification-logic/mock.html` | — | draft |
| T-011 智能底座 | `ai-foundation-spec.md` | `ai-foundation.html` | — | draft |
| T-012 推理中心 · 平台能力观测 | `inference-center-spec.md` | `inference-center.html` | `active/T-012-inference-center/evidence.md` | draft |

### 探索世界

| Task | 规格 | Mock | Evidence | Status |
|------|------|------|----------|--------|
| T-015 AI 展览坊 | `ai-exhibition-hall-spec.md` | `ai-exhibition-hall.html` | — | draft |
| T-014 AI 熔炉坊 | `ai-workbench-spec.md` | `ai-workbench.html` | `active/T-014-ai-workbench/evidence.md` | draft |
| T-013 行业包市场 | `model-pack-market-spec.md` | `model-pack-market.html` | `active/T-013-model-pack-market/evidence.md` | draft |

### 工作实施

| Task | 规格 | Mock | Evidence | Status |
|------|------|------|----------|--------|
| T-040 数字推演 | `task-workspace-spec.md`（待建） | `rehearsal-scenarios.html` / `scenario-graph.html` / `task-workspace.html` / `attribution-results.html` / `rehearsal-calibration.html` | — | draft |
| T-041 场景发布 | `scenario-publish-spec.md`（待建） | `scenario-publish.html` | — | draft |

### AI 熔炉坊（FDE 专属）

| Task | 规格 | Mock | Evidence | Status |
|------|------|------|----------|--------|
| T-020 能力运行时 · 能力包生成与AI 展览坊执行 | `active/T-020-capability-runtime/spec.md` | — | — | ready |
| T-014 AI 熔炉坊 · 能力驱动模型 | `ai-workbench-capability-model-spec.md` | `ai-workbench-capability.html` | — | draft |
| T-016 指标卡片 | `metric-card-spec.md` | `bak/metric-card.html` | — | archived |
| （待规划）实体建模 | — | — | — | planned |
| （待规划）关系与逻辑发现 | — | — | — | planned |
| T-022 创建对象 | `object-creation-spec.md` | `object-creation.html` | — | draft |
| T-023 知识加工 Pipeline | `knowledge-into-graph-spec.md` | `knowledge-into-graph.html` | — | active |
| T-024 AI 行动坊 | `capability-orchestration-spec.md` | `capability-orchestration.html` | — | draft |
| T-038 元数据中心·分类AI推荐日报与人工修正 | `active/T-038-metadata-overview-ai-triage/spec.md` | `metadata-catalog.html`(总览) | `active/T-038-metadata-overview-ai-triage/evidence.md` | draft |
| （待规划）模拟验证 | — | — | — | planned |

## Done

- None

## Rules

- 一个页面 = 根目录 `{slug}.html` + `spec/{slug}-spec.md`；新增 UX 规格与跨页面设计决策统一放在 `40-ux-spec/spec/`。
- Evidence 保留在 `T-xxx-slug/` 目录。
- 开发启动只读 `INDEX.md` + 对应 `{slug}-spec.md`。
- 根目录已有 Markdown 规格按 Legacy 处理，后续修改时再迁入 `spec/`，本次不批量搬迁。
