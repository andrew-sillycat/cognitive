import type { BackendResult } from '../types'
import { BackendStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

// T-029 源域术语库。契约前缀：/api/source/glossary/*。
// 术语库是源域规范底座，不写本体（本体术语在智域沉淀）。

const BASE = '/api/source/glossary'

// 后端对未实现路径会回退 SPA index.html（200 + text/html）。
// 标准 requestJson 会因 .json() 抛错落到 Error，掩盖"未实现"真相。
// 这里显式检测非 JSON 响应并映射为 Gap，如实呈现后端缺口，不 mock。
async function requestGlossaryJson<T>(path: string): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/json' } })

    if (response.status === 204) return { state: BackendStateEnum.Empty, data: null, message: 'empty response', status: response.status }
    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function getGlossaryStats(): Promise<BackendResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/stats`)
}

export function getGlossaryTerms(): Promise<BackendResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/terms`)
}

export function getGlossaryTerm(termId: string): Promise<BackendResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/terms/${encodeURIComponent(termId)}`)
}

export function getGlossarySynonyms(): Promise<BackendResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/synonyms`)
}

export function getGlossaryDictionaries(): Promise<BackendResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/dictionaries`)
}

export function getGlossaryDictionaryEntries(dictId: string): Promise<BackendResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/dictionaries/${encodeURIComponent(dictId)}/entries`)
}

export function getGlossaryCategories(): Promise<BackendResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/categories`)
}

export function getGlossaryDomains(): Promise<BackendResult<unknown>> {
  return requestGlossaryJson<unknown>(`${BASE}/domains`)
}

export interface CreateDomainPayload {
  name: string
  owner?: string
}

export function createGlossaryDomain(payload: CreateDomainPayload): Promise<BackendResult<unknown>> {
  return postGlossaryJson<unknown>(`${BASE}/domains`, payload)
}

export interface CreateTermPayload {
  term: string
  definition?: string
  usage?: string
  aliases?: string[]
  category?: string
}

export interface ImportDictionaryPayload {
  file: File
  dict_key?: string
}

async function postGlossaryJson<T>(path: string, body: unknown): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(body)
    })

    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

async function postGlossaryFormData<T>(path: string, formData: FormData): Promise<BackendResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      method: 'POST',
      headers: { Accept: 'application/json' },
      body: formData
    })

    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) return { state: BackendStateEnum.Error, data: null, message: `${path} failed with ${response.status}`, status: response.status }

    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

export function createGlossaryTerm(payload: CreateTermPayload): Promise<BackendResult<unknown>> {
  return postGlossaryJson<unknown>(`${BASE}/terms`, payload)
}

export interface CreateDictEntryPayload {
  code: string
  label: string
  meaning?: string
}

export function createGlossaryDictEntry(dictId: string, payload: CreateDictEntryPayload): Promise<BackendResult<unknown>> {
  return postGlossaryJson<unknown>(`${BASE}/dictionaries/${encodeURIComponent(dictId)}/entries`, payload)
}

export function importGlossaryDictionary(file: File, dictKey?: string): Promise<BackendResult<unknown>> {
  const formData = new FormData()
  formData.append('file', file)
  if (dictKey) formData.append('dict_key', dictKey)
  return postGlossaryFormData<unknown>(`${BASE}/dictionaries/import`, formData)
}
