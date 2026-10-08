import { cognitiveFetch } from './cognitiveFetch'
import { BackendStateEnum, type BackendResult } from '../types'

export interface MarketPackage {
  id: string
  name: string
  version: string
  status: string
  summary: string
  industry?: string
  scenarios?: string[]
  owners?: string[]
  tags?: string[]
  domains?: string[]
  path: string
}

export interface MarketCatalogResponse {
  configured: boolean
  provider?: string
  packages: MarketPackage[]
  error?: string
}

export async function listMarketPackages(): Promise<BackendResult<MarketCatalogResponse>> {
  const path = '/api/cognitive/market/packages'
  try {
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/json' } })
    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }
    return { state: BackendStateEnum.Ready, data: (await response.json()) as MarketCatalogResponse, message: '' }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}
