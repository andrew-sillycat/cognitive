<template>
  <section class="run" aria-label="已发布业务视图">
    <header>
      <div class="identity">
        <div class="eyebrow">
          <svg viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 10h18M10 10v10"/></svg>
          <span>{{ snapshot?.entity || '场景视图' }}</span>
          <span v-if="snapshot" class="version">已发布 · v{{ snapshot.revision }}</span>
          <span v-if="snapshot?.sample" class="sample">合成示例</span>
        </div>
        <h1>{{ snapshot?.name || '业务视图' }}</h1>
      </div>
      <div class="actions">
        <button v-if="snapshot" @click="copyLink">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m9 15 6-6M10 7l3-3a5 5 0 0 1 7 7l-3 3M14 17l-3 3a5 5 0 0 1-7-7l3-3"/></svg>
          {{ selected ? '复制记录链接' : '复制视图链接' }}
        </button>
        <button :disabled="loading" @click="load">
          <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M20 10a8 8 0 1 0-2 8M20 4v6h-6"/></svg>刷新
        </button>
      </div>
    </header>

    <div v-if="loading" class="notice" role="status">正在读取发布版本…</div>
    <div v-else-if="problem" class="notice" role="alert">
      <h2>{{ problem }}</h2>
      <button v-if="newRevision" @click="openLatest">查看当前发布版 v{{ newRevision }}</button>
    </div>
    <template v-else-if="snapshot">
      <div v-if="!snapshot.records.length" class="notice">
        <h2>暂无可查看的记录</h2>
        已发布 {{ snapshot.fields.length }} 个字段。当前数据源没有返回记录。
      </div>
      <div v-else class="workspace" :class="{ 'has-selection': !!recordId }">
        <aside aria-label="记录列表">
          <div class="list-top">
            <div class="list-title"><h2>记录</h2><span role="status">{{ filtered.length }} / {{ snapshot.records.length }}</span></div>
            <label>
              <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="6.5"/><path d="m15 15 6 6"/></svg>
              <input ref="search" v-model="term" type="search" placeholder="搜索名称或标识" aria-label="搜索记录">
            </label>
          </div>
          <nav ref="recordList" :key="recordOffset" class="records" aria-label="选择记录">
            <router-link v-for="r of recordPage" :key="r.id" :to="locationFor(r.id)" custom v-slot="{ href, navigate }">
              <a :href="href" :aria-current="selected?.id === r.id ? 'page' : undefined" class="entry" @click="navigate">
                <span>{{ r.label || r.id }}<code>{{ r.id }}</code></span>
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m9 6 6 6-6 6"/></svg>
              </a>
            </router-link>
            <div v-if="!filtered.length" class="no-match">没有匹配的记录。<button @click="term = ''">清除搜索</button></div>
          </nav>
          <ListPagination v-model:offset="recordOffset" v-model:limit="recordLimit" :total="filtered.length" label="记录分页" />
        </aside>
        <article ref="detail" tabindex="-1" aria-label="记录详情">
          <router-link v-if="recordId" :to="locationFor()" custom v-slot="{ href, navigate }">
            <a class="back" :href="href" @click="navigate">← 返回记录列表</a>
          </router-link>
          <template v-if="selected">
            <div class="detail-top">
              <div><h2>{{ selected.label || selected.id }}</h2><code>{{ selected.id }}</code></div>
              <button class="primary" @click="ask">
                <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m10 3 2.5 7L20 13l-7.5 2.5L10 23l-2.5-7.5L1 13l6.5-3L10 3ZM19 1v6m-3-3h6"/></svg>
                请 AIP 核对
              </button>
            </div>
            <table aria-label="已发布字段与证据">
              <thead><tr><th>字段</th><th>当前值</th><th>证据来源</th></tr></thead>
              <tbody>
                <template v-for="(field, i) in fieldPage" :key="field.path">
                  <tr v-if="field.parent !== fieldPage[i - 1]?.parent" class="group">
                    <th colspan="3">{{ field.parent || '基础属性' }}<span v-if="field.group"> · {{ field.group }}</span></th>
                  </tr>
                  <tr class="field">
                    <th scope="row">{{ field.label }}<code v-if="field.path !== field.label">{{ field.path }}</code></th>
                    <td class="value">{{ displayValue(field, selected) }}</td>
                    <td class="source">{{ sourceFor(selected, field.path) }}</td>
                  </tr>
                </template>
              </tbody>
            </table>
            <ListPagination v-model:offset="fieldOffset" v-model:limit="fieldLimit" :total="snapshot.fields.length" label="已发布字段分页" />
          </template>
          <div v-else-if="recordId" class="notice" role="alert">
            <h2>这条记录不可用</h2>记录已移除或不在当前发布范围内。请返回列表重新选择。
          </div>
          <div v-else class="prompt">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M19 12H5m6-6-6 6 6 6"/></svg>
            <h2>选择一条记录</h2>
            可查看 {{ snapshot.fields.length }} 个已发布字段和对应证据。
          </div>
        </article>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { useEventListener } from '@vueuse/core'
import { sceneCatalog, sceneRecords, SceneError, type SceneField, type SceneRecord } from '../api/sceneViews.api'
import ListPagination from '../components/ListPagination.vue'
import { useScenePages } from '../composables/scenePages'
import { publicationStamp, publishedSceneLink } from '../composables/publishedSceneLink'
import { workspaceQuery } from '../composables/workspaceQuery'

type PublishedField = SceneField & { parent: string }
interface Snapshot {
  name: string
  entity: string
  revision: number
  fields: PublishedField[]
  sample: boolean
  records: SceneRecord[]
}

const route = useRoute()
const router = useRouter()
const message = useMessage()
const snapshot = shallowRef<Snapshot>()
const loading = ref(false)
const problem = ref('')
const newRevision = ref<number>()
const latestStamp = ref('')
const term = ref('')
const detail = ref<HTMLElement>()
const search = ref<HTMLInputElement>()
const viewId = computed(() => String(route.params.viewId || ''))
const recordId = computed(() => typeof route.query.record === 'string' ? route.query.record : '')
const selected = computed(() => snapshot.value?.records.find(r => r.id === recordId.value))
const filtered = computed(() => {
  const q = term.value.trim().toLowerCase()
  return snapshot.value?.records.filter(r => (r.label + ' ' + r.id).toLowerCase().includes(q)) || []
})
watch(recordId, () => {
  if (selected.value && !filtered.value.includes(selected.value)) term.value = ''
})
const { page: recordPage, offset: recordOffset, limit: recordLimit, list: recordList } = useScenePages(filtered, selected)
const { page: fieldPage, offset: fieldOffset, limit: fieldLimit } = useScenePages(computed(() => snapshot.value?.fields ?? []))
const key = computed(() => JSON.stringify([
  viewId.value, route.query.base, route.query.revision, route.query.stamp, workspaceQuery(route.query),
  'record' in route.query && !recordId.value.trim()
]))

function locationFor(record?: string) {
  return publishedSceneLink(route.query, viewId.value, String(route.query.base), Number(route.query.revision), String(route.query.stamp), record)
}
function openLatest() {
  if (newRevision.value) void router.push(publishedSceneLink(route.query, viewId.value, String(route.query.base), newRevision.value, latestStamp.value))
}

function sourceFor(row: SceneRecord, path: string) {
  return (row.evidence && Object.prototype.hasOwnProperty.call(row.evidence, path) && row.evidence[path]) || '暂无证据'
}

function displayValue(field: SceneField, row: SceneRecord) {
  const v = Object.prototype.hasOwnProperty.call(row.values, field.path) ? row.values[field.path] : null
  if (v === undefined || v === null || v === '') return '未提供'
  if (typeof v === 'boolean') return v ? '是' : '否'
  if (typeof v === 'number' && !Number.isSafeInteger(v) && Number.isInteger(v)) return '超出显示精度，请核对原件'
  if (field.type === 'money_fen') return String(v) + ' 分'
  if (field.type === 'rate_bps') return String(v) + ' bps'
  return String(v)
}

async function copyLink() {
  try {
    const url = new URL(router.resolve(locationFor(selected.value?.id)).href, window.location.origin + window.location.pathname)
    url.search = ''
    await navigator.clipboard.writeText(url.href)
    message.success('链接已复制，访问时仍需原有权限。')
  } catch {
    message.warning('未能写入剪贴板，请复制浏览器地址。')
  }
}

function ask() {
  if (!snapshot.value || !selected.value) return
  window.dispatchEvent(new CustomEvent('cognitive:ask-view', { detail: {
    base: route.query.base, viewId: viewId.value, revision: snapshot.value.revision,
    recordId: selected.value.id, question: '列出当前视图中需要核对的事项和证据。'
  } }))
}
function clearAssistant() {
  window.dispatchEvent(new CustomEvent('cognitive:clear-view'))
}
let request: AbortController | undefined
async function load() {
  request?.abort()
  const controller = request = new AbortController()
  snapshot.value = undefined
  newRevision.value = undefined
  clearAssistant()
  problem.value = ''
  loading.value = true
  const { base, revision, record, stamp } = route.query
  try {
    if (!/^[a-zA-Z0-9_-]{1,64}$/.test(viewId.value) || typeof base !== 'string' || !/^[a-f0-9]{64}$/.test(base)
      || typeof revision !== 'string' || !/^[1-9]\d*$/.test(revision) || !Number.isSafeInteger(Number(revision))
      || typeof stamp !== 'string' || !/^[a-f0-9]{32}\.[a-f0-9]{32}$/.test(stamp)
      || (record !== undefined && !recordId.value.trim())) {
      problem.value = '业务链接不完整，请获取完整的发布链接。'
      return
    }
    const catalog = await sceneCatalog(controller.signal)
    if (controller.signal.aborted) return
    if (catalog.base !== base) {
      problem.value = '生效本体已切换，请获取新模型的发布链接。'
      return
    }
    const view = catalog.views.find(v => v.id === viewId.value)
    if (!view?.published_revision || !view.published_name || !view.published_fields?.length) {
      problem.value = '此视图未发布或已移除。'
      return
    }
    const currentStamp = await publicationStamp(view)
    if (controller.signal.aborted) return
    if (stamp.split('.')[0] !== currentStamp.split('.')[0]) {
      problem.value = '此链接不属于当前组织，请核对登录身份。'
      return
    }
    if (view.published_revision !== Number(revision)) {
      latestStamp.value = currentStamp
      problem.value = '此链接中的发布版本已失效。'
      newRevision.value = view.published_revision
      return
    }
    if (currentStamp !== stamp) {
      problem.value = '发布字段与链接不一致，请获取新的发布链接。'
      return
    }
    const entity = catalog.entities.find(e => e.key === view.entity)
    const byPath = new Map(entity?.fields.map(f => [f.path, f]))
    const fields: PublishedField[] = []
    for (const path of view.published_fields) {
      const field = byPath.get(path)
      if (!field) {
        problem.value = '发布字段与当前本体不一致，请联系视图维护人。'
        return
      }
      fields.push({ ...field, parent: path.includes('.') ? path.slice(0, path.lastIndexOf('.')) : '' })
    }
    const result = await sceneRecords(controller.signal, base, view)
    if (controller.signal.aborted) return
    if (new Set(result.records.map(r => r.id)).size !== result.records.length || result.records.some(r => !r.id)) {
      problem.value = '记录标识缺失或重复，无法定位。'
      return
    }
    snapshot.value = {
      name: view.published_name, entity: entity?.label || view.entity, revision: view.published_revision,
      fields, sample: result.sample, records: result.records
    }
  } catch (error) {
    if (controller.signal.aborted) return
    if (error instanceof SceneError && [401, 403].includes(error.status)) problem.value = '当前账号无权查看此视图。'
    else if (error instanceof SceneError && error.status === 409) problem.value = '发布版本已变更，请刷新后核对版本。'
    else if (error instanceof SceneError && error.status === 404) problem.value = '发布视图已移除或不可用。'
    else problem.value = '暂时无法读取发布内容，请刷新重试。'
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}

watch(key, () => {
  if (route.name !== 'CognitivePublishedScene') return
  term.value = ''
  void load()
}, { immediate: true })
watch(recordId, async id => {
  fieldOffset.value = 0
  clearAssistant()
  await nextTick()
  if (id) {
    detail.value?.focus({ preventScroll: true })
    if (detail.value && detail.value.getBoundingClientRect().top < 54) window.scrollTo(0, 0)
  } else search.value?.focus({ preventScroll: true })
})
useEventListener(window, 'cognitive:view-invalidated', () => {
  request?.abort()
  loading.value = false
  snapshot.value = undefined
  problem.value = '当前引用已失效，请刷新后重新选择。'
})
onBeforeUnmount(() => { request?.abort(); clearAssistant() })
</script>

<style scoped>
.run {
  container-type:inline-size;
  color:var(--ink);
  max-width:1440px;
  margin:0 auto;
  padding:clamp(16px,2.4vw,36px);
  font-size:14px;
  line-height:1.55;
  --action:#1e55c4;
  --border:1px solid var(--line);
}
:global(html[data-theme="dark"] .run) { --action:#94baff; }
.run * { box-sizing:border-box; min-width:0; }
header, .actions, .eyebrow, .list-title, .detail-top, .entry, button, label, .back { display:flex; align-items:center; gap:10px }
header, .detail-top, .entry, .list-title { justify-content:space-between }
header, .actions, .eyebrow, .detail-top { flex-wrap:wrap }
header { margin:0 0 22px; gap:16px }
svg { width:17px; height:17px; stroke:currentColor; stroke-linecap:round; stroke-linejoin:round; stroke-width:1.65; fill:none; flex:none }
h1,h2 { margin:0; font-weight:620; line-height:1.4; overflow-wrap:anywhere }
h1 { font-size:25px; letter-spacing:-.5px; margin-top:7px }
h2 { font-size:19px }
.eyebrow,.list-title span,.source,code,.no-match,.group span { color:var(--muted); font-size:13px }
.eyebrow svg,.back,.entry[aria-current] { color:var(--action) }
.version { padding-left:10px; border-left:var(--border) }
.sample { color:var(--action); background:var(--accent-soft); padding:1px 7px; font-size:12px; border-radius:4px }
button { font:inherit; font-weight:500; gap:7px; cursor:pointer; padding:7px 13px; border:var(--border); border-radius:6px; color:inherit; background:var(--panel) }
button:hover, .entry:hover { background:var(--paper-2) }
button:disabled { opacity:.55; cursor:wait }
.primary { color:white; border-color:#235bc4; background:#235bc4 }
.primary:hover { background:#1647a8 }
button:focus-visible, a:focus-visible, label:focus-within { outline:2px solid var(--action); outline-offset:1px }
.workspace { display:grid; grid-template-columns:minmax(246px,26%) minmax(0,1fr); align-items:stretch; min-height:55vh; background:var(--panel); border:var(--border); border-radius:10px }
aside { border-right:var(--border) }
.list-top { padding:20px 16px 14px }
.list-title h2 { font-size:16px }
label { border:var(--border); border-radius:6px; padding:7px 10px; gap:7px; margin-top:12px; color:var(--muted) }
.list-top input[type="search"] { font:inherit; color:var(--ink); background:transparent !important; width:100%; border:0; padding:0; outline:0 }
aside .pager { margin:0 12px 12px }
.records { display:grid; align-content:start; gap:3px; padding:0 9px 10px; max-height:calc(100dvh - 330px); min-height:180px; overflow:auto }
a { color:inherit; text-decoration:none }
.entry { padding:12px; border-radius:6px; font-weight:550; overflow-wrap:anywhere }
.entry svg { width:15px; color:var(--muted) }
.entry[aria-current] { background:var(--accent-soft) }
.entry[aria-current] code,.entry[aria-current] svg { color:inherit }
code { display:block; font:400 12px/1.5 ui-monospace,monospace; margin-top:4px; overflow-wrap:anywhere }
article { padding:24px 26px }
article:focus { outline:none }
.back { display:none; padding:0 0 16px }
.detail-top { padding-bottom:20px }
table { width:100%; border-collapse:collapse; table-layout:fixed; font-size:14px; text-align:left; overflow-wrap:anywhere }
thead th { padding:10px 12px; font-size:13px; color:var(--muted); border-top:var(--border); font-weight:500 }
thead th:first-child { width:34% }
thead th:nth-child(2) { width:25% }
.group th { background:var(--paper-2); font-size:13px; padding:8px 12px; border-block:var(--border); font-weight:600 }
.group span { font-weight:400 }
.field th,.field td { padding:14px 12px; border-bottom:1px solid var(--line-soft); vertical-align:top }
.field th { font-weight:500 }
.value { font-variant-numeric:tabular-nums; font-weight:550 }
.notice,.prompt { padding:58px 20px; text-align:center; color:var(--muted); overflow-wrap:anywhere }
.notice h2,.prompt h2 { color:var(--ink); font-size:17px; margin-bottom:10px }
.notice button { margin:20px auto 0; color:var(--action) }
.prompt { padding-block:15vh }
.prompt svg { width:28px; height:28px; margin-bottom:10px }
.no-match { padding:12px }
.no-match button { margin-top:8px }
@container (max-width:860px) {
  .workspace { grid-template-columns:1fr; min-height:auto }
  .workspace:not(.has-selection) article, .has-selection aside { display:none }
  .back { display:inline-flex }
  aside { border:0 }
  .records { max-height:none }
  article { padding:18px }
}
@container (max-width:590px) {
  table,tbody { display:block }
  thead { display:none }
  .group,.group th { display:block }
  .field { display:grid; grid-template-columns:minmax(0,1fr) minmax(0,1fr); padding:14px 0; gap:6px 12px; border-bottom:var(--border) }
  .field th,.field td { padding:0; border:0 }
  .field .value { text-align:right }
  .source { grid-column:1 / -1 }
  .source::before { content:"证据 · " }
  header { margin-bottom:16px }
  h1 { font-size:22px }
  button { min-height:40px }
}
</style>
