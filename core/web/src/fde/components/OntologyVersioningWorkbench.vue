<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import {
  DesignError,
  diffOntologyReleases,
  downloadOntologyDraft,
  executeOntologyRollback,
  precheckOntologyDraft,
  previewOntologyRollback,
  publishOntologyDraft,
  saveLogObjectType,
  type DesignEntity,
  type DesignProperty,
  type DraftDiffItem,
  type LogObjectTypeDef,
  type OntologyDraft,
  type PrecheckReport,
  type PublishOntologyResponse,
  type ReleaseDiffReport,
  type ReleaseSummary,
  type RollbackOntologyResponse,
  type RollbackPreview
} from '../api/ontologyDesign.api'
import OntologyBadge from './OntologyBadge.vue'

const props = defineProps<{
  mode: 'global' | 'entity'
  draft: OntologyDraft
  releases?: ReleaseSummary[]
  canPublish?: boolean
  entity?: DesignEntity
  loading?: boolean
}>()

const emit = defineEmits<{
  updated: [draft: OntologyDraft, summary: string]
  published: [result: PublishOntologyResponse]
  'rolled-back': [result: RollbackOntologyResponse]
  'switch-release': [releaseDigest: string]
  reset: []
  refresh: []
  'open-entity': [entityKey: string]
  'open-relation': [relationKey: string]
}>()

type GlobalSection = 'snapshots' | 'proposal' | 'log_types'
const activeSection = ref<GlobalSection>(props.draft.dirty ? 'proposal' : 'snapshots')
const showStandardSchema = ref(false)
const showCreateLogForm = ref(false)

const precheckBusy = ref(false)
const precheckError = ref('')
const report = ref<PrecheckReport>()
const targetVersion = ref('')
const releaseSummary = ref('')
const acknowledgedImpact = ref(false)
const actionBusy = ref(false)
const actionError = ref('')
const downloading = ref(false)

// Two-version structural diff state
const diffFrom = ref('')
const diffTo = ref('active')
const diffBusy = ref(false)
const diffReport = ref<ReleaseDiffReport>()

// Inline forward-rollback preview & execution state
const rollbackTarget = ref<ReleaseSummary>()
const rollbackPreview = ref<RollbackPreview>()
const rollbackBusy = ref(false)
const rollbackVersion = ref('')
const rollbackNote = ref('')
const rollbackAckImpact = ref(false)

const releaseList = computed<ReleaseSummary[]>(() => props.releases ?? [])
const activeBaseDigest = computed(() => props.draft.active_base || props.draft.base)
const activeSemver = computed(() => props.draft.active_version || props.draft.version || '0.1.0')
const isReadOnlySnapshot = computed(() => Boolean(props.draft.viewing_release))

const logTypes = computed<LogObjectTypeDef[]>(() => props.draft.log_object_types ?? [])
const publishedLogSet = computed(() => new Set(props.draft.published_log_ids ?? []))

const entityLogs = computed(() => {
  if (!props.entity) return []
  return logTypes.value.filter(l => l.source.object_type === props.entity?.key)
})

const logByEntityProperty = computed(() => {
  const map = new Map<string, LogObjectTypeDef>()
  for (const item of logTypes.value) {
    map.set(`${item.source.object_type}.${item.source.property}`, item)
  }
  return map
})

interface EligibleEnumSource {
  namespace: 'domain' | string
  objectKey: string
  objectLabel: string
  propertyKey: string
  propertyLabel: string
  enumValues: string[]
  initialSupported: boolean
  alreadyTracked: boolean
}

const eligibleSources = computed<EligibleEnumSource[]>(() => {
  const out: EligibleEnumSource[] = []
  for (const ent of props.draft.entities) {
    for (const p of ent.properties) {
      if (ent.primary_keys.includes(p.key)) continue
      if (p.enum_values?.length) {
        out.push({
          namespace: 'domain',
          objectKey: ent.key,
          objectLabel: ent.label,
          propertyKey: p.key,
          propertyLabel: p.label,
          enumValues: p.enum_values,
          initialSupported: false,
          alreadyTracked: logByEntityProperty.value.has(`${ent.key}.${p.key}`)
        })
      }
    }
  }
  for (const host of props.draft.host_object_types ?? []) {
    for (const [propKey, stateDef] of Object.entries(host.properties ?? {})) {
      if (stateDef.enum?.length && stateDef.on_change) {
        out.push({
          namespace: host.namespace,
          objectKey: host.object_type,
          objectLabel: `${host.object_type} (${host.namespace})`,
          propertyKey: propKey,
          propertyLabel: propKey,
          enumValues: stateDef.enum,
          initialSupported: Boolean(stateDef.initial),
          alreadyTracked: logTypes.value.some(
            l =>
              l.source.namespace === host.namespace &&
              l.source.object_type === host.object_type &&
              l.source.property === propKey
          )
        })
      }
    }
  }
  return out
})

const availableSources = computed(() => {
  const base = props.entity
    ? eligibleSources.value.filter(s => s.namespace === 'domain' && s.objectKey === props.entity?.key)
    : eligibleSources.value
  return base.filter(s => !s.alreadyTracked)
})

const form = reactive({
  sourceKey: '',
  id: '',
  version: '1.0.0',
  readPolicy: '',
  retentionClass: 'audit',
  captureInitial: false,
  terminalValues: [] as string[]
})

const selectedSource = computed(() =>
  availableSources.value.find(s => `${s.namespace}:${s.objectKey}:${s.propertyKey}` === form.sourceKey)
)

function snakeCase(input: string): string {
  return input
    .replace(/([a-z0-9])([A-Z])/g, '$1_$2')
    .replace(/[^A-Za-z0-9_]+/g, '_')
    .replace(/^_+|_+$/g, '')
    .toLowerCase()
}

function applySourceDefaults(src?: EligibleEnumSource) {
  if (!src) return
  const objSnake = snakeCase(src.objectKey)
  const propSnake = snakeCase(src.propertyKey)
  form.id = `${objSnake}_${propSnake}_history`
  form.version = '1.0.0'
  form.readPolicy = `${objSnake}_history_read`
  form.retentionClass = 'audit'
  form.captureInitial = src.initialSupported
  form.terminalValues = []
}

function openCreateLogForProperty(prop?: DesignProperty) {
  actionError.value = ''
  const target =
    prop && props.entity
      ? availableSources.value.find(s => s.objectKey === props.entity?.key && s.propertyKey === prop.key)
      : availableSources.value[0]
  if (target) {
    form.sourceKey = `${target.namespace}:${target.objectKey}:${target.propertyKey}`
    applySourceDefaults(target)
  } else {
    form.sourceKey = ''
  }
  showCreateLogForm.value = true
}

watch(
  () => form.sourceKey,
  () => {
    if (selectedSource.value) applySourceDefaults(selectedSource.value)
  }
)

function toggleTerminal(val: string) {
  const idx = form.terminalValues.indexOf(val)
  if (idx >= 0) form.terminalValues.splice(idx, 1)
  else form.terminalValues.push(val)
}

async function submitLogObjectType() {
  const src = selectedSource.value
  if (!src) {
    actionError.value = '请选择一个尚未绑定留痕规则的枚举状态属性。'
    return
  }
  if (!form.id.trim() || !form.readPolicy.trim()) {
    actionError.value = '请填写日志对象类型标识与读取授权策略标识。'
    return
  }
  actionBusy.value = true
  actionError.value = ''
  try {
    const def: LogObjectTypeDef = {
      id: form.id.trim(),
      version: form.version.trim() || '1.0.0',
      kind: 'state_transition',
      source: {
        namespace: src.namespace,
        object_type: src.objectKey,
        property: src.propertyKey
      },
      capture: {
        initial: src.initialSupported ? form.captureInitial : false,
        on_change: true
      },
      read_policy: form.readPolicy.trim(),
      ...(form.retentionClass.trim() ? { retention_class: form.retentionClass.trim() } : {}),
      ...(form.terminalValues.length ? { semantics: { terminal_values: [...form.terminalValues] } } : {})
    }
    const next = await saveLogObjectType(props.draft, 'create', def.id, def)
    showCreateLogForm.value = false
    emit('updated', next, `已为 ${src.objectLabel}.${src.propertyLabel} 开启状态迁移留痕（草稿 r${next.revision}）`)
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : '保存日志对象类型失败。'
  } finally {
    actionBusy.value = false
  }
}

async function removeDraftLogType(item: LogObjectTypeDef) {
  if (publishedLogSet.value.has(item.id)) return
  actionBusy.value = true
  actionError.value = ''
  try {
    const next = await saveLogObjectType(props.draft, 'delete', item.id)
    emit('updated', next, `已从草稿移除日志留痕规则 ${item.id}（草稿 r${next.revision}）`)
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : '移除日志对象类型失败。'
  } finally {
    actionBusy.value = false
  }
}

async function runPrecheck() {
  if (props.mode !== 'global' || isReadOnlySnapshot.value) return
  precheckBusy.value = true
  precheckError.value = ''
  try {
    const res = await precheckOntologyDraft(props.draft)
    report.value = res
    if (!targetVersion.value || targetVersion.value === res.current_version) {
      targetVersion.value = res.suggested_version
    }
  } catch (err) {
    precheckError.value = err instanceof Error ? err.message : '执行草稿预检失败。'
  } finally {
    precheckBusy.value = false
  }
}

async function loadReleaseDiff() {
  if (props.mode !== 'global' || !diffFrom.value || !diffTo.value) return
  diffBusy.value = true
  actionError.value = ''
  try {
    diffReport.value = await diffOntologyReleases(diffFrom.value, diffTo.value)
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : '对比版本差异失败。'
  } finally {
    diffBusy.value = false
  }
}

function initDiffDefaults() {
  const list = releaseList.value
  const first = list[0]
  const second = list[1]
  if (second && first) {
    diffFrom.value = second.snapshot_digest
    diffTo.value = first.snapshot_digest
    void loadReleaseDiff()
  } else if (first) {
    diffFrom.value = first.snapshot_digest
    diffTo.value = 'draft'
    void loadReleaseDiff()
  }
}

watch(
  () => releaseList.value.map(r => r.snapshot_digest).join(','),
  () => {
    if (props.mode === 'global') initDiffDefaults()
  },
  { immediate: true }
)

watch([diffFrom, diffTo], ([f, t]) => {
  if (props.mode === 'global' && f && t) void loadReleaseDiff()
})

watch(
  () => [props.mode, props.draft.base, props.draft.revision, isReadOnlySnapshot.value],
  () => {
    acknowledgedImpact.value = false
    if (props.mode === 'global' && !isReadOnlySnapshot.value) void runPrecheck()
  },
  { immediate: true }
)

function compareWithActive(rel: ReleaseSummary) {
  activeSection.value = 'snapshots'
  diffFrom.value = rel.snapshot_digest
  diffTo.value = 'active'
}

async function openRollbackPreview(rel: ReleaseSummary) {
  rollbackTarget.value = rel
  rollbackPreview.value = undefined
  rollbackAckImpact.value = false
  rollbackNote.value = `向前安全回滚至历史快照 #${rel.seq} (v${rel.semver})`
  rollbackBusy.value = true
  actionError.value = ''
  try {
    const res = await previewOntologyRollback(activeBaseDigest.value, rel.snapshot_digest)
    rollbackPreview.value = res
    rollbackVersion.value = res.precheck.suggested_version
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : '回滚预检失败。'
    rollbackTarget.value = undefined
  } finally {
    rollbackBusy.value = false
  }
}

const rollbackHasImpactedViews = computed(() =>
  (rollbackPreview.value?.precheck.view_impacts ?? []).some(v => v.status === 'impacted')
)

const canConfirmRollback = computed(() => {
  const p = rollbackPreview.value
  if (!p || !p.can_publish || !p.precheck.ready || rollbackBusy.value || !rollbackVersion.value.trim()) return false
  if (rollbackHasImpactedViews.value && !rollbackAckImpact.value) return false
  return true
})

async function confirmRollback() {
  if (!rollbackTarget.value || !canConfirmRollback.value) return
  rollbackBusy.value = true
  actionError.value = ''
  try {
    const out = await executeOntologyRollback(
      activeBaseDigest.value,
      rollbackTarget.value.snapshot_digest,
      rollbackVersion.value.trim(),
      rollbackNote.value.trim() || undefined
    )
    rollbackTarget.value = undefined
    rollbackPreview.value = undefined
    emit('rolled-back', out)
  } catch (err) {
    actionError.value =
      err instanceof DesignError ? err.message : err instanceof Error ? err.message : '执行版本回滚失败。'
  } finally {
    rollbackBusy.value = false
  }
}

const hasImpactedViews = computed(() =>
  (report.value?.view_impacts ?? []).some(v => v.status === 'impacted')
)

const canConfirmMerge = computed(() => {
  const r = report.value
  if (!r || !r.dirty || !r.ready || !r.can_publish || actionBusy.value || !targetVersion.value.trim()) return false
  if (hasImpactedViews.value && !acknowledgedImpact.value) return false
  return true
})

async function confirmMergePublish() {
  if (!canConfirmMerge.value) return
  actionBusy.value = true
  actionError.value = ''
  try {
    const published = await publishOntologyDraft(
      props.draft,
      targetVersion.value.trim(),
      releaseSummary.value.trim() || undefined
    )
    releaseSummary.value = ''
    activeSection.value = 'snapshots'
    emit('published', published)
  } catch (err) {
    actionError.value =
      err instanceof DesignError ? err.message : err instanceof Error ? err.message : '发布失败，请刷新后重试。'
  } finally {
    actionBusy.value = false
  }
}

async function handleExportYaml() {
  downloading.value = true
  actionError.value = ''
  try {
    await downloadOntologyDraft(props.draft)
  } catch (err) {
    actionError.value = err instanceof Error ? err.message : '导出本体快照失败。'
  } finally {
    downloading.value = false
  }
}

function formatTime(iso: string): string {
  if (!iso) return '—'
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString('zh-CN', { hour12: false })
}

function formatActor(actor: string): string {
  if (!actor) return 'system'
  if (actor.startsWith('demo:')) return `演示会话 (${actor.slice(5, 11)})`
  return actor.length > 22 ? `${actor.slice(0, 18)}…` : actor
}

function releaseKindLabel(rel: ReleaseSummary): string {
  if (rel.release_kind === 'bootstrap') return '初始装载基线'
  if (rel.release_kind === 'rollback') return `向前回滚 ← v${rel.rollback_target || '?'}`
  return '在线发布'
}

const kindLabels: Record<string, string> = {
  entity: '对象类型',
  relation: '关系类型',
  struct: '结构体',
  interface: '接口契约',
  action: '行动类型',
  journey: '业务旅程',
  blueprint: '方案蓝图',
  log_object_type: '日志留痕类型',
  graph_template: '分析模板'
}

function diffCompatibility(item: DraftDiffItem): { label: string; tone: 'ok' | 'pending' | 'err' } {
  if (item.action === 'deleted') {
    return { label: '移除定义 · 需核对引用', tone: 'err' }
  }
  if (item.action === 'modified' && item.details?.some(d => d.includes('删除') || d.includes('类型'))) {
    return { label: '契约变更 · 需核对视图映射', tone: 'pending' }
  }
  return { label: '向后兼容演进', tone: 'ok' }
}

const standardLogFields = [
  { key: 'log_id', type: 'string', desc: '单条变更记录全局唯一标识（只追加不可改）' },
  { key: 'log_type_id', type: 'string', desc: '所属日志对象类型定义标识' },
  { key: 'source_object_id', type: 'object_ref', desc: '发生变化的来源业务对象主键' },
  { key: 'source_revision', type: 'int64', desc: '来源对象本次业务提交后的单调乐观锁版本号' },
  { key: 'previous_log_id', type: 'string?', desc: '同一对象该属性上一条日志指针（构成防篡改单向链）' },
  { key: 'before_value', type: 'enum', desc: '迁移前属性值（首次初始化捕获时为空）' },
  { key: 'after_value', type: 'enum', desc: '迁移后属性值（自动继承来源属性合法值域）' },
  { key: 'occurred_at', type: 'timestamp', desc: '业务事实变更生效时间（同事务提交）' },
  { key: 'actor_ref', type: 'principal_ref', desc: '执行本次正式 Action 或提交的具名主体' },
  { key: 'commit_ref', type: 'tx_ref', desc: '关联同一次业务事务的跨属性提交锚点' },
  { key: 'definition_version', type: 'semver', desc: '写入时生效的日志对象类型版本' }
]
</script>

<template>
  <div class="ov-bench">
    <!-- ===================================================================== -->
    <!-- MODE A: GLOBAL ONTOLOGY RELEASE SNAPSHOTS, DIFF, ROLLBACK & LOG TYPES -->
    <!-- ===================================================================== -->
    <template v-if="mode === 'global'">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>版本与留痕</h1>
          <span class="ov-branch-pill" title="当前在线生效本体版本">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path d="M6 3v12M18 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM6 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6Zm12-12a9 9 0 0 1-9 9" />
            </svg>
            <span>生效 v{{ activeSemver }}</span>
            <code>{{ activeBaseDigest.slice(0, 8) }}</code>
          </span>
          <span v-if="isReadOnlySnapshot && draft.viewing_release" class="oma-badge pending">
            只读回看快照 #{{ draft.viewing_release.seq }} · v{{ draft.viewing_release.semver }}
          </span>
          <span v-else class="oma-badge" :class="draft.dirty ? 'pending' : 'ok'">
            {{ draft.dirty ? `工作草稿 r${draft.revision} · 待发布` : `工作草稿 r${draft.revision} · 与生效版一致` }}
          </span>
        </div>

        <div class="oma-tools">
          <button
            v-if="isReadOnlySnapshot"
            type="button"
            class="oma-btn primary"
            @click="emit('switch-release', '')"
          >
            退出只读回看，返回工作草稿
          </button>
          <button
            v-if="!isReadOnlySnapshot && draft.can_write"
            type="button"
            class="oma-btn"
            :disabled="loading || downloading"
            @click="handleExportYaml"
          >
            {{ downloading ? '导出中…' : '导出当前 YAML' }}
          </button>
          <button
            v-if="!isReadOnlySnapshot && draft.can_write && draft.dirty"
            type="button"
            class="oma-btn danger"
            :disabled="loading || actionBusy"
            @click="emit('reset')"
          >
            重置草稿
          </button>
          <button type="button" class="oma-btn" :disabled="loading || precheckBusy" @click="emit('refresh'); runPrecheck()">
            刷新
          </button>
        </div>
      </header>

      <div v-if="actionError || precheckError" class="ov-alert is-error" role="alert">
        <span>{{ actionError || precheckError }}</span>
        <button type="button" class="oma-btn sm" @click="actionError = ''; precheckError = ''">关闭</button>
      </div>

      <!-- 4-Column Ontology Versioning Summary Strip -->
      <div class="ov-arch-strip" aria-label="本体设计版本与留痕总览">
        <div class="ov-arch-cell">
          <span>1. 历史发布快照库 (Release Snapshots)</span>
          <strong>已留存 {{ releaseList.length || 1 }} 个不可变版本（当前 v{{ activeSemver }}）</strong>
          <small class="is-ok">支持重启自动恢复、全站只读回看、任意两版 Diff 与安全回滚</small>
        </div>
        <div class="ov-arch-cell">
          <span>2. 工作草稿与发布门禁 (Draft Proposal)</span>
          <strong>
            {{
              isReadOnlySnapshot
                ? '当前处于历史快照只读浏览模式'
                : draft.dirty
                  ? `草稿 r${draft.revision} · ${report?.diffs.length ?? 0} 项待发变更`
                  : '草稿与线上生效快照一致'
            }}
          </strong>
          <small class="is-ok">单草稿乐观锁防覆盖 · 四道契约与视图兼容门禁</small>
        </div>
        <div class="ov-arch-cell">
          <span>3. 实例状态演化留痕 (OT.21 Log Objects)</span>
          <strong>{{ logTypes.length }} 项状态留痕规则（{{ eligibleSources.length }} 项枚举可配）</strong>
          <small class="is-ok">状态迁移已实现 · 标量/关系留痕待实现</small>
        </div>
        <div class="ov-arch-cell">
          <span>4. 事实双时间轴与封签重放 (RT.01 / RT.08)</span>
          <strong>Append-only 替代链 · 封签钉死快照摘要</strong>
          <small class="is-pending">异人双签审批与历史时点图切片：待实现</small>
        </div>
      </div>

      <!-- Sub-navigation Bar -->
      <div class="ov-subnav" role="tablist" aria-label="版本与留痕工作台视图">
        <button
          type="button"
          role="tab"
          class="ov-tab"
          :class="{ active: activeSection === 'snapshots' }"
          :aria-selected="activeSection === 'snapshots'"
          @click="activeSection = 'snapshots'"
        >
          <span>历史发布快照与对比回滚</span>
          <small>{{ releaseList.length || 1 }}</small>
        </button>
        <button
          type="button"
          role="tab"
          class="ov-tab"
          :class="{ active: activeSection === 'proposal' }"
          :aria-selected="activeSection === 'proposal'"
          @click="activeSection = 'proposal'"
        >
          <span>当前草稿发布预检</span>
          <small>{{ report?.diffs.length ?? (draft.dirty ? '!' : 0) }}</small>
        </button>
        <button
          type="button"
          role="tab"
          class="ov-tab"
          :class="{ active: activeSection === 'log_types' }"
          :aria-selected="activeSection === 'log_types'"
          @click="activeSection = 'log_types'"
        >
          <span>实例历史留痕类型 (Log Objects)</span>
          <small>{{ logTypes.length }}</small>
        </button>
      </div>

      <!-- ================================================================= -->
      <!-- TAB 1: HISTORICAL RELEASE SNAPSHOTS, TWO-VERSION DIFF & ROLLBACK  -->
      <!-- ================================================================= -->
      <div v-if="activeSection === 'snapshots'" class="ov-body">
        <div class="ov-section-bar">
          <h2>不可变历史发布快照列表 ({{ releaseList.length }})</h2>
          <span class="ov-hint">
            每次发布自动落库；点击「只读回看」可在左侧全部分类中浏览该历史版本定义，回滚采用向前发布新版本号且不删物理业务数据
          </span>
        </div>

        <div class="oma-table-wrap">
          <table class="oma-table" aria-label="本体历史发布快照表">
            <thead>
              <tr>
                <th>快照序号与版本</th>
                <th>发布来源</th>
                <th>内容哈希 (SHA-256)</th>
                <th>整包资产规模</th>
                <th>发布说明与责任人</th>
                <th>状态</th>
                <th class="col-right">回看 / 对比 / 回滚</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="rel in releaseList"
                :key="`${rel.seq}:${rel.snapshot_digest}`"
                :class="{ 'is-viewing-row': draft.viewing_release?.snapshot_digest === rel.snapshot_digest }"
              >
                <td class="ov-nowrap">
                  <div class="oma-name-stack">
                    <strong>#{{ rel.seq }} · <code>v{{ rel.semver }}</code></strong>
                    <span v-if="rel.parent_digest" class="ov-hint">父快照: <code>{{ rel.parent_digest.slice(0, 8) }}</code></span>
                  </div>
                </td>
                <td class="ov-nowrap">
                  <span class="ov-status-chip" :class="rel.release_kind === 'rollback' ? 'pending' : 'neutral'">
                    {{ releaseKindLabel(rel) }}
                  </span>
                </td>
                <td class="ov-nowrap"><code>{{ rel.snapshot_digest.slice(0, 12) }}…</code></td>
                <td class="ov-nowrap">
                  {{ rel.entity_count }} 对象 · {{ rel.relation_count }} 关系 · {{ rel.action_count }} 行动 · {{ rel.log_count }} 留痕
                </td>
                <td>
                  <div class="oma-name-stack ov-summary-cell">
                    <span>{{ rel.summary || `发布本体版本 v${rel.semver}` }}</span>
                    <span class="ov-hint">{{ formatActor(rel.published_by) }} · {{ formatTime(rel.published_at) }}</span>
                  </div>
                </td>
                <td class="ov-nowrap">
                  <span v-if="rel.active" class="ov-status-chip ok">在线生效中</span>
                  <span v-else class="ov-status-chip neutral">历史归档快照</span>
                </td>
                <td class="col-right ov-nowrap">
                  <div class="ov-row-actions">
                    <button
                      v-if="draft.viewing_release?.snapshot_digest === rel.snapshot_digest"
                      type="button"
                      class="oma-btn sm primary"
                      @click="emit('switch-release', '')"
                    >
                      返回草稿
                    </button>
                    <button
                      v-else
                      type="button"
                      class="oma-btn sm"
                      @click="emit('switch-release', rel.snapshot_digest)"
                    >
                      只读回看
                    </button>
                    <button
                      v-if="!rel.active"
                      type="button"
                      class="oma-btn sm"
                      @click="compareWithActive(rel)"
                    >
                      对比生效版
                    </button>
                    <button
                      v-if="!rel.active && (canPublish || draft.can_publish)"
                      type="button"
                      class="oma-btn sm danger"
                      :disabled="rollbackBusy"
                      @click="openRollbackPreview(rel)"
                    >
                      回滚至此版…
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Inline Safe Forward-Rollback Precheck Panel -->
        <div v-if="rollbackTarget" class="ov-rollback-panel" role="region" aria-label="安全向前回滚预检">
          <div class="ov-section-bar">
            <div class="ov-bar-title">
              <h2>
                安全向前回滚预检：从当前生效 v{{ activeSemver }} 回滚至快照 #{{ rollbackTarget.seq }} (v{{ rollbackTarget.semver }})
              </h2>
              <span class="ov-status-chip info">Forward-Rollback · 不覆盖历史序号、不删物理库客户数据</span>
            </div>
            <button type="button" class="oma-btn sm" :disabled="rollbackBusy" @click="rollbackTarget = undefined; rollbackPreview = undefined">
              取消回滚
            </button>
          </div>

          <div v-if="rollbackBusy && !rollbackPreview" class="oma-empty" role="status">
            正在对目标历史快照执行四道门禁与场景视图兼容性试算…
          </div>

          <template v-else-if="rollbackPreview">
            <div v-if="rollbackPreview.preserved_log_types?.length" class="ov-preserve-banner">
              已自动延续保留当前已生效的审计留痕契约（<code>{{ rollbackPreview.preserved_log_types.join(', ') }}</code>），防止合规审计日志断链。
            </div>

            <div class="ov-merge-bar">
              <div class="ov-merge-left">
                <span
                  class="ov-status-chip"
                  :class="!rollbackPreview.precheck.dirty ? 'neutral' : rollbackPreview.precheck.blocking_count ? 'err' : 'ok'"
                >
                  {{
                    !rollbackPreview.precheck.dirty
                      ? '目标快照与当前生效版结构一致，无需回滚'
                      : rollbackPreview.precheck.blocking_count
                        ? `${rollbackPreview.precheck.blocking_count} 项门禁阻断`
                        : `预检通过 · 涉及 ${rollbackPreview.precheck.diffs.length} 项契约恢复`
                  }}
                </span>
                <label class="ov-ver-label">
                  <span>新发布版本号</span>
                  <input v-model.trim="rollbackVersion" class="ov-input sm is-mono" maxlength="64" />
                </label>
                <label class="ov-ver-label">
                  <span>回滚说明</span>
                  <input v-model.trim="rollbackNote" class="ov-input md" maxlength="200" />
                </label>
              </div>
              <div class="ov-merge-right">
                <label v-if="rollbackHasImpactedViews" class="ov-ack">
                  <input v-model="rollbackAckImpact" type="checkbox" />
                  <span>我已确认受影响场景视图需在回滚后调整字段</span>
                </label>
                <button
                  type="button"
                  class="oma-btn primary"
                  :disabled="!canConfirmRollback"
                  @click="confirmRollback"
                >
                  {{ rollbackBusy ? '正在激活回滚快照…' : `确认发布回滚版本 v${rollbackVersion}` }}
                </button>
              </div>
            </div>
          </template>
        </div>

        <!-- Any-Two-Versions Structural AST Diff Bar & Table -->
        <div class="ov-section-bar">
          <div class="ov-bar-title">
            <h2>任意两版本体契约 Diff 对比</h2>
            <template v-if="diffReport">
              <span class="ov-status-chip ok">+ 新增 {{ diffReport.added_count }}</span>
              <span class="ov-status-chip info">~ 修改 {{ diffReport.modified_count }}</span>
              <span class="ov-status-chip err">- 删除 {{ diffReport.deleted_count }}</span>
            </template>
          </div>

          <div class="ov-diff-selectors">
            <label class="ov-ver-label">
              <span>基准版本</span>
              <select v-model="diffFrom" class="ov-select auto" aria-label="Diff 基准版本">
                <option value="active">当前在线生效版 (v{{ activeSemver }})</option>
                <option v-for="r in releaseList" :key="`from-${r.snapshot_digest}`" :value="r.snapshot_digest">
                  快照 #{{ r.seq }} · v{{ r.semver }} ({{ r.snapshot_digest.slice(0, 8) }})
                </option>
                <option value="draft">当前工作草稿 (r{{ draft.revision }})</option>
              </select>
            </label>
            <span aria-hidden="true">→</span>
            <label class="ov-ver-label">
              <span>对比目标</span>
              <select v-model="diffTo" class="ov-select auto" aria-label="Diff 对比目标版本">
                <option value="draft">当前工作草稿 (r{{ draft.revision }})</option>
                <option value="active">当前在线生效版 (v{{ activeSemver }})</option>
                <option v-for="r in releaseList" :key="`to-${r.snapshot_digest}`" :value="r.snapshot_digest">
                  快照 #{{ r.seq }} · v{{ r.semver }} ({{ r.snapshot_digest.slice(0, 8) }})
                </option>
              </select>
            </label>
          </div>
        </div>

        <div v-if="diffBusy" class="oma-empty" role="status">正在计算两版结构化 AST 差异…</div>
        <div v-else-if="diffReport && !diffReport.diffs.length" class="oma-empty">
          <strong>「{{ diffReport.from_label }}」与「{{ diffReport.to_label }}」之间无契约差异</strong>
          <span>选择不同历史快照或修改工作草稿后，可在此精确对比对象、属性、关系、行动与留痕规则的增删改明细。</span>
        </div>
        <div v-else-if="diffReport" class="oma-table-wrap">
          <table class="oma-table" aria-label="两版本体结构化差异表">
            <thead>
              <tr>
                <th>变更资源与标识</th>
                <th>资源类别</th>
                <th>变更动作</th>
                <th>兼容性分级</th>
                <th>字段级变更明细</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in diffReport.diffs" :key="`cmp-${item.kind}:${item.key}`">
                <td>
                  <div class="oma-name-cell">
                    <OntologyBadge
                      :kind="item.key"
                      :resource="item.kind === 'entity' ? 'object' : item.kind === 'relation' ? 'relation' : 'property'"
                      :size="22"
                    />
                    <div class="oma-name-stack">
                      <strong>{{ item.label }}</strong>
                      <code>{{ item.key }}</code>
                    </div>
                  </div>
                </td>
                <td class="ov-nowrap">{{ kindLabels[item.kind] || item.kind }}</td>
                <td class="ov-nowrap">
                  <span
                    class="ov-status-chip"
                    :class="item.action === 'added' ? 'ok' : item.action === 'deleted' ? 'err' : 'info'"
                  >
                    {{ item.action === 'added' ? '新增' : item.action === 'deleted' ? '删除' : '修改' }}
                  </span>
                </td>
                <td class="ov-nowrap">
                  <span class="ov-status-chip" :class="diffCompatibility(item).tone">
                    {{ diffCompatibility(item).label }}
                  </span>
                </td>
                <td>
                  <ul v-if="item.details?.length" class="ov-diff-details">
                    <li v-for="(d, idx) in item.details" :key="idx">{{ d }}</li>
                  </ul>
                  <span v-else class="ov-hint">
                    {{ item.kind === 'log_object_type' ? '状态迁移留痕契约变更' : '定义元数据变更' }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- ================================================================= -->
      <!-- TAB 2: CURRENT WORKING DRAFT PROPOSAL & PUBLISH GATES             -->
      <!-- ================================================================= -->
      <div v-else-if="activeSection === 'proposal'" class="ov-body">
        <div v-if="isReadOnlySnapshot && draft.viewing_release" class="oma-empty">
          <strong>当前正在只读回看历史快照 #{{ draft.viewing_release.seq }} (v{{ draft.viewing_release.semver }})</strong>
          <button type="button" class="oma-btn primary" @click="emit('switch-release', '')">
            切换回工作草稿以预检或发布新版本
          </button>
        </div>

        <div v-else-if="precheckBusy && !report" class="oma-empty" role="status">
          正在对比当前工作草稿与在线生效版本的契约差异及下游影响…
        </div>

        <template v-else-if="report">
          <div class="ov-merge-bar">
            <div class="ov-merge-left">
              <span class="ov-status-chip" :class="!report.dirty ? 'neutral' : report.blocking_count ? 'err' : 'ok'">
                {{
                  !report.dirty
                    ? '工作草稿无未发布变更'
                    : report.blocking_count
                      ? `${report.blocking_count} 项门禁阻断`
                      : `全部门禁通过 · 可发布新快照`
                }}
              </span>
              <span class="ov-ver-step">
                <code>v{{ report.current_version }}</code>
                <span aria-hidden="true">→</span>
                <label class="ov-ver-label">
                  <span>新版本号</span>
                  <input
                    v-model.trim="targetVersion"
                    class="ov-input sm is-mono"
                    maxlength="64"
                    :disabled="!report.dirty || !report.can_publish || actionBusy"
                    :placeholder="report.suggested_version"
                  />
                </label>
                <label class="ov-ver-label">
                  <span>发布说明</span>
                  <input
                    v-model.trim="releaseSummary"
                    class="ov-input md"
                    maxlength="200"
                    :disabled="!report.dirty || !report.can_publish || actionBusy"
                    placeholder="记录本次模型演进重点"
                  />
                </label>
              </span>
            </div>

            <div class="ov-merge-right">
              <label v-if="hasImpactedViews && report.dirty && report.can_publish" class="ov-ack">
                <input v-model="acknowledgedImpact" type="checkbox" />
                <span>已确认下游受影响场景视图需在发布后重配失效字段</span>
              </label>
              <button
                v-if="report.can_publish"
                type="button"
                class="oma-btn primary"
                :disabled="!canConfirmMerge"
                @click="confirmMergePublish"
              >
                {{ actionBusy ? '正在发布落库…' : '发布新快照并切换生效本体' }}
              </button>
              <span v-else class="ov-hint">当前身份仅可预检与导出，需 publish 权限执行发布</span>
            </div>
          </div>

          <div class="oma-table-wrap">
            <table class="oma-table" aria-label="本体草稿发布门禁检查">
              <thead>
                <tr>
                  <th>预检门禁项</th>
                  <th>核验状态</th>
                  <th>契约与迁移检查详情</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="gate in report.gates" :key="gate.id">
                  <td><strong>{{ gate.label }}</strong></td>
                  <td class="ov-nowrap">
                    <span
                      class="ov-status-chip"
                      :class="gate.status === 'passed' ? 'ok' : gate.status === 'blocked' ? 'err' : 'pending'"
                    >
                      {{ gate.status === 'passed' ? '通过' : gate.status === 'blocked' ? '阻断' : '提示' }}
                    </span>
                  </td>
                  <td>{{ gate.detail }}</td>
                </tr>
                <tr>
                  <td><strong>异人双签审批策略 (Peer-Review Policy)</strong></td>
                  <td class="ov-nowrap"><span class="ov-status-chip pending">待实现</span></td>
                  <td>破坏性 Schema 变更强制指定第二位领域架构师审批签字后再激活（当前按 publish 权限直接发布落库）。</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="ov-section-bar">
            <h2>当前工作草稿待发布变更清单 ({{ report.diffs.length }})</h2>
          </div>

          <div v-if="!report.diffs.length" class="oma-empty">
            <strong>当前工作草稿与在线生效版 v{{ report.current_version }} 完全一致</strong>
            <span>在对象类型、关系类型或实例留痕中修改草稿后，此处会实时列出待发布差异，发布后自动追加至历史快照库。</span>
          </div>

          <div v-else class="oma-table-wrap">
            <table class="oma-table" aria-label="草稿契约差异明细">
              <thead>
                <tr>
                  <th>变更资源与标识</th>
                  <th>资源类别</th>
                  <th>变更动作</th>
                  <th>兼容性分级</th>
                  <th>字段级变更明细</th>
                  <th class="col-right">定位</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="item in report.diffs" :key="`${item.kind}:${item.key}`">
                  <td>
                    <div class="oma-name-cell">
                      <OntologyBadge
                        :kind="item.key"
                        :resource="item.kind === 'entity' ? 'object' : item.kind === 'relation' ? 'relation' : 'property'"
                        :size="22"
                      />
                      <div class="oma-name-stack">
                        <strong>{{ item.label }}</strong>
                        <code>{{ item.key }}</code>
                      </div>
                    </div>
                  </td>
                  <td class="ov-nowrap">{{ kindLabels[item.kind] || item.kind }}</td>
                  <td class="ov-nowrap">
                    <span
                      class="ov-status-chip"
                      :class="item.action === 'added' ? 'ok' : item.action === 'deleted' ? 'err' : 'info'"
                    >
                      {{ item.action === 'added' ? '新增' : item.action === 'deleted' ? '删除' : '修改' }}
                    </span>
                  </td>
                  <td class="ov-nowrap">
                    <span class="ov-status-chip" :class="diffCompatibility(item).tone">
                      {{ diffCompatibility(item).label }}
                    </span>
                  </td>
                  <td>
                    <ul v-if="item.details?.length" class="ov-diff-details">
                      <li v-for="(d, idx) in item.details" :key="idx">{{ d }}</li>
                    </ul>
                    <span v-else class="ov-hint">
                      {{ item.kind === 'log_object_type' ? '声明模型驱动状态迁移留痕计划（发布后即时编译生效）' : '结构元数据更新' }}
                    </span>
                  </td>
                  <td class="col-right">
                    <button
                      v-if="item.kind === 'entity' && item.action !== 'deleted'"
                      type="button"
                      class="oma-btn sm"
                      @click="emit('open-entity', item.key)"
                    >
                      查看对象 →
                    </button>
                    <button
                      v-else-if="item.kind === 'relation' && item.action !== 'deleted'"
                      type="button"
                      class="oma-btn sm"
                      @click="emit('open-relation', item.key)"
                    >
                      查看关系 →
                    </button>
                    <button
                      v-else-if="item.kind === 'log_object_type'"
                      type="button"
                      class="oma-btn sm"
                      @click="activeSection = 'log_types'"
                    >
                      查看留痕 →
                    </button>
                    <span v-else class="ov-hint">—</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>
      </div>

      <!-- ================================================================= -->
      <!-- TAB 3: INSTANCE EDIT HISTORY & LOG OBJECT TYPES (OT.21)           -->
      <!-- ================================================================= -->
      <div v-else class="ov-body">
        <div class="ov-section-bar">
          <div class="ov-bar-title">
            <h2>对象实例历史留痕类型 (Log Object Types · OT.21)</h2>
            <span class="ov-status-chip ok">State Transition 状态迁移：已实现</span>
            <span class="ov-status-chip pending">Property Change 标量属性变更：待实现</span>
            <span class="ov-status-chip pending">Link Change 关系边变更：待实现</span>
          </div>
          <div class="oma-tools">
            <button type="button" class="oma-btn sm" @click="showStandardSchema = !showStandardSchema">
              {{ showStandardSchema ? '收起平台标准日志字段' : '查看 11 项自动生成日志字段' }}
            </button>
            <button
              v-if="draft.can_write && !isReadOnlySnapshot"
              type="button"
              class="oma-btn sm primary"
              :disabled="!availableSources.length || actionBusy"
              @click="showCreateLogForm ? (showCreateLogForm = false) : openCreateLogForProperty()"
            >
              {{ showCreateLogForm ? '收起配置' : '＋ 新增状态留痕规则' }}
            </button>
          </div>
        </div>

        <form v-if="showCreateLogForm && !isReadOnlySnapshot" class="ov-inline-form" @submit.prevent="submitLogObjectType">
          <div class="ov-form-grid">
            <label class="ov-field">
              <span>选择要跟踪历史的对象枚举属性</span>
              <select v-model="form.sourceKey" class="ov-select" required>
                <option value="" disabled>请选择对象枚举状态属性…</option>
                <option
                  v-for="s in availableSources"
                  :key="`${s.namespace}:${s.objectKey}:${s.propertyKey}`"
                  :value="`${s.namespace}:${s.objectKey}:${s.propertyKey}`"
                >
                  {{ s.objectLabel }} · {{ s.propertyLabel }} ({{ s.propertyKey }}: {{ s.enumValues.join(' / ') }})
                </option>
              </select>
            </label>
            <label class="ov-field">
              <span>日志对象类型标识 (log_type_id)</span>
              <input v-model.trim="form.id" class="ov-input is-mono" required maxlength="128" />
            </label>
            <label class="ov-field">
              <span>历史读取权限策略标识 (read_policy)</span>
              <input v-model.trim="form.readPolicy" class="ov-input is-mono" required maxlength="128" />
            </label>
            <label class="ov-field">
              <span>保留分级与定义版本</span>
              <div class="ov-pair-inputs">
                <input v-model.trim="form.retentionClass" class="ov-input is-mono" placeholder="audit" maxlength="64" />
                <input v-model.trim="form.version" class="ov-input is-mono" placeholder="1.0.0" maxlength="32" required />
              </div>
            </label>
          </div>

          <div v-if="selectedSource" class="ov-enum-picker">
            <span>终态枚举值标记（可选）：</span>
            <div class="ov-chip-group">
              <button
                v-for="val in selectedSource.enumValues"
                :key="val"
                type="button"
                class="ov-enum-btn"
                :class="{ selected: form.terminalValues.includes(val) }"
                @click="toggleTerminal(val)"
              >
                <code>{{ val }}</code>
              </button>
            </div>
          </div>

          <div class="ov-form-foot">
            <span class="ov-hint">
              采用逻辑类型独立、物理存储共享设计：不复制完整实体快照，仅在业务事务实际改变该枚举值时同事务追加增量记录。
            </span>
            <div class="oma-tools">
              <button type="button" class="oma-btn sm" @click="showCreateLogForm = false">取消</button>
              <button type="submit" class="oma-btn sm primary" :disabled="actionBusy">保存至工作草稿</button>
            </div>
          </div>
        </form>

        <div v-if="showStandardSchema" class="oma-table-wrap ov-subtable">
          <table class="oma-table" aria-label="平台自动维护的 11 项日志标准属性">
            <thead>
              <tr>
                <th>平台标准属性（无需手工建模）</th>
                <th>类型</th>
                <th>底层版本与审计语义</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="col in standardLogFields" :key="col.key">
                <td><code>{{ col.key }}</code></td>
                <td><code>{{ col.type }}</code></td>
                <td>{{ col.desc }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="!logTypes.length" class="oma-empty">
          <strong>当前模型尚未开启任何属性历史留痕</strong>
          <span>
            默认不跟踪未声明的属性以避免存储膨胀。点击右上角「＋ 新增状态留痕规则」，或在具体对象类型的「版本与历史留痕」页签中按属性开启。
          </span>
        </div>

        <div v-else class="oma-table-wrap">
          <table class="oma-table" aria-label="日志对象类型目录">
            <thead>
              <tr>
                <th>日志对象类型与自动关联边</th>
                <th>跟踪对象与属性</th>
                <th>捕获模式与终态</th>
                <th>读取授权策略</th>
                <th>版本状态</th>
                <th class="col-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="lt in logTypes" :key="lt.id">
                <td>
                  <div class="oma-name-stack">
                    <strong><code>{{ lt.id }}</code> · v{{ lt.version }}</strong>
                    <span class="ov-hint">只读关联边: <code>history_{{ lt.id }}</code> (1:N)</span>
                  </div>
                </td>
                <td>
                  <div class="oma-name-stack">
                    <strong>{{ lt.source.object_type }}.{{ lt.source.property }}</strong>
                    <span class="ov-hint">命名空间: <code>{{ lt.source.namespace }}</code></span>
                  </div>
                </td>
                <td>
                  <div class="oma-name-stack">
                    <span>
                      <code>on_change={{ lt.capture.on_change }}</code>
                      <template v-if="lt.capture.initial"> · <code>initial=true</code></template>
                    </span>
                    <span v-if="lt.semantics?.terminal_values?.length" class="ov-hint">
                      终态: <code>{{ lt.semantics.terminal_values.join(', ') }}</code>
                    </span>
                  </div>
                </td>
                <td>
                  <code>{{ lt.read_policy }}</code>
                  <span v-if="lt.retention_class" class="ov-hint"> · 保留级 {{ lt.retention_class }}</span>
                </td>
                <td class="ov-nowrap">
                  <span v-if="publishedLogSet.has(lt.id)" class="ov-status-chip ok">已生效锁定</span>
                  <span v-else class="ov-status-chip pending">草稿新增</span>
                </td>
                <td class="col-right ov-nowrap">
                  <div class="ov-row-actions">
                    <button
                      v-if="lt.source.namespace === 'domain'"
                      type="button"
                      class="oma-btn sm"
                      @click="emit('open-entity', lt.source.object_type)"
                    >
                      所属对象 →
                    </button>
                    <button
                      v-if="draft.can_write && !isReadOnlySnapshot && !publishedLogSet.has(lt.id)"
                      type="button"
                      class="oma-btn sm danger"
                      :disabled="actionBusy"
                      @click="removeDraftLogType(lt)"
                    >
                      移除草稿
                    </button>
                    <span v-else-if="publishedLogSet.has(lt.id)" class="ov-hint">防篡改锁定</span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- ===================================================================== -->
    <!-- MODE B: SINGLE OBJECT TYPE VERSIONING & EDIT HISTORY TAB (IN-ENTITY)  -->
    <!-- ===================================================================== -->
    <template v-else-if="entity">
      <div v-if="actionError" class="ov-alert is-error" role="alert">
        <span>{{ actionError }}</span>
        <button type="button" class="oma-btn sm" @click="actionError = ''">关闭</button>
      </div>

      <div class="ov-arch-strip" aria-label="当前对象版本与留痕摘要">
        <div class="ov-arch-cell">
          <span>当前查看快照基线</span>
          <strong>
            {{
              draft.viewing_release
                ? `历史快照 #${draft.viewing_release.seq} · v${draft.viewing_release.semver}`
                : `生效 v${activeSemver} (${activeBaseDigest.slice(0, 8)})`
            }}
          </strong>
          <small :class="entity.changed ? 'is-pending' : 'is-ok'">
            {{
              draft.viewing_release
                ? '只读历史快照回看模式'
                : entity.changed
                  ? `当前对象在草稿 r${draft.revision} 中有未发布改动`
                  : '与线上生效契约一致'
            }}
          </small>
        </div>
        <div class="ov-arch-cell">
          <span>主键身份锚点锁</span>
          <strong><code>{{ entity.primary_keys.join(' + ') || '未指定' }}</code></strong>
          <small class="is-ok">已锁定 · 禁止删除或篡改主键类型</small>
        </div>
        <div class="ov-arch-cell">
          <span>实例乐观锁与属性留痕</span>
          <strong>{{ entityLogs.length }} 项属性已开启留痕</strong>
          <small class="is-ok">单调修订号 source_revision 防并发覆盖</small>
        </div>
        <div class="ov-arch-cell">
          <span>下游血缘影响面</span>
          <strong>{{ entity.usages?.length || 0 }} 处消费引用</strong>
          <small class="is-pending">实例时间切片回看：待实现</small>
        </div>
      </div>

      <div class="ov-body">
        <div class="ov-section-bar">
          <div class="ov-bar-title">
            <h2>{{ entity.label }} ({{ entity.key }}) · 属性级历史跟踪配置</h2>
            <span class="ov-hint">与全局「版本与留痕 → 实例历史留痕类型」操作同一份模型契约</span>
          </div>
          <button
            v-if="draft.can_write && !isReadOnlySnapshot && availableSources.length"
            type="button"
            class="oma-btn sm primary"
            @click="showCreateLogForm ? (showCreateLogForm = false) : openCreateLogForProperty()"
          >
            {{ showCreateLogForm ? '收起配置' : '＋ 开启枚举状态留痕' }}
          </button>
        </div>

        <form v-if="showCreateLogForm && !isReadOnlySnapshot" class="ov-inline-form" @submit.prevent="submitLogObjectType">
          <div class="ov-form-grid">
            <label class="ov-field">
              <span>本对象可跟踪枚举属性</span>
              <select v-model="form.sourceKey" class="ov-select" required>
                <option
                  v-for="s in availableSources"
                  :key="`${s.namespace}:${s.objectKey}:${s.propertyKey}`"
                  :value="`${s.namespace}:${s.objectKey}:${s.propertyKey}`"
                >
                  {{ s.propertyLabel }} ({{ s.propertyKey }}: {{ s.enumValues.join(' / ') }})
                </option>
              </select>
            </label>
            <label class="ov-field">
              <span>日志对象类型标识</span>
              <input v-model.trim="form.id" class="ov-input is-mono" required maxlength="128" />
            </label>
            <label class="ov-field">
              <span>历史读取权限策略</span>
              <input v-model.trim="form.readPolicy" class="ov-input is-mono" required maxlength="128" />
            </label>
            <label class="ov-field">
              <span>保留分级与定义版本</span>
              <div class="ov-pair-inputs">
                <input v-model.trim="form.retentionClass" class="ov-input is-mono" placeholder="audit" />
                <input v-model.trim="form.version" class="ov-input is-mono" required />
              </div>
            </label>
          </div>

          <div v-if="selectedSource" class="ov-enum-picker">
            <span>标记终态值（可选）：</span>
            <div class="ov-chip-group">
              <button
                v-for="val in selectedSource.enumValues"
                :key="val"
                type="button"
                class="ov-enum-btn"
                :class="{ selected: form.terminalValues.includes(val) }"
                @click="toggleTerminal(val)"
              >
                <code>{{ val }}</code>
              </button>
            </div>
          </div>

          <div class="ov-form-foot">
            <span class="ov-hint">发布本体后自动编译日志捕获计划，正式行动修改该属性时同事务追加历史记录。</span>
            <div class="oma-tools">
              <button type="button" class="oma-btn sm" @click="showCreateLogForm = false">取消</button>
              <button type="submit" class="oma-btn sm primary" :disabled="actionBusy">保存至工作草稿</button>
            </div>
          </div>
        </form>

        <div class="oma-table-wrap">
          <table class="oma-table" aria-label="对象属性版本与历史跟踪矩阵">
            <thead>
              <tr>
                <th>属性名称与标识</th>
                <th>数据类型与值域</th>
                <th>实例留痕与版本机制</th>
                <th>关联日志类型 / 读取策略</th>
                <th class="col-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in entity.properties" :key="p.key">
                <td>
                  <div class="oma-name-stack">
                    <strong>{{ p.label }}</strong>
                    <code>{{ p.key }}</code>
                  </div>
                </td>
                <td>
                  <div class="oma-name-stack">
                    <code>{{ p.struct_ref ? `${p.type}<${p.struct_ref}>` : p.type }}</code>
                    <span v-if="p.enum_values?.length" class="ov-hint">
                      值域: {{ p.enum_values.join(' | ') }}
                    </span>
                  </div>
                </td>
                <td>
                  <span v-if="entity.primary_keys.includes(p.key)" class="ov-status-chip info">
                    主键锚点 · 创建后不可变
                  </span>
                  <span
                    v-else-if="logByEntityProperty.get(`${entity.key}.${p.key}`)"
                    class="ov-status-chip ok"
                  >
                    已开启状态迁移留痕 ({{ publishedLogSet.has(logByEntityProperty.get(`${entity.key}.${p.key}`)!.id) ? '已生效' : '草稿' }})
                  </span>
                  <span v-else-if="p.enum_values?.length" class="ov-status-chip neutral">
                    关闭（支持开启状态迁移留痕）
                  </span>
                  <span v-else class="ov-status-chip pending">
                    标量属性变更日志：待实现
                  </span>
                </td>
                <td>
                  <template v-if="logByEntityProperty.get(`${entity.key}.${p.key}`)">
                    <div class="oma-name-stack">
                      <code>{{ logByEntityProperty.get(`${entity.key}.${p.key}`)!.id }}</code>
                      <span class="ov-hint">
                        策略: <code>{{ logByEntityProperty.get(`${entity.key}.${p.key}`)!.read_policy }}</code>
                      </span>
                    </div>
                  </template>
                  <span v-else class="ov-hint">
                    {{
                      entity.primary_keys.includes(p.key)
                        ? '作为 source_object_id 关联全部日志'
                        : p.enum_values?.length
                          ? '默认不落历史表'
                          : '采信事实走 Fact 替代链；通用列留痕待实现'
                    }}
                  </span>
                </td>
                <td class="col-right">
                  <template v-if="!entity.primary_keys.includes(p.key) && p.enum_values?.length && !isReadOnlySnapshot">
                    <button
                      v-if="!logByEntityProperty.get(`${entity.key}.${p.key}`) && draft.can_write"
                      type="button"
                      class="oma-btn sm"
                      :disabled="actionBusy"
                      @click="openCreateLogForProperty(p)"
                    >
                      开启留痕
                    </button>
                    <button
                      v-else-if="
                        logByEntityProperty.get(`${entity.key}.${p.key}`) &&
                        !publishedLogSet.has(logByEntityProperty.get(`${entity.key}.${p.key}`)!.id) &&
                        draft.can_write
                      "
                      type="button"
                      class="oma-btn sm danger"
                      :disabled="actionBusy"
                      @click="removeDraftLogType(logByEntityProperty.get(`${entity.key}.${p.key}`)!)"
                    >
                      移除草稿
                    </button>
                    <span v-else class="ov-hint">已生效锁定</span>
                  </template>
                  <span v-else class="ov-hint">—</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.ov-bench {
  --ov-ok: #047857;
  --ov-ok-bg: rgba(16, 185, 129, 0.11);
  --ov-ok-bd: rgba(16, 185, 129, 0.28);
  --ov-warn: #b45309;
  --ov-warn-bg: rgba(245, 158, 11, 0.13);
  --ov-warn-bd: rgba(245, 158, 11, 0.3);
  --ov-err: #b91c1c;
  --ov-err-bg: rgba(239, 68, 68, 0.1);
  --ov-err-bd: rgba(239, 68, 68, 0.28);

  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  font-variant-numeric: tabular-nums;
}

html[data-theme='dark'] .ov-bench {
  --ov-ok: #34d399;
  --ov-ok-bg: rgba(16, 185, 129, 0.16);
  --ov-ok-bd: rgba(52, 211, 153, 0.32);
  --ov-warn: #fcd34d;
  --ov-warn-bg: rgba(245, 158, 11, 0.18);
  --ov-warn-bd: rgba(252, 211, 77, 0.34);
  --ov-err: #fca5a5;
  --ov-err-bg: rgba(239, 68, 68, 0.18);
  --ov-err-bd: rgba(248, 113, 113, 0.34);
}

.ov-branch-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 24px;
  padding: 0 9px;
  border: 1px solid var(--om-border);
  border-radius: 5px;
  background: var(--om-surface-2);
  color: var(--om-ink);
  font-size: 12px;
  font-weight: 600;
}

.ov-branch-pill svg {
  width: 13.5px;
  height: 13.5px;
  fill: none;
  stroke: var(--om-accent);
  stroke-width: 1.8;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.ov-branch-pill code {
  color: var(--om-sub);
  font-family: var(--om-mono);
  font-size: 11px;
  font-weight: 500;
}

.ov-alert {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 20px;
  border-bottom: 1px solid var(--om-border);
  font-size: 12.5px;
}

.ov-alert.is-error {
  background: var(--ov-err-bg);
  color: var(--ov-err);
}

.ov-arch-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface);
}

.ov-arch-cell {
  padding: 11px 18px;
  border-right: 1px solid var(--om-border);
  display: grid;
  gap: 3px;
  align-content: start;
}

.ov-arch-cell:last-child {
  border-right: 0;
}

.ov-arch-cell > span {
  font-size: 11.5px;
  color: var(--om-sub);
}

.ov-arch-cell > strong {
  font-size: 13px;
  font-weight: 640;
  color: var(--om-ink);
}

.ov-arch-cell > small {
  font-size: 11.5px;
  color: var(--om-sub);
}

.ov-arch-cell > small.is-ok {
  color: var(--ov-ok);
}

.ov-arch-cell > small.is-pending {
  color: var(--ov-warn);
}

.ov-subnav {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 0 18px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface-2);
}

.ov-tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 38px;
  padding: 0 12px;
  border: 0;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--om-sub);
  font: 560 12.5px/1 var(--om-font);
  cursor: pointer;
}

.ov-tab:hover {
  color: var(--om-ink);
}

.ov-tab.active {
  color: var(--om-accent);
  border-bottom-color: var(--om-accent);
  font-weight: 640;
}

.ov-tab small {
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--om-surface);
  border: 1px solid var(--om-border);
  font-size: 11px;
  color: inherit;
}

.ov-body {
  display: flex;
  flex-direction: column;
  flex: 1;
}

.is-viewing-row {
  background: var(--om-wash);
}

.ov-rollback-panel {
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface);
}

.ov-preserve-banner {
  padding: 8px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--ov-warn-bg);
  color: var(--ov-warn);
  font-size: 12px;
}

.ov-diff-selectors {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.ov-merge-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 16px;
  padding: 10px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface);
}

.ov-merge-left,
.ov-merge-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.ov-ver-step {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12.5px;
}

.ov-ver-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 580;
  color: var(--om-ink-2);
}

.ov-ack {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--ov-warn);
  cursor: pointer;
}

.ov-section-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 14px;
  padding: 11px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface-2);
}

.ov-bar-title {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.ov-section-bar h2 {
  margin: 0;
  font-size: 13px;
  font-weight: 650;
  color: var(--om-ink);
}

.ov-status-chip {
  display: inline-flex;
  align-items: center;
  height: 22px;
  padding: 0 8px;
  border-radius: 4px;
  border: 1px solid var(--om-border);
  background: var(--om-surface-2);
  color: var(--om-sub);
  font-size: 11.5px;
  font-weight: 600;
  white-space: nowrap;
}

.ov-status-chip.ok {
  color: var(--ov-ok);
  background: var(--ov-ok-bg);
  border-color: var(--ov-ok-bd);
}

.ov-status-chip.pending {
  color: var(--ov-warn);
  background: var(--ov-warn-bg);
  border-color: var(--ov-warn-bd);
}

.ov-status-chip.err {
  color: var(--ov-err);
  background: var(--ov-err-bg);
  border-color: var(--ov-err-bd);
}

.ov-status-chip.info {
  color: var(--om-accent);
  background: var(--om-wash);
  border-color: rgba(37, 99, 235, 0.28);
}

.ov-inline-form {
  padding: 14px 20px;
  border-bottom: 1px solid var(--om-border);
  background: var(--om-surface);
  display: grid;
  gap: 12px;
}

.ov-form-grid {
  display: grid;
  grid-template-columns: 1.5fr 1fr 1fr 1fr;
  gap: 12px;
}

.ov-field {
  display: grid;
  gap: 5px;
  min-width: 0;
}

.ov-field > span {
  font-size: 11.5px;
  font-weight: 580;
  color: var(--om-ink-2);
}

.ov-pair-inputs {
  display: grid;
  grid-template-columns: 1fr 88px;
  gap: 6px;
}

.ov-input,
.ov-select {
  width: 100%;
  height: 32px;
  box-sizing: border-box;
  padding: 0 9px;
  border: 1px solid var(--om-border);
  border-radius: 5px;
  background: var(--om-surface);
  color: var(--om-ink);
  font: 12.5px/1.3 var(--om-font);
}

.ov-select.auto {
  width: auto;
  min-width: 185px;
  height: 30px;
}

.ov-input.sm {
  width: 96px;
  height: 28px;
}

.ov-input.md {
  width: 220px;
  height: 28px;
}

.ov-input.is-mono {
  font-family: var(--om-mono);
  font-size: 12px;
}

.ov-input:focus-visible,
.ov-select:focus-visible,
.ov-tab:focus-visible,
.ov-enum-btn:focus-visible {
  outline: 2px solid var(--om-accent);
  outline-offset: 2px;
}

.ov-enum-picker {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12px;
  color: var(--om-ink-2);
}

.ov-chip-group {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.ov-enum-btn {
  height: 26px;
  padding: 0 9px;
  border: 1px solid var(--om-border);
  border-radius: 4px;
  background: var(--om-surface-2);
  color: var(--om-ink-2);
  cursor: pointer;
}

.ov-enum-btn.selected {
  border-color: var(--om-accent);
  background: var(--om-wash);
  color: var(--om-accent);
  font-weight: 620;
}

.ov-form-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}

.ov-diff-details {
  margin: 0;
  padding-left: 16px;
  font-size: 12px;
  color: var(--om-ink-2);
}

.ov-hint {
  font-size: 12px;
  color: var(--om-sub);
}

.ov-nowrap {
  white-space: nowrap;
}

.ov-row-actions {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 6px;
  white-space: nowrap;
}

.ov-summary-cell {
  max-width: 260px;
}

.ov-summary-cell > span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ov-subtable {
  border-bottom: 1px solid var(--om-border);
}

@container (max-width: 980px) {
  .ov-arch-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .ov-form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
