<template>
  <dialog ref="dialog" aria-labelledby="create-object" @cancel.prevent="close">
    <form :aria-busy="busy" @submit.prevent="submit">
      <header>
        <svg width="23" height="23" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 2 3 7v10l9 5 9-5V7zM3 7l9 5 9-5M12 12v10M7.5 4.5l9 5"/></svg>
        <h2 id="create-object">新建对象类型</h2>
        <small>共享草稿 · 修订 {{ draft.revision }}</small>
        <button class="close" type="button" :disabled="busy" aria-label="关闭" @click="close">×</button>
      </header>
      <ol aria-label="创建步骤">
        <li v-for="(name, i) in steps" :key="name" :class="{ done:i < step }" :aria-current="i === step ? 'step' : undefined">
          <b>{{ i < step ? '✓' : i + 1 }}</b>{{ name }}
        </li>
      </ol>
      <main>
        <h3 ref="heading" tabindex="-1">{{ ['实例从哪里来？', '一条记录代表什么？', source ? '将来源列映射到对象属性' : '定义属性与业务身份', '检查对象的展示效果'][step] }}</h3>
        <template v-if="step === 0">
          <p>选择数据来生成属性和预览实例，也可以先定义对象，稍后接入数据。</p>
          <div class="choices">
            <button v-for="m in modes" :key="m.key" type="button" :aria-pressed="mode === m.key" :disabled="busy" @click="mode !== m.key && choose(m.key)">
              <svg viewBox="0 0 24 24" width="21" height="21" aria-hidden="true"><path :d="m.icon" /></svg>
              <span>{{ m.name }}<small>{{ m.hint }}</small></span>
            </button>
          </div>
          <template v-if="mode === 'upload'">
            <label class="file">上传至当前服务器解析，文件小于 10 MB
              <input type="file" accept=".csv,.json" :disabled="busy" @change="upload" />
            </label>
            <p v-if="busy" role="status">正在读取列与样本…</p>
          </template>
          <div v-if="mode === 'manual'" class="explain">
            <strong>先确定对象的身份</strong>
            <p>适合尚未建立台账的业务。下一步定义业务边界，再指定主键和标题属性。需要录入实例时，另行配置数据接入或业务动作。</p>
          </div>
          <template v-else-if="mapped.length">
            <div class="row">
              <strong>{{ mode === 'example' ? '押品租约台账 · 合成示例' : fileName }}</strong>
              <small>{{ total }} 条记录 · {{ mapped.length }} 列</small>
            </div>
            <div class="scroll">
              <table aria-label="来源样本">
                <thead><tr><th v-for="(c, i) in mapped" :key="i">{{ c.source_column }}</th></tr></thead>
                <tbody><tr v-for="(r, n) in records.slice(0,3)" :key="n">
                  <td v-for="(c, i) in mapped" :key="i">{{ valueAt(r, c) || '—' }}</td>
                </tr></tbody>
              </table>
            </div>
            <label class="source">逻辑来源标识
              <input v-model.trim="source" aria-label="逻辑来源标识" maxlength="128" />
            </label>
            <p>仅保存来源标识和列映射。样本不会写入本体或注册为数据集。</p>
          </template>
        </template>
        <template v-else-if="step === 1">
          <p>让业务人员能识别这个对象。类型标识用于 API 和关系引用，保存后固定。</p>
          <div class="pair">
            <label>对象名称<input v-model.trim="label" aria-label="对象名称" maxlength="256" placeholder="例如，设备" /></label>
            <label>类型标识<input v-model.trim="key" aria-label="类型标识" maxlength="128" placeholder="Equipment" />
              <small>使用字母、数字和下划线，不能以数字开头。</small>
            </label>
          </div>
          <label>业务说明（选填）<textarea v-model.trim="description" aria-label="业务说明" maxlength="8192" rows="3" placeholder="说明每个实例代表的业务单位，如何识别，以及何时发生变化。" /></label>
          <div class="explain">
            <strong>什么时候需要独立对象？</strong>
            <p>每台设备有独立编号，需要单独检索和关联负责人，适合建成对象。安装地址只描述设备的位置时，可用结构体保存城市、街道和门牌号。</p>
          </div>
        </template>
        <template v-else-if="step === 2">
          <p>{{ label }} · {{ selected.length }} 个已选属性。主键用于区分实例，标题属性决定列表和检索结果中的显示名称。</p>
          <div class="pair">
            <label>主键<select v-model="primary" aria-label="主键" :aria-invalid="!!keyIssue">
              <option value="" disabled>选择唯一标识</option>
              <option v-for="(c,i) in pkOptions" :key="i" :value="c.key">{{ c.label }} · {{ c.key }}</option>
            </select></label>
            <label>标题属性<select v-model="title" aria-label="标题属性">
              <option value="" disabled>选择展示名称</option>
              <option v-for="(c,i) in titleOptions" :key="i" :value="c.key">{{ c.label }} · {{ c.key }}</option>
            </select></label>
          </div>
          <div class="scroll fields">
            <table class="mapping" aria-label="属性映射">
              <thead><tr><th>选用</th><th v-if="source">来源列</th><th>属性名称</th><th>属性标识</th><th>类型</th><th>必填</th></tr></thead>
              <tbody v-for="(c, i) in columns" :key="i">
                <tr>
                  <td data-label="选用"><input v-model="c.include" type="checkbox" :aria-label="'选用 ' + (c.source_column || c.label || i+1)" /></td>
                  <td v-if="source" data-label="来源列">{{ c.source_column || '手动添加' }}</td>
                  <td data-label="属性名称"><input v-model.trim="c.label" :aria-label="'属性名称 ' + (i+1)" :disabled="!c.include" maxlength="256" /></td>
                  <td data-label="属性标识"><input :value="c.key" :aria-label="'属性标识 ' + (i+1)" :disabled="!c.include" maxlength="128" @input="rename(c, ($event.target as HTMLInputElement).value.trim())" /></td>
                  <td data-label="类型">
                    <OntologyPropertyType v-model:type="c.type" v-model:reference="c.struct_ref"
                      :types="types" :structs="c.source_column ? [] : draft.structs" :aria-label="'属性类型 ' + (i+1)" :disabled="!c.include" />
                    <select v-if="isStruct(c) && !(c.type === 'struct' && c.struct_ref === 'Money' && hasMoney)" v-model="c.struct_ref" :aria-label="'引用结构体 ' + (i+1)" :disabled="!c.include">
                      <option :value="undefined" disabled>选择结构体</option>
                      <option v-for="s in draft.structs" :key="s.key" :value="s.key">{{ s.label === s.key ? s.key : s.key + ' · ' + s.label }}</option>
                    </select>
                  </td>
                  <td data-label="必填"><input type="checkbox" :aria-label="'必填 ' + (i+1)" :checked="c === pk || c.required" :disabled="!c.include || c === pk" @change="c.required = !c.required" /></td>
                </tr>
                <tr v-if="c.include && c.type === 'struct' && c.struct_ref" class="struct-row">
                  <td :colspan="source ? 6 : 5">
                    <StructFieldSummary :definition="draft.structs.find(s => s.key === c.struct_ref)" :reference="c.struct_ref" :required="c.required" />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <button class="add" type="button" @click="columns.push(column('', ''))">＋ 添加属性</button>
          <p v-if="records.length && !keyIssue">已检查 {{ records.length }} / {{ total }} 条记录，样本中主键非空且无重复。{{ records.length < total ? '接入前还需检查全量数据。' : '' }}</p>
          <p v-else-if="!records.length">当前没有样本可用于主键检查。接入数据时需要校验唯一性。</p>
        </template>
        <template v-else>
          <p>保存后可在本体管理中添加关系。发布本体并接入实例后，场景视图才能使用新对象。</p>
          <div class="review">
            <section>
              <h4>{{ label }}</h4>
              <code>{{ key }}</code>
              <p>{{ description }}</p>
              <dl>
                <dt>逻辑来源</dt><dd>{{ source || '暂不绑定' }}</dd>
                <dt>主键</dt><dd>{{ pk?.label }} · {{ primary }}</dd>
                <dt>标题属性</dt><dd>{{ display?.label }} · {{ title }}</dd>
                <dt>保存位置</dt><dd>{{ draft.domain }} · 当前租户共享草稿</dd>
              </dl>
            </section>
            <section class="instance">
              <div class="row">
                <small>{{ records.length ? '样本实例预览' : '对象布局预览' }}</small>
                <select v-if="records.length" v-model="previewIndex" aria-label="预览记录">
                  <option v-for="(r, i) in records" :value="i" :key="i">{{ valueAt(r, pk) }}</option>
                </select>
              </div>
              <h4>{{ valueAt(records[previewIndex] || {}, display) || '〔' + display?.label + '〕' }}</h4>
              <code>{{ key }} / {{ valueAt(records[previewIndex] || {}, pk) || primary }}</code>
              <dl><template v-for="c in selected" :key="c.key">
                <dt>{{ c.label }}</dt>
                <dd v-if="c.type === 'struct'">{{ c.struct_ref }} · {{ c.required ? '属性必填' : '属性可选' }}<small v-if="records.length">（未映射）</small></dd>
                <dd v-else>{{ valueAt(records[previewIndex] || {}, c) || (isStruct(c) ? c.struct_ref : records.length ? '—' : c.type) }}</dd>
              </template></dl>
            </section>
          </div>
        </template>
        <OntologyDraftConflict v-if="stale" :draft="draft" :command="{ action: 'create', kind: 'entity', key }"
          :message="error" @reviewed="reviewed" />
      </main>
      <div v-if="(!stale && error) || (check && (step > 0 || fileName))" class="issue" role="alert">{{ (!stale && error) || check }}</div>
      <footer>
        <button type="button" :disabled="busy" @click="close">取消</button>
        <button v-if="step > 0" type="button" :disabled="busy" @click="move(-1)">上一步</button>
        <button v-if="step < 3 || !stale" type="submit" class="primary" :disabled="!!check || busy">{{ step < 3 ? '下一步' : busy ? '正在保存…' : '保存到草稿' }}</button>
      </footer>
    </form>
  </dialog>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { analyzeDatasourceFile } from '../api/businessMap.api'
import StructFieldSummary from './StructFieldSummary.vue'
import OntologyPropertyType from './OntologyPropertyType.vue'
import OntologyDraftConflict from './OntologyDraftConflict.vue'
import { DesignError, saveOntologyDraft, type DesignProperty, type Edit, type OntologyDraft } from '../api/ontologyDesign.api'

const props = defineProps<{ draft: OntologyDraft }>()
const emit = defineEmits<{ close: []; saved: [draft: OntologyDraft, change: Edit]; reviewed: [draft: OntologyDraft] }>()
const dialog = ref<HTMLDialogElement>()
const heading = ref<HTMLElement>()
const steps = ['数据来源', '业务定义', '属性与身份', '预览与保存']
const step = ref(0)
const error = ref('')
const busy = ref(false)
const stale = ref(false)
const sample = props.draft.sample_model && props.draft.domain === 'njcb_corporate_credit_dd'
type Mode = 'example' | 'upload' | 'manual'
type Row = Record<string, string>
type Column = DesignProperty & { include: boolean }
const modes: { key: Mode; name: string; hint: string; icon: string }[] = [
  ...(sample ? [{ key: 'example' as const, name: '尽调样例', hint: '押品租约台账', icon: 'M4 4h16v16H4zM4 10h16M10 10v10' }] : []),
  { key: 'upload', name: '上传文件', hint: '解析 CSV 或 JSON', icon: 'M12 16V3m-5 5 5-5 5 5M4 15v5h16v-5' },
  { key: 'manual', name: '暂不绑定来源', hint: '手动定义属性', icon: 'M12 3 3 8v9l9 5 9-5V8zM3 8l9 5 9-5M12 13v9' }
]
const mode = ref<Mode>(sample ? 'example' : 'manual')
const source = ref('')
const fileName = ref('')
const records = ref<Row[]>([])
const total = ref(0)
const label = ref('')
const key = ref('')
const description = ref('')
const columns = ref<Column[]>([])
const primary = ref('')
const title = ref('')
const types = ['string', 'text', 'int', 'int64', 'decimal', 'float', 'money_fen', 'rate_bps', 'bool', 'date', 'datetime', 'timestamp', 'json']
const hasMoney = computed(() => props.draft.structs.some(s => s.builtin && s.key === 'Money'))
const selected = computed(() => columns.value.filter(c => c.include))
const mapped = computed(() => columns.value.filter(c => c.source_column))
const pkOptions = computed(() => selected.value.filter(c => ['string', 'int'].includes(c.type) && (mode.value === 'manual' || c.source_column)))
const titleOptions = computed(() => selected.value.filter(c => ['string', 'text', 'int'].includes(c.type)))
const pk = computed(() => pkOptions.value.find(c => c.key && c.key === primary.value))
const display = computed(() => titleOptions.value.find(c => c.key && c.key === title.value))
const valid = /^[a-zA-Z_][a-zA-Z0-9_]{0,127}$/
const isStruct = (c: Column) => c.type === 'struct' || c.type === 'struct[]'
const validColumn = /^[\p{L}\p{N}\p{M}_. ()（）%\-]{1,128}$/u

function column(key: string, label: string, source_column?: string, type = 'string'): Column {
  return { key, label, source_column, type, description: '', required: false, include: true }
}
function choose(next: Mode) {
  if (busy.value) return
  mode.value = next
  if (!stale.value) error.value = ''
  fileName.value = label.value = key.value = description.value = source.value = ''
  total.value = 0
  records.value = []
  if (next === 'example') {
    source.value = 'due_diligence_lease_register'
    label.value = '押品租约'
    key.value = 'CollateralLease'
    description.value = '一份独立签署的押品租约。按租约编号跟踪承租人和到期日，同一押品可以先后签订多份租约。'
    columns.value = [
      column('lease_id', '租约编号', '合同编号'),
      column('lease_name', '租约名称', '合同名称'),
      column('asset_no', '押品权证号', '权证编号'),
      column('lessee', '承租人', '承租方'),
      column('expires_on', '到期日', '租赁截止日', 'date')
    ]
    records.value = [
      { 合同编号: 'L-001', 合同名称: '厂房 A · 首期租约', 权证编号: 'DEMO-001', 承租方: '示例承租方甲', 租赁截止日: '2025-12-31' },
      { 合同编号: 'L-002', 合同名称: '厂房 A · 续租协议', 权证编号: 'DEMO-001', 承租方: '示例承租方甲', 租赁截止日: '2028-12-31' },
      { 合同编号: 'L-003', 合同名称: '商铺 B · 门店租约', 权证编号: 'DEMO-002', 承租方: '示例承租方乙', 租赁截止日: '2030-05-31' }
    ]
    total.value = records.value.length
    primary.value = 'lease_id'
    title.value = 'lease_name'
  } else {
    columns.value = next === 'manual' ? [column('id', '业务编号'), column('name', '名称')] : []
    primary.value = 'id'
    title.value = 'name'
  }
}
choose(mode.value)
function suggestKey(value: string, fallback: string) {
  const clean = value.replace(/[^A-Za-z0-9_]+/g, '_').replace(/^_+|_+$/g, '')
  return clean ? (/^\d/.test(clean) ? '_' + clean : clean).slice(0, 128) : fallback
}
async function upload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || busy.value) return
  input.value = ''
  choose('upload')
  if (!/\.(csv|json)$/i.test(file.name) || file.size >= 10 * 1024 * 1024) {
    error.value = '请使用小于 10 MB 的 CSV 或 JSON 文件。'
    return
  }
  busy.value = true
  try {
    const { data, message } = await analyzeDatasourceFile(file)
    if (!data?.fields?.length) {
      error.value = message || '没有找到可映射的列。'
      return
    }
    const names = data.fields.map(f => f.name.trim())
    if (new Set(names).size !== names.length) {
      error.value = '文件包含重复列名，请修正表头后重新上传。'
      return
    }
    const stem = file.name.replace(/\.[^.]+$/, '')
    fileName.value = file.name
    source.value = suggestKey(stem, 'source_data')
    label.value = stem
    key.value = source.value.split('_').map(s => s.charAt(0).toUpperCase() + s.slice(1)).join('')
    records.value = (data.rows ?? []).slice(0, 100)
    total.value = data.row_count
    columns.value = data.fields.map((f, index) => {
      const type = f.type === 'integer' ? 'int' : f.type === 'boolean' ? 'bool' : types.includes(f.type) ? f.type : 'string'
      const isCode = /(?:^|_)(id|code|no)$|编号|编码/i.test(f.name) || /^0\d/.test(f.sample)
      return column(suggestKey(f.name, 'field_' + (index + 1)), f.name, f.name, isCode ? 'string' : type)
    })
    primary.value = (pkOptions.value.find(c => c.source_column === data.suggested_identity_field) ?? pkOptions.value[0])?.key ?? ''
    title.value = titleOptions.value.find(c => /name|title|名称|标题/i.test(c.label))?.key ?? primary.value
  } finally {
    busy.value = false
  }
}
function rename(c: Column, value: string) {
  const old = c.key
  if (old && old === primary.value) primary.value = value
  if (old && old === title.value) title.value = value
  c.key = value
}
function valueAt(row: Row, c?: Column) {
  const name = c?.source_column
  return name && Object.hasOwn(row, name) ? row[name]?.trim() ?? '' : ''
}
const keyIssue = computed(() => {
  if (!pk.value) return '请选择一个稳定的字符串或整数属性作为主键。'
  if (!pk.value.source_column) return ''
  const seen = new Map<string, number>()
  for (const [index, row] of records.value.entries()) {
    let value = valueAt(row, pk.value)
    if (!value) return '第 ' + (index + 1) + ' 条样本的主键为空，请更换主键或修正来源。'
    if (pk.value.type === 'int') {
      if (!/^-?\d+$/.test(value) || !Number.isSafeInteger(Number(value))) return '第 ' + (index + 1) + ' 条样本的主键超出安全整数范围或格式不符，请选择字符串类型。'
      value = String(Number(value))
    }
    const first = seen.get(value)
    if (first !== undefined) return '主键重复。第 ' + first + ' 条和第 ' + (index + 1) + ' 条样本的「' + pk.value.label + '」相同，请更换主键或修正来源。'
    seen.set(value, index + 1)
  }
  return ''
})
const check = computed(() => {
  if (step.value === 0) {
    if (mode.value === 'upload' && !columns.value.length) return '请选择文件。'
    if (mode.value !== 'manual' && !valid.test(source.value)) return '请填写有效的逻辑来源标识。'
  }
  if (step.value === 1) {
    if (!label.value || !valid.test(key.value)) return '请填写对象名称和有效的类型标识。'
    if (props.draft.entities.some(e => e.key === key.value)) return '已有同名类型标识，请更换标识。'
  }
  if (step.value === 2) {
    const ids = new Set<string>()
    for (const c of selected.value) {
      if (isStruct(c) && !c.struct_ref) return '请选择要引用的结构体。'
      if (isStruct(c) && !props.draft.structs.some(s => s.key === c.struct_ref)) return '无法解析结构体引用，请刷新本体。'
      if (!valid.test(c.key) || !c.label) return '每个已选属性都需要名称和有效标识。'
      if (ids.has(c.key)) return '属性标识重复，请为每个属性设置唯一标识。'
      if (c.source_column && !validColumn.test(c.source_column)) return '来源列名含不支持的字符，请取消勾选或修正文件。'
      ids.add(c.key)
    }
    if (keyIssue.value) return keyIssue.value
    if (!display.value) return '请选择标题属性。'
  }
  return ''
})
const previewIndex = ref(0)
function move(delta: number) {
  if (!stale.value) error.value = ''
  step.value += delta
  previewIndex.value = 0
  void nextTick(() => { heading.value?.focus(); heading.value?.scrollIntoView({ block: 'nearest' }) })
}
async function submit() {
  if (busy.value || check.value || !props.draft.can_write) return
  if (step.value < 3) return move(1)
  if (stale.value) return
  const command: Edit = {
    action: 'create', kind: 'entity', key: key.value, label: label.value, description: description.value,
    primary_key: primary.value, primary_display: title.value, data_source: source.value || undefined,
    properties: selected.value.map(c => ({
      key: c.key, label: c.label, type: c.type, source_column: c.source_column,
      struct_ref: isStruct(c) ? c.struct_ref : undefined, required: c.required || c.key === primary.value, description: ''
    }))
  }
  busy.value = true
  try {
    const saved = await saveOntologyDraft(props.draft, command)
    emit('saved', saved, command)
  } catch (e) {
    stale.value = e instanceof DesignError && e.status === 409
    error.value = e instanceof Error ? e.message : '保存失败，请检查草稿后重试。'
  } finally {
    busy.value = false
  }
}
function reviewed(next: OntologyDraft) {
  emit('reviewed', next)
  stale.value = false
  error.value = ''
  // Recheck identity and references against the reviewed definition set.
  if (step.value === 3) move(-1)
}
function close() {
  if (!busy.value && (step.value === 0 || window.confirm('放弃此次对象类型配置？'))) emit('close')
}
onMounted(() => {
  dialog.value?.showModal()
  heading.value?.focus()
})
</script>

<style scoped>
dialog {
  position:fixed; inset:0; margin:auto; padding:0; color:var(--ink); background:var(--panel);
  width:min(920px,96vw); max-width:100vw; max-height:96dvh; border:1px solid var(--line);
  border-radius:12px; box-shadow:0 22px 70px #0a162f35; font-size:14px; line-height:1.55;
}
dialog::backdrop { background:rgb(17 30 50 / 42%); }
* { box-sizing:border-box; min-width:0; }
form { display:flex; flex-direction:column; max-height:94dvh; overflow-wrap:anywhere; }
header, footer, .row, ol, li, button { display:flex; align-items:center; gap:10px; }
header,footer,ol,.issue { flex:none; padding:16px 28px; }
h2,h3,h4,p,ol { margin:0; }
h2 { font-weight:600; font-size:18px; }
svg { fill:none; stroke:currentColor; stroke-width:1.65; stroke-linecap:round; stroke-linejoin:round; color:var(--blue); flex:none; }
.close { margin-left:auto; font-size:22px; line-height:1; padding:5px 9px; border:0; }
ol { list-style:none; padding-block:0; gap:0; border-bottom:1px solid var(--line); }
li { color:var(--muted); font-size:13px; justify-content:center; flex:1; padding:10px 2px 14px; }
li[aria-current] { font-weight:600; color:var(--blue); box-shadow:0 2px var(--blue); }
li b { display:grid; place-items:center; border-radius:50%; background:var(--paper); width:23px; height:23px; font-size:12px; }
li[aria-current] b { background:#2156c2; color:white; }
.done b { color:var(--blue); background:var(--accent-soft); }
main > .conflict { margin-top: 14px; }
main { padding:24px 28px 28px; overflow-y:auto; min-height:min(390px,42dvh); overscroll-behavior:contain; }
h3 { font-size:21px; line-height:1.45; font-weight:600; outline:none; }
small,p,code,dt { color:var(--muted); font-size:13px; font-weight:400; }
code { font-size:12px; }
p { margin-top:6px; }
button, input, select, textarea { font:inherit; color:inherit; border:1px solid var(--line); background:var(--panel); padding:7px 11px; border-radius:6px; font-size:13px; }
button,select,input[type=checkbox] { cursor:pointer; }
button { font-weight:500; justify-content:center; }
button:not(:disabled):hover,button[aria-pressed=true] { color:var(--blue); background:var(--accent-soft); border-color:var(--blue); }
button:disabled,input:disabled,select:disabled { cursor:default; opacity:.52; }
button.primary,button.primary:not(:disabled):hover { background:#2156c2; border-color:#2156c2; color:white; padding-inline:20px; }
button.primary:not(:disabled):hover { background:#1548a6; }
:is(button,input,select,textarea):focus-visible { outline:2px solid var(--blue); outline-offset:2px; }
.choices,.pair,.review { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,204px),1fr)); gap:14px; margin:22px 0; }
.choices button { padding:15px 16px; font-size:15px; text-align:left; gap:13px; justify-content:start; }
.choices small { display:block; margin-top:2px; font-size:12px; }
label { display:grid; font-size:13px; font-weight:550; gap:6px; }
input,select,textarea { font-size:14px; font-weight:400; width:100%; }
input[type=checkbox] { margin:0; padding:0; vertical-align:middle; accent-color:var(--blue); width:16px; height:16px; }
textarea { resize:vertical; }
.file { margin-bottom:16px; }
.source { margin:18px 0 6px; display:flex; align-items:center; gap:14px; flex-wrap:wrap; }
.source input { width:min(100%,330px); }
.scroll { overflow:auto; border:1px solid var(--line); border-radius:7px; max-height:38dvh; margin-top:10px; }
table { border-collapse:separate; border-spacing:0; width:100%; text-align:left; font-size:13px; }
th { background:var(--paper-2); color:var(--muted); font-weight:500; position:sticky; top:0; z-index:1; }
td,th { padding:9px 12px; white-space:nowrap; }
td { border-top:1px solid var(--line); max-width:300px; overflow:hidden; text-overflow:ellipsis; }
.mapping :is(td,th) { padding:7px 9px; }
.mapping :is(td,th):is(:first-child,:last-child) { width:55px; text-align:center; }
.mapping :is(input:not([type=checkbox]),select) { min-width:118px; font-size:13px; padding:6px 8px; }
.mapping input:not([type=checkbox]) { min-width:142px; }
.mapping select + select { display:block; max-width:240px; text-overflow:ellipsis; margin-top:5px; }
.fields:has(.struct-row) { max-height:none; }
.mapping .struct-row td:only-child { width:auto; max-width:none; white-space:normal; border:0; padding-block:0 10px; }
.add { border:0; margin:6px 0; color:var(--blue); padding:5px 0; }
.explain,.instance { border-radius:8px; padding:17px 19px; background:var(--paper-2); }
.explain { margin-top:24px; }
.review { grid-template-columns:minmax(0,4fr) minmax(0,5fr); gap:32px; margin-bottom:0; }
.review section:first-child { padding-top:15px; }
h4 { font-size:18px; font-weight:600; }
.instance h4 { margin-top:14px; }
.instance .row { justify-content:space-between; }
.instance select { width:auto; max-width:55%; font-size:13px; }
dl { display:grid; grid-template-columns:32% 1fr; margin:16px 0 0; font-size:13px; }
dt,dd { padding:8px 0; margin:0; border-top:1px solid var(--line); }
.issue { color:var(--danger); font-size:13px; padding-block:9px; }
footer { border-top:1px solid var(--line); }
footer button:first-child { margin-right:auto; border-color:transparent; }
@media(max-width:680px) {
  .fields { max-height:none; overflow:visible; }
  .mapping, .mapping tbody { display:block; }
  .mapping thead { position:absolute; clip-path:inset(100%); width:1px; height:1px; overflow:hidden; }
  .mapping tr { display:grid; grid-template-columns:1fr 1fr; padding:10px; gap:10px; }
  .mapping tbody + tbody { border-top:1px solid var(--line); }
  .mapping tr.struct-row { display:block; padding-top:0; }
  .mapping tr.struct-row td:only-child { display:block; padding:0; }
  .mapping tr.struct-row td::before { display:none; }
  .mapping tr td[data-label] { display:block; width:auto; padding:0; border:0; text-align:left; }
  .mapping td::before { content:attr(data-label); display:block; font-size:12px; margin-bottom:4px; color:var(--muted); }
  .mapping tr :is(input:not([type=checkbox]),select) { min-width:0; }
  .mapping td[data-label="选用"],.mapping td[data-label="必填"] { grid-row:1; }
  .mapping td:is(:first-child,:last-child)::before { display:inline; margin-right:8px; }
  .mapping td[data-label="来源列"],.mapping td[data-label="类型"] { grid-column:1/-1; }
  header,footer,main,ol,.issue { padding-inline:14px; }
  header small { display:none; }
  li { font-size:12px; flex-direction:column; gap:5px; padding-bottom:8px; }
  .choices,.pair,.review { grid-template-columns:1fr; gap:8px; margin-block:14px; }
  .choices button { padding:9px 12px; }
  .choices button span { display:flex; justify-content:space-between; flex:1; gap:8px; }
  main { padding-block:16px; }
  button,input:not([type=checkbox]),select { min-height:40px; }
}
</style>
