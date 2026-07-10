<template>
  <div v-if="state === BackendStateEnum.Loading" class="backend-loading-state">
    <n-spin size="small" />
    <span class="loading-text">{{ t('cognitive.businessTwin.backend.loadingDescription') }}</span>
  </div>
  <n-result v-else class="backend-gap-state" :status="resultStatus" :title="title" :description="description">
    <template v-if="canRetry" #footer>
      <n-button secondary @click="$emit('retry')">{{ t('cognitive.businessTwin.backend.retry') }}</n-button>
    </template>
  </n-result>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NResult, NSpin } from 'naive-ui'
import { computed } from 'vue'
import { BackendStateEnum, type BackendState } from '../types'

const props = defineProps<{
  state: BackendState
  message?: string
}>()

defineEmits<{ retry: [] }>()

const title = computed(() => {
  if (props.state === BackendStateEnum.Gap) return t('cognitive.businessTwin.backend.gapTitle')
  if (props.state === BackendStateEnum.Empty) return t('cognitive.businessTwin.backend.emptyTitle')
  if (props.state === BackendStateEnum.Forbidden) return t('cognitive.businessTwin.backend.forbiddenTitle')
  return t('cognitive.businessTwin.backend.errorTitle')
})

const description = computed(() => {
  if (props.state === BackendStateEnum.Gap) return t('cognitive.businessTwin.backend.gapDescription')
  if (props.message) return props.message
  if (props.state === BackendStateEnum.Empty) return t('cognitive.businessTwin.backend.emptyDescription')
  return ''
})

const resultStatus = computed(() => {
  if (props.state === BackendStateEnum.Forbidden) return '403'
  if (props.state === BackendStateEnum.Error) return 'error'
  return 'info'
})

const canRetry = computed(() => props.state === BackendStateEnum.Error)
</script>

<style lang="scss" scoped>
.backend-gap-state {
  padding: var(--spacing-32) var(--spacing-16);
}
.backend-loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--spacing-8);
  padding: var(--spacing-32) var(--spacing-16);
  color: var(--color-text-secondary);
  font-size: var(--font-size-12);
}
.loading-text {
  opacity: 0.8;
}
</style>
