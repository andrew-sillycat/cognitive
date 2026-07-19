<template>
  <aside class="op-palette">
    <div class="op-palette-head">
      <div>
        <strong>算子 Registry</strong>
        <span>{{ operators.length }} 个已发布契约</span>
      </div>
      <button type="button" aria-label="关闭算子库" @click="$emit('close')">×</button>
    </div>
    <input v-model.trim="keyword" class="op-search" placeholder="搜索算子或契约…" />
    <div class="op-scroll">
      <section v-for="group in groups" :key="group.category" class="op-section">
        <div class="op-section-label">{{ group.category }}</div>
        <article
          v-for="operator in group.items"
          :key="operator.ref"
          :class="['op-item', availabilityFor(operator.ref).state]"
          :draggable="availabilityFor(operator.ref).state !== 'unavailable'"
          :title="availabilityFor(operator.ref).note"
          @dragstart="onDragStart($event, operator.ref)"
          @dblclick="addOperator(operator.ref)">
          <span :class="['op-icon', operator.kind]">{{ iconFor(operator.kind) }}</span>
          <div class="op-info">
            <b>{{ operator.name }} <i :class="['runtime-state', availabilityFor(operator.ref).state]">{{ stateLabel(availabilityFor(operator.ref).state) }}</i></b>
            <code>{{ operator.ref }}</code>
            <span>{{ availabilityFor(operator.ref).note || operator.description }}</span>
          </div>
          <button type="button" :disabled="availabilityFor(operator.ref).state === 'unavailable'" :aria-label="`添加${operator.name}`" @click.stop="addOperator(operator.ref)">＋</button>
        </article>
      </section>
      <div v-if="!groups.length" class="op-empty">没有匹配的已发布算子</div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import type { OperatorAvailabilityContract, OperatorDescriptorContract } from '../../api/graphFormation.api'

const props = defineProps<{ operators: OperatorDescriptorContract[]; availability: Record<string, OperatorAvailabilityContract> }>()
const emit = defineEmits<{ (e: 'add', operatorRef: string): void; (e: 'close'): void }>()

const keyword = ref('')
const groups = computed(() => {
  const query = keyword.value.toLowerCase()
  const filtered = props.operators.filter(operator => !query || `${operator.name} ${operator.ref} ${operator.description}`.toLowerCase().includes(query))
  const grouped = new Map<string, OperatorDescriptorContract[]>()
  filtered.forEach(operator => grouped.set(operator.category, [...(grouped.get(operator.category) ?? []), operator]))
  return [...grouped.entries()].map(([category, items]) => ({ category, items }))
})

function iconFor(kind: OperatorDescriptorContract['kind']) {
  return ({ source: 'DB', transform: 'ƒ', mapping: '◇', gate: '✓', sink: '⇩', quarantine: '!' })[kind]
}

function availabilityFor(operatorRef: string): OperatorAvailabilityContract {
  return props.availability[operatorRef] ?? { state: 'unavailable', runtime_available: false, sample_available: false, note: '运行能力状态未返回' }
}

function stateLabel(state: OperatorAvailabilityContract['state']) {
  return ({ ready: '可运行', conditional: '按条件', unavailable: '未装配' })[state]
}

function addOperator(operatorRef: string) {
  if (availabilityFor(operatorRef).state === 'unavailable') return
  emit('add', operatorRef)
}

function onDragStart(event: DragEvent, operatorRef: string) {
  if (availabilityFor(operatorRef).state === 'unavailable') {
    event.preventDefault()
    return
  }
  event.dataTransfer?.setData('application/x-cognitive-operator', operatorRef)
  if (event.dataTransfer) event.dataTransfer.effectAllowed = 'copy'
}
</script>

<style lang="scss" scoped>
.op-palette {
  display: flex;
  width: 238px;
  max-height: clamp(520px, 66vh, 760px);
  flex: 0 0 238px;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: #f6f2ec;
}

.op-palette-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  padding: 13px 14px 10px;

  strong { display: block; color: var(--ink); font-size: 12px; }
  span { display: block; margin-top: 3px; color: var(--faint); font-size: 9px; }
  button { border: 0; background: none; color: var(--faint); font-size: 18px; cursor: pointer; }
}

.op-search {
  margin: 0 10px 9px;
  border: 1px solid var(--line);
  border-radius: 7px;
  padding: 7px 9px;
  background: var(--panel);
  color: var(--ink);
  font: inherit;
  font-size: 10px;
  outline: none;
  &:focus { border-color: var(--graph); }
}

.op-scroll { min-height: 0; overflow: auto; padding: 0 8px 12px; }
.op-section { margin-top: 9px; }
.op-section-label { padding: 0 5px 5px; color: var(--faint); font-size: 8px; font-weight: 800; letter-spacing: 0.08em; }

.op-item {
  position: relative;
  display: grid;
  grid-template-columns: 28px minmax(0, 1fr) 22px;
  gap: 8px;
  align-items: start;
  margin-bottom: 5px;
  border: 1px solid var(--line);
  border-radius: 8px;
  padding: 8px 6px 8px 8px;
  background: var(--panel);
  cursor: grab;
  transition: border-color 0.12s, transform 0.12s, box-shadow 0.12s;

  &:hover { transform: translateY(-1px); border-color: rgba(181, 122, 78, 0.58); box-shadow: 0 5px 13px rgba(70, 52, 39, 0.08); }
  &:active { cursor: grabbing; }
  > button { align-self: center; border: 0; background: none; color: var(--graph); font-size: 16px; cursor: pointer; }
  > button:disabled { color: var(--faint); cursor: not-allowed; }
  &.unavailable { opacity: 0.58; cursor: not-allowed; }
  &.unavailable:hover { transform: none; border-color: var(--line); box-shadow: none; }
  &.conditional { border-style: dashed; }
}

.op-icon {
  display: grid;
  width: 28px;
  height: 28px;
  place-items: center;
  border-radius: 7px;
  background: rgba(181, 122, 78, 0.11);
  color: var(--graph);
  font-size: 10px;
  font-weight: 900;
  &.source { background: rgba(88, 112, 137, 0.12); color: #526a82; }
  &.sink { background: rgba(75, 122, 92, 0.12); color: var(--good); }
  &.quarantine { background: rgba(199, 107, 91, 0.12); color: var(--danger); }
}

.op-info {
  min-width: 0;
  b { display: block; color: var(--ink); font-size: 11px; }
  code { display: block; overflow: hidden; margin-top: 2px; color: var(--faint); font-size: 8px; text-overflow: ellipsis; white-space: nowrap; }
  span { display: -webkit-box; overflow: hidden; margin-top: 4px; color: var(--muted); font-size: 9px; line-height: 1.45; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
}

.runtime-state { display: inline-flex; margin-left: 4px; border-radius: 3px; padding: 1px 4px; background: rgba(75, 122, 92, 0.12); color: var(--good); font-size: 7px; font-style: normal; vertical-align: 1px; }
.runtime-state.conditional { background: rgba(174, 116, 50, 0.12); color: #9a672e; }
.runtime-state.unavailable { background: rgba(120, 113, 106, 0.11); color: var(--faint); }

.op-empty { padding: 24px 10px; color: var(--faint); font-size: 10px; text-align: center; }
</style>
