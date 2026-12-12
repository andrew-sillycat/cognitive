<template>
  <aside class="panel cat-panel">
    <div class="panel-head">{{ t('cognitive.glossary.panelCategory') }}</div>
    <div class="panel-body">
      <ServiceGapState
        v-if="result.state !== ServiceStateEnum.Ready"
        :state="result.state"
        :message="result.message"
        @retry="$emit('retry')" />
    </div>
  </aside>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import ServiceGapState from './ServiceGapState.vue'
import { ServiceStateEnum, type ServiceResult } from '../types'

defineProps<{ result: ServiceResult<unknown> }>()
defineEmits<{ retry: [] }>()
</script>

<style lang="scss" scoped>
.cat-panel {
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  background: var(--panel);
  overflow: hidden;
}

.panel-head {
  border-bottom: 1px solid var(--line);
  background: var(--paper);
  padding: var(--spacing-11) var(--spacing-13);
  color: var(--ink);
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
}

.panel-body {
  padding: var(--spacing-8);
}
</style>
