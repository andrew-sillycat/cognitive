<template>
  <section class="usages-panel" aria-label="下游引用与能力挂载">
    <div class="section-head">
      <h3>下游引用与能力挂载 <span>{{ usages.length }}</span></h3>
      <div v-if="categories.length > 1" class="usage-filters" role="group" aria-label="按引用类型筛选">
        <button type="button" :class="{ active: !filter }" @click="filter = ''">全部 {{ usages.length }}</button>
        <button
          v-for="cat in categories"
          :key="cat.kind"
          type="button"
          :class="{ active: filter === cat.kind }"
          @click="filter = filter === cat.kind ? '' : cat.kind"
        >
          {{ cat.label }} {{ cat.count }}
        </button>
      </div>
    </div>

    <div v-if="filtered.length" class="usage-list">
      <router-link
        v-for="u in page.items"
        :key="u.kind + ':' + u.key"
        class="usage-card"
        :class="{ broken: u.broken?.length }"
        :to="usageRoute(u)"
      >
        <OntologyBadge :kind="u.key" :resource="badgeKind(u.kind)" :size="26" />
        <div class="usage-body">
          <div class="usage-top">
            <strong>{{ u.label }}</strong>
            <code v-if="u.key !== u.label">{{ u.key }}</code>
            <span class="role-tag" :class="{ warn: u.broken?.length }">{{ kindLabel(u.kind) }} · {{ u.role || '引用' }}</span>
          </div>
          <div v-if="u.broken?.length" class="broken-line">
            受当前草稿影响的字段：<code v-for="bf in u.broken" :key="bf" class="broken-chip">{{ bf }}</code>
          </div>
          <div v-else-if="u.fields?.length" class="fields-line">
            <span>关联字段：</span>
            <code v-for="f in u.fields.slice(0, 6)" :key="f" class="field-chip">{{ f }}</code>
            <span v-if="u.fields.length > 6" class="more-count">+{{ u.fields.length - 6 }}</span>
          </div>
        </div>
        <span class="open-arrow" aria-hidden="true">↗</span>
      </router-link>
      <ListPagination v-bind="page.controls" label="下游引用分页" />
    </div>
    <p v-else class="empty-note">
      当前对象尚未被场景视图、接口、业务逻辑、行动或函数引用。可前往
      <router-link :to="{ name: 'CognitiveSceneViews', query: context }">场景视图</router-link>
      基于已生效定义配置业务页面。
    </p>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, type RouteLocationRaw } from 'vue-router'
import type { DesignEntity, EntityUsage } from '../api/ontologyDesign.api'
import type { OntologyResourceKind } from '../composables/objectTone'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import ListPagination from './ListPagination.vue'
import OntologyBadge from './OntologyBadge.vue'

const props = defineProps<{ entity: DesignEntity }>()
const route = useRoute()
const context = computed(() => workspaceQuery(route.query))
const filter = ref('')

watch(() => props.entity.key, () => {
  filter.value = ''
})

const usages = computed(() => props.entity.usages ?? [])

const kindLabels: Record<EntityUsage['kind'], string> = {
  view: '场景视图',
  interface: '接口类型',
  logic: '业务逻辑',
  action: '行动类型',
  function: '函数',
  journey: '业务旅程',
  event: '事件类型',
}

function kindLabel(kind: EntityUsage['kind']) {
  return kindLabels[kind] || kind
}

function badgeKind(kind: EntityUsage['kind']): OntologyResourceKind {
  switch (kind) {
    case 'interface': return 'interface'
    case 'logic': return 'logic'
    case 'action': return 'action'
    case 'function': return 'function'
    case 'journey': return 'journey'
    default: return 'property'
  }
}

const categories = computed(() => {
  const counts = new Map<EntityUsage['kind'], number>()
  for (const u of usages.value) counts.set(u.kind, (counts.get(u.kind) || 0) + 1)
  return Array.from(counts, ([kind, count]) => ({ kind, label: kindLabel(kind), count }))
})

const filtered = computed(() =>
  filter.value ? usages.value.filter(u => u.kind === filter.value) : usages.value,
)

const page = useLocalList(() => filtered.value, () => [props.entity.key, filter.value])

function usageRoute(u: EntityUsage): RouteLocationRaw {
  const q = context.value
  switch (u.kind) {
    case 'view':
      return { name: 'CognitiveSceneViews', query: { ...q, view: u.key } }
    case 'interface':
      return { name: 'CognitiveOntologyInterfaces', query: { ...q, interface: u.key } }
    case 'logic':
      return { name: 'CognitiveBusinessMap', query: { ...q, page: 'logic', logic_id: u.key } }
    case 'action':
      return { name: 'CognitiveBusinessMap', query: { ...q, page: 'actions', action: u.key } }
    case 'function':
      return { name: 'CognitiveFunctions', query: { ...q, object_type: props.entity.key, function_id: u.key } }
    case 'journey':
      return { name: 'CognitiveJourneyDefinitions', query: { ...q, journey: u.key } }
    default:
      return { name: 'CognitiveOntologyDefinitionLibrary', query: q }
  }
}
</script>

<style scoped>
.usages-panel {
  border-top: 1px solid var(--line, #dee4eb);
}
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 12px;
  padding: 12px 20px;
}
h3 {
  margin: 0;
  font-size: 14px;
  font-weight: 650;
}
h3 span {
  margin-left: 5px;
  font-weight: 500;
  font-size: 12px;
  color: var(--muted, #54667a);
}
.usage-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}
.usage-filters button {
  border: 1px solid transparent;
  background: transparent;
  color: var(--muted, #54667a);
  border-radius: 5px;
  padding: 3px 8px;
  font: 12px/1.3 inherit;
  cursor: pointer;
}
.usage-filters button:hover {
  background: var(--paper-2, #f7f9fc);
  color: var(--ink, #18263b);
}
.usage-filters button.active {
  background: var(--accent-soft, #eff6ff);
  color: var(--blue, #225bda);
  border-color: color-mix(in srgb, var(--blue, #225bda) 24%, transparent);
  font-weight: 600;
}
.usage-list {
  display: grid;
  gap: 7px;
  padding: 0 20px 18px;
}
.usage-card {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 12px;
  border: 1px solid var(--line, #dee4eb);
  border-radius: 7px;
  background: var(--panel, #ffffff);
  color: inherit;
  text-decoration: none;
  transition: border-color 0.12s ease, background-color 0.12s ease;
}
.usage-card:hover {
  border-color: var(--blue, #225bda);
  background: var(--accent-soft, #eff6ff);
}
.usage-card.broken {
  border-color: color-mix(in srgb, #d97706 50%, var(--line, #dee4eb));
}
.usage-body {
  flex: 1;
  min-width: 0;
}
.usage-top {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 8px;
}
.usage-top strong {
  font-size: 13.5px;
  font-weight: 640;
}
code {
  font: 11.5px/1.4 ui-monospace, SFMono-Regular, Consolas, monospace;
  color: var(--muted, #54667a);
}
.role-tag {
  margin-left: auto;
  padding: 1px 7px;
  border-radius: 4px;
  background: var(--paper-2, #f7f9fc);
  border: 1px solid var(--line, #dee4eb);
  color: var(--muted, #54667a);
  font-size: 11.5px;
}
.role-tag.warn {
  background: color-mix(in srgb, #f59e0b 15%, var(--panel, #fff));
  border-color: color-mix(in srgb, #d97706 40%, transparent);
  color: #b45309;
  font-weight: 600;
}
html[data-theme='dark'] .role-tag.warn {
  color: #fbbf24;
}
.fields-line, .broken-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 5px;
  margin-top: 6px;
  font-size: 11.5px;
  color: var(--muted, #54667a);
}
.broken-line {
  color: #b45309;
}
html[data-theme='dark'] .broken-line {
  color: #fbbf24;
}
.field-chip, .broken-chip {
  padding: 1px 6px;
  border-radius: 4px;
  background: var(--paper-2, #f7f9fc);
  border: 1px solid var(--line, #dee4eb);
}
.broken-chip {
  background: color-mix(in srgb, #ef4444 12%, var(--panel, #fff));
  border-color: color-mix(in srgb, #ef4444 35%, transparent);
  color: var(--danger, #b63737);
}
.more-count {
  font-size: 11px;
}
.open-arrow {
  color: var(--muted, #54667a);
  font-size: 12px;
  flex: none;
  margin-top: 2px;
}
.empty-note {
  margin: 0;
  padding: 0 20px 18px;
  color: var(--muted, #54667a);
  font-size: 12.5px;
}
.empty-note a {
  color: var(--blue, #225bda);
  text-decoration: none;
}
.empty-note a:hover {
  text-decoration: underline;
}
@container (max-width: 600px) {
  .section-head, .usage-list, .empty-note {
    padding-inline: 14px;
  }
  .role-tag {
    margin-left: 0;
  }
}
</style>
