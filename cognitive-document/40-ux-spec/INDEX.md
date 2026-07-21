# Cognitive UX 索引

> 当前产品信息架构以 [PRODUCT-UX-MAP.md](PRODUCT-UX-MAP.md) 为唯一基线。<br>
> 一级导航固定为三个资产中心与六个智能工作台；每个中心在同一左侧栏展开稳定的二级能力目录。横向 Tab 只表达能力内部视图或状态，旧任务分组只用于追踪历史，不再定义产品结构。

# Task Packs

Task Pack replaces legacy inbox / action-ledger startup flow. Agents read this index first, then only the assigned task pack.

## 目录结构

```
cognitive-center/
  {slug}.html          — HTML UX page
  {slug}-spec.md       — 规格文档
T-xxx-slug/
  evidence.md          — 实现证据（如有）
```

## 产品结构（资产中心与智能工作台）

```
资产中心                         智能工作台
├─ 知识中心：知识与证据          ├─ 业务资源：接入、盘点与治理
├─ 规则中心：可执行资产          ├─ 知识工程：对话确权与 Pipeline
└─ 经验中心：实践与方案          ├─ 企业本体：知识组织与持续演进
                                 ├─ 业务构建：业务逻辑、业务编排、Eval 与服务发布
                                 ├─ 解决方案：行业方案目录与环境启用
                                 └─ 数字推演：场景与仿真

知识中心
  Wiki 知识、知识文库、来源与血缘。内容可以检索和引用，但不能直接执行。

规则中心
  已发布 Logic、Policy、Action、业务服务的正式货架，管理版本、依赖、验证证据、上架与下架。

经验中心
  个人经验、团队实践和解决方案。未经知识工程与规则形式化，不进入受控执行。

业务资源
  管理数据、API、MCP、工具和 Skill 等技术资源，为知识工程与数字推演提供受控调用能力。

企业本体
  二级目录为术语、分类、对象与关系、对象与事实、Logic / Policy、Action。以领域作为语义所有权和发布边界，在领域内共同组织对象、关系、Logic、Policy、Action 与事实 Schema；跨领域通过语义契约和链接交换。对象与关系负责 EntityDef / RelationDef Schema 定义治理；对象与事实统一承载对象类型与已发布实例检索、实例详情、事实图谱、证据与变更治理。

知识工程
  只保留知识项目与 Pipeline 两个入口。知识发现降为项目内对话能力；项目绑定 KOS Slice、来源和当前 Release，Pipeline 批量生产检索知识与结构化候选，Run、质量、冲突、审核和回填均回到具体项目或 Pipeline。

业务构建
  默认先进入业务逻辑目录，查看已有 LogicDef、存放位置和实现版本；新建时先声明名称、用途、命名空间与 Repository 路径，再用类型化 Inputs、有序 Blocks 和 Output 定义判断。只有需要人工任务、等待事件或跨 Logic / 服务运行时才进入业务编排；PRD 是可选草案来源，不是前置门槛。

解决方案
  从 `cognitive-solutions` 声明目录发现累计形成的行业方案；解析领域、Pipeline、Skill、MCP 与工具依赖，按环境启用、升级和回退，不通过上传导入。

数字推演
  今天：LUI + 卡片 → 对话式走场景 → 显性呈现角色、事实、规则、分支与后果
  明天：数字孪生 → 自动生成实验 → 批量仿真 → 比较归因与持续校准
  验证、Trace、模型装载与运行反馈作为推演底座，不再单独构成一级中心。

六个工作台会读取三个资产中心，并把本体、治理、编排和推演反馈持续回写到相应环节。
```

### 页面入口

| 一级入口 | 页面 | 核心产物 |
|---|---|---|
| 知识中心 | `knowledge-center.html` | Wiki、知识文档和来源证据 |
| 规则中心 | `rule-center.html` | Logic、Policy、Action 与业务服务 |
| 经验中心 | `experience-center.html` | 个人经验、团队实践和解决方案候选 |
| 业务资源 | `data-context.html` | 数据、API、MCP、工具和 Skill 资源及其连接、权限与运行状态 |
| 企业本体 | `business-map-entity.html` / `object-view.html` / `instance-graph.html` | Schema 定义治理、对象与事实探索、Logic / Policy / Action、事实快照与证据；领域作为资产的治理边界字段 |
| 知识工程 | `ai-workbench.html` / `knowledge-into-graph.html` | 知识项目、当前 Release、内嵌检索服务与 Pipeline |
| 业务构建 | `business-logic.html` / `business-logic-builder.html` / `capability-orchestration.html?view=list` / `capability-evaluation.html` | 带一等 Intent 的 Logic 目录、业务 Logic、跨步骤编排、多版本 Eval 报告与业务服务 |
| 解决方案 | `model-pack-loading.html` | 声明式方案目录、依赖锁、环境启用与回退 |
| 数字推演 | `task-workspace.html` | 场景、角色、变量、推演分支、仿真实验与结果归因 |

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
| T-040 任务空间 | `task-workspace-spec.md`（待建） | `task-workspace.html` | — | draft |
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

- 一个页面 = `{slug}.html` + `{slug}-spec.md`，统一放 `cognitive-center/`。
- Evidence 保留在 `T-xxx-slug/` 目录。
- 开发启动只读 `INDEX.md` + 对应 `{slug}-spec.md`。
- Legacy 文件仅存档。
