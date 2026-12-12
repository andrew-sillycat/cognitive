<template>
  <main class="file-processing-placeholder">
    <n-result
      status="info"
      :title="t('cognitive.fileProcessing.placeholderTitle')"
      :description="`${t('cognitive.fileProcessing.placeholderDescription')} · ${entityType} / ${assetId}`">
      <template #footer>
        <n-button type="primary" @click="router.push({ name: 'CognitiveBusinessMap' })">
          {{ t('cognitive.businessTwin.backHome') }}
        </n-button>
      </template>
    </n-result>
  </main>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NResult } from 'naive-ui'
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const entityType = computed(() => String(route.params.entityType ?? ''))
const assetId = computed(() => String(route.params.assetId ?? ''))
</script>

<style lang="scss" scoped>
.file-processing-placeholder {
  min-height: 100vh;
  @apply f-center;
  padding: var(--spacing-24);
  background: var(--color-bg-layout);
}
</style>
