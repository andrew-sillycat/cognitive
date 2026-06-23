<template>
  <div v-if="total > 0" class="list-pagination">
    <span class="lp-total">{{ t('cognitive.pagination.totalPrefix') }} {{ total }} {{ t('cognitive.pagination.totalSuffix') }}</span>
    <n-pagination
      :page="page"
      :page-size="limit"
      :item-count="total"
      :page-sizes="[10, 20, 50]"
      show-size-picker
      size="small"
      @update:page="onPage"
      @update:page-size="onPageSize" />
  </div>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NPagination } from 'naive-ui'
import { computed } from 'vue'

const props = defineProps<{
  offset: number
  limit: number
  total: number
}>()

const emit = defineEmits<{
  (e: 'update:offset', value: number): void
  (e: 'update:limit', value: number): void
}>()

const page = computed(() => Math.floor(props.offset / props.limit) + 1)

function onPage(nextPage: number) {
  emit('update:offset', (nextPage - 1) * props.limit)
}

function onPageSize(nextSize: number) {
  // 每页大小变化时回到第一页,避免 offset 越界
  emit('update:limit', nextSize)
  emit('update:offset', 0)
}
</script>

<style lang="scss" scoped>
.list-pagination {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--spacing-12);
  margin-top: var(--spacing-14);
  padding: var(--spacing-8) 0;
}

.lp-total {
  color: var(--color-text-tertiary);
  font-size: var(--font-size-12);
}
</style>
