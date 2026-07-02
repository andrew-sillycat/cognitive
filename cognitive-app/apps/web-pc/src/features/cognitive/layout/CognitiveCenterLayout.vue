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
      <n-config-provider :theme="darkTheme" class="cognitive-provider">
        <router-view />
      </n-config-provider>
    </section>
  </main>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { darkTheme, NConfigProvider } from 'naive-ui'
import CognitiveNav from '../components/CognitiveNav.vue'
</script>

<style lang="scss" scoped>
.cognitive-center-layout {
  position: relative;
  min-height: 100vh;
  --cognitive-sidebar-width: 148px;
  // Dark token block (cognitive.html palette) — cascades to all cognitive pages.
  --ink: #e2e8f0;
  --muted: #94a3b8;
  --faint: #64748b;
  --paper: #0f172a;
  --paper-2: #0a0f18;
  --panel: #1e293b;
  --line: #334155;
  --line-soft: #1e293b;
  --grid: rgba(148, 163, 184, 0.06);
  --graph: #60a5fa;
  --source: #f59e0b;
  --good: #4ade80;
  --gap: #fbbf24;
  --missing: #64748b;
  --danger: #f87171;
  color: var(--ink);
  background:
    radial-gradient(circle at 14% 8%, rgba(96, 165, 250, 0.10), transparent 30%),
    radial-gradient(circle at 82% 2%, rgba(245, 158, 11, 0.08), transparent 32%),
    #0a0f18;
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
  white-space: nowrap;
  color: var(--ink);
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
  background: transparent;
}

.cognitive-provider {
  display: contents;
}
</style>
