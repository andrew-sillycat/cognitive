<template>
  <div class="svp-root" :class="{ 'is-panel': mode === 'panel', 'has-rail': hasSideRail && mode === 'full' }">
    <div class="svp-main">
      <!-- Prominent Metric Strip -->
      <section v-if="record && prominentMetrics.length" class="svp-metrics" aria-label="关键业务指标">
        <div v-for="m in prominentMetrics" :key="m.path" class="svp-metric-cell">
          <span class="svp-metric-label">{{ m.label }}</span>
          <strong class="svp-metric-val" :class="{ accent: m.isRate }">{{ m.headline }}</strong>
          <small v-if="m.sub" class="svp-metric-sub">{{ m.sub }}</small>
        </div>
      </section>

      <!-- Perspective Tabs -->
      <div
        v-if="perspectives.length > 1"
        class="svp-tabs"
        role="tablist"
        aria-label="业务视角"
        @keydown="onTabKeydown"
      >
        <button
          v-for="(p, idx) in perspectives"
          :id="`svp-tab-${uid}-${p.id}`"
          :key="p.id"
          type="button"
          role="tab"
          class="svp-tab"
          :class="{ active: activePerspective.id === p.id }"
          :aria-selected="activePerspective.id === p.id"
          :tabindex="activePerspective.id === p.id ? 0 : -1"
          @click="selectPerspective(p.id, idx)"
        >
          <span>{{ p.name }}</span>
          <small v-if="perspectiveBadge(p) !== null" class="svp-tab-badge">{{ perspectiveBadge(p) }}</small>
        </button>
      </div>

      <!-- Primary Object Facts Card -->
      <section class="svp-card" :aria-label="record ? '主对象事实' : '视图字段'">
        <header class="svp-card-head">
          <div>
            <h3>{{ entityLabel }} <code>{{ view.entity }}</code></h3>
          </div>
          <span class="svp-tag">{{ sourceTag }}</span>
        </header>

        <table aria-label="视图字段" class="svp-table">
          <thead>
            <tr>
              <th>字段</th>
              <th>{{ record ? '当前值' : '类型' }}</th>
              <th v-if="record">证据来源</th>
            </tr>
          </thead>
          <tbody>
            <template v-for="(path, i) in activeFields" :key="path">
              <tr v-if="groupName(path) !== groupName(activeFields[i - 1])" class="section-row">
                <th class="divider" :colspan="record ? 3 : 2">
                  {{ groupName(path) }}
                  <router-link
                    v-if="showBuilderLinks && base && fieldMap.get(path)?.group"
                    :to="{
                      name: 'CognitiveOntologyDesign',
                      query: { category: 'struct', struct: fieldMap.get(path)?.group, modelBase: base }
                    }"
                  >查看结构体草稿</router-link>
                </th>
              </tr>
              <tr class="data">
                <td>
                  <span class="svp-field-title">{{ fieldLabel(path) }}</span>
                  <code>{{ path }}</code>
                </td>
                <td v-if="record" class="value">{{ formatValue(path, record.values[path]) }}</td>
                <td v-if="record" class="evidence">
                  <button
                    v-if="hasEvidence(record, path)"
                    type="button"
                    class="svp-evidence-pill"
                    :class="{ missing: isMissingEvidenceText(record.evidence?.[path]) }"
                    @click="openAnchor(fieldLabel(path), path, record)"
                  >
                    {{ formatEvidenceChip(record, path) }}
                  </button>
                  <span v-else class="svp-no-evidence">暂无证据</span>
                </td>
                <td v-else>{{ fieldMap.get(path)?.type || 'string' }}</td>
              </tr>
            </template>
          </tbody>
        </table>
      </section>

      <!-- 1-Hop Linked Object Sections -->
      <section
        v-for="linkSpec in activePerspective.links || []"
        :key="linkSpec.id"
        class="svp-card svp-linked-card"
        :aria-label="linkSpec.label || linkSpec.target_entity"
      >
        <header class="svp-card-head">
          <div class="svp-linked-title">
            <span class="svp-link-glyph" aria-hidden="true">⛓</span>
            <div>
              <h3>{{ linkSpec.label || relatedEntityLabel(linkSpec.target_entity) }}</h3>
              <small>
                经 <code>{{ linkSpec.relation }}</code> {{ linkSpec.direction === 'inverse' ? '反向' : '正向' }}关联
                · <strong>分列展示 · 不自动求和</strong>
              </small>
            </div>
          </div>
          <span class="svp-tag">
            {{ linkedSection(linkSpec.id)?.count ?? linkedSection(linkSpec.id)?.records?.length ?? 0 }} 条
          </span>
        </header>

        <p v-if="detailLoading" class="svp-empty-row">正在同步 1 跳关联对象…</p>
        <p v-else-if="!record" class="svp-empty-row">选择记录后展示关联 {{ relatedEntityLabel(linkSpec.target_entity) }}。</p>
        <p v-else-if="!linkedSection(linkSpec.id)?.records?.length" class="svp-empty-row">
          当前记录暂无已核准的关联 {{ relatedEntityLabel(linkSpec.target_entity) }}。
        </p>
        <div v-else class="svp-linked-scroll">
          <table class="svp-linked-table">
            <thead>
              <tr>
                <th>关联对象</th>
                <th v-for="fp in linkSpec.fields" :key="fp">{{ relatedFieldLabel(linkSpec.target_entity, fp) }}</th>
                <th v-if="mode === 'full'" class="svp-col-op">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="lr in linkedSection(linkSpec.id)!.records" :key="lr.id">
                <td>
                  <strong class="svp-linked-id">{{ lr.label || lr.id }}</strong>
                  <code v-if="lr.label && lr.label !== lr.id">{{ lr.id }}</code>
                </td>
                <td v-for="fp in linkSpec.fields" :key="fp" class="value">
                  <div>{{ formatRelatedValue(linkSpec.target_entity, fp, lr.values[fp]) }}</div>
                  <button
                    v-if="hasEvidence(lr, fp)"
                    type="button"
                    class="svp-evidence-pill compact"
                    @click="openAnchor(relatedFieldLabel(linkSpec.target_entity, fp), fp, lr)"
                  >
                    {{ formatEvidenceChip(lr, fp) }}
                  </button>
                </td>
                <td v-if="mode === 'full'" class="svp-col-op">
                  <button
                    type="button"
                    class="svp-link-btn"
                    @click="emit('inspect-linked', { link: linkSpec, record: lr })"
                  >
                    抽屉预览 ↗
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
          <p v-if="linkedSection(linkSpec.id)?.truncated" class="svp-trunc-note">
            关联结果已达单页上限，仅展示前 {{ linkedSection(linkSpec.id)!.records.length }} 条，禁止直接汇总求和。
          </p>
        </div>
      </section>
    </div>

    <!-- Right Rail: 3-State Deterministic Health Checks & Governed Human Actions -->
    <aside v-if="hasSideRail" class="svp-rail" aria-label="确定性体检与受控业务行动">
      <!-- Deterministic 3-State Health Checks -->
      <section v-if="shownChecks.length || configuredChecks.length" class="svp-rail-block">
        <header class="svp-rail-head">
          <h3>确定性体检</h3>
          <span class="svp-count">{{ shownChecks.length || configuredChecks.length }}</span>
        </header>

        <p v-if="detailLoading && !shownChecks.length" class="svp-rail-muted">正在计算确定性规则与函数…</p>
        <template v-else-if="shownChecks.length">
          <article
            v-for="chk in shownChecks"
            :key="chk.id"
            class="svp-check-card"
            :class="`state-${chk.state}`"
          >
            <div class="svp-check-top">
              <span class="svp-state-pill" :class="`state-${chk.state}`">{{ checkStateText(chk.state) }}</span>
              <code class="svp-formula-badge">{{ chk.badge || 'FORMULA' }}</code>
            </div>
            <h4>{{ chk.label }}</h4>
            <p class="svp-check-summary">{{ chk.summary }}</p>
            <code v-if="chk.formula_display" class="svp-formula-expr">{{ chk.formula_display }}</code>
            <details v-if="chk.inputs_snapshot && Object.keys(chk.inputs_snapshot).length" class="svp-snapshot">
              <summary>展开公式输入快照</summary>
              <dl>
                <div v-for="(val, key) in chk.inputs_snapshot" :key="String(key)">
                  <dt>{{ key }}</dt>
                  <dd>{{ formatSnapshotVal(val) }}</dd>
                </div>
              </dl>
            </details>
          </article>
        </template>
        <template v-else>
          <article v-for="spec in configuredChecks" :key="spec.id" class="svp-check-card state-idle">
            <div class="svp-check-top">
              <span class="svp-state-pill">待选记录</span>
              <code class="svp-formula-badge">FORMULA</code>
            </div>
            <h4>{{ spec.label }}</h4>
            <p class="svp-check-summary">引用 <code>{{ spec.kind }}://{{ spec.ref }}</code>，选定记录后自动计算。</p>
          </article>
        </template>
      </section>

      <!-- Governed Human Actions -->
      <section v-if="resolvedActions.length" class="svp-rail-block">
        <header class="svp-rail-head">
          <h3>受控业务行动 <small>真人确认</small></h3>
          <span class="svp-count">{{ resolvedActions.length }}</span>
        </header>

        <p v-if="isSampleSource" class="svp-rail-muted">合成样例视图仅供核对演示，不开放业务行动写入。</p>
        <template v-else>
          <label v-if="record?.cases" class="svp-param-field">
            <span>尽调案卷</span>
            <select v-model="caseId" :disabled="!!actionBusyId || !record.cases.length" @change="onCaseChange">
              <option value="">{{ record.cases.length ? '请选择本次办理的案号' : '暂无可办案卷，请先在尽调台立案' }}</option>
              <option v-for="item in record.cases" :key="item.id" :value="item.id">
                {{ item.id }} · {{ item.title }}（{{ item.status }}）
              </option>
            </select>
          </label>
          <article v-for="act in resolvedActions" :key="act.id" class="svp-action-card">
            <div class="svp-action-head">
              <h4>{{ act.name || act.label || act.id }}</h4>
              <code>{{ act.id }}</code>
            </div>
            <div
              v-if="handoffAction?.actionId === act.id"
              class="svp-action-banner warn"
              data-testid="handoff-live-preflight-notice"
              role="status"
            >
              <strong>实时权威账本正式预检（已剥离情景假设）</strong>
              <span>仅带入拟行动参数，不包含情景推演中的估值下跌或解保假设。请核对以下基于当前实时账本计算的变更明细后手动确认提交。</span>
            </div>
            <p v-if="act.description" class="svp-action-desc">{{ act.description }}</p>

            <div v-if="act.parameters?.length" class="svp-action-params">
              <label v-for="param in act.parameters" :key="param.name" class="svp-param-field">
                <span>
                  {{ param.label || param.name }}
                  <small><code>{{ param.type }}</code>{{ param.required ? ' · 必填' : '' }}</small>
                </span>
                <input
                  v-if="param.type !== 'boolean' && param.type !== 'bool'"
                  :type="isNumericType(param.type) ? 'number' : 'text'"
                  :value="actionInputs[act.id]?.[param.name] ?? ''"
                  :disabled="!record || actionBusyId === act.id || !canExecuteActions"
                  :placeholder="paramPlaceholder(param.type)"
                  @input="onParamInput(act.id, param.name, param.type, ($event.target as HTMLInputElement).value)"
                />
                <select
                  v-else
                  :value="String(actionInputs[act.id]?.[param.name] ?? 'true')"
                  :disabled="!record || actionBusyId === act.id || !canExecuteActions"
                  @change="onParamInput(act.id, param.name, param.type, ($event.target as HTMLSelectElement).value)"
                >
                  <option value="true">是 (true)</option>
                  <option value="false">否 (false)</option>
                </select>
              </label>
            </div>

            <div v-if="!canExecuteActions" class="svp-action-banner warn" role="status">
              当前账号未获授业务行动执行权限，仅可查看事实或执行只读预检。
            </div>

            <!-- Preflight Feedback -->
            <div
              v-if="preflights[act.id]"
              class="svp-action-banner"
              :class="preflights[act.id]!.valid ? 'ok' : 'err'"
              role="status"
            >
              <strong>{{ preflights[act.id]!.valid ? '预检通过' : '门禁拦截 · 未通过预检' }}</strong>
              <span v-if="preflights[act.id]!.requiresApproval" class="svp-l3-tag">L3 需审批</span>
              <ul v-if="preflights[act.id]!.violations?.length">
                <li v-for="v in preflights[act.id]!.violations" :key="v">{{ v }}</li>
              </ul>
              <div v-if="preflights[act.id]!.plannedEdits?.length" class="svp-edits">
                <div v-for="ed in preflights[act.id]!.plannedEdits" :key="ed.property">
                  拟变更 <code>{{ ed.property }}</code>：
                  <template v-if="ed.before !== undefined">{{ formatSnapshotVal(ed.before) }} → </template>
                  <strong>{{ formatSnapshotVal(ed.value) }}</strong>
                </div>
              </div>
            </div>

            <!-- Submission / Error Status (preserves inputs on 403/409/422!) -->
            <div
              v-if="actionErrors[act.id]"
              class="svp-action-banner err"
              role="alert"
            >
              {{ actionErrors[act.id] }}
            </div>

            <div
              v-if="submissions[act.id]"
              class="svp-action-banner"
              :class="submissionClass(submissions[act.id]!.status)"
              role="status"
            >
              <strong>{{ submissionTitle(submissions[act.id]!.status) }}</strong>
              <p v-if="submissions[act.id]!.proposalId">
                <span v-if="submissions[act.id]!.caseId">案号 {{ submissions[act.id]!.caseId }} · </span>
                提案编号：<code>{{ submissions[act.id]!.proposalId }}</code>（审批生效前原业务记录保持不变）
              </p>
              <button
                v-if="submissions[act.id]!.requestKey && submissions[act.id]!.status === 'PENDING_APPROVAL'"
                type="button"
                class="svp-refresh-req"
                :disabled="actionBusyId === act.id"
                @click="pollRequest(act.id)"
              >
                刷新提案审批状态
              </button>
            </div>

            <div class="svp-action-btns">
              <button
                type="button"
                :disabled="!record || !!actionBusyId || (!!record.cases && !caseId)"
                @click="runValidate(act.id)"
              >
                {{ actionBusyId === act.id && actionStage === 'validate' ? '预检中…' : '1. 预检门禁与后果' }}
              </button>
              <button
                type="button"
                class="primary"
                :disabled="!record || !canExecuteActions || !preflights[act.id]?.valid || !preflights[act.id]?.preflightToken || actionBusyId === act.id"
                @click="runApply(act.id)"
              >
                {{ actionBusyId === act.id && actionStage === 'apply' ? '提交中…' : '2. 提交变更提案' }}
              </button>
            </div>
          </article>
        </template>
      </section>
    </aside>

    <!-- Structured Evidence Anchor Modal / Drawer -->
    <Teleport to="body">
      <div v-if="activeAnchor" class="svp-anchor-backdrop" @click.self="activeAnchor = undefined">
        <div class="svp-anchor-dialog" role="dialog" aria-modal="true" aria-label="原件证据锚点详情">
          <header class="svp-anchor-head">
            <div>
              <small>原件证据锚点</small>
              <h3>{{ activeAnchor.fieldLabel }} <code>{{ activeAnchor.path }}</code></h3>
            </div>
            <button type="button" aria-label="关闭证据详情" @click="activeAnchor = undefined">×</button>
          </header>
          <dl class="svp-anchor-list">
            <div><dt>材料编码</dt><dd><code>{{ activeAnchor.anchor.code || '未标注编码' }}</code></dd></div>
            <div><dt>材料名称</dt><dd>{{ activeAnchor.anchor.title || activeAnchor.raw }}</dd></div>
            <div v-if="activeAnchor.anchor.page"><dt>原件页码</dt><dd>第 {{ activeAnchor.anchor.page }} 页</dd></div>
            <div v-if="activeAnchor.anchor.locator"><dt>版面定位</dt><dd>{{ activeAnchor.anchor.locator }}</dd></div>
            <div v-if="activeAnchor.anchor.quote"><dt>原文摘录</dt><dd class="quote">“{{ activeAnchor.anchor.quote }}”</dd></div>
            <div>
              <dt>原件访问</dt>
              <dd>
                <span v-if="activeAnchor.anchor.accessible" class="svp-acc-ok">已授权访问原件</span>
                <span v-else class="svp-acc-deny">暂无原件访问（当前会话未挂载底层影像文件或无访问权）</span>
              </dd>
            </div>
          </dl>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import {
  effectivePerspectives,
  parseFallbackAnchor,
  sceneActionRequestStatus,
  sceneApplyAction,
  sceneValidateAction,
  type ActionOption,
  type CheckResult,
  type CheckSpec,
  type EvidenceAnchor,
  type LinkedSectionData,
  type LinkSectionSpec,
  type PerspectiveSpec,
  type SceneActionApplyResult,
  type SceneActionValidationResult,
  type SceneEntityMeta,
  type SceneField,
  type SceneRecord,
  type SceneSourceKind,
  type SceneView
} from '../api/sceneViews.api'

const props = withDefaults(defineProps<{
  view: SceneView
  base?: string
  entityMeta?: SceneEntityMeta
  relatedEntities?: Record<string, SceneEntityMeta>
  record?: SceneRecord
  linked?: Record<string, LinkedSectionData>
  checkResults?: CheckResult[]
  sourceKind?: SceneSourceKind
  sample?: boolean
  mode?: 'full' | 'panel'
  usePublished?: boolean
  showBuilderLinks?: boolean
  canExecuteActions?: boolean
  detailLoading?: boolean
  activePerspectiveId?: string
  handoffAction?: {
    actionId: string
    parameters: Record<string, string | number | boolean>
    sourceGraphId?: string
    sourceRevision?: string
  }
}>(), {
  mode: 'full',
  usePublished: true,
  showBuilderLinks: false,
  canExecuteActions: false,
  detailLoading: false
})

const emit = defineEmits<{
  'update:activePerspectiveId': [id: string]
  'inspect-linked': [payload: { link: LinkSectionSpec; record: SceneRecord }]
  'action-updated': [result: SceneActionApplyResult]
}>()

const uid = Math.random().toString(36).slice(2, 8)

const perspectives = computed<PerspectiveSpec[]>(() => effectivePerspectives(props.view, props.usePublished))
const localPerspectiveId = ref('')
const activePerspective = computed<PerspectiveSpec>(() => {
  const wanted = props.activePerspectiveId || localPerspectiveId.value
  return perspectives.value.find(p => p.id === wanted) ?? perspectives.value[0] ?? {
    id: 'overview',
    name: '概览',
    fields: props.usePublished && props.view.published_revision
      ? props.view.published_fields ?? props.view.fields
      : props.view.fields,
    links: []
  }
})

const activeFields = computed(() => activePerspective.value.fields ?? [])
const entityLabel = computed(() => props.entityMeta?.label || props.view.entity)
const fieldMap = computed(() => new Map<string, SceneField>((props.entityMeta?.fields ?? []).map(f => [f.path, f])))

const isSampleSource = computed(() => {
  if (props.sourceKind) return props.sourceKind === 'sample'
  const src = props.usePublished && props.view.published_revision
    ? props.view.published_source ?? props.view.source
    : props.view.source
  if (src) return src === 'sample'
  return !!props.sample
})

const sourceTag = computed(() => {
  if (props.sourceKind === 'tenant_instances') return '租户实例'
  if (props.sourceKind === 'synthetic_seed') return '合成种子实例'
  if (isSampleSource.value) return '合成示例'
  return '已发布视图'
})

const configuredChecks = computed<CheckSpec[]>(() =>
  (props.usePublished && props.view.published_revision
    ? props.view.published_checks ?? props.view.checks
    : props.view.checks) ?? []
)

const shownChecks = computed<CheckResult[]>(() => props.checkResults ?? [])

const configuredActionIds = computed<string[]>(() =>
  (props.usePublished && props.view.published_revision
    ? props.view.published_actions ?? props.view.actions
    : props.view.actions) ?? []
)

const resolvedActions = computed<ActionOption[]>(() => {
  const catalogActions = props.entityMeta?.available_actions ?? []
  return configuredActionIds.value.map(id =>
    catalogActions.find(a => a.id === id) ?? {
      id,
      label: id,
      requires_approval: true,
      parameters: []
    }
  )
})

const hasSideRail = computed(() =>
  shownChecks.value.length > 0 || configuredChecks.value.length > 0 || resolvedActions.value.length > 0
)

const prominentMetrics = computed(() => {
  if (!props.record) return []
  const items: { path: string; label: string; headline: string; sub?: string; isRate?: boolean }[] = []
  for (const path of activeFields.value) {
    if (items.length >= 3) break
    const val = props.record.values[path]
    if (typeof val !== 'number' || !Number.isSafeInteger(val)) continue
    const type = fieldMap.value.get(path)?.type
    if (type === 'money_fen' || path.endsWith('_fen')) {
      const wan = val / 1000000
      const headline = Math.abs(wan) >= 1
        ? wan.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) + ' 万元'
        : (val / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) + ' 元'
      items.push({ path, label: fieldLabel(path), headline, sub: val.toLocaleString('zh-CN') + ' 分' })
    } else if (type === 'rate_bps' || path.endsWith('_bps')) {
      items.push({
        path,
        label: fieldLabel(path),
        headline: (val / 100).toFixed(2) + '%',
        sub: `${val} bps`,
        isRate: true
      })
    }
  }
  return items
})

function selectPerspective(id: string, _idx?: number) {
  localPerspectiveId.value = id
  emit('update:activePerspectiveId', id)
}

function onTabKeydown(e: KeyboardEvent) {
  if (!['ArrowRight', 'ArrowLeft', 'Home', 'End'].includes(e.key)) return
  const list = perspectives.value
  if (list.length < 2) return
  const cur = list.findIndex(p => p.id === activePerspective.value.id)
  let next = cur
  if (e.key === 'ArrowRight') next = (cur + 1) % list.length
  else if (e.key === 'ArrowLeft') next = (cur - 1 + list.length) % list.length
  else if (e.key === 'Home') next = 0
  else if (e.key === 'End') next = list.length - 1
  e.preventDefault()
  const target = list[next]!
  selectPerspective(target.id, next)
  document.getElementById(`svp-tab-${uid}-${target.id}`)?.focus()
}

function perspectiveBadge(p: PerspectiveSpec): number | null {
  if (!p.links?.length || !props.linked) return null
  let total = 0
  let anyHydrated = false
  for (const l of p.links) {
    const sec = props.linked[l.id]
    if (sec) {
      anyHydrated = true
      total += sec.count ?? sec.records.length
    }
  }
  return anyHydrated ? total : p.links.length
}

function groupName(path?: string) {
  if (!path) return ''
  const group = fieldMap.value.get(path)?.group
  const parent = path.includes('.') ? path.slice(0, path.lastIndexOf('.')) : ''
  return [parent, group].filter(Boolean).join(' · ') || '基础属性'
}

function fieldLabel(path: string) {
  return fieldMap.value.get(path)?.label || path
}

function formatByType(type: string | undefined, path: string, value: unknown): string {
  if (value === undefined || value === null || value === '') return '未提供'
  if (typeof value === 'boolean') return value ? '是' : '否'
  if (typeof value === 'number' && Number.isSafeInteger(value)) {
    const amount = (value / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
    if (type === 'money_fen' || path.endsWith('_fen')) return value.toLocaleString('zh-CN') + ' 分（' + amount + ' 元）'
    if (type === 'rate_bps' || path.endsWith('_bps')) return value + ' bps（' + amount + '%）'
  }
  return String(value)
}

function formatValue(path: string, value: unknown) {
  return formatByType(fieldMap.value.get(path)?.type, path, value)
}

function relatedEntityMeta(key: string): SceneEntityMeta | undefined {
  return props.relatedEntities?.[key]
}

function relatedEntityLabel(key: string) {
  return relatedEntityMeta(key)?.label || key
}

function relatedFieldLabel(entityKey: string, path: string) {
  return relatedEntityMeta(entityKey)?.fields.find(f => f.path === path)?.label || path
}

function formatRelatedValue(entityKey: string, path: string, value: unknown) {
  const type = relatedEntityMeta(entityKey)?.fields.find(f => f.path === path)?.type
  return formatByType(type, path, value)
}

function linkedSection(id: string): LinkedSectionData | undefined {
  return props.linked?.[id]
}

function hasEvidence(rec: SceneRecord, path: string) {
  return Boolean(rec.evidence_anchors?.[path] || rec.evidence?.[path])
}

function isMissingEvidenceText(raw?: string) {
  return Boolean(raw && (raw.includes('未收齐') || raw.includes('缺证') || raw.includes('缺失')))
}

function formatEvidenceChip(rec: SceneRecord, path: string): string {
  const anchor = rec.evidence_anchors?.[path]
  if (anchor) {
    const parts = [anchor.code, anchor.title, anchor.page ? `p.${anchor.page}` : ''].filter(Boolean)
    if (parts.length) return parts.join(' · ')
  }
  return rec.evidence?.[path] || '暂无证据'
}

const activeAnchor = ref<{ fieldLabel: string; path: string; raw: string; anchor: EvidenceAnchor }>()
function openAnchor(label: string, path: string, rec: SceneRecord) {
  const raw = rec.evidence?.[path] || ''
  const anchor = rec.evidence_anchors?.[path] ?? parseFallbackAnchor(raw) ?? { title: raw, accessible: false }
  activeAnchor.value = { fieldLabel: label, path, raw, anchor }
}

function checkStateText(state: CheckResult['state']) {
  if (state === 'pass') return '通过'
  if (state === 'blocked_missing_evidence') return '缺证停算'
  return '提示'
}

function formatSnapshotVal(val: unknown): string {
  if (val === null || val === undefined) return '未提供'
  if (typeof val === 'boolean') return val ? '是' : '否'
  if (typeof val === 'number') return val.toLocaleString('zh-CN')
  return String(val)
}

// Governed Action State Machine
const caseId = ref('')
watch(() => props.record?.cases, () => {
  caseId.value = ''
  resetActionRuntime(true)
})
const actionInputs = reactive<Record<string, Record<string, unknown>>>({})
const preflights = reactive<Record<string, SceneActionValidationResult | undefined>>({})
const submissions = reactive<Record<string, SceneActionApplyResult | undefined>>({})
const pendingAttempts = reactive<Record<string, { key: string; token: string } | undefined>>({})
const actionErrors = reactive<Record<string, string | undefined>>({})
const actionBusyId = ref('')
const actionStage = ref<'validate' | 'apply' | 'poll' | ''>('')
let actionController: AbortController | undefined

function resetActionRuntime(clearInputs = false) {
  actionController?.abort()
  actionBusyId.value = ''
  actionStage.value = ''
  activeAnchor.value = undefined
  for (const k of Object.keys(preflights)) delete preflights[k]
  for (const k of Object.keys(submissions)) delete submissions[k]
  for (const k of Object.keys(pendingAttempts)) delete pendingAttempts[k]
  for (const k of Object.keys(actionErrors)) delete actionErrors[k]
  if (clearInputs) {
    for (const k of Object.keys(actionInputs)) delete actionInputs[k]
  }
}

function onCaseChange() {
  resetActionRuntime(false)
  const handoffId = props.handoffAction?.actionId
  if (handoffId && caseId.value && resolvedActions.value.some(a => a.id === handoffId)) {
    void runValidate(handoffId)
  }
}

watch(
  [() => props.view.id, () => props.view.published_revision, () => props.record?.id],
  ([vId, rev, rId], [oldVId, oldRev, oldRId]) => {
    if (vId !== oldVId || rev !== oldRev || rId !== oldRId) {
      caseId.value = ''
      resetActionRuntime(true)
    }
  }
)

onBeforeUnmount(() => {
  actionController?.abort()
})

function isNumericType(t: string) {
  return ['integer', 'int', 'int64', 'long', 'number', 'float', 'double', 'money_fen', 'rate_bps'].includes(t)
}

function paramPlaceholder(t: string) {
  if (t === 'rate_bps') return '例如 2500（表示 25.00%）'
  if (t === 'money_fen') return '单位：分（整数）'
  return '请输入参数值'
}

function onParamInput(actionId: string, name: string, type: string, raw: string) {
  if (!actionInputs[actionId]) actionInputs[actionId] = {}
  if (type === 'boolean' || type === 'bool') {
    actionInputs[actionId]![name] = raw === 'true'
  } else if (isNumericType(type)) {
    actionInputs[actionId]![name] = raw.trim() === '' ? undefined : Number(raw)
  } else {
    actionInputs[actionId]![name] = raw
  }
  // Changing parameters invalidates previous preflight token, while keeping user inputs intact.
  delete preflights[actionId]
  delete pendingAttempts[actionId]
  delete actionErrors[actionId]
}

function buildActionParams(actionId: string): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  const src = actionInputs[actionId] ?? {}
  for (const [k, v] of Object.entries(src)) {
    if (v !== undefined && v !== '') out[k] = v
  }
  return out
}

async function runValidate(actionId: string) {
  if (!props.record || !props.base || !props.view.published_revision) return
  const expectedRecordId = props.record.id
  const expectedViewId = props.view.id
  actionController?.abort()
  actionController = new AbortController()
  const { signal } = actionController
  actionBusyId.value = actionId
  actionStage.value = 'validate'
  delete actionErrors[actionId]
  delete submissions[actionId]
  try {
    const res = await sceneValidateAction(
      signal,
      props.view.id,
      props.record.id,
      actionId,
      props.base,
      props.view.published_revision,
      buildActionParams(actionId),
      caseId.value || undefined
    )
    if (signal.aborted || props.record?.id !== expectedRecordId || props.view.id !== expectedViewId) return
    preflights[actionId] = res
  } catch (err) {
    if (signal.aborted) return
    delete preflights[actionId]
    actionErrors[actionId] = err instanceof Error ? err.message : '行动预检失败，请核对输入后重试。'
  } finally {
    if (!signal.aborted) {
      actionBusyId.value = ''
      actionStage.value = ''
    }
  }
}

const appliedHandoffKey = ref('')
watch(
  [() => props.handoffAction, () => props.record, () => resolvedActions.value, () => props.detailLoading],
  ([handoff, rec, acts, loadingDetail]) => {
    if (!handoff || !rec || loadingDetail || isSampleSource.value) return
    const act = acts.find(a => a.id === handoff.actionId)
    if (!act) return
    const key = JSON.stringify([props.view.id, props.view.published_revision, rec.id, handoff.actionId, handoff.parameters])
    if (appliedHandoffKey.value !== key) {
      appliedHandoffKey.value = key
      const nextInputs: Record<string, unknown> = {}
      const declared = new Set((act.parameters ?? []).map(p => p.name))
      for (const [k, v] of Object.entries(handoff.parameters)) {
        if (!declared.size || declared.has(k)) {
          nextInputs[k] = v
        }
      }
      actionInputs[act.id] = nextInputs
      if (rec.cases?.length === 1 && !caseId.value) {
        caseId.value = rec.cases[0]!.id
      }
      if (!rec.cases || caseId.value) {
        void runValidate(act.id)
      }
    }
  },
  { immediate: true }
)

async function runApply(actionId: string) {
  const pre = preflights[actionId]
  if (!props.record || !props.base || !props.view.published_revision || !pre?.preflightToken) return
  const expectedRecordId = props.record.id
  const expectedViewId = props.view.id
  const expectedRev = props.view.published_revision
  const expectedBase = props.base
  actionController?.abort()
  actionController = new AbortController()
  const { signal } = actionController
  actionBusyId.value = actionId
  actionStage.value = 'apply'
  delete actionErrors[actionId]
  const safeId = actionId.replace(/[^A-Za-z0-9._:-]/g, '_').slice(0, 24)
  const existing = pendingAttempts[actionId]
  const idemKey = existing?.token === pre.preflightToken
    ? existing.key
    : `sv-${safeId}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
  pendingAttempts[actionId] = { key: idemKey, token: pre.preflightToken }
  try {
    const res = await sceneApplyAction(
      signal,
      expectedViewId,
      expectedRecordId,
      actionId,
      expectedBase,
      expectedRev,
      buildActionParams(actionId),
      pre.preflightToken,
      idemKey,
      pre.caseId
    )
    if (signal.aborted || props.record?.id !== expectedRecordId || props.view.id !== expectedViewId) return
    submissions[actionId] = res
    delete preflights[actionId]
    delete pendingAttempts[actionId]
    emit('action-updated', res)
  } catch (err) {
    if (signal.aborted) return
    const status = (err as { status?: number })?.status ?? 0
    // On ambiguous network error or 5xx, probe idempotency status before discarding preflight token.
    if (status === 0 || status >= 500) {
      const recovered = await sceneActionRequestStatus(signal, expectedViewId, idemKey, expectedBase, expectedRev).catch(() => null)
      if (recovered && !signal.aborted && props.record?.id === expectedRecordId && props.view.id === expectedViewId) {
        submissions[actionId] = recovered
        delete preflights[actionId]
        delete pendingAttempts[actionId]
        emit('action-updated', recovered)
        return
      }
      // Keep preflightToken & idemKey so user can safely retry without duplicating proposals.
      actionErrors[actionId] = err instanceof Error ? err.message : '网络或服务暂不可用，可直接点击重试。'
      return
    }
    // UI-08: preserve user inputs on 403/409/422 so the operator can inspect and re-validate.
    delete preflights[actionId]
    delete pendingAttempts[actionId]
    actionErrors[actionId] = err instanceof Error ? err.message : '行动提交未完成，已保留输入供核对。'
  } finally {
    if (!signal.aborted) {
      actionBusyId.value = ''
      actionStage.value = ''
    }
  }
}

async function pollRequest(actionId: string) {
  const sub = submissions[actionId]
  if (!sub?.requestKey || !props.base || !props.view.published_revision) return
  actionController?.abort()
  actionController = new AbortController()
  const { signal } = actionController
  actionBusyId.value = actionId
  actionStage.value = 'poll'
  try {
    const latest = await sceneActionRequestStatus(
      signal,
      props.view.id,
      sub.requestKey,
      props.base,
      props.view.published_revision
    )
    if (signal.aborted) return
    submissions[actionId] = latest
    emit('action-updated', latest)
  } catch (err) {
    if (!signal.aborted) {
      actionErrors[actionId] = err instanceof Error ? err.message : '未能读取提案状态。'
    }
  } finally {
    if (!signal.aborted) {
      actionBusyId.value = ''
      actionStage.value = ''
    }
  }
}

function submissionClass(status?: string) {
  if (status === 'COMPLETED') return 'ok'
  if (status === 'PENDING_APPROVAL' || status === 'IN_FLIGHT') return 'warn'
  return 'err'
}

function submissionTitle(status?: string) {
  switch (status) {
    case 'PENDING_APPROVAL': return '已提交 L3 提案 · 待审批'
    case 'COMPLETED': return '行动已执行完成'
    case 'REJECTED': return '审批已驳回'
    case 'IN_FLIGHT': return '请求处理中'
    default: return '行动未执行'
  }
}
</script>

<style scoped>
.svp-root {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 18px;
  align-items: start;
  container-type: inline-size;
}
.svp-root.has-rail {
  grid-template-columns: minmax(0, 1fr) 320px;
}
.svp-root.is-panel {
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
}
@container (max-width: 1080px) {
  .svp-root.has-rail {
    grid-template-columns: minmax(0, 1fr);
  }
}
.svp-main {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}
.svp-metrics {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  border: 1px solid var(--sv-line, #dfe4eb);
  border-radius: 8px;
  background: var(--sv-paper, #fff);
  overflow: hidden;
}
.svp-metric-cell {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 3px;
  border-right: 1px solid var(--sv-line, #dfe4eb);
}
.svp-metric-cell:last-child {
  border-right: none;
}
.svp-metric-label {
  font-size: 12px;
  color: var(--sv-sub, #5b687b);
}
.svp-metric-val {
  font-size: 20px;
  line-height: 1.25;
  font-weight: 600;
  color: var(--sv-ink, #172235);
  font-variant-numeric: tabular-nums;
}
.svp-metric-val.accent {
  color: var(--sv-blue, #2156c2);
}
.svp-metric-sub {
  font-size: 12px;
  color: var(--sv-sub, #5b687b);
  font-family: "SFMono-Regular", Consolas, monospace;
}
.svp-tabs {
  display: flex;
  align-items: center;
  gap: 6px;
  border-bottom: 1px solid var(--sv-line, #dfe4eb);
  overflow-x: auto;
}
.svp-tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 9px 14px;
  border: none;
  border-bottom: 2px solid transparent;
  border-radius: 0;
  background: transparent;
  color: var(--sv-sub, #5b687b);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
}
.svp-tab.active {
  color: var(--sv-blue, #2156c2);
  border-bottom-color: var(--sv-blue, #2156c2);
  font-weight: 600;
}
.svp-tab-badge {
  padding: 1px 6px;
  border-radius: 10px;
  font-size: 11px;
  background: var(--sv-ground, #f5f7fa);
  color: var(--sv-sub, #5b687b);
}
.svp-tab.active .svp-tab-badge {
  background: var(--sv-selected, #e6eeff);
  color: var(--sv-blue, #2156c2);
}
.svp-card {
  border: 1px solid var(--sv-line, #dfe4eb);
  border-radius: 8px;
  background: var(--sv-paper, #fff);
  overflow: hidden;
}
.svp-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 16px;
  background: var(--sv-ground, #f5f7fa);
  border-bottom: 1px solid var(--sv-line, #dfe4eb);
}
.svp-card-head h3 {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--sv-ink, #172235);
}
.svp-card-head code {
  font-size: 12px;
  color: var(--sv-sub, #5b687b);
  font-family: "SFMono-Regular", Consolas, monospace;
}
.svp-tag {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
  border: 1px solid var(--sv-line, #dfe4eb);
  background: var(--sv-paper, #fff);
  color: var(--sv-sub, #5b687b);
  white-space: nowrap;
}
.svp-table, .svp-linked-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
}
.svp-table {
  table-layout: fixed;
}
.svp-linked-table {
  min-width: 600px;
}
.svp-table th, .svp-table td,
.svp-linked-table th, .svp-linked-table td {
  padding: 10px 14px;
  border-bottom: 1px solid var(--sv-line, #dfe4eb);
  overflow-wrap: anywhere;
  vertical-align: middle;
}
.svp-table tr:last-child td,
.svp-linked-table tr:last-child td {
  border-bottom: none;
}
.svp-table th, .svp-linked-table th {
  font-size: 12px;
  font-weight: 500;
  color: var(--sv-sub, #5b687b);
}
.svp-table th:first-child {
  width: 36%;
}
.svp-field-title {
  display: block;
  font-weight: 500;
  color: var(--sv-ink, #172235);
}
.svp-table td code, .svp-linked-table td code {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--sv-sub, #5b687b);
  font-family: "SFMono-Regular", Consolas, monospace;
}
.divider {
  background: var(--sv-ground, #f5f7fa);
  font-size: 13px;
  color: var(--sv-body, #344156);
  font-weight: 600;
}
.divider a {
  margin-left: 12px;
  font-weight: 500;
  color: var(--sv-blue, #2156c2);
  text-decoration: none;
  white-space: nowrap;
}
.divider a:hover { text-decoration: underline; }
.value {
  color: var(--sv-ink, #172235);
  font-weight: 500;
  font-variant-numeric: tabular-nums;
}
.svp-evidence-pill {
  display: inline-flex;
  align-items: center;
  padding: 3px 8px;
  border-radius: 4px;
  border: 1px solid var(--sv-stroke, #bbc5d2);
  background: var(--sv-ground, #f5f7fa);
  color: var(--sv-body, #344156);
  font-family: "SFMono-Regular", Consolas, monospace;
  font-size: 12px;
  cursor: pointer;
  text-align: left;
}
.svp-evidence-pill.compact {
  margin-top: 4px;
  font-size: 11px;
  padding: 2px 6px;
}
.svp-evidence-pill.missing {
  border-color: #d97706;
  color: #945406;
  background: rgba(245, 158, 11, 0.09);
}
.svp-evidence-pill:hover {
  border-color: var(--sv-blue, #2156c2);
  color: var(--sv-blue, #2156c2);
}
.svp-no-evidence {
  font-size: 12px;
  color: var(--sv-sub, #5b687b);
}
.svp-linked-title {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}
.svp-linked-title small {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--sv-sub, #5b687b);
}
.svp-linked-scroll {
  overflow-x: auto;
}
.svp-linked-id {
  color: var(--sv-ink, #172235);
  font-size: 13px;
  white-space: nowrap;
}
.svp-col-op {
  width: 96px;
  white-space: nowrap;
}
.svp-link-btn {
  padding: 4px 8px;
  min-height: 28px;
  border: 1px solid transparent;
  border-radius: 4px;
  background: var(--sv-selected, #e6eeff);
  color: var(--sv-blue, #2156c2);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
}
.svp-empty-row, .svp-trunc-note {
  padding: 14px 16px;
  margin: 0;
  font-size: 13px;
  color: var(--sv-sub, #5b687b);
}
.svp-trunc-note {
  border-top: 1px solid var(--sv-line, #dfe4eb);
  background: rgba(245, 158, 11, 0.06);
  color: #945406;
}
.svp-rail {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
}
.svp-rail-block {
  border: 1px solid var(--sv-line, #dfe4eb);
  border-radius: 8px;
  background: var(--sv-paper, #fff);
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.svp-rail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.svp-rail-head h3 {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--sv-ink, #172235);
}
.svp-rail-head small {
  font-weight: 400;
  font-size: 12px;
  color: var(--sv-sub, #5b687b);
  margin-left: 4px;
}
.svp-count {
  font-size: 12px;
  padding: 1px 7px;
  border-radius: 10px;
  background: var(--sv-ground, #f5f7fa);
  color: var(--sv-sub, #5b687b);
}
.svp-rail-muted {
  margin: 0;
  font-size: 13px;
  color: var(--sv-sub, #5b687b);
}
.svp-check-card {
  border: 1px solid var(--sv-line, #dfe4eb);
  border-radius: 6px;
  padding: 11px 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.svp-check-card.state-pass {
  border-color: rgba(20, 113, 84, 0.32);
  background: rgba(20, 113, 84, 0.05);
}
.svp-check-card.state-warn {
  border-color: rgba(148, 84, 6, 0.35);
  background: rgba(245, 158, 11, 0.07);
}
.svp-check-card.state-blocked_missing_evidence {
  border-color: rgba(181, 46, 55, 0.36);
  background: rgba(181, 46, 55, 0.06);
}
.svp-check-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.svp-state-pill {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 7px;
  border-radius: 4px;
  background: var(--sv-ground, #f5f7fa);
  color: var(--sv-body, #344156);
}
.svp-state-pill.state-pass { background: rgba(20, 113, 84, 0.14); color: #147154; }
.svp-state-pill.state-warn { background: rgba(148, 84, 6, 0.14); color: #945406; }
.svp-state-pill.state-blocked_missing_evidence { background: rgba(181, 46, 55, 0.14); color: #b52e37; }
.svp-formula-badge {
  font-size: 11px;
  padding: 1px 5px;
  border-radius: 3px;
  border: 1px solid var(--sv-line, #dfe4eb);
  color: var(--sv-blue, #2156c2);
  font-family: "SFMono-Regular", Consolas, monospace;
}
.svp-check-card h4, .svp-action-head h4 {
  margin: 0;
  font-size: 13px;
  font-weight: 600;
  color: var(--sv-ink, #172235);
}
.svp-check-summary, .svp-action-desc {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.5;
  color: var(--sv-body, #344156);
}
.svp-formula-expr {
  font-size: 11.5px;
  color: var(--sv-sub, #5b687b);
  font-family: "SFMono-Regular", Consolas, monospace;
}
.svp-snapshot summary {
  font-size: 12px;
  color: var(--sv-blue, #2156c2);
  cursor: pointer;
}
.svp-snapshot dl {
  margin: 6px 0 0;
  display: grid;
  gap: 4px;
  font-size: 12px;
}
.svp-snapshot dl div {
  display: flex;
  justify-content: space-between;
  gap: 8px;
}
.svp-snapshot dt { color: var(--sv-sub, #5b687b); font-family: "SFMono-Regular", Consolas, monospace; }
.svp-snapshot dd { margin: 0; font-weight: 500; font-variant-numeric: tabular-nums; }
.svp-action-card {
  border: 1px solid var(--sv-line, #dfe4eb);
  border-radius: 6px;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.svp-action-head code {
  display: block;
  margin-top: 2px;
  font-size: 11.5px;
  color: var(--sv-sub, #5b687b);
}
.svp-action-params {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.svp-param-field {
  display: grid;
  gap: 4px;
  font-size: 12.5px;
  font-weight: 500;
}
.svp-param-field small {
  font-weight: 400;
  color: var(--sv-sub, #5b687b);
  margin-left: 4px;
}
.svp-param-field input, .svp-param-field select {
  width: 100%;
  min-height: 34px;
  padding: 5px 9px;
  border: 1px solid var(--sv-stroke, #bbc5d2);
  border-radius: 6px;
  background: var(--sv-paper, #fff);
  color: var(--sv-ink, #172235);
  font: inherit;
  font-size: 13px;
}
.svp-action-banner {
  border-radius: 6px;
  padding: 9px 10px;
  font-size: 12.5px;
  line-height: 1.5;
  border: 1px solid var(--sv-line, #dfe4eb);
}
.svp-action-banner.ok {
  border-color: rgba(20, 113, 84, 0.35);
  background: rgba(20, 113, 84, 0.07);
  color: #147154;
}
.svp-action-banner.warn {
  border-color: rgba(148, 84, 6, 0.35);
  background: rgba(245, 158, 11, 0.08);
  color: #945406;
}
.svp-action-banner.err {
  border-color: rgba(181, 46, 55, 0.36);
  background: rgba(181, 46, 55, 0.07);
  color: var(--sv-danger, #b52e37);
}
.svp-action-banner ul {
  margin: 4px 0 0 16px;
  padding: 0;
}
.svp-action-banner p {
  margin: 4px 0 0;
}
.svp-l3-tag {
  margin-left: 6px;
  padding: 1px 6px;
  border-radius: 3px;
  font-size: 11px;
  background: rgba(33, 86, 194, 0.12);
  color: var(--sv-blue, #2156c2);
}
.svp-edits {
  margin-top: 6px;
  color: var(--sv-ink, #172235);
}
.svp-refresh-req {
  margin-top: 6px;
  min-height: 28px;
  padding: 3px 8px;
  font-size: 12px;
  border: 1px solid currentColor;
  border-radius: 4px;
  background: transparent;
  color: inherit;
  cursor: pointer;
}
.svp-action-btns {
  display: grid;
  grid-template-columns: 1fr;
  gap: 7px;
}
.svp-action-btns button {
  min-height: 34px;
  padding: 6px 10px;
  border: 1px solid var(--sv-stroke, #bbc5d2);
  border-radius: 6px;
  background: var(--sv-paper, #fff);
  color: var(--sv-body, #344156);
  font: inherit;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
}
.svp-action-btns button.primary {
  background: var(--sv-blue, #2156c2);
  color: var(--sv-on, #fff);
  border-color: transparent;
}
.svp-action-btns button:disabled {
  opacity: 0.52;
  cursor: not-allowed;
}
.svp-anchor-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1500;
  background: rgba(15, 23, 42, 0.36);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  font: 400 14px/1.45 -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif;
}
.svp-anchor-dialog {
  width: min(460px, 100%);
  border-radius: 8px;
  border: 1px solid var(--sv-line, #dfe4eb);
  background: var(--sv-paper, #fff);
  padding: 18px;
}
.svp-anchor-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--sv-line, #dfe4eb);
}
.svp-anchor-head h3 {
  margin: 2px 0 0;
  font-size: 16px;
}
.svp-anchor-head button {
  min-height: 30px;
  min-width: 30px;
  border: 1px solid var(--sv-line, #dfe4eb);
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  font-size: 18px;
}
.svp-anchor-list {
  margin: 14px 0 0;
  display: grid;
  gap: 10px;
  font-size: 13px;
}
.svp-anchor-list div {
  display: grid;
  grid-template-columns: 84px minmax(0, 1fr);
  gap: 8px;
}
.svp-anchor-list dt { color: var(--sv-sub, #5b687b); }
.svp-anchor-list dd { margin: 0; color: var(--sv-ink, #172235); }
.svp-anchor-list dd.quote {
  padding: 8px 10px;
  border-radius: 4px;
  background: var(--sv-ground, #f5f7fa);
  font-style: italic;
}
.svp-acc-ok { color: #147154; font-weight: 500; }
.svp-acc-deny { color: #945406; }

@container (max-width: 620px) {
  .svp-metrics { grid-template-columns: 1fr; }
  .svp-metric-cell { border-right: none; border-bottom: 1px solid var(--sv-line, #dfe4eb); }
  .svp-metric-cell:last-child { border-bottom: none; }
  .svp-table, .svp-table tbody, .svp-table .section-row, .svp-table .divider { display: block; }
  .svp-table thead { position: absolute; clip-path: inset(100%); width: 1px; overflow: hidden; }
  .svp-table .data { display: grid; gap: 5px; padding: 10px 14px; border-bottom: 1px solid var(--sv-line, #dfe4eb); }
  .svp-table .data td { height: auto; border: none; padding: 0; }
}
</style>
