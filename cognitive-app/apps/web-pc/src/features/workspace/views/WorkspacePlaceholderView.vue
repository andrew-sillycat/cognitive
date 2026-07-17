<template>
  <section class="workspace-placeholder">
    <div class="ph-card">
      <span class="ph-icon" aria-hidden="true">🚧</span>
      <h1 class="ph-title">{{ title }}</h1>
      <p class="ph-desc">{{ t('cognitive.workspace.placeholder.desc') }}</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()

const title = computed(() => {
  const key = route.meta.titleKey as string | undefined
  return key ? t(key) : t('cognitive.workspace.placeholder.title')
})
</script>

<style lang="scss" scoped>
.workspace-placeholder {
  @apply f-center;
  min-height: 100vh;
  padding: var(--spacing-24);
}

.ph-card {
  @apply f-column;
  align-items: center;
  gap: var(--spacing-8);
  text-align: center;
}

.ph-icon {
  font-size: var(--font-size-30);
  opacity: 0.85;
}

.ph-title {
  margin: 0;
  color: var(--ink);
  font-family: Georgia, serif;
  font-size: var(--font-size-20);
  font-weight: var(--font-weight-bold);
}

.ph-desc {
  margin: 0;
  color: var(--muted);
  font-size: var(--font-size-14);
  line-height: 1.6;
}
</style>
