<template>
  <main :class="['cognitive-center-layout', { 'nav-collapsed': navCollapsed, 'ontology-modeling': isModeling }]">
    <aside ref="sidebarRef" class="cognitive-sidebar" :aria-label="t('cognitive.nav.sidebarLabel')">
      <div class="sidebar-brand">
        <button
          class="product-trigger"
          type="button"
          aria-controls="cognitive-product-menu"
          :aria-expanded="productMenuOpen"
          @click="productMenuOpen = !productMenuOpen">
          <span class="brand-mark" aria-hidden="true">C</span>
          <span class="brand-copy">
            <strong>{{ t('cognitive.nav.brandName') }}</strong>
            <small>{{ t('cognitive.nav.brandTagline') }}</small>
          </span>
          <span class="product-caret" aria-hidden="true">⌃</span>
        </button>

        <button
          class="sidebar-collapse"
          type="button"
          :title="navCollapsed ? t('cognitive.nav.shell.expandNav') : t('cognitive.nav.shell.collapseNav')"
          :aria-label="navCollapsed ? t('cognitive.nav.shell.expandNav') : t('cognitive.nav.shell.collapseNav')"
          @click="toggleNavigation">
          <span aria-hidden="true">‹</span>
        </button>

        <Transition name="product-menu">
          <section
            v-if="productMenuOpen"
            id="cognitive-product-menu"
            class="product-menu"
            :aria-label="t('cognitive.nav.shell.productMenuTitle')">
            <span class="product-menu-title">{{ t('cognitive.nav.shell.productMenuTitle') }}</span>
            <router-link class="product-option" :to="{ name: 'CognitiveAiFoundation' }" @click="closeProductMenu">
              <span class="product-option-icon" aria-hidden="true">模</span>
              <span>
                <strong>{{ t('cognitive.nav.shell.modelAiFoundation') }}</strong>
                <small>{{ t('cognitive.nav.shell.modelAiFoundationDesc') }}</small>
              </span>
              <i aria-hidden="true">›</i>
            </router-link>
            <router-link class="product-option" :to="{ name: 'CognitiveHome' }" @click="closeProductMenu">
              <span class="product-option-icon" aria-hidden="true">总</span>
              <span>
                <strong>{{ t('cognitive.nav.shell.platformOverview') }}</strong>
                <small>{{ t('cognitive.nav.shell.platformOverviewDesc') }}</small>
              </span>
              <i aria-hidden="true">›</i>
            </router-link>
          </section>
        </Transition>
      </div>

      <CognitiveNav :collapsed="navCollapsed" />

      <footer class="sidebar-footer">
        <button class="utility-icon theme-control" type="button" :title="isDark ? '切换到日间模式' : '切换到夜间模式'" :aria-label="isDark ? '切换到日间模式' : '切换到夜间模式'" @click="toggleDark()">
          <span aria-hidden="true">{{ isDark ? '☀' : '☾' }}</span>
        </button>
        <button
          class="collapse-control"
          type="button"
          :title="navCollapsed ? t('cognitive.nav.shell.expandNav') : t('cognitive.nav.shell.collapseNav')"
          @click="toggleNavigation">
          <span aria-hidden="true">‹</span>
          <b>{{ navCollapsed ? t('cognitive.nav.shell.expandNav') : t('cognitive.nav.shell.collapseNav') }}</b>
        </button>
      </footer>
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
import { useTheme } from '@dintal/design-system'
import { onClickOutside, onKeyStroke } from '@vueuse/core'
import { NConfigProvider } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import CognitiveNav from '../components/CognitiveNav.vue'

const NAV_COLLAPSE_STORAGE_KEY = 'dintal-global-nav-collapsed'

const route = useRoute()
const isModeling = computed(() => ['CognitiveBusinessMap', 'CognitiveOntologyDefinitionLibrary', 'CognitiveGlossary', 'CognitiveDataStandards', 'CognitiveFunctions', 'CognitiveAiOrchestration', 'CognitiveGroups', 'CognitiveCreateEntity', 'CognitiveCreateRelation', 'CognitiveEntityWorkbench', 'CognitivePropertyDetail'].includes(String(route.name)))
onMounted(() => {
  if (document.querySelector('link[data-modeling-styles]')) return
  const style = document.createElement('link')
  style.rel = 'stylesheet'
  style.href = '/ontology-modeling.css?rev=20261020-consistency'
  style.dataset.modelingStyles = ''
  document.head.append(style)
})
const { isDark, toggleDark } = useTheme()
const sidebarRef = ref<HTMLElement | null>(null)
const productMenuOpen = ref(false)
const navCollapsed = ref(readCollapsedState())

onClickOutside(sidebarRef, closeProductMenu)
onKeyStroke('Escape', closeProductMenu)
watch(() => route.fullPath, closeProductMenu)
watch(isDark, syncThemeAttribute, { immediate: true })

function readCollapsedState(): boolean {
  try {
    return window.localStorage.getItem(NAV_COLLAPSE_STORAGE_KEY) === '1'
  } catch {
    return false
  }
}

function closeProductMenu(): void {
  productMenuOpen.value = false
}

function syncThemeAttribute(dark: boolean): void {
  document.documentElement.dataset.theme = dark ? 'dark' : 'light'
  document.documentElement.classList.toggle('dark', dark)
}

function toggleNavigation(): void {
  navCollapsed.value = !navCollapsed.value
  closeProductMenu()
  try {
    window.localStorage.setItem(NAV_COLLAPSE_STORAGE_KEY, navCollapsed.value ? '1' : '0')
  } catch {
    // Storage can be unavailable in hardened browser contexts; the UI still works for this session.
  }
}

</script>

<style lang="scss" scoped>
.cognitive-center-layout {
  position: relative;
  min-height: 100vh;
  --cognitive-nav-expanded: 176px;
  --cognitive-nav-collapsed: 58px;
  --cognitive-sidebar-width: var(--cognitive-nav-expanded);
  --sidebar-label-opacity: 1;
  --ink: #111827;
  --muted: #6b7280;
  --faint: #9ca3af;
  --paper: #f3f4f6;
  --paper-2: #f9fafb;
  --panel: #ffffff;
  --line: #e5e7eb;
  --line-soft: #f3f4f6;
  --grid: rgba(37, 99, 235, 0.04);
  --graph: #2563eb;
  --blue: #2563eb;
  --green: #16a34a;
  --amber: #d97706;
  --accent-soft: #eff6ff;
  --source: #2563eb;
  --good: #16a34a;
  --gap: #d97706;
  --missing: #9ca3af;
  --danger: #dc2626;
  --diff-add: #16a34a;
  --diff-modify: #2563eb;
  --diff-delete: #dc2626;
  --diff-pending: #d97706;
  /* Density scale: quiet headings, readable body, tight rows. */
  --fs-page-title: 16px;
  --fs-section: 13px;
  --fs-body: 12.5px;
  --fs-meta: 11px;
  --fw-bold: 700;
  --fw-semi: 650;
  --fw-medium: 500;
  --content-x: clamp(16px, 3vw, 28px);
  --row-pad-y: 8px;
  --card-pad: 12px 14px;
  color: var(--ink);
  background: var(--paper);
  overflow-x: hidden;

}

.cognitive-center-layout.nav-collapsed {
  --cognitive-sidebar-width: var(--cognitive-nav-collapsed);
  --sidebar-label-opacity: 0;
}

.cognitive-sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  z-index: var(--z-sticky, 1000);
  display: grid;
  grid-template-rows: auto minmax(0, 1fr) auto;
  width: var(--cognitive-sidebar-width);
  overflow: visible;
  border-right: 1px solid var(--line);
  background: var(--panel);
  box-shadow: 7px 0 25px rgba(55, 42, 31, 0.035);
  backdrop-filter: blur(18px);
  transition: width 180ms ease;
}

.sidebar-brand {
  position: relative;
  height: 58px;
  padding: 7px 8px;
  border-bottom: 1px solid var(--line);
}

.sidebar-collapse {
  position: absolute;
  top: 20px;
  right: 7px;
  z-index: 2;
  width: 18px;
  height: 18px;
  display: grid;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: var(--faint);
  font-size: 15px;
  line-height: 1;
  cursor: pointer;
}

.sidebar-collapse:hover,
.sidebar-collapse:focus-visible {
  outline: 0;
  background: var(--paper-2);
  color: var(--graph);
}

.product-trigger {
  width: 100%;
  height: 42px;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 5px 6px;
  border: 1px solid transparent;
  border-radius: 9px;
  background: transparent;
  color: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 150ms ease, background 150ms ease;

  &:hover,
  &[aria-expanded='true'] {
    border-color: var(--line);
    background: #fff;
  }

  &:focus-visible {
    outline: 2px solid rgba(37, 99, 235, 0.35);
    outline-offset: 1px;
  }
}

.brand-mark {
  width: 30px;
  height: 30px;
  display: grid;
  place-items: center;
  flex: 0 0 30px;
  border-radius: 8px;
  background: var(--graph);
  color: #fff;
  box-shadow: 0 4px 12px rgba(37, 99, 235, 0.18);
  font-family: system-ui, sans-serif;
  font-size: 15px;
  font-weight: 700;
}

.brand-copy {
  min-width: 0;
  display: flex;
  flex: 1;
  flex-direction: column;
  line-height: 1.05;
  opacity: var(--sidebar-label-opacity);
  transition: opacity 140ms ease;

  strong {
    color: var(--ink);
    font-size: 12px;
    font-weight: 850;
    white-space: nowrap;
  }

  small {
    margin-top: 4px;
    color: var(--faint);
    font-size: 7px;
    font-weight: 750;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    white-space: nowrap;
  }
}

.product-caret {
  margin-left: auto;
  color: var(--faint);
  font-size: 10px;
  transition: transform 150ms ease, opacity 140ms ease;
}

.product-trigger[aria-expanded='true'] .product-caret {
  transform: rotate(180deg);
}

.product-menu {
  position: fixed;
  top: 9px;
  left: calc(var(--cognitive-sidebar-width) + 8px);
  z-index: 1200;
  width: 318px;
  padding: 9px;
  border: 1px solid var(--line);
  border-radius: 15px;
  background: var(--panel);
  box-shadow: 0 14px 55px rgba(17, 24, 39, 0.14);
  transition: left 180ms ease;
}

.product-menu-title {
  display: block;
  padding: 5px 7px 8px;
  color: var(--faint);
  font-size: 9px;
  font-weight: 900;
  letter-spacing: 0.09em;
  text-transform: uppercase;
}

.product-option {
  display: grid;
  grid-template-columns: 32px minmax(0, 1fr) auto;
  gap: 9px;
  align-items: center;
  padding: 9px;
  border: 1px solid transparent;
  border-radius: 11px;
  color: var(--muted);
  text-decoration: none;
  transition: border-color 140ms ease, background 140ms ease;

  &:hover,
  &:focus-visible {
    border-color: var(--line);
    outline: none;
    background: var(--paper-2);
  }

  strong {
    display: block;
    color: var(--ink);
    font-size: 11px;
    font-weight: 850;
  }

  small {
    display: block;
    margin-top: 3px;
    color: var(--faint);
    font-size: 8px;
    line-height: 1.35;
  }

  i {
    color: var(--graph);
    font-size: 11px;
    font-style: normal;
  }
}

.product-option-icon {
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  border-radius: 9px;
  background: var(--paper-2);
  color: var(--graph);
  font-size: 12px;
  font-weight: 850;
}

.sidebar-footer {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 3px;
  padding: 6px 7px;
  border-top: 1px solid var(--line);
}

.theme-control {
  width: 100%;
  height: 32px;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 0 10px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--muted);
  font-size: 9px;
  font-weight: 850;
  text-align: left;
  cursor: pointer;
}

.theme-control:hover,
.theme-control:focus-visible {
  outline: 0;
  background: var(--paper-2);
  color: var(--graph);
}

.theme-control span {
  width: 15px;
  text-align: center;
  font-size: 13px;
}

.utility-icon {
  width: 28px;
  height: 28px;
  display: grid;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--faint);
  font-size: 14px;
  cursor: pointer;
}

.utility-icon:hover,
.utility-icon:focus-visible {
  outline: 0;
  background: var(--paper-2);
  color: var(--graph);
}

.collapse-control {
  width: 100%;
  height: 32px;
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 0 10px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: #6B7280;
  font-size: 9px;
  font-weight: 900;
  cursor: pointer;

  &:hover,
  &:focus-visible {
    outline: none;
    background: var(--paper-2);
    color: var(--graph);
  }

  span {
    font-size: 15px;
  }
}

.nav-collapsed {
  .sidebar-brand {
    padding: 7px;
  }

  .product-trigger {
    justify-content: center;
    padding: 4px;
  }

  .brand-copy,
  .product-caret,
  .sidebar-collapse,
  .theme-control b,
  .collapse-control b {
    display: none;
  }

  .sidebar-footer {
    padding: 6px;
  }

  .collapse-control {
    justify-content: center;
    padding: 0;

    span {
      transform: rotate(180deg);
    }
  }

  .theme-control {
    justify-content: center;
    padding: 0;
  }

  .theme-control span {
    font-size: 14px;
  }

}

.cognitive-main {
  position: relative;
  z-index: 1;
  min-width: 0;
  min-height: 100vh;
  margin-left: var(--cognitive-sidebar-width);
  background: transparent;
  transition: margin-left 180ms ease;
}

.cognitive-provider {
  display: contents;
}

.product-menu-enter-active,
.product-menu-leave-active {
  transition: opacity 150ms ease, transform 150ms ease;
}

.product-menu-enter-from,
.product-menu-leave-to {
  opacity: 0;
  transform: translateX(-6px) scale(0.985);
}

// Keep page introductions useful without letting them push the working surface
// below the fold. These are intentionally limited to the shared hero patterns;
// detail cards and data tables keep their own spacing.
:global(.cognitive-main .page-hero) {
  padding: 18px 22px !important;
}

:global(.cognitive-main .page-hero h1) {
  margin: 5px 0 5px !important;
  font-size: var(--fs-page-title, 16px) !important;
  line-height: 1.25 !important;
}

:global(.cognitive-main .page-hero p) {
  font-size: 11px !important;
  line-height: 1.5 !important;
}

// The work surface is organised by whitespace and dividers. Rounded boxes are
// reserved for actual inputs, dialogs and destructive confirmations.
:global(.cognitive-main .page-hero),
:global(.cognitive-main .page-head),
:global(.cognitive-main .page-header),
:global(.cognitive-main .wb-header),
:global(.cognitive-main .runtime-hero) {
  padding: 4px 0 16px !important;
  border: 0 !important;
  border-bottom: 1px solid var(--line) !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}

:global(.cognitive-main .journey-card),
:global(.cognitive-main .workspace-panel),
:global(.cognitive-main .workspace-row),
:global(.cognitive-main .context-panel),
:global(.cognitive-main .panel-card),
:global(.cognitive-main .catalog-toolbar),
:global(.cognitive-main .stats),
:global(.cognitive-main .wb-context),
:global(.cognitive-main .wb-segments) {
  border: 0 !important;
  border-top: 1px solid var(--line) !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}

:global(.cognitive-main .journey-list),
:global(.cognitive-main .workspace-list) {
  gap: 0 !important;
}

:global(.cognitive-main .journey-card),
:global(.cognitive-main .workspace-row) {
  border-bottom: 1px solid var(--line-soft) !important;
}

:global(.cognitive-main .runtime-hero) {
  padding: 16px 18px !important;
}

:global(.cognitive-main .runtime-hero h2) {
  margin: 4px 0 3px !important;
  font-size: var(--fs-page-title, 16px) !important;
}

:global(.cognitive-main .runtime-hero p) {
  font-size: 10px !important;
}

:global(.cognitive-main .page-head),
:global(.cognitive-main .page-header) {
  margin-bottom: 12px !important;
}

:global(.cognitive-main .page-head h1),
:global(.cognitive-main .page-header h1) {
  margin-top: 3px !important;
  margin-bottom: 4px !important;
  font-size: var(--fs-page-title, 16px) !important;
  line-height: 1.25 !important;
}

:global(.cognitive-main .page-head p),
:global(.cognitive-main .page-header p) {
  font-size: 11px !important;
  line-height: 1.5 !important;
}

// Summary numbers read as one information rail, rather than a grid of cards.
:global(.cognitive-main .summary-grid) {
  gap: 0 !important;
  border-top: 1px solid var(--line) !important;
  border-bottom: 1px solid var(--line) !important;
}

:global(.cognitive-main .summary-grid article) {
  border: 0 !important;
  border-right: 1px solid var(--line) !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}

:global(.cognitive-main .summary-grid article:last-child) {
  border-right: 0 !important;
}

// Settings are a list of controls; the row divider carries enough structure.
:global(.cognitive-main .settings-grid) {
  gap: 0 !important;
  border-top: 1px solid var(--line) !important;
  border-bottom: 1px solid var(--line) !important;
}

:global(.cognitive-main .setting-card) {
  border: 0 !important;
  border-bottom: 1px solid var(--line-soft) !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}

:global(.cognitive-main .setting-card:nth-last-child(-n + 2)) {
  border-bottom: 0 !important;
}

@media (max-width: 760px) {
  .cognitive-center-layout {
    --cognitive-sidebar-width: var(--cognitive-nav-collapsed);
    --sidebar-label-opacity: 0;
  }

  .sidebar-brand {
    padding: 7px;
  }

  .product-trigger {
    justify-content: center;
    padding: 4px;
  }

  .brand-copy,
  .product-caret,
  .theme-control b,
  .collapse-control b {
    display: none;
  }

  .product-menu {
    left: 66px;
    width: min(318px, calc(100vw - 74px));
  }

  .sidebar-footer {
    padding: 5px;
  }

  .collapse-control {
    justify-content: center;
    padding: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .cognitive-sidebar,
  .cognitive-main,
  .product-menu,
  .product-trigger,
  .product-menu-enter-active,
  .product-menu-leave-active {
    transition: none;
  }
}
</style>

<!-- Dark theme overrides stay unscoped: html[data-theme] plus cross-component rules
     (CognitiveNav, router-view pages) cannot be expressed from a scoped block. -->
<style lang="scss">
html[data-theme='dark'] .cognitive-center-layout {
  --ink: #f9fafb;
  --muted: #9ca3af;
  --faint: #9ca3af;
  --paper: #111827;
  --paper-2: #273244;
  --panel: #1f2937;
  --line: #374151;
  --line-soft: #273244;
  --graph: #3b82f6;
  --blue: #3b82f6;
  --green: #4ade80;
  --amber: #f59e0b;
  --accent-soft: #1e3a5f;
  --source: #60a5fa;
  --good: #4ade80;
  --gap: #f59e0b;
  --danger: #f87171;
  --diff-add: #4ade80;
  --diff-modify: #60a5fa;
  --diff-delete: #f87171;
  --diff-pending: #f59e0b;
  color: var(--ink);
  background: var(--paper);
}

html[data-theme='dark'] .cognitive-sidebar {
  border-color: #374151;
  background: #1f2937;
  box-shadow: 7px 0 25px rgba(0, 0, 0, 0.16);
}

html[data-theme='dark'] .cognitive-sidebar,
html[data-theme='dark'] .cognitive-main {
  color: #f9fafb;
}

html[data-theme='dark'] .brand-copy strong,
html[data-theme='dark'] .nav-domain-link,
html[data-theme='dark'] .nav-project-link,
html[data-theme='dark'] .theme-control,
html[data-theme='dark'] .collapse-control {
  color: #9ca3af;
}

html[data-theme='dark'] .nav-domain-link.active,
html[data-theme='dark'] .nav-project-link.active {
  background: #273244;
  color: #3b82f6;
}

html[data-theme='dark'] .nav-domain-link:hover,
html[data-theme='dark'] .nav-project-link:hover,
html[data-theme='dark'] .theme-control:hover,
html[data-theme='dark'] .collapse-control:hover {
  background: #273244;
  color: #3b82f6;
}

html[data-theme='dark'] .product-menu,
html[data-theme='dark'] .product-option,
html[data-theme='dark'] .product-option strong {
  background: #1f2937;
  color: #f9fafb;
}

html[data-theme='dark'] .sidebar-brand,
html[data-theme='dark'] .sidebar-footer {
  border-color: #374151;
}

html[data-theme='dark'] .cognitive-main .projects-page,
html[data-theme='dark'] .cognitive-main .cognitive-home,
html[data-theme='dark'] .cognitive-main .factory-workbench,
html[data-theme='dark'] .cognitive-main .enterprise-library {
  color: #f9fafb;
}

html[data-theme='dark'] .cognitive-main .project-card,
html[data-theme='dark'] .cognitive-main .panel,
html[data-theme='dark'] .cognitive-main .panel-card,
html[data-theme='dark'] .cognitive-main .candidate-panel,
html[data-theme='dark'] .cognitive-main .control-card,
html[data-theme='dark'] .cognitive-main .workspace-panel,
html[data-theme='dark'] .cognitive-main .workspace-row {
  border-color: #374151 !important;
  background: #1f2937 !important;
  box-shadow: none !important;
}

html[data-theme='dark'] .cognitive-main input,
html[data-theme='dark'] .cognitive-main textarea,
html[data-theme='dark'] .cognitive-main select {
  border-color: #4b5563 !important;
  background: #111827 !important;
  color: #f9fafb !important;
}

html[data-theme='dark'] .cognitive-main .projects-page h1,
html[data-theme='dark'] .cognitive-main .projects-page h2,
html[data-theme='dark'] .cognitive-main .projects-page b,
html[data-theme='dark'] .cognitive-main .projects-page strong {
  color: #f9fafb !important;
}

html[data-theme='dark'] .cognitive-main .projects-page p,
html[data-theme='dark'] .cognitive-main .projects-page small,
html[data-theme='dark'] .cognitive-main .page-hint,
html[data-theme='dark'] .cognitive-main .project-meta {
  color: #9ca3af !important;
}

html[data-theme='dark'] .cognitive-main .project-mark {
  background: #273244 !important;
  color: #3b82f6 !important;
}

html[data-theme='dark'] .cognitive-main .project-card-foot {
  border-color: #3d3935 !important;
}
</style>
