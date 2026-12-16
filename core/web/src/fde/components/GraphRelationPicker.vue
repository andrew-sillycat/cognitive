<template>
  <div class="relation-picker" @focusout="onFocusOut">
    <button
      ref="trigger"
      type="button"
      class="trigger"
      :class="{ empty: !selected.length }"
      :popovertarget="panelId"
      :aria-label="`关系，${summary}`"
      :title="summary"
    >
      <span>关系</span>
      <strong>{{ summary }}</strong>
      <svg width="12" height="12" viewBox="0 0 12 12" fill="none" aria-hidden="true">
        <path d="m3 4.5 3 3 3-3" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" />
      </svg>
    </button>
    <div
      :id="panelId"
      ref="panel"
      popover="auto"
      role="group"
      aria-label="路径关系多选"
      class="panel"
      @beforetoggle="positionPanel"
    >
      <header>
        <strong>关系类型 {{ selected.length }}/{{ relations.length }}</strong>
        <button type="button" :disabled="allSelected" @click="selected = relations.map(r => r.key)">全选</button>
        <button type="button" :disabled="!selected.length" @click="selected = []">清空</button>
      </header>
      <div class="options">
        <label v-for="rel in relations" :key="rel.key">
          <input v-model="selected" type="checkbox" :value="rel.key" />
          {{ rel.label || rel.key }}
        </label>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useEventListener } from '@vueuse/core'
import { computed, ref, useId } from 'vue'
import type { GraphRelationTypeSummary } from '../api/graphReasoning.api'

const { relations } = defineProps<{ relations: GraphRelationTypeSummary[] }>()
const selected = defineModel<string[]>({ required: true })
const panelId = useId()
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const allSelected = computed(() => selected.value.length === relations.length)
const summary = computed(() => {
  if (!selected.value.length) return '请选择'
  if (allSelected.value) return `全部 (${relations.length})`
  if (selected.value.length === 1) return relations.find(r => r.key === selected.value[0])?.label || selected.value[0]
  return `已选 ${selected.value.length} 项`
})

// Use the top layer so the scrollable canvas cannot clip the list.
function positionPanel() {
  if (!trigger.value || !panel.value) return
  const rect = trigger.value.getBoundingClientRect()
  const width = Math.min(216, window.innerWidth - 16)
  const below = window.innerHeight - rect.bottom - 12
  const above = rect.top - 12
  const flip = below < 280 && above > below
  Object.assign(panel.value.style, {
    width: `${width}px`,
    left: `${Math.max(8, Math.min(rect.right - width, window.innerWidth - width - 8))}px`,
    top: flip ? 'auto' : `${rect.bottom + 4}px`,
    bottom: flip ? `${window.innerHeight - rect.top + 4}px` : 'auto',
    maxHeight: `${Math.min(412, flip ? above : below)}px`
  })
}

// 清空或全选后按钮会被禁用，焦点可能回到页面。先处理菜单的 Esc，避免同时取消画布选点。
useEventListener(window, 'keydown', (event: KeyboardEvent) => {
  if (event.key !== 'Escape' || !panel.value?.matches(':popover-open')) return
  event.stopPropagation()
  event.preventDefault()
  panel.value.hidePopover()
  trigger.value?.focus()
}, { capture: true })

function onFocusOut(event: FocusEvent) {
  if (event.relatedTarget instanceof Node && !(event.currentTarget as HTMLElement).contains(event.relatedTarget)) {
    panel.value?.hidePopover()
  }
}

useEventListener(window, 'resize', () => {
  if (panel.value?.matches(':popover-open')) positionPanel()
})
</script>

<style scoped lang="scss">
.relation-picker {
  flex: none;
  font-size: 12px;
}

.trigger {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  width: 126px;
  padding: 0 7px;
  border: 1px solid var(--gr-border-strong);
  border-radius: 5px;
  background: var(--gr-surface);
  color: var(--gr-faint);
  font: inherit;
  cursor: pointer;

  strong {
    flex: 1;
    text-align: left;
    color: var(--gr-ink);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    font-weight: 600;
  }

  &.empty strong { color: var(--gr-danger); }
  &:hover, &:has(+ :popover-open) { border-color: var(--gr-primary); }
  &:has(+ :popover-open) svg { transform: rotate(180deg); }
}

.panel {
  position: fixed;
  inset: auto;
  margin: 0;
  padding: 0;
  box-sizing: border-box;
  color: var(--gr-ink);
  background: var(--gr-surface);
  border: 1px solid var(--gr-border);
  border-radius: 8px;
  box-shadow: 0 8px 28px #15234924;
  font: inherit;

  &:popover-open { display: flex; flex-direction: column; }

  header {
    display: flex;
    gap: 10px;
    align-items: center;
    padding: 8px 10px;
    border-bottom: 1px solid var(--gr-border);
  }
  strong { margin-right: auto; }
  button {
    padding: 0;
    border: 0;
    background: transparent;
    font: inherit;
    color: var(--gr-primary-deep);
    cursor: pointer;
    &:disabled { color: var(--gr-faint); opacity: 0.55; cursor: default; }
  }
}

.options {
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 4px;
  label {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 5px 7px;
    min-height: 28px;
    border-radius: 4px;
    cursor: pointer;
    overflow-wrap: anywhere;
    &:hover, &:focus-within { background: var(--gr-primary-tint); }
  }
  input { margin: 0; accent-color: var(--gr-primary); }
}
</style>
