import type { LocationQuery } from 'vue-router'
import type { SceneCatalog, SceneView } from '../api/sceneViews.api'
import { workspaceQuery } from './workspaceQuery'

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
