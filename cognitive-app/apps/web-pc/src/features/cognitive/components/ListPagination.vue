<template>
  <div v-if="total > 0" class="pager">
    <span class="pager-info">{{ countLabel }} {{ total }} {{ countSuffix }}</span>
    <span class="pager-seg">{{ pageSizeLabel }}
      <button
        v-for="size in pageSizes"
        :key="size"
        :class="['pg', { active: limit === size }]"
        type="button"
        @click="changeSize(size)">{{ size }}</button>
    </span>
    <span class="pager-nav">
      <button class="pg" type="button" :disabled="page === 1" @click="goPage(page - 1)">‹</button>
      <button
        v-for="p in visiblePages"
        :key="p"
        :class="['pg', { active: p === page, dots: p === -1 }]"
        type="button"
        :disabled="p === -1"
        @click="p > 0 && goPage(p)">
        <template v-if="p === -1">…</template>
        <template v-else>{{ p }}</template>
      </button>
      <button class="pg" type="button" :disabled="page === totalPages" @click="goPage(page + 1)">›</button>
    </span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  offset: number
  limit: number
  total: number
  pageSizes?: number[]
  countLabel?: string
  countSuffix?: string
  pageSizeLabel?: string
}>(), {
  pageSizes: () => [10, 20, 50],
  countLabel: '共',
  countSuffix: '条',
  pageSizeLabel: '每页'
})

const emit = defineEmits<{
  'update:offset': [offset: number]
  'update:limit': [limit: number]
}>()

const page = computed(() => Math.floor(props.offset / props.limit) + 1)
const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.limit)))

const visiblePages = computed<number[]>(() => {
  const total = totalPages.value
  const cur = page.value
  if (total <= 7) {
    return Array.from({ length: total }, (_, i) => i + 1)
  }
  const pages: number[] = [1]
  if (cur > 4) pages.push(-1)
  const start = Math.max(2, cur - 1)
  const end = Math.min(total - 1, cur + 1)
  for (let i = start; i <= end; i++) pages.push(i)
  if (cur < total - 3) pages.push(-1)
  pages.push(total)
  return pages
})

function goPage(p: number): void {
  if (p < 1 || p > totalPages.value || p === page.value) return
  emit('update:offset', (p - 1) * props.limit)
}

function changeSize(size: number): void {
  if (size === props.limit) return
  emit('update:limit', size)
  emit('update:offset', 0)
}
</script>

<style lang="scss" scoped>
.pager {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 12px 4px 2px;
  font-size: 11px;
  color: var(--muted);
  flex-wrap: wrap;
}

.pager-info {
  font-weight: 700;
  color: var(--ink);
}

.pager-seg,
.pager-nav {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.pager-nav {
  margin-left: auto;
}

.pg {
  min-width: 26px;
  height: 26px;
  padding: 0 7px;
  border: 1px solid var(--line);
  border-radius: 7px;
  background: var(--paper);
  color: var(--muted);
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
  font-family: inherit;

  &:hover:not(:disabled):not(.dots) {
    border-color: var(--graph);
    color: var(--graph);
  }

  &.active {
    background: rgba(96, 165, 250, 0.16);
    border-color: rgba(96, 165, 250, 0.5);
    color: var(--graph);
  }

  &.dots {
    border: 0;
    background: none;
    cursor: default;
    color: var(--faint);
  }

  &:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
}
</style>
