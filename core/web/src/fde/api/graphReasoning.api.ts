import { cognitiveFetch } from './cognitiveFetch'
import type { Asset as ObjectSetAsset } from './objectSets'

export type GraphReasoningMode = 'expand' | 'paths' | 'cycles' | 'penetrate' | 'simulate'
export type GraphDirection = 'both' | 'outbound' | 'inbound'

export interface GraphEntityTypeSummary {
  key: string
  label: string
  count: number
}

export interface GraphRelationTypeSummary {
  key: string
  label: string
  sourceTypes: string[]
  targetTypes: string[]
  count: number
  weightFields: string[]
}

export interface SkeletonPropertyMeta {
  key: string
  label: string
  type: string
  required: boolean
  numeric: boolean
  identity: boolean
  enum: string[]
}

export interface SkeletonFunctionMeta {
  id: string
  name: string
  version: string
  mode: string
  inputs: string[]
  output: string
  outputType: string
  formula: string
}

export interface SkeletonRuleMeta {
  id: string
  name: string
  version: string
  status: 'active' | 'draft' | string
  hostObject: string
  joinedRelations: string[]
  inputs: string[]
  severity: string
  actionRef: string
  expression: string
}

export interface SkeletonActionParamMeta {
  name: string
  label: string
  type: string
  required: boolean
  source?: string
}

export interface SkeletonActionMeta {
  id: string
  label: string
  description: string
  targetEntity: string
  requiresApproval: boolean
  preconditions: string[]
  parameters: SkeletonActionParamMeta[]
  sceneViewId?: string
}

export interface SkeletonInterfaceMeta {
  name: string
  label: string
  description: string
  implementers: string[]
  sharedProperties: SkeletonPropertyMeta[]
  count: number
}

export interface SkeletonEntityType {
  key: string
  label: string
  description: string
  count: number
  identityFields: string[]
  interfaces: string[]
  properties: SkeletonPropertyMeta[]
  boundFunctions: string[]
  boundRules: string[]
  boundActions: string[]
  sceneViewId?: string
}

export interface SkeletonRelationType {
  key: string
  label: string
  description: string
  sourceTypes: string[]
  targetTypes: string[]
  cardinality: string
  forwardLabel: string
  reverseLabel: string
  humanOnly: boolean
  count: number
  weightFields: string[]
  properties: SkeletonPropertyMeta[]
}

export interface OntologySkeleton {
  entityTypes: SkeletonEntityType[]
  interfaces: SkeletonInterfaceMeta[]
  relations: SkeletonRelationType[]
  functions: SkeletonFunctionMeta[]
  rules: SkeletonRuleMeta[]
  actions: SkeletonActionMeta[]
}

export interface NodeInterfaceProjection {
  interface: string
  label: string
  values: Record<string, unknown>
}

export interface NodeFunctionMetric {
  functionId: string
  name: string
  outputKey: string
  outputType: string
  state: 'computed' | 'missing_evidence' | string
  value?: unknown
  display: string
  formula: string
  inputs: Record<string, unknown>
}

export interface NodeRuleVerdict {
  ruleId: string
  name: string
  version: string
  state: 'violation' | 'pass' | 'missing_evidence' | 'inactive_draft' | string
  severity: string
  summary: string
  actionRef?: string
  expression: string
  inputs: Record<string, unknown>
}

export interface NodeActionCandidate {
  actionId: string
  label: string
  description: string
  requiresApproval: boolean
  ready: boolean
  triggerRuleId?: string
  reason: string
  suggestedParameters?: Record<string, unknown>
  sceneViewId?: string
}

export interface GraphNode {
  id: string
  entityType: string
  typeLabel?: string
  label: string
  hop?: number
  isSeed?: boolean
  properties: Record<string, unknown>
  riskStatus?: 'normal' | 'violation' | 'missing_evidence' | string
  primaryBadge?: string
  interfaces?: string[]
  interfaceProjections?: NodeInterfaceProjection[]
  functionMetrics?: NodeFunctionMetric[]
  ruleVerdicts?: NodeRuleVerdict[]
  candidateActions?: NodeActionCandidate[]
}

export interface RelationEvidence {
  evidence_id: string
  relation_id: string
  document_id: string
  source_id?: string
  locator: string
  verified: boolean
  sha256?: string
}

export interface GraphEdge {
  backingSources?: Array<{ contractId: string; sourceRelationId: string; targetRelationId: string }>
  evidence?: RelationEvidence[]
  evidenceMissing?: boolean
  id: string
  relationType: string
  label: string
  from: string
  to: string
  confidence?: number
  humanOnly?: boolean
  properties: Record<string, unknown>
}

export interface GraphData {
  nodes: GraphNode[]
  edges: GraphEdge[]
  truncated: boolean
}

export interface GraphNodePosition {
  x: number
  y: number
}

export interface GraphAnnotation {
  targetId: string
  targetKind: 'node' | 'edge'
  label: string
  tone?: 'info' | 'warn' | 'danger' | string
  updatedAt?: string
}

export interface GraphSavedScenario {
  canvasOnly?: boolean
  id: string
  name: string
  shockKind: 'collateral' | 'property' | 'contagion' | 'relation'
  preset?: string
  overrideValue?: number
  relationShock?: GraphRelationShockInput
  relationAnchorId?: string
  disabledEdgeIds?: string[]
  excludedBackingIds?: string[]
  entityId?: string
  objectSet?: {
    id: string
    revision: number
  }
  property?: string
  deltaPctBps?: number
  actionSimulation?: GraphActionSimulationInput
  maxHops: number
}

export interface GraphTemplateSpec {
  analysisPreset?: string
  rootEntityType?: string
  rootInterface?: string
  maxHops: number
  relations: string[]
  direction: GraphDirection
  boundFunctionIds?: string[]
  boundRuleIds?: string[]
  boundActionIds?: string[]
}

export interface GraphInstance {
  id: string
  revision: number
  name: string
  description?: string
  kind: 'instance' | 'template'
  shared: boolean
  mine: boolean
  nodeIds: string[]
  edgeIds: string[]
  positions?: Record<string, GraphNodePosition>
  annotations: GraphAnnotation[]
  scenarios: GraphSavedScenario[]
  template?: GraphTemplateSpec
  nodeCount: number
  edgeCount: number
  modelVersion: string
  updatedAt: string
}

export interface HydratedGraphResponse {
  instance: GraphInstance
  history: GraphInstance[]
  hydrated: GraphData
  staleNodeIds: string[]
  staleEdgeIds: string[]
  staleScenarioIds?: string[]
}

export interface GraphReasoningLabels {
  title?: string
  subtitle?: string
  unit?: string
  export?: string
  emptyIdle?: string
  emptyResult?: string
  pickHint?: string
  measured?: string
  unmeasured?: string
  minAmount?: string
  totalAmount?: string
  missingAmount?: string
  missingWeight?: string
  threshold?: string
  holder?: string
  direct?: string
  indirect?: string
  total?: string
  verification?: string
  paths?: string
  verifiedMatch?: string
  verifiedOnly?: string
  aboveThreshold?: string
  belowThreshold?: string
  noPath?: string
  sourceShockSummary?: string
  stageBaseline?: string
  stageShocked?: string
  stageRemediated?: string
  cycleBanner?: string
  idleBanner?: string
  propertyShock?: string
  propertyLabel?: string
  deltaLabel?: string
  sourceLabel?: string
  setSourceLabel?: string
  hopsLabel?: string
  facilityLabel?: string
  collateralLabel?: string
  ratioLabel?: string
  noFacilityLabel?: string
}

export type GraphPlacement = 'toolbar' | 'more' | 'object_menu' | 'inspector' | 'scenario' | 'subgraph'
export type GraphParameter = 'max_hops' | 'threshold_bps' | 'relations'

export interface GraphReasoningPreset {
  allowCopilot?: boolean
  disabled?: boolean
  presentation?: { placements: GraphPlacement[]; order?: number }
  lockedParameters?: GraphParameter[]
  id: string
  label: string
  algorithm: GraphReasoningMode
  description?: string
  direction?: GraphDirection
  relations?: string[]
  relationMode?: 'all' | 'exclusive' | string
  maxHops?: number
  targetTypes?: string[]
  variants?: { id: string; label: string; relations?: string[] }[]
  weightFields?: string[]
  weightBasisBps?: number
  thresholdBps?: number
  amountFields?: string[]
  cycleRelation?: string
  scenarios?: {
    id: string
    label: string
    description?: string
    shock?: { property?: string; deltaPctBps?: number }
  }[]
  finance?: {
    exposureEntity: string
    exposureProperty: string
    mitigationRelation: string
    mitigantEntity: string
    mitigantValueProperty: string
    mitigantCapProperty?: string
    defaultCapBps?: number
    warnBps?: number
    breachBps?: number
    ratioFunction?: string
    ratioRule?: string
    limitFunction?: string
  }
  verification?: {
    relation: string
    basisField?: string
    detailField?: string
    basisLabels?: Record<string, string>
    defaultBasis?: string
  }
  labels?: GraphReasoningLabels
}

export interface GraphSkill {
  skillVersion?: string
  functionId?: string
  functionVersion?: string
  id: string
  mode: Exclude<GraphReasoningMode, 'simulate'> | 'explain_rule' | 'verify_link'
  label: string
  hint: string
  preset?: string
}

export interface GraphOverview {
  skills?: GraphSkill[]
  domain: string
  domainLabel?: string
  modelVersion: string
  base: string
  sample: boolean
  canWriteSets: boolean
  canWriteGraphs: boolean
  entityTypes: GraphEntityTypeSummary[]
  relationTypes: GraphRelationTypeSummary[]
  reasoningPresets?: GraphReasoningPreset[]
  skeleton?: OntologySkeleton
  objectSets: ObjectSetAsset[]
  graphs: GraphInstance[]
  seedNodes: GraphNode[]
  initialGraph: GraphData
}

export interface GraphPathResult {
  hops: number
  nodeIds: string[]
  edgeIds: string[]
  summary: string
}

export interface GraphCycleResult {
  length: number
  nodeIds: string[]
  edgeIds: string[]
  relations: string[]
  minAmountFen: number
  totalAmountFen: number
  riskLevel: string
  summary: string
}

export interface GraphPenetrationPath {
  nodeIds: string[]
  edgeIds: string[]
  stepWeightsBps: number[]
  effectiveBps: number
  formula: string
}

export interface GraphPenetrationHolder {
  holderId: string
  holderLabel: string
  holderType: string
  directBps: number
  indirectBps: number
  totalBps: number
  exceedsControlThreshold: boolean
  humanControlVerified?: boolean
  humanControlBasis?: string
  verificationState?:
    | 'incomplete'
    | 'verified_match'
    | 'verified_human_only'
    | 'unverified_candidate'
    | 'below_threshold'
    | string
  paths: GraphPenetrationPath[]
}

export interface GraphPenetrationReport {
  targetId: string
  targetLabel: string
  thresholdBps: number
  holders: GraphPenetrationHolder[]
}

interface NumericEdit {
  property: string
  expectedValue?: number
  deltaPctBps?: number
  overrideValue?: number
}

export interface GraphShockInput extends NumericEdit {
  entityId: string
}

export interface GraphRelationShockInput extends NumericEdit {
  edgeId?: string
  contractId?: string
}

export interface GraphActionSimulationInput {
  actionId: string
  targetId: string
  parameters?: Record<string, unknown>
}

export interface GraphFacilityImpact {
  facilityId: string
  facilityLabel: string
  exposureAmountFen: number
  shockedExposureFen?: number
  afterExposureFen?: number
  beforeCollateralFen: number
  shockedCollateralFen?: number
  afterCollateralFen: number
  beforeEffectiveLimitFen?: number
  shockedEffectiveLimitFen?: number
  effectiveLimitFen?: number
  beforeShortfallFen?: number
  shockedShortfallFen?: number
  afterShortfallFen?: number
  beforeLtvBps: number
  shockedLtvBps?: number
  afterLtvBps: number
  beforeState: string
  shockedState?: string
  afterState: string
  ruleId?: string
  ruleSeverity?: string
}

export interface GraphContagionNodeImpact {
  nodeId: string
  label: string
  entityType: string
  hop: number
  severity: string
  reason: string
  viaPath: string[]
  atRiskExposureFen: number
}

export interface GraphRuleTransition {
  nodeId: string
  nodeLabel: string
  entityType: string
  ruleId: string
  ruleName: string
  severity: string
  beforeState: string
  shockedState?: string
  afterState: string
  changed: boolean
  resolvedByAction: boolean
  summary: string
}

export interface GraphActionProposal {
  actionId: string
  label: string
  description: string
  targetId: string
  targetLabel: string
  targetEntity: string
  requiresApproval: boolean
  triggerRuleId?: string
  suggestedParameters: Record<string, unknown>
  effectPreview: string
  simulated: boolean
  resolvedViolation: boolean
  sceneViewId?: string
}

export interface GraphDerivationStep {
  id: string
  key: { site: string; operator_id: string; target_id: string; item?: string; relation_ids?: string[]; contract_ids?: string[] }
  version: string
  status: 'evaluated' | 'missing_input' | 'short_circuited' | 'unevaluated'
  reason?: string
  inputs?: Record<string, { type: string; value: string; source?: string; from?: {step_id: string; port: string} }>
  outputs?: Record<string, { type: string; value: string }>
  evidence_ids?: string[]
}

export interface GraphScenarioChange {
  key: GraphDerivationStep['key']
  port: string
  before: { type: string; value: string }
  after: { type: string; value: string }
}

export interface GraphSimulationStageSnapshot {
  state: 'evaluated' | 'unevaluated'
  changes?: GraphScenarioChange[]
  derivation?: { run_id: string; as_of: string; steps: GraphDerivationStep[] }
  stage: 'baseline' | 'shocked' | 'remediated' | string
  label: string
  applied: boolean
  cycleAmplified?: boolean
  cycleCount?: number
  applicableFacilityCount: number
  atRiskExposureFen: number
  totalCollateralFen: number
  totalShortfallFen: number
  aggregateLtvBps: number
  facilityBreachCount: number
  ruleViolationCount: number
}

export interface GraphSimulationReport {
  state: 'evaluated' | 'unevaluated'
  readOnly: boolean
  shockSummary: string
  actionSummary?: string
  totalAtRiskExposureFen: number
  impactedCount: number
  cycleAmplified: boolean
  stages?: GraphSimulationStageSnapshot[]
  facilityImpacts: GraphFacilityImpact[]
  impactedNodes: GraphContagionNodeImpact[]
  impactedByType: Record<string, string[]>
  ruleTransitions?: GraphRuleTransition[]
  actionProposals?: GraphActionProposal[]
}

export interface GraphQueryRequest {
  as_of?: string
  anchorId?: string
  mode: GraphReasoningMode
  preset?: string
  seedIds?: string[]
  scopeNodeIds?: string[]
  objectSet?: {
    id: string
    revision: number
  }
  sourceId?: string
  targetId?: string
  relations?: string[]
  direction?: GraphDirection
  maxHops?: number
  weightField?: string
  thresholdBps?: number
  shock?: GraphShockInput
  relationShock?: GraphRelationShockInput
  disabledEdgeIds?: string[]
  excludedBackingIds?: string[]
  actionSimulation?: GraphActionSimulationInput
}

export interface GraphQueryResponse {
  dependencyIncomplete?: boolean
  displayTruncated?: boolean
  as_of?: string
  baseline?: { snapshotId: string }
  functionRun?: {
    id: string
    version: string
    runId: string
    requestHash: string
    domain: string
    modelVersion: string
  }
  mode: GraphReasoningMode
  graph: GraphData
  paths: GraphPathResult[]
  cycles: GraphCycleResult[]
  penetration?: GraphPenetrationReport
  simulation?: GraphSimulationReport
  truncated: boolean
  warnings: string[]
}

export class GraphReasoningError extends Error {
  status: number
  code?: string

  constructor(message: string, status: number, code?: string) {
    super(message)
    this.name = 'GraphReasoningError'
    this.status = status
    this.code = code
  }
}

async function parseGraphJson<T>(res: Response, fallbackMsg: string): Promise<T> {
  const text = await res.text()
  let payload: Record<string, unknown> = {}
  if (text) {
    try {
      payload = JSON.parse(text) as Record<string, unknown>
    } catch {
      if (!res.ok) {
        throw new GraphReasoningError(text || fallbackMsg, res.status)
      }
    }
  }
  if (!res.ok) {
    const msg =
      (typeof payload.message === 'string' && payload.message) ||
      (typeof payload.error === 'string' && payload.error) ||
      fallbackMsg
    const code = typeof payload.code === 'string' ? payload.code : undefined
    throw new GraphReasoningError(msg, res.status, code)
  }
  return payload as unknown as T
}

export async function graphOverview(signal?: AbortSignal): Promise<GraphOverview> {
  const res = await cognitiveFetch('/api/cognitive/graph-reasoning/overview', {
    method: 'GET',
    signal
  })
  return parseGraphJson<GraphOverview>(res, '无法加载关系探索总览')
}

export interface GraphScenarioInputs {
  propertyHint?: string
  backingObjects?: Record<string, GraphNode>
  relationProperties?: Record<string, SkeletonPropertyMeta[]>
  as_of: string
  modelVersion: string
  node: GraphNode
  properties: SkeletonPropertyMeta[]
  graph: GraphData
}

export async function graphScenarioInputs(
  id: string, entityType: string, preset: string, scope: string[] | undefined,
  asOf: string | undefined, signal: AbortSignal
): Promise<GraphScenarioInputs> {
  const params = new URLSearchParams({ id, preset })
  if (entityType) params.set('entityType', entityType)
  if (asOf) params.set('as_of', asOf)
  for (const nodeId of scope ?? []) params.append('scopeNodeId', nodeId)
  const res = await cognitiveFetch(`/api/cognitive/graph-reasoning/scenario-inputs?${params}`, { signal })
  return parseGraphJson<GraphScenarioInputs>(res, '无法读取可推演的属性和关系')
}

export async function graphNeighborhood(id: string, entityType: string, signal: AbortSignal): Promise<GraphData> {
  const params = new URLSearchParams({ id, entityType })
  const res = await cognitiveFetch(`/api/cognitive/graph-reasoning/neighborhood?${params}`, { method: 'GET', signal })
  return parseGraphJson<GraphData>(res, '无法读取对象的直接关联')
}

export async function graphQuery(body: GraphQueryRequest, signal?: AbortSignal): Promise<GraphQueryResponse> {
  const res = await cognitiveFetch('/api/cognitive/graph-reasoning/query', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
    signal
  })
  return parseGraphJson<GraphQueryResponse>(res, '关系探索执行失败')
}

export async function relationEvidence(ids: string[], version: string, at: string | undefined, signal: AbortSignal) {
  const res = await cognitiveFetch('/api/cognitive/oag/query', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      release_ref: version,
      query_type: 'evidence_lookup',
      target: { relation_ids: ids },
      constraints: { as_of: at, limit: ids.length }
    }),
    signal
  })
  const { result } = await parseGraphJson<{ result: {
    relations?: { relation_id: string; evidence_missing?: boolean }[]
    evidence?: RelationEvidence[]
  } }>(res, '无法核对关系依据')
  return result
}

export async function previewGraphTemplate(template: GraphReasoningPreset, targetId: string) {
  const res = await cognitiveFetch('/api/cognitive/graph-reasoning/preview', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ template, targetId })
  })
  return parseGraphJson<GraphQueryResponse>(res, '试运行失败')
}

export async function graphHydrate(
  id: string,
  options?: { revision?: number; rootId?: string },
  signal?: AbortSignal
): Promise<HydratedGraphResponse> {
  const params = new URLSearchParams({ id })
  if (options?.revision && options.revision > 0) {
    params.set('revision', String(options.revision))
  }
  if (options?.rootId?.trim()) {
    params.set('rootId', options.rootId.trim())
  }
  const res = await cognitiveFetch(`/api/cognitive/graph-reasoning/graphs?${params.toString()}`, {
    method: 'GET',
    signal
  })
  return parseGraphJson<HydratedGraphResponse>(res, '无法加载子图实例')
}

export async function graphSave(
  action: 'save' | 'archive',
  graph: Partial<GraphInstance> & { name: string },
  signal?: AbortSignal
): Promise<GraphInstance> {
  const res = await cognitiveFetch('/api/cognitive/graph-reasoning/graphs', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ action, graph }),
    signal
  })
  return parseGraphJson<GraphInstance>(res, action === 'archive' ? '归档子图失败' : '保存子图失败')
}

export async function graphSearchNodes(
  q = '',
  entityType = '',
  interfaceName = '',
  signal?: AbortSignal
): Promise<{ nodes: GraphNode[] }> {
  const params = new URLSearchParams()
  if (q.trim()) params.set('q', q.trim())
  if (entityType.trim()) params.set('entityType', entityType.trim())
  if (interfaceName.trim()) params.set('interface', interfaceName.trim())
  const suffix = params.toString() ? `?${params.toString()}` : ''
  const res = await cognitiveFetch(`/api/cognitive/graph-reasoning/nodes${suffix}`, {
    method: 'GET',
    signal
  })
  return parseGraphJson<{ nodes: GraphNode[] }>(res, '检索本体实体失败')
}

const domainEnumValueLabels: Record<string, string> = {
  industrial_plant: '工业厂房',
  commercial_realty: '商业用房',
  residential: '住宅房产',
  land_use_right: '国有建设用地使用权',
  deposit_receipt: '存单质押',
  receivable_pledge: '应收账款质押',
  equipment: '机器设备',
  apply_this_case: '本笔授信申请',
  our_bank_existing: '本行存续授信',
  other_bank_existing: '他行存续债务',
  direct_debt_lease: '直融及融资租赁',
  state_owned: '国有企业',
  private: '民营企业',
  foreign: '外资企业',
  other: '其他主体',
  manufacturing: '先进制造业',
  sci_tech: '科创专精特新',
  trading: '商贸流通',
  project_loan: '项目融资',
  gov_platform: '政信园区平台',
  sales: '销售合同',
  procurement: '采购合同',
  epc_construction: '工程总承包合同',
  supplement: '补充协议',
  joint_liability: '连带责任保证',
  general_guarantee: '一般保证',
  mortgage: '不动产抵押',
  pledge: '权利质押',
  equity_and_voting: '股权与表决权实控',
  agreement: '一致行动协议实控',
  board_majority: '董事会多数席位控制'
}

export function formatBps(bps: number | undefined | null): string {
  if (bps === undefined || bps === null || !Number.isFinite(bps)) return '—'
  const sign = bps < 0 ? '-' : ''
  const abs = Math.round(Math.abs(bps))
  const whole = Math.floor(abs / 100)
  const frac = String(abs % 100).padStart(2, '0')
  return `${sign}${whole}.${frac}%`
}

export function formatFenToWan(fen: number | undefined | null): string {
  if (fen === undefined || fen === null || !Number.isFinite(fen)) return '—'
  const sign = fen < 0 ? '-' : ''
  const abs = Math.round(Math.abs(fen))
  const wanCents = Math.round(abs / 10000)
  const whole = Math.floor(wanCents / 100).toLocaleString('zh-CN')
  const frac = String(wanCents % 100).padStart(2, '0')
  return `${sign}${whole}.${frac} 万元`
}

export function formatGraphValue(key: string, val: unknown, propType?: string): string {
  if (val === undefined || val === null || val === '') return '—'
  if (typeof val === 'boolean') return val ? '是' : '否'
  if (typeof val === 'number') {
    if (propType === 'money_fen' || propType === 'MoneyAmountFen' || key.endsWith('_fen') || key.endsWith('Fen')) {
      return formatFenToWan(val)
    }
    if (propType === 'rate_bps' || propType === 'BasisPointRate' || key.endsWith('_bps') || key.endsWith('Bps')) {
      return formatBps(val)
    }
    return val.toLocaleString('zh-CN')
  }
  if (typeof val === 'string') {
    return domainEnumValueLabels[val] || val
  }
  if (typeof val === 'object') {
    try {
      return JSON.stringify(val)
    } catch {
      return String(val)
    }
  }
  return String(val)
}
