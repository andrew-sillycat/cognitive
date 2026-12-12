import type { LocationQuery } from 'vue-router'

// Preserve workspace context across modules without replaying page-specific actions.
export function workspaceQuery(query: LocationQuery): LocationQuery {
  const context: LocationQuery = {}
  for (const key of ['scope', 'workspace_id', 'group', 'ux_mode']) {
    if (query[key]) context[key] = query[key]
  }
  return context
}
