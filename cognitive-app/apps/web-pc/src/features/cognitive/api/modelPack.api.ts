import type {
  BackendResult,
  ExportScope,
  ModelPackActiveContract,
  ModelPackCacheInvalidateRequest,
  ModelPackCacheInvalidateResponse,
  ModelPackDiffContract,
  ModelPackImportRequest,
  ModelPackImportResponse,
  ModelPackListContract,
  ModelPackSwitchRequest,
  ModelPackVerifyResultContract
} from '../types'
import { BackendStateEnum } from '../types'
import { requestJson, requestJsonWithMethod } from './businessMap.api'
import { cognitiveFetch } from './cognitiveFetch'

const BASE = '/api/cognitive/model-packs'

/** GET /api/cognitive/model-packs/active — 当前 active 包元数据 + 统计。spec §6 */
export function getActivePack(): Promise<BackendResult<ModelPackActiveContract>> {
  return requestJson<ModelPackActiveContract>(`${BASE}/active`)
}

/** GET /api/cognitive/model-packs — 本地包列表（含后端判定的 load_status）。spec §6 */
export function listPacks(): Promise<BackendResult<ModelPackListContract>> {
  return requestJson<ModelPackListContract>(BASE)
}

/** POST /api/cognitive/model-packs/import — 本地目录路径导入。spec §6 */
export function importPack(req: ModelPackImportRequest): Promise<BackendResult<ModelPackImportResponse>> {
  return requestJsonWithMethod<ModelPackImportResponse>(`${BASE}/import`, 'POST', req)
}

/**
 * POST /api/cognitive/model-packs/import — zip multipart 导入。spec §6 "multipart 或 {path}"。
 * Phase 1：字段名暂用 `file`，待后端契约明确 multipart 字段名后再校正（记 evidence gap）。
 */
export async function importPackZip(file: File): Promise<BackendResult<ModelPackImportResponse>> {
  try {
    const formData = new FormData()
    formData.append('file', file)
    const response = await cognitiveFetch(`${BASE}/import`, {
      method: 'POST',
      headers: { Accept: 'application/json' },
      body: formData
    })

    if (response.status === 413) return { state: BackendStateEnum.Error, data: null, message: '文件大小超过限制', status: response.status }
    if (response.status === 422) return { state: BackendStateEnum.Error, data: null, message: '无法识别包格式', status: response.status }
    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${BASE}/import is not implemented`, status: response.status }
    if (!response.ok) {
      const text = await response.text().catch(() => '')
      return { state: BackendStateEnum.Error, data: null, message: text || `import failed with ${response.status}`, status: response.status }
    }

    const data = (await response.json()) as ModelPackImportResponse
    return { state: BackendStateEnum.Ready, data, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/**
 * GET /api/cognitive/model-packs/{id}/export?scope= — 导出声明资产为 zip。
 * 二进制响应不走 BackendResult JSON 解析；成功返回 Blob，失败返回 Error + message。
 * spec §9.5：导出只含声明资产，不含实例数据。
 */
export async function exportPack(packId: string, scope: ExportScope): Promise<BackendResult<Blob>> {
  try {
    const path = `${BASE}/${encodeURIComponent(packId)}/export?scope=${encodeURIComponent(scope)}`
    const response = await cognitiveFetch(path, { headers: { Accept: 'application/zip, application/json' } })

    if (response.status === 403) return { state: BackendStateEnum.Forbidden, data: null, message: 'no permission', status: response.status }
    if (response.status === 404 || response.status === 501) return { state: BackendStateEnum.Gap, data: null, message: `${path} is not implemented`, status: response.status }
    if (!response.ok) {
      const text = await response.text().catch(() => '')
      return { state: BackendStateEnum.Error, data: null, message: text || `export failed with ${response.status}`, status: response.status }
    }

    const blob = await response.blob()
    return { state: BackendStateEnum.Ready, data: blob, message: '', status: response.status }
  } catch (error) {
    return { state: BackendStateEnum.Error, data: null, message: error instanceof Error ? error.message : 'network error' }
  }
}

/** POST /api/cognitive/model-packs/active — 切换 active 包（原子失效缓存 + 重读）。spec §6 */
export function switchActivePack(req: ModelPackSwitchRequest): Promise<BackendResult<ModelPackActiveContract>> {
  return requestJsonWithMethod<ModelPackActiveContract>(`${BASE}/active`, 'POST', req)
}

/** GET /api/cognitive/model-packs/active/verify — 切换后重载核对清单。spec §6 */
export function verifyActivePack(): Promise<BackendResult<ModelPackVerifyResultContract>> {
  return requestJson<ModelPackVerifyResultContract>(`${BASE}/active/verify`)
}

/** GET /api/cognitive/model-packs/diff?from=&to= — 两包前后 diff（只读）。spec §6 */
export function diffPacks(fromId: string, toId: string): Promise<BackendResult<ModelPackDiffContract>> {
  return requestJson<ModelPackDiffContract>(
    `${BASE}/diff?from=${encodeURIComponent(fromId)}&to=${encodeURIComponent(toId)}`
  )
}

/** POST /api/cognitive/model-packs/cache/invalidate — 缓存复位（本体/能力/全部）。spec §6 */
export function invalidateCache(req: ModelPackCacheInvalidateRequest): Promise<BackendResult<ModelPackCacheInvalidateResponse>> {
  return requestJsonWithMethod<ModelPackCacheInvalidateResponse>(`${BASE}/cache/invalidate`, 'POST', req)
}
