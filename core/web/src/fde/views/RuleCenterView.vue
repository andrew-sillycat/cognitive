<template>
  <section class="rule-center-page">
    <header class="page-header">
      <div class="page-identity">

        <div class="title-line">
          <h1>规则中心</h1>
          <span v-if="source" :class="['release-badge', statusTone(source.solution.status)]">
            {{ statusLabel(source.solution.status) }}
          </span>
        </div>
        <p>查找由行业解决方案发布的 Logic、Policy 与 Action，并在锁定版本上执行只读试算。</p>
      </div>
      <button
        class="icon-button"
        type="button"
        title="刷新规则货架"
        aria-label="刷新规则货架"
        :disabled="isLoading"
        @click="reload">
        <span :class="{ spinning: isLoading }" aria-hidden="true">↻</span>
      </button>
    </header>

    <section v-if="source" class="release-strip" aria-label="当前解决方案发布来源">
      <div class="solution-identity">
        <span class="solution-mark" aria-hidden="true">SL</span>
        <div>
          <span class="strip-label">ACTIVE SOLUTION LOCK</span>
          <strong>{{ source.solution.name }}</strong>
          <code>{{ source.solution.id }}@{{ source.solution.version }}</code>
        </div>
      </div>
      <dl class="release-facts">
        <div>
          <dt>解决方案状态</dt>
          <dd :class="statusTone(source.solution.status)">{{ statusLabel(source.solution.status) }}</dd>
        </div>
        <div>
          <dt>领域发布</dt>
          <dd>{{ source.domains.length }} 个锁定版本</dd>
        </div>
        <div>
          <dt>语义契约</dt>
          <dd>{{ primaryDomain?.contract || '未声明' }}</dd>
        </div>
        <div>
          <dt>内容摘要</dt>
          <dd><code :title="source.solution.content_hash">{{ shortHash(source.solution.content_hash) }}</code></dd>
        </div>
      </dl>
      <div v-if="isPreviewRelease" class="preview-notice">
        <span aria-hidden="true">!</span>
        <p><strong>当前为预览发布</strong><small>允许发现与只读试算，不代表生产发布。</small></p>
      </div>
    </section>

    <nav class="asset-tabs" aria-label="规则资产类型">
      <button
        v-for="tab in assetTabs"
        :key="tab.key"
        :class="{ active: activeType === tab.key }"
        type="button"
        @click="changeType(tab.key)">
        <span class="tab-mark" aria-hidden="true">{{ tab.mark }}</span>
        <span>{{ tab.label }}</span>
        <b>{{ tabCount(tab.key) }}</b>
      </button>
    </nav>

    <section class="catalog-toolbar" aria-label="规则货架筛选">
      <form class="search-form" @submit.prevent="applySearch">
        <span aria-hidden="true">⌕</span>
        <input
          v-model="searchDraft"
          type="search"
          autocomplete="off"
          placeholder="搜索名称、资产 ID 或意图"
          aria-label="搜索规则资产">
        <button v-if="searchDraft" class="clear-search" type="button" title="清空" aria-label="清空搜索" @click="clearSearch">×</button>
        <button class="search-button" type="submit">搜索</button>
      </form>
      <div class="toolbar-meta">
        <span>仅展示 SemanticContract 导出资产</span>
        <label>
          每页
          <select :value="pageSize" aria-label="每页数量" @change="changePageSize">
            <option :value="10">10</option>
            <option :value="20">20</option>
            <option :value="30">30</option>
          </select>
        </label>
      </div>
    </section>

    <section class="rule-workspace">
      <aside class="asset-catalog" aria-label="规则资产列表">
        <header class="catalog-head">
          <div>
            <span>{{ activeTabLabel }}</span>
            <strong>{{ listTotal }} 项</strong>
          </div>
          <code v-if="appliedKeyword">keyword:{{ appliedKeyword }}</code>
          <span v-else>服务端分页</span>
        </header>

        <div class="catalog-body" aria-live="polite">
          <div v-if="isLoading" class="state-panel">
            <i class="loading-ring" aria-hidden="true"></i>
            <strong>正在读取规则货架</strong>
            <span>校验解决方案锁与语义契约</span>
          </div>
          <div v-else-if="hasListError" class="state-panel error">
            <span class="state-symbol" aria-hidden="true">!</span>
            <strong>规则货架暂不可用</strong>
            <span>{{ shelfResult.message || '请检查服务状态后重试。' }}</span>
            <button type="button" @click="reload">重试</button>
          </div>
          <div v-else-if="!items.length" class="state-panel">
            <span class="state-symbol" aria-hidden="true">∅</span>
            <strong>没有匹配的资产</strong>
            <span>调整关键词或切换资产类型。</span>
          </div>
          <button
            v-for="item in items"
            v-else
            :key="item.asset_ref"
            :class="['asset-row', `asset-${item.asset_type}`, { selected: selectedItem?.asset_ref === item.asset_ref }]"
            type="button"
            :aria-pressed="selectedItem?.asset_ref === item.asset_ref"
            @click="selectAsset(item)">
            <span class="asset-mark" aria-hidden="true">{{ assetMark(item.asset_type) }}</span>
            <span class="asset-copy">
              <span class="asset-title"><strong>{{ item.name }}</strong><span :class="statusTone(item.status)">{{ statusLabel(item.status) }}</span></span>
              <code>{{ item.id }}</code>
              <small>{{ item.domain }} · v{{ item.version || 'unversioned' }}</small>
            </span>
            <span class="asset-state">
              <b v-if="item.asset_type === 'logic'" :class="{ ready: item.runnable }">{{ item.runnable ? '可试算' : '仅查看' }}</b>
              <b v-else-if="item.asset_type === 'action'">{{ item.requires_approval ? '需审批' : '受控执行' }}</b>
              <b v-else>{{ item.rules?.length || 0 }} 条约束</b>
              <i aria-hidden="true">›</i>
            </span>
          </button>
        </div>

        <footer class="catalog-pagination">
          <span v-if="listTotal">{{ pageStart }}–{{ pageEnd }} / {{ listTotal }}</span>
          <span v-else>0 项</span>
          <div>
            <button type="button" title="上一页" aria-label="上一页" :disabled="page <= 1 || isLoading" @click="goPage(page - 1)">‹</button>
            <code>{{ page }} / {{ totalPages }}</code>
            <button type="button" title="下一页" aria-label="下一页" :disabled="page >= totalPages || isLoading" @click="goPage(page + 1)">›</button>
          </div>
        </footer>
      </aside>

      <main class="asset-inspector">
        <div v-if="!selectedItem" class="inspector-empty">
          <span aria-hidden="true">⌁</span>
          <strong>选择一项规则资产</strong>
          <p>版本、契约与运行能力将在此处展开。</p>
        </div>

        <template v-else>
          <header class="inspector-head">
            <div class="inspector-title">
              <span :class="['asset-kind', `asset-${selectedItem.asset_type}`]">{{ assetTypeLabel(selectedItem.asset_type) }}</span>
              <h2>{{ selectedItem.name }}</h2>
              <button type="button" title="复制不可变引用" @click="copyAssetRef">
                <code>{{ selectedItem.asset_ref }}</code><span aria-hidden="true">⧉</span>
              </button>
            </div>
            <div class="inspector-status">
              <span :class="statusTone(selectedItem.release_status)">{{ statusLabel(selectedItem.release_status) }}发布</span>
              <small>v{{ selectedItem.version || 'unversioned' }}</small>
            </div>
          </header>

          <section class="provenance-band" aria-label="资产发布来源">
            <div>
              <span>领域锁</span>
              <code>{{ selectedItem.domain_ref }}@{{ selectedItem.domain_version }}</code>
            </div>
            <div>
              <span>语义契约</span>
              <strong>{{ selectedItem.contract }}</strong>
            </div>
            <div>
              <span>领域摘要</span>
              <code :title="selectedDomain?.digest">{{ shortHash(selectedDomain?.digest || '') }}</code>
            </div>
          </section>

          <section class="inspector-section contract-section">
            <header class="section-heading">
              <div><span>EXECUTION CONTRACT</span><h3>执行契约</h3></div>
              <span v-if="selectedItem.asset_type === 'logic'" :class="['runtime-state', { ready: selectedItem.runnable }]">
                {{ selectedItem.runnable ? '运行时已接通' : runnableReason(selectedItem.runnable_reason) }}
              </span>
            </header>

            <template v-if="selectedItem.asset_type === 'logic'">
              <dl class="logic-meta">
                <div><dt>实现</dt><dd>{{ implementationLabel(selectedItem.implementation) }}</dd></div>
                <div><dt>裁决</dt><dd>{{ resolutionLabel(selectedItem.resolution) }}</dd></div>
                <div><dt>意图版本</dt><dd><code>{{ selectedItem.intent_revision || 'intent@missing' }}</code></dd></div>
              </dl>
              <div v-if="selectedItem.intent" class="intent-copy">
                <span>规则意图</span>
                <p>{{ selectedItem.intent }}</p>
              </div>
              <div class="port-table">
                <div class="port-head"><span>方向</span><span>端口</span><span>类型</span><span>说明</span></div>
                <div v-for="port in selectedItem.inputs || []" :key="`input-${port.name}`" class="port-row">
                  <span class="direction input">IN</span>
                  <code>{{ port.name }}</code>
                  <span>{{ portTypeLabel(port) }}</span>
                  <small>{{ port.description || (port.required ? '必填输入' : '可选输入') }}</small>
                </div>
                <div v-if="selectedItem.output" class="port-row output-row">
                  <span class="direction output">OUT</span>
                  <code>{{ selectedItem.output.name }}</code>
                  <span>{{ portTypeLabel(selectedItem.output) }}</span>
                  <small>{{ selectedItem.output.description || '确定性输出' }}</small>
                </div>
              </div>
              <div v-if="selectedItem.expression" class="expression-line">
                <span>表达式</span><code>{{ selectedItem.expression }}</code>
              </div>
            </template>

            <template v-else-if="selectedItem.asset_type === 'policy'">
              <ol class="governance-list">
                <li v-for="(rule, index) in selectedItem.rules || []" :key="rule"><span>{{ index + 1 }}</span><p>{{ rule }}</p></li>
              </ol>
            </template>

            <template v-else>
              <dl class="logic-meta action-meta">
                <div><dt>目标对象</dt><dd><code>{{ selectedItem.target_entity || '未声明' }}</code></dd></div>
                <div><dt>执行门禁</dt><dd>{{ selectedItem.requires_approval ? '人工审批' : '运行时策略' }}</dd></div>
              </dl>
              <div class="action-contracts">
                <section>
                  <h4>前置条件</h4>
                  <ul><li v-for="condition in selectedItem.preconditions || []" :key="condition">{{ condition }}</li></ul>
                </section>
                <section>
                  <h4>受控效果</h4>
                  <ul><li v-for="effect in selectedItem.effects || []" :key="effect">{{ effect }}</li></ul>
                </section>
              </div>
            </template>
          </section>

          <section v-if="selectedItem.asset_type === 'logic'" class="dry-run-tool">
            <header class="section-heading">
              <div><span>READ-ONLY RUNTIME</span><h3>Logic 试算</h3></div>
              <span class="readonly-badge">不写入本体 · 不触发 Action</span>
            </header>

            <div v-if="!selectedItem.runnable" class="runtime-unavailable">
              <span aria-hidden="true">∅</span>
              <div><strong>当前实现不可在此运行</strong><p>{{ runnableReason(selectedItem.runnable_reason) }}</p></div>
            </div>

            <form v-else class="run-form" @submit.prevent="executeDryRun">
              <div class="input-grid">
                <label v-for="port in selectedItem.inputs || []" :key="port.name" class="run-field">
                  <span>{{ port.description || port.name }}<b v-if="port.required">*</b></span>
                  <select v-if="port.type === 'boolean'" v-model="runContext[port.name]" :aria-label="port.name">
                    <option value="">请选择</option>
                    <option value="true">是 / true</option>
                    <option value="false">否 / false</option>
                  </select>
                  <input
                    v-else
                    v-model="runContext[port.name]"
                    :type="port.type === 'number' ? 'number' : 'text'"
                    :step="port.type === 'number' ? 'any' : undefined"
                    :placeholder="inputPlaceholder(port)"
                    :aria-label="port.name">
                  <small><code>{{ port.name }}</code><span>{{ portTypeLabel(port) }}</span></small>
                </label>
              </div>
              <label class="evidence-field">
                <span>证据或试算说明 <small>可选</small></span>
                <textarea v-model="runInput" rows="2" placeholder="填写本次试算引用的事实说明或证据片段"></textarea>
              </label>
              <div v-if="runError" class="run-error" role="alert"><span aria-hidden="true">!</span>{{ runError }}</div>
              <footer class="run-actions">
                <span v-if="hasSampleInput">已填入可编辑的试算样例</span>
                <span v-else>所需输入来自当前 Logic 端口契约</span>
                <button class="reset-button" type="button" :disabled="runState === 'running'" @click="resetRunForm">重置</button>
                <button class="run-button" type="submit" :disabled="!canRun">
                  <i v-if="runState === 'running'" class="button-spinner" aria-hidden="true"></i>
                  <span v-else aria-hidden="true">▶</span>
                  {{ runState === 'running' ? '正在试算' : '执行只读试算' }}
                </button>
              </footer>
            </form>

            <section v-if="runResult" class="run-result" aria-live="polite">
              <header>
                <div>
                  <span :class="['result-state', { matched: runResult.matched }]">{{ runResult.matched ? '计算完成' : '未产生结果' }}</span>
                  <h4>{{ runResult.logic_name }} <code>v{{ runResult.logic_version }}</code></h4>
                </div>
                <div class="confidence"><strong>{{ formatConfidence(runResult.confidence) }}</strong><span>确定度</span></div>
              </header>

              <div v-if="resultEntries.length" class="result-values">
                <div v-for="entry in resultEntries" :key="entry[0]">
                  <span>{{ entry[0] }}</span>
                  <strong>{{ entry[1] }}</strong>
                  <small>{{ outputUnitLabel }}</small>
                </div>
              </div>
              <p class="result-explanation">{{ runResult.explanation }}</p>

              <dl class="audit-grid">
                <div><dt>运行路径</dt><dd>{{ resolutionLabel(runResult.resolution) }}</dd></div>
                <div><dt>意图版本</dt><dd><code>{{ runResult.intent_revision }}</code></dd></div>
                <div><dt>Solution</dt><dd><code>{{ runResult.source?.solution_id }}@{{ runResult.source?.solution_version }}</code></dd></div>
                <div><dt>Domain Release</dt><dd><code>{{ runResult.source?.domain_ref }}@{{ runResult.source?.domain_version }}</code></dd></div>
              </dl>

              <div class="evidence-review">
                <section>
                  <h5>证据引用 <span>{{ runResult.evidence_refs.length }}</span></h5>
                  <ul v-if="runResult.evidence_refs.length"><li v-for="evidence in runResult.evidence_refs" :key="evidence">{{ evidence }}</li></ul>
                  <p v-else>本次执行未返回证据引用。</p>
                </section>
                <section>
                  <h5>复核标记 <span>{{ runResult.review_flags.length }}</span></h5>
                  <ul v-if="runResult.review_flags.length" class="review-flags"><li v-for="flag in runResult.review_flags" :key="flag">{{ reviewFlagLabel(flag) }}<code>{{ flag }}</code></li></ul>
                  <p v-else class="clean-result">没有待复核标记。</p>
                </section>
              </div>
            </section>
          </section>
        </template>
      </main>
    </section>

    <div v-if="notice" class="rule-toast" role="status">{{ notice }}</div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { getRuleShelf, runLogicDryRun } from '../api/ruleShelf.api'
import {
  ServiceStateEnum,
  type ServiceResult,
  type LogicDryRunResponseContract,
  type RuleAssetType,
  type RuleShelfItemContract,
  type RuleShelfPortContract,
  type RuleShelfResponseContract
} from '../types'

const assetTabs: Array<{ key: RuleAssetType; label: string; mark: string }> = [
  { key: 'logic', label: 'Logic 逻辑', mark: 'L' },
  { key: 'policy', label: 'Policy 策略', mark: 'P' },
  { key: 'action', label: 'Action 动作', mark: 'A' }
]

const activeType = ref<RuleAssetType>('logic')
const searchDraft = ref('')
const appliedKeyword = ref('')
const page = ref(1)
const pageSize = ref(10)
const shelfResult = ref<ServiceResult<RuleShelfResponseContract>>({ state: ServiceStateEnum.Loading, data: null, message: '' })
const retainedSource = ref<RuleShelfResponseContract['source'] | null>(null)
const retainedSummary = ref<RuleShelfResponseContract['summary']>({ logic: 0, policies: 0, actions: 0, total: 0 })
const selectedItem = ref<RuleShelfItemContract | null>(null)
const runContext = ref<Record<string, string>>({})
const runInput = ref('')
const runResult = ref<LogicDryRunResponseContract | null>(null)
const runError = ref('')
const runState = ref<'idle' | 'running' | 'success' | 'error'>('idle')
const hasSampleInput = ref(false)
const notice = ref('')

let loadSequence = 0
let toastTimer: ReturnType<typeof setTimeout> | undefined

const source = computed(() => shelfResult.value.data?.source || retainedSource.value)
const summary = computed(() => shelfResult.value.data?.summary || retainedSummary.value)
const items = computed(() => shelfResult.value.data?.items || [])
const listTotal = computed(() => shelfResult.value.data?.total || 0)
const totalPages = computed(() => Math.max(1, Math.ceil(listTotal.value / pageSize.value)))
const pageStart = computed(() => (listTotal.value ? (page.value - 1) * pageSize.value + 1 : 0))
const pageEnd = computed(() => Math.min(page.value * pageSize.value, listTotal.value))
const isLoading = computed(() => shelfResult.value.state === ServiceStateEnum.Loading)
const hasListError = computed(() => shelfResult.value.state !== ServiceStateEnum.Loading && shelfResult.value.state !== ServiceStateEnum.Ready)
const activeTabLabel = computed(() => assetTabs.find((tab) => tab.key === activeType.value)?.label || '规则资产')
const primaryDomain = computed(() => source.value?.domains[0])
const isPreviewRelease = computed(() => source.value?.solution.status === 'preview' || source.value?.domains.some((domain) => domain.status === 'preview'))
const selectedDomain = computed(() => source.value?.domains.find((domain) => domain.ref === selectedItem.value?.domain_ref))
const resultEntries = computed(() => Object.entries(runResult.value?.result || {}))
const outputUnitLabel = computed(() => unitLabel(selectedItem.value?.output?.unit || ''))
const canRun = computed(() => {
  if (!selectedItem.value?.runnable || runState.value === 'running') return false
  return (selectedItem.value.inputs || []).every((port) => !port.required || String(runContext.value[port.name] || '').trim() !== '')
})

function tabCount(type: RuleAssetType): number {
  if (type === 'logic') return summary.value.logic
  if (type === 'policy') return summary.value.policies
  return summary.value.actions
}

async function loadShelf(preferredAssetId = '') {
  const requestSequence = ++loadSequence
  const previousData = shelfResult.value.data
  shelfResult.value = { state: ServiceStateEnum.Loading, data: previousData, message: '' }

  const response = await getRuleShelf({
    type: activeType.value,
    keyword: appliedKeyword.value,
    page: page.value,
    page_size: pageSize.value
  })
  if (requestSequence !== loadSequence) return

  shelfResult.value = response
  if (response.state !== ServiceStateEnum.Ready || !response.data) {
    selectedItem.value = null
    resetDryRunState()
    return
  }

  retainedSource.value = response.data.source
  retainedSummary.value = response.data.summary
  const nextItem = response.data.items.find((item) => item.id === preferredAssetId)
    || response.data.items.find((item) => item.id === 'period-growth-delta')
    || response.data.items[0]
    || null
  selectAsset(nextItem)
}

function reload() {
  void loadShelf(selectedItem.value?.id)
}

function changeType(type: RuleAssetType) {
  if (type === activeType.value) return
  activeType.value = type
  page.value = 1
  selectedItem.value = null
  resetDryRunState()
  void loadShelf()
}

function applySearch() {
  appliedKeyword.value = searchDraft.value.trim()
  page.value = 1
  selectedItem.value = null
  void loadShelf()
}

function clearSearch() {
  searchDraft.value = ''
  if (!appliedKeyword.value) return
  appliedKeyword.value = ''
  page.value = 1
  void loadShelf()
}

function changePageSize(event: Event) {
  pageSize.value = Number((event.target as HTMLSelectElement).value)
  page.value = 1
  void loadShelf()
}

function goPage(nextPage: number) {
  if (nextPage < 1 || nextPage > totalPages.value || nextPage === page.value) return
  page.value = nextPage
  void loadShelf()
}

function selectAsset(item: RuleShelfItemContract | null) {
  selectedItem.value = item
  resetRunForm()
}

function resetDryRunState() {
  runContext.value = {}
  runInput.value = ''
  runResult.value = null
  runError.value = ''
  runState.value = 'idle'
  hasSampleInput.value = false
}

function resetRunForm() {
  resetDryRunState()
  if (!selectedItem.value || selectedItem.value.asset_type !== 'logic') return

  const context: Record<string, string> = {}
  for (const port of selectedItem.value.inputs || []) {
    context[port.name] = port.type === 'boolean' ? 'false' : ''
  }
  if (selectedItem.value.id === 'period-growth-delta') {
    context.current_growth_rate = '10.5'
    context.baseline_growth_rate = '7.0'
    runInput.value = '经济运行监测试算：当前增速与可比基线采用同一指标口径。'
    hasSampleInput.value = true
  }
  runContext.value = context
}

async function executeDryRun() {
  const item = selectedItem.value
  if (!item || item.asset_type !== 'logic' || !canRun.value) return

  for (const port of item.inputs || []) {
    if (port.type !== 'number' || !runContext.value[port.name]) continue
    if (!Number.isFinite(Number(runContext.value[port.name]))) {
      runError.value = `${port.description || port.name} 必须是有效数字。`
      return
    }
  }

  runState.value = 'running'
  runError.value = ''
  runResult.value = null
  const response = await runLogicDryRun(item.id, { input: runInput.value.trim(), context: { ...runContext.value } })
  if (response.state === ServiceStateEnum.Ready && response.data) {
    runResult.value = response.data
    runState.value = 'success'
    return
  }
  runState.value = 'error'
  runError.value = cleanErrorMessage(response.message || '试算失败，请检查输入后重试。')
}

async function copyAssetRef() {
  if (!selectedItem.value) return
  try {
    await navigator.clipboard.writeText(selectedItem.value.asset_ref)
    showNotice('不可变资产引用已复制')
  } catch {
    showNotice('浏览器未允许复制，请手动选择引用')
  }
}

function showNotice(message: string) {
  notice.value = message
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => { notice.value = '' }, 2600)
}

function cleanErrorMessage(message: string): string {
  return message.replace(/^.*?failed with \d+\s*/i, '').trim() || '试算失败，请检查输入后重试。'
}

function assetTypeLabel(type: RuleAssetType): string {
  if (type === 'logic') return 'LOGIC · 逻辑'
  if (type === 'policy') return 'POLICY · 策略'
  return 'ACTION · 动作'
}

function assetMark(type: RuleAssetType): string {
  if (type === 'logic') return 'L'
  if (type === 'policy') return 'P'
  return 'A'
}

function statusLabel(status?: string): string {
  const labels: Record<string, string> = {
    active: '有效',
    draft: '草稿',
    preview: '预览',
    published: '已发布',
    deprecated: '已弃用'
  }
  return labels[status || ''] || status || '未声明'
}

function statusTone(status?: string): string {
  if (status === 'active' || status === 'published') return 'status-good'
  if (status === 'preview' || status === 'draft') return 'status-preview'
  return 'status-muted'
}

function implementationLabel(value?: string): string {
  const labels: Record<string, string> = {
    deterministic_expression: '确定性表达式',
    decision_table: '决策表',
    deterministic_pipeline: '确定性管线',
    deterministic_sort: '确定性排序'
  }
  return labels[value || ''] || value || '未声明'
}

function resolutionLabel(value?: string): string {
  const labels: Record<string, string> = {
    deterministic: '确定性',
    hybrid: '混合裁决',
    reasoning: '推理运行时',
    model: '模型运行时',
    orchestrated: '编排运行时'
  }
  return labels[value || ''] || value || '未声明'
}

function runnableReason(reason?: string): string {
  const labels: Record<string, string> = {
    requires_reasoning_runtime: '需要推理运行时',
    implementation_not_available: '实现尚未接入运行时'
  }
  return labels[reason || ''] || reason || '仅支持查看契约'
}

function unitLabel(unit: string): string {
  const labels: Record<string, string> = {
    percent: '%',
    percentage_point: '百分点',
    coefficient: '系数'
  }
  return labels[unit] || unit
}

function portTypeLabel(port: RuleShelfPortContract): string {
  const type = port.type || 'any'
  const unit = unitLabel(port.unit || '')
  return unit ? `${type} · ${unit}` : type
}

function inputPlaceholder(port: RuleShelfPortContract): string {
  if (port.name === 'current_growth_rate') return '例如 10.5'
  if (port.name === 'baseline_growth_rate') return '例如 7.0'
  if (port.type === 'number') return '输入数值'
  if (port.type?.endsWith('[]')) return '输入 JSON 数组或引用'
  return `输入 ${port.name}`
}

function reviewFlagLabel(flag: string): string {
  const labels: Record<string, string> = {
    evidence_missing: '缺少正式证据引用',
    expression_error: '表达式执行异常',
    no_condition: '未提供确定性条件',
    no_llm_configured: '推理运行时未配置'
  }
  return labels[flag] || '需要人工复核'
}

function shortHash(value: string): string {
  if (!value) return '未提供'
  const normalized = value.replace(/^sha256:/, '')
  return normalized.length > 14 ? `${normalized.slice(0, 8)}…${normalized.slice(-6)}` : normalized
}

function formatConfidence(value?: number): string {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  return `${Math.round(value * 100)}%`
}

onMounted(() => { void loadShelf('period-growth-delta') })
onBeforeUnmount(() => { if (toastTimer) clearTimeout(toastTimer) })
</script>

<style lang="scss" scoped>
.rule-center-page {
  --rc-ink: #292b2d;
  --rc-muted: #6d6b68;
  --rc-faint: #918b84;
  --rc-paper: #f7f5f1;
  --rc-panel: #ffffff;
  --rc-line: #dedbd5;
  --rc-line-soft: #ece9e4;
  --rc-logic: #1f756a;
  --rc-logic-soft: #e8f2ef;
  --rc-policy: #a4662e;
  --rc-policy-soft: #F9FAFB;
  --rc-action: #3f6780;
  --rc-action-soft: #e9f0f4;
  --rc-danger: #a54f45;
  min-height: 100vh;
  padding: 22px 24px 30px;
  color: var(--rc-ink);
  font-family: "Avenir Next", "PingFang SC", "Microsoft YaHei", sans-serif;
}

button,
input,
select,
textarea {
  font: inherit;
  letter-spacing: 0;
}

button { cursor: pointer; }
button:disabled { cursor: not-allowed; }

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  max-width: 1440px;
  margin: 0 auto 16px;
}

.page-identity { min-width: 0; }
.eyebrow,
.strip-label,
.section-heading > div > span {
  display: block;
  color: var(--rc-logic);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0;
}

.title-line {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 3px;
}

.title-line h1 {
  margin: 0;
  color: #37322f;
  font-family: system-ui, sans-serif;
  font-size: 27px;
  font-weight: 700;
  line-height: 1.25;
  letter-spacing: 0;
}

.page-identity p {
  max-width: 760px;
  margin: 5px 0 0;
  color: var(--rc-muted);
  font-size: 12px;
  line-height: 1.6;
}

.release-badge,
.asset-title > span,
.inspector-status > span {
  padding: 3px 6px;
  border: 1px solid currentColor;
  border-radius: 4px;
  font-size: 9px;
  font-weight: 800;
  line-height: 1.2;
}

.status-good { color: #3f7564 !important; }
.status-preview { color: #a4662e !important; }
.status-muted { color: var(--rc-faint) !important; }

.icon-button {
  display: grid;
  flex: 0 0 34px;
  width: 34px;
  height: 34px;
  place-items: center;
  border: 1px solid var(--rc-line);
  border-radius: 6px;
  background: var(--rc-panel);
  color: var(--rc-muted);
  font-size: 18px;
}

.icon-button:hover:not(:disabled) { border-color: #9bada8; color: var(--rc-logic); }
.icon-button:disabled { opacity: 0.55; }
.spinning { display: inline-block; animation: spin 0.8s linear infinite; }

.release-strip {
  display: grid;
  grid-template-columns: minmax(220px, 0.7fr) minmax(420px, 1.5fr) minmax(220px, 0.65fr);
  gap: 18px;
  align-items: center;
  max-width: 1440px;
  min-height: 78px;
  margin: 0 auto 14px;
  padding: 12px 14px;
  border: 1px solid var(--rc-line);
  border-left: 3px solid var(--rc-logic);
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.88);
}

.solution-identity {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.solution-mark {
  display: grid;
  flex: 0 0 38px;
  width: 38px;
  height: 38px;
  place-items: center;
  border-radius: 6px;
  background: var(--rc-logic);
  color: #fff;
  font-family: system-ui, sans-serif;
  font-size: 12px;
  font-weight: 700;
}

.solution-identity div { min-width: 0; }
.solution-identity strong { display: block; margin-top: 2px; overflow: hidden; font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
.solution-identity code { display: block; margin-top: 2px; overflow: hidden; color: var(--rc-faint); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }

.release-facts {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  margin: 0;
}

.release-facts div {
  min-width: 0;
  padding: 2px 12px;
  border-left: 1px solid var(--rc-line-soft);
}

.release-facts dt { color: var(--rc-faint); font-size: 9px; }
.release-facts dd { margin: 4px 0 0; overflow: hidden; color: var(--rc-ink); font-size: 10px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.release-facts code { font-size: 9px; }

.preview-notice {
  display: flex;
  align-items: center;
  gap: 9px;
  min-width: 0;
  padding-left: 14px;
  border-left: 1px solid var(--rc-line-soft);
}

.preview-notice > span {
  display: grid;
  flex: 0 0 26px;
  width: 26px;
  height: 26px;
  place-items: center;
  border-radius: 50%;
  background: var(--rc-policy-soft);
  color: var(--rc-policy);
  font-size: 12px;
  font-weight: 900;
}

.preview-notice p { margin: 0; min-width: 0; }
.preview-notice strong { display: block; color: var(--rc-policy); font-size: 10px; }
.preview-notice small { display: block; margin-top: 2px; color: var(--rc-muted); font-size: 9px; line-height: 1.45; }

.asset-tabs {
  display: flex;
  max-width: 1440px;
  margin: 0 auto;
  border-bottom: 1px solid var(--rc-line);
}

.asset-tabs button {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 150px;
  min-height: 42px;
  padding: 7px 12px;
  border: 0;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--rc-muted);
  font-size: 11px;
  font-weight: 700;
}

.asset-tabs button:hover { color: var(--rc-ink); background: rgba(255, 255, 255, 0.45); }
.asset-tabs button.active { border-bottom-color: var(--rc-logic); color: var(--rc-logic); background: rgba(255, 255, 255, 0.72); }
.asset-tabs button b { margin-left: auto; color: var(--rc-faint); font-size: 10px; }
.tab-mark { display: grid; width: 23px; height: 23px; place-items: center; border: 1px solid var(--rc-line); border-radius: 4px; background: #fff; font-family: system-ui, sans-serif; font-size: 10px; }
.asset-tabs button.active .tab-mark { border-color: var(--rc-logic); background: var(--rc-logic); color: #fff; }

.catalog-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  max-width: 1440px;
  min-height: 54px;
  margin: 0 auto;
  padding: 9px 0;
}

.search-form {
  display: flex;
  align-items: center;
  width: min(440px, 48vw);
  height: 34px;
  border: 1px solid var(--rc-line);
  border-radius: 6px;
  background: var(--rc-panel);
  overflow: hidden;
}

.search-form > span { padding-left: 10px; color: var(--rc-faint); font-size: 15px; }
.search-form input { flex: 1; min-width: 0; height: 100%; padding: 0 8px; border: 0; outline: 0; color: var(--rc-ink); background: transparent; font-size: 11px; }
.search-form:focus-within { border-color: #86a49d; box-shadow: 0 0 0 2px rgba(31, 117, 106, 0.08); }
.clear-search { width: 28px; height: 100%; border: 0; background: transparent; color: var(--rc-faint); font-size: 16px; }
.search-button { align-self: stretch; padding: 0 13px; border: 0; border-left: 1px solid var(--rc-line); background: var(--rc-paper); color: var(--rc-logic); font-size: 10px; font-weight: 800; }
.search-button:hover { background: var(--rc-logic-soft); }

.toolbar-meta { display: flex; align-items: center; gap: 14px; color: var(--rc-faint); font-size: 9px; }
.toolbar-meta label { display: flex; align-items: center; gap: 6px; }
.toolbar-meta select { height: 30px; padding: 0 23px 0 8px; border: 1px solid var(--rc-line); border-radius: 5px; background: #fff; color: var(--rc-muted); font-size: 10px; }

.rule-workspace {
  display: grid;
  grid-template-columns: minmax(300px, 0.72fr) minmax(480px, 1.45fr);
  max-width: 1440px;
  min-height: 610px;
  margin: 0 auto;
  border: 1px solid var(--rc-line);
  border-radius: 8px;
  background: var(--rc-panel);
  box-shadow: 0 14px 38px rgba(55, 48, 42, 0.07);
  overflow: hidden;
}

.asset-catalog {
  display: grid;
  grid-template-rows: auto minmax(0, 1fr) auto;
  min-width: 0;
  border-right: 1px solid var(--rc-line);
  background: #fbfaf8;
}

.catalog-head,
.catalog-pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  min-height: 44px;
  padding: 8px 12px;
  border-bottom: 1px solid var(--rc-line);
  color: var(--rc-faint);
  font-size: 9px;
}

.catalog-head div { display: flex; align-items: baseline; gap: 7px; }
.catalog-head strong { color: var(--rc-ink); font-size: 11px; }
.catalog-head code { max-width: 48%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.catalog-body { min-height: 0; overflow: auto; }

.asset-row {
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr) auto;
  gap: 10px;
  align-items: center;
  width: 100%;
  min-height: 82px;
  padding: 10px 11px;
  border: 0;
  border-bottom: 1px solid var(--rc-line-soft);
  background: #fff;
  color: var(--rc-ink);
  text-align: left;
}

.asset-row:hover { background: #f8faf9; }
.asset-row.selected { position: relative; background: var(--rc-logic-soft); }
.asset-row.selected::before { position: absolute; inset: 0 auto 0 0; width: 3px; background: var(--rc-logic); content: ""; }
.asset-row.asset-policy.selected { background: var(--rc-policy-soft); }
.asset-row.asset-policy.selected::before { background: var(--rc-policy); }
.asset-row.asset-action.selected { background: var(--rc-action-soft); }
.asset-row.asset-action.selected::before { background: var(--rc-action); }

.asset-mark {
  display: grid;
  width: 34px;
  height: 34px;
  place-items: center;
  border: 1px solid #bcd5ce;
  border-radius: 6px;
  background: var(--rc-logic-soft);
  color: var(--rc-logic);
  font-family: system-ui, sans-serif;
  font-size: 11px;
  font-weight: 700;
}

.asset-policy .asset-mark { border-color: #dec9b5; background: var(--rc-policy-soft); color: var(--rc-policy); }
.asset-action .asset-mark { border-color: #c5d5de; background: var(--rc-action-soft); color: var(--rc-action); }
.asset-copy { min-width: 0; }
.asset-title { display: flex; align-items: center; gap: 6px; min-width: 0; }
.asset-title strong { overflow: hidden; font-size: 11px; text-overflow: ellipsis; white-space: nowrap; }
.asset-title > span { flex: 0 0 auto; padding: 2px 4px; font-size: 8px; }
.asset-copy > code { display: block; margin-top: 4px; overflow: hidden; color: var(--rc-muted); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.asset-copy > small { display: block; margin-top: 4px; overflow: hidden; color: var(--rc-faint); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.asset-state { display: grid; grid-template-columns: auto 10px; gap: 5px; align-items: center; color: var(--rc-faint); }
.asset-state b { color: var(--rc-muted); font-size: 8px; font-weight: 700; white-space: nowrap; }
.asset-state b.ready { color: var(--rc-logic); }
.asset-state i { font-size: 18px; font-style: normal; }

.state-panel {
  display: flex;
  min-height: 260px;
  padding: 28px 20px;
  align-items: center;
  justify-content: center;
  flex-direction: column;
  color: var(--rc-faint);
  text-align: center;
}

.state-panel strong { margin-top: 10px; color: var(--rc-muted); font-size: 12px; }
.state-panel > span:not(.state-symbol) { max-width: 280px; margin-top: 4px; font-size: 9px; line-height: 1.5; word-break: break-word; }
.state-panel button { margin-top: 12px; padding: 6px 12px; border: 1px solid var(--rc-line); border-radius: 5px; background: #fff; color: var(--rc-logic); font-size: 10px; }
.state-symbol { display: grid; width: 32px; height: 32px; place-items: center; border-radius: 50%; background: var(--rc-line-soft); color: var(--rc-muted); font-size: 14px; font-weight: 800; }
.state-panel.error .state-symbol { background: #f8e9e7; color: var(--rc-danger); }
.loading-ring { width: 25px; height: 25px; border: 2px solid var(--rc-line); border-top-color: var(--rc-logic); border-radius: 50%; animation: spin 0.8s linear infinite; }

.catalog-pagination {
  border-top: 1px solid var(--rc-line);
  border-bottom: 0;
}

.catalog-pagination div { display: flex; align-items: center; gap: 6px; }
.catalog-pagination button { display: grid; width: 27px; height: 27px; place-items: center; border: 1px solid var(--rc-line); border-radius: 5px; background: #fff; color: var(--rc-muted); font-size: 16px; }
.catalog-pagination button:hover:not(:disabled) { border-color: #91aaa4; color: var(--rc-logic); }
.catalog-pagination button:disabled { opacity: 0.38; }
.catalog-pagination code { min-width: 46px; color: var(--rc-muted); font-size: 9px; text-align: center; }

.asset-inspector { min-width: 0; background: #fff; }
.inspector-empty { display: flex; min-height: 610px; align-items: center; justify-content: center; flex-direction: column; color: var(--rc-faint); }
.inspector-empty > span { display: grid; width: 42px; height: 42px; place-items: center; border: 1px solid var(--rc-line); border-radius: 8px; background: var(--rc-paper); color: var(--rc-logic); font-size: 20px; }
.inspector-empty strong { margin-top: 12px; color: var(--rc-muted); font-size: 12px; }
.inspector-empty p { margin: 5px 0 0; font-size: 10px; }

.inspector-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 17px 19px 15px;
  border-bottom: 1px solid var(--rc-line);
}

.inspector-title { min-width: 0; }
.asset-kind { display: block; color: var(--rc-logic); font-size: 9px; font-weight: 800; }
.asset-kind.asset-policy { color: var(--rc-policy); }
.asset-kind.asset-action { color: var(--rc-action); }
.inspector-title h2 { margin: 5px 0 3px; font-family: system-ui, sans-serif; font-size: 20px; line-height: 1.3; letter-spacing: 0; }
.inspector-title > button { display: inline-flex; max-width: 100%; align-items: center; gap: 6px; padding: 2px 0; border: 0; background: transparent; color: var(--rc-faint); }
.inspector-title > button code { overflow: hidden; font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.inspector-title > button:hover { color: var(--rc-logic); }
.inspector-status { display: flex; flex: 0 0 auto; align-items: flex-end; flex-direction: column; gap: 5px; }
.inspector-status small { color: var(--rc-faint); font-family: "SFMono-Regular", Consolas, monospace; font-size: 9px; }

.provenance-band {
  display: grid;
  grid-template-columns: 1.4fr 0.8fr 0.7fr;
  background: #F9FAFB;
  border-bottom: 1px solid var(--rc-line);
}

.provenance-band div { min-width: 0; padding: 9px 16px; border-right: 1px solid var(--rc-line-soft); }
.provenance-band div:last-child { border-right: 0; }
.provenance-band span { display: block; color: var(--rc-faint); font-size: 8px; }
.provenance-band code,
.provenance-band strong { display: block; margin-top: 3px; overflow: hidden; color: var(--rc-muted); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }

.inspector-section,
.dry-run-tool { padding: 17px 19px; border-bottom: 1px solid var(--rc-line); }
.dry-run-tool { border-bottom: 0; background: #fbfcfb; }
.section-heading { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 12px; }
.section-heading h3 { margin: 2px 0 0; font-size: 13px; font-weight: 750; letter-spacing: 0; }
.runtime-state,
.readonly-badge { color: var(--rc-policy); font-size: 9px; font-weight: 700; }
.runtime-state.ready { color: var(--rc-logic); }
.readonly-badge { color: var(--rc-faint); font-weight: 600; }

.logic-meta {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  margin: 0 0 12px;
  border: 1px solid var(--rc-line-soft);
  border-radius: 6px;
}

.logic-meta div { min-width: 0; padding: 9px 10px; border-right: 1px solid var(--rc-line-soft); }
.logic-meta div:last-child { border-right: 0; }
.logic-meta dt { color: var(--rc-faint); font-size: 8px; }
.logic-meta dd { margin: 4px 0 0; overflow: hidden; color: var(--rc-muted); font-size: 10px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.logic-meta code { font-size: 8px; }
.action-meta { grid-template-columns: 1fr 1fr; }

.intent-copy { display: grid; grid-template-columns: 70px 1fr; gap: 10px; margin-bottom: 12px; padding: 9px 10px; border-left: 2px solid var(--rc-logic); background: var(--rc-logic-soft); }
.intent-copy span { color: var(--rc-logic); font-size: 9px; font-weight: 800; }
.intent-copy p { margin: 0; color: #455652; font-size: 10px; line-height: 1.55; }

.port-table { border: 1px solid var(--rc-line); border-radius: 6px; overflow: hidden; }
.port-head,
.port-row { display: grid; grid-template-columns: 48px minmax(120px, 0.8fr) minmax(105px, 0.7fr) minmax(180px, 1.5fr); gap: 8px; align-items: center; }
.port-head { min-height: 28px; padding: 5px 9px; background: var(--rc-paper); color: var(--rc-faint); font-size: 8px; font-weight: 800; }
.port-row { min-height: 40px; padding: 7px 9px; border-top: 1px solid var(--rc-line-soft); font-size: 9px; }
.port-row code { overflow: hidden; color: var(--rc-ink); text-overflow: ellipsis; white-space: nowrap; }
.port-row > span:nth-child(3) { color: var(--rc-muted); }
.port-row small { color: var(--rc-faint); line-height: 1.4; }
.output-row { background: #f7faf9; }
.direction { width: 30px; padding: 2px 0; border-radius: 3px; text-align: center; font-size: 7px; font-weight: 900; }
.direction.input { background: var(--rc-action-soft); color: var(--rc-action); }
.direction.output { background: var(--rc-logic-soft); color: var(--rc-logic); }
.expression-line { display: flex; align-items: center; gap: 10px; margin-top: 9px; padding: 8px 10px; border: 1px dashed #c9d3cf; border-radius: 5px; color: var(--rc-faint); font-size: 8px; }
.expression-line code { color: var(--rc-logic); font-size: 10px; }

.governance-list { margin: 0; padding: 0; list-style: none; border-top: 1px solid var(--rc-line-soft); }
.governance-list li { display: grid; grid-template-columns: 26px 1fr; gap: 10px; align-items: start; padding: 10px 2px; border-bottom: 1px solid var(--rc-line-soft); }
.governance-list li > span { display: grid; width: 24px; height: 24px; place-items: center; border-radius: 4px; background: var(--rc-policy-soft); color: var(--rc-policy); font-size: 9px; font-weight: 800; }
.governance-list p { margin: 2px 0 0; color: var(--rc-muted); font-size: 10px; line-height: 1.5; }

.action-contracts { display: grid; grid-template-columns: 1fr 1fr; gap: 18px; }
.action-contracts section { min-width: 0; }
.action-contracts h4 { margin: 0 0 7px; color: var(--rc-action); font-size: 10px; }
.action-contracts ul { margin: 0; padding: 0; list-style: none; border-top: 1px solid var(--rc-line-soft); }
.action-contracts li { position: relative; padding: 8px 4px 8px 16px; border-bottom: 1px solid var(--rc-line-soft); color: var(--rc-muted); font-size: 9px; line-height: 1.5; }
.action-contracts li::before { position: absolute; top: 12px; left: 3px; width: 5px; height: 5px; border-radius: 50%; background: var(--rc-action); content: ""; }

.runtime-unavailable { display: flex; align-items: center; gap: 11px; padding: 15px; border: 1px dashed var(--rc-line); border-radius: 6px; color: var(--rc-faint); }
.runtime-unavailable > span { display: grid; flex: 0 0 30px; width: 30px; height: 30px; place-items: center; border-radius: 50%; background: var(--rc-line-soft); }
.runtime-unavailable strong { display: block; color: var(--rc-muted); font-size: 10px; }
.runtime-unavailable p { margin: 3px 0 0; font-size: 9px; }

.run-form { padding-top: 2px; }
.input-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.run-field,
.evidence-field { display: flex; min-width: 0; flex-direction: column; gap: 5px; }
.run-field > span,
.evidence-field > span { color: var(--rc-muted); font-size: 9px; font-weight: 700; }
.run-field > span b { margin-left: 3px; color: var(--rc-danger); }
.evidence-field > span small { color: var(--rc-faint); font-size: 8px; font-weight: 500; }
.run-field input,
.run-field select,
.evidence-field textarea { width: 100%; border: 1px solid var(--rc-line); border-radius: 5px; outline: 0; background: #fff; color: var(--rc-ink); font-size: 11px; }
.run-field input,
.run-field select { height: 34px; padding: 0 9px; }
.evidence-field { margin-top: 10px; }
.evidence-field textarea { min-height: 52px; padding: 8px 9px; line-height: 1.5; resize: vertical; }
.run-field input:focus,
.run-field select:focus,
.evidence-field textarea:focus { border-color: #86a49d; box-shadow: 0 0 0 2px rgba(31, 117, 106, 0.08); }
.run-field > small { display: flex; justify-content: space-between; gap: 8px; color: var(--rc-faint); font-size: 8px; }
.run-field > small code { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

.run-error { display: flex; align-items: flex-start; gap: 7px; margin-top: 10px; padding: 8px 10px; border: 1px solid #ebc8c3; border-radius: 5px; background: #fff5f3; color: var(--rc-danger); font-size: 9px; line-height: 1.5; }
.run-error span { font-weight: 900; }
.run-actions { display: flex; align-items: center; justify-content: flex-end; gap: 8px; margin-top: 11px; }
.run-actions > span:first-child { margin-right: auto; color: var(--rc-faint); font-size: 8px; }
.reset-button,
.run-button { min-height: 32px; padding: 6px 11px; border-radius: 5px; font-size: 9px; font-weight: 800; }
.reset-button { border: 1px solid var(--rc-line); background: #fff; color: var(--rc-muted); }
.run-button { display: inline-flex; align-items: center; gap: 6px; border: 1px solid var(--rc-logic); background: var(--rc-logic); color: #fff; }
.run-button:hover:not(:disabled) { background: #195f57; }
.run-button:disabled { border-color: #b9c5c2; background: #b9c5c2; opacity: 0.8; }
.button-spinner { width: 11px; height: 11px; border: 1px solid rgba(255, 255, 255, 0.45); border-top-color: #fff; border-radius: 50%; animation: spin 0.7s linear infinite; }

.run-result { margin-top: 15px; border: 1px solid #bad2cb; border-radius: 7px; background: #fff; overflow: hidden; }
.run-result > header { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 11px 13px; border-bottom: 1px solid #dbe9e5; background: var(--rc-logic-soft); }
.result-state { color: var(--rc-danger); font-size: 8px; font-weight: 800; }
.result-state.matched { color: var(--rc-logic); }
.run-result h4 { margin: 3px 0 0; font-size: 11px; }
.run-result h4 code { margin-left: 4px; color: var(--rc-muted); font-size: 8px; }
.confidence { display: flex; align-items: flex-end; flex-direction: column; }
.confidence strong { color: var(--rc-logic); font-family: system-ui, sans-serif; font-size: 18px; }
.confidence span { color: var(--rc-faint); font-size: 8px; }
.result-values { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); border-bottom: 1px solid var(--rc-line-soft); }
.result-values div { min-width: 0; padding: 13px; border-right: 1px solid var(--rc-line-soft); }
.result-values span { display: block; overflow: hidden; color: var(--rc-faint); font-family: "SFMono-Regular", Consolas, monospace; font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
.result-values strong { display: inline-block; margin-top: 5px; color: var(--rc-logic); font-family: system-ui, sans-serif; font-size: 23px; }
.result-values small { margin-left: 6px; color: var(--rc-muted); font-size: 9px; }
.result-explanation { margin: 0; padding: 10px 13px; border-bottom: 1px solid var(--rc-line-soft); color: var(--rc-muted); font-size: 9px; line-height: 1.55; }
.audit-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); margin: 0; border-bottom: 1px solid var(--rc-line-soft); }
.audit-grid div { min-width: 0; padding: 8px 13px; border-right: 1px solid var(--rc-line-soft); border-bottom: 1px solid var(--rc-line-soft); }
.audit-grid div:nth-child(even) { border-right: 0; }
.audit-grid dt { color: var(--rc-faint); font-size: 8px; }
.audit-grid dd { margin: 3px 0 0; overflow: hidden; color: var(--rc-muted); font-size: 9px; font-weight: 700; text-overflow: ellipsis; white-space: nowrap; }
.audit-grid code { font-size: 8px; }
.evidence-review { display: grid; grid-template-columns: 1fr 1fr; }
.evidence-review section { min-width: 0; padding: 10px 13px 12px; border-right: 1px solid var(--rc-line-soft); }
.evidence-review section:last-child { border-right: 0; }
.evidence-review h5 { display: flex; justify-content: space-between; margin: 0 0 7px; color: var(--rc-muted); font-size: 9px; }
.evidence-review h5 span { color: var(--rc-faint); }
.evidence-review ul { margin: 0; padding: 0; list-style: none; }
.evidence-review li { padding: 5px 0; border-top: 1px solid var(--rc-line-soft); color: var(--rc-muted); font-size: 8px; line-height: 1.45; word-break: break-word; }
.evidence-review p { margin: 0; color: var(--rc-faint); font-size: 8px; line-height: 1.5; }
.review-flags li { display: flex; justify-content: space-between; gap: 8px; color: var(--rc-policy); }
.review-flags code { color: var(--rc-faint); font-size: 7px; }
.evidence-review .clean-result { color: var(--rc-logic); }

.rule-toast { position: fixed; right: 22px; bottom: 22px; z-index: 1600; padding: 9px 12px; border-radius: 6px; background: #292b2d; color: #fff; box-shadow: 0 12px 30px rgba(0, 0, 0, 0.18); font-size: 10px; }

@keyframes spin { to { transform: rotate(360deg); } }

@media (max-width: 1180px) {
  .release-strip { grid-template-columns: minmax(220px, 0.8fr) minmax(400px, 1.4fr); }
  .preview-notice { grid-column: 1 / -1; padding: 8px 0 0; border-top: 1px solid var(--rc-line-soft); border-left: 0; }
  .rule-workspace { grid-template-columns: minmax(285px, 0.68fr) minmax(430px, 1.3fr); }
}

@media (max-width: 940px) {
  .release-strip { grid-template-columns: 1fr; }
  .release-facts { border-top: 1px solid var(--rc-line-soft); }
  .release-facts div:first-child { border-left: 0; }
  .preview-notice { grid-column: auto; }
  .rule-workspace { grid-template-columns: 1fr; }
  .asset-catalog { border-right: 0; border-bottom: 1px solid var(--rc-line); }
  .catalog-body { max-height: 390px; }
  .inspector-empty { min-height: 300px; }
}

@media (max-width: 680px) {
  .rule-center-page { padding: 14px 12px 24px; }
  .page-header { align-items: center; }
  .title-line h1 { font-size: 23px; }
  .page-identity p { font-size: 11px; }
  .release-strip { gap: 11px; padding: 11px; }
  .release-facts { grid-template-columns: 1fr 1fr; }
  .release-facts div { padding: 8px; border-bottom: 1px solid var(--rc-line-soft); }
  .release-facts div:nth-child(odd) { border-left: 0; }
  .asset-tabs { overflow-x: auto; }
  .asset-tabs button { flex: 0 0 auto; min-width: 132px; }
  .catalog-toolbar { align-items: stretch; flex-direction: column; gap: 8px; }
  .search-form { width: 100%; }
  .toolbar-meta { justify-content: space-between; }
  .toolbar-meta > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .rule-workspace { min-height: 0; }
  .catalog-body { max-height: 360px; }
  .inspector-head { padding: 14px 12px; }
  .inspector-title h2 { font-size: 18px; }
  .provenance-band { grid-template-columns: 1fr; }
  .provenance-band div { border-right: 0; border-bottom: 1px solid var(--rc-line-soft); }
  .inspector-section,
  .dry-run-tool { padding: 14px 12px; }
  .logic-meta { grid-template-columns: 1fr; }
  .logic-meta div { border-right: 0; border-bottom: 1px solid var(--rc-line-soft); }
  .logic-meta div:last-child { border-bottom: 0; }
  .intent-copy { grid-template-columns: 1fr; gap: 4px; }
  .port-head { display: none; }
  .port-row { grid-template-columns: 38px minmax(0, 1fr); gap: 4px 7px; padding: 9px; }
  .port-row > span:nth-child(3),
  .port-row small { grid-column: 2; }
  .action-contracts,
  .input-grid,
  .evidence-review { grid-template-columns: 1fr; }
  .action-contracts { gap: 14px; }
  .run-actions { flex-wrap: wrap; }
  .run-actions > span:first-child { flex: 0 0 100%; }
  .run-result > header { align-items: flex-start; }
  .audit-grid { grid-template-columns: 1fr; }
  .audit-grid div { border-right: 0; }
  .evidence-review section { border-right: 0; border-bottom: 1px solid var(--rc-line-soft); }
  .evidence-review section:last-child { border-bottom: 0; }
}

@media (prefers-reduced-motion: reduce) {
  .spinning,
  .loading-ring,
  .button-spinner { animation-duration: 1.8s; }
}
</style>
