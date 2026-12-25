<template>
  <section class="contracts oma-page" :aria-label="title">
    <!-- ======================================================================= -->
    <!-- STATE 1: FULL-WIDTH BORDERLESS CATALOG (Interfaces or Shared Props)     -->
    <!-- ======================================================================= -->
    <template v-if="shared || !selectedInterface">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>{{ title }}</h1>
          <span class="oma-count">({{ rows.length }})</span>
          <span v-if="model" class="oma-badge ok">{{ model.domain }} {{ model.version }} · 生效模型</span>
        </div>

        <div class="oma-tools">
          <select
            v-if="shared && contracts.length"
            :value="focus"
            class="oma-select"
            aria-label="按声明接口筛选"
            @change="setInterfaceFilter(($event.target as HTMLSelectElement).value)"
          >
            <option value="">全部声明接口 ({{ contracts.length }})</option>
            <option v-for="c in contracts" :key="c.name" :value="c.name">
              {{ c.alias || c.name }} ({{ c.shared_properties.length }})
            </option>
          </select>

          <label class="oma-search">
            <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model="filters[shared ? 'shared' : 'interfaces']"
              type="search"
              aria-label="搜索接口、共享属性或实现对象"
              placeholder="搜索接口、共享属性或实现对象…"
            />
          </label>

          <router-link
            class="oma-btn"
            :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', manageInterfaces: '1' } }"
          >
            在草稿中管理接口 →
          </router-link>
          <button type="button" class="oma-btn" :disabled="loading" @click="load">刷新</button>
        </div>
      </header>

      <div v-if="loading" class="oma-empty" role="status">正在读取生效模型…</div>
      <div v-else-if="error" class="oma-empty" role="alert">{{ error }}</div>

      <template v-else-if="model">
        <div v-if="!rows.length" class="oma-empty" role="status">
          <OntologyBadge :resource="shared ? 'shared' : 'interface'" :size="32" />
          <strong>{{ term || focus ? `没有匹配的${title}` : `当前生效模型未定义${title}` }}</strong>
          <router-link v-if="shared && !term && !focus" class="oma-btn" :to="{ name: 'CognitiveOntologyInterfaces', query: context }">
            查看接口类型 →
          </router-link>
        </div>

        <template v-else>
          <div class="oma-table-wrap">
            <table class="oma-table" :aria-label="title + '检索表'">
              <thead>
                <tr>
                  <th>{{ shared ? '共享属性标识' : '接口契约名称' }}</th>
                  <th>{{ shared ? '所属声明接口' : '声明共享属性' }}</th>
                  <th>多态实现对象</th>
                  <th v-if="!shared" class="col-right">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="{ contract, property } in page.items"
                  :key="JSON.stringify([contract.name, property])"
                  @click="!shared && openInterfaceDetail(contract.name)"
                >
                  <template v-if="shared">
                    <td>
                      <div class="oma-name-cell">
                        <OntologyBadge :kind="property" resource="shared" :size="22" />
                        <div class="oma-name-stack">
                          <strong><code>{{ property }}</code></strong>
                          <code class="oma-mono">覆盖 {{ contract.implementations.length }} 类实现对象</code>
                        </div>
                      </div>
                    </td>
                    <td>
                      <router-link class="iface-link" :to="{ name: 'CognitiveOntologyInterfaces', query: { ...context, interface: contract.name } }">
                        <OntologyBadge :kind="contract.name" resource="interface" :size="18" />
                        <span>{{ contract.alias || contract.name }}</span>
                        <code v-if="contract.alias && contract.alias !== contract.name">{{ contract.name }}</code>
                      </router-link>
                    </td>
                  </template>

                  <template v-else>
                    <td>
                      <div class="oma-name-cell">
                        <OntologyBadge :kind="contract.name" resource="interface" :size="24" />
                        <div class="oma-name-stack">
                          <strong>{{ contract.alias || contract.name }}</strong>
                          <code>{{ contract.name }}</code>
                        </div>
                      </div>
                    </td>
                    <td>
                      <span v-if="!contract.shared_properties.length" class="sub">未声明共享属性</span>
                      <div v-else class="chip-list" @click.stop>
                        <router-link
                          v-for="key in contract.shared_properties"
                          :key="key"
                          class="prop-chip"
                          :to="{ name: 'CognitiveSharedProperties', query: { ...context, interface: contract.name } }"
                        >
                          <code>{{ key }}</code>
                        </router-link>
                      </div>
                    </td>
                  </template>

                  <td @click.stop>
                    <span v-if="!contract.implementations.length" class="sub">暂无实现对象</span>
                    <div v-else class="chip-list">
                      <router-link
                        v-for="entity in contract.implementations"
                        :key="entity"
                        class="entity-chip"
                        :style="{ '--hue': objectTone(entity) }"
                        :title="'查看对象草稿 · ' + entity"
                        :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: entity } }"
                      >
                        <OntologyBadge :kind="entity" :size="16" />
                        <span>{{ entityLabels.get(entity) || entity }}</span>
                      </router-link>
                    </div>
                  </td>

                  <td v-if="!shared" class="col-right" @click.stop>
                    <button type="button" class="oma-btn" @click="openInterfaceDetail(contract.name)">打开 →</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <ListPagination v-bind="page.controls" :label="title + '分页'" />
        </template>
      </template>
    </template>

    <!-- ======================================================================= -->
    <!-- STATE 2: PALANTIR OMA SINGLE-INTERFACE DETAIL (1:1 Facility View)       -->
    <!-- ======================================================================= -->
    <template v-else-if="selectedInterface">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>{{ interfaceTabTitle }}</h1>
          <code class="oma-mono">{{ selectedInterface.name }}</code>
          <span class="oma-badge ok">生效模型 · 只读</span>
        </div>

        <div class="oma-tools">
          <router-link
            class="oma-btn primary"
            :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', manageInterfaces: '1' } }"
          >
            在草稿中管理接口映射 →
          </router-link>
        </div>
      </header>

      <div v-if="activeDetailTab === 'overview'" class="oma-section-body" aria-label="接口概览">
        <div class="oma-kv-table">
          <div class="oma-kv-cell">
            <span>接口显示名</span>
            <b>{{ selectedInterface.alias || selectedInterface.name }}</b>
          </div>
          <div class="oma-kv-cell">
            <span>API 标识</span>
            <code>{{ selectedInterface.name }}</code>
          </div>
          <div class="oma-kv-cell">
            <span>声明共享属性</span>
            <b>{{ selectedInterface.shared_properties.length }} 项</b>
          </div>
          <div class="oma-kv-cell">
            <span>多态实现对象</span>
            <b>{{ selectedInterface.implementations.length }} 类对象</b>
          </div>
        </div>
      </div>

      <div v-else-if="activeDetailTab === 'shared_props'" class="oma-section-body" aria-label="接口共享属性">
        <div v-if="selectedInterface.shared_properties.length" class="oma-table-wrap">
          <table class="oma-table">
            <thead>
              <tr>
                <th>共享属性标识</th>
                <th>所属接口</th>
                <th>多态实现覆盖</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="propKey in selectedInterface.shared_properties" :key="propKey">
                <td>
                  <div class="oma-name-cell">
                    <OntologyBadge :kind="propKey" resource="shared" :size="20" />
                    <code class="oma-mono">{{ propKey }}</code>
                  </div>
                </td>
                <td><code>{{ selectedInterface.name }}</code></td>
                <td>{{ selectedInterface.implementations.length }} 类对象实现</td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="sub">当前接口尚未声明共享属性。</p>
      </div>

      <div v-else-if="activeDetailTab === 'implementations'" class="oma-section-body" aria-label="多态实现对象">
        <div v-if="selectedInterface.implementations.length" class="oma-table-wrap">
          <table class="oma-table">
            <thead>
              <tr>
                <th>实现对象类型</th>
                <th>API 标识</th>
                <th class="col-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="entity in selectedInterface.implementations" :key="entity">
                <td>
                  <div class="oma-name-cell">
                    <OntologyBadge :kind="entity" :size="22" />
                    <strong>{{ entityLabels.get(entity) || entity }}</strong>
                  </div>
                </td>
                <td><code class="oma-mono">{{ entity }}</code></td>
                <td class="col-right">
                  <router-link
                    class="oma-btn"
                    :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', copilotEntity: entity } }"
                  >
                    查看对象定义 →
                  </router-link>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="sub">当前接口暂无实现对象。</p>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { objectTone } from '../composables/objectTone'
import { useOntologyDetailNav } from '../composables/ontologyDetailNav'
import { useLocalList } from '../composables/useLocalList'
import { computed, inject, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { operationalApi, OperationalApiError, type OperationalOverviewResponse } from '../api/operational.api'
import { catalogFiltersKey, emptyCatalogFilters, resourceCountsKey } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const router = useRouter()
const shared = computed(() => route.name === 'CognitiveSharedProperties')
const title = computed(() => (shared.value ? '共享属性' : '接口类型'))
const context = computed(() => workspaceQuery(route.query))
const filters = inject(catalogFiltersKey, () => reactive(emptyCatalogFilters()), true)
const counts = inject(resourceCountsKey)
const model = shallowRef<Pick<OperationalOverviewResponse, 'domain' | 'version' | 'interfaces' | 'entity_types'>>()
const loading = ref(false)
const error = ref('')
const contracts = computed(() => model.value?.interfaces || [])
const entityLabels = computed(() => new Map(model.value?.entity_types.map(e => [e.name, e.alias])))
const term = computed(() => (shared.value ? filters.shared : filters.interfaces).trim().toLowerCase())
const focus = computed(() => (typeof route.query.interface === 'string' ? route.query.interface : ''))

type InterfaceDetailTab = 'overview' | 'shared_props' | 'implementations'
const activeDetailTab = ref<InterfaceDetailTab>('overview')
const selectedInterface = computed(() =>
  !shared.value && focus.value ? contracts.value.find(c => c.name === focus.value) ?? null : null,
)
const interfaceTabTitle = computed(() => {
  switch (activeDetailTab.value) {
    case 'overview': return '接口概览'
    case 'shared_props': return '声明共享属性'
    case 'implementations': return '多态实现对象'
  }
})

function setInterfaceFilter(name: string) {
  const nextQuery: Record<string, any> = { ...context.value }
  if (name) nextQuery.interface = name
  void router.replace({ query: nextQuery })
}

function openInterfaceDetail(name: string) {
  activeDetailTab.value = 'overview'
  void router.replace({ query: { ...context.value, interface: name } })
}

function backToInterfaces() {
  void router.replace({ query: context.value })
}

useOntologyDetailNav(() => {
  if (!selectedInterface.value) return null
  const iface = selectedInterface.value
  return {
    backLabel: '返回接口类型',
    title: iface.alias || iface.name,
    subtitle: iface.name,
    badgeKind: iface.name,
    badgeResource: 'interface',
    statusLabel: '生效模型',
    statusTone: 'ok',
    tabs: [
      { id: 'overview', label: '接口概览', icon: 'M4 6h16M4 12h16M4 18h10' },
      { id: 'shared_props', label: '声明共享属性', count: iface.shared_properties.length, icon: 'M12 2a10 10 0 1 0 10 10A10 10 0 0 0 12 2z' },
      { id: 'implementations', label: '多态实现对象', count: iface.implementations.length, icon: 'M12 2 2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5' },
    ],
    activeTab: activeDetailTab.value,
    onBack: backToInterfaces,
    onSelectTab: (tabId: string) => {
      activeDetailTab.value = tabId as InterfaceDetailTab
    },
  }
})

// Each declaration belongs to one interface. Equal names do not imply a global shared identity or a binding.
const rows = computed(() =>
  contracts.value.flatMap(contract => {
    if (focus.value && contract.name !== focus.value) return []
    const keys = shared.value ? contract.shared_properties : ['']
    const names = contract.implementations.flatMap(id => [id, entityLabels.value.get(id)])
    const search = [contract.name, contract.alias, ...names, ...(shared.value ? [] : contract.shared_properties)].join(' ').toLowerCase()
    return keys
      .filter(key => search.includes(term.value) || key.toLowerCase().includes(term.value))
      .map(property => ({ contract, property }))
  }),
)

const interfacePage = useLocalList(() => (shared.value ? [] : rows.value), () => filters.interfaces, () => filters.pages.interfaces)
const sharedPage = useLocalList(() => (shared.value ? rows.value : []), () => filters.shared, () => filters.pages.shared)
const page = computed(() => (shared.value ? sharedPage : interfacePage))
watch(focus, () => {
  filters.pages[shared.value ? 'shared' : 'interfaces'].offset = 0
})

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
    if (
      !Array.isArray(interfaces) ||
      !Array.isArray(entity_types) ||
      interfaces.some(i => !i.name || !Array.isArray(i.shared_properties) || !Array.isArray(i.implementations))
    ) {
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
    error.value =
      reason instanceof OperationalApiError && [401, 403].includes(reason.status)
        ? '当前账号无权查看生效模型。'
        : '生效模型暂时不可用，请刷新重试。'
  } finally {
    if (id === request) loading.value = false
  }
}

watch(
  () => JSON.stringify(context.value),
  () => {
    if (shared.value || route.name === 'CognitiveOntologyInterfaces') void load()
  },
  { immediate: true },
)
watch(
  () => [route.name, focus.value],
  ([, name]) => {
    if (name) filters[shared.value ? 'shared' : 'interfaces'] = ''
  },
  { immediate: true },
)
onBeforeUnmount(() => {
  request++
})
</script>

<style scoped>
.contracts {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-2: #f8f9fd;
  --ink-main: #182234;
  --ink-sub: #5a697e;
  --border: #dfe5ef;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  container-type: inline-size;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
html[data-theme='dark'] .contracts {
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
  gap: 12px;
  padding: 18px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.025);
}
.bar, .title-group, .bar-actions, .filter-row, .tools {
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
  font-weight: 600;
}
.status-pill.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.11);
  border-color: rgba(16, 185, 129, 0.28);
}
html[data-theme='dark'] .status-pill.ok { color: #34d399; }
.status-dot { width: 6.5px; height: 6.5px; border-radius: 999px; background: currentColor; }

.col-right { text-align: right; white-space: nowrap; }
.switch-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border-radius: 6px;
  color: var(--ink-sub);
  text-decoration: none;
  font-size: 12px;
  font-weight: 560;
}
.switch-pill.active {
  background: var(--surface);
  color: var(--accent);
  font-weight: 650;
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.08);
}

.draft-link, .refresh-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 12px;
  border-radius: 8px;
  font: 600 12.5px/1.3 inherit;
  text-decoration: none;
  cursor: pointer;
}
.draft-link {
  border: 1px solid color-mix(in srgb, var(--accent) 30%, var(--border));
  background: var(--wash);
  color: var(--accent);
}
.draft-link:hover { border-color: var(--accent); }
.refresh-btn {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
}
.refresh-btn:hover:enabled { border-color: var(--accent); color: var(--accent); background: var(--wash); }

.intro, .sub, .tools, .empty, .columns, .mobile, .count-status { color: var(--ink-sub); font-size: 12px; }
.summary-chips { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.metric-chip {
  padding: 4px 11px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  font-size: 12px;
  color: var(--ink-sub);
}
.metric-chip b { color: var(--ink-main); margin-left: 4px; }

.search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: min(340px, 100%);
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
.count-status { white-space: nowrap; }

:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; }

.state-msg {
  margin-top: 14px;
  text-align: center;
  padding: 28px 14px;
  border-radius: 14px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
}
.state-msg.err { color: var(--danger, #c62828); }

/* Catalog Table Card & Polymorphic Matrix Split */
.contracts-work {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}
@container (min-width: 1020px) {
  .contracts-work.has-aside {
    grid-template-columns: minmax(0, 1fr) 344px;
  }
}
.catalog {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  overflow: hidden;
}
.rows-wrap { display: flex; flex-direction: column; }
.poly-coverage-dock {
  margin-top: auto;
  padding: 14px 16px;
  border-top: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface-2) 65%, var(--surface));
  display: grid;
  gap: 10px;
}
.poly-dock-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 6px 12px;
}
.poly-dock-head strong { font-size: 12.5px; font-weight: 660; color: var(--ink-main); }
.poly-dock-head span { font-size: 11.5px; color: var(--ink-sub); }
.poly-dock-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}
@media (max-width: 900px) {
  .poly-dock-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
.poly-dock-tile {
  display: grid;
  gap: 4px;
  padding: 8px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface);
  text-decoration: none;
  color: inherit;
}
.poly-dock-tile:hover { border-color: var(--accent); }
.pdt-top { display: flex; align-items: center; justify-content: space-between; gap: 6px; }
.pdt-obj { display: inline-flex; align-items: center; gap: 6px; min-width: 0; }
.pdt-obj strong { font-size: 12px; font-weight: 650; color: var(--ink-main); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pdt-cnt { font-size: 11px; font-weight: 620; color: var(--accent); background: var(--wash); padding: 1px 7px; border-radius: 999px; flex: none; }
.poly-dock-tile small { font-size: 11px; color: var(--ink-sub); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.pager-pin { border-top: 1px solid var(--border); background: var(--surface-2); }
.poly-aside {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}
.aside-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px 18px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
}
.matrix-panel { flex: 1; }
.panel-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.panel-head h2, .guide-panel h3 { margin: 0; font-size: 14.5px; font-weight: 670; color: var(--ink-main); }
.panel-head span { font-size: 11.5px; color: var(--ink-sub); }
.panel-note { font-size: 12px; color: var(--ink-sub); line-height: 1.48; }
.matrix-list { display: grid; gap: 8px; }
.matrix-row {
  display: grid;
  gap: 6px;
  padding: 9px 11px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.matrix-entity { display: flex; align-items: center; gap: 8px; }
.matrix-entity strong { display: block; font-size: 12.5px; font-weight: 640; }
.matrix-entity code { display: block; font-size: 11px; }
.matrix-ifaces { display: flex; flex-wrap: wrap; gap: 5px; }
.matrix-tag {
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid color-mix(in srgb, var(--accent) 24%, var(--border));
  background: var(--wash);
  color: var(--accent);
  font-size: 11.5px;
  font-weight: 600;
}
.guide-list {
  margin: 0;
  padding-left: 16px;
  display: grid;
  gap: 6px;
  font-size: 12px;
  color: var(--ink-sub);
  line-height: 1.5;
}
.guide-list b { color: var(--ink-main); }
.tools {
  padding: 10px 18px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-2);
}
.clear-focus { color: var(--accent); text-decoration: none; font-weight: 600; }
.empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  text-align: center;
  padding: 36px 16px;
}

.columns, article.contract-row {
  display: grid;
  grid-template-columns: minmax(0, 1.1fr) minmax(0, 1.05fr) minmax(0, 1.25fr);
  gap: 16px;
  align-items: center;
  padding: 14px 20px;
  border-top: 1px solid var(--border);
}
.columns {
  border-top: 0;
  padding-block: 10px;
  background: var(--surface-2);
  font-size: 11.5px;
  font-weight: 650;
}
article.contract-row:hover { background: color-mix(in srgb, var(--accent) 4%, var(--surface)); }

.primary-cell { display: flex; align-items: center; gap: 11px; min-width: 0; }
.cell-meta { display: grid; gap: 2px; min-width: 0; }
.name-line { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.name-line strong { font-size: 14px; font-weight: 670; color: var(--ink-main); }
.api-chip {
  padding: 1px 7px;
  border-radius: 5px;
  border: 1px solid var(--border);
  background: var(--surface-2);
}
.prop-code { font-size: 13px; color: var(--accent); font-weight: 650; }

.iface-link {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--ink-main);
  text-decoration: none;
  font-weight: 560;
}
.iface-link:hover { border-color: var(--accent); color: var(--accent); }

.chip-list { display: flex; flex-wrap: wrap; gap: 6px; }
.prop-chip {
  display: inline-flex;
  align-items: center;
  padding: 3px 9px;
  border-radius: 6px;
  border: 1px solid color-mix(in srgb, var(--accent) 26%, var(--border));
  background: var(--wash);
  text-decoration: none;
}
.prop-chip code { color: var(--accent); font-weight: 620; }
.prop-chip:hover { border-color: var(--accent); }

.entity-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px;
  border-radius: 7px;
  border: 1px solid color-mix(in srgb, var(--hue, var(--accent)) 26%, var(--border));
  background: color-mix(in srgb, var(--hue, var(--accent)) 9%, var(--surface));
  color: var(--ink-main);
  text-decoration: none;
  font-size: 12px;
  font-weight: 580;
}
.entity-chip code { font-size: 10.5px; opacity: 0.85; }
.entity-chip:hover { border-color: var(--hue, var(--accent)); }

.mobile { display: none; }

@container (max-width: 720px) {
  .columns { display: none; }
  article.contract-row {
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
    padding: 14px 16px;
  }
  .mobile { display: block; margin-bottom: 4px; font-weight: 600; }
  .search { width: 100%; }
}
</style>
