<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { publishedInstanceViews } from '../composables/sceneNavigation'
import { useExploration } from '../composables/explorationNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'
import {
  setsRequest,
  type Asset,
  type Definition,
  type Library,
  type Result,
  type Hop,
  type Filter,
} from '../api/objectSets'
import { sceneCatalog, type SceneCatalog } from '../api/sceneViews.api'
const route = useRoute()
const router = useRouter()
const lib = ref<Library>({ assets: [], catalog: {}, sample: false, canWrite: false })
const scenes = ref<SceneCatalog>(),
  history = ref<Asset[]>([]),
  current = ref<Asset>()
const draft = ref<Definition>({ entityType: '' }),
  name = ref(''),
  shared = ref(false),
  result = ref<Result>(),
  error = ref(''),
  notice = ref('')
const impact = ref<{ items: { id: string; name: string; version: string }[]; warnings: string[] }>()
async function inspectImpact() {
  if (!current.value) return
  saving.value = true
  try {
    impact.value = await setsRequest({
      action: 'impact',
      asset: { id: current.value.id, revision: current.value.revision },
    })
  } catch (e) {
    error.value = String(e)
  } finally {
    saving.value = false
  }
}
const selected = ref<string[]>([]),
  busy = ref(false),
  saving = ref(false),
  offset = ref(0),
  step = ref(''),
  operand = ref('')
const pageSize = 20,
  controller = new AbortController()
const types = computed(() => Object.keys(lib.value.catalog)),
  label = (t: string) => lib.value.catalog[t]?.label || t
const output = computed(() => draft.value.traversals?.at(-1)?.targetType || draft.value.entityType)
const fields = (t: string) => lib.value.catalog[t]?.fields || {}
const columns = computed(() =>
  draft.value.projection?.length ? draft.value.projection : Object.keys(fields(output.value)),
)
const visibleColumns = computed(() =>
  columns.value.filter((k) => result.value?.entities.some((row) => row.properties[k] != null)),
)
const metrics = computed(() => columns.value.filter((k) => fields(output.value)[k] === 'number'))
const layers = computed(() => [draft.value.entityType, ...(draft.value.traversals || []).map((h) => h.targetType)])
const choices = computed(() =>
  lib.value.assets.filter((a) => a.output === output.value && a.id !== current.value?.id),
)
const changed = computed(() => JSON.stringify(current.value?.definition) !== JSON.stringify(draft.value))
const pinned = computed(() => ({ ...workspaceQuery(route.query), setId: current.value?.id, setRevision: current.value?.revision }))
const exploration = useExploration()
watchEffect(() => {
  if (route.name === 'CognitiveObjectSets') {
    exploration.graphQuery = current.value && !changed.value ? pinned.value : {}
  }
})
const canUpdate = computed(() => current.value?.mine && current.value.revision === history.value[0]?.revision)
const filters = (i: number) => (i ? draft.value.traversals![i - 1]! : draft.value)
const colors: Record<string, string> = {
  Organization: '#2563eb',
  NaturalPerson: '#be185d',
  BusinessContract: '#7c3aed',
  CreditFacility: '#b45309',
  CollateralAsset: '#0f766e',
}
function addFilter(i: number, t: string) {
  const key = Object.keys(fields(t))[0]
  if (!key) return
  const layer = filters(i)
  ;(layer.filters ??= []).push({ property: key, operator: 'eq', value: initial(t, key) })
}
function valueOf(e: Event) {
  return (e.target as HTMLSelectElement).value
}
function chooseVersion(e: Event) {
  const a = history.value.find((a) => a.revision === Number(valueOf(e)))
  if (a) load(a)
}
function chooseLink() {
  const h = lib.value.catalog[output.value]?.links[Number(step.value)]
  if (h) hop(h)
}
function initial(t: string, k: string) {
  return fields(t)[k] === 'boolean' ? true : fields(t)[k] === 'number' ? 0 : ''
}
function changeKey(f: Filter, t: string, k: string) {
  f.property = k
  f.value = initial(t, k)
  f.operator = 'eq'
}
function changeType(t: string) {
  draft.value = { entityType: t }
  resetOutput()
}
function removeStep(i: number) {
  draft.value.traversals?.splice(i - 1)
  resetOutput()
}
function resetOutput() {
  const d = draft.value
  delete d.sort
  delete d.metric
  delete d.groupBy
  delete d.other
  delete d.operation
  delete d.projection
  operand.value = ''
  step.value = ''
}
function hop(h: Hop) {
  resetOutput()
  ;(draft.value.traversals ??= []).push({ ...h })
}
function combine(id: string) {
  const d = draft.value
  operand.value = id
  const asset = choices.value.find((a) => a.id === id)
  if (!asset) {
    delete d.other
    delete d.operation
    return
  }
  const other: Definition = JSON.parse(JSON.stringify(asset.definition))
  delete other.sort
  delete other.groupBy
  delete other.metric
  delete other.projection
  d.other = other
  d.operation = 'intersection'
}
function sort(key: string) {
  draft.value.sort = key ? [{ property: key, direction: 'asc' }] : []
}
function fresh(t: string) {
  history.value = []
  current.value = undefined
  name.value = ''
  shared.value = false
  operand.value = ''
  step.value = ''
  draft.value = { entityType: t }
  notice.value = ''
}
function load(a: Asset) {
  current.value = a
  draft.value = JSON.parse(JSON.stringify(a.definition))
  name.value = a.name
  shared.value = a.shared
  step.value = operand.value = notice.value = ''
}
let sequence = 0,
  active: AbortController | undefined,
  timer: ReturnType<typeof setTimeout>
watch(
  draft,
  () => {
    impact.value = undefined
    sequence++
    active?.abort()
    clearTimeout(timer)
    result.value = undefined
    notice.value = ''
    selected.value = []
    offset.value = 0
    error.value = ''
    if (draft.value.entityType) timer = setTimeout(() => preview(0), 200)
  },
  { deep: true, flush: 'sync' },
)
async function preview(n: number) {
  clearTimeout(timer)
  const seq = ++sequence
  active?.abort()
  active = new AbortController()
  busy.value = true
  error.value = ''
  result.value = undefined
  offset.value = n
  try {
    const saved = current.value && !changed.value
    const page = await setsRequest<Result>(
      {
        action: saved ? 'execute' : 'preview',
        asset: saved ? { id: current.value?.id, revision: current.value?.revision } : { definition: draft.value },
        limit: pageSize,
        offset: n,
      },
      '',
      active.signal,
    )
    if (seq === sequence) result.value = page
  } catch (e) {
    if (seq === sequence) error.value = String(e)
  } finally {
    if (seq === sequence) busy.value = false
  }
}
async function open(id: string) {
  saving.value = true
  try {
    const l = await setsRequest<Library>(undefined, id)
    if (!l.assets[0]) throw Error('对象集已移除或不可访问')
    history.value = l.assets
    load(l.assets[0])
    if (route.query.id !== id) {
      void router.replace({ query: { ...workspaceQuery(route.query), id } })
    }
  } catch (e) {
    fresh('')
    error.value = String(e)
  } finally {
    saving.value = false
  }
}
async function save(mode: 'new' | 'update' | 'static' | 'archive') {
  if (mode === 'archive' && !confirm('归档后，引用此对象集的场景和 Logic 将无法继续读取。确定归档？')) return
  saving.value = true
  notice.value = ''
  error.value = ''
  try {
    const definition = mode === 'static' ? { entityType: output.value, ids: selected.value } : draft.value
    const asset = {
      ...(['update', 'archive'].includes(mode)
        ? { id: current.value?.id, revision: current.value?.revision }
        : {}),
      name: name.value,
      shared: shared.value,
      definition,
    }
    const a = await setsRequest<Asset>({ action: mode === 'archive' ? 'archive' : 'save', asset })
    lib.value = await setsRequest<Library>()
    if (mode === 'archive') {
      fresh(types.value[0] || '')
      notice.value = '已归档'
    } else {
      await open(a.id)
      if (current.value?.id === a.id) notice.value = `已保存 ${a.name} · v${a.revision}`
    }
  } catch (e) {
    error.value = String(e)
  } finally {
    saving.value = false
  }
}
onMounted(async () => {
  try {
    lib.value = await setsRequest<Library>(undefined, '', controller.signal)
    const initialId = typeof route.query.id === 'string' && route.query.id.trim()
      ? route.query.id.trim()
      : typeof route.query.setId === 'string' && route.query.setId.trim()
        ? route.query.setId.trim()
        : ''
    if (initialId) {
      await open(initialId)
    } else {
      fresh(types.value.includes('Organization') ? 'Organization' : types.value[0] || '')
    }
    scenes.value = await sceneCatalog(controller.signal).catch(() => undefined)
  } catch (e) {
    error.value = String(e)
  }
})
onBeforeUnmount(() => {
  sequence++
  clearTimeout(timer)
  controller.abort()
  active?.abort()
})
</script>
<template>
  <div class="oss">
    <aside>
      <router-link :to="{ name: 'CognitiveObjectExplorer', query: { ...workspaceQuery(route.query), ...exploration.objectQuery } }">← 对象探索</router-link>
      <h2>对象集</h2>
      <button class="new" :disabled="saving" @click="fresh(types[0] || '')">＋ 新建查询</button>
      <template v-for="mine in [true, false]" :key="String(mine)"
        ><h3>{{ mine ? '我的对象集' : '组织共享' }}</h3>
        <button
          v-for="a in lib.assets.filter((x) => x.mine === mine)"
          :key="a.id"
          :class="{ active: current?.id === a.id }"
          :disabled="saving"
          @click="open(a.id)"
        >
          <b :style="{ color: colors[a.output] || '#2156c2' }">◆</b> {{ a.name
          }}<small
            >v{{ a.revision }} · {{ a.definition.ids ? '固定成员' : '动态条件'
            }}{{ a.shared ? ' · 共享' : '' }}</small
          >
        </button>
        <small v-if="!lib.assets.some((x) => x.mine === mine)">暂无对象集</small></template
      >
    </aside>
    <main>
      <header>
        <h2>{{ current?.name || '新建对象集' }}</h2>
        <select
          v-if="current"
          aria-label="版本记录"
          :disabled="saving"
          :value="current.revision"
          @change="chooseVersion($event)"
        >
          <option v-for="a in history" :key="a.revision" :value="a.revision">
            v{{ a.revision }} · {{ a.name }}
          </option>
        </select>
      </header>
      <div v-if="error" role="alert">{{ error }}</div>
      <p v-if="notice" role="status">{{ notice }}</p>
      <fieldset v-if="draft.entityType" :disabled="saving">
        <section>
          <div v-for="(t, i) in layers" :key="i" class="layer" :style="{ '--tone': colors[t] || '#2156c2' }">
            <div class="row">
              <b>{{ i + 1 }}</b>
              <select v-if="!i" aria-label="起始类型" :value="t" @change="changeType(valueOf($event))">
                <option v-for="key in types" :key="key" :value="key">{{ label(key) }} · {{ key }}</option>
              </select>
              <template v-else
                ><strong
                  >{{ draft.traversals?.[i - 1]?.direction === 'incoming' ? '←' : '→' }}
                  {{ draft.traversals?.[i - 1]?.relationType }} · {{ label(t) }}</strong
                ><button @click="removeStep(i)">移除此步及后续</button></template
              >
              <span v-if="!i && draft.ids">固定 {{ draft.ids.length }} 个编号</span
              ><button
                v-if="Object.keys(fields(t)).length"
                :disabled="(filters(i).filters?.length || 0) >= 16"
                @click="addFilter(i, t)"
              >
                ＋ 筛选条件
              </button>
            </div>
            <div v-for="(f, j) in filters(i).filters" :key="j" class="row condition">
              <select aria-label="筛选字段" :value="f.property" @change="changeKey(f, t, valueOf($event))">
                <option v-for="(_, k) in fields(t)" :key="k">{{ k }}</option>
              </select>
              <select aria-label="运算符" v-model="f.operator">
                <option value="eq">等于</option>
                <option value="neq">不等于</option>
                <option v-if="fields(t)[f.property] === 'string'" value="contains">包含</option>
                <template v-if="fields(t)[f.property] === 'number'"
                  ><option value="gt">大于</option>
                  <option value="gte">至少</option>
                  <option value="lt">小于</option>
                  <option value="lte">至多</option></template
                >
              </select>
              <select v-if="fields(t)[f.property] === 'boolean'" v-model="f.value" aria-label="筛选值">
                <option :value="true">是</option>
                <option :value="false">否</option></select
              ><input
                v-else-if="fields(t)[f.property] === 'number'"
                type="number"
                aria-label="筛选值"
                v-model.number="f.value"
              /><input v-else aria-label="筛选值" v-model="f.value" /><button
                @click="filters(i).filters?.splice(j, 1)"
              >
                移除
              </button>
            </div>
          </div>
          <div class="row">
            <select
              v-if="lib.catalog[output]?.links.length && layers.length <= 4"
              aria-label="沿关系展开"
              v-model="step"
              @change="chooseLink()"
            >
              <option disabled value="">＋ 沿关系展开</option>
              <option v-for="(h, i) in lib.catalog[output]?.links" :key="i" :value="String(i)">
                {{ h.direction === 'incoming' ? '←' : '→' }} {{ h.relationType }} · {{ label(h.targetType) }}
              </option>
            </select>
            <select
              v-if="choices.length || draft.other"
              :value="operand"
              aria-label="组合对象集"
              @change="combine(valueOf($event))"
            >
              <option value="">{{ draft.other ? '已嵌入条件副本' : '＋ 组合对象集' }}</option>
              <option v-for="a in choices" :key="a.id" :value="a.id">{{ a.name }} · v{{ a.revision }}</option>
            </select>
            <template v-if="draft.other"
              ><select aria-label="集合运算" v-model="draft.operation">
                <option value="intersection">交集</option>
                <option value="union">并集</option>
                <option value="difference">差集</option></select
              ><button @click="combine('')">取消组合</button
              ><small>复制条件，原集更新不影响此查询</small></template
            >
          </div>
        </section>
        <section>
          <div class="row">
            <strong>查询结果 · {{ result?.total ?? '…' }} 条</strong
            ><select
              aria-label="排序字段"
              :value="draft.sort?.[0]?.property || ''"
              @change="sort(valueOf($event))"
            >
              <option value="">按编号排序</option>
              <option v-for="k in columns" :key="k">{{ k }}</option></select
            ><select v-if="draft.sort?.[0]" aria-label="排序方向" v-model="draft.sort[0].direction">
              <option value="asc">升序</option>
              <option value="desc">降序</option></select
            ><select v-model="draft.groupBy" aria-label="分组字段">
              <option :value="undefined">不分组</option>
              <option v-for="k in columns" :key="k" :value="k">按 {{ k }} 分组</option></select
            ><select v-model="draft.metric" aria-label="统计字段">
              <option :value="undefined">选择数值统计</option>
              <option v-for="k in metrics" :key="k">{{ k }}</option></select
            ><button @click="preview(0)">刷新</button>
          </div>
          <div v-if="busy" role="status">正在查询…</div>
          <template v-if="result"
            ><div class="groups" v-if="result.groups">
              <div v-for="g in result.groups" :key="String(g.key)">
                <b>{{ draft.groupBy ? (g.key ?? '未填写') : '全部' }}</b> · {{ g.count }} 条
                <span v-if="g.exact">
                  合计 {{ g.exact.sum }} · 均值 {{ g.exact.avg }}（{{ g.exact.unit === 'money_fen' ? '分' : '基点' }}，有值 {{ g.exact.count }} 条）
                </span>
                <span v-else-if="draft.metric">合计 {{ g.sum ?? '—' }} · 均值 {{ g.avg ?? '—' }}</span>
              </div>
            </div>
            <div class="result-scroll" tabindex="0" aria-label="成员列表">
              <table>
                <thead>
                  <tr>
                    <th>选择</th>
                    <th>对象编号</th>
                    <th v-for="k in visibleColumns" :key="k">{{ k }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="r in result.entities" :key="r.primaryKey">
                    <td>
                      <input
                        v-model="selected"
                        :aria-label="'选择 ' + r.primaryKey"
                        type="checkbox"
                        :value="r.primaryKey"
                      />
                    </td>
                    <td>
                      <b>{{ r.primaryKey }}</b>
                    </td>
                    <td v-for="k in visibleColumns" :key="k">{{ r.properties[k] ?? '—' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <p v-if="!result.total">没有匹配的对象，试试减少筛选条件。</p>
            <div class="row">
              <small>已选 {{ selected.length }} 条</small
              ><button :disabled="!offset" @click="preview(offset - pageSize)">上一页</button
              ><span
                >{{ Math.floor(offset / pageSize) + 1 }} /
                {{ Math.max(1, Math.ceil(result.total / pageSize)) }}</span
              ><button :disabled="offset + pageSize >= result.total" @click="preview(offset + pageSize)">
                下一页
              </button>
            </div>
            <details>
              <summary>执行计划与查询定义</summary>
              <p>{{ result.plan.join(' → ') }}</p>
              <pre>{{ JSON.stringify(draft, null, 2) }}</pre>
            </details></template
          >
        </section>
        <section v-if="lib.canWrite">
          <div class="row">
            <input v-model.trim="name" placeholder="对象集名称" aria-label="对象集名称" maxlength="64" /><label
              ><input type="checkbox" v-model="shared" /> 与组织共享定义</label
            ><button class="primary" :disabled="!name || !result" @click="save('new')">
              {{ current ? '另存为新集' : '保存对象集' }}</button
            ><button v-if="canUpdate" :disabled="!name || !result" @click="save('update')">保存新版本</button
            ><button
              :disabled="!name || !selected.length || selected.length > 500 || !result"
              @click="save('static')"
            >
              另存选中成员</button
            ><button v-if="canUpdate" @click="save('archive')">归档</button>
          </div>
          <small
            >动态集在每次打开时重新筛选。另存选中成员会固定编号，最多 500 个。共享包含筛选值和固定编号。</small
          >
        </section>
        <section v-if="current && !changed">
          <div class="row">
            <strong>使用 v{{ current.revision }}</strong
            ><router-link :to="{ name: 'CognitiveGraphReasoning', query: pinned }">在关系探索中打开</router-link
            ><router-link :to="{ name: 'CognitiveBusinessMap', query: pinned }">在业务版图查看</router-link
            ><router-link
              v-for="v in publishedInstanceViews(scenes, output)"
              :key="v.id"
              :to="{
                name: 'CognitiveSceneViewPublished',
                params: { viewId: v.id },
                query: { ...pinned, base: scenes?.base, revision: v.published_revision },
              }"
              >场景 · {{ v.published_name || v.name }}</router-link
            >
          </div>
          <button @click="inspectImpact">查看 Logic 依赖</button>
          <p v-if="impact" role="status">
            {{
              impact.items.length ? impact.items.map((i) => i.name + ' @ ' + i.version).join('、') : '未发现引用'
            }}
            · 包括草稿及历史版本 {{ impact.warnings.join('、') }}
          </p>
          <small>Logic 计数节点引用 · {{ current.id }} · 版本 {{ current.revision }}</small>
        </section>
      </fieldset>
    </main>
  </div>
</template>
<style scoped>
.oss {
  display: grid;
  grid-template-columns: 208px minmax(0, 1fr);
  height: 100%;
  overflow: auto;
  background: #f4f6fa;
  color: #172235;
  font: 13px/1.55 system-ui;
}
aside,
section {
  background: white;
  border: 1px solid #dfe5ef;
  padding: 16px;
}
aside {
  border-width: 0 1px 0 0;
}
aside button {
  width: 100%;
  text-align: left;
  display: block;
  margin: 5px 0;
  border-color: transparent;
  overflow-wrap: anywhere;
}
aside small {
  display: block;
}
h2 {
  margin: 12px 0;
  font-size: 19px;
}
h3,
small,
summary {
  font-size: 12px;
  color: #596a80;
}
h3 {
  margin-top: 22px;
}
main {
  padding: 10px 22px 42px;
  min-width: 0;
}
section {
  border-radius: 8px;
  margin: 10px 0;
}
fieldset {
  border: 0;
  margin: 0;
  padding: 0;
  min-width: 0;
}
header,
.row,
.groups {
  display: flex;
  align-items: center;
  gap: 9px;
  flex-wrap: wrap;
}
.row {
  margin: 6px 0;
}
strong {
  margin-right: 8px;
  font-size: 14px;
}
button,
input,
select {
  background: white;
  border: 1px solid #cdd6e4;
  border-radius: 5px;
  padding: 7px 9px;
  color: inherit;
  font: inherit;
  max-width: 100%;
  box-sizing: border-box;
}
button,
summary,
select {
  cursor: pointer;
}
button:disabled {
  opacity: 0.48;
  cursor: default;
}
a,
b {
  color: #2156c2;
}
button:hover:not(:disabled),
.active,
.new {
  background: #eef4ff;
  color: #2156c2;
}
.primary {
  background: #2156c2;
  color: white;
  border-color: #2156c2;
}
.sample,
[role='alert'] {
  color: #92400e;
  background: #fff4dc;
  padding: 6px 9px;
  border-radius: 5px;
}
.layer {
  border-left: 3px solid var(--tone);
  padding-left: 12px;
  margin: 0 0 14px;
}
.layer b {
  color: var(--tone);
}
.condition {
  padding-left: 20px;
}
.groups,
.result-scroll,
pre {
  overflow: auto;
  max-height: 340px;
  margin: 12px 0;
}
.groups div {
  background: #edf4ff;
  padding: 8px 12px;
  border-radius: 4px;
}
.groups span {
  margin-left: 8px;
}
table {
  border-collapse: collapse;
  width: 100%;
  white-space: nowrap;
  text-align: left;
}
th,
td {
  padding: 9px 13px;
  border-bottom: 1px solid #e3e9f2;
}
th {
  position: sticky;
  top: 0;
  background: #f2f5fa;
  font-weight: 550;
}
tr:hover {
  background: #f6f9fe;
}
details {
  margin-top: 12px;
}
small {
  overflow-wrap: anywhere;
}
@media (max-width: 740px) {
  .oss {
    display: block;
  }
  aside {
    max-height: 180px;
    overflow: auto;
  }
  main {
    padding: 8px;
  }
  section {
    padding: 11px;
  }
  aside h2,
  aside h3 {
    display: none;
  }
  aside button {
    width: auto;
    display: inline-block;
  }
  .condition {
    padding: 0;
  }
}
</style>
