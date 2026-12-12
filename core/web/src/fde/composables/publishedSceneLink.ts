import { parseJWT, useAuthStore } from '@dintal/auth'
import type { SceneView } from '../api/sceneViews.api'
import type { LocationQuery } from 'vue-router'
import { workspaceQuery } from './workspaceQuery'

// Detect links to a different publication even if its local id and revision coincide.
// This is a consistency check, not authorization. Only the server grants access.
async function digest(data: unknown[]) {
  const bytes = new TextEncoder().encode(JSON.stringify(data))
  const hash = await crypto.subtle.digest('SHA-256', bytes)
  return Array.from(new Uint8Array(hash).slice(0, 16), v => v.toString(16).padStart(2, '0')).join('')
}

export async function publicationStamp(view: SceneView) {
  const token = useAuthStore().accessToken
  const claims = token ? parseJWT(token) : null
  const [scope, definition] = await Promise.all([
    digest([claims?.iss, claims?.tenant_id, claims?.org_id]),
    digest([view.id, view.entity, view.published_name, view.published_fields])
  ])
  return scope + '.' + definition
}

export function publishedSceneLink(context: LocationQuery, viewId: string, base: string, revision: number, stamp: string, record?: string) {
  return {
    name: 'CognitivePublishedScene',
    params: { viewId },
    query: { ...workspaceQuery(context), base, revision: String(revision), stamp, record }
  }
}
