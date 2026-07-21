<template>
  <main :class="['cognitive-center-layout', { 'nav-collapsed': navCollapsed }]">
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
            <span class="product-separator" aria-hidden="true"></span>
            <router-link class="product-option workspace" :to="{ name: 'WorkspaceOverview' }" @click="closeProductMenu">
              <span class="product-option-icon" aria-hidden="true">N</span>
              <span>
                <strong>{{ t('cognitive.workspace.brandName') }}</strong>
                <small>{{ t('cognitive.workspace.brandTagline') }}</small>
              </span>
              <i aria-hidden="true">›</i>
            </router-link>
          </section>
        </Transition>
      </div>

      <CognitiveNav :collapsed="navCollapsed" />

      <footer class="sidebar-footer">
        <label class="scale-control" :title="t('cognitive.nav.shell.scaleHint')">
          <span>{{ t('cognitive.nav.shell.uiScale') }}</span>
          <select :value="uiScale" :aria-label="t('cognitive.nav.shell.uiScale')" @change="changeScale">
            <option v-for="option in scaleOptions" :key="option" :value="option">
              {{ Math.round(option * 100) }}%
            </option>
          </select>
        </label>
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
import { onClickOutside, onKeyStroke } from '@vueuse/core'
import { NConfigProvider } from 'naive-ui'
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import CognitiveNav from '../components/CognitiveNav.vue'

const NAV_COLLAPSE_STORAGE_KEY = 'dintal-global-nav-collapsed'
const UI_SCALE_STORAGE_KEY = 'dintal-ui-scale-v1'
const scaleOptions = [0.7, 0.8, 0.9, 1, 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 2]

const route = useRoute()
const sidebarRef = ref<HTMLElement | null>(null)
const productMenuOpen = ref(false)
const navCollapsed = ref(readCollapsedState())
const uiScale = ref(readScale())

onClickOutside(sidebarRef, closeProductMenu)
onKeyStroke('Escape', closeProductMenu)
watch(() => route.fullPath, closeProductMenu)
onMounted(applyScale)

function readCollapsedState(): boolean {
  try {
    return window.localStorage.getItem(NAV_COLLAPSE_STORAGE_KEY) === '1'
  } catch {
    return false
  }
}

function readScale(): number {
  try {
    const stored = Number(window.localStorage.getItem(UI_SCALE_STORAGE_KEY))
    return scaleOptions.includes(stored) ? stored : 1
  } catch {
    return 1
  }
}

function closeProductMenu(): void {
  productMenuOpen.value = false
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

function changeScale(event: Event): void {
  const nextScale = Number((event.target as HTMLSelectElement).value)
  if (!scaleOptions.includes(nextScale)) return
  uiScale.value = nextScale
  applyScale()
}

function applyScale(): void {
  const scale = uiScale.value
  document.documentElement.style.setProperty('zoom', String(scale))
  document.documentElement.style.setProperty('--cognitive-ui-scale', String(scale))
  document.documentElement.style.setProperty('--cognitive-viewport-height', `${100 / scale}vh`)
  try {
    window.localStorage.setItem(UI_SCALE_STORAGE_KEY, String(scale))
  } catch {
    // Scaling remains active even when persistence is unavailable.
  }
}
</script>

<style lang="scss" scoped>
.cognitive-center-layout {
  position: relative;
  min-height: var(--cognitive-viewport-height, 100vh);
  --cognitive-nav-expanded: 176px;
  --cognitive-nav-collapsed: 58px;
  --cognitive-sidebar-width: var(--cognitive-nav-expanded);
  --sidebar-label-opacity: 1;
  --ink: #302b27;
  --muted: #716a63;
  --faint: #999087;
  --paper: #f5f1eb;
  --paper-2: #faf8f5;
  --panel: #ffffff;
  --line: #e2dbd3;
  --line-soft: #eee8e1;
  --grid: rgba(173, 116, 72, 0.045);
  --graph: #ad7448;
  --source: #58788d;
  --good: #5d7965;
  --gap: #ad7448;
  --missing: #8a847c;
  --danger: #af6258;
  color: var(--ink);
  background:
    radial-gradient(circle at 92% 0, rgba(173, 116, 72, 0.09), transparent 30%),
    #f5f1eb;
  overflow-x: hidden;

  &::before {
    position: fixed;
    inset: 0;
    background-image:
      linear-gradient(var(--grid) 1px, transparent 1px),
      linear-gradient(90deg, var(--grid) 1px, transparent 1px);
    background-size: 30px 30px;
    mask-image: radial-gradient(ellipse at center, black 0%, transparent 82%);
    pointer-events: none;
    content: '';
  }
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
  border-right: 1px solid #ded7cf;
  background: rgba(248, 246, 242, 0.98);
  box-shadow: 7px 0 25px rgba(55, 42, 31, 0.055);
  backdrop-filter: blur(18px);
  transition: width 180ms ease;
}

.sidebar-brand {
  position: relative;
  height: 58px;
  padding: 7px 8px;
  border-bottom: 1px solid #e5ded6;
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
    border-color: #e3d4c7;
    background: #fff;
  }

  &:focus-visible {
    outline: 2px solid rgba(173, 116, 72, 0.44);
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
  background: #b57a4e;
  color: #fff;
  box-shadow: 0 4px 12px rgba(181, 122, 78, 0.18);
  font-family: Georgia, 'Songti SC', serif;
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
    color: #302b27;
    font-size: 12px;
    font-weight: 850;
    white-space: nowrap;
  }

  small {
    margin-top: 4px;
    color: #968f86;
    font-size: 7px;
    font-weight: 750;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    white-space: nowrap;
  }
}

.product-caret {
  margin-left: auto;
  color: #968f86;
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
  border: 1px solid #ded5cc;
  border-radius: 15px;
  background: #fff;
  box-shadow: 0 14px 55px rgba(48, 37, 27, 0.2);
  transition: left 180ms ease;
}

.product-menu-title {
  display: block;
  padding: 5px 7px 8px;
  color: #968f86;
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
  color: #655f58;
  text-decoration: none;
  transition: border-color 140ms ease, background 140ms ease;

  &:hover,
  &:focus-visible {
    border-color: #e8ded5;
    outline: none;
    background: #faf7f3;
  }

  strong {
    display: block;
    color: #332f2b;
    font-size: 11px;
    font-weight: 850;
  }

  small {
    display: block;
    margin-top: 3px;
    color: #938b83;
    font-size: 8px;
    line-height: 1.35;
  }

  i {
    color: #aa8261;
    font-size: 11px;
    font-style: normal;
  }

  &.workspace .product-option-icon {
    background: #e8eef1;
    color: #587181;
  }
}

.product-option-icon {
  width: 32px;
  height: 32px;
  display: grid;
  place-items: center;
  border-radius: 9px;
  background: #f2ede7;
  color: #9b6a43;
  font-size: 12px;
  font-weight: 850;
}

.product-separator {
  display: block;
  height: 1px;
  margin: 6px 7px;
  background: #eee8e2;
}

.sidebar-footer {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 3px;
  padding: 6px 7px;
  border-top: 1px solid #e2dbd3;
}

.scale-control {
  width: 100%;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 5px;
  padding: 0 8px;
  border: 1px solid #e2dbd3;
  border-radius: 7px;
  background: #fff;
  color: #8a8178;
  font-size: 8px;
  font-weight: 850;
  white-space: nowrap;

  select {
    width: 54px;
    border: 0;
    outline: 0;
    background: transparent;
    color: #5f5953;
    font: inherit;
    font-weight: 900;
    cursor: pointer;
  }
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
  color: #817970;
  font-size: 9px;
  font-weight: 900;
  cursor: pointer;

  &:hover,
  &:focus-visible {
    outline: none;
    background: #fff;
    color: #8e5934;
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
  .scale-control,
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
}

.cognitive-main {
  position: relative;
  z-index: 1;
  min-height: var(--cognitive-viewport-height, 100vh);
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
  .scale-control,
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
