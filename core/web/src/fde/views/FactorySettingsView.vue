<template>
  <section class="settings-page" aria-label="系统设置">
    <header class="page-hero">
      <div class="hero-main">
        <h1>设置</h1>
        <p>统一管理企业工作区权限边界、外部数据与工具连接、AI 模型底座、模型包版本及草稿发布治理门禁。</p>
      </div>
      <div class="hero-stats" aria-label="平台运行态摘要">
        <div class="stat-pill">
          <span>生效本体</span>
          <b>{{ ontologyBadge }}</b>
        </div>
        <div class="stat-pill">
          <span>AI 模型底座</span>
          <b>{{ aiBadge }}</b>
        </div>
        <div class="stat-pill">
          <span>代码仓同步</span>
          <b>{{ repoConfigured ? '已接入仓库' : '本地托管' }}</b>
        </div>
      </div>
    </header>

    <div class="settings-work">
      <div class="settings-left-col">
        <section class="modules-grid" aria-label="系统设置项">
          <article v-for="item in settings" :key="item.key" class="module-card" @click="open(item.route)">
            <div class="setting-icon" aria-hidden="true">
              <svg viewBox="0 0 24 24"><path :d="item.iconPath" /></svg>
            </div>
            <div class="setting-copy">
              <div class="card-title-row">
                <h2>{{ item.title }}</h2>
                <span v-if="item.meta" class="meta-tag">{{ item.meta }}</span>
              </div>
              <p>{{ item.description }}</p>
            </div>
            <button type="button" class="go-btn" @click.stop="open(item.route)">
              管理 <span aria-hidden="true">→</span>
            </button>
          </article>
        </section>

        <section class="runtime-modes-panel" aria-label="内核子系统与多形态运行架构">
          <div class="modes-head">
            <h2>Cognitive 共享业务内核装配矩阵</h2>
            <span>同一套本体元模型与规则契约支持个人端离线与企业服务端协同运行</span>
          </div>
          <div class="modes-grid">
            <div class="mode-tile">
              <strong>OAG 统一事实查询层</strong>
              <span>整合单对象、ObjectSet 集合、CypherLite 图关系遍历与五锚点证据溯源，统一强制权限与业务时点。</span>
            </div>
            <div class="mode-tile">
              <strong>受控 Action 与推导链</strong>
              <span>一切事实变更经 Action 校验准入门禁并留存精确参数推导链，支持历史基线复算与 Overlay 假设推演。</span>
            </div>
            <div class="mode-tile">
              <strong>Solution 场景编译发布</strong>
              <span>业务方案预检通过后自动编译多阶段可执行 SceneView 工作台，实现从制度蓝图到作业界面的闭环交付。</span>
            </div>
          </div>
        </section>
      </div>

      <aside class="runtime-aside" aria-label="平台治理门禁与环境基线">
        <div class="aside-card">
          <h2>运行环境与模型基线</h2>
          <div class="kv-rows">
            <div class="kv-row">
              <span>当前本体领域</span>
              <code>{{ draftInfo.domain }}</code>
            </div>
            <div class="kv-row">
              <span>模型版本 / 基线</span>
              <code>{{ draftInfo.version }} · {{ draftInfo.base }}</code>
            </div>
            <div class="kv-row">
              <span>共享草稿状态</span>
              <b>{{ draftInfo.status }}</b>
            </div>
            <div class="kv-row">
              <span>代码仓库状态</span>
              <code>{{ repositoryLabel }}</code>
            </div>
          </div>
        </div>

        <div class="aside-card grow">
          <h2>企业认知治理门禁规范</h2>
          <ul class="gate-list">
            <li>
              <strong>草稿与生效模型双态隔离</strong>
              <span>所有对象、关系、行动与方案修改均在租户共享草稿内演进，经 Modelcheck 与边合法性预检后方可原子发布。</span>
            </li>
            <li>
              <strong>Agent 零直写与异人复核（SoD）</strong>
              <span>智能体仅起草带五锚点证据的《待核实单》，高风险业务终审强制异人复核（Checker ≠ Maker）。</span>
            </li>
            <li>
              <strong>最小权限 OSDK 与 MCP 暴露</strong>
              <span>外部应用与智能体通过开发者控制台按勾选范围消费契约，越界访问统一拦截。</span>
            </li>
          </ul>
          <div class="quick-links">
            <router-link class="quick-btn primary" :to="{ name: 'CognitiveSolutionDesigner', query: context }">
              打开方案设计器 →
            </router-link>
            <router-link class="quick-btn" :to="{ name: 'CognitiveDeveloperConsole', query: context }">
              开发者控制台 ↗
            </router-link>
          </div>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { getAiFoundationSummary } from '../api/businessMap.api'
import { getFactoryRepositoryStatus } from '../api/factoryWorkspace.api'
import { getOntologyDraft } from '../api/ontologyDesign.api'
import { workspaceQuery } from '../composables/workspaceQuery'
import { ServiceStateEnum } from '../types'

const router = useRouter()
const route = useRoute()
const context = computed(() => workspaceQuery(route.query))

const repositoryLabel = ref('正在读取仓库配置…')
const repoConfigured = ref(false)
const ontologyBadge = ref('读取中…')
const aiBadge = ref('读取中…')
const draftInfo = reactive({
  domain: '—',
  version: '—',
  base: '—',
  status: '读取中…',
})

const settings = computed<
  Array<{ key: string; iconPath: string; title: string; meta?: string; description: string; route: RouteLocationRaw }>
>(() => [
  {
    key: 'groups',
    iconPath: 'M3 6h6l2 2h10v12H3zM3 12h18',
    title: '分组管理',
    meta: '主题归集',
    description: '按业务域跨类型统一组织术语、对象类型、关系类型、规则逻辑与函数契约。',
    route: { name: 'CognitiveGroups', query: route.query },
  },
  {
    key: 'permission',
    iconPath: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10zm-3-10 2 2 4-4',
    title: '用户与权限',
    meta: 'RBAC · SoD',
    description: '配置岗位角色、项目空间范围、本体资产编辑权限及高风险行动异人审批策略。',
    route: { name: 'CognitivePermissionGovernance' },
  },
  {
    key: 'resource',
    iconPath: 'M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7',
    title: '数据与连接',
    meta: '数据源 · 外部接口',
    description: '统一管理物理数据库、文件影像库、外部系统 API/Webhook 与 MCP 连接器的凭据托管、同步管道及本体供数对账。',
    route: { name: 'CognitiveResourceCatalog', query: context.value },
  },
  {
    key: 'ai',
    iconPath: 'M12 3v3m0 12v3M3 12h3m12 0h3M6.3 6.3l2.1 2.1m7.2 7.2 2.1 2.1M17.7 6.3l-2.1 2.1M8.4 15.6l-2.1 2.1M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6z',
    title: '模型与 AI 基础',
    meta: aiBadge.value !== '读取中…' ? aiBadge.value : undefined,
    description: '查看大模型与任务算子注册表、认知能力主备绑定、推理延迟与月度配额消耗。',
    route: { name: 'CognitiveAiFoundation', query: context.value },
  },
  {
    key: 'model',
    iconPath: 'M12 2 3 7v10l9 5 9-5V7L12 2Zm0 20V12M3 7l9 5 9-5',
    title: '模型包管理',
    meta: draftInfo.version !== '—' ? `v${draftInfo.version}` : undefined,
    description: '查看当前加载的领域模型包版本、Schema 迁移历史与运行环境装配状态。',
    route: { name: 'CognitiveModelPackLoading', query: context.value },
  },
  {
    key: 'repository',
    iconPath: 'M6 3v12M18 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM6 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6zm12-12a9 9 0 0 1-9 9',
    title: '代码仓库与企业本体库',
    description: repositoryLabel.value,
    route: { name: 'CognitiveEnterpriseOntologyLibrary' },
  },
  {
    key: 'governance',
    iconPath: 'M9 11l3 3L22 4M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11',
    title: '质量与发布规则中心',
    meta: '门禁校验',
    description: '定义草稿静态检查、供数缺口阻断、形式化验证、版本发布与安全回滚门禁。',
    route: { name: 'CognitiveRuleCenter' },
  },
])

onMounted(async () => {
  const [repoRes, draftRes, aiRes] = await Promise.allSettled([
    getFactoryRepositoryStatus(),
    getOntologyDraft(),
    getAiFoundationSummary(),
  ])

  if (repoRes.status === 'fulfilled' && repoRes.value.state === ServiceStateEnum.Ready && repoRes.value.data) {
    const { configured, owner, repository, branch } = repoRes.value.data
    repoConfigured.value = Boolean(configured)
    repositoryLabel.value = configured
      ? ['已配置', [owner, repository].filter(Boolean).join('/'), branch].filter(Boolean).join(' · ')
      : '未配置外部代码仓库（当前使用内置模型存储）'
  } else {
    repositoryLabel.value = '未配置外部代码仓库'
  }

  if (draftRes.status === 'fulfilled') {
    const doc = draftRes.value
    ontologyBadge.value = `${doc.domain} v${doc.version}`
    draftInfo.domain = doc.domain
    draftInfo.version = doc.version
    draftInfo.base = doc.base.slice(0, 8)
    draftInfo.status = doc.dirty ? `草稿有未发布修改（修订 r${doc.revision}）` : `与生效模型一致（修订 r${doc.revision}）`
  } else {
    ontologyBadge.value = '未加载模型'
    draftInfo.status = '暂未加载领域草稿'
  }

  if (aiRes.status === 'fulfilled' && aiRes.value.state === ServiceStateEnum.Ready && aiRes.value.data) {
    const d = aiRes.value.data
    aiBadge.value =
      typeof d.online === 'number' && typeof d.total_models === 'number'
        ? `${d.online}/${d.total_models} 在线`
        : '已装配底座'
  } else {
    aiBadge.value = '按需装配'
  }
})

function open(target: RouteLocationRaw): void {
  void router.push(target)
}
</script>

<style scoped>
.settings-page {
  --bg: #f4f6fb;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --ink: #182234;
  --sub: #5a697e;
  --border: #dfe5ef;
  --accent: #225bda;
  --tint: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--bg);
  color: var(--ink);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .settings-page {
  --bg: #111827;
  --surface: #1b2433;
  --surface-2: #151d2a;
  --ink: #e6edf6;
  --sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
}
* { box-sizing: border-box; }
h1, h2, p, ul { margin: 0; }
code { font: 12px/1.4 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--sub); }

.page-hero {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 14px 20px;
  padding: 18px 22px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
}
.hero-main { display: grid; gap: 4px; max-width: 68ch; }
.page-hero h1 { font-size: 20px; font-weight: 720; letter-spacing: -0.2px; }
.page-hero p { color: var(--sub); font-size: 12.5px; line-height: 1.55; }

.hero-stats { display: flex; flex-wrap: wrap; gap: 8px; }
.stat-pill {
  display: grid;
  gap: 2px;
  padding: 7px 12px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.stat-pill span { font-size: 11px; color: var(--sub); }
.stat-pill b { font-size: 12.5px; font-weight: 660; color: var(--ink); }

.settings-work {
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  min-height: 0;
}
@container (min-width: 1020px) {
  .settings-work { grid-template-columns: minmax(0, 1.45fr) 356px; }
}

.settings-left-col {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}
.modules-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  align-content: start;
  gap: 12px;
}
.module-card {
  display: flex;
  align-items: flex-start;
  gap: 13px;
  padding: 16px 18px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--surface);
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease;
}
.module-card:hover {
  border-color: var(--accent);
  background: color-mix(in srgb, var(--accent) 3%, var(--surface));
}
.module-card:hover .go-btn { border-color: var(--accent); background: var(--tint); }

.runtime-modes-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 20px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
}
.modes-head { display: flex; align-items: baseline; justify-content: space-between; flex-wrap: wrap; gap: 8px; }
.modes-head h2 { font-size: 15px; font-weight: 680; }
.modes-head span { font-size: 12px; color: var(--sub); }
.modes-grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 12px;
}
.mode-tile {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.mode-tile strong { font-size: 13px; font-weight: 660; color: var(--ink); }
.mode-tile span { font-size: 12px; color: var(--sub); line-height: 1.52; }
.setting-icon {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  flex: 0 0 38px;
  border-radius: 10px;
  border: 1px solid color-mix(in srgb, var(--accent) 22%, var(--border));
  background: var(--tint);
  color: var(--accent);
}
.setting-icon svg {
  width: 18px;
  height: 18px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.setting-copy { flex: 1; min-width: 0; display: grid; gap: 5px; }
.card-title-row { display: flex; align-items: center; flex-wrap: wrap; gap: 7px; }
.setting-copy h2 { font-size: 14.5px; font-weight: 670; }
.meta-tag {
  padding: 1px 7px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--sub);
  font-size: 11px;
  font-weight: 580;
}
.setting-copy p { color: var(--sub); font-size: 12px; line-height: 1.52; }
.go-btn {
  align-self: center;
  border: 1px solid var(--border);
  border-radius: 7px;
  padding: 5px 10px;
  background: var(--surface-2);
  color: var(--accent);
  font: 620 12px/1.2 inherit;
  white-space: nowrap;
  cursor: pointer;
}

.runtime-aside { display: flex; flex-direction: column; gap: 14px; min-width: 0; }
.aside-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 20px;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: var(--surface);
}
.aside-card.grow { flex: 1; }
.aside-card h2 { font-size: 15px; font-weight: 680; }
.kv-rows { display: grid; gap: 8px; }
.kv-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 11px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 12px;
}
.kv-row span { color: var(--sub); flex: none; }
.kv-row code, .kv-row b { text-align: right; color: var(--ink); overflow-wrap: anywhere; }

.gate-list {
  padding-left: 0;
  list-style: none;
  display: grid;
  gap: 10px;
}
.gate-list li {
  display: grid;
  gap: 3px;
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.gate-list strong { font-size: 12.5px; font-weight: 650; color: var(--ink); }
.gate-list span { font-size: 12px; color: var(--sub); line-height: 1.48; }

.quick-links { margin-top: auto; padding-top: 6px; display: flex; flex-wrap: wrap; gap: 8px; }
.quick-btn {
  flex: 1 1 auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink);
  text-decoration: none;
  font-size: 12.5px;
  font-weight: 620;
}
.quick-btn:hover { border-color: var(--accent); color: var(--accent); }
.quick-btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.quick-btn.primary:hover { filter: brightness(0.95); color: #fff; }
</style>
