<template>
  <section class="contracts" :aria-label="title">
    <!-- Top Hero Governance & Polymorphic Summary Card -->
    <div class="hero-card">
      <header class="bar">
        <div class="title-group">
          <h1>{{ title }}</h1>
          <span class="subtitle-chip">
            {{ shared ? 'Shared properties · 跨对象多态共享字段契约' : 'Interfaces · 多态对象抽象契约与实现矩阵' }}
          </span>
          <span class="status-pill" :class="{ ok: Boolean(model) }">
            <i class="status-dot" aria-hidden="true" />
            <template v-if="model">{{ model.domain }} {{ model.version }} · </template>生效模型 · 只读
          </span>
        </div>
        <div class="bar-actions">
          <div class="mode-switch" role="group" aria-label="契约视角切换">
            <router-link
              class="switch-pill"
              :class="{ active: !shared }"
              :to="{ name: 'CognitiveOntologyInterfaces', query: context }"
            >
              接口类型 <small v-if="model">{{ contracts.length }}</small>
            </router-link>
            <router-link
              class="switch-pill"
              :class="{ active: shared }"
              :to="{ name: 'CognitiveSharedProperties', query: context }"
            >
              共享属性 <small v-if="model">{{ totalSharedCount }}</small>
            </router-link>
          </div>
          <router-link
            class="draft-link"
            :to="{ name: 'CognitiveOntologyDesign', query: { ...context, category: 'entity', manageInterfaces: '1' } }"
          >
            在草稿中管理接口 →
          </router-link>
          <button type="button" class="refresh-btn" :disabled="loading" @click="load">刷新</button>
        </div>
      </header>

      <p class="intro">
        {{ shared
          ? '按声明接口查看跨对象统一语义的共享属性契约。不同接口下的同名属性保持独立命名空间，不会隐式合并。'
          : '接口定义多态业务角色（如授信主体、担保提供方）的抽象属性契约，可供多种对象类型实现并被关系与行动统一消费。' }}
      </p>

      <div v-if="model" class="filter-row">
        <div class="summary-chips">
          <span class="metric-chip">接口契约 <b>{{ contracts.length }}</b></span>
          <span class="metric-chip">共享属性声明 <b>{{ totalSharedCount }}</b></span>
          <span class="metric-chip">多态对象实现 <b>{{ totalImplCount }}</b></span>
        </div>

        <label class="search">
          <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
          <input
            v-model="filters[shared ? 'shared' : 'interfaces']"
            type="search"
            aria-label="搜索接口、共享属性或实现对象"
            placeholder="搜索接口、共享属性或实现对象…"
          />
          <span class="count-status" role="status">{{ term ? '匹配' : '共' }} {{ rows.length }} 项</span>
        </label>
      </div>
    </div>

    <p v-if="loading" class="state-msg" role="status">正在读取生效模型…</p>
    <p v-else-if="error" class="state-msg err" role="alert">{{ error }}</p>

    <div v-else-if="model" class="contracts-work" :class="{ 'has-aside': contracts.length > 0 }">
      <div class="catalog">
        <div v-if="focus" class="tools">
          <span>当前聚焦声明接口 · <b>{{ focus }}</b></span>
          <router-link class="clear-focus" :to="{ path: route.path, query: context }">查看全部</router-link>
        </div>

        <div v-if="!rows.length" class="empty" role="status">
          <OntologyBadge :resource="shared ? 'shared' : 'interface'" :size="32" />
          <p v-if="term || focus">没有匹配的{{ title }}。</p>
          <template v-else-if="shared">
            <p>当前生效模型尚未声明共享属性。</p>
            <router-link class="draft-link" :to="{ name: 'CognitiveOntologyInterfaces', query: context }">查看接口类型 →</router-link>
          </template>
          <p v-else>当前生效模型未定义接口。</p>
        </div>

        <div v-else class="rows-wrap">
          <div class="columns" aria-hidden="true">
            <span>{{ shared ? '共享属性标识 (Shared Property)' : '接口契约 (Interface)' }}</span>
            <span>{{ shared ? '所属声明接口 (Declaring Interface)' : '声明共享属性 (Shared Properties)' }}</span>
            <span>多态实现对象 (Implementations)</span>
          </div>

          <article v-for="{ contract, property } in page.items" :key="JSON.stringify([contract.name, property])" class="contract-row">
            <template v-if="shared">
              <div class="primary-cell">
                <OntologyBadge :kind="property" resource="shared" :size="28" />
                <div class="cell-meta">
                  <strong><code class="prop-code">{{ property }}</code></strong>
                  <small class="sub">覆盖 {{ contract.implementations.length }} 类实现对象</small>
                </div>
              </div>
              <div class="middle-cell">
                <span class="mobile">声明接口</span>
                <router-link class="iface-link" :to="{ name: 'CognitiveOntologyInterfaces', query: { ...context, interface: contract.name } }">
                  <OntologyBadge :kind="contract.name" resource="interface" :size="18" />
                  <span>{{ contract.alias || contract.name }}</span>
                  <code v-if="contract.alias && contract.alias !== contract.name">{{ contract.name }}</code>
                </router-link>
              </div>
            </template>

            <template v-else>
              <div class="primary-cell">
                <OntologyBadge :kind="contract.name" resource="interface" :size="30" />
                <div class="cell-meta">
                  <div class="name-line">
                    <strong>{{ contract.alias || contract.name }}</strong>
                    <code v-if="contract.alias && contract.alias !== contract.name" class="api-chip">{{ contract.name }}</code>
                  </div>
                  <small class="sub">{{ contract.shared_properties.length }} 项共享属性 · {{ contract.implementations.length }} 类对象实现</small>
                </div>
              </div>
              <div class="middle-cell">
                <span class="mobile">共享属性</span>
                <span v-if="!contract.shared_properties.length" class="sub">未声明共享属性</span>
                <div v-else class="chip-list">
                  <router-link
                    v-for="key in contract.shared_properties"
                    :key="key"
                    class="prop-chip"
                    :to="{ name: 'CognitiveSharedProperties', query: { ...context, interface: contract.name } }"
                  >
                    <code>{{ key }}</code>
                  </router-link>
                </div>
              </div>
            </template>

            <div class="impl-cell">
              <span class="mobile">实现对象</span>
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
                  <OntologyBadge :kind="entity" :size="17" />
                  <span>{{ entityLabels.get(entity) || entity }}</span>
                  <code>{{ entity }}</code>
                </router-link>
              </div>
            </div>
          </article>
        </div>

        <div class="pager-pin">
          <ListPagination v-bind="page.controls" :label="title + '分页'" />
        </div>
      </div>

      <aside v-if="contracts.length" class="poly-aside" aria-label="多态实现对齐矩阵">
        <div class="aside-panel matrix-panel">
          <div class="panel-head">
            <h2>多态实现覆盖矩阵</h2>
            <span>{{ polymorphicMatrix.length }}/{{ model.entity_types.length }} 类对象参与多态</span>
          </div>
          <p class="panel-note">展示生效模型中各实体对象实现的接口契约与映射共享字段规模，便于统一 OSDK 多态查询与跨对象行动编排。</p>
          <div v-if="polymorphicMatrix.length" class="matrix-list">
            <div v-for="entry in polymorphicMatrix" :key="entry.entity" class="matrix-row">
              <div class="matrix-entity">
                <OntologyBadge :kind="entry.entity" :size="20" />
                <div>
                  <strong>{{ entry.alias }}</strong>
                  <code>{{ entry.entity }}</code>
                </div>
              </div>
              <div class="matrix-ifaces">
                <span v-for="iface in entry.interfaces" :key="iface.name" class="matrix-tag">
                  {{ iface.alias }} · {{ iface.propCount }} 字段
                </span>
              </div>
            </div>
          </div>
          <p v-else class="sub">当前接口尚未绑定任何具体对象类型。</p>
        </div>

        <div class="aside-panel guide-panel">
          <h3>多态契约治理准则</h3>
          <ul class="guide-list">
            <li><b>命名空间隔离</b>：共享属性隶属于声明接口，同名字段跨接口互不隐式合并。</li>
            <li><b>多态消费</b>：关系端点、ObjectSet 检索与 Action 参数可直接面向接口编程。</li>
            <li><b>草稿演进</b>：新增或解除对象实现需通过共享草稿预检发布，保障下游视图零断裂。</li>
          </ul>
        </div>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import { objectTone } from '../composables/objectTone'
import { useLocalList } from '../composables/useLocalList'
import { computed, inject, onBeforeUnmount, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { operationalApi, OperationalApiError, type OperationalOverviewResponse } from '../api/operational.api'
import { catalogFiltersKey, emptyCatalogFilters, resourceCountsKey } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const shared = computed(() => route.name === 'CognitiveSharedProperties')
const title = computed(() => (shared.value ? '共享属性' : '接口类型'))
const context = computed(() => workspaceQuery(route.query))
const filters = inject(catalogFiltersKey, () => reactive(emptyCatalogFilters()), true)
const counts = inject(resourceCountsKey)
const model = shallowRef<Pick<OperationalOverviewResponse, 'domain' | 'version' | 'interfaces' | 'entity_types'>>()
const loading = ref(false)
const error = ref('')
const contracts = computed(() => model.value?.interfaces || [])
const totalSharedCount = computed(() => contracts.value.reduce((n, i) => n + i.shared_properties.length, 0))
const totalImplCount = computed(() => contracts.value.reduce((n, i) => n + i.implementations.length, 0))
const entityLabels = computed(() => new Map(model.value?.entity_types.map(e => [e.name, e.alias])))
const polymorphicMatrix = computed(() => {
  const byEntity = new Map<string, Array<{ name: string; alias: string; propCount: number }>>()
  for (const c of contracts.value) {
    for (const ent of c.implementations) {
      const list = byEntity.get(ent) ?? []
      list.push({ name: c.name, alias: c.alias || c.name, propCount: c.shared_properties.length })
      byEntity.set(ent, list)
    }
  }
  return [...byEntity.entries()].map(([entity, interfaces]) => ({
    entity,
    alias: entityLabels.value.get(entity) || entity,
    interfaces,
  }))
})
const term = computed(() => (shared.value ? filters.shared : filters.interfaces).trim().toLowerCase())
const focus = computed(() => (typeof route.query.interface === 'string' ? route.query.interface : ''))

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

.mode-switch {
  display: inline-flex;
  padding: 3px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  gap: 3px;
}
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
  flex: 1;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 14px;
  min-height: 0;
}
@container (min-width: 1020px) {
  .contracts-work.has-aside {
    grid-template-columns: minmax(0, 1fr) 344px;
  }
}
.catalog {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  overflow: hidden;
}
.rows-wrap { flex: 1; }
.pager-pin { margin-top: auto; border-top: 1px solid var(--border); background: var(--surface-2); }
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
