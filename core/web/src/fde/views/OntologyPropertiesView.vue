<template>
  <section class="properties oma-page" aria-label="属性目录">
    <header class="oma-topbar">
      <div class="oma-title-wrap">
        <h1>属性目录</h1>
        <span class="oma-count">({{ visible.length }})</span>
        <span v-if="draft" class="oma-badge" :class="draft.dirty ? 'pending' : 'ok'">
          {{ draft.dirty ? `草稿修订 ${draft.revision}` : '与生效模型一致' }}
        </span>
      </div>

      <div class="oma-tools">
        <select v-if="orderedOwners.length" v-model="ownerFilter" class="oma-select" aria-label="按所属对象筛选">
          <option value="">全部所属对象 ({{ orderedOwners.length }})</option>
          <option v-for="e in orderedOwners" :key="e.key" :value="e.key">{{ e.label }} ({{ e.properties.length }})</option>
        </select>

        <select v-if="typeDistribution.length" v-model="typeFilter" class="oma-select" aria-label="按数据类型筛选">
          <option value="">全部数据类型</option>
          <option v-for="bucket in typeDistribution" :key="bucket.type" :value="bucket.type">
            {{ bucket.type }} ({{ bucket.count }})
          </option>
        </select>

        <label class="oma-search">
          <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
          <input
            v-model="filters.property"
            type="search"
            aria-label="搜索属性名称、标识、对象或类型"
            placeholder="搜索属性名称、标识或术语…"
          />
          <button v-if="hasFilter" type="button" class="clear-btn" @click="clearFilters">×</button>
        </label>

        <button type="button" class="oma-btn" :disabled="loading" @click="load">刷新</button>
      </div>
    </header>

    <div v-if="loading" class="oma-empty" role="status">正在读取共享草稿…</div>
    <div v-else-if="error" class="oma-empty" role="alert">{{ error }}</div>
    <template v-else-if="draft">
      <div v-if="!visible.length" class="oma-empty" role="status">
        <strong>{{ hasFilter ? '没有匹配筛选条件的属性' : '共享草稿中暂无对象属性' }}</strong>
        <button v-if="hasFilter" type="button" class="oma-btn" @click="clearFilters">清除筛选条件</button>
      </div>

      <template v-else>
        <div class="oma-table-wrap">
          <table class="oma-table" aria-label="属性目录检索表">
            <thead>
              <tr>
                <th>属性名称</th>
                <th>所属对象</th>
                <th>数据类型</th>
                <th>标准术语</th>
                <th>来源物理列</th>
                <th>约束</th>
                <th class="col-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="{ owner, property, type } in propertyPage.items"
                :key="owner.key + '.' + property.key"
                @click="openInOwner(owner.key, property.key)"
              >
                <td>
                  <div class="oma-name-stack">
                    <strong>{{ property.label }}</strong>
                    <code v-if="property.key !== property.label">{{ property.key }}</code>
                  </div>
                </td>
                <td>
                  <span class="owner-inline">
                    <OntologyBadge :kind="owner.key" :size="18" />
                    <span>{{ owner.label }}</span>
                    <code class="oma-mono">{{ owner.key }}</code>
                  </span>
                </td>
                <td>
                  <code class="type-code">{{ type }}</code>
                </td>
                <td>
                  <span v-if="property.term_ref" class="vt-tag">
                    <OntologyBadge :kind="property.term_ref" resource="property" :size="14" />
                    <span>{{ property.term_ref }}</span>
                  </span>
                  <span v-else class="muted">—</span>
                </td>
                <td>
                  <code v-if="property.source_column" class="oma-mono">{{ property.source_column }}</code>
                  <span v-else class="muted">未映射</span>
                </td>
                <td>
                  <span v-if="owner.primary_keys.includes(property.key)" class="oma-badge ok">主键</span>
                  <span v-else-if="property.required" class="oma-badge pending">必填</span>
                  <span v-else class="muted">可选</span>
                </td>
                <td class="col-right" @click.stop>
                  <div class="row-links">
                    <router-link
                      class="oma-btn"
                      :to="{ name: 'CognitivePropertyDetail', params: { entityType: owner.key, propertyKey: property.key }, query: context }"
                    >
                      血缘 ↗
                    </router-link>
                    <button type="button" class="oma-btn" @click="openInOwner(owner.key, property.key)">
                      编辑 →
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <ListPagination v-bind="propertyPage.controls" label="属性目录分页" />
      </template>
    </template>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { knownObjectKinds } from '../composables/objectTone'
import { useLocalList } from '../composables/useLocalList'
import { computed, inject, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { DesignError, getOntologyDraft, type OntologyDraft } from '../api/ontologyDesign.api'
import { catalogFiltersKey, definitionCountsKey, emptyCatalogFilters, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const router = useRouter()
const context = computed(() => workspaceQuery(route.query))
const filters = inject(catalogFiltersKey, () => reactive(emptyCatalogFilters()), true)
const counts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey)
const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const error = ref('')
const ownerFilter = ref('')
const typeFilter = ref('')

const rank = (kind = '') => Object.keys(knownObjectKinds).indexOf(kind) + 1 || 99
const orderedOwners = computed(() => [...(draft.value?.entities ?? [])].sort((a, b) => rank(a.key) - rank(b.key)))
const hasFilter = computed(() => !!filters.property.trim() || !!ownerFilter.value || !!typeFilter.value)

function clearFilters() {
  filters.property = ''
  ownerFilter.value = ''
  typeFilter.value = ''
}

function openInOwner(ownerKey: string, propertyKey: string) {
  if (!draft.value) return
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: {
      ...context.value,
      category: 'entity',
      copilotEntity: ownerKey,
      focusProperty: propertyKey,
      modelBase: draft.value.base,
    },
  })
}

const rows = computed(() => {
  const labels = new Map(draft.value?.structs.map(s => [s.key, s.label]))
  return draft.value?.entities.flatMap(owner => owner.properties.map(property => {
    const { struct_ref: struct, type: raw } = property
    const type = struct ? struct + (raw === 'struct[]' ? '[]' : '') : raw
    const search = [property.label, owner.key + '.' + property.key, owner.label, raw, type,
      property.term_ref,
      struct && labels.get(struct), struct && (raw === 'struct[]' ? '结构体数组' : '结构体')].join(' ').toLowerCase()
    return { owner, property, type, search }
  })) ?? []
})
const visible = computed(() => {
  const term = filters.property.trim().toLowerCase()
  return rows.value.filter(row =>
    (!ownerFilter.value || row.owner.key === ownerFilter.value) &&
    (!typeFilter.value || row.type === typeFilter.value) &&
    (!term || row.search.includes(term)),
  )
})

const propertyPage = useLocalList(() => visible.value, () => [filters.property, ownerFilter.value, typeFilter.value], () => filters.pages.property)

const typeDistribution = computed(() => {
  const bucket = new Map<string, number>()
  for (const r of rows.value) {
    if (ownerFilter.value && r.owner.key !== ownerFilter.value) continue
    bucket.set(r.type, (bucket.get(r.type) ?? 0) + 1)
  }
  return [...bucket.entries()]
    .sort((a, b) => b[1] - a[1])
    .slice(0, 10)
    .map(([type, count]) => ({ type, count }))
})

let request = 0
async function load() {
  const id = ++request
  loading.value = true
  error.value = ''
  draft.value = undefined
  if (counts) counts.value = undefined
  try {
    const doc = await getOntologyDraft()
    if (id !== request) return
    if (filters.base !== doc.base) {
      Object.assign(filters, emptyCatalogFilters(doc.base))
      ownerFilter.value = ''
    }
    draft.value = doc
    syncOntologyDraftCounts(doc, counts, resourceCounts)
  } catch (reason) {
    if (id !== request) return
    error.value = reason instanceof DesignError && reason.status === 404
      ? '未找到生效本体。请确认服务已加载本体后刷新。'
      : reason instanceof Error ? reason.message : '无法读取对象属性，请刷新重试。'
  } finally {
    if (id === request) loading.value = false
  }
}

watch(() => JSON.stringify(context.value), () => {
  ownerFilter.value = ''
  if (route.name === 'CognitiveOntologyProperties') void load()
}, { immediate: true })
onBeforeUnmount(() => {
  request++
  if (counts) counts.value = undefined
})
</script>

<style scoped>
.properties {
  --soft: #f3f5f8;
  --surface: #ffffff;
  --surface-2: #f7f9fc;
  --ink-main: #18263b;
  --ink-sub: #54667a;
  --border: #dee4eb;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  box-sizing: border-box;
  padding: clamp(12px, 1.8vw, 24px);
  color: var(--ink-main);
  background: var(--soft);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
html[data-theme='dark'] .properties {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151e2c;
  --ink-main: #e6edf6;
  --ink-sub: #a3b2c7;
  --border: #313e52;
  --accent: #8cb4ff;
}
* { box-sizing: border-box; }
.bar, .title-group, .toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.owner-inline {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}
.type-code {
  padding: 2px 7px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font: 11.5px/1.35 ui-monospace, SFMono-Regular, Consolas, monospace;
}
.vt-tag {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 7px;
  border-radius: 4px;
  background: var(--wash);
  color: var(--accent);
  font-size: 11.5px;
}
.muted { color: var(--ink-sub); font-size: 12px; }
.col-right { text-align: right; white-space: nowrap; }
.row-links { display: inline-flex; align-items: center; gap: 6px; }
h1 { margin: 0; font-size: 18px; font-weight: 680; }
.sub, .toolbar, code, .columns { color: var(--ink-sub); font-size: 12px; }
.pill {
  padding: 2px 8px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
  font-size: 11.5px;
}
.refresh-btn, .clear-btn {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  border-radius: 6px;
  padding: 6px 12px;
  font: 550 12.5px/1.4 inherit;
  cursor: pointer;
}
.clear-btn {
  border: 0;
  background: none;
  color: var(--accent);
  padding: 4px 6px;
}
.refresh-btn:hover:enabled { border-color: var(--accent); color: var(--accent); }
:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.prop-filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border);
}
.search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: min(320px, 100%);
  height: 35px;
  padding: 0 11px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  color: var(--ink-sub);
}
.search:focus-within { border-color: var(--accent); }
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
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 0;
}
.filters button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 10px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--surface);
  color: var(--ink-sub);
  font: 560 12px/1.25 inherit;
  cursor: pointer;
}
.filters button:hover { border-color: var(--border); color: var(--ink-main); }
.filters button.active {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 26%, transparent);
  font-weight: 650;
}
.catalog-split {
  margin-top: 14px;
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  min-height: 0;
}
@container (min-width: 1020px) {
  .catalog-split { grid-template-columns: minmax(0, 1fr) 328px; }
}
.catalog {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
  overflow: hidden;
}
.rows-body {
  display: flex;
  flex-direction: column;
  max-height: calc(var(--app-content-height, 846px) - 242px);
  overflow-y: auto;
}
.empty-fill { flex: 1; display: flex; align-items: center; justify-content: center; }
.pager-pin { border-top: 1px solid var(--border); background: var(--surface-2); }
.toolbar-stats { display: flex; align-items: center; flex-wrap: wrap; gap: 6px 10px; }
.toolbar-stats b { color: var(--ink-main); }
.stat-chip {
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 11.5px;
}
.item.previewed { background: color-mix(in srgb, var(--accent) 6%, var(--surface)); }
.prop-inspector {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}
@container (min-width: 1020px) {
  .prop-inspector {
    position: sticky;
    top: calc(var(--app-header-height, 54px) + 14px);
    align-self: start;
  }
}
.inspector-card {
  display: flex;
  flex-direction: column;
  gap: 11px;
  padding: 15px 16px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
}
.insp-head { display: flex; align-items: center; gap: 10px; min-width: 0; }
.insp-title { min-width: 0; }
.insp-title h2 { margin: 0; font-size: 15px; font-weight: 670; color: var(--ink-main); }
.insp-desc { margin: 0; font-size: 12px; color: var(--ink-sub); line-height: 1.5; }
.kv-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 7px;
}
.kv-box {
  display: grid;
  gap: 2px;
  padding: 7px 9px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.kv-box span { font-size: 11px; color: var(--ink-sub); }
.kv-box b, .kv-box code { font-size: 12px; color: var(--ink-main); font-weight: 620; }
.insp-actions {
  margin-top: auto;
  padding-top: 6px;
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}
.insp-btn {
  flex: 1 1 auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 7px 11px;
  border-radius: 7px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  text-decoration: none;
  font-size: 12px;
  font-weight: 600;
}
.insp-btn:hover { border-color: var(--accent); color: var(--accent); }
.insp-btn.primary { background: var(--accent); border-color: var(--accent); color: #fff; }
.insp-btn.primary:hover { filter: brightness(0.95); color: #fff; }
.dist-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.dist-head h3 { margin: 0; font-size: 13.5px; font-weight: 660; }
.dist-head span { font-size: 11.5px; color: var(--ink-sub); }
.dist-list { display: flex; flex-wrap: wrap; gap: 6px; }
.dist-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  cursor: pointer;
  font-size: 11.5px;
}
.dist-chip code { display: inline; color: inherit; }
.dist-chip:hover { border-color: var(--accent); color: var(--accent); }
.dist-chip.active { background: var(--wash); border-color: var(--accent); color: var(--accent); font-weight: 650; }
.toolbar { padding: 9px 16px; border-bottom: 1px solid var(--border); }
.toolbar select {
  font: 12px/1.4 inherit;
  padding: 4px 8px;
  border: 1px solid var(--border);
  border-radius: 5px;
  background: var(--surface);
  color: var(--ink-main);
}
.state-msg { text-align: center; margin: 0; padding: 28px 14px; color: var(--ink-sub); }
.state-msg.err { color: var(--danger, #b63737); }
.columns, .item {
  display: grid;
  grid-template-columns: minmax(0, 1.5fr) minmax(0, 1.25fr) minmax(0, 1fr) 60px 16px;
  gap: 14px;
  align-items: center;
  padding: 9px 16px;
}
.columns { font-size: 11.5px; font-weight: 600; background: var(--surface-2); }
.item {
  min-height: 46px;
  border-top: 1px solid var(--border);
  text-decoration: none;
  color: inherit;
}
.item:hover { background: var(--wash); box-shadow: inset 3px 0 var(--accent); }
.item:hover strong, .item:focus-visible strong { color: var(--accent); }
strong { font-size: 13.5px; font-weight: 640; }
code { display: block; font: 11.5px/1.5 ui-monospace, SFMono-Regular, Consolas, monospace; }
.owner { display: flex; align-items: center; gap: 8px; min-width: 0; }
.owner-text { min-width: 0; }
.type-col { display: inline-flex; align-items: center; gap: 6px; flex-wrap: wrap; min-width: 0; }
.type { color: var(--ink-main); }
.vt-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 1px 6px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font-size: 11px;
  font-weight: 560;
}
.tag.pk {
  display: inline-block;
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--wash);
  color: var(--accent);
  font-size: 11.5px;
  font-weight: 600;
}
.arrow { width: 15px; height: 15px; fill: none; stroke: currentColor; stroke-width: 1.6; color: var(--ink-sub); }
@container (max-width: 710px) {
  .columns, .item, .toolbar { gap: 10px; padding-inline: 12px; }
}
@container (max-width: 539px) {
  .columns { display: none; }
  .item { display: flex; flex-wrap: wrap; gap: 6px 12px; position: relative; padding: 12px 34px 12px 12px; }
  .name, .owner { width: 100%; }
  .owner-text code { display: inline; margin-left: 6px; }
  .item .arrow { position: absolute; right: 12px; top: calc(50% - 8px); }
}
</style>
