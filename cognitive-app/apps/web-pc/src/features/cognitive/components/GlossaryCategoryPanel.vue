<template>
  <aside class="panel cat-panel">
    <div class="panel-head">{{ t('cognitive.glossary.panelCategory') }}</div>
    <div class="panel-body">
      <BackendGapState
        v-if="result.state !== BackendStateEnum.Ready"
        :state="result.state"
        :message="result.message"
        @retry="$emit('retry')" />
    </div>
  </aside>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import BackendGapState from './BackendGapState.vue'
import { BackendStateEnum, type BackendResult } from '../types'

defineProps<{ result: BackendResult<unknown> }>()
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
