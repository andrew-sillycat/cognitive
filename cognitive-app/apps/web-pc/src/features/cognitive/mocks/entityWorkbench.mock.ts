/**
 * Entity Workbench type definitions.
 * These interfaces define the view-model shapes used by the workbench UI.
 * Previously contained mock data constants — now removed since backend APIs are live.
 */

export interface MockKnowledgeCard {
  key: string
  label: string
  type: 'string' | 'float' | 'int' | 'enum' | 'bool' | 'date' | 'asset_set'
  level: 'instance' | 'type'
  levelDetail?: string
  description: string
  aiUsage: string
  coveragePercent: number
  coverageText: string
  source: string
  supplyKind: 'sourced' | 'derived' | 'declared' | 'none' | 'expert' | 'file'
  frequency: string
  isGap: boolean
  isExpert: boolean
  expertBlock?: {
    quote: string
    author: string
    confirmedBy: string
    versionCount: number
  }
  suggestion?: string
  fileLink?: string
}

export interface MockRelationCard {
  id: string
  direction: '→' | '←'
  name: string
  target: string
  cardinality: string
  discovery: string
  coverage: string
  pendingReview?: boolean
}

export interface MockLogicCard {
  id: string
  intent: string
  description: string
  resolution: string
  supply: string
  relatedAction?: string
}

export interface MockActionCard {
  id: string
  name: string
  description: string
  skill: string
  status: 'bound' | 'unbound'
  triggerSource?: string
}

export interface MockSourceCard {
  key: string
  name: string
  identityMap: string
  suppliedKnowledge: string
  schedule: string
  pendingConfirm?: boolean
}

export interface MockEntityHeader {
  name: string
  alias: string
  healthPercent: number
  description: string
  domain: string
  knowledgeCount: number
  relationCount: number
  instanceCount: number
  sourcesSummary: string
}
