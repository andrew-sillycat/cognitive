<template>
  <section class="value-types-page" aria-label="值类型">
    <header class="bar">
      <div class="title-group">
        <h1>值类型</h1>
        <span class="sub">Value Types · {{ filtered.length }} 项</span>
      </div>
      <div class="bar-tools">
        <GroupFilter kind="value_type" />
        <button type="button" class="btn" :disabled="loading" @click="load">刷新</button>
        <button type="button" class="btn primary" @click="creating = true">＋ 新建值类型</button>
      </div>
    </header>
    <p class="intro">封装跨属性复用的基础数据类型与格式校验约束（如统一信用代码、币种代码、手机号等）。</p>

    <label class="search">
      <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
      <input v-model="search" type="search" aria-label="搜索值类型" placeholder="搜索值类型名称、编号或基础类型…" />
      <button v-if="search || baseFilter" type="button" class="clear-btn" @click="search = ''; baseFilter = ''">清除筛选</button>
    </label>

    <div v-if="usedBaseTypes.length > 1" class="filters" role="group" aria-label="按基础类型筛选">
      <button type="button" :class="{ active: !baseFilter }" @click="baseFilter = ''">全部基础类型</button>
      <button v-for="bt in usedBaseTypes" :key="bt" type="button" :class="{ active: baseFilter === bt }" @click="baseFilter = baseFilter === bt ? '' : bt">
        <code>{{ bt }}</code>
      </button>
    </div>

    <p v-if="error" role="alert" class="error-banner">{{ error }} <button type="button" class="clear-btn" @click="load">重试</button></p>

    <div class="catalog">
      <div v-if="filtered.length" class="table-wrap">
        <table>
          <thead>
            <tr>
              <th>名称与标识</th>
              <th>基础类型</th>
              <th>校验约束</th>
              <th>版本 / 状态</th>
              <th>分组</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in valuePage.items" :key="row.id + '@' + row.version">
              <td>
                <div class="vt-name">
                  <OntologyBadge :kind="row.id" resource="value_type" :size="26" />
                  <div>
                    <strong>{{ row.name }}</strong>
                    <code>{{ row.id }}</code>
                  </div>
                </div>
              </td>
              <td><code class="base-chip">{{ row.base_type }}</code></td>
              <td>
                <div v-if="constraintEntries(row.constraints).length" class="constraint-list">
                  <code v-for="[k, v] in constraintEntries(row.constraints)" :key="k" class="constraint-chip">{{ k }}: {{ v }}</code>
                </div>
                <span v-else class="sub">无附加约束</span>
              </td>
              <td>
                <span class="pill" :class="{ draft: row.status === 'draft' }">{{ row.status === 'draft' ? '草稿' : row.status }}</span>
                <small class="ver">v{{ row.version }}</small>
              </td>
              <td><AssetGroups :asset="{ kind: 'value_type', id: row.id, version: row.version }" @changed="load" /></td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else-if="!loading && !error" class="empty" role="status">
        {{ search || baseFilter ? '没有匹配的值类型。' : '当前范围暂无自定义值类型，点击右上角「＋ 新建值类型」开始定义。' }}
      </div>
      <div v-else-if="loading" class="empty" role="status">正在读取值类型…</div>
      <ListPagination v-bind="valuePage.controls" label="值类型分页" />
    </div>

    <n-modal v-model:show="creating" preset="card" title="新建值类型 (Value Type)" style="width:min(520px,94vw)">
      <div class="form">
        <label>唯一标识<n-input v-model:value="form.id" placeholder="如 UnifiedCreditCode" /></label>
        <label>业务名称<n-input v-model:value="form.name" placeholder="如 统一社会信用代码" /></label>
        <label>版本号<n-input v-model:value="form.version" /></label>
        <label>基础类型 (Base Type)<n-select v-model:value="form.base_type" :options="baseTypes.map(value => ({ label: value, value }))" /></label>
        <label>校验约束（JSON）<n-input v-model:value="constraints" type="textarea" placeholder='{"regex":"^[0-9A-Z]{18}$"}' /></label>
        <label>标准来源<n-input v-model:value="form.source" placeholder="如 GB 32100-2015" /></label>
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
import { useLocalList } from '../composables/useLocalList'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NButton, NInput, NModal, NSelect } from 'naive-ui'
import GroupFilter from '../components/GroupFilter.vue'
import AssetGroups from '../components/AssetGroups.vue'
import { createValueType, groupScope, listValueTypes, type ValueType } from '../api/groups.api'

const route = useRoute()
const scope = computed(() => groupScope(route.query))
const rows = ref<ValueType[]>([])
const search = ref('')
const baseFilter = ref('')
const error = ref('')
const loading = ref(false)
const creating = ref(false)
const saving = ref(false)
const saveError = ref('')
const constraints = ref('{}')
const baseTypes = ['string', 'integer', 'long', 'double', 'decimal', 'boolean', 'date', 'timestamp']
const form = reactive({ id: '', name: '', version: '0.1.0', base_type: 'string', source: '' })

const usedBaseTypes = computed(() => Array.from(new Set(rows.value.map(r => r.base_type).filter(Boolean))))

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  return rows.value.filter(row =>
    (!baseFilter.value || row.base_type === baseFilter.value) &&
    (!q || `${row.name} ${row.id} ${row.base_type}`.toLowerCase().includes(q)),
  )
})
const valuePage = useLocalList(() => filtered.value, () => [search.value, baseFilter.value, scope.value, route.query.group])

function constraintEntries(c?: Record<string, unknown>): Array<[string, string]> {
  if (!c || typeof c !== 'object') return []
  return Object.entries(c).map(([k, v]) => [k, typeof v === 'string' ? v : JSON.stringify(v)])
}

let requestID = 0
async function load() {
  const id = ++requestID
  loading.value = true
  error.value = ''
  try {
    const result = await listValueTypes(scope.value, String(route.query.group || ''))
    if (id === requestID) rows.value = result.items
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
  --soft: #f3f5f8;
  --surface: #ffffff;
  --surface-2: #f7f9fc;
  --ink-main: #18263b;
  --ink-sub: #54667a;
  --border: #dee4eb;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(12px, 1.8vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .value-types-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151e2c;
  --ink-main: #e6edf6;
  --ink-sub: #a3b2c7;
  --border: #313e52;
  --accent: #8cb4ff;
}
* { box-sizing: border-box; }
h1, p { margin: 0; }
h1 { font-size: 18px; font-weight: 680; }
.bar, .title-group, .bar-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.sub, .intro { color: var(--ink-sub); font-size: 12px; }
.intro { margin: 6px 0 11px; }
.btn {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  border-radius: 6px;
  padding: 6px 12px;
  font: 550 12.5px/1.4 inherit;
  cursor: pointer;
}
.btn:hover:enabled { border-color: var(--accent); color: var(--accent); }
.btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.btn.primary:hover:enabled { filter: brightness(0.94); color: #fff; }
.search {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 40px;
  padding: 0 11px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 6px;
  color: var(--ink-sub);
}
.search:focus-within { border-color: var(--accent); }
.search svg { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 1.85; flex: none; }
.search input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: 0 !important;
  outline: 0;
  background: transparent !important;
  color: var(--ink-main);
  font: inherit;
}
.search input::placeholder { color: var(--ink-sub); }
.clear-btn {
  border: 0;
  background: none;
  color: var(--accent);
  font: 12px/1 inherit;
  cursor: pointer;
  padding: 4px 6px;
}
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 10px;
}
.filters button {
  padding: 5px 8px;
  border: 1px solid transparent;
  border-radius: 5px;
  background: transparent;
  color: var(--ink-main);
  font: 12px/1.3 inherit;
  cursor: pointer;
}
.filters button.active {
  background: var(--wash);
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 22%, transparent);
  font-weight: 600;
}
.error-banner {
  margin-top: 10px;
  padding: 10px 14px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: #b45309;
  font-size: 12.5px;
}
.catalog {
  margin-top: 10px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
}
.table-wrap { overflow-x: auto; }
table { width: 100%; min-width: 680px; border-collapse: collapse; font-size: 13px; }
th, td { padding: 10px 16px; text-align: left; border-bottom: 1px solid var(--border); vertical-align: middle; }
th { padding: 8px 16px; background: var(--surface-2); font-size: 11.5px; font-weight: 600; color: var(--ink-sub); }
tr:hover td { background: var(--wash); }
.vt-name { display: flex; align-items: center; gap: 10px; }
.vt-name strong { display: block; font-size: 13.5px; font-weight: 640; color: var(--ink-main); }
code { font: 11.5px/1.5 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--ink-sub); }
.base-chip, .constraint-chip {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 4px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--ink-main);
}
.constraint-list { display: flex; flex-wrap: wrap; gap: 4px; }
.pill {
  display: inline-block;
  padding: 2px 7px;
  border-radius: 4px;
  font-size: 11.5px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--ink-sub);
}
.pill.draft { background: var(--wash); color: var(--accent); border-color: transparent; font-weight: 600; }
.ver { display: block; margin-top: 2px; color: var(--ink-sub); font-size: 11px; }
.empty { padding: 34px 16px; text-align: center; font-size: 12.5px; color: var(--ink-sub); }
.form { display: grid; gap: 12px; }
.form label { font-size: 12px; color: var(--ink-sub); }
.form label :deep(.n-input), .form label :deep(.n-select) { margin-top: 5px; }
.save-err { color: #b63737; font-size: 12px; }
.actions { display: flex; gap: 8px; justify-content: flex-end; }
:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
</style>
