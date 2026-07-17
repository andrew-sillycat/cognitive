import type { AskResponseContract, BackendResult } from '../types'
import { BackendStateEnum } from '../types'

/** G-01: POST /api/ask — 认知问答 */
export async function askCognitive(query: string): Promise<BackendResult<AskResponseContract>> {
  try {
    const response = await fetch('/api/ask', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({
        tenant_id: 'default',
        user_id: 'u001',
        query
      })
    })

    if (response.status === 400) return { state: BackendStateEnum.Error, data: null, message: '请求格式无效', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: '/api/ask is not implemented', status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `ask failed with ${response.status}`, status: response.status }

    const data = (await response.json()) as AskResponseContract
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}
