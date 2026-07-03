<template>
  <section class="workspace-overview">
    <div class="ov-card">
      <span class="ov-icon" aria-hidden="true">⌂</span>
      <h1 class="ov-title">{{ t('cognitive.workspace.overview.welcome') }}</h1>
      <p class="ov-desc">{{ t('cognitive.workspace.overview.desc') }}</p>
    </div>
  </section>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
</script>

<style lang="scss" scoped>
.workspace-overview {
  @apply f-center;
  min-height: 100vh;
  padding: var(--spacing-24);
}

.ov-card {
  @apply f-column;
  align-items: center;
  gap: var(--spacing-10);
  text-align: center;
}

.ov-icon {
  @apply f-center;
  width: var(--spacing-48);
  height: var(--spacing-48);
  border-radius: var(--radius-lg);
  background: rgba(96, 165, 250, 0.12);
  color: var(--graph);
  font-size: var(--font-size-24);
}

.ov-title {
  margin: 0;
  color: var(--ink);
  font-family: Georgia, serif;
  font-size: var(--font-size-24);
  font-weight: var(--font-weight-bold);
}

.ov-desc {
  margin: 0;
  color: var(--muted);
  font-size: var(--font-size-14);
  line-height: 1.6;
}
</style>
