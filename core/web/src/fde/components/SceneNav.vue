<template>
  <button
    v-if="mobile"
    type="button"
    class="open-drawer"
    aria-label="场景视图目录"
    aria-haspopup="dialog"
    aria-controls="scene-directory"
    @click="openDrawer"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18M3 12h18M3 19h18" /></svg>
  </button>

  <component
    :is="mobile ? 'dialog' : 'aside'"
    id="scene-directory"
    ref="rail"
    class="scene-rail"
    :class="{ compact: collapsed }"
    aria-label="场景视图功能栏"
    @click.self="closeDrawer"
  >
    <div class="rail-content">
      <div v-if="mobile" class="drawer-head">
        {{ detailCtx ? detailCtx.title : '场景视图' }}
        <button type="button" aria-label="关闭场景视图目录" @click="closeDrawer">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
        </button>
      </div>

      <!-- Palantir OMA State 2: Single-View Contextual Sidebar -->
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
            :resource="detailCtx.badgeResource || 'object'"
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

        <nav v-if="detailCtx.tabs.length" class="ctx-tabs" aria-label="当前场景视图子视图">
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

        <dl v-if="!collapsed && detailCtx.summary?.length" class="ctx-summary" aria-label="场景视图契约摘要">
          <div v-for="row in detailCtx.summary" :key="row.label" class="ctx-summary-row">
            <dt>{{ row.label }}</dt>
            <dd>{{ row.value }}</dd>
          </div>
        </dl>
      </div>

      <!-- Palantir OMA State 1: Global Scene Views Directory -->
      <nav v-else aria-label="场景视图目录">
        <router-link
          v-for="item in primaryItems"
          :key="item.id"
          v-slot="{ href, navigate }"
          custom
          :to="{ name: 'CognitiveSceneViews', query: item.query }"
        >
          <a
            :href="href"
            :aria-label="item.label"
            :aria-current="activePrimary === item.id ? 'page' : undefined"
            :title="collapsed ? item.label : undefined"
            @click="select($event, navigate)"
          >
            <svg aria-hidden="true" viewBox="0 0 24 24"><path :d="item.icon" /></svg>
            <span v-if="!collapsed" class="item-title">
              <span>{{ item.label }}</span>
              <span class="term" lang="en">{{ item.term }}</span>
            </span>
            <small v-if="!collapsed && item.count !== undefined">{{ item.count }}</small>
          </a>
        </router-link>

        <hr />

        <!-- Workspace Scene View Instances -->
        <div v-if="!collapsed" class="group-caption">
          <span>场景工作台</span>
          <small v-if="directory.loaded">{{ directory.views.length }}</small>
        </div>

        <router-link
          v-for="sv in directory.views"
          :key="sv.id"
          v-slot="{ href, navigate }"
          custom
          :to="{ name: 'CognitiveSceneViews', query: { ...context, view: sv.id } }"
        >
          <a
            :href="href"
            class="sv-entry"
            :aria-label="sv.name"
            :aria-current="activeViewId === sv.id ? 'page' : undefined"
            :title="`${sv.name} (${sv.entityLabel} · ${sv.fieldCount} 项字段)`"
            @click="select($event, navigate)"
          >
            <span class="sv-icon-wrap" aria-hidden="true">
              <svg viewBox="0 0 24 24">
                <path d="M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2ZM3 9.5h18M9.5 9.5V20" />
              </svg>
              <i class="sv-dot" :class="sv.status === 'published' ? 'ok' : 'warn'" />
            </span>
            <span v-if="!collapsed" class="item-title">
              <span class="truncate">{{ sv.name }}</span>
              <span class="term">{{ sv.entityLabel }} · {{ sv.fieldCount }} 项字段</span>
            </span>
            <small v-if="!collapsed" :class="{ 'draft-num': sv.status !== 'published' }">
              {{ sv.publishedRevision > 0 ? `v${sv.publishedRevision}` : `r${sv.revision}` }}
            </small>
          </a>
        </router-link>

        <router-link
          v-if="directory.loaded && !directory.views.length && !collapsed && directory.canWrite"
          v-slot="{ href, navigate }"
          custom
          :to="{ name: 'CognitiveSceneViews', query: { ...context, mode: 'create' } }"
        >
          <a :href="href" class="empty-sv-link" aria-label="新建第一个场景视图" @click="select($event, navigate)">
            <svg aria-hidden="true" viewBox="0 0 24 24"><path d="M12 5v14M5 12h14" /></svg>
            <span>暂无视图 · 点击新建</span>
          </a>
        </router-link>

        <hr />

        <!-- Linked Operational & Design Surfaces -->
        <router-link
          v-for="ext in linkedSurfaces"
          :key="ext.name"
          v-slot="{ href, navigate }"
          custom
          :to="{ name: ext.name, query: context }"
        >
          <a
            :href="href"
            :aria-label="ext.label"
            :title="collapsed ? ext.label : undefined"
            @click="select($event, navigate)"
          >
            <svg aria-hidden="true" viewBox="0 0 24 24"><path :d="ext.icon" /></svg>
            <span v-if="!collapsed" class="item-title">
              <span>{{ ext.label }}</span>
              <span class="term" lang="en">{{ ext.term }}</span>
            </span>
            <small v-if="!collapsed" aria-hidden="true">↗</small>
          </a>
        </router-link>
      </nav>

      <button
        v-if="!mobile && !docked"
        type="button"
        class="compress"
        :aria-expanded="!collapsed"
        :aria-label="collapsed ? '展开场景视图功能栏' : '收起场景视图功能栏'"
        :title="collapsed ? '展开场景视图功能栏' : '收起场景视图功能栏'"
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
import { ontologyDetailNavKey } from '../composables/ontologyDetailNav'
import { emptySceneDirectory, sceneDirectoryKey } from '../composables/sceneNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'
import OntologyBadge from './OntologyBadge.vue'

defineProps<{ mobile: boolean; collapsed: boolean; docked: boolean }>()
const emit = defineEmits<{ toggle: []; navigate: [] }>()

const route = useRoute()
const rail = ref<HTMLElement>()
const directory = inject(sceneDirectoryKey, emptySceneDirectory())
const detailCtx = inject(ontologyDetailNavKey, undefined)
const context = computed(() => workspaceQuery(route.query))

const activeViewId = computed(() =>
  typeof route.query.view === 'string' ? route.query.view.trim() : '',
)

const activePrimary = computed(() => {
  if (activeViewId.value) return ''
  if (route.query.section === 'solutions') return 'solutions'
  if (route.query.status === 'published') return 'published'
  if (route.query.status === 'draft') return 'draft'
  return 'all'
})

const publishedCount = computed(() => directory.views.filter(v => v.publishedRevision > 0).length)
const draftCount = computed(() => directory.views.filter(v => v.status !== 'published').length)

interface NavItem {
  id: string
  label: string
  term: string
  icon: string
  query: LocationQuery
  count?: number
}

const primaryItems = computed<NavItem[]>(() => {
  const ctx = context.value
  return [
    {
      id: 'all',
      label: '全部视图',
      term: 'All scene views',
      icon: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2ZM3 9h18M10 9v12',
      query: ctx,
      count: directory.loaded ? directory.views.length : undefined,
    },
    {
      id: 'published',
      label: '已发布工作台',
      term: 'Published desks',
      icon: 'M9 12.5 11.2 14.8 15.5 10M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z',
      query: { ...ctx, status: 'published' },
      count: directory.loaded ? publishedCount.value : undefined,
    },
    {
      id: 'draft',
      label: '草稿与待发布',
      term: 'Drafts & pending',
      icon: 'M12 20h9M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4 12.5-12.5Z',
      query: { ...ctx, status: 'draft' },
      count: directory.loaded ? draftCount.value : undefined,
    },
    {
      id: 'solutions',
      label: '方案声明视图',
      term: 'Solution specs',
      icon: 'M4 5.5A2.5 2.5 0 0 1 6.5 3H19v16H6.5A2.5 2.5 0 0 0 4 21.5v-16Zm4 3.5h7m-7 4h5',
      query: { ...ctx, section: 'solutions' },
      count: directory.loaded ? directory.solutionViewCount : undefined,
    },
  ]
})

const linkedSurfaces = [
  {
    name: 'CognitiveObjectSets',
    label: '对象集与汇总',
    term: 'Object sets',
    icon: 'M4 6h16M4 12h16M4 18h10M18 15v6M15 18h6',
  },
  {
    name: 'CognitiveObjectExplorer',
    label: '业务探索',
    term: 'Object explorer',
    icon: 'M18 10a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0Zm-2 5.5 5 5',
  },
  {
    name: 'CognitiveSolutionDesigner',
    label: '方案设计',
    term: 'Solution designer',
    icon: 'M3 4h6v5H3zM15 4h6v5h-6zM9 15h6v5H9zM9 6.5h6M6 9v3.5a2.5 2.5 0 0 0 2.5 2.5H9M18 9v3.5a2.5 2.5 0 0 1-2.5 2.5H15',
  },
]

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
.scene-rail {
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

.rail-content {
  display: flex;
  flex-direction: column;
  padding: 14px 10px 12px;
  box-sizing: border-box;
  height: 100%;
}

nav {
  flex: 1;
  overflow-y: auto;
  min-height: 0;
  overscroll-behavior: contain;
}

svg {
  width: 18px;
  height: 18px;
  flex: none;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
}

a,
button {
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

.item-title {
  display: contents;
}

a:has(.item-title) {
  display: grid;
  grid-template-columns: 18px minmax(0, 1fr) auto;
  line-height: 1.25;
  align-content: center;
  row-gap: 2px;
  min-height: 48px;
}

a > svg,
a > .sv-icon-wrap {
  grid-row: 1 / 3;
}

a small {
  grid-area: 1 / 3;
}

.item-title > span:first-child {
  grid-area: 1 / 2;
}

.item-title .term {
  grid-area: 2 / 2 / 3 / -1;
}

.truncate {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.term {
  color: var(--nav-sub);
  font-size: 11px;
  font-weight: 400;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

a[aria-current='page'] .term {
  color: inherit;
}

a + a {
  margin-top: 2px;
}

hr {
  border: 0;
  border-top: 1px solid var(--nav-line);
  margin: 12px 8px;
}

.group-caption {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 13px 6px;
  font-size: 11px;
  font-weight: 650;
  letter-spacing: 0.03em;
  color: var(--nav-sub);
}

.sv-icon-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
}

.sv-dot {
  position: absolute;
  right: -2px;
  bottom: -2px;
  width: 6.5px;
  height: 6.5px;
  border-radius: 50%;
  border: 1.5px solid var(--nav-paper);
}

.sv-dot.ok {
  background: #16a34a;
}

.sv-dot.warn {
  background: #d97706;
}

.draft-num {
  color: #d97706;
  font-weight: 650;
}

.empty-sv-link {
  min-height: 38px;
  font-size: 12.5px;
  color: var(--nav-blue);
  border: 1px dashed var(--nav-line);
  margin: 2px 4px;
}

@media (max-height: 870px) {
  a:has(.item-title) {
    min-height: 42px;
  }
  hr {
    margin-block: 6px;
  }
}

a:hover,
button:hover {
  background: var(--nav-hover);
}

a[aria-current='page'] {
  color: var(--nav-blue);
  background: var(--nav-selected);
  font-weight: 600;
}

small {
  margin-left: auto;
  color: var(--nav-sub);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

a[aria-current='page'] small:not(.draft-num) {
  color: inherit;
}

:is(button, a):focus-visible {
  outline: 2px solid var(--nav-blue);
  outline-offset: -2px;
}

.compress {
  color: var(--nav-sub);
  font-size: 13px;
  margin-top: 8px;
}

@media (max-width: 960px) {
  aside .rail-content {
    padding-inline: 8px;
  }
  aside .term {
    letter-spacing: -0.2px;
  }
  aside:not(.compact) :is(a, button) {
    column-gap: 8px;
    padding-inline: 8px;
  }
}

.compact .rail-content {
  padding-inline: 8px;
}

.compact :is(a, button),
.open-drawer,
.drawer-head button {
  padding: 0;
  justify-content: center;
}

.open-drawer {
  width: 36px;
  order: -1;
  flex: none;
}

dialog.scene-rail {
  top: 0;
  max-height: 100dvh;
  height: 100dvh;
  width: min(290px, 86vw);
}

dialog.scene-rail::backdrop {
  background: rgb(15 23 42 / 36%);
}

.drawer-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 600;
  font-size: 16px;
  margin: 0 3px 12px 12px;
}

.drawer-head button {
  width: 40px;
}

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

.ctx-back-btn svg {
  width: 16px;
  height: 16px;
}

.ctx-back-btn:hover {
  color: var(--nav-ink);
  background: var(--nav-hover);
}

.ctx-asset-head {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 13px 14px;
  border-bottom: 1px solid var(--nav-line);
}

.ctx-asset-head.compact {
  justify-content: center;
  padding: 12px 6px;
}

.ctx-summary {
  margin: 0;
  padding: 12px 14px;
  display: grid;
  gap: 10px;
  overflow-y: auto;
}

.ctx-summary-row {
  display: grid;
  gap: 2px;
}

.ctx-summary-row dt {
  font-size: 11px;
  color: var(--nav-sub);
}

.ctx-summary-row dd {
  margin: 0;
  font-size: 12px;
  font-weight: 560;
  color: var(--nav-ink);
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}

.ctx-asset-meta {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  display: grid;
  gap: 4px;
}

.ctx-asset-title {
  font-size: 13.5px;
  font-weight: 660;
  line-height: 1.3;
  color: var(--nav-ink);
  overflow-wrap: anywhere;
}

.ctx-asset-sub {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
  min-width: 0;
}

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

.ctx-status-dot.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.12);
}

.ctx-status-dot.pending {
  color: #b45309;
  background: rgba(245, 158, 11, 0.14);
}

.ctx-status-dot.err {
  color: #dc2626;
  background: rgba(220, 38, 38, 0.12);
}

.ctx-tabs {
  flex: 1;
  overflow-y: auto;
  padding: 10px 8px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.ctx-tab-btn {
  width: 100%;
  min-height: 38px;
  padding: 0 10px;
  border-radius: 6px;
  font-size: 13px;
  gap: 10px;
  color: var(--nav-body);
}

.ctx-tab-btn svg {
  width: 16px;
  height: 16px;
}

.ctx-tab-label {
  flex: 1;
  text-align: left;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ctx-tab-btn.active {
  color: var(--nav-blue);
  background: var(--nav-selected);
  font-weight: 620;
}

.ctx-tab-btn.active small {
  color: inherit;
}
</style>
