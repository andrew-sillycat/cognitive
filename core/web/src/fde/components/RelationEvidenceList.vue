<template>
  <details v-if="edges.length" class="edge-sources" @click.stop @keydown.stop @toggle="onToggle">
    <summary>{{ title }}</summary>
    <div v-if="open" class="edge-sources-body" aria-live="polite">
      <p v-if="frozen">冻结基线仅保留来源编号，请回到当前画布核对原件。</p>
      <p v-else-if="busy">正在按当前权限核对…</p>
      <p v-else-if="error">{{ error }}</p>
      <ol v-else>
        <li v-for="edge in edges" :key="edge.id">
          <strong>{{ edge.from }} → {{ edge.to }}</strong> · {{ edge.label || edge.relationType }}
          <span v-if="edge.properties?.backing_count">由 {{ edge.properties.backing_count }} 个对象汇总，请查承载对象。</span>
          <template v-else-if="visible.has(edge.id)">
            <span v-for="item in sources.get(edge.id)" :key="item.evidence_id">
              {{ item.document_id }} · {{ item.locator }} · {{ item.verified ? '原件已核实' : '仅来源引用' }}
            </span>
            <span v-if="visible.get(edge.id) || !sources.has(edge.id)">该笔关系的原件引用不完整</span>
          </template>
          <span v-else>当前无可读记录，请重新查询。</span>
        </li>
      </ol>
    </div>
  </details>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { relationEvidence, type GraphEdge, type RelationEvidence } from '../api/graphReasoning.api'

const props = defineProps<{ edges: GraphEdge[]; version?: string; at?: string; frozen?: boolean }>()
const open = ref(false)
const busy = ref(false)
const error = ref('')
const visible = ref(new Map<string, boolean>())
const sources = ref(new Map<string, RelationEvidence[]>())
const title = computed(() => {
  if (props.frozen) return '冻结基线'
  const count = props.edges.filter(e => e.evidence?.length && !e.evidenceMissing).length
  return '逐笔依据 · ' + count + '/' + props.edges.length + ' 笔有引用'
})
const ids = computed(() => props.edges.filter(e => !e.properties?.backing_count).map(e => e.id))
function onToggle(event: Event) {
  open.value = (event.currentTarget as HTMLDetailsElement).open
}

// A preview can outlive an authorization change. Resolve references on
// expansion and discard them on collapse, a new query or a model change.
watch([open, () => JSON.stringify(ids.value), () => props.version, () => props.at, () => props.frozen], async (_, __, cleanup) => {
  sources.value.clear()
  visible.value.clear()
  busy.value = false
  error.value = ''
  if (!open.value || props.frozen || !ids.value.length) return
  if (!props.version) {
    error.value = '请刷新画布后核对依据。'
    return
  }
  const controller = new AbortController()
  cleanup(() => controller.abort())
  busy.value = true
  try {
    const result = await relationEvidence(ids.value, props.version, props.at, controller.signal)
    if (controller.signal.aborted) return
    for (const edge of result.relations ?? []) visible.value.set(edge.relation_id, !!edge.evidence_missing)
    for (const ev of result.evidence ?? []) {
      if (!visible.value.has(ev.relation_id)) continue
      const items = sources.value.get(ev.relation_id) ?? []
      sources.value.set(ev.relation_id, [...items, ev])
    }
  } catch {
    if (!controller.signal.aborted) error.value = '无法读取依据，请重新核对权限和模型版本。'
  } finally {
    if (!controller.signal.aborted) busy.value = false
  }
})
</script>

<style scoped>
.edge-sources { margin-top: 5px; font-size: 12px; line-height: 1.6; }
summary { cursor: pointer; color: var(--gr-primary, #2453bc); width: fit-content; }
.edge-sources-body { padding: 4px 8px; color: var(--gr-muted); overflow-wrap: anywhere; white-space: normal; }
ol { margin: 0; padding-inline-start: 18px; }
li + li { margin-top: 6px; }
span { display: block; }
p { margin: 0; }
</style>
