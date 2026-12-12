<template>
  <section class="dataset-page">
    <header class="dataset-head">
      <div><span class="section-eyebrow">DATASETS / IMMUTABLE PROFILES</span><h2>数据集与评测样例</h2><p>数据中心只保存可引用的版本快照；项目和验证中心通过 revision 与 digest 锁定使用版本。</p></div>
      <div class="dataset-head-actions"><button class="refresh-button" type="button" @click="load">↻ 刷新</button><label class="import-button">＋ 导入数据集<input type="file" accept=".csv,.json,.xlsx,.xls" @change="importFile" /></label></div>
    </header>
    <div v-if="error" class="dataset-notice">{{ error }}</div>
    <div class="dataset-layout">
      <section class="dataset-list" aria-label="数据集目录">
        <div class="list-toolbar"><strong>{{ total }} 个数据集</strong><input v-model="query" placeholder="本页名称、数据源或 ID" aria-label="搜索数据集" /></div>
        <p v-if="total > limit || query.trim()" class="search-scope" role="status">
          仅筛选当前页，翻页后继续筛选。<span v-if="query.trim() && !loading">本页匹配 {{ filteredItems.length }} 个。</span>
        </p>
        <button v-for="item in filteredItems" :key="item.id" type="button" :class="['dataset-row', { selected: item.id === selectedId }]" @click="select(item.id)">
          <span class="dataset-kind">{{ kindLabel(item.kind) }}</span><span class="dataset-row-copy"><b>{{ item.name }}</b><small>{{ item.data_source_id }} · {{ item.revision || '未版本化' }}</small></span><span class="dataset-row-meta"><strong>{{ item.row_count.toLocaleString() }}</strong><small>行 · {{ item.evaluation_case_count || 0 }} 个评测</small></span>
        </button>
        <div v-if="!filteredItems.length && !loading && !error" class="dataset-empty">{{ query.trim() ? '当前页没有匹配的数据集。' : '暂无数据集，请先完成数据接入或采集。' }}</div>
        <div v-if="loading" class="dataset-empty">正在读取数据集目录…</div>
        <ListPagination v-model:offset="offset" v-model:limit="limit" :total="total" label="数据集目录分页" count-label="目录共" />
      </section>
      <section class="dataset-detail" aria-label="数据集详情">
        <div v-if="detail" class="detail-body">
          <div class="detail-title"><div><span class="section-eyebrow">PROFILE SNAPSHOT</span><h3>{{ detail.name }}</h3><p>{{ detail.data_source_id }} · {{ detail.kind }} · {{ detail.status }}</p></div><span class="detail-status">{{ detail.revision || '未版本化' }}</span></div>
          <div class="detail-stats"><div><span>记录数</span><b>{{ detail.row_count.toLocaleString() }}</b></div><div><span>字段数</span><b>{{ detail.schema.fields.length }}</b></div><div><span>评测样例</span><b>{{ detail.evaluation_case_count || 0 }} <small>含标准答案</small></b></div><div><span>Digest</span><b :title="detail.digest || '—'">{{ shortDigest(detail.digest) }}</b></div></div>
          <h4>字段与语义绑定</h4>
          <div class="field-table"><div class="field-row field-head"><span>字段</span><span>类型</span><span>业务绑定</span><span>样例</span></div><div v-for="field in fields.items" :key="field.name" class="field-row"><span><b>{{ field.name }}</b><small>{{ field.semantic_tag || '未标注' }}</small></span><span>{{ field.type }}</span><span :class="{ mapped: field.mapped_to }">{{ field.mapped_to || '待绑定' }}</span><span>{{ field.sample || '—' }}</span></div></div>
          <ListPagination v-bind="fields.controls" label="数据集字段分页" />
          <h4 v-if="detail.rows?.length">样例预览（最多 20 行，展示前 5 个字段）</h4>
          <p v-if="detail.evaluation_case_count" class="evaluation-note">已识别 {{ detail.evaluation_case_count }} 条评测样例。包含 <code>expected_status</code> 或 <code>expected</code> 的行才会作为标准答案参与验证；普通业务数据不会被误当成测试案例。</p>
          <div v-if="detail.rows?.length" class="sample-table"><div class="sample-row sample-head"><span v-for="field in detail.schema.fields.slice(0, 5)" :key="field.name">{{ field.name }}</span></div><div v-for="(row, index) in samples.items" :key="samples.offset + index" class="sample-row"><span v-for="field in detail.schema.fields.slice(0, 5)" :key="field.name">{{ row[field.name] || '—' }}</span></div></div>
          <ListPagination v-bind="samples.controls" label="样例预览分页" count-label="样例共" count-suffix="行" />
        </div>
        <div v-else class="detail-empty"><strong>选择一个数据集</strong><span>查看字段、版本、样例和本体绑定状态。</span></div>
      </section>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { getFactoryDataset, importFactoryDataset, listFactoryDatasets, type FactoryDatasetCatalogItem, type FactoryDatasetDetail } from '../api/factoryWorkspace.api'
import { ServiceStateEnum } from '../types'

const items = ref<FactoryDatasetCatalogItem[]>([])
const detail = ref<FactoryDatasetDetail | null>(null)
const selectedId = ref('')
const query = ref('')
const loading = ref(false)
const error = ref('')
const importing = ref(false)
const offset = ref(0)
const limit = ref(20)
const total = ref(0)
const fields = useLocalList(() => detail.value?.schema.fields ?? [], () => selectedId.value)
const samples = useLocalList(() => detail.value?.rows ?? [], () => selectedId.value)
let listRequest = 0
let detailRequest = 0
let importedId = ''
const filteredItems = computed(() => { const token = query.value.trim().toLowerCase(); return items.value.filter(item => !token || `${item.name} ${item.data_source_id} ${item.id}`.toLowerCase().includes(token)) })
function kindLabel(kind: string): string { return ({ table: '表', endpoint: 'API', topic: 'Topic', file: '文件', partition: '批次' } as Record<string, string>)[kind] || kind }
function shortDigest(digest?: string): string { return digest ? digest.slice(0, 12) : '—' }
async function load(): Promise<void> {
  const ticket = ++listRequest
  ++detailRequest
  loading.value = true
  error.value = ''
  items.value = []
  detail.value = null
  const preferred = importedId
  importedId = ''
  const result = await listFactoryDatasets('', { page: Math.floor(offset.value / limit.value) + 1, pageSize: limit.value })
  if (ticket !== listRequest) return
  loading.value = false
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    total.value = 0
    error.value = result.message || '数据集目录暂不可用'
    return
  }
  total.value = result.data.total
  const lastOffset = Math.max(0, Math.ceil(total.value / limit.value) - 1) * limit.value
  if (offset.value > lastOffset) {
    offset.value = lastOffset
    return
  }
  items.value = result.data.items
  if (preferred && !items.value.some(item => item.id === preferred)) {
    await select(preferred)
    return
  }
  const previous = filteredItems.value.find(item => item.id === (preferred || selectedId.value))
  await select(previous?.id || filteredItems.value[0]?.id || '')
}

async function select(id: string): Promise<void> {
  const ticket = ++detailRequest
  selectedId.value = id
  detail.value = null
  if (!id) return
  error.value = ''
  const result = await getFactoryDataset(id)
  if (ticket !== detailRequest) return
  detail.value = result.state === ServiceStateEnum.Ready ? result.data : null
  if (!detail.value) error.value = result.message || '数据集详情暂不可用'
}

async function importFile(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || importing.value) return
  importing.value = true
  error.value = ''
  const result = await importFactoryDataset(file)
  importing.value = false
  input.value = ''
  if (result.state !== ServiceStateEnum.Ready || !result.data) {
    error.value = result.message || '数据集导入失败'
    return
  }
  importedId = result.data.id
  query.value = ''
  if (offset.value) offset.value = 0
  else await load()
}

watch([offset, limit], load, { immediate: true })
watch(query, () => {
  if (!loading.value && !filteredItems.value.some(item => item.id === selectedId.value)) {
    void select(filteredItems.value[0]?.id || '')
  }
})
</script>

<style lang="scss" scoped>
.search-scope { margin: 0; padding: 8px 14px; color: #586474; background: #f8fafc; font-size: 11px; }
.dataset-list, .dataset-detail { min-width: 0; }
.list-toolbar { flex-wrap: wrap; }
.dataset-page { padding: 24px 32px 46px; color: #111827; }.dataset-head { display:flex; justify-content:space-between; gap:18px; align-items:flex-start; margin-bottom:16px; }.dataset-head-actions { display:flex; gap:8px; align-items:center; }.section-eyebrow { color:#2563EB; font-size:10.5px; font-weight:700; letter-spacing:.12em; }.dataset-head h2 { margin:7px 0 6px; font:700 25px/1.15 system-ui,sans-serif; }.dataset-head p { margin:0; color:#6B7280; font-size:11px; line-height:1.6; }.refresh-button,.import-button { padding:8px 12px; border:1px solid #E5E7EB; border-radius:7px; background:#FFFFFF; color:#2563EB; font-size:11px; font-weight:700; cursor:pointer; }.import-button { border-color:#2563EB; background:#2563EB; color:#fff; }.import-button input { display:none; }.dataset-notice { margin-bottom:12px; padding:10px 12px; border:1px solid #FDE68A; border-radius:7px; background:#FFFBEB; color:#92400E; font-size:11px; }.dataset-layout { display:grid; grid-template-columns:minmax(300px, .8fr) minmax(0, 1.6fr); gap:14px; }.dataset-list,.dataset-detail { border:1px solid #E5E7EB; border-radius:10px; background:#FFFFFF; }.list-toolbar { display:flex; justify-content:space-between; gap:10px; align-items:center; padding:13px 14px; border-bottom:1px solid #E5E7EB; }.list-toolbar strong { font-size:12px; }.list-toolbar input { width:145px; padding:6px 8px; border:1px solid #ddd2c6; border-radius:5px; font-size:10px; }.dataset-row { width:100%; display:grid; grid-template-columns:35px 1fr auto; gap:9px; align-items:center; padding:12px 14px; border:0; border-bottom:1px solid #F3F4F6; background:transparent; text-align:left; cursor:pointer; }.dataset-row:hover,.dataset-row.selected { background:#fbf5ec; }.dataset-row:last-of-type { border-bottom:0; }.dataset-kind { display:grid; place-items:center; width:29px; height:29px; border-radius:7px; background:#e9f0f3; color:#547485; font-size:10px; font-weight:700; }.dataset-row-copy { min-width:0; }.dataset-row-copy b,.dataset-row-copy small { display:block; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }.dataset-row-copy b { color:#3b342f; font-size:11px; }.dataset-row-copy small { margin-top:3px; color:#9CA3AF; font-size:10.5px; }.dataset-row-meta { text-align:right; }.dataset-row-meta strong,.dataset-row-meta small { display:block; }.dataset-row-meta strong { color:#16A34A; font-size:12px; }.dataset-row-meta small { color:#9CA3AF; font-size:10.5px; }.dataset-empty,.detail-empty { padding:45px 20px; color:#928a82; text-align:center; font-size:11px; }.detail-empty strong,.detail-empty span { display:block; }.detail-empty strong { margin-bottom:6px; color:#514a44; font-size:13px; }.detail-body { padding:18px; }.detail-title { display:flex; justify-content:space-between; gap:15px; }.detail-title h3 { margin:6px 0 3px; font-size:17px; }.detail-title p { margin:0; color:#928a82; font-size:10px; }.detail-status { align-self:flex-start; padding:5px 8px; border-radius:5px; background:#eef5ef; color:#16A34A; font-size:10.5px; font-weight:700; }.detail-stats { display:grid; grid-template-columns:repeat(4,1fr); gap:8px; margin:16px 0 20px; }.detail-stats div { padding:10px; border-radius:7px; background:#F3F4F6; }.detail-stats span,.detail-stats b { display:block; }.detail-stats span { color:#9CA3AF; font-size:10.5px; }.detail-stats b { margin-top:4px; overflow:hidden; color:#3d3934; font-size:12px; text-overflow:ellipsis; white-space:nowrap; }.detail-stats small { color:#928a82; font-size:10px; font-weight:500; }.detail-body h4 { margin:17px 0 8px; font-size:11px; }.evaluation-note { margin: -1px 0 9px; color:#6B7280; font-size:10.5px; line-height:1.6; }.evaluation-note code { padding:1px 3px; border-radius:3px; background:#f0e9e1; color:#2563EB; }.field-table,.sample-table { overflow:auto; border:1px solid #E5E7EB; border-radius:6px; }.field-row { display:grid; grid-template-columns:1.15fr .7fr 1.1fr 1fr; gap:8px; align-items:center; min-width:540px; padding:8px 10px; border-bottom:1px solid #F3F4F6; font-size:10px; }.field-row:last-child,.sample-row:last-child { border-bottom:0; }.field-row > span:first-child b,.field-row > span:first-child small { display:block; }.field-row > span:first-child small { margin-top:2px; color:#9CA3AF; font-size:10px; }.field-head,.sample-head { color:#9CA3AF; background:#fbf8f4; font-size:10.5px; font-weight:700; }.field-row .mapped { color:#16A34A; font-weight:700; }.sample-row { display:grid; grid-template-columns:repeat(5,minmax(100px,1fr)); gap:8px; min-width:540px; padding:7px 10px; border-bottom:1px solid #F3F4F6; color:#6B7280; font-size:10.5px; }.sample-head { color:#9CA3AF; }
@media (max-width:850px) { .dataset-layout { grid-template-columns:1fr; }.detail-stats { grid-template-columns:repeat(2,1fr); } }
</style>
