<template>
  <section class="join" aria-label="关联表映射">
    <div v-if="canGenerate" class="generate">
      <button type="button" :disabled="generating || !!created" @click="generate">{{ generating ? '正在生成…' : created ? '空表已生成' : '生成空关联表' }}</button>
      <p>按两端主键在数据目录建表。取消草稿仍会保留该表。</p>
    </div>
    <p v-else-if="draft?.can_generate_join_table && requiredColumns?.length">此关系还需要 {{ requiredColumns.join('、') }} 列，请选择包含这些列的数据集。</p>
    <p v-if="failure" role="alert" class="issue">{{ failure }}</p>
    <div class="dataset">
      <label v-if="catalog.length && !manual">关联表数据集
        <select v-model="dataset" required>
          <option disabled value="">选择已解析的数据集</option>
          <option v-if="dataset && !listed" :value="dataset">{{ dataset }} · 目录外</option>
          <option v-for="item in catalog" :key="item.id" :value="item.id">{{ item.name }} · {{ item.id }}</option>
        </select>
      </label>
      <label v-else>数据集 ID
        <input v-model.trim="dataset" required maxlength="128" placeholder="例如，dataset-guarantees" />
      </label>
      <button v-if="catalog.length" type="button" @click="manual = !manual">{{ manual ? '从目录选择' : '手动输入' }}</button>
    </div>
    <p v-if="notice">{{ notice }}</p>
    <div class="endpoints">
      <label v-for="endpoint in endpoints" :key="endpoint.field">
        {{ endpoint.name }}列{{ endpoint.entity ? ' · ' + (endpoint.entity.label || endpoint.entity.key) + ' (' + endpoint.entity.primary_keys.join(' + ') + ')' : '' }}
        <select v-if="fields.length" v-model="endpoint.column.value" required>
          <option value="" disabled>选择列</option>
          <option v-if="endpoint.column.value && !fields.includes(endpoint.column.value)" :value="endpoint.column.value">
            {{ endpoint.column.value }} · 缺少此列
          </option>
          <option v-for="field in fields" :key="field" :value="field">{{ field }}</option>
        </select>
        <input v-else v-model.trim="endpoint.column.value" required maxlength="128"
          :list="columnList" :placeholder="endpoint.example" />
      </label>
      <datalist :id="columnList"><option v-for="name in pasted.columns" :key="name" :value="name" /></datalist>
    </div>
    <p v-if="!source || !target">联合类型使用规范实体 ID。请先解析业务编号，再选择两端的 ID 列。</p>
    <p v-else>每行关联一对主键。两列的类型需分别与起点和终点主键一致。</p>
    <p v-if="sourceField && targetField && validation" class="issue" role="alert">{{ validation }}</p>
    <div class="heading">
      <strong>{{ pasting ? '粘贴样本' : '数据集样本' }}</strong>
      <button type="button" :aria-expanded="pasting" @click="pasting = !pasting">
        {{ pasting ? '返回数据集样本' : '粘贴样本' }}
      </button>
    </div>
    <template v-if="pasting">
      <p>首行填列名，用制表符或逗号分隔，最多 200 行。仅在本机检查，不随草稿保存。</p>
      <textarea v-model="sample" rows="4" aria-label="粘贴关联表样本" spellcheck="false" :placeholder="example" />
      <p v-if="pasted.error" class="issue" role="alert">{{ pasted.error }}</p>
    </template>
    <p v-else-if="reading" role="status">正在读取列名和样本…</p>
    <p v-else-if="!rows.length">{{ detail?.row_count === 0 ? '0 行。保存映射不会产生关系记录。' : detail ? '数据集没有返回样本行。' : '可粘贴样本检查，不会保存到目录。' }}</p>
    <p v-if="rows.length && !preview">{{ previewHint }}</p>
    <template v-if="preview">
      <div class="summary" role="status">
        <span>样本 {{ rows.length }} 行</span>
        <span :class="{ issue: preview.incomplete }">缺键 {{ preview.incomplete }} 行</span>
        <span :class="{ issue: preview.duplicates }">重复 {{ preview.duplicates }} 行</span>
        <span v-if="identityProps.length">同对不同身份 {{ preview.multiplePairs }} 对</span>
        <button v-if="preview.incomplete || preview.duplicates" type="button" :aria-pressed="onlyIssues" @click="onlyIssues = !onlyIssues">仅看问题行</button>
      </div>
      <p v-if="identityProps.length">按同名列 {{ identityProps.join('、') }} 区分关系，仅作样本推算。</p>
      <p v-else>未设区分属性，同一对起点和终点按一条关系计算。</p>
      <div :key="rowPage.offset" class="scroll" tabindex="0" role="region" aria-label="样本逐行检查">
        <table>
          <thead><tr>
            <th scope="col">{{ pasting ? '行号' : '序号' }}</th>
            <th scope="col">起点</th><th scope="col">终点</th>
            <th v-if="identityProps.length" scope="col">区分属性</th>
            <th scope="col">检查结果</th>
          </tr></thead>
          <tbody>
            <tr v-for="row in rowPage.items" :key="row.line">
              <th scope="row">{{ row.line }}</th>
              <td>{{ row.from || '—' }}</td><td>{{ row.to || '—' }}</td>
              <td v-if="identityProps.length">{{ row.identity.map(v => v || '—').join(' / ') }}</td>
              <td v-if="row.missing.length" class="issue">缺少 {{ row.missing.join('、') }}</td>
              <td v-else-if="row.duplicateOf" class="issue">与第 {{ row.duplicateOf }} 行重复</td>
              <td v-else>{{ row.multi ? '同对不同身份' : '键完整' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <ListPagination v-bind="rowPage.controls" label="样本检查分页" count-suffix="行" />
      <details v-if="preview.pairs">
        <summary>双向去重 · {{ preview.pairs }} 对端点，{{ preview.relations }} 条候选关系</summary>
        <div class="directions">
          <button type="button" :aria-pressed="!reverse" @click="reverse = false">正向 · {{ preview.forward.size }} 个起点</button>
          <button type="button" :aria-pressed="reverse" @click="reverse = true">反向 · {{ preview.reverse.size }} 个终点</button>
        </div>
        <div :key="String(reverse) + neighborPage.offset" class="scroll" tabindex="0" role="region" aria-label="去重后的关联对象">
          <p v-for="[id, neighbors] in neighborPage.items" :key="id">
            <b>{{ id }}</b> → {{ [...neighbors].join('、') }}（{{ neighbors.size }}）
          </p>
        </div>
        <ListPagination v-bind="neighborPage.controls" label="关联对象分页" />
      </details>
      <p>仅统计键完整的样本。未核验实体是否存在或类型是否匹配，保存草稿不会写入业务关系。</p>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, useId, watch } from 'vue'
import { getFactoryDataset, listFactoryDatasets, type FactoryDatasetCatalogItem, type FactoryDatasetDetail } from '../api/factoryWorkspace.api'
import { generateJoinTable, type DesignEntity, type OntologyDraft, type RelationMapping } from '../api/ontologyDesign.api'
import { useLocalList } from '../composables/useLocalList'
import ListPagination from './ListPagination.vue'
import { datasetID, inspectJoinRows, parseJoinSample, validateJoinMapping } from '../view-model/relationJoin'

const props = defineProps<{ source?: DesignEntity; target?: DesignEntity; identityProps: string[]
  draft?: OntologyDraft; requiredColumns?: string[] }>()
const emit = defineEmits<{ generating: [busy: boolean] }>()
const generating = ref(false)
const failure = ref('')
const created = ref('')
const canGenerate = computed(() => props.draft?.can_write && props.draft.can_generate_join_table &&
  props.source?.primary_keys.length === 1 && props.target?.primary_keys.length === 1 && !props.requiredColumns?.length)
async function generate() {
  if (!canGenerate.value || generating.value || created.value || !props.draft || !props.source || !props.target) return
  failure.value = ''
  generating.value = true
  emit('generating', true)
  try {
    const result = await generateJoinTable(props.draft, props.source.key, props.target.key)
    if (result.mode !== 'join_table' || !result.dataset) throw new Error('未收到关联表映射，请检查数据目录。')
    created.value = result.dataset
    mapping.value = result
    sample.value = ''
    pasting.value = manual.value = false
    await reloadCatalog()
  } catch (e) {
    failure.value = e instanceof Error ? e.message : '无法生成关联表。'
  } finally {
    generating.value = false
    emit('generating', false)
  }
}
const mapping = defineModel<RelationMapping>({ required: true })
const catalog = ref<FactoryDatasetCatalogItem[]>([])
const detail = ref<FactoryDatasetDetail>()
const manual = ref(false)
const reading = ref(false)
const catalogNote = ref('正在读取数据集目录…')
const detailNote = ref('')
const notice = computed(() => detailNote.value || catalogNote.value)
const columnList = useId()
const pasting = ref(false)
const sample = ref('')
const dataset = computed({
  get: () => mapping.value.dataset ?? '',
  set(id: string) {
    if (id === dataset.value) return
    if (dataset.value && listed.value) {
      mapping.value = { mode: 'join_table', dataset: id }
      sample.value = ''
      pasting.value = false
    } else {
      // Keep locally supplied columns and pasted rows while typing an ID.
      mapping.value = { ...mapping.value, dataset: id }
    }
  }
})
const listed = computed(() => catalog.value.some(item => item.id === dataset.value))

function column(key: 'source_field' | 'target_field') {
  return computed({
    get: () => mapping.value[key] ?? '',
    set(value: string) { mapping.value = { ...mapping.value, [key]: value } }
  })
}
const sourceField = column('source_field')
const targetField = column('target_field')
const endpoints = computed(() => [
  { name: '起点', field: 'source_field', entity: props.source, column: sourceField, example: 'from_entity_id' },
  { name: '终点', field: 'target_field', entity: props.target, column: targetField, example: 'to_entity_id' }
])

let request = 0
onMounted(reloadCatalog)
async function reloadCatalog() {
  const id = ++request
  const { data } = await listFactoryDatasets()
  if (id !== request) return
  if (dataset.value && !data?.items?.some(item => item.id === dataset.value)) manual.value = true
  catalog.value = data?.items ?? []
  catalogNote.value = !data ? '目录不可用，可手动填写数据集 ID 和列名。'
    : !catalog.value.length ? '目录中暂无可选数据集。'
    : data.total > catalog.value.length ? '目录仅显示前 200 项，其余可手动填写 ID。' : ''
}

// Only look up a selected catalog entry or a saved ID. Never request each
// keystroke of a manually entered identifier, or reuse a late response.
watch(dataset, async (id, previous, onCleanup) => {
  detail.value = undefined
  detailNote.value = ''
  reading.value = false
  if (!datasetID.test(id) || (previous !== undefined && id !== created.value && !listed.value)) return
  let current = true
  onCleanup(() => { current = false })
  reading.value = true
  const { data } = await getFactoryDataset(id)
  if (!current) return
  reading.value = false
  if (data?.id === id) detail.value = data
  else detailNote.value = '未能读取数据集详情，请手动填写列名。'
}, { immediate: true })

const fields = computed(() => detail.value?.schema?.fields?.map(field => field.name) ?? [])
const validation = computed(() => {
  if (reading.value || generating.value) return '正在读取关联表…'
  const invalid = validateJoinMapping(mapping.value, fields.value)
  if (invalid || !fields.value.length) return invalid
  const missing = props.requiredColumns?.filter(key => !fields.value.includes(key))
  return missing?.length ? '数据集缺少必填列 ' + missing.join('、') : ''
})
defineExpose({ validate: () => validation.value })

const pasted = computed(() => parseJoinSample(sample.value))
const rows = computed(() => pasting.value ? pasted.value.rows
  : (detail.value?.rows ?? []).map((values, i) => ({ line: i + 1, values })))
const example = computed(() => [
  [sourceField.value || 'from_id', targetField.value || 'to_id', ...props.identityProps].join(','),
  ['ent_01', 'ent_02', ...props.identityProps.map(() => 'A')].join(',')
].join('\n'))
const previewHint = computed(() => {
  if (validation.value) return '请先完成关联表映射。'
  if (!pasting.value) return ''
  const absent = [sourceField.value, targetField.value].filter(name => !pasted.value.columns.includes(name))
  return absent.length ? '样本缺少列「' + absent.join('、') + '」。' : ''
})
const preview = computed(() => !rows.value.length || previewHint.value ? null
  : inspectJoinRows(rows.value, sourceField.value, targetField.value, props.identityProps))
const onlyIssues = ref(false)
const reverse = ref(false)
watch(preview, () => { onlyIssues.value = false })
const rowPage = useLocalList(() => {
  const checked = preview.value?.rows ?? []
  return onlyIssues.value ? checked.filter(row => row.missing.length || row.duplicateOf) : checked
}, () => [preview.value, onlyIssues.value])
const neighborPage = useLocalList(() => {
  const group = reverse.value ? preview.value?.reverse : preview.value?.forward
  return group ? [...group] : []
}, () => [preview.value, reverse.value])
</script>

<style scoped>
.generate { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
.generate button:disabled { color: var(--muted); cursor: default; }
.join { display: grid; gap: 8px; font-size: 13px; line-height: 1.5; min-width: 0; grid-template-columns: minmax(0, 1fr); overflow-wrap: anywhere; }
.dataset, .heading, .summary { display: flex; align-items: center; justify-content: space-between; gap: 6px 12px; }
.dataset { align-items: end; }
.endpoints, .directions { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px; }
label { display: grid; flex: 1; min-width: 0; gap: 5px; font-weight: 550; align-content: end; }
input, select, textarea, button { border: 1px solid var(--line); border-radius: 7px; background: var(--panel); color: inherit; font: inherit; font-weight: 400; padding: 7px 10px; }
input, select, textarea { width: 100%; min-width: 0; box-sizing: border-box; }
button, select, summary { cursor: pointer; }
button, summary { color: var(--blue); }
textarea { resize: vertical; font: 12px/1.6 ui-monospace, monospace; }
:focus-visible { outline: 2px solid var(--blue); outline-offset: 1px; }
p { margin: 0; color: var(--muted); font-size: 12px; }
.heading { padding-top: 8px; border-top: 1px solid var(--line); }
.heading button { border: none; padding: 2px 0; }
.summary { flex-wrap: wrap; justify-content: start; font-variant-numeric: tabular-nums; }
.issue { color: var(--danger); }
.scroll { max-height: 180px; overflow: auto; border: 1px solid var(--line); border-radius: 6px; }
table { width: 100%; table-layout: fixed; border-collapse: collapse; font-size: 12px; text-align: left; }
th, td { text-align: left; padding: 5px 7px; font-weight: 400; vertical-align: top; }
tr + tr { border-top: 1px solid var(--line); }
thead th { position: sticky; top: 0; color: var(--muted); background: var(--paper-2); }
th:first-child { width: 46px; }
.directions { margin: 8px 0; }
.summary button, .directions button { font-size: 12px; padding: 3px 8px; }
.summary button { margin-left: auto; }
button[aria-pressed="true"] { border-color: currentColor; background: var(--accent-soft); }
.scroll p { padding: 4px 8px; }
.scroll b { color: var(--ink); }
@media (max-width: 540px) {
  .endpoints { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  th, td { padding: 5px 4px; }
  th:first-child { width: 36px; }
}
</style>
