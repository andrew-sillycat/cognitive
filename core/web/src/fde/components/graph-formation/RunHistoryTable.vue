<template>
  <div class="run-history">
    <ServiceGapState
      v-if="runsResult.state !== ServiceStateEnum.Ready"
      :state="runsResult.state"
      :message="runsResult.message || '样本运行记录不可用'"
      @retry="$emit('retry')" />
    <template v-else>
      <div v-if="!runs.length" class="rh-empty">尚无样本试跑。保存并验证当前 revision 后，从设计页启动一次试跑。</div>
      <div v-else class="run-list">
        <article v-for="run in runPage.items" :key="run.id" :class="['run-card', { expanded: expandedId === run.id }]">
          <button class="run-summary" type="button" @click="expandedId = expandedId === run.id ? null : run.id">
            <span class="run-revision"><small>REVISION</small><b>rev {{ run.revision }}</b></span>
            <span class="run-time"><small>开始时间</small><code>{{ run.result.started_at }}</code></span>
            <span><small>状态</small><i :class="['rh-status', run.result.status]">● {{ statusLabel(run.result.status) }}</i></span>
            <span><small>节点</small><b>{{ run.result.nodes.length }}</b></span>
            <span><small>问题</small><b>{{ run.result.issues.length }}</b></span>
            <span><small>耗时</small><code>{{ formatDuration(run.result.duration_ms) }}</code></span>
            <em>{{ expandedId === run.id ? '收起' : '查看节点结果' }}</em>
          </button>
          <div v-if="expandedId === run.id" class="run-detail">
            <div v-if="run.result.issues.length" class="run-issues">
              <b>运行问题</b><span v-for="issue in run.result.issues" :key="issue">{{ issue }}</span>
            </div>
            <table class="node-table">
              <thead><tr><th>节点</th><th>算子契约</th><th>输入</th><th>输出</th><th>状态</th><th>耗时</th><th>数据</th></tr></thead>
              <tbody>
                <template v-for="node in run.result.nodes" :key="node.node_id">
                  <tr>
                    <td><b>{{ node.node_id }}</b></td>
                    <td><code>{{ node.operator_ref }}</code></td>
                    <td>{{ node.input_rows }}</td>
                    <td>{{ outputSummary(node.output_rows) }}</td>
                    <td><i :class="['rh-status', node.status]">{{ statusLabel(node.status) }}</i></td>
                    <td><code>{{ formatDuration(node.duration_ms) }}</code></td>
                    <td><NButton size="tiny" secondary :disabled="!node.preview?.length" @click.stop="openInspector(run, node)">查看数据</NButton></td>
                  </tr>
                  <tr v-if="node.error_message || node.preview?.length" class="preview-row">
                    <td colspan="7">
                      <div v-if="node.error_message" class="node-error">{{ node.error_message }}</div>
                      <button v-if="node.preview?.length" class="preview-summary" type="button" @click="openInspector(run, node)">
                        <b>{{ node.preview_port }} · {{ node.preview.length }} 行预览</b>
                        <span>{{ previewHint(node.preview[0] ?? {}) }}</span>
                        <i>打开数据检查器 ↑</i>
                      </button>
                    </td>
                  </tr>
                </template>
              </tbody>
            </table>
          </div>
        </article>
      </div>
      <ListPagination v-bind="runPage.controls" label="样本运行记录分页" />
    </template>

    <NDrawer v-model:show="inspectorVisible" placement="bottom" height="min(70vh, 680px)">
      <NDrawerContent :title="inspectorTitle" closable>
        <div v-if="selectedNode" class="data-inspector">
          <header class="di-summary">
            <div><span>RUN</span><b>rev {{ selectedRun?.revision }}</b><code>{{ selectedRun?.id }}</code></div>
            <div><span>NODE</span><b>{{ selectedNode.node_id }}</b><code>{{ selectedNode.operator_ref }}</code></div>
            <div><span>PORT</span><b>{{ selectedNode.preview_port || '—' }}</b><code>{{ selectedNode.preview?.length || 0 }} 条受控预览</code></div>
            <div><span>STATUS</span><b :class="['di-state', selectedNode.status]">{{ statusLabel(selectedNode.status) }}</b><code>{{ formatDuration(selectedNode.duration_ms) }}</code></div>
          </header>

          <div v-if="evidenceFacts.length" class="evidence-strip">
            <span v-for="fact in evidenceFacts" :key="fact.label"><small>{{ fact.label }}</small><b :title="fact.value">{{ fact.value }}</b></span>
          </div>

          <div v-if="diagnosticFacts.length" class="diagnostic-strip">
            <span v-for="fact in diagnosticFacts" :key="fact.label"><small>{{ fact.label }}</small><b :title="fact.value">{{ fact.value }}</b></span>
          </div>

          <div v-if="redactedFields.length" class="redaction-note">
            二进制或超长字段未进入浏览器预览：{{ redactedFields.join('、') }}。摘要和 SHA-256 证据仍保留。
          </div>

          <div v-if="previewRows.length" class="di-table-wrap">
            <table class="di-table">
              <thead><tr><th>#</th><th v-for="column in previewColumns" :key="column">{{ columnLabel(column) }}</th></tr></thead>
              <tbody>
                <tr v-for="(row, rowIndex) in previewRows" :key="rowIndex">
                  <td>{{ rowIndex + 1 }}</td>
                  <td v-for="column in previewColumns" :key="column" :class="{ 'is-text': column === 'text' || column === 'evidence_span' }" :title="displayValue(row[column], false)">
                    {{ displayValue(row[column]) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else class="rh-empty">这个节点没有可展示的样本行。</div>

          <details v-if="previewRows.length" class="raw-contract">
            <summary>查看受控 JSON 契约</summary>
            <pre>{{ JSON.stringify(previewRows, null, 2) }}</pre>
          </details>
        </div>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<script setup lang="ts">
import ListPagination from '../ListPagination.vue'
import { useLocalList } from '../../composables/useLocalList'
import { NButton, NDrawer, NDrawerContent } from 'naive-ui'
import { computed, ref } from 'vue'
import type { GraphFormationRunsResponse, PipelineSampleNodeResultContract, PipelineSampleRunContract } from '../../api/graphFormation.api'
import type { ServiceResult } from '../../types'
import { ServiceStateEnum } from '../../types'
import ServiceGapState from '../ServiceGapState.vue'

const props = defineProps<{ runsResult: ServiceResult<GraphFormationRunsResponse> }>()
defineEmits<{ (e: 'retry'): void }>()

const expandedId = ref<string | null>(null)
const inspectorVisible = ref(false)
const selectedRun = ref<PipelineSampleRunContract | null>(null)
const selectedNode = ref<PipelineSampleNodeResultContract | null>(null)
const runs = computed<PipelineSampleRunContract[]>(() => props.runsResult.data?.items ?? [])
const runPage = useLocalList(() => runs.value, () => runs.value[0]?.task_id)
const previewRows = computed(() => selectedNode.value?.preview ?? [])
const previewColumns = computed(() => {
  const keys = new Set<string>()
  previewRows.value.forEach(row => Object.keys(row).forEach(key => {
    if (!key.endsWith('_base64') && key !== '_preview_redacted_fields') keys.add(key)
  }))
  const priority = ['text', 'block_kind', 'name', 'target_ref', 'confidence', 'source_ref', 'evidence_span', '_source_page', '_source_page_end', '_source_block', '_source_block_start', '_source_block_end', '_ocr_status', '_ocr_confidence', '_document_provider', '_document_provider_version', '_document_digest', '_evidence_ref']
  return [...keys].sort((a, b) => {
    const ai = priority.indexOf(a)
    const bi = priority.indexOf(b)
    if (ai >= 0 || bi >= 0) return (ai < 0 ? 999 : ai) - (bi < 0 ? 999 : bi)
    return a.localeCompare(b)
  }).slice(0, 18)
})
const redactedFields = computed(() => [...new Set(previewRows.value.flatMap(row => Array.isArray(row._preview_redacted_fields) ? row._preview_redacted_fields.map(String) : []))])
const evidenceFacts = computed(() => {
  const row = previewRows.value[0] ?? {}
  const facts: Array<{ label: string; value: string }> = []
  const add = (label: string, value: unknown) => {
    if (value !== undefined && value !== null && String(value).trim() && String(value) !== '<nil>') facts.push({ label, value: String(value) })
  }
  add('页码', rangeValue(row._source_page, row._source_page_end))
  add('块位置', rangeValue(row._source_block ?? row._source_block_start, row._source_block_end))
  add('解析器', [row._document_provider, row._document_provider_version].filter(Boolean).join(' '))
  add('OCR', [row._ocr_provider, row._ocr_status].filter(Boolean).join(' · '))
  add('OCR 置信度', row._ocr_confidence)
  add('证据摘要', row._document_digest ?? row._evidence_ref)
  return facts
})
const diagnosticFacts = computed(() => {
  const diagnostics = selectedNode.value?.diagnostics
  if (!diagnostics) return []
  const facts: Array<{ label: string; value: string }> = []
  const add = (label: string, value: unknown) => {
    if (value !== undefined && value !== null && String(value).trim() && String(value) !== '0') facts.push({ label, value: String(value) })
  }
  add('处理行', diagnostics.total_rows)
  if (diagnostics.page_count) add('页面', `${diagnostics.page_count} 页${diagnostics.page_start ? ` · ${rangeValue(diagnostics.page_start, diagnostics.page_end)}` : ''}`)
  add('证据行', diagnostics.evidence_rows)
  add('OCR 状态', counterSummary(diagnostics.ocr_statuses))
  add('OCR Provider', counterSummary(diagnostics.ocr_providers))
  add('块类型', counterSummary(diagnostics.block_kinds))
  add('候选类型', counterSummary(diagnostics.candidate_kinds))
  add('问题行', diagnostics.issue_rows)
  return facts
})
const inspectorTitle = computed(() => selectedNode.value ? `数据检查器 · ${selectedNode.value.node_id}` : '数据检查器')

const labels: Record<string, string> = {
  text: '文本', block_kind: '块类型', name: '名称', target_ref: '目标', confidence: '置信度', source_ref: '来源', evidence_span: '证据片段',
  _source_page: '页码', _source_page_end: '结束页', _source_block: '块', _source_block_start: '起始块', _source_block_end: '结束块',
  _ocr_status: 'OCR 状态', _ocr_confidence: 'OCR 置信度', _document_provider: '解析器', _document_provider_version: '解析器版本',
  _document_digest: '文档摘要', _evidence_ref: '证据引用'
}

function openInspector(run: PipelineSampleRunContract, node: PipelineSampleNodeResultContract) {
  selectedRun.value = run
  selectedNode.value = node
  inspectorVisible.value = true
}

function rangeValue(start: unknown, end: unknown) {
  if (start === undefined || start === null || String(start) === '') return ''
  return end !== undefined && end !== null && String(end) !== String(start) ? `${start}–${end}` : String(start)
}

function columnLabel(key: string) { return labels[key] || key }

function counterSummary(counter?: Record<string, number>) {
  return Object.entries(counter ?? {}).sort((a, b) => b[1] - a[1]).map(([label, count]) => `${label} ${count}`).join(' · ')
}

function displayValue(value: unknown, truncate = true) {
  if (value === undefined || value === null || value === '') return '—'
  const text = typeof value === 'object' ? JSON.stringify(value) : String(value)
  return truncate && text.length > 180 ? `${text.slice(0, 180)}…` : text
}

function previewHint(row: Record<string, unknown>) {
  const page = rangeValue(row._source_page, row._source_page_end)
  const provider = [row._document_provider, row._ocr_provider].filter(Boolean).join(' + ')
  return [page ? `第 ${page} 页` : '', provider, row.block_kind ? String(row.block_kind) : ''].filter(Boolean).join(' · ') || '已生成受控预览'
}

function statusLabel(status: string) {
  return status === 'success' ? '成功' : status === 'failed' ? '失败' : status
}

function formatDuration(ms: number) {
  if (ms < 1000) return `${ms}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

function outputSummary(outputs: Record<string, number>) {
  return Object.entries(outputs).map(([port, count]) => `${port} ${count}`).join(' · ') || '—'
}
</script>

<style lang="scss" scoped>
.run-history { padding: 4px 0; }
.run-list { display: flex; flex-direction: column; gap: 8px; }
.run-card { border: 1px solid var(--line); border-radius: 10px; background: var(--panel); overflow: hidden; }
.run-card.expanded { border-color: rgba(181, 122, 78, 0.42); }
.run-summary {
  display: grid;
  width: 100%;
  grid-template-columns: 82px minmax(180px, 1.4fr) 90px 70px 70px 80px 100px;
  gap: 12px;
  align-items: center;
  border: 0;
  padding: 12px 14px;
  background: transparent;
  color: var(--ink);
  text-align: left;
  cursor: pointer;
  > span { display: flex; min-width: 0; flex-direction: column; gap: 3px; }
  small { color: var(--faint); font-size: 7px; font-weight: 800; letter-spacing: 0.08em; }
  b { font-size: 11px; }
  code { overflow: hidden; color: var(--muted); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
  em { color: var(--graph); font-size: 9px; font-style: normal; font-weight: 700; text-align: right; }
}
.run-revision b { color: var(--graph); font-family: system-ui, sans-serif; font-size: 16px; }
.rh-status { color: var(--muted); font-size: 9px; font-style: normal; font-weight: 800; }
.rh-status.success { color: var(--good); }
.rh-status.failed { color: var(--danger); }

.run-detail { border-top: 1px solid var(--line); background: #fbfaf7; }
.run-issues { display: flex; flex-direction: column; gap: 3px; padding: 10px 14px; border-bottom: 1px solid var(--line); background: rgba(199, 107, 91, 0.06); }
.run-issues b { color: var(--danger); font-size: 9px; }
.run-issues span { color: var(--muted); font-size: 9px; }
.node-table { width: 100%; border-collapse: collapse; }
.node-table th, .node-table td { padding: 8px 10px; border-top: 1px solid var(--line-soft); color: var(--muted); font-size: 9px; text-align: left; }
.node-table th { border-top: 0; color: var(--faint); font-size: 8px; }
.node-table b { color: var(--ink); }
.node-table code { color: var(--graph); font-size: 8px; }
.preview-row td { padding: 0 10px 10px; }
.preview-summary { display: grid; width: 100%; grid-template-columns: auto minmax(0, 1fr) auto; gap: 12px; align-items: center; border: 1px solid var(--line); border-radius: 7px; padding: 7px 9px; background: var(--panel); color: var(--muted); text-align: left; cursor: pointer; }
.preview-summary b { color: var(--ink); font-size: 8px; }
.preview-summary span { overflow: hidden; font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
.preview-summary i { color: var(--graph); font-size: 8px; font-style: normal; font-weight: 800; }
.node-error { margin-bottom: 7px; border-radius: 6px; padding: 7px; background: rgba(199, 107, 91, 0.09); color: var(--danger); font-size: 9px; }
.rh-empty { border: 1px dashed var(--line); border-radius: 9px; padding: 48px 20px; color: var(--faint); font-size: 10px; text-align: center; }

.data-inspector { display: flex; min-height: 0; flex-direction: column; gap: 10px; }
.di-summary { display: grid; grid-template-columns: 100px minmax(180px, 1fr) 130px 110px; gap: 1px; overflow: hidden; border: 1px solid var(--line); border-radius: 9px; background: var(--line); }
.di-summary > div { display: flex; min-width: 0; flex-direction: column; gap: 3px; padding: 10px 12px; background: #FFFFFF; }
.di-summary span { color: var(--faint); font-size: 7px; font-weight: 900; letter-spacing: .1em; }
.di-summary b { overflow: hidden; color: var(--ink); font-size: 11px; text-overflow: ellipsis; white-space: nowrap; }
.di-summary code { overflow: hidden; color: var(--muted); font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
.di-state.success { color: var(--good); }
.di-state.failed { color: var(--danger); }
.evidence-strip { display: flex; gap: 6px; overflow-x: auto; padding-bottom: 1px; }
.evidence-strip > span { display: flex; min-width: 120px; max-width: 260px; flex-direction: column; gap: 2px; border-left: 2px solid rgba(181, 122, 78, .4); padding: 4px 9px; background: rgba(181, 122, 78, .045); }
.evidence-strip small { color: var(--faint); font-size: 7px; }
.evidence-strip b { overflow: hidden; color: var(--ink); font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.diagnostic-strip { display: flex; gap: 6px; overflow-x: auto; padding-bottom: 1px; }
.diagnostic-strip > span { display: flex; min-width: 104px; max-width: 300px; flex-direction: column; gap: 2px; border-left: 2px solid rgba(82, 106, 130, .38); padding: 4px 9px; background: rgba(82, 106, 130, .045); }
.diagnostic-strip small { color: var(--faint); font-size: 7px; }
.diagnostic-strip b { overflow: hidden; color: #455c72; font-size: 9px; text-overflow: ellipsis; white-space: nowrap; }
.redaction-note { border-radius: 7px; padding: 7px 9px; background: rgba(82, 106, 130, .08); color: #526a82; font-size: 8px; }
.di-table-wrap { min-height: 0; max-height: 360px; overflow: auto; border: 1px solid var(--line); border-radius: 9px; }
.di-table { width: max-content; min-width: 100%; border-collapse: separate; border-spacing: 0; }
.di-table th { position: sticky; z-index: 1; top: 0; padding: 8px 10px; border-bottom: 1px solid var(--line); background: #f6f2ec; color: var(--faint); font-size: 8px; text-align: left; white-space: nowrap; }
.di-table td { max-width: 260px; padding: 7px 10px; border-bottom: 1px solid var(--line-soft); color: var(--muted); font-size: 8px; vertical-align: top; white-space: nowrap; }
.di-table td.is-text { min-width: 300px; max-width: 520px; color: var(--ink); line-height: 1.5; white-space: normal; }
.di-table tbody tr:hover td { background: rgba(181, 122, 78, .035); }
.raw-contract { border: 1px solid var(--line); border-radius: 8px; padding: 7px 10px; }
.raw-contract summary { color: var(--graph); font-size: 8px; font-weight: 800; cursor: pointer; }
.raw-contract pre { max-height: 220px; overflow: auto; margin: 8px 0 0; font-size: 8px; line-height: 1.5; }

@media (max-width: 980px) {
  .run-summary { grid-template-columns: 72px 1fr 80px 70px; }
  .run-summary > span:nth-of-type(4), .run-summary > span:nth-of-type(5) { display: none; }
  .di-summary { grid-template-columns: 1fr 1fr; }
}
</style>
