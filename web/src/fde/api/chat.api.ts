import type { AskResponseContract, ServiceResult } from '../types'
import { ServiceStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

/** G-01: POST /api/ask — 认知问答 */
export async function askCognitive(query: string): Promise<ServiceResult<AskResponseContract>> {
  try {
    const response = await cognitiveFetch('/api/ask', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify({ query })
    })

    if (response.status === 400) return { state: ServiceStateEnum.Error, data: null, message: '请求格式无效', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: '/api/ask is not implemented', status: response.status }
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `ask failed with ${response.status}`, status: response.status }

    const data = (await response.json()) as AskResponseContract
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}
