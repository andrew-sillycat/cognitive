import type { GraphPlacement, GraphReasoningPreset } from '../api/graphReasoning.api'

export const placementNames: Record<GraphPlacement, string> = {
  toolbar: '画布工具栏', more: '更多分析', object_menu: '对象右键菜单',
  inspector: '对象详情', subgraph: '子图模板', scenario: '情景推演区'
}
export const algorithmNames = { penetrate: '加权溯源', cycles: '有向环检测', simulate: '冲击传导' } as const
export type AnalysisAlgorithm = keyof typeof algorithmNames

export function placements(p: GraphReasoningPreset): GraphPlacement[] {
  return p.presentation?.placements ?? [p.algorithm === 'simulate' ? 'scenario' : 'toolbar']
}

export function appliesTo(p: GraphReasoningPreset, type: string) {
  return !p.targetTypes?.length || p.targetTypes.includes(type)
}

export function defaultHops(p: GraphReasoningPreset) {
  return p.maxHops || (p.algorithm === 'penetrate' ? 4 : p.algorithm === 'cycles' ? 5 : 3)
}
