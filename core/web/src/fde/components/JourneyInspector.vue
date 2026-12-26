<template>
  <section class="journey" aria-label="押品核验与保证金补足" :aria-busy="busy">
    <form v-if="id === 'resolve'" @submit.prevent="run('resolve')">
      <strong>押品核验与保证金补足</strong>
      <label>授信案号<input v-model.trim="caseId" required /></label>
      <label>押品编号<input v-model.trim="assetId" required /></label>
      <button :disabled="busy || !caseId || !assetId">绑定案卷</button>
    </form>
    <template v-else>
      <header>
        <strong>{{ detail ? label(detail.instance.stage_ref) : '案卷核验' }}</strong>
        <span v-if="detail">{{ label(detail.instance.waiting_for || detail.instance.status) }}</span>
        <button type="button" :disabled="busy" @click="run('refresh')">刷新</button>
      </header>
      <p v-if="busy" role="status">正在核对案卷…</p>
      <template v-if="detail">
        <p v-if="!detail.history.length">暂无核验记录</p>
        <p v-if="answer"><strong>模型答复</strong> · {{ answer }}</p>
        <section v-if="detail.outcome" class="receipt">
          <strong>复核人 {{ detail.outcome.receipt.approver }}</strong>
          <p>回读敞口 {{ formatFenToWan(detail.outcome.receipt.readback.exposure_amount_fen) }} · 保证金 {{ formatBps(detail.outcome.receipt.readback.margin_ratio_bps) }}</p>
          <p>审批命令 {{ detail.outcome.receipt.command_id }}</p>
          <p>回执 {{ detail.outcome.receipt.log_id }}</p>
        </section>
        <details v-for="a in [...detail.history].reverse()" :key="a.id" :open="a.id === detail.history.at(-1)?.id">
          <summary>{{ new Date(a.at).toLocaleString() }} · {{ label(a.result?.result_kind || 'pending') }}</summary>
          <p>{{ a.package.goal }}</p>
          <p v-for="ref in a.result?.supporting_evidence_refs" :key="ref" :title="ref">支持 · {{ ref.split('@')[0] }}</p>
          <p v-for="ref in a.result?.counter_evidence_refs" :key="ref" class="counter">反证 · {{ ref }}</p>
          <p v-for="note in a.result?.uncertainties" :key="note" class="counter">待核实 · {{ note }}</p>
          <section v-for="p in a.result?.action_proposals" :key="p.action_id">
            <strong>{{ p.target_id }} · 核定敞口与补足保证金</strong>
            <p>拟定敞口 {{ formatFenToWan(p.parameters.adjusted_exposure_fen) }} · 保证金 {{ formatBps(p.parameters.supplement_margin_bps) }}</p>
            <p>{{ p.rule }} · {{ p.guard }}</p>
            <p v-if="a.proposal_id">提案编号 {{ a.proposal_id }}</p>
          </section>
          <details>
            <summary>执行包 {{ a.package.package_digest.slice(7, 19) }} · {{ a.package.tools?.length || 0 }} 个工具</summary>
            <p>工具 {{ a.package.tools?.join('、') || '无' }}</p>
            <p>技能 {{ a.package.skills?.join('、') || '无' }}</p>
            <p>发布摘要 {{ a.package.release_digest }}</p>
            <p>事实摘要 {{ a.package.state_snapshot_digest }}</p>
            <p>执行包 {{ a.package.package_digest }}</p>
            <ol><li v-for="(trace, index) in a.result?.trace_refs" :key="index">{{ trace }}</li></ol>
          </details>
          <button v-if="detail.candidate === a.id" type="button" :disabled="busy" @click="run('submit')">提交人工复核</button>
        </details>
        <form v-if="detail.can_activate" @submit.prevent="run('ask')">
          <textarea v-if="modelRef" v-model="message" rows="2" aria-label="本案核验问题" placeholder="本案核验问题" />
          <footer>
            <button type="button" :disabled="busy" @click="run('verify')">确定性核验</button>
            <button v-if="modelRef" :disabled="busy || !message.trim()">委托执行</button>
          </footer>
        </form>
      </template>
    </template>
    <p v-if="error" class="counter" role="alert">{{ error }}</p>
  </section>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import { dshAgentApi, DshAgentError, type JourneyInstance } from '../api/dshAgent.api'
import { formatBps, formatFenToWan } from '../api/graphReasoning.api'
import { inspectJourney } from './journeyInspection'

const props = defineProps<{ id: string; modelRef: string }>()
const emit = defineEmits<{ update: [JourneyInstance]; busy: [boolean] }>()
const detail = shallowRef<ReturnType<typeof inspectJourney>>()
const busy = ref(false)
const error = ref('')
const caseId = ref('')
const assetId = ref('')
const message = ref('')
const answer = ref('')
const controller = new AbortController()
const labels: Record<string, string> = {
  evidence_collection: '材料核验', risk_review: '风险复核', human_decision: '等待人工复核',
  completion_pending_sync: '已审批，结果待核对',
  active: '办理中', waiting: '等待中', completed: '已完成', material_verified: '等待补件',
  pending: '未返回结果', blocked: '已阻断', action_proposals: '保证金提案', findings: '核验发现',
  missing_evidence: '缺少有效材料', no_progress: '无新增发现',
  access_denied: '无权办理此案', stale: '案卷或权限已变化，请刷新', duplicate: '本次操作已处理',
}
const label = (key: string) => labels[key] || key

async function run(mode: 'resolve' | 'refresh' | 'verify' | 'submit' | 'ask') {
  if (busy.value) return
  const { id, modelRef } = props
  const { signal } = controller
  busy.value = true
  emit('busy', true)
  error.value = answer.value = ''
  try {
    if (mode === 'resolve') {
      const item = await dshAgentApi.resolveJourney(caseId.value, assetId.value, signal)
      if (!signal.aborted) emit('update', item)
      return
    }
    if (mode === 'submit' && detail.value?.candidate) {
      await dshAgentApi.submitJourneyProposal(id, detail.value.candidate, signal)
    } else if (mode === 'verify') {
      await dshAgentApi.activateJourney(id, signal)
    } else if (mode === 'ask' && modelRef && message.value.trim()) {
      const reply = await dshAgentApi.sendTurn({
        journey_instance_id: id, dedup_key: crypto.randomUUID(), model_ref: modelRef, message: message.value.trim(),
      }, signal)
      answer.value = reply.turns.at(-1)?.answer || ''
      message.value = ''
    }
    const data = await dshAgentApi.journey(id, signal)
    if (signal.aborted) return
    detail.value = inspectJourney(id, data)
    emit('update', data.instance)
  } catch (err) {
    detail.value = undefined
    error.value = err instanceof DshAgentError && err.code ? label(err.code) : '案卷核验暂不可用'
  } finally {
    busy.value = false
    if (!signal.aborted) emit('busy', false)
  }
}

onMounted(() => { if (props.id !== 'resolve') void run('refresh') })
onBeforeUnmount(() => { controller.abort(); emit('busy', false) })
</script>

<style scoped lang="scss">
.journey {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-wrap: anywhere;
  padding: 12px 14px;
  header, footer { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
  header button { margin-left: auto; }
  p { margin: 6px 0; }
  form, label { display: grid; gap: 8px; min-width: 0; }
  form { margin-top: 12px; }
  input, textarea { min-width: 0; color: var(--ink); font: inherit; background: var(--panel); border: 1px solid var(--line); padding: 8px; border-radius: 6px; }
  details, .receipt { padding: 10px 0; border-bottom: 1px solid var(--line); }
  details details { font-size: 12px; color: var(--muted); border: none; }
  summary { cursor: pointer; font-weight: 600; }
  .counter { color: var(--danger, #b24527); }
  .receipt, header span { color: var(--success, #167257); }
  ol { padding-left: 18px; }
}
</style>
