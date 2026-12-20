import { computed, inject, provide, reactive, watch, type InjectionKey, type Ref } from 'vue'
import { useRoute, type LocationQueryRaw } from 'vue-router'
import { workspaceQuery } from './workspaceQuery'

export const objectPages = ['CognitiveObjectExplorer', 'CognitiveObjectSets', 'CognitiveInstanceGraph', 'CognitiveLineage', 'CognitiveExperienceCenter']
export const graphPage = 'CognitiveGraphReasoning'

function emptyFilters() {
  return {
    query: '', group: '', localTypeFilter: '', propFacets: {} as Record<string, string>,
    selectedPreviewKey: '', folded: false,
    pivotScope: null as { originLabel: string; targetTypeKey: string; allowedKeys: Set<string> } | null,
  }
}

function newExploration() {
  return {
    filters: emptyFilters(),
    objectQuery: {} as LocationQueryRaw,
    listQuery: undefined as LocationQueryRaw | undefined,
    graphQuery: {} as LocationQueryRaw,
  }
}

const explorationKey: InjectionKey<ReturnType<typeof newExploration>> = Symbol('exploration')
export function useExploration() {
  return inject(explorationKey, () => reactive(newExploration()), true)
}

export function provideExploration(identity: Ref<string>) {
  const route = useRoute()
  const state = reactive(newExploration())
  provide(explorationKey, state)
  const onGraph = computed(() => route.name === graphPage)
  const inExploration = computed(() => onGraph.value || objectPages.includes(String(route.name)))
  const context = computed(() => workspaceQuery(route.query))
  const scope = computed(() => inExploration.value ? JSON.stringify([identity.value, context.value]) : '')

  // Only keep navigation and filters in this workspace. Each visit reloads authorized data.
  watch(scope, () => Object.assign(state, newExploration()), { flush: 'sync' })
  watch(() => route.fullPath, () => {
    if (route.name === 'CognitiveObjectExplorer') {
      const { view, saved, type, instance } = route.query
      state.objectQuery = { view, saved, type, instance }
      if (!instance) state.listQuery = state.objectQuery
    }
    if (!onGraph.value) state.graphQuery = {}
  }, { immediate: true, flush: 'sync' })

  return {
    inExploration, onGraph, scope,
    objects: computed(() => ({ name: 'CognitiveObjectExplorer', query: { ...context.value, ...state.objectQuery } })),
    graph: computed(() => ({ name: graphPage, query: { ...context.value, ...state.graphQuery } })),
  }
}
