import { inject, onScopeDispose, provide, shallowRef, type InjectionKey, type ShallowRef } from 'vue'
import type { GraphPage, GraphPreview } from '../api/copilot.api'
import type { GraphNode, GraphSkill } from '../api/graphReasoning.api'

// Owned by the active layout, not a singleton. A remounted graph cannot receive
// a reply for an earlier route, workspace, user or document.
export interface GraphCopilot {
  documentKey: string
  skills: GraphSkill[]
  nodes: GraphNode[]
  blocked: string
  snapshot(): GraphPage
  show(preview: GraphPreview, index?: number, shortest?: boolean): void
}
const key: InjectionKey<ShallowRef<GraphCopilot | undefined>> = Symbol('graphCopilot')
export function provideGraphCopilot() {
  provide(key, shallowRef<GraphCopilot>())
}
export function useGraphCopilot() {
  return inject(key, () => shallowRef<GraphCopilot>(), true)
}
export function bindGraphCopilot(page: GraphCopilot) {
  const slot = useGraphCopilot()
  slot.value = page
  onScopeDispose(() => { if (slot.value === page) slot.value = undefined })
}
