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
  margin-bottom: var(--spacing-20);
}

.cph-title {
  display: flex;
  align-items: flex-start;
  gap: var(--spacing-10);
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--font-size-28);
  font-weight: var(--font-weight-bold);
  line-height: 1.4;
  overflow-wrap: anywhere;

  &::before {
    content: '';
    flex: 0 0 auto;
    width: var(--spacing-4);
    height: var(--font-size-24);
    border-radius: var(--radius-full);
    background: var(--color-primary);
    margin-top: calc((1.4em - var(--font-size-24)) / 2);
  }
}

.cph-subtitle {
  display: block;
  width: 100%;
  max-width: 880px;
  margin: var(--spacing-8) 0 0;
  color: var(--color-text-secondary);
  font-size: var(--font-size-14);
  line-height: 1.6;
}
</style>
