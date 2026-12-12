<template>
  <section class="contracts" :aria-label="title">
    <header>
      <div>
        <div class="scope"><template v-if="model">{{ model.domain }} {{ model.version }} · </template>生效模型 · 只读</div>
        <h1>{{ title }}</h1>
      </div>
      <button type="button" :disabled="loading" @click="load">刷新</button>
    </header>
    <p class="intro">{{ shared
      ? '按声明接口查看共享属性。同名属性不会自动合并。'
      : '接口可供多种对象实现。选择对象名称可查看其草稿定义。' }}</p>
    <p v-if="loading" role="status">正在读取生效模型…</p>
    <p v-else-if="error" role="alert">{{ error }}</p>
    <div v-else-if="model" class="catalog">
      <div class="tools">
        <input v-model="filters[shared ? 'shared' : 'interfaces']" type="search"
          aria-label="搜索接口、共享属性或实现对象" placeholder="搜索接口、共享属性或实现对象" />
        <span role="status">{{ term ? '匹配' : '共' }} {{ rows.length }} 项</span>
      </div>
      <div v-if="focus" class="tools">
        <span>声明接口 · {{ focus }}</span>
        <router-link :to="{ path: route.path, query: context }">查看全部</router-link>
      </div>
      <div v-if="!rows.length" class="empty" role="status">
        <p v-if="term || focus">没有匹配的{{ title }}。</p>
        <template v-else-if="shared">
          <p>当前生效模型尚未声明共享属性。</p>
          <router-link :to="{ name: 'CognitiveOntologyInterfaces', query: context }">查看接口类型 →</router-link>
        </template>
        <p v-else>当前生效模型未定义接口。</p>
      </div>
      <template v-else>
        <div class="columns" aria-hidden="true">
          <span>{{ shared ? '共享属性标识' : '接口名称' }}</span>
          <span>{{ shared ? '声明接口' : '共享属性' }}</span>
          <span>实现对象</span>
        </div>
        <article v-for="{ contract, property } in page.items" :key="JSON.stringify([contract.name, property])">
          <template v-if="shared">
            <strong><code>{{ property }}</code></strong>
            <router-link :to="{ name: 'CognitiveOntologyInterfaces', query: { ...context, interface: contract.name } }">
              {{ contract.alias || contract.name }}<code v-if="contract.alias !== contract.name">{{ contract.name }}</code>
            </router-link>
          </template>
          <template v-else>
            <div>
              <strong>{{ contract.alias || contract.name }}</strong>
              <code v-if="contract.alias !== contract.name">{{ contract.name }}</code>
            </div>
            <div>
              <span class="mobile">共享属性</span>
              <span v-if="!contract.shared_properties.length" class="sub">未声明</span>
              <router-link v-for="key in contract.shared_properties" :key="key"
                :to="{ name: 'CognitiveSharedProperties', query: { ...context, interface: contract.name } }">
                {{ key }}
              </router-link>
            </div>
          </template>
          <div>
            <span class="mobile">实现对象</span>
            <span v-if="!contract.implementations.length" class="sub">暂无实现对象</span>
            <router-link v-for="entity in contract.implementations" :key="entity" :title="'查看对象草稿 · ' + entity"
              :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: entity } }">
              {{ entityLabels.get(entity) || entity }}
            </router-link>
          </div>
        </article>
      </template>
      <ListPagination v-bind="page.controls" :label="title + '分页'" />
    </div>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { computed, inject, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { operationalApi, OperationalApiError, type OperationalOverviewResponse } from '../api/operational.api'
import { catalogFiltersKey, emptyCatalogFilters, resourceCountsKey } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const shared = computed(() => route.name === 'CognitiveSharedProperties')
const title = computed(() => shared.value ? '共享属性' : '接口类型')
const context = computed(() => workspaceQuery(route.query))
const filters = inject(catalogFiltersKey, () => reactive(emptyCatalogFilters()), true)
const counts = inject(resourceCountsKey)
const model = shallowRef<Pick<OperationalOverviewResponse, 'domain' | 'version' | 'interfaces' | 'entity_types'>>()
const loading = ref(false)
const error = ref('')
const contracts = computed(() => model.value?.interfaces || [])
const entityLabels = computed(() => new Map(model.value?.entity_types.map(e => [e.name, e.alias])))
const term = computed(() => (shared.value ? filters.shared : filters.interfaces).trim().toLowerCase())
const focus = computed(() => typeof route.query.interface === 'string' ? route.query.interface : '')
// Each declaration belongs to one interface. Equal names do not imply a global shared identity or a binding.
const rows = computed(() => contracts.value.flatMap(contract => {
  if (focus.value && contract.name !== focus.value) return []
  const keys = shared.value ? contract.shared_properties : ['']
  const names = contract.implementations.flatMap(id => [id, entityLabels.value.get(id)])
  const search = [contract.name, contract.alias, ...names, ...(shared.value ? [] : contract.shared_properties)].join(' ').toLowerCase()
  return keys.filter(key => search.includes(term.value) || key.toLowerCase().includes(term.value))
    .map(property => ({ contract, property }))
}))

const interfacePage = useLocalList(() => shared.value ? [] : rows.value, () => filters.interfaces, () => filters.pages.interfaces)
const sharedPage = useLocalList(() => shared.value ? rows.value : [], () => filters.shared, () => filters.pages.shared)
const page = computed(() => shared.value ? sharedPage : interfacePage)
watch(focus, () => { filters.pages[shared.value ? 'shared' : 'interfaces'].offset = 0 })

let request = 0
async function load() {
  const id = ++request
  model.value = undefined
  if (counts) counts.interfaces = counts.shared = undefined
  error.value = ''
  loading.value = true
  try {
    const { domain, version, interfaces, entity_types } = await operationalApi.getOverview()
    if (id !== request) return
    if (!Array.isArray(interfaces) || !Array.isArray(entity_types) ||
        interfaces.some(i => !i.name || !Array.isArray(i.shared_properties) || !Array.isArray(i.implementations))) {
      error.value = '服务未返回完整的接口定义，请检查模型服务后刷新。'
      return
    }
    model.value = { domain, version, interfaces, entity_types }
    if (counts) {
      counts.interfaces = interfaces.length
      counts.shared = interfaces.reduce((n, i) => n + i.shared_properties.length, 0)
    }
  } catch (reason) {
    if (id !== request) return
    error.value = reason instanceof OperationalApiError && [401, 403].includes(reason.status)
      ? '当前账号无权查看生效模型。' : '生效模型暂时不可用，请刷新重试。'
  } finally {
    if (id === request) loading.value = false
  }
}

watch(() => JSON.stringify(context.value), () => {
  if (shared.value || route.name === 'CognitiveOntologyInterfaces') void load()
}, { immediate: true })
watch(() => [route.name, focus.value], ([, name]) => {
  if (name) filters[shared.value ? 'shared' : 'interfaces'] = ''
}, { immediate: true })
onBeforeUnmount(() => { request++ })
</script>

<style scoped>
.contracts {
  container-type: inline-size;
  padding: clamp(14px, 2.2vw, 30px);
  color: var(--ink);
  font-size: 14px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
header, .tools { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
h1, p { margin: 0; }
h1 { font-size: 25px; }
.scope, .intro, .sub, .tools, .empty, .columns, code, .mobile { color: var(--muted); font-size: 13px; }
.intro { margin: 14px 0 20px; }
.catalog, input, button { background: var(--panel); border: 1px solid var(--line); border-radius: 9px; }
.catalog { overflow: hidden; }
input, button { color: var(--ink); padding: 8px 12px; font: inherit; border-radius: 6px; }
input { width: min(78%, 320px); min-width: 0; }
button { flex: none; cursor: pointer; font-size: 13px; }
:focus-visible { outline: 2px solid var(--source); outline-offset: 1px; }
.tools, .empty { padding: 14px 18px; }
.empty { text-align: center; padding-block: 34px; }
.empty a { margin-top: 10px; }
.columns, article {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr) minmax(0, 1fr);
  gap: 16px;
  padding: 14px 18px;
  border-top: 1px solid var(--line);
}
.columns { padding-block: 9px; background: var(--paper-2); font-size: 12px; }
code, a { display: block; }
code { font: 12px/1.65 ui-monospace, SFMono-Regular, Consolas, monospace; }
strong code { color: inherit; font-weight: 600; font-size: 13px; }
a { color: var(--source); text-decoration: none; padding-block: 2px; }
a:hover { text-decoration: underline; }
.mobile { display: none; }
@container (max-width: 510px) {
  .columns { display: none; }
  article { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  .mobile { display: block; }
  .tools { padding-inline: 10px; }
}
</style>
