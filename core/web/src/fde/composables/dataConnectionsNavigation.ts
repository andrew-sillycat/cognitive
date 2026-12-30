import type { InjectionKey } from 'vue'
import type { BusinessResourceCatalogItem } from '../types'

export interface DataConnectionsDirectoryState {
  loaded: boolean
  connections?: number
  dataSources?: number
  ontologySlots?: number
  operators?: number
}

export const dataConnectionsDirectoryKey: InjectionKey<DataConnectionsDirectoryState> = Symbol('dataConnectionsDirectory')

export function emptyDataConnectionsDirectory(): DataConnectionsDirectoryState {
  return {
    loaded: false,
    connections: undefined,
    dataSources: undefined,
    ontologySlots: undefined,
    operators: undefined,
  }
}

export const dataConnectionRoutes = [
  'CognitiveResourceCatalog',
  'CognitiveDataSourceWorkbench',
  'CognitiveDataSourceAccess',
  'CognitiveCollectionSchedule',
  'CognitiveMetaGovernance',
  'CognitiveFileCollector',
  'CognitiveAssetMarket',
  'CognitiveModelPackLoading',
  'CognitiveKnowledgeIntoGraph',
  'CognitiveKnowledgePipeline',
  'CognitivePipelineBackfillDetail',
  'CognitiveGraphFormationDetail',
  'CognitiveLineage',
  'CognitiveFileAssetProcessing',
]

export function isPipelineOperatorResource(item: BusinessResourceCatalogItem): boolean {
  if (item.subtype === 'pipeline_operator') return true
  return Boolean(item.resource_ref?.startsWith('runtime://pipeline/'))
}

export function isExternalConnectionResource(item: BusinessResourceCatalogItem): boolean {
  if (item.type === 'skill') return false
  if (isPipelineOperatorResource(item)) return false
  return item.type === 'data' || item.type === 'api' || item.type === 'mcp'
}
