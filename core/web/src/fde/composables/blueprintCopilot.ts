import { inject, onScopeDispose, provide, shallowRef, type InjectionKey, type ShallowRef } from 'vue'
import type { BlueprintDiagnosticItem, BlueprintDiagnosticReport, SolutionCritiqueItem, SolutionCritiqueReport } from '../api/ontologyDesign.api'

export interface BlueprintCopilotSkill {
  id: 'KB01' | 'KB02' | 'KB03'
  label: string
  hint: string
}

export interface BlueprintCopilotResult {
  skillId: 'KB01' | 'KB02' | 'KB03' | 'GUARDRAIL'
  title: string
  summary: string
  items?: BlueprintDiagnosticItem[]
  critiqueItems?: SolutionCritiqueItem[]
}

export interface BlueprintCopilot {
  blueprintId: string
  blueprintName: string
  revision: number
  dataGapCount: number
  skills: BlueprintCopilotSkill[]
  runDraftFromProse(prose?: string): Promise<BlueprintCopilotResult>
  runDiagnose(): Promise<BlueprintDiagnosticReport>
  runCritique(): Promise<SolutionCritiqueReport>
  locateFinding(item: BlueprintDiagnosticItem): void
  locateCritique?(item: SolutionCritiqueItem): void
}

const key: InjectionKey<ShallowRef<BlueprintCopilot | undefined>> = Symbol('blueprintCopilot')

export function provideBlueprintCopilot() {
  provide(key, shallowRef<BlueprintCopilot>())
}

export function useBlueprintCopilot() {
  return inject(key, () => shallowRef<BlueprintCopilot>(), true)
}

export function bindBlueprintCopilot(page: BlueprintCopilot) {
  const slot = useBlueprintCopilot()
  slot.value = page
  onScopeDispose(() => {
    if (slot.value === page) slot.value = undefined
  })
}
