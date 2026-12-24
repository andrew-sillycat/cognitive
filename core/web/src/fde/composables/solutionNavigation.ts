import type { InjectionKey } from 'vue'

export interface SolutionDirectoryEntry {
  id: string
  name: string
  stageCount: number
  gapCount: number
  liveNodeCount: number
  changed: boolean
  status: string
}

export interface SolutionDirectoryState {
  loaded: boolean
  canWrite: boolean
  solutions: SolutionDirectoryEntry[]
  referenceCount?: number
}

export const solutionDirectoryKey: InjectionKey<SolutionDirectoryState> = Symbol('solutionDirectory')

export function emptySolutionDirectory(): SolutionDirectoryState {
  return {
    loaded: false,
    canWrite: true,
    solutions: [],
    referenceCount: undefined,
  }
}

export const solutionRoutes = ['CognitiveSolutionDesigner', 'CognitiveBusinessBlueprints']
