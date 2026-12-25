<template>
  <div v-if="total > 0" class="pager" role="navigation" :aria-label="label">
    <div class="pager-body">
      <span class="pager-info" aria-live="polite" aria-atomic="true">
        {{ countLabel }} {{ total }} {{ countSuffix }}
        <span class="range"> · {{ (page - 1) * limit + 1 }}–{{ Math.min(page * limit, total) }}</span>
      </span>
      <label class="pager-seg">{{ pageSizeLabel }}
        <select :value="limit" aria-label="每页条数" @change="changeSize">
          <option v-for="size in sizes" :key="size" :value="size">{{ size }}</option>
        </select>
      </label>
      <div class="pager-nav">
        <button class="pg" type="button" aria-label="上一页" :disabled="page === 1" @click="goPage(page - 1)">‹</button>
        <template v-for="(p, i) in visiblePages" :key="p || 'gap-' + i">
          <span class="page-number" v-if="!p" aria-hidden="true">…</span>
          <button v-else class="pg page-number" type="button" :aria-label="'第 ' + p + ' 页'"
            :aria-current="p === page ? 'page' : undefined" @click="goPage(p)">{{ p }}</button>
        </template>
        <span class="compact">{{ page }} / {{ totalPages }}</span>
        <button class="pg" type="button" aria-label="下一页" :disabled="page === totalPages" @click="goPage(page + 1)">›</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'

const props = withDefaults(defineProps<{
  offset: number
  limit: number
  total: number
  label?: string
  pageSizes?: number[]
  countLabel?: string
  countSuffix?: string
  pageSizeLabel?: string
}>(), {
  label: '列表分页',
  pageSizes: () => [10, 20, 50],
  countLabel: '共',
  countSuffix: '条',
  pageSizeLabel: '每页'
})
const emit = defineEmits<{
  'update:offset': [offset: number]
  'update:limit': [limit: number]
}>()
const sizes = computed(() => [...new Set([...props.pageSizes, props.limit])].sort((a, b) => a - b))
const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.limit)))
const page = computed(() => Math.min(totalPages.value, Math.floor(props.offset / props.limit) + 1))
// A deletion or a refreshed server total may invalidate the current offset.
watch(() => props.total, total => {
  if (total > 0 && props.offset >= total) emit('update:offset', (totalPages.value - 1) * props.limit)
})
const visiblePages = computed(() => {
  const n = totalPages.value
  if (n <= 7) return Array.from({ length: n }, (_, i) => i + 1)
  const start = Math.min(n - 4, Math.max(3, page.value - 1))
  return [1, start === 3 ? 2 : 0, start, start + 1, start + 2, start + 3 === n - 1 ? n - 1 : 0, n]
})
function goPage(p: number) {
  if (p >= 1 && p <= totalPages.value && p !== page.value) emit('update:offset', (p - 1) * props.limit)
}
function changeSize(event: Event) {
  const size = Number((event.target as HTMLSelectElement).value)
  if (size === props.limit || !sizes.value.includes(size)) return
  emit('update:limit', size)
  emit('update:offset', 0)
}
</script>

<style scoped>
.pager {
  container-type: inline-size;
  width: 100%;
  box-sizing: border-box;
  flex: none;
  grid-column: 1 / -1;
  clear: both;
  border-top: 1px solid var(--line, #e3e7ed);
  color: var(--muted, #59677a);
  background: var(--panel, #fff);
  font: 12px/1.4 system-ui, sans-serif;
  font-variant-numeric: tabular-nums;
}
.pager-body, .pager-seg, .pager-nav { display: flex; align-items: center; gap: 5px; }
.pager-body { flex-wrap: wrap; gap: 8px 16px; padding: 10px 14px; }
.pager-nav { margin-left: auto; }
.pager-info, .compact, .pager-seg { white-space: nowrap; }
.pager .pg, .pager select {
  flex: none;
  width: auto;
  height: 30px;
  min-height: 30px;
  min-width: 30px;
  margin: 0;
  padding: 0 6px;
  border: 1px solid var(--line, #e3e7ed);
  border-radius: 5px;
  color: var(--ink, #24334a);
  background: var(--panel, white);
  font: inherit;
  cursor: pointer;
}
.pager .pg {
  display: inline-grid;
  place-items: center;
}
.pager select {
  padding: 0 8px;
  white-space: nowrap;
}
.pager .pg[aria-current], .pager .pg:hover:not(:disabled) {
  color: var(--source, #2156c2);
  background: var(--accent-soft, #eff6ff);
  border-color: currentColor;
}
.pager .pg:disabled { opacity: .45; cursor: default; }
.pager :is(button, select):focus-visible { outline: 2px solid var(--source, #2156c2); outline-offset: 1px; }
.pager-nav > button:not(.page-number) { font-size: 18px; }
.compact { display: none; }
@container (max-width: 610px) {
  .pager-body { gap: 8px; padding: 10px; }
  .pager .page-number { display: none; }
  .compact { display: inline; padding-inline: 5px; }
}
@container (max-width: 395px) {
  .range { display: none; }
  .pager-body { justify-content: space-between; }
  .pager-nav { margin-left: 0; }
}
@container (max-width: 300px) {
  .pager-nav { width: 100%; justify-content: space-between; }
}
</style>
