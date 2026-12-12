<template>
  <section class="properties" aria-label="属性目录">
    <header>
      <div>
        <div v-if="draft" class="crumb">{{ draft.domain }} {{ draft.version }} · 共享草稿 · 修订 {{ draft.revision }}</div>
        <h1>属性目录</h1>
      </div>
      <button type="button" :disabled="loading" @click="load">刷新</button>
    </header>
    <p v-if="loading" role="status">正在读取共享草稿…</p>
    <p v-else-if="error" role="alert">{{ error }}</p>
    <div v-else-if="draft" class="catalog">
      <div class="toolbar">
        <label>
          <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7"/><path d="m15 15 6 6"/></svg>
          <input v-model="filters.property" type="search" aria-label="搜索属性名称、标识、对象或类型"
            placeholder="搜索属性名称、标识、对象或类型" />
        </label>
        <span role="status">{{ filters.property.trim() ? '匹配' : '共' }} {{ visible.length }} 项</span>
      </div>
      <template v-if="visible.length">
        <div class="columns" aria-hidden="true">
          <span>属性名称</span><span>所属对象</span><span>类型</span><span>约束</span>
        </div>
        <router-link v-for="{ owner, property, type } in propertyPage.items" :key="owner.key + '.' + property.key" class="item"
          :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: owner.key, focusProperty: property.key, modelBase: draft.base } }">
          <span class="name"><strong>{{ property.label }}</strong><code v-if="property.key !== property.label">{{ property.key }}</code></span>
          <span class="owner">{{ owner.label }}<code v-if="owner.key !== owner.label">{{ owner.key }}</code></span>
          <code class="type">{{ type }}</code>
          <span>{{ property.required ? '必填' : '可选' }}</span>
          <svg aria-hidden="true" viewBox="0 0 16 16"><path d="m6 3 5 5-5 5"/></svg>
        </router-link>
      </template>
      <p v-else role="status">{{ filters.property.trim() ? '没有匹配的属性。' : '共享草稿中暂无对象属性。' }}</p>
      <ListPagination v-bind="propertyPage.controls" label="属性目录分页" />
    </div>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { computed, inject, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { DesignError, getOntologyDraft, type OntologyDraft } from '../api/ontologyDesign.api'
import { catalogFiltersKey, definitionCountsKey, emptyCatalogFilters } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const filters = inject(catalogFiltersKey, () => reactive(emptyCatalogFilters()), true)
const counts = inject(definitionCountsKey)
const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const error = ref('')

const rows = computed(() => {
  const labels = new Map(draft.value?.structs.map(s => [s.key, s.label]))
  return draft.value?.entities.flatMap(owner => owner.properties.map(property => {
    const { struct_ref: struct, type: raw } = property
    const type = struct ? struct + (raw === 'struct[]' ? '[]' : '') : raw
    const search = [property.label, owner.key + '.' + property.key, owner.label, raw, type,
      struct && labels.get(struct), struct && (raw === 'struct[]' ? '结构体数组' : '结构体')].join(' ').toLowerCase()
    return { owner, property, type, search }
  })) ?? []
})
const visible = computed(() => {
  const term = filters.property.trim().toLowerCase()
  return term ? rows.value.filter(row => row.search.includes(term)) : rows.value
})

const propertyPage = useLocalList(() => visible.value, () => filters.property, () => filters.pages.property)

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
    if (filters.base !== doc.base) Object.assign(filters, emptyCatalogFilters(doc.base))
    draft.value = doc
    if (counts) counts.value = { entity: doc.entities.length, relation: doc.relations.length, struct: doc.structs.length }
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
  if (route.name === 'CognitiveOntologyProperties') void load()
}, { immediate: true })
onBeforeUnmount(() => {
  request++
  if (counts) counts.value = undefined
})
</script>

<style scoped>
.properties {
  container-type: inline-size;
  min-height: var(--app-content-height);
  box-sizing: border-box;
  padding: clamp(14px, 2.2vw, 30px);
  color: var(--ink);
  background: var(--paper);
  font-size: 13px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
header, .toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
header { margin-bottom: 18px; }
h1 { margin: 0; font-size: 25px; font-weight: 680; }
.crumb, .toolbar, p, code, .columns { color: var(--muted); }
p { text-align: center; margin: 0; padding: 30px 14px; }
p[role="alert"] { color: var(--danger); }
button, input { font: inherit; padding: 7px 13px; border: 1px solid var(--line); border-radius: 7px; background: var(--panel); color: var(--ink); }
button { flex: none; cursor: pointer; font-weight: 550; }
button:hover:enabled { border-color: var(--source); color: var(--source); }
:focus-visible { outline: 2px solid var(--source); outline-offset: -2px; }
.catalog { background: var(--panel); border: 1px solid var(--line); border-radius: 10px; overflow: hidden; }
.toolbar { padding: 12px 20px; border-bottom: 1px solid var(--line); }
.toolbar span { flex: none; }
label { display: flex; position: relative; align-items: center; width: min(340px, 100%); min-width: 0; }
svg { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 1.6; color: var(--muted); }
label svg { position: absolute; left: 10px; pointer-events: none; }
input { width: 100%; min-width: 0; box-sizing: border-box; padding-left: 33px; }
.columns, .item {
  display: grid;
  grid-template-columns: minmax(0, 1.5fr) minmax(0, 1.2fr) minmax(0, 1fr) 52px 16px;
  gap: 14px;
  align-items: center;
  padding: 10px 20px;
}
.columns { font-size: 12px; background: var(--paper-2); }
.item { min-height: 66px; box-sizing: border-box; border-top: 1px solid var(--line); text-decoration: none; color: inherit; }
.item:hover { background: var(--paper-2); }
.item:hover strong, .item:focus-visible strong { color: var(--source); }
strong { font-size: 14px; font-weight: 600; }
code { display: block; font: 12px/1.6 ui-monospace, SFMono-Regular, Consolas, monospace; }
.type { color: inherit; }
@container (max-width: 710px) {
  .columns, .item, .toolbar { gap: 10px; padding-inline: 14px; }
}
@container (max-width: 539px) {
  .columns { display: none; }
  .item { display: flex; flex-wrap: wrap; gap: 6px 14px; position: relative; padding: 14px 36px 14px 14px; }
  .name, .owner { width: 100%; }
  .owner { color: var(--muted); }
  .owner::before { content: '所属对象　'; }
  .owner code { display: inline; margin-left: 6px; }
  .item svg { position: absolute; right: 12px; top: calc(50% - 8px); }
}
@container (max-width: 374px) {
  .toolbar { flex-wrap: wrap; gap: 6px; }
}
</style>
