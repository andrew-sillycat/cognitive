<template>
  <button v-if="mobile" type="button" class="open-drawer" aria-label="本体功能"
    aria-haspopup="dialog" aria-controls="ontology-features" @click="openDrawer">
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18M3 12h18M3 19h18" /></svg>
  </button>
  <component :is="mobile ? 'dialog' : 'aside'" id="ontology-features" ref="rail"
    class="ontology-rail" :class="{ compact: collapsed }" aria-label="本体管理功能栏" @click.self="closeDrawer">
    <div class="rail-content">
      <div v-if="mobile" class="drawer-head">
        本体管理
        <button type="button" aria-label="关闭本体功能" @click="closeDrawer">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
        </button>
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
              <span v-if="!collapsed">{{ item.label }}</span>
              <small v-if="!collapsed && item.count !== undefined">{{ item.count }}</small>
            </a>
          </router-link>
        </template>
      </nav>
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
import { computed, ref } from 'vue'
import { isNavigationFailure, NavigationFailureType, useRoute, type LocationQuery, type NavigationFailure } from 'vue-router'
import { ontologySection, type DefinitionCounts, type OntologySection } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const props = defineProps<{ counts?: DefinitionCounts; mobile: boolean; collapsed: boolean; docked: boolean }>()
const emit = defineEmits<{ toggle: []; navigate: [] }>()
const route = useRoute()
const active = computed(() => ontologySection(route))
const rail = ref<HTMLElement>()

interface Item {
  id: OntologySection
  label: string
  icon: string
  route: string
  query: LocationQuery
  count?: number
  divider?: boolean
  disabled?: boolean
}

const items = computed<Item[]>(() => {
  const context = workspaceQuery(route.query)
  const catalog = (category: keyof DefinitionCounts) => ({
    route: 'CognitiveOntologyDesign',
    query: { ...context, category, ...(route.name === 'CognitiveOntologyDesign' && route.query.modelBase
      ? { modelBase: route.query.modelBase } : {}) },
    count: props.counts?.[category]
  })
  return [
    { id: 'overview', label: '本体总览', route: 'CognitiveOntologyDefinitionLibrary', query: context,
      icon: 'M3 3h7v7H3zM14 3h7v5h-7zM3 14h7v7H3zM14 12h7v9h-7z' },
    { id: 'entity', label: '对象类型', ...catalog('entity'), divider: true,
      icon: 'M12 2 3 7v10l9 5 9-5V7L12 2Zm0 20V12M3 7l9 5 9-5' },
    { id: 'relation', label: '关系类型', ...catalog('relation'),
      icon: 'M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7' },
    { id: 'struct', label: '结构体', ...catalog('struct'), disabled: props.counts?.struct === 0,
      icon: 'M9 3H8a3 3 0 0 0-3 3v3a3 3 0 0 1-3 3 3 3 0 0 1 3 3v3a3 3 0 0 0 3 3h1M15 3h1a3 3 0 0 1 3 3v3a3 3 0 0 0 3 3 3 3 0 0 0-3 3v3a3 3 0 0 1-3 3h-1' },
    { id: 'values', label: '值类型', route: 'CognitiveDataStandards', query: context,
      icon: 'M3 3h9l10 10-9 9L3 12ZM8 7a1 1 0 1 0 0 2 1 1 0 0 0 0-2Z' },
    { id: 'logic', label: '规则', route: 'CognitiveBusinessMap', query: { ...context, page: 'logic' }, divider: true,
      icon: 'M12 3V6M8 2h8v4H8zM5 16v-5h14v5M12 6v5M2 16h6v5H2zM16 16h6v5h-6z' },
    { id: 'actions', label: '行动', route: 'CognitiveBusinessMap', query: { ...context, page: 'actions' },
      icon: 'M14 2 4 14h7l-1 8 10-12h-7Z' },
    { id: 'functions', label: '函数', route: 'CognitiveFunctions', query: context,
      icon: 'M14 4c-3-2-5 0-5.5 3L6 18c-.5 3-2 4-4 3M4 11h8M14 12l7 8M21 12l-7 8' },
    { id: 'journeys', label: '业务旅程', route: 'CognitiveJourneyDefinitions', query: context,
      icon: 'M6 7a2.5 2.5 0 1 1 0-5 2.5 2.5 0 1 1 0 5ZM18 22a2.5 2.5 0 1 1 0-5 2.5 2.5 0 1 1 0 5ZM8.5 4.5H16a3.75 3.75 0 0 1 0 7.5H8a3.75 3.75 0 0 0 0 7.5h7.5' }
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
a + a { margin-top: 3px; }
hr { border: 0; border-top: 1px solid var(--nav-line); margin: 12px 8px; }
a:hover, button:hover { background: var(--nav-hover); }
a[aria-disabled="true"] { cursor: default; opacity: .6; background: transparent; }
a[aria-current="page"] { color: var(--nav-blue); background: var(--nav-selected); font-weight: 600; }
small { margin-left: auto; color: var(--nav-sub); font-size: 12px; font-variant-numeric: tabular-nums; }
a[aria-current="page"] small { color: inherit; }
:is(button, a):focus-visible { outline: 2px solid var(--nav-blue); outline-offset: -2px; }
.compress { color: var(--nav-sub); font-size: 13px; margin-top: 8px; }
@media (max-width: 960px) {
  aside .rail-content { padding-inline: 8px; }
  aside:not(.compact) :is(a, button) { gap: 8px; padding-inline: 8px; }
}
.compact .rail-content { padding-inline: 8px; }
.compact :is(a, button), .open-drawer, .drawer-head button { padding: 0; justify-content: center; }
.open-drawer { width: 36px; order: -1; flex: none; }
dialog.ontology-rail { top: 0; max-height: 100dvh; height: 100dvh; width: min(290px, 86vw); }
dialog.ontology-rail::backdrop { background: rgb(15 23 42 / 36%); }
.drawer-head { display: flex; justify-content: space-between; align-items: center; font-weight: 600; font-size: 16px; margin: 0 3px 12px 12px; }
.drawer-head button { width: 40px; }
</style>
