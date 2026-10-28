import type { ServiceResult } from '../types'
import { ServiceStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

// T-029 源域术语库。契约前缀：/api/source/glossary/*。
// 术语库是源域规范底座，不写本体（本体术语在智域沉淀）。

const BASE = '/api/source/glossary'

// 后端对未实现路径会回退 SPA index.html（200 + text/html）。
// 标准 requestJson 会因 .json() 抛错落到 Error，掩盖"未实现"真相。
// 这里显式检测非 JSON 响应并映射为 Gap，如实呈现后端缺口，不 mock。
async function requestGlossaryJson<T>(path: string): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/json' } })

    if (response.status === 204) return { state: ServiceStateEnum.Empty, data: null, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function getGlossaryStats(): Promise<ServiceResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/stats`)
}

export function getGlossaryTerms(params: Record<string,string> = {}): Promise<ServiceResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/terms?${new URLSearchParams(params)}`)
}

export function getGlossaryTerm(termId: string): Promise<ServiceResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/terms/${encodeURIComponent(termId)}`)
}

export function getGlossarySynonyms(): Promise<ServiceResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/synonyms`)
}

export function getGlossaryDictionaries(): Promise<ServiceResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/dictionaries`)
}

export function getGlossaryDictionaryEntries(dictId: string): Promise<ServiceResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/dictionaries/${encodeURIComponent(dictId)}/entries`)
}

export function getGlossaryCategories(): Promise<ServiceResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/categories`)
}

export function getGlossaryDomains(): Promise<ServiceResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/domains`)
}

export interface CreateDomainPayload {
  name: string
  owner?: string
}

export function createGlossaryDomain(payload: CreateDomainPayload): Promise<ServiceResult<unknown>> {
  return postGlossaryJson<unknown>(`${BASE}/domains`, payload)
}

export interface CreateTermPayload {
  term: string
  definition?: string
  note?: string
  aliases?: string[]
  category?: string
}

export interface ImportDictionaryPayload {
  file: File
  dict_key?: string
}

async function postGlossaryJson<T>(path: string, body: unknown): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(body)
    })

    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

async function postGlossaryFormData<T>(path: string, formData: FormData): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { Accept: 'application/json' },
      body: formData
    })

    if (response.status === 403) return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: ServiceStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: ServiceStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function createGlossaryTerm(payload: CreateTermPayload): Promise<ServiceResult<unknown>> {
  return postGlossaryJson<unknown>(`${BASE}/terms`, payload)
}

export interface CreateDictEntryPayload {
  code: string
  label: string
  meaning?: string
}

export function createGlossaryDictEntry(dictId: string, payload: CreateDictEntryPayload): Promise<ServiceResult<unknown>> {
  return postGlossaryJson<unknown>(`${BASE}/dictionaries/${encodeURIComponent(dictId)}/entries`, payload)
}

export function importGlossaryDictionary(file: File, dictKey?: string): Promise<ServiceResult<unknown>> {
  const formData = new FormData()
  formData.append('file', file)
  if (dictKey) formData.append('dict_key', dictKey)
  return postGlossaryFormData<unknown>(`${BASE}/dictionaries/import`, formData)
}

export async function updateGlossaryTerm(id: string, payload: {term:string; definition:string; note:string}): Promise<ServiceResult<unknown>> {
 try { const response=await cognitiveFetch(`${BASE}/terms/${encodeURIComponent(id)}`,{method:'PATCH',headers:{'Content-Type':'application/json',Accept:'application/json'},body:JSON.stringify(payload)});if(!response.ok)return {state:ServiceStateEnum.Error,data:null,message:await response.text()};return {state:ServiceStateEnum.Ready,data:await response.json(),message:''} }catch(error){return {state:ServiceStateEnum.Error,data:null,message:String(error)}}
}
