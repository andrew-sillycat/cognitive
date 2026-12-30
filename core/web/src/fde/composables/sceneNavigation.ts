import type { InjectionKey } from 'vue'
import type { LocationQuery } from 'vue-router'
import type { SceneCatalog, SceneView } from '../api/sceneViews.api'
import { workspaceQuery } from './workspaceQuery'

export interface SceneDirectoryEntry {
  id: string
  name: string
  entity: string
  entityLabel: string
  fieldCount: number
  perspectiveCount: number
  checkCount: number
  actionCount: number
  publishedRevision: number
  revision: number
  source: 'instances' | 'sample'
  status: 'published' | 'pending' | 'draft'
}

export interface SceneDirectoryState {
  loaded: boolean
  canWrite: boolean
  base: string
  domain: string
  version: string
  views: SceneDirectoryEntry[]
  solutionViewCount: number
}

export const sceneDirectoryKey: InjectionKey<SceneDirectoryState> = Symbol('sceneDirectory')

export function emptySceneDirectory(): SceneDirectoryState {
  return {
    loaded: false,
    canWrite: false,
    base: '',
    domain: '',
    version: '',
    views: [],
    solutionViewCount: 0,
  }
}

export const sceneStudioRoutes = ['CognitiveSceneViews']

export function publishedInstanceViews(catalog: SceneCatalog | undefined, entity: string) {
  return (catalog?.views ?? []).filter(view =>
    view.entity === entity && view.published_revision > 0 && (view.published_source || view.source) === 'instances'
  )
}

export function sceneForRecord(query: LocationQuery, base: string, view: SceneView, record: string) {
  return {
    name: 'CognitiveSceneViewPublished',
    params: { viewId: view.id },
    query: { ...workspaceQuery(query), base, revision: view.published_revision, record },
  }
}

export interface SceneActionHandoffSpec {
  actionId: string
  parameters?: Record<string, unknown>
  sourceGraphId?: string
  sourceRevision?: number
  sourceScenarioId?: string
}

export function sanitizeHandoffParameters(params?: Record<string, unknown>): Record<string, string | number | boolean> {
  const out: Record<string, string | number | boolean> = {}
  if (!params) return out
  for (const [k, v] of Object.entries(params)) {
    if (!k || k === '__proto__' || k === 'constructor' || k === 'prototype') continue
    if (typeof v === 'string' || typeof v === 'boolean') {
      out[k] = v
    } else if (typeof v === 'number' && Number.isFinite(v) && Math.abs(v) <= Number.MAX_SAFE_INTEGER) {
      out[k] = Object.is(v, -0) ? 0 : v
    }
  }
  return out
}

// Contract C2: forward ONLY the published action and scalar parameters to live
// SceneView preflight. Hypothetical valuation/link shocks are never forwarded.
export function sceneActionHandoff(
  query: LocationQuery,
  catalog: SceneCatalog | undefined,
  viewId: string | undefined,
  entity: string,
  record: string,
  spec: SceneActionHandoffSpec
) {
  if (!catalog || !viewId || !entity || !record || !spec.actionId) return
  const views = publishedInstanceViews(catalog, entity)
  const targetView = views.find(v => v.id === viewId)
  if (!targetView) return
  const cleanParams = sanitizeHandoffParameters(spec.parameters)
  return {
    name: 'CognitiveSceneViewPublished',
    params: { viewId: targetView.id },
    query: {
      ...workspaceQuery(query),
      base: catalog.base,
      revision: targetView.published_revision,
      record,
      handoffAction: spec.actionId,
      ...(Object.keys(cleanParams).length ? { handoffParams: JSON.stringify(cleanParams) } : {}),
      ...(spec.sourceGraphId ? { sourceGraphId: spec.sourceGraphId } : {}),
      ...(spec.sourceRevision ? { sourceRevision: String(spec.sourceRevision) } : {}),
      ...(spec.sourceScenarioId ? { sourceScenarioId: spec.sourceScenarioId } : {}),
    },
  }
}

export function sceneEntry(query: LocationQuery, catalog: SceneCatalog | undefined, entity: string, record: string) {
  if (!catalog || !entity || !record) return
  const views = publishedInstanceViews(catalog, entity)
  const first = views[0]
  if (!first) return
  if (views.length === 1) {
    return { label: first.published_name || first.name, to: sceneForRecord(query, catalog.base, first, record) }
  }
  return {
    label: `选择场景视图（${views.length}）`,
    to: { name: 'CognitiveSceneViews', query: { ...workspaceQuery(query), entity, record } },
  }
}
