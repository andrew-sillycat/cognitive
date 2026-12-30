<template>
  <button v-if="mobile" type="button" class="open-drawer" aria-label="本体功能"
    aria-haspopup="dialog" aria-controls="ontology-features" @click="openDrawer">
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18M3 12h18M3 19h18" /></svg>
  </button>
  <component :is="mobile ? 'dialog' : 'aside'" id="ontology-features" ref="rail"
    class="ontology-rail" :class="{ compact: collapsed }" aria-label="本体管理功能栏" @click.self="closeDrawer">
    <div class="rail-content">
      <div v-if="mobile" class="drawer-head">
        {{ detailCtx ? detailCtx.title : '本体管理' }}
        <button type="button" aria-label="关闭本体功能" @click="closeDrawer">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
        </button>
      </div>

      <!-- Palantir OMA State 2: Single-Resource Contextual Sidebar (← Back + Asset Header + Sub-tabs) -->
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
            :resource="detailCtx.badgeResource || 'cube'"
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

        <nav v-if="detailCtx.tabs.length" class="ctx-tabs" aria-label="当前资产子导航">
          <button
            v-for="tab in detailCtx.tabs"
            :key="tab.id"
            type="button"
            class="ctx-tab-btn"
            :class="{ active: detailCtx.activeTab === tab.id }"
            :aria-current="detailCtx.activeTab === tab.id ? 'page' : undefined"
            :title="collapsed ? tab.label : undefined"
            @click="handleContextTab(tab.id)"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path :d="tab.icon || 'M4 6h16M4 12h16M4 18h10'" />
            </svg>
            <span v-if="!collapsed" class="ctx-tab-label">{{ tab.label }}</span>
            <small v-if="!collapsed && tab.count !== undefined">{{ tab.count }}</small>
          </button>
        </nav>

        <dl v-else-if="!collapsed && detailCtx.summary?.length" class="ctx-summary" aria-label="当前资产契约摘要">
          <div v-for="row in detailCtx.summary" :key="row.label" class="ctx-summary-row">
            <dt>{{ row.label }}</dt>
            <dd>{{ row.value }}</dd>
          </div>
        </dl>
      </div>

      <!-- Palantir OMA State 1: Global Ontology Version Context Switcher + Resource Categories -->
      <template v-else>
        <div v-if="!collapsed && versionBar.activeVersion" class="rail-version-box" aria-label="本体设计版本切换器">
          <div class="rail-version-head">
            <span class="rail-version-label">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path d="M6 3v12M18 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM6 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6Zm12-12a9 9 0 0 1-9 9" />
              </svg>
              <span>本体版本</span>
            </span>
            <button type="button" class="rail-version-link" @click="openVersionHistory">
              历史 ({{ versionBar.releases.length || 1 }})
            </button>
          </div>
          <select
            class="rail-version-select"
            :class="{ 'is-readonly': !!currentReleaseQuery }"
            aria-label="切换本体工作草稿或历史发布快照"
            :value="currentReleaseQuery"
            @change="onSwitchRelease(($event.target as HTMLSelectElement).value)"
          >
            <option value="">
              草稿 · v{{ versionBar.activeVersion }}{{ versionBar.draftDirty ? ` (r${versionBar.draftRevision})` : ' (生效)' }}
            </option>
            <option
              v-for="rel in versionBar.releases"
              :key="rel.snapshot_digest"
              :value="rel.snapshot_digest"
            >
              #{{ rel.seq }} · v{{ rel.semver }}{{ rel.active ? ' (生效只读)' : ' (历史只读)' }}
            </option>
          </select>
        </div>

        <nav aria-label="本体功能">
          <template v-for="item in items" :key="item.id">
            <hr v-if="item.divider" />
            <router-link v-slot="{ href, navigate }" custom :to="{ name: item.route, query: item.query }">
              <a :href="item.disabled ? undefined : href" :aria-label="item.label"
                :aria-current="active === item.id ? 'page' : undefined"
                :aria-disabled="item.disabled || undefined"
                :title="item.disabled ? '当前模型未提供结构体定义' : collapsed ? item.label : undefined"
                @click="!item.disabled && select($event, navigate)">
                <svg aria-hidden="true" viewBox="0 0 24 24"><path :d="item.icon" /></svg>
                <span v-if="!collapsed" class="item-title">
                  <span>{{ item.label }}</span>
                  <span class="term" lang="en">{{ item.term }}</span>
                </span>
                <small v-if="!collapsed && item.count !== undefined"
                  :title="['glossary','groups'].includes(item.id) ? '当前工作区' : ['interfaces','shared'].includes(item.id) ? '生效模型' : item.id === 'versions' ? '历史发布快照数' : '共享草稿'">{{ item.count }}</small>
              </a>
            </router-link>
          </template>
        </nav>
      </template>
      <button v-if="!mobile && !docked" type="button" class="compress" :aria-expanded="!collapsed"
        :aria-label="collapsed ? '展开本体功能栏' : '收起本体功能栏'"
        :title="collapsed ? '展开本体功能栏' : '收起本体功能栏'" @click="emit('toggle')">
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
import { isNavigationFailure, NavigationFailureType, useRoute, useRouter, type LocationQuery, type NavigationFailure } from 'vue-router'
import { emptyOntologyVersionBar, ontologySection, ontologyVersionBarKey, resourceCountsKey, type DefinitionCounts, type OntologySection } from '../composables/ontologyNavigation'
import { ontologyDetailNavKey } from '../composables/ontologyDetailNav'
import { workspaceQuery } from '../composables/workspaceQuery'
import OntologyBadge from './OntologyBadge.vue'

const props = defineProps<{ counts?: DefinitionCounts; mobile: boolean; collapsed: boolean; docked: boolean }>()
const emit = defineEmits<{ toggle: []; navigate: [] }>()
const route = useRoute()
const router = useRouter()
const active = computed(() => ontologySection(route))
const rail = ref<HTMLElement>()
const resources = inject(resourceCountsKey, {})
const versionBar = inject(ontologyVersionBarKey, emptyOntologyVersionBar())
const detailCtx = inject(ontologyDetailNavKey, undefined)
const currentReleaseQuery = computed(() => (typeof route.query.release === 'string' ? route.query.release : ''))

function onSwitchRelease(digest: string) {
  const ctx = workspaceQuery(route.query)
  const category =
    route.name === 'CognitiveOntologyDesign' && typeof route.query.category === 'string'
      ? route.query.category
      : 'entity'
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: {
      ...ctx,
      category,
      ...(digest ? { release: digest } : {}),
    },
  })
  closeDrawer()
  emit('navigate')
}

function openVersionHistory() {
  const ctx = workspaceQuery(route.query)
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...ctx, category: 'versions' },
  })
  closeDrawer()
  emit('navigate')
}

function handleContextBack() {
  detailCtx?.value?.onBack()
  closeDrawer()
  emit('navigate')
}

function handleContextTab(tabId: string) {
  detailCtx?.value?.onSelectTab(tabId)
  closeDrawer()
}

interface Item {
  id: OntologySection
  label: string
  term: string
  icon: string
  route: string
  query: LocationQuery
  count?: number
  divider?: boolean
  disabled?: boolean
}

const items = computed<Item[]>(() => {
  const context = workspaceQuery(route.query)
  const relCarry: LocationQuery = currentReleaseQuery.value ? { release: currentReleaseQuery.value } : {}
  const catalog = (category: keyof DefinitionCounts) => ({
    route: 'CognitiveOntologyDesign',
    query: { ...context, category, ...relCarry, ...(route.name === 'CognitiveOntologyDesign' && route.query.modelBase && !currentReleaseQuery.value
      ? { modelBase: route.query.modelBase } : {}) },
    count: props.counts?.[category]
  })
  return [
    { id: 'overview', label: '本体总览', term: 'Overview', route: 'CognitiveOntologyDefinitionLibrary', query: context,
      icon: 'M3 3h7v7H3zM14 3h7v5h-7zM3 14h7v7H3zM14 12h7v9h-7z' },
    { id: 'entity', label: '对象类型', term: 'Object types', ...catalog('entity'), divider: true,
      icon: 'M12 2 3 7v10l9 5 9-5V7L12 2Zm0 20V12M3 7l9 5 9-5' },
    { id: 'properties', label: '属性目录', term: 'Properties', route: 'CognitiveOntologyProperties', query: context, count: resources.properties,
      icon: 'M4 4h16v16H4zM4 9h16M10 9v11M4 14h16' },
    { id: 'shared', label: '共享属性', term: 'Shared properties', route: 'CognitiveSharedProperties', query: context, count: resources.shared,
      icon: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0ZM2 12h20M12 2a16 16 0 0 0 0 20 16 16 0 0 0 0-20Z' },
    { id: 'relation', label: '关系类型', term: 'Link types', ...catalog('relation'),
      icon: 'M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7' },
    { id: 'interfaces', label: '接口类型', term: 'Interfaces', route: 'CognitiveOntologyInterfaces', query: context, count: resources.interfaces,
      icon: 'M9 3h6v6H9zM12 9v4M5 16v-3h14v3M8 19a3 3 0 1 1-6 0 3 3 0 1 1 6 0Zm14 0a3 3 0 1 1-6 0 3 3 0 1 1 6 0Z' },
    { id: 'struct', label: '结构体', term: 'Structs', ...catalog('struct'), disabled: props.counts?.struct === 0,
      icon: 'M9 3H8a3 3 0 0 0-3 3v3a3 3 0 0 1-3 3 3 3 0 0 1 3 3v3a3 3 0 0 0 3 3h1M15 3h1a3 3 0 0 1 3 3v3a3 3 0 0 0 3 3 3 3 0 0 0-3 3v3a3 3 0 0 1-3 3h-1' },
    { id: 'logic', label: '规则逻辑', term: 'Rule logic', route: 'CognitiveBusinessMap', query: { ...context, page: 'logic' }, count: resources.logic, divider: true,
      icon: 'M12 3V6M8 2h8v4H8zM5 16v-5h14v5M12 6v5M2 16h6v5H2zM16 16h6v5h-6z' },
    { id: 'actions', label: '行动类型', term: 'Action types', route: 'CognitiveBusinessMap', query: { ...context, page: 'actions' }, count: resources.actions,
      icon: 'M14 2 4 14h7l-1 8 10-12h-7Z' },
    { id: 'functions', label: '函数', term: 'Functions', route: 'CognitiveFunctions', query: context, count: resources.functions,
      icon: 'M14 4c-3-2-5 0-5.5 3L6 18c-.5 3-2 4-4 3M4 11h8M14 12l7 8M21 12l-7 8' },
    { id: 'skills', label: '智能体技能', term: 'Skills', route: 'CognitiveOntologySkills', query: context, count: resources.skills,
      icon: 'M12 3a4 4 0 0 1 4 4v1h2a2 2 0 0 1 2 2v7a3 3 0 0 1-3 3H7a3 3 0 0 1-3-3v-7a2 2 0 0 1 2-2h2V7a4 4 0 0 1 4-4Zm-3 9h.01M15 12h.01M9.5 16c1.5 1 3.5 1 5 0' },
    { id: 'journeys', label: '智能体旅程', term: 'Agent Journeys', route: 'CognitiveJourneyDefinitions', query: context, count: resources.journeys,
      icon: 'M6 7a2.5 2.5 0 1 1 0-5 2.5 2.5 0 1 1 0 5ZM18 22a2.5 2.5 0 1 1 0-5 2.5 2.5 0 1 1 0 5ZM8.5 4.5H16a3.75 3.75 0 0 1 0 7.5H8a3.75 3.75 0 0 0 0 7.5h7.5' },
    { id: 'versions', label: '版本与留痕', term: 'Versions & History', route: 'CognitiveOntologyDesign',
      query: { ...context, category: 'versions', ...(route.name === 'CognitiveOntologyDesign' && route.query.modelBase && !currentReleaseQuery.value ? { modelBase: route.query.modelBase } : {}) },
      count: versionBar.releases.length || resources.versions, divider: true,
      icon: 'M6 3v12M18 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM6 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6Zm12-12a9 9 0 0 1-9 9' },
    { id: 'glossary', label: '术语词典', term: 'Glossary', route: 'CognitiveGlossary', query: context, count: resources.glossary,
      icon: 'M12 6C9 4 6 4 2 4v15c4 0 7 0 10 2 3-2 6-2 10-2V4c-4 0-7 0-10 2Zm0 0v15' },
    { id: 'groups', label: '资产分组', term: 'Groups', route: 'CognitiveGroups', query: context, count: resources.groups,
      icon: 'M3 6h6l2 2h10v12H3zM3 12h18' }
  ]
})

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
.ontology-rail {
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
.rail-version-box {
  margin: -4px 2px 10px;
  padding: 8px 9px;
  border: 1px solid var(--nav-line);
  border-radius: 6px;
  background: var(--nav-hover);
  display: grid;
  gap: 6px;
}
.rail-version-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}
.rail-version-label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  font-weight: 620;
  color: var(--nav-ink);
}
.rail-version-label svg {
  width: 13.5px;
  height: 13.5px;
  stroke: var(--nav-blue);
}
.rail-version-link {
  min-height: 0;
  padding: 1px 5px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 560;
  color: var(--nav-blue);
}
.rail-version-link:hover {
  background: var(--nav-selected);
}
.rail-version-select {
  width: 100%;
  height: 28px;
  padding: 0 6px;
  border: 1px solid var(--nav-line);
  border-radius: 5px;
  background: var(--nav-paper);
  color: var(--nav-ink);
  font: 560 11.5px/1.3 inherit;
  cursor: pointer;
}
.rail-version-select.is-readonly {
  border-color: rgba(245, 158, 11, 0.55);
  color: #b45309;
}
html[data-theme='dark'] .rail-version-select.is-readonly {
  color: #fcd34d;
}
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
.item-title > span:first-child { grid-area: 1 / 2; }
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
a[aria-disabled="true"] { cursor: default; opacity: .6; background: transparent; }
a[aria-current="page"] { color: var(--nav-blue); background: var(--nav-selected); font-weight: 600; }
small { margin-left: auto; color: var(--nav-sub); font-size: 12px; font-variant-numeric: tabular-nums; }
a[aria-current="page"] small { color: inherit; }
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
dialog.ontology-rail { top: 0; max-height: 100dvh; height: 100dvh; width: min(290px, 86vw); }
dialog.ontology-rail::backdrop { background: rgb(15 23 42 / 36%); }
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
  padding: 10px 14px;
  display: grid;
  gap: 10px;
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
