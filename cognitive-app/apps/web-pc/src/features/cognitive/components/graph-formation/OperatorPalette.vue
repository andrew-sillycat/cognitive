<template>
  <aside class="op-palette">
    <div class="op-palette-title">算子库</div>
    <div class="op-section">
      <div class="op-section-label">P1 · 骨架算子</div>
      <div v-for="op in p1Operators" :key="op.type" class="op-item fixed">
        <span class="op-icon">{{ op.icon }}</span>
        <div class="op-info">
          <span class="op-name">{{ op.label }}</span>
          <span class="op-en">{{ op.en }}</span>
        </div>
      </div>
    </div>
    <div class="op-section">
      <div class="op-section-label">P2 · 可选算子</div>
      <div
        v-for="op in p2Operators"
        :key="op.type"
        :class="['op-item', 'draggable', { used: installedP2 === op.type }]"
        :draggable="installedP2 !== op.type"
        @dragstart="onDragStart($event, op.type)">
        <span class="op-icon">{{ op.icon }}</span>
        <div class="op-info">
          <span class="op-name">{{ op.label }}</span>
          <span class="op-en">{{ op.en }}</span>
          <span class="op-desc">{{ op.desc }}</span>
        </div>
        <span v-if="installedP2 === op.type" class="op-badge">已在链路</span>
        <button v-if="installedP2 === op.type" class="op-remove" @click="$emit('remove-p2')">×</button>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
defineProps<{ installedP2: 'filter' | 'dedup' | null }>()
defineEmits<{ (e: 'remove-p2'): void }>()

const p1Operators = [
  { type: 'extract', icon: '⇥', label: '抽取', en: 'Extract' },
  { type: 'join', icon: '⋈', label: '关联', en: 'Join' },
  { type: 'map', icon: '↦', label: '映射', en: 'Map' },
  { type: 'load', icon: '⇩', label: '落图', en: 'Load' }
]

const p2Operators = [
  { type: 'filter' as const, icon: '▽', label: '过滤', en: 'Filter', desc: '按条件过滤行' },
  { type: 'dedup' as const, icon: '⊜', label: '去重', en: 'Dedup', desc: '按键去重合并' }
]

function onDragStart(e: DragEvent, opType: 'filter' | 'dedup') {
  e.dataTransfer?.setData('text/plain', opType)
  e.dataTransfer!.effectAllowed = 'copy'
}
</script>

<style lang="scss" scoped>
.op-palette {
  width: 170px;
  flex-shrink: 0;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 10px;
  padding: 12px 10px;
  overflow-y: auto;
}

.op-palette-title {
  font-size: 12px;
  font-weight: 800;
  color: var(--ink);
  margin-bottom: 12px;
}

.op-section {
  margin-bottom: 14px;
}

.op-section-label {
  font-size: 10px;
  font-weight: 700;
  color: var(--faint);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  margin-bottom: 8px;
}

.op-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 7px 8px;
  border-radius: 8px;
  margin-bottom: 4px;
  position: relative;

  &.fixed {
    opacity: 0.55;
    cursor: default;
  }

  &.draggable {
    cursor: grab;
    border: 1px solid var(--line);

    &:hover { background: rgba(181, 122, 78, 0.05); }
    &:active { cursor: grabbing; }
  }

  &.used {
    cursor: default;
    opacity: 0.6;
    border-style: dashed;
  }
}

.op-icon {
  font-size: 14px;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  background: var(--line-soft);
  color: var(--graph);
  flex-shrink: 0;
}

.op-info {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.op-name {
  font-size: 12px;
  font-weight: 700;
  color: var(--ink);
}

.op-en {
  font-size: 10px;
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
}

.op-desc {
  font-size: 10px;
  color: var(--muted);
  line-height: 1.4;
}

.op-badge {
  position: absolute;
  top: 4px;
  right: 4px;
  font-size: 9px;
  padding: 1px 5px;
  border-radius: 4px;
  background: rgba(181, 122, 78, 0.12);
  color: var(--graph);
  font-weight: 700;
}

.op-remove {
  position: absolute;
  bottom: 4px;
  right: 4px;
  font-size: 12px;
  width: 18px;
  height: 18px;
  border-radius: 4px;
  border: 1px solid var(--line);
  background: var(--panel);
  color: var(--danger);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: inherit;

  &:hover { background: rgba(199, 107, 91, 0.1); }
}
</style>
