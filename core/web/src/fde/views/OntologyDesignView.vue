<template>
  <section class="studio" aria-label="本体管理">
    <header class="bar">
      <div>
        <div class="crumb">本体建模　/　{{ draft?.domain || '模型定义' }} <span v-if="draft">{{ draft.version }}</span></div>
        <div class="title">
          <h1>本体管理</h1>
          <span v-if="draft" class="badge" :class="{ changed: draft.dirty }">
            {{ draft.can_write ? (draft.dirty ? '未发布' : '与已发布版本一致') : '只读' }}
          </span>
        </div>
      </div>
      <div class="toolbar">
        <button :disabled="loading" @click="load()">刷新</button>
        <button v-if="draft?.can_write" :disabled="loading || downloading" @click="download">
          {{ downloading ? '导出中…' : '导出 YAML' }}
        </button>
        <button v-if="draft?.can_write" class="primary" :disabled="loading" @click="create(kind)">
          ＋ 新建{{ nouns[kind] }}
        </button>
      </div>
    </header>
    <div v-if="error" role="alert" class="notice warn">{{ error }}</div>
    <div v-if="loading" class="notice" role="status">正在读取服务端草稿…</div>
    <template v-if="draft">
      <div class="status">
        <span>草稿修订 <b>{{ draft.revision }}</b>　修改保存在当前租户的草稿中，已发布模型不受影响。</span>
        <button v-if="draft.dirty" class="text" @click="showChanges = !showChanges" :aria-expanded="showChanges">
          {{ showChanges ? '收起改动' : '查看改动' }} · {{ changes.length }}
        </button>
      </div>
      <div v-if="showChanges && draft.dirty" class="changes">
        <span v-for="c in changes" :key="c">{{ c }}</span>
        <button v-if="draft.can_write" class="text red" @click="editor = { action: 'reset' }">放弃全部改动</button>
      </div>
      <div class="workspace">
        <aside class="catalog">
          <div class="tabs" aria-label="定义类型">
            <button :aria-pressed="kind === 'entity'" @click="switchKind('entity')">对象 <b>{{ draft.entities.length }}</b></button>
            <button :aria-pressed="kind === 'relation'" @click="switchKind('relation')">关系 <b>{{ draft.relations.length }}</b></button>
            <button :disabled="!draft.structs.length" :title="draft.structs.length ? undefined : '当前服务端尚未支持结构体管理'" :aria-pressed="kind === 'struct'" @click="switchKind('struct')">结构体 <b>{{ draft.structs.length }}</b></button>
          </div>
          <div class="search">
            <input v-model="filter" type="search" placeholder="搜索名称或标识" aria-label="搜索名称或标识" />
          </div>
          <div class="items">
            <button v-for="(item, i) in visible" :key="item.key + ':' + i" class="item" :aria-pressed="item === selected"
              @click="select(kind, item.key, item)">
              <span class="glyph" aria-hidden="true">{{ kind === 'entity' ? '◇' : kind === 'relation' ? '⇢' : '{}' }}</span>
              <span class="name">{{ item.label }}<code>{{ item.key }}</code></span>
              <small v-if="'builtin' in item && item.builtin">内置</small>
              <i v-if="item.changed" title="已修改" aria-label="已修改"></i>
            </button>
            <p v-if="!visible.length" class="empty">{{ filter ? '没有匹配的定义' : '当前没有定义' }}</p>
          </div>
        </aside>

        <article v-if="selected" class="details">
          <div class="summary">
            <div class="row">
              <div>
                <div class="crumb">{{ kind === 'struct' ? (struct?.builtin ? '内置结构体 · 只读' : '自定义结构体') : nouns[kind] + '类型' }} <span v-if="selected.changed" class="badge changed">草稿已改动</span></div>
                <h2>{{ selected.label }}</h2>
                <code>{{ selected.key }}</code>
              </div>
              <div v-if="draft.can_write && !relation?.readonly && !struct?.builtin" class="toolbar">
                <button @click="editSelected">编辑{{ nouns[kind] }}</button>
                <button v-if="!struct?.references.length" class="red" @click="remove(kind, selected)">删除</button>
              </div>
            </div>
            <p class="description">{{ selected.description || '尚未填写业务说明' }}</p>
            <div v-if="entity" class="identity">
              <span>主键　<code>{{ entity.primary_keys.join(' + ') || '未指定' }}</code></span>
              <span v-if="entity.primary_display">标题属性　<code>{{ entity.primary_display }}</code></span>
              <span v-if="entity.data_source">逻辑来源　<code>{{ entity.data_source }}</code></span>
            </div>
          </div>

          <template v-if="entity">
            <div class="section-head">
              <h3>属性 <span>{{ entity.properties.length }}</span></h3>
              <button v-if="draft.can_write" class="text" @click="create('property')">＋ 新增属性</button>
            </div>
            <div class="table-wrap">
              <table aria-label="对象属性">
                <thead><tr><th>名称与标识</th><th v-if="entity.data_source">来源列</th><th>类型</th><th>约束</th><th v-if="draft.can_write">操作</th></tr></thead>
                <tbody>
                  <tr v-for="p in entity.properties" :key="p.key">
                    <td>
                      <strong>{{ p.label }}</strong><code>{{ p.key }}</code>
                      <p v-if="p.description">{{ p.description }}</p>
                    </td>
                    <td v-if="entity.data_source"><code>{{ p.source_column || '未映射' }}</code></td>
                    <td>
                      <button v-if="p.struct_ref" class="text" @click="select('struct', p.struct_ref)">{{ p.struct_ref }}{{ p.type === 'struct[]' ? '[]' : '' }}</button>
                      <code v-else>{{ p.type }}</code>
                    </td>
                    <td><span v-if="entity.primary_keys.includes(p.key)" class="badge">主键</span>
                      <span v-else>{{ p.required ? '必填' : '可选' }}</span>
                      <span v-if="p.key === entity.primary_display" class="badge changed">标题</span></td>
                    <td v-if="draft.can_write">
                      <button class="text" :aria-label="'编辑属性 ' + p.key" @click="editProperty(p)">编辑</button>
                      <button v-if="!entity.primary_keys.includes(p.key) && !p.source_column && p.key !== entity.primary_display" class="text red"
                        :aria-label="'删除属性 ' + p.key" @click="remove('property', p)">删除</button>
                    </td>
                  </tr>
                  <tr v-if="!entity.properties.length"><td colspan="4" class="empty">暂无属性</td></tr>
                </tbody>
              </table>
            </div>
            <div class="section-head">
              <h3>关联关系 <span>{{ connected.length }}</span></h3>
              <button v-if="draft.can_write" class="text" @click="create('relation')">＋ 新建关系</button>
            </div>
            <div class="linked">
              <button v-for="(r, index) in connected" :key="r.key + index" @click="select('relation', r.key, r)">
                <strong>{{ r.label }}</strong><span>{{ r.source }} → {{ r.target }}　{{ r.cardinality }}</span>
              </button>
              <p v-if="!connected.length" class="muted">还没有与此对象关联的关系。</p>
            </div>
          </template>
          <template v-if="struct">
            <div class="section-head"><h3>字段 <span>{{ struct.fields.length }}</span></h3></div>
            <div class="table-wrap">
              <table aria-label="结构体字段">
                <thead><tr><th>标识与说明</th><th>类型</th><th>约束</th></tr></thead>
                <tbody>
                  <tr v-for="f in struct.fields" :key="f.key">
                    <td><strong>{{ f.key }}</strong><p v-if="f.description">{{ f.description }}</p></td>
                    <td>
                      <button v-if="f.struct_ref" class="text" @click="select('struct', f.struct_ref)">{{ f.struct_ref }}{{ f.type === 'struct[]' ? '[]' : '' }}</button>
                      <code v-else>{{ f.type }}</code>
                    </td>
                    <td>{{ f.required ? '必填' : '可选' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div class="section-head"><h3>引用位置 <span>{{ struct.references.length }}</span></h3></div>
            <div class="linked">
              <code v-for="(ref, i) in struct.references" :key="i">{{ ref }}</code>
              <p v-if="!struct.references.length" class="muted">暂无引用。可在对象的「新增属性」中选择此结构体。</p>
              <p v-else-if="!struct.builtin" class="muted">引用期间可补充可选字段和修改说明。删除前请先解除引用。</p>
            </div>
          </template>
          <template v-if="relation">
            <div class="section-head"><h3>关系方向与基数</h3></div>
            <div class="endpoints">
              <template v-for="(key, n) in [relation.source, relation.target]" :key="n">
                <div v-if="n" class="arrow"><b>{{ relation.cardinality || '未指定' }}</b><span>⟶</span></div>
                <button :disabled="!resolve(key)" @click="select('entity', key)">
                  <small>{{ n ? '终点' : '起点' }}</small>
                  <strong>{{ resolve(key)?.label || key }}</strong>
                  <code>{{ key }}</code>
                </button>
              </template>
            </div>
            <p v-if="relation.readonly" class="notice">此关系包含联合端点、接口或重名定义。请在完整模型包中编辑。</p>
          </template>
        </article>
        <div v-else class="empty placeholder">
          {{ missing ? '所选定义已删除或无法唯一定位，请在目录中重新选择。' : '请选择一条定义查看详情。' }}
        </div>
      </div>
      <ObjectTypeWizard v-if="draft.object_wizard && editor?.action === 'create' && editor.kind === 'entity'"
        :draft="draft" @close="editor = null" @saved="onSaved" @reload="load()" />
      <OntologyDesignEditor v-else-if="editor" :draft="draft" :command="editor" @close="editor = null"
        @saved="onSaved" @reload="load()" />
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import OntologyDesignEditor from '../components/OntologyDesignEditor.vue'
import ObjectTypeWizard from '../components/ObjectTypeWizard.vue'
import { downloadOntologyDraft, getOntologyDraft, type Command, type Definition, type DesignEntity, type DesignRelation, type DesignStruct,
  type DesignProperty, type Kind, type OntologyDraft } from '../api/ontologyDesign.api'

type CatalogKind = Exclude<Kind, 'property'>
type Entry = DesignEntity | DesignRelation | DesignStruct
const nouns = { entity: '对象', relation: '关系', struct: '结构体' }
const route = useRoute()
const router = useRouter()
const message = useMessage()
const draft = shallowRef<OntologyDraft>()
const selected = shallowRef<Entry>()
const kind = ref<CatalogKind>('entity')
const filter = ref('')
const loading = ref(false)
const downloading = ref(false)
const error = ref('')
const editor = ref<Command | null>(null)
const showChanges = ref(false)
const missing = ref(false)
let active = true
onBeforeUnmount(() => { active = false })
const entity = computed(() => selected.value && 'properties' in selected.value ? selected.value : undefined)
const relation = computed(() => selected.value && 'cardinality' in selected.value ? selected.value : undefined)
const struct = computed(() => selected.value && 'fields' in selected.value ? selected.value : undefined)
const connected = computed(() => draft.value?.relations.filter(r =>
  [r.source, r.target].some(side => side.split(' / ').includes(entity.value?.key ?? ''))) ?? [])
const changes = computed(() => {
  const d = draft.value
  if (!d) return []
  return [
    ...d.entities.filter(e => e.changed).map(e => '对象 · ' + e.label),
    ...d.relations.filter(r => r.changed).map(r => '关系 · ' + r.label),
    ...d.structs.filter(s => s.changed).map(s => '结构体 · ' + s.label),
    ...d.removed_structs.map(k => '已删除结构体 · ' + k),
    ...d.removed_entities.map(k => '已删除对象 · ' + k),
    ...d.removed_relations.map(k => '已删除关系 · ' + k)
  ]
})
const list = (which: CatalogKind): Entry[] => (which === 'struct' ? draft.value?.structs : which === 'entity' ? draft.value?.entities : draft.value?.relations) ?? []
const visible = computed(() => {
  const term = filter.value.trim().toLowerCase()
  return list(kind.value).filter(item => (item.label + ' ' + item.key).toLowerCase().includes(term))
})
const resolve = (key: string) => draft.value?.entities.find(e => e.key === key)

function select(which: CatalogKind, key?: string, exact?: Entry) {
  if (which !== kind.value || !exact) filter.value = ''
  kind.value = which
  const options = list(which)
  const matches = key ? options.filter(e => e.key === key) : []
  missing.value = !!key && !exact && matches.length !== 1
  selected.value = exact ?? (key ? (matches.length === 1 ? matches[0] : undefined) : options[0])
  const id = selected.value?.key
  const ambiguous = which === 'relation' && options.filter(e => e.key === id).length > 1
  if (route.name === 'CognitiveOntologyDesign') {
    void router.replace({ name: route.name, query: {
      ...route.query, add: undefined, property: undefined, edit: undefined,
      category: which, copilotEntity: which === 'entity' ? id : undefined,
      copilotRelation: which === 'relation' && !ambiguous ? id : undefined,
      struct: which === 'struct' ? id : undefined
    } })
  }
}

function routeSelection() {
  const { category, copilotEntity, copilotRelation, struct } = route.query
  const which: CatalogKind = category === 'struct' && draft.value?.structs.length ? 'struct' : category === 'relation' || copilotRelation ? 'relation' : 'entity'
  return { which, id: which === 'struct' ? struct : which === 'entity' ? copilotEntity : copilotRelation }
}

watch(() => route.query, query => {
  if (route.name !== 'CognitiveOntologyDesign' || !draft.value) return
  const { which, id } = routeSelection()
  const request = query.add || query.edit || query.property
  if (!request && which === kind.value && ((!id && query.category) || id === selected.value?.key)) return
  editor.value = null
  showRouteSelection(true)
})

// A legacy deep link can resolve to this same mounted view. Consume the
// requested action once and keep only the selected definition in the URL.
function showRouteSelection(openRequested: boolean) {
  const { add, edit, property } = route.query
  const { which, id } = routeSelection()
  select(which, typeof id === 'string' ? id : undefined)
  if (!openRequested || !draft.value?.can_write || missing.value) return
  if (add === 'entity' || add === 'relation' || (add === 'struct' && draft.value.structs.length)) create(add)
  if (add === 'property' && id && entity.value?.key === id) create('property')
  if (edit === 'entity' && id && entity.value?.key === id) editSelected()
  if (property && entity.value) {
    const p = entity.value.properties.find(p => p.key === property)
    if (p) editProperty(p)
    else message.warning('草稿中未找到这条属性。')
  }
}

function switchKind(which: CatalogKind) {
  if (which !== kind.value) select(which)
}

function create(which: Kind) {
  if (which === 'property' && !entity.value) return
  const fields = { action: 'create' as const, key: '', label: '', description: '' }
  if (which === 'entity') {
    editor.value = { ...fields, kind: which, primary_key: 'id', primary_type: 'string' }
  } else if (which === 'property') {
    editor.value = { ...fields, kind: which, owner: entity.value!.key, type: 'string', required: false }
  } else if (which === 'struct') {
    editor.value = { ...fields, kind: which, fields: [{ key: '', type: 'string', required: false, description: '' }] }
  } else {
    if (!draft.value?.entities.length) {
      message.warning('请先创建一个对象。')
      return
    }
    editor.value = { ...fields, kind: which, source: entity.value?.key || '', target: '', cardinality: '1:N' }
  }
}

function editSelected() {
  const current = selected.value
  if (!current) return
  const fields = { action: 'update' as const, key: current.key, label: current.label, description: current.description }
  if (struct.value) {
    editor.value = { ...fields, kind: 'struct', fields: struct.value.fields.map(f => ({ ...f })) }
    return
  }
  const r = relation.value
  editor.value = r ? { ...fields, kind: 'relation', source: r.source, target: r.target, cardinality: r.cardinality }
    : { ...fields, kind: 'entity' }
}

function editProperty(p: DesignProperty) {
  editor.value = { action: 'update', kind: 'property', owner: entity.value!.key, key: p.key, type: p.type,
    label: p.label, struct_ref: p.struct_ref, required: p.required, description: p.description }
}

function remove(which: Kind, item: Definition) {
  editor.value = { action: 'delete', kind: which, key: item.key, label: item.label,
    owner: which === 'property' ? entity.value?.key : undefined }
}

function onSaved(next: OntologyDraft, change: Command) {
  draft.value = next
  editor.value = null
  showChanges.value = false
  const reset = change.action === 'reset'
  if (reset) select(kind.value, selected.value?.key)
  else if (change.kind === 'property') select('entity', change.owner)
  else select(change.kind, change.action === 'delete' ? undefined : change.key)
  message.success((reset ? '已恢复发布版本' : '草稿已保存') + ' · 修订 ' + next.revision)
}

async function load(openRequested = false) {
  if (loading.value) return
  loading.value = true
  editor.value = null
  error.value = ''
  draft.value = undefined
  selected.value = undefined
  try {
    const doc = await getOntologyDraft()
    if (!active || route.name !== 'CognitiveOntologyDesign') return
    draft.value = doc
    showRouteSelection(openRequested)
  } catch (reason) {
    error.value = reason instanceof Error ? reason.message : '无法读取本体定义。'
  } finally {
    loading.value = false
  }
}

async function download() {
  if (!draft.value || downloading.value) return
  downloading.value = true
  try {
    await downloadOntologyDraft(draft.value)
  } catch (reason) {
    message.error(reason instanceof Error ? reason.message : '导出失败，请稍后重试。')
  } finally {
    downloading.value = false
  }
}

onMounted(() => load(true))
</script>

<style scoped>
.studio {
  --muted: #566579;
  --danger: #b63737;
  --blue: #2058bd;
  container-type: inline-size;
  box-sizing: border-box;
  min-height: 100vh;
  padding: clamp(14px, 2.2vw, 30px);
  background: var(--paper);
  color: var(--ink);
  font-size: 14px;
  line-height: 1.5;
}
html[data-theme="dark"] .studio {
  --muted: #b3bfd2;
  --danger: #ff9b97;
  --blue: #92baff;
  --paper: #101620;
  --panel: #192230;
  --paper-2: #141d2a;
  --ink: #e6edf6;
  --line: #344153;
  --accent-soft: #213656;
  color-scheme: dark;
}
h1,h2,h3,p { margin: 0; }
h1 { font-size: 25px; font-weight: 680; }
h2 { font-size: 22px; margin: 6px 0 1px; font-weight: 650; }
h3 { font-size: 15px; }
h3 span, .tabs b { margin-left: 5px; font-weight: 500; font-size: 12px; color: var(--muted); }
.bar, .row, .toolbar, .title, .status, .section-head, .changes { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.bar, .status, .row, .section-head { justify-content: space-between; }
.crumb, .status, .muted, .empty, small { font-size: 13px; color: var(--muted); }
.crumb span { margin-left: 5px; }
.status { margin: 12px 0 18px; min-height: 28px; }
.status b { color: var(--ink); }
code { font: 12px/1.6 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--muted); overflow-wrap: anywhere; }
.badge { display: inline-flex; padding: 3px 8px; border-radius: 5px; color: var(--muted); background: var(--paper-2); border: 1px solid var(--line); font-size: 12px; }
.changed { color: var(--blue); background: var(--accent-soft); border-color: transparent; }
button, input { font: inherit; line-height: 1.5; border: 1px solid var(--line); border-radius: 7px; padding: 7px 13px; background: var(--panel); color: var(--ink); }
button { cursor: pointer; font-size: 13px; font-weight: 550; }
button:hover:not(:disabled) { color: var(--blue); border-color: var(--blue); }
:focus-visible { outline: 2px solid var(--blue); outline-offset: -2px; }
button:disabled { cursor: default; }
.primary, button.primary:hover { border-color: #1f5ad1; color: #fff; background: #205ccc; }
button.primary:hover:not(:disabled) { background: #1a49a1; color: #fff; }
.text { border: 0; color: var(--blue); padding: 5px; background: transparent; }
.text:hover { text-decoration: underline; }
.red, .red:hover:not(:disabled) { color: var(--danger); }
.notice,.changes { margin: 12px 0; padding: 12px 16px; border: 1px solid var(--line); background: var(--panel); border-radius: 8px; font-size: 13px; }
.warn { color: var(--danger); }
.changes span { background: var(--paper-2); border-radius: 5px; padding: 4px 7px; overflow-wrap: anywhere; }
.workspace { display: grid; grid-template-columns: clamp(208px, 24%, 305px) minmax(0, 1fr); align-items: start; gap: 16px; }
.catalog,.details,.placeholder { min-width: 0; background: var(--panel); border: 1px solid var(--line); border-radius: 12px; overflow: hidden; }
.catalog { position: sticky; top: 12px; display: flex; flex-direction: column; max-height: max(360px,calc(100dvh - 158px)); }
.tabs { display: flex; border-bottom: 1px solid var(--line); }
.tabs button { flex: 1; border: 0; padding: 14px 0; border-radius: 0; }
.tabs button:last-child { flex: 1.25; }
.item small { font-weight: 400; margin-left: auto; white-space: nowrap; font-size: 12px; }
.tabs [aria-pressed="true"] { box-shadow: inset 0 -2px var(--blue); color: var(--blue); }
.search { padding: 14px 12px 6px; }
.search input { width: 100%; min-width: 0; box-sizing: border-box; font-size: 13px; }
.items { overflow-y: auto; padding: 4px 8px 10px; }
.item { display: flex; gap: 8px; align-items: center; text-align: left; width: 100%; padding: 10px; border: 0; }
.item[aria-pressed="true"] { background: var(--accent-soft); color: var(--blue); }
.item i { flex: 0 0 6px; height: 6px; border-radius: 50%; background: var(--blue); margin-left: auto; }
.glyph { color: var(--muted); font-size: 17px; }
.name { overflow-wrap: anywhere; }
.name code,td:first-child code { display: block; margin-top: 2px; }
.summary { padding: 22px 24px; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
.description { white-space: pre-line; margin: 12px 0 0; color: var(--muted); }
.identity { display: flex; flex-wrap: wrap; gap: 10px 22px; font-size: 13px; margin-top: 15px; }
.identity code { color: var(--blue); background: var(--accent-soft); padding: 3px 6px; border-radius: 4px; }
.section-head { padding: 13px 22px; }
.table-wrap { overflow-x: auto; border-bottom: 1px solid var(--line); }
table { width: 100%; border-collapse: collapse; text-align: left; font-size: 13px; }
th, td { padding: 12px; vertical-align: middle; border-top: 1px solid var(--line); white-space: nowrap; }
th { font-weight: 500; background: var(--paper-2); color: var(--muted); font-size: 12px; padding-block: 9px; }
th:first-child,td:first-child { padding-left: 23px; }
td:first-child { white-space: normal; min-width: 110px; overflow-wrap: anywhere; }
td p { font-size: 12px; color: var(--muted); margin-top: 4px; }
th:last-child,td:last-child { text-align: right; padding-right: 19px; }
.linked { display: grid; padding: 0 22px 20px; gap: 8px; }
.linked button { font-weight: 400; text-align: left; display: flex; align-items: center; gap: 8px; justify-content: space-between; overflow-wrap: anywhere; }
.linked span { font-size: 12px; color: var(--muted); }
.endpoints { display: grid; grid-template-columns: minmax(0,1fr) auto minmax(0,1fr); gap: 16px; padding: 8px 22px 30px; }
.endpoints button { display: grid; gap: 5px; text-align: left; padding: 18px; overflow-wrap: anywhere; background: var(--paper-2); }
.endpoints strong { font-size: 16px; }
.arrow { align-self: center; display: grid; text-align: center; color: var(--blue); }
.arrow span { font-size: 28px; line-height: 1; }
.empty { text-align: center; padding: 30px 12px; }
@container (max-width: 710px) {
  .workspace { grid-template-columns: minmax(0, 1fr); }
  .catalog { position: static; max-height: 275px; }
  .summary { padding: 16px; }
  .items { display: grid; grid-template-columns: repeat(auto-fit,minmax(min(100%,148px),1fr)); }
  .section-head { padding: 12px 14px; }
  .endpoints { padding: 0 12px 16px; gap: 8px; }
  .endpoints button { padding: 10px; }
}
@container (max-width: 440px) {
  thead { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
  table,tbody { display: block; }
  tr { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; padding: 12px 14px; border-top: 1px solid var(--line); }
  td,td:first-child,td:last-child { border: 0; padding: 0; }
  td:first-child { flex-basis: 100%; }
  td:last-child { margin-left: auto; }
  .linked button { flex-wrap: wrap; }
}
</style>
