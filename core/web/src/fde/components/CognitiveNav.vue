<template>
  <nav :class="['cognitive-nav', { collapsed }]" :aria-label="t('cognitive.nav.sidebarLabel')">
    <section
      v-for="group in navigationGroups"
      :key="group.key"
      class="nav-group"
      :aria-label="group.label">
      <div class="nav-group-label">{{ group.label }}</div>
      <div class="nav-group-items">
        <article
          v-for="item in group.items"
          :key="item.key"
          class="nav-item">
          <router-link
            class="nav-domain-link"
            :class="{ active: isCenterActive(item), 'has-children': item.children?.length }"
            :to="scoped(item.to)"
            :title="collapsed ? item.label : item.description"
            :aria-label="item.label"
            :aria-current="isCenterActive(item) ? 'page' : 'false'">
            <svg class="nav-domain-icon" aria-hidden="true" viewBox="0 0 24 24"><path :d="item.icon" /></svg>
            <span class="nav-domain-text">
              <span class="nav-domain-label">{{ item.label }}</span>
            </span>
          </router-link>
          <button
            v-if="!collapsed && item.children?.length"
            class="nav-center-toggle"
            type="button"
            :aria-label="`${isCenterExpanded(item) ? '收起' : '展开'}${item.label}`"
            :aria-expanded="isCenterExpanded(item)"
            @click.stop="toggleCenter(item.key)">
            <svg aria-hidden="true" viewBox="0 0 24 24"><path d="m6 9 6 6 6-6" /></svg>
          </button>
          <div v-if="!collapsed && isCenterExpanded(item) && item.children?.length" class="nav-subnav">
            <template v-for="child in item.children" :key="child.key">
              <span v-if="child.section" class="nav-subnav-label">{{ child.section }}</span>
              <router-link
                class="nav-subnav-link"
                :class="{ active: isSubnavActive(child) }"
                :aria-current="isSubnavActive(child) ? 'page' : 'false'"
                :to="scoped(child.to)">
                {{ child.label }}
              </router-link>
            </template>
          </div>
        </article>
      </div>
    </section>
    <section class="nav-system" aria-label="系统设置">
      <article class="nav-item">
        <router-link
          class="nav-domain-link"
          :class="{ active: isCenterActive(systemItem) }"
          :to="scoped(systemItem.to)"
          :title="collapsed ? systemItem.label : systemItem.description"
          :aria-label="systemItem.label"
          :aria-current="isCenterActive(systemItem) ? 'page' : 'false'">
          <svg class="nav-domain-icon" aria-hidden="true" viewBox="0 0 24 24"><path :d="systemItem.icon" /></svg>
          <span class="nav-domain-text"><span class="nav-domain-label">{{ systemItem.label }}</span></span>
        </router-link>
      </article>
    </section>
  </nav>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed, ref, watch } from 'vue'
import { useRoute, type RouteLocationRaw } from 'vue-router'

interface NavigationSubitem {
  key: string
  label: string
  section?: string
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
  items: NavigationCenter[]
}

const props = defineProps<{
  collapsed: boolean
}>()

const route = useRoute()
function scoped(to: RouteLocationRaw): RouteLocationRaw {
 if (typeof to === 'string') return to
 const context = Object.fromEntries(['scope','workspace_id','group','ux_mode'].filter(key=>route.query[key]).map(key=>[key,route.query[key]]))
 return {...to, query: {...context,...('query' in to?to.query:{})}}
}
const expandedCenter = ref<string | null>(null)

const navigationGroups = computed<NavigationGroup[]>(() => [
  {
    key: 'build', label: '构建资产',
    items: [
      {
        key: 'ontology', icon: 'M9 3h6v5H9zM2 16h6v5H2zM16 16h6v5h-6zM12 8v4M5 16v-4h14v4', label: '本体建模',
        description: '定义术语、值类型、对象、关系、规则、函数与行动。',
        to: { name: 'CognitiveOntologyDesign' },
        routeNames: ['CognitiveOntologyDesign', 'CognitiveOntologyAiDesign', 'CognitiveBusinessMap', 'CognitiveOntologyDefinitionLibrary', 'CognitiveJourneyDefinitions', 'CognitiveGlossary', 'CognitiveDataStandards', 'CognitiveFunctions', 'CognitiveCreateEntity', 'CognitiveCreateRelation', 'CognitiveEntityWorkbench', 'CognitivePropertyDetail'],
        children: [
          { key: 'design', label: '本体管理', to: { name: 'CognitiveOntologyDesign' }, routeNames: ['CognitiveOntologyDesign'] },
          { key: 'definitions', label: '建模总览', to: { name: 'CognitiveOntologyDefinitionLibrary' }, routeNames: ['CognitiveOntologyDefinitionLibrary'] },
          { key: 'glossary', label: 'Terminology', section: '结构与语义', to: { name: 'CognitiveGlossary' }, routeNames: ['CognitiveGlossary'] },
          { key: 'values', label: 'Value Types', to: { name: 'CognitiveDataStandards' }, routeNames: ['CognitiveDataStandards'] },
          { key: 'object-types', label: 'Object Types', to: { name: 'CognitiveBusinessMap', query: { page: 'entities' } }, routeNames: ['CognitiveBusinessMap', 'CognitiveCreateEntity', 'CognitiveEntityWorkbench', 'CognitivePropertyDetail'], query: { page: 'entities' } },
          { key: 'links', label: 'Link Types', to: { name: 'CognitiveBusinessMap', query: { page: 'relations' } }, routeNames: ['CognitiveBusinessMap', 'CognitiveCreateRelation'], query: { page: 'relations' } },
          { key: 'logic', label: 'Logic', section: '规则与行为', to: { name: 'CognitiveBusinessMap', query: { page: 'logic' } }, routeNames: ['CognitiveBusinessMap'], query: { page: 'logic' } },
          { key: 'actions', label: 'Action Types', to: { name: 'CognitiveBusinessMap', query: { page: 'actions' } }, routeNames: ['CognitiveBusinessMap'], query: { page: 'actions' } },
        ]
      },
      {
        key: 'scene-views', icon: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2ZM3 9h18M10 9v12', label: '场景视图',
        description: '配置业务字段、发布视图，并用 AIP 解读所选记录。',
        to: { name: 'CognitiveSceneViews' },
        routeNames: ['CognitiveSceneViews']
      },
      {
        key: 'orchestration', icon: 'M3 3h6v6H3zM15 15h6v6h-6zM9 6h6a3 3 0 0 1 3 3v6M6 9v6a3 3 0 0 0 3 3h6', label: 'AI 编排',
        description: '以 Harness 组织 Agent 目标、本体工具与人工介入。',
        to: { name: 'CognitiveAiOrchestration' },
        routeNames: ['CognitiveAiOrchestration', 'CognitiveAiWorkbench', 'CognitiveAgentChat']
      }
    ]
  },
  {
    key: 'assets',
    label: '企业资产',
    items: [
      {
        key: 'knowledge', icon: 'M4 6a8 3 0 1 0 16 0 8 3 0 1 0-16 0Zm0 0v12a8 3 0 0 0 16 0V6M4 12a8 3 0 0 0 16 0', label: '资产浏览与来源',
        description: '浏览对象实例、事实图谱与来源。',
        to: { name: 'CognitiveObjectExplorer' },
        routeNames: ['CognitiveKnowledgeIntoGraph', 'CognitiveKnowledgePipeline', 'CognitivePipelineBackfillDetail', 'CognitiveGraphFormationDetail', 'CognitiveObjectExplorer', 'CognitiveInstanceGraph', 'CognitiveLineage', 'CognitiveFileAssetProcessing', 'CognitiveRuleCenter', 'CognitiveExperienceCenter'],
        children: [
          { key: 'objects', label: '对象浏览', to: { name: 'CognitiveObjectExplorer' }, routeNames: ['CognitiveObjectExplorer'] },
          { key: 'facts', label: '事实图谱', to: { name: 'CognitiveInstanceGraph' }, routeNames: ['CognitiveInstanceGraph'] },
          { key: 'lineage', label: '语义溯源', to: { name: 'CognitiveLineage' }, routeNames: ['CognitiveLineage'] }
        ]
      },
      {
        key: 'gateway', icon: 'M8 3v5m8-5v5M5 8h14v3a7 7 0 0 1-14 0zM12 18v3', label: '资源网关',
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
    items: [
      {
        key: 'market', icon: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z', label: '资产市场',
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
  icon: 'M3 7h3m6 0h9M3 17h9m6 0h3M6 7a3 3 0 1 0 6 0 3 3 0 1 0-6 0Zm6 10a3 3 0 1 0 6 0 3 3 0 1 0-6 0Z',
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

watch(activeCenterKey, () => { expandedCenter.value = null })

function isCenterActive(item: NavigationCenter): boolean {
  return item.key === activeCenterKey.value &&
    (props.collapsed || !isCenterExpanded(item) || !item.children?.some(isSubnavActive))
}

function isCenterExpanded(item: NavigationCenter): boolean {
  if (!item.children?.length) return false
  return (expandedCenter.value ?? activeCenterKey.value) === item.key
}

function toggleCenter(key: string): void {
  expandedCenter.value = (expandedCenter.value ?? activeCenterKey.value) === key ? '' : key
}

function isSubnavActive(child: NavigationSubitem): boolean {
  if (!child.routeNames.includes(String(route.name || ''))) return false
  if (!child.query) return true
  if (route.name !== 'CognitiveBusinessMap' && ['object-types', 'links'].includes(child.key)) return true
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
  overflow: hidden auto;
  padding: 8px;
  scrollbar-color: var(--nav-line) transparent;
  scrollbar-width: thin;
}
.nav-group, .nav-system { flex: none; }
.nav-group { padding-bottom: 10px; }
.nav-group + .nav-group, .nav-system {
  padding-top: 8px;
  border-top: 1px solid var(--nav-line);
}
.nav-system { margin-top: auto; }
.nav-group-label, .nav-subnav-label {
  display: block;
  padding: 6px 10px;
  color: var(--nav-sub);
  font-size: 12px;
  font-weight: 500;
}
.nav-group-items, .nav-subnav { display: grid; gap: 2px; }
.nav-item { position: relative; }
.nav-domain-link, .nav-subnav-link {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 0 10px;
  min-height: 38px;
  border-radius: 6px;
  color: var(--nav-body);
  font-size: 14px;
  text-decoration: none;
  white-space: nowrap;

  &:hover { background: var(--nav-hover); }
  &.active {
    background: var(--nav-selected);
    color: var(--nav-blue);
    font-weight: 600;
  }
}
svg {
  flex: none;
  width: 18px;
  height: 18px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.nav-domain-link { font-weight: 500; }
.nav-center-toggle {
  position: absolute;
  right: 3px;
  top: 4px;
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  padding: 0;
  border: 0;
  border-radius: 5px;
  color: var(--nav-sub);
  background: transparent;
  cursor: pointer;
  &:hover { color: var(--nav-blue); background: var(--nav-selected); }
  &[aria-expanded='true'] svg { transform: rotate(180deg); }
}
.nav-subnav {
  margin: 2px 0 4px 18px;
  padding-left: 8px;
  border-left: 1px solid var(--nav-line);
}
.nav-subnav-link { min-height: 32px; }
.nav-subnav-label { padding-top: 10px; }
:is(a, button):focus-visible { outline: 2px solid var(--nav-blue); outline-offset: -2px; }
.collapsed {
  .nav-domain-link { justify-content: center; padding: 0; }
  .nav-group-label, .nav-domain-text { display: none; }
}
</style>
