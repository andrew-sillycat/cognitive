<template>
  <section class="properties" aria-label="属性目录">
    <header class="bar">
      <div class="title-group">
        <h1>属性目录</h1>
        <span v-if="draft" class="sub">{{ visible.length }} 项属性 · {{ draft.domain }} {{ draft.version }}</span>
        <span v-if="draft" class="pill">草稿修订 {{ draft.revision }}</span>
      </div>
      <button type="button" class="refresh-btn" :disabled="loading" @click="load">刷新</button>
    </header>

    <label v-if="draft" class="search">
      <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
      <input
        v-model="filters.property"
        type="search"
        aria-label="搜索属性名称、标识、对象或类型"
        placeholder="搜索属性名称、标识、对象或类型"
      />
      <button v-if="filters.property || ownerFilter" type="button" class="clear-btn" @click="clearFilters">清除筛选</button>
    </label>

    <div v-if="draft && orderedOwners.length && orderedOwners.length <= 16" class="filters" role="group" aria-label="按所属对象筛选">
      <button type="button" :class="{ active: !ownerFilter }" @click="ownerFilter = ''">全部对象</button>
      <button
        v-for="e in orderedOwners"
        :key="e.key"
        type="button"
        :class="{ active: ownerFilter === e.key }"
        @click="ownerFilter = ownerFilter === e.key ? '' : e.key"
      >
        <OntologyBadge :kind="e.key" :size="17" />{{ e.label }}
      </button>
    </div>

    <p v-if="loading" class="state-msg" role="status">正在读取共享草稿…</p>
    <p v-else-if="error" class="state-msg err" role="alert">{{ error }}</p>
    <div v-else-if="draft" class="catalog-split">
      <div class="catalog">
        <div class="toolbar">
          <div class="toolbar-stats">
            <span role="status">{{ hasFilter ? '匹配' : '共' }} <b>{{ visible.length }}</b> 项</span>
            <span class="stat-chip">主键 <b>{{ propStats.pkCount }}</b></span>
            <span class="stat-chip">必填 <b>{{ propStats.reqCount }}</b></span>
            <span class="stat-chip">已绑底表列 <b>{{ propStats.mappedCount }}</b></span>
            <span class="stat-chip">关联术语 <b>{{ propStats.termCount }}</b></span>
          </div>
          <select v-if="orderedOwners.length > 16" v-model="ownerFilter" aria-label="按所属对象筛选">
            <option value="">全部对象（{{ orderedOwners.length }}）</option>
            <option v-for="e in orderedOwners" :key="e.key" :value="e.key">{{ e.label }} · {{ e.key }}</option>
          </select>
        </div>
        <div v-if="visible.length" class="rows-body">
          <div class="columns" aria-hidden="true">
            <span>属性名称</span><span>所属对象</span><span>类型</span><span>约束</span>
          </div>
          <router-link
            v-for="{ owner, property, type } in propertyPage.items"
            :key="owner.key + '.' + property.key"
            class="item"
            :class="{ previewed: previewRow && previewRow.owner.key === owner.key && previewRow.property.key === property.key }"
            :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: owner.key, focusProperty: property.key, modelBase: draft.base } }"
            @mouseenter="previewId = owner.key + '.' + property.key"
            @focus="previewId = owner.key + '.' + property.key"
          >
            <span class="name">
              <strong>{{ property.label }}</strong>
              <code v-if="property.key !== property.label">{{ property.key }}</code>
            </span>
            <span class="owner">
              <OntologyBadge :kind="owner.key" :size="20" />
              <span class="owner-text">
                <span>{{ owner.label }}</span>
                <code v-if="owner.key !== owner.label">{{ owner.key }}</code>
              </span>
            </span>
            <span class="type-col">
              <code class="type">{{ type }}</code>
              <span v-if="property.term_ref" class="vt-tag" :title="`关联业务术语 · ${property.term_ref}`">
                <OntologyBadge :kind="property.term_ref" resource="property" :size="14" />
                {{ property.term_ref }}
              </span>
            </span>
            <span class="constraint">
              <span v-if="owner.primary_keys.includes(property.key)" class="tag pk">主键</span>
              <span v-else>{{ property.required ? '必填' : '可选' }}</span>
            </span>
            <svg class="arrow" aria-hidden="true" viewBox="0 0 16 16"><path d="m6 3 5 5-5 5" /></svg>
          </router-link>
        </div>
        <p v-else class="state-msg empty-fill" role="status">{{ hasFilter ? '没有匹配的属性。' : '共享草稿中暂无对象属性。' }}</p>
        <div class="pager-pin">
          <ListPagination v-bind="propertyPage.controls" label="属性目录分页" />
        </div>
      </div>

      <aside class="prop-inspector" aria-label="属性契约与类型分布巡检">
        <div v-if="previewRow" class="inspector-card main-card">
          <div class="insp-head">
            <OntologyBadge :kind="previewRow.owner.key" :size="32" />
            <div class="insp-title">
              <h2>{{ previewRow.property.label }}</h2>
              <code>{{ previewRow.owner.key }}.{{ previewRow.property.key }}</code>
            </div>
          </div>
          <p class="insp-desc">{{ previewRow.property.description || '尚未填写字段业务口径说明，可在对象详情中补充。' }}</p>

          <div class="kv-grid">
            <div class="kv-box">
              <span>所属对象</span>
              <b>{{ previewRow.owner.label }}</b>
            </div>
            <div class="kv-box">
              <span>值类型</span>
              <code>{{ previewRow.type }}</code>
            </div>
            <div class="kv-box">
              <span>约束级别</span>
              <b>{{ previewRow.owner.primary_keys.includes(previewRow.property.key) ? '主键标识' : previewRow.property.required ? '必填属性' : '可选属性' }}</b>
            </div>
            <div class="kv-box">
              <span>来源物理列</span>
              <code>{{ previewRow.property.source_column || '未映射底表列' }}</code>
            </div>
            <div class="kv-box">
              <span>逻辑数据集</span>
              <code>{{ previewRow.owner.data_source || '未绑数据集' }}</code>
            </div>
            <div class="kv-box">
              <span>标准术语引用</span>
              <code>{{ previewRow.property.term_ref || '未绑定术语' }}</code>
            </div>
          </div>

          <div class="insp-actions">
            <router-link
              class="insp-btn primary"
              :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: previewRow.owner.key, focusProperty: previewRow.property.key, modelBase: draft.base } }"
            >
              在所属对象中编辑 →
            </router-link>
            <router-link
              class="insp-btn"
              :to="{ name: 'CognitivePropertyDetail', params: { entityType: previewRow.owner.key, propertyKey: previewRow.property.key }, query: context }"
            >
              查看属性血缘专页 ↗
            </router-link>
          </div>
        </div>

        <div class="inspector-card dist-card">
          <div class="dist-head">
            <h3>数据类型分布</h3>
            <span>点击按类型快速筛选</span>
          </div>
          <div class="dist-list">
            <button
              v-for="bucket in typeDistribution"
              :key="bucket.type"
              type="button"
              class="dist-chip"
              :class="{ active: filters.property.trim().toLowerCase() === bucket.type.toLowerCase() }"
              @click="filters.property = filters.property.trim().toLowerCase() === bucket.type.toLowerCase() ? '' : bucket.type"
            >
              <code>{{ bucket.type }}</code>
              <b>{{ bucket.count }}</b>
            </button>
          </div>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { knownObjectKinds } from '../composables/objectTone'
import { useLocalList } from '../composables/useLocalList'
import { computed, inject, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { DesignError, getOntologyDraft, type OntologyDraft } from '../api/ontologyDesign.api'
import { catalogFiltersKey, definitionCountsKey, emptyCatalogFilters, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const filters = inject(catalogFiltersKey, () => reactive(emptyCatalogFilters()), true)
const counts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey)
const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const error = ref('')
const ownerFilter = ref('')
const previewId = ref('')

const rank = (kind = '') => Object.keys(knownObjectKinds).indexOf(kind) + 1 || 99
const orderedOwners = computed(() => [...(draft.value?.entities ?? [])].sort((a, b) => rank(a.key) - rank(b.key)))
const hasFilter = computed(() => !!filters.property.trim() || !!ownerFilter.value)

function clearFilters() {
  filters.property = ''
  ownerFilter.value = ''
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
    (!term || row.search.includes(term)),
  )
})

const propertyPage = useLocalList(() => visible.value, () => [filters.property, ownerFilter.value], () => filters.pages.property)

const previewRow = computed(() => {
  const items = propertyPage.items
  if (!items.length) return undefined
  return items.find(r => r.owner.key + '.' + r.property.key === previewId.value) ?? items[0]
})

const propStats = computed(() => {
  const list = visible.value
  return {
    pkCount: list.filter(r => r.owner.primary_keys.includes(r.property.key)).length,
    reqCount: list.filter(r => r.property.required).length,
    mappedCount: list.filter(r => Boolean(r.property.source_column)).length,
    termCount: list.filter(r => Boolean(r.property.term_ref)).length,
  }
})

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
.bar { margin-bottom: 11px; }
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
.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 10px;
}
.filters button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 8px;
  border: 1px solid transparent;
  border-radius: 5px;
  background: transparent;
  color: var(--ink-main);
  font: 12px/1.3 inherit;
  cursor: pointer;
}
.filters button:hover { background: var(--surface); }
.filters button.active {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 22%, transparent);
  font-weight: 650;
}
.catalog-split {
  margin-top: 10px;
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
.rows-body { display: flex; flex-direction: column; flex: 1; }
.empty-fill { flex: 1; display: flex; align-items: center; justify-content: center; }
.pager-pin { margin-top: auto; border-top: 1px solid var(--border); background: var(--surface-2); }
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
  min-height: 58px;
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
