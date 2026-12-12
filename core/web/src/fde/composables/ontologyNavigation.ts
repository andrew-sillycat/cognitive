import type { InjectionKey, ShallowRef } from 'vue'
import type { LocationQuery, RouteLocationNormalizedLoaded } from 'vue-router'

type Category = 'entity' | 'relation' | 'struct'
export type OntologySection = Category | 'overview' | 'values' | 'logic' | 'actions' | 'functions' | 'journeys'

// The sidebar reflects only the open editor's draft, never a second fetch or cached counts from another model.
export type DefinitionCounts = Record<Category, number>
export const definitionCountsKey: InjectionKey<ShallowRef<DefinitionCounts | undefined>> = Symbol('definitionCounts')

export function emptyCatalogFilters(base = '') {
  return { base, entity: '', relation: '', struct: '' }
}
export const catalogFiltersKey: InjectionKey<ReturnType<typeof emptyCatalogFilters>> = Symbol('catalogFilters')

export function definitionCategory(query: LocationQuery): Category {
  if (query.category === 'struct') return 'struct'
  return query.category === 'relation' || query.copilotRelation ? 'relation' : 'entity'
}

const sections: Record<string, OntologySection> = {
  CognitiveOntologyDesign: 'entity',
  CognitiveOntologyAiDesign: 'overview',
  CognitiveOntologyDefinitionLibrary: 'overview',
  CognitiveDataStandards: 'values',
  CognitiveBusinessMap: 'overview',
  CognitiveFunctions: 'functions',
  CognitiveJourneyDefinitions: 'journeys',
  CognitiveEntityWorkbench: 'entity',
  CognitiveCreateEntity: 'entity',
  CognitiveCreateRelation: 'relation',
  CognitivePropertyDetail: 'entity'
}
export const ontologyRoutes = Object.keys(sections)

export function ontologySection({ name, query }: RouteLocationNormalizedLoaded): OntologySection | undefined {
  if (name === 'CognitiveOntologyDesign') return definitionCategory(query)
  if (name === 'CognitiveBusinessMap') {
    if (query.page === 'entities') return 'entity'
    if (query.page === 'relations') return 'relation'
    if (query.page === 'logic' || query.page === 'actions') return query.page
  }
  return sections[String(name)]
}
