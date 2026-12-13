<template>
  <section class="composite-review" aria-label="复合值交互评审">
    <header class="review-head">
      <div>
        <router-link :to="{ query: { ...route.query, review: undefined, add: undefined, edit: undefined, property: undefined } }">← 返回本体管理</router-link>
        <h1>复合值评审</h1>
      </div>
      <div class="mode-note">
        <strong>{{ tab === 'money' && sandbox ? '隔离联调' : '本地演示' }}</strong>
        <span>{{ tab === 'money' && sandbox ? '标准本体 reference · 1.0.0' : '样例数据 · 仅浏览器内推演' }}</span>
        <span>不提交提案，不改业务记录</span>
      </div>
    </header>
    <nav aria-label="评审内容" class="review-tabs">
      <router-link v-for="(label, key) in tabs" :key="key" :class="{ current: key === tab }"
        :to="{ query: { ...route.query, review: key } }" :aria-current="key === tab ? 'page' : 'false'" replace>{{ label }}</router-link>
    </nav>
    <p v-if="tab === 'money' && !sandbox" class="hint environment">
      {{ error || (draft ? '未启用隔离测试库。' : '正在检查标准本体。') }} 当前仅演示样例，不向服务器保存映射。
    </p>
    <MoneyReview v-show="tab === 'money'" :sandbox="sandbox" :base="draft?.base"
      @review="takeMoney" @invalidate="invalidateMoney" />
    <LeaseReview v-show="tab === 'leases'" />
    <TruthReview v-show="tab === 'truth'" :incoming="incoming" @review="takeDecision" @invalidate="invalidateDecision" />
    <VersionReview v-show="tab === 'version'" :candidate="candidate" :expired="expired" @recheck="go('truth')" />
  </section>
</template>

<script setup lang="ts">
import { computed, ref, shallowRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { OntologyDraft } from '../../api/ontologyDesign.api'
import LeaseReview from './LeaseReview.vue'
import MoneyReview from './MoneyReview.vue'
import TruthReview from './TruthReview.vue'
import VersionReview from './VersionReview.vue'
import type { Candidate } from './truth'

const props = defineProps<{ draft?: OntologyDraft; error: string }>()
const route = useRoute()
const router = useRouter()
const tabs = { money: '来源映射', leases: '资产租约', truth: '多源核验', version: '版本复核' }
const tab = computed(() => Object.hasOwn(tabs, String(route.query.review)) ? String(route.query.review) : 'money')
const sandbox = computed(() => import.meta.env.DEV && import.meta.env.VITE_STRUCT_REVIEW_SANDBOX === '1'
  && location.hostname === '127.0.0.1' && props.draft?.domain === 'reference' && props.draft.version === '1.0.0'
  && props.draft.can_write && !!props.draft.entities.find(e => e.key === 'Organization')?.properties
    .some(p => p.key === 'registered_capital' && p.type === 'struct' && p.struct_ref === 'Money'))
const incoming = shallowRef<Candidate>()
const candidate = shallowRef<Candidate>()
const expired = ref(false)
function invalidateDecision() {
  if (candidate.value) expired.value = true
}
function go(review: string) {
  void router.replace({ query: { ...route.query, review } })
}
function takeMoney(value: Candidate) {
  invalidateDecision()
  incoming.value = value
  go('truth')
}
function invalidateMoney() {
  if (incoming.value) invalidateDecision()
  incoming.value = undefined
}
function takeDecision(value: Candidate) {
  expired.value = false
  candidate.value = value
  go('version')
}
</script>

<style>
.composite-review {
  --muted: #52647b;
  --blue: #2159bd;
  --danger: #b03136;
  --warm: #88450b;
  --warm-bg: #fff7e6;
  --alert-bg: #fff1f1;
  --line: #dce3ed;
  container-type: inline-size;
  min-height: 100vh;
  background: var(--paper);
  color: var(--ink);
  font: 14px/1.5 system-ui, sans-serif;
  padding: clamp(14px, 2.3vw, 34px);
}
html[data-theme='dark'] .composite-review {
  --ink: #edf2fa;
  --muted: #b1bfd1;
  --blue: #94bcff;
  --panel: #192230;
  --paper: #101620;
  --paper-2: #141d2a;
  --line: #37475e;
  --accent-soft: #203657;
  --warm: #ffdb9b;
  --warm-bg: #392e1e;
  --alert-bg: #412529;
  --danger: #ffafb4;
  color-scheme: dark;
}
.composite-review, .composite-review * { box-sizing: border-box; }
.composite-review :is(h1,h3,h4,p,pre) { margin: 0; overflow-wrap: anywhere; }
.composite-review h1 { margin-top: 4px; font-size: 24px; font-weight: 650; }
.composite-review h3 { font-size: 16px; font-weight: 650; }
.composite-review h4 { font-size: 14px; }
.composite-review a { color: var(--blue); text-decoration: none; font-size: 13px; }
.composite-review a:hover { text-decoration: underline; }
.composite-review .review-head, .composite-review .panel-title, .composite-review .option-row {
  display: flex; align-items: center; flex-wrap: wrap; gap: 8px; justify-content: space-between;
}
.composite-review .mode-note { text-align: right; display: grid; gap: 2px; font-size: 12px; color: var(--muted); }
.composite-review .mode-note strong { color: var(--blue); font-size: 13px; }
.composite-review .review-tabs { display: flex; gap: clamp(12px, 2vw, 28px); margin: 14px 0 18px; border-bottom: 1px solid var(--line); }
.composite-review .review-tabs a { color: var(--muted); font-size: 14px; padding: 10px 2px; font-weight: 550; }
.composite-review .review-tabs a.current { color: var(--blue); box-shadow: inset 0 -2px var(--blue); }
.composite-review .review-panel { border: 1px solid var(--line); border-radius: 10px; background: var(--panel); padding: 18px; min-width: 0; }
.composite-review .split { display: grid; gap: 14px; grid-template-columns: repeat(2,minmax(0,1fr)); }
.composite-review .option-row { justify-content: flex-start; }
.composite-review .hint { color: var(--muted); font-size: 13px; overflow-wrap: anywhere; }
.composite-review .environment { margin-bottom: 12px; }
.composite-review :is(.warning, .issue, .result) { font-size: 13px; padding: 12px 14px; border-radius: 6px; overflow-wrap: anywhere; }
.composite-review .warning { background: var(--warm-bg); color: var(--warm); }
.composite-review .issue { background: var(--alert-bg); color: var(--danger); }
.composite-review .result { background: var(--accent-soft); color: var(--ink); }
.composite-review :is(input:not([type=checkbox]), select, textarea, button) {
  max-width: 100%; min-width: 0; border: 1px solid var(--line); border-radius: 6px;
  background: var(--panel); color: var(--ink); padding: 7px 10px; font: inherit; font-size: 13px; line-height: 1.45;
}
.composite-review button { cursor: pointer; font-weight: 550; }
.composite-review button:is(:hover:not(:disabled), [aria-pressed=true]) { border-color: var(--blue); color: var(--blue); background: var(--accent-soft); }
.composite-review button.primary { color: white; background: #215bcb; border-color: #215bcb; }
.composite-review button.primary:hover:not(:disabled) { color: white; background: #1547aa; }
.composite-review button:disabled { cursor: not-allowed; opacity: .55; }
.composite-review [aria-invalid=true] { border-color: var(--danger) !important; }
.composite-review :focus-visible { outline: 2px solid var(--blue); outline-offset: 2px; }
.composite-review :is(pre,code) { font: 12px/1.55 ui-monospace, monospace; overflow-wrap: anywhere; }
.composite-review pre { padding: 12px; background: var(--paper-2); white-space: pre-wrap; }
.composite-review summary { cursor: pointer; color: var(--blue); font-size: 13px; }
.composite-review table { width: 100%; border-collapse: collapse; text-align: left; }
@container (max-width: 760px) {
  .composite-review .split { grid-template-columns: minmax(0,1fr); }
  .composite-review .review-panel { padding: 14px; }
}
@container (max-width: 510px) {
  .composite-review .mode-note { text-align: left; display: flex; flex-wrap: wrap; gap: 2px 8px; }
  .composite-review .review-tabs { justify-content: space-between; gap: 2px; }
  .composite-review .review-tabs a { font-size: 13px; padding-inline: 0; }
}
</style>
