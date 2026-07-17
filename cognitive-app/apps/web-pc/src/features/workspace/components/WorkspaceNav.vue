<template>
  <nav class="workspace-nav" :aria-label="t('cognitive.workspace.sidebarLabel')">
    <WorkspaceSwitcher />

    <div class="nav-scroll">
      <router-link
        :to="{ name: 'WorkspaceOverview' }"
        :class="['nav-item', 'nav-item-lead', { active: isActive('WorkspaceOverview') }]">
        <span class="nav-icon" aria-hidden="true">⌂</span>
        <span class="nav-label">{{ t('cognitive.workspace.nav.overview') }}</span>
      </router-link>

      <template v-for="group in groups" :key="group.title">
        <div class="nav-zone">
          <span class="nav-zone-label">{{ t(group.title) }}</span>
        </div>
        <router-link
          v-for="item in group.items"
          :key="item.name"
          :to="{ name: item.name }"
          :class="['nav-item', { active: isActive(item.name) }]">
          <span class="nav-icon" aria-hidden="true">{{ item.icon }}</span>
          <span class="nav-label">{{ t(item.label) }}</span>
        </router-link>
      </template>
    </div>

    <router-link class="nav-switch" :to="{ path: '/cognitive' }">
      <span class="switch-ico" aria-hidden="true">⇄</span>
      <span class="switch-text">
        <span class="switch-title">{{ t('cognitive.workspace.nav.switchToGovernance') }}</span>
        <span class="switch-sub">{{ t('cognitive.workspace.nav.switchToGovernanceSub') }}</span>
      </span>
    </router-link>
  </nav>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { useRoute } from 'vue-router'
import WorkspaceSwitcher from './WorkspaceSwitcher.vue'

interface NavItem {
  name: string
  icon: string
  label: string
}
interface NavGroup {
  title: string
  items: NavItem[]
}

const groups: NavGroup[] = [
  {
    title: 'cognitive.workspace.nav.groupPrep',
    items: [
      { name: 'WorkspaceData', icon: '📊', label: 'cognitive.workspace.nav.data' },
      { name: 'WorkspaceTools', icon: '🔧', label: 'cognitive.workspace.nav.tools' },
      { name: 'WorkspaceKnowledge', icon: '📁', label: 'cognitive.workspace.nav.knowledge' }
    ]
  },
  {
    title: 'cognitive.workspace.nav.groupSkills',
    items: [
      { name: 'WorkspaceSkills', icon: '⚡', label: 'cognitive.workspace.nav.skills' },
      { name: 'WorkspaceScripts', icon: '📜', label: 'cognitive.workspace.nav.scripts' },
      { name: 'WorkspaceRules', icon: '📐', label: 'cognitive.workspace.nav.rules' }
    ]
  },
  {
    title: 'cognitive.workspace.nav.groupAgent',
    items: [
      { name: 'WorkspaceAgentDefine', icon: '🤖', label: 'cognitive.workspace.nav.agentDefine' },
      { name: 'WorkspaceAgentTest', icon: '🧪', label: 'cognitive.workspace.nav.agentTest' }
    ]
  },
  {
    title: 'cognitive.workspace.nav.groupApps',
    items: [
      { name: 'WorkspaceTasks', icon: '📋', label: 'cognitive.workspace.nav.tasks' },
      { name: 'WorkspaceApps', icon: '🚀', label: 'cognitive.workspace.nav.apps' }
    ]
  }
]

const route = useRoute()

function isActive(routeName: string): boolean {
  return route.name === routeName
}
</script>

<style lang="scss" scoped>
.workspace-nav {
  @apply f-column;
  flex: 1;
  min-height: 0;
}

.nav-scroll {
  @apply f-column;
  flex: 1;
  gap: var(--spacing-2);
  padding: var(--spacing-12) 0 var(--spacing-8);
  overflow-y: auto;
  min-height: 0;
}

.nav-item-lead {
  margin-bottom: var(--spacing-4);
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
}

.nav-switch {
  @apply f-row;
  align-items: center;
  gap: var(--spacing-8);
  flex-shrink: 0;
  margin: var(--spacing-8) var(--spacing-12) var(--spacing-12);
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
