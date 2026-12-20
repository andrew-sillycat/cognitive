<template>
  <label class="skill-object">
    <span>{{ roleLabel }}</span>
    <input :value="editing ? keyword : display" :aria-label="'技能' + roleLabel" type="search"
      :placeholder="placeholder || '搜索名称或编号'" autocomplete="off"
      @focus="open" @blur="close" @input="change(($event.target as HTMLInputElement).value)"
      @keydown.enter.prevent.stop="chooseActive" @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)"
      @keydown.esc.stop.prevent="close" />
    <div v-if="editing" class="matches">
      <span v-if="loading">正在查找…</span>
      <span v-else-if="failed">查询失败，请重新输入</span>
      <span v-else-if="!matches.length">当前范围未找到对象</span>
      <button v-for="(n, i) in matches" :key="n.id" type="button" tabindex="-1"
        :class="{ highlighted: active === i }" @mousedown.prevent @click="pick(n)">
        {{ n.label }} · {{ n.id }} <small>{{ n.typeLabel }}</small>
      </button>
    </div>
  </label>
</template>
<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue'
import { graphSearchNodes, type GraphNode } from '../api/graphReasoning.api'
import { useGraphCopilot } from '../composables/graphCopilot'

defineProps<{ roleLabel: string; placeholder?: string }>()
const id = defineModel<string>({ required: true })
const page = useGraphCopilot()
const chosen = shallowRef<GraphNode>()
const display = computed(() => {
  const node = chosen.value?.id === id.value ? chosen.value : page.value?.nodes.find(n => n.id === id.value)
  return node ? node.label + ' · ' + node.id : id.value
})
const editing = ref(false)
const keyword = ref('')
const loading = ref(false)
const failed = ref(false)
const matches = shallowRef<GraphNode[]>([])
const active = ref(-1)
function open() {
  keyword.value = ''
  editing.value = true
}
function change(value: string) {
  keyword.value = value
  chosen.value = undefined
  id.value = value.trim()
  editing.value = true
}
function close() { editing.value = false }
function pick(n: GraphNode) {
  id.value = n.id
  chosen.value = n
  close()
}
function move(step: number) {
  active.value = Math.max(0, Math.min(matches.value.length - 1, active.value + step))
}
function chooseActive() {
  const node = matches.value[active.value]
  if (node) pick(node)
  else close()
}
watch([keyword, editing, () => page.value?.snapshot().canvasOnly], ([word, visible], _, cleanup) => {
  active.value = -1
  loading.value = failed.value = false
  if (!visible || !page.value) return
  const local = page.value.nodes
  const q = word.trim().toLowerCase()
  matches.value = local.filter(n => (n.label + ' ' + n.id).toLowerCase().includes(q))
  if (page.value.snapshot().canvasOnly || (!q && local.length)) return
  loading.value = true
  const controller = new AbortController()
  const timer = setTimeout(async () => {
    try {
      const reply = await graphSearchNodes(q, '', '', controller.signal)
      if (!controller.signal.aborted) matches.value = reply.nodes ?? []
    } catch {
      if (!controller.signal.aborted) failed.value = true
    } finally {
      if (!controller.signal.aborted) loading.value = false
    }
  }, 180)
  cleanup(() => { clearTimeout(timer); controller.abort() })
})
</script>
<style scoped>
.skill-object { position: relative; display: flex; gap: 8px; align-items: center; font-size: 12px; color: var(--muted); }
input { min-width: 0; flex: 1; padding: 6px 8px; border: 1px solid var(--line); border-radius: 6px; background: var(--panel); color: var(--ink); font: inherit; }
.matches { position: absolute; bottom: calc(100% + 4px); left: 0; right: 0; z-index: 2; max-height: min(25vh, 190px); overflow: auto; padding: 4px; background: var(--panel); border: 1px solid var(--line); box-shadow: 0 6px 18px #13294d20; border-radius: 8px; }
.matches button, .matches span { display: block; width: 100%; text-align: left; background: transparent; border: 0; color: var(--ink); padding: 7px; font: inherit; cursor: pointer; }
.matches button:hover, .matches button.highlighted { background: var(--accent-soft); color: var(--source); }
</style>
