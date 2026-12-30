<template>
  <div ref="switcher" class="app-switcher" @focusout="onFocusOut" @keydown.esc="cancel">
    <button
      ref="trigger"
      type="button"
      class="app-trigger"
      aria-label="切换应用"
      aria-describedby="current-app"
      title="切换应用"
      :aria-expanded="open"
      aria-controls="application-list"
      @click="emit('toggle')"
      @keydown.down.prevent="open ? moveFocus(1) : emit('toggle')">
      <svg aria-hidden="true" viewBox="0 0 24 24"><path d="M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z" /></svg>
      <span id="current-app">{{ active?.label ?? '应用' }}</span>
      <svg aria-hidden="true" class="chevron" viewBox="0 0 24 24"><path d="m6 9 6 6 6-6" /></svg>
    </button>
    <nav
      v-show="open"
      id="application-list"
      ref="list"
      class="cognitive-nav"
      aria-label="应用"
      @keydown.down.prevent="moveFocus(1)"
      @keydown.up.prevent="moveFocus(-1)"
      @keydown.home.prevent="moveFocus('first')"
      @keydown.end.prevent="moveFocus('last')">
      <router-link v-for="item in items" :key="item.name" v-slot="{ href, navigate }" custom
        :to="{ name: item.name, query: context }">
        <a :href="href" class="nav-domain-link" :class="{ active: active === item }"
          :aria-label="item.label" :aria-current="active === item ? 'page' : undefined"
          @click="openApp($event, navigate)">
          <svg aria-hidden="true" viewBox="0 0 24 24"><path :d="item.icon" /></svg>
          <span>{{ item.label }}<small>{{ item.description }}</small></span>
          <svg v-if="active === item" aria-hidden="true" viewBox="0 0 24 24"><path d="m5 12 4 4L19 6" /></svg>
        </a>
      </router-link>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { onClickOutside, useEventListener } from '@vueuse/core'
import { computed, nextTick, ref, watch } from 'vue'
import { isNavigationFailure, NavigationFailureType, useRoute, type NavigationFailure } from 'vue-router'
import { graphPage, objectPages } from '../composables/explorationNavigation'
import { ontologyRoutes } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ toggle: []; dismiss: []; navigate: [] }>()
const switcher = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
const list = ref<HTMLElement>()
const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const items = [
  {
    name: 'CognitiveSolutionDesigner', label: '方案设计', description: '端到端规划数据源、本体、AI 逻辑、可执行场景工作台与受控动作',
    icon: 'M3 4h6v5H3zM15 4h6v5h-6zM9 15h6v5H9zM9 6.5h6M6 9v3.5a2.5 2.5 0 0 0 2.5 2.5H9M18 9v3.5a2.5 2.5 0 0 1-2.5 2.5H15',
    related: ['CognitiveSolutionDesigner', 'CognitiveBusinessBlueprints']
  },
  {
    name: 'CognitiveOntologyDesign', label: '本体管理', description: '管理对象、属性、接口、关系、规则逻辑与行动',
    icon: 'M9 3h6v5H9zM2 16h6v5H2zM16 16h6v5h-6zM12 8v4M5 16v-4h14v4',
    related: ontologyRoutes
  },
  {
    name: 'CognitiveObjectExplorer', label: '业务探索', description: '查找对象、查看档案，追踪对象之间的关系',
    icon: 'M18 10a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0Zm-2 5.5 5 5',
    related: [...objectPages, graphPage]
  },
  {
    name: 'CognitiveSceneViews', label: '场景视图', description: '按业务场景核对证据、查看风险、提交处理意见',
    icon: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2ZM3 9h18M10 9v12',
    related: ['CognitiveSceneViewPublished']
  },
  {
    name: 'CognitiveResourceCatalog', label: '数据与连接', description: '管理外部连接器、数据集同步、文档入图流水线与本体供数对账',
    icon: 'M9 7H6a4 4 0 0 0 0 8h3m6-8h3a4 4 0 0 1 0 8h-3m-7-4h8',
    related: ['CognitiveDataSourceWorkbench', 'CognitiveDataSourceAccess', 'CognitiveCollectionSchedule',
      'CognitiveMetaGovernance', 'CognitiveFileCollector', 'CognitiveAssetMarket', 'CognitiveModelPackLoading',
      'CognitiveKnowledgeIntoGraph', 'CognitiveKnowledgePipeline', 'CognitivePipelineBackfillDetail',
      'CognitiveGraphFormationDetail', 'CognitiveLineage', 'CognitiveFileAssetProcessing']
  },
  {
    name: 'CognitiveAiOrchestration', label: 'AI 编排', description: '建模任务委托契约并编译输出 DeepSeek Harness 运行包',
    icon: 'M3 3h6v6H3zM15 15h6v6h-6zM9 6h6a3 3 0 0 1 3 3v6M6 9v6a3 3 0 0 0 3 3h6',
    related: ['CognitiveAiWorkbench']
  },
  {
    name: 'CognitiveEvaluationCenter', label: '评测中心', description: '对照函数与 AIP Logic 版本，核查逐例结果和步骤',
    icon: 'M9 5H5a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V7a2 2 0 0 0-2-2h-4M9 3h6v4H9zM8 14l3 3 5-6'
  },
  {
    name: 'CognitiveDeveloperConsole', label: '开发者控制台', description: '管理 OSDK 应用范围、实时 SDK 文档与 Ontology MCP',
    icon: 'm8 9-4 3 4 3M16 9l4 3-4 3M13.5 6l-3 12'
  },
  {
    name: 'CognitiveFactorySettings', label: '系统设置', description: '管理模型、发布和权限',
    icon: 'M3 7h3m6 0h9M3 17h9m6 0h3M6 7a3 3 0 1 0 6 0 3 3 0 1 0-6 0Zm6 10a3 3 0 1 0 6 0 3 3 0 1 0-6 0Z',
    related: ['CognitiveAiFoundation', 'CognitivePermissionGovernance',
      'CognitiveEnterpriseOntologyLibrary', 'CognitiveRuleCenter']
  }
]
const active = computed(() => items.find(item => item.name === route.name || item.related?.includes(String(route.name))))

watch(() => props.open, async open => {
  if (!open) return
  await nextTick()
  const link = list.value?.querySelector<HTMLAnchorElement>('a[aria-current="page"]') ?? list.value?.querySelector('a')
  link?.focus()
})

function moveFocus(direction: 1 | -1 | 'first' | 'last') {
  const links = Array.from(list.value?.querySelectorAll('a') ?? [])
  const current = links.findIndex(link => link === document.activeElement)
  const index = direction === 'first' ? 0 : direction === 'last' ? links.length - 1
    : (current + direction + links.length) % links.length
  links[index]?.focus()
}

function cancel(event: KeyboardEvent | PopStateEvent) {
  if (!props.open) return
  if (event instanceof KeyboardEvent) {
    if (event.isComposing) return
    event.stopPropagation()
  }
  emit('dismiss')
  trigger.value?.focus()
}

// Browser history can change the active application without a click in the list.
useEventListener(window, 'popstate', cancel)

function onFocusOut(event: FocusEvent) {
  if (props.open && event.relatedTarget instanceof Node && !switcher.value?.contains(event.relatedTarget)) {
    emit('dismiss')
  }
}

onClickOutside(switcher, () => {
  if (props.open) emit('dismiss')
})

async function openApp(event: MouseEvent, navigate: (event: MouseEvent) => Promise<void | NavigationFailure>) {
  // Keep native new-tab behavior and wait for editors' unsaved-change guards.
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) return
  const failure = await navigate(event)
  if (failure && !isNavigationFailure(failure, NavigationFailureType.duplicated)) return
  if (props.open) emit('navigate')
}
</script>

<style lang="scss" scoped>
.app-switcher { position: relative; }
svg {
  width: 18px;
  height: 18px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
  flex: none;
}
.app-trigger, .nav-domain-link {
  display: flex;
  align-items: center;
  gap: 10px;
  border-radius: 6px;
  color: var(--nav-body);
  &:hover { background: var(--nav-hover); }
  &:focus-visible { outline: 2px solid var(--nav-blue); outline-offset: -2px; }
  &[aria-expanded="true"], &.active { background: var(--nav-selected); color: var(--nav-blue); }
}
.app-trigger {
  padding: 0 10px;
  min-height: 36px;
  background: transparent;
  border: none;
  font: inherit;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
  .chevron { width: 15px; height: 15px; }
  &[aria-expanded="true"] .chevron { transform: rotate(180deg); }
}
.cognitive-nav {
  position: absolute;
  inset: calc(100% + 5px) auto auto 0;
  width: min(304px, calc(100vw - 24px));
  max-height: calc(100dvh - var(--app-header-height) - 12px);
  box-sizing: border-box;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 6px;
  border-radius: 10px;
  border: 1px solid var(--nav-line);
  background: var(--nav-paper);
  box-shadow: 0 12px 34px #0b1a3421, 0 2px 6px #0b1a3408;
}
.nav-domain-link {
  gap: 13px;
  padding: 9px 12px;
  text-decoration: none;
  font-weight: 600;
  span { flex: 1; }
  small { display: block; margin-top: 2px; color: var(--nav-sub); font-size: 12px; font-weight: 400; }
}
@media (max-width: 560px) {
  .app-trigger { gap: 6px; padding: 0 7px; }
  .cognitive-nav { position: fixed; inset: var(--app-header-height) auto auto 12px; }
}
</style>
