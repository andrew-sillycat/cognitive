<template>
  <nav class="cognitive-nav" :aria-label="t('cognitive.nav.sidebarLabel')">
    <!-- 治理总览 -->
    <router-link
      :to="{ name: 'CognitiveHome' }"
      :class="['nav-item', { active: isActive('CognitiveHome') }]">
      <span class="nav-icon" aria-hidden="true">⌂</span>
      <span class="nav-label">{{ t('cognitive.nav.home') }}</span>
    </router-link>

    <!-- 源域 -->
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
      :to="{ name: 'CognitiveGlossary' }"
      :class="['nav-item', { active: isActive('CognitiveGlossary') }]">
      <span class="nav-icon" aria-hidden="true">📖</span>
      <span class="nav-label">{{ t('cognitive.nav.glossary') }}</span>
    </router-link>
    <router-link
      :to="{ name: 'CognitiveMetaGovernance' }"
      :class="['nav-item', { active: isActive('CognitiveMetaGovernance') }]">
      <span class="nav-icon" aria-hidden="true">⟴</span>
      <span class="nav-label">{{ t('cognitive.nav.metaGovernance') }}</span>
    </router-link>

    <!-- 智域 -->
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
      :to="{ name: 'CognitiveKnowledgePipeline' }"
      :class="['nav-item', { active: isActive('CognitiveKnowledgePipeline') }]">
      <span class="nav-icon" aria-hidden="true">⟳</span>
      <span class="nav-label">{{ t('cognitive.nav.knowledgePipeline') }}</span>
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

    <!-- 场域 -->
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
    <router-link
      :to="{ name: 'CognitiveCapabilityOrchestration' }"
      :class="['nav-item', { active: isActive('CognitiveCapabilityOrchestration') }]">
      <span class="nav-icon" aria-hidden="true">🔗</span>
      <span class="nav-label">{{ t('cognitive.nav.capabilityOrchestration') }}</span>
    </router-link>
    <router-link
      :to="{ name: 'CognitiveKnowledgeIntoGraph' }"
      :class="['nav-item', { active: isActive('CognitiveKnowledgeIntoGraph') }]">
      <span class="nav-icon" aria-hidden="true">⇄</span>
      <span class="nav-label">{{ t('cognitive.nav.knowledgeIntoGraph') }}</span>
    </router-link>

    <router-link class="nav-switch" :to="{ path: '/workspace/overview' }">
      <span class="switch-ico" aria-hidden="true">⇄</span>
      <span class="switch-text">
        <span class="switch-title">{{ t('cognitive.workspace.nav.switchToWorkspace') }}</span>
        <span class="switch-sub">{{ t('cognitive.workspace.nav.switchToWorkspaceSub') }}</span>
      </span>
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
  padding: var(--spacing-12) 0 var(--spacing-8);
  min-height: calc(100vh - 49px);
  --purple: #a78bfa;
}

.nav-zone {
  height: var(--spacing-22);
  margin-top: var(--spacing-4);
  padding: 0 var(--spacing-12);
  overflow: hidden;
}

.nav-zone-label {
  display: block;
  color: var(--muted);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0.12em;
  line-height: var(--spacing-22);
  text-transform: uppercase;
  white-space: nowrap;
  opacity: var(--sidebar-label-opacity);
  transition: opacity var(--duration-fast) var(--ease-out);
}

.nav-item {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-8);
  min-height: 36px;
  margin: 0 var(--spacing-6);
  border-radius: var(--radius-lg);
  padding: 0 var(--spacing-8);
  color: var(--muted);
  text-decoration: none;
  overflow: hidden;
  white-space: nowrap;
  transition: color var(--duration-fast) var(--ease-out), background var(--duration-fast) var(--ease-out);

  &:hover {
    color: var(--ink);
    background: var(--line-soft);
  }

  &.active {
    color: var(--graph);
    background: var(--panel);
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

.nav-switch {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-8);
  margin: var(--spacing-8) var(--spacing-6) var(--spacing-4);
  margin-top: auto;
  padding: var(--spacing-8) var(--spacing-10);
  border: 1px solid rgba(167, 139, 250, 0.28);
  border-radius: var(--radius-lg);
  background: rgba(167, 139, 250, 0.08);
  text-decoration: none;
  transition: background var(--duration-fast) var(--ease-out);

  &:hover {
    background: rgba(167, 139, 250, 0.18);
  }
}

.switch-ico {
  flex: 0 0 auto;
  color: var(--purple);
  font-size: var(--font-size-14);
}

.switch-text {
  @apply f-column;
  flex: 1;
  min-width: 0;
  line-height: 1.3;
  opacity: var(--sidebar-label-opacity);
  transition: opacity var(--duration-fast) var(--ease-out);
}

.switch-title {
  color: var(--ink);
  font-size: var(--font-size-11);
  font-weight: var(--font-weight-bold);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.switch-sub {
  color: var(--faint);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-semibold);
}
</style>
