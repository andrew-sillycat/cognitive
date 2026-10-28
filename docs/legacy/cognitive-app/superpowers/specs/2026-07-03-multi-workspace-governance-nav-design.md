# 多 Workspace 侧栏 + 全局治理入口 设计

> 日期：2026-07-03
> 范围：`dintal-harvest-app/apps/web-pc/src/features/cognitive` 导航与路由重构
> 红线：只在 dintal-harvest-app 改；现有功能 view 不重写，只重组入口

## 1. 背景与定位

当前认知中心侧栏三域九功能平铺，治理重载功能（术语/数据注册/元数据中心/本体工作台）与 Workspace 轻量功能（对话/熔炉/编排/入图）混在一起，用户进来被治理入口淹没。

重新定位：
- **Nexus（Workspace，多个）**：面向业务域，业务侧 AI 协作。多个工作空间，侧栏可切换
- **Dintal（治理，全局一个）**：面向数据/治理域，企业治理底座。全局唯一，所有 Workspace 共用

关系：治理是全局底座，Workspace 按业务域划分消费治理产出。

## 2. 目标侧栏形态

```
┌──────────────────────────┐
│ Nexus                    │  ← logo（对外品牌，两行）
│ 企业 AI 工作空间          │
├──────────────────────────┤
│ 工作空间                  │  ← 区标题
│ ◉ 默认工作空间   [active] │     多个可切换（先 1 个默认）
│ ○ （业务域 B …）          │     后端 business-domains 补齐后多域
│ + 新建工作空间            │
├──────────────────────────┤
│ [工作空间] [数据治理]     │  ← 底部 2 个 tab，决定主区显哪类内容
└──────────────────────────┘
```

**侧栏始终不动**：上方 Workspace 列表 + 底部 2 tab（工作空间 | 数据治理）。点底部 tab 切换主区内容模式，不离开当前外壳。

## 3. 主区两种模式（侧栏不动）

底部 2 tab 决定主区模式：

### 3.1 工作空间模式（默认）
选中底部"工作空间" + 选中上方某 Workspace → 主区显该 Workspace 功能页（顶部子 tab 切）：
- AI 展览坊（对话）
- AI 熔炉坊
- 能力编排
- 知识入图
- 实例图谱（本域过滤，后续）
- 知识溯源（本域过滤，后续）

### 3.2 治理模式
选中底部"数据治理" → 主区显全局治理工作台（顶部子 tab 切 4 块）：

| 治理块 | 含功能页（现有 view 复用） |
|---|---|
| 数据接入 | 数据注册（MetamodelBaseView）、采集调度（CollectionScheduleView）、文件目录采集器、文件资产处理 |
| 元数据治理 | 元数据中心（MetaGovernanceView）、知识溯源（KnowledgeLineageView，全局） |
| 术语字典 | 数据术语（GlossaryView） |
| 本体图谱 | 本体工作台（BusinessMapView）、实体工作台、建实体/建关系/属性详情、实例图谱（InstanceGraphView，全局）、能力注册表（AiFoundationView）、模型包装载（ModelPackLoadingView） |

治理工作台不绑业务域，全局视图。

## 4. 路由设计（子路由方案 B）

主区切换用**子路由**（非 v-if 条件渲染），好处：URL 可定位到具体子页、可分享、keep-alive 保状态。

### 4.1 路由结构

```
/cognitive                         → CognitiveCenterLayout（侧栏 + 主区 router-view）
├─ /cognitive/workspace            → Workspace 模式容器（顶部子 tab）
│   ├─ /cognitive/workspace/chat        → AgentChatView
│   ├─ /cognitive/workspace/forge       → AiWorkbenchView
│   ├─ /cognitive/workspace/orchestrate → CapabilityOrchestrationView
│   ├─ /cognitive/workspace/into-graph  → KnowledgeIntoGraphView
│   ├─ /cognitive/workspace/instance    → InstanceGraphView（本域，后续过滤）
│   └─ /cognitive/workspace/lineage     → KnowledgeLineageView（本域，后续过滤）
├─ /cognitive/governance           → 治理工作台容器（顶部 4 块 tab）
│   ├─ /cognitive/governance/intake     → 数据接入块（内嵌 MetamodelBaseView + CollectionScheduleView tab）
│   ├─ /cognitive/governance/metadata   → 元数据治理块（MetaGovernanceView + Lineage）
│   ├─ /cognitive/governance/terms      → 术语字典块（GlossaryView）
│   └─ /cognitive/governance/ontology   → 本体图谱块（BusinessMap + InstanceGraph + AiFoundation + ModelPack）
└─ 默认 redirect → /cognitive/workspace/chat
```

### 4.2 现有路由保留（兼容）
现有 `CognitiveGlossary`/`CognitiveMetamodel` 等路由名保留，加 redirect 到新治理子路由，避免外部链接失效。例如 `/cognitive/glossary` → redirect `/cognitive/governance/terms`。

### 4.3 建模子流程路由
`map/entity/:entityType`、`map/create-entity`、`map/create-relation`、`map/entity/:entityType/property/:propertyKey`、`map/entity/:entityType/sources/file/:assetId`、`metamodel/collector/:collectorId` 这些是功能页内的子流程，保持原路径，从治理块内跳转进入。

## 5. 组件结构

```
CognitiveCenterLayout.vue          ← 外壳：侧栏 + 主区 router-view
├─ CognitiveNav.vue（重构）         ← 侧栏：Workspace 列表 + 底部 2 tab
│   ├─ Workspace 列表（上方，v-for，先 1 个默认）
│   └─ 底部 2 tab：工作空间 | 数据治理
├─ WorkspaceLayout.vue（新）        ← Workspace 模式容器：顶部子 tab + router-view
└─ GovernanceLayout.vue（新）       ← 治理模式容器：顶部 4 块 tab + router-view
```

### 5.1 模式切换状态
底部 2 tab 切换 = 切换路由到 `/cognitive/workspace/*` 或 `/cognitive/governance/*`。不单独维护 ref，靠路由驱动：
- 当前路由在 `/cognitive/workspace/**` → 底部"工作空间"tab 高亮
- 当前路由在 `/cognitive/governance/**` → 底部"数据治理"tab 高亮

### 5.2 Workspace 切换状态
当前 Workspace 域 id 存 route query 或 store（如 `?ws=domainA`）。先单默认 Workspace，该状态暂不生效，框架预留。

## 6. Workspace 多个来源

后端 `GET /api/cognitive/business-domains` 当前返回空 `items: []`。

**分阶段：**
- **阶段 1（本期）**：侧栏 Workspace 列表硬编码 1 个"默认工作空间"，切换器框架可用，点进 Workspace 模式显全部 Workspace 功能（不绑域过滤）
- **阶段 2（后端补域后）**：business-domains 返回多域 → 侧栏 v-for 渲染多 Workspace，选中后 Workspace 功能页按域过滤（实例图谱/溯源等加 domain 参数）

本期只做阶段 1。

## 7. 改动文件

| 文件 | 改动 |
|---|---|
| `router/index.ts` | 重构子路由：workspace/* 与 governance/* 两组；旧路由名加 redirect |
| `layout/CognitiveCenterLayout.vue` | 侧栏外壳保留；主区 router-view 不变；brand logo 两行（已改） |
| `components/CognitiveNav.vue` | 重构：Workspace 列表 + 底部 2 tab（工作空间/数据治理） |
| `layout/WorkspaceLayout.vue`（新） | Workspace 模式容器：顶部子 tab（对话/熔炉/编排/入图/实例/溯源）+ router-view |
| `layout/GovernanceLayout.vue`（新） | 治理模式容器：顶部 4 块 tab（数据接入/元数据治理/术语字典/本体图谱）+ router-view |
| `views/*.vue` | 现有 view 大部分不改；MetamodelBaseView/CollectionScheduleView 的 sub-tab（数据注册/采集调度）归到治理"数据接入"块内复用 |
| `packages/i18n/src/locales/{zh-CN,en-US}/cognitive.ts` | 补 Workspace/治理块/底部 tab 的 i18n key |

## 8. 不做

- 不重写现有功能 view（只换容器组织）
- 不做域过滤（阶段 2，后端补域后）
- 不做多 Workspace 创建/管理 UI（阶段 2）
- 不改后端接口
- 不改 dintal-app（红线）

## 9. 验收

1. `cd apps/web-pc && npx vue-tsc --noEmit` 通过
2. 侧栏：上方 Workspace 列表（1 个默认）+ 底部 2 tab（工作空间 | 数据治理）
3. 点"工作空间" → 主区显 Workspace 模式，顶部子 tab 切对话/熔炉/编排/入图等
4. 点"数据治理" → 主区显治理工作台，顶部 4 块 tab 切数据接入/元数据治理/术语字典/本体图谱
5. 切换不离开外壳，侧栏始终在
6. 旧路由（如 `/cognitive/glossary`）自动 redirect 到新治理子路由
7. 建模子流程（建实体/属性详情等）从治理块内可正常进入

## 10. 待确认

- 治理"数据接入"块内：数据注册 + 采集调度 是合并成一个页面带 sub-tab，还是分两个子路由？现有 MetamodelBaseView 已有 sub-tab（数据注册/采集调度），倾向直接复用
- Workspace 模式顶部子 tab：6 个（对话/熔炉/编排/入图/实例/溯源）是否都显，还是先显 4 个核心（对话/熔炉/编排/入图），实例/溯源后续加？
- 默认进入：redirect 到 Workspace 的对话，还是治理的元数据中心？
