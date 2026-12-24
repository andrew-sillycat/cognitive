import { cognitiveFetch } from './cognitiveFetch'
import { groupQuery, groupScope, type GroupScope } from './groups.api'

export type OSDKPermission =
  | 'objects:read'
  | 'evidence:read'
  | 'queries:execute'
  | 'rules:evaluate'
  | 'actions:validate'
  | 'actions:execute'
  | 'mcp:connect'

export interface OSDKCatalogProperty {
  key: string
  name: string
  type: string
  required?: boolean
}

export interface OSDKCatalogObjectType {
  key: string
  name: string
  primaryKey: string
  properties: OSDKCatalogProperty[]
}

export interface OSDKCatalogLinkType {
  key: string
  name: string
  sourceTypes: string[]
  targetTypes: string[]
  cardinality: string
  forwardApi?: string
  reverseApi?: string
}

export interface OSDKCatalogInterface {
  key: string
  name: string
  sharedProperties: string[]
  implementations: string[]
}

export interface OSDKCatalogActionRuleGate {
  ruleId: string
  expect: boolean
}

export interface OSDKCatalogActionType {
  id: string
  name: string
  targetEntity: string
  requiresApproval: boolean
  parameters: Array<{ name: string; type: string; required?: boolean }>
  ruleGates: OSDKCatalogActionRuleGate[]
  requiredLinks?: string[]
  requiredObjects?: string[]
}

export interface OSDKCatalogFunction {
  id: string
  version: string
  revision: number
  apiName: string
  displayName: string
  category?: string
  ready: boolean
  inputs: Array<{ name: string; type: string }>
  outputType: string
}

export interface OSDKCatalogRule {
  id: string
  activeVersion: string
  name: string
  hostEntity?: string
  category?: string
}

export interface OSDKCatalog {
  ontologyDomain: string
  modelVersion: string
  objectTypes: OSDKCatalogObjectType[]
  linkTypes: OSDKCatalogLinkType[]
  interfaces: OSDKCatalogInterface[]
  actionTypes: OSDKCatalogActionType[]
  functions: OSDKCatalogFunction[]
  rules: OSDKCatalogRule[]
}

export interface OSDKScopedFunctionRef {
  id: string
  version: string
  revision: number
}

export interface OSDKScopedRuleRef {
  id: string
  version: string
}

export interface OSDKExecutionPolicy {
  allowActionExecution: boolean
  executableActions: string[]
}

export interface OSDKApplication {
  appId: string
  name: string
  packageName: string
  description: string
  ontologyDomain: string
  scopedObjectTypes: string[]
  scopedLinkTypes: string[]
  scopedInterfaces: string[]
  scopedActionTypes: string[]
  scopedFunctions: OSDKScopedFunctionRef[]
  scopedRules: OSDKScopedRuleRef[]
  mcpEnabled: boolean
  executionPolicy: OSDKExecutionPolicy
  status: 'active' | 'disabled' | string
  revision: number
  contractHash: string
  staleWarnings?: string[]
  mcpToolNames?: string[]
  createdBy?: string
  createdAt?: string
  updatedBy?: string
  updatedAt?: string
}

export interface OSDKApplicationCreateInput {
  name: string
  packageName: string
  description?: string
  scopedObjectTypes?: string[]
  scopedLinkTypes?: string[]
  scopedInterfaces?: string[]
  scopedActionTypes?: string[]
  scopedFunctions?: OSDKScopedFunctionRef[]
  scopedRules?: OSDKScopedRuleRef[]
  mcpEnabled?: boolean
  executionPolicy?: OSDKExecutionPolicy
}

export interface OSDKApplicationUpdateInput extends OSDKApplicationCreateInput {
  revision: number
  status?: 'active' | 'disabled' | string
}

export interface OSDKCredential {
  credentialId: string
  appId: string
  name: string
  permissions: OSDKPermission[]
  subject?: string
  createdBy?: string
  createdAt: string
  expiresAt: string
  lastUsedAt?: string
  revokedAt?: string
  revokedBy?: string
}

export interface OSDKCredentialIssued {
  credential: OSDKCredential
  token: string
}

export interface OSDKTypeScriptArtifact {
  filename: string
  packageJson: string
  indexDts: string
  indexTs: string
  sha256: string
  contractHash: string
}

export interface OSDKDocOperation {
  id: string
  category: 'object' | 'link' | 'interface' | 'function' | 'rule' | 'action' | string
  title: string
  method: string
  path: string
  typescriptSnippet: string
  pythonSnippet: string
  curlSnippet: string
  notes?: string[]
}

export interface OSDKMCPToolDoc {
  name: string
  category: string
  description: string
  readOnly: boolean
}

export interface OSDKDocsArtifact {
  appId: string
  packageName: string
  ontologyDomain: string
  contractHash: string
  mcpEndpoint: string
  mcpTools: OSDKMCPToolDoc[]
  operations: OSDKDocOperation[]
}

export type OSDKPreviewKind =
  | 'list_objects'
  | 'get_object'
  | 'traverse_link'
  | 'execute_query'
  | 'evaluate_rule'
  | 'validate_action'

export interface OSDKPreviewRequest {
  kind: OSDKPreviewKind
  objectType?: string
  primaryKey?: string
  linkName?: string
  pageSize?: number
  apiName?: string
  ruleId?: string
  actionId?: string
  parameters?: Record<string, unknown>
}

export class OSDKApiError extends Error {
  status: number
  errorCode: string
  missingDependencies: string[]

  constructor(status: number, message: string, errorCode = '', missingDependencies: string[] = []) {
    super(message)
    this.name = 'OSDKApiError'
    this.status = status
    this.errorCode = errorCode
    this.missingDependencies = missingDependencies
  }
}

export function resolveOSDKScope(query: Record<string, unknown>): GroupScope {
  return groupScope(query)
}

async function osdkRequest<T>(
  path: string,
  options: { method?: string; body?: unknown; signal?: AbortSignal } = {}
): Promise<T> {
  const { method = 'GET', body, signal } = options
  const response = await cognitiveFetch(path, {
    method,
    signal,
    headers: {
      Accept: 'application/json',
      ...(body !== undefined ? { 'Content-Type': 'application/json' } : {})
    },
    ...(body !== undefined ? { body: JSON.stringify(body) } : {})
  })

  if (!response.ok) {
    const raw = await response.text()
    let msg = raw || `请求失败 (${response.status})`
    let code = ''
    let deps: string[] = []
    try {
      const parsed = JSON.parse(raw) as {
        message?: string
        error?: string
        errorCode?: string
        missingDependencies?: string[]
      }
      msg = parsed.message || parsed.error || msg
      code = parsed.errorCode || ''
      if (Array.isArray(parsed.missingDependencies)) {
        deps = parsed.missingDependencies.map(String)
      }
    } catch {
      // Plain text error body
    }
    throw new OSDKApiError(response.status, msg, code, deps)
  }

  if (response.status === 204) return undefined as T
  return (await response.json()) as T
}

const BASE = '/api/cognitive/osdk'

export function fetchOSDKCatalog(scope: GroupScope, signal?: AbortSignal): Promise<OSDKCatalog> {
  return osdkRequest<OSDKCatalog>(`${BASE}/catalog?${groupQuery(scope)}`, { signal })
}

export function listOSDKApps(scope: GroupScope, signal?: AbortSignal): Promise<{ apps: OSDKApplication[] }> {
  return osdkRequest<{ apps: OSDKApplication[] }>(`${BASE}/apps?${groupQuery(scope)}`, { signal })
}

export function getOSDKApp(scope: GroupScope, appId: string, signal?: AbortSignal): Promise<OSDKApplication> {
  return osdkRequest<OSDKApplication>(`${BASE}/apps/${encodeURIComponent(appId)}?${groupQuery(scope)}`, { signal })
}

export function createOSDKApp(scope: GroupScope, input: OSDKApplicationCreateInput): Promise<OSDKApplication> {
  return osdkRequest<OSDKApplication>(`${BASE}/apps?${groupQuery(scope)}`, { method: 'POST', body: input })
}

export function updateOSDKApp(
  scope: GroupScope,
  appId: string,
  input: OSDKApplicationUpdateInput
): Promise<OSDKApplication> {
  return osdkRequest<OSDKApplication>(`${BASE}/apps/${encodeURIComponent(appId)}?${groupQuery(scope)}`, {
    method: 'PUT',
    body: input
  })
}

export function deleteOSDKApp(scope: GroupScope, appId: string): Promise<{ ok: boolean }> {
  return osdkRequest<{ ok: boolean }>(`${BASE}/apps/${encodeURIComponent(appId)}?${groupQuery(scope)}`, {
    method: 'DELETE'
  })
}

export function listOSDKCredentials(
  scope: GroupScope,
  appId: string,
  signal?: AbortSignal
): Promise<{ credentials: OSDKCredential[] }> {
  return osdkRequest<{ credentials: OSDKCredential[] }>(
    `${BASE}/apps/${encodeURIComponent(appId)}/credentials?${groupQuery(scope)}`,
    { signal }
  )
}

export function issueOSDKCredential(
  scope: GroupScope,
  appId: string,
  input: { name: string; permissions: OSDKPermission[]; expiresInHours?: number }
): Promise<OSDKCredentialIssued> {
  return osdkRequest<OSDKCredentialIssued>(
    `${BASE}/apps/${encodeURIComponent(appId)}/credentials?${groupQuery(scope)}`,
    { method: 'POST', body: input }
  )
}

export function revokeOSDKCredential(
  scope: GroupScope,
  appId: string,
  credentialId: string
): Promise<{ ok: boolean }> {
  return osdkRequest<{ ok: boolean }>(
    `${BASE}/apps/${encodeURIComponent(appId)}/credentials/${encodeURIComponent(credentialId)}?${groupQuery(scope)}`,
    { method: 'DELETE' }
  )
}

export function fetchOSDKTypeScriptArtifact(
  scope: GroupScope,
  appId: string,
  signal?: AbortSignal
): Promise<OSDKTypeScriptArtifact> {
  return osdkRequest<OSDKTypeScriptArtifact>(
    `${BASE}/apps/${encodeURIComponent(appId)}/artifacts/typescript?${groupQuery(scope)}`,
    { signal }
  )
}

export function fetchOSDKOpenAPIArtifact(
  scope: GroupScope,
  appId: string,
  signal?: AbortSignal
): Promise<Record<string, unknown>> {
  return osdkRequest<Record<string, unknown>>(
    `${BASE}/apps/${encodeURIComponent(appId)}/artifacts/openapi.json?${groupQuery(scope)}`,
    { signal }
  )
}

export function fetchOSDKDocsArtifact(
  scope: GroupScope,
  appId: string,
  signal?: AbortSignal
): Promise<OSDKDocsArtifact> {
  return osdkRequest<OSDKDocsArtifact>(
    `${BASE}/apps/${encodeURIComponent(appId)}/artifacts/docs?${groupQuery(scope)}`,
    { signal }
  )
}

export function runOSDKPreview(
  scope: GroupScope,
  appId: string,
  input: OSDKPreviewRequest,
  signal?: AbortSignal
): Promise<Record<string, unknown>> {
  return osdkRequest<Record<string, unknown>>(
    `${BASE}/apps/${encodeURIComponent(appId)}/preview?${groupQuery(scope)}`,
    { method: 'POST', body: input, signal }
  )
}
