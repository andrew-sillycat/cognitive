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
            :to="scoped(item.to)"
            :title="item.description"
            :aria-current="isCenterActive(item) ? 'page' : undefined">
            <span class="nav-domain-icon" aria-hidden="true"><svg v-if="item.key === 'ontology'" viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="3" width="6" height="5" rx="1.5"/><rect x="2" y="16" width="6" height="5" rx="1.5"/><rect x="16" y="16" width="6" height="5" rx="1.5"/><path d="M12 8v4M5 16v-4h14v4"/></svg><svg v-else-if="item.key === 'orchestration'" viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="6" height="6" rx="1.5"/><rect x="15" y="15" width="6" height="6" rx="1.5"/><path d="M9 6h6a3 3 0 0 1 3 3v6M6 9v6a3 3 0 0 0 3 3h6"/></svg><template v-else>{{ item.icon }}</template></span>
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
            <template v-for="child in item.children" :key="child.key">
              <span v-if="child.section" class="nav-subnav-label">{{ child.section }}</span>
              <router-link
                class="nav-subnav-link"
                :class="{ active: isSubnavActive(child) }"
                :aria-current="isSubnavActive(child) ? 'page' : undefined"
                :to="scoped(child.to)">
                {{ child.label }}
              </router-link>
            </template>
          </div>
        </article>
      </div>
    </section>
    <section class="nav-system" aria-label="系统设置">
      <article :class="['nav-item', { active: isCenterActive(systemItem) }]">
        <router-link
          class="nav-domain-link"
          :class="{ active: isCenterActive(systemItem) }"
          :to="scoped(systemItem.to)"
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
  tone: 'asset' | 'workbench'
  items: NavigationCenter[]
}

defineProps<{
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
        key: 'verification-desk', icon: '§', label: '核验作业台',
        description: '尽调案卷、收件原件、风险缺口单、五锚点提案写门禁与封签工作台。',
        to: { name: 'CognitiveVerificationDesk' },
        routeNames: ['CognitiveVerificationDesk']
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
    key: 'build', label: '构建资产', tone: 'asset',
    items: [
      {
        key: 'ontology', icon: '◎', label: '本体建模',
        description: '定义术语、值类型、对象、关系、规则、函数与行动。',
        to: { name: 'CognitiveBusinessMap', query: { page: 'entities' } },
        routeNames: ['CognitiveBusinessMap', 'CognitiveOntologyDefinitionLibrary', 'CognitiveJourneyDefinitions', 'CognitiveGlossary', 'CognitiveDataStandards', 'CognitiveFunctions', 'CognitiveCreateEntity', 'CognitiveCreateRelation', 'CognitiveEntityWorkbench', 'CognitivePropertyDetail'],
        children: [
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
        key: 'orchestration', icon: '⇄', label: 'AI 编排',
        description: '以 Harness 组织 Agent 目标、本体工具与人工介入。',
        to: { name: 'CognitiveAiOrchestration' },
        routeNames: ['CognitiveAiOrchestration']
      }
    ]
  },
  {
    key: 'assets',
    label: '企业资产',
    tone: 'asset',
    items: [
      {
        key: 'knowledge', icon: '▤', label: '资产浏览与来源',
        description: '浏览对象实例、事实图谱与来源。',
        to: { name: 'CognitiveObjectExplorer' },
        routeNames: ['CognitiveObjectExplorer', 'CognitiveInstanceGraph', 'CognitiveLineage', 'CognitiveFileAssetProcessing', 'CognitiveRuleCenter', 'CognitiveExperienceCenter'],
        children: [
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

watch(activeCenterKey, () => { expandedCenter.value = null })

function isCenterActive(item: NavigationCenter): boolean {
  return item.key === activeCenterKey.value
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
  margin: 6px 0 4px 26px;
  padding: 0;
  border: 0;
}

.nav-subnav-label { display: flex; align-items: center; gap: 7px; margin: 5px 0; padding: 0 8px; color: #8794a8; font-size: 9px; font-weight: 400; line-height: 1.5; letter-spacing: .08em; white-space: nowrap; }
.nav-subnav-label::before, .nav-subnav-label::after { content: ''; height: 1px; background: #dbe5f1; }
.nav-subnav-label::before { flex: 0 0 10px; }
.nav-subnav-label::after { flex: 1; }

.nav-subnav-link {
  position: relative;
  min-height: 30px;
  box-sizing: border-box;
  padding: 5px 12px;
  border-radius: 6px;
  color: #64748b;
  font-size: 12px;
  font-weight: 400;
  line-height: 1.5;
  text-decoration: none;
}

.nav-subnav-link:hover,
.nav-subnav-link.active {
  background: #eff5ff;
  color: #2563EB;
}

.nav-subnav-link.active::before { content: ''; position: absolute; left: 0; top: 7px; bottom: 7px; width: 2px; border-radius: 0 2px 2px 0; background: #2563eb; }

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
