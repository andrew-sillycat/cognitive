<template>
  <!-- 1. 新建尽调案卷 -->
  <n-modal :show="activeModal === 'createCase'" preset="card" title="新建尽调作业案卷 (DDCase)" style="width: 520px; max-width: 94vw" @update:show="closeIfFalse">
    <div class="op-form">
      <div v-if="inlineError" class="op-inline-error">{{ inlineError }}</div>
      <label>
        <span>案卷编号 (ID) *</span>
        <n-input v-model:value="caseForm.id" placeholder="请输入唯一案卷编号，如 DD-2026-SZ-001" />
      </label>
      <label>
        <span>案卷标题 *</span>
        <n-input v-model:value="caseForm.title" placeholder="请输入授信尽调项目名称" />
      </label>
      <label>
        <span>主审领域实体 ID (SubjectEntityID) *</span>
        <n-input v-model:value="caseForm.subject_entity_id" placeholder="请输入关联主审企业/主体 ID" />
      </label>
      <div class="op-hint">
        案卷驻留独立作业空间 <code>op_dd_case</code>，单向引用主审实体，物理禁止进入客户商业图谱。
      </div>
      <footer class="op-form-foot">
        <n-button size="small" @click="emit('close')">取消</n-button>
        <n-button size="small" type="primary" :loading="submitting" @click="submitCreateCase">创建案卷</n-button>
      </footer>
    </div>
  </n-modal>

  <!-- 2. 主管指派独立复核人 (SoD) -->
  <n-modal :show="activeModal === 'assignReviewer'" preset="card" title="指派异人独立复核人 (SoD)" style="width: 480px; max-width: 94vw" @update:show="closeIfFalse">
    <div class="op-form">
      <div v-if="inlineError" class="op-inline-error">{{ inlineError }}</div>
      <div class="op-alert">
        异人职责分离红线：案卷主办客户经理不得自派或自任审核人；必须由具备主管权限的异人指派独立复核人。存在在途提案时锁死禁改。
      </div>
      <label>
        <span>独立复核人账号 (ReviewerActorID) *</span>
        <n-input v-model:value="reviewerForm.reviewer_actor_id" placeholder="请输入独立复核人用户标识" />
      </label>
      <footer class="op-form-foot">
        <n-button size="small" @click="emit('close')">取消</n-button>
        <n-button size="small" type="primary" :loading="submitting" @click="submitReviewer">确认指派</n-button>
      </footer>
    </div>
  </n-modal>

  <!-- 3. 登记收件原件 DocumentArtifact -->
  <n-modal :show="activeModal === 'registerArtifact'" preset="card" title="登记收件文档原件 (DocumentArtifact)" style="width: 540px; max-width: 94vw" @update:show="closeIfFalse">
    <div class="op-form">
      <div v-if="inlineError" class="op-inline-error">{{ inlineError }}</div>
      <div class="op-row-2">
        <label>
          <span>原件编号 (ID) *</span>
          <n-input v-model:value="artifactForm.id" placeholder="如 ART-M01-001" />
        </label>
        <label>
          <span>标准材料编码 (MaterialCode) *</span>
          <n-select
            v-if="materialOptions.length"
            v-model:value="artifactForm.material_code"
            :options="materialOptions"
            filterable
            tag
            placeholder="选择标准收件材料编码"
          />
          <n-input v-else v-model:value="artifactForm.material_code" placeholder="如 M01 / M38" />
        </label>
      </div>
      <label>
        <span>原件真实内容哈希指纹 (ContentHash) *</span>
        <n-input v-model:value="artifactForm.content_hash" placeholder="请输入文件计算出的真实 sha256 指纹，如 sha256:..." />
      </label>
      <label>
        <span>受控对象存储地址 (StorageURI) *</span>
        <n-input v-model:value="artifactForm.storage_uri" placeholder="请输入真实文件存储 URI，如 oss://..." />
      </label>
      <div class="op-hint">
        后端按 <code>MaterialCatalog.max_age_days</code> 自动强制封顶有效期，并自动剥离任何未授权的跨案复用列表。
      </div>
      <footer class="op-form-foot">
        <n-button size="small" @click="emit('close')">取消</n-button>
        <n-button size="small" type="primary" :loading="submitting" @click="submitArtifact">登记原件</n-button>
      </footer>
    </div>
  </n-modal>

  <!-- 4. 登记风险预警与缺口问题单 IssueAlert -->
  <n-modal :show="activeModal === 'openIssue'" preset="card" title="登记风险预警 / 核查缺口单 (IssueAlert)" style="width: 540px; max-width: 94vw" @update:show="closeIfFalse">
    <div class="op-form">
      <div v-if="inlineError" class="op-inline-error">{{ inlineError }}</div>
      <div class="op-row-2">
        <label>
          <span>问题单编号 *</span>
          <n-input v-model:value="issueForm.id" placeholder="如 ISS-GAP-001" />
        </label>
        <label>
          <span>缺口类别 (GapKind) *</span>
          <n-select v-model:value="issueForm.gap_kind" :options="gapKindOptions" />
        </label>
      </div>
      <div class="op-row-2">
        <label>
          <span>严重等级 (Severity) *</span>
          <n-select v-model:value="issueForm.severity" :options="severityOptions" />
        </label>
        <label>
          <span>触发规则编码 (RuleID，用于豁免率遥测)</span>
          <n-input v-model:value="issueForm.rule_id" placeholder="选填，如 L_REVENUE_TAX_CROSSCHECK" />
        </label>
      </div>
      <label>
        <span>核查冲突或风险事实描述 *</span>
        <n-input v-model:value="issueForm.description" type="textarea" :rows="3" placeholder="详述跨源数据冲突、缺口或高风险预警事实..." />
      </label>
      <footer class="op-form-foot">
        <n-button size="small" @click="emit('close')">取消</n-button>
        <n-button size="small" type="primary" :loading="submitting" @click="submitIssue">登记问题单</n-button>
      </footer>
    </div>
  </n-modal>

  <!-- 5. 三层风控缓释条款核销弹窗 -->
  <n-modal :show="activeModal === 'resolveIssue'" preset="card" title="核销问题单 · 强制三层风控缓释条款" style="width: 560px; max-width: 94vw" @update:show="closeIfFalse">
    <div class="op-form">
      <div v-if="inlineError" class="op-inline-error">{{ inlineError }}</div>
      <div class="op-alert">
        阻断级与高风险问题单核销前，必须 1:1 补齐<strong>防范、控制、化解</strong>三层实质风控条款；<code>ConflictGap / DecisionGap</code> 严禁机器自动核销。
      </div>
      <label>
        <span>第一层：事前防范条款 (Prevention Clause) *</span>
        <n-input v-model:value="mitigationForm.prevention_clause" type="textarea" :rows="2" placeholder="填写事前准入约束或受托支付防范条款..." />
      </label>
      <label>
        <span>第二层：事中控制条款 (Control Clause) *</span>
        <n-input v-model:value="mitigationForm.control_clause" type="textarea" :rows="2" placeholder="填写存续期监测指标与触发阈值条款..." />
      </label>
      <label>
        <span>第三层：事后化解条款 (Resolution Clause) *</span>
        <n-input v-model:value="mitigationForm.resolution_clause" type="textarea" :rows="2" placeholder="填写违约提前到期与押品处置化解条款..." />
      </label>
      <footer class="op-form-foot">
        <n-button size="small" @click="emit('close')">取消</n-button>
        <n-button size="small" type="primary" :loading="submitting" @click="submitMitigation">提交三层条款并核销</n-button>
      </footer>
    </div>
  </n-modal>

  <!-- 6. 特批豁免弹窗 -->
  <n-modal :show="activeModal === 'waiveIssue'" preset="card" title="真人特批豁免 (Waive Issue)" style="width: 500px; max-width: 94vw" @update:show="closeIfFalse">
    <div class="op-form">
      <div v-if="inlineError" class="op-inline-error">{{ inlineError }}</div>
      <div class="op-alert">
        特批豁免必须由具备白名单角色的真人签批，且计入规则豁免率遥测（超阈值触发制度复核预警）。
      </div>
      <label>
        <span>签批角色 (ActorRole) *</span>
        <n-input v-model:value="waiveForm.actor_role" :placeholder="rolePlaceholder" />
      </label>
      <label>
        <span>特批豁免依据与法律意见 *</span>
        <n-input v-model:value="waiveForm.reason" type="textarea" :rows="3" placeholder="填写充分的特批豁免事实依据..." />
      </label>
      <footer class="op-form-foot">
        <n-button size="small" @click="emit('close')">取消</n-button>
        <n-button size="small" type="warning" :loading="submitting" @click="submitWaiver">签批特批豁免</n-button>
      </footer>
    </div>
  </n-modal>

  <!-- 7. 提交五锚点受控变更提案单 ChangeProposal（无任何伪造预填） -->
  <n-modal :show="activeModal === 'submitProposal'" preset="card" title="提交受控变更提案单 (ChangeProposal · 唯一写门禁)" style="width: 640px; max-width: 94vw" @update:show="closeIfFalse">
    <div class="op-form">
      <div v-if="inlineError" class="op-inline-error">{{ inlineError }}</div>
      <div class="op-row-2">
        <label>
          <span>提案单编号 *</span>
          <n-input v-model:value="proposalForm.id" placeholder="如 PROP-ENT-001" />
        </label>
        <label>
          <span>变更载体类别 *</span>
          <n-select v-model:value="proposalForm.target_kind" :options="targetKindOptions" />
        </label>
      </div>

      <div v-if="proposalForm.target_kind === 'entity'" class="op-row-2">
        <label>
          <span>目标领域实体类型 (EntityType) *</span>
          <n-select v-model:value="proposalForm.target_type" :options="entityOptions" filterable tag placeholder="选择目标实体类型" />
        </label>
        <label>
          <span>已有实体 ID（新建留空，更新必填）</span>
          <n-input v-model:value="proposalForm.target_entity_id" placeholder="留空则按身份主键新建" />
        </label>
      </div>

      <div v-else class="op-row-3">
        <label>
          <span>目标关系类型 *</span>
          <n-select v-model:value="proposalForm.target_type" :options="relationOptions" filterable tag placeholder="选择目标关系" />
        </label>
        <label>
          <span>起点实体 ID *</span>
          <n-input v-model:value="proposalForm.relation_from_id" placeholder="from_entity_id" />
        </label>
        <label>
          <span>终点实体 ID *</span>
          <n-input v-model:value="proposalForm.relation_to_id" placeholder="to_entity_id" />
        </label>
      </div>

      <label v-if="proposalForm.target_kind === 'entity'">
        <span>业务身份主键 JSON (IdentityFields) *</span>
        <n-input v-model:value="proposalForm.identity_json" placeholder='请输入真实身份主键 JSON，如 {"credit_code": "..."}' />
      </label>

      <label>
        <span>受控属性变更补丁 JSON (PatchProps) *</span>
        <n-input v-model:value="proposalForm.patch_json" type="textarea" :rows="2" placeholder='请输入真实属性键值 JSON，如 {"legal_name": "..."}' />
      </label>

      <div class="anchor-box">
        <div class="anchor-box-title">五锚点原文溯源凭证 (SourceAnchor · 哈希强制与在库原件交叉比对)</div>
        <div class="op-row-3">
          <label>
            <span>关联本案在库原件 *</span>
            <n-select
              v-model:value="proposalForm.artifact_id"
              :options="artifactSelectOptions"
              placeholder="选择已登记原件"
              @update:value="syncAnchorHashFromArtifact"
            />
          </label>
          <label>
            <span>页码 / 工作表 *</span>
            <n-input v-model:value="proposalForm.page_or_sheet" placeholder="如 Page 1 / Sheet 资产负债表" />
          </label>
          <label>
            <span>区域坐标 / 单元格 *</span>
            <n-input v-model:value="proposalForm.region_or_cell" placeholder="如 bbox:120,84,410,118 或 C14" />
          </label>
        </div>
        <div class="op-row-2">
          <label>
            <span>原件内容哈希 (自动同步所选在库原件) *</span>
            <n-input v-model:value="proposalForm.content_hash" placeholder="选择原件后自动填入在库哈希" />
          </label>
          <label class="checkbox-label">
            <span>人工/回读核对一致确认 (ReadbackMatched) *</span>
            <div class="switch-row">
              <n-switch v-model:value="proposalForm.readback_matched" />
              <small>{{ proposalForm.readback_matched ? '已确认与证面原文逐字一致' : '尚未确认回读吻合' }}</small>
            </div>
          </label>
        </div>
        <label>
          <span>证面原文逐字摘录 (RawQuote) *</span>
          <n-input v-model:value="proposalForm.raw_quote" placeholder="必须逐字录入证照或报告对应位置的真实原文语句..." />
        </label>
      </div>

      <footer class="op-form-foot">
        <n-button size="small" @click="emit('close')">取消</n-button>
        <n-button size="small" type="primary" :loading="submitting" @click="submitProposalForm">提交变更提案</n-button>
      </footer>
    </div>
  </n-modal>

  <!-- 8. 不可逆案卷封签二次确认弹窗 (M1) -->
  <n-modal :show="activeModal === 'confirmSeal'" preset="card" title="不可撤销操作确认 · 加盖尽调案卷封签" style="width: 500px; max-width: 94vw" @update:show="closeIfFalse">
    <div class="op-form">
      <div v-if="inlineError" class="op-inline-error">{{ inlineError }}</div>
      <div class="seal-confirm-warn">
        <strong>警告：案卷封签（SealCase）是不可逆终态锁定操作！</strong>
        <p>封签提交后，系统将在数据库排他行锁内固化全量原件、问题单与变更提案的 <code>SHA-256</code> 快照摘要，案卷将永久转为只读状态，禁止任何后续修改、撤回或重封签。</p>
      </div>
      <dl v-if="sealTargetCase" class="seal-summary-dl">
        <div><dt>确认封签案卷编号</dt><dd><code>{{ sealTargetCase.id }}</code></dd></div>
        <div><dt>案卷标题</dt><dd>{{ sealTargetCase.title || '-' }}</dd></div>
        <div><dt>主审领域主体</dt><dd><code>{{ sealTargetCase.subject_entity_id }}</code></dd></div>
        <div><dt>独立复核签章人</dt><dd><b>{{ sealTargetCase.reviewer_actor_id || '-' }}</b></dd></div>
        <div><dt>纳入封签摘要范围</dt><dd>{{ artifacts.length }} 份原件 · {{ issueCount }} 张问题单 · {{ proposalCount }} 张提案</dd></div>
      </dl>
      <footer class="op-form-foot">
        <n-button size="small" @click="emit('close')">返回检查</n-button>
        <n-button size="small" type="error" :loading="submitting" @click="emit('confirm-seal')">
          确认无误，永久封签定稿
        </n-button>
      </footer>
    </div>
  </n-modal>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { NButton, NInput, NModal, NSelect, NSwitch } from 'naive-ui'
import type {
  ChangeProposalRecord,
  DDCaseRecord,
  DocumentArtifactRecord,
  IssueAlertRecord,
  OperationalOverviewResponse,
  ThreeLayerMitigation
} from '../../api/operational.api'

export type ModalKind =
  | null
  | 'createCase'
  | 'assignReviewer'
  | 'registerArtifact'
  | 'openIssue'
  | 'resolveIssue'
  | 'waiveIssue'
  | 'submitProposal'
  | 'confirmSeal'

const props = defineProps<{
  activeModal: ModalKind
  submitting: boolean
  serverError?: string
  overview: OperationalOverviewResponse | null
  artifacts: DocumentArtifactRecord[]
  currentCaseId: string
  sealTargetCase?: DDCaseRecord | null
  issueCount?: number
  proposalCount?: number
  defaultWaiverRole?: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'create-case', payload: Partial<DDCaseRecord>): void
  (e: 'assign-reviewer', reviewerId: string): void
  (e: 'register-artifact', payload: Partial<DocumentArtifactRecord>): void
  (e: 'open-issue', payload: Partial<IssueAlertRecord>): void
  (e: 'resolve-issue', mitigation: ThreeLayerMitigation): void
  (e: 'waive-issue', payload: { actor_role: string; reason: string }): void
  (e: 'submit-proposal', payload: Partial<ChangeProposalRecord>): void
  (e: 'confirm-seal'): void
}>()

const localValidationError = ref('')
const inlineError = computed(() => localValidationError.value || props.serverError || '')

const caseForm = reactive({
  id: '',
  title: '',
  subject_entity_id: ''
})

const reviewerForm = reactive({
  reviewer_actor_id: ''
})

const artifactForm = reactive({
  id: '',
  material_code: '',
  content_hash: '',
  storage_uri: ''
})

const issueForm = reactive({
  id: '',
  gap_kind: 'ConflictGap' as IssueAlertRecord['gap_kind'],
  severity: 'high' as IssueAlertRecord['severity'],
  rule_id: '',
  description: ''
})

const mitigationForm = reactive<ThreeLayerMitigation>({
  prevention_clause: '',
  control_clause: '',
  resolution_clause: ''
})

const waiveForm = reactive({
  actor_role: '',
  reason: ''
})

const proposalForm = reactive({
  id: '',
  target_kind: 'entity' as 'entity' | 'relation',
  target_type: '',
  target_entity_id: '',
  relation_from_id: '',
  relation_to_id: '',
  identity_json: '',
  patch_json: '',
  artifact_id: '',
  page_or_sheet: '',
  region_or_cell: '',
  raw_quote: '',
  content_hash: '',
  readback_matched: false
})

const rolePlaceholder = computed(() =>
  props.overview?.oidc_verified ? '如 ROLE_CRO' : '如 ROLE_CRO 或 chief_risk_officer'
)

const gapKindOptions = [
  { label: 'ConflictGap · 跨源事实冲突缺口 (阻断+真人)', value: 'ConflictGap' },
  { label: 'DataGap · 必收材料/要素缺失', value: 'DataGap' },
  { label: 'RiskAlert · 事理规则风险预警', value: 'RiskAlert' },
  { label: 'DecisionGap · 重大裁量判断缺口 (阻断+真人)', value: 'DecisionGap' }
]

const severityOptions = [
  { label: 'blocker · 绝对阻断级', value: 'blocker' },
  { label: 'high · 高风险 (强制三层缓释)', value: 'high' },
  { label: 'medium · 中等风险', value: 'medium' },
  { label: 'low · 低风险提示', value: 'low' }
]

const targetKindOptions = [
  { label: '领域实体 (EntityType)', value: 'entity' },
  { label: '商业关系 (RelationType)', value: 'relation' }
]

const materialOptions = computed(() =>
  (props.overview?.material_catalog || []).map((m) => ({
    label: `${m.code} · ${m.name}${m.max_age_days ? ` (≤${m.max_age_days}天)` : ''}`,
    value: m.code
  }))
)

const entityOptions = computed(() =>
  (props.overview?.entity_types || []).map((e) => ({
    label: `${e.alias} (${e.name})`,
    value: e.name
  }))
)

const relationOptions = computed(() =>
  (props.overview?.relations || [])
    .filter((r) => r.link_kind !== 'derived_clue')
    .map((r) => ({
      label: `${r.alias} (${r.type})${r.human_only ? ' [真人确权]' : ''}`,
      value: r.type
    }))
)

const artifactSelectOptions = computed(() =>
  props.artifacts.map((a) => ({
    label: `${a.id} · ${a.material_code} (${a.status})`,
    value: a.id
  }))
)

watch(
  () => props.activeModal,
  (kind) => {
    localValidationError.value = ''
    if (kind === 'createCase') {
      caseForm.id = ''
      caseForm.title = ''
      caseForm.subject_entity_id = ''
    } else if (kind === 'assignReviewer') {
      reviewerForm.reviewer_actor_id = ''
    } else if (kind === 'registerArtifact') {
      artifactForm.id = ''
      artifactForm.material_code = props.overview?.material_catalog?.[0]?.code || ''
      artifactForm.content_hash = ''
      artifactForm.storage_uri = ''
    } else if (kind === 'openIssue') {
      issueForm.id = ''
      issueForm.rule_id = ''
      issueForm.description = ''
    } else if (kind === 'resolveIssue') {
      mitigationForm.prevention_clause = ''
      mitigationForm.control_clause = ''
      mitigationForm.resolution_clause = ''
    } else if (kind === 'waiveIssue') {
      const configuredRoles = props.overview?.operational_spec.issue_policy?.waiver_approver_roles || []
      const preferredOidcRole = configuredRoles.find((r) => r.startsWith('ROLE_'))
      waiveForm.actor_role =
        props.defaultWaiverRole ||
        (props.overview?.oidc_verified ? preferredOidcRole || configuredRoles[0] : configuredRoles[0]) ||
        ''
      waiveForm.reason = ''
    } else if (kind === 'submitProposal') {
      // M4: 严禁预填任何伪造哈希、原文套话或默认勾选 readback_matched=true！
      const firstEnt =
        props.overview?.entity_types?.find((e) => e.name === 'Organization') ||
        props.overview?.entity_types?.[0]
      proposalForm.id = ''
      proposalForm.target_kind = 'entity'
      proposalForm.target_type = firstEnt?.name || ''
      proposalForm.target_entity_id = ''
      proposalForm.relation_from_id = ''
      proposalForm.relation_to_id = ''
      proposalForm.identity_json = ''
      proposalForm.patch_json = ''
      proposalForm.artifact_id = ''
      proposalForm.page_or_sheet = ''
      proposalForm.region_or_cell = ''
      proposalForm.raw_quote = ''
      proposalForm.content_hash = ''
      proposalForm.readback_matched = false
    }
  }
)

function syncAnchorHashFromArtifact(artId: string) {
  const found = props.artifacts.find((a) => a.id === artId)
  proposalForm.content_hash = found ? found.content_hash : ''
}

function closeIfFalse(show: boolean) {
  if (!show) emit('close')
}

function submitCreateCase() {
  localValidationError.value = ''
  if (!caseForm.id.trim() || !caseForm.title.trim() || !caseForm.subject_entity_id.trim()) {
    localValidationError.value = '请完整填写案卷编号、案卷标题与主审领域实体 ID'
    return
  }
  emit('create-case', {
    id: caseForm.id.trim(),
    title: caseForm.title.trim(),
    subject_entity_id: caseForm.subject_entity_id.trim()
  })
}

function submitReviewer() {
  localValidationError.value = ''
  if (!reviewerForm.reviewer_actor_id.trim()) {
    localValidationError.value = '请输入独立复核人账号标识'
    return
  }
  emit('assign-reviewer', reviewerForm.reviewer_actor_id.trim())
}

function submitArtifact() {
  localValidationError.value = ''
  if (
    !artifactForm.id.trim() ||
    !artifactForm.material_code.trim() ||
    !artifactForm.content_hash.trim() ||
    !artifactForm.storage_uri.trim()
  ) {
    localValidationError.value = '请完整填写原件编号、材料编码、真实内容哈希与存储地址'
    return
  }
  emit('register-artifact', {
    id: artifactForm.id.trim(),
    case_id: props.currentCaseId,
    material_code: artifactForm.material_code.trim(),
    content_hash: artifactForm.content_hash.trim(),
    storage_uri: artifactForm.storage_uri.trim()
  })
}

function submitIssue() {
  localValidationError.value = ''
  if (!issueForm.id.trim() || !issueForm.description.trim()) {
    localValidationError.value = '请填写问题单编号与核查冲突/风险事实描述'
    return
  }
  emit('open-issue', {
    id: issueForm.id.trim(),
    case_id: props.currentCaseId,
    gap_kind: issueForm.gap_kind,
    severity: issueForm.severity,
    rule_id: issueForm.rule_id.trim(),
    description: issueForm.description.trim()
  })
}

function submitMitigation() {
  localValidationError.value = ''
  if (
    !mitigationForm.prevention_clause.trim() ||
    !mitigationForm.control_clause.trim() ||
    !mitigationForm.resolution_clause.trim()
  ) {
    localValidationError.value = '事前防范、事中控制、事后化解三层风控缓释条款必须全部填写完整'
    return
  }
  emit('resolve-issue', {
    prevention_clause: mitigationForm.prevention_clause.trim(),
    control_clause: mitigationForm.control_clause.trim(),
    resolution_clause: mitigationForm.resolution_clause.trim()
  })
}

function submitWaiver() {
  localValidationError.value = ''
  if (!waiveForm.actor_role.trim() || !waiveForm.reason.trim()) {
    localValidationError.value = '请填写签批角色与充分的特批豁免事实依据'
    return
  }
  emit('waive-issue', {
    actor_role: waiveForm.actor_role.trim(),
    reason: waiveForm.reason.trim()
  })
}

function parseJsonObjectStrict(raw: string, fieldName: string): Record<string, unknown> | null {
  try {
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      localValidationError.value = `${fieldName} 必须是非空 JSON 对象（如 {"key": "value"}）`
      return null
    }
    return parsed as Record<string, unknown>
  } catch {
    localValidationError.value = `${fieldName} 不是合法的 JSON 对象格式`
    return null
  }
}

function submitProposalForm() {
  localValidationError.value = ''
  if (!proposalForm.id.trim() || !proposalForm.target_type.trim()) {
    localValidationError.value = '请填写提案单编号并选择目标领域类型'
    return
  }
  let identityObj: Record<string, unknown> | undefined
  if (proposalForm.target_kind === 'entity') {
    if (!proposalForm.target_entity_id.trim() && !proposalForm.identity_json.trim()) {
      localValidationError.value = '新建实体提案必须填写业务身份主键 JSON (IdentityFields)'
      return
    }
    if (proposalForm.identity_json.trim()) {
      const parsedId = parseJsonObjectStrict(proposalForm.identity_json.trim(), 'IdentityFields')
      if (!parsedId) return
      identityObj = parsedId
    }
  } else if (!proposalForm.relation_from_id.trim() || !proposalForm.relation_to_id.trim()) {
    localValidationError.value = '关系变更提案必须填写起点与终点实体 ID'
    return
  }

  if (!proposalForm.patch_json.trim()) {
    localValidationError.value = '请填写受控属性变更补丁 JSON (PatchProps)'
    return
  }
  const patchObj = parseJsonObjectStrict(proposalForm.patch_json.trim(), 'PatchProps')
  if (!patchObj) return

  if (
    !proposalForm.artifact_id.trim() ||
    !proposalForm.page_or_sheet.trim() ||
    !proposalForm.region_or_cell.trim() ||
    !proposalForm.content_hash.trim() ||
    !proposalForm.raw_quote.trim()
  ) {
    localValidationError.value = '五锚点凭证（关联原件、页码、坐标区域、原件哈希、证面原文摘录）必须全部真实填写'
    return
  }

  emit('submit-proposal', {
    id: proposalForm.id.trim(),
    case_id: props.currentCaseId,
    target_kind: proposalForm.target_kind,
    target_type: proposalForm.target_type.trim(),
    target_entity_id: proposalForm.target_entity_id.trim() || undefined,
    identity_fields: identityObj,
    relation_from_id: proposalForm.relation_from_id.trim() || undefined,
    relation_to_id: proposalForm.relation_to_id.trim() || undefined,
    patch_props: patchObj,
    proposed_by_kind: 'human',
    source_anchors: [
      {
        artifact_id: proposalForm.artifact_id.trim(),
        page_or_sheet: proposalForm.page_or_sheet.trim(),
        region_or_cell: proposalForm.region_or_cell.trim(),
        raw_quote: proposalForm.raw_quote.trim(),
        content_hash: proposalForm.content_hash.trim(),
        readback_matched: proposalForm.readback_matched
      }
    ]
  })
}
</script>

<style scoped lang="scss">
.op-form {
  display: flex;
  flex-direction: column;
  gap: 12px;

  label {
    display: flex;
    flex-direction: column;
    gap: 5px;
    font-size: 12px;
    font-weight: 600;
    color: inherit;
  }
}

.op-inline-error {
  padding: 9px 11px;
  font-size: 12px;
  font-weight: 600;
  color: #991b1b;
  background: #fef2f2;
  border: 1px solid #fca5a5;
  border-radius: 4px;
}

.op-row-2 {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.op-row-3 {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.checkbox-label {
  justify-content: center;
}

.switch-row {
  display: flex;
  align-items: center;
  gap: 8px;
  small {
    font-weight: 500;
    opacity: 0.85;
  }
}

.op-hint {
  font-size: 11.5px;
  color: inherit;
  opacity: 0.88;
  padding: 8px 10px;
  background: rgba(148, 163, 184, 0.16);
  border-left: 3px solid #3b82f6;
  border-radius: 3px;
}

.op-alert {
  font-size: 12px;
  line-height: 1.5;
  color: inherit;
  padding: 9px 11px;
  background: rgba(245, 158, 11, 0.16);
  border: 1px solid rgba(245, 158, 11, 0.5);
  border-radius: 4px;
}

.anchor-box {
  padding: 11px 12px;
  background: rgba(148, 163, 184, 0.1);
  border: 1px solid rgba(148, 163, 184, 0.35);
  border-radius: 5px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.anchor-box-title {
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.03em;
}

.seal-confirm-warn {
  padding: 10px 12px;
  background: rgba(220, 38, 38, 0.14);
  border: 1px solid rgba(239, 68, 68, 0.5);
  border-radius: 5px;
  font-size: 12px;
  line-height: 1.55;

  strong {
    color: #ef4444;
    display: block;
    margin-bottom: 4px;
  }
  p {
    margin: 0;
  }
}

.seal-summary-dl {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 7px;
  font-size: 12.5px;

  div {
    display: flex;
    justify-content: space-between;
    gap: 10px;
    padding-bottom: 6px;
    border-bottom: 1px dashed rgba(148, 163, 184, 0.35);
  }
  dt {
    opacity: 0.78;
  }
  dd {
    margin: 0;
    font-weight: 600;
  }
}

.op-form-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding-top: 6px;
}

@media (max-width: 640px) {
  .op-row-2,
  .op-row-3 {
    grid-template-columns: 1fr;
  }
}
</style>
