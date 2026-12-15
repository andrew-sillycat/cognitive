import type { ServiceResult } from '../types'
import { ServiceStateEnum } from '../types'
import { cognitiveFetch } from './cognitiveFetch'

const BASE = '/api/source/glossary'

export interface GlossaryStatsData {
  terms: number
  defined: number
  standard_terms: number
  bound_fields: number
  dictionaries: number
  categories: number
}

export interface SourceTermItem {
  id: string
  term: string
  aliases?: string[]
  definition?: string
  note?: string
  standard_code?: string
  category?: string
  updated_at?: string
}

export interface DictionarySummaryItem {
  key: string
  alias?: string
  entry_count: number
  source: 'model_pack' | 'workspace'
  read_only: boolean
}

export interface DictEntryItem {
  code: string
  label: string
  meaning?: string
  state?: string
}

export interface DictionaryDetailData {
  key: string
  alias?: string
  source: 'model_pack' | 'workspace'
  read_only: boolean
  entries: DictEntryItem[]
}

export interface TermBindingItem {
  term_ref: string
  term_id?: string
  term: string
  standard_code?: string
  owner_kind: string
  owner_key: string
  owner_label: string
  field_key: string
  field_label: string
  field_type: string
}

export interface CreateTermPayload {
  term: string
  aliases?: string[]
  definition?: string
  note?: string
  standard_code?: string
  category?: string
}

export interface UpdateTermPayload {
  term: string
  aliases: string[]
  definition: string
  note: string
  standard_code?: string
}

export interface CreateDictionaryPayload {
  key: string
  alias: string
  entries?: DictEntryItem[]
}

export interface CreateDictEntryPayload {
  code: string
  label: string
  meaning?: string
}

async function parseErrorMessage(response: Response, fallback: string): Promise<string> {
  try {
    const raw = await response.text()
    if (!raw) return fallback
    try {
      const parsed = JSON.parse(raw) as { message?: string; Message?: string }
      return parsed.message || parsed.Message || raw
    } catch {
      return raw
    }
  } catch {
    return fallback
  }
}

async function requestGlossaryJson<T>(path: string, init?: RequestInit): Promise<ServiceResult<T>> {
  try {
    const response = await cognitiveFetch(path, {
      ...init,
      headers: {
        Accept: 'application/json',
        ...(init?.headers || {})
      }
    })

    if (response.status === 403) {
      return { state: ServiceStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    }
    if (response.status === 501) {
      return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }
    if (!response.ok) {
      const msg = await parseErrorMessage(response, `${path} failed with ${response.status}`)
      return { state: ServiceStateEnum.Error, data: null, message: msg, status: response.status }
    }

    if (response.status === 204) {
      return { state: ServiceStateEnum.Ready, data: null, message: '', status: response.status }
    }

    const contentType = response.headers.get('content-type') ?? ''
    if (!contentType.includes('application/json')) {
      return { state: ServiceStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    }

    const data = (await response.json()) as T
    return { state: ServiceStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return {
      state: ServiceStateEnum.Error,
      data: null,
      message: error instanceof Error ? error.message : 'network error'
    }
  }
}

export interface GetTermsParams {
  category?: string
  q?: string
  group?: string
  scope?: string
  workspace_id?: string
}

export function getGlossaryStats(): Promise<ServiceResult<GlossaryStatsData>> {
  return requestGlossaryJson<GlossaryStatsData>(`${BASE}/stats`)
}

export function getGlossaryTerms(params: GetTermsParams = {}): Promise<ServiceResult<{ items: SourceTermItem[] }>> {
  const qs = new URLSearchParams()
  if (params.category) qs.set('category', params.category)
  if (params.q) qs.set('q', params.q)
  if (params.group) qs.set('group', params.group)
  if (params.scope) qs.set('scope', params.scope)
  if (params.workspace_id) qs.set('workspace_id', params.workspace_id)
  const suffix = qs.toString() ? `?${qs.toString()}` : ''
  return requestGlossaryJson<{ items: SourceTermItem[] }>(`${BASE}/terms${suffix}`)
}

export function createGlossaryTerm(payload: CreateTermPayload): Promise<ServiceResult<SourceTermItem>> {
  return requestGlossaryJson<SourceTermItem>(`${BASE}/terms`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  })
}

export function updateGlossaryTerm(id: string, payload: UpdateTermPayload): Promise<ServiceResult<SourceTermItem>> {
  return requestGlossaryJson<SourceTermItem>(`${BASE}/terms/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  })
}

export function deleteGlossaryTerm(id: string): Promise<ServiceResult<{ deleted: string }>> {
  return requestGlossaryJson<{ deleted: string }>(`${BASE}/terms/${encodeURIComponent(id)}`, {
    method: 'DELETE'
  })
}

export function getGlossaryDictionaries(): Promise<ServiceResult<{ items: DictionarySummaryItem[] }>> {
  return requestGlossaryJson<{ items: DictionarySummaryItem[] }>(`${BASE}/dictionaries`)
}

export function getGlossaryDictionaryEntries(key: string): Promise<ServiceResult<DictionaryDetailData>> {
  return requestGlossaryJson<DictionaryDetailData>(`${BASE}/dictionaries/${encodeURIComponent(key)}/entries`)
}

export function createGlossaryDictionary(payload: CreateDictionaryPayload): Promise<ServiceResult<DictionarySummaryItem>> {
  return requestGlossaryJson<DictionarySummaryItem>(`${BASE}/dictionaries`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  })
}

export function deleteGlossaryDictionary(key: string): Promise<ServiceResult<{ deleted: string }>> {
  return requestGlossaryJson<{ deleted: string }>(`${BASE}/dictionaries/${encodeURIComponent(key)}`, {
    method: 'DELETE'
  })
}

export function createGlossaryDictEntry(dictKey: string, payload: CreateDictEntryPayload): Promise<ServiceResult<DictEntryItem>> {
  return requestGlossaryJson<DictEntryItem>(`${BASE}/dictionaries/${encodeURIComponent(dictKey)}/entries`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  })
}

export function deleteGlossaryDictEntry(dictKey: string, code: string): Promise<ServiceResult<{ deleted: string }>> {
  return requestGlossaryJson<{ deleted: string }>(
    `${BASE}/dictionaries/${encodeURIComponent(dictKey)}/entries/${encodeURIComponent(code)}`,
    { method: 'DELETE' }
  )
}

export function importGlossaryDictionary(file: File, dictKey?: string, alias?: string): Promise<ServiceResult<{ items: DictionarySummaryItem[] }>> {
  const formData = new FormData()
  formData.append('file', file)
  if (dictKey) formData.append('dict_key', dictKey)
  if (alias) formData.append('alias', alias)
  return requestGlossaryJson<{ items: DictionarySummaryItem[] }>(`${BASE}/dictionaries/import`, {
    method: 'POST',
    body: formData
  })
}

export function getGlossaryBindings(): Promise<ServiceResult<{ items: TermBindingItem[] }>> {
  return requestGlossaryJson<{ items: TermBindingItem[] }>(`${BASE}/bindings`)
}
