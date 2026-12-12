<template>
  <main :class="['cognitive-center-layout', { 'nav-collapsed': compactNav }]">
    <aside ref="sidebarRef" class="cognitive-sidebar" :inert="copilotModal" :aria-label="t('cognitive.nav.sidebarLabel')">
      <div class="sidebar-brand">
        <button
          class="product-trigger"
          type="button"
          :aria-label="t('cognitive.nav.brandName')"
          aria-controls="cognitive-product-menu"
          :aria-expanded="productMenuOpen"
          @click="productMenuOpen = !productMenuOpen">
          <span class="brand-mark" aria-hidden="true">C</span>
          <span class="brand-copy">
            <strong>{{ t('cognitive.nav.brandName') }}</strong>
            <small>{{ t('cognitive.nav.brandTagline') }}</small>
          </span>
          <svg class="product-caret" aria-hidden="true" viewBox="0 0 24 24"><path d="m6 9 6 6 6-6" /></svg>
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
            <router-link class="product-option" :to="{ name: 'CognitiveOntologyDesign' }" @click="closeProductMenu">
              <span class="product-option-icon" aria-hidden="true">本</span>
              <span>
                <strong>{{ t('cognitive.nav.shell.ontologyDesign') }}</strong>
                <small>{{ t('cognitive.nav.shell.ontologyDesignDesc') }}</small>
              </span>
              <i aria-hidden="true">›</i>
            </router-link>
          </section>
        </Transition>
      </div>

      <CognitiveNav :collapsed="compactNav" />

      <footer class="sidebar-footer">
        <button
          ref="copilotTrigger"
          class="copilot-trigger"
          type="button"
          title="全局助手"
          aria-label="全局助手"
          aria-controls="global-copilot"
          :aria-expanded="copilotOpen"
          @click="copilotOpen = !copilotOpen">
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" aria-hidden="true">
            <path d="M10 4Q10 13 2 13Q10 13 10 22Q10 13 18 13Q10 13 10 4Z" />
            <path d="M18 2Q18 6 14 6Q18 6 18 10Q18 6 22 6Q18 6 18 2Z" />
          </svg>
          <span>全局助手</span>
        </button>
        <button class="utility-icon theme-control" type="button" :title="isDark ? '切换到日间模式' : '切换到夜间模式'" :aria-label="isDark ? '切换到日间模式' : '切换到夜间模式'" @click="toggleDark()">
          <svg aria-hidden="true" viewBox="0 0 24 24">
            <path v-if="isDark" d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5M7.5 12a4.5 4.5 0 1 0 9 0 4.5 4.5 0 1 0-9 0Z" />
            <path v-else d="M20.5 14.5A9 9 0 0 1 9.5 3.5a9 9 0 1 0 11 11Z" />
          </svg>
        </button>
        <button
          v-if="!mobile"
          class="collapse-control"
          :aria-label="navCollapsed ? t('cognitive.nav.shell.expandNav') : t('cognitive.nav.shell.collapseNav')"
          type="button"
          :title="navCollapsed ? t('cognitive.nav.shell.expandNav') : t('cognitive.nav.shell.collapseNav')"
          @click="toggleNavigation">
          <svg aria-hidden="true" viewBox="0 0 24 24"><path d="M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2ZM9 4v16m7-11-3 3 3 3" /></svg>
          <b>{{ navCollapsed ? t('cognitive.nav.shell.expandNav') : t('cognitive.nav.shell.collapseNav') }}</b>
        </button>
      </footer>
    </aside>

    <section class="cognitive-main" :class="{ 'copilot-docked': copilotOpen && !copilotModal, 'ontology-modeling': isModeling }" :inert="copilotModal">
      <n-config-provider class="cognitive-provider">
        <router-view :key="route.name === 'CognitiveOntologyDesign' || route.name === 'CognitiveSceneViews' ? identityKey : undefined" />
      </n-config-provider>
    </section>
    <GlobalCopilot :key="identityKey" :open="copilotOpen" :modal="copilotModal" @open="copilotOpen = true" @close="closeCopilot" />
  </main>
</template>

<script setup lang="ts">
import { parseJWT, useAuthStore } from '@dintal/auth'
import { t } from '@dintal/i18n'
import { useTheme } from '@dintal/design-system'
import { onClickOutside, onKeyStroke, useMediaQuery } from '@vueuse/core'
import { NConfigProvider } from 'naive-ui'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import CognitiveNav from '../components/CognitiveNav.vue'
import GlobalCopilot from '../components/GlobalCopilot.vue'

const NAV_COLLAPSE_STORAGE_KEY = 'dintal-global-nav-collapsed'

const route = useRoute()
// Only invalidate the local view. Identity and permissions are checked by the server.
const auth = useAuthStore()
const identityKey = computed(() => {
  const claims = auth.accessToken ? parseJWT(auth.accessToken) : null
  return JSON.stringify([claims?.iss, claims?.sub, claims?.tenant_id, claims?.org_id, claims?.permissions, auth.user?.roles])
})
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
const mobile = useMediaQuery('(max-width: 760px)')
const compactNav = computed(() => navCollapsed.value || mobile.value)
const copilotTrigger = ref<HTMLButtonElement>()
const copilotOpen = ref(false)
const narrowViewport = useMediaQuery('(max-width: 1199px)')
const copilotModal = computed(() => copilotOpen.value && narrowViewport.value)

function closeCopilot(): void {
  copilotOpen.value = false
  nextTick(() => copilotTrigger.value?.focus())
}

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
  --cognitive-nav-expanded: 196px;
  --cognitive-nav-collapsed: 58px;
  --cognitive-sidebar-width: var(--cognitive-nav-expanded);
  --copilot-width: clamp(340px, 26vw, 420px);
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
}

.cognitive-sidebar {
  --nav-paper: #fff;
  --nav-hover: #f5f7fa;
  --nav-line: #dfe4eb;
  --nav-ink: #172235;
  --nav-body: #344156;
  --nav-sub: #5b687b;
  --nav-blue: #2156c2;
  --nav-selected: #e6eeff;
  position: fixed;
  inset: 0 auto 0 0;
  z-index: var(--z-sticky, 1000);
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: auto minmax(0, 1fr) auto;
  width: var(--cognitive-sidebar-width);
  border-right: 1px solid var(--nav-line);
  background: var(--nav-paper);
  color: var(--nav-body);
  font: 400 14px/1.45 system-ui, sans-serif;
  transition: width 180ms ease;

  svg {
    width: 18px;
    height: 18px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.7;
    stroke-linecap: round;
    stroke-linejoin: round;
    flex: none;
  }
  button {
    display: flex;
    align-items: center;
    gap: 9px;
    min-height: 36px;
    padding: 0 10px;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: inherit;
    font: inherit;
    cursor: pointer;
    &:hover { background: var(--nav-hover); }
    &[aria-expanded='true'] { background: var(--nav-selected); color: var(--nav-blue); }
  }
  :is(button, a):focus-visible { outline: 2px solid var(--nav-blue); outline-offset: -2px; }
}
.sidebar-brand {
  padding: 8px;
  border-bottom: 1px solid var(--nav-line);
}
.product-trigger { width: 100%; height: 46px; text-align: left; }
.brand-mark {
  display: grid;
  place-items: center;
  flex: 0 0 30px;
  height: 30px;
  border-radius: 7px;
  background: #2156c2;
  color: #fff;
  font-size: 16px;
  font-weight: 700;
}
.brand-copy {
  min-width: 0;
  display: grid;
  strong { color: var(--nav-ink); font-size: 15px; }
  small {
    color: var(--nav-sub);
    font-size: 12px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
.product-caret { margin-left: auto; color: var(--nav-sub); }
.product-trigger[aria-expanded='true'] .product-caret { transform: rotate(180deg); }

.product-menu {
  position: fixed;
  top: 9px;
  left: calc(var(--cognitive-sidebar-width) + 8px);
  z-index: 1200;
  width: min(318px, calc(100vw - 74px));
  padding: 9px;
  border: 1px solid var(--nav-line);
  border-radius: 8px;
  background: var(--nav-paper);
  box-shadow: 0 14px 55px rgba(17, 24, 39, 0.14);
  transition: left 180ms ease;
}

.product-menu-title {
  display: block;
  padding: 5px 7px 8px;
  color: var(--nav-sub);
  font-size: 12px;
  font-weight: 600;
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
  border-radius: 6px;
  color: var(--nav-body);
  text-decoration: none;
  transition: border-color 140ms ease, background 140ms ease;

  &:hover,
  &:focus-visible {
    border-color: var(--nav-line);
    outline: none;
    background: var(--nav-hover);
  }

  strong {
    display: block;
    color: var(--nav-ink);
    font-size: 14px;
    font-weight: 600;
  }

  small {
    display: block;
    margin-top: 3px;
    color: var(--nav-sub);
    font-size: 12px;
    line-height: 1.35;
  }

  i {
    color: var(--nav-blue);
    font-size: 14px;
    font-style: normal;
  }
}

.product-option-icon {
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  border-radius: 9px;
  background: var(--nav-hover);
  color: var(--nav-blue);
  font-size: 12px;
  font-weight: 600;
}

.sidebar-footer {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 36px;
  gap: 4px;
  padding: 8px;
  border-top: 1px solid var(--nav-line);

  .copilot-trigger {
    grid-column: 1 / -1;
    color: var(--nav-blue);
    font-weight: 600;
    &:hover { background: var(--nav-selected); }
  }
  .theme-control { grid-column: 2; grid-row: 2; padding: 0; justify-content: center; }
  .collapse-control b { font-weight: 400; }
}
.nav-collapsed {
  .sidebar-footer { grid-template-columns: 1fr; }
  .theme-control { grid-column: 1; }
  .sidebar-brand button, .sidebar-footer button { justify-content: center; padding: 0; }
  .brand-copy, .product-caret, .copilot-trigger span, .collapse-control b { display: none; }
  .collapse-control svg { transform: rotate(180deg); }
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

.cognitive-main.copilot-docked {
  margin-right: var(--copilot-width);
  overflow-x: auto;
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
  --nav-paper: #171f2c;
  --nav-hover: #202d40;
  --nav-line: #303d50;
  --nav-ink: #f0f4fa;
  --nav-body: #d4dde9;
  --nav-sub: #a4b2c7;
  --nav-blue: #92b7ff;
  --nav-selected: #213758;
}

html[data-theme='dark'] .cognitive-main {
  color: #f9fafb;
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
