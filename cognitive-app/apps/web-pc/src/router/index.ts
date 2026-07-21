import { createRouter, createWebHashHistory, type RouteRecordRaw } from 'vue-router'

const WorkspacePlaceholder = () => import('@/features/workspace/views/WorkspacePlaceholderView.vue')

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/workspace/overview'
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
        path: 'glossary',
        name: 'CognitiveGlossary',
        component: () => import('@/features/cognitive/views/GlossaryView.vue')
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
        path: 'metamodel',
        name: 'CognitiveMetamodel',
        component: () => import('@/features/cognitive/views/MetamodelBaseView.vue')
      },
      {
        path: 'collection-schedule',
        name: 'CognitiveCollectionSchedule',
        component: () => import('@/features/cognitive/views/CollectionScheduleView.vue')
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
        path: 'capability-orchestration',
        name: 'CognitiveCapabilityOrchestration',
        component: () => import('@/features/cognitive/views/CapabilityOrchestrationView.vue')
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
    path: '/workspace',
    component: () => import('@/features/workspace/layout/WorkspaceLayout.vue'),
    children: [
      {
        path: '',
        redirect: 'overview'
      },
      {
        path: 'overview',
        name: 'WorkspaceOverview',
        component: () => import('@/features/workspace/views/WorkspaceOverviewView.vue')
      },
      {
        path: 'data',
        name: 'WorkspaceData',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.data' }
      },
      {
        path: 'tools',
        name: 'WorkspaceTools',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.tools' }
      },
      {
        path: 'knowledge',
        name: 'WorkspaceKnowledge',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.knowledge' }
      },
      {
        path: 'skills',
        name: 'WorkspaceSkills',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.skills' }
      },
      {
        path: 'scripts',
        name: 'WorkspaceScripts',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.scripts' }
      },
      {
        path: 'rules',
        name: 'WorkspaceRules',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.rules' }
      },
      {
        path: 'agent-define',
        name: 'WorkspaceAgentDefine',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.agentDefine' }
      },
      {
        path: 'agent-test',
        name: 'WorkspaceAgentTest',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.agentTest' }
      },
      {
        path: 'tasks',
        name: 'WorkspaceTasks',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.tasks' }
      },
      {
        path: 'apps',
        name: 'WorkspaceApps',
        component: WorkspacePlaceholder,
        meta: { titleKey: 'cognitive.workspace.nav.apps' }
      }
    ]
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
