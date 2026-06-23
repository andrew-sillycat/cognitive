<template>
  <n-result class="backend-gap-state" :status="resultStatus" :title="title" :description="description">
    <template v-if="canRetry" #footer>
      <n-button secondary @click="$emit('retry')">{{ t('cognitive.businessTwin.backend.retry') }}</n-button>
    </template>
  </n-result>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NResult } from 'naive-ui'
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
  if (props.message) return props.message
  if (props.state === BackendStateEnum.Gap) return t('cognitive.businessTwin.backend.gapDescription')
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
</style>
