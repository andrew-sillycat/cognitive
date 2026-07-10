<template>
  <main class="cognitive-center-layout">
    <aside class="cognitive-sidebar" :aria-label="t('cognitive.nav.sidebarLabel')">
      <div class="sidebar-brand">
        <span class="brand-icon" aria-hidden="true">◆</span>
        <span class="brand-text">
          <span class="brand-name">{{ t('cognitive.nav.brandName') }}</span>
          <span class="brand-tagline">{{ t('cognitive.nav.brandTagline') }}</span>
        </span>
      </div>
      <CognitiveNav />
    </aside>

    <section class="cognitive-main">
      <n-config-provider class="cognitive-provider">
        <router-view />
      </n-config-provider>
    </section>
  </main>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NConfigProvider } from 'naive-ui'
import CognitiveNav from '../components/CognitiveNav.vue'
</script>

<style lang="scss" scoped>
.cognitive-center-layout {
  position: relative;
  min-height: 100vh;
  --cognitive-sidebar-width: 148px;
  // Warm paper token block — cascades to all cognitive pages.
  --ink: #2E2E2E;
  --muted: #6E6862;
  --faint: #8A847C;
  --paper: #F3EFEA;
  --paper-2: #FAF9F6;
  --panel: #FFFFFF;
  --line: #E5DFD7;
  --line-soft: #EFEAE3;
  --grid: rgba(181, 122, 78, 0.05);
  --graph: #B57A4E;
  --source: #B57A4E;
  --good: #B57A4E;
  --gap: #A66A2E;
  --missing: #8A847C;
  --danger: #C76B5B;
  color: var(--ink);
  background:
    radial-gradient(circle at 14% 8%, rgba(181, 122, 78, 0.08), transparent 30%),
    radial-gradient(circle at 82% 2%, rgba(166, 106, 46, 0.06), transparent 32%),
    #FAF9F6;
  overflow-x: hidden;

  &::before {
    content: '';
    position: fixed;
    inset: 0;
    pointer-events: none;
    background-image:
      linear-gradient(var(--grid) 1px, transparent 1px),
      linear-gradient(90deg, var(--grid) 1px, transparent 1px);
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
  background: var(--paper-2);
  border-right: 1px solid var(--line-soft);
  box-shadow: var(--shadow-xl);
}

.sidebar-brand {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-10);
  min-height: 48px;
  padding: 0 var(--spacing-12);
  border-bottom: 1px solid var(--line-soft);
  color: var(--graph);
}

.brand-icon {
  @apply f-center;
  flex: 0 0 var(--spacing-24);
  width: var(--spacing-24);
  height: var(--spacing-24);
  border-radius: var(--radius-sm);
  background: var(--line-soft);
  color: var(--graph);
  font-size: var(--font-size-14);
}

.brand-text {
  display: flex;
  flex-direction: column;
  line-height: 1.15;
  transition: opacity var(--duration-fast) var(--ease-out);
}
.brand-name {
  color: var(--ink);
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.02em;
}
.brand-tagline {
  color: var(--ink);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-regular);
  opacity: var(--sidebar-label-opacity);
}

.cognitive-main {
  position: relative;
  z-index: 1;
  min-height: 100vh;
  margin-left: var(--cognitive-sidebar-width);
  background: transparent;
}

.cognitive-provider {
  display: contents;
}
</style>
