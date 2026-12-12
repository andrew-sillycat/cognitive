/**
 * Doc Editor API
 * 文档编辑器相关的 API
 */

import { httpInstance } from '../../http/instance'
import type { CreateDocumentPayload, CreateDocumentResponse, DocumentDetail } from './types'

const BASE_URL = '/doc-editor-server/api/notes'

/**
 * 获取文档详情
 * @param id - 文档 ID
 * @returns 文档详情对象,如果不存在返回 null
 */
export async function getDocumentDetail(id: string): Promise<DocumentDetail | null> {
  try {
    const response = await httpInstance.get<DocumentDetail>(`${BASE_URL}/${encodeURIComponent(id)}`)
    return response.data
  } catch (error: any) {
    // 404 表示文档不存在,返回 null
    if (error.response?.status === 404) {
      return null
    }
    throw error
  }
}

/**
 * 创建文档
 * @param payload - 创建文档的参数
 * @returns 创建的文档信息
 */
export async function createDocument(
  payload: CreateDocumentPayload
): Promise<CreateDocumentResponse> {
  const response = await httpInstance.post<CreateDocumentResponse>(BASE_URL, payload)
  return response.data
}

/**
 * 确保文档存在
 * 先查询文档是否存在,如果不存在则创建
 * @param id - 文档 ID
 * @param name - 文档名称
 * @param content - 文档内容 (可选)
 */
export async function ensureDocument(id: string, name: string, content?: string): Promise<void> {
  const exist = await getDocumentDetail(id)
  if (!exist) {
    await createDocument({ id, name, content })
  }
}
