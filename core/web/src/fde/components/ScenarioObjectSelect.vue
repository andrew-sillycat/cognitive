<template>
  <div class="scenario-object">
    <label :for="id">{{ label }}</label>
    <input v-model.trim="keyword" type="search" :placeholder="canvas ? '在画布搜索名称或编号' : '在全库搜索名称或编号'"
      :aria-label="'搜索' + label" />
    <select :id="id" :value="value" @change="choose(($event.target as HTMLSelectElement).value)">
      <option value="">请选择对象</option>
      <option v-for="node in options" :key="node.id" :value="node.id">
        {{ node.label }} · {{ node.typeLabel || node.entityType }} · {{ node.id }}
      </option>
    </select>
    <small v-if="status" role="status">{{ status }}</small>
    <small v-else-if="keyword && !matches.length">未找到匹配对象</small>
    <small v-else-if="keyword && !canvas && matches.length === 50">仅显示前 50 项，可继续输入关键词。</small>
  </div>
</template>
<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { graphSearchNodes, type GraphNode } from '../api/graphReasoning.api'

const props = defineProps<{ id: string; label: string; value: string; nodes: GraphNode[]; canvas: boolean; selected?: GraphNode }>()
const emit = defineEmits<{ choose: [id: string] }>()
const keyword = ref('')
const status = ref('')
const remote = shallowRef<GraphNode[]>([])
const chosen = shallowRef<GraphNode>()
const matches = computed(() => {
  const q = keyword.value.toLowerCase()
  if (!q) return props.nodes
  if (!props.canvas) return remote.value
  return props.nodes.filter(n => [n.label, n.id].some(s => s?.toLowerCase().includes(q)))
})
const options = computed(() => {
  const selected = [props.selected, chosen.value, ...props.nodes].find(n => n && n.id === props.value)
  return selected && !matches.value.some(n => n.id === selected.id) ? [selected, ...matches.value] : matches.value
})
function choose(id: string) {
  chosen.value = options.value.find(n => n.id === id)
  keyword.value = ''
  emit('choose', id)
}
watch([keyword, () => props.canvas], ([q, canvas], _, cleanup) => {
  remote.value = []
  status.value = ''
  if (!q || canvas) return
  status.value = '正在搜索…'
  const controller = new AbortController()
  const timer = setTimeout(async () => {
    try {
      const data = await graphSearchNodes(q, '', '', controller.signal)
      if (controller.signal.aborted) return
      remote.value = data.nodes ?? []
      status.value = ''
    } catch {
      if (!controller.signal.aborted) status.value = '无法搜索，请重新输入。'
    }
  }, 200)
  cleanup(() => { clearTimeout(timer); controller.abort() })
})
</script>
<style scoped>
.scenario-object { display:grid; gap:5px; min-width:0; font-size:12px; }
label { font-weight:600 }
input,select { width:100%; min-width:0; padding:6px; border:1px solid var(--gr-border); border-radius:5px; background:var(--gr-surface); color:inherit; font:inherit; }
small { color:var(--gr-muted) }
</style>
