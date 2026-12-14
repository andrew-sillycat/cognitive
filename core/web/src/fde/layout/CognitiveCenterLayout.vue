<template>
  <div class="cognitive-center-layout" :class="{
    'has-ontology': inOntology,
    'with-ontology-rail': inOntology && !mobileOntology,
    'compact-ontology': compactOntology
  }">
    <header class="cognitive-topbar" :inert="copilotModal">
      <div v-if="!inOntology || !mobileOntology" class="brand" :title="t('cognitive.nav.brandName')">
        <svg aria-hidden="true" viewBox="0 0 28 28" width="26" height="26">
          <path d="M23 8 14 3 4.5 8.5v11L14 25l9-5.5" stroke="currentColor" stroke-width="4" fill="none" />
          <circle cx="14" cy="14" r="3.4" fill="currentColor" />
        </svg>
        <strong>{{ t('cognitive.nav.brandName') }}</strong>
      </div>

      <OntologyNav v-if="inOntology" :counts="definitionCounts" :mobile="mobileOntology" :collapsed="compactOntology"
        :docked="copilotDocked" @toggle="collapseOntology = !collapseOntology" @navigate="focusPage" />
      <CognitiveNav
        :open="panel === 'apps'"
        @toggle="panel = panel === 'apps' ? undefined : 'apps'"
        @dismiss="panel = undefined"
        @navigate="enterApp" />

      <div class="utilities">
        <button class="theme-control" type="button" :title="isDark ? '切换到日间模式' : '切换到夜间模式'" :aria-label="isDark ? '切换到日间模式' : '切换到夜间模式'" @click="toggleDark()">
          <svg aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-width="1.7">
            <path v-if="isDark" d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19M5 19l1.5-1.5m11-11L19 5M7.5 12a4.5 4.5 0 1 0 9 0 4.5 4.5 0 1 0-9 0Z" />
            <path v-else d="M20.5 14.5A9 9 0 0 1 9.5 3.5a9 9 0 1 0 11 11Z" />
          </svg>
        </button>
        <button
          ref="copilotTrigger"
          class="copilot-trigger"
          type="button"
          title="全局助手"
          aria-label="全局助手"
          aria-controls="global-copilot"
          :aria-expanded="copilotOpen"
          @click="panel = copilotOpen ? undefined : 'copilot'">
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round" aria-hidden="true">
            <path d="M10 4Q10 13 2 13Q10 13 10 22Q10 13 18 13Q10 13 10 4Z" />
            <path d="M18 2Q18 6 14 6Q18 6 18 10Q18 6 22 6Q18 6 18 2Z" />
          </svg>
          <span>全局助手</span>
        </button>
      </div>
    </header>

    <main ref="main" tabindex="-1" class="cognitive-main" :class="{ 'copilot-docked': copilotDocked, 'ontology-modeling': isModeling }" :inert="copilotModal">
      <n-config-provider class="cognitive-provider">
        <router-view :key="identityBoundView ? identityKey : undefined" />
      </n-config-provider>
    </main>
    <GlobalCopilot :key="identityKey" :open="copilotOpen" :modal="copilotModal" @open="panel = 'copilot'" @close="closeCopilot" />
  </div>
</template>

<script setup lang="ts">
import { parseJWT, useAuthStore } from '@dintal/auth'
import { t } from '@dintal/i18n'
import { useTheme } from '@dintal/design-system'
import { useMediaQuery } from '@vueuse/core'
import { NConfigProvider } from 'naive-ui'
import { computed, nextTick, onMounted, provide, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import CognitiveNav from '../components/CognitiveNav.vue'
import OntologyNav from '../components/OntologyNav.vue'
import { catalogFiltersKey, definitionCountsKey, emptyCatalogFilters, ontologyRoutes, resourceCountsKey, type DefinitionCounts, type ResourceCounts } from '../composables/ontologyNavigation'
import { workspaceQuery } from '../composables/workspaceQuery'
import GlobalCopilot from '../components/GlobalCopilot.vue'
import { draftSelectionKey } from '../composables/draftSelection'

const route = useRoute()
provide(draftSelectionKey, shallowRef())
const definitionCounts = shallowRef<DefinitionCounts>()
provide(definitionCountsKey, definitionCounts)
const inOntology = computed(() => ontologyRoutes.includes(String(route.name)))
// Only invalidate the local view. Identity and permissions are checked by the server.
const auth = useAuthStore()
const identityBoundView = computed(() => [
  'CognitiveOntologyDesign', 'CognitiveSharedProperties', 'CognitiveOntologyInterfaces', 'CognitiveOntologyProperties', 'CognitiveGroups', 'CognitiveObjectSets', 'CognitiveGraphReasoning', 'CognitiveSceneViews', 'CognitiveSceneViewPublished', 'CognitiveDeveloperConsole'
].includes(String(route.name)))
const identityKey = computed(() => {
  const claims = auth.accessToken ? parseJWT(auth.accessToken) : null
  return JSON.stringify([claims?.iss, claims?.sub, claims?.tenant_id, claims?.org_id, claims?.permissions, auth.user?.roles])
})
// Keep searches in memory while visiting sibling definitions. Never carry them into another workspace.
const resourceCounts = reactive<ResourceCounts>({})
provide(resourceCountsKey, resourceCounts)
const catalogFilters = reactive(emptyCatalogFilters())
provide(catalogFiltersKey, catalogFilters)
watch([identityKey, inOntology, () => JSON.stringify(workspaceQuery(route.query))], () => {
  resourceCounts.shared = resourceCounts.interfaces = resourceCounts.groups = resourceCounts.logic = resourceCounts.values = resourceCounts.actions = resourceCounts.functions = resourceCounts.journeys = undefined
  Object.assign(catalogFilters, emptyCatalogFilters())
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
const main = ref<HTMLElement>()
const copilotTrigger = ref<HTMLButtonElement>()
const panel = ref<'apps' | 'copilot'>()
const copilotOpen = computed(() => panel.value === 'copilot')
const narrowViewport = useMediaQuery('(max-width: 1199px)')
const copilotModal = computed(() => copilotOpen.value && narrowViewport.value)
const copilotDocked = computed(() => copilotOpen.value && !narrowViewport.value)

const collapseOntology = ref(false)
const mobileOntology = useMediaQuery('(max-width: 599px)')
const compactOntology = computed(() => !mobileOntology.value && (collapseOntology.value || copilotDocked.value))

function enterApp() {
  panel.value = undefined
  void focusPage()
}

async function focusPage() {
  await nextTick()
  window.scrollTo(0, 0)
  main.value?.focus({ preventScroll: true })
}

function closeCopilot() {
  panel.value = undefined
  nextTick(() => copilotTrigger.value?.focus())
}

watch(isDark, syncThemeAttribute, { immediate: true })

function syncThemeAttribute(dark: boolean): void {
  document.documentElement.dataset.theme = dark ? 'dark' : 'light'
  document.documentElement.classList.toggle('dark', dark)
}

</script>

<style lang="scss" scoped>
.cognitive-center-layout {
  position: relative;
  min-height: 100vh;
  --app-header-height: 54px;
  --app-content-height: calc(100dvh - var(--app-header-height));
  box-sizing: border-box;
  padding-top: var(--app-header-height);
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
  overflow-x: clip;
}

.cognitive-topbar {
  --nav-paper: #fff;
  --nav-hover: #f5f7fa;
  --nav-line: #dfe4eb;
  --nav-ink: #172235;
  --nav-body: #344156;
  --nav-sub: #5b687b;
  --nav-blue: #2156c2;
  --nav-selected: #e6eeff;
  position: fixed;
  inset: 0 0 auto;
  z-index: var(--z-sticky, 1000);
  display: flex;
  align-items: center;
  height: var(--app-header-height);
  box-sizing: border-box;
  padding: 0 var(--content-x);
  gap: 12px;
  border-bottom: 1px solid var(--nav-line);
  background: var(--nav-paper);
  color: var(--nav-body);
  font: 400 14px/1.45 -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-right: 20px;
  border-right: 1px solid var(--nav-line);
  font-size: 17px;
  letter-spacing: -.4px;
  color: var(--nav-ink);
  svg { color: var(--nav-blue); }
}

.utilities {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-left: auto;
  button {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 7px;
    min-height: 36px;
    min-width: 36px;
    padding: 0;
    border: 0;
    border-radius: 6px;
    background: transparent;
    color: inherit;
    font: inherit;
    cursor: pointer;
    &:hover { background: var(--nav-hover); }
    &:focus-visible { outline: 2px solid var(--nav-blue); outline-offset: -2px; }
  }

  .copilot-trigger {
    padding: 0 12px;
    color: var(--nav-blue);
    background: var(--nav-selected);
    font-weight: 600;
    white-space: nowrap;
    &:hover, &[aria-expanded="true"] { box-shadow: inset 0 0 0 1px var(--nav-blue); }
  }
}

@media (max-width: 560px) {
  .cognitive-topbar { padding: 0 12px; gap: 6px; }
  .brand { padding-right: 10px; }
  .brand strong { display: none; }
  .utilities { gap: 4px; }
  .utilities .copilot-trigger { padding: 0 8px; }
}
@media (max-width: 359px) {
  .copilot-trigger span { display: none; }
}

.cognitive-main {
  position: relative;
  z-index: 1;
  min-width: 0;
  min-height: var(--app-content-height);
  &:focus { outline: none; }
  :deep(:focus) { scroll-margin-top: calc(var(--app-header-height) + 8px); }
}

.with-ontology-rail { --ontology-width: clamp(152px, 20vw, 208px); }
.compact-ontology { --ontology-width: 58px; }
.with-ontology-rail .cognitive-main { margin-left: var(--ontology-width); }
.has-ontology .cognitive-main :deep(.business-map-page) { height: var(--app-content-height); }
.has-ontology .cognitive-provider > :deep(:is(.functions-page, .value-types-page, .journey-catalog-page)) {
  min-height: var(--app-content-height);
  box-sizing: border-box;
}

.cognitive-provider { display: contents; }
.cognitive-main.copilot-docked { margin-right: var(--copilot-width); }

// Leave the window as the scroll container for catalog history restoration.
.cognitive-provider > :deep(:is(.studio, .composite-review, .ox-page, .scenes, .resource-catalog-page, .orchestration-page, .settings-page, .definition-library-page)) {
  min-height: var(--app-content-height);
  box-sizing: border-box;
}
.cognitive-main :deep(.scenes .split) { min-height: calc(var(--app-content-height) - 72px); }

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

html[data-theme='dark'] .cognitive-topbar {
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
