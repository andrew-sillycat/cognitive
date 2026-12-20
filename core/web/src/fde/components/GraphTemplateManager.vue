<template>
  <dialog ref="modal" class="manager" aria-labelledby="graph-template-title" @cancel.prevent="back" @keydown.esc.stop>
    <header>
      <div>
        <h2 id="graph-template-title">{{ form ? creating ? '新建分析模板' : '编辑分析模板' : '分析模板管理' }}</h2>
        <small v-if="draft">生效模型 {{ draft.version }}　共享草稿 · 修订 {{ draft.revision }}</small>
      </div>
      <button v-if="!form && draft?.can_write" class="primary" :disabled="busy" @click="create()">＋ 新建模板</button>
      <button class="close" aria-label="关闭分析模板管理" :disabled="busy" @click="close">×</button>
    </header>
    <div v-if="error" role="alert" class="error">{{ error }} <button v-if="!draft || conflict" @click="load">重新加载</button></div>
    <main v-if="!draft" aria-live="polite">{{ busy ? '加载模板中…' : '' }}</main>
    <template v-else-if="!form">
      <main>
        <table aria-label="分析模板列表">
          <thead><tr><th>模板名称</th><th>算法</th><th>适用对象</th><th>展示位置</th><th>状态</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="item in items" :key="item.id">
              <td><strong>{{ item.label }}</strong><small>{{ item.id }}</small></td>
              <td>{{ algorithmNames[item.algorithm as AnalysisAlgorithm] }}</td>
              <td>{{ item.targetTypes?.map(t => draft?.entities.find(e => e.key === t)?.label || t).join('、') || '全部' }}</td>
              <td>{{ placements(item).map(k => placementNames[k]).join('、') || '—' }}{{ item.allowCopilot ? '、全局助手' : '' }}</td>
              <td>
                <span v-if="changed(item)" class="pending">{{ item.disabled ? '待下架' : '待发布' }}</span>
                <span v-else :class="item.disabled ? 'offline' : 'live'">{{ item.disabled ? '已下架' : '已发布' }}</span>
              </td>
              <td>
                <div v-if="draft.can_write" class="actions">
                  <button :disabled="busy" @click="edit(item)">编辑</button>
                  <button :disabled="busy" @click="edit(item, true)">复制</button>
                  <button v-if="draft.added_templates?.includes(item.id)"
                    :disabled="busy" @click="discard(item)">删除草稿</button>
                  <button v-else :disabled="busy" @click="save({ ...item, disabled: !item.disabled }, 'update')">{{ item.disabled ? '上架' : '下架' }}</button>
                </div>
                <small v-else>只读</small>
              </td>
            </tr>
          </tbody>
        </table>
        <p v-if="!items.length">暂无分析模板，请新建模板并选择计算方式。</p>
      </main>
      <footer>
        <small>保存草稿不影响当前画布。发布会同时应用共享草稿中的所有改动。</small>
        <button v-if="draft.dirty && draft.can_write" @click="download" :disabled="busy">导出 YAML</button>
        <button class="primary" :disabled="busy || !draft.dirty" @click="publishing = true">预检并发布</button>
      </footer>
    </template>
    <template v-else>
      <main :key="editKey">
        <fieldset :disabled="busy">
          <legend>基本信息</legend>
          <div class="columns">
            <label>模板名称<input v-model.trim="form.label" maxlength="64" placeholder="例如 循环持股" /></label>
            <label>模板标识<input v-model.trim="form.id" :disabled="!creating" maxlength="128" placeholder="例如 ownership_cycles" /></label>
            <label>算法<select :disabled="!creating" :value="form.algorithm" @change="setAlgorithm(($event.target as HTMLSelectElement).value as AnalysisAlgorithm)">
              <option v-for="(label, key) in algorithmNames" :key="key" :value="key">{{ label }}</option>
            </select></label>
          </div>
          <label>用途说明<input v-model.trim="form.description" placeholder="说明要查证的业务问题" /></label>
          <div class="row">
            <span>适用对象</span><small>不选则适用全部类型</small>
          </div>
          <div class="choices">
            <label v-for="e in draft.entities" :key="e.key"><input type="checkbox" v-model="form.targetTypes" :value="e.key" />{{ e.label }}</label>
          </div>
        </fieldset>
        <fieldset :disabled="busy">
          <legend>计算与结果</legend>
          <div class="row">
            <span>分析关系</span>
            <label v-if="form.algorithm === 'cycles'"><input type="checkbox" v-model="form.lockedParameters" value="relations" />固定关系</label>
          </div>
          <div class="choices">
            <label v-for="r in draft.relations" :key="r.key" :title="r.key">
              <input v-model="form.relations" type="checkbox" :value="r.key" @change="syncFields" />{{ r.label }}
            </label>
          </div>
          <div v-if="form.variants?.length" class="row">
            <small>可切换预设</small>
            <button v-for="v in form.variants" :key="v.id" @click="useVariant(v)">{{ v.label }} · 另建模板</button>
          </div>
          <div class="columns">
            <label>关系方向<select v-model="form.direction"><option value="inbound">反向</option><option value="outbound">正向</option><option v-if="form.algorithm !== 'cycles'" value="both">双向</option></select></label>
            <label>{{ form.algorithm === 'cycles' ? '最大节点数' : '最大层级' }}
              <select v-model="form.maxHops"><option v-for="h in hops" :key="h" :value="h">{{ h }}</option></select>
            </label>
            <label v-if="form.algorithm === 'penetrate'">认定阈值 (%)<input type="number" min="1" max="100" step="0.01" v-model.number="threshold" /></label>
            <label v-else-if="form.algorithm === 'simulate'">放大环路关系<select v-model="form.cycleRelation">
              <option value="">不检测</option><option v-for="r in selectedRelations" :key="r.key" :value="r.key">{{ r.label }}</option>
            </select></label>
          </div>
          <div class="row">
            <label><input type="checkbox" v-model="form.lockedParameters" value="max_hops" />固定{{ form.algorithm === 'cycles' ? '节点数' : '层级' }}</label>
            <label v-if="form.algorithm === 'penetrate'"><input type="checkbox" v-model="form.lockedParameters" value="threshold_bps" />固定阈值</label>
          </div>
          <template v-if="form.algorithm !== 'simulate'">
            <div class="row">{{ form.algorithm === 'penetrate' ? '比例字段（基点）' : '金额字段（分，可选）' }}</div>
            <div class="choices">
              <label v-for="f in fields" :key="f.key" :title="f.key"><input v-model="measurement" type="checkbox" :value="f.key" />{{ f.label }}</label>
              <small v-if="!fields.length">所选关系中暂无匹配字段</small>
            </div>
            <div class="columns">
              <label>结果标题<input v-model.trim="form.labels.title" :placeholder="form.label + '结果'" /></label>
              <label>结果说明<input v-model.trim="form.labels.subtitle" /></label>
              <label v-if="form.algorithm === 'penetrate'">多种关系<select v-model="form.relationMode"><option value="all">合并计算</option><option value="exclusive">按顺序择一</option></select></label>
            </div>
            <div v-if="form.algorithm === 'penetrate'" class="columns">
              <label>直接比例列<input v-model.trim="form.labels.direct" placeholder="直接比例" /></label>
              <label>间接比例列<input v-model.trim="form.labels.indirect" placeholder="间接比例" /></label>
              <label>合计比例列<input v-model.trim="form.labels.total" placeholder="合计比例" /></label>
            </div>
          </template>
          <small v-else>试运行按单一风险源传导。已有情景和财务计算配置随模型包保留。</small>
        </fieldset>
        <fieldset :disabled="busy">
          <legend>发布位置</legend>
          <div class="choices">
            <label v-for="k in availablePlaces" :key="k"><input type="checkbox" :checked="form.presentation.placements.includes(k)" @change="togglePlace(k)" />{{ placementNames[k] }}</label>
            <label v-if="form.algorithm !== 'simulate'"><input type="checkbox" v-model="form.allowCopilot" />允许全局助手调用</label>
          </div>
          <div class="row"><label>排序<input class="number" type="number" min="0" max="999" v-model.number="form.presentation.order" /></label><small>数字越小越靠前。工具栏显示前两个模板，其余放入「更多分析」。</small></div>
        </fieldset>
        <div v-if="preview" class="preview" role="status">
          <strong>试运行结果 · {{ preview.graph.nodes.length }} 个对象，{{ preview.graph.edges.length }} 条关系{{ preview.truncated ? '（已截断）' : '' }}</strong>
          <p v-if="preview.simulation">受影响对象 {{ preview.simulation.impactedCount }} 个</p>
          <p v-else-if="preview.penetration">找到 {{ preview.penetration.holders.length }} 个来源</p>
          <p v-else>找到 {{ preview.cycles.length }} 个闭环</p>
          <div v-for="h in preview.penetration?.holders.slice(0, 5)" :key="h.holderId">{{ h.holderLabel }} · {{ formatBps(h.totalBps) }}</div>
          <div v-for="(c, i) in preview.cycles.slice(0, 5)" :key="i">{{ c.summary }}</div>
          <p v-for="w in preview.warnings" :key="w">{{ w }}</p>
        </div>
      </main>
      <footer>
        <select v-if="form.algorithm !== 'cycles'" aria-label="试运行目标" v-model="target">
          <option value="">选择试运行对象</option><option v-for="n in candidates" :key="n.id" :value="n.id">{{ n.label }} · {{ n.id }}</option>
        </select>
        <button :disabled="busy" @click="test">试运行</button>
        <span class="spacer"></span>
        <button :disabled="busy" @click="back">取消</button>
        <button class="primary" :disabled="busy" @click="save(form, creating ? 'create' : 'update')">保存草稿</button>
      </footer>
    </template>
    <OntologyPublishModal v-if="draft && publishing" :draft="draft" @close="publishing = false" @published="published" />
  </dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { formatBps, previewGraphTemplate, type GraphNode, type GraphPlacement, type GraphQueryResponse, type GraphReasoningPreset } from '../api/graphReasoning.api'
import { DesignError, downloadOntologyDraft, getOntologyDraft, saveGraphTemplate, type OntologyDraft, type PublishOntologyResponse } from '../api/ontologyDesign.api'
import { algorithmNames, appliesTo, defaultHops, placementNames, placements, type AnalysisAlgorithm } from '../composables/graphTemplates'
import OntologyPublishModal from './OntologyPublishModal.vue'

const props = defineProps<{ nodes: GraphNode[] }>()
const emit = defineEmits<{ close: []; published: [version: string] }>()
type Editor = GraphReasoningPreset & Required<Pick<GraphReasoningPreset, 'presentation' | 'labels' | 'relations' | 'lockedParameters' | 'targetTypes'>>
const modal = ref<HTMLDialogElement>()
const draft = ref<OntologyDraft>()
const form = ref<Editor>()
const creating = ref(false)
const editKey = ref(0)
const publishing = ref(false)
const busy = ref(false)
const conflict = ref(false)
const error = ref('')
const target = ref('')
const preview = ref<GraphQueryResponse>()
const items = computed(() => [...(draft.value?.graph_templates ?? [])].sort((a,b) => (a.presentation?.order ?? 0) - (b.presentation?.order ?? 0)))
const changed = (item: GraphReasoningPreset) => draft.value?.changed_templates?.includes(item.id)
const isTrace = computed(() => form.value?.algorithm === 'penetrate')
const hops = computed(() => isTrace.value ? [2, 3, 4, 5] : form.value?.algorithm === 'cycles' ? [3, 4, 5, 6] : [1, 2, 3, 4])
const availablePlaces = computed<GraphPlacement[]>(() => form.value?.algorithm === 'simulate'
  ? ['scenario', 'more'] : ['toolbar', 'more', 'object_menu', 'inspector', 'subgraph'])
const threshold = computed({
  get: () => (form.value?.thresholdBps ?? 5000) / 100,
  set: (value: number) => { if (form.value) form.value.thresholdBps = Math.round(Number(value) * 100) }
})
const candidates = computed(() => props.nodes.filter(n => form.value && appliesTo(form.value, n.entityType)))
const selectedRelations = computed(() => draft.value?.relations.filter(r => form.value?.relations.includes(r.key)) ?? [])
const fields = computed(() => {
  const matches = new Map<string, string>()
  for (const rel of selectedRelations.value) {
    for (const f of rel.relation_properties ?? []) {
      if ([isTrace.value ? 'rate_bps' : 'money_fen', 'int', 'int64', 'integer'].includes(f.type)) {
        matches.set(f.name, f.description || f.name)
      }
    }
  }
  return [...matches].map(([key, label]) => ({ key, label }))
})
const measurement = computed({
  get: () => (isTrace.value ? form.value?.weightFields : form.value?.amountFields) ?? [],
  set: (value: string[]) => {
    if (!form.value) return
    if (isTrace.value) form.value.weightFields = value
    else form.value.amountFields = value
  }
})
function syncFields() {
  measurement.value = measurement.value.filter(k => fields.value.some(f => f.key === k))
  if (form.value?.cycleRelation && !form.value.relations.includes(form.value.cycleRelation)) form.value.cycleRelation = ''
}
function togglePlace(key: GraphPlacement) {
  if (!form.value) return
  const current = form.value.presentation.placements
  const other = key === 'toolbar' ? 'more' : key === 'more' ? 'toolbar' : ''
  form.value.presentation.placements = current.includes(key) ? current.filter(k => k !== key) : [...current.filter(k => k !== other), key]
}

async function perform(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  conflict.value = false
  try { await fn() }
  catch (e) {
    error.value = e instanceof Error ? e.message : '操作失败，请重试'
    conflict.value = e instanceof DesignError && e.status === 409
  } finally { busy.value = false }
}
function load() {
  return perform(async () => {
    const doc = await getOntologyDraft()
    if (!Array.isArray(doc.graph_templates)) throw new Error('当前服务不支持管理分析模板，请更新服务。')
    draft.value = doc
    form.value = undefined
  })
}
function edit(item: GraphReasoningPreset, copy = false) {
  creating.value = copy
  error.value = ''
  editKey.value++
  const p: GraphReasoningPreset = JSON.parse(JSON.stringify(item))
  form.value = {
    ...p, allowCopilot: copy ? false : p.allowCopilot, id: copy ? '' : p.id, label: copy ? p.label + '副本' : p.label,
    disabled: copy ? false : p.disabled, labels: p.labels ?? {}, targetTypes: p.targetTypes ?? [],
    relations: p.relations ?? p.variants?.[0]?.relations ?? [], lockedParameters: p.lockedParameters ?? [],
    direction: p.direction ?? (p.algorithm === 'penetrate' ? 'inbound' : 'outbound'),
    maxHops: defaultHops(p), presentation: { placements: copy ? ['more'] : placements(p), order: p.presentation?.order ?? 0 }
  }
  if (p.algorithm === 'penetrate') form.value.relationMode ||= 'all'
  target.value = candidates.value[0]?.id ?? ''
}
function create() {
  edit({ id: '', label: '', algorithm: 'cycles' }, true)
  form.value!.label = ''
}
function setAlgorithm(algorithm: AnalysisAlgorithm) {
  if (!form.value) return
  const { id, label, description } = form.value
  edit({ id, label, description, algorithm }, true)
  Object.assign(form.value, { id, label, presentation: { placements: [algorithm === 'simulate' ? 'scenario' : 'more'], order: 0 } })
}
function useVariant(v: { label: string; relations?: string[] }) {
  edit({ id: '', label: v.label, algorithm: 'cycles', relations: v.relations, direction: form.value?.direction, maxHops: form.value?.maxHops }, true)
  form.value!.label = v.label
}
function validate(p: GraphReasoningPreset) {
  if (!p.label || !/^[a-zA-Z_][a-zA-Z0-9_]{0,127}$/.test(p.id)) throw new Error('请填写名称和标识。标识可用字母、数字和下划线，不能以数字开头。')
  if (!p.relations?.length && (!p.variants?.length || p.presentation)) throw new Error('请至少选择一种分析关系。')
  if (p.algorithm === 'penetrate' && !p.weightFields?.length) throw new Error('请选择计算比例的字段。')
  if (p.algorithm === 'penetrate' && p.thresholdBps !== undefined && (p.thresholdBps < 100 || p.thresholdBps > 10000)) throw new Error('认定阈值应在 1% 到 100% 之间。')
  if (!Number.isInteger(p.presentation?.order ?? 0) || (p.presentation?.order ?? 0) < 0 || (p.presentation?.order ?? 0) > 999) throw new Error('请填写 0 至 999 之间的排序整数。')
  if (!placements(p).length) throw new Error('请至少选择一个展示位置。')
}
function save(item: GraphReasoningPreset, action: 'create' | 'update' | 'delete') {
  return perform(async () => {
    if (!item.disabled && action !== 'delete') validate(item)
    draft.value = await saveGraphTemplate(draft.value!, item, action)
    form.value = undefined
  })
}
function discard(item: GraphReasoningPreset) {
  if (window.confirm('确定删除未发布的模板「' + item.label + '」？')) void save(item, 'delete')
}
function test() {
  return perform(async () => {
    const p = form.value!
    validate(p)
    if (p.algorithm !== 'cycles' && !target.value) throw new Error('请先在画布中添加适用对象并选择试运行目标。')
    preview.value = await previewGraphTemplate(p, target.value)
    await nextTick()
    modal.value?.querySelector('.preview')?.scrollIntoView({ block: 'nearest' })
  })
}
function download() {
  return perform(async () => { await downloadOntologyDraft(draft.value!) })
}
function published(next: PublishOntologyResponse) {
  publishing.value = false
  emit('published', next.version)
}
function back() {
  if (busy.value || publishing.value) return
  if (form.value) {
    form.value = undefined
    error.value = ''
  } else close()
}
function close() {
  if (!busy.value && !publishing.value) emit('close')
}
watch([form, target], () => { preview.value = undefined }, { deep: true })
watch(candidates, list => { if (!list.some(n => n.id === target.value)) target.value = list[0]?.id ?? '' })
onMounted(() => { modal.value?.showModal(); void load() })
</script>

<style scoped lang="scss">
.manager {
  width: min(940px, calc(100vw - 36px)); max-width: none;
  max-height: min(86dvh, 850px); margin: auto; padding: 0;
  border: 1px solid var(--gr-border-strong); border-radius: 12px;
  color: var(--gr-ink); background: var(--gr-surface); font: inherit;
  box-shadow: 0 20px 60px #0f224233;
  &[open] { display: flex; flex-direction: column; }
  &::backdrop { background: #101d354d; }
  * { box-sizing: border-box; }
  main { padding: 0 22px; overflow: auto; overscroll-behavior: contain; }
  header, footer, .row, .choices, .actions { display: flex; align-items: center; gap: 10px; }
  header, footer { padding: 15px 22px; flex-wrap: wrap; }
  header { border-bottom: 1px solid var(--gr-border); }
  footer { border-top: 1px solid var(--gr-border); background: var(--gr-bg); }
  header div, footer small, .spacer { flex: 1; }
  h2 { margin: 0 0 4px; font-size: 17px; }
  small { display: block; font-size: 12px; color: var(--gr-faint); }
  button, select, input:not([type=checkbox]) {
    font: inherit; color: inherit; background: var(--gr-surface);
    border: 1px solid var(--gr-border-strong); border-radius: 6px;
    min-height: 32px; padding: 5px 10px; min-width: 0;
  }
  input::placeholder { color: var(--gr-faint); }
  input[type=checkbox] { margin: 0; accent-color: var(--gr-primary); }
  input.number { width: 76px; }
  button, select { cursor: pointer; }
  button:hover:not(:disabled) { border-color: var(--gr-primary); color: var(--gr-primary-deep); }
  button.primary { background: var(--gr-primary); border-color: transparent; color: white; font-weight: 600; }
  button.primary:hover:not(:disabled) { background: var(--gr-primary-deep); color: #fff; }
  button.close { border: 0; font-size: 21px; padding: 0 6px; color: var(--gr-faint); }
  :disabled { opacity: 0.62; cursor: default; }
  table { width: 100%; border-collapse: collapse; font-size: 13px; }
  th, td { padding: 15px 8px; text-align: left; border-bottom: 1px solid var(--gr-border); }
  td small { margin-top: 4px; font-family: var(--gr-mono); }
  th { font-size: 12px; font-weight: 500; color: var(--gr-faint); }
  th:last-child { width: 150px; }
  tr:last-child td { border: none; }
  td:nth-child(2), td:nth-child(5), .actions { white-space: nowrap; }
  .actions button, .row button { border: none; color: var(--gr-primary); background: transparent; padding: 0 2px; }
  .actions button:hover, .row button:hover { text-decoration: underline; }
  .live, .pending, .offline { padding: 3px 6px; border-radius: 4px; font-size: 12px; }
  .live { color: var(--gr-emerald); background: var(--gr-emerald-tint); }
  .pending { color: var(--gr-amber-ink); background: var(--gr-amber-tint); }
  .offline { background: var(--gr-surface-low); color: var(--gr-faint); }
  fieldset { min-width: 0; border: none; padding: 0 0 17px; margin: 16px 0 0; }
  fieldset:not(:last-of-type) { border-bottom: 1px solid var(--gr-border); }
  legend { padding: 0; font-size: 14px; font-weight: 650; }
  label { display: flex; gap: 6px; min-width: 0; font-size: 13px; color: var(--gr-muted); }
  .columns { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; }
  .columns label, fieldset > label { flex-direction: column; margin-top: 10px; }
  .choices, .row { flex-wrap: wrap; margin: 10px 0 0; gap: 10px 18px; }
  .choices label, .row label { align-items: center; cursor: pointer; }
  .choices { padding: 12px; background: var(--gr-bg); border-radius: 6px; }
  .choices label:has(:checked) { color: var(--gr-primary-deep); }
  .error, .preview { padding: 10px 14px; line-height: 1.65; overflow-wrap: anywhere; }
  .error { background: var(--gr-danger-tint); color: var(--gr-danger); }
  .preview { margin: 0 0 16px; background: var(--gr-primary-tint); border-radius: 6px; }
  .preview p { margin: 2px 0; }
  @media (max-width: 680px) {
    & { width: calc(100vw - 12px); max-height: 94dvh; }
    .columns { grid-template-columns: 1fr; gap: 0; }
    header, footer { padding: 10px; }
    main { padding: 0 10px; }
    footer small, footer select { flex-basis: 100%; }
    table, tbody, td { display: block; }
    tr { display: grid; grid-template-columns: 1fr auto; border-bottom: 1px solid var(--gr-border); padding: 10px 0; }
    td { border: none; padding: 5px; }
    .actions { flex-wrap: wrap; }
    thead { display: none; }
  }
}
</style>
