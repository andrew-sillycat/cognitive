// 已被 PRODUCT-UX-MAP.md 取代，归档留存

## 2. 页面功能

### 2.1 页面树

三个工作台 + 一个首页。首页承载推荐场景和企业孪生总览，三个工作台对应"理与事 / 问 / 转"。

```
首页（业务孪生总览图 + 推荐场景）
├─ 业务版图（理 + 事）  FDE 对客户业务世界的理解和承诺
│   ├─ 骨架视图  EntityType / Relation / Rule / Action / Interface 定义
│   │   ├─ [所有人] 业务对象总览、实体详情、AI 建议确认
│   │   └─ [DataArchitect] 本体审批面板
│   └─ 实例视图  具体实例的 360°（属性事实、关系边、推理痕迹、证据链）
├─ 业务场景（问）  业务方追问什么、答得怎样
│   ├─ 场景卡片墙
│   ├─ 场景详情（含支撑能力面板 — 能力在此显现）
│   └─ 单次提问回放
└─ 飞轮治理（转）  把异常与缺口翻译为契约演进与治理动作
    ├─ [Reviewer] 异常 inbox：待审、冲突、断链、规则失败
    ├─ 缺口归因与本体候选
    ├─ 数据资产清单
    └─ 治理动作执行
```

四象循环：版图骨架（理）定义类型 → 场景（问）暴露需求 → 版图实例（事）落到具体个体 → 治理（转）回灌骨架升级。依赖单向：实例不能反向修改骨架，所有结构变更必须经治理 → 本体审批。

为什么不把"实例"独立成 tab：殊相不可枚举。10000 个 Entity 实例不能被列出来浏览，只能被定位（搜索/异常/上下文跳转/历史足迹）。这与共相（EntityType）天然可枚举的属性相反。把实例做成独立工作台等于让用户"凭空选殊相"，违反这一公理。实例必须依附于骨架的下钻路径，才有合法的入口形态。

#### 2.1.1 工作台间的衔接

衔接不靠视觉缓冲（缩放、热力图、过渡动画），靠**主语转换 + 上下文继承**：

| 衔接 | 主语转换 | 实际路径 |
|---|---|---|
| 版图骨架 → 场景 | 类型 → 提问 | 场景页可按 EntityType 过滤；骨架页某个 EntityType 卡片"涉及它的场景列表" |
| 场景 → 版图实例 | 提问 → 个体 | 场景详情的提问历史每行带具体实例；点行落到该实例 360°，URL 带上下文锚点 |
| 版图实例 → 飞轮治理 | 个体 → 治理 | 实例剖面的不健康事实旁边"提交治理候选"按钮 |
| 飞轮治理 → 版图骨架 | 治理 → 契约升级 | 治理审批通过的本体候选自动 apply 到骨架新版本 |
| 飞轮治理 → 版图实例 | 异常 → 个体 | 异常 inbox 项点击 → 落到对应实例剖面 |

每跳一步主语都收紧一次，上下文不丢。没有"全局图谱"页面，全局态势在首页孪生总览呈现；没有"战况沙盘"中间层，场景的支撑能力面板已经承担同一职能。


### 2.2 首页：业务孪生总览图

首页放置企业业务孪生摘要图，表达当前租户启用的业务本体骨架及其运行态。它不是当前租户所有实例的全量 dump，而是“元模型投影 + 租户实例统计 + 场景过滤关系”的页面视图：图的主体结构由当前解决方案包中的 EntityType / RelationType / Rule / Action / Interface 决定，节点权重、健康状态、来源覆盖和缺口提示由实例侧聚合统计点亮。

```text
HomeTwinView = ModelGraphProjection + TenantInstanceStats + ScenarioProjection + SourceCoverage
```

#### 2.2.1 首页数据契约

首页读取认知中心服务提供的 `HomeTwinView`，不直接调用 OSDK 原始查询，不实时扫描全量实例图。

```http
GET /api/cognitive/home-twin?tenant_id={tenant_id}&model_version={model_version}&snapshot_version={snapshot_version}
```

返回视图模型：

```yaml
HomeTwinView:
  tenant_id: tenant_001
  model_pack:
    id: enterprise-ba-process-knowledge
    version: 0.1.0
  snapshot_version: wbs_20260530_001
  stats:
    entity_types: 27
    relation_types: 41
    instances: 37000
    relations: 128000
  domains:
    - domain: management_architecture
      entity_types: 8
      instances: 1200
    - domain: business_operation
      entity_types: 15
      instances: 34000
    - domain: shared_foundation
      entity_types: 4
      instances: 1800
  nodes:
    - id: Company
      label: 企业
      domain: business_operation
      semantic_role: core
      instance_count: 12000
      source_count: 5
      quality:
        verified: 11000
        unverified: 900
        rejected: 100
  edges:
    - id: Company_supplies_Product
      source: Company
      target: Product
      relation_type: supplies
      relation_count: 32000
  scenarios:
    - id: scenario_supplier_risk
      title: 供应商风险识别
      description: 识别高风险供应商及其影响对象
      related_entity_types: [Company, Product, RiskEvent]
      related_relation_types: [supplies, affects]
      metrics:
        entity_types: 3
        instances: 18000
        relation_coverage: 0.76
        source_coverage: 0.82
      gaps:
        - entity_type: RiskEvent
          reason: 部分风险事件缺少来源证据
  sources:
    - id: source_contract
      name: 合同文件
      covered_entity_types: [Company, Product]
      entity_types: 2
      instances: 8000
```

生成逻辑：

```text
读取当前租户启用的解决方案包版本
  → 通过 [本体契约] 获取 ModelGraphProjection
  → 通过 [事实消费] 获取 TenantInstanceStats
  → 通过 [采集适配] 和 [溯源治理] 聚合 SourceCoverage
  → 通过 WorkbenchSnapshot 读取 ScenarioProjection
  → 合并为 HomeTwinView
```

缓存策略：

| 数据 | 刷新边界 | 说明 |
|---|---|---|
| ModelGraphProjection | `tenant_id + model_pack_version` | 元模型数据量小，可长缓存；本体版本变更后失效 |
| TenantInstanceStats | `tenant_id + snapshot_version` | 聚合统计短缓存或异步物化；不扫全量实例明细 |
| ScenarioProjection | WorkbenchSnapshot | 场景来自 QueryTrace 聚类与 FDE 确认结果 |
| SourceCoverage | SupplyRun / Provenance 聚合 | 用于 L1 来源条带和来源到节点的覆盖关系 |

#### 2.2.2 三层语义结构

| 层 | 回答的问题 | ALL 态（默认） | 场景过滤态 |
|---|---|---|---|
| L3 场景卡片带 | 业务在关心什么？ | 所有场景卡片平铺，无高亮，作为过滤器入口 | 选中场景高亮，其余降灰 |
| L2 本体实例图谱 | 平台如何理解我的业务世界？ | 展示当前租户启用的 EntityType + RelationType 骨架，并叠加实例统计权重 | 相关节点/边正常色，无关节点降灰 30% |
| L1 数据来源条带 | 知识从哪里来？ | 展示所有数据来源 + 整体覆盖率 | 高亮为选中场景供给证据的来源 |

ALL 态下视觉上是 2 层（图谱 + 来源），L3 场景带作为过滤器存在。选中某场景后切换为 3 层联动视觉。

读取边界：业务孪生图只读取 [本体契约]（EntityTypeDef / RelationDef）和本模块物化资产（WorkbenchSnapshot），不直接读底层存储。首页图的主体结构主要取决于元模型数据，实例侧只提供聚合统计、来源覆盖、质量分布和最近更新时间。点击场景卡片等价于应用 ScenarioProjection，对相关 EntityType / RelationType 做筛选与高亮；点击来源或节点等价于查看 SourceCoverage，不触发全量实例图查询。

#### 2.2.3 2↔3 层切换的 UI 引导策略

| 策略 | 触发 | 效果 |
|---|---|---|
| Hover 预览 | 鼠标悬停场景卡片 | 图谱中相关节点短暂高亮 0.3s，松开恢复 ALL |
| 卡片指标 | 场景卡片右上角 | 显示"覆盖 5/8 实体 · 3 来源"，暗示点击后会过滤 |
| 节点色点 | 图谱节点右上角 | 小圆点表示"属于 N 个场景"，颜色对应场景 |
| 首次动画 | 用户首次进入 | 自动播放一次"ALL → 某场景 → ALL"的过渡动画（3s） |

#### 2.2.4 L1↔L2 数据流向链路

点击 L1 数据源或 L2 本体节点时，动态显示供给链路：

| 触发 | 效果 | 退出 |
|---|---|---|
| 点击 L1 数据源 | 该来源高亮 + 向 L2 画贝塞尔曲线连线 + 目标节点高亮 + 连线中点标注贡献数量 + 非相关元素降灰 | 再次点击 / 点击空白 / 切换来源 |
| 点击 L2 节点 | 该节点高亮 + 向 L1 画反向连线 + 相关来源高亮 + 连线标注贡献数量 | 同上 |
| 与 L3 场景过滤共存 | 场景过滤优先；过滤态下链路高亮只在可见范围内生效 | — |

视觉规格：贝塞尔曲线，brand 色 #3b6df5 透明度 0.6，宽度按贡献量比例（1.5–4px），连线中点气泡标注数量，0.3s draw-in 动画。

全局开关："数据流向"toggle 位于 L1 来源条带右侧。开启后同时显示所有 L1→L2 供给连线（透明度 0.35 避免视觉过载）。场景过滤态下只显示可见节点的连线。

交互优先级：`L3 场景过滤 > L1↔L2 链路高亮 > Hover 预览`

场景过滤数据来自 `HomeTwinView.scenarios[*].related_entity_types` 和 `related_relation_types`。点击场景卡片时，前端先基于已返回的 HomeTwinView 在本地高亮或降灰节点与边，不重新请求整张图；点击“进入场景”才跳转业务场景详情并请求 `GET /api/cognitive/scenarios/{scenario_id}`。

数据来源：读取 [采集适配] SupplyRun 统计，聚合为 source → entity_type 的贡献计数。

---

### 2.3 业务版图

业务版图是 FDE 对客户业务世界的理解和承诺，是解决方案导入后的交付校准工作面。它承载当前系统对客户业务对象、关系、规则的理解；不是静态蓝图，而是随运行数据、客户反馈和本体引擎持续校准的交付视图。

业务版图同时承担四象中的"理"与"事"——理是骨架（EntityType / Relation / Rule / Action / Interface 定义），事是实例（具体的企业、车型、风险事件等记录）。两者本就是 FDE 工作的一体两面，因此都收纳在业务版图工作台之内。

工作台顶部有视图切换：

| 视图 | 哲学角色 | 内容 | 默认入口 |
|---|---|---|---|
| 骨架视图 | 理（应然） | EntityType 定义、关系 schema、规则、行动、接口契约；本体审批 | 业务方 / FDE 默认进入 |
| 实例视图 | 事（实然） | 具体实例的 360°：属性事实、关系边、推理痕迹、证据链 | 由场景 / 异常 inbox / 历史足迹带锚点跳入 |

回答两个层次的问题：

- 骨架视图回答"平台把我的业务**理解**成什么样了、对不对、哪里缺"
- 实例视图回答"这一个具体**对象**长什么样、凭什么这样、被谁用过"

依赖方向单向：骨架升契约 → 实例按新契约重组；实例不能反向修改骨架。任何对骨架的调整都必须经飞轮治理 → 本体审批。

#### 2.3.1 定位

业务版图是认知中心中唯一直接面向本体结构与实例的页面。它的主要职责：

- 骨架视图——**展示与校准**：让业务方和 FDE 用业务语言看懂已导入的本体结构（来自方案市场 L1 行业预制包 + L2 租户增量包），并围绕客户真实业务进行交付微调
- 实例视图——**审视个体**：让用户从场景痛点 / 异常告警 / 历史足迹落到一条具体记录，看它的属性、关系、痕迹、证据是否健康

操作主体是 FDE。客户（业务方）的角色是确认语义（"这个描述对不对"）和消费结果，不参与结构定义。本体结构质量由 FDE 负责。

页面不强调"建模"或"创建"。在展示过程中，当 AI 发现运行缺口时，以隐藏式微调的方式让 FDE 确认调整建议。确认后的微调产出为 L2 增量配置，由 DataArchitect 审批后自动应用。本体变更频率极低（L1 季度级、L2 周级），不需要独立的编排引擎和 CLI。

核心逻辑：

```
方案市场 L1 + 租户 L2 → 已有本体（骨架）
  → 骨架视图以业务语言展示
  → 系统按骨架采集与推理，沉淀实例（事）
  → 实例视图按需展示具体个体
  → AI 从运行数据发现语义缺口
  → FDE 校准（语义校准直接生效 / 结构增量需审批）
  → 产出 L2 overlay 增量配置
  → 系统自动 apply + 触发采集补数据
```


#### 2.3.2 [骨架视图] 微调能力边界

业务版图页面的微调定位：**让 AI 更好地理解业务的语义增强操作**。不做从 0 到 1 的建模，不触碰影响已有数据的结构变更。

可做（L2 overlay 范围内，对已有数据零影响）：

| 操作 | 目的 | 影响 |
|---|---|---|
| 修改 `natural_language_definition` | 让 AI 更准确理解实体/属性语义 | 零 — 只影响 prompt 注入 |
| 修改 `display.label` | 让业务方和 AI 用同一套业务术语 | 零 — 只影响展示和 prompt |
| 新增属性 | AI 推理发现缺字段，补上后能回答更多问题 | 零 — 纯增量，旧数据不受影响 |
| 新增关系 | AI 发现实体间有关联但未建模 | 零 — 纯增量 |
| 新增/调整规则参数 | AI 推理需要判断逻辑 | 低 — 只影响未来推理，不改已有事实 |
| 调整 `trust` 优先级 | 多源冲突时哪个数据源优先 | 低 — 影响未来冲突裁决，不改已入库事实 |

不可做（超出微调范围，必须回方案市场发新版本）：

| 操作 | 原因 |
|---|---|
| 新增 EntityType | 需要完整的 identity、lifecycle、连接器配套 |
| 删除/重命名属性 | 已有数据会断裂 |
| 修改 semantic_kind | 影响引擎冲突策略和存储路由 |
| 修改 identity 策略 | 影响去重逻辑 |
| 修改数据类型 | 已有数据不兼容 |

审批分级：

| 级别 | 操作 | 流程 |
|---|---|---|
| 轻微调（语义校准） | 改描述、改显示名、改信任优先级 | FDE 确认即生效，无需 DataArchitect 审批 |
| 重微调（结构增量） | 新增属性、新增关系、新增规则 | FDE 确认 → DataArchitect 审批 → 系统自动 apply |

#### 2.3.3 [骨架视图] 校准来源

AI 发现，FDE 校准：

| 来源 | 生成逻辑 | 产出 |
|---|---|---|
| 运行缺口归因 | [业务推理] GapSignal 归因到缺失的 EntityType/Property/Relation | OntologyCandidate |
| 采集字段溢出 | [采集适配] 抽取出本体未定义的字段，频次超阈值 | OntologyCandidate |
| 冲突模式发现 | [事实入库] 同一属性多源冲突频繁，可能需要拆分或重定义 | OntologyCandidate |
| 关系模式发现 | [业务推理] 推理链路中反复出现未建模的实体间关联 | OntologyCandidate |
| 规则缺失发现 | [业务推理] 推理失败归因到缺少判断规则 | OntologyCandidate |

#### 2.3.4 [骨架视图] 一级：业务对象总览

左侧栏（业务版图专属）：

| 控件 | 功能 | 说明 |
|---|---|---|
| 搜索实体/属性 | 关键词过滤本体元素 | 匹配 EntityType 名称、natural_language_definition |
| 本体版本 | 切换查看历史版本 | 对比当前版本与历史版本的 diff |
| 待确认筛选 | 只看有待确认项的实体 | 快速定位需要业务方参与的部分 |
| 实体导航树 | EntityType 列表 + 关系连线缩略 | 点击进入实体详情 |

主区域：以卡片或列表展示所有 EntityType，每张卡片包含：

| 区域 | 内容 |
|---|---|
| 实体名称 | EntityType 名称 + natural_language_definition 摘要 |
| 属性覆盖 | 已定义属性数 / AI 建议属性数、已有数据的属性占比 |
| 关系数 | 该实体参与的 Relation 数量 |
| 待确认标记 | 有 AI 建议的新属性/关系/规则待确认时显示徽标 |
| 健康度 | 综合指标：定义完整度 × 数据覆盖率 × 冲突率 |

#### 2.3.5 [骨架视图] 二级：实体详情

| 板块 | 内容 | 数据来源 | 角色操作 |
|---|---|---|---|
| 业务定义 | natural_language_definition 全文、语义分类 | [本体契约] EntityTypeDef | 业务方确认"这个描述对不对" |
| 属性清单 | 所有 Property 列表：名称、语义类型、业务含义、数据覆盖率 | [本体契约] PropertyDef + [事实入库] 覆盖统计 | 业务方确认属性含义 |
| 关系图谱 | 该实体的局部关系网络（一跳邻居） | [本体契约] RelationDef | FDE 确认关系是否完整 |
| 规则列表 | 关联的 Rule（校验规则、派生规则、判断规则） | [本体契约] LogicDef | FDE 确认规则逻辑 |
| AI 建议 | 待确认的 OntologyCandidate 列表 | 飞轮分析引擎 | FDE/业务方 确认/修改/忽略 |
| 实例预览 | 该 EntityType 的 Top N 实例摘要（脱敏） | [事实消费] OAG | 业务方验证"系统存的数据对不对" |

#### 2.3.6 [骨架视图] AI 建议与确认流程

OntologyCandidate 由 AI 引擎生成，包含两层内容：

| 层 | 面向谁 | 内容 |
|---|---|---|
| 业务语义层 | 业务方 / FDE | 自然语言描述（"建议新增属性：实缴资本，来源：工商数据"） |
| 技术实现层 | DataArchitect | 完整 L2 YAML 草案（type、semantic_kind、source、pipeline、freshness、storage） |

AI 负责从语义意图自动推断技术字段（根据同实体已有属性模式、数据源特征、本体上下文）。人不碰 YAML。

```
AI 发现运行缺口 / CLI 收到人的意图描述
  → AI 引擎生成 OntologyCandidate（含业务描述 + 完整 YAML 草案）
  → 业务版图页面展示业务语义层（推荐卡片）
  → FDE 操作：确认 / 用自然语言修正 / 忽略
  → AI 根据修正重新生成 YAML
  → 轻微调（语义校准）直接 apply
  → 重微调（结构增量）进入 DataArchitect 审批队列（他看 YAML diff）
  → 审批通过 → 系统 apply L2 overlay → 自动触发采集
```

双入口，同一引擎：

| 入口 | 触发方式 | 适合谁 | 权限 |
|---|---|---|---|
| 业务版图页面 | AI 主动发现缺口 → FDE 校准 | FDE | 业务方可查看，FDE+ 可校准 |
| DinTalClaw CLI | 人主动描述意图 → AI 响应生成 | FDE、DataArchitect、开发者 | 需要 `ROLE_DESIGN_USER` 或 `ROLE_DATA_ARCHITECT` |

两个入口产出相同的 OntologyCandidate，走相同的确认和审批流程，最终都生成 L2 overlay YAML。

CLI 入口设计要点：
- 通过 DinTalClaw Tool 注册（`ontology.suggest`、`ontology.apply`），不是独立 HTTP 服务
- 权限校验复用 Keycloak JWT，CLI 登录态即角色态
- DataArchitect 在 CLI 中可直接审批（`ontology.approve`），不必切到页面
- CLI 操作同样产生 OntologyFeedbackRecord，进入飞轮数据集
- Phase 1 只开放页面入口；CLI 入口作为 Phase 2 能力开放，引擎相同、接口后置

OntologyFeedbackRecord 结构：

```yaml
OntologyFeedbackRecord:
  id: ofr_001
  candidate_type: property | relation | rule | entity_type
  candidate_id: candidate_042
  action: confirmed | modified_confirmed | dismissed
  actor: FDE_user_id
  timestamp: 2026-05-29T09:15:00Z
  context:
    source_signal: gap_signal_017
    frequency: 23
    affected_scenarios: [scenario_001, scenario_003]
  modification: "将属性名从'注册资本'改为'实缴资本'"
```

数据集用途：
- **改进本体建议模型**：confirmed 为正例、dismissed 为负例
- **优先级排序**：高确认率的候选类型优先展示
- **飞轮闭环**：作为 ValueDataCandidate 进入 [飞轮治理]

#### 2.3.7 [骨架视图] 三级：属性/关系详情

点击属性或关系进入详情：
- 业务定义（含 semantic_kind、trust 配置的业务语言解释）
- 数据来源（哪些 source 为该属性供给数据）
- 质量状态（verified / unverified / conflicted 分布）
- 冲突历史（同属性多源冲突的裁决记录）
- 证据链接（链接到本工作台 [实例视图] 的证据回钻）

#### 2.3.8 [骨架视图] DataArchitect 本体审批面板

DataArchitect 角色可见的审批操作区。展示所有 `confirmed` 状态的变更请求：

| 内容 | 说明 |
|---|---|
| 审批队列 | 按提交时间排序，显示变更类型、影响范围、提交人 |
| 变更详情 | 本体 diff（新增/修改/删除的 Property/Relation/Rule）|
| 治理决策 | 展示 [本体引擎] 本体变更治理引擎给出的 allow / allow_with_migration / require_approval / require_explicit_reset / block。 |
| 数据影响 | 活跃、冻结、归档、待迁移的事实数量和样例。 |
| 场景影响 | 受影响业务场景、可回答率变化和降级原因。 |
| 能力影响 | 退化、失效或需要重新确认的能力投影。 |
| 血缘影响 | Provenance、Lineage、Review、Audit 是否仍可回钻。 |
| 必要动作 | 迁移计划、重采、抽检、投影重建、FDE 确认。 |
| 操作 | 批准（必填理由）/ 驳回（必填原因）/ 要求迁移计划 / 要求显式重置确认。 |
| 版本时间线 | 历史已应用变更、审批人、时间 |

审批通过后系统按 [本体引擎] 的 ChangePlan 和治理报告自动执行，不需要 DataArchitect 手动触发 apply。认知中心只展示影响、承接审批和跟踪进度，不直接迁移事实、不清理数据、不补写血缘。

#### 2.3.9 [实例视图] 定位

实例视图承担"事"——骨架（理）所定义类型的实例化，加上事理之痕（规则触发的推理记录）。它是 EntityType 的实例工作台，也是全站任意一条断言的下钻终点。

| 维度 | 内容 |
|---|---|
| 内容范围 | EntityType 实例（宁德时代这条记录）· 属性事实（注册资本=8000万）· 关系边（A→[供应]→B 这条具体连接）· 规则触发的推理痕迹 · 每条上挂的证据链 |
| 与骨架的关系 | 单向消费：骨架升契约 → 实例按新契约重组。实例**不能**反向修改骨架。任何对契约的调整必须经飞轮治理 → 本体审批 |
| 与场景的关系 | 场景是 demand 侧（业务方在问什么），实例视图是 supply 侧（系统拿什么具体实例去回答）。场景红了下钻进去，落点是实例视图的具体断链事实 |
| 信任地位 | 实例是孪生的实存层。骨架给客户的承诺，靠实例的可审计性兑现 |

回答四类问题：

| 问题 | 落在哪 |
|---|---|
| 凭什么是这个值？ | 属性事实的证据链（源 → 抽取器 → 冲突裁决 → 入库） |
| 凭什么有这条关系？ | 关系边的证据链 |
| 凭什么得出这个结论？ | 推理链（输入事实 + 触发规则 → 输出） |
| 这个实例被谁用过？ | 痕迹流（被规则消费、被场景调用、入库变更） |

#### 2.3.10 [实例视图] 入口形态

殊相不可枚举，只可定位。无论实例量级是 100、10000 还是 100 万，实例视图都不暴露实例列表。入口只有四条：

| 入口 | 触发 | 说明 |
|---|---|---|
| 异常 inbox | 飞轮治理推送 | 系统替你定锚点（待审、冲突、断链、规则失败） |
| 上下文跳转 | 从场景 / 骨架视图 / 首页跳来 | 锚点已在 URL；落到对应实例 360° |
| 历史足迹 | 个人最近访问 | 接着上次看的实例 |
| 骨架下钻 | 骨架视图某个 EntityType 的"查看实例"入口 | 限定该类型，再选具体实例（不展开全列表，仍需上下文或抽样） |

不设全局搜索框：实例视图没有"凭空搜实例"的合法场景。所有合法访问必须带上下文（异常项、场景提问、骨架下钻、历史）。如果用户没有任何上下文，主区显示入口引导，而不是实例陈列。

#### 2.3.11 [实例视图] 单实例 360°

任何入口最终都落到同一个对象——单个实例的剖面。剖面以 5 个 tab 组织：

| Tab | 内容 | 下钻动作 |
|---|---|---|
| 概览 | identity、quality_state、关键属性、健康度摘要、上下文回路条 | — |
| 属性 | 所有属性事实 + 覆盖率（默认折叠 verified，展开⚠ 项） | 点属性 → 证据链 + 历史时间线 |
| 关系 | 一跳邻居图（不展开全图谱） | 点边 → 关系详情 + 证据 |
| 痕迹 | 被规则消费、参与的事件、推理记录、被场景调用 | 点条目 → 推理回放 |
| 审核 | 这条实例上的 quality_state 异常 | 点条目 → 飞轮治理异常 inbox |

每个 tab 内每条不健康事实旁边都有"提交治理候选"按钮，提交后右下角统一汇总气泡。这是飞轮"无处不在"的真正落地——不集中在一个 HUD，贴着具体的不健康事实出现。

不做：

- 全局图谱浏览（全局态势在首页孪生总览呈现，不需要再造）
- 实例间的统计大屏（统计是场景或治理的职能）
- "战况沙盘"中间层（场景的支撑能力面板已经回答"为什么打不赢"，不重复发明）

#### 2.3.12 [实例视图] API 契约

实例视图 API 由认知中心服务实现，底层调用 [事实消费] / OAG / OSDK Core 的实例、邻域、证据查询原语。API 不暴露任意图查询；所有入口必须带上下文，所有邻域查询必须限深、限量、分页。

单实例详情：

```http
GET /api/cognitive/entities/{entity_type}/{entity_id}?context_id={context_id}
```

```yaml
EntityDetailView:
  entity_type: Company
  entity_id: company_001
  title: 宁德时代
  subtitle: 动力电池企业
  quality_state: verified
  attributes:
    - name: registered_capital
      label: 注册资本
      value: 2440000000
      display_type: number
      quality_state: verified
  provenance:
    - source_id: source_gongshang
      source_name: 工商数据
      captured_at: 2026-05-29T10:00:00Z
      confidence: 0.96
  updated_at: 2026-05-30T08:00:00Z
```

实例一跳邻域：

```http
GET /api/cognitive/entities/{entity_type}/{entity_id}/neighborhood?depth=1&limit=50&cursor={cursor}&quality_state=verified
```

```yaml
EntityNeighborhoodView:
  center:
    entity_type: Company
    entity_id: company_001
    title: 宁德时代
  nodes:
    - entity_type: Product
      entity_id: product_001
      title: 动力电池
      domain: business_operation
      quality_state: verified
  edges:
    - id: rel_001
      relation_type: supplies
      source_entity_type: Company
      source_entity_id: company_001
      target_entity_type: Product
      target_entity_id: product_001
      label: 供应
  page_info:
    limit: 50
    has_more: true
    next_cursor: cursor_002
```

实例证据摘要：

```http
GET /api/cognitive/entities/{entity_type}/{entity_id}/evidence?limit=20&cursor={cursor}
```

```yaml
EntityEvidenceView:
  entity_type: Company
  entity_id: company_001
  evidences:
    - id: ev_001
      source_name: 工商数据
      source_type: system
      excerpt: 企业登记信息摘要
      captured_at: 2026-05-29T10:00:00Z
      confidence: 0.96
      derivation: crawler_extract_v1
```

骨架下钻的实例抽样入口：

```http
GET /api/cognitive/entity-types/{entity_type}/instances?context_id={context_id}&limit=50&cursor={cursor}
```

该接口只在骨架下钻、场景上下文、异常上下文或历史足迹中使用，不作为全局实例列表。返回结果必须脱敏、分页，并携带来源上下文，防止用户把实例视图当作全量数据浏览器。

#### 2.3.13 [实例视图] 上下文回路条

实例视图顶部有一条窄条记录用户从哪里来（场景 / 骨架 EntityType / 异常 inbox），把"场景→提问→实例"的主语转换轨迹留在画面上。它不是面包屑，而是衔接体验的视觉落点：

```
◀ 从「极氪 S7 竞对」场景的提问 q-3471 进来 · 上下文：竞品对比 · 时间窗 30 天   [清除]
```

点击"清除"返回上一跳。这条窄条解决了从场景到具体实例之间"梯度下降太快"的认知断层，靠主语转换 + 上下文继承，不靠视觉缓冲。

#### 2.3.14 [实例视图] 三种镜头

实例视图的镜头与骨架视图的镜头同构（骨架：浏览/校准/审批；实例：审计/复核/回放），各管一层：

| 镜头 | 主体 | 用途 |
|---|---|---|
| 审计 | 业务方 / FDE / DataArchitect | 任意实例下钻，看证据链与推理链 |
| 复核 | Reviewer | 处理实例上的异常项（接入异常 inbox） |
| 回放 | DataArchitect / FDE | 选时间点回放孪生快照（合规审计、纠纷溯源；Phase 2 能力） |

数据审核工作台位于飞轮治理（异常 inbox），Reviewer 在那里批量处理；点开具体异常项时跳到本视图的对应实例剖面进行单条裁决。这样实例视图保持"看（审视个体）"，治理保持"做（处理任务）"，职能清晰不混。

---

### 2.4 业务场景

以 Scenario 为锚点，展示每个业务场景的回答能力、覆盖度和缺口。回答"系统能帮业务解决什么问题、解决得好不好、哪里还不行"。

#### 2.4.1 Scenario 定位

Scenario 是认知中心的运营层概念，不是本体定义层概念。它描述"人看问题的视角"，不是"系统理解世界的结构"。不进入 [本体契约] L0 元模型，存储在 WorkbenchSnapshot 中。

来源：
- **AI 从 QueryTrace 聚类生成**（唯一来源）：飞轮分析引擎对历史 ReasoningTrace 按 `goal + target_objects` 聚类，生成候选场景。不支持人工创建，所有场景必须有真实提问数据支撑。

生命周期：`AI 聚类生成 → candidate（推荐卡片）→ FDE 确认/忽略 → active / dismissed → 持续运营 → 归档`

#### 2.4.2 场景推荐反馈数据集

FDE 对 AI 推荐的每一次确认或忽略操作都记录为 ScenarioFeedbackRecord，沉淀到飞轮数据资产中：

```yaml
ScenarioFeedbackRecord:
  id: sfr_001
  scenario_candidate_id: scenario_candidate_042
  action: confirmed | dismissed
  actor: FDE_user_id
  timestamp: 2026-05-28T10:32:00Z
  context:
    query_count: 47          # 推荐时的支撑提问数
    cluster_quality: 0.82    # 聚类置信度
    related_entities: [Company, Part, RiskEvent]
  reason: "业务方确认该场景有价值"  # 可选，FDE 填写
```

数据集用途：
- **改进聚类模型**：confirmed 样本作为正例、dismissed 样本作为负例，优化 QueryTrace 聚类算法的阈值和特征权重
- **推荐排序**：根据历史反馈率调整推荐卡片排序（高确认率模式优先展示）
- **飞轮闭环**：作为 ValueDataCandidate 进入 [飞轮治理]，纳入"运行事实 → 信号 → 演进"循环

存储：WorkbenchSnapshot 中的 ScenarioFeedbackDataset，按租户隔离。

```yaml
ScenarioView:
  id: scenario_001
  name: "供应商风险识别"
  description: "识别供应链中的风险企业及其对车型的影响"
  status: active  # candidate | active | archived
  related_entities: [Company, Part, RiskEvent]
  related_relations: [供应, 关联, 涉及]
  query_patterns: ["哪些供应商有风险", "某零部件的供应商是否安全"]
  created_by: ai_cluster
  confirmed_by: FDE_user_id
  metrics:
    total_queries: 234
    success_rate: 0.78
    top_gaps: [...]
```

#### 2.4.3 业务场景 API 契约

业务场景 API 由认知中心服务实现，底层消费 WorkbenchSnapshot、[业务推理] ReasoningTrace / GapSignal、[事实消费] 聚合统计和 [溯源治理] 证据摘要。Scenario 是页面投影，不进入 L0 本体；它通过 `related_entity_types` 与 `related_relation_types` 绑定版图骨架，通过查询历史和缺口绑定运行事实。

场景列表：

```http
GET /api/cognitive/scenarios?tenant_id={tenant_id}&status=active&time_window=30d&limit=50&cursor={cursor}
```

```yaml
ScenarioListView:
  scenarios:
    - id: scenario_supplier_risk
      title: 供应商风险识别
      description: 识别高风险供应商及其影响对象
      status: active
      health: yellow
      related_entity_types: [Company, Product, RiskEvent]
      related_relation_types: [supplies, affects]
      metrics:
        query_count: 234
        answerable_rate: 0.78
        entity_coverage: 0.75
        evidence_coverage: 0.76
      top_gaps:
        - 部分供应关系缺少来源证据
  page_info:
    has_more: false
```

场景详情：

```http
GET /api/cognitive/scenarios/{scenario_id}?time_window=30d
```

```yaml
ScenarioDetailView:
  id: scenario_supplier_risk
  title: 供应商风险识别
  business_question: 识别高风险供应商，并判断它会影响哪些对象
  related_entity_types: [Company, Product, RiskEvent]
  related_relation_types: [supplies, affects]
  related_instances_preview:
    - entity_type: Company
      entity_id: company_001
      title: 宁德时代
  answerability:
    status: partially_answerable
    reasons:
      - 供应关系覆盖率不足
      - 部分风险事件缺少证据
  gaps:
    - id: gap_001
      type: missing_evidence
      target_entity_type: RiskEvent
      reason: 风险事件缺少来源证据
  supporting_capabilities:
    - name: 关系发现
      status: degraded
      reason: 非结构化公告中的供应关系召回不足
```

场景相关实例预览：

```http
GET /api/cognitive/scenarios/{scenario_id}/entities?entity_type={entity_type}&limit=50&cursor={cursor}
```

单次提问回放：

```http
GET /api/cognitive/scenarios/{scenario_id}/queries/{query_trace_id}
```

首页与业务场景的关系：`HomeTwinView.scenarios` 是场景列表的摘要子集。首页点击场景只做业务孪生图筛选与高亮；进入详情页后才读取 `ScenarioDetailView`、相关实例预览和单次提问回放。

#### 2.4.4 业务场景与业务能力示例

以"供应商风险识别"为例，业务场景表达业务方想完成的任务，业务能力表达平台从多个场景中沉淀出来、可复用、可确认、可治理的能力投影。

```yaml
ScenarioView:
  id: scenario_supplier_risk
  name: 供应商风险识别
  type: 业务场景
  status: active
  business_goal: 识别高风险供应商，并判断它会影响哪些零部件和车型
  target_users: [采购负责人, 供应链风险负责人, 车型项目负责人]
  typical_questions:
    - 哪些供应商最近有风险
    - 某个供应商风险会影响哪些车型
    - 某个零部件是否存在供应中断风险
    - 这个风险是否有证据支撑
  related_entities: [企业, 零部件, 车型, 风险事件, 政策, 区域]
  related_relations: [供应, 适配, 关联, 影响, 适用]
  required_capabilities: [企业画像, 关系发现, 风险评估, 影响推演, 证据追溯, 治理行动]
  runtime_metrics:
    query_count_30d: 234
    answerable_rate: 0.78
    evidence_coverage: 0.76
    review_pass_rate: 0.91
  current_gaps:
    - 部分供应关系缺少来源证据
    - 风险事件与车型影响链路不完整
    - 部分企业别名未归一
  recommended_actions:
    - 补充供应关系来源
    - 发起重点样本审核
    - 创建企业别名治理候选
```

对应的"关系发现"不是场景，而是可复用能力投影：

```yaml
CapabilityProjection:
  id: cap_relation_discovery
  name: 关系发现
  type: 业务能力
  status: confirmed
  description: 识别企业、零部件、车型、风险事件之间的关键业务关系
  generated_by: ai_summary
  confirmed_by: fde_user_id
  confirmed_reason: 多个业务场景反复依赖企业关系、供应关系和车型适配关系，且已有稳定运行证据
  supports_scenarios: [供应商风险识别, 关联企业分析, 车型影响分析, 政策影响分析]
  ontology_dependencies:
    entities: [企业, 零部件, 车型, 风险事件]
    relations: [供应, 适配, 关联, 影响]
    rules: [关系可信判断, 供应关系有效性判断]
  data_dependencies:
    sources: [工商数据, 供应链数据, 舆情公告, 合同文件]
    evidence_types: [企业登记信息, 供应关系证明, 合同摘要, 公告证据]
  component_dependencies:
    models: [企业关系抽取模型, 供应关系识别模型]
    skills: [工商数据采集, 合同证据抽取, 舆情事件抽取]
    workflows: [关系候选审核, 冲突关系裁决]
  runtime_evidence:
    scenario_count: 4
    query_count_30d: 524
    success_rate: 0.84
    review_pass_rate: 0.91
    evidence_coverage: 0.79
  gaps:
    - 非结构化公告中的供应关系召回不足
    - 部分供应关系缺少原始证据
    - 企业别名导致关系重复
  generation_hints:
    inputs: [企业, 零部件, 风险事件]
    outputs: [关系图, 关系解释, 证据引用, 治理候选]
    constraints: [必须显示证据来源, 必须可回钻血缘, 不得直接修改可信事实]
```

两者关系：

```text
业务场景：供应商风险识别
  目标：识别高风险供应商及其影响车型
  依赖能力：企业画像、关系发现、风险评估、影响推演、证据追溯、治理行动

业务能力：关系发现
  支撑场景：供应商风险识别、关联企业分析、车型影响分析、政策影响分析
```

因此，业务场景定义"为什么需要"，业务能力定义"靠什么复用"；业务能力可以被 AI 推荐，但必须由 FDE 确认命名、边界和复用价值。

#### 2.4.5 一级视图：场景卡片墙

左侧栏（业务场景专属）：

| 控件 | 功能 | 说明 |
|---|---|---|
| 搜索场景 | 关键词实时过滤场景列表 | 匹配场景名称和描述 |
| 时间窗口 | 近 7 天 / 近 30 天 / 近 90 天 / 全部 | 影响提问历史、成功率和缺口统计的计算范围 |
| 健康状态 | 红/黄/绿 checkbox | 按健康度过滤卡片墙 |
| 场景导航列表 | 带健康色点和可回答率的快捷列表 | 点击直接进入场景详情 |

其他工作区左侧栏保持通用筛选（业务域 + 本体版本 + 时间窗口）。

每个 active Scenario 一张卡片，按健康度排序（红优先）：

| 区域 | 内容 |
|---|---|
| 标题 | 场景名称 |
| 能力指标 | 可回答率（成功回答 / 总提问）、覆盖实体数 / 总需求实体数 |
| 健康状态 | 绿（>90%）/ 黄（60-90%）/ 红（<60%） |
| 缺口摘要 | Top 1-2 GapSignal |
| 最近活动 | 最近 N 次提问的成功/失败趋势 |

#### 2.4.6 二级视图：场景详情

| 板块 | 内容 | 数据来源 |
|---|---|---|
| 场景定义 | 描述、涉及的 EntityType/Relation/Rule | ScenarioView |
| 回答能力 | 该场景下的 QueryView 列表 + 每个 QueryView 的可回答状态 | [事实消费] QueryView |
| 提问历史 | 最近 N 次真实提问、回答结果、耗时、引用证据数 | [业务推理] ReasoningTrace |
| 缺口清单 | 该场景累积的 GapSignal 列表（按频次排序） | [业务推理] GapSignal |
| 数据覆盖 | 涉及 EntityType 的实例数、字段覆盖率、来源健康度 | [采集适配] + [事实入库] |
| 质量状态 | verified / unverified / conflicted / rejected 分布 | [事实入库] quality_state |
| 推荐动作 | 基于缺口生成的 ActionRequest（补采、审核、本体调整） | [业务推理] → 治理候选 |

#### 2.4.7 三级视图：单次提问回放

点击提问历史中的某条记录，展示完整 ReasoningTrace：
- Intent → Plan → OAG Query → Rule Evaluation → Answer
- 命中了哪些事实、缺失了什么、规则是否通过
- 链接到 [溯源治理] 的证据回钻

#### 2.4.8 与首页的关系

首页 L3 场景卡片 = 业务场景工作区的入口摘要。点击首页场景卡片默认先筛选 / 高亮首页业务孪生摘要图中的相关 EntityType 与 RelationType；点击“进入场景”再跳转到对应场景详情。

#### 2.4.9 支撑能力面板

场景详情页底部展示"支撑该场景的能力链条"，回答"靠什么做到的、哪里断了"。这是"能力"在工作台中唯一的显现位置 — 不设独立页面，能力只在场景语境中被评估。

钻取路径：

```
场景红了（可回答率下降）
  → 支撑能力面板：哪个能力环节异常
    → 组件详情：具体是模型 OOM、Skill 限流、还是数据源断供
      → 链接到 [飞轮治理] 发起治理候选
```

面板内容：

| 能力环节 | 展示内容 | 数据来源 |
|---|---|---|
| 数据供给 | 该场景依赖的数据源列表、采集成功率、最近失败 | [采集适配] SupplyRun |
| 事实质量 | 涉及实体的 quality_state 分布、冲突数、审核积压 | [事实入库] QualityState |
| 模型能力 | 相关模型版本、准确率、最近评测结果 | [本体封装] ModelProfile |
| 技能执行 | 相关 Skill 成功率、平均耗时、最近异常 | [采集适配] SkillRunTrace |
| 推理链路 | 该场景的推理成功率、平均步骤数、常见失败点 | [业务推理] ReasoningTrace |
| 规则覆盖 | 涉及的 Rule 是否完备、是否有未覆盖的判断逻辑 | [本体契约] LogicDef |

能力命名：FDE 可为一组协同组件起业务名称（如"关系发现"、"风险评估"），存储为 WorkbenchSnapshot 中的 CapabilityLabel。这只是标签，不是本体实体。一个 CapabilityLabel 可跨多个场景复用，支持反向查询"哪些场景依赖此能力"。

反向路径：在 [飞轮治理] 的变更影响分析中，当某个组件升级或异常时，通过 CapabilityLabel 反向定位受影响的场景列表。

---

### 2.5 飞轮治理

把运行过程沉淀成可复用资产和可执行治理动作，承载四象闭环中的"转"。展示运行信号、能力缺口、数据资产、治理候选、异常 inbox 和飞轮健康度。

#### 2.5.1 定位

飞轮治理是 FDE / Reviewer / DataArchitect 的"做"工作台——前面三个工作台是"看"（看骨架、看场景、看实例），治理是把看到的差异翻译成动作。它不产生新的认知内容，只搬运、归因、裁决。

四类输入收敛到这里：

| 输入 | 来源 | 处置 |
|---|---|---|
| 实例异常 | 事实入库 ReviewTask、冲突、断链 | 异常 inbox → Reviewer 裁决 |
| 缺口信号 | 业务推理 GapSignal、采集失败、推理失败 | 归因 → 本体候选 / 采集补任务 |
| 资产候选 | AI 聚类的 ScenarioCandidate / OntologyCandidate / CapabilityLabel | FDE 确认 → 沉淀 |
| 治理动作 | 上述三类的执行项 | 派发到对应模块（[采集适配] / [本体引擎] / [事实入库]）|

#### 2.5.2 异常 inbox

承载 [事实入库] 的 ReviewTask 与运行链路上的所有不健康事实。Reviewer 默认入口；FDE / DataArchitect 也可见。

```
候选 / 异常进入队列 → Reviewer 查看证据和上下文 → 批准/修正/拒绝 → quality_state 更新
```

inbox 分四类：

| 类型 | 触发 | 处理动作 |
|---|---|---|
| 待审 | 新候选事实 quality_state=unverified | 批准 / 修正 / 拒绝 |
| 冲突 | 同 identity 异源异值 | 裁决取哪个值 |
| 断链 | 应有属性/关系无来源 | 触发采集补任务 |
| 规则失败 | 规则触发但未通过校验 | 调整规则参数或修正事实 |

核心内容：
- 队列优先级（P0 冲突 > P1 缺证据 > P2 不确定 > P3 抽检）
- 详情面板（候选值、原始证据、模型意见、冲突对比、已有事实）
- 批量操作（批量批准/拒绝）
- 修正操作（修改候选值后批准）
- 统计（通过率、修正率、拒绝率、平均处理时间、积压量）

跳转：点开具体异常项 → 跳到业务版图实例视图的对应实例 360°，承载"上下文回路条 + 单条裁决"的复合操作。处理完毕回到 inbox 处理下一项。

边界：不直接改 Registry，审核决定后由 [事实入库] ReviewDecision Handler 执行写入。

#### 2.5.3 三类审核的去向区分

异常 inbox 是数据审核的承载点，与本体审核、治理审核保持解耦：

| 审核类型 | 对象 | 操作主体 | 落在哪 |
|---|---|---|---|
| 数据审核 | 事实 / 关系 / 属性值（实例层） | Reviewer | 飞轮治理 → 异常 inbox |
| 本体审核 | EntityType 契约变更（类型层） | DataArchitect | 业务版图 → 本体审批面板 |
| 治理审核 | 飞轮候选（场景候选 / 资产候选 / 治理动作） | FDE | 飞轮治理 → 候选审议 |

事实入库走 `quality_state=unverified` 入 Registry，不阻塞写入。Reviewer 在 inbox 异步推进 quality_state，与本体审核完全解耦。

#### 2.5.4 缺口归因与本体候选

将 GapSignal、采集失败、推理失败、冲突模式等运行信号，归因到缺失或错误的 EntityType / Property / Relation / Rule，生成 OntologyCandidate。FDE 在此审议候选，确认后送 DataArchitect 审批（落到业务版图骨架视图的本体审批面板）。

#### 2.5.5 数据资产清单

沉淀飞轮运行过程中产出的可复用数据资产：ScenarioFeedbackDataset、OntologyFeedbackDataset、Skill/Action Dataset、Query Dataset、Review Dataset 等。FDE 可命名、归档、复用。资产仅作为 WorkbenchSnapshot 存储，不进入 L0 本体。

#### 2.5.6 治理动作执行

按归因结果派发动作到对应模块：补采任务给 [采集适配]、本体变更给 [本体引擎]、审核加权给 [事实入库] 审核子系统。每个动作有 owner、SLA、状态跟踪，闭环回飞轮 dataset。

