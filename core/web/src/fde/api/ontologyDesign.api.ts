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
  enum_values?: string[]
  source_column?: string
  struct_ref?: string
  term_ref?: string
  required: boolean
}

export interface LogSource {
  namespace: string
  object_type: string
  property: string
}

export interface LogCapture {
  initial: boolean
  on_change: boolean
}

export interface LogTransition {
  from: string
  to: string
}

export interface LogSemantics {
  terminal_values?: string[]
  rework_transitions?: LogTransition[]
}

export interface LogObjectTypeDef {
  id: string
  version: string
  kind: 'state_transition' | string
  source: LogSource
  capture: LogCapture
  read_policy: string
  retention_class?: string
  semantics?: LogSemantics
}

export interface HostStateDef {
  enum: string[]
  initial: boolean
  on_change: boolean
  acceptance?: { accepted: string; superseded: string }
}

export interface HostObjectTypeDef {
  namespace: string
  object_type: string
  properties: Record<string, HostStateDef>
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

export type BlueprintLane = 'human' | 'agent' | 'system'
export type BlueprintActivityKind =
  | 'entry'
  | 'adjudicate'
  | 'gate'
  | 'extract_proposal'
  | 'assist_readonly'
  | 'sync_ledger'
  | 'guard_rule'
  | 'seal_commit'
export type BlueprintEdgeKind = 'flow' | 'proposal' | 'branch' | 'return'
export type BlueprintAnchorMode = 'matter' | 'subject'
export type BlueprintSupplySource = '' | 'unbound' | 'table' | 'doc' | 'action' | 'input'

export interface BlueprintEntitySpec {
  key: string
  label: string
  description?: string
  primary_key?: string
  primary_display?: string
  role?: 'tracked' | 'subject' | 'participant' | 'bridge' | string
}

export interface BlueprintRelationSpec {
  key: string
  label: string
  description?: string
  source_entity: string
  target_entity: string
  cardinality: string
  forward_label?: string
  reverse_label?: string
  backing_entity?: string
  backing_entity_label?: string
  stage_id?: string
}

export interface BlueprintMaterialSpec {
  code: string
  name: string
  category?: string
  target_entity?: string
  max_age_days?: number
  slot_bound?: boolean
  required?: boolean
  stage_id?: string
}

export interface BlueprintElementRef {
  kind?: 'property' | 'deliverable' | 'material' | string
  entity?: string
  entity_label?: string
  property?: string
  label: string
  property_type?: string
  material_code?: string
}

export interface BlueprintActivityDef {
  id: string
  lane: BlueprintLane
  kind: BlueprintActivityKind
  name: string
  role?: string
  description?: string
  input_materials?: string[]
  check_items?: BlueprintElementRef[]
  outputs?: BlueprintElementRef[]
  action_id?: string
  maker_activity_id?: string
  max_returns?: number
  sync_dataset?: string
  rule_id?: string
  rule_intent?: string
  rule_expr?: string
  source_excerpt?: string
}

export interface BlueprintStageDef {
  id: string
  order?: number
  name: string
  goal?: string
  activities: BlueprintActivityDef[]
}

export interface BlueprintEdgeDef {
  id: string
  kind: BlueprintEdgeKind
  from_activity_id: string
  to_activity_id: string
  label?: string
  condition?: string
  max_returns?: number
}

export interface BlueprintSupplyBinding {
  id: string
  target_kind: 'property' | 'material' | string
  entity?: string
  entity_label?: string
  property?: string
  label: string
  property_type?: string
  required?: boolean
  material_code?: string
  stage_id?: string
  activity_id?: string
  supply_source?: BlueprintSupplySource
  dataset?: string
  column?: string
  unit_transform?: string
  doc_material_code?: string
  slot_bound?: boolean
  adjudicator_role?: string
  action_ref?: string
}

export type SolutionNodeTier = 'concept' | 'component' | 'resource'
export type SolutionNodeCategory =
  | 'dataset'
  | 'material'
  | 'object'
  | 'link'
  | 'function_rule'
  | 'agent'
  | 'scene_view'
  | 'action'
  | 'user_group'
  | 'external_system'

export interface SolutionArchGroupDef {
  id: string
  name: string
  layer?: string
  description?: string
}

export interface SolutionArchNodeDef {
  id: string
  tier: SolutionNodeTier
  category: SolutionNodeCategory
  group_id?: string
  label: string
  description?: string
  resource_ref?: string
  stage_id?: string
  ai_draft?: boolean
  verified?: boolean
}

export interface SolutionArchEdgeDef {
  id: string
  from_node_id: string
  to_node_id: string
  label?: string
  conceptual?: boolean
}

export interface SolutionResourceNavTarget {
  route: string
  query?: Record<string, string>
  label: string
}

export interface BlueprintCompiledSceneView {
  id: string
  name: string
  entity: string
  entity_label: string
  perspective_count: number
  stage_names: string[]
  action_ids: string[]
  status: 'planned' | 'live' | 'drift' | string
  broken_fields?: string[]
  nav_target: SolutionResourceNavTarget
}

export interface SolutionArchGroupView {
  id: string
  name: string
  layer: string
  description: string
  node_count: number
}

export interface SolutionArchNodeView {
  id: string
  tier: SolutionNodeTier
  category: SolutionNodeCategory
  group_id: string
  column: number
  label: string
  subtitle: string
  description?: string
  resource_ref?: string
  health: 'live' | 'planned' | 'gap' | 'drift' | 'ai_unverified' | string
  ai_draft?: boolean
  verified?: boolean
  custom?: boolean
  stage_id?: string
  metrics?: string[]
  nav_target?: SolutionResourceNavTarget
}

export interface SolutionArchEdgeView {
  id: string
  from_node_id: string
  to_node_id: string
  label?: string
  kind: string
  conceptual?: boolean
  valid: boolean
  invalid_reason?: string
  custom?: boolean
}

export interface SolutionArchGraphView {
  groups: SolutionArchGroupView[]
  nodes: SolutionArchNodeView[]
  edges: SolutionArchEdgeView[]
  concept_count: number
  component_count: number
  live_resource_count: number
  drift_node_count: number
  invalid_edge_count: number
  unverified_ai_count: number
}

export interface SolutionCritiqueItem {
  id: string
  dimension: 'edge_validity' | 'data_supply' | 'governance_sod' | 'ontology_modeling' | 'executable_sceneview' | 'runtime_drift' | string
  severity: 'blocking' | 'warning' | 'pass' | string
  title: string
  detail: string
  recommendation?: string
  target_tab?: 'arch' | 'swimlane' | 'projection' | string
  node_id?: string
  edge_id?: string
  stage_id?: string
  binding_id?: string
}

export interface SolutionCritiqueReport {
  blueprint_id: string
  blueprint_name: string
  revision: number
  readiness_score: number
  ready_to_publish: boolean
  blocking_count: number
  warning_count: number
  passed_count: number
  data_gap_count: number
  invalid_edge_count: number
  drift_node_count: number
  unverified_ai_count: number
  live_resource_count: number
  scene_view_status: string
  items: SolutionCritiqueItem[]
}

export interface ReferenceSolutionTemplate {
  id: string
  name: string
  version: string
  source_kind: 'repo_solution_pack' | 'builtin_pattern' | string
  manifest_path?: string
  industry: string
  summary: string
  scenarios: string[]
  tags: string[]
  domain: string
  blueprint: BlueprintDef
}

export interface BlueprintDef {
  id: string
  name: string
  description?: string
  solution_ref?: string
  solution_version?: string
  source_doc_name?: string
  source_prose?: string
  concurrency_question?: string
  anchor_mode?: BlueprintAnchorMode
  tracked_entity?: string
  tracked_entity_label?: string
  subject_entity?: string
  subject_entity_label?: string
  check_catalog?: boolean
  entities?: BlueprintEntitySpec[]
  relations?: BlueprintRelationSpec[]
  materials?: BlueprintMaterialSpec[]
  stages: BlueprintStageDef[]
  edges: BlueprintEdgeDef[]
  supply_bindings: BlueprintSupplyBinding[]
  arch_groups?: SolutionArchGroupDef[]
  arch_nodes?: SolutionArchNodeDef[]
  arch_edges?: SolutionArchEdgeDef[]
}

export interface CatalogColumnView {
  name: string
  type: string
  sample?: string
}

export interface CatalogDatasetView {
  id: string
  name: string
  kind: string
  row_count: number
  columns: CatalogColumnView[]
}

export interface BlueprintCompiledEntityView {
  key: string
  label: string
  role: string
  primary_key: string
  scoped_property_count?: number
  scoped_properties?: string[]
  property_count: number
  properties: string[]
  shared_with_base?: boolean
  trace_stages: string[]
}

export interface BlueprintCompiledRelationView {
  key: string
  label: string
  source_entity: string
  target_entity: string
  cardinality: string
  backing_entity?: string
  backing_entity_label?: string
  stage_id?: string
}

export interface BlueprintCompiledMaterialView {
  code: string
  name: string
  target_entity?: string
  max_age_days?: number
  slot_bound: boolean
  slot_id?: string
  stage_id?: string
}

export interface BlueprintCompiledActionView {
  key: string
  label: string
  target_entity: string
  maker_role?: string
  checker_role?: string
  requires_approval: boolean
  allowed_actors: string[]
  stage_id?: string
}

export interface BlueprintCompiledRuleView {
  id: string
  name: string
  intent: string
  expression: string
  applies_to: string
  governs?: string[]
  stage_id?: string
}

export interface BlueprintSupplyItemView extends BlueprintSupplyBinding {
  stage_name?: string
  is_gap: boolean
  gap_reason?: string
}

export interface BlueprintView extends BlueprintDef {
  status?: 'added' | 'modified' | 'published' | string
  changed: boolean
  data_gap_count: number
  stage_gap_counts: Record<string, number>
  catalog_tables_total: number
  claimed_tables_count: number
  filtered_tables_count: number
  claimed_tables?: string[]
  compiled_entities: BlueprintCompiledEntityView[]
  compiled_relations: BlueprintCompiledRelationView[]
  compiled_materials: BlueprintCompiledMaterialView[]
  compiled_actions: BlueprintCompiledActionView[]
  compiled_rules: BlueprintCompiledRuleView[]
  compiled_scene_views?: BlueprintCompiledSceneView[]
  arch_graph?: SolutionArchGraphView
  supply_items: BlueprintSupplyItemView[]
}

export interface BlueprintExtractRequest {
  id?: string
  name?: string
  source_doc_name?: string
  prose: string
  anchor_mode?: BlueprintAnchorMode
  check_catalog: boolean
}

export interface BlueprintAnchorOption {
  mode: BlueprintAnchorMode
  label: string
  explanation: string
}

export interface BlueprintCitation {
  stage_id: string
  stage_name: string
  activity_id: string
  excerpt: string
}

export interface BlueprintExtractResponse {
  blueprint: BlueprintDef
  disambiguation_question: string
  anchor_options: BlueprintAnchorOption[]
  catalog_tables_total: number
  matched_tables_count: number
  data_gap_count: number
  citations: BlueprintCitation[]
}

export interface BlueprintDiagnosticItem {
  kind: 'data_gap' | 'governance_warning' | string
  severity: 'blocking' | 'warning' | string
  stage_id?: string
  stage_name?: string
  activity_id?: string
  binding_id?: string
  title: string
  detail: string
}

export interface BlueprintDiagnosticReport {
  blueprint_id: string
  blueprint_name: string
  revision: number
  ready_to_publish: boolean
  data_gap_count: number
  governance_warnings: number
  catalog_tables_total: number
  claimed_tables_count: number
  filtered_tables_count: number
  items: BlueprintDiagnosticItem[]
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

export interface ReleaseSummary {
  seq: number
  snapshot_digest: string
  domain: string
  semver: string
  parent_digest?: string
  release_kind: 'bootstrap' | 'publish' | 'rollback' | string
  rollback_target?: string
  summary?: string
  entity_count: number
  relation_count: number
  action_count: number
  log_count: number
  published_by: string
  published_at: string
  active: boolean
}

export interface ReleaseListResponse {
  domain: string
  current_base: string
  current_version: string
  draft_dirty: boolean
  draft_revision: number
  can_write: boolean
  can_publish: boolean
  items: ReleaseSummary[]
}

export interface ReleaseDiffReport {
  domain: string
  from_ref: string
  from_label: string
  to_ref: string
  to_label: string
  added_count: number
  modified_count: number
  deleted_count: number
  diffs: DraftDiffItem[]
}

export interface RollbackPreview {
  target_release: ReleaseSummary
  preserved_log_types?: string[]
  precheck: PrecheckReport
  can_publish: boolean
}

export interface OntologyDraft {
  viewing_release?: ReleaseSummary
  active_base?: string
  active_version?: string
  log_object_types?: LogObjectTypeDef[]
  published_log_ids?: string[]
  host_object_types?: HostObjectTypeDef[]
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
  blueprints: BlueprintView[]
  available_datasets?: CatalogDatasetView[]
  catalog_tables_total?: number
  removed_structs: string[]
  removed_interfaces: string[]
  removed_actions: string[]
  removed_journeys: string[]
  removed_blueprints: string[]
  removed_entities: string[]
  removed_relations: string[]
}

export type Kind = 'entity' | 'property' | 'relation' | 'struct' | 'interface' | 'entity_interface' | 'action' | 'journey' | 'blueprint'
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
  blueprint?: BlueprintDef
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
  if (doc && doc.blueprints === undefined && doc.removed_blueprints === undefined) {
    doc.blueprints = []
    doc.removed_blueprints = []
  }
  if (!doc?.base || !Array.isArray(doc.entities) || !Array.isArray(doc.relations) || !Array.isArray(doc.structs)) {
    throw new Error('未收到本体草稿，请检查服务端版本。')
  }
  return doc
}

export function getOntologyDraft(releaseDigest?: string) {
  const qs = releaseDigest ? '?' + new URLSearchParams({ release: releaseDigest }) : ''
  return readDraft(qs)
}

export async function listOntologyReleases(): Promise<ReleaseListResponse> {
  const reply = await request('/releases')
  return reply.json()
}

export async function diffOntologyReleases(fromRef: string, toRef: string): Promise<ReleaseDiffReport> {
  const reply = await request('/releases/diff?' + new URLSearchParams({ from: fromRef, to: toRef }))
  return reply.json()
}

export async function previewOntologyRollback(currentBase: string, targetDigest: string): Promise<RollbackPreview> {
  const reply = await request('/releases/rollback', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ current_base: currentBase, target_digest: targetDigest, dry_run: true }),
  })
  return reply.json()
}

export interface RollbackOntologyResponse extends PublishOntologyResponse {
  release: ReleaseSummary
  preserved_log_types?: string[]
}

export async function executeOntologyRollback(
  currentBase: string,
  targetDigest: string,
  newVersion?: string,
  summary?: string,
): Promise<RollbackOntologyResponse> {
  const reply = await request('/releases/rollback', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      current_base: currentBase,
      target_digest: targetDigest,
      dry_run: false,
      ...(newVersion ? { new_version: newVersion } : {}),
      ...(summary ? { summary } : {}),
    }),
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
  if (doc && doc.blueprints === undefined && doc.removed_blueprints === undefined) {
    doc.blueprints = []
    doc.removed_blueprints = []
  }
  return doc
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
      : edit.kind === 'blueprint' ? '/blueprints'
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

export function saveLogObjectType(
  { base, revision }: OntologyDraft,
  action: 'create' | 'update' | 'delete',
  key: string,
  log_object_type?: LogObjectTypeDef,
) {
  const url = '/log-object-types' + (action === 'create' ? '' : '/' + encodeURIComponent(key))
  return readDraft(url, {
    method: action === 'create' ? 'POST' : action === 'delete' ? 'DELETE' : 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ base, revision, action, kind: 'log_object_type', key, ...(log_object_type ? { log_object_type } : {}) }),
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
  kind: 'entity' | 'relation' | 'struct' | 'interface' | 'action' | 'journey' | 'blueprint' | 'log_object_type' | 'graph_template'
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
  provisioned_views?: string[]
}

export async function precheckOntologyDraft({ base, revision }: OntologyDraft): Promise<PrecheckReport> {
  const reply = await request('/precheck?' + new URLSearchParams({ base, revision: String(revision) }))
  return reply.json()
}

export async function publishOntologyDraft(
  { base, revision }: OntologyDraft,
  version?: string,
  summary?: string,
): Promise<PublishOntologyResponse> {
  const reply = await request('/publish', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      base,
      revision,
      ...(version ? { version } : {}),
      ...(summary ? { summary } : {}),
    }),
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
  if (doc && doc.blueprints === undefined && doc.removed_blueprints === undefined) {
    doc.blueprints = []
    doc.removed_blueprints = []
  }
  return doc
}

export async function extractBlueprintFromProse(req: BlueprintExtractRequest): Promise<BlueprintExtractResponse> {
  const reply = await request('/blueprints/extract', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  })
  return reply.json()
}

export async function diagnoseBlueprint(key: string, revision?: number): Promise<BlueprintDiagnosticReport> {
  const qs = revision !== undefined && revision >= 0 ? '?' + new URLSearchParams({ revision: String(revision) }) : ''
  const reply = await request('/blueprints/' + encodeURIComponent(key) + '/diagnose' + qs)
  return reply.json()
}

export async function critiqueSolution(key: string, revision?: number): Promise<SolutionCritiqueReport> {
  const qs = revision !== undefined && revision >= 0 ? '?' + new URLSearchParams({ revision: String(revision) }) : ''
  const reply = await request('/blueprints/' + encodeURIComponent(key) + '/critique' + qs)
  return reply.json()
}

export async function listSolutionReferences(): Promise<ReferenceSolutionTemplate[]> {
  const reply = await request('/solution-designer/references')
  const payload = await reply.json()
  return Array.isArray(payload?.references) ? payload.references : []
}

export async function downloadSolutionPack(key: string, { base, revision }: OntologyDraft) {
  const qs = '?' + new URLSearchParams({ base, revision: String(revision) })
  const reply = await request('/blueprints/' + encodeURIComponent(key) + '/pack' + qs)
  if (!reply.headers.get('Content-Type')?.includes('yaml')) throw new Error('未收到方案包 YAML 文件。')
  const link = document.createElement('a')
  link.href = URL.createObjectURL(await reply.blob())
  link.download = `solution-pack-${key}.yaml`
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 1000)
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
