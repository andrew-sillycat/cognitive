<template>
  <header class="cognitive-page-header">
    <h1 class="cph-title">{{ title }}</h1>
    <p v-if="subtitle" class="cph-subtitle">{{ subtitle }}</p>
  </header>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  subtitle?: string
}>()
</script>

<style lang="scss" scoped>
.cognitive-page-header {
  display: block;
  width: 100%;
  margin-bottom: 12px;
}

.cph-title {
  display: flex;
  align-items: flex-start;
  gap: var(--spacing-8);
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--fs-page-title, 16px);
  font-weight: var(--fw-bold, 700);
  line-height: 1.25;
  overflow-wrap: anywhere;

  &::before {
    content: '';
    flex: 0 0 auto;
    width: 3px;
    height: 14px;
    border-radius: var(--radius-full);
    background: var(--color-primary);
    margin-top: calc((1.25em - 14px) / 2);
  }
}

.cph-subtitle {
  display: block;
  width: 100%;
  max-width: 880px;
  margin: var(--spacing-4) 0 0;
  color: var(--color-text-secondary);
  font-size: var(--fs-meta, 11px);
  line-height: 1.45;
}
</style>
