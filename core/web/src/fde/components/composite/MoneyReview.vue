<template>
  <div class="money-review">
    <section class="review-panel">
      <div class="panel-title">
        <h3>企业注册资本 <code>Organization.registered_capital</code></h3>
        <div class="option-row" role="group" aria-label="金额来源">
          <button type="button" :aria-pressed="parts" @click="binding.mode = 'parts'">子字段映射</button>
          <button type="button" :aria-pressed="!parts" @click="binding.mode = 'whole'">整列映射</button>
        </div>
      </div>
      <div class="panel-title samples">
        <h4>登记样本 <code>registry.csv · 第 2 行</code></h4>
        <div class="option-row">
          <button type="button" :disabled="!!problem" @click="example('normal')">标准样例</button>
          <button type="button" :disabled="!!problem" @click="example('large')">大整数</button>
          <button type="button" :disabled="!!problem" @click="example('missing')">缺币种</button>
        </div>
      </div>
      <template v-if="parts">
        <div class="money-row heading" aria-hidden="true"><span>目标字段</span><span>来源列</span><span>同一行的值</span></div>
        <div v-for="f in fields" :key="f" class="money-row">
          <div><b>{{ labels[f] }}</b> <span class="hint">{{ f === 'raw_text' ? '可选' : '必填' }}</span><code>{{ f }}</code></div>
          <select v-model="binding.source[f]" :aria-label="labels[f] + '来源列'" :disabled="saving">
            <option value="">不绑定</option>
            <option v-for="c in columns" :key="c" :value="c">{{ c }}</option>
          </select>
          <input v-if="binding.source[f]" :id="'money-' + f" v-model="row[binding.source[f]]"
            :aria-label="labels[f] + '源值'" spellcheck="false" autocomplete="off"
            :aria-invalid="badField === f" :aria-describedby="badField === f ? 'money-error' : undefined" />
          <span v-else class="hint">{{ f === 'raw_text' ? '未提供' : '请选择来源列' }}</span>
        </div>
      </template>
      <template v-else>
        <label class="option-row">整列来源
          <select v-model="binding.column" aria-label="整列来源" :disabled="saving">
            <option value="money_json">money_json</option><option value="capital_json">capital_json</option>
          </select>
          <code>→ registered_capital</code>
        </label>
        <textarea id="money-json" v-model="row[binding.column]" rows="5" aria-label="整列金额 JSON"
          spellcheck="false" :aria-invalid="!!result?.issue" />
        <p class="hint">整列须包含一个完整对象，分值写成 JSON 整数。当前接口只预览子字段，整列在浏览器内解析。</p>
      </template>
      <p v-if="problem" class="issue" role="alert">{{ problem }}</p>
      <div class="panel-title">
        <div class="option-row">
          <button type="button" :disabled="!!problem || saving" @click="save">{{ saving ? '核对中…' : sandbox ? '保存临时映射' : '暂存映射' }}</button>
          <button type="button" :disabled="!saved || saving" @click="restore">恢复已存映射</button>
        </div>
        <button class="primary" type="button" :disabled="!!problem || busy" @click="preview">{{ busy ? '预览中…' : '预览金额' }}</button>
      </div>
      <p class="hint">{{ sandbox ? '只将映射配置写入临时评审库，源值不保存。' : '仅在本页暂存映射，刷新即失效。' }}</p>
      <p v-if="saveNote" :class="saveFailed ? 'issue' : 'result'" role="status">{{ saveNote }}</p>
      <details>
        <summary>查看映射与回读</summary>
        <p class="hint">field_map · 来源列 → 目标路径</p>
        <pre>{{ JSON.stringify(fieldMap(binding), null, 2) }}</pre>
        <template v-if="saved">
          <p class="hint">已存映射按属性回显 · {{ saved.mode === 'parts' ? 'source_fields' : 'source_column' }}</p>
          <pre>{{ JSON.stringify(echo, null, 2) }}</pre>
        </template>
      </details>
    </section>
    <section class="review-panel preview" aria-live="polite">
      <div class="panel-title"><h3>整值预览</h3><span class="hint">{{ parts && sandbox ? '服务端只读预览' : '本地演示' }}</span></div>
      <div class="prior">
        <h4>原值 · 示例</h4>
        <strong>USD · 120000 分</strong>
        <p class="hint">证面原文「1,200 美元」</p>
      </div>
      <div v-if="result?.value" class="result">
        <h4>本次候选 · Money</h4>
        <strong class="money-value">{{ result.value.currency }} · {{ result.value.amount_fen }} 分</strong>
        <p v-if="result.value.raw_text !== undefined">证面原文「{{ result.value.raw_text }}」</p>
        <p v-else>本次未提供原文，整值替换会移除旧原文。</p>
      </div>
      <div v-else-if="result?.issue" id="money-error" class="issue" role="alert">
        <strong>{{ result.issue.message }}</strong>
        <code>{{ result.issue.code }} · {{ result.issue.path }}</code>
        <p>没有候选。保留原值，不沿用 USD，不触发清空。</p>
        <button type="button" @click="locate">定位来源</button>
      </div>
      <p v-else-if="failure" class="issue" role="alert">{{ failure }}</p>
      <p v-else class="hint empty">{{ busy ? '正在核对本次源行…' : '点击「预览金额」核对当前输入。不会使用之前的结果。' }}</p>
      <template v-if="result?.value">
        <p class="hint">完整金额格式示意 · 分值以整数输出，未发送。</p>
        <pre>{{ examplePayload }}</pre>
      </template>
      <button type="button" class="primary forward" :disabled="!result?.value || !!problem || busy" @click="carry">作为登记候选核验</button>
      <p class="hint">仅把这份候选带入本地多源核验。企业报告需要独立提供。</p>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { columns, configError, fieldMap, fields, initial, labels, locallyAssemble, previewParts, property,
  readBinding, saveBinding, type Binding, type Preview } from './money'
import { stringifyExact } from './lossless'
import type { Candidate } from './truth'

const props = defineProps<{ sandbox: boolean; base?: string }>()
const emit = defineEmits<{ review: [value: Candidate]; invalidate: [] }>()
const binding = ref(initial())
const parts = computed(() => binding.value.mode === 'parts')
const start = '{"currency":"CNY","amount_fen":5000000000,"raw_text":"人民币 5000 万元"}'
const row = reactive<Record<string,string>>({ ccy: 'CNY', amt: '5000000000', raw: '人民币 5000 万元', fen: '100', money_json: start, capital_json: start })
const problem = computed(() => configError(binding.value))
const result = ref<Preview>()
const failure = ref('')
const busy = ref(false)
const saved = ref<Binding>()
const saving = ref(false)
const saveNote = ref('')
const saveFailed = ref(false)
const badField = computed(() => fields.find(f => result.value?.issue?.path === property + '.' + f))
const examplePayload = computed(() => {
  const v = result.value?.value
  return v ? stringifyExact({ registered_capital: { ...v, amount_fen: BigInt(v.amount_fen) } }) : ''
})
const echo = computed(() => saved.value?.mode === 'whole' ? saved.value.column :
  Object.fromEntries(Object.entries(saved.value?.source || {}).filter(([, col]) => col)))

let previewRequest: AbortController | undefined
let configRequest: AbortController | undefined
let key = ''
function invalidate() {
  previewRequest?.abort()
  previewRequest = undefined
  busy.value = false
  result.value = undefined
  failure.value = ''
  emit('invalidate')
}
watch([row, binding], invalidate, { deep: true, flush: 'sync' })
watch(binding, () => { saveNote.value = '' }, { deep: true, flush: 'sync' })
onBeforeUnmount(() => { previewRequest?.abort(); configRequest?.abort() })

async function preview() {
  invalidate()
  if (problem.value) return
  const request = previewRequest = new AbortController()
  busy.value = true
  const timer = setTimeout(() => request.abort(), 10000)
  try {
    const response = props.sandbox && parts.value
      ? await previewParts(binding.value, row, request.signal)
      : locallyAssemble(binding.value, row)
    if (request === previewRequest && !request.signal.aborted) result.value = response
  } catch (err) {
    if (request === previewRequest) failure.value = request.signal.aborted ? '预览超时，请重试。' :
      err instanceof Error ? err.message : '服务不可用，请重试。'
  } finally {
    clearTimeout(timer)
    if (request === previewRequest) busy.value = false
  }
}
function example(mode: 'normal' | 'missing' | 'large') {
  const amount = mode === 'large' ? '9007199254740993' : '5000000000'
  if (parts.value) {
    const mapped = binding.value.source
    row[mapped.amount_fen] = amount
    row[mapped.currency] = mode === 'missing' ? '' : 'CNY'
    if (mapped.raw_text) row[mapped.raw_text] = mode === 'large' ? amount + ' 分' : '人民币 5000 万元'
  } else {
    row[binding.value.column] = stringifyExact({ currency: mode === 'missing' ? undefined : 'CNY', amount_fen: BigInt(amount) })
  }
  void preview()
}
function locate() {
  document.getElementById(parts.value ? 'money-' + badField.value : 'money-json')?.focus()
}
function carry() {
  if (result.value?.value && !problem.value && !busy.value) emit('review', { ...result.value.value, source: 'registry' })
}
function restore() {
  if (saved.value) binding.value = { ...saved.value, source: { ...saved.value.source } }
}
const storageId = () => 'cognitive.review.money.' + props.base
watch([() => props.sandbox, () => props.base], async () => {
  invalidate()
  configRequest?.abort()
  saving.value = false
  saved.value = undefined
  saveNote.value = ''
  key = ''
  if (!props.sandbox) return
  const request = configRequest = new AbortController()
  try {
    const existing = sessionStorage.getItem(storageId())
    if (!existing || !/^ux_review_[a-f0-9]{32}$/.test(existing)) return
    key = existing
    saving.value = true
    const prior = JSON.stringify(binding.value)
    const restored = await readBinding(key, request.signal)
    if (request.signal.aborted) return
    saved.value = restored
    if (JSON.stringify(binding.value) === prior) restore()
    saveFailed.value = false
    saveNote.value = '已读取本标签页上次保存的临时映射。'
  } catch {
    if (!request.signal.aborted) {
      saveFailed.value = true
      saveNote.value = '未能读取之前的映射，保留当前输入。'
    }
  } finally {
    if (!request.signal.aborted) saving.value = false
  }
}, { immediate: true })
async function save() {
  if (problem.value || saving.value) return
  const b = { ...binding.value, source: { ...binding.value.source } }
  const request = configRequest = new AbortController()
  const timer = setTimeout(() => request.abort(), 12000)
  saving.value = true
  saveFailed.value = false
  saveNote.value = ''
  try {
    if (props.sandbox) {
      key ||= 'ux_review_' + crypto.randomUUID().replaceAll('-', '')
      const restored = await saveBinding(b, key, request.signal)
      if (request !== configRequest) return
      saved.value = restored
      try {
        sessionStorage.setItem(storageId(), key)
        saveNote.value = '临时映射已保存，服务端回读一致。'
      } catch { saveNote.value = '已回读临时映射。浏览器未允许保存标识，刷新后需重新配置。' }
    } else {
      saved.value = b
      saveNote.value = '仅本页暂存，未发送。'
    }
  } catch (err) {
    if (request === configRequest) {
      saveFailed.value = true
      saveNote.value = request.signal.aborted ? '回读超时，保存结果待核对。' : err instanceof Error ? err.message : '保存结果待核对。'
    }
  } finally {
    clearTimeout(timer)
    if (request === configRequest) saving.value = false
  }
}
</script>

<style scoped>
.money-review { display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr); align-items: start; gap: 16px; }
.review-panel { display: grid; gap: 14px; }
.money-review h3 code, .money-review h4 code, .money-row code { color: var(--muted); font-weight: 400; }
.samples { border-top: 1px solid var(--line); padding-top: 14px; }
.money-row { display: grid; grid-template-columns: minmax(0, 1.1fr) minmax(0, .85fr) minmax(0, 1.5fr); align-items: center; gap: 10px; }
.money-row code, .preview strong, .issue code { display: block; }
.money-row input, .money-row select, textarea { width: 100%; }
.money-row b { font-weight: 550; }
.heading { font-size: 12px; color: var(--muted); background: var(--paper-2); padding: 6px 0; }
.preview strong { overflow-wrap: anywhere; }
.prior { border-bottom: 1px solid var(--line); padding-bottom: 12px; }
.prior strong, .money-value { font-size: 20px; margin: 5px 0; font-weight: 600; font-variant-numeric: tabular-nums; }
.issue code, .issue button { margin-block: 8px; }
.empty { padding: 24px 0; }
@container (max-width: 950px) {
  .money-review { grid-template-columns: minmax(0, 1fr); }
}
@container (max-width: 490px) {
  .heading { display: none; }
  .money-row:not(.heading) { grid-template-columns: minmax(0,.7fr) minmax(0,1.3fr); }
  .money-row div { grid-column: 1 / -1; }
  .money-row code { display: inline; margin-left: 6px; }
}
</style>
