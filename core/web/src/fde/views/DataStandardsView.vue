<template>
  <section class="value-types-page" aria-label="值类型">
    <!-- Top Hero Governance & Filter Card -->
    <div class="hero-card">
      <header class="bar">
        <div class="title-group">
          <h1>值类型</h1>
          <span class="subtitle-chip">Value types · 跨对象属性复用的标量类型与格式校验契约</span>
          <span class="status-pill" :class="{ ok: rows.length > 0 }">
            <i class="status-dot" aria-hidden="true" />
            {{ filtered.length }} / {{ rows.length }} 项值类型定义
          </span>
        </div>
        <div class="bar-tools">
          <GroupFilter kind="value_type" />
          <router-link class="ghost-link" :to="{ name: 'CognitiveOntologyProperties', query: context }">
            属性目录 ↗
          </router-link>
          <button type="button" class="btn" :disabled="loading" @click="load">刷新</button>
          <button type="button" class="btn primary" @click="openCreate">＋ 新建值类型</button>
        </div>
      </header>

      <div class="filter-bar">
        <div class="filters" role="group" aria-label="按基础类型筛选">
          <button type="button" :class="{ active: !baseFilter }" @click="baseFilter = ''">
            全部基础类型 <small>{{ rows.length }}</small>
          </button>
          <button
            v-for="bt in usedBaseTypes"
            :key="bt"
            type="button"
            :class="{ active: baseFilter === bt }"
            @click="baseFilter = baseFilter === bt ? '' : bt"
          >
            <code>{{ bt }}</code>
            <small>{{ countByBaseType(bt) }}</small>
          </button>
        </div>

        <label class="search">
          <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
          <input v-model="search" type="search" aria-label="搜索值类型" placeholder="搜索值类型名称、标识、基础类型或标准来源…" />
          <button v-if="search || baseFilter" type="button" class="clear-btn" @click="search = ''; baseFilter = ''">清除</button>
        </label>
      </div>
    </div>

    <p v-if="error" role="alert" class="error-banner">
      {{ error }}
      <button type="button" class="clear-btn" @click="load">重试</button>
    </p>

    <div class="catalog">
      <div v-if="filtered.length" class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>值类型名称与标识</th>
              <th>基础类型 (Base Type)</th>
              <th>校验约束契约 (Constraints)</th>
              <th>数据标准来源</th>
              <th>版本 / 状态</th>
              <th>资产分组</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in valuePage.items" :key="row.id + '@' + row.version">
              <td>
                <div class="vt-name">
                  <OntologyBadge :kind="row.id" resource="value_type" :size="28" />
                  <div>
                    <strong>{{ row.name }}</strong>
                    <code>{{ row.id }}</code>
                  </div>
                </div>
              </td>
              <td>
                <code class="base-chip" :class="row.base_type">{{ row.base_type }}</code>
              </td>
              <td>
                <div v-if="constraintEntries(row.constraints).length" class="constraint-list">
                  <span v-for="[k, v] in constraintEntries(row.constraints)" :key="k" class="constraint-chip">
                    <b>{{ constraintLabel(k) }}</b>
                    <code>{{ v }}</code>
                  </span>
                </div>
                <span v-else class="sub">无附加格式约束</span>
              </td>
              <td>
                <code v-if="row.source" class="source-chip">{{ row.source }}</code>
                <span v-else class="sub">平台内置规范</span>
              </td>
              <td>
                <div class="ver-cell">
                  <span class="pill" :class="row.status === 'draft' ? 'draft' : 'pub'">
                    {{ row.status === 'draft' ? '草稿' : row.status === 'published' ? '已发布' : row.status }}
                  </span>
                  <code class="ver">v{{ row.version }}</code>
                </div>
              </td>
              <td><AssetGroups :asset="{ kind: 'value_type', id: row.id, version: row.version }" @changed="load" /></td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else-if="!loading && !error" class="empty" role="status">
        <OntologyBadge resource="value_type" :size="32" />
        <strong>{{ search || baseFilter ? '没有匹配筛选条件的值类型' : '当前工作区暂无自定义值类型' }}</strong>
        <span>{{ search || baseFilter ? '请调整关键词或切换基础类型筛选。' : '点击右上角「＋ 新建值类型」，封装跨对象属性与计算函数共享的标量校验契约。' }}</span>
      </div>
      <div v-else-if="loading" class="empty" role="status">正在读取值类型…</div>
      <ListPagination v-bind="valuePage.controls" label="值类型分页" />
    </div>

    <n-modal v-model:show="creating" preset="card" title="新建值类型 (Value Type)" style="width:min(560px,94vw)">
      <div class="form">
        <label>
          业务名称
          <n-input v-model:value="form.name" placeholder="如 统一社会信用代码" @update:value="syncAutoId" />
        </label>
        <label>
          唯一标识
          <n-input v-model:value="form.id" placeholder="如 UnifiedCreditCode" @update:value="manualIdEdited = true" />
        </label>
        <div class="two-col">
          <label>
            基础类型 (Base Type)
            <n-select v-model:value="form.base_type" :options="baseTypes.map(value => ({ label: value, value }))" />
          </label>
          <label>
            版本号
            <n-input v-model:value="form.version" placeholder="0.1.0" />
          </label>
        </div>
        <div class="preset-bar">
          <span>常用校验模板：</span>
          <button type="button" class="preset-chip" @click="applyPreset('credit_code')">18位信用代码</button>
          <button type="button" class="preset-chip" @click="applyPreset('money_fen')">非负金额(分)</button>
          <button type="button" class="preset-chip" @click="applyPreset('rate_bps')">万分比(0~10000)</button>
        </div>
        <label>
          校验约束（JSON）
          <n-input v-model:value="constraints" type="textarea" placeholder='{"regex":"^[0-9A-Z]{18}$"}' />
        </label>
        <label>
          标准来源
          <n-input v-model:value="form.source" placeholder="如 GB 32100-2015" />
        </label>
        <p v-if="saveError" role="alert" class="save-err">{{ saveError }}</p>
      </div>
      <template #footer>
        <div class="actions">
          <n-button @click="creating = false">取消</n-button>
          <n-button type="primary" :loading="saving" @click="save">保存草稿</n-button>
        </div>
      </template>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { resourceCountsKey } from '../composables/ontologyNavigation'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import { computed, inject, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NButton, NInput, NModal, NSelect } from 'naive-ui'
import GroupFilter from '../components/GroupFilter.vue'
import AssetGroups from '../components/AssetGroups.vue'
import { createValueType, groupScope, listValueTypes, type ValueType } from '../api/groups.api'

const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const scope = computed(() => groupScope(route.query))
const resourceCounts = inject(resourceCountsKey, {})

const rows = ref<ValueType[]>([])
const search = ref('')
const baseFilter = ref('')
const error = ref('')
const loading = ref(false)
const creating = ref(false)
const saving = ref(false)
const saveError = ref('')
const manualIdEdited = ref(false)
const constraints = ref('{}')
const baseTypes = ['string', 'integer', 'long', 'double', 'decimal', 'boolean', 'date', 'timestamp']
const form = reactive({ id: '', name: '', version: '0.1.0', base_type: 'string', source: '' })

const usedBaseTypes = computed(() => Array.from(new Set(rows.value.map(r => r.base_type).filter(Boolean))))

function countByBaseType(bt: string): number {
  return rows.value.filter(r => r.base_type === bt).length
}

function constraintLabel(k: string): string {
  const map: Record<string, string> = {
    regex: '正则',
    min: '最小值',
    max: '最大值',
    min_length: '最小长度',
    max_length: '最大长度',
    enum: '枚举',
  }
  return map[k] || k
}

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return rows.value.filter(
    row =>
      (!baseFilter.value || row.base_type === baseFilter.value) &&
      (!q || `${row.name} ${row.id} ${row.base_type} ${row.source || ''}`.toLowerCase().includes(q)),
  )
})
const valuePage = useLocalList(() => filtered.value, () => [search.value, baseFilter.value, scope.value, route.query.group])

function constraintEntries(c?: Record<string, unknown>): Array<[string, string]> {
  if (!c || typeof c !== 'object') return []
  return Object.entries(c).map(([k, v]) => [k, typeof v === 'string' ? v : JSON.stringify(v)])
}

function openCreate() {
  saveError.value = ''
  manualIdEdited.value = false
  form.name = ''
  form.id = ''
  form.version = '0.1.0'
  form.base_type = 'string'
  form.source = ''
  constraints.value = '{}'
  creating.value = true
}

function syncAutoId(val: string) {
  if (manualIdEdited.value) return
  const ascii = (val.match(/[A-Za-z][A-Za-z0-9]*/g) || [])
    .map(w => w.charAt(0).toUpperCase() + w.slice(1))
    .join('')
  if (ascii.length >= 2) {
    form.id = ascii
    return
  }
  let seq = rows.value.length + 1
  const existing = new Set(rows.value.map(r => r.id))
  while (existing.has(`CustomValueType${String(seq).padStart(2, '0')}`)) seq++
  form.id = val.trim() ? `CustomValueType${String(seq).padStart(2, '0')}` : ''
}

function applyPreset(kind: 'credit_code' | 'money_fen' | 'rate_bps') {
  if (kind === 'credit_code') {
    form.base_type = 'string'
    constraints.value = '{"regex":"^[0-9A-HJ-NPQRTUWXY]{18}$","min_length":18,"max_length":18}'
    if (!form.source) form.source = 'GB 32100-2015'
  } else if (kind === 'money_fen') {
    form.base_type = 'long'
    constraints.value = '{"min":0,"max":900000000000000}'
    if (!form.source) form.source = 'JR/T 0197 金融金额分值规范'
  } else {
    form.base_type = 'integer'
    constraints.value = '{"min":0,"max":10000}'
    if (!form.source) form.source = '授信费率与抵质押率万分比规范'
  }
}

let requestID = 0
async function load() {
  const id = ++requestID
  loading.value = true
  error.value = ''
  try {
    const result = await listValueTypes(scope.value, String(route.query.group || ''))
    if (id === requestID) {
      rows.value = result.items
      resourceCounts.values = result.items.length
    }
  } catch (e) {
    if (id === requestID) {
      rows.value = []
      error.value = String(e instanceof Error ? e.message : e)
    }
  } finally {
    if (id === requestID) loading.value = false
  }
}

async function save() {
  saving.value = true
  saveError.value = ''
  try {
    const rules: unknown = JSON.parse(constraints.value)
    if (!rules || Array.isArray(rules) || typeof rules !== 'object') throw new Error('约束必须为 JSON 对象')
    await createValueType(scope.value, { ...form, constraints: rules as Record<string, unknown>, status: 'draft' })
    creating.value = false
    await load()
  } catch (e) {
    saveError.value = String(e instanceof Error ? e.message : e)
  } finally {
    saving.value = false
  }
}

watch(() => [route.query.group, scope.value], load)
onMounted(load)
</script>

<style scoped>
.value-types-page {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --ink-main: #182234;
  --ink-sub: #5a697e;
  --border: #dfe5ef;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .value-types-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151d2a;
  --ink-main: #e6edf6;
  --ink-sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
}
* { box-sizing: border-box; }
h1, p { margin: 0; }
code { font: 11.5px/1.4 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--ink-sub); }

/* Hero Card */
.hero-card {
  display: grid;
  gap: 14px;
  padding: 18px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.025);
}
.bar, .title-group, .bar-tools, .filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
h1 { font-size: 20px; font-weight: 720; letter-spacing: -0.2px; }
.subtitle-chip {
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 12px;
}
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-sub);
  font-size: 11.5px;
  font-weight: 620;
}
.status-pill.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.11);
  border-color: rgba(16, 185, 129, 0.28);
}
html[data-theme='dark'] .status-pill.ok { color: #34d399; }
.status-dot { width: 6.5px; height: 6.5px; border-radius: 999px; background: currentColor; }

.btn, .ghost-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  border-radius: 8px;
  padding: 6px 12px;
  font: 600 12.5px/1.3 inherit;
  text-decoration: none;
  cursor: pointer;
}
.btn:hover:enabled, .ghost-link:hover { border-color: var(--accent); color: var(--accent); background: var(--wash); }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn.primary:hover:enabled { filter: brightness(0.94); color: #fff; background: var(--accent); }

.filters { display: flex; flex-wrap: wrap; gap: 6px; }
.filters button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 11px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--ink-sub);
  font: 560 12px/1.25 inherit;
  cursor: pointer;
}
.filters button code { color: inherit; }
.filters button.active {
  background: var(--wash);
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 26%, transparent);
  font-weight: 650;
}

.search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: min(330px, 100%);
  height: 36px;
  padding: 0 11px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: 8px;
  color: var(--ink-sub);
}
.search:focus-within { border-color: var(--accent); background: var(--surface); }
.search svg { width: 15px; height: 15px; fill: none; stroke: currentColor; stroke-width: 1.85; flex: none; }
.search input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink-main);
  font: 12.5px inherit;
}
.search input::placeholder { color: var(--ink-sub); }
.clear-btn { border: 0; background: none; color: var(--accent); font: 600 12px/1 inherit; cursor: pointer; padding: 4px 6px; }

.error-banner {
  margin-top: 12px;
  padding: 10px 14px;
  border-radius: 10px;
  border: 1px solid rgba(217, 119, 6, 0.35);
  background: var(--surface);
  color: #b45309;
  font-size: 12.5px;
}

/* Catalog Table Card */
.catalog {
  margin-top: 14px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  overflow: hidden;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.025);
}
.table-wrap { overflow-x: auto; }
table { width: 100%; min-width: 760px; border-collapse: collapse; font-size: 13px; }
th, td { padding: 12px 18px; text-align: left; border-bottom: 1px solid var(--border); vertical-align: middle; }
th { padding: 10px 18px; background: var(--surface-2); font-size: 11.5px; font-weight: 650; color: var(--ink-sub); }
tr:hover td { background: color-mix(in srgb, var(--accent) 4%, var(--surface)); }

.vt-name { display: flex; align-items: center; gap: 11px; }
.vt-name strong { display: block; font-size: 13.5px; font-weight: 660; color: var(--ink-main); }
.vt-name code { display: block; font-size: 11.5px; color: var(--ink-sub); }

.base-chip {
  display: inline-block;
  padding: 3px 9px;
  border-radius: 6px;
  background: var(--wash);
  color: var(--accent);
  font-weight: 650;
}
.base-chip.long, .base-chip.integer, .base-chip.double, .base-chip.decimal {
  color: #0f766e;
  background: rgba(13, 148, 136, 0.11);
}
html[data-theme='dark'] .base-chip.long,
html[data-theme='dark'] .base-chip.integer,
html[data-theme='dark'] .base-chip.double,
html[data-theme='dark'] .base-chip.decimal {
  color: #5eead4;
}

.constraint-list { display: flex; flex-wrap: wrap; gap: 6px; }
.constraint-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11.5px;
}
.constraint-chip b { color: var(--ink-main); font-weight: 620; }
.source-chip {
  padding: 2px 8px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}

.ver-cell { display: inline-flex; align-items: center; gap: 7px; }
.pill {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 620;
  background: var(--surface-2);
}
.pill.draft { color: #b45309; background: rgba(245, 158, 11, 0.14); }
.pill.pub { color: #059669; background: rgba(16, 185, 129, 0.12); }
html[data-theme='dark'] .pill.draft { color: #fcd34d; }
html[data-theme='dark'] .pill.pub { color: #34d399; }

.sub { color: var(--ink-sub); font-size: 12px; }
.empty {
  display: grid;
  justify-items: center;
  gap: 8px;
  padding: 36px 18px;
  text-align: center;
  color: var(--ink-sub);
}
.empty strong { color: var(--ink-main); font-size: 14px; }

.form { display: grid; gap: 11px; }
.form label { display: grid; gap: 5px; font-size: 12.5px; font-weight: 560; }
.two-col { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.preset-bar { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; font-size: 12px; color: var(--ink-sub); }
.preset-chip {
  padding: 3px 9px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--accent);
  font: 560 11.5px inherit;
  cursor: pointer;
}
.preset-chip:hover { border-color: var(--accent); background: var(--wash); }
.actions { display: flex; justify-content: flex-end; gap: 8px; }
.save-err { color: #dc2626; font-size: 12px; }

@media (max-width: 680px) {
  .hero-card { padding: 14px; }
  .search { width: 100%; }
  .two-col { grid-template-columns: 1fr; }
}
</style>
