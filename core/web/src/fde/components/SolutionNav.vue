<template>
  <button
    v-if="mobile"
    type="button"
    class="open-drawer"
    aria-label="方案目录"
    aria-haspopup="dialog"
    aria-controls="solution-directory"
    @click="openDrawer"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 5h18M3 12h18M3 19h18" /></svg>
  </button>

  <component
    :is="mobile ? 'dialog' : 'aside'"
    id="solution-directory"
    ref="rail"
    class="solution-rail"
    :class="{ compact: collapsed }"
    aria-label="方案设计目录栏"
    @click.self="closeDrawer"
  >
    <div class="rail-content">
      <div v-if="mobile" class="drawer-head">
        方案设计目录
        <button type="button" aria-label="关闭方案目录" @click="closeDrawer">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
        </button>
      </div>

      <nav aria-label="方案目录">
        <!-- Top Solution Directory Views -->
        <router-link
          v-for="item in primaryItems"
          :key="item.id"
          v-slot="{ href, navigate }"
          custom
          :to="{ name: 'CognitiveSolutionDesigner', query: item.query }"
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

        <!-- Workspace Solution Instances Tree -->
        <div v-if="!collapsed" class="group-caption">
          <span>业务方案实例</span>
          <small v-if="directory.loaded">{{ directory.solutions.length }}</small>
        </div>

        <template v-for="sol in directory.solutions" :key="sol.id">
          <router-link
            v-slot="{ href, navigate }"
            custom
            :to="{ name: 'CognitiveSolutionDesigner', query: { ...context, blueprint: sol.id, ...(currentTab !== 'swimlane' ? { tab: currentTab } : {}) } }"
          >
            <a
              :href="href"
              class="sol-entry"
              :aria-label="sol.name"
              :aria-current="activeBlueprintId === sol.id ? 'page' : undefined"
              :title="`${sol.name} (${sol.id})`"
              @click="select($event, navigate)"
            >
              <span class="sol-icon-wrap" aria-hidden="true">
                <svg viewBox="0 0 24 24">
                  <path d="M3 4h6v5H3zM15 4h6v5h-6zM9 15h6v5H9zM9 6.5h6M6 9v3.5a2.5 2.5 0 0 0 2.5 2.5H9M18 9v3.5a2.5 2.5 0 0 1-2.5 2.5H15" />
                </svg>
                <i class="sol-dot" :class="sol.gapCount > 0 ? 'warn' : 'ok'" />
              </span>
              <span v-if="!collapsed" class="item-title">
                <span class="truncate">{{ sol.name }}</span>
                <span class="term">
                  {{ sol.stageCount }} 阶段 · {{ sol.gapCount > 0 ? `${sol.gapCount} 项待接源` : '供数已齐' }}
                </span>
              </span>
              <small v-if="!collapsed" :class="{ 'gap-num': sol.gapCount > 0 }">
                {{ sol.gapCount > 0 ? `!${sol.gapCount}` : '✓' }}
              </small>
            </a>
          </router-link>

          <!-- Active Solution Perspectives Sub-Tree -->
          <div v-if="activeBlueprintId === sol.id && !collapsed" class="sol-subnav" role="group" :aria-label="`${sol.name} 设计视图`">
            <router-link
              v-for="sub in subViews(sol)"
              :key="sub.tab"
              v-slot="{ href, navigate }"
              custom
              :to="{ name: 'CognitiveSolutionDesigner', query: { ...context, blueprint: sol.id, ...(sub.tab !== 'swimlane' ? { tab: sub.tab } : {}) } }"
            >
              <a
                :href="href"
                class="sub-link"
                :class="{ active: currentTab === sub.tab }"
                :aria-label="sub.label"
                @click="select($event, navigate)"
              >
                <span class="sub-branch" aria-hidden="true" />
                <span class="sub-text">{{ sub.label }}</span>
                <small v-if="sub.badge !== undefined">{{ sub.badge }}</small>
              </a>
            </router-link>
          </div>
        </template>

        <router-link
          v-if="directory.loaded && !directory.solutions.length && !collapsed && directory.canWrite"
          v-slot="{ href, navigate }"
          custom
          :to="{ name: 'CognitiveSolutionDesigner', query: { ...context, view: 'create' } }"
        >
          <a :href="href" class="empty-sol-link" aria-label="创建第一套方案" @click="select($event, navigate)">
            <svg aria-hidden="true" viewBox="0 0 24 24"><path d="M12 5v14M5 12h14" /></svg>
            <span>暂无方案 · 点击起草 →</span>
          </a>
        </router-link>

        <hr />

        <!-- Linked Delivery Surfaces -->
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
        :aria-label="collapsed ? '展开方案目录栏' : '收起方案目录栏'"
        :title="collapsed ? '展开方案目录栏' : '收起方案目录栏'"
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
import { emptySolutionDirectory, solutionDirectoryKey, type SolutionDirectoryEntry } from '../composables/solutionNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

defineProps<{ mobile: boolean; collapsed: boolean; docked: boolean }>()
const emit = defineEmits<{ toggle: []; navigate: [] }>()

const route = useRoute()
const rail = ref<HTMLElement>()
const directory = inject(solutionDirectoryKey, emptySolutionDirectory())
const context = computed(() => workspaceQuery(route.query))

const activeBlueprintId = computed(() =>
  typeof route.query.blueprint === 'string' ? route.query.blueprint.trim() : '',
)

const currentTab = computed(() => {
  const raw = route.query.tab
  if (raw === 'arch' || raw === 'projection') return raw
  return 'swimlane'
})

const activePrimary = computed(() => {
  if (activeBlueprintId.value) return ''
  if (route.query.view === 'references') return 'references'
  if (route.query.view === 'create') return 'create'
  if (route.query.filter === 'gaps') return 'gaps'
  if (route.query.filter === 'ready') return 'ready'
  return 'all'
})

const gapCount = computed(() => directory.solutions.filter(s => s.gapCount > 0).length)
const readyCount = computed(() => directory.solutions.filter(s => s.gapCount === 0).length)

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
  const list: NavItem[] = [
    {
      id: 'all',
      label: '全部方案',
      term: 'All Solutions',
      query: ctx,
      count: directory.loaded ? directory.solutions.length : undefined,
      icon: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
    },
    {
      id: 'gaps',
      label: '待消解缺口',
      term: 'Pending Supply',
      query: { ...ctx, filter: 'gaps' },
      count: directory.loaded ? gapCount.value : undefined,
      icon: 'M12 3 2.5 20h19L12 3Zm0 6v5m0 3.5h.01',
    },
    {
      id: 'ready',
      label: '已就绪方案',
      term: 'Ready Solutions',
      query: { ...ctx, filter: 'ready' },
      count: directory.loaded ? readyCount.value : undefined,
      icon: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10zm-3-10 2 2 4-4',
    },
    {
      id: 'references',
      label: '参考方案库',
      term: 'Reference Library',
      query: { ...ctx, view: 'references' },
      count: directory.referenceCount,
      icon: 'M12 6C9 4 6 4 2 4v15c4 0 7 0 10 2 3-2 6-2 10-2V4c-4 0-7 0-10 2Zm0 0v15',
    },
  ]
  if (directory.canWrite) {
    list.push({
      id: 'create',
      label: 'AIP 新建方案',
      term: 'AIP Architect',
      query: { ...ctx, view: 'create' },
      icon: 'M12 5v14M5 12h14',
    })
  }
  return list
})

function subViews(sol: SolutionDirectoryEntry) {
  return [
    { tab: 'arch', label: '全栈方案架构', badge: sol.liveNodeCount },
    { tab: 'swimlane', label: '人机协同泳道', badge: sol.stageCount },
    { tab: 'projection', label: '供数与就绪台账', badge: sol.gapCount },
  ]
}

const linkedSurfaces = [
  {
    name: 'CognitiveSceneViews',
    label: '场景视图',
    term: 'Executable Views',
    icon: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2ZM3 9h18M10 9v12',
  },
  {
    name: 'CognitiveOntologyDefinitionLibrary',
    label: '本体管理',
    term: 'Ontology Assets',
    icon: 'M12 2 3 7v10l9 5 9-5V7L12 2Zm0 20V12M3 7l9 5 9-5',
  },
]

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
.solution-rail {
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
  min-height: 46px;
}
a > svg, a > .sol-icon-wrap { grid-row: 1 / 3; }
a small { grid-area: 1 / 3; }
.item-title > span:first-child { grid-area: 1 / 2; min-width: 0; }
.item-title .term { grid-area: 2 / 2 / 3 / -1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.truncate {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.term { color: var(--nav-sub); font-size: 11px; font-weight: 400; }
a[aria-current="page"] .term { color: inherit; opacity: 0.88; }
a + a { margin-top: 2px; }
hr { border: 0; border-top: 1px solid var(--nav-line); margin: 11px 8px; }

.group-caption {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 13px 6px;
  font-size: 11px;
  font-weight: 600;
  color: var(--nav-sub);
}

.sol-icon-wrap {
  position: relative;
  display: inline-grid;
  place-items: center;
  width: 18px;
  height: 18px;
}
.sol-dot {
  position: absolute;
  right: -2px;
  bottom: -2px;
  width: 6.5px;
  height: 6.5px;
  border-radius: 999px;
  border: 1.5px solid var(--nav-paper);
}
.sol-dot.ok { background: #10b981; }
.sol-dot.warn { background: #f59e0b; }

.gap-num {
  color: #d97706 !important;
  font-weight: 650;
}

.sol-subnav {
  position: relative;
  display: grid;
  gap: 2px;
  margin: 2px 0 6px 20px;
  padding-left: 11px;
}
.sol-subnav::before {
  content: '';
  position: absolute;
  inset: 2px auto 2px 0;
  width: 1px;
  background: var(--nav-line);
}
.sub-link {
  min-height: 32px;
  padding: 0 10px;
  gap: 8px;
  font-size: 12.5px;
  color: var(--nav-sub);
}
.sub-link .sub-text {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sub-link.active {
  color: var(--nav-blue);
  background: var(--nav-selected);
  font-weight: 600;
}

.empty-sol-link {
  font-size: 12.5px;
  color: var(--nav-sub);
}

@media (max-height: 870px) {
  a:has(.item-title) { min-height: 42px; }
  hr { margin-block: 6px; }
}
a:hover, button:hover { background: var(--nav-hover); }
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
dialog.solution-rail { top: 0; max-height: 100dvh; height: 100dvh; width: min(290px, 86vw); }
dialog.solution-rail::backdrop { background: rgb(15 23 42 / 36%); }
.drawer-head { display: flex; justify-content: space-between; align-items: center; font-weight: 600; font-size: 16px; margin: 0 3px 12px 12px; }
.drawer-head button { width: 40px; }
</style>
