<template>
  <section class="knowledge-lineage-page">
    <CognitivePageHeader :title="t('cognitive.nav.lineage')" />

    <section class="mode-bar">
      <div class="mode-switch">
        <n-button
          v-for="modeItem in modeOptions"
          :key="modeItem.value"
          size="small"
          round
          :type="mode === modeItem.value ? 'primary' : 'default'"
          :secondary="mode !== modeItem.value"
          @click="setMode(modeItem.value)">
          {{ modeItem.label }}
        </n-button>
      </div>
    </section>

    <section v-if="mode !== LineageModeEnum.Reasoning" class="toolbar">
      <div class="filters">
        <n-input v-model:value="query" class="search-input" size="small" clearable placeholder="搜索对象、关系、业务能力、业务场景、Logic、Action..." />
        <n-select v-model:value="typeFilter" class="filter-select" size="small" :options="typeFilterOptions" />
        <n-select v-model:value="statusFilter" class="filter-select" size="small" :options="statusFilterOptions" />
      </div>
    </section>

    <section v-if="mode !== LineageModeEnum.Reasoning" class="layout">
      <aside class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">{{ mode === LineageModeEnum.Fact ? '对象与关系' : '能力与设计资产' }}</div>
            <div class="panel-note">{{ mode === LineageModeEnum.Fact ? '事实来源入口' : '设计来源入口' }}</div>
          </div>
        </div>
        <div class="asset-list">
          <button
            v-for="asset in displayedAssets"
            :key="asset.id"
            type="button"
            :class="['asset-row', { active: selectedAssetId === asset.id }]"
            @click="selectedAssetId = asset.id">
            <span class="asset-title">{{ asset.name }}</span>
            <span class="asset-meta">
              <span v-for="chip in asset.chips" :key="chip" class="chip">{{ chip }}</span>
            </span>
          </button>
          <div v-if="!displayedAssets.length" class="empty">没有匹配条目</div>
        </div>
        <ListPagination
          v-model:offset="assetPg.offset.value"
          v-model:limit="assetPg.limit.value"
          :total="assetPg.total.value" />
      </aside>

      <article class="panel detail">
        <div class="panel-head">
          <div>
            <div class="panel-title">{{ mode === LineageModeEnum.Fact ? '事实来源详情' : '设计来源详情' }}</div>
            <div class="panel-note">{{ mode === LineageModeEnum.Fact ? '数据供给 / pipeline / 确认 / 图谱投影' : 'AI 熔炉坊 / 上下文 / proposal / 发布确认' }}</div>
          </div>
        </div>
        <div v-if="selectedAsset" class="detail-body">
          <template v-if="mode === LineageModeEnum.Fact">
            <section class="section">
              <h2 class="focus-title">{{ selectedFactAsset?.asset }}</h2>
              <div class="kv">
                <span>来源类型</span><strong>事实来源</strong>
                <span>当前摘要</span><strong>{{ selectedFactAsset?.summary }}</strong>
                <span>状态</span><strong>{{ selectedFactAsset?.status }}</strong>
                <span>图谱投影</span><strong>{{ selectedFactAsset?.projection }}</strong>
              </div>
            </section>

            <section class="section">
              <div class="section-title">来源脉络</div>
              <div class="source-chain">
                <div v-for="node in factSourceChain" :key="node.type" class="chain-node">
                  <div>
                    <div class="node-type">{{ node.type }}</div>
                    <div class="node-main">{{ node.main }}</div>
                  </div>
                  <div>
                    <p class="node-desc">{{ node.description }}</p>
                    <span class="edge-label">{{ node.edge }}</span>
                  </div>
                </div>
              </div>
            </section>

            <section class="section">
              <div class="section-title">字段 / 端点来源</div>
              <table class="field-table">
                <thead>
                  <tr><th>项</th><th>来源</th><th>规则</th></tr>
                </thead>
                <tbody>
                  <tr v-for="field in selectedFactAsset?.fields" :key="field.name">
                    <td><strong>{{ field.name }}</strong></td>
                    <td>{{ field.source }}</td>
                    <td>{{ field.rule }}</td>
                  </tr>
                </tbody>
              </table>
            </section>

            <section class="bridge">
              <div class="bridge-text"><strong>交汇命脉：</strong>事实来源要能被推理读取，后端需提供 entity_id + property + provenance_ref。</div>
              <n-button secondary size="small" @click="jumpToReasoning">查看相关推理</n-button>
            </section>
          </template>

          <template v-else>
            <section class="section">
              <h2 class="focus-title">{{ selectedDesignAsset?.asset }}</h2>
              <div class="kv">
                <span>来源类型</span><strong>设计来源</strong>
                <span>当前摘要</span><strong>{{ selectedDesignAsset?.summary }}</strong>
                <span>状态</span><strong>{{ selectedDesignAsset?.status }}</strong>
                <span>使用去向</span><strong>{{ selectedDesignAsset?.usedBy }}</strong>
              </div>
            </section>

            <section class="section">
              <div class="section-title">设计脉络</div>
              <div class="source-chain">
                <div v-for="node in designSourceChain" :key="node.type" class="chain-node">
                  <div>
                    <div class="node-type">{{ node.type }}</div>
                    <div class="node-main">{{ node.main }}</div>
                  </div>
                  <div>
                    <p class="node-desc">{{ node.description }}</p>
                    <span class="edge-label">{{ node.edge }}</span>
                  </div>
                </div>
              </div>
            </section>

            <section class="section">
              <div class="section-title">设计材料</div>
              <table class="field-table">
                <thead>
                  <tr><th>材料</th><th>内容</th></tr>
                </thead>
                <tbody>
                  <tr v-for="material in selectedDesignAsset?.materials" :key="material.name">
                    <td><strong>{{ material.name }}</strong></td>
                    <td>{{ material.content }}</td>
                  </tr>
                </tbody>
              </table>
            </section>
          </template>
        </div>
        <div v-else class="empty">调整筛选条件</div>
      </article>
    </section>

    <section v-else class="layout">
      <aside class="panel">
        <div class="panel-head">
          <div>
            <div class="panel-title">推理记录</div>
            <div class="panel-note">CapabilityTrace / RuleTrace 列表</div>
          </div>
        </div>
        <div class="asset-list">
          <button
            v-for="trace in reasoningTraces"
            :key="trace.id"
            type="button"
            :class="['asset-row', { active: selectedTraceId === trace.id }]"
            @click="selectedTraceId = trace.id">
            <span class="asset-title">{{ trace.name }}</span>
            <span class="asset-meta">
              <span v-for="chip in trace.chips" :key="chip" class="chip">{{ chip }}</span>
            </span>
          </button>
        </div>
        <ListPagination
          v-model:offset="tracePg.offset.value"
          v-model:limit="tracePg.limit.value"
          :total="tracePg.total.value" />
      </aside>

      <article class="panel detail">
        <div class="panel-head">
          <div>
            <div class="panel-title">{{ selectedTrace?.name }}</div>
            <div class="panel-note">{{ selectedTrace?.capability }} · confidence {{ selectedTrace?.confidence }}</div>
          </div>
        </div>
        <div v-if="selectedTrace" class="detail-body">
          <section class="section">
            <h2 class="focus-title">{{ selectedTrace.capability }}</h2>
            <div class="kv">
              <span>来源类型</span><strong>推理溯源</strong>
              <span>状态</span><strong>{{ selectedTrace.status }}</strong>
              <span>整体置信度</span><strong>{{ selectedTrace.confidence }}</strong>
              <span>记录粒度</span><strong>一次 CapabilityTrace / RuleTrace</strong>
            </div>
          </section>

          <section class="section">
            <div class="section-title">输入与证据高亮</div>
            <p class="trace-input">
              <template v-for="segment in highlightedInput" :key="segment.text">
                <span :class="{ mark: segment.mark }">{{ segment.text }}</span>
              </template>
            </p>
          </section>

          <section class="section">
            <div class="section-title">读取的事实 · projected_facts</div>
            <div class="fact-grid">
              <button v-for="fact in selectedTrace.facts" :key="fact.name" type="button" class="fact-card" @click="jumpToFact(fact.assetId)">
                <strong>{{ fact.name }} = {{ fact.value }}</strong>
                <p>{{ fact.source }}<br>点击后进入事实来源。</p>
              </button>
            </div>
            <div class="bridge compact-bridge">
              <div class="bridge-text"><strong>交汇命脉：</strong>projected_facts 必须带 entity_id + property + provenance_ref；裸值无法钻到事实来源。</div>
            </div>
          </section>

          <section class="section">
            <div class="section-title">推理链 · rule_evaluations</div>
            <div class="rule-list">
              <div v-for="rule in selectedTrace.rules" :key="rule.name" :class="['rule-node', rule.status]">
                <div class="rule-head">
                  <div>
                    <div class="rule-name">{{ rule.status === 'matched' ? '✓' : '✗' }} {{ rule.name }}</div>
                    <div class="rule-reason">{{ rule.reason }}</div>
                  </div>
                  <span :class="['chip', rule.status === 'matched' ? 'gold' : 'gray']">{{ rule.score }}</span>
                </div>
              </div>
            </div>
          </section>

          <section class="section">
            <div class="section-title">冲突裁决与结论</div>
            <div class="card-grid">
              <div class="info-card"><strong>冲突裁决</strong><p>{{ selectedTrace.conflict }}</p></div>
              <div class="info-card"><strong>投递建议</strong><p>{{ selectedTrace.routing }}</p></div>
              <div class="info-card"><strong>拟办意见</strong><p>{{ selectedTrace.opinion }}</p></div>
              <div class="info-card"><strong>复核提示</strong><p>{{ selectedTrace.review }}</p></div>
            </div>
          </section>
        </div>
      </article>
    </section>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { createLogger, usePagination } from '@dintal/common'
import type { UsePaginationOffsetReturn } from '@dintal/common'
import { NButton, NInput, NSelect } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import CognitivePageHeader from '../components/CognitivePageHeader.vue'
import ListPagination from '../components/ListPagination.vue'
import { getLineageDesignAssets, getLineageFactAssets, getLineageReasoningTraces } from '../api/lineage.api'
import { BackendStateEnum } from '../types'

const logger = createLogger('KnowledgeLineageView')

const LineageModeEnum = {
  Fact: 'fact',
  Design: 'design',
  Reasoning: 'reasoning'
} as const

type LineageMode = (typeof LineageModeEnum)[keyof typeof LineageModeEnum]

const LineageAssetTypeEnum = {
  All: 'all',
  Object: 'object',
  Relation: 'relation',
  Capability: 'capability',
  Scenario: 'scenario',
  Logic: 'logic',
  Action: 'action'
} as const

type LineageAssetType = (typeof LineageAssetTypeEnum)[keyof typeof LineageAssetTypeEnum]

const LineageStatusEnum = {
  All: 'all',
  Active: 'active',
  Draft: 'draft',
  Confirmed: 'confirmed',
  Review: 'review'
} as const

type LineageStatus = (typeof LineageStatusEnum)[keyof typeof LineageStatusEnum]

type ReasoningRuleStatus = 'matched' | 'unmatched' | 'skipped'

interface FieldSource {
  name: string
  source: string
  rule: string
}

interface DesignMaterial {
  name: string
  content: string
}

interface BaseAsset {
  id: string
  type: Exclude<LineageAssetType, 'all'>
  status: Exclude<LineageStatus, 'all'>
  name: string
  description: string
  chips: string[]
  asset: string
  summary: string
}

interface FactAsset extends BaseAsset {
  origin: string
  pipeline: string
  confirm: string
  projection: string
  fields: FieldSource[]
}

interface DesignAsset extends BaseAsset {
  origin: string
  contexts: string
  proposal: string
  confirm: string
  usedBy: string
  materials: DesignMaterial[]
}

interface ChainNode {
  type: string
  main: string
  description: string
  edge: string
}

interface ReasoningFact {
  name: string
  value: string
  source: string
  assetId: string
}

interface ReasoningRule {
  status: ReasoningRuleStatus
  name: string
  reason: string
  score: string
}

interface ReasoningTrace {
  id: string
  status: string
  name: string
  description: string
  chips: string[]
  capability: string
  confidence: string
  input: string
  marks: string[]
  facts: ReasoningFact[]
  rules: ReasoningRule[]
  conflict: string
  routing: string
  opinion: string
  review: string
}

const modeOptions = [
  { value: LineageModeEnum.Fact, label: '事实来源' },
  { value: LineageModeEnum.Design, label: '设计来源' },
  { value: LineageModeEnum.Reasoning, label: '推理溯源' }
]

const typeFilterOptions = [
  { value: LineageAssetTypeEnum.All, label: '类型: 全部' },
  { value: LineageAssetTypeEnum.Object, label: '对象' },
  { value: LineageAssetTypeEnum.Relation, label: '关系' },
  { value: LineageAssetTypeEnum.Capability, label: '业务能力' },
  { value: LineageAssetTypeEnum.Scenario, label: '业务场景' },
  { value: LineageAssetTypeEnum.Logic, label: 'Logic' },
  { value: LineageAssetTypeEnum.Action, label: 'Action' }
]

const statusFilterOptions = [
  { value: LineageStatusEnum.All, label: '状态: 全部' },
  { value: LineageStatusEnum.Active, label: 'active' },
  { value: LineageStatusEnum.Draft, label: 'draft' },
  { value: LineageStatusEnum.Confirmed, label: '已确认' },
  { value: LineageStatusEnum.Review, label: '需复核' }
]

// ── 列表状态 + 服务端分页/筛选 ──
const mode = ref<LineageMode>(LineageModeEnum.Fact)
const query = ref('')
const typeFilter = ref<LineageAssetType>(LineageAssetTypeEnum.All)
const statusFilter = ref<LineageStatus>(LineageStatusEnum.All)
const selectedAssetId = ref('')
const selectedTraceId = ref('')

const factAssets = ref<FactAsset[]>([])
const designAssets = ref<DesignAsset[]>([])
const reasoningTraces = ref<ReasoningTrace[]>([])

// 事实/设计共用资产列表分页(切 mode 时复位);推理溯源独立分页
const assetPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn
const tracePg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn

async function loadFactAssets() {
  const res = await getLineageFactAssets({
    keyword: query.value.trim() || undefined,
    type: typeFilter.value,
    status: statusFilter.value,
    offset: assetPg.offset.value,
    limit: assetPg.limit.value
  })
  if (res.state === BackendStateEnum.Ready && res.data) {
    factAssets.value = res.data.items as unknown as FactAsset[]
    assetPg.setTotal(res.data.total)
    if (!factAssets.value.some((a) => a.id === selectedAssetId.value)) selectedAssetId.value = factAssets.value[0]?.id ?? ''
  } else {
    logger.warn(`loadFactAssets: ${res.message}`)
  }
}

async function loadDesignAssets() {
  const res = await getLineageDesignAssets({
    keyword: query.value.trim() || undefined,
    type: typeFilter.value,
    status: statusFilter.value,
    offset: assetPg.offset.value,
    limit: assetPg.limit.value
  })
  if (res.state === BackendStateEnum.Ready && res.data) {
    designAssets.value = res.data.items as unknown as DesignAsset[]
    assetPg.setTotal(res.data.total)
    if (!designAssets.value.some((a) => a.id === selectedAssetId.value)) selectedAssetId.value = designAssets.value[0]?.id ?? ''
  } else {
    logger.warn(`loadDesignAssets: ${res.message}`)
  }
}

async function loadReasoningTraces() {
  const res = await getLineageReasoningTraces({
    offset: tracePg.offset.value,
    limit: tracePg.limit.value
  })
  if (res.state === BackendStateEnum.Ready && res.data) {
    reasoningTraces.value = res.data.items as unknown as ReasoningTrace[]
    tracePg.setTotal(res.data.total)
    if (!reasoningTraces.value.some((tr) => tr.id === selectedTraceId.value)) selectedTraceId.value = reasoningTraces.value[0]?.id ?? ''
  } else {
    logger.warn(`loadReasoningTraces: ${res.message}`)
  }
}

// 当前 mode 对应的资产列表加载
function loadActiveAssets() {
  if (mode.value === LineageModeEnum.Design) void loadDesignAssets()
  else void loadFactAssets()
}

// 资产分页/筛选变化 → 重新拉取(服务端分页+筛选)
watch([() => assetPg.offset.value, () => assetPg.limit.value], () => {
  if (mode.value !== LineageModeEnum.Reasoning) loadActiveAssets()
})
watch([query, typeFilter, statusFilter], () => {
  assetPg.setPage(1)
  if (mode.value !== LineageModeEnum.Reasoning) loadActiveAssets()
})
watch([() => tracePg.offset.value, () => tracePg.limit.value], () => {
  void loadReasoningTraces()
})

onMounted(() => {
  void loadFactAssets()
  void loadReasoningTraces()
})

const displayedAssets = computed<(FactAsset | DesignAsset)[]>(() => (mode.value === LineageModeEnum.Design ? designAssets.value : factAssets.value))
const selectedAsset = computed(() => displayedAssets.value.find((asset) => asset.id === selectedAssetId.value) ?? displayedAssets.value[0])
const selectedFactAsset = computed(() => selectedAsset.value as FactAsset | undefined)
const selectedDesignAsset = computed(() => selectedAsset.value as DesignAsset | undefined)
const selectedTrace = computed(() => reasoningTraces.value.find((trace) => trace.id === selectedTraceId.value) ?? reasoningTraces.value[0])
const factSourceChain = computed<ChainNode[]>(() => {
  const asset = selectedFactAsset.value
  if (!asset) return []
  return [
    { type: 'Raw / Source', main: asset.origin, description: '来自数据供给中的文件、API、文档或人工确认材料。', edge: 'source' },
    { type: 'Pipeline', main: asset.pipeline, description: 'Pipeline 是对象或关系来源脉络中的加工过程，不作为本页独立入口。', edge: 'process' },
    { type: 'Confirm', main: asset.confirm, description: '确认后成为 active 对象或关系；候选不进入正式图谱。', edge: 'governance' },
    { type: 'Projection', main: asset.projection, description: '实例图谱展示业务对象和关系，不展示 pipeline/task 细节。', edge: 'graph' }
  ]
})
const designSourceChain = computed<ChainNode[]>(() => {
  const asset = selectedDesignAsset.value
  if (!asset) return []
  return [
    { type: 'Origin', main: asset.origin, description: '设计来源可能来自 AI 熔炉坊试制、业务场景草稿、FDE 编辑或历史模型包。', edge: 'design source' },
    { type: 'Context Used', main: asset.contexts, description: '记录生成或设计时显式加入的上下文，不默认假设 AI 看过全部资产。', edge: 'context' },
    { type: 'Proposal', main: asset.proposal, description: '设计变更通过 ChangeProposal 留痕；确认前不进入 active。', edge: 'proposal' },
    { type: 'Confirmation', main: asset.confirm, description: '记录谁确认、何时发布、是否仍处于 draft 或 review。', edge: 'governance' }
  ]
})
const highlightedInput = computed(() => {
  const trace = selectedTrace.value
  if (!trace) return []
  let remaining = trace.input
  const segments: Array<{ text: string; mark: boolean }> = []
  for (const mark of trace.marks) {
    const index = remaining.indexOf(mark)
    if (index === -1) continue
    if (index > 0) segments.push({ text: remaining.slice(0, index), mark: false })
    segments.push({ text: mark, mark: true })
    remaining = remaining.slice(index + mark.length)
  }
  if (remaining) segments.push({ text: remaining, mark: false })
  return segments
})

function setMode(nextMode: LineageMode) {
  mode.value = nextMode
  query.value = ''
  typeFilter.value = LineageAssetTypeEnum.All
  statusFilter.value = LineageStatusEnum.All
  selectedAssetId.value = ''
  if (nextMode !== LineageModeEnum.Reasoning) {
    assetPg.setPage(1)
    loadActiveAssets()
  }
}

function jumpToFact(assetId: string) {
  mode.value = LineageModeEnum.Fact
  query.value = ''
  typeFilter.value = LineageAssetTypeEnum.All
  statusFilter.value = LineageStatusEnum.All
  selectedAssetId.value = assetId
  assetPg.setPage(1)
  void loadFactAssets()
}

function jumpToReasoning() {
  mode.value = LineageModeEnum.Reasoning
}
</script>

<style lang="scss" scoped>
.knowledge-lineage-page {
  box-sizing: border-box;
  max-width: 100%;
  overflow-x: hidden;
  min-height: calc(100vh - var(--spacing-36));
  padding: var(--spacing-24) var(--spacing-30) var(--spacing-48);
  color: var(--color-text-primary);
}

.title-row,
.asset-meta,
.rule-head,
.drawer-footer {
  @apply f-row;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--spacing-8);
}

.filters {
  @apply f-row;
  flex-wrap: nowrap;
  align-items: center;
  gap: var(--spacing-8);
  width: 100%;
}


.claim-row {
  justify-content: flex-end;
  max-width: 470px;
}

.claim {
  border: 1px solid color-mix(in srgb, var(--warm-grey-10), transparent 90%);
  border-radius: var(--radius-full);
  background: color-mix(in srgb, var(--yellow-1), transparent 12%);
  padding: var(--spacing-8) var(--spacing-10);
  color: var(--color-text-secondary);
  font-size: var(--font-size-11);
  white-space: nowrap;

  strong {
    color: var(--teal-10);
  }
}

.mode-switch {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  width: min(620px, 100%);
  margin: 0 0 var(--spacing-18);
  border: 1px solid color-mix(in srgb, var(--teal-10), transparent 82%);
  border-radius: var(--radius-xl);
  background: color-mix(in srgb, var(--yellow-1), transparent 10%);
  box-shadow: var(--shadow-lg);
  padding: var(--spacing-6);

  :deep(.n-button) {
    width: 100%;
    height: var(--spacing-40);
    font-size: var(--font-size-14);
    font-weight: var(--font-weight-bold);
  }
}

.summary-strip {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--spacing-10);
  margin-bottom: var(--spacing-14);
}

.summary-card,
.toolbar,
.panel {
  border: 1px solid color-mix(in srgb, var(--warm-grey-10), transparent 89%);
  background: color-mix(in srgb, var(--yellow-1), transparent 8%);
  box-shadow: var(--shadow-lg);
}

.summary-card {
  border-radius: var(--radius-xl);
  padding: var(--spacing-14) var(--spacing-14);
}

.summary-k,
.section-title,
.node-type {
  color: var(--color-text-tertiary);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.summary-v {
  color: var(--teal-10);
  font-size: var(--font-size-15);
  font-weight: var(--font-weight-bold);
}

.summary-p,
.asset-desc,
.node-desc,
.info-card p,
.fact-card p,
.rule-reason,
.toolbar-note {
  color: var(--color-text-secondary);
  font-size: var(--font-size-13);
  line-height: 1.65;
}

.summary-p {
  margin: var(--spacing-4) 0 0;
}

.toolbar {
  @apply f-row;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-14);
  margin-bottom: var(--spacing-14);
  border-radius: var(--radius-xl);
  padding: var(--spacing-12);
}

.search-input {
  flex: 1 1 auto;
  min-width: 0;
}

.filter-select {
  flex: 0 0 auto;
  width: 136px;
}

.layout {
  display: grid;
  grid-template-columns: 390px minmax(0, 1fr);
  gap: var(--spacing-16);
  align-items: start;
}

.panel {
  border-radius: var(--radius-xl);
  overflow: hidden;
}

.panel-head {
  @apply f-row;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-12);
  border-bottom: 1px solid color-mix(in srgb, var(--warm-grey-10), transparent 89%);
  background: color-mix(in srgb, var(--yellow-1), transparent 12%);
  padding: var(--spacing-14) var(--spacing-16);
}

.panel-title {
  color: var(--teal-10);
  font-size: var(--font-size-13);
  font-weight: var(--font-weight-bold);
}

.panel-note {
  color: var(--color-text-tertiary);
  font-size: var(--font-size-11);
}

.asset-list {
  display: grid;
}

.asset-row {
  display: grid;
  gap: var(--spacing-10);
  width: 100%;
  border: 0;
  border-bottom: 1px solid color-mix(in srgb, var(--warm-grey-10), transparent 94%);
  background: transparent;
  padding: var(--spacing-16) var(--spacing-18);
  text-align: left;
  cursor: pointer;

  &:hover,
  &.active {
    background: color-mix(in srgb, var(--teal-10), transparent 95%);
  }
}

.asset-title {
  color: var(--teal-10);
  font-size: var(--font-size-16);
  font-weight: var(--font-weight-bold);
  line-height: 1.4;
}

.chip,
.mock-tag {
  display: inline-flex;
  align-items: center;
  width: max-content;
  border-radius: var(--radius-full);
  background: color-mix(in srgb, var(--teal-10), transparent 90%);
  color: var(--teal-10);
  padding: var(--spacing-4) var(--spacing-8);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
}

.chip.gold,
.asset-meta .chip:nth-child(2) {
  background: color-mix(in srgb, var(--yellow-8), transparent 88%);
  color: var(--yellow-9);
}

.chip.blue,
.asset-meta .chip:nth-child(3) {
  background: color-mix(in srgb, var(--teal-8), transparent 88%);
  color: var(--teal-8);
}

.chip.gray {
  background: color-mix(in srgb, var(--warm-grey-8), transparent 88%);
  color: var(--warm-grey-8);
}

.mock-tag {
  margin-left: var(--spacing-6);
  background: color-mix(in srgb, var(--orange-8), transparent 88%);
  color: var(--orange-8);
  font-weight: var(--font-weight-regular);
}

.detail {
  min-height: 720px;
}

.detail-body {
  padding: var(--spacing-16);
}

.section {
  margin-bottom: var(--spacing-14);
  border: 1px solid color-mix(in srgb, var(--teal-10), transparent 88%);
  border-radius: var(--radius-xl);
  background: linear-gradient(135deg, color-mix(in srgb, var(--yellow-1), transparent 3%), color-mix(in srgb, var(--teal-10), transparent 97%));
  padding: var(--spacing-18);
}

.focus-title {
  margin: 0 0 var(--spacing-12);
  color: var(--teal-10);
  font-family: Georgia, 'Times New Roman', serif;
  font-size: var(--font-size-30);
  line-height: 1.2;
}

.kv {
  display: grid;
  grid-template-columns: 132px minmax(0, 1fr);
  gap: var(--spacing-10) var(--spacing-14);
  color: var(--color-text-secondary);
  font-size: var(--font-size-14);
  line-height: 1.6;

  strong {
    color: var(--color-text-primary);
    font-weight: var(--font-weight-bold);
  }
}

.source-chain,
.rule-list {
  display: grid;
  gap: var(--spacing-8);
}

.chain-node {
  position: relative;
  display: grid;
  grid-template-columns: 168px minmax(0, 1fr);
  gap: var(--spacing-14);
  align-items: start;
  border: 1px solid color-mix(in srgb, var(--teal-10), transparent 90%);
  border-radius: var(--radius-lg);
  background: color-mix(in srgb, var(--yellow-1), transparent 8%);
  padding: var(--spacing-14) var(--spacing-16);

  &:not(:last-child)::after {
    position: absolute;
    bottom: calc(var(--spacing-8) * -1);
    left: 86px;
    width: 2px;
    height: var(--spacing-8);
    background: color-mix(in srgb, var(--teal-10), transparent 75%);
    content: '';
  }
}

.node-main {
  color: var(--teal-10);
  font-size: var(--font-size-15);
  font-weight: var(--font-weight-bold);
  line-height: 1.45;
}

.edge-label {
  display: inline-flex;
  width: max-content;
  margin-top: var(--spacing-6);
  border-radius: var(--radius-full);
  background: color-mix(in srgb, var(--teal-10), transparent 92%);
  color: var(--teal-10);
  padding: var(--spacing-4) var(--spacing-8);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
}

.field-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-14);
  line-height: 1.55;

  th {
    border-bottom: 1px solid color-mix(in srgb, var(--warm-grey-10), transparent 92%);
    padding: var(--spacing-8);
    color: var(--color-text-tertiary);
    font-size: var(--font-size-10);
    letter-spacing: 0.05em;
    text-align: left;
    text-transform: uppercase;
  }

  td {
    border-bottom: 1px solid color-mix(in srgb, var(--warm-grey-10), transparent 95%);
    padding: var(--spacing-8) var(--spacing-8);
    vertical-align: top;
  }

  strong {
    color: var(--teal-10);
  }
}

.bridge {
  @apply f-row;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-12);
  border: 1px dashed color-mix(in srgb, var(--yellow-8), transparent 65%);
  border-radius: var(--radius-lg);
  background: color-mix(in srgb, var(--yellow-8), transparent 94%);
  padding: var(--spacing-12) var(--spacing-14);
}

.compact-bridge {
  margin-top: var(--spacing-10);
}

.bridge-text {
  color: var(--yellow-9);
  font-size: var(--font-size-12);
  line-height: 1.6;
}

.trace-input {
  color: var(--teal-10);
  font-family: Georgia, 'Times New Roman', serif;
  font-size: var(--font-size-18);
  line-height: 1.72;
}

.mark {
  border-bottom: 2px solid color-mix(in srgb, var(--yellow-8), transparent 55%);
  border-radius: var(--radius-xs);
  background: color-mix(in srgb, var(--yellow-8), transparent 80%);
  padding: 0 var(--spacing-4);
}

.fact-grid,
.card-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--spacing-10);
}

.fact-card,
.info-card {
  display: grid;
  gap: var(--spacing-4);
  border: 1px solid color-mix(in srgb, var(--warm-grey-10), transparent 92%);
  border-radius: var(--radius-lg);
  background: var(--color-bg-base);
  padding: var(--spacing-12);
  text-align: left;
}

.fact-card {
  cursor: pointer;

  &:hover {
    border-color: color-mix(in srgb, var(--teal-10), transparent 70%);
    background: color-mix(in srgb, var(--teal-10), transparent 96%);
  }
}

.fact-card strong,
.info-card strong {
  color: var(--teal-10);
  font-size: var(--font-size-12);
}

.rule-node {
  border: 1px solid color-mix(in srgb, var(--warm-grey-10), transparent 92%);
  border-radius: var(--radius-lg);
  background: var(--color-bg-base);
  overflow: hidden;

  &.matched {
    border-left: 5px solid var(--teal-10);
  }

  &.unmatched {
    border-left: 5px solid var(--warm-grey-8);
  }

  &.skipped {
    border-left: 5px solid var(--yellow-8);
  }
}

.rule-head {
  align-items: flex-start;
  justify-content: space-between;
  padding: var(--spacing-14) var(--spacing-14);
}

.rule-name {
  margin-bottom: var(--spacing-6);
  color: var(--teal-10);
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-bold);
}

.empty {
  padding: var(--spacing-32);
  color: var(--color-text-tertiary);
  font-size: var(--font-size-13);
  text-align: center;
}

@media (max-width: 1180px) {
  .summary-strip,
  .layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .page-head {
    flex-direction: column;
  }

  .claim-row {
    justify-content: flex-start;
  }
}

@media (max-width: 860px) {
  .knowledge-lineage-page {
    padding: var(--spacing-16);
  }

  .search-input {
    min-width: 0;
  }

  .chain-node,
  .kv,
  .fact-grid,
  .card-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .chain-node:not(:last-child)::after {
    left: var(--spacing-24);
  }
}
</style>
