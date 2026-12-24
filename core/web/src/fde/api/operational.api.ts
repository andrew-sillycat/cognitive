import { cognitiveFetch } from './cognitiveFetch'

export interface SandboxActorPersona {
  key: string
  label: string
  roleBadge: string
  userId: string
  tenantId: string
  branchOrgId: string
  waiverRole?: string
}

export const SANDBOX_PERSONAS: SandboxActorPersona[] = import.meta.env.DEV
  ? [
      {
        key: 'owner',
        label: '林客户经理 (主办)',
        roleBadge: '主办 RM · branch-futian',
        userId: 'rm-lin',
        tenantId: 'bank-hq',
        branchOrgId: 'branch-futian'
      },
      {
        key: 'manager',
        label: '周尽调主管 (分派人)',
        roleBadge: '支行主管 · branch-futian',
        userId: 'mgr-zhou',
        tenantId: 'bank-hq',
        branchOrgId: 'branch-futian'
      },
      {
        key: 'reviewer',
        label: '陈独立复核 (审定/封签)',
        roleBadge: '独立复核 SoD · branch-futian',
        userId: 'rev-chen',
        tenantId: 'bank-hq',
        branchOrgId: 'branch-futian'
      },
      {
        key: 'cro',
        label: '张首席风险官 (特批豁免)',
        roleBadge: 'CRO 豁免官 · branch-futian',
        userId: 'cro-zhang',
        tenantId: 'bank-hq',
        branchOrgId: 'branch-futian',
        waiverRole: 'chief_risk_officer'
      },
      {
        key: 'other_branch',
        label: '王异支行经理 (跨支行隔离测试)',
        roleBadge: '南山支行 · branch-nanshan',
        userId: 'mgr-wang',
        tenantId: 'bank-hq',
        branchOrgId: 'branch-nanshan'
      }
    ]
  : []

export interface OperationalSpecView {
  case_policy: {
    isolation_scope?: string
    require_sod_reviewer?: boolean
    required_materials?: string[]
  }
  artifact_policy: {
    enforce_material_catalog?: boolean
    allow_cross_case_reuse_auth?: boolean
  }
  issue_policy: {
    require_three_layer_mitigation_on_high_risk?: boolean
    waiver_approver_roles?: string[]
    high_waiver_rate_threshold?: string
  }
  proposal_policy: {
    enforce_proposal_write_gate?: boolean
    human_only_relations?: string[]
    human_only_properties?: string[]
  }
}

export interface MaterialSpecItem {
  code: string
  name: string
  category?: string
  max_age_days?: number
  authority_level?: string
  description?: string
}

export interface StructTypeSummary {
  name: string
  alias: string
  builtin: boolean
  field_names: string[]
}

export interface EntityTypeSummary {
  name: string
  alias: string
  object_kind: string
  identity_fields: string[]
  conflict_strategy: string
  property_names: string[]
  human_only_props: string[]
}

export interface RelationTypeSummary {
  type: string
  alias: string
  link_kind: string
  source_entity?: string
  source_types?: string[]
  target_entity?: string
  target_types?: string[]
  identity_props?: string[]
  human_only: boolean
}

export interface SlotProfileItem {
  id: string
  name: string
  target_kind: string
  target_ref: string
  required_materials?: string[]
  optional_materials?: string[]
  logic_refs?: string[]
}

export interface InterfaceSummary {
  name: string
  alias: string
  shared_properties: string[]
  implementations: string[]
}

export interface OperationalOverviewResponse {
  domain: string
  version: string
  risk_tier: string
  requires_proposal_write_gate: boolean
  operational_spec_active: boolean
  operational_spec: OperationalSpecView
  oidc_verified: boolean
  caller_user_id: string
  caller_tenant_id: string
  caller_branch_org_id: string
  reserved_operational_types: string[]
  struct_types: StructTypeSummary[]
  interfaces?: InterfaceSummary[]
  material_catalog?: MaterialSpecItem[]
  slot_profiles?: SlotProfileItem[]
  entity_types: EntityTypeSummary[]
  relations: RelationTypeSummary[]
}

export interface DDCaseRecord {
  id: string
  tenant_id: string
  branch_org_id?: string
  subject_entity_id: string
  title?: string
  owner_actor_id: string
  reviewer_actor_id?: string
  reviewer_assigned_by?: string
  status: 'Draft' | 'InReview' | 'Mitigating' | 'ReadyToSeal' | 'Sealed'
  sealed_snapshot_digest?: string
  sealed_at?: string
  created_at: string
  updated_at: string
}

export interface DocumentArtifactRecord {
  id: string
  tenant_id: string
  case_id: string
  material_code: string
  content_hash: string
  storage_uri: string
  collected_at: string
  expires_at?: string
  status: string
  metadata?: Record<string, string>
  reuse_authorized_cases?: string[]
  created_at: string
  updated_at: string
}

export interface ThreeLayerMitigation {
  prevention_clause: string
  control_clause: string
  resolution_clause: string
}

export interface IssueAlertRecord {
  id: string
  tenant_id: string
  case_id: string
  gap_kind: 'DataGap' | 'ConflictGap' | 'RiskAlert' | 'DecisionGap'
  severity: 'low' | 'medium' | 'high' | 'blocker'
  blocking: boolean
  rule_id?: string
  subject_entity_id?: string
  description: string
  status: 'Open' | 'Investigating' | 'Resolved' | 'Waived'
  mitigation?: ThreeLayerMitigation
  resolved_by_kind?: string
  resolved_by_actor_id?: string
  waiver_reason?: string
  waived_by_actor_id?: string
  waived_by_role?: string
  created_at: string
  resolved_at?: string
}

export interface SourceAnchorRef {
  artifact_id: string
  page_or_sheet: string
  region_or_cell: string
  raw_quote: string
  content_hash: string
  readback_matched: boolean
}

export interface ChangeProposalRecord {
  id: string
  tenant_id: string
  case_id: string
  target_kind: 'entity' | 'relation'
  target_type: string
  target_entity_id?: string
  identity_fields?: Record<string, unknown>
  relation_from_id?: string
  relation_to_id?: string
  patch_props: Record<string, unknown>
  source_anchors?: SourceAnchorRef[]
  artifact_ids?: string[]
  blocking: boolean
  proposed_by_kind: string
  proposed_by_id: string
  status: 'Pending' | 'Applying' | 'Accepted' | 'Rejected' | 'Superseded'
  adjudicated_by_kind?: string
  adjudicated_by_id?: string
  adjudication_note?: string
  applied_object_id?: string
  applied_version?: number
  command_id?: string
  log_id?: string
  tx_seq?: number
  created_at: string
  adjudicated_at?: string
}

export interface SealReadiness {
  ready: boolean
  has_independent_reviewer: boolean
  valid_status_for_seal: boolean
  unresolved_blocking_issues: number
  inflight_proposals: number
  blockers: string[]
}

export interface CaseDossierResponse {
  case: DDCaseRecord
  artifacts: DocumentArtifactRecord[]
  issues: IssueAlertRecord[]
  proposals: ChangeProposalRecord[]
  seal_readiness: SealReadiness
}

export interface RuleWaiverTelemetry {
  tenant_id: string
  rule_id: string
  total_closed: number
  waived_count: number
  waiver_rate: number
  threshold: number
  requires_policy_review: boolean
}

export class OperationalApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.name = 'OperationalApiError'
    this.status = status
  }
}

function buildHeaders(persona?: SandboxActorPersona | null): HeadersInit {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json'
  }
  // M3: 仅在本地 Vite DEV 开发环境下允许沙盒模拟请求头；生产构建物理剥离自定义身份头发送。
  if (import.meta.env.DEV && persona) {
    headers['X-User-Id'] = persona.userId
    headers['X-Org-Id'] = persona.tenantId
    headers['X-Branch-Org-Id'] = persona.branchOrgId
  }
  return headers
}

async function requestJson<T>(
  path: string,
  options: RequestInit = {},
  persona?: SandboxActorPersona | null
): Promise<T> {
  const res = await cognitiveFetch(path, {
    ...options,
    headers: {
      ...buildHeaders(persona),
      ...(options.headers as Record<string, string> | undefined)
    }
  })
  const text = await res.text()
  let payload: Record<string, unknown> = {}
  if (text) {
    try {
      payload = JSON.parse(text) as Record<string, unknown>
    } catch {
      payload = { error: text }
    }
  }
  if (!res.ok) {
    const msg = typeof payload.error === 'string' ? payload.error : `HTTP ${res.status}`
    throw new OperationalApiError(res.status, msg)
  }
  return payload as T
}

export const operationalApi = {
  getOverview(persona?: SandboxActorPersona | null) {
    return requestJson<OperationalOverviewResponse>('/api/operational/overview', { method: 'GET' }, persona)
  },

  listCases(persona?: SandboxActorPersona | null) {
    return requestJson<{ cases: DDCaseRecord[]; total: number }>('/api/operational/cases', { method: 'GET' }, persona)
  },

  getCaseDossier(caseId: string, persona?: SandboxActorPersona | null) {
    return requestJson<CaseDossierResponse>(
      `/api/operational/cases/${encodeURIComponent(caseId)}/dossier`,
      { method: 'GET' },
      persona
    )
  },

  createCase(input: Partial<DDCaseRecord>, persona?: SandboxActorPersona | null) {
    return requestJson<DDCaseRecord>(
      '/api/operational/cases',
      { method: 'POST', body: JSON.stringify(input) },
      persona
    )
  },

  assignReviewer(caseId: string, reviewerActorId: string, persona?: SandboxActorPersona | null) {
    return requestJson<DDCaseRecord>(
      `/api/operational/cases/${encodeURIComponent(caseId)}/reviewer`,
      { method: 'POST', body: JSON.stringify({ reviewer_actor_id: reviewerActorId }) },
      persona
    )
  },

  advanceCaseStatus(caseId: string, status: string, persona?: SandboxActorPersona | null) {
    return requestJson<DDCaseRecord>(
      `/api/operational/cases/${encodeURIComponent(caseId)}/status`,
      { method: 'POST', body: JSON.stringify({ status }) },
      persona
    )
  },

  sealCase(caseId: string, persona?: SandboxActorPersona | null) {
    return requestJson<DDCaseRecord>(
      `/api/operational/cases/${encodeURIComponent(caseId)}/seal`,
      { method: 'POST', body: JSON.stringify({}) },
      persona
    )
  },

  registerArtifact(input: Partial<DocumentArtifactRecord>, persona?: SandboxActorPersona | null) {
    return requestJson<DocumentArtifactRecord>(
      '/api/operational/artifacts',
      { method: 'POST', body: JSON.stringify(input) },
      persona
    )
  },

  verifyArtifact(artifactId: string, caseId: string, contentHash: string) {
    return requestJson<void>(
      `/api/operational/artifacts/${encodeURIComponent(artifactId)}/verify`,
      { method: 'POST', body: JSON.stringify({ case_id: caseId, content_hash: contentHash }) }
    )
  },

  authorizeArtifactReuse(artifactId: string, targetCaseId: string, persona?: SandboxActorPersona | null) {
    return requestJson<DocumentArtifactRecord>(
      `/api/operational/artifacts/${encodeURIComponent(artifactId)}/authorize-reuse`,
      { method: 'POST', body: JSON.stringify({ target_case_id: targetCaseId }) },
      persona
    )
  },

  openIssue(input: Partial<IssueAlertRecord>, persona?: SandboxActorPersona | null) {
    return requestJson<IssueAlertRecord>(
      '/api/operational/issues',
      { method: 'POST', body: JSON.stringify(input) },
      persona
    )
  },

  resolveIssue(issueId: string, mitigation: ThreeLayerMitigation, persona?: SandboxActorPersona | null) {
    return requestJson<IssueAlertRecord>(
      `/api/operational/issues/${encodeURIComponent(issueId)}/resolve`,
      { method: 'POST', body: JSON.stringify({ actor_kind: 'human', mitigation }) },
      persona
    )
  },

  waiveIssue(issueId: string, actorRole: string, reason: string, persona?: SandboxActorPersona | null) {
    return requestJson<IssueAlertRecord>(
      `/api/operational/issues/${encodeURIComponent(issueId)}/waive`,
      { method: 'POST', body: JSON.stringify({ actor_kind: 'human', actor_role: actorRole, reason }) },
      persona
    )
  },

  getWaiverTelemetry(ruleId: string, persona?: SandboxActorPersona | null) {
    return requestJson<RuleWaiverTelemetry>(
      `/api/operational/telemetry/waiver-rate?rule_id=${encodeURIComponent(ruleId)}`,
      { method: 'GET' },
      persona
    )
  },

  submitProposal(input: Partial<ChangeProposalRecord>, persona?: SandboxActorPersona | null) {
    return requestJson<ChangeProposalRecord>(
      '/api/operational/proposals',
      { method: 'POST', body: JSON.stringify(input) },
      persona
    )
  },

  acceptProposal(proposalId: string, note: string, persona?: SandboxActorPersona | null) {
    return requestJson<ChangeProposalRecord>(
      `/api/operational/proposals/${encodeURIComponent(proposalId)}/accept`,
      {
        method: 'POST',
        // The same immutable proposal can only be approved once per reviewer.
        headers: { 'Idempotency-Key': `approve:${proposalId}` },
        body: JSON.stringify({ note })
      },
      persona
    )
  },

  rejectProposal(proposalId: string, note: string, persona?: SandboxActorPersona | null) {
    return requestJson<ChangeProposalRecord>(
      `/api/operational/proposals/${encodeURIComponent(proposalId)}/reject`,
      { method: 'POST', body: JSON.stringify({ note }) },
      persona
    )
  },

  /**
   * 零写副作用门禁探测（M2）：
   * - 当开启唯一提案写门禁时，向目标领域类型发探测（必被 403 ProposalWriteGate 拦截，零落库）；
   * - 当未开启写门禁时，向保留作业类型 DDCase 发探测（必被 403 OperationalObjectInDomainGate 拦截，零落库）。
   */
  probeDirectObjectWrite(
    entityType: string,
    identityField: string,
    writeGateActive: boolean,
    persona?: SandboxActorPersona | null
  ) {
    const targetType = writeGateActive ? entityType : 'DDCase'
    const idKey = writeGateActive ? identityField : 'id'
    const probeVal = `PROBE-${Date.now()}`
    return requestJson<Record<string, unknown>>(
      '/api/objects',
      {
        method: 'POST',
        body: JSON.stringify({
          entity_type: targetType,
          tenant_id: persona?.tenantId || '',
          identity_fields: { [idKey]: probeVal },
          props: { [idKey]: probeVal }
        })
      },
      persona
    )
  }
}
