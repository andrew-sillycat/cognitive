# Nexus 工作空间外壳 实现计划

> 设计见 `docs/engineering/superpowers/specs/2026-07-03-nexus-workspace-shell-design.md`

**Goal:** 新建 Nexus 工作空间独立外壳（侧栏 + 导航 + 与治理双向切换），功能页为占位。

**Architecture:** 新 feature `features/workspace/`（layout/components/views），与 `features/cognitive/` 平级；`/workspace` 路由树；根 redirect 改为 `/workspace/overview`。

**Tech Stack:** Vue 3 + TS + Naive UI + vue-router；复用 cognitive 深色 token 与 nav 样式规范。

---

## 文件结构

- 新建 `features/workspace/layout/WorkspaceLayout.vue`
- 新建 `features/workspace/components/WorkspaceNav.vue`
- 新建 `features/workspace/views/WorkspaceOverviewView.vue`
- 新建 `features/workspace/views/WorkspacePlaceholderView.vue`
- 改 `router/index.ts`
- 改 `features/cognitive/components/CognitiveNav.vue`
- 改 `packages/i18n/src/locales/{zh-CN,en-US}/cognitive.ts`

---

### Task 1: i18n — workspace.* keys

**Files:** Modify `packages/i18n/src/locales/zh-CN/cognitive.ts`、`packages/i18n/src/locales/en-US/cognitive.ts`

- [ ] 在两个文件的 `cognitive` 对象里，`nav` 同级新增 `workspace` 子对象（brandName/brandTagline/nav.*/overview.*/placeholder.*），键值见 spec §6。
- [ ] 确认结构与文件现有嵌套一致（对象字面量，非扁平）。

### Task 2: 占位与总览视图

**Files:** Create `features/workspace/views/WorkspacePlaceholderView.vue`、`features/workspace/views/WorkspaceOverviewView.vue`

- [ ] `WorkspacePlaceholderView.vue`：读 `route.meta.titleKey`，用 `NResult status="info"` 显示标题 + `cognitive.workspace.placeholder.desc`。无 titleKey 时回退 `placeholder.title`。
- [ ] `WorkspaceOverviewView.vue`：`NResult` 或简单欢迎块，显示 `overview.welcome` + `overview.desc`。不含任何指标数字。
- [ ] 两视图 `<style lang="scss" scoped>`，配色用 cognitive token（`--ink/--muted/--panel` 等，父层 WorkspaceLayout 提供）。

### Task 3: WorkspaceNav

**Files:** Create `features/workspace/components/WorkspaceNav.vue`

- [ ] 结构镜像 `CognitiveNav.vue`：`.nav-zone`(分组标题) + `router-link.nav-item`。
- [ ] 导航项（name / icon / label）：
  - overview：`WorkspaceOverview` ⌂ overview（独立首项，无分组标题）
  - 工作准备(groupPrep)：`WorkspaceData` 📊 data / `WorkspaceTools` 🔧 tools / `WorkspaceKnowledge` 📁 knowledge
  - 工作技能(groupSkills)：`WorkspaceSkills` ⚡ skills / `WorkspaceScripts` 📜 scripts / `WorkspaceRules` 📐 rules
  - Agent(groupAgent)：`WorkspaceAgentDefine` 🤖 agentDefine / `WorkspaceAgentTest` 🧪 agentTest
  - 应用(groupApps)：`WorkspaceTasks` 📋 tasks / `WorkspaceApps` 🚀 apps
- [ ] 底部治理切换：`router-link` 或 button → `{ path: '/cognitive' }`，label `nav.switchToGovernance`，图标 ⇄，样式参考 mock `.ws-exit`（紫色调 `--purple:#a78bfa`），置于 nav 底部（`margin-top:auto`）。
- [ ] `isActive` 用 `route.name === name`（无子路由聚合需求）。
- [ ] 复用 CognitiveNav 的 `.nav-item/.nav-zone/.nav-icon/.nav-label/.active` SCSS（复制到本组件 scoped style）。

### Task 4: WorkspaceLayout

**Files:** Create `features/workspace/layout/WorkspaceLayout.vue`

- [ ] 结构镜像 `CognitiveCenterLayout.vue`：`.workspace-layout`(深色 token 块 + 栅格背景，复制 cognitive 那段) → `aside.sidebar`(brand 两行 `workspace.brandName`/`brandTagline` + `<WorkspaceNav/>`) → `section.main`(`n-config-provider :theme="darkTheme"` + `router-view`)。
- [ ] 侧栏宽度可比 cognitive 略宽（mock 180px；cognitive 是 148px）。取 168px，保证分组标题+图标+label 不挤。
- [ ] 深色 token 块（`--ink/--paper/--paper-2/--panel/--line/--graph/--purple…`）从 CognitiveCenterLayout 复制到 `.workspace-layout`。

### Task 5: Router

**Files:** Modify `router/index.ts`

- [ ] 根 `/` redirect 由 `/cognitive` 改为 `/workspace/overview`。
- [ ] 新增 `/workspace` 记录：component `WorkspaceLayout`，children：
  - `''` redirect `overview`
  - `overview` name `WorkspaceOverview` → WorkspaceOverviewView
  - 其余 10 项 → WorkspacePlaceholderView，各带 `meta: { titleKey: 'cognitive.workspace.nav.<x>' }`，name 见 Task 3。
- [ ] 保留 `/cognitive` 全树不变。

### Task 6: 治理侧切换入口

**Files:** Modify `features/cognitive/components/CognitiveNav.vue`

- [ ] nav 底部新增 `router-link` → `{ path: '/workspace/overview' }`，label `cognitive.workspace.nav.switchToWorkspace`，图标 ⇄，紫色调样式（与 WorkspaceNav 切换项对称）。
- [ ] 用 `margin-top:auto` 或末尾放置；`.cognitive-nav` 若非 flex 撑满需微调（当前是 `f-column`，加 `min-height` 或直接末尾追加即可）。

### Task 7: 验证

- [ ] `cd apps/web-pc && npx vue-tsc --noEmit` 通过（无新增类型错误）
- [ ] `pnpm dev:web-pc` 起服务，按 spec §9 手测 8 条：默认落地、5 组导航、active、占位、双向切换、配色、无假数据。

---

## Self-Review 检查

- Spec §7 改动文件 7 个 ↔ 本计划 Task 1–6 覆盖，Task 7 验证：全覆盖。
- route name 命名一致：`Workspace<PascalCase>`（Task 3 与 Task 5 对齐）。
- 无 TBD / 占位描述。
- 无后端接口、无样例数据（符合红线）。
