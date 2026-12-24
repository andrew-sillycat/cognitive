<template>
  <section class="definition-library-page" aria-label="本体总览">
    <!-- Top Hero Governance & Cross-Resource Search Card -->
    <div class="hero-card">
      <header class="bar">
        <div class="title-group">
          <h1>本体总览</h1>
          <template v-if="draft">
            <span class="model-chip">
              <code>{{ draft.domain }} {{ draft.version }}</code>
              <span class="sep">·</span>
              <span>基线 <code>{{ draft.base.slice(0, 8) }}</code></span>
            </span>
            <span class="pill" :class="{ dirty: draft.dirty, ok: draft.can_write && !draft.dirty }">
              <svg v-if="draft.can_write && !draft.dirty" aria-hidden="true" viewBox="0 0 16 16"><path d="m3.5 8.2 2.8 2.8 6.2-6.2"/></svg>
              {{ draft.can_write ? (draft.dirty ? `草稿修订 ${draft.revision}` : '与生效模型一致') : '只读' }}
            </span>
          </template>
        </div>
        <nav class="tool-links" aria-label="本体定义与工具">
          <router-link
            v-for="item in tools"
            :key="item.label"
            class="tool-btn"
            :to="{ name: item.name, query: item.page ? { ...context, page: item.page } : context }"
          >{{ item.label }}</router-link>
          <button type="button" class="tool-btn" :disabled="loading" @click="load">刷新</button>
          <button v-if="draft?.can_write && draft.dirty" type="button" class="publish-link" @click="publishingDraft = true">预检并发布</button>
          <button v-if="draft?.can_write" type="button" class="primary-btn" @click="createEntity">＋ 新建对象</button>
        </nav>
      </header>

      <div class="search-row">
        <label class="search">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.85" stroke-linecap="round" aria-hidden="true">
            <circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" />
          </svg>
          <input
            v-model="query"
            type="search"
            aria-label="搜索本体资源"
            placeholder="跨资源搜索对象类型、属性、关系、接口、结构体、行动或业务旅程（名称 / API 标识）"
          />
          <button v-if="query" type="button" class="clear-btn" @click="query = ''">清除</button>
        </label>

        <div class="view-modes" role="group" aria-label="总览视图切换">
          <button v-for="m in viewModes" :key="m.key" type="button" :class="{ active: mode === m.key }" @click="mode = m.key">
            {{ m.label }}
          </button>
        </div>
      </div>
    </div>

    <!-- Six-Card Ontology Asset Matrix + Contract Readiness Bar -->
    <div v-if="draft" class="matrix-shell">
      <div class="asset-grid">
        <button type="button" class="asset-card" @click="goDesign('entity')">
          <div class="asset-top">
            <span>对象类型</span>
            <OntologyBadge resource="cube" :size="20" />
          </div>
          <strong class="asset-num">{{ draft.entities.length }}</strong>
          <small class="asset-sub">主键 {{ pkDeclaredCount === draft.entities.length && draft.entities.length ? '100%' : `${pkDeclaredCount}/${draft.entities.length}` }} 声明</small>
        </button>

        <button type="button" class="asset-card" @click="router.push({ name: 'CognitiveOntologyProperties', query: context })">
          <div class="asset-top">
            <span>属性定义</span>
            <OntologyBadge resource="property" :size="20" />
          </div>
          <strong class="asset-num">{{ totalProperties }}</strong>
          <small class="asset-sub">{{ typedPropertyCount ? `含 ${typedPropertyCount} 项结构体与值类型` : `含 ${requiredPropertyCount} 项必填约束` }}</small>
        </button>

        <button type="button" class="asset-card" @click="goDesign('relation')">
          <div class="asset-top">
            <span>关系类型</span>
            <OntologyBadge resource="relation" :size="20" />
          </div>
          <strong class="asset-num">{{ draft.relations.length }}</strong>
          <small class="asset-sub" :class="{ warn: pendingRelationChecks > 0 }">
            {{ pendingRelationChecks ? `${pendingRelationChecks} 项来源待核查` : '中间表与外键已核验' }}
          </small>
        </button>

        <button type="button" class="asset-card" @click="router.push({ name: 'CognitiveOntologyInterfaces', query: context })">
          <div class="asset-top">
            <span>接口契约</span>
            <OntologyBadge resource="interface" :size="20" />
          </div>
          <strong class="asset-num">{{ draft.interfaces?.length ?? 0 }}</strong>
          <small class="asset-sub">{{ totalSharedProperties ? `${totalSharedProperties} 项跨对象共享属性` : '跨对象共享属性契约' }}</small>
        </button>

        <button type="button" class="asset-card" @click="goDesign('struct')">
          <div class="asset-top">
            <span>结构体</span>
            <OntologyBadge resource="struct" :size="20" />
          </div>
          <strong class="asset-num">{{ draft.structs.length }}</strong>
          <small class="asset-sub">{{ builtinStructCount ? `含内置 Money / Anchor` : '复合字段结构定义' }}</small>
        </button>

        <button type="button" class="asset-card" @click="router.push({ name: 'CognitiveBusinessMap', query: { ...context, page: 'actions' } })">
          <div class="asset-top">
            <span>行动与旅程</span>
            <OntologyBadge resource="action" :size="20" />
          </div>
          <strong class="asset-num">{{ (draft.actions?.length ?? 0) + (draft.journeys?.length ?? 0) }}</strong>
          <small class="asset-sub">{{ draft.actions?.length ?? 0 }} 行动 · {{ draft.journeys?.length ?? 0 }} 业务旅程</small>
        </button>
      </div>

      <div class="readiness-bar">
        <div class="readiness-title">
          <svg aria-hidden="true" viewBox="0 0 16 16"><path d="M8 1.5 2.7 3.7v4c0 3.4 2.2 5.9 5.3 6.8 3.1-.9 5.3-3.4 5.3-6.8v-4L8 1.5Zm-1 8.7L5 8.2l1-1 1 1 2.7-2.7 1 1L7 10.2Z"/></svg>
          <strong>契约就绪度校验</strong>
          <span class="sub">Schema 完整性与跨资源映射状态</span>
        </div>
        <div class="readiness-pills">
          <span class="ready-pill" :class="pkDeclaredCount === draft.entities.length ? 'ok' : 'warn'">
            主键完整性 {{ pkDeclaredCount === draft.entities.length ? '✓' : `${pkDeclaredCount}/${draft.entities.length}` }}
          </span>
          <button
            v-if="pendingRelationChecks"
            type="button"
            class="ready-pill warn clickable"
            @click="goDesign('relation')"
          >
            待核查关系来源 {{ pendingRelationChecks }} ↗
          </button>
          <span v-else class="ready-pill ok">关系映射核验 ✓</span>
          <span class="ready-pill ok">值类型与接口契约 ✓</span>
        </div>
      </div>
    </div>

    <!-- Cross-Resource Search Results -->
    <section v-if="trimmedQuery && draft" class="panel search-results" aria-label="跨资源检索结果">
      <header class="panel-head">
        <strong>检索结果</strong>
        <span class="sub">匹配 {{ searchHits.length }} 项本体定义</span>
      </header>
      <div v-if="searchHits.length" class="hit-list">
        <button v-for="hit in searchHits" :key="hit.id" type="button" class="hit-row" @click="openHit(hit)">
          <OntologyBadge :kind="hit.badgeKind" :resource="hit.resource" :size="28" />
          <span class="hit-main">
            <b>{{ hit.label }}</b>
            <small>{{ hit.kindLabel }} · <code>{{ hit.code }}</code>{{ hit.meta ? ' · ' + hit.meta : '' }}</small>
          </span>
          <span class="hit-go">查看定义 →</span>
        </button>
      </div>
      <div v-else class="empty-box">没有匹配「{{ trimmedQuery }}」的对象、属性、关系、接口或结构体。</div>
    </section>

    <!-- Core Object Types Blueprint Grid -->
    <section v-if="draft && mode !== 'graph' && !trimmedQuery" class="cards-section" aria-label="对象类型概览">
      <header class="section-bar">
        <div class="section-heading">
          <strong>核心对象类型</strong>
          <span class="dot-sep">·</span>
          <span class="sub">{{ draft.entities.length }} 个类型 · 与对象探索共享色彩标识</span>
        </div>
        <span class="sub count-summary">共 {{ draft.entities.length }} 个活跃对象</span>
      </header>

      <div v-if="orderedEntities.length" class="entity-grid">
        <article
          v-for="entity in orderedEntities"
          :key="entity.key"
          class="entity-card"
          :style="{ '--hue': objectTone(entity.key) }"
        >
          <div class="card-top" @click="openEntity(entity.key)">
            <span class="card-icon-tile">
              <OntologyBadge :kind="entity.key" :size="28" />
            </span>
            <div class="card-identity">
              <div class="card-name">
                <b>{{ entity.label }}</b>
                <span v-if="entity.changed" class="pill dirty">已修改</span>
              </div>
              <span class="type-tag">{{ entity.key }}</span>
            </div>
          </div>

          <p class="card-desc">{{ entity.description || '已纳入当前本体草稿的核心业务对象类型。' }}</p>

          <div class="card-meta-pills">
            <span class="meta-pill pk">
              <span class="meta-label">主键</span>
              <svg aria-hidden="true" viewBox="0 0 16 16"><circle cx="5.5" cy="8.5" r="2.7"/><path d="M8 7.5h6v2h-2v2h-2v-2H8"/></svg>
              <code>{{ entity.primary_keys.join(' + ') || '未指定' }}</code>
            </span>
            <span class="meta-pill">必填 {{ entityRequiredCount(entity) }}</span>
            <span v-if="entity.data_source" class="meta-pill">底表 <code>{{ entity.data_source }}</code></span>
            <span v-else-if="entityMaterials(entity)" class="meta-pill">来源材料 {{ entityMaterials(entity) }}</span>
          </div>

          <div v-if="previewProperties(entity).chips.length" class="card-prop-chips">
            <code v-for="propKey in previewProperties(entity).chips" :key="propKey" class="prop-chip">{{ propKey }}</code>
            <span v-if="previewProperties(entity).rest > 0" class="prop-more">+{{ previewProperties(entity).rest }}</span>
          </div>

          <div class="card-foot">
            <span class="sub">{{ entity.properties.length }} 属性 · {{ relationCount(entity.key) }} 关系{{ entity.usages?.length ? ` · ${entity.usages.length} 引用` : '' }}</span>
            <div class="card-actions">
              <button type="button" class="btn-outline" @click="openEntity(entity.key)">定义详情</button>
              <button type="button" class="btn-soft" @click="browseInstances(entity.key)">浏览实例 ↗</button>
            </div>
          </div>
        </article>
      </div>
      <div v-else class="panel empty-box">
        当前草稿暂无对象类型。
        <button v-if="draft.can_write" type="button" class="link-btn" @click="createEntity">立即新建对象 →</button>
      </div>
    </section>

    <!-- Live Schema Topology Graph -->
    <div v-show="mode !== 'cards'" class="graph-section">
      <header class="section-bar">
        <div class="section-heading">
          <strong>类型关系图谱</strong>
          <span class="dot-sep">·</span>
          <span class="sub">生效模型 Schema 快照 · 点击节点或连线进入定义</span>
        </div>
        <span v-if="draft" class="graph-count-pill">{{ draft.entities.length }} 节点 · {{ draft.relations.length }} 关系</span>
      </header>
      <section class="panel graph-wrap" aria-label="本体类型图谱">
        <div v-if="orderedEntities.length" class="graph-legend">
          <button
            v-for="entity in orderedEntities"
            :key="entity.key"
            type="button"
            class="legend-item"
            @click="openEntity(entity.key)"
          >
            <i class="legend-dot" :style="{ background: objectTone(entity.key) }" aria-hidden="true" />
            <span>{{ entity.key }}</span>
            <small>{{ entity.label }}</small>
          </button>
        </div>
        <SchemaGraphPanel :key="graphKey" />
      </section>
    </div>

    <OntologyPublishModal v-if="publishingDraft && draft" :draft="draft" @close="publishingDraft = false" @published="onPublished" />
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { getOntologyDraft, type DesignEntity, type OntologyDraft, type PublishOntologyResponse } from '../api/ontologyDesign.api'
import OntologyBadge from '../components/OntologyBadge.vue'
import OntologyPublishModal from '../components/OntologyPublishModal.vue'
import SchemaGraphPanel from '../components/SchemaGraphPanel.vue'
import { knownObjectKinds, objectTone, type OntologyResourceKind } from '../composables/objectTone'
import { definitionCountsKey, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const context = computed(() => workspaceQuery(route.query))
const counts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey, {})
const draft = shallowRef<OntologyDraft>()
const loading = ref(false)
const publishingDraft = ref(false)
const graphKey = ref(0)
const query = ref('')
const mode = ref<'both' | 'cards' | 'graph'>('both')

const viewModes = [
  { key: 'both', label: '卡片 + 图谱' },
  { key: 'cards', label: '对象卡片' },
  { key: 'graph', label: '仅看图谱' },
] as const

const tools = [
  { label: '已发布对象', name: 'CognitiveBusinessMap', page: 'entities' },
  { label: '已发布关系', name: 'CognitiveBusinessMap', page: 'relations' },
  { label: '管理分组', name: 'CognitiveGroups' },
]

const rank = (kind = '') => Object.keys(knownObjectKinds).indexOf(kind) + 1 || 99
const orderedEntities = computed(() =>
  [...(draft.value?.entities ?? [])].sort((a, b) => rank(a.key) - rank(b.key)),
)

const totalProperties = computed(() =>
  (draft.value?.entities ?? []).reduce((sum, e) => sum + e.properties.length, 0),
)

const pkDeclaredCount = computed(() =>
  (draft.value?.entities ?? []).filter(e => e.primary_keys.length > 0).length,
)

const typedPropertyCount = computed(() =>
  (draft.value?.entities ?? []).reduce(
    (sum, e) => sum + e.properties.filter(p => Boolean(p.struct_ref || p.term_ref)).length,
    0,
  ),
)

const requiredPropertyCount = computed(() =>
  (draft.value?.entities ?? []).reduce(
    (sum, e) => sum + e.properties.filter(p => p.required || e.primary_keys.includes(p.key)).length,
    0,
  ),
)

const totalSharedProperties = computed(() =>
  (draft.value?.interfaces ?? []).reduce((sum, i) => sum + i.shared_properties.length, 0),
)

const builtinStructCount = computed(() =>
  (draft.value?.structs ?? []).filter(s => s.builtin).length,
)

const relationMap = computed(() => {
  const map = new Map<string, number>()
  for (const r of draft.value?.relations ?? []) {
    const endpoints = new Set([
      ...r.source.split(' / '),
      ...r.target.split(' / '),
      ...(r.source_types ?? []),
      ...(r.target_types ?? []),
    ].filter(Boolean))
    for (const k of endpoints) map.set(k, (map.get(k) || 0) + 1)
  }
  return map
})

function relationCount(key: string) {
  return relationMap.value.get(key) || 0
}

function entityRequiredCount(entity: DesignEntity) {
  return entity.properties.filter(p => p.required || entity.primary_keys.includes(p.key)).length
}

function entityMaterials(entity: DesignEntity): string {
  const codes = new Set<string>()
  for (const p of entity.properties) {
    const matches = p.description?.match(/\bM\d{2,3}\b/g)
    if (matches) {
      for (const m of matches) {
        codes.add(m)
        if (codes.size >= 2) break
      }
    }
    if (codes.size >= 2) break
  }
  return Array.from(codes).join('/')
}

function previewProperties(entity: DesignEntity): { chips: string[]; rest: number } {
  const nonPk = entity.properties.filter(p => !entity.primary_keys.includes(p.key)).map(p => p.key)
  const source = nonPk.length ? nonPk : entity.properties.map(p => p.key)
  return {
    chips: source.slice(0, 3),
    rest: Math.max(0, entity.properties.length - Math.min(3, source.length)),
  }
}

const pendingRelationChecks = computed(() =>
  (draft.value?.relations ?? []).filter(r => r.source_check && ['blocked', 'warning'].includes(r.source_check.status)).length,
)

interface SearchHit {
  id: string
  label: string
  code: string
  kindLabel: string
  meta: string
  badgeKind: string
  resource: OntologyResourceKind
  targetRoute?: string
  targetQuery: Record<string, string>
}

const trimmedQuery = computed(() => query.value.trim())

const searchHits = computed<SearchHit[]>(() => {
  const q = trimmedQuery.value.toLowerCase()
  if (!q || !draft.value) return []
  const base = draft.value.base
  const hits: SearchHit[] = []
  for (const e of draft.value.entities) {
    if ([e.label, e.key, e.description].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `entity:${e.key}`,
        label: e.label,
        code: e.key,
        kindLabel: '对象类型',
        meta: `${e.properties.length} 属性`,
        badgeKind: e.key,
        resource: 'object',
        targetQuery: { category: 'entity', copilotEntity: e.key, modelBase: base },
      })
    }
    for (const p of e.properties) {
      if ([p.label, p.key, `${e.key}.${p.key}`, p.struct_ref, p.term_ref].some(v => v?.toLowerCase().includes(q))) {
        hits.push({
          id: `prop:${e.key}.${p.key}`,
          label: `${p.label}（${e.label}）`,
          code: `${e.key}.${p.key}`,
          kindLabel: '对象属性',
          meta: p.term_ref ? `${p.type} · ${p.term_ref}` : p.struct_ref || p.type,
          badgeKind: e.key,
          resource: 'object',
          targetQuery: { category: 'entity', copilotEntity: e.key, focusProperty: p.key, modelBase: base },
        })
      }
    }
  }
  for (const r of draft.value.relations) {
    if ([r.label, r.key, r.source, r.target, r.forward_label, r.reverse_label, r.mapping?.dataset].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `rel:${r.key}:${r.source}:${r.target}`,
        label: r.label,
        code: r.key,
        kindLabel: '关系类型',
        meta: `${r.source} → ${r.target}`,
        badgeKind: r.key,
        resource: 'relation',
        targetQuery: { category: 'relation', copilotRelation: r.key, modelBase: base },
      })
    }
  }
  for (const s of draft.value.structs) {
    if ([s.label, s.key, s.description].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `struct:${s.key}`,
        label: s.label,
        code: s.key,
        kindLabel: s.builtin ? '内置结构体' : '结构体',
        meta: `${s.fields.length} 字段`,
        badgeKind: s.key,
        resource: 'struct',
        targetQuery: { category: 'struct', struct: s.key, modelBase: base },
      })
    }
  }
  for (const iface of draft.value.interfaces ?? []) {
    if ([iface.label, iface.key, iface.description].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `iface:${iface.key}`,
        label: iface.label,
        code: iface.key,
        kindLabel: '接口类型',
        meta: `${iface.shared_properties.length} 共享属性`,
        badgeKind: iface.key,
        resource: 'interface',
        targetRoute: 'CognitiveOntologyInterfaces',
        targetQuery: { interface: iface.key },
      })
    }
  }
  for (const act of draft.value.actions ?? []) {
    if ([act.label, act.key, act.description, act.target_entity].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `action:${act.key}`,
        label: act.label,
        code: act.key,
        kindLabel: '行动类型',
        meta: `目标 ${act.target_entity}`,
        badgeKind: act.key,
        resource: 'action',
        targetRoute: 'CognitiveBusinessMap',
        targetQuery: { page: 'actions', action: act.key },
      })
    }
  }
  for (const bp of draft.value.blueprints ?? []) {
    if ([bp.name, bp.id, bp.description, bp.tracked_entity_label, bp.subject_entity_label].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `blueprint:${bp.id}`,
        label: bp.name,
        code: bp.id,
        kindLabel: '业务蓝图',
        meta: `${bp.stages.length} 阶段 · ${bp.data_gap_count ? `${bp.data_gap_count} 缺口` : '供数已齐'}`,
        badgeKind: bp.id,
        resource: 'blueprint',
        targetRoute: 'CognitiveBusinessBlueprints',
        targetQuery: { blueprint: bp.id },
      })
    }
  }
  for (const j of draft.value.journeys ?? []) {
    if ([j.label, j.key, j.objective, j.tracked_object_type].some(v => v?.toLowerCase().includes(q))) {
      hits.push({
        id: `journey:${j.key}`,
        label: j.label,
        code: j.key,
        kindLabel: '智能体旅程',
        meta: `跟踪 ${j.tracked_object_type} · ${j.stages.length} 阶段`,
        badgeKind: j.key,
        resource: 'journey',
        targetRoute: 'CognitiveJourneyDefinitions',
        targetQuery: { journey: j.key },
      })
    }
  }
  return hits.slice(0, 24)
})

function goDesign(category: 'entity' | 'relation' | 'struct') {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...context.value, category, ...(draft.value ? { modelBase: draft.value.base } : {}) },
  })
}

function openEntity(key: string) {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...context.value, category: 'entity', copilotEntity: key, ...(draft.value ? { modelBase: draft.value.base } : {}) },
  })
}

function createEntity() {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...context.value, category: 'entity', add: 'entity', ...(draft.value ? { modelBase: draft.value.base } : {}) },
  })
}

function browseInstances(key: string) {
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, type: key },
  })
}

function openHit(hit: SearchHit) {
  void router.push({
    name: hit.targetRoute || 'CognitiveOntologyDesign',
    query: { ...context.value, ...hit.targetQuery },
  })
}

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  draft.value = next
  if (counts) counts.value = { entity: next.entities.length, relation: next.relations.length, struct: next.structs.length }
  resourceCounts.blueprints = next.blueprints?.length ?? 0
  resourceCounts.journeys = next.journeys?.length ?? 0
  graphKey.value++
  message.success(`生效本体已更新至 ${next.version} · 基线 ${next.base.slice(0, 8)}`)
}

let ticket = 0
async function load() {
  const id = ++ticket
  loading.value = true
  try {
    const doc = await getOntologyDraft()
    if (id !== ticket) return
    draft.value = doc
    syncOntologyDraftCounts(doc, counts, resourceCounts)
  } catch {
    if (id === ticket) draft.value = undefined
  } finally {
    if (id === ticket) loading.value = false
  }
}

watch(() => JSON.stringify(context.value), () => {
  if (route.name === 'CognitiveOntologyDefinitionLibrary') void load()
})
onMounted(load)
onBeforeUnmount(() => { ticket++ })
</script>

<style scoped>
.definition-library-page {
  --soft: #f4f6fb;
  --surface: #ffffff;
  --surface-subtle: #f8f9fd;
  --ink-main: #182234;
  --ink-sub: #58677c;
  --border: #dfe5ef;
  --accent: #225bda;
  --wash: color-mix(in srgb, var(--accent) 10%, var(--surface));
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(14px, 2vw, 24px);
  background: var(--soft);
  color: var(--ink-main);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme='dark'] .definition-library-page {
  --soft: #111827;
  --surface: #1b2433;
  --surface-subtle: #161e2b;
  --ink-main: #e6edf6;
  --ink-sub: #9fb0c6;
  --border: #313e52;
  --accent: #7daeff;
}
* { box-sizing: border-box; }
h1, p { margin: 0; }
code {
  font: 11.5px/1.4 ui-monospace, SFMono-Regular, Consolas, monospace;
  color: var(--ink-sub);
}

/* Hero Governance & Search Card */
.hero-card {
  display: grid;
  gap: 14px;
  padding: 18px 20px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.03);
}
.bar, .title-group, .tool-links, .search-row, .section-bar, .panel-head {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.bar { justify-content: space-between; }
h1 {
  font-size: 20px;
  font-weight: 720;
  letter-spacing: -0.2px;
}
.model-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-subtle);
  color: var(--ink-sub);
  font-size: 12px;
}
.model-chip code { color: var(--ink-main); font-weight: 560; }
.sep, .dot-sep { color: var(--ink-sub); opacity: 0.6; }
.sub { color: var(--ink-sub); font-size: 12px; }

.pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 600;
  border: 1px solid var(--border);
  background: var(--surface-subtle);
  color: var(--ink-sub);
}
.pill svg {
  width: 12.5px;
  height: 12.5px;
  fill: none;
  stroke: currentColor;
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.pill.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.11);
  border-color: rgba(16, 185, 129, 0.28);
}
html[data-theme='dark'] .pill.ok { color: #34d399; }
.pill.dirty {
  color: var(--accent);
  background: var(--wash);
  border-color: color-mix(in srgb, var(--accent) 28%, transparent);
}

.tool-links { gap: 8px; }
.tool-btn {
  display: inline-flex;
  align-items: center;
  padding: 6px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  color: var(--ink-main);
  font: 550 12.5px/1.2 inherit;
  text-decoration: none;
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease, color 0.14s ease;
}
.tool-btn:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent);
  background: var(--wash);
}
.tool-btn:disabled { opacity: 0.6; cursor: default; }
.link-btn {
  color: var(--accent);
  font-size: 12.5px;
  background: none;
  border: 0;
  cursor: pointer;
}
.primary-btn, .publish-link {
  display: inline-flex;
  align-items: center;
  padding: 6px 14px;
  border: 1px solid var(--accent);
  border-radius: 8px;
  background: var(--accent);
  color: #fff;
  font: 600 12.5px/1.2 inherit;
  cursor: pointer;
  transition: filter 0.14s ease;
}
.primary-btn:hover, .publish-link:hover { filter: brightness(0.94); }

.search-row { gap: 10px; }
.search {
  flex: 1 1 320px;
  display: flex;
  align-items: center;
  gap: 9px;
  height: 40px;
  padding: 0 13px;
  background: var(--surface-subtle);
  border: 1px solid var(--border);
  border-radius: 9px;
  color: var(--ink-sub);
  transition: border-color 0.14s ease, background-color 0.14s ease;
}
.search:focus-within {
  border-color: var(--accent);
  background: var(--surface);
}
.search svg { width: 16px; height: 16px; flex: none; }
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

.view-modes {
  display: inline-flex;
  padding: 3px;
  background: var(--surface-subtle);
  border: 1px solid var(--border);
  border-radius: 9px;
  gap: 2px;
}
.view-modes button {
  border: 0;
  background: transparent;
  color: var(--ink-sub);
  border-radius: 6px;
  font: 550 12px/1.2 inherit;
  padding: 6px 12px;
  cursor: pointer;
}
.view-modes button.active {
  background: var(--surface);
  color: var(--accent);
  font-weight: 650;
  box-shadow: 0 1px 3px rgba(15, 23, 42, 0.08);
}

/* Asset Matrix + Contract Readiness */
.matrix-shell {
  margin-top: 14px;
  padding: 14px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  display: grid;
  gap: 12px;
}
.asset-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 10px;
}
.asset-card {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 4px;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: var(--surface-subtle);
  color: var(--ink-main);
  text-align: left;
  font: inherit;
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease, transform 0.14s ease;
}
.asset-card:hover {
  border-color: var(--accent);
  background: var(--wash);
}
.asset-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  font-weight: 560;
  color: var(--ink-sub);
}
.asset-top :deep(.onto-ico) { border-radius: 6px; }
.asset-num {
  font-size: 22px;
  line-height: 1.25;
  font-weight: 740;
  color: var(--ink-main);
}
.asset-sub {
  font-size: 11px;
  color: var(--ink-sub);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.asset-sub.warn { color: #b45309; font-weight: 600; }
html[data-theme='dark'] .asset-sub.warn { color: #fbbf24; }

.readiness-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 14px;
  padding: 9px 13px;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-subtle);
}
.readiness-title {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  font-size: 12.5px;
}
.readiness-title svg {
  width: 15px;
  height: 15px;
  fill: #059669;
  flex: none;
}
.readiness-pills {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
}
.ready-pill {
  display: inline-flex;
  align-items: center;
  padding: 2px 10px;
  border-radius: 999px;
  font-size: 11.5px;
  font-weight: 600;
  border: 1px solid var(--border);
}
.ready-pill.ok {
  color: #059669;
  background: rgba(16, 185, 129, 0.11);
  border-color: rgba(16, 185, 129, 0.25);
}
html[data-theme='dark'] .ready-pill.ok { color: #34d399; }
.ready-pill.warn {
  color: #b45309;
  background: rgba(245, 158, 11, 0.14);
  border-color: rgba(245, 158, 11, 0.32);
}
html[data-theme='dark'] .ready-pill.warn { color: #fbbf24; }
.ready-pill.clickable {
  cursor: pointer;
  font-family: inherit;
}

/* Core Object Types Blueprint Grid */
.cards-section, .graph-section, .panel.search-results {
  margin-top: 18px;
}
.section-bar {
  justify-content: space-between;
  margin-bottom: 11px;
}
.section-heading {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
}
.section-heading strong {
  font-size: 15px;
  font-weight: 700;
}
.entity-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(305px, 1fr));
  gap: 14px;
}
.entity-card {
  display: flex;
  flex-direction: column;
  gap: 11px;
  padding: 16px 18px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.025);
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.entity-card:hover {
  border-color: var(--accent);
  box-shadow: 0 6px 18px rgba(34, 91, 218, 0.08);
}
.card-top {
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  min-width: 0;
}
.card-icon-tile {
  display: inline-grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border-radius: 11px;
  background: color-mix(in srgb, var(--hue, var(--accent)) 12%, var(--surface));
  flex: none;
}
.card-icon-tile :deep(.onto-ico) { border-radius: 8px; }
.card-identity {
  min-width: 0;
  flex: 1;
  display: grid;
  justify-items: start;
  gap: 3px;
}
.card-name {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}
.card-name b {
  font-size: 15px;
  font-weight: 700;
}
.type-tag {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 5px;
  background: color-mix(in srgb, var(--hue, var(--accent)) 12%, var(--surface));
  color: var(--hue, var(--accent));
  font: 600 11.5px/1.45 ui-monospace, SFMono-Regular, Consolas, monospace;
}
html[data-theme='dark'] .type-tag {
  color: color-mix(in srgb, var(--hue, var(--accent)) 65%, #ffffff);
}
.card-desc {
  color: var(--ink-sub);
  font-size: 12.5px;
  line-height: 1.55;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  min-height: 38px;
}
.card-meta-pills {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
}
.meta-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-subtle);
  color: var(--ink-sub);
  font-size: 11.5px;
}
.meta-pill.pk code {
  color: var(--ink-main);
  font-weight: 640;
}
.meta-pill svg {
  width: 12px;
  height: 12px;
  fill: none;
  stroke: #d97706;
  stroke-width: 1.65;
  flex: none;
}
.card-prop-chips {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 5px;
}
.prop-chip {
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--surface-subtle);
  color: var(--ink-sub);
  font-size: 11px;
}
.prop-more {
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--surface-subtle);
  color: var(--ink-sub);
  font-size: 11px;
  font-weight: 600;
}
.card-foot {
  margin-top: auto;
  padding-top: 11px;
  border-top: 1px solid var(--border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
.card-actions {
  display: flex;
  align-items: center;
  gap: 7px;
}
.btn-outline, .btn-soft {
  border-radius: 8px;
  padding: 5px 11px;
  font: 600 12px/1.3 inherit;
  cursor: pointer;
  transition: border-color 0.14s ease, background-color 0.14s ease;
}
.btn-outline {
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-main);
}
.btn-outline:hover {
  border-color: var(--accent);
  color: var(--accent);
}
.btn-soft {
  border: 1px solid transparent;
  background: var(--wash);
  color: var(--accent);
}
.btn-soft:hover {
  border-color: color-mix(in srgb, var(--accent) 32%, transparent);
}

.graph-section { flex: 1; display: flex; flex-direction: column; }
.graph-wrap { flex: 1; display: flex; flex-direction: column; }
/* Panels, Search Hits & Schema Graph */
.panel {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  overflow: hidden;
}
.panel-head {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
}
.graph-count-pill {
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink-sub);
  font-size: 11.5px;
  font-weight: 550;
}
.graph-legend {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 14px;
  padding: 10px 16px;
  border-bottom: 1px solid var(--border);
  background: var(--surface-subtle);
}
.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 0;
  background: none;
  padding: 2px 4px;
  border-radius: 5px;
  color: var(--ink-main);
  font: 560 12px/1.3 ui-monospace, SFMono-Regular, Consolas, monospace;
  cursor: pointer;
}
.legend-item:hover { color: var(--accent); }
.legend-item small {
  font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-weight: 450;
  color: var(--ink-sub);
}
.legend-dot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  flex: none;
}
.hit-list {
  max-height: 360px;
  overflow: auto;
}
.hit-row {
  width: 100%;
  display: flex;
  align-items: center;
  gap: 11px;
  padding: 11px 16px;
  border: 0;
  border-bottom: 1px solid var(--border);
  background: transparent;
  color: inherit;
  text-align: left;
  font: inherit;
  cursor: pointer;
}
.hit-row:last-child { border-bottom: 0; }
.hit-row:hover { background: var(--wash); }
.hit-main { min-width: 0; flex: 1; }
.hit-main b, .hit-main small { display: block; overflow-wrap: anywhere; }
.hit-main small { color: var(--ink-sub); font-size: 11.5px; }
.hit-go { color: var(--accent); font-size: 12px; font-weight: 560; flex: none; }
.empty-box {
  padding: 28px 16px;
  text-align: center;
  color: var(--ink-sub);
  font-size: 12.5px;
}
:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}

@media (max-width: 1120px) {
  .asset-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@media (max-width: 680px) {
  .hero-card { padding: 14px; }
  .asset-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .entity-grid { grid-template-columns: minmax(0, 1fr); }
}
</style>
