<template>
  <nav :class="['cognitive-nav', { collapsed }]" :aria-label="t('cognitive.nav.sidebarLabel')">
    <section
      v-for="group in navigationGroups"
      :key="group.key"
      :class="['nav-group', group.tone]"
      :aria-label="group.label">
      <span class="nav-group-label">{{ group.label }}</span>

      <div class="nav-group-items">
        <article
          v-for="item in group.items"
          :key="item.key"
          :class="['nav-item', { active: isCenterActive(item), open: openKey === item.key }]">
          <div class="nav-major-row">
            <router-link
              class="nav-domain-link"
              :class="{ active: isCenterActive(item) }"
              :to="item.to"
              :title="item.description"
              :aria-current="isCenterActive(item) ? 'page' : undefined"
              @click="activateCenter(item.key)">
              <span class="nav-domain-icon" aria-hidden="true">{{ item.icon }}</span>
              <span class="nav-domain-text">
                <span class="nav-domain-label">{{ item.label }}</span>
              </span>
            </router-link>
            <button
              class="nav-sub-toggle"
              type="button"
              :aria-label="openKey === item.key
                ? t('cognitive.nav.shell.collapseCenter', { center: item.label })
                : t('cognitive.nav.shell.expandCenter', { center: item.label })"
              :aria-controls="`nav-children-${item.key}`"
              :aria-expanded="openKey === item.key"
              @click="toggleCenter(item.key)">
              <span aria-hidden="true">⌄</span>
            </button>
          </div>

          <div
            v-show="openKey === item.key && !collapsed"
            :id="`nav-children-${item.key}`"
            class="nav-sub-items">
            <template v-for="child in item.children" :key="child.key">
              <router-link
                v-if="child.to"
                :class="['nav-sub-link', { active: isChildActive(child) }]"
                :to="child.to"
                :aria-current="isChildActive(child) ? 'page' : undefined">
                <i aria-hidden="true"></i>
                <span>{{ child.label }}</span>
              </router-link>
              <span
                v-else
                class="nav-sub-link disabled"
                aria-disabled="true"
                :title="t('cognitive.nav.shell.pendingRoute')">
                <i aria-hidden="true"></i>
                <span>{{ child.label }}</span>
              </span>
            </template>
          </div>
        </article>
      </div>
    </section>
  </nav>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed, ref, watch } from 'vue'
import { useRoute, type RouteLocationRaw } from 'vue-router'

interface NavigationChild {
  key: string
  label: string
  to?: RouteLocationRaw
  routeNames?: string[]
  pages?: string[]
}

interface NavigationCenter {
  key: string
  icon: string
  label: string
  description: string
  to: RouteLocationRaw
  routeNames: string[]
  children: NavigationChild[]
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

const NAV_OPEN_STORAGE_KEY = 'dintal-nav-open-item-v1'
const route = useRoute()
const openKey = ref(readOpenKey())

const navigationGroups = computed<NavigationGroup[]>(() => [
  {
    key: 'assets',
    label: t('cognitive.nav.shell.assetCenter'),
    tone: 'asset',
    items: [
      {
        key: 'knowledge',
        icon: '▥',
        label: t('cognitive.nav.shell.knowledgeCenter'),
        description: t('cognitive.nav.shell.knowledgeCenterDesc'),
        to: { name: 'CognitiveLineage' },
        routeNames: ['CognitiveLineage'],
        children: [
          { key: 'knowledge-search', label: t('cognitive.nav.shell.searchAndAsk') },
          { key: 'knowledge-wiki', label: t('cognitive.nav.shell.wikiKnowledge') },
          { key: 'knowledge-library', label: t('cognitive.nav.shell.knowledgeLibrary') },
          {
            key: 'knowledge-lineage',
            label: t('cognitive.nav.shell.sourceLineage'),
            to: { name: 'CognitiveLineage' },
            routeNames: ['CognitiveLineage']
          }
        ]
      },
      {
        key: 'rules',
        icon: '⌁',
        label: t('cognitive.nav.ruleCenter'),
        description: t('cognitive.nav.shell.ruleCenterDesc'),
        to: { name: 'CognitiveRuleCenter' },
        routeNames: ['CognitiveRuleCenter'],
        children: [
          {
            key: 'rule-shelf',
            label: t('cognitive.nav.shell.ruleShelf'),
            to: { name: 'CognitiveRuleCenter' },
            routeNames: ['CognitiveRuleCenter']
          },
          { key: 'rule-versions', label: t('cognitive.nav.shell.versionsAndDependencies') },
          { key: 'rule-releases', label: t('cognitive.nav.shell.releaseHistory') }
        ]
      },
      {
        key: 'experience',
        icon: '↺',
        label: t('cognitive.nav.shell.experienceCenter'),
        description: t('cognitive.nav.shell.experienceCenterDesc'),
        to: { name: 'CognitiveExperienceCenter' },
        routeNames: ['CognitiveExperienceCenter'],
        children: [
          {
            key: 'experience-mine',
            label: t('cognitive.nav.shell.myExperience'),
            to: { name: 'CognitiveExperienceCenter' },
            routeNames: ['CognitiveExperienceCenter']
          },
          { key: 'experience-team', label: t('cognitive.nav.shell.teamPractice') },
          { key: 'experience-sop', label: t('cognitive.nav.shell.sopAndCases') }
        ]
      }
    ]
  },
  {
    key: 'workbenches',
    label: t('cognitive.nav.shell.intelligentWorkbench'),
    tone: 'workbench',
    items: [
      {
        key: 'resources',
        icon: '⛁',
        label: t('cognitive.nav.shell.businessResources'),
        description: t('cognitive.nav.shell.businessResourcesDesc'),
        to: { name: 'CognitiveResourceCatalog' },
        routeNames: [
          'CognitiveResourceCatalog',
          'CognitiveDataSourceAccess',
          'CognitiveCollectionSchedule',
          'CognitiveMetaGovernance',
          'CognitiveFileCollector'
        ],
        children: [
          {
            key: 'resource-catalog',
            label: t('cognitive.nav.shell.resourceCatalog'),
            to: { name: 'CognitiveResourceCatalog' },
            routeNames: ['CognitiveResourceCatalog']
          },
          {
            key: 'resource-source',
            label: t('cognitive.nav.shell.dataSourceAccess'),
            to: { name: 'CognitiveDataSourceAccess' },
            routeNames: ['CognitiveDataSourceAccess', 'CognitiveFileCollector']
          },
          {
            key: 'resource-schedule',
            label: t('cognitive.nav.collectionSchedule'),
            to: { name: 'CognitiveCollectionSchedule' },
            routeNames: ['CognitiveCollectionSchedule']
          },
          {
            key: 'resource-metadata',
            label: t('cognitive.nav.shell.metadataAndProfile'),
            to: { name: 'CognitiveMetaGovernance' },
            routeNames: ['CognitiveMetaGovernance']
          },
          { key: 'resource-quality', label: t('cognitive.nav.shell.qualityAndLineage') }
        ]
      },
      {
        key: 'governance',
        icon: '◇',
        label: t('cognitive.nav.shell.knowledgeEngineering'),
        description: t('cognitive.nav.shell.knowledgeEngineeringDesc'),
        to: { name: 'CognitiveAiWorkbench' },
        routeNames: [
          'CognitiveAiWorkbench',
          'CognitiveKnowledgeIntoGraph',
          'CognitiveKnowledgePipeline',
          'CognitivePipelineBackfillDetail',
          'CognitiveGraphFormationDetail'
        ],
        children: [
          {
            key: 'governance-projects',
            label: t('cognitive.nav.shell.knowledgeProjects'),
            to: { name: 'CognitiveAiWorkbench' },
            routeNames: ['CognitiveAiWorkbench']
          },
          {
            key: 'governance-pipeline',
            label: t('cognitive.nav.shell.pipeline'),
            to: { name: 'CognitiveKnowledgeIntoGraph' },
            routeNames: [
              'CognitiveKnowledgeIntoGraph',
              'CognitiveKnowledgePipeline',
              'CognitivePipelineBackfillDetail',
              'CognitiveGraphFormationDetail'
            ]
          }
        ]
      },
      {
        key: 'ontology',
        icon: '◈',
        label: t('cognitive.nav.shell.enterpriseOntology'),
        description: t('cognitive.nav.shell.enterpriseOntologyDesc'),
        to: { name: 'CognitiveBusinessMap', query: { page: 'entities' } },
        routeNames: [
          'CognitiveBusinessMap',
          'CognitiveGlossary',
          'CognitiveDataStandards',
          'CognitiveObjectExplorer',
          'CognitiveInstanceGraph',
          'CognitivePermissionGovernance',
          'CognitiveEntityWorkbench',
          'CognitiveCreateEntity',
          'CognitiveCreateRelation',
          'CognitivePropertyDetail',
          'CognitiveFileAssetProcessing'
        ],
        children: [
          {
            key: 'ontology-glossary',
            label: t('cognitive.nav.shell.termManagement'),
            to: { name: 'CognitiveGlossary' },
            routeNames: ['CognitiveGlossary']
          },
          {
            key: 'ontology-standards',
            label: t('cognitive.nav.shell.dataStandards'),
            to: { name: 'CognitiveDataStandards' },
            routeNames: ['CognitiveDataStandards']
          },
          {
            key: 'ontology-object-definitions',
            label: t('cognitive.nav.shell.objectDefinitions'),
            to: { name: 'CognitiveBusinessMap', query: { page: 'entities' } },
            routeNames: [
              'CognitiveBusinessMap',
              'CognitiveEntityWorkbench',
              'CognitiveCreateEntity',
              'CognitivePropertyDetail',
              'CognitiveFileAssetProcessing'
            ],
            pages: ['entities']
          },
          {
            key: 'ontology-relation-definitions',
            label: t('cognitive.nav.shell.relationDefinitions'),
            to: { name: 'CognitiveBusinessMap', query: { page: 'relations' } },
            routeNames: ['CognitiveBusinessMap', 'CognitiveCreateRelation'],
            pages: ['relations']
          },
          {
            key: 'ontology-logic-definitions',
            label: t('cognitive.nav.shell.logicDefinitions'),
            to: { name: 'CognitiveBusinessMap', query: { page: 'logic' } },
            routeNames: ['CognitiveBusinessMap'],
            pages: ['logic']
          },
          {
            key: 'ontology-action-definitions',
            label: t('cognitive.nav.shell.actionDefinitions'),
            to: { name: 'CognitiveBusinessMap', query: { page: 'actions' } },
            routeNames: ['CognitiveBusinessMap'],
            pages: ['actions']
          },
          {
            key: 'ontology-object-explorer',
            label: t('cognitive.nav.shell.objectExplorer'),
            to: { name: 'CognitiveObjectExplorer' },
            routeNames: ['CognitiveObjectExplorer']
          },
          {
            key: 'ontology-fact-graph',
            label: t('cognitive.nav.shell.factGraph'),
            to: { name: 'CognitiveInstanceGraph' },
            routeNames: ['CognitiveInstanceGraph']
          },
          {
            key: 'ontology-permissions',
            label: t('cognitive.nav.shell.permissionGovernance'),
            to: { name: 'CognitivePermissionGovernance' },
            routeNames: ['CognitivePermissionGovernance']
          }
        ]
      },
      {
        key: 'orchestration',
        icon: '⋈',
        label: t('cognitive.nav.shell.businessBuilding'),
        description: t('cognitive.nav.shell.businessBuildingDesc'),
        to: { name: 'CognitiveCapabilityOrchestration' },
        routeNames: ['CognitiveCapabilityOrchestration'],
        children: [
          { key: 'building-logic', label: t('cognitive.nav.shell.businessLogic') },
          {
            key: 'building-orchestration',
            label: t('cognitive.nav.shell.businessOrchestration'),
            to: { name: 'CognitiveCapabilityOrchestration' },
            routeNames: ['CognitiveCapabilityOrchestration']
          },
          { key: 'building-eval', label: t('cognitive.nav.shell.eval') }
        ]
      },
      {
        key: 'solutions',
        icon: '▦',
        label: t('cognitive.nav.shell.solutions'),
        description: t('cognitive.nav.shell.solutionsDesc'),
        to: { name: 'CognitiveModelPackLoading' },
        routeNames: ['CognitiveModelPackLoading'],
        children: [
          {
            key: 'solutions-catalog',
            label: t('cognitive.nav.shell.solutionCatalog'),
            to: { name: 'CognitiveModelPackLoading' },
            routeNames: ['CognitiveModelPackLoading']
          },
          { key: 'solutions-active', label: t('cognitive.nav.shell.currentEnvironment') },
          { key: 'solutions-versions', label: t('cognitive.nav.shell.versionsAndRollback') }
        ]
      },
      {
        key: 'runtime',
        icon: '▷',
        label: t('cognitive.nav.shell.digitalSimulation'),
        description: t('cognitive.nav.shell.digitalSimulationDesc'),
        to: { name: 'CognitiveAgentChat' },
        routeNames: ['CognitiveAgentChat'],
        children: [
          {
            key: 'runtime-dialogue',
            label: t('cognitive.nav.shell.dialogueSimulation'),
            to: { name: 'CognitiveAgentChat' },
            routeNames: ['CognitiveAgentChat']
          },
          { key: 'runtime-validation', label: t('cognitive.nav.shell.validationWorkspace') },
          { key: 'runtime-twin', label: t('cognitive.nav.shell.twinSimulation') }
        ]
      }
    ]
  }
])

const activeCenterKey = computed(() => {
  const currentRouteName = String(route.name || '')
  for (const group of navigationGroups.value) {
    const center = group.items.find((item) => item.routeNames.includes(currentRouteName))
    if (center) return center.key
  }
  return ''
})

watch(activeCenterKey, (key) => {
  if (key) setOpenKey(key)
}, { immediate: true })

function readOpenKey(): string {
  try {
    return window.localStorage.getItem(NAV_OPEN_STORAGE_KEY) || ''
  } catch {
    return ''
  }
}

function setOpenKey(key: string): void {
  openKey.value = key
  try {
    if (key) window.localStorage.setItem(NAV_OPEN_STORAGE_KEY, key)
    else window.localStorage.removeItem(NAV_OPEN_STORAGE_KEY)
  } catch {
    // Accordion interaction stays functional when browser storage is unavailable.
  }
}

function activateCenter(key: string): void {
  setOpenKey(key)
}

function toggleCenter(key: string): void {
  setOpenKey(openKey.value === key ? '' : key)
}

function isCenterActive(item: NavigationCenter): boolean {
  return item.key === activeCenterKey.value
}

function isChildActive(child: NavigationChild): boolean {
  const currentRouteName = String(route.name || '')
  if (!child.routeNames?.includes(currentRouteName)) return false
  if (currentRouteName !== 'CognitiveBusinessMap' || !child.pages?.length) return true
  return child.pages.includes(String(route.query.page || 'entities'))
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
  display: block;
  padding: 4px 8px;
  color: #9b938b;
  font-size: 9px;
  font-weight: 950;
  letter-spacing: 0.08em;
  line-height: 1.2;
  white-space: nowrap;
}

.nav-group-items {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 1px;
}

.nav-item {
  width: 100%;
  padding: 0 0 3px;
  border-radius: 8px;
}

.nav-major-row {
  width: 100%;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 23px;
  align-items: center;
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
    color: #8e5934;
    box-shadow: 0 4px 14px rgba(76, 58, 42, 0.065);

    &::after {
      position: absolute;
      top: 7px;
      bottom: 7px;
      left: -1px;
      width: 3px;
      border-radius: 0 3px 3px 0;
      background: #ad7448;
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
  color: #817970;
  font-size: 10px;
  line-height: 1;
}

.nav-domain-link.active .nav-domain-icon {
  background: #f0dfd0;
  color: #9a6036;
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
  font-weight: 900;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.nav-sub-toggle {
  width: 22px;
  height: 28px;
  display: grid;
  place-items: center;
  padding: 0;
  border: 0;
  border-radius: 5px;
  background: transparent;
  color: #aaa199;
  font-size: 11px;
  font-weight: 900;
  cursor: pointer;

  &:hover,
  &:focus-visible {
    outline: none;
    background: #fff;
    color: #7c6f65;
  }

  span {
    transition: transform 140ms ease;
  }
}

.nav-item.open .nav-sub-toggle {
  color: #8f633f;

  span {
    transform: rotate(180deg);
  }
}

.nav-sub-items {
  display: grid;
  gap: 0;
  margin: 1px 0 3px 34px;
  padding: 0;
}

.nav-sub-link {
  min-height: 26px;
  display: grid;
  grid-template-columns: 5px minmax(0, 1fr);
  gap: 7px;
  align-items: center;
  padding: 3px 5px;
  border-radius: 4px;
  color: #8b837b;
  font-size: 10px;
  font-weight: 760;
  line-height: 1.25;
  text-decoration: none;

  &:hover {
    background: #fff;
    color: #815333;
  }

  i {
    width: 4px;
    height: 4px;
    border-radius: 50%;
    background: #c8c0b8;
  }

  &.active {
    background: #fff;
    color: #8e5934;
    font-weight: 950;

    i {
      background: #ad7448;
    }
  }

  &.disabled {
    color: #b3aba3;
    cursor: not-allowed;

    &:hover {
      background: transparent;
      color: #b3aba3;
    }

    i {
      background: #ddd7d0;
    }
  }
}

.nav-group.asset .nav-sub-link.active {
  color: #4f7080;

  i {
    background: #5e7d8e;
  }
}

.cognitive-nav.collapsed {
  padding: 7px 6px;

  .nav-group {
    padding: 3px 0 7px;
  }

  .nav-group-label,
  .nav-domain-text,
  .nav-sub-toggle,
  .nav-sub-items {
    display: none !important;
  }

  .nav-item {
    padding-bottom: 1px;
  }

  .nav-major-row {
    grid-template-columns: 1fr;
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
  .nav-sub-toggle,
  .nav-sub-items {
    display: none !important;
  }

  .nav-item {
    padding-bottom: 1px;
  }

  .nav-major-row {
    grid-template-columns: 1fr;
  }

  .nav-domain-link {
    height: 40px;
    justify-content: center;
    padding: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .nav-domain-link,
  .nav-sub-toggle span {
    transition: none;
  }
}
</style>
