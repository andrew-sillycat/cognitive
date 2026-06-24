import { createRouter, createWebHashHistory, type RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/cognitive'
  },
  {
    path: '/cognitive',
    component: () => import('@/features/cognitive/layout/CognitiveCenterLayout.vue'),
    children: [
      {
        path: '',
        name: 'CognitiveHome',
        component: () => import('@/features/cognitive/views/CognitiveHomeView.vue')
      },
      {
        path: 'business-map',
        name: 'CognitiveBusinessMap',
        component: () => import('@/features/cognitive/views/BusinessMapView.vue')
      },
      {
        path: 'scenarios',
        name: 'CognitiveBusinessScenarios',
        component: () => import('@/features/cognitive/views/BusinessScenariosView.vue')
      },
      {
        path: 'metamodel',
        name: 'CognitiveMetamodel',
        component: () => import('@/features/cognitive/views/MetamodelBaseView.vue')
      },
      {
        path: 'meta-governance',
        name: 'CognitiveMetaGovernance',
        component: () => import('@/features/cognitive/views/MetaGovernanceView.vue')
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
        path: 'lineage',
        name: 'CognitiveLineage',
        component: () => import('@/features/cognitive/views/KnowledgeLineageView.vue')
      },
      {
        path: 'instance-graph',
        name: 'CognitiveInstanceGraph',
        component: () => import('@/features/cognitive/views/InstanceGraphView.vue')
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
      }
    ]
  },
  {
    path: '/explore/ai-workbench',
    redirect: '/cognitive/ai-workbench'
  },
  {
    path: '/cognitive/business-twin',
    redirect: '/cognitive/business-map'
  },
  {
    path: '/cognitive/business-scenarios',
    redirect: '/cognitive/scenarios'
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

export default router
