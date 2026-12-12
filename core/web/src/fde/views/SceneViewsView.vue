<template>
  <section class="scenes" aria-label="场景视图">
    <header class="bar">
      <h1>场景视图</h1>
      <span v-if="catalog" class="model">{{ modelName }} <code>v{{ catalog.version }}</code></span>
      <div class="grow"></div>
      <button :disabled="busy" @click="reload">刷新</button>
      <button v-if="catalog?.can_write && !draft" class="primary" :disabled="busy || !catalog.entities.length" @click="create">＋ 新建视图</button>
    </header>

    <div v-if="error" role="alert" class="notice error">{{ error }}</div>
    <p v-if="busy" role="status" class="notice">正在同步视图…</p>
    <div v-if="catalog" class="split">
      <aside aria-label="视图目录">
        <div class="row"><h3>视图目录</h3><small>{{ catalog.views.length }}</small></div>
        <div ref="directory" :key="viewOffset" class="entries">
          <button v-for="view in viewPage" :key="view.id" class="entry" :aria-pressed="current === view"
            :disabled="busy" @click="selectView(view)">
            <svg viewBox="0 0 20 20" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true">
              <rect x="2" y="3" width="16" height="14" rx="2"/><path d="M2 8h16M8 8v9"/>
            </svg>
            <span>{{ view.name }}<small>{{ entityName(view.entity) }} · {{ viewStatus(view) }}</small></span>
          </button>
          <p v-if="!catalog.views.length" class="muted">暂无视图</p>
        </div>
        <ListPagination v-model:offset="viewOffset" v-model:limit="viewLimit" :total="catalog.views.length" label="视图目录分页" />
      </aside>

      <article v-if="draft">
        <form @submit.prevent="change('save')">
          <div class="row wrap">
            <h2>{{ draft.id ? '编辑视图' : '新建视图' }}</h2>
            <span v-if="draft.id" class="muted">草稿修订 {{ draft.revision }}</span>
            <div class="grow actions-gap"></div>
            <button type="button" :disabled="busy" @click="cancel">取消</button>
            <button type="button" :disabled="busy || !draft.fields.length" @click="preview = !preview">{{ preview ? '继续编辑' : '预览布局' }}</button>
            <button type="submit" :disabled="!canSave">保存草稿</button>
            <button type="button" class="primary" :disabled="!canSave" @click="change('publish')">发布视图</button>
          </div>
          <fieldset v-if="!preview" :disabled="busy">
            <div class="columns inputs">
              <label>视图名称<input v-model="draft.name" required placeholder="例如，押品租赁核查" maxlength="80" /></label>
              <label>对象类型
                <select v-model="draft.entity" :disabled="!!draft.id" @change="draft.fields = []">
                  <option v-for="e in catalog.entities" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
                </select>
              </label>
            </div>
            <p class="hint">选择 1 至 128 个字段。发布后，AIP 只能读取所选记录的这些字段及其证据。</p>
            <div class="columns">
              <div>
                <div class="row"><h3>可用字段</h3><small>{{ fieldMap.size }}</small></div>
                <section v-for="[group, fields] in fieldGroups" :key="group" class="group">
                  <h4>{{ group }}</h4>
                  <label v-for="field in fields" :key="field.path" class="choice">
                    <input type="checkbox" v-model="draft.fields" :value="field.path" :disabled="draft.fields.length >= 128 && !draft.fields.includes(field.path)" />
                    <span>{{ fieldLabel(field.path) }}<code>{{ field.path }}</code></span>
                    <small>{{ field.type }}</small>
                  </label>
                </section>
                <p v-if="!fieldMap.size" class="muted">该对象还没有可用字段。</p>
              </div>
              <div>
                <div class="row"><h3>显示顺序</h3><small>{{ draft.fields.length }} 项</small></div>
                <p v-if="!draft.fields.length" class="muted">至少选择一个字段。</p>
                <div v-for="(path, i) in draft.fields" :key="path" class="ordered">
                  <small>{{ i + 1 }}</small>
                  <span class="grow">{{ fieldLabel(path) }}<code>{{ path }}</code></span>
                  <button type="button" :aria-label="'上移' + fieldLabel(path)" :disabled="i === 0" @click="move(i, -1)">↑</button>
                  <button type="button" :aria-label="'下移' + fieldLabel(path)" :disabled="i === draft.fields.length - 1" @click="move(i, 1)">↓</button>
                </div>
              </div>
            </div>
          </fieldset>
          <template v-else>
            <p class="hint">预览「{{ draft.name || '未命名视图' }}」的字段和顺序。发布后才会读取记录与证据。</p>
            <table aria-label="草稿布局">
              <thead><tr><th>字段</th><th>类型</th><th>约束</th></tr></thead>
              <tbody>
                <template v-for="(path, i) in draft.fields" :key="path">
                  <tr v-if="groupName(path) !== groupName(draft.fields[i - 1])" class="section-row">
                    <th class="divider" colspan="3">{{ groupName(path) }}</th>
                  </tr>
                  <tr class="data">
                    <td>{{ fieldLabel(path) }}<code>{{ path }}</code></td>
                    <td>{{ fieldMap.get(path)?.type }}</td>
                    <td>{{ fieldMap.get(path)?.required ? '必填' : '可选' }}</td>
                  </tr>
                </template>
              </tbody>
            </table>
          </template>
        </form>
      </article>

      <article v-else-if="current">
        <div class="row wrap">
          <h2>{{ current.published_name || current.name }}</h2>
          <span class="badge">{{ current.published_revision ? '已发布 · v' + current.published_revision : '草稿' }}</span>
          <div class="grow actions-gap"></div>
          <router-link v-if="current.published_revision && stamp && !busy" class="run-link"
            :to="publishedSceneLink(route.query, current.id, catalog.base, current.published_revision, stamp)">
            打开发布版
            <svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
              <path d="M3 8h10m-4-4 4 4-4 4"/>
            </svg>
          </router-link>
          <span v-else-if="linkError" role="alert" class="muted">{{ linkError }}</span>
          <template v-if="catalog.can_write">
            <button :disabled="busy" @click="edit(current)">编辑视图</button>
            <button class="danger" :disabled="busy" @click="remove(current)">删除</button>
          </template>
          <span v-else class="muted">只读</span>
        </div>
        <p class="summary">{{ entityName(current.entity) }} <code>{{ current.entity }}</code>　·　{{ shownFields.length }} 个字段</p>
        <div v-if="!current.published_revision || current.revision > current.published_revision" class="row wrap hint">
          <span class="grow">草稿「{{ current.name }}」修订 {{ current.revision }} 尚未发布。{{ current.published_revision ? '下方展示已发布版本。' : '发布后即可查看记录。' }}</span>
          <button v-if="catalog.can_write" :disabled="busy" @click="change('publish', current)">发布草稿</button>
        </div>
        <p class="muted" v-if="recordPending">正在读取已发布记录…</p>
        <p class="notice error" role="alert" v-else-if="recordError">{{ recordError }}</p>
        <template v-else>
          <div v-if="record" class="row wrap record-bar">
            <label for="scene-record">当前记录</label>
            <select id="scene-record" v-model="recordId" @change="clearAssistant">
              <option v-for="r in records" :value="r.id" :key="r.id">{{ r.label }} · {{ r.id }}</option>
            </select>
            <small v-if="sample">合成示例</small>
            <div class="grow"></div>
            <button class="ask" :disabled="busy" @click="ask">
              <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true">
                <path d="M10 4Q10 13 2 13Q10 13 10 22Q10 13 18 13Q10 13 10 4ZM19 2V8M16 5H22"/>
              </svg>
              请 AIP 核对
            </button>
          </div>
          <p v-else-if="current.published_revision" class="hint">此对象暂无可用记录，以下仅展示字段定义。</p>
          <table aria-label="视图字段">
            <thead>
              <tr><th>字段</th><th>{{ record ? '当前值' : '类型' }}</th><th v-if="record">证据来源</th></tr>
            </thead>
            <tbody>
              <template v-for="(path, i) in fieldPage" :key="path">
                <tr v-if="groupName(path) !== groupName(fieldPage[i - 1])" class="section-row">
                  <th class="divider" :colspan="record ? 3 : 2">
                    {{ groupName(path) }}
                    <router-link v-if="fieldMap.get(path)?.group" :to="{ name: 'CognitiveOntologyDesign', query: { category: 'struct', struct: fieldMap.get(path)?.group } }">查看结构体</router-link>
                  </th>
                </tr>
                <tr class="data">
                  <td>{{ fieldLabel(path) }}<code>{{ path }}</code></td>
                  <td v-if="record" class="value">{{ formatValue(path, record.values[path]) }}</td>
                  <td v-if="record" class="evidence">{{ record.evidence?.[path] || '暂无证据' }}</td>
                  <td v-else>{{ fieldMap.get(path)?.type }}</td>
                </tr>
              </template>
            </tbody>
          </table>
          <ListPagination v-model:offset="fieldOffset" v-model:limit="fieldLimit" :total="shownFields.length" label="视图字段分页" />
        </template>
      </article>
      <article v-else class="empty">
        <h2>暂无场景视图</h2>
        <p>{{ catalog.can_write ? '新建一个视图，选择业务对象与需要核对的字段。' : '当前没有可查看的视图。' }}</p>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { onBeforeRouteLeave, useRoute } from 'vue-router'
import ListPagination from '../components/ListPagination.vue'
import { useScenePages } from '../composables/scenePages'
import { publicationStamp, publishedSceneLink } from '../composables/publishedSceneLink'
import { useMessage } from 'naive-ui'
import {
  sceneCatalog, sceneRecords, SceneError, type SceneCatalog, type SceneField, type SceneRecord,
  type SceneView, type ViewAction, type ViewDraft
} from '../api/sceneViews.api'

const route = useRoute()
const message = useMessage()
const catalog = shallowRef<SceneCatalog>()
const current = shallowRef<SceneView>()
const { page: viewPage, offset: viewOffset, limit: viewLimit, list: directory } =
  useScenePages(computed(() => catalog.value?.views ?? []), current)
const stamp = ref('')
const linkError = ref('')
watch(current, async (view, _, cleanup) => {
  stamp.value = linkError.value = ''
  if (!view?.published_revision) return
  let cancelled = false
  cleanup(() => { cancelled = true })
  try {
    const value = await publicationStamp(view)
    if (!cancelled) stamp.value = value
  } catch {
    if (!cancelled) linkError.value = '无法生成发布链接，请使用安全连接。'
  }
})
const draft = ref<ViewDraft>()
const preview = ref(false)
const busy = ref(false)
const error = ref('')
const recordPending = ref(false)
const recordError = ref('')
const recordId = ref('')
const records = shallowRef<SceneRecord[]>([])
const record = computed(() => records.value.find(r => r.id === recordId.value))
const sample = ref(false)
// Keep the same object selected when comparing published views. Only reuse
// the identifier when the server still returns it for the new view.
let lastRecord: { base: string; entity: string; id: string } | undefined
const modelName = computed(() => catalog.value?.domain === 'njcb_corporate_credit_dd' ? '对公授信尽调' : catalog.value?.domain)
const canSave = computed(() => !busy.value && !!draft.value?.name.trim() && !!draft.value.fields.length)
const shownFields = computed(() => current.value?.published_revision ? current.value.published_fields ?? [] : current.value?.fields ?? [])
const { page: fieldPage, offset: fieldOffset, limit: fieldLimit } = useScenePages(shownFields)
watch(recordId, () => { fieldOffset.value = 0 })
const entity = (key?: string) => catalog.value?.entities.find(e => e.key === key)
const entityName = (key: string) => entity(key)?.label || key
const fieldMap = computed(() => new Map(entity(draft.value?.entity ?? current.value?.entity)?.fields.map(f => [f.path, f])))
const fieldGroups = computed(() => {
  const groups = new Map<string, SceneField[]>()
  for (const field of fieldMap.value.values()) {
    const name = groupName(field.path)
    if (!groups.has(name)) groups.set(name, [])
    groups.get(name)!.push(field)
  }
  return groups
})

const context = new AbortController()
let recordRequest: AbortController | undefined
let original = ''
const canDiscard = () => !draft.value || JSON.stringify(draft.value) === original || window.confirm('放弃未保存的视图修改？')
function clearAssistant() {
  window.dispatchEvent(new CustomEvent('cognitive:clear-view'))
}
function clearRecords() {
  if (catalog.value && current.value && record.value) {
    lastRecord = { base: catalog.value.base, entity: current.value.entity, id: record.value.id }
  }
  recordRequest?.abort()
  recordPending.value = false
  recordError.value = recordId.value = ''
  records.value = []
  sample.value = false
  clearAssistant()
}
function viewStatus(v: SceneView) {
  return !v.published_revision ? '草稿' : v.revision > v.published_revision ? '待发布' : '已发布'
}
function groupName(path?: string) {
  if (!path) return ''
  const group = fieldMap.value.get(path)?.group
  if (catalog.value?.domain === 'njcb_corporate_credit_dd') {
    if (group === 'CollateralLeaseInfo') return '租赁与破租承诺 · ' + group
    if (group === 'ContractFulfillmentInfo') return '合同履约 · ' + group
    if (group === 'NjcbSourceAnchor') return '原件定位 · ' + group
  }
  return group || (path.includes('.') ? path.slice(0, path.lastIndexOf('.')) : '基础属性')
}
function fieldLabel(path: string) {
  return fieldMap.value.get(path)?.label || path
}
function formatValue(path: string, value: SceneRecord['values'][string] | undefined) {
  if (value === undefined || value === null || value === '') return '未提供'
  if (typeof value === 'boolean') return value ? '是' : '否'
  const type = fieldMap.value.get(path)?.type
  if (typeof value === 'number' && Number.isSafeInteger(value)) {
    const amount = (value / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
    if (type === 'money_fen') return value.toLocaleString('zh-CN') + ' 分（' + amount + ' 元）'
    if (type === 'rate_bps') return value + ' bps（' + amount + '%）'
  }
  return String(value)
}
function ask() {
  if (!catalog.value || !current.value?.published_revision || !record.value || busy.value) return
  window.dispatchEvent(new CustomEvent('cognitive:ask-view', { detail: {
    base: catalog.value.base, viewId: current.value.id, revision: current.value.published_revision,
    recordId: record.value.id, question: '列出当前视图中需要核对的事项和证据。'
  } }))
}
function selectView(view?: SceneView) {
  if (!canDiscard()) return
  draft.value = undefined
  error.value = ''
  clearRecords()
  current.value = view
  if (!view?.published_revision || !catalog.value) return
  recordPending.value = true
  recordRequest = new AbortController()
  const { signal } = recordRequest
  sceneRecords(signal, catalog.value.base, view).then(result => {
    if (signal.aborted) return
    records.value = result.records
    sample.value = result.sample
    const prior = lastRecord && lastRecord.base === catalog.value?.base && lastRecord.entity === view.entity ? lastRecord.id : ''
    recordId.value = result.records.find(r => r.id === prior)?.id ?? result.records[0]?.id ?? ''
  }).catch(err => {
    if (!signal.aborted) recordError.value = err.message
  }).finally(() => {
    if (!signal.aborted) recordPending.value = false
  })
}
function edit(view: ViewDraft) {
  preview.value = false
  clearRecords()
  error.value = ''
  const { id, name, entity, revision, fields } = view
  draft.value = { id, name, entity, revision, fields: [...fields] }
  original = JSON.stringify(draft.value)
}
function create() {
  if (catalog.value?.can_write) edit({
    id: '', name: '', entity: current.value?.entity ?? catalog.value.entities[0]?.key ?? '', fields: [], revision: 0
  })
}
function cancel() {
  selectView(current.value)
}
function move(index: number, delta: number) {
  const fields = draft.value?.fields
  if (!fields || !fields[index] || !fields[index + delta]) return
  const [path] = fields.splice(index, 1)
  fields.splice(index + delta, 0, path!)
}
function remove(view: SceneView) {
  if (window.confirm('确认删除视图「' + view.name + '」及已发布版本？删除后将无法通过该视图读取记录。')) {
    void change('delete', view)
  }
}
async function reload() {
  if (!busy.value && canDiscard()) await sync()
}
async function change(action: ViewAction, view = draft.value) {
  if (!view || !catalog.value?.can_write || busy.value || (action === 'save' && !canSave.value)) return
  const { id, name, entity, fields, revision } = view
  await sync({ id, name: name.trim(), entity, fields, revision, action, base: catalog.value.base })
}
async function sync(command?: Parameters<typeof sceneCatalog>[1]) {
  busy.value = true
  error.value = ''
  clearRecords()
  try {
    const data = await sceneCatalog(context.signal, command)
    if (context.signal.aborted) return
    const id = data.changed_id || command?.id || current.value?.id
    catalog.value = data
    draft.value = undefined
    selectView(data.views.find(v => v.id === id) ?? data.views.find(v => v.id === 'collateral-lease') ?? data.views[0])
    if (command) message.success({ save: '已保存草稿', publish: '已发布视图', delete: '已删除视图' }[command.action])
  } catch (e) {
    if (context.signal.aborted) return
    if (!command || (e instanceof SceneError && (e.status === 401 || e.status === 403))) {
      catalog.value = current.value = draft.value = undefined
    }
    error.value = e instanceof Error ? e.message : '视图操作失败，请刷新重试。'
  } finally {
    busy.value = false
  }
}
onMounted(reload)
onBeforeRouteLeave(() => !busy.value && canDiscard())
onBeforeUnmount(() => { context.abort(); clearRecords() })
</script>

<style scoped>
.scenes {
  --sv-paper:#fff; --sv-ground:#f5f7fa; --sv-line:#dfe4eb; --sv-stroke:#bbc5d2;
  --sv-ink:#172235; --sv-body:#344156; --sv-sub:#5b687b; --sv-blue:#2156c2;
  --sv-selected:#e6eeff; --sv-on:#fff; --sv-danger:#b52e37; --sv-pad:clamp(18px,2vw,32px);
  background:var(--sv-paper); color:var(--sv-body); min-height:100vh; min-width:0;
  font-size:14px; line-height:1.55; container-type:inline-size;
}
:global(html[data-theme='dark'] .scenes) {
  --sv-paper:#171f2c; --sv-ground:#101722; --sv-line:#303d50; --sv-stroke:#52657e;
  --sv-ink:#f0f4fa; --sv-body:#d4dde9; --sv-sub:#a4b2c7; --sv-blue:#92b7ff;
  --sv-selected:#213758; --sv-on:#102342; --sv-danger:#ff9d9f; color-scheme:dark;
}
.scenes * { box-sizing:border-box; min-width:0 }
h1,h2,h3,h4,p { margin:0; overflow-wrap:anywhere }
h1,h2,h3,h4 { font-weight:600; color:var(--sv-ink) }
h1 { font-size:22px; line-height:30px }
h2 { font-size:20px; line-height:28px }
h3 { font-size:15px }
h4 { font-size:13px }
small,code,.muted,.summary,.model { color:var(--sv-sub); font-size:13px }
code,small { font-size:12px; overflow-wrap:anywhere }
code { font-family:"SFMono-Regular",Consolas,monospace }
button,select,input { font:inherit; font-size:13px; color:var(--sv-body); background:var(--sv-paper); border:1px solid var(--sv-stroke); border-radius:6px; min-height:34px; padding:5px 10px }
button,select { cursor:pointer }
button { display:inline-flex; align-items:center; justify-content:center; gap:7px; font-weight:500 }
button:hover:not(:disabled) { background:var(--sv-ground); color:var(--sv-blue) }
button:disabled { opacity:.52; cursor:not-allowed }
:focus-visible { outline:2px solid var(--sv-blue); outline-offset:2px }
button.primary { background:var(--sv-blue); color:var(--sv-on); border-color:transparent; padding-inline:14px }
button.primary:hover:not(:disabled) { background:var(--sv-blue); color:var(--sv-on); filter:brightness(.94) }
.run-link { display:inline-flex; align-items:center; gap:6px; padding:7px 12px; color:var(--sv-on); background:var(--sv-blue); font-size:13px; font-weight:500; border-radius:6px; text-decoration:none }
.run-link:hover { filter:brightness(.94) }
button.ask { color:var(--sv-blue); background:var(--sv-selected); border-color:transparent }
button.ask:hover:not(:disabled) { border-color:var(--sv-blue) }
button.danger { border-color:transparent; color:var(--sv-danger) }
.bar,.row,.choice,.ordered { display:flex; align-items:center; gap:10px }
.wrap,.bar { flex-wrap:wrap }
.grow { flex:1 }
.bar { min-height:72px; padding:14px var(--sv-pad); border-bottom:1px solid var(--sv-line) }
.model { margin-left:6px; padding-left:16px; border-left:1px solid var(--sv-line); overflow-wrap:anywhere }
.notice,.hint { background:var(--sv-ground); padding:12px var(--sv-pad); font-size:13px; overflow-wrap:anywhere }
.hint { margin:16px 0; border-radius:6px; padding:12px 14px }
.notice.error { color:var(--sv-danger) }
.split { display:grid; grid-template-columns:clamp(210px,24%,262px) minmax(0,1fr); min-height:calc(100vh - 72px) }
aside { padding:22px 12px; border-right:1px solid var(--sv-line) }
aside .row { margin:0 10px 16px }
.entries { display:flex; flex-direction:column; gap:4px; max-height:max(230px,calc(100dvh - 280px)); overflow:auto }
.entries .entry { flex:none }
.entry { border:0; width:100%; font-size:14px; gap:10px; padding:11px; text-align:left; justify-content:flex-start; align-items:flex-start; overflow-wrap:anywhere }
.entry svg { flex:none; margin-top:3px }
.entry small,td code,.choice code,.ordered code { display:block; margin-top:2px; font-weight:400 }
.entry[aria-pressed=true],.entry[aria-pressed=true]:hover:not(:disabled) { background:var(--sv-selected); color:var(--sv-blue); font-weight:600 }
article { padding:24px var(--sv-pad) 40px; overflow-wrap:anywhere }
.summary { margin:5px 0 20px }
.summary code { margin-left:5px }
.empty p,p.muted { margin-top:10px }
.badge { font-size:12px; background:var(--sv-ground); padding:3px 7px; border-radius:4px }
.record-bar { padding:16px 0; border-top:1px solid var(--sv-line) }
.record-bar select { max-width:100% }
table { width:100%; border-collapse:collapse; table-layout:fixed; text-align:left }
td,th { padding:9px 12px; border-bottom:1px solid var(--sv-line); overflow-wrap:anywhere }
td { height:54px }
th { font-size:12px; font-weight:500; color:var(--sv-sub) }
th:first-child { width:38% }
.divider { background:var(--sv-ground); font-size:13px; color:var(--sv-body); font-weight:600 }
.divider a { margin-left:12px; font-weight:500; color:var(--sv-blue); text-decoration:none; white-space:nowrap }
.divider a:hover { text-decoration:underline }
.value { color:var(--sv-ink); font-weight:500; font-variant-numeric:tabular-nums }
.evidence { color:var(--sv-sub); font-size:13px }
fieldset { border:0; padding:0; margin:0 }
.columns { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:24px }
.inputs { margin-top:22px }
.inputs label { display:grid; gap:6px; font-weight:500; font-size:13px }
.inputs :is(select,input) { width:100%; font-weight:400 }
.group { margin-top:10px }
.group h4 { background:var(--sv-ground); padding:7px 10px }
.choice,.ordered { font-size:13px; min-height:54px; padding:7px 5px; border-bottom:1px solid var(--sv-line) }
.choice { cursor:pointer }
.choice span { flex:1 }
.choice input { padding:0; flex:none; min-height:16px; width:16px; height:16px; cursor:pointer; accent-color:var(--sv-blue) }
.choice small { max-width:28% }
.choice:hover { background:var(--sv-ground) }
.ordered button { border-color:transparent; font-size:16px; min-width:32px; padding:3px }
@container(max-width:860px) {
  .split { display:block }
  aside { border-right:none; border-bottom:1px solid var(--sv-line); padding:12px 16px }
  aside .row { display:none }
  .entries { flex-direction:row; overflow:auto; padding:4px; gap:6px }
  .entry { width:auto; flex:none; max-width:240px; padding:7px 10px }
  .columns { gap:16px }
}
@container(max-width:620px) {
  .model { display:none }
  .bar { gap:6px; padding:12px; min-height:60px }
  h1 { font-size:20px }
  h2 { font-size:18px }
  aside { padding:8px }
  article { padding:16px 12px }
  .columns { grid-template-columns:1fr }
  .summary { margin:6px 0 12px }
  .record-bar { padding:12px 0; gap:8px }
  .actions-gap { flex-basis:100%; height:0; margin-top:-10px }
  table,tbody,.section-row,.divider { display:block }
  thead { position:absolute; clip-path:inset(100%); width:1px; overflow:hidden }
  .data { display:grid; gap:5px; padding:10px 4px; border-bottom:1px solid var(--sv-line) }
  .data td { height:auto; border:none; padding:0 }
  th.divider { width:100% }
  .evidence::before { content:"证据　" }
}
@media(pointer:coarse) { button,select,input:not([type=checkbox]) { min-height:44px } }
</style>
