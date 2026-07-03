# Nexus 工作空间外壳（Shell + 导航 + 治理切换）设计

> 日期：2026-07-03
> 范围：`dintal-harvest-app/apps/web-pc/src/features/workspace`（新建）+ router + i18n
> 参考 mock：`architecture/40-task-packs/agent_workspace/index.html`（Ontology-Workspace 对标样例）
> 红线：只在 dintal-harvest-app 改；不伪造数据（mock 里的指标数字/徽标计数/用户名均为样例，不落地）

## 1. 定位与本期边界

`index.html` 门户两个主入口：**认知中心**（治理侧，已实现于 `/cognitive`）与 **Agent Workspace**（Nexus 任务驱动工作空间，本期新建）。

重新定位：
- **Nexus 工作空间**：面向业务用户的任务驱动前门（数据/工具/知识 → 技能/脚本/规则 → Agent → 应用）
- **知识治理**：面向 FDE 的治理工作台，已存在于 `/cognitive`

**本期只做**：工作空间**外壳 + 侧栏导航 + 与治理的双向切换**。所有功能页为**占位页**，内容后续逐个补。不接后端、不填样例数字。

导航形态：采用 agent_workspace 的**独立侧栏**（放弃 `2026-07-03-multi-workspace-governance-nav-design.md` 里"共享外壳 + 底部 2 tab"方案）。那份旧 spec 就此作废，以本 spec 为准。

## 2. 侧栏形态（对齐 mock）

```
┌────────────────────────┐
│ Nexus                  │  ← brand（两行：Nexus / 企业 AI 工作空间）
│ 企业 AI 工作空间        │
├────────────────────────┤
│ ⌂ 空间总览              │  ← 独立首项
│                        │
│ 工作准备                │  ← 分组标题
│  📊 数据                │
│  🔧 工具                │
│  📁 知识                │
│ 工作技能                │
│  ⚡ 技能                │
│  📜 脚本                │
│  📐 规则                │
│ Agent                  │
│  🤖 定义                │
│  🧪 测试                │
│ 应用                    │
│  📋 任务                │
│  🚀 发布                │
├────────────────────────┤
│ ⇄ 切换到 知识治理        │  ← 底部切换链接 → /cognitive
└────────────────────────┘
```

- **不做**：mock 里的 nav 徽标计数（11/2/5/4…，样例数字，红线不落地）
- **不做**：mock 底部"👤 张XX · 财政处"（样例用户名，不硬编码；真实用户信息后期从 auth store 接）
- 分组标题、图标沿用 mock；配色沿用 cognitive 深色 token（复用同一套 `--ink/--paper/--panel/--line/--graph…`）

## 3. 路由设计

新增 `/workspace` 路由树，与 `/cognitive` 平级：

```
/workspace                    → WorkspaceLayout（侧栏 + 主区 router-view）
├─ ''      redirect           → /workspace/overview
├─ overview      → WorkspaceOverviewView   空间总览（占位欢迎页，无样例指标）
├─ data          → 占位        数据
├─ tools         → 占位        工具
├─ knowledge     → 占位        知识
├─ skills        → 占位        技能
├─ scripts       → 占位        脚本
├─ rules         → 占位        规则
├─ agent-define  → 占位        Agent 定义
├─ agent-test    → 占位        Agent 测试
├─ tasks         → 占位        任务
└─ apps          → 占位        发布
```

- 除 overview 外，10 个功能页共用**一个占位组件** `WorkspacePlaceholderView.vue`，标题从 `route.meta.titleKey`（i18n key）取，正文统一"功能建设中"。DRY，避免 10 个空壳文件。
- **默认落地**：根 `/` 由现在的 `redirect: /cognitive` 改为 `redirect: /workspace/overview`（Nexus 为对外前门）。`/cognitive` 保持可直达。

## 4. 治理切换（双向）

- **工作空间 → 治理**：WorkspaceNav 底部"⇄ 切换到 知识治理"→ `router.push('/cognitive')`
- **治理 → 工作空间**：在 `CognitiveNav.vue`（或 CognitiveCenterLayout 侧栏底部）加"⇄ 切换到 工作空间"→ `router.push('/workspace/overview')`

两个外壳各自独立 router-view，切换即整壳切换（非嵌套 tab）。

## 5. 组件结构

```
features/workspace/
├─ layout/
│  └─ WorkspaceLayout.vue        ← 外壳：fixed 侧栏 + n-config-provider(darkTheme) + router-view
│                                   镜像 CognitiveCenterLayout 结构，复用同套深色 token
├─ components/
│  └─ WorkspaceNav.vue           ← 侧栏导航：5 组 + 底部治理切换
└─ views/
   ├─ WorkspaceOverviewView.vue  ← 空间总览：欢迎标题 + 建设中说明（不填样例指标）
   └─ WorkspacePlaceholderView.vue ← 通用占位：读 route.meta.titleKey，NResult "功能建设中"
```

- WorkspaceLayout 复用 CognitiveCenterLayout 的深色 token 块与栅格背景（本期直接复制该 CSS 块，保持视觉一致；后续可抽公共 mixin）
- WorkspaceNav 复用 CognitiveNav 的 `.nav-item / .nav-zone / .active` 样式规范
- 占位页用 Naive UI `NResult`（status="info"，说明"功能建设中，敬请期待"）

## 6. i18n

新增 `cognitive.workspace.*`（沿用 cognitive 命名空间，减少文件分裂）：

| key | zh-CN | en-US |
|---|---|---|
| `cognitive.workspace.brandName` | Nexus | Nexus |
| `cognitive.workspace.brandTagline` | 企业 AI 工作空间 | Enterprise AI Workspace |
| `cognitive.workspace.nav.overview` | 空间总览 | Overview |
| `cognitive.workspace.nav.groupPrep` | 工作准备 | Work Prep |
| `cognitive.workspace.nav.data` / `tools` / `knowledge` | 数据 / 工具 / 知识 | Data / Tools / Knowledge |
| `cognitive.workspace.nav.groupSkills` | 工作技能 | Work Skills |
| `cognitive.workspace.nav.skills` / `scripts` / `rules` | 技能 / 脚本 / 规则 | Skills / Scripts / Rules |
| `cognitive.workspace.nav.groupAgent` | Agent | Agent |
| `cognitive.workspace.nav.agentDefine` / `agentTest` | 定义 / 测试 | Define / Test |
| `cognitive.workspace.nav.groupApps` | 应用 | Apps |
| `cognitive.workspace.nav.tasks` / `apps` | 任务 / 发布 | Tasks / Publish |
| `cognitive.workspace.nav.switchToGovernance` | 切换到 知识治理 | Switch to Governance |
| `cognitive.workspace.nav.switchToWorkspace` | 切换到 工作空间 | Switch to Workspace |
| `cognitive.workspace.overview.welcome` | 欢迎使用 Nexus 工作空间 | Welcome to Nexus Workspace |
| `cognitive.workspace.overview.desc` | 任务驱动的企业 AI 工作空间正在建设中 | Task-driven enterprise AI workspace is under construction |
| `cognitive.workspace.placeholder.title` | 功能建设中 | Under Construction |
| `cognitive.workspace.placeholder.desc` | 该功能正在建设中，敬请期待 | This feature is under construction |

zh-CN 与 en-US 同步新增。

## 7. 改动文件

| 文件 | 改动 |
|---|---|
| `features/workspace/layout/WorkspaceLayout.vue` | 新建：外壳 |
| `features/workspace/components/WorkspaceNav.vue` | 新建：侧栏导航 + 治理切换 |
| `features/workspace/views/WorkspaceOverviewView.vue` | 新建：空间总览占位 |
| `features/workspace/views/WorkspacePlaceholderView.vue` | 新建：通用占位页 |
| `router/index.ts` | 新增 `/workspace` 树；根 redirect 改为 `/workspace/overview` |
| `features/cognitive/components/CognitiveNav.vue` | 加"切换到 工作空间"链接 |
| `packages/i18n/src/locales/{zh-CN,en-US}/cognitive.ts` | 补 `workspace.*` key |

## 8. 不做（本期）

- 不接任何后端接口、不填样例指标/徽标计数/用户名
- 不实现 10 个功能页的真实内容（占位）
- 不做 mock 里的搜索框、最近动态、快捷入口卡片（属功能页内容，后续补）
- 不重写现有 cognitive 治理视图
- 不改 dintal-app（红线）

## 9. 验收

1. `cd apps/web-pc && npx vue-tsc --noEmit` 通过
2. 访问 `http://localhost:5175/#/workspace` → 自动落地 `/workspace/overview`，显示 Nexus 侧栏 + 空间总览占位
3. 侧栏 5 组导航项可点，路由切换，active 高亮正确
4. 点任一功能页 → 显示"功能建设中"占位
5. 底部"切换到 知识治理"→ 跳 `/cognitive`（治理外壳）
6. 治理侧"切换到 工作空间"→ 跳 `/workspace/overview`
7. 深色配色与 cognitive 一致
8. 无样例假数据（无 62/5/18/3、无徽标计数、无 张XX）

## 10. 后续（非本期）

- 逐个补功能页真实内容（优先有后端支撑的：数据/知识 → 元数据线）
- 接 auth store 显示真实用户 + 部门
- 多 Workspace（业务域）切换：待后端 `business-domains` 补齐
- overview 指标卡：待后端提供聚合接口
