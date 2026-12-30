import { createRouter, createWebHashHistory, type LocationQuery, type RouteRecordRaw } from 'vue-router'

/**
 * Legacy supply-axis routes (access/schedule/governance) redirect into the unified
 * data-source workbench. Preserve the incoming query and normalise the datasource anchor
 * (src ↔ datasource_id) so the three segments keep a shared datasource_id context.
 */
function mergeWorkbenchQuery(to: { query: LocationQuery }, seg: 'connect' | 'schedule' | 'profile'): Record<string, string> {
  const query: Record<string, string> = {}
  for (const [key, value] of Object.entries(to.query)) {
    if (typeof value === 'string') query[key] = value
  }
  const anchor = query.datasource_id || query.src
  if (anchor) {
    query.datasource_id = anchor
    query.src = anchor
  }
  query.seg = seg
  return query
}

// Retired work pages can remain bookmarked. Do not pass old action or case
// parameters into the ontology editor (which supports its own deep links).
const ontologyHome = { name: 'CognitiveOntologyDesign', query: {}, hash: '' }
const retiredWorkPaths = ['home', 'projects', 'research', 'factory', 'validation', 'verification-desk', 'delivery', 'agent-chat']

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: ontologyHome
  },
  {
    path: '/cognitive',
    component: () => import('@/fde/layout/CognitiveCenterLayout.vue'),
    children: [
      {
        path: '',
        redirect: ontologyHome
      },
      ...retiredWorkPaths.map(path => ({ path, redirect: ontologyHome })),
      {
        path: 'graph',
        name: 'CognitiveGraphReasoning',
        component: () => import('@/fde/views/GraphReasoningView.vue')
      },
      {
        path: 'scene-views',
        name: 'CognitiveSceneViews',
        component: () => import('@/fde/views/SceneViewsView.vue')
      },
      {
        path: 'scene-views/:viewId/published',
        name: 'CognitiveSceneViewPublished',
        component: () => import('@/fde/views/SceneViewPublishedView.vue')
      },
      { path: 'ai-orchestration', name: 'CognitiveAiOrchestration', component: () => import('@/fde/views/AiOrchestrationView.vue') },
      { path: 'evaluations', name: 'CognitiveEvaluationCenter', component: () => import('@/fde/views/EvaluationCenterView.vue') },
      { path: 'developer-console', name: 'CognitiveDeveloperConsole', component: () => import('@/fde/views/DeveloperConsoleView.vue') },
      { path: 'ontology/functions', name: 'CognitiveFunctions', component: () => import('@/fde/views/FunctionsView.vue') },
      { path: 'ontology/skills', name: 'CognitiveOntologySkills', component: () => import('@/fde/views/OntologySkillsView.vue') },
      { path: 'settings/groups', name: 'CognitiveGroups', component: () => import('@/fde/views/GroupsView.vue') },
      {
        path: 'settings',
        name: 'CognitiveFactorySettings',
        component: () => import('@/fde/views/FactorySettingsView.vue')
      },
      {
        path: 'enterprise-library',
        name: 'CognitiveEnterpriseOntologyLibrary',
        component: () => import('@/fde/views/EnterpriseOntologyLibraryView.vue')
      },
      {
        path: 'market',
        name: 'CognitiveAssetMarket',
        component: () => import('@/fde/views/MarketCatalogView.vue')
      },
      {
        path: 'glossary',
        name: 'CognitiveGlossary',
        component: () => import('@/fde/views/GlossaryView.vue')
      },
      {
        path: 'ontology/design',
        name: 'CognitiveOntologyDesign',
        component: () => import('@/fde/views/OntologyDesignView.vue')
      },
      {
        path: 'ontology/shared-properties',
        name: 'CognitiveSharedProperties',
        component: () => import('@/fde/views/OntologyInterfacesView.vue')
      },
      {
        path: 'ontology/interfaces',
        name: 'CognitiveOntologyInterfaces',
        component: () => import('@/fde/views/OntologyInterfacesView.vue')
      },
      {
        path: 'ontology/properties',
        name: 'CognitiveOntologyProperties',
        component: () => import('@/fde/views/OntologyPropertiesView.vue')
      },
      {
        path: 'ontology/ai-design',
        name: 'CognitiveOntologyAiDesign',
        redirect: { name: 'CognitiveAiWorkbench' }
      },
      {
        path: 'solution-designer',
        name: 'CognitiveSolutionDesigner',
        component: () => import('@/fde/views/BusinessBlueprintsView.vue')
      },
      {
        path: 'ontology/blueprints',
        name: 'CognitiveBusinessBlueprints',
        redirect: to => ({ name: 'CognitiveSolutionDesigner', query: to.query })
      },
      {
        path: 'ontology/definitions',
        name: 'CognitiveOntologyDefinitionLibrary',
        component: () => import('@/fde/views/OntologyDefinitionLibraryView.vue')
      },
      {
        path: 'ontology/journeys',
        name: 'CognitiveJourneyDefinitions',
        component: () => import('@/fde/views/JourneyDefinitionCatalogView.vue')
      },
      {
        path: 'data-standards',
        name: 'CognitiveDataStandards',
        redirect: to => ({ name: 'CognitiveGlossary', query: { ...to.query, tab: 'compliance' } })
      },
      {
        path: 'business-map',
        name: 'CognitiveBusinessMap',
        component: () => import('@/fde/views/BusinessMapView.vue')
      },
      {
        path: 'object-sets',
        name: 'CognitiveObjectSets',
        component: () => import('@/fde/views/ObjectSetsView.vue')
      },
      {
        path: 'object-explorer',
        name: 'CognitiveObjectExplorer',
        component: () => import('@/fde/views/ObjectExplorerView.vue')
      },
      {
        path: 'rule-center',
        name: 'CognitiveRuleCenter',
        component: () => import('@/fde/views/RuleCenterView.vue')
      },
      {
        path: 'experience-center',
        name: 'CognitiveExperienceCenter',
        component: () => import('@/fde/views/BusinessScenariosView.vue')
      },
      {
        path: 'resource-catalog',
        name: 'CognitiveResourceCatalog',
        component: () => import('@/fde/views/ResourceCatalogView.vue')
      },
      {
        // BR-PRD 4→2: 供给轴统一入口，三段（接入/调度/画像）合一。
        path: 'data-source-workbench',
        name: 'CognitiveDataSourceWorkbench',
        component: () => import('@/fde/views/DataSourceWorkbenchView.vue')
      },
      {
        // 兼容旧「数据源接入」路由 → 工作台接入段（AC-N3）。
        path: 'data-source-access',
        name: 'CognitiveDataSourceAccess',
        redirect: (to) => ({ name: 'CognitiveDataSourceWorkbench', query: mergeWorkbenchQuery(to, 'connect') })
      },
      {
        path: 'metamodel',
        name: 'CognitiveMetamodel',
        redirect: { name: 'CognitiveDataSourceWorkbench' }
      },
      {
        // 兼容旧「采集调度」路由 → 工作台调度段（AC-N3）。
        path: 'collection-schedule',
        name: 'CognitiveCollectionSchedule',
        redirect: (to) => ({ name: 'CognitiveDataSourceWorkbench', query: mergeWorkbenchQuery(to, 'schedule') })
      },
      {
        // 兼容旧「数据目录/元数据画像」路由 → 工作台画像段（AC-N2 / AC-N3）。
        path: 'meta-governance',
        name: 'CognitiveMetaGovernance',
        redirect: (to) => ({ name: 'CognitiveDataSourceWorkbench', query: mergeWorkbenchQuery(to, 'profile') })
      },
      {
        path: 'model-pack-loading',
        name: 'CognitiveModelPackLoading',
        component: () => import('@/fde/views/ModelPackLoadingView.vue')
      },
      {
        path: 'ai-foundation',
        name: 'CognitiveAiFoundation',
        component: () => import('@/fde/views/AiFoundationView.vue')
      },
      {
        path: 'ai-workbench',
        name: 'CognitiveAiWorkbench',
        component: () => import('@/fde/views/AiWorkbenchView.vue')
      },
      {
        path: 'knowledge-into-graph',
        name: 'CognitiveKnowledgeIntoGraph',
        component: () => import('@/fde/views/KnowledgeIntoGraphView.vue')
      },
      {
        path: 'knowledge-into-graph/backfills/:backfillId',
        name: 'CognitivePipelineBackfillDetail',
        component: () => import('@/fde/views/PipelineBackfillDetailView.vue')
      },
      {
        path: 'graph-formation/:taskId',
        name: 'CognitiveGraphFormationDetail',
        component: () => import('@/fde/views/GraphFormationDetailView.vue')
      },
      {
        path: 'lineage',
        name: 'CognitiveLineage',
        component: () => import('@/fde/views/KnowledgeLineageView.vue')
      },
      {
        path: 'knowledge-pipeline',
        name: 'CognitiveKnowledgePipeline',
        component: () => import('@/fde/views/KnowledgePipelineView.vue')
      },
      {
        path: 'instance-graph',
        name: 'CognitiveInstanceGraph',
        component: () => import('@/fde/views/InstanceGraphView.vue')
      },
      {
        path: 'permission-governance',
        name: 'CognitivePermissionGovernance',
        component: () => import('@/fde/views/PermissionGovernanceView.vue')
      },
      {
        path: 'map/entity/:entityType',
        name: 'CognitiveEntityWorkbench',
        component: () => import('@/fde/views/EntityWorkbenchPlaceholderView.vue')
      },
      {
        path: 'map/create-entity',
        name: 'CognitiveCreateEntity',
        component: () => import('@/fde/views/CreateEntityView.vue')
      },
      {
        path: 'map/create-relation',
        name: 'CognitiveCreateRelation',
        redirect: to => ({
          name: 'CognitiveOntologyDesign',
          query: to.query.sourceEntity
            ? { add: 'relation', copilotEntity: to.query.sourceEntity }
            : { add: 'relation', category: 'relation' }
        })
      },
      {
        path: 'map/entity/:entityType/property/:propertyKey',
        name: 'CognitivePropertyDetail',
        component: () => import('@/fde/views/PropertyDetailPlaceholderView.vue')
      },
      {
        path: 'map/entity/:entityType/sources/file/:assetId',
        name: 'CognitiveFileAssetProcessing',
        component: () => import('@/fde/views/FileProcessingPlaceholderView.vue')
      },
      {
        path: 'metamodel/collector/:collectorId?',
        name: 'CognitiveFileCollector',
        component: () => import('@/fde/views/FileDirectoryCollectorView.vue')
      }
    ]
  },
  {
    path: '/workspace/:pathMatch(.*)*',
    redirect: ontologyHome
  },
  {
    path: '/explore/ai-workbench',
    redirect: '/cognitive/ai-workbench'
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

export default router
