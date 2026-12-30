<template>
  <button
    v-if="mobile"
    type="button"
    class="open-drawer"
    aria-label="评测中心目录"
    aria-haspopup="dialog"
    aria-controls="evaluation-directory"
    @click="openDrawer"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18M3 12h18M3 19h18" /></svg>
  </button>

  <component
    :is="mobile ? 'dialog' : 'aside'"
    id="evaluation-directory"
    ref="rail"
    class="evaluation-rail"
    :class="{ compact: collapsed }"
    aria-label="评测中心功能栏"
    @click.self="closeDrawer"
  >
    <div class="rail-content">
      <div v-if="mobile" class="drawer-head">
        {{ detailCtx ? detailCtx.title : '评测中心' }}
        <button type="button" aria-label="关闭评测目录" @click="closeDrawer">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
        </button>
      </div>

      <!-- Palantir OMA State 2: Single-Asset Contextual Sidebar -->
      <div v-if="detailCtx" class="context-rail">
        <button
          type="button"
          class="ctx-back-btn"
          :title="collapsed ? detailCtx.backLabel : undefined"
          @click="handleContextBack"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M19 12H5m6-6-6 6 6 6" /></svg>
          <span v-if="!collapsed">{{ detailCtx.backLabel }}</span>
        </button>

        <div class="ctx-asset-head" :class="{ compact: collapsed }" :title="collapsed ? detailCtx.title : undefined">
          <OntologyBadge
            :kind="detailCtx.badgeKind || detailCtx.subtitle || detailCtx.title"
            :resource="detailCtx.badgeResource || 'function'"
            :size="collapsed ? 26 : 30"
          />
          <div v-if="!collapsed" class="ctx-asset-meta">
            <strong class="ctx-asset-title">{{ detailCtx.title }}</strong>
            <div class="ctx-asset-sub">
              <code v-if="detailCtx.subtitle">{{ detailCtx.subtitle }}</code>
              <span v-if="detailCtx.statusLabel" class="ctx-status-dot" :class="detailCtx.statusTone || 'pending'">
                {{ detailCtx.statusLabel }}
              </span>
            </div>
          </div>
        </div>

        <nav v-if="detailCtx.tabs.length" class="ctx-tabs" aria-label="当前评测资产子视图">
          <button
            v-for="sub in detailCtx.tabs"
            :key="sub.id"
            type="button"
            class="ctx-tab-btn"
            :class="{ active: detailCtx.activeTab === sub.id }"
            :aria-current="detailCtx.activeTab === sub.id ? 'page' : undefined"
            :title="collapsed ? sub.label : undefined"
            @click="handleContextTab(sub.id)"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path :d="sub.icon || 'M4 6h16M4 12h16M4 18h10'" />
            </svg>
            <span v-if="!collapsed" class="ctx-tab-label">{{ sub.label }}</span>
            <small v-if="!collapsed && sub.count !== undefined">{{ sub.count }}</small>
          </button>
        </nav>

        <dl v-if="!collapsed && detailCtx.summary?.length" class="ctx-summary" aria-label="评测契约摘要">
          <div v-for="row in detailCtx.summary" :key="row.label" class="ctx-summary-row">
            <dt>{{ row.label }}</dt>
            <dd>{{ row.value }}</dd>
          </div>
        </dl>
      </div>

      <!-- Palantir OMA State 1: Global Evaluation Center Navigation -->
      <nav v-else aria-label="评测中心目录">
        <template v-for="item in navItems" :key="item.id">
          <hr v-if="item.divider" />
          <router-link v-slot="{ href, navigate }" custom :to="{ name: item.route, query: item.query }">
            <a
              :href="href"
              :aria-label="item.label"
              :aria-current="!item.external && activeSection === item.id ? 'page' : undefined"
              :title="collapsed ? item.label : undefined"
              @click="select($event, navigate)"
            >
              <svg aria-hidden="true" viewBox="0 0 24 24"><path :d="item.icon" /></svg>
              <span v-if="!collapsed" class="item-title">
                <span>{{ item.label }}</span>
                <span class="term" lang="en">{{ item.term }}</span>
              </span>
              <small v-if="!collapsed && item.external" aria-hidden="true">↗</small>
              <small v-else-if="!collapsed && item.pendingBadge" class="is-pending">待实现</small>
              <small
                v-else-if="!collapsed && item.count !== undefined"
                :class="{ 'is-alert': item.alert && item.count > 0 }"
              >
                {{ item.count }}
              </small>
            </a>
          </router-link>
        </template>
      </nav>

      <button
        v-if="!mobile && !docked"
        type="button"
        class="compress"
        :aria-expanded="!collapsed"
        :aria-label="collapsed ? '展开评测功能栏' : '收起评测功能栏'"
        :title="collapsed ? '展开评测功能栏' : '收起评测功能栏'"
        @click="emit('toggle')"
      >
        <svg aria-hidden="true" viewBox="0 0 24 24">
          <path d="M4 4h16a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1ZM9 4v16" />
          <path :d="collapsed ? 'm14 9 3 3-3 3' : 'm16 9-3 3 3 3'" />
        </svg>
        <span v-if="!collapsed">收起功能栏</span>
      </button>
    </div>
  </component>
</template>

<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { computed, inject, ref } from 'vue'
import { isNavigationFailure, NavigationFailureType, useRoute, type LocationQuery, type NavigationFailure } from 'vue-router'
import { emptyEvaluationDirectory, evaluationDirectoryKey, type EvaluationNavSection } from '../composables/evaluationLibrary'
import { ontologyDetailNavKey } from '../composables/ontologyDetailNav'
import { workspaceQuery } from '../composables/workspaceQuery'
import OntologyBadge from './OntologyBadge.vue'

defineProps<{ mobile: boolean; collapsed: boolean; docked: boolean }>()
const emit = defineEmits<{ toggle: []; navigate: [] }>()

const route = useRoute()
const rail = ref<HTMLElement>()
const counts = inject(evaluationDirectoryKey, emptyEvaluationDirectory())
const detailCtx = inject(ontologyDetailNavKey, undefined)

const activeSection = computed<EvaluationNavSection>(() => {
  const sec = String(route.query.section || '')
  if (
    sec === 'datasets' ||
    sec === 'evaluators' ||
    sec === 'reviews' ||
    sec === 'gates' ||
    sec === 'runs' ||
    sec === 'trial'
  ) {
    return sec
  }
  return 'plans'
})

interface NavItem {
  id: string
  label: string
  term: string
  icon: string
  route: string
  query: LocationQuery
  count?: number
  divider?: boolean
  external?: boolean
  alert?: boolean
  pendingBadge?: boolean
}

const navItems = computed<NavItem[]>(() => {
  const ctx = workspaceQuery(route.query)
  return [
    {
      id: 'plans',
      label: '评测套件',
      term: 'Evaluation suites',
      route: 'CognitiveEvaluationCenter',
      query: ctx,
      count: counts.plans,
      icon: 'M9 5H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-4M9 3h6v4H9zM9 14l2.2 2.2L15.5 12'
    },
    {
      id: 'datasets',
      label: '评测数据集',
      term: 'Test datasets',
      route: 'CognitiveEvaluationCenter',
      query: { ...ctx, section: 'datasets' },
      count: counts.datasets,
      icon: 'M4 5h16v14H4zM4 9.5h16M4 14h16M9.5 9.5V19'
    },
    {
      id: 'evaluators',
      label: '评测器',
      term: 'Evaluators',
      route: 'CognitiveEvaluationCenter',
      query: { ...ctx, section: 'evaluators' },
      count: counts.evaluators,
      icon: 'M12 3 4 7v5c0 5 3.4 8.8 8 10 4.6-1.2 8-5 8-10V7l-8-4Zm-2.5 9.2 1.8 1.8 3.6-3.8'
    },
    {
      id: 'reviews',
      label: '复核与回归沉淀',
      term: 'Review & Regression',
      route: 'CognitiveEvaluationCenter',
      query: { ...ctx, section: 'reviews' },
      count: counts.pendingReviews ?? counts.reviews,
      alert: Boolean(counts.pendingReviews && counts.pendingReviews > 0),
      icon: 'M21 11.5a8.5 8.5 0 0 1-12.6 7.4L3 20l1.3-4.8A8.5 8.5 0 1 1 21 11.5ZM9.5 11.5h5M9.5 14.5h3'
    },
    {
      id: 'runs',
      label: '运行记录',
      term: 'Experiment runs',
      route: 'CognitiveEvaluationCenter',
      query: { ...ctx, section: 'runs' },
      count: counts.runs,
      icon: 'M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5M12 7v5l3.5 2'
    },
    {
      id: 'gates',
      label: '发布门禁',
      term: 'Release gates',
      route: 'CognitiveEvaluationCenter',
      query: { ...ctx, section: 'gates' },
      divider: true,
      pendingBadge: true,
      icon: 'M7 11V8a5 5 0 0 1 10 0v3M5 11h14v9H5zM12 15v2'
    },
    {
      id: 'trial',
      label: '交互对比试算',
      term: 'Interactive trial',
      route: 'CognitiveEvaluationCenter',
      query: { ...ctx, section: 'trial' },
      count: counts.catalog,
      divider: true,
      icon: 'M10 3v5.5L5.2 17A2.5 2.5 0 0 0 7.4 21h9.2a2.5 2.5 0 0 0 2.2-4L14 8.5V3M8.5 3h7M7 15h10'
    },
    {
      id: 'functions',
      label: '函数与 AIP Logic',
      term: 'Functions catalog',
      route: 'CognitiveFunctions',
      query: ctx,
      external: true,
      icon: 'M14 4c-3-2-5 0-5.5 3L6 18c-.5 3-2 4-4 3M4 11h8M14 12l7 8M21 12l-7 8'
    }
  ]
})

function handleContextBack() {
  detailCtx?.value?.onBack()
  closeDrawer()
  emit('navigate')
}

function handleContextTab(tabId: string) {
  detailCtx?.value?.onSelectTab(tabId)
  closeDrawer()
}

function openDrawer() {
  if (!(rail.value instanceof HTMLDialogElement)) return
  rail.value.showModal()
  rail.value.querySelector<HTMLElement>('a[aria-current="page"]')?.focus()
}

function closeDrawer() {
  if (rail.value instanceof HTMLDialogElement && rail.value.open) rail.value.close()
}

useEventListener(window, 'popstate', closeDrawer)

async function select(event: MouseEvent, navigate: (event: MouseEvent) => Promise<void | NavigationFailure>) {
  if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey || event.button !== 0) return
  const failure = await navigate(event)
  if (failure && !isNavigationFailure(failure, NavigationFailureType.duplicated)) return
  closeDrawer()
  emit('navigate')
}
</script>

<style scoped>
.evaluation-rail {
  position: fixed;
  inset: var(--app-header-height) auto 0 0;
  width: var(--ontology-width);
  height: var(--app-content-height);
  box-sizing: border-box;
  background: var(--nav-paper);
  color: var(--nav-body);
  border: 0;
  border-right: 1px solid var(--nav-line);
  padding: 0;
  margin: 0;
  font: inherit;
}
.rail-content { display: flex; flex-direction: column; padding: 14px 10px 12px; box-sizing: border-box; height: 100%; }
nav { flex: 1; overflow-y: auto; min-height: 0; overscroll-behavior: contain; }
svg { width: 18px; height: 18px; flex: none; fill: none; stroke: currentColor; stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
a, button {
  display: flex;
  align-items: center;
  min-height: 40px;
  gap: 12px;
  color: inherit;
  border: 0;
  font: inherit;
  box-sizing: border-box;
  background: transparent;
  padding: 0 13px;
  border-radius: 6px;
  text-decoration: none;
  cursor: pointer;
}
.item-title { display: contents; }
a:has(.item-title) {
  display: grid;
  grid-template-columns: 18px minmax(0, 1fr) auto;
  line-height: 1.25;
  align-content: center;
  row-gap: 2px;
  min-height: 48px;
}
a svg { grid-row: 1 / 3; }
a small { grid-area: 1 / 3; }
.item-title > span:first-child { grid-area: 1 / 2; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.item-title .term { grid-area: 2 / 2 / 3 / -1; }
.term { color: var(--nav-sub); font-size: 11px; font-weight: 400; }
a[aria-current="page"] .term { color: inherit; }
a + a { margin-top: 2px; }
hr { border: 0; border-top: 1px solid var(--nav-line); margin: 12px 8px; }
@media (max-height: 870px) {
  a:has(.item-title) { min-height: 42px; }
  hr { margin-block: 6px; }
}
a:hover, button:hover { background: var(--nav-hover); }
a[aria-current="page"] { color: var(--nav-blue); background: var(--nav-selected); font-weight: 600; }
small { margin-left: auto; color: var(--nav-sub); font-size: 12px; font-variant-numeric: tabular-nums; }
small.is-alert,
small.is-pending {
  padding: 1px 5px;
  border-radius: 4px;
  background: rgba(245, 158, 11, 0.14);
  color: #b45309;
  font-size: 10.5px;
  font-weight: 620;
}
html[data-theme='dark'] :is(small.is-alert, small.is-pending) {
  color: #fcd34d;
}
a[aria-current="page"] small:not(.is-alert):not(.is-pending) { color: inherit; }
:is(button, a):focus-visible { outline: 2px solid var(--nav-blue); outline-offset: -2px; }
.compress { color: var(--nav-sub); font-size: 13px; margin-top: 8px; }
@media (max-width: 960px) {
  aside .rail-content { padding-inline: 8px; }
  aside .term { letter-spacing: -.2px; }
  aside:not(.compact) :is(a, button) { column-gap: 8px; padding-inline: 8px; }
}
.compact .rail-content { padding-inline: 8px; }
.compact :is(a, button), .open-drawer, .drawer-head button { padding: 0; justify-content: center; }
.open-drawer { width: 36px; order: -1; flex: none; }
dialog.evaluation-rail { top: 0; max-height: 100dvh; height: 100dvh; width: min(290px, 86vw); }
dialog.evaluation-rail::backdrop { background: rgb(15 23 42 / 36%); }
.drawer-head { display: flex; justify-content: space-between; align-items: center; font-weight: 600; font-size: 16px; margin: 0 3px 12px 12px; }
.drawer-head button { width: 40px; }

/* Palantir OMA Contextual Resource Sidebar */
.context-rail {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  margin: -14px -10px 0;
}
.ctx-back-btn {
  width: 100%;
  min-height: 44px;
  padding: 0 14px;
  border-radius: 0;
  border-bottom: 1px solid var(--nav-line);
  color: var(--nav-sub);
  font-size: 12.5px;
  font-weight: 550;
  gap: 8px;
}
.ctx-back-btn svg { width: 16px; height: 16px; }
.ctx-back-btn:hover { color: var(--nav-ink); background: var(--nav-hover); }
.ctx-asset-head {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 13px 14px;
  border-bottom: 1px solid var(--nav-line);
}
.ctx-asset-head.compact { justify-content: center; padding: 12px 6px; }
.ctx-summary { margin: 0; padding: 12px 14px; display: grid; gap: 10px; overflow-y: auto; }
.ctx-summary-row { display: grid; gap: 2px; }
.ctx-summary-row dt { font-size: 11px; color: var(--nav-sub); }
.ctx-summary-row dd {
  margin: 0;
  font-size: 12px;
  font-weight: 560;
  color: var(--nav-ink);
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.ctx-asset-meta { flex: 1; min-width: 0; overflow: hidden; display: grid; gap: 4px; }
.ctx-asset-title { font-size: 13.5px; font-weight: 660; line-height: 1.3; color: var(--nav-ink); overflow-wrap: anywhere; }
.ctx-asset-sub { display: flex; align-items: center; flex-wrap: wrap; gap: 5px; min-width: 0; }
.ctx-asset-sub code {
  font: 11px/1.35 ui-monospace, SFMono-Regular, Consolas, monospace;
  color: var(--nav-sub);
  display: block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ctx-status-dot {
  display: inline-flex;
  align-items: center;
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 10.5px;
  font-weight: 620;
  background: var(--nav-hover);
  color: var(--nav-sub);
}
.ctx-status-dot.ok { color: #059669; background: rgba(16, 185, 129, 0.12); }
.ctx-status-dot.pending { color: #b45309; background: rgba(245, 158, 11, 0.14); }
.ctx-status-dot.err { color: #dc2626; background: rgba(220, 38, 38, 0.12); }
.ctx-tabs { flex: 1; overflow-y: auto; padding: 10px 8px; display: flex; flex-direction: column; gap: 2px; }
.ctx-tab-btn { width: 100%; min-height: 38px; padding: 0 10px; border-radius: 6px; font-size: 13px; gap: 10px; color: var(--nav-body); }
.ctx-tab-btn svg { width: 16px; height: 16px; }
.ctx-tab-label { flex: 1; text-align: left; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ctx-tab-btn.active { color: var(--nav-blue); background: var(--nav-selected); font-weight: 620; }
.ctx-tab-btn.active small { color: inherit; }
</style>
