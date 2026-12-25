<template>
  <section class="definition-library-page oma-page" aria-label="本体总览">
    <!-- Single Flat 52px OMA Top Bar with Interactive Multi-Layer Graph Toggles -->
    <header class="oma-topbar">
      <div class="oma-title-wrap">
        <h1>本体总览</h1>
        <template v-if="draft">
          <code class="oma-mono" :title="`${draft.domain} ${draft.version} · ${draft.base}`">v{{ draft.version }}</code>
          <span class="oma-badge" :class="draft.dirty ? 'pending' : 'ok'">
            {{ draft.can_write ? (draft.dirty ? `修订 ${draft.revision}` : '生效一致') : '只读' }}
          </span>
        </template>
      </div>

      <div class="oma-tools">
        <!-- Multi-Layer Ontology Graph Toggle Bar -->
        <div v-if="draft" class="layer-toggles" role="group" aria-label="本体图谱图层开关">
          <span class="layer-pill is-anchor" title="核心对象类型锚点">
            <i class="l-dot" style="background: #2563eb" />
            实体 <b>{{ draft.entities.length }}</b>
          </span>
          <button
            type="button"
            class="layer-pill"
            :class="{ active: layers.property }"
            :aria-pressed="layers.property"
            @click="layers.property = !layers.property"
          >
            <i class="l-dot" style="background: #0ea5e9" />
            属性 <b>{{ totalProperties }}</b>
          </button>
          <button
            type="button"
            class="layer-pill"
            :class="{ active: layers.relation }"
            :aria-pressed="layers.relation"
            @click="layers.relation = !layers.relation"
          >
            <i class="l-dot" style="background: #64748b" />
            关系 <b>{{ draft.relations.length }}</b>
          </button>
          <button
            type="button"
            class="layer-pill"
            :class="{ active: layers.interface }"
            :aria-pressed="layers.interface"
            @click="layers.interface = !layers.interface"
          >
            <i class="l-dot" style="background: #7c3aed" />
            接口 <b>{{ draft.interfaces?.length ?? 0 }}</b>
          </button>
          <button
            type="button"
            class="layer-pill"
            :class="{ active: layers.logic }"
            :aria-pressed="layers.logic"
            @click="layers.logic = !layers.logic"
          >
            <i class="l-dot" style="background: #d97706" />
            Logic <b>{{ ruleItems.length + functionItems.length }}</b>
          </button>
          <button
            type="button"
            class="layer-pill"
            :class="{ active: layers.action }"
            :aria-pressed="layers.action"
            @click="layers.action = !layers.action"
          >
            <i class="l-dot" style="background: #059669" />
            Action <b>{{ draft.actions?.length ?? 0 }}</b>
          </button>
          <button
            type="button"
            class="layer-pill"
            :class="{ active: layers.journey }"
            :aria-pressed="layers.journey"
            @click="layers.journey = !layers.journey"
          >
            <i class="l-dot" style="background: #db2777" />
            旅程/技能 <b>{{ (draft.journeys?.length ?? 0) + skillItems.length }}</b>
          </button>
        </div>

        <label class="oma-search panorama-search">
          <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
          <input
            v-model="query"
            type="search"
            aria-label="搜索本体资源"
            placeholder="定位实体、属性、逻辑或旅程…"
          />
          <button v-if="query" type="button" class="clear-btn" @click="query = ''">×</button>
        </label>

        <button v-if="draft?.can_write && draft.dirty" type="button" class="oma-btn" @click="publishingDraft = true">
          预检并发布
        </button>
        <button type="button" class="oma-btn" :disabled="loading" @click="load">刷新</button>
      </div>
    </header>

    <div v-if="loading && !draft" class="oma-empty" role="status">正在装配企业本体全景图谱…</div>
    <div v-else-if="!draft" class="oma-empty" role="alert">
      <strong>无法读取当前本体定义快照</strong>
      <button type="button" class="oma-btn" @click="load">重试</button>
    </div>

    <!-- Full-Screen Unified Multi-Layer Ontology Panorama Graph -->
    <OntologyPanoramaGraph
      v-else
      :draft="draft"
      :rules="ruleItems"
      :functions="functionItems"
      :skills="skillItems"
      :layers="layers"
      :search-query="query"
      @open-entity="openEntity"
      @browse-instances="browseInstances"
      @open-relation="openRelation"
      @open-interface="openInterface"
      @open-rule="openRule"
      @open-function="openFunction"
      @open-action="openAction"
      @open-skill="openSkill"
      @open-journey="openJourney"
    />

    <OntologyPublishModal v-if="publishingDraft && draft" :draft="draft" @close="publishingDraft = false" @published="onPublished" />
  </section>
</template>

<script setup lang="ts">
import { computed, inject, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupQuery, groupScope } from '../api/groups.api'
import { getOntologyDraft, type OntologyDraft, type PublishOntologyResponse } from '../api/ontologyDesign.api'
import OntologyPanoramaGraph, {
  type PanoramaFunctionItem,
  type PanoramaLayers,
  type PanoramaRuleItem,
  type PanoramaSkillItem,
} from '../components/OntologyPanoramaGraph.vue'
import OntologyPublishModal from '../components/OntologyPublishModal.vue'
import { definitionCountsKey, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const context = computed(() => workspaceQuery(route.query))
const scope = computed(() => groupScope(route.query))
const counts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey, {})

const draft = shallowRef<OntologyDraft>()
const ruleItems = ref<PanoramaRuleItem[]>([])
const functionItems = ref<PanoramaFunctionItem[]>([])
const skillItems = ref<PanoramaSkillItem[]>([])

const loading = ref(false)
const publishingDraft = ref(false)
const query = ref('')

const layers = reactive<PanoramaLayers>({
  property: true,
  relation: true,
  interface: true,
  logic: true,
  action: true,
  journey: true,
})

const totalProperties = computed(() =>
  (draft.value?.entities ?? []).reduce((sum, e) => sum + e.properties.length, 0),
)

function inferEntitiesForFunction(rawFn: Record<string, any>, doc: OntologyDraft): string[] {
  const spec = rawFn.spec || {}
  const impl = rawFn.implementation || {}
  const linked = new Set<string>()

  for (const r of spec.allowed_reads || []) {
    if (r?.object_type) linked.add(String(r.object_type))
  }
  for (const inp of spec.inputs || []) {
    if (inp?.object_type_ref) linked.add(String(inp.object_type_ref))
  }
  // Inspect AIP Logic blocks for entity_type references
  const blocks = Array.isArray(impl.logic_graph?.blocks) ? impl.logic_graph.blocks : []
  for (const b of blocks) {
    if (b?.entity_type && doc.entities.some(e => e.key === b.entity_type)) {
      linked.add(String(b.entity_type))
    }
  }
  // For pure scalar expressions, match input parameter names against real entity property keys
  if (!linked.size) {
    const inputNames = new Set<string>((spec.inputs || []).map((p: any) => String(p?.name || '')))
    for (const ent of doc.entities) {
      if (ent.properties.some(prop => inputNames.has(prop.key))) {
        linked.add(ent.key)
      }
    }
  }
  if (!linked.size && doc.entities[0]) {
    linked.add(doc.entities[0].key)
  }
  return Array.from(linked)
}

async function fetchJsonSafe(url: string): Promise<any> {
  const res = await cognitiveFetch(url, { headers: { Accept: 'application/json' } })
  if (!res.ok) return null
  return res.json()
}

let ticket = 0
async function load() {
  const id = ++ticket
  loading.value = true
  try {
    const qs = groupQuery(scope.value)
    const suffix = qs ? `?${qs}` : ''
    const [docRes, rulesRes, fnRes, skRes] = await Promise.allSettled([
      getOntologyDraft(),
      fetchJsonSafe('/api/cognitive/logic-assets/drafts'),
      fetchJsonSafe(`/api/cognitive/functions${suffix}`),
      fetchJsonSafe(`/api/cognitive/skills${suffix}`),
    ])

    if (id !== ticket) return
    if (docRes.status !== 'fulfilled') {
      draft.value = undefined
      return
    }
    const doc = docRes.value
    draft.value = doc
    syncOntologyDraftCounts(doc, counts, resourceCounts)

    // Parse Rule Logic items
    const rawRules = rulesRes.status === 'fulfilled' && Array.isArray(rulesRes.value?.items) ? rulesRes.value.items : []
    ruleItems.value = rawRules.map((d: any) => {
      const cfg = d?.implementation?.config || {}
      const rl = cfg.ruleLogic || {}
      const ed = cfg.editor || {}
      return {
        id: String(d.id),
        name: String(d.name || d.id),
        purpose: String(d.purpose || ''),
        hostObject: String(rl.hostObject || doc.entities[0]?.key || 'Organization'),
        joinedRelations: Array.isArray(rl.joinedRelations) ? rl.joinedRelations.map(String) : [],
        logicType: String(rl.logicType || 'validation'),
        expression: String(ed.expression || 'true'),
      }
    })
    resourceCounts.logic = ruleItems.value.length

    // Parse Functions & AIP Logic items (deduplicate multi-version entries by function ID, preferring published/latest)
    const rawFns = fnRes.status === 'fulfilled' && Array.isArray(fnRes.value?.items) ? fnRes.value.items : []
    const fnById = new Map<string, PanoramaFunctionItem>()
    for (const f of rawFns) {
      const spec = f.spec || {}
      const impl = f.implementation || {}
      const fnId = String(spec.id || '')
      if (!fnId) continue
      const ins = Array.isArray(spec.inputs) ? spec.inputs.map((p: any) => p.name).join(', ') : ''
      const outs = Array.isArray(spec.outputs) ? spec.outputs.map((p: any) => p.name).join(', ') : ''
      const candidate: PanoramaFunctionItem = {
        id: fnId,
        name: String(spec.name || fnId),
        version: String(spec.version || '1.0.0'),
        implKind: String(impl.kind || 'expression'),
        mode: String(spec.mode || 'calculation'),
        status: String(spec.status || 'draft'),
        signature: `(${ins}) → ${outs}`,
        linkedEntities: inferEntitiesForFunction(f, doc),
      }
      const prev = fnById.get(fnId)
      if (!prev || candidate.version.localeCompare(prev.version) >= 0) {
        fnById.set(fnId, candidate)
      }
    }
    functionItems.value = Array.from(fnById.values())
    resourceCounts.functions = rawFns.length

    // Parse Skills items (deduplicate multi-version entries by skill ID)
    const rawSkills = skRes.status === 'fulfilled' && Array.isArray(skRes.value?.items) ? skRes.value.items : []
    const skById = new Map<string, PanoramaSkillItem>()
    for (const s of rawSkills) {
      const skId = String(s.id || '')
      if (!skId) continue
      const pin = s.function_pin || {}
      const prop = s.action_proposal || {}
      const hints = Array.isArray(pin.param_bindings)
        ? pin.param_bindings.map((b: any) => String(b?.entity_type_hint || '')).filter(Boolean)
        : []
      const candidate: PanoramaSkillItem = {
        id: skId,
        name: String(s.name || skId),
        version: String(s.version || '1.0.0'),
        category: String(s.category || ''),
        status: String(s.status || 'draft'),
        triggers: Array.isArray(s.triggers) ? s.triggers.map(String) : [],
        pinnedFunctionId: String(pin.function_id || ''),
        actionProposalId: String(prop.action_id || ''),
        linkedEntities: hints,
      }
      const prev = skById.get(skId)
      if (!prev || candidate.version.localeCompare(prev.version) >= 0) {
        skById.set(skId, candidate)
      }
    }
    skillItems.value = Array.from(skById.values())
    resourceCounts.skills = rawSkills.length
  } catch {
    if (id === ticket) draft.value = undefined
  } finally {
    if (id === ticket) loading.value = false
  }
}

function openEntity(key: string) {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...context.value, category: 'entity', copilotEntity: key, ...(draft.value ? { modelBase: draft.value.base } : {}) },
  })
}

function browseInstances(key: string) {
  void router.push({
    name: 'CognitiveObjectExplorer',
    query: { ...context.value, type: key },
  })
}

function openRelation(key: string) {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: { ...context.value, category: 'relation', copilotRelation: key, ...(draft.value ? { modelBase: draft.value.base } : {}) },
  })
}

function openInterface(key: string) {
  void router.push({
    name: 'CognitiveOntologyInterfaces',
    query: { ...context.value, interface: key },
  })
}

function openRule(id: string) {
  void router.push({
    name: 'CognitiveBusinessMap',
    query: { ...context.value, page: 'logic', logic_id: id },
  })
}

function openFunction(id: string, version: string, isAipLogic: boolean) {
  void router.push({
    name: 'CognitiveFunctions',
    query: {
      ...context.value,
      function_id: id,
      version,
      ...(isAipLogic ? { studio: 'aip-logic' } : {}),
    },
  })
}

function openAction(key: string) {
  void router.push({
    name: 'CognitiveBusinessMap',
    query: { ...context.value, page: 'actions', action: key },
  })
}

function openSkill(id: string, version: string) {
  void router.push({
    name: 'CognitiveOntologySkills',
    query: { ...context.value, skill_id: id, version },
  })
}

function openJourney(key: string) {
  void router.push({
    name: 'CognitiveJourneyDefinitions',
    query: { ...context.value, journey: key },
  })
}

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  draft.value = next
  syncOntologyDraftCounts(next, counts, resourceCounts)
  message.success(`生效本体已更新至 ${next.version} · 基线 ${next.base.slice(0, 8)}`)
}

watch(() => JSON.stringify(context.value), () => {
  if (route.name === 'CognitiveOntologyDefinitionLibrary') void load()
})
onMounted(load)
onBeforeUnmount(() => {
  ticket++
})
</script>

<style scoped>
.definition-library-page {
  height: var(--app-content-height, calc(100dvh - 54px));
  max-height: var(--app-content-height, calc(100dvh - 54px));
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.layer-toggles {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
}

.layer-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 28px;
  padding: 0 7px;
  border: 1px solid var(--om-border, #e5e9f0);
  border-radius: 5px;
  background: var(--om-surface, #ffffff);
  color: var(--om-sub, #64748b);
  font: 550 11.5px/1 var(--om-font, inherit);
  white-space: nowrap;
  cursor: pointer;
  opacity: 0.55;
  transition: opacity 0.12s ease, border-color 0.12s ease, background-color 0.12s ease;
}

.layer-pill.is-anchor {
  cursor: default;
  opacity: 1;
  background: var(--om-surface-2, #f8fafc);
  color: var(--om-ink, #0f172a);
}

.panorama-search {
  width: 176px !important;
}

.layer-pill.active {
  opacity: 1;
  color: var(--om-ink, #0f172a);
  background: var(--om-surface-2, #f8fafc);
  border-color: color-mix(in srgb, var(--om-accent, #2563eb) 32%, var(--om-border, #e5e9f0));
}

.layer-pill:not(.is-anchor):hover {
  opacity: 1;
  border-color: var(--om-accent, #2563eb);
}

.layer-pill b {
  font-weight: 660;
  font-variant-numeric: tabular-nums;
}

.l-dot {
  width: 6.5px;
  height: 6.5px;
  border-radius: 999px;
  flex: none;
}

.clear-btn {
  border: 0;
  background: none;
  color: var(--om-sub, #64748b);
  font-size: 14px;
  line-height: 1;
  padding: 0 2px;
  cursor: pointer;
}
</style>
