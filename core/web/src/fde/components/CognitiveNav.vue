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
    name: 'CognitiveOntologyDesign', label: '本体管理', description: '管理对象、属性、接口、关系、规则逻辑与行动',
    icon: 'M9 3h6v5H9zM2 16h6v5H2zM16 16h6v5h-6zM12 8v4M5 16v-4h14v4',
    related: ontologyRoutes
  },
  {
    name: 'CognitiveObjectExplorer', label: '对象浏览', description: '查看对象实例、对象集、事实图谱与语义溯源',
    icon: 'M4 6a8 3 0 1 0 16 0 8 3 0 1 0-16 0Zm0 0v12a8 3 0 0 0 16 0V6M4 12a8 3 0 0 0 16 0',
    related: ['CognitiveObjectSets', 'CognitiveInstanceGraph', 'CognitiveLineage', 'CognitiveExperienceCenter']
  },
  {
    name: 'CognitiveGraphReasoning', label: '图谱推演', description: '多跳寻径、互保闭环检测、股权穿透与风险冲击沙箱',
    icon: 'M6 5a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm12 0a2 2 0 1 0 0 4 2 2 0 0 0 0-4ZM6 15a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm12 0a2 2 0 1 0 0 4 2 2 0 0 0 0-4ZM8 7h8M6 9v6m12-6v6M8 17h8'
  },
  {
    name: 'CognitiveSceneViews', label: '场景视图', description: '配置、发布和使用多视角场景办案工作台',
    icon: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2ZM3 9h18M10 9v12',
    related: ['CognitiveSceneViewPublished']
  },
  {
    name: 'CognitiveGlossary', label: '术语词典', description: '查阅和维护术语、同义词及业务词典',
    icon: 'M12 6C9 4 6 4 2 4v15c4 0 7 0 10 2 3-2 6-2 10-2V4c-4 0-7 0-10 2Zm0 0v15'
  },
  {
    name: 'CognitiveResourceCatalog', label: '资源目录', description: '查找数据源、服务、工具和外部资产',
    icon: 'M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z',
    related: ['CognitiveDataSourceWorkbench', 'CognitiveDataSourceAccess', 'CognitiveCollectionSchedule',
      'CognitiveMetaGovernance', 'CognitiveFileCollector', 'CognitiveAssetMarket', 'CognitiveModelPackLoading',
      'CognitiveKnowledgeIntoGraph', 'CognitiveKnowledgePipeline', 'CognitivePipelineBackfillDetail',
      'CognitiveGraphFormationDetail', 'CognitiveFileAssetProcessing']
  },
  {
    name: 'CognitiveAiOrchestration', label: 'AI 编排', description: '配置智能体、AI Logic 与工具',
    icon: 'M3 3h6v6H3zM15 15h6v6h-6zM9 6h6a3 3 0 0 1 3 3v6M6 9v6a3 3 0 0 0 3 3h6',
    related: ['CognitiveAiWorkbench', 'CognitiveAgentChat']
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
