<template>
  <section class="contracts" :aria-label="title">
    <header class="bar">
      <div class="title-group">
        <h1>{{ title }}</h1>
        <span class="scope"><template v-if="model">{{ model.domain }} {{ model.version }} · </template>生效模型 · 只读</span>
      </div>
      <div class="bar-actions">
        <router-link class="draft-link" :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', manageInterfaces: '1' } }">
          在草稿中管理接口 →
        </router-link>
        <button type="button" class="refresh-btn" :disabled="loading" @click="load">刷新</button>
      </div>
    </header>
    <p class="intro">{{ shared
      ? '按声明接口查看共享属性。同名属性不会自动合并。'
      : '接口可供多种对象实现。选择对象名称可查看其草稿定义。' }}</p>

    <label v-if="model" class="search">
      <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
      <input
        v-model="filters[shared ? 'shared' : 'interfaces']"
        type="search"
        aria-label="搜索接口、共享属性或实现对象"
        placeholder="搜索接口、共享属性或实现对象"
      />
      <span class="count-status" role="status">{{ term ? '匹配' : '共' }} {{ rows.length }} 项</span>
    </label>

    <p v-if="loading" class="state-msg" role="status">正在读取生效模型…</p>
    <p v-else-if="error" class="state-msg err" role="alert">{{ error }}</p>
    <div v-else-if="model" class="catalog">
      <div v-if="focus" class="tools">
        <span>声明接口 · <b>{{ focus }}</b></span>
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
            <div class="primary-cell">
              <OntologyBadge :kind="property" resource="shared" :size="24" />
              <strong><code>{{ property }}</code></strong>
            </div>
            <div>
              <router-link class="iface-link" :to="{ name: 'CognitiveOntologyInterfaces', query: { ...context, interface: contract.name } }">
                <OntologyBadge :kind="contract.name" resource="interface" :size="18" />
                <span>{{ contract.alias || contract.name }}<code v-if="contract.alias !== contract.name">{{ contract.name }}</code></span>
              </router-link>
            </div>
          </template>
          <template v-else>
            <div class="primary-cell">
              <OntologyBadge :kind="contract.name" resource="interface" :size="26" />
              <div>
                <strong>{{ contract.alias || contract.name }}</strong>
                <code v-if="contract.alias !== contract.name">{{ contract.name }}</code>
              </div>
            </div>
            <div>
              <span class="mobile">共享属性</span>
              <span v-if="!contract.shared_properties.length" class="sub">未声明</span>
              <div v-else class="chip-list">
                <router-link v-for="key in contract.shared_properties" :key="key" class="prop-chip"
                  :to="{ name: 'CognitiveSharedProperties', query: { ...context, interface: contract.name } }">
                  {{ key }}
                </router-link>
              </div>
            </div>
          </template>
          <div>
            <span class="mobile">实现对象</span>
            <span v-if="!contract.implementations.length" class="sub">暂无实现对象</span>
            <div v-else class="chip-list">
              <router-link v-for="entity in contract.implementations" :key="entity" class="entity-chip" :title="'查看对象草稿 · ' + entity"
                :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: entity } }">
                <OntologyBadge :kind="entity" :size="18" />
                <span>{{ entityLabels.get(entity) || entity }}</span>
              </router-link>
            </div>
          </div>
        </article>
      </template>
      <ListPagination v-bind="page.controls" :label="title + '分页'" />
    </div>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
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
  --soft: #f3f5f8;
  --surface: #ffffff;
  --surface-2: #f7f9fc;
  --ink-main: #18263b;
  --ink-sub: #54667a;
  --border: #dee4eb;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  box-sizing: border-box;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(12px, 1.8vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
html[data-theme='dark'] .contracts {
  --soft: #111827;
  --surface: #1b2433;
  --surface-2: #151e2c;
  --ink-main: #e6edf6;
  --ink-sub: #a3b2c7;
  --border: #313e52;
  --accent: #8cb4ff;
}
* { box-sizing: border-box; }
.bar, .title-group, .tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
}
h1, p { margin: 0; }
h1 { font-size: 18px; font-weight: 680; }
.scope, .intro, .sub, .tools, .empty, .columns, code, .mobile, .count-status { color: var(--ink-sub); font-size: 12px; }
.scope {
  padding: 2px 8px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface);
  font-size: 11.5px;
}
.intro { margin: 6px 0 11px; }
.bar-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.draft-link {
  display: inline-flex;
  align-items: center;
  padding: 6px 11px;
  border-radius: 6px;
  border: 1px solid color-mix(in srgb, var(--accent) 30%, var(--border));
  background: var(--wash);
  color: var(--accent);
  font: 560 12.5px/1.4 inherit;
  text-decoration: none;
}
.draft-link:hover { border-color: var(--accent); }
.refresh-btn {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
  border-radius: 6px;
  padding: 6px 12px;
  font: 550 12.5px/1.4 inherit;
  cursor: pointer;
}
.refresh-btn:hover:enabled { border-color: var(--accent); color: var(--accent); }
:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }
.search {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 40px;
  padding: 0 12px;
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
.state-msg { text-align: center; padding: 28px 14px; color: var(--ink-sub); }
.state-msg.err { color: var(--danger, #b63737); }
.catalog {
  margin-top: 10px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
}
.tools, .empty { padding: 10px 16px; }
.tools { border-bottom: 1px solid var(--border); }
.empty { text-align: center; padding-block: 30px; }
.empty a { display: inline-block; margin-top: 8px; }
.columns, article {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr) minmax(0, 1fr);
  gap: 14px;
  align-items: center;
  padding: 11px 16px;
  border-top: 1px solid var(--border);
}
.columns { border-top: 0; padding-block: 8px; background: var(--surface-2); font-size: 11.5px; font-weight: 600; }
article:hover { background: var(--wash); }
.primary-cell { display: flex; align-items: center; gap: 10px; min-width: 0; }
.iface-link { display: inline-flex; align-items: center; gap: 7px; }
.chip-list { display: flex; flex-wrap: wrap; gap: 6px; }
.entity-chip, .prop-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 8px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  font-size: 12px;
  text-decoration: none;
}
.entity-chip:hover, .prop-chip:hover {
  border-color: var(--accent);
  color: var(--accent);
  text-decoration: none;
}
code { display: block; font: 11.5px/1.5 ui-monospace, SFMono-Regular, Consolas, monospace; }
strong { font-size: 13.5px; font-weight: 640; }
strong code { color: var(--ink-main); font-weight: 640; font-size: 13px; }
a { color: var(--accent); text-decoration: none; }
a:hover { text-decoration: underline; }
.mobile { display: none; }
@container (max-width: 510px) {
  .columns { display: none; }
  article { grid-template-columns: minmax(0, 1fr); gap: 8px; }
  .mobile { display: block; margin-bottom: 4px; }
  .tools { padding-inline: 12px; }
}
</style>
