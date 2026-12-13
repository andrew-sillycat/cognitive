<template>
  <div class="lease-review" role="region" aria-label="资产租约数组预览">
    <section class="review-panel">
      <div class="panel-title">
        <h3>资产租约 <code>Asset.leases · LeaseInfo[]</code></h3>
        <div class="option-row" role="group" aria-label="租约来源">
          <button type="button" :aria-pressed="grouped" @click="grouped = true">多行聚合</button>
          <button type="button" :aria-pressed="!grouped" @click="grouped = false">整列映射</button>
        </div>
      </div>
      <template v-if="grouped">
        <div class="option-row config">
          <label>资产身份列
            <select v-model="identity" aria-label="资产身份列">
              <option value="">请选择</option>
              <option value="asset">asset</option>
              <option value="lease_id">lease_id</option>
            </select>
          </label>
          <code>→ asset_id</code>
          <label>文本排序列
            <select v-model="order" aria-label="文本排序列">
              <option value="">请选择</option>
              <option v-for="col in columns" :key="col">{{ col }}</option>
            </select>
          </label>
          <span class="hint">组内唯一、非空，按文本升序排列。序号请补齐位数，如 01、02、10。</span>
        </div>
        <div class="panel-title sample-head">
          <h4>leases.csv · {{ rows.length }} 行</h4>
          <div class="option-row">
            <button v-for="example in examples" :key="example" type="button" @click="loadExample(example)">{{ example }}</button>
          </div>
        </div>
        <div v-if="rows.length" class="sample-table">
          <table aria-label="租约源行">
            <thead><tr>
              <th scope="col">行</th>
              <th v-for="col in columns" :key="col" scope="col">{{ labels[col] }} <code>{{ col }}</code></th>
            </tr></thead>
            <tbody>
              <tr v-for="row in rows" :key="row.line" :data-source-row="row.line">
                <th scope="row">{{ row.line }}</th>
                <td v-for="col in columns" :key="col" :data-label="labels[col]">
                  <input :id="cell(row.line, col)" v-model="row[col]" :aria-label="'第 ' + row.line + ' 行 ' + col"
                    :aria-invalid="issue?.line === row.line && issue.column === col"
                    :aria-describedby="issue?.line === row.line && issue.column === col ? 'lease-error' : undefined"
                    :title="row[col]" autocomplete="off" spellcheck="false" />
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
      <template v-else>
        <div class="panel-title sample-head">
          <h4>资产 A · 第 2 行 <code>lease_json → leases</code></h4>
          <div class="option-row">
            <button type="button" @click="json = reversed">日期倒挂</button>
            <button type="button" @click="json = '[]'">显式空数组</button>
            <button type="button" @click="json = wholeSample">恢复样例</button>
          </div>
        </div>
        <textarea id="lease-json" v-model="json" aria-label="整列租约 JSON" :aria-invalid="!!issue"
          :aria-describedby="issue ? 'lease-error' : undefined" rows="5" spellcheck="false"></textarea>
        <p class="hint">一行包含同一资产的完整数组，保留原顺序。起止日期可相同，长期租约省略 valid_to。</p>
      </template>
      <details>
        <summary>查看来源绑定</summary>
        <pre>{{ JSON.stringify(binding, null, 2) }}</pre>
        <p v-if="grouped" class="hint">管线节点需单独配置 array_property 和 array_order_by，并在 field_map 中加入 {{ identity || '身份列' }} → asset_id。</p>
      </details>
    </section>

    <section class="review-panel">
      <div class="panel-title">
        <h3>整组预览</h3>
        <label v-if="!clearing && groups.length">样本范围
          <select v-model="scope" aria-label="样本范围">
            <option value="full">完整快照</option><option value="partial">分页、增量或筛选结果</option>
          </select>
        </label>
        <span v-if="!issue && groups.length" class="hint">{{ groups.length }} 项资产 · {{ total }} 份租约</span>
      </div>
      <div v-if="issue" id="lease-error" class="issue" role="alert">
        <strong>整批阻断，未生成候选。</strong>
        <code>{{ issue.path }}</code> {{ issue.message }}
        <button v-if="issue.line" type="button" @click="locate">定位第 {{ issue.line }} 行</button>
        <button v-else-if="!grouped" type="button" @click="locate">定位整列</button>
      </div>
      <p v-else-if="!groups.length" class="result" role="status">空批次，没有源行。保留所有已有租约，不生成替换或清空请求。</p>
      <template v-else>
        <div v-if="!clearing" class="lease-groups">
          <div v-for="group in groups" :key="group.id" class="lease-group">
            <div class="panel-title">
              <h4>资产 {{ group.id }}</h4>
              <code v-if="grouped">_source_row {{ group.items.map(item => item.line).join(',') }}</code>
            </div>
            <div v-for="(item, index) in group.items" :key="index" class="lease-item">
              <span class="hint">第 {{ item.line }} 行{{ grouped ? ' · ' + item.rank : '' }} → <code>leases[{{ index }}]</code></span>
              <strong>{{ item.lease.lessee }}</strong>
              <span>{{ item.lease.term.valid_from }} 至 {{ item.lease.term.valid_to || '长期' }}</span>
              <span v-if="item.lease.rent">{{ item.lease.rent.currency }} {{ String(item.lease.rent.amount_fen) }} 分</span>
            </div>
          </div>
        </div>
        <div class="warning">
          <p v-if="clearing"><strong>显式清空</strong> <code>leases: []</code> 会移除资产 A 的全部租约。空批次不会触发此操作。</p>
          <p v-else><strong>整组替换会删除未列出的租约。</strong>仅限同一来源的完整快照。分页、增量和过滤结果只可预览，系统无法发现上游漏发的行。</p>
          <p v-if="!clearing && scope === 'partial'">当前为部分样本，禁止整组替换。请重新取得完整快照。</p>
          <div v-else class="option-row">
            <label><input v-model="confirmed" type="checkbox" />{{ clearing ? '确认清空资产 A 的全部租约' : '完整快照已核对' }}</label>
            <button type="button" :disabled="!confirmed" :aria-expanded="expanded" @click="expanded = !expanded">{{ expanded ? '收起替换内容' : '查看替换内容' }}</button>
          </div>
        </div>
        <div v-if="expanded && confirmed" class="result">
          <p>仅显示各资产的完整属性值，不提交提案。</p>
          <div v-for="group in groups" :key="group.id">
            <strong>资产 {{ group.id }}</strong>
            <pre>{{ '{"leases":' + leaseArrayText(group) + '}' }}</pre>
          </div>
        </div>
      </template>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { columns, leaseArrayText, previewArray, previewRows, sampleRows, type Column } from './leases'

const grouped = ref(true)
const identity = ref<Column | ''>('asset')
const order = ref<Column | ''>('lease_id')
const rows = ref(sampleRows())
const labels = { asset: '资产', lease_id: '租约号', name: '承租人', start: '起始日', ccy: '币种', amount: '租金（分）' }
const examples = ['排序重复', '缺失身份', '日期错误', '分值错误', '空批次', '恢复样例'] as const
const wholeSample = '[{"lessee":"甲","term":{"valid_from":"2020-01-01"}},\n {"lessee":"乙","term":{"valid_from":"2026-01-01","valid_to":"2026-12-31"},"rent":{"currency":"CNY","amount_fen":9007199254740993}}]'
const reversed = wholeSample.replace('2026-12-31', '2025-12-31')
const json = ref(wholeSample)
const confirmed = ref(false)
const scope = ref<'full' | 'partial'>('full')
const expanded = ref(false)
const preview = computed(() => grouped.value ? previewRows(rows.value, identity.value, order.value) : previewArray(json.value))
const groups = computed(() => preview.value.groups)
const issue = computed(() => preview.value.issue)
const total = computed(() => groups.value.reduce((n, group) => n + group.items.length, 0))
const clearing = computed(() => !grouped.value && groups.value.length === 1 && total.value === 0)
const binding = computed(() => grouped.value ? {
  key: 'rentals', binds_entity: 'Asset',
  descriptor: { array_property: 'leases', array_order_by: order.value },
  identity_map: identity.value ? { [identity.value]: 'asset_id' } : {},
  field_map: { name: 'leases.lessee', start: 'leases.term.valid_from', ccy: 'leases.rent.currency', amount: 'leases.rent.amount_fen' }
} : { key: 'lease', binds_entity: 'Asset', field_map: { lease_json: 'leases' } })

watch([grouped, rows, identity, order, json, scope], () => { confirmed.value = false }, { deep: true, flush: 'sync' })
watch(confirmed, () => { expanded.value = false }, { flush: 'sync' })

function loadExample(example: typeof examples[number]) {
  const sample = sampleRows()
  const last = sample[2]!
  if (example === '排序重复') last.lease_id = '02'
  if (example === '缺失身份') last.asset = ' '
  if (example === '日期错误') last.start = '2026-02-30'
  if (example === '分值错误') last.amount = '1.5'
  identity.value = 'asset'
  order.value = 'lease_id'
  rows.value = example === '空批次' ? [] : sample
}

const cell = (line: number, col: Column) => 'lease-' + line + '-' + col
function locate() {
  const problem = issue.value
  const id = problem?.line && problem.column ? cell(problem.line, problem.column) : 'lease-json'
  document.getElementById(id)?.focus()
}
</script>

<style scoped>
.lease-review { display: grid; gap: 14px; grid-template-columns: minmax(0, 1fr); }
.lease-review .review-panel { display: grid; grid-template-columns: minmax(0, 1fr); gap: 12px; min-width: 0; }
.lease-review .panel-title, .lease-review .option-row { flex-wrap: wrap; gap: 6px 10px; }
.lease-review label { display: inline-flex; align-items: center; gap: 6px; }
.lease-review code, .lease-review pre, .lease-review textarea { font: 12px/1.55 ui-monospace, monospace; overflow-wrap: anywhere; }
.lease-review pre { white-space: pre-wrap; margin: 6px 0; }
.lease-review code { color: var(--muted); }
.lease-review h3 code, .lease-review h4 code { margin-left: 6px; font-weight: 400; }
.lease-review [aria-pressed="true"] { color: var(--blue); border-color: var(--blue); background: var(--accent-soft); }
.lease-review summary { width: fit-content; color: var(--blue); font-size: 13px; cursor: pointer; }
.lease-review .config { gap: 8px 12px; }
.lease-review .sample-head button { font-size: 12px; padding: 4px 8px; }
.lease-review .sample-table { overflow-x: auto; }
.lease-review table { width: 100%; min-width: 650px; table-layout: fixed; }
.lease-review th:first-child { width: 44px; text-align: center; }
.lease-review thead th:nth-child(5) { width: 19%; }
.lease-review thead th:last-child { width: 25%; }
.lease-review td, .lease-review th { padding: 6px; font-size: 12px; text-align: left; }
.lease-review th code { font-size: 11px; font-weight: 400; }
.lease-review input:not([type="checkbox"]), .lease-review textarea { width: 100%; min-width: 0; box-sizing: border-box; padding: 6px; font-size: 13px; font-variant-numeric: tabular-nums; }
.lease-review [aria-invalid="true"] { border-color: var(--danger); outline: 1px solid var(--danger); }
.lease-groups { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 385px), 1fr)); gap: 12px; }
.lease-group { background: var(--paper-2); border: 1px solid var(--line); border-radius: 8px; min-width: 0; overflow-wrap: anywhere; padding: 10px 12px; }
.lease-item { border-top: 1px solid var(--line); display: flex; align-items: baseline; gap: 3px 12px; flex-wrap: wrap; margin-top: 7px; padding-top: 7px; font-size: 13px; font-variant-numeric: tabular-nums; }
.lease-item .hint { flex-basis: 100%; }
.lease-review .warning .option-row { margin-top: 8px; }
.lease-review .issue button { margin-left: 8px; }
.lease-review .issue code { color: inherit; }
@media (max-width: 780px) {
  .lease-review table { min-width: 0; }
  .lease-review table, .lease-review tbody { display: block; }
  .lease-review thead { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
  .lease-review tr { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 4px 8px; border-top: 1px solid var(--line); padding: 10px 0; }
  .lease-review td, .lease-review tbody th { border: 0; display: block; padding: 0; }
  .lease-review tbody th:first-child { grid-column: 1 / -1; width: auto; text-align: left; }
  .lease-review tbody th::before { content: '源行 '; }
  .lease-review td::before { content: attr(data-label); font-size: 12px; color: var(--muted); }
  .lease-review td:last-child { grid-column: 1 / -1; }
}
</style>
