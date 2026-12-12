<template>
  <div v-if="state === ServiceStateEnum.Loading" class="service-loading-state">
    <n-spin size="small" />
    <span class="loading-text">{{ t('cognitive.businessTwin.service.loadingDescription') }}</span>
  </div>
  <n-result v-else class="service-gap-state" :status="resultStatus" :title="title" :description="description">
    <template v-if="canRetry" #footer>
      <n-button secondary @click="$emit('retry')">{{ t('cognitive.businessTwin.service.retry') }}</n-button>
    </template>
  </n-result>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NResult, NSpin } from 'naive-ui'
import { computed } from 'vue'
import { ServiceStateEnum, type ServiceState } from '../types'

const props = defineProps<{
  state: ServiceState
  message?: string
}>()

defineEmits<{ retry: [] }>()

const title = computed(() => {
  if (props.state === ServiceStateEnum.Gap) return t('cognitive.businessTwin.service.gapTitle')
  if (props.state === ServiceStateEnum.Empty) return t('cognitive.businessTwin.service.emptyTitle')
  if (props.state === ServiceStateEnum.Forbidden) return t('cognitive.businessTwin.service.forbiddenTitle')
  return t('cognitive.businessTwin.service.errorTitle')
})

const description = computed(() => {
  if (props.state === ServiceStateEnum.Gap) return t('cognitive.businessTwin.service.gapDescription')
  if (props.message) return props.message
  if (props.state === ServiceStateEnum.Empty) return t('cognitive.businessTwin.service.emptyDescription')
  return ''
})

const resultStatus = computed(() => {
  if (props.state === ServiceStateEnum.Forbidden) return '403'
  if (props.state === ServiceStateEnum.Error) return 'error'
  return 'info'
})

const canRetry = computed(() => props.state === ServiceStateEnum.Error)
</script>

<style lang="scss" scoped>
.service-gap-state {
  padding: var(--spacing-32) var(--spacing-16);
}
.service-loading-state {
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
