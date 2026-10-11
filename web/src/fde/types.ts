export const BusinessTwinHealthEnum = {
  Healthy: 'healthy',
  Degraded: 'degraded',
  Missing: 'missing',
  StructureDefined: 'structure_defined'
} as const

export type BusinessTwinHealth = (typeof BusinessTwinHealthEnum)[keyof typeof BusinessTwinHealthEnum]

export const BusinessTwinLayerEnum = {
  Agent: 'agent',
  Ontology: 'ontology',
  Source: 'source'
} as const

export type BusinessTwinLayer = (typeof BusinessTwinLayerEnum)[keyof typeof BusinessTwinLayerEnum]

export const SourceKindEnum = {
  Api: 'api',
  Table: 'table',
  File: 'file',
  Gap: 'gap',
  Cluster: 'cluster'
} as const

export type SourceKind = (typeof SourceKindEnum)[keyof typeof SourceKindEnum]

export const CoverageStatusEnum = {
  Covered: 'covered',
  Partial: 'partial',
  Missing: 'missing',
  NotRequired: 'not_required'
} as const

export type CoverageStatus = (typeof CoverageStatusEnum)[keyof typeof CoverageStatusEnum]

export const SupplyKindEnum = {
  Sourced: 'sourced',
  Derived: 'derived'
} as const

export type SupplyKind = (typeof SupplyKindEnum)[keyof typeof SupplyKindEnum]

export interface HomeTwinNodeContract {
  id: string
  label: string
  domain: string
  semantic_role?: string
  instance_count: number
  source_count?: number
  property_count: number
  relation_count: number
  quality?: string
}

export interface HomeTwinEdgeContract {
  id?: string
  source: string
  target: string
  relation_type?: string
  label: string
  relation_count?: number
  quality?: string
}

export interface HomeTwinSourceContract {
  id: string
  name: string
  health?: string
  covered_entity_types?: string[]
  primary_feed?: string | null
}

export interface HomeTwinScenarioContract {
  id: string
  name: string
  entity_types: string[]
  status?: string
}

export interface HomeTwinContract {
  nodes: HomeTwinNodeContract[]
  edges?: HomeTwinEdgeContract[]
  sources?: HomeTwinSourceContract[]
  scenarios?: HomeTwinScenarioContract[]
}

/** C-02: Entity summary for node card */
export interface EntitySummaryContract {
  entity_type: string
  display_name: string
  domain: string
  health: string
  counts: {
    cognitions: number
    logics: number
    actions: number
    relations: number
    instances: number
  }
  top_relations: Array<{
    direction: 'incoming' | 'outgoing'
    target_entity: string
    name: string
  }>
  gaps: Array<{
    type: string
    message: string
  }>
}

export interface SourceBindingContract {
  key: string
  entity_type?: string
  binds_entity?: string
  descriptor: {
    connector_ref: string
    source_type?: SourceKind
    file_asset_id?: string | null
  }
  field_map?: Record<string, string>
  identity_map?: Record<string, string>
}

export interface SourceCoveragePropertyContract {
  key: string
  label: string
  supply_kind: SupplyKind
  coverage_status: CoverageStatus
  source_binding_keys: string[]
}

export interface SourceCoverageContract {
  entity_type: string
  entity_label?: string
  health: {
    status: Extract<BusinessTwinHealth, 'healthy' | 'degraded'>
    summary?: string
    affected_scenarios?: string[]
  }
  properties: SourceCoveragePropertyContract[]
  relations?: Array<{
    type: string
    target_entity: string
    coverage_status: CoverageStatus
    source_binding_keys: string[]
  }>
  sources?: Array<{
    key: string
    name: string
    health_status: string
    last_success_at: string | null
  }>
  gaps?: Array<{
    id: string
    type: string
    severity: string
    title: string
    description: string
    affected_property?: string
  }>
}

export interface BusinessTwinNode {
  id: string
  label: string
  domain: string
  instanceCount: number
  propertyCount: number
  relationCount: number
  health: BusinessTwinHealth
  x: number
  y: number
  size: 'small' | 'medium' | 'large'
}

export interface BusinessTwinEdge {
  source: string
  target: string
  label: string
  health: BusinessTwinHealth
  path: string
  labelX: number
  labelY: number
}

export interface SourceNode {
  id: string
  label: string
  meta: string
  kind: SourceKind
  health: BusinessTwinHealth
  x: number
  y: number
  targetEntityId?: string
  coveredEntityIds?: string[]
  fileAssetId?: string
}

export interface GhostAgentNode {
  id: string
  label: string
  meta: string
  x: number
  y: number
}

export interface CoverageDrawerProperty {
  key: string
  label: string
  status: CoverageStatus
  supplyKind: SupplyKind
  sourceSummary: string
}

export interface CoverageDrawerRelation {
  id: string
  label: string
  status: CoverageStatus | 'phase_2'
  meta: string
}

export interface CoverageDrawerSummary {
  entityType: string
  label: string
  health: BusinessTwinHealth
  relations: CoverageDrawerRelation[]
  properties: CoverageDrawerProperty[]
}

export interface BusinessTwinScenarioOption {
  id: string
  label: string
  entityTypes: string[]
}

export interface BusinessTwinHomeViewModel {
  nodes: BusinessTwinNode[]
  edges: BusinessTwinEdge[]
  hasRelationContract: boolean
  sourceNodes: SourceNode[]
  agentGhostNodes: GhostAgentNode[]
  scenarios: BusinessTwinScenarioOption[]
  domains: string[]
  metrics: {
    healthy: number
    gap: number
    missing: number
    structureDefined: number
  }
}

export const ServiceStateEnum = {
  Loading: 'loading',
  Ready: 'ready',
  Empty: 'empty',
  Gap: 'gap',
  Forbidden: 'forbidden',
  Error: 'error'
} as const

export type ServiceState = (typeof ServiceStateEnum)[keyof typeof ServiceStateEnum]

export interface ServiceResult<T> {
  state: ServiceState
  data: T | null
  message: string
  status?: number
}

// --- T-029: Source Glossary (源域术语库) ---

export const GlossaryTabEnum = {
  Overview: 'overview',
  Term: 'term',
  Synonym: 'synonym',
  Dictionary: 'dictionary',
  Domain: 'domain',
  Category: 'category'
} as const

export type GlossaryTab = (typeof GlossaryTabEnum)[keyof typeof GlossaryTabEnum]

export interface BusinessMapSummaryCardContract {
  key: string
  label: string
  value: number
  coverage?: string
  gap_label?: string
  severity?: 'normal' | 'warning' | 'danger'
}

export interface BusinessMapDomainContract {
  name: string
  entity_count: number
  coverage?: string
}

export interface BusinessMapAttentionContract {
  severity: 'warning' | 'danger'
  label: string
}

export interface BusinessMapSummaryContract {
  cards: BusinessMapSummaryCardContract[]
  domains: BusinessMapDomainContract[]
  attention: BusinessMapAttentionContract[]
}

export type BusinessMapLifecycleState = 'Experimental' | 'Active' | 'Deprecated'

export interface BusinessMapCapabilityRefContract {
  id: string
  label: string
  status?: string
}

export interface PlatformCapabilityContract {
  id: string
  name: string
  category: string
  question: string
  status: string
  status_reason?: string
  probe_measured?: boolean
  probe_sample_count?: number
  serves_entity_types?: string[]
  serves_relation_types?: string[]
}

export interface PlatformCapabilitiesContract {
  domain: string
  version: string
  source: string
  probed: boolean
  total_declared: number
  total_available: number
  capabilities: PlatformCapabilityContract[]
}

export interface BusinessMapEntityContract {
  name: string
  alias: string
  domain: string
  domain_label?: string
  description?: string
  lifecycle_state?: string
  lifecycle_label?: string
  property_count: number
  relation_count: number
  capability_refs?: BusinessMapCapabilityRefContract[]
  source_summary: string
  source_summaries?: string[]
  source_labels?: string[]
  display_config?: {
    title_field?: string
    summary_fields?: string[]
    primary_facts?: string[]
    display_columns?: string[]
  }
}

export interface BusinessMapEntityListContract {
  items: BusinessMapEntityContract[]
  total: number
}

export interface ObjectDetailPropertyContract {
  key: string
  label: string
  alias?: string
  synonyms?: string[]
  type: string
  required: boolean
  supply_kind: SupplyKind
  source_binding_key?: string | null
  description?: string
}

export interface SemanticUpdateResponse {
  updated?: boolean
  index_job_id?: string
  index_status?: 'queued' | 'running' | 'succeeded' | 'failed' | string
  message?: string
}

export interface EntityTypeSemanticUpdateRequest {
  alias?: string
  synonyms?: string[]
}

export interface PropertySemanticUpdateRequest {
  alias?: string
  synonyms?: string[]
}

export interface RelationSemanticUpdateRequest {
  alias?: string
  synonyms?: string[]
}

export interface ObjectDetailContract {
  entity_type: string
  display_name: string
  alias?: string
  synonyms?: string[]
  domain: string
  cognitive_domain?: string
  description?: string
  properties: ObjectDetailPropertyContract[]
  relations: Array<{
    id: string
    source_entity: string
    target_entity: string
    cardinality: string
  }>
  logic: Array<{
    id: string
    name: string
    intent: string
    logic_type: string
    resolution: string
  }>
  instance_preview: Array<{
    object_id: string
    identity_fields: Record<string, string>
    quality_state: string
  }>
}

export interface BusinessMapRelationContract {
  name: string
  source: string
  target: string
  cardinality: string
  discovery_mode: 'declared' | 'learned'
  discovery_mode_label: string
}

export interface BusinessMapRelationListContract {
  items: BusinessMapRelationContract[]
  total: number
}

export const RelationCardinalityEnum = {
  OneToOne: 'one_to_one',
  OneToMany: 'one_to_many',
  ManyToOne: 'many_to_one',
  ManyToMany: 'many_to_many'
} as const

export type RelationCardinality = (typeof RelationCardinalityEnum)[keyof typeof RelationCardinalityEnum]

export const RelationTimelineEnum = {
  Disabled: 'false',
  Enabled: 'true'
} as const

export type RelationTimeline = (typeof RelationTimelineEnum)[keyof typeof RelationTimelineEnum]

export const RelationStructuralModeEnum = {
  Fk: 'fk',
  ManyToMany: 'many_to_many'
} as const

export type RelationStructuralMode = (typeof RelationStructuralModeEnum)[keyof typeof RelationStructuralModeEnum]

export const RelationManyToManySourceEnum = {
  BridgeEntity: 'bridge_entity',
  Dataset: 'dataset'
} as const

export type RelationManyToManySource = (typeof RelationManyToManySourceEnum)[keyof typeof RelationManyToManySourceEnum]

export interface RelationPropertySchemaRequest {
  key: string
  label: string
  type: 'string' | 'number' | 'boolean'
  enum_values?: string[]
}

export interface RelationFkSourceRequest {
  mode: typeof RelationStructuralModeEnum.Fk
  fk_location: 'left' | 'right'
  source_field: string
  target_field: string
}

export interface RelationManyToManySourceRequest {
  mode: typeof RelationStructuralModeEnum.ManyToMany
  source: RelationManyToManySource
  bridge_entity?: string
  bridge_primary_field?: string
  dataset_name?: string
  source_field: string
  target_field: string
}

export type RelationStructuralSourceRequest = RelationFkSourceRequest | RelationManyToManySourceRequest

export interface RelationCreateRequest {
  relation_type: string
  label: string
  source_entity: string
  target_entity: string
  cardinality: RelationCardinality
  timeline: boolean
  connection_key: string
  description: string
  ai_usage: string
  properties_schema?: RelationPropertySchemaRequest[]
  structural_source: RelationStructuralSourceRequest
}

export interface RelationCreateResponse {
  id?: string
  relation_type?: string
  status: string
}

export const BusinessMapLogicGroupEnum = {
  Ability: 'ability',
  Scenario: 'scenario',
  Status: 'status',
  Type: 'type',
  None: 'none'
} as const

export type BusinessMapLogicGroup = (typeof BusinessMapLogicGroupEnum)[keyof typeof BusinessMapLogicGroupEnum]

export interface BusinessMapLogicAbilityRefContract {
  id: string
  label: string
}

export interface BusinessMapLogicAppliesToContract {
  id: string
  label: string
  kind: string
}

export interface BusinessMapLogicSupplyContract {
  kind: string
  label?: string
}

export interface BusinessMapLogicRetrievalContract {
  always_recall: boolean
  surface_cues: string[]
  semantic_queries: string[]
}

export interface BusinessMapLogicContract {
  id: string
  name: string
  intent: string
  logic_type: string
  logic_type_label?: string
  deprecated?: boolean
  ability_ref: BusinessMapLogicAbilityRefContract | null
  scenario: string
  applies_to: BusinessMapLogicAppliesToContract[]
  status: string
  status_label?: string
  strength: string
  strength_label?: string
  supply: BusinessMapLogicSupplyContract
  scope: string
  reads: string[]
  writes: string[]
  evidence_requirements: string[]
  priority: number
  on_conflict: string
  sample_input?: string
  hint?: string
  // 负向下界与召回态 —— 与元模型 LogicDef 同名字段对位。
  // prohibitions 是判定的下界：Intent 说该判什么，它说不许怎么判。
  prohibitions: string[]
  boundaries: string[]
  review_when: string[]
  exclusive_with: string[]
  retrieval: BusinessMapLogicRetrievalContract | null
  resolution: string
  resolution_label?: string
  governance_gap: string[]
}

export interface BusinessMapLogicSummaryContract {
  total: number
  runnable_count: number
  review_count: number
  unassigned_count: number
  gap_count: number
}

export interface BusinessMapLogicListContract {
  summary: BusinessMapLogicSummaryContract
  items: BusinessMapLogicContract[]
}

export type RuleAssetType = 'logic' | 'policy' | 'action'

export interface RuleShelfSolutionSourceContract {
  id: string
  name: string
  version: string
  status: string
  content_hash: string
}

export interface RuleShelfDomainSourceContract {
  ref: string
  domain: string
  version: string
  status: string
  contract: string
  digest: string
}

export interface RuleShelfPortContract {
  name: string
  type?: string
  unit?: string
  required: boolean
  description?: string
}

export interface RuleShelfItemContract {
  asset_type: RuleAssetType
  asset_ref: string
  id: string
  name: string
  version: string
  status: string
  domain: string
  domain_ref: string
  domain_version: string
  release_status: string
  contract: string
  intent?: string
  intent_revision?: string
  implementation?: string
  resolution?: string
  expression?: string
  inputs?: RuleShelfPortContract[]
  output?: RuleShelfPortContract
  applies_to?: string
  runnable: boolean
  runnable_reason?: string
  rules?: string[]
  target_entity?: string
  preconditions?: string[]
  effects?: string[]
  requires_approval?: boolean
}

export interface RuleShelfResponseContract {
  source: {
    solution: RuleShelfSolutionSourceContract
    domains: RuleShelfDomainSourceContract[]
  }
  summary: {
    logic: number
    policies: number
    actions: number
    total: number
  }
  items: RuleShelfItemContract[]
  total: number
  page: number
  page_size: number
}

export interface LogicDryRunRequestContract {
  input: string
  context: Record<string, string>
}

export interface LogicDryRunResponseContract {
  logic_id: string
  logic_name: string
  logic_version: string
  intent_revision: string
  source?: {
    solution_id: string
    solution_version: string
    domain_ref: string
    domain_version: string
    release_status: string
    contract: string
  }
  matched: boolean
  // 三态判定：证据不足或触及 review_when 时为 review，不得渲染成"未命中"。
  status: 'matched' | 'unmatched' | 'review'
  review_reason?: string
  resolution: string
  result: Record<string, string>
  evidence_refs: string[]
  review_flags: string[]
  confidence: number
  explanation: string
}

export interface BusinessMapActionContract {
  name: string
  target_entity: string
  skill: string
  status: 'bound' | 'missing'
}

export interface BusinessMapActionListContract {
  items: BusinessMapActionContract[]
  total: number
}

// --- T-014: AI Workbench Contracts ---

export const AiWorkbenchCardTypeEnum = {
  DataAccess: 'data_access',
  ScanResult: 'scan_result',
  ChangeProposal: 'change_proposal',
  DryRun: 'dry_run',
  PublishCheck: 'publish_check'
} as const

export type AiWorkbenchCardType = (typeof AiWorkbenchCardTypeEnum)[keyof typeof AiWorkbenchCardTypeEnum]

export interface AiWorkbenchModelPackContract {
  id: string
  version?: string
  status?: string
}

export interface AiWorkbenchTaskContract {
  id: string
  name: string
  description?: string
  status?: string
  tags?: string[]
}

export interface AiWorkbenchContextContract {
  loaded?: string[]
  evidence?: string
  summary?: string
}

export interface AiWorkbenchToolScopeContract {
  id: string
  label: string
  status?: string
}

export interface AiWorkbenchProposalContract {
  id: string
  title: string
  status?: string
  validation_result?: string
}

export interface AiWorkbenchCardActionContract {
  id: string
  label: string
  kind?: string
  target_route?: string
  disabled?: boolean
  phase?: 1 | 2
}

export interface AiWorkbenchCardContract {
  id: string
  type: AiWorkbenchCardType | string
  title: string
  status?: string
  source_module?: string
  summary?: string
  payload?: Record<string, unknown>
  actions?: AiWorkbenchCardActionContract[]
  phase?: 1 | 2
}

export interface AiWorkbenchSessionContract {
  session_id: string
  model_pack: AiWorkbenchModelPackContract
  tasks: AiWorkbenchTaskContract[]
  context: AiWorkbenchContextContract
  tool_scope: AiWorkbenchToolScopeContract[]
  pending_proposals: AiWorkbenchProposalContract[]
}

export interface AiWorkbenchCardsContract {
  cards: AiWorkbenchCardContract[]
}

export interface AiWorkbenchProposalConfirmResponse {
  status: string
  change_record?: string
  validation_result?: string
}

// --- T-014 / T-016: Capability-driven Forge (实测后端响应) ---

/** POST /api/ai-workbench/sessions */
export interface AiForgeSessionResponse {
  session_id: string
  scenario?: string
  title?: string
  model_pack?: { id?: string; name?: string; version?: string }
  status?: string
  opening_message?: string
  tool_scope?: string[]
}

/** POST /api/ai-workbench/sessions/{id}/messages 响应 */
export interface AiForgeMessage {
  id: string
  role: string
  content: string
}
export interface AiForgeIntent {
  type: string
  confidence: number
}
export interface AiForgeCardAction {
  id: string
  label: string
  kind?: string
  phase?: number
  target?: { route?: string; method?: string; api?: string }
}
export interface AiForgeCard {
  id: string
  type: string
  title: string
  status?: string
  summary?: string
  payload?: Record<string, unknown>
  actions?: AiForgeCardAction[]
  source_module?: string
  created_at?: string
}
export interface AiForgePostMessageResponse {
  message: AiForgeMessage
  intent: AiForgeIntent
  cards: AiForgeCard[]
}
export interface AiForgeGenerateCardsResponse {
  cards: AiForgeCard[]
  matched_capability?: string
  match_reason?: string
  confidence?: number
  resolved_by?: string
}

export interface AiForgeContextItem {
  id: string
  label: string
}

export interface AiForgeContextCategory {
  key: string
  label: string
  loaded: AiForgeContextItem[]
}

export interface AiForgeContextResponse {
  categories: AiForgeContextCategory[]
  tool_scope: string[]
}

/** GET /api/ai-workbench/sessions/{id}/entities */
export interface AiForgeEntity {
  id?: string
  name?: string
  label?: string
  domain?: string
  property_count?: number
  relation_count?: number
}
export interface AiForgeEntityList {
  data: AiForgeEntity[]
  pagination?: { page?: number; page_size?: number; total?: number; total_pages?: number; has_next?: boolean; has_prev?: boolean }
}

/** POST /api/ai-workbench/sessions/{id}/documents */
export interface AiForgeDocColumn {
  name: string
  sample?: string
  suggested_role?: string
}
export interface AiForgeDocument {
  document_id: string
  filename: string
  kind?: string
  status?: string
  extracted_summary?: string
  row_count?: number
  columns?: AiForgeDocColumn[]
  error_reason?: string
}

/** POST /api/ai-workbench/sessions/{id}/discover-metrics */
export interface AiForgeMetricCandidate {
  name: string
  term_type: string
  layer: string
  confidence: number
  aggregation?: string
  calc?: string
  bound_entity?: string
  source_doc?: string
  dimensions?: string[]
  match?: string
  group_field?: string
  display_field?: string
  levels?: string[]
}
export interface AiForgeDiscoverMetricsResponse {
  candidates: AiForgeMetricCandidate[]
  proposal_id: string
}

/** POST /api/ai-workbench/proposals/{id}/confirm 响应（批量提案） */
export interface AiForgeConfirmWritten {
  term: string
  term_type: string
  target: string
}
export interface AiForgeConfirmResponse {
  status: string
  change_record?: { proposal_id: string; written: AiForgeConfirmWritten[] }
  validation_result?: { passed: boolean; warnings: string[] }
}

// --- T-005E: Vocabulary / Term Contracts ---

export const VocabularyKindEnum = {
  BusinessGlossary: 'glossary',
  BusinessDomain: 'domain',
  DomainModel: 'alias',
  SysMetaGlossary: 'sys_meta',
  OperationKeys: 'operation'
} as const

export type VocabularyKind = (typeof VocabularyKindEnum)[keyof typeof VocabularyKindEnum]

export const GlossaryStatusEnum = {
  Draft: 'draft',
  Active: 'active',
  Disabled: 'disabled'
} as const

export type GlossaryStatus = (typeof GlossaryStatusEnum)[keyof typeof GlossaryStatusEnum]

export interface VocabularySummaryItem {
  kind: VocabularyKind
  count: number
}

export interface GlossaryTermContract {
  id: string
  term: string
  definition: string
  tags: string[]
  status: GlossaryStatus
  updated_at?: string
}

export interface BusinessDomainContract {
  id: string
  name: string
  description: string
  entity_type_ids: string[]
  entity_type_labels?: string[]
  updated_at?: string
}

export interface DomainModelAliasProperty {
  property_id: string
  property_label: string
  aliases: string[]
}

export interface DomainModelAliasEntity {
  entity_type_id: string
  entity_label: string
  entity_aliases: string[]
  properties: DomainModelAliasProperty[]
}

export interface SysMetaGlossaryContract {
  key: string
  label: string
  aliases: string[]
}

export interface OperationKeyContract {
  key: string
  label: string
  meaning: string
}

export interface GlossaryTermCreateRequest {
  term: string
  definition: string
  tags: string[]
  status?: GlossaryStatus
}

export interface GlossaryTermPolishRequest {
  term: string
  definition: string
}

export interface GlossaryTermPolishResponse {
  suggested_definition: string
}

export interface BusinessDomainCreateRequest {
  name: string
  description: string
  entity_type_ids: string[]
}

// --- T-001-B Contracts ---

/** B-01: Data Source list item */
export interface DataSourceItemContract {
  key: string
  name: string
  field_count: number
  status: 'active' | 'inactive'
}

/** B-01: GET /api/cognitive/data-sources response (legacy list; renamed to avoid clash with supply-axis DataSourceContract) */
export interface DataSourceListContract {
  sources: DataSourceItemContract[]
  total: number
}

/** B-02: Field in data-source schema */
export interface DataSourceFieldContract {
  name: string
  type: string
  full_type?: string
  nullable?: boolean
  constraints?: string[]
  source_path?: string
}

/** B-02: GET /api/cognitive/data-sources/{key}/schema response */
export interface DataSourceSchemaContract {
  source_key: string
  source_name: string
  table_name?: string
  fields: DataSourceFieldContract[]
}

export const EntityPrimaryKeyTypeEnum = {
  String: 'string',
  Int: 'int',
  Number: 'number',
  Uuid: 'uuid'
} as const

export type EntityPrimaryKeyType = (typeof EntityPrimaryKeyTypeEnum)[keyof typeof EntityPrimaryKeyTypeEnum]

export interface EntityCreatePrimaryKeyRequest {
  key: string
  label: string
  type: EntityPrimaryKeyType
  description: string
  synonyms?: string[]
}

/** B-03: POST /api/cognitive/entity-types request (object shell) */
export interface EntityCreateRequest {
  key: string
  label: string
  domain?: string
  description: string
  synonyms?: string[]
  lifecycle_state: BusinessMapLifecycleState
  primary_key: EntityCreatePrimaryKeyRequest
}

/** B-03: POST /api/cognitive/entity-types response */
export interface EntityCreateResponse {
  id?: string
  key?: string
  entity_type?: string
  status: string
  approval_id?: string
}

/** B-04: POST /entity-types/{type}/validate response */
export interface EntityValidateResponse {
  valid: boolean
  warnings: string[]
  errors: string[]
}

/** B-05: Single cognition item in grouped response */
export interface CognitionItemContract {
  key: string
  label: string
  alias?: string
  synonyms?: string[]
  type: string
  level: 'instance' | 'type'
  level_detail?: string | null
  description: string
  ai_usage: string
  coverage_percent: number
  coverage_text: string
  supply_kind: string
  frequency: string
  is_gap: boolean
  suggestion?: string | null
}

/** B-05: One group in cognitions grouped response */
export interface CognitionGroupContract {
  source_key: string
  source_name: string
  source_type: string
  identity_map: string | null
  cognitions: CognitionItemContract[]
}

/** B-05: GET /entity-types/{type}/cognitions?group_by=source response */
export interface CognitionsGroupedContract {
  entity_type: string
  groups: CognitionGroupContract[]
  total: number
}

/** B-06: Relation property */
export interface RelationPropertyContract {
  key: string
  type: string
}

/** B-06: Extended relation item */
export interface RelationExtendedItemContract {
  id: string
  name: string
  alias?: string
  synonyms?: string[]
  source_entity: string
  target_entity: string
  direction: 'outgoing' | 'incoming'
  cardinality: string
  description?: string
  join_key?: string
  ai_usage?: string
  data_evidence?: string
  discovery_mode: 'declared' | 'learned'
  discovery_mode_label: string
  frequency?: string
  pending_review?: boolean
  relation_properties?: RelationPropertyContract[] | null
}

/** B-06: GET /entity-types/{type}/relations response */
export interface RelationsExtendedContract {
  entity_type: string
  relations: RelationExtendedItemContract[]
  total: number
}

/** B-07: Source in lineage graph */
export interface LineageSourceContract {
  key: string
  name: string
  is_primary: boolean
  identity_map: {
    source_field: string | null
    target_field: string
    match_mode: string
    label: string
    path_pattern?: string
  }
  supplied_cognitions: string[]
  supplied_count: number
  schedule: string
  last_sync: string | null
}

/** B-07: Gap in lineage graph */
export interface LineageGapContract {
  cognition_key: string
  message: string
}

/** B-07: GET /entity-types/{type}/lineage-graph response */
export interface LineageGraphContract {
  entity_type: string
  identity_field: {
    key: string
    type: string
    label: string
  }
  sources: LineageSourceContract[]
  gaps: LineageGapContract[]
}

// --- T-004: Instance Graph Contracts ---

export interface InstanceGraphNodeProperty {
  key: string
  value: string
  source: string
  confidence?: number
  is_warning?: boolean
}

export interface InstanceGraphNodeRelation {
  direction: 'incoming' | 'outgoing' | 'bidirectional'
  target: string
  name: string
}

export interface InstanceGraphNodeFile {
  tag: string
  name: string
  status: string
  can_download?: boolean
}

export interface InstanceGraphNode {
  id: string
  label: string
  type: 'onto' | 'inst' | 'prop' | 'asset'
  domain?: string
  color?: string
  r?: number
  // onto fields
  description?: string
  instance_count?: number
  cognition_count?: number
  api_name?: string
  // inst fields
  instance_id?: string
  full_name?: string
  entity_type?: string
  entity_type_key?: string
  quality?: string
  health?: number
  properties?: InstanceGraphNodeProperty[]
  relations?: InstanceGraphNodeRelation[]
  // prop fields
  property_key?: string
  value?: string
  owner_label?: string
  source?: string
  confidence?: number
  // asset fields
  media_type?: string
  coverage?: string
  required_tags?: string[]
  files?: InstanceGraphNodeFile[]
}

export interface InstanceGraphLink {
  source: string
  target: string
  label?: string | null
  kind: 'type_instance' | 'relation' | 'has_property' | 'has_asset'
}

export interface InstanceGraphDomain {
  name: string
  color: string
  instance_count: number
}

export interface InstanceGraphRelationFilter {
  key: string
  label: string
  count: number
}

export interface InstanceGraphContract {
  nodes: InstanceGraphNode[]
  links: InstanceGraphLink[]
  domains: InstanceGraphDomain[]
  relation_filters?: InstanceGraphRelationFilter[]
  truncated?: boolean
  limit?: number
  total_nodes?: number
  total_links?: number
  hidden_nodes_by_type?: Partial<Record<InstanceGraphNode['type'], number>>
}

export interface InstanceTimelineEvidenceRef {
  id: string
  name: string
  type: string
}

export interface InstanceTimelineEvent {
  id: string
  type: 'property_changed' | 'relation_added' | 'relation_removed' | 'asset_changed' | string
  occurred_at: string
  source?: string
  title?: string
  property_key?: string
  previous_value?: unknown
  current_value?: unknown
  relation_key?: string
  target_instance_id?: string
  target_label?: string
  asset_id?: string
  file_name?: string
  status?: string
  evidence_refs?: InstanceTimelineEvidenceRef[]
}

export interface InstanceTimelineContract {
  instance_id: string
  entity_type_key: string
  events: InstanceTimelineEvent[]
  next_cursor?: string | null
  total: number
}

// --- T-005: Data Supply Contracts ---

/** E-01: Datasources summary */
export interface DatasourcesSummaryContract {
  total: number
  healthy: number
  error: number
  pending: number
  total_fields: number
  mapped_fields: number
  mapped_percent: number
}

/** E-02: Datasource list item */
export interface DatasourceItemContract {
  id: string
  name: string
  category: 'db' | 'api' | 'mq' | 'file'
  type: string
  level: 'readwrite' | 'read' | 'schema'
  status: 'ok' | 'err' | 'pending'
  object_count: number
  field_count: number
  mapped_count: number
  host: string
  database?: string | null
  last_refreshed: string | null
}

/** E-02: Datasources list response */
export interface DatasourcesListContract {
  sources: DatasourceItemContract[]
  total: number
  category_counts: Record<string, number>
}

/** Unified business-resource directory (data/API/MCP/tool/skill). */
export type BusinessResourceType = 'data' | 'api' | 'mcp' | 'tool' | 'skill'
export type BusinessResourceStatus = 'ready' | 'preparing' | 'unavailable' | 'error' | 'deprecated'

export interface BusinessResourceCatalogItem {
  id: string
  data_source_id?: string
  name: string
  description?: string
  type: BusinessResourceType
  subtype?: string
  resource_ref: string
  version?: string
  status: BusinessResourceStatus | string
  status_reason?: string
  lifecycle_stage?: string
  owner_ref?: string
  access_mode?: string
  access_roles: string[]
  connector_ref?: string
  implementation_ref?: string
  action_refs: string[]
  sources: string[]
  location?: string
  object_count: number
  field_count: number
  mapped_count: number
  updated_at?: string
}

export interface BusinessResourceCatalogSource {
  key: string
  ready: boolean
  count: number
  message?: string
}

export interface BusinessResourceCatalogContract {
  items: BusinessResourceCatalogItem[]
  total: number
  type_counts: Record<string, number>
  status_counts: Record<string, number>
  sources: BusinessResourceCatalogSource[]
}

/** BR-PRD §4.3: Data-source workbench category (对齐 metadata-base cat 与 MetadataSourceTypeEnum). */
export const DataSourceCatEnum = {
  Db: 'db',
  Api: 'api',
  Mq: 'mq',
  File: 'file',
  Upload: 'upload'
} as const
export type DataSourceCat = (typeof DataSourceCatEnum)[keyof typeof DataSourceCatEnum]

/** BR-PRD §4.3: Data-source connection status (对齐 metadata-base status). */
export const DataSourceStatusEnum = {
  Ok: 'ok',
  Pending: 'pending',
  Error: 'err'
} as const
export type DataSourceStatus = (typeof DataSourceStatusEnum)[keyof typeof DataSourceStatusEnum]

/** BR-PRD §4.3: Single field within a data-source dataset. */
export interface DataSourceField {
  n: string
  c: string
  t: string
  map: string | null
  sample?: string
}

/** BR-PRD §4.3: A dataset (table / endpoint / topic / file) under a data source. */
export interface DataSourceDataset {
  name: string
  label: string
  kind?: string
  fields: DataSourceField[]
  partitions?: { path: string; rows: string; latest?: boolean }[]
}

/** BR-PRD §4.3: Scan strategy (对齐 metadata-base scanConfig). */
export interface DataSourceScanConfig {
  type_routes?: { exts: string[]; handler: string }[]
  name_rules?: { tag: string; pattern: string; target: string }[]
  excludes?: string[]
  cursor_field?: string
}

/** BR-PRD §4.3: Supply-axis data-source contract shared across the workbench three segments. */
export interface DataSourceContract {
  id: string
  data_source_id: string
  name: string
  cat: DataSourceCat
  type: string
  status: DataSourceStatus
  host?: string | null
  db?: string
  objects: number
  named_obj?: number
  fields: number
  mapped: number
  refreshed: string
  datasets: DataSourceDataset[]
  scan_config?: DataSourceScanConfig
}

/** BR-PRD §5.2: Supply-axis data-source workbench segment key (接入/调度/画像/数据集). */
export const DataSourceWorkbenchSegmentEnum = {
  Connect: 'connect',
  Schedule: 'schedule',
  Profile: 'profile',
  Datasets: 'datasets'
} as const
export type DataSourceWorkbenchSegment =
  (typeof DataSourceWorkbenchSegmentEnum)[keyof typeof DataSourceWorkbenchSegmentEnum]

/** T-021: Metadata governance source type (治理投影对象来源类型) */
export const MetadataSourceTypeEnum = {
  Db: 'db',
  Api: 'api',
  Mq: 'mq',
  File: 'file',
  Upload: 'upload'
} as const
export type MetadataSourceType = (typeof MetadataSourceTypeEnum)[keyof typeof MetadataSourceTypeEnum]

/** T-021: Synonym provenance (同义词来源) */
export const SynonymSourceEnum = {
  Governance: 'governance',
  Ontology: 'ontology'
} as const
export type SynonymSource = (typeof SynonymSourceEnum)[keyof typeof SynonymSourceEnum]

/** T-021: Governance projection list item (单个治理对象) */
export interface MetadataGovernanceObject {
  id: string
  raw: string
  biz: string
  src: string
  src_type: MetadataSourceType
  field_count: number
  mapped_count: number
  aliases: string[]
}

/** T-021: Field synonym (字段同义词) */
export interface MetadataGovernanceSynonym {
  value: string
  source: SynonymSource
  locked: boolean
}

/** T-021: Field detail (字段详情行) */
export interface MetadataGovernanceField {
  name: string
  biz: string
  type: string
  mapped_to: string
  status: string
  synonyms: MetadataGovernanceSynonym[]
  null_pct: number | null
  unique_count: number | null
  top_vals: { v: string; pct: number }[]
}

/** T-021: Entity field detail (实体字段详情投影) */
export interface MetadataGovernanceEntityDetail {
  entity_id: string
  preview_rows: Record<string, unknown>[]
  fields: MetadataGovernanceField[]
}

/** T-021: Governance objects list response */
export interface MetadataGovernanceObjectsContract {
  items: MetadataGovernanceObject[]
  total: number
}

export interface GovernanceClassifyStatsContract {
  total: number
  auto_classified: number
  pending: number
  confirmed: number
  rejected: number
}

export interface GovernanceClassifyCardContract {
  id: string
  source_id: string
  src: string
  src_type: MetadataSourceType
  name: string
  classification: string
  confidence: number
  status: string
  method: string
  evidence: string[]
  reason?: string
}

export interface GovernanceClassifyReportContract {
  run_id?: string
  algorithm?: string
  algorithm_version?: string
  completed_at?: string
  stats: GovernanceClassifyStatsContract
  table_cards: GovernanceClassifyCardContract[]
  file_cards: GovernanceClassifyCardContract[]
  gap?: { ready: boolean; reason: string }
}

export interface GovernanceClassificationRunContract {
  id: string
  algorithm: string
  algorithm_version: string
  source_scope: string[]
  status: string
  started_at: string
  completed_at: string
  cards: GovernanceClassifyCardContract[]
}

export interface GovernanceClassificationDecisionRequest {
  run_id: string
  card_id: string
  decision: 'confirm' | 'reject'
  target_classification?: string
  reason?: string
  actor?: string
}

/** T-021: PATCH cognition overlay request (字段级 alias/synonyms 写) */
export interface PatchCognitionRequest {
  alias?: string
  synonyms?: string[]
}

/** T-021: PATCH cognition overlay response */
export interface PatchCognitionResponse {
  key: string
  alias?: string
  synonyms?: string[]
}

/** T-021: AI recommend field biz name — request candidate (待命名字段) */
export interface RecommendCandidate {
  name: string
  type: string
  top_vals: { v: string; pct: number }[]
  null_pct: number | null
  unique_count: number | null
  mapped_to: string | null
}

/** T-021: AI recommend field biz name — request body */
export interface RecommendBizRequest {
  entity_id: string
  entity_biz: string
  named_fields: { name: string; biz: string }[]
  candidates: RecommendCandidate[]
}

/** T-021: AI recommend field biz name — single suggestion */
export interface RecommendSuggestion {
  name: string
  biz: string
  confidence: number
  reason?: string
}

/** T-021: AI recommend field biz name — response */
export interface RecommendBizResponse {
  suggestions: RecommendSuggestion[]
}

/** E-03: Field in detail */
export interface DatasourceFieldContract {
  name: string
  label?: string
  type: string
  mapped_to: string | null
}

/** E-03: Object/table in detail */
export interface DatasourceObjectContract {
  name: string
  label?: string
  extract_path?: string
  fields: DatasourceFieldContract[]
}

/** E-03: MQ consumer group */
export interface DatasourceConsumerGroupContract {
  name: string
  status: 'ok' | 'lag'
  lag: number
}

/** E-03: MQ topic */
export interface DatasourceTopicContract {
  name: string
  schema_format: string
  fields: DatasourceFieldContract[]
  consumer_groups: DatasourceConsumerGroupContract[]
}

/** E-03: File directory info */
export interface DatasourceDirectoryContract {
  format: string
  encoding: string
  delimiter: string
  strategy: string
  tree: string
}

/** E-03: Datasource detail response */
export interface DatasourceDetailContract {
  id: string
  name: string
  category: 'db' | 'api' | 'mq' | 'file'
  type: string
  level: string
  status: string
  host: string
  database?: string | null
  last_refreshed: string | null
  objects?: DatasourceObjectContract[]
  topics?: DatasourceTopicContract[]
  directory?: DatasourceDirectoryContract | null
}

/** E-04: Permission item */
export interface DatasourcePermissionContract {
  role: string
  level: string
  granted_by: string
  expires: string
}

/** E-04: Permissions response */
export interface DatasourcePermissionsContract {
  source_id: string
  source_name: string
  current_level: string
  permissions: DatasourcePermissionContract[]
}

/** E-05: Create datasource request */
export interface DatasourceCreateRequest {
  name: string
  category: 'db' | 'api' | 'mq' | 'file'
  type: string
  connection: Record<string, unknown>
  connector_ref?: string
  level: 'readwrite' | 'read' | 'schema'
}

/** E-05: Create datasource response */
export interface DatasourceCreateResponse {
  id: string
  name: string
  status: string
  message: string
}

/** E-06: Test connection response */
export interface DatasourceTestConnectionResponse {
  success: boolean
  latency_ms: number | null
  message: string
}

/** E-07: Refresh schema response */
export interface DatasourceRefreshSchemaResponse {
  status: string
  message: string
}

/** E-13: AI analyze file - inferred field */
export interface DatasourceAnalyzedField {
  name: string
  label: string
  type: string
  sample: string
  nullable: boolean
  selected?: boolean
  confidence?: 'high' | 'mid' | 'low'
}

export interface DatasourceDraftTable {
  name: string
  label?: string
  field_count: number
  fields: DatasourceAnalyzedField[]
  confidence?: 'high' | 'mid' | 'low'
}

/** E-13: POST /api/cognitive/datasources/analyze-file response */
export interface DatasourceAnalyzeResponse {
  file_name: string
  suggested_name: string
  suggested_category: string
  suggested_type: string
  row_count: number
  fields: DatasourceAnalyzedField[]
  tables?: DatasourceDraftTable[]
  ai_summary: string
  suggested_identity_field: string | null
}

export interface DataSupplyDraftAsset {
  id: string
  name: string
  source_files: string[]
  table_count: number
  field_count: number
  status: 'pending_source_binding' | 'partial_matched' | 'ready_to_confirm' | 'deferred'
  recommended_source_id?: string | null
  recommended_source_name?: string | null
  match_summary?: string | null
}

export interface DataSupplyDraftAssetsResponse {
  drafts: DataSupplyDraftAsset[]
  total: number
}

export interface DataSupplyImportJobResponse {
  job_id: string
  draft_asset_id: string
  status: 'parsing' | 'draft_ready'
  message: string
  model?: string
}

export interface DataSupplyBindSourceRequest {
  source_id: string
  selected_tables: Array<{
    name: string
    fields: string[]
  }>
}

export interface DataSupplyMatchItem {
  object_name: string
  target_name?: string | null
  score: number
  status: 'auto' | 'candidate' | 'missing'
  summary: string
}

export interface DataSupplyBindSourceResponse {
  draft_asset_id: string
  source_id: string
  source_name: string
  matched_tables: number
  total_tables: number
  items: DataSupplyMatchItem[]
  message: string
}

export interface DataSupplyConfirmImportRequest {
  source_id: string
  confirmed_items: Array<{ object_name: string; target_name?: string | null; fields: string[] }>
}

export interface DataSupplyConfirmImportResponse {
  draft_asset_id: string
  source_id: string
  imported_objects: number
  imported_fields: number
  deferred_objects: number
  message: string
}

/** E-14: POST /api/cognitive/datasources/import-confirm request */
export interface DatasourceImportConfirmRequest {
  file_name: string
  name: string
  category: 'db' | 'api' | 'mq' | 'file'
  type: string
  level: 'readwrite' | 'read' | 'schema'
  fields: Array<{ name: string; type: string; nullable: boolean }>
  identity_field: string | null
}

/** E-14: POST /api/cognitive/datasources/import-confirm response */
export interface DatasourceImportConfirmResponse {
  id: string
  name: string
  status: string
  field_count: number
  message: string
}

// --- T-011: AI Foundation (智能底座) Contracts ---

export const AiModelStatusEnum = {
  Online: 'online',
  Offline: 'offline'
} as const

export type AiModelStatus = (typeof AiModelStatusEnum)[keyof typeof AiModelStatusEnum]

export const BindingStatusEnum = {
  Active: 'active',
  Fallback: 'fallback',
  Pending: 'pending',
  Unavailable: 'unavailable'
} as const

export type BindingStatus = (typeof BindingStatusEnum)[keyof typeof BindingStatusEnum]

/** F-01: AI Foundation summary */
export interface AiFoundationSummaryContract {
  total_models: number
  online: number
  offline: number
  total_bindings: number
  calls_today: number
  success_rate: string
}

/** F-02: Model list item */
export interface AiModelItemContract {
  id: string
  name: string
  provider: string
  model_type: string
  model_id?: string
  params?: string
  context_window?: string
  version?: string
  status: AiModelStatus
  offline_reason?: string | null
  capabilities: string[]
  calls_today: number
  avg_latency: string
  success_rate: string
  tokens_used?: string
  last_synced: string
}

/** F-02: Model list response */
export interface AiModelListContract {
  models: AiModelItemContract[]
  total?: number
}

/** F-03: Model detail */
export interface AiModelDetailContract {
  id: string
  name: string
  provider: string
  model_type: string
  model_id?: string
  model_version?: string
  version?: string
  status: AiModelStatus
  offline_reason?: string | null
  params?: string
  param_scale?: string
  context_window?: string
  capabilities: string[]
  calls_today: number
  avg_latency: string
  success_rate: string
  tokens_used?: string
  last_synced: string
  bound_capabilities?: Array<{
    capability: string
    role: 'primary' | 'fallback'
    scenario: string
  }>
}

/** F-04: Capability binding item */
export interface AiBindingItemContract {
  capability: string
  primary_model: string
  fallback_model: string | null
  scene: string
  status: string
}

/** F-04: Bindings list response */
export interface AiBindingListContract {
  bindings: AiBindingItemContract[]
  total?: number
}

/** F-05: Today's inference traces */
export interface AiTracesTodayContract {
  calls_today: number
  calls_delta: string
  avg_latency: string
  p99_latency: string
  success_rate: string
  failure_count: number
  tokens_used: string
  budget_percent: number
}

// ─── T-012: Agent Chat (认知对话) ────────────────────────────

/** 认知对话 — 消息角色 */
export const ChatRoleEnum = {
  User: 'user',
  Agent: 'agent',
  System: 'system'
} as const
export type ChatRole = (typeof ChatRoleEnum)[keyof typeof ChatRoleEnum]

/** G-01: POST /api/ask 响应 */
export interface AskResponseContract {
  trace_id: string
  answer: {
    answer: string
    conclusion?: { status: string }
    next_actions?: Array<{ type: string; label: string }>
  }
  trace: {
    trace_id: string
    user_query: string
    intent: {
      intent_id: string
      goal: string
      confidence: number
      unresolved_slots?: string[]
    }
    plan?: { plan_id: string; steps: Array<{ step_id: string; type: string }> }
    gap_signals?: Array<{ gap_type: string; missing: unknown }>
  }
  sources?: Array<{ object_id: string; entity_type: string; title: string }>
}

/** 前端消息结构 */
export interface ChatMessage {
  id: string
  role: ChatRole
  content: string
  timestamp: number
  trace?: AskResponseContract['trace']
  sources?: AskResponseContract['sources']
  nextActions?: Array<{ type: string; label: string }>
  loading?: boolean
}

/** 推荐项 */
export interface ChatRecommendation {
  id: string
  icon: string
  text: string
  meta: string
  severity?: 'danger' | 'warn' | 'normal'
  query: string
}

// --- T-005-B: Data Supply Supplement Contracts (E-08 ~ E-12) ---

/** E-08: PATCH /api/cognitive/datasources/{id} request */
export interface DatasourceUpdateRequest {
  name?: string
  level?: 'readwrite' | 'read' | 'schema'
  connection?: Record<string, unknown>
  connector_ref?: string
}

/** E-08: PATCH /api/cognitive/datasources/{id} response */
export interface DatasourceUpdateResponse {
  id: string
  name: string
  status: string
  message: string
}

/** E-09: DELETE /api/cognitive/datasources/{id} response */
export interface DatasourceDeleteResponse {
  id: string
  deleted: boolean
  unmapped_fields: number
  message: string
}

/** E-09: DELETE 409 conflict response */
export interface DatasourceDeleteConflict {
  error: string
  message: string
  dependencies: string[]
}

/** E-10: POST /api/cognitive/datasources/{id}/field-mapping request */
export interface FieldMappingRequest {
  object_name: string
  mappings: Array<{ field: string; mapped_to: string }>
}

/** E-10: POST /api/cognitive/datasources/{id}/field-mapping response */
export interface FieldMappingResponse {
  source_id: string
  object_name: string
  updated: number
  total_mapped: number
  total_fields: number
  mapped_percent: number
}

/** E-11: DELETE /api/cognitive/datasources/{id}/field-mapping request */
export interface FieldUnmappingRequest {
  object_name: string
  fields: string[]
}

/** E-11: DELETE /api/cognitive/datasources/{id}/field-mapping response */
export interface FieldUnmappingResponse {
  source_id: string
  object_name: string
  unmapped: number
  total_mapped: number
  total_fields: number
  mapped_percent: number
}

/** E-12: Mapping target item */
export interface MappingTargetItem {
  value: string
  entity: string
  property: string
  type: string
}

/** E-12: GET /api/cognitive/datasources/{id}/mapping-targets response */
export interface MappingTargetsResponse {
  targets: MappingTargetItem[]
}

// --- Entity Workbench Projection (V4: grouped cognitions, modeling view) ---

/** Unified key+alias node used across system/object/attr/source_attr */
export interface WorkbenchSourceNode {
  key: string
  alias: string
}

/** Expert experience block (supply_kind=expert only) */
export interface WorkbenchExpertBlock {
  quote: string
  author: string
  confirmed_by: string
  version_count: number
}

/** Explicit feature time semantics. */
export interface WorkbenchTemporalityContract {
  mode?: string
  valid_time_field?: string
  recorded_at_field?: string
}

/** Rebuildable consumer projection declared by a feature. */
export interface WorkbenchProjectionFeatureContract {
  target: string
  mode?: string
  fields?: string[]
  index?: string
}

/** Deployment-neutral federated storage route. */
export interface WorkbenchStorageBindingContract {
  ref: string
  entity_type: string
  feature: string
  connector_ref: string
  locator?: Record<string, string>
  freshness?: string
  consistency?: string
  capabilities?: string[]
}

export interface WorkbenchObjectViewContract {
  name: string
  features: string[]
  audience?: string
  completeness?: string
  description?: string
}

export interface WorkbenchActionContract {
  id: string
  name: string
  description?: string
  status?: string
}

/** Single attribute within a cognition group */
export interface WorkbenchAttrContract {
  attr: WorkbenchSourceNode
  aliases?: string[]
  type: string
  level: 'instance' | 'type'
  description?: string
  ai_usage?: string
  supply_kind: string
  source_attr?: WorkbenchSourceNode
  is_identity_field: boolean
  expert?: WorkbenchExpertBlock
  modality?: string
  cardinality?: string
  temporality?: WorkbenchTemporalityContract | string
  carrier?: string
  binding_ref?: string | null
  projections?: WorkbenchProjectionFeatureContract[]
}

/** One cognition group (by system + object) */
export interface WorkbenchCognitionGroupContract {
  system: WorkbenchSourceNode | null
  object: WorkbenchSourceNode | null
  identity_map: Record<string, string> | null
  schedule: string | null
  attr_count: number
  attrs: WorkbenchAttrContract[]
}

/** GET /api/cognitive/projections/entity-workbench/{entityType} response */
export interface EntityWorkbenchProjectionContract {
  entity_type: string
  schema_version?: string
  profile: {
    alias: string
    description: string
    domain?: string
    object_kind?: string
    lifecycle_state?: string
    primary_display?: string
    semantic?: {
      aliases: string[]
    }
    identity_fields: string[]
  }
  cognitions: WorkbenchCognitionGroupContract[]
  storage_bindings?: WorkbenchStorageBindingContract[]
  object_views?: WorkbenchObjectViewContract[]
  relations: Array<{
    id?: string
    direction: 'outgoing' | 'incoming'
    name: string
    source_entity: string
    target_entity: string
    cardinality: string
    description?: string
  }>
  rules: Array<{
    id: string
    intent?: string
    description?: string
    resolution?: string
  }>
  actions?: WorkbenchActionContract[]
  intent_hints: {
    entity_aliases: string[]
    template_count: number
  }
}

// --- T-025: Model Pack Loading ---

/** 装载状态：后端判定，前端只展示（不自己判）。spec §4/§7 */
export const LoadStatusEnum = {
  NativeCompatible: 'native_compatible',
  Converted: 'converted',
  Unloadable: 'unloadable'
} as const
export type LoadStatus = (typeof LoadStatusEnum)[keyof typeof LoadStatusEnum]

/** 兼容性缺口项（后端转换时标注）。spec §6 */
export interface ModelPackGapContract {
  field: string
  reason: string
}

/** 本地包列表项 — GET /api/cognitive/model-packs。load_status 由后端判定。spec §6 */
export interface ModelPackItemContract {
  id: string
  name: string
  version: string
  metamodel_epoch: string
  load_status: LoadStatus
  gaps: ModelPackGapContract[]
  reason?: string
  stats: {
    entities: number | null
    orchestrations: number | null
    journeys: number | null
    analysis_specs: number | null
    metric_specs: number | null
    analysis_methods: number | null
    report_sections: number | null
    report_templates: number | null
    workflows: number | null
    resource_bindings: number | null
    harness_bindings: number | null
    delivery_manifests: number | null
  }
}

export interface ModelPackListContract {
  items: ModelPackItemContract[]
  total: number
}

/** 当前 active 包 — GET /api/cognitive/model-packs/active。spec §6 */
export interface ModelPackActiveContract {
  id: string
  name: string
  version: string
  metamodel_epoch: string
  activated_at: string | null
  stats: {
    entities: number | null
    relations: number | null
    rules: number | null
    orchestrations: number | null
    journeys: number | null
    analysis_specs: number | null
    metric_specs: number | null
    analysis_methods: number | null
    report_sections: number | null
    report_templates: number | null
    workflows: number | null
    resource_bindings: number | null
    harness_bindings: number | null
    delivery_manifests: number | null
  }
}

/** 导入请求 — POST /api/cognitive/model-packs/import (multipart 或 {path})。spec §6 */
export interface ModelPackImportRequest {
  path?: string
}

/** 导入结果 — POST /api/cognitive/model-packs/import。load_status 由后端判定。spec §6 */
export interface ModelPackImportResponse {
  load_status: LoadStatus
  gaps: ModelPackGapContract[]
  converted_from?: string
  reason?: string
  pack_id?: string
  name?: string
  version?: string
}

/** 导出范围 — GET /api/cognitive/model-packs/{id}/export?scope=。spec §6 */
export const ExportScopeEnum = {
  Full: 'full',
  Declarative: 'declarative',
  Manifest: 'manifest'
} as const
export type ExportScope = (typeof ExportScopeEnum)[keyof typeof ExportScopeEnum]

/** 切换 active 请求 — POST /api/cognitive/model-packs/active。spec §6 */
export interface ModelPackSwitchRequest {
  pack_id: string
}

/** 重载核对清单项状态 — GET /api/cognitive/model-packs/active/verify。spec §6 */
export const VerifyItemStatusEnum = {
  Pass: 'pass',
  Fail: 'fail',
  Wait: 'wait'
} as const
export type VerifyItemStatus = (typeof VerifyItemStatusEnum)[keyof typeof VerifyItemStatusEnum]

export interface ModelPackVerifyItemContract {
  item: string
  status: VerifyItemStatus
  detail: string
}

export interface ModelPackVerifyResultContract {
  items: ModelPackVerifyItemContract[]
}

/** 前后 diff — GET /api/cognitive/model-packs/diff?from=&to=。spec §6 */
export interface ModelPackDiffRowContract {
  dimension: string
  from_value: string | null
  to_value: string | null
  note: string | null
}

export interface ModelPackDiffContract {
  from_id: string
  to_id: string
  rows: ModelPackDiffRowContract[]
}

/** 缓存复位 — POST /api/cognitive/model-packs/cache/invalidate。spec §6 */
export const CacheScopeEnum = {
  Ontology: 'ontology',
  Capability: 'capability',
  All: 'all'
} as const
export type CacheScope = (typeof CacheScopeEnum)[keyof typeof CacheScopeEnum]

export interface ModelPackCacheInvalidateRequest {
  scope: CacheScope
}

export interface ModelPackCacheInvalidateResponse {
  scope: CacheScope
  invalidated_at: string
  message: string
}

// --- T-024: Capability Orchestration ---

export const CapabilityEvalKindEnum = {
  Deterministic: 'deterministic',
  Llm: 'llm',
  Validate: 'validate'
} as const
export type CapabilityEvalKind = (typeof CapabilityEvalKindEnum)[keyof typeof CapabilityEvalKindEnum]

// BO-PRD §4.2 —— 编排 block 类型 / 触发 / 写入闸 / 副作用
export const OrchestrationBlockKindEnum = {
  Input: 'input', Logic: 'logic', Action: 'action',
  Validate: 'validate', Output: 'output'
} as const
export type OrchestrationBlockKind = (typeof OrchestrationBlockKindEnum)[keyof typeof OrchestrationBlockKindEnum]

// write_gate 对齐后端 schema.OrchestrationGovernance.WriteGate
// change_proposal=写操作经 ChangeProposal 确认（红线）；none=纯读/预览编排
export const OrchestrationWriteGateEnum = {
  ChangeProposal: 'change_proposal', None: 'none'
} as const
export type OrchestrationWriteGate = (typeof OrchestrationWriteGateEnum)[keyof typeof OrchestrationWriteGateEnum]

// on_block_fail 对齐后端 OrchestrationDef.OnBlockFail
export const OrchestrationFailModeEnum = {
  Halt: 'halt', Continue: 'continue'
} as const
export type OrchestrationFailMode = (typeof OrchestrationFailModeEnum)[keyof typeof OrchestrationFailModeEnum]

export const OrchestrationSideEffectEnum = {
  None: 'none', InternalState: 'internal_state',
  ExternalApi: 'external_api', Financial: 'financial'
} as const
export type OrchestrationSideEffect = (typeof OrchestrationSideEffectEnum)[keyof typeof OrchestrationSideEffectEnum]

export interface CapabilityOrchestrationStatsContract {
  orchestration_count: number
  capability_count: number
  run_count: number
  success_count: number
}

export interface CapabilityOrchestrationListItemContract {
  id: string
  name: string
  block_count: number
  run_count: number
  trigger: string
  write_gate: string
}

export interface CapabilityOrchestrationListContract {
  items: CapabilityOrchestrationListItemContract[]
  total: number
}

export interface OrchestrationBlockIsolationContract {
  sees_input: true
  data_projection: string
  hides: ('raw_files' | 'other_block_state' | 'chat_history')[]
}

// 对齐后端 OrchestrationBlockView（step/block/label/eval_kind/in_schema/out_schema）。
// 其余字段为可选增补：后端当前不发，前端可从引用的 ActionDef 派生或降级隐藏。
export interface CapabilityOrchestrationBlockContract {
  step: number
  block: string
  label: string
  eval_kind: CapabilityEvalKind
  in_schema?: string
  out_schema?: string
  // --- 以下为增补（后端 OrchestrationBlockView 暂未发，均可选）---
  kind?: OrchestrationBlockKind
  capability_ref?: string
  object_types?: string[]
  policy_ref?: string
  permission_scopes?: string[]
  side_effect?: OrchestrationSideEffect
  isolation?: OrchestrationBlockIsolationContract
}

// 对齐后端 OrchestrationDetailResponse（id/name/trigger/write_gate/blocks）。
export interface CapabilityOrchestrationDetailContract {
  id: string
  name: string
  trigger?: string                    // 触发事件标识（EventTypeDef.Name），自由串
  write_gate?: OrchestrationWriteGate
  blocks: CapabilityOrchestrationBlockContract[]
  on_block_fail?: OrchestrationFailMode
}

// BO-PRD §4.4 —— 能力池列表契约（补齐 /api/cognitive/capabilities）
export interface CapabilityPoolItemContract {
  capability_ref: string
  name: string
  kind: 'logic' | 'action' | 'data' | 'api' | 'mcp' | 'tool' | 'skill'
  version: string
  in_schema?: string
  out_schema?: string
  eval_kind?: CapabilityEvalKind
  side_effect?: OrchestrationSideEffect
  policy_ref?: string
  permission_scopes: string[]
  source: string
}
export interface CapabilityPoolContract {
  items: CapabilityPoolItemContract[]
  total: number
  kind_counts: Record<string, number>
}

// 对齐后端 schema.CapabilityRun（运行记录，run/halt/getRun 返回）
export const CapRunStatusEnum = {
  Completed: 'completed', Failed: 'failed', Running: 'running', Halted: 'halted'
} as const
export type CapRunStatus = (typeof CapRunStatusEnum)[keyof typeof CapRunStatusEnum]

export interface CapabilityRunContract {
  id: string
  capability_id: string
  trigger_event_id?: string
  primary_entity: string
  status: CapRunStatus
  context_snapshot?: Record<string, unknown>
  evidence_refs?: string[]
  created_at: string
  completed_at?: string
}

// 草稿（import / drafts PUT 返回）。后端 OrchestrationDraft.Spec = schema.OrchestrationDef
export interface OrchestrationDraftContract {
  id: string
  spec: {
    id: string
    name: string
    alias?: string
    trigger?: string
    pipeline: { block: string; label?: string }[]
    on_block_fail?: OrchestrationFailMode
    governance?: { write_gate?: OrchestrationWriteGate }
  }
  status?: string
  updated_at?: string
  updated_by?: string
}

// --- T-023: Knowledge Into Graph ---

export interface KnowledgeIntoGraphTaskContract {
  id: string
  name: string
  source_path: string
  status: string
  current_step: string
  progress: number
  mode: string
  owner: string
	ontology_domain?: string
	ontology_version?: string
	target_types?: string[]
	target_relations?: string[]
  created_at: string
  ingested?: {
    entities: number
    edges: number
  }
  review_count?: number
  conflict_count?: number
  failure_reason?: string
}

export interface KnowledgeIntoGraphTaskListContract {
  items: KnowledgeIntoGraphTaskContract[]
  total: number
}

export interface KnowledgeIntoGraphInboxFileContract {
  name: string
  path: string
  type: string
  size: number
  mtime: string
  readable: boolean
  reason?: string
}

export interface KnowledgeIntoGraphInboxFilesContract {
  inbox_files: KnowledgeIntoGraphInboxFileContract[]
}

export interface KnowledgeIntoGraphOntologyTypeContract {
  key: string
  label: string
  properties: string[]
}

export interface KnowledgeIntoGraphOntologyRelationContract {
  key: string
  label: string
  from_type: string
  to_type: string
}

export interface KnowledgeIntoGraphOntologySnapshotContract {
	domain: string
	version: string
}

export interface KnowledgeIntoGraphOntologyTypesContract {
	snapshot: KnowledgeIntoGraphOntologySnapshotContract
  items: KnowledgeIntoGraphOntologyTypeContract[]
}

export interface KnowledgeIntoGraphOntologyRelationsContract {
	snapshot: KnowledgeIntoGraphOntologySnapshotContract
  items: KnowledgeIntoGraphOntologyRelationContract[]
}

export interface KnowledgeIntoGraphCreateTaskRequest {
  name: string
  source_path: string
  mode: 'simple' | 'modeling'
  target_types?: string[]
  target_relations?: string[]
  adopted_candidates?: string[]
  owner?: string
  design_only?: boolean
	ontology_domain?: string
	ontology_version?: string
}

export type PipelineBackfillStatus =
  | 'planning'
  | 'pipeline_design'
  | 'ready'
  | 'running'
  | 'awaiting_review'
  | 'completed'
  | 'failed'
  | 'cancelled'

export interface PipelineBackfillPolicyContract {
  ordering: 'period_ascending'
  max_in_flight: number
  review_mode: 'per_period'
  failure_policy: 'halt' | 'continue'
  resume_from_checkpoint: boolean
}

export interface PipelineBackfillItemContract {
  id: string
  sequence: number
  period_code: string
  source_path: string
  task_id?: string
  revision?: number
  run_id?: string
  state: PipelineBackfillStatus | 'starting'
  next_action?: string
  failure?: string
  design_source_item_id?: string
  design_source_revision?: number
  design_source_digest?: string
  design_reused_by?: string
  design_reused_at?: string
  updated_at: string
}

export interface PipelineBackfillContract {
  id: string
  tenant_id: string
  name: string
  status: PipelineBackfillStatus
  next_action?: string
  revision: number
  ontology_domain: string
  ontology_version: string
  target_types?: string[]
  target_relations?: string[]
  policy: PipelineBackfillPolicyContract
  items: PipelineBackfillItemContract[]
  created_by: string
  created_at: string
  updated_at: string
}

export interface PipelineBackfillListContract {
  items: PipelineBackfillContract[]
  total: number
}

export interface CreatePipelineBackfillRequest {
  name: string
  sources: Array<{ period_code: string; source_path: string }>
  target_types?: string[]
  target_relations?: string[]
  ontology_domain?: string
  ontology_version?: string
  failure_policy?: 'halt' | 'continue'
}

export interface PipelineBackfillDesignReuseContract {
  backfill: PipelineBackfillContract
  source_item_id: string
  source_revision: number
  target_item_id: string
  target_revision: number
}

// ═══ File Directory Collector ═══

export const CollectorModeEnum = {
  Design: 'design',
  Run: 'run'
} as const
export type CollectorMode = (typeof CollectorModeEnum)[keyof typeof CollectorModeEnum]

export const CollectorLightEnum = {
  Green: 'g',
  Yellow: 'y',
  Red: 'r',
  White: 'w'
} as const
export type CollectorLight = (typeof CollectorLightEnum)[keyof typeof CollectorLightEnum]

export const FileImportanceEnum = {
  High: 'h',
  Medium: 'm',
  Low: 'l'
} as const
export type FileImportance = (typeof FileImportanceEnum)[keyof typeof FileImportanceEnum]

export const FilePurposeEnum = {
  Knowledge: 'knowledge',
  DataQuery: 'data_query',
  Rag: 'rag',
  Reference: 'reference',
  Archive: 'archive'
} as const
export type FilePurpose = (typeof FilePurposeEnum)[keyof typeof FilePurposeEnum]

export const FileTagKindEnum = {
  Date: 'date',
  Department: 'dept',
  Domain: 'dom',
  DocNumber: 'docno'
} as const
export type FileTagKind = (typeof FileTagKindEnum)[keyof typeof FileTagKindEnum]

export interface CollectorFileTag {
  kind: FileTagKind
  value: string
}

export interface CollectorFileItem {
  name: string
  ext: string
  status: CollectorLight
  tags: CollectorFileTag[]
  importance: FileImportance
  profileTime: string
}

export interface CollectorDeptNode {
  name: string
  count: number
  status: CollectorLight
}

export interface CollectorDomainNode {
  name: string
  count: number
  status: CollectorLight
  departments: CollectorDeptNode[]
}

export interface CollectorDashboardContract {
  totalFiles: number
  completionPercent: number
  lights: { green: number; yellow: number; red: number; white: number }
  byDomain: CollectorDomainNode[]
  byType: { name: string; count: number; status: CollectorLight; percent: string }[]
  byDept: { name: string; count: number; status: CollectorLight; percent: string }[]
}

export interface CollectorTypeRouteRule {
  extensions: string
  path: string
  isLlm: boolean
  note: string
}

export interface CollectorFilenameRule {
  tag: string
  pattern: string
  examples: string
  glossaryBind?: string
}

export interface CollectorImportanceRule {
  level: FileImportance
  pattern: string
  note: string
}

export interface CollectorExcludeRule {
  kind: string
  pattern: string
  note?: string
}

export interface CollectorPurposeLabel {
  id: string
  label: string
  downstream: string
  color: string
}

export interface CollectorPurposeHardRule {
  purpose: string
  condition: string
  note: string
}

export interface CollectorConfigContract {
  taxonomyTree: string
  typeRoutes: CollectorTypeRouteRule[]
  filenameRules: CollectorFilenameRule[]
  importanceRules: CollectorImportanceRule[]
  excludeRules: CollectorExcludeRule[]
  llmPrompt: string
  llmScope: { metadata: boolean; content: boolean; chunking: boolean }
  confidenceThreshold: number
  purposeLabels: CollectorPurposeLabel[]
  purposeHardRules: CollectorPurposeHardRule[]
  purposeLlmInstruction: string
  incrementStrategy: { newFile: string; modifiedFile: string; deletedFile: string }
  schedule: { startHour: number; endHour: number; quotaPerNight: number; retryCount: number }
}

export interface CollectorHeaderMeta {
  id: string
  bucket: string
  prefix: string
  totalFiles: number
  fileTypes: string
  locked: boolean
}

// --- Category (分类) Contracts ---

export interface CategoryTreeNode {
  name: string
  id: string
  parent_id?: string
  children?: CategoryTreeNode[]
  count: number
}

export interface CategoryTreeContract {
  items: CategoryTreeNode[]
}

export interface CategoryBoundary {
  includes: string[]
  excludes: string[]
}

export interface CategoryExamples {
  positive: string[]
  negative: string[]
}

export interface CategoryMembershipLogic {
  id: string
  intent: string
  resolution: string
  strength: string
  priority: number
  keyword_hit: string[]
  keyword_exclude: string[]
  doc_no_pattern?: string
  evidence_required: boolean
}

export interface CategoryClassifiedItem {
  name: string
}

export interface CategoryPendingItem {
  item: string
  reason: string
  confidence: number
}

export interface CategoryAction {
  name: string
  mount: string
  trigger: string
  status: 'active' | 'draft'
}

export interface CategoryRelation {
  source: string
  arrow: string
  target: string
  description: string
}

export interface CategoryDetailContract {
  id: string
  name: string
  path: string
  definition: string
  exclusive: boolean
  supply: string
  boundary: CategoryBoundary
  examples: CategoryExamples
  relations: CategoryRelation[]
  membership_logic: CategoryMembershipLogic
  classified: CategoryClassifiedItem[]
  pending: CategoryPendingItem[]
  flywheel_hint: string
  actions: CategoryAction[]
}

// ═══ ONT-PRD §4: 企业本体契约（引擎 schema/types.go 只读镜像 + 编辑草稿包装） ═══
// 字段名/枚举值与引擎常量逐字对齐；沿用 as const 枚举风格；只增不改既有导出。

// --- ONT §4.1: 联邦特征枚举（G3：自由字符串 → 受约束枚举，对齐 schema/types.go:349-387） ---

/** schema.Modality*（modality 轴：值的媒介） */
export const FeatureModalityEnum = ['structured', 'text', 'image', 'audio', 'video', 'timeseries', 'vector'] as const
/** schema.Carrier*（承载轴：值在哪里 —— inline=进语义层即事实；ref/query=只回钻） */
export const FeatureCarrierEnum = ['inline', 'ref', 'query'] as const
/** schema.Shape*（形状轴） */
export const FeatureShapeEnum = ['point', 'windowed', 'series_ref', 'object_ref'] as const
/** schema.Supply*（来历轴：怎样读取/供给 —— 与 carrier 正交） */
export const FeatureSupplyKindEnum = ['declared', 'sourced', 'derived', 'relational', 'stateful', 'none'] as const
/** schema.Temporal*（时态轴） */
export const FeatureTemporalityModeEnum = ['static', 'current', 'valid_time', 'bitemporal', 'event_stream'] as const
/** schema.SemanticRole*（检索语义角色） */
export const FeatureSemanticRoleEnum = ['lexical', 'embedding', 'none'] as const
/** schema.Cardinality*（基数轴） */
export const FeatureCardinalityEnum = ['one', 'optional', 'many'] as const

export type FeatureModality = (typeof FeatureModalityEnum)[number]
export type FeatureCarrier = (typeof FeatureCarrierEnum)[number]
export type FeatureShape = (typeof FeatureShapeEnum)[number]
export type FeatureSupplyKind = (typeof FeatureSupplyKindEnum)[number]
export type FeatureTemporalityMode = (typeof FeatureTemporalityModeEnum)[number]
export type FeatureSemanticRole = (typeof FeatureSemanticRoleEnum)[number]
export type FeatureCardinality = (typeof FeatureCardinalityEnum)[number]

// --- ONT §4.2: 属性（FeatureDef 镜像）、身份、绑定 ---

/** 镜像 schema.FeatureDef(=PropertyDef)。 */
export interface OntologyFeatureContract {
  key: string
  label: string
  type: string
  required: boolean
  semantic?: string
  modality: FeatureModality
  carrier: FeatureCarrier
  shape?: FeatureShape
  cardinality: FeatureCardinality
  semantic_role?: FeatureSemanticRole
  supply: { kind: FeatureSupplyKind; logic_ref?: string }
  temporality: { mode: FeatureTemporalityMode; valid_time_field?: string; recorded_at_field?: string }
  binding_ref?: string // 指向 OntologyStorageBindingContract.ref；inline 不得有
  projections?: OntologyProjectionContract[]
}

/** 身份契约：主身份必须 inline+one+稳定时间语义。 */
export interface OntologyIdentityContract {
  identity_fields: string[]
  primary: string
  resolution?: string
  conflict?: string
}

/** 镜像 schema.StorageBindingDef；deployment-neutral（禁 endpoint/credential）。
 *  命名带 Ontology 前缀以避免与既有 WorkbenchStorageBindingContract 冲突（只增不改）。 */
export interface OntologyStorageBindingContract {
  ref: string
  entity_type: string
  feature: string
  connector_ref: string
  locator?: Record<string, string>
  freshness?: string
  consistency?: string
  capabilities?: string[]
}

// --- ONT §4.3: 对象类型、投影、定义库摘要 ---

export const ObjectKindEnum = ['entity', 'domain', 'dict'] as const
export const LifecycleStateEnum = ['experimental', 'active', 'deprecated'] as const
export const ProjectionModeEnum = ['graph', 'search', 'timeseries', 'object', 'vector'] as const
export type ObjectKind = (typeof ObjectKindEnum)[number]
export type LifecycleState = (typeof LifecycleStateEnum)[number]
export type ProjectionMode = (typeof ProjectionModeEnum)[number]

/** 镜像 schema.ProjectionDef。 */
export interface OntologyProjectionContract {
  target: ProjectionMode
  mode?: string
  fields?: string[]
  index?: string
}

/** 镜像 schema.ObjectViewDef。 */
export interface OntologyObjectViewContract {
  name: string
  features: string[]
  audience?: string
  completeness?: 'partial' | 'complete'
}

/** 镜像 schema.EntityTypeDef。 */
export interface OntologyEntityTypeContract {
  key: string
  label: string
  object_kind: ObjectKind
  domain_ref: string
  identity: OntologyIdentityContract
  features: OntologyFeatureContract[]
  bound_mappings?: unknown[]
  object_views?: OntologyObjectViewContract[]
  projections?: OntologyProjectionContract[]
  lifecycle_state: LifecycleState
}

/** G2：定义库 6 卡投影。 */
export type DefinitionLibraryCardType = 'glossary' | 'data_standard' | 'entity' | 'relation' | 'logic' | 'action'
export interface DefinitionLibraryCard {
  type: DefinitionLibraryCardType
  label: string
  href: string
  count: number
  latest_revision?: string
  draft_count: number
  service_state: ServiceState
}

// --- ONT §4.4: 变更提案（G4：本体定义写=proposal，非直写） ---

export const ProposalStatusEnum = ['draft', 'pending_approval', 'approved', 'rejected', 'packed_active'] as const
export type ProposalStatus = (typeof ProposalStatusEnum)[number]

/** 镜像服务端 proposal store。packed_active 仅在重装 YAML+SwitchActive 后到达。 */
export interface OntologyChangeProposal {
  approval_id: string
  target_kind: 'entity' | 'relation' | 'logic' | 'feature'
  target_ref: string
  domain_ref: string
  status: ProposalStatus
  summary: string
  created_at: string
  note?: string
}

// --- ONT §4.5: AI 辅助设计（G1，镜像 ontology-ai-design.html 既有契约） ---

/** 四类设计依据：资源多选 / 文档上传 / 现有本体引用 / 样例数据。 */
export interface DesignContext {
  resources: string[]
  documents: string[]
  ontology_refs: string[]
  sample_data?: string
}
export interface DesignSession {
  model_ref: string
  brief: string
  context: DesignContext
}
export type DesignProposalKind = 'entity' | 'relation' | 'feature' | 'logic'
/** 逐项 accept/reject；不直接改已发布定义。 */
export interface DesignProposal {
  id: string
  kind: DesignProposalKind
  summary: string
  accepted?: boolean
}
export interface DesignChangeSet {
  proposals: DesignProposal[]
}
