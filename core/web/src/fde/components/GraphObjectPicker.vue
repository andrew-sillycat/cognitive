<template>
  <dialog ref="dialog" aria-label="添加到图谱" @keydown.esc.stop.prevent="cancel" @cancel.prevent="cancel" @click.self="cancel">
    <div class="picker">
      <header>
        <h2>添加到图谱</h2>
        <button type="button" aria-label="关闭" @click="cancel">×</button>
      </header>
      <nav aria-label="添加来源">
        <button :aria-pressed="!sets" @click="sets = false">对象</button>
        <button :aria-pressed="sets" @click="sets = true">对象集</button>
      </nav>
      <template v-if="sets">
        <p>选择一个对象集，默认只加入成员；勾选后可同时展开 1 跳全部关联。</p>
        <div class="rows">
          <label v-for="asset in overview.objectSets" :key="`${asset.id}@${asset.revision}`">
            <input v-model="chosenSet" type="radio" name="asset" :value="asset" />
            <strong>{{ asset.name }}</strong><small>v{{ asset.revision }}</small>
          </label>
          <p v-if="!overview.objectSets?.length">暂无可用对象集，可先到对象集工作台保存。</p>
        </div>
        <label class="set-expand">
          <input v-model="expandSetAll" type="checkbox" />
          <span>同时展开 1 跳全部关联</span>
        </label>
      </template>
      <template v-else>
        <div class="search">
          <input ref="search" v-model="keyword" type="search" autofocus aria-label="检索本体实体" placeholder="搜索对象名称或编号" />
          <select v-model="spec" aria-label="按本体类型或接口筛选">
            <option value="">全部类型</option>
            <optgroup label="对象类型">
              <option v-for="t in overview.entityTypes" :key="t.key" :value="`type:${t.key}`">{{ t.label }}</option>
            </optgroup>
            <optgroup v-if="overview.skeleton?.interfaces?.length" label="本体接口">
              <option v-for="i in overview.skeleton.interfaces" :key="i.name" :value="`iface:${i.name}`">{{ i.label }}</option>
            </optgroup>
          </select>
        </div>
        <div v-if="chosen.size" class="chosen" aria-label="已选对象">
          <button v-for="item in chosen.values()" :key="item.id" :aria-label="`取消选择 ${item.label} ${item.id}`"
            @click="chosen.delete(item.id)">{{ item.label }} ×</button>
        </div>
        <div class="rows" :aria-busy="busy">
          <p v-if="busy" role="status">正在搜索…</p>
          <p v-else-if="failed" role="alert">搜索失败 <button @click="retry++">重试</button></p>
          <p v-else-if="!rows.length" role="status">没有匹配的对象，请更换关键词或类型。</p>
          <label v-for="node in rows" :key="node.id" :class="{ existing: existing.has(node.id) }">
            <input type="checkbox" :checked="existing.has(node.id) || chosen.has(node.id)" :disabled="existing.has(node.id)"
              @change="chosen.has(node.id) ? chosen.delete(node.id) : chosen.set(node.id, node)" />
            <span :style="{ color: color(node.entityType), background: tint(node.entityType) }">{{ typeLabel(node.entityType) }}</span>
            <strong>{{ node.label }}<small>{{ node.id }}</small></strong>
            <small v-if="existing.has(node.id)">已添加</small>
          </label>
          <p v-if="rows.length === 50">仅显示前 50 项，请缩小搜索范围。</p>
        </div>
      </template>
      <footer>
        <button v-if="!sets && chosen.size" @click="chosen.clear()">清空已选（{{ chosen.size }}）</button>
        <button class="cancel" @click="cancel">取消</button>
        <button class="primary" :disabled="sets ? !chosenSet : !chosen.size" @click="confirm">
          {{ sets ? (expandSetAll ? '加入对象集及关联' : '加入对象集成员') : `添加到图谱${chosen.size ? `（${chosen.size}）` : ''}` }}
        </button>
      </footer>
    </div>
  </dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, shallowReactive, shallowRef, watch } from 'vue'
import { graphSearchNodes, type GraphNode, type GraphOverview } from '../api/graphReasoning.api'
import type { Asset } from '../api/objectSets'

const props = defineProps<{
  overview: GraphOverview
  nodes: GraphNode[]
  initialType: string
  color: (type: string) => string
  tint: (type: string) => string
  typeLabel: (type: string) => string
}>()
const emit = defineEmits<{ close: []; add: [nodes: GraphNode[]]; importSet: [asset: Asset, expandAll: boolean] }>()
const dialog = ref<HTMLDialogElement>()
const search = ref<HTMLInputElement>()
const sets = ref(false)
const expandSetAll = ref(false)
const spec = ref(props.initialType)
const keyword = ref('')
const rows = shallowRef<GraphNode[]>([])
const existing = computed(() => new Set(props.nodes.map(n => n.id)))
const chosen = shallowReactive(new Map<string, GraphNode>())
const chosenSet = shallowRef<Asset>()
const busy = ref(false)
const failed = ref(false)
const retry = ref(0)

onMounted(() => dialog.value?.showModal())
watch(sets, () => search.value?.focus(), { flush: 'post' })
watch([keyword, spec, sets, retry], (_, __, onCleanup) => {
  if (sets.value) return
  const request = new AbortController()
  const filter = spec.value
  rows.value = []
  busy.value = true
  failed.value = false
  const timer = setTimeout(async () => {
    try {
      const result = await graphSearchNodes(keyword.value, filter.startsWith('type:') ? filter.slice(5) : '',
        filter.startsWith('iface:') ? filter.slice(6) : '', request.signal)
      if (!request.signal.aborted) rows.value = result.nodes ?? []
    } catch {
      if (!request.signal.aborted) failed.value = true
    } finally {
      if (!request.signal.aborted) busy.value = false
    }
  }, keyword.value ? 200 : 0)
  onCleanup(() => { clearTimeout(timer); request.abort() })
}, { immediate: true })

function cancel() {
  dialog.value?.close()
  emit('close')
}
function confirm() {
  if (sets.value && chosenSet.value) emit('importSet', chosenSet.value, expandSetAll.value)
  else if (!sets.value && chosen.size) emit('add', [...chosen.values()])
  cancel()
}
</script>

<style scoped>
dialog { margin: auto; width: min(580px, 94vw); padding: 0; border: 0; border-radius: 12px; color: var(--gr-ink); box-shadow: 0 16px 70px #12203e38; }
dialog::backdrop { background: #10234252; }
.picker { display: flex; flex-direction: column; max-height: 86dvh; font-size: 14px; }
header, footer, nav, .search, label { display: flex; align-items: center; padding: 0 20px; gap: 12px; }
header { justify-content: space-between; padding-top: 15px; }
h2 { font-size: 18px; margin: 0; }
button, input, select { font: inherit; color: inherit; accent-color: var(--gr-primary); }
button { background: none; cursor: pointer; border: none; padding: 8px; border-radius: 5px; }
button:hover, label:hover { background: var(--gr-surface-low); }
header button { font-size: 20px; line-height: 1; }
nav, label { border-bottom: 1px solid var(--gr-border); }
nav button { padding: 12px 6px; border-radius: 0; border-bottom: 2px solid transparent; }
nav [aria-pressed=true] { border-color: currentColor; color: var(--gr-primary); font-weight: 600; }
.search { padding-block: 14px; }
.search > * { min-width: 0; padding: 8px; border: 1px solid var(--gr-border-strong); border-radius: 6px; outline-color: var(--gr-primary); }
.search input { flex: 1; }
select { max-width: 40%; }
.chosen { display: flex; gap: 6px; padding: 0 20px 10px; overflow-x: auto; flex: none; }
.chosen button { white-space: nowrap; font-size: 12px; color: var(--gr-primary-deep); background: #eff6ff; padding: 5px 8px; }
.rows { overflow: auto; height: min(345px, 45dvh); }
label { padding-block: 10px; cursor: pointer; }
label:has(:checked):not(.existing) { background: #eff6ff; }
.set-expand { border-bottom: 0; padding-block: 12px; font-size: 13px; color: var(--gr-muted); }
.existing { cursor: default; opacity: .68; }
strong { flex: 1; overflow-wrap: anywhere; font-weight: 600; }
small { display: block; color: var(--gr-faint); font-weight: 400; margin-top: 2px; }
span { font-size: 12px; border-radius: 4px; padding: 3px 6px; }
p { padding: 0 20px; color: var(--gr-muted); }
footer { border-top: 1px solid var(--gr-border); padding: 12px; gap: 4px; flex-wrap: wrap; font-size: 13px; }
.cancel { margin-left: auto; }
.primary { color: white; background: var(--gr-primary); padding-inline: 14px; }
.primary:hover { background: var(--gr-primary-deep); }
button:disabled { opacity: .5; cursor: default; }
</style>
