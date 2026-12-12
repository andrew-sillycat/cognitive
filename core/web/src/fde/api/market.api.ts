import { cognitiveFetch } from './cognitiveFetch'
import { ServiceStateEnum, type ServiceResult } from '../types'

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

export async function listMarketPackages(): Promise<ServiceResult<MarketCatalogResponse>> {
  const path = '/api/cognitive/market/packages'
  try {
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/json' } })
    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }
    return { state: ServiceStateEnum.Ready, data: (await response.json()) as MarketCatalogResponse, message: '' }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}
