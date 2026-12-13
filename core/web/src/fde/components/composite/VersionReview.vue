<template>
  <section class="review-panel version-review" aria-label="注册资本实体版本复核">
    <div class="panel-title">
      <h3>注册资本 · 实体版本复核</h3>
      <button v-if="!expired" type="button" @click="reset">重置版本演示</button>
    </div>
    <p class="hint">示例企业 org · 打开编辑器时为版本 1，尚未填写注册资本。版本按整家企业检查，其他属性发生变化也会阻止覆盖。</p>

    <div v-if="expired" class="warning" role="alert">
      <strong>来源或核验条件已变，原确认已失效。</strong>
      <p>保留原草稿供对照。请重新核验并带入新的完整候选。</p>
    </div>
    <div v-else-if="stage === 'draft'" class="result" role="status">
      <strong>草稿基于实体版本 1</strong>
      <p>模拟另一份提案 p1 先获批，再用旧版本复核当前草稿。</p>
    </div>
    <div v-else-if="stage === 'confirmed'" class="result" role="status">
      <strong>已按版本 2 重新确认 · 仅本地</strong>
      <p>保留旧草稿与最新值对照。未提交提案，示例企业仍为版本 2。</p>
    </div>
    <div v-else class="warning" role="alert">
      <strong>HTTP 409 · 实体版本已过期（模拟）</strong>
      <p>{{ stage === 'conflict' ? '保留完整草稿和原版本。请先加载最新值，原请求不会自动重试。' : '提案 p1 已将企业更新至版本 2。请逐项对照注册资本，再决定是否采用新版本。' }}</p>
    </div>

    <div class="split compare">
      <div class="snapshot">
        <div class="panel-title">
          <h4>{{ fromTruth ? '多源核验带入的草稿' : '待复核草稿 p2' }}</h4>
          <span class="hint">基于版本 1</span>
        </div>
        <b>{{ draft.currency }} · {{ draft.amount_fen }} 分</b>
        <p>来源 {{ draft.source }}　原文{{ draft.raw_text ? '「' + draft.raw_text + '」' : '未提供' }}</p>
        <p v-if="!fromTruth" class="hint">registry 200 分，report 199 分。按权威顺位选择 registry。</p>
        <p v-else class="hint">保留带入的完整金额。要更换候选，请返回多源核验。</p>
      </div>
      <div class="snapshot latest">
        <div class="panel-title">
          <h4>最新值 · 示例数据</h4>
          <span v-if="loaded" class="hint">版本 2</span>
        </div>
        <template v-if="loaded">
          <b>CNY · 100 分</b>
          <p>来源 registry　原文「registry」</p>
          <p class="hint">p1 的 registry 100 分，report 90 分。偏差恰为 10%，按权威顺位选择 registry。</p>
        </template>
        <p v-else class="hint">{{ stage === 'draft' ? '模拟冲突后可在此对照。' : '409 不包含最新值，需另行读取。' }}</p>
      </div>
    </div>

    <div v-if="loaded" class="changes">
      <strong>采用草稿的影响</strong>
      <p>{{ difference }}{{ rawImpact }}</p>
    </div>
    <div class="option-row">
      <span class="hint">下一次复核基准</span>
      <code>expected_seq = {{ stage === 'confirmed' ? '2' : '1' }}</code>
    </div>
    <div class="panel-title actions">
      <button v-if="expired" class="primary" type="button" @click="emit('recheck')">返回多源核验</button>
      <button v-else-if="stage === 'draft'" class="primary" type="button" @click="stage = 'conflict'">模拟版本冲突</button>
      <button v-else-if="stage === 'conflict'" class="primary" type="button" @click="stage = 'review'">加载最新值</button>
      <template v-else-if="stage === 'review'">
        <label><input v-model="checked" type="checkbox" />已核对最新值与保留的草稿</label>
        <button class="primary" type="button" :disabled="!checked" @click="confirm">按版本 2 重新确认</button>
      </template>
      <button v-else type="button" @click="revoke">撤销确认</button>
    </div>
    <p class="hint">当前使用本地样例。正式流程须从服务端重新读取实体版本和值，审批时再次检查。任何一步都不自动覆盖原值。</p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Candidate } from './truth'

const props = defineProps<{ candidate?: Candidate; expired: boolean }>()
const emit = defineEmits<{ recheck: [] }>()
const sample: Candidate = { source: 'registry', currency: 'CNY', amount_fen: '200', raw_text: 'registry' }
const fromTruth = computed(() => !!props.candidate)
const draft = computed(() => props.candidate ?? sample)
const stage = ref<'draft' | 'conflict' | 'review' | 'confirmed'>('draft')
const checked = ref(false)
const loaded = computed(() => stage.value === 'review' || stage.value === 'confirmed')
const difference = computed(() => {
  if (draft.value.currency !== 'CNY') return '币种从 CNY 变为 ' + draft.value.currency + '，不跨币种计算差额。'
  const delta = BigInt(draft.value.amount_fen) - 100n
  if (!delta) return '币种和金额均相同。'
  return delta > 0n ? '金额增加 ' + delta + ' 分。' : '金额减少 ' + (-delta) + ' 分。'
})
const rawImpact = computed(() => {
  if (!draft.value.raw_text) return '草稿缺少原文，整值替换会移除当前原文。'
  return draft.value.raw_text === 'registry' ? '原文相同。' : '原文改为草稿中的内容。'
})
function reset() {
  stage.value = 'draft'
  checked.value = false
}
function confirm() {
  if (stage.value === 'review' && checked.value) stage.value = 'confirmed'
}
function revoke() {
  stage.value = 'review'
  checked.value = false
}
watch([() => props.candidate, () => props.expired], reset, { deep: true })
</script>

<style scoped>
.version-review { display: grid; gap: 14px; min-width: 0; }
.snapshot { display: grid; align-content: start; gap: 8px; min-width: 0; padding: 15px; border-radius: 8px; border: 1px solid var(--line); overflow-wrap: anywhere; }
.latest { background: var(--paper-2); }
.snapshot b { font-size: 20px; font-weight: 600; font-variant-numeric: tabular-nums; }
.version-review .changes { display: grid; gap: 4px; }
.actions { flex-wrap: wrap; }
.actions label { display: flex; align-items: center; gap: 8px; cursor: pointer; }
.actions input[type="checkbox"] { width: 16px; height: 16px; accent-color: var(--blue); }
</style>
