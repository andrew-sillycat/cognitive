<template>
  <nav class="cognitive-nav" :aria-label="t('cognitive.nav.sidebarLabel')">
    <!-- 数字世界 -->
    <div class="nav-zone">
      <span class="nav-zone-label">{{ t('cognitive.nav.dataWorld') }}</span>
    </div>
    <router-link
      :to="{ name: 'CognitiveMetamodel' }"
      :class="['nav-item', { active: isActive('CognitiveMetamodel') }]">
      <span class="nav-icon" aria-hidden="true">⛁</span>
      <span class="nav-label">{{ t('cognitive.nav.dataSupply') }}</span>
    </router-link>
    <router-link
      :to="{ name: 'CognitiveMetaGovernance' }"
      :class="['nav-item', { active: isActive('CognitiveMetaGovernance') }]">
      <span class="nav-icon" aria-hidden="true">⟴</span>
      <span class="nav-label">{{ t('cognitive.nav.metaGovernance') }}</span>
    </router-link>
    <router-link
      :to="{ name: 'CognitiveModelPackLoading' }"
      :class="['nav-item', { active: isActive('CognitiveModelPackLoading') }]">
      <span class="nav-icon" aria-hidden="true">▣</span>
      <span class="nav-label">{{ t('cognitive.nav.modelPackLoading') }}</span>
    </router-link>

    <!-- 业务语义 -->
    <div class="nav-zone">
      <span class="nav-zone-label">{{ t('cognitive.nav.cognitiveWorld') }}</span>
    </div>
    <router-link
      :to="{ name: 'CognitiveBusinessMap' }"
      :class="['nav-item', { active: isActive('CognitiveBusinessMap') }]">
      <span class="nav-icon" aria-hidden="true">◈</span>
      <span class="nav-label">{{ t('cognitive.nav.businessMap') }}</span>
    </router-link>
    <router-link
      :to="{ name: 'CognitiveLineage' }"
      :class="['nav-item', { active: isActive('CognitiveLineage') }]">
      <span class="nav-icon" aria-hidden="true">◇</span>
      <span class="nav-label">{{ t('cognitive.nav.lineage') }}</span>
    </router-link>
    <router-link
      :to="{ name: 'CognitiveInstanceGraph' }"
      :class="['nav-item', { active: isActive('CognitiveInstanceGraph') }]">
      <span class="nav-icon" aria-hidden="true">⟠</span>
      <span class="nav-label">{{ t('cognitive.nav.instanceGraph') }}</span>
    </router-link>
    <router-link
      :to="{ name: 'CognitiveHome' }"
      :class="['nav-item', { active: isActive('CognitiveHome') }]">
      <span class="nav-icon" aria-hidden="true">◈</span>
      <span class="nav-label">{{ t('cognitive.nav.home') }}</span>
    </router-link>

    <!-- 探索世界 -->
    <div class="nav-zone">
      <span class="nav-zone-label">{{ t('cognitive.nav.explorationWorld') }}</span>
    </div>
    <router-link
      :to="{ name: 'CognitiveAgentChat' }"
      :class="['nav-item', { active: isActive('CognitiveAgentChat') }]">
      <span class="nav-icon" aria-hidden="true">💬</span>
      <span class="nav-label">{{ t('cognitive.nav.agentChat') }}</span>
    </router-link>
    <router-link
      :to="{ name: 'CognitiveAiWorkbench' }"
      :class="['nav-item', { active: isActive('CognitiveAiWorkbench') }]">
      <span class="nav-icon" aria-hidden="true">✦</span>
      <span class="nav-label">{{ t('cognitive.nav.aiWorkbench') }}</span>
    </router-link>
  </nav>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { useRoute } from 'vue-router'

const route = useRoute()

function isActive(routeName: string): boolean {
  if (route.name === routeName) return true
  if (routeName === 'CognitiveBusinessMap') {
    const name = route.name as string
    return name === 'CognitiveEntityWorkbench' || name === 'CognitiveFileAssetProcessing'
  }
  return false
}
</script>

<style lang="scss" scoped>
.cognitive-nav {
  @apply f-column;
  gap: var(--spacing-2);
  padding: var(--spacing-12) 0 var(--spacing-16);
}

.nav-zone {
  height: var(--spacing-26);
  margin-top: var(--spacing-6);
  padding: 0 var(--spacing-16);
  overflow: hidden;
}

.nav-zone-label {
  display: block;
  color: color-mix(in srgb, var(--yellow-1), transparent 50%);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.16em;
  line-height: var(--spacing-26);
  text-transform: uppercase;
  white-space: nowrap;
  opacity: var(--sidebar-label-opacity);
  transition: opacity var(--duration-fast) var(--ease-out);
}

.nav-item {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-12);
  min-height: 44px;
  margin: 0 var(--spacing-8);
  border-radius: var(--radius-lg);
  padding: 0 var(--spacing-8);
  color: color-mix(in srgb, var(--yellow-1), transparent 40%);
  text-decoration: none;
  overflow: hidden;
  white-space: nowrap;
  transition: color var(--duration-fast) var(--ease-out), background var(--duration-fast) var(--ease-out);

  &:hover {
    color: color-mix(in srgb, var(--yellow-1), transparent 10%);
    background: var(--white-8);
  }

  &.active {
    color: var(--yellow-1);
    background: var(--white-12);
  }
}

.nav-icon {
  @apply f-center;
  flex: 0 0 var(--spacing-24);
  width: var(--spacing-24);
  height: var(--spacing-24);
  color: currentColor;
  font-size: var(--font-size-16);
  line-height: 1;
}

.nav-label {
  color: currentColor;
  font-size: var(--font-size-14);
  font-weight: var(--font-weight-semibold);
  opacity: var(--sidebar-label-opacity);
  transition: opacity var(--duration-fast) var(--ease-out);
}
</style>
