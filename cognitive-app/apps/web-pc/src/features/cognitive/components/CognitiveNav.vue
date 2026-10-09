<template>
  <nav :class="['cognitive-nav', { collapsed }]" :aria-label="t('cognitive.nav.sidebarLabel')">
    <section
    v-for="group in navigationGroups"
      :key="group.key"
      :class="['nav-group', group.tone]"
      :aria-label="group.label">
      <div class="nav-group-label">{{ group.label }}</div>
      <div class="nav-group-items">
        <article
          v-for="item in group.items"
          :key="item.key"
          :class="['nav-item', { active: isCenterActive(item) }]">
          <router-link
            class="nav-domain-link"
            :class="{ active: isCenterActive(item), 'has-children': item.children?.length }"
            :to="item.to"
            :title="item.description"
            :aria-current="isCenterActive(item) ? 'page' : undefined">
            <span class="nav-domain-icon" aria-hidden="true">{{ item.icon }}</span>
            <span class="nav-domain-text">
              <span class="nav-domain-label">{{ item.label }}</span>
            </span>
          </router-link>
          <button
            v-if="item.children?.length"
            class="nav-center-toggle"
            type="button"
            :aria-label="`${isCenterExpanded(item) ? '收起' : '展开'}${item.label}`"
            :aria-expanded="isCenterExpanded(item)"
            @click.stop="toggleCenter(item.key)">
            {{ isCenterExpanded(item) ? '⌃' : '⌄' }}
          </button>
          <div v-if="isCenterExpanded(item) && item.children?.length" class="nav-subnav">
            <router-link
              v-for="child in item.children"
              :key="child.key"
              class="nav-subnav-link"
              :class="{ active: isSubnavActive(child) }"
              :to="child.to">
              {{ child.label }}
            </router-link>
          </div>
        </article>
      </div>
    </section>
    <section class="nav-system" aria-label="系统设置">
      <article :class="['nav-item', { active: isCenterActive(systemItem) }]">
        <router-link
          class="nav-domain-link"
          :class="{ active: isCenterActive(systemItem) }"
          :to="systemItem.to"
          :title="systemItem.description"
          :aria-current="isCenterActive(systemItem) ? 'page' : undefined">
          <span class="nav-domain-icon" aria-hidden="true">{{ systemItem.icon }}</span>
          <span class="nav-domain-text"><span class="nav-domain-label">{{ systemItem.label }}</span></span>
        </router-link>
      </article>
    </section>
  </nav>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed, ref } from 'vue'
import { useRoute, type RouteLocationRaw } from 'vue-router'

interface NavigationSubitem {
  key: string
  label: string
  to: RouteLocationRaw
  routeNames: string[]
  // 同一路由的分段深链(如资源目录的 type 参数);空字符串表示该参数必须不存在。
  query?: Record<string, string>
}

interface NavigationCenter {
  key: string
  icon: string
  label: string
  description: string
  to: RouteLocationRaw
  routeNames: string[]
  children?: NavigationSubitem[]
}

interface NavigationGroup {
  key: string
  label: string
  tone: 'asset' | 'workbench'
  items: NavigationCenter[]
}

defineProps<{
  collapsed: boolean
}>()

const route = useRoute()
const expandedCenters = ref<Record<string, boolean>>({})

const navigationGroups = computed<NavigationGroup[]>(() => [
  {
    key: 'work',
    label: '工作',
    tone: 'workbench',
    items: [
      {
        key: 'home', icon: '◈', label: '我的工作',
        description: '待处理、项目、调研和 AI 对话。',
        to: { name: 'CognitiveHome' },
        routeNames: ['CognitiveHome', 'CognitiveProjects', 'CognitiveFactoryWorkbench', 'CognitiveResearch', 'CognitiveOntologyAiDesign', 'CognitiveAiWorkbench', 'CognitiveAgentChat', 'CognitiveKnowledgeIntoGraph', 'CognitiveKnowledgePipeline', 'CognitivePipelineBackfillDetail', 'CognitiveGraphFormationDetail'],
        children: [
          { key: 'attention', label: '待处理', to: { name: 'CognitiveHome' }, routeNames: ['CognitiveHome'] },
          { key: 'projects', label: '项目', to: { name: 'CognitiveProjects' }, routeNames: ['CognitiveProjects', 'CognitiveFactoryWorkbench'] },
          { key: 'research', label: '调研', to: { name: 'CognitiveResearch' }, routeNames: ['CognitiveResearch'] }
        ]
      },
      {
        key: 'validation', icon: '✓', label: '验证推演',
        description: '结构检查、评测、模拟与 What-if 推演。',
        to: { name: 'CognitiveValidationCenter' },
        routeNames: ['CognitiveValidationCenter']
      },
      {
        key: 'delivery', icon: '↗', label: '交付管理',
        description: '选择 Release 与目标 Harness,生成交付包。',
        to: { name: 'CognitiveDeliveryManagement' },
        routeNames: ['CognitiveDeliveryManagement']
      }
    ]
  },
  {
    key: 'assets',
    label: '企业资产',
    tone: 'asset',
    items: [
      {
        key: 'ontology', icon: '◎', label: '企业本体',
        description: '领域、术语、定义库、对象与事实图谱。',
        to: { name: 'CognitiveBusinessMap' },
        routeNames: ['CognitiveBusinessMap', 'CognitiveOntologyDefinitionLibrary', 'CognitiveJourneyDefinitions', 'CognitiveObjectExplorer', 'CognitiveInstanceGraph', 'CognitiveLineage', 'CognitiveGlossary', 'CognitiveDataStandards', 'CognitiveCreateEntity', 'CognitiveCreateRelation', 'CognitiveEntityWorkbench', 'CognitivePropertyDetail', 'CognitiveFileAssetProcessing', 'CognitiveRuleCenter', 'CognitiveExperienceCenter'],
        children: [
          { key: 'map', label: '语义地图', to: { name: 'CognitiveBusinessMap' }, routeNames: ['CognitiveBusinessMap'] },
          { key: 'definitions', label: '定义库', to: { name: 'CognitiveOntologyDefinitionLibrary' }, routeNames: ['CognitiveOntologyDefinitionLibrary'] },
          { key: 'glossary', label: '术语', to: { name: 'CognitiveGlossary' }, routeNames: ['CognitiveGlossary'] },
          { key: 'objects', label: '对象浏览', to: { name: 'CognitiveObjectExplorer' }, routeNames: ['CognitiveObjectExplorer'] },
          { key: 'facts', label: '事实图谱', to: { name: 'CognitiveInstanceGraph' }, routeNames: ['CognitiveInstanceGraph'] },
          { key: 'lineage', label: '语义溯源', to: { name: 'CognitiveLineage' }, routeNames: ['CognitiveLineage'] }
        ]
      },
      {
        key: 'gateway', icon: '▤', label: '资源网关',
        description: '数据源、API、MCP 工具、Skill 与连接状态。',
        to: { name: 'CognitiveResourceCatalog' },
        routeNames: ['CognitiveResourceCatalog', 'CognitiveDataSourceWorkbench', 'CognitiveDataSourceAccess', 'CognitiveCollectionSchedule', 'CognitiveMetaGovernance', 'CognitiveAiFoundation', 'CognitiveFileCollector'],
        children: [
          { key: 'catalog-all', label: '全部资源', to: { name: 'CognitiveResourceCatalog' }, routeNames: ['CognitiveResourceCatalog'], query: { type: '' } },
          { key: 'catalog-data', label: '数据', to: { name: 'CognitiveResourceCatalog', query: { type: 'data' } }, routeNames: ['CognitiveResourceCatalog'], query: { type: 'data' } },
          { key: 'catalog-service', label: '服务', to: { name: 'CognitiveResourceCatalog', query: { type: 'service' } }, routeNames: ['CognitiveResourceCatalog'], query: { type: 'service' } },
          { key: 'catalog-capability', label: '能力', to: { name: 'CognitiveResourceCatalog', query: { type: 'capability' } }, routeNames: ['CognitiveResourceCatalog'], query: { type: 'capability' } },
          { key: 'ingest', label: '数据接入', to: { name: 'CognitiveDataSourceWorkbench' }, routeNames: ['CognitiveDataSourceWorkbench', 'CognitiveDataSourceAccess', 'CognitiveCollectionSchedule', 'CognitiveMetaGovernance', 'CognitiveFileCollector'] }
        ]
      }
    ]
  },
  {
    key: 'external',
    label: '外部资产',
    tone: 'asset',
    items: [
      {
        key: 'market', icon: '▦', label: '资产市场',
        description: '外部提供商资产目录:浏览、导入、升级。导入前对企业一律未验证。',
        to: { name: 'CognitiveAssetMarket' },
        routeNames: ['CognitiveAssetMarket', 'CognitiveModelPackLoading', 'CognitiveEnterpriseOntologyLibrary'],
        children: [
          { key: 'catalog', label: '资产目录', to: { name: 'CognitiveAssetMarket' }, routeNames: ['CognitiveAssetMarket'] },
          { key: 'modelpacks', label: '模型包', to: { name: 'CognitiveModelPackLoading' }, routeNames: ['CognitiveModelPackLoading'] }
        ]
      }
    ]
  }
])

const systemItem: NavigationCenter = {
  key: 'settings',
  icon: '⚙',
  label: '系统设置',
  description: '模型、Harness、仓库、权限与个人数据策略。',
  to: { name: 'CognitiveFactorySettings' },
  routeNames: ['CognitiveFactorySettings', 'CognitivePermissionGovernance']
}

const activeCenterKey = computed(() => {
  const currentRouteName = String(route.name || '')
  if (systemItem.routeNames.includes(currentRouteName)) return systemItem.key
  for (const group of navigationGroups.value) {
    const center = group.items.find((item) => item.routeNames.includes(currentRouteName))
    if (center) return center.key
  }
  return ''
})

function isCenterActive(item: NavigationCenter): boolean {
  return item.key === activeCenterKey.value
}

function isCenterExpanded(item: NavigationCenter): boolean {
  if (!item.children?.length) return false
  return expandedCenters.value[item.key] ?? isCenterActive(item)
}

function toggleCenter(key: string): void {
  expandedCenters.value[key] = !(expandedCenters.value[key] ?? activeCenterKey.value === key)
}

function isSubnavActive(child: NavigationSubitem): boolean {
  if (!child.routeNames.includes(String(route.name || ''))) return false
  if (!child.query) return true
  return Object.entries(child.query).every(([key, value]) => {
    const current = route.query[key]
    if (value === '') return current === undefined || current === ''
    return String(current ?? '') === value
  })
}
</script>

<style lang="scss" scoped>
.cognitive-nav {
  min-height: 0;
  display: flex;
  flex-direction: column;
  align-items: stretch;
  overflow-x: hidden;
  overflow-y: auto;
  padding: 6px 7px 8px;
  scrollbar-color: #d7cfc6 transparent;
  scrollbar-width: thin;
}

.nav-group {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 1px;
  padding: 2px 0 5px;

  & + & {
    margin-top: 2px;
    padding-top: 7px;
    border-top: 1px solid #e3dcd4;
  }
}

.nav-group-label {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 8px;
  border: 0;
  background: transparent;
  color: #9b938b;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.08em;
  line-height: 1.2;
  text-align: left;
  white-space: nowrap;
  cursor: pointer;
}

.nav-group-label:hover,
.nav-group-label:focus-visible {
  outline: 0;
  color: #2563EB;
}

.nav-group-caret {
  color: #b0a69c;
  font-size: 11px;
  font-weight: 700;
}

.nav-group-items {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 1px;
}

.nav-system {
  margin-top: auto;
  padding-top: 8px;
  border-top: 1px solid #e3dcd4;
}

.nav-item {
  position: relative;
  width: 100%;
  padding: 0 0 3px;
  border-radius: 8px;
}

.nav-domain-link {
  position: relative;
  width: 100%;
  height: 36px;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 8px;
  padding: 0 8px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: #68615a;
  text-decoration: none;
  transition: border-color 140ms ease, background 140ms ease, color 140ms ease, box-shadow 140ms ease;

  &:hover {
    border-color: #e6ddd5;
    background: #fff;
    color: #39332e;
  }

  &:focus-visible {
    outline: 2px solid rgba(173, 116, 72, 0.36);
    outline-offset: 1px;
  }

  &.active {
    border-color: #ddcbb9;
    background: #fff;
    color: #2563EB;
    box-shadow: 0 4px 14px rgba(76, 58, 42, 0.065);

    &::after {
      position: absolute;
      top: 7px;
      bottom: 7px;
      left: -1px;
      width: 3px;
      border-radius: 0 3px 3px 0;
      background: #2563EB;
      content: '';
    }
  }
}

.nav-group.asset .nav-domain-link.active {
  border-color: #cfdde3;
  color: #4f7080;

  &::after {
    background: #5e7d8e;
  }

  .nav-domain-icon {
    background: #e2ebef;
    color: #506f80;
  }
}

.nav-domain-icon {
  width: 22px;
  height: 22px;
  display: grid;
  place-items: center;
  flex: 0 0 22px;
  border-radius: 6px;
  background: #ece8e2;
  color: #6B7280;
  font-size: 10px;
  line-height: 1;
}

.nav-domain-link.active .nav-domain-icon {
  background: #f0dfd0;
  color: #9a6036;
}

/* The sidebar is a navigation rail, not a stack of cards. */
.nav-domain-link,
.nav-domain-link.active,
.nav-domain-link:hover {
  border-color: transparent;
  border-radius: 4px;
  box-shadow: none;
}

.nav-domain-link:hover {
  background: #f4f0eb;
}

.nav-domain-link.active {
  background: #f3ece5;
}

.nav-domain-link.has-children {
  padding-right: 28px;
}

.nav-center-toggle {
  position: absolute;
  top: 8px;
  right: 6px;
  z-index: 1;
  width: 20px;
  height: 20px;
  padding: 0;
  border: 0;
  border-radius: 4px;
  background: transparent;
  color: #a59b91;
  font-size: 11px;
  cursor: pointer;
}

.nav-center-toggle:hover,
.nav-center-toggle:focus-visible {
  outline: 0;
  background: #F3F4F6;
  color: #2563EB;
}

.nav-subnav {
  display: flex;
  flex-direction: column;
  gap: 1px;
  margin: 0 5px 4px 30px;
  padding: 3px 0 2px 8px;
  border-left: 1px solid #e2d8ce;
}

.nav-subnav-link {
  padding: 5px 6px;
  border-radius: 4px;
  color: #8b8279;
  font-size: 11px;
  font-weight: 500;
  text-decoration: none;
}

.nav-subnav-link:hover,
.nav-subnav-link.active {
  background: #f4eee8;
  color: #2563EB;
}

.nav-domain-text {
  min-width: 0;
  display: flex;
  align-items: center;
  line-height: 1.05;
}

.nav-domain-label {
  overflow: hidden;
  font-size: 12px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cognitive-nav.collapsed {
  padding: 7px 6px;

  .nav-group {
    padding: 3px 0 7px;
  }

  .nav-group-label,
  .nav-domain-text,
  .nav-center-toggle,
  .nav-subnav {
    display: none !important;
  }

  .nav-item {
    padding-bottom: 1px;
  }

  .nav-domain-link {
    height: 42px;
    justify-content: center;
    padding: 0;
  }
}

@media (max-width: 760px) {
  .cognitive-nav {
    padding: 7px 5px;
  }

  .nav-group {
    padding: 3px 0 7px;
  }

  .nav-group-label,
  .nav-domain-text,
  .nav-center-toggle,
  .nav-subnav {
    display: none !important;
  }

  .nav-item {
    padding-bottom: 1px;
  }

  .nav-domain-link {
    height: 40px;
    justify-content: center;
    padding: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .nav-domain-link {
    transition: none;
  }
}
</style>
