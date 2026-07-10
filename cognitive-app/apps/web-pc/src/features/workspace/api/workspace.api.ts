import { requestJson } from '../../cognitive/api/businessMap.api'
import type { BackendResult } from '../../cognitive/types'

export type WorkspaceScope = 'created' | 'joined' | 'organization'
export type WorkspaceStatus = 'active' | 'syncing' | 'pending' | 'disabled'

export interface WorkspaceMetricContract {
  key: string
  label: string
  value: number
  meta?: string
}

export interface WorkspaceItemContract {
  id: string
  name: string
  scope: WorkspaceScope
  icon?: string
  description?: string
  owner_name?: string
  asset_count?: number
  status?: WorkspaceStatus
  status_text?: string
  updated_at?: string
  primary_action_label?: string
}

export interface WorkspaceOperationContract {
  id: string
  title: string
  meta?: string
  time?: string
}

export interface WorkspaceOverviewContract {
  metrics?: WorkspaceMetricContract[]
  workspaces: WorkspaceItemContract[]
  operations?: WorkspaceOperationContract[]
}

export function getWorkspaceOverview(): Promise<BackendResult<WorkspaceOverviewContract>> {
  return requestJson<WorkspaceOverviewContract>('/api/workspaces/overview')
}
