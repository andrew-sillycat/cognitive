import type { GraphReasoningPreset } from './graphReasoning.api'
import { cognitiveFetch } from './cognitiveFetch'
import { groupQuery, type GroupScope } from './groups.api'

export interface Definition {
  key: string
  label: string
  description: string
}

export interface DesignProperty extends Definition {
  type: string
  source_column?: string
  struct_ref?: string
  term_ref?: string
  required: boolean
}

export type StructField = Omit<DesignProperty, 'label' | 'source_column'>

export interface SharedProperty {
  key: string
  type: string
  struct_ref?: string
  term_ref?: string
  required: boolean
}

export interface InterfaceImplementation {
  entity_type: string
  property_bindings?: Record<string, string>
}

export interface DesignInterface extends Definition {
  shared_properties: SharedProperty[]
  implementations: InterfaceImplementation[]
  references: string[]
  changed: boolean
}

export interface EntityInterfaceBinding {
  key: string
  label: string
  property_bindings: Record<string, string>
}

export interface ActionParameter {
  name: string
  type: string
  required: boolean
  source?: string
}

export interface ActionEffect {
  effect_type: 'update_property' | 'create_object' | 'link_objects' | 'delete_object' | string
  target: string
  expression?: string
}

export interface ActionStateTransition {
  object_type: string
  property: string
  from: string
  to: string
}

export interface DesignAction extends Definition {
  target_entity: string
  skill_id?: string
  requires_approval: boolean
  allowed_actor_kinds?: string[]
  parameters: ActionParameter[]
  preconditions: string[]
  effects: ActionEffect[]
  state_transitions: ActionStateTransition[]
  references: string[]
  changed: boolean
}

export interface JourneyStage {
  id: string
  name: string
  description?: string
  action_refs: string[]
  next_stages?: string[]
}

export interface DesignJourney extends Definition {
  tracked_object_type: string
  subject_type?: string
  objective: string
  reads: string[]
  approval_required: boolean
  success_field?: string
  success_value?: string
  stages: JourneyStage[]
  changed: boolean
}

export interface DesignStruct extends Definition {
  fields: StructField[]
  builtin: boolean
  references: string[]
  changed: boolean
}

export interface EntityUsage {
  kind: 'view' | 'interface' | 'logic' | 'action' | 'function' | 'journey' | 'event'
  key: string
  label: string
  role?: string
  fields?: string[]
  broken?: string[]
}

export interface DesignEntity extends Definition {
  primary_keys: string[]
  primary_display?: string
  data_source?: string
  properties: DesignProperty[]
  implements?: EntityInterfaceBinding[]
  usages?: EntityUsage[]
  changed: boolean
}

export interface RelationMapping {
  mode: 'direct' | 'join_table' | 'foreign_key' | 'backing_object' | 'manual' | 'api' | 'unconfigured'
  dataset?: string
  source_field?: string
  target_field?: string
  bridge_entity?: string
  source_link?: string
  target_link?: string
}

export interface RelationProperty {
  name: string
  type: string
  description?: string
  required?: boolean
  struct_ref?: string
  enum?: string[]
}

export type Adjudication = 'auto_if_anchored' | 'human_confirm' | 'human_only' | 'unconfigured'

export interface RelationOptions {
  adjudication_mode?: Adjudication | ''
  direction?: string
  mapping?: RelationMapping
  forward_label?: string
  reverse_label?: string
  forward_api?: string
  reverse_api?: string
  relation_properties?: RelationProperty[]
  identity_props?: string[]
  timeline?: boolean
}

export interface DesignRelation extends Definition, RelationOptions {
  can_bind_source?: boolean
  evidence_policy?: {
    authority_order?: string[]
    resolution_strategy?: string
    deviation_threshold?: string
    require_five_anchors?: boolean
    max_source_age_days?: number
    adjudication_mode?: Adjudication
  }
  source_check?: { status: 'warning' | 'blocked' | 'empty' | 'checked'; detail: string }
  structure_lock?: string
  discovery?: string
  derivation?: string
  link_kind?: string
  source_types?: string[]
  target_types?: string[]
  usages?: {key: string; label: string; role: string}[]
  source: string
  target: string
  cardinality: string
  changed: boolean
  readonly: boolean
}

export interface OntologyDraft {
  graph_templates?: GraphReasoningPreset[]
  changed_templates?: string[]
  added_templates?: string[]
  can_generate_join_table?: boolean
  relation_design?: boolean
  relation_contract?: boolean
  relation_axes?: boolean
  relation_policy_enabled?: boolean
  object_wizard?: boolean
  sample_model?: boolean
  domain: string
  version: string
  base: string
  revision: number
  can_write: boolean
  can_publish?: boolean
  dirty: boolean
  entities: DesignEntity[]
  relations: DesignRelation[]
  structs: DesignStruct[]
  interfaces: DesignInterface[]
  actions: DesignAction[]
  journeys: DesignJourney[]
  removed_structs: string[]
  removed_interfaces: string[]
  removed_actions: string[]
  removed_journeys: string[]
  removed_entities: string[]
  removed_relations: string[]
}

export type Kind = 'entity' | 'property' | 'relation' | 'struct' | 'interface' | 'entity_interface' | 'action' | 'journey'
export type Edit = RelationOptions & {
  action: 'create' | 'update' | 'delete'
  kind: Kind
  key: string
  owner?: string
  label?: string
  description?: string
  primary_key?: string
  primary_type?: string
  primary_display?: string
  data_source?: string
  properties?: DesignProperty[]
  type?: string
  struct_ref?: string
  term_ref?: string
  fields?: StructField[]
  shared_properties?: SharedProperty[]
  property_bindings?: Record<string, string>
  target_entity?: string
  skill_id?: string
  requires_approval?: boolean
  allowed_actor_kinds?: string[]
  parameters?: ActionParameter[]
  preconditions?: string[]
  effects?: ActionEffect[]
  state_transitions?: ActionStateTransition[]
  tracked_object_type?: string
  subject_type?: string
  objective?: string
  reads?: string[]
  success_field?: string
  success_value?: string
  stages?: JourneyStage[]
  required?: boolean
  source?: string
  target?: string
  cardinality?: string
}
export type Command = Edit | { action: 'reset' }

const root = '/api/cognitive/ontology-design'

export class DesignError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

async function request(path = '', init?: RequestInit) {
  const reply = await cognitiveFetch(root + path, { ...init, cache: 'no-store' })
  if (!reply.ok) {
    const error = await reply.json().catch(() => null)
    throw new DesignError(reply.status, error?.message || '本体服务暂时不可用，请稍后重试。')
  }
  return reply
}

async function readDraft(path = '', init?: RequestInit): Promise<OntologyDraft> {
  const doc = await (await request(path, init)).json()
  // A running pre-Struct server can still edit objects and existing links. New servers
  // always return the built-ins, even when the model has no custom structs.
  if (doc && doc.structs === undefined && doc.removed_structs === undefined) {
    doc.structs = []
    doc.removed_structs = []
  }
  if (doc && doc.interfaces === undefined && doc.removed_interfaces === undefined) {
    doc.interfaces = []
    doc.removed_interfaces = []
  }
  if (doc && doc.actions === undefined && doc.removed_actions === undefined) {
    doc.actions = []
    doc.removed_actions = []
  }
  if (doc && doc.journeys === undefined && doc.removed_journeys === undefined) {
    doc.journeys = []
    doc.removed_journeys = []
  }
  if (!doc?.base || !Array.isArray(doc.entities) || !Array.isArray(doc.relations) || !Array.isArray(doc.structs)) {
    throw new Error('未收到本体草稿，请检查服务端版本。')
  }
  return doc
}

export function getOntologyDraft() {
  return readDraft()
}

export async function generateJoinTable({ base, revision }: OntologyDraft, source: string, target: string): Promise<RelationMapping> {
  const response = await request('/join-tables', {
    method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ base, revision, source, target })
  })
  return response.json()
}

export function bindRelationDataset({ base, revision }: OntologyDraft, key: string, mapping: RelationMapping) {
  return readDraft('/relations/' + encodeURIComponent(key) + '/source', {
    method: 'PATCH', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ base, revision, mapping })
  })
}

export function saveOntologyDraft(draft: OntologyDraft, edit: Command, scope?: GroupScope) {
  const { base, revision } = draft
  if (edit.action !== 'reset' && edit.kind === 'relation' && !(draft.relation_design && draft.relation_contract)) {
    if (edit.action === 'create') throw new Error('请升级本体服务后再新建关系。')
    // Older servers reject unknown fields, even if the direction did not change.
    edit = { ...edit, direction: undefined }
  }
  let path = '/reset'
  let method = 'POST'
  if (edit.action !== 'reset') {
    path = edit.kind === 'entity' ? '/entities'
      : edit.kind === 'relation' ? '/relations'
      : edit.kind === 'struct' ? '/structs'
      : edit.kind === 'interface' ? '/interfaces'
      : edit.kind === 'action' ? '/actions'
      : edit.kind === 'journey' ? '/journeys'
      : edit.kind === 'entity_interface' ? '/entities/' + encodeURIComponent(edit.owner!) + '/interfaces'
      : '/entities/' + encodeURIComponent(edit.owner!) + '/properties'
    if (edit.action !== 'create') {
      method = edit.action === 'update' ? 'PATCH' : 'DELETE'
      path += '/' + encodeURIComponent(edit.key)
    }
  }
  const hasExplicitScope = !!(scope && (scope.workspace_id || (scope.scope && scope.scope !== 'enterprise')))
  const query = hasExplicitScope ? '?' + groupQuery(scope!) : ''
  return readDraft(path + query, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ...edit, base, revision })
  })
}

export function saveGraphTemplate({ base, revision }: OntologyDraft, item: GraphReasoningPreset, action: 'create' | 'update' | 'delete') {
  const url = '/graph-templates' + (action === 'create' ? '' : '/' + encodeURIComponent(item.id))
  return readDraft(url, {
    method: action === 'create' ? 'POST' : action === 'delete' ? 'DELETE' : 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ base, revision, key: item.id, label: item.label, graph_template: item })
  })
}

export interface DraftDiffItem {
  kind: 'entity' | 'relation' | 'struct' | 'interface' | 'action' | 'journey' | 'graph_template'
  action: 'added' | 'modified' | 'deleted'
  key: string
  label: string
  details?: string[]
}

export interface PrecheckGate {
  id: string
  label: string
  status: 'passed' | 'warning' | 'blocked'
  detail: string
}

export interface ViewImpact {
  id: string
  name: string
  entity: string
  entity_label: string
  published: boolean
  total_fields: number
  broken_fields?: string[]
  status: 'compatible' | 'impacted'
}

export interface PrecheckReport {
  domain: string
  current_version: string
  suggested_version: string
  base: string
  revision: number
  dirty: boolean
  ready: boolean
  can_publish: boolean
  blocking_count: number
  warning_count: number
  diffs: DraftDiffItem[]
  gates: PrecheckGate[]
  view_impacts: ViewImpact[]
  issues?: Array<{ severity: string; code: string; location: string; message: string }>
  unscanned: string[]
}

export interface PublishOntologyResponse extends OntologyDraft {
  previous_base: string
  previous_version: string
  migrated_views: number
}

export async function precheckOntologyDraft({ base, revision }: OntologyDraft): Promise<PrecheckReport> {
  const reply = await request('/precheck?' + new URLSearchParams({ base, revision: String(revision) }))
  return reply.json()
}

export async function publishOntologyDraft({ base, revision }: OntologyDraft, version?: string): Promise<PublishOntologyResponse> {
  const reply = await request('/publish', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ base, revision, ...(version ? { version } : {}) }),
  })
  const doc = await reply.json()
  if (doc && doc.structs === undefined && doc.removed_structs === undefined) {
    doc.structs = []
    doc.removed_structs = []
  }
  if (doc && doc.interfaces === undefined && doc.removed_interfaces === undefined) {
    doc.interfaces = []
    doc.removed_interfaces = []
  }
  if (doc && doc.actions === undefined && doc.removed_actions === undefined) {
    doc.actions = []
    doc.removed_actions = []
  }
  if (doc && doc.journeys === undefined && doc.removed_journeys === undefined) {
    doc.journeys = []
    doc.removed_journeys = []
  }
  return doc
}

export async function downloadOntologyDraft({ base, revision }: OntologyDraft) {
  const reply = await request('/export?' + new URLSearchParams({ base, revision: String(revision) }))
  if (!reply.headers.get('Content-Type')?.includes('yaml')) throw new Error('未收到 YAML 本体文件。')
  const link = document.createElement('a')
  link.href = URL.createObjectURL(await reply.blob())
  link.download = 'ontology.yaml'
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
}
