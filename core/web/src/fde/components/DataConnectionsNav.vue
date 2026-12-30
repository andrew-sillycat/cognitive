<template>
  <button
    v-if="mobile"
    type="button"
    class="open-drawer"
    aria-label="数据与连接目录"
    aria-haspopup="dialog"
    aria-controls="data-connections-directory"
    @click="openDrawer"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18M3 12h18M3 19h18" /></svg>
  </button>

  <component
    :is="mobile ? 'dialog' : 'aside'"
    id="data-connections-directory"
    ref="rail"
    class="dc-rail"
    :class="{ compact: collapsed }"
    aria-label="数据与连接功能栏"
    @click.self="closeDrawer"
  >
    <div class="rail-content">
      <div v-if="mobile" class="drawer-head">
        数据与连接
        <button type="button" aria-label="关闭数据与连接目录" @click="closeDrawer">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
        </button>
      </div>

      <nav aria-label="数据与连接目录">
        <template v-for="item in navItems" :key="item.id">
          <hr v-if="item.divider" />
          <router-link v-slot="{ href, navigate }" custom :to="{ name: item.route, query: item.query }">
            <a
              :href="href"
              :aria-label="item.label"
              :aria-current="!item.external && activeId === item.id ? 'page' : undefined"
              :title="collapsed ? item.label : undefined"
              @click="select($event, navigate)"
            >
              <svg aria-hidden="true" viewBox="0 0 24 24"><path :d="item.icon" /></svg>
              <span v-if="!collapsed" class="item-title">
                <span>{{ item.label }}</span>
                <span class="term" lang="en">{{ item.term }}</span>
              </span>
              <small v-if="!collapsed && item.external" aria-hidden="true">↗</small>
              <small v-else-if="!collapsed && item.count !== undefined">{{ item.count }}</small>
            </a>
          </router-link>
        </template>
      </nav>

      <button
        v-if="!mobile && !docked"
        type="button"
        class="compress"
        :aria-expanded="!collapsed"
        :aria-label="collapsed ? '展开数据与连接功能栏' : '收起数据与连接功能栏'"
        :title="collapsed ? '展开数据与连接功能栏' : '收起数据与连接功能栏'"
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
import { dataConnectionsDirectoryKey, emptyDataConnectionsDirectory } from '../composables/dataConnectionsNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

defineProps<{ mobile: boolean; collapsed: boolean; docked: boolean }>()
const emit = defineEmits<{ toggle: []; navigate: [] }>()

const route = useRoute()
const rail = ref<HTMLElement>()
const counts = inject(dataConnectionsDirectoryKey, emptyDataConnectionsDirectory())

const activeId = computed(() => {
  const name = String(route.name || '')
  if (name === 'CognitiveResourceCatalog') {
    if (route.query.view === 'bindings') return 'bindings'
    if (route.query.view === 'operators') return 'operators'
    return 'connections'
  }
  if (name === 'CognitiveDataSourceWorkbench' || name === 'CognitiveFileCollector') {
    const seg = String(route.query.seg || 'connect')
    if (seg === 'datasets' || seg === 'schedule' || seg === 'profile') return 'datasets'
    return 'access'
  }
  if (
    name === 'CognitiveKnowledgeIntoGraph' ||
    name === 'CognitiveKnowledgePipeline' ||
    name === 'CognitivePipelineBackfillDetail' ||
    name === 'CognitiveGraphFormationDetail' ||
    name === 'CognitiveLineage' ||
    name === 'CognitiveFileAssetProcessing'
  ) {
    return 'pipelines'
  }
  if (name === 'CognitiveModelPackLoading' || name === 'CognitiveAssetMarket') {
    return 'packs'
  }
  return 'connections'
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
}

const navItems = computed<NavItem[]>(() => {
  const ctx = workspaceQuery(route.query)
  return [
    {
      id: 'connections',
      label: '外部连接器',
      term: 'Connections',
      route: 'CognitiveResourceCatalog',
      query: ctx,
      count: counts.connections,
      icon: 'M9 7H6a4 4 0 0 0 0 8h3m6-8h3a4 4 0 0 1 0 8h-3m-7-4h8',
    },
    {
      id: 'access',
      label: '数据源接入',
      term: 'Source access',
      route: 'CognitiveDataSourceWorkbench',
      query: { ...ctx, seg: 'connect' },
      count: counts.dataSources,
      icon: 'M12 3c4.4 0 8 1.3 8 3s-3.6 3-8 3-8-1.3-8-3 3.6-3 8-3Zm-8 3v6c0 1.7 3.6 3 8 3s8-1.3 8-3V6m-16 6v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6',
    },
    {
      id: 'datasets',
      label: '数据集与同步',
      term: 'Datasets & sync',
      route: 'CognitiveDataSourceWorkbench',
      query: { ...ctx, seg: 'datasets' },
      icon: 'M4 5h16v14H4zM4 9.5h16M4 14h16M9.5 9.5V19',
    },
    {
      id: 'pipelines',
      label: '文档入图流水线',
      term: 'Doc pipelines',
      route: 'CognitiveKnowledgeIntoGraph',
      query: ctx,
      icon: 'M6 3h9l4 4v14H6zM14 3v5h5M9.5 13h6M9.5 16.5h4',
    },
    {
      id: 'bindings',
      label: '本体供数对账',
      term: 'Ontology bindings',
      route: 'CognitiveResourceCatalog',
      query: { ...ctx, view: 'bindings' },
      count: counts.ontologySlots,
      divider: true,
      icon: 'M4 6h6v5H4zM14 6h6v5h-6zM9 15h6v5H9zM10 8.5h4M7 11v3.5a2 2 0 0 0 2 2M17 11v3.5a2 2 0 0 1-2 2',
    },
    {
      id: 'operators',
      label: '入图算子探活',
      term: 'Runtime operators',
      route: 'CognitiveResourceCatalog',
      query: { ...ctx, view: 'operators' },
      count: counts.operators,
      divider: true,
      icon: 'M9 3v2m6-2v2M9 19v2m6-2v2M3 9h2m-2 6h2m14-6h2m-2 6h2M7 7h10v10H7z',
    },
    {
      id: 'packs',
      label: '模型包导入导出',
      term: 'Model packs',
      route: 'CognitiveModelPackLoading',
      query: ctx,
      icon: 'm12 3 8 4.5v9L12 21l-8-4.5v-9L12 3Zm0 9 8-4.5M12 12v9m0-9L4 7.5',
    },
    {
      id: 'ontology',
      label: '本体管理',
      term: 'Ontology manager',
      route: 'CognitiveOntologyDesign',
      query: ctx,
      divider: true,
      external: true,
      icon: 'M9 3h6v5H9zM2 16h6v5H2zM16 16h6v5h-6zM12 8v4M5 16v-4h14v4',
    },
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
.dc-rail {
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

a svg {
  grid-row: 1 / 3;
}

a small {
  grid-area: 1 / 3;
}

.item-title > span:first-child {
  grid-area: 1 / 2;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.item-title .term {
  grid-area: 2 / 2 / 3 / -1;
}

.term {
  color: var(--nav-sub);
  font-size: 11px;
  font-weight: 400;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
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

a[aria-current='page'] small {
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

dialog.dc-rail {
  top: 0;
  max-height: 100dvh;
  height: 100dvh;
  width: min(290px, 86vw);
}

dialog.dc-rail::backdrop {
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
</style>
