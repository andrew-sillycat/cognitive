# Cognitive 知识工程平台 — 产品需求文档 (PRD)

版本：1.0.0 | 日期：2026-07-19 | 产品代号：Dintal Harvest

---

## 1. 产品概述

### 1.1 产品定位

Cognitive 是面向政企客户的**本体驱动知识工程平台**。它将企业的业务知识从碎片化文档、数据和个人经验中提炼为可治理、可执行、可演进的数字资产，并通过 AI 知识发现持续扩充知识存量。

### 1.2 核心能力

**三中心（Asset Centers）**— 受治理的知识资产存储：

| 中心 | 定位 | 内容 |
|---|---|---|
| 知识中心 | 知识与证据 | Wiki、知识文库、来源血缘。可检索和引用，不能直接执行 |
| 规则中心 | 可执行资产 | 已发布的 Logic、Policy、Action、Capability。携带版本、依赖和验证证据 |
| 经验中心 | 实践与方案 | 个人经验、团队实践、解决方案候选。未经形式化不进入受控执行 |

**六工作台（Intelligent Workbenches）**— 行动导向的生产界面：

| 工作台 | 定位 |
|---|---|
| 业务资源 | 数据、API、MCP、工具、Skill 的接入与治理 |
| 知识发现 | 基于本体的 AI 知识增量发现与缺口分析 |
| 企业 KOS | 领域本体建模：对象、关系、Logic、Policy、Action |
| 知识工程 | 候选知识加工：去重、补证、质量、冲突、发布 |
| 业务编排 | 规则和资源装配为可执行流程与 Capability |
| 解决方案 | 声明式行业方案目录：依赖解析、环境启用、回退 |

**数字推演**— 第七工作台（面向终端用户）：
- 今天：对话式场景走查（LUI + 状态卡片），显性呈现角色、事实、规则、分支与后果
- 明天：数字孪生 → 自动生成实验 → 批量仿真 → 比较归因

### 1.3 技术架构分层

| 层级 | 语义 | 核心模块 | 主操作角色 |
|---|---|---|---|
| L1 本体注册 | "理" — 世界应该如何 | 本体契约、封装(OSDK)、引擎、方案市场 | DataArchitect |
| L2 事实治理 | "事" — 静态事实 | 采集适配、事实入库(TrustGate)、事实消费(OAG)、溯源 | DataOps + Reviewer |
| L3 语义运行时 | "痕" — 事实运动 | 业务推理、规则/行动/事件/状态机运行时 | System + ModelOwner |
| L4 认知中心 | "问+转" — 发问与演进 | 知识发现、治理飞轮、数字推演 | FDE + 业务方 |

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
| DataArchitect | `ROLE_DATA_ARCHITECT` | L0 本体治理、血缘健康、变更审计 | 企业 KOS |
| Reviewer | `ROLE_REVIEWER` | 裁决候选 fact 的 quality_state | 知识工程 |
| DataOps | `ROLE_DATA_OPS` | 源头配置、采集监控、数据质量 | 业务资源 |
| ModelOwner | `ROLE_DESIGN_USER` | 模型/Skill 能力证据与改进 | 业务编排 |
| System (导师) | — | Agent 自动提案本体变更草案 | — |

Claw 灵魂包 → 平台角色映射：数智员工导师→业务方、产品经理→FDE+Reviewer、架构师→DataArchitect、工程师→DataOps。未识别→业务方（最低权限）。JWT `realm_access.roles` 优先于灵魂包推断。

### 2.2 角色 × 功能矩阵

| 功能 | 业务方 | FDE | DataArchitect | Reviewer | DataOps | ModelOwner |
|---|---|---|---|---|---|---|
| 数字推演 | 使用 | 配置+使用 | — | — | — | — |
| 知识中心（读） | R | R | R | R | R | R |
| 知识发现 | 查看 | 操作 | 审核 | — | — | — |
| 企业 KOS | — | 编辑 | 审批 | — | — | — |
| 知识工程 | — | 操作 | — | 裁决 | — | — |
| 业务资源 | — | 配置 | — | — | 操作 | — |
| 业务编排 | — | 装配 | — | — | — | 注册 |
| 规则中心（读） | R | R | R | R | R | R |
| 解决方案 | 查看 | 启用/回退 | — | — | — | — |

### 2.3 典型用户旅程

**旅程 A：FDE 驱动知识飞轮**

```
知识中心 → 搜索证据 → 知识发现 → 创建 Mission → 发现候选
→ 知识工程 → 补证/裁决/验证/发布 → 规则中心上架
→ 企业 KOS → 领域版本发布 → 消费方方案锁定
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
选择业务场景 → 设定角色 → 对话式走查 → 展示决策分支
→ 查看事实、规则、后果卡片 → 记录经验到经验中心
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
| 提取候选 | 从证据中提取候选到知识发现工作台 |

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

#### 知识发现 (`ai-workbench.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| Light 模式 | 单问题快速发现 | 当前本体 + 证据 |
| Mission 模式 | 战略缺口分析（多轮） | 多证据源 + 本体 |
| 候选管道 | 7 阶段候选处理流水线 | 候选数据(L2) |
| 本体约束 | 发现结果按匹配/审核/提案三分区 | indicator-sets + lineage |
| 缺口列表 | 本体中已定义但无事实支撑的 concepts | 本体 vs 事实差集 |

#### 企业 KOS (`domain-modeling.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| 领域模型 | 对象/关系/Logic 的增删改查 | domain.yaml + objects/ |
| 语义链接 | 跨领域契约链接管理 | contracts/ |
| 发布契约 | 创建不可变 release、导出 exports | releases/ |
| 领域切换 | 多领域间切换上下文 | domains/ 列表 |
| 版本时间线 | 领域历史 release 浏览 | releases/ |

#### 知识工程 (`knowledge-governance.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| 待补证队列 | 候选缺少证据，需补充 | L2 候选 |
| 待裁决队列 | 候选有冲突或争议 | 多来源冲突 |
| 待验证队列 | 候选已补证，需验证 | 验证工具输出 |
| 待发布队列 | 验证通过，待发布审批 | 审批状态 |
| 冲突中心 | 专项冲突裁决界面 | 冲突检测结果 |

#### 业务编排 (`capability-orchestration.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| 编排列表 | 浏览所有 Orchestration 定义 | orchestrations/ |
| 能力链 | 可视化 Logic+Action+Tool 组合 | contracts + logic |
| 构建编排 | 拖拽式流程装配 | 可用资产列表 |
| 调试抽屉 | 运行时追踪和单步调试 | SkillRunTrace |
| Pipeline 定义 | 纯数据流水线（无人工门控） | pipelines/ |

#### 解决方案 (`model-pack-loading.html`)

| 核心功能 | 关键交互 | 数据来源 |
|---|---|---|
| 方案目录 | 从 cognitive-solutions 声明中发现方案 | solution.yaml |
| 依赖解析 | 领域锁 + 能力/工具依赖解析 | domains.lock.yaml |
| 环境启用 | 按环境激活指定版本 | 环境配置 |
| 版本回退 | 一键回退到上一版本 | 版本历史 |
| 升级计划 | 版本差异比对和影响分析 | release diff |

### 4.3 数字推演 (`task-workspace.html`)

| 核心功能 | 说明 |
|---|---|
| 场景选择 | 从场景库选择业务场景 |
| 角色设定 | 选择本次推演涉及的角色 |
| 对话式走查 | LUI 对话 + 状态卡片（事实/规则/分支/后果） |
| 决策分支 | 可视化分支树和分支结果 |
| 经验记录 | 推演结论一键存入经验中心 |
| 仿真实验（未来） | 数字孪生 + 批量仿真 + 比较归因 |

---

## 5. 原型说明

### 5.1 页面索引

| 一级入口 | 页面文件 | 规格文档 | 核心产物 |
|---|---|---|---|
| 知识中心 | `knowledge-center.html` | — | Wiki、知识文档和来源证据 |
| 规则中心 | `rule-center.html` | — | Logic、Policy、Action、Capability |
| 经验中心 | `experience-center.html` | — | 个人经验、团队实践、方案候选 |
| 业务资源 | `data-context.html` | `metadata-base-spec.md` | 资源注册、连接、采集状态 |
| 知识发现 | `ai-workbench.html` | `ai-workbench-spec.md` | 候选发现、缺口分析 |
| 企业 KOS | `domain-modeling.html` | `domain-modeling-spec.md` | 领域、对象、关系、契约、发布 |
| 知识工程 | `knowledge-governance.html` | `knowledge-governance-spec.md` | 补证、裁决、验证、发布 |
| 业务编排 | `capability-orchestration.html` | `capability-orchestration-spec.md` | 流程、能力装配、运行时 |
| 解决方案 | `model-pack-loading.html` | `model-pack-loading-spec.md` | 方案目录、环境启用、回退 |
| 数字推演 | `task-workspace.html` | — | 场景、对话、分支、仿真 |

### 5.2 导航结构

```
┌─────────────────────────────────────────────────────┐
│ 顶栏：产品 Logo | 全局搜索 | 通知 | 用户头像       │
├───────────┬─────────────────────────────────────────┤
│ 侧边栏    │ 工作区内容                              │
│ (180px)   │                                         │
│           │ 页面标题 + 上下文 + 关键操作（一行）     │
│ 知识准备  │                                         │
│  数据注册 │ [Tab 栏]                                │
│  数据术语 │                                         │
│  元数据   │ 列表 / 图谱 / 详情面板                  │
│  数据草图 │                                         │
│           │                                         │
│ 知识加工  │                                         │
│  KOS     │                                         │
│  知识工程 │                                         │
│           │                                         │
│ 知识应用  │                                         │
│  AI 洞察 │                                         │
│  AI 建模 │                                         │
│  行动设计 │                                         │
│           │                                         │
│ ──────── │                                         │
│ → 工作台  │                                         │
└───────────┴─────────────────────────────────────────┘
```

FDE 侧边栏底部有"切换到终端用户工作台"入口。终端用户只看到数字推演入口。

### 5.3 关键页面交互流

**企业 KOS — 领域发布流程**

```
选择领域 → 查看 objects/relations/logic → 编辑（draft 状态）
→ 运行 validate.rb 验证 → 创建 release draft → 设置 version/guarantees
→ 确认发布 → 生成不可变 release → 通知消费方更新 lock
```

**知识工程 — 候选审核流程**

```
候选进入队列 → 按 stage 分 tab（待补证/待裁决/待验证/待发布）
→ 点击候选 → 展开详情抽屉（来源、证据、影响域、冲突项）
→ 操作：补证 / 裁决（approve/reject/merge） / 验证 / 发布
→ 发布后自动进入规则中心 shelf
```

**月度监测编排 — 10 步流程**

```
trigger: 收到已批准来源文件
→ [Pipeline] 抽取候选 → [Gate] 方法变化检测
→ [Human] 数据管家审核事实 → [Write] 提交事实
→ [Deterministic] 组装 release draft → [Procedure] 执行分析 SOP
→ [LLM Guarded] 撰写报告 → [Human] 报告审核
→ [Write] 发布 release → [Write] 发布报告
```

### 5.4 UX 设计原则

1. **列表必须分页** — 默认每页 10 条，可选 10/20/30。服务端分页，请求携带 page/page_size/筛选/排序
2. **内容优先** — 顶部导航扁平紧凑，页面标题+上下文+操作合并一行，原理说明放帮助抽屉
3. **分页可交互** — 搜索/筛选/新增后重新计算并回到第一页，翻页保留筛选条件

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
| 知识发现 | — | ✓ 操作 | ✓ 审核 | — | — | — |
| 企业 KOS | — | ✓ 编辑 | ✓ 审批 | — | — | — |
| 知识工程 | — | ✓ 操作 | — | ✓ 裁决 | — | — |
| 业务编排 | — | ✓ 装配 | — | — | — | ✓ 注册 |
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
