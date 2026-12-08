# 六入口导航映射(9→6)Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 把左侧导航从 9 个过渡入口收敛为 PRODUCT-UX-MAP-V2 定义的 6 个一级入口,撤掉导航里的第三层(项目快捷列表/实例 chip),旧 URL 全部保持可用。

**Architecture:** 纯前端改动,只动 `CognitiveNav.vue`(导航分组定义 + 模板两块第三层 + 死样式)和删除死模型文件 `cognitiveSections.ts`。路由表一行不改——routeNames 归属映射在导航组件内完成,旧链接天然保留。无后端改动。

**Tech Stack:** Vue 3 `<script setup>` + vue-router(hash 路由)+ SCSS scoped。

**约束(违反即停):**
- 主检出是脏工作区:**禁止** `git reset --hard` / `git clean -fd` / 批量删除未跟踪文件
- 不接 Keycloak,保留本地 mock auth
- 提交只 `git add` 本计划涉及的文件,不带其他在制品
- 验证命令:`pnpm --filter @dintal/web-pc type-check` 和 `pnpm --filter @dintal/web-pc build:dev`(无 vitest,浏览器手工回归按移交文档要求执行)

**规范来源:** `cognitive-document/40-ux-spec/PRODUCT-UX-MAP-V2.md` 第 2、3、7 节。

---

### Task 1: 重写导航分组为 6 个一级入口

**Files:**
- Modify: `cognitive-app/apps/web-pc/src/features/cognitive/components/CognitiveNav.vue`

- [ ] **Step 1: 替换 `<script setup>` 中的 navigationGroups 与 systemItem**

当前文件第 117-142 行(8 个过渡入口 + settings)。整体替换为:

```ts
const navigationGroups = computed<NavigationGroup[]>(() => [
  {
    key: 'main',
    label: '主导航',
    tone: 'workbench',
    items: [
      {
        key: 'home', icon: '◈', label: '我的工作',
        description: '待处理、项目、调研和 AI 对话。',
        to: { name: 'CognitiveHome' },
        routeNames: ['CognitiveHome', 'CognitiveProjects', 'CognitiveFactoryWorkbench', 'CognitiveResearch', 'CognitiveOntologyAiDesign', 'CognitiveAiWorkbench', 'CognitiveAgentChat', 'CognitiveKnowledgeIntoGraph', 'CognitiveKnowledgePipeline', 'CognitivePipelineBackfillDetail', 'CognitiveGraphFormationDetail'],
        children: [
          { key: 'attention', label: '待处理', to: { name: 'CognitiveHome' }, routeNames: ['CognitiveHome'] },
          { key: 'projects', label: '项目', to: { name: 'CognitiveProjects' }, routeNames: ['CognitiveProjects', 'CognitiveFactoryWorkbench'] },
          { key: 'research', label: '调研', to: { name: 'CognitiveResearch' }, routeNames: ['CognitiveResearch'] }
        ]
      },
      {
        key: 'repo', icon: '▦', label: '资源仓库',
        description: '方案包、定义、版本、分支与语义 Diff。',
        to: { name: 'CognitiveEnterpriseOntologyLibrary' },
        routeNames: ['CognitiveEnterpriseOntologyLibrary', 'CognitiveBusinessMap', 'CognitiveOntologyDefinitionLibrary', 'CognitiveJourneyDefinitions', 'CognitiveObjectExplorer', 'CognitiveInstanceGraph', 'CognitiveLineage', 'CognitiveGlossary', 'CognitiveRuleCenter', 'CognitiveExperienceCenter', 'CognitiveCreateEntity', 'CognitiveCreateRelation', 'CognitiveEntityWorkbench', 'CognitivePropertyDetail', 'CognitiveFileAssetProcessing', 'CognitiveDataStandards'],
        children: [
          { key: 'packages', label: '包目录', to: { name: 'CognitiveEnterpriseOntologyLibrary' }, routeNames: ['CognitiveEnterpriseOntologyLibrary'] },
          { key: 'definitions', label: '定义库', to: { name: 'CognitiveOntologyDefinitionLibrary' }, routeNames: ['CognitiveOntologyDefinitionLibrary'] },
          { key: 'objects', label: '对象浏览', to: { name: 'CognitiveObjectExplorer' }, routeNames: ['CognitiveObjectExplorer'] },
          { key: 'journeys', label: 'Journey 定义', to: { name: 'CognitiveJourneyDefinitions' }, routeNames: ['CognitiveJourneyDefinitions'] },
          { key: 'facts', label: '事实图谱', to: { name: 'CognitiveInstanceGraph' }, routeNames: ['CognitiveInstanceGraph'] },
          { key: 'lineage', label: '语义溯源', to: { name: 'CognitiveLineage' }, routeNames: ['CognitiveLineage'] }
        ]
      },
      {
        key: 'gateway', icon: '▤', label: '资源网关',
        description: '数据源、API、MCP 工具、Skill 与连接状态。',
        to: { name: 'CognitiveResourceCatalog' },
        routeNames: ['CognitiveResourceCatalog', 'CognitiveDataSourceWorkbench', 'CognitiveDataSourceAccess', 'CognitiveCollectionSchedule', 'CognitiveMetaGovernance', 'CognitiveAiFoundation', 'CognitiveModelPackLoading', 'CognitiveFileCollector'],
        children: [
          { key: 'catalog', label: '资源目录', to: { name: 'CognitiveResourceCatalog' }, routeNames: ['CognitiveResourceCatalog'] },
          { key: 'ingest', label: '数据接入', to: { name: 'CognitiveDataSourceWorkbench' }, routeNames: ['CognitiveDataSourceWorkbench', 'CognitiveDataSourceAccess', 'CognitiveCollectionSchedule', 'CognitiveMetaGovernance', 'CognitiveFileCollector'] }
        ]
      },
      {
        key: 'validation', icon: '✓', label: '验证推演',
        description: '结构检查、评测、模拟与 What-if 推演。',
        to: { name: 'CognitiveValidationCenter' },
        routeNames: ['CognitiveValidationCenter']
      },
      {
        key: 'delivery', icon: '↗', label: '交付管理',
        description: '选择 Release 与目标 Harness,生成交付包。',
        to: { name: 'CognitiveDeliveryManagement' },
        routeNames: ['CognitiveDeliveryManagement']
      }
    ]
  }
])

const systemItem: NavigationCenter = {
  key: 'settings',
  icon: '⚙',
  label: '系统设置',
  description: '模型、Harness、仓库、权限与个人数据策略。',
  to: { name: 'CognitiveFactorySettings' },
  routeNames: ['CognitiveFactorySettings', 'CognitivePermissionGovernance']
}
```

说明:`CognitiveBusinessMap`(语义地图)只在 repo 的 routeNames 里(高亮归属),不单列二级——旧链接可直达,后续包详情计划会把它并入"内容"视图。

- [ ] **Step 2: 删除项目快捷列表与实例 chip 的脚本**

删除(原文件):`projects` ref、`loadProjects()`、`isProjectActive()`、`onMounted` 的 `void loadProjects()`、`watch(() => route.name, ...)`、`activeInstance` computed、`openInstanceList()`、`useRouter` 与 `listFactoryWorkspaces`/`BackendStateEnum` import、`onMounted`/`watch` import。保留 `activeCenterKey`、`isCenterActive`、`isCenterExpanded`、`toggleCenter`、`isSubnavActive`。

删除后 `<script setup>` 的 import 应为:

```ts
import { t } from '@dintal/i18n'
import { computed, ref } from 'vue'
import { useRoute, type RouteLocationRaw } from 'vue-router'
```

- [ ] **Step 3: 删除模板里的两块第三层**

删除模板中 `nav-instance-context` 块(原 43-46 行)和 `nav-project-list` 块(原 47-57 行)。保留:nav-item、router-link、展开/收起按钮、`nav-subnav` 子链接渲染。

- [ ] **Step 4: 删除死样式**

删除 `.nav-instance-context`、`.nav-instance-label`、`.nav-project-list`、`.nav-project-link`、`.nav-project-dot` 全部 SCSS 规则,以及 `.cognitive-nav.collapsed` 和媒体查询里对 `.nav-project-list`、`.nav-instance-context` 的 `display:none` 引用。

- [ ] **Step 5: type-check + build**

```bash
cd /Users/andredw/workspace/cognitive/cognitive-app
pnpm --filter @dintal/web-pc type-check
pnpm --filter @dintal/web-pc build:dev
```

预期:vue-tsc 无输出;build 成功。

- [ ] **Step 6: 浏览器回归(DOM 断言)**

dev server 跑着(5175),对 http://127.0.0.1:5175 执行:

```js
// 6 个一级入口 + 系统设置
[...document.querySelectorAll('.nav-domain-link .nav-domain-label')].map(e => e.textContent)
// 预期: ["我的工作","资源仓库","资源网关","验证推演","交付管理","系统设置"]
```

逐个打开旧 URL,确认高亮父级:

| URL | 预期高亮 |
|---|---|
| `/#/cognitive/business-map` | 资源仓库 |
| `/#/cognitive/research` | 我的工作 |
| `/#/cognitive/data-source-workbench` | 资源网关 |
| `/#/cognitive/validation` | 验证推演 |
| `/#/cognitive/delivery` | 交付管理 |
| `/#/cognitive/permission-governance` | 系统设置 |

再按移交文档手工回归:路由切换、折叠导航(收起后只显图标)、日/夜主题、刷新、浏览器后退。

- [ ] **Step 7: Commit**

```bash
cd /Users/andredw/workspace/cognitive
git add cognitive-app/apps/web-pc/src/features/cognitive/components/CognitiveNav.vue
git commit -m "feat(nav): 9 个过渡入口收敛为 6 个一级入口,撤掉导航第三层

Co-Authored-By: Claude Opus 4.8 <noreply@anthropic.com>"
```

---

### Task 2: 删除死模型文件 cognitiveSections.ts

**Files:**
- Delete: `cognitive-app/apps/web-pc/src/features/cognitive/model/cognitiveSections.ts`

- [ ] **Step 1: 确认无引用**

```bash
grep -rln "cognitiveSections\|CognitiveSectionEnum" /Users/andredw/workspace/cognitive/cognitive-app/apps/web-pc/src/
```

预期:只列出文件自身。(2026-10-08 已验证无引用;执行时复核。)

- [ ] **Step 2: 删除并验证**

```bash
rm /Users/andredw/workspace/cognitive/cognitive-app/apps/web-pc/src/features/cognitive/model/cognitiveSections.ts
cd /Users/andredw/workspace/cognitive/cognitive-app && pnpm --filter @dintal/web-pc type-check
```

预期:无输出。

- [ ] **Step 3: Commit**

```bash
cd /Users/andredw/workspace/cognitive
git add -u cognitive-app/apps/web-pc/src/features/cognitive/model/
git commit -m "chore(nav): 删除旧导航死模型 cognitiveSections

Co-Authored-By: Claude Opus 4.8 <noreply@anthropic.com>"
```

---

## 后续计划(不在本计划内,各自单独成计划)

1. 资源仓库包详情页(包目录卡片化:方案包/知识包两类 + 内容/版本/依赖/评审分段,EnterpriseOntologyLibraryView 改造 + BusinessMapView 并入内容视图)
2. 项目工作区三栏(对话中间栏 + 变更集面板,AgentChat/AiWorkbench 并入)
3. 验证推演实例化(推演实例创建/切片/报告,只读沙盒)
4. 交付向导 + HarnessAdapter 协议(能力探测替代"未接入"静态)
5. 资源网关目录(主类型分段 + 状态机 + 标签过滤,ResourceCatalog/DataSourceWorkbench 合并)
6. 记忆三层(个人偏好/项目记忆/企业知识)+ 本地优先写
7. 品牌命名统一(左上角"业务版图" → 产品名待定)
