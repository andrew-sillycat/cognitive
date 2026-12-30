import { newPageState } from './useLocalList'
import type { InjectionKey, ShallowRef } from 'vue'
import type { LocationQuery, RouteLocationNormalizedLoaded } from 'vue-router'

type Category = 'entity' | 'relation' | 'struct'
export type OntologySection = Category | 'versions' | 'blueprints' | 'shared' | 'interfaces' | 'properties' | 'glossary' | 'groups' | 'overview' | 'logic' | 'actions' | 'functions' | 'skills' | 'journeys'

// The sidebar reflects only the open editor's draft, never a second fetch or cached counts from another model.
export type DefinitionCounts = Record<Category, number>
export const definitionCountsKey: InjectionKey<ShallowRef<DefinitionCounts | undefined>> = Symbol('definitionCounts')

// Only show counts reported by the corresponding model or workspace, never inferred from draft field names.
export type ResourceCounts = Partial<Record<'versions' | 'blueprints' | 'properties' | 'interfaces' | 'shared' | 'glossary' | 'groups' | 'logic' | 'actions' | 'functions' | 'skills' | 'journeys', number>>
export const resourceCountsKey: InjectionKey<ResourceCounts> = Symbol('resourceCounts')

export interface VersionBarReleaseItem {
  seq: number
  snapshot_digest: string
  semver: string
  release_kind: string
  active: boolean
}

export interface OntologyVersionBarState {
  domain: string
  activeVersion: string
  activeBase: string
  draftDirty: boolean
  draftRevision: number
  viewingDigest: string
  viewingVersion: string
  releases: VersionBarReleaseItem[]
}

export function emptyOntologyVersionBar(): OntologyVersionBarState {
  return {
    domain: '',
    activeVersion: '',
    activeBase: '',
    draftDirty: false,
    draftRevision: 0,
    viewingDigest: '',
    viewingVersion: '',
    releases: [],
  }
}

export const ontologyVersionBarKey: InjectionKey<OntologyVersionBarState> = Symbol('ontologyVersionBar')

export interface DraftCountSource {
  entities: Array<{ properties: unknown[] }>
  relations: unknown[]
  structs: unknown[]
  log_object_types?: unknown[]
  blueprints?: unknown[]
  interfaces?: Array<{ shared_properties?: unknown[] }>
  actions?: unknown[]
  journeys?: unknown[]
}

export function syncOntologyDraftCounts(
  doc: DraftCountSource | undefined,
  counts?: ShallowRef<DefinitionCounts | undefined>,
  resources?: ResourceCounts,
) {
  if (!doc) return
  if (counts) {
    counts.value = {
      entity: doc.entities.length,
      relation: doc.relations.length,
      struct: doc.structs.length,
    }
  }
  if (resources) {
    resources.properties = doc.entities.reduce((sum, e) => sum + e.properties.length, 0)
    if (resources.versions === undefined) {
      resources.versions = Array.isArray(doc.log_object_types) && doc.log_object_types.length > 0 ? doc.log_object_types.length : 1
    }
    if (Array.isArray(doc.blueprints)) resources.blueprints = doc.blueprints.length
    if (Array.isArray(doc.interfaces)) {
      resources.interfaces = doc.interfaces.length
      resources.shared = doc.interfaces.reduce((sum, it) => sum + (it.shared_properties?.length ?? 0), 0)
    }
    if (Array.isArray(doc.actions)) resources.actions = doc.actions.length
    if (Array.isArray(doc.journeys)) resources.journeys = doc.journeys.length
  }
}

export function emptyCatalogFilters(base = '') {
  return {
    base, entity: '', relation: '', struct: '', property: '', interfaces: '', shared: '',
    links: { cardinality: '', method: '', status: '' },
    pages: {
      entity: newPageState(), relation: newPageState(), struct: newPageState(),
      property: newPageState(), interfaces: newPageState(), shared: newPageState()
    }
  }
}
export const catalogFiltersKey: InjectionKey<ReturnType<typeof emptyCatalogFilters>> = Symbol('catalogFilters')

export function definitionCategory(query: LocationQuery): Category {
  if (query.category === 'struct') return 'struct'
  return query.category === 'relation' || query.copilotRelation ? 'relation' : 'entity'
}

const sections: Record<string, OntologySection> = {
  CognitiveOntologyDesign: 'entity',
  CognitiveOntologyProperties: 'properties',
  CognitiveSharedProperties: 'shared',
  CognitiveOntologyInterfaces: 'interfaces',
  CognitiveGlossary: 'glossary',
  CognitiveGroups: 'groups',
  CognitiveOntologyAiDesign: 'overview',
  CognitiveOntologyDefinitionLibrary: 'overview',
  CognitiveBusinessMap: 'overview',
  CognitiveFunctions: 'functions',
  CognitiveOntologySkills: 'skills',
  CognitiveJourneyDefinitions: 'journeys',
  CognitiveEntityWorkbench: 'entity',
  CognitiveCreateEntity: 'entity',
  CognitiveCreateRelation: 'relation',
  CognitivePropertyDetail: 'entity'
}
export const ontologyRoutes = Object.keys(sections)

export function ontologySection({ name, query }: RouteLocationNormalizedLoaded): OntologySection | undefined {
  if (name === 'CognitiveOntologyDesign') {
    if (query.category === 'versions') return 'versions'
    return definitionCategory(query)
  }
  if (name === 'CognitiveBusinessMap') {
    if (query.page === 'entities') return 'entity'
    if (query.page === 'relations') return 'relation'
    if (query.page === 'logic' || query.page === 'actions') return query.page
  }
  return sections[String(name)]
}
