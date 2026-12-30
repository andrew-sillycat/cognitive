import { cognitiveFetch } from './cognitiveFetch'

export interface SceneField {
  path: string
  label: string
  type: string
  required: boolean
  group?: string
}

export interface QueueSpec {
  columns: string[]
  controls?: string[]
  sort_field?: string
  sort_dir?: 'asc' | 'desc'
}

export interface LinkSectionSpec {
  id: string
  label: string
  relation: string
  direction: 'forward' | 'inverse'
  target_entity: string
  fields: string[]
  aggregate?: 'none'
}

export interface PerspectiveSpec {
  id: string
  name: string
  fact_lens?: 'current' | 'as_published' | 'as_of'
  fields: string[]
  links?: LinkSectionSpec[]
}

export interface CheckSpec {
  id: string
  label: string
  kind: 'builtin' | 'rule' | 'function'
  ref: string
  inputs?: Record<string, string>
  threshold_bps?: number
}

export interface EntityRelationOption {
  relation: string
  label: string
  direction: 'forward' | 'inverse'
  target_entity: string
  target_label?: string
}

export interface CheckOption {
  id?: string
  kind: 'builtin' | 'rule' | 'function'
  ref: string
  label: string
  version?: string
  inputs?: string[]
  description?: string
  required_fields?: string[]
  host_entity?: string
  joined_relations?: string[]
  formula?: string
}

export interface ActionParameterOption {
  name: string
  label?: string
  type: string
  required: boolean
}

export interface ActionOption {
  id: string
  name?: string
  label?: string
  description?: string
  requires_approval: boolean
  parameters: ActionParameterOption[]
  gate_refs?: string[]
  required_fields?: string[]
  touched_fields?: string[]
}

export interface SceneEntityMeta {
  key: string
  label: string
  fields: SceneField[]
  relations?: EntityRelationOption[]
  available_checks?: CheckOption[]
  available_actions?: ActionOption[]
}

export interface SolutionViewDiagnostic {
  id: string
  name: string
  solution_ref: string
  version: string
  file_path?: string
  primary_object: string
  perspective_count: number
  controls: string[]
  status: 'compiled' | 'domain_mismatch' | 'needs_relation_binding' | string
  diagnostics: string[]
}

export type SceneSource = 'sample' | 'instances'
export type SceneSourceKind = 'sample' | 'synthetic_seed' | 'tenant_instances'

export interface SceneView {
  id: string
  name: string
  entity: string
  fields: string[]
  revision: number
  published_revision: number
  published_fields?: string[]
  published_name?: string
  source?: SceneSource
  published_source?: SceneSource
  queue?: QueueSpec
  published_queue?: QueueSpec
  perspectives?: PerspectiveSpec[]
  published_perspectives?: PerspectiveSpec[]
  checks?: CheckSpec[]
  published_checks?: CheckSpec[]
  actions?: string[]
  published_actions?: string[]
}

export interface SceneCatalog {
  base: string
  domain: string
  version: string
  can_write: boolean
  can_execute_actions?: boolean
  entities: SceneEntityMeta[]
  views: SceneView[]
  solution_views?: SolutionViewDiagnostic[]
  changed_id?: string
}

export interface EvidenceAnchor {
  code?: string
  title?: string
  page?: number
  locator?: string
  quote?: string
  accessible: boolean
}

export interface SceneRecord {
  cases?: { id: string; title: string; status: string }[]
  id: string
  label: string
  values: Record<string, string | number | boolean | null>
  evidence: Record<string, string>
  evidence_anchors?: Record<string, EvidenceAnchor>
}

export interface LinkedSectionData {
  id: string
  label: string
  relation: string
  direction: 'forward' | 'inverse' | string
  target_entity: string
  aggregate?: string
  records: SceneRecord[]
  count: number
  truncated?: boolean
}

export interface CheckResult {
  id: string
  label: string
  kind: string
  ref: string
  state: 'pass' | 'warn' | 'blocked_missing_evidence'
  badge: string
  formula_display?: string
  summary: string
  inputs_snapshot?: Record<string, unknown>
}

export interface SceneRecordsPage {
  sample: boolean
  source_kind?: SceneSourceKind
  records: SceneRecord[]
  next_page_token?: string
  has_more?: boolean
  total_loaded?: number
}

export interface SceneRecordDetail {
  record: SceneRecord
  source_kind?: SceneSourceKind
  linked: Record<string, LinkedSectionData>
  check_results: CheckResult[]
}

export interface PublishedSceneEnvelope {
  base: string
  domain?: string
  version?: string
  view: SceneView
  entity?: SceneEntityMeta
  entities?: SceneEntityMeta[]
  related_entities?: Record<string, SceneEntityMeta>
  can_execute_actions?: boolean
}

export interface SceneActionEdit {
  property: string
  before?: unknown
  value: unknown
}

export interface SceneRuleVerdict {
  ruleId: string
  version?: string
  matched: boolean
  expect?: boolean
}

export interface SceneActionValidationResult {
  caseId?: string
  actionId: string
  valid: boolean
  violations: string[]
  plannedEdits: SceneActionEdit[]
  requiresApproval: boolean
  ruleRuns?: SceneRuleVerdict[]
  preflightToken?: string
  expiresAt?: string
}

export interface SceneActionApplyResult {
  caseId?: string
  actionId: string
  status: 'PENDING_APPROVAL' | 'COMPLETED' | 'REJECTED' | 'FAILED' | 'IN_FLIGHT' | string
  requestKey?: string
  idempotencyKey?: string
  proposalId?: string
  valid: boolean
  violations?: string[]
  plannedEdits?: SceneActionEdit[]
  requiresApproval?: boolean
}

export type ViewAction = 'save' | 'publish' | 'delete'

export interface ViewDraft {
  id: string
  name: string
  entity: string
  fields: string[]
  revision: number
  source?: SceneSource
  queue?: QueueSpec
  perspectives?: PerspectiveSpec[]
  checks?: CheckSpec[]
  actions?: string[]
}

export class SceneError extends Error {
  constructor(readonly status: number, message: string, readonly code?: string) {
    super(message)
  }
}

const root = '/api/cognitive/scene-views'

async function request(
  path: string,
  signal: AbortSignal,
  init?: { method?: string; body?: object; headers?: Record<string, string> }
) {
  const response = await cognitiveFetch(root + path, {
    signal,
    cache: 'no-store',
    ...(init?.method ? { method: init.method } : init?.body ? { method: 'POST' } : {}),
    headers: {
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init?.headers ?? {})
    },
    ...(init?.body ? { body: JSON.stringify(init.body) } : {})
  })
  const data = await response.json().catch(() => null)
  if (!response.ok || !data) {
    throw new SceneError(response.status, data?.message || '未能读取场景视图，请刷新重试。', data?.code)
  }
  return data
}

export async function sceneCatalog(
  signal: AbortSignal,
  change?: ViewDraft & { action: ViewAction; base: string }
): Promise<SceneCatalog> {
  const data = await request('', signal, change ? { body: change } : undefined)
  if (!data.base || !Array.isArray(data.views) || !Array.isArray(data.entities)) {
    throw new Error('视图目录响应不完整。')
  }
  return data
}

export interface SceneRecordsQuery {
  setId?: string
  setRevision?: number
  q?: string
  limit?: number
  pageToken?: string
  controls?: Record<string, string>
}

export async function sceneRecords(
  signal: AbortSignal,
  base: string,
  view: Pick<SceneView, 'id' | 'published_revision'> & { revision?: number },
  options?: SceneRecordsQuery
): Promise<SceneRecordsPage> {
  const rev = view.published_revision || view.revision || 0
  const query = new URLSearchParams({ base, revision: String(rev) })
  if (options?.setId !== undefined) {
    query.set('setId', options.setId)
    query.set('setRevision', String(options.setRevision))
  }
  if (options?.q?.trim()) query.set('q', options.q.trim())
  if (options?.limit) query.set('limit', String(options.limit))
  if (options?.pageToken) query.set('pageToken', options.pageToken)
  if (options?.controls) {
    for (const [key, value] of Object.entries(options.controls)) {
      if (value) query.set('ctrl.' + key, value)
    }
  }
  const data = await request('/' + encodeURIComponent(view.id) + '/records?' + query, signal)
  if (!Array.isArray(data.records)) throw new Error('视图记录响应不完整。')
  return data
}

export async function scenePublishedView(
  signal: AbortSignal,
  viewId: string,
  base: string,
  revision: number
): Promise<PublishedSceneEnvelope> {
  const query = new URLSearchParams({ base, revision: String(revision) })
  const data = await request('/' + encodeURIComponent(viewId) + '/published?' + query, signal)
  if (!data?.view?.id) throw new Error('已发布视图定义响应不完整。')
  return data
}

export async function sceneRecordDetail(
  signal: AbortSignal,
  base: string,
  viewId: string,
  revision: number,
  recordId: string,
  fallbackRecord?: SceneRecord
): Promise<SceneRecordDetail> {
  const query = new URLSearchParams({ base, revision: String(revision) })
  const data = await request(
    '/' + encodeURIComponent(viewId) + '/records/' + encodeURIComponent(recordId) + '?' + query,
    signal
  )
  if (!data?.record?.id) {
    if (fallbackRecord) {
      return {
        record: { ...fallbackRecord, evidence: fallbackRecord.evidence ?? {} },
        linked: {},
        check_results: []
      }
    }
    throw new Error('记录详情响应不完整。')
  }
  return {
    record: { ...data.record, evidence: data.record.evidence ?? {} },
    source_kind: data.source_kind,
    linked: data.linked ?? {},
    check_results: Array.isArray(data.check_results) ? data.check_results : []
  }
}

export async function sceneValidateAction(
  signal: AbortSignal,
  viewId: string,
  recordId: string,
  actionId: string,
  base: string,
  revision: number,
  parameters: Record<string, unknown>,
  caseId?: string
): Promise<SceneActionValidationResult> {
  const query = new URLSearchParams({ base, revision: String(revision) })
  return request(
    `/${encodeURIComponent(viewId)}/records/${encodeURIComponent(recordId)}/actions/${encodeURIComponent(actionId)}/validate?${query}`,
    signal,
    { method: 'POST', body: { parameters, caseId } }
  )
}

export async function sceneApplyAction(
  signal: AbortSignal,
  viewId: string,
  recordId: string,
  actionId: string,
  base: string,
  revision: number,
  parameters: Record<string, unknown>,
  preflightToken: string,
  idempotencyKey: string,
  caseId?: string
): Promise<SceneActionApplyResult> {
  const query = new URLSearchParams({ base, revision: String(revision) })
  return request(
    `/${encodeURIComponent(viewId)}/records/${encodeURIComponent(recordId)}/actions/${encodeURIComponent(actionId)}/apply?${query}`,
    signal,
    {
      method: 'POST',
      headers: { 'Idempotency-Key': idempotencyKey },
      body: { parameters, preflightToken, caseId }
    }
  )
}

export async function sceneActionRequestStatus(
  signal: AbortSignal,
  viewId: string,
  requestKey: string,
  base: string,
  revision: number
): Promise<SceneActionApplyResult> {
  const query = new URLSearchParams({ base, revision: String(revision) })
  return request(
    `/${encodeURIComponent(viewId)}/action-requests/${encodeURIComponent(requestKey)}?${query}`,
    signal
  )
}

export function effectivePerspectives(view?: SceneView, usePublished = true): PerspectiveSpec[] {
  if (!view) return []
  const list = usePublished && view.published_revision
    ? view.published_perspectives
    : view.perspectives
  if (list?.length) return list
  const fallbackFields = usePublished && view.published_revision
    ? view.published_fields ?? view.fields
    : view.fields
  return [{
    id: 'overview',
    name: '概览',
    fact_lens: 'current',
    fields: fallbackFields ?? [],
    links: []
  }]
}

export function parseFallbackAnchor(raw?: string): EvidenceAnchor | undefined {
  if (!raw) return undefined
  const parts = raw.split('·').map(s => s.trim()).filter(Boolean)
  const code = parts[0] && /^[A-Za-z0-9_-]{1,16}$/.test(parts[0]) ? parts[0] : undefined
  const rest = code ? parts.slice(1).join(' · ') : raw
  const pageMatch = rest.match(/(\d+)\s*页/)
  return {
    code,
    title: rest || raw,
    page: pageMatch ? Number(pageMatch[1]) : undefined,
    accessible: false
  }
}
