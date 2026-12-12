<template>
  <div class="production-runs">
    <ServiceGapState
      v-if="runsResult.state !== ServiceStateEnum.Ready"
      :state="runsResult.state"
      :message="runsResult.message || '正式运行记录不可用'"
      @retry="$emit('retry')" />
    <template v-else>
      <div class="production-intro">
        <div><strong>正式运行</strong><span>严格执行已发布 PipelineVersion；节点之间只传不可变 ArtifactRef，每个节点完成即保存 Checkpoint。</span></div>
        <b>{{ runs.length }} 次</b>
      </div>
      <div v-if="!runs.length" class="pr-empty">尚无正式运行。请从“版本”页选择一个不可变版本启动。</div>
      <div v-else class="pr-list">
        <article v-for="run in runPage.items" :key="run.id" :class="['pr-card', run.status]">
          <button class="pr-summary" type="button" @click="toggleRun(run.id, run.status)">
            <span><small>VERSION</small><b>rev {{ run.revision }}</b></span>
            <span class="pr-id"><small>RUN</small><code>{{ run.id }}</code></span>
            <span><small>状态</small><span :class="['pr-status', run.status]">{{ statusLabel(run.status) }}</span></span>
            <span><small>Checkpoint</small><b>{{ run.result.checkpoint.completed_nodes.length }} 个节点</b></span>
            <span><small>尝试</small><b>{{ run.attempts }}</b></span>
            <span><small>触发人</small><b>{{ run.triggered_by || '系统' }}</b></span>
            <em>{{ expandedId === run.id ? '收起' : '查看制品' }}</em>
          </button>
          <div v-if="expandedId === run.id" class="pr-detail">
            <div v-if="run.status === 'awaiting_write_grant'" class="write-gate">
              <div><b>已运行到事实写闸</b><span>先完成本次候选审查；授权只写确认项，并绑定候选选择制品摘要。</span></div>
              <NPopconfirm @positive-click="$emit('resume', run.id, true)">
                <template #trigger><NButton type="primary" size="small" :disabled="!canApprove(run.id)">授权写入确认项</NButton></template>
                确认只把本次审查中已确认的候选写入事实层？授权将同时绑定版本与选择制品 SHA-256 摘要。
              </NPopconfirm>
            </div>
            <section v-if="reviews[run.id]" class="review-panel">
              <div v-if="reviewState(run.id) === ServiceStateEnum.Loading" class="review-loading">正在读取 accepted / issues 制品…</div>
              <template v-else-if="reviewData(run.id)">
                <div v-if="reviewData(run.id)?.requires_review" class="review-head">
                  <div><b>文档候选审查</b><span>待处理 {{ reviewData(run.id)?.pending }} · 确认 {{ reviewData(run.id)?.confirmed }} · 驳回 {{ reviewData(run.id)?.rejected }} · 质量问题 {{ reviewData(run.id)?.quality_issues }}</span></div>
                  <div class="review-tools">
                    <span :class="['review-ready', { ready: reviewData(run.id)?.ready_for_write }]">{{ reviewData(run.id)?.ready_for_write ? '可以授权写入' : '仍有候选未处理' }}</span>
                    <NSelect v-if="reviewData(run.id)?.items.length" class="target-filter" size="tiny" :value="targetFilter(run.id)" :options="targetOptions(run.id)" @update:value="setTargetFilter(run.id, $event)" />
                    <template v-if="run.status === 'awaiting_write_grant' && reviewData(run.id)?.pending">
                      <NButton size="tiny" quaternary @click="selectPending(run.id)">选择当前待处理</NButton>
                      <NButton size="tiny" secondary :disabled="!selectedCandidates(run.id).length" @click="emitBatch(run.id, 'rejected')">批量驳回 {{ selectedCandidates(run.id).length || '' }}</NButton>
                      <NButton size="tiny" type="primary" :disabled="!selectedCandidates(run.id).length" @click="emitBatch(run.id, 'confirmed')">批量确认 {{ selectedCandidates(run.id).length || '' }}</NButton>
                    </template>
                  </div>
                </div>
                <div v-else class="deterministic-note">结构化映射已通过确定性质量门禁，不需要逐条人裁；写入授权仍绑定当前 PipelineVersion。</div>
                <div v-if="reviewData(run.id)?.requires_review" class="candidate-list">
                  <article v-for="candidate in visibleCandidates(run.id)" :key="candidate.id" :class="['candidate-card', { issue: candidate.quality_issue }]">
                    <div class="candidate-main">
                      <div class="candidate-title"><code>{{ candidate.id }}</code><b>{{ candidateLabel(candidate) }}</b><span>{{ candidate.target_kind }} · {{ candidate.target_ref }}</span></div>
                      <p v-if="candidate.evidence_span">{{ candidate.evidence_span }}</p>
                      <small>{{ candidate.source_ref }} · 置信度 {{ formatConfidence(candidate.confidence) }}</small>
                      <details><summary>查看结构化属性</summary><pre>{{ JSON.stringify(candidate.properties, null, 2) }}</pre></details>
					  <details v-if="candidate.history?.length" class="decision-history">
						<summary>裁决记录 {{ candidate.history.length }}</summary>
						<ol><li v-for="event in candidate.history" :key="event.event_id"><b>{{ event.verdict === 'confirmed' ? '确认' : '驳回' }}</b><span>{{ event.decided_by }} · {{ formatTime(event.decided_at) }}</span><small v-if="event.previous_verdict">由 {{ event.previous_verdict === 'confirmed' ? '确认' : '驳回' }} 改判</small><p v-if="event.reason">{{ event.reason }}</p></li></ol>
					  </details>
					  <div v-if="candidate.write_receipt" class="write-receipt">
						<span>已写入 {{ candidate.write_receipt.kind === 'entity' ? '对象' : '关系' }}</span>
						<code>{{ receiptAssetId(candidate) }}</code>
						<RouterLink :to="{ name: 'CognitiveLineage', query: { keyword: receiptAssetId(candidate) } }">查看溯源</RouterLink>
					  </div>
                    </div>
                    <div v-if="candidate.quality_issue" class="candidate-issue"><b>质量隔离</b><span>{{ candidate.quality_issue }}</span></div>
                    <div v-else class="candidate-actions">
                      <NCheckbox v-if="run.status === 'awaiting_write_grant'" :checked="selectedCandidates(run.id).includes(candidate.id)" @update:checked="toggleCandidate(run.id, candidate.id, $event)" />
                      <span v-if="candidate.decision" :class="candidate.decision.verdict">{{ candidate.decision.verdict === 'confirmed' ? '已确认' : '已驳回' }}</span>
					  <template v-if="run.status === 'awaiting_write_grant'">
						<NButton size="tiny" secondary :disabled="candidate.decision?.verdict === 'rejected'" @click="$emit('decide', run.id, candidate.id, 'rejected')">驳回</NButton>
						<NButton size="tiny" type="primary" :disabled="candidate.decision?.verdict === 'confirmed'" @click="$emit('decide', run.id, candidate.id, 'confirmed')">确认</NButton>
					  </template>
                    </div>
                  </article>
                </div>
              </template>
              <div v-else class="review-error"><span>{{ reviews[run.id]?.message || '候选审查数据不可用' }}</span><NButton size="tiny" secondary @click="$emit('load-review', run.id)">重试</NButton></div>
            </section>
            <div v-else-if="run.status === 'failed' || run.status === 'cancelled'" class="retry-row">
              <span>{{ run.result.issues[0] || '运行中断，可从最后 Checkpoint 重试。' }}</span>
              <NButton size="small" secondary @click="$emit('resume', run.id, false)">从 Checkpoint 重试</NButton>
            </div>
            <div v-if="run.write_grant" class="grant-proof">
              <span>写入授权</span><b>{{ run.write_grant.approved_by }}</b><code>{{ run.write_grant.version_digest }}</code><small>{{ run.write_grant.approved_at }}</small>
              <template v-if="run.write_grant.selection_digest"><span>候选选择</span><b>已锁定</b><code>{{ run.write_grant.selection_digest }}</code><small>仅写确认项</small></template>
            </div>
            <table class="pr-node-table">
              <thead><tr><th>节点</th><th>算子 / 实现</th><th>状态</th><th>输出制品</th><th>耗时</th></tr></thead>
              <tbody>
                <tr v-for="(node, index) in run.result.nodes" :key="`${node.node_id}-${index}`">
                  <td><b>{{ node.node_id }}</b></td>
                  <td><code>{{ node.operator_ref }}</code><small>{{ node.implementation }}</small></td>
                  <td><span :class="['pr-status', node.status]">{{ statusLabel(node.status) }}</span><small v-if="node.error_message">{{ node.error_message }}</small></td>
                  <td><details v-if="artifactCount(node.outputs)"><summary>{{ artifactCount(node.outputs) }} 个 ArtifactRef</summary><pre>{{ JSON.stringify(node.outputs, null, 2) }}</pre></details><span v-else>—</span></td>
                  <td><code>{{ formatDuration(node.duration_ms) }}</code></td>
                </tr>
              </tbody>
            </table>
          </div>
        </article>
      </div>
      <ListPagination v-bind="runPage.controls" label="正式运行记录分页" />
    </template>
  </div>
</template>

<script setup lang="ts">
import ListPagination from '../ListPagination.vue'
import { useLocalList } from '../../composables/useLocalList'
import { NButton, NCheckbox, NPopconfirm, NSelect } from 'naive-ui'
import { computed, ref } from 'vue'
import type { PipelineArtifactRefContract, PipelineProductionRunsResponse, PipelineProductionRunStatus, PipelineReviewCandidateContract, PipelineRunReviewContract } from '../../api/graphFormation.api'
import type { ServiceResult } from '../../types'
import { ServiceStateEnum } from '../../types'
import ServiceGapState from '../ServiceGapState.vue'

const props = defineProps<{
  runsResult: ServiceResult<PipelineProductionRunsResponse>
  reviews: Record<string, ServiceResult<PipelineRunReviewContract>>
}>()
const expandedId = ref<string | null>(null)
const selectedByRun = ref<Record<string, string[]>>({})
const targetFilterByRun = ref<Record<string, string>>({})
const runs = computed(() => props.runsResult.data?.items ?? [])
const runPage = useLocalList(() => runs.value, () => runs.value[0]?.task_id)

function toggleRun(runId: string, status: PipelineProductionRunStatus) {
  const opening = expandedId.value !== runId
  expandedId.value = opening ? runId : null
	if (opening && (status === 'awaiting_write_grant' || status === 'succeeded')) emit('load-review', runId)
}

const emit = defineEmits<{
  (e: 'retry'): void
  (e: 'load-review', runId: string): void
  (e: 'decide', runId: string, candidateId: string, verdict: 'confirmed' | 'rejected'): void
  (e: 'decide-batch', runId: string, candidateIds: string[], verdict: 'confirmed' | 'rejected'): void
  (e: 'resume', runId: string, approveWrite: boolean): void
}>()

function reviewState(runId: string) { return props.reviews[runId]?.state }
function reviewData(runId: string) { return props.reviews[runId]?.data ?? null }
function canApprove(runId: string) { return reviewState(runId) === ServiceStateEnum.Ready && Boolean(reviewData(runId)?.ready_for_write) }
function targetFilter(runId: string) { return targetFilterByRun.value[runId] ?? '' }
function setTargetFilter(runId: string, value: string) { targetFilterByRun.value = { ...targetFilterByRun.value, [runId]: value } }
function visibleCandidates(runId: string) {
  const target = targetFilter(runId)
  return (reviewData(runId)?.items ?? []).filter(candidate => !target || candidate.target_ref === target)
}
function targetOptions(runId: string) {
  const counts = new Map<string, number>()
  for (const candidate of reviewData(runId)?.items ?? []) counts.set(candidate.target_ref, (counts.get(candidate.target_ref) ?? 0) + 1)
  return [{ label: `全部候选 (${reviewData(runId)?.items.length ?? 0})`, value: '' }, ...[...counts].map(([target, count]) => ({ label: `${target} (${count})`, value: target }))]
}
function selectedCandidates(runId: string) { return selectedByRun.value[runId] ?? [] }
function toggleCandidate(runId: string, candidateId: string, checked: boolean) {
  const selected = new Set(selectedCandidates(runId))
  checked ? selected.add(candidateId) : selected.delete(candidateId)
  selectedByRun.value = { ...selectedByRun.value, [runId]: [...selected] }
}
function selectPending(runId: string) {
  selectedByRun.value = {
    ...selectedByRun.value,
    [runId]: visibleCandidates(runId).filter(candidate => !candidate.quality_issue && !candidate.decision).map(candidate => candidate.id)
  }
}
function emitBatch(runId: string, verdict: 'confirmed' | 'rejected') {
  const ids = selectedCandidates(runId)
  if (!ids.length) return
  emit('decide-batch', runId, ids, verdict)
  selectedByRun.value = { ...selectedByRun.value, [runId]: [] }
}

function candidateLabel(candidate: PipelineReviewCandidateContract) {
  if (candidate.target_kind === 'relation') return `${candidate.from_entity_id || '未解析起点'} → ${candidate.to_entity_id || '未解析终点'}`
  const properties = candidate.properties
  if (candidate.target_ref === 'indicator-fact') return `${String(properties.subject_id ?? properties.region_id ?? '指标')} · ${String(properties.measure_type ?? '值')} ${String(properties.value ?? '缺失')}${String(properties.unit ?? '')}`
  if (candidate.target_ref === 'industry-performance') return `${String(properties.industry_id ?? '行业')} · 增速 ${String(properties.growth_rate ?? '缺失')}%`
  if (candidate.target_ref === 'analysis-claim') return String(properties.statement ?? '分析主张')
  if (candidate.target_ref === 'evidence') return `证据 · 第 ${String(properties.page_start ?? '—')} 页`
  return String(properties.name ?? properties.title ?? properties.code ?? candidate.target_ref)
}

function formatConfidence(value: number) { return Number.isFinite(value) ? value.toFixed(2) : '—' }

function receiptAssetId(candidate: PipelineReviewCandidateContract) {
	return candidate.write_receipt?.object_id || candidate.write_receipt?.relation_id || ''
}

function formatTime(value: string) {
	const parsed = new Date(value)
	return Number.isNaN(parsed.getTime()) ? value : parsed.toLocaleString('zh-CN', { hour12: false })
}

function statusLabel(status: PipelineProductionRunStatus) {
  return ({ pending: '等待调度', running: '运行中', awaiting_write_grant: '等待写入确认', succeeded: '成功', failed: '失败', cancelled: '已取消' })[status]
}

function artifactCount(outputs?: Record<string, PipelineArtifactRefContract[]>) {
  return Object.values(outputs ?? {}).reduce((total, artifacts) => total + artifacts.length, 0)
}

function formatDuration(ms: number) {
  return ms < 1000 ? `${ms}ms` : `${(ms / 1000).toFixed(1)}s`
}
</script>

<style lang="scss" scoped>
.production-runs { display: flex; flex-direction: column; gap: 10px; }
.production-intro { display: flex; align-items: center; justify-content: space-between; gap: 16px; border: 1px solid var(--line); border-radius: 10px; padding: 13px 15px; background: #FFFFFF; }
.production-intro > div { display: flex; flex-direction: column; gap: 3px; }
.production-intro strong { color: var(--ink); font-family: system-ui, sans-serif; font-size: 15px; }
.production-intro span { color: var(--faint); font-size: 9px; }
.production-intro > b { color: var(--graph); font-size: 10px; }
.pr-list { display: flex; flex-direction: column; gap: 8px; }
.pr-card { border: 1px solid var(--line); border-radius: 10px; background: var(--panel); overflow: hidden; }
.pr-card.awaiting_write_grant { border-color: rgba(181, 122, 78, 0.48); }
.pr-summary { display: grid; width: 100%; grid-template-columns: 70px minmax(170px, 1.4fr) 110px 100px 55px 90px 80px; gap: 10px; align-items: center; border: 0; padding: 12px 14px; background: transparent; color: var(--ink); text-align: left; cursor: pointer; }
.pr-summary > span { display: flex; min-width: 0; flex-direction: column; gap: 3px; }
.pr-summary small { color: var(--faint); font-size: 7px; font-weight: 800; letter-spacing: .06em; }
.pr-summary b { font-size: 10px; }
.pr-summary code { overflow: hidden; color: var(--muted); font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
.pr-summary em { color: var(--graph); font-size: 9px; font-style: normal; font-weight: 800; text-align: right; }
.pr-summary > span:first-child b { color: var(--graph); font-family: system-ui, sans-serif; font-size: 16px; }
.pr-status { color: var(--muted); font-size: 9px; font-style: normal; font-weight: 800; }
.pr-status.running, .pr-status.pending { color: var(--blue, #5d738b); }
.pr-status.awaiting_write_grant { color: var(--graph); }
.pr-status.succeeded { color: var(--good); }
.pr-status.failed, .pr-status.cancelled { color: var(--danger); }
.pr-detail { border-top: 1px solid var(--line); background: #fbfaf7; }
.write-gate, .retry-row { display: flex; align-items: center; justify-content: space-between; gap: 14px; border-bottom: 1px solid var(--line); padding: 11px 14px; background: rgba(181, 122, 78, .07); }
.write-gate > div { display: flex; flex-direction: column; gap: 3px; }
.write-gate b { color: var(--ink); font-size: 10px; }
.write-gate span, .retry-row span { color: var(--muted); font-size: 9px; }
.review-panel { border-bottom: 1px solid var(--line); background: var(--panel); }
.review-loading, .review-error, .deterministic-note { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 12px 14px; color: var(--muted); font-size: 9px; }
.review-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 10px 14px; border-bottom: 1px solid var(--line-soft); }
.review-head > div { display: flex; flex-direction: column; gap: 3px; }
.review-head b { color: var(--ink); font-size: 10px; }
.review-head span { color: var(--muted); font-size: 8px; }
.review-tools { display: flex; align-items: center; justify-content: flex-end; gap: 6px; }
.target-filter { width: 170px; }
.review-ready { border-radius: 4px; padding: 3px 6px; background: rgba(181, 122, 78, .12); color: var(--graph); font-size: 8px; font-style: normal; font-weight: 800; }
.review-ready.ready { background: rgba(75, 122, 92, .12); color: var(--good); }
.candidate-list { display: flex; flex-direction: column; }
.candidate-card { display: grid; grid-template-columns: minmax(0, 1fr) 190px; gap: 12px; padding: 11px 14px; border-top: 1px solid var(--line-soft); }
.candidate-card:first-child { border-top: 0; }
.candidate-card.issue { background: rgba(199, 107, 91, .035); }
.candidate-main { min-width: 0; }
.candidate-title { display: flex; align-items: baseline; gap: 7px; }
.candidate-title code { color: var(--faint); font-size: 7px; }
.candidate-title b { max-width: 58%; overflow: hidden; color: var(--ink); font-size: 10px; text-overflow: ellipsis; white-space: nowrap; }
.candidate-title span { color: var(--graph); font-size: 8px; }
.candidate-main p { margin: 6px 0 4px; border-left: 2px solid var(--graph); padding-left: 7px; color: var(--muted); font-size: 9px; line-height: 1.55; }
.candidate-main small { color: var(--faint); font-size: 7px; }
.candidate-main details { margin-top: 5px; }
.candidate-main summary { color: var(--graph); font-size: 7px; cursor: pointer; }
.candidate-main pre { max-height: 150px; overflow: auto; margin: 5px 0 0; font-size: 7px; }
.decision-history ol { display: flex; flex-direction: column; gap: 5px; margin: 6px 0 0; padding: 0; list-style: none; }
.decision-history li { display: grid; grid-template-columns: 38px minmax(0, 1fr) auto; gap: 5px; align-items: baseline; border-left: 2px solid var(--line); padding-left: 7px; }
.decision-history li b { color: var(--ink); font-size: 8px; }
.decision-history li span, .decision-history li small { color: var(--faint); font-size: 7px; }
.decision-history li p { grid-column: 2 / -1; margin: 0; border: 0; padding: 0; font-size: 7px; }
.write-receipt { display: flex; align-items: center; gap: 7px; margin-top: 7px; border-radius: 6px; padding: 6px 8px; background: rgba(75, 122, 92, .08); color: var(--good); font-size: 8px; }
.write-receipt code { min-width: 0; overflow: hidden; color: var(--ink); font-size: 7px; text-overflow: ellipsis; white-space: nowrap; }
.write-receipt a { margin-left: auto; color: var(--graph); font-weight: 800; text-decoration: none; white-space: nowrap; }
.candidate-actions, .candidate-issue { display: flex; align-items: center; justify-content: flex-end; gap: 6px; }
.candidate-actions > span { margin-right: auto; font-size: 8px; font-weight: 800; }
.candidate-actions > span.confirmed { color: var(--good); }
.candidate-actions > span.rejected { color: var(--danger); }
.candidate-issue { align-items: flex-start; flex-direction: column; justify-content: center; border-left: 2px solid var(--danger); padding-left: 9px; }
.candidate-issue b { color: var(--danger); font-size: 8px; }
.candidate-issue span { color: var(--muted); font-size: 8px; line-height: 1.45; }
.retry-row { background: rgba(199, 107, 91, .06); }
.grant-proof { display: grid; grid-template-columns: 80px 110px minmax(0, 1fr) auto; gap: 8px; align-items: center; padding: 8px 14px; border-bottom: 1px solid var(--line-soft); color: var(--muted); font-size: 8px; }
.grant-proof code { overflow: hidden; color: var(--good); text-overflow: ellipsis; white-space: nowrap; }
.grant-proof small { color: var(--faint); }
.pr-node-table { width: 100%; border-collapse: collapse; }
.pr-node-table th, .pr-node-table td { padding: 8px 10px; border-top: 1px solid var(--line-soft); color: var(--muted); font-size: 9px; text-align: left; vertical-align: top; }
.pr-node-table th { border-top: 0; color: var(--faint); font-size: 8px; }
.pr-node-table td > b { color: var(--ink); }
.pr-node-table td > code { display: block; color: var(--graph); font-size: 8px; }
.pr-node-table td > small { display: block; max-width: 260px; margin-top: 3px; color: var(--faint); font-size: 7px; overflow-wrap: anywhere; }
.pr-node-table details { max-width: 280px; }
.pr-node-table summary { color: var(--graph); font-size: 8px; cursor: pointer; }
.pr-node-table pre { max-height: 200px; overflow: auto; margin: 6px 0 0; font-size: 7px; line-height: 1.5; }
.pr-empty { border: 1px dashed var(--line); border-radius: 9px; padding: 48px 20px; color: var(--faint); font-size: 10px; text-align: center; }
@media (max-width: 1050px) { .pr-summary { grid-template-columns: 64px minmax(150px, 1fr) 100px 90px; } .pr-summary > span:nth-of-type(5), .pr-summary > span:nth-of-type(6) { display: none; } }
</style>
