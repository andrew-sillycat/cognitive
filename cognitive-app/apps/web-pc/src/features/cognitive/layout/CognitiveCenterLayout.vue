<template>
  <main class="cognitive-center-layout">
    <aside class="cognitive-sidebar" :aria-label="t('cognitive.nav.sidebarLabel')">
      <div class="sidebar-brand">
        <span class="brand-icon" aria-hidden="true">◆</span>
        <span class="brand-text">{{ t('cognitive.nav.brand') }}</span>
      </div>
      <CognitiveNav />
    </aside>

    <section class="cognitive-main">
      <router-view />
    </section>
  </main>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import CognitiveNav from '../components/CognitiveNav.vue'
</script>

<style lang="scss" scoped>
.cognitive-center-layout {
  position: relative;
  min-height: 100vh;
  --cognitive-sidebar-width: 180px;
  color: var(--color-text-primary);
  background:
    radial-gradient(circle at 14% 10%, color-mix(in srgb, var(--color-success), transparent 80%), transparent 28%),
    radial-gradient(circle at 78% 4%, color-mix(in srgb, var(--color-warning), transparent 82%), transparent 30%),
    linear-gradient(135deg, var(--warm-grey-1) 0%, var(--color-bg-layout) 50%, var(--warm-grey-3) 100%);
  overflow-x: hidden;

  &::before {
    content: '';
    position: fixed;
    inset: 0;
    pointer-events: none;
    background-image:
      linear-gradient(color-mix(in srgb, var(--teal-9), transparent 94%) 1px, transparent 1px),
      linear-gradient(90deg, color-mix(in srgb, var(--teal-9), transparent 94%) 1px, transparent 1px);
    background-size: 30px 30px;
    mask-image: radial-gradient(ellipse at center, black 0%, transparent 82%);
  }
}

.cognitive-sidebar {
  position: fixed;
  top: 0;
  bottom: 0;
  left: 0;
  z-index: var(--z-sticky);
  width: var(--cognitive-sidebar-width);
  --sidebar-label-opacity: 1;
  overflow: hidden;
  background: var(--teal-10);
  box-shadow: var(--shadow-xl);
}

.sidebar-brand {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-12);
  min-height: 56px;
  padding: 0 var(--spacing-16);
  border-bottom: 1px solid var(--white-12);
  color: var(--yellow-1);
}

.brand-icon {
  @apply f-center;
  flex: 0 0 var(--spacing-24);
  width: var(--spacing-24);
  height: var(--spacing-24);
  border-radius: var(--radius-sm);
  background: var(--white-12);
  color: var(--yellow-1);
  font-size: var(--font-size-14);
}

.brand-text {
  white-space: nowrap;
  color: var(--yellow-1);
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-bold);
  opacity: var(--sidebar-label-opacity);
  transition: opacity var(--duration-fast) var(--ease-out);
}

.cognitive-main {
  position: relative;
  z-index: 1;
  min-height: 100vh;
  margin-left: var(--cognitive-sidebar-width);
  background: var(--color-bg-base);
}
</style>
