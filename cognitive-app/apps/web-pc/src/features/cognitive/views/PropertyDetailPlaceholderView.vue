<template>
  <main class="property-detail-placeholder">
    <n-result
      status="info"
      :title="t('cognitive.entityWorkbench.propertyDetailTitle')"
      :description="`${entityType} / ${propertyKey}`">
      <template #footer>
        <n-button type="primary" @click="router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } })">
          {{ t('cognitive.entityWorkbench.backWorkbench') }}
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
const propertyKey = computed(() => String(route.params.propertyKey ?? ''))
</script>

<style lang="scss" scoped>
.property-detail-placeholder {
  min-height: 100vh;
  @apply f-center;
  padding: var(--spacing-24);
  background: var(--color-bg-layout);
}
</style>
