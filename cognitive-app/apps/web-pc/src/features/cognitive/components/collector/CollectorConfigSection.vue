<template>
  <div :class="['config-section', { collapsed }]">
    <div class="sec-head" @click="collapsed = !collapsed">
      <div class="sec-num">{{ num }}</div>
      <div class="sec-title">{{ title }}</div>
      <span :class="['sec-tag', tagStyle]">{{ tag }}</span>
      <span class="sec-toggle">{{ collapsed ? '▸' : '▾' }}</span>
    </div>
    <div v-show="!collapsed" class="sec-body">
      <slot />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

defineProps<{
  num: string
  title: string
  tag: string
  tagStyle: 'auto' | 'rule' | 'sched'
}>()

const collapsed = ref(false)
</script>

<style lang="scss" scoped>
.config-section {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  margin-bottom: var(--spacing-14);
  overflow: hidden;
}

.sec-head {
  display: flex;
  align-items: center;
  gap: var(--spacing-10);
  padding: 13px 18px;
  border-bottom: 1px solid rgba(127, 140, 141, 0.14);
  cursor: pointer;
  user-select: none;

  &:hover {
    background: rgba(255, 255, 255, 0.02);
  }
}

.sec-num {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  background: rgba(181, 122, 78, 0.14);
  color: var(--graph);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  display: flex;
  align-items: center;
  justify-content: center;
  flex: none;
}

.sec-title {
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-bold);
  color: var(--ink);
  flex: 1;
}

.sec-tag {
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  padding: 2px 8px;
  border-radius: 5px;

  &.auto {
    color: var(--good);
    background: rgba(181, 122, 78, 0.1);
  }

  &.rule {
    color: var(--gap);
    background: rgba(166, 106, 46, 0.1);
  }

  &.sched {
    color: #a78bfa;
    background: rgba(167, 139, 250, 0.1);
  }
}

.sec-toggle {
  color: var(--faint);
  font-size: var(--font-size-12);
  transition: 0.15s;
}

.sec-body {
  padding: var(--spacing-16) 18px;
}
</style>
