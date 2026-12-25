import { inject, onBeforeUnmount, provide, shallowRef, watchEffect, type InjectionKey, type ShallowRef } from 'vue'

export interface OntologyDetailTab {
  id: string
  label: string
  count?: number | string
  icon?: string
}

export interface OntologyDetailSummaryItem {
  label: string
  value: string
}

export interface OntologyDetailContext {
  backLabel: string
  title: string
  subtitle?: string
  badgeKind?: string
  badgeResource?: 'object' | 'relation' | 'struct' | 'action' | 'function' | 'journey' | 'interface' | 'shared' | 'property' | 'terminology' | 'group' | 'cube'
  statusLabel?: string
  statusTone?: 'ok' | 'pending' | 'err'
  summary?: OntologyDetailSummaryItem[]
  tabs: OntologyDetailTab[]
  activeTab: string
  onBack: () => void
  onSelectTab: (tabId: string) => void
}

export const ontologyDetailNavKey: InjectionKey<ShallowRef<OntologyDetailContext | null>> = Symbol('ontologyDetailNav')

export function provideOntologyDetailNav(): ShallowRef<OntologyDetailContext | null> {
  const ctx = shallowRef<OntologyDetailContext | null>(null)
  provide(ontologyDetailNavKey, ctx)
  return ctx
}

export function useOntologyDetailNav(getter: () => OntologyDetailContext | null): void {
  const target = inject(ontologyDetailNavKey, null)
  if (!target) return
  let owned: OntologyDetailContext | null = null
  const stop = watchEffect(() => {
    const next = getter()
    owned = next
    target.value = next
  })
  onBeforeUnmount(() => {
    stop()
    if (target.value === owned) {
      target.value = null
    }
  })
}
