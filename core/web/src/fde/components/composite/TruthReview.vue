<template>
  <section class="review-panel truth-review" aria-label="注册资本多源核验">
    <div class="panel-title">
      <h3>注册资本 · 多源核验</h3>
      <div class="option-row" role="group" aria-label="核验样例">
        <button v-for="sample in examples" :key="sample.label" type="button" @click="load(sample)">{{ sample.label }}</button>
      </div>
    </div>

    <div v-if="imported" class="hint" role="status">已带入登记信息，企业报告保留本地输入。这里的编辑不会改变来源映射。</div>
    <div class="policy">
      <label>采信策略
        <select v-model="strategy" aria-label="采信策略">
          <option value="priority_with_check">权威顺位核验</option>
          <option value="conservative_max">审慎取高</option>
          <option value="exact_consensus">完全一致</option>
        </select>
      </label>
      <label>第一顺位
        <select v-model="priority" aria-label="第一顺位">
          <option value="registry">登记信息 · registry</option>
          <option value="report">企业报告 · report</option>
        </select>
      </label>
      <label>容差（%）
        <input v-if="strategy === 'exact_consensus'" aria-label="容差百分比" value="0" disabled />
        <input v-else v-model.trim="percent" aria-label="容差百分比" inputmode="decimal" maxlength="24"
          :placeholder="strategy === 'conservative_max' ? '留空不限制' : '0 至 100'" />
      </label>
    </div>
    <p class="hint">相对偏差按两笔金额的绝对差除以较大的绝对值计算。两笔均为零时偏差为零。原文不参与比较。</p>

    <div class="split sources">
      <div v-for="source in sources" :key="source" class="candidate" :class="{ chosen: result.chosen?.source === source }">
        <div class="panel-title">
          <h4>{{ source === 'registry' ? '登记信息' : '企业报告' }} <code>{{ source }}</code></h4>
          <span v-if="result.chosen?.source === source" class="badge">拟采信</span>
          <span v-else class="hint">{{ source === priority ? '第一顺位' : '第二顺位' }}</span>
        </div>
        <div class="amount">
          <label>币种<input v-model="rows[source].currency" :aria-label="source + ' 币种'" spellcheck="false" :aria-invalid="!/^[A-Z]{3}$/.test(rows[source].currency)" /></label>
          <label>金额（分）<input v-model="rows[source].amount_fen" :aria-label="source + ' 金额（分）'" maxlength="30" :aria-invalid="!validFen(rows[source].amount_fen)" /></label>
        </div>
        <label>原文（选填）<input v-model="rows[source].raw_text" :aria-label="source + ' 原文'" placeholder="未提供" /></label>
      </div>
    </div>

    <div :class="result.chosen ? 'result' : 'issue'" role="status">
      <div class="decision">
        <strong>{{ result.chosen ? '整份采信 ' + result.chosen.source : '暂停采信' }}</strong>
        <span v-if="result.deviation">相对偏差 {{ result.deviation }}</span>
        <code v-if="result.comparison">{{ result.comparison }}</code>
      </div>
      <p>{{ result.reason }}</p>
      <p v-if="result.chosen" class="whole">
        <b>{{ result.chosen.currency }} · {{ result.chosen.amount_fen }} 分</b>
        <span v-if="result.chosen.raw_text">原文「{{ result.chosen.raw_text }}」</span>
        <span v-else>未提供原文。整值替换会移除旧原文，不从另一来源补齐。</span>
      </p>
      <p v-else>保留各自的输入，不合并字段，也不自动创建冲突工单。</p>
    </div>
    <div class="panel-title actions">
      <p class="hint">来源名仅用于排序。本地推演不验证来源身份，正式采信仍需服务端复核。</p>
      <button class="primary" type="button" :disabled="!result.chosen" @click="review">带入版本复核</button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { validFen } from './lossless'
import { compareMoney, type Candidate, type Source, type Strategy } from './truth'

const props = defineProps<{ incoming?: Candidate }>()
const emit = defineEmits<{ review: [candidate: Candidate]; invalidate: [] }>()
const sources: Source[] = ['registry', 'report']
const rows = reactive<Record<Source, Candidate>>({
  registry: { source: 'registry', currency: 'CNY', amount_fen: '100', raw_text: 'registry' },
  report: { source: 'report', currency: 'CNY', amount_fen: '90', raw_text: 'report' }
})
const priority = ref<Source>('registry')
const strategy = ref<Strategy>('priority_with_check')
const percent = ref('10')
const imported = ref(false)
watch(() => props.incoming, (value, previous) => {
  if (value) {
    rows.registry = { ...value, source: 'registry' }
    imported.value = true
  } else if (previous && imported.value) {
    rows.registry = { source: 'registry', currency: '', amount_fen: '' }
    imported.value = false
  }
}, { deep: true, immediate: true })
const examples = [
  { label: '容差边界', a: '100', b: '90' },
  { label: '超过容差', a: '100', b: '89' },
  { label: '币种冲突', a: '100', b: '90', currency: 'USD' },
  { label: '审慎取高', a: '90', b: '100', max: true },
  { label: '版本冲突样例', a: '200', b: '199' }
]
function load(sample: typeof examples[number]) {
  imported.value = false
  priority.value = 'registry'
  strategy.value = sample.max ? 'conservative_max' : 'priority_with_check'
  percent.value = '10'
  rows.registry = { source: 'registry', currency: 'CNY', amount_fen: sample.a, raw_text: 'registry' }
  rows.report = { source: 'report', currency: sample.currency || 'CNY', amount_fen: sample.b, raw_text: 'report' }
}
watch([rows, priority, strategy, percent], () => emit('invalidate'), { deep: true })
const result = computed(() => compareMoney(rows, priority.value, strategy.value, percent.value))
function review() {
  const selected = result.value.chosen
  if (!selected) return
  const { currency, amount_fen, raw_text, source } = selected
  emit('review', { source, currency, amount_fen, ...(raw_text ? { raw_text } : {}) })
}
</script>

<style scoped>
.truth-review { display: grid; gap: 14px; min-width: 0; container-type: inline-size; }
.truth-review input[aria-invalid="true"] { border-color: var(--danger); }
.policy, .amount { display: grid; gap: 12px; }
.policy { grid-template-columns: repeat(2, minmax(0, 1fr)) minmax(118px, .6fr); }
.amount { grid-template-columns: minmax(68px, 1fr) minmax(0, 2.5fr); }
.candidate { display: grid; gap: 10px; min-width: 0; padding: 14px; border: 1px solid var(--line); border-radius: 8px; }
.candidate.chosen { border-color: var(--blue); background: var(--accent-soft); }
.badge { color: var(--blue); font-size: 13px; font-weight: 600; }
.candidate code { color: var(--muted); font-weight: 400; }
.truth-review label { display: grid; min-width: 0; gap: 4px; font-size: 13px; }
.truth-review input, .truth-review select { width: 100%; min-width: 0; box-sizing: border-box; font-variant-numeric: tabular-nums; }
.decision, .whole { display: flex; flex-wrap: wrap; gap: 4px 16px; overflow-wrap: anywhere; }
.decision { margin-bottom: 5px; }
.whole { margin-top: 7px; }
.actions { flex-wrap: wrap; }
@container (max-width: 600px) {
  .policy { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  .candidate { padding: 10px; }
}
</style>
