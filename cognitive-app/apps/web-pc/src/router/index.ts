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

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/cognitive/home'
  },
  {
    path: '/cognitive',
    component: () => import('@/features/cognitive/layout/CognitiveCenterLayout.vue'),
    children: [
      {
        path: '',
        redirect: 'home'
      },
      {
        path: 'home',
        name: 'CognitiveHome',
        component: () => import('@/features/cognitive/views/CognitiveHomeView.vue')
      },
      {
        path: 'projects',
        name: 'CognitiveProjects',
        component: () => import('@/features/cognitive/views/FactoryProjectsView.vue')
      },
      {
        path: 'research',
        name: 'CognitiveResearch',
        component: () => import('@/features/cognitive/views/ResearchManagementView.vue')
      },
      {
        path: 'settings',
        name: 'CognitiveFactorySettings',
        component: () => import('@/features/cognitive/views/FactorySettingsView.vue')
      },
      {
        path: 'validation',
        name: 'CognitiveValidationCenter',
        component: () => import('@/features/cognitive/views/ValidationCenterView.vue')
      },
      {
        path: 'runtime',
        name: 'CognitiveRuntimeCenter',
        redirect: (to) => ({ name: 'CognitiveFactoryWorkbench', query: to.query })
      },
      {
        path: 'enterprise-library',
        name: 'CognitiveEnterpriseOntologyLibrary',
        component: () => import('@/features/cognitive/views/EnterpriseOntologyLibraryView.vue')
      },
      {
        path: 'market',
        name: 'CognitiveAssetMarket',
        component: () => import('@/features/cognitive/views/MarketCatalogView.vue')
      },
      {
        path: 'glossary',
        name: 'CognitiveGlossary',
        component: () => import('@/features/cognitive/views/GlossaryView.vue')
      },
      {
        path: 'ontology/ai-design',
        name: 'CognitiveOntologyAiDesign',
        component: () => import('@/features/cognitive/views/OntologyAiDesignView.vue')
      },
      {
        path: 'ontology/definitions',
        name: 'CognitiveOntologyDefinitionLibrary',
        component: () => import('@/features/cognitive/views/OntologyDefinitionLibraryView.vue')
      },
      {
        path: 'ontology/journeys',
        name: 'CognitiveJourneyDefinitions',
        component: () => import('@/features/cognitive/views/JourneyDefinitionCatalogView.vue')
      },
      {
        path: 'data-standards',
        name: 'CognitiveDataStandards',
        component: () => import('@/features/cognitive/views/DataStandardsView.vue')
      },
      {
        path: 'business-map',
        name: 'CognitiveBusinessMap',
        component: () => import('@/features/cognitive/views/BusinessMapView.vue')
      },
      {
        path: 'object-explorer',
        name: 'CognitiveObjectExplorer',
        component: () => import('@/features/cognitive/views/ObjectExplorerView.vue')
      },
      {
        path: 'rule-center',
        name: 'CognitiveRuleCenter',
        component: () => import('@/features/cognitive/views/RuleCenterView.vue')
      },
      {
        path: 'experience-center',
        name: 'CognitiveExperienceCenter',
        component: () => import('@/features/cognitive/views/BusinessScenariosView.vue')
      },
      {
        path: 'resource-catalog',
        name: 'CognitiveResourceCatalog',
        component: () => import('@/features/cognitive/views/ResourceCatalogView.vue')
      },
      {
        // BR-PRD 4→2: 供给轴统一入口，三段（接入/调度/画像）合一。
        path: 'data-source-workbench',
        name: 'CognitiveDataSourceWorkbench',
        component: () => import('@/features/cognitive/views/DataSourceWorkbenchView.vue')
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
        component: () => import('@/features/cognitive/views/ModelPackLoadingView.vue')
      },
      {
        path: 'ai-foundation',
        name: 'CognitiveAiFoundation',
        component: () => import('@/features/cognitive/views/AiFoundationView.vue')
      },
      {
        path: 'agent-chat',
        name: 'CognitiveAgentChat',
        component: () => import('@/features/cognitive/views/AgentChatView.vue')
      },
      {
        path: 'ai-workbench',
        name: 'CognitiveAiWorkbench',
        component: () => import('@/features/cognitive/views/AiWorkbenchView.vue')
      },
      {
        path: 'factory',
        name: 'CognitiveFactoryWorkbench',
        component: () => import('@/features/cognitive/views/FactoryWorkbenchView.vue')
      },
      {
        path: 'delivery',
        name: 'CognitiveDeliveryManagement',
        component: () => import('@/features/cognitive/views/FactoryWorkbenchView.vue')
      },
      {
        path: 'capability-orchestration',
        name: 'CognitiveCapabilityOrchestration',
        // 兼容旧入口：Capability / Orchestration 已从目标元模型移除，统一进入 Journey 定义目录。
        redirect: { name: 'CognitiveJourneyDefinitions' }
      },
      {
        path: 'knowledge-into-graph',
        name: 'CognitiveKnowledgeIntoGraph',
        component: () => import('@/features/cognitive/views/KnowledgeIntoGraphView.vue')
      },
      {
        path: 'knowledge-into-graph/backfills/:backfillId',
        name: 'CognitivePipelineBackfillDetail',
        component: () => import('@/features/cognitive/views/PipelineBackfillDetailView.vue')
      },
      {
        path: 'graph-formation/:taskId',
        name: 'CognitiveGraphFormationDetail',
        component: () => import('@/features/cognitive/views/GraphFormationDetailView.vue')
      },
      {
        path: 'lineage',
        name: 'CognitiveLineage',
        component: () => import('@/features/cognitive/views/KnowledgeLineageView.vue')
      },
      {
        path: 'knowledge-pipeline',
        name: 'CognitiveKnowledgePipeline',
        component: () => import('@/features/cognitive/views/KnowledgePipelineView.vue')
      },
      {
        path: 'instance-graph',
        name: 'CognitiveInstanceGraph',
        component: () => import('@/features/cognitive/views/InstanceGraphView.vue')
      },
      {
        path: 'permission-governance',
        name: 'CognitivePermissionGovernance',
        component: () => import('@/features/cognitive/views/PermissionGovernanceView.vue')
      },
      {
        path: 'map/entity/:entityType',
        name: 'CognitiveEntityWorkbench',
        component: () => import('@/features/cognitive/views/EntityWorkbenchPlaceholderView.vue')
      },
      {
        path: 'map/create-entity',
        name: 'CognitiveCreateEntity',
        component: () => import('@/features/cognitive/views/CreateEntityView.vue')
      },
      {
        path: 'map/create-relation',
        name: 'CognitiveCreateRelation',
        component: () => import('@/features/cognitive/views/CreateRelationView.vue')
      },
      {
        path: 'map/entity/:entityType/property/:propertyKey',
        name: 'CognitivePropertyDetail',
        component: () => import('@/features/cognitive/views/PropertyDetailPlaceholderView.vue')
      },
      {
        path: 'map/entity/:entityType/sources/file/:assetId',
        name: 'CognitiveFileAssetProcessing',
        component: () => import('@/features/cognitive/views/FileProcessingPlaceholderView.vue')
      },
      {
        path: 'metamodel/collector/:collectorId',
        name: 'CognitiveFileCollector',
        component: () => import('@/features/cognitive/views/FileDirectoryCollectorView.vue')
      }
    ]
  },
  {
    path: '/workspace/:pathMatch(.*)*',
    redirect: '/cognitive/home'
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
