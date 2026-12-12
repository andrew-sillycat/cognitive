/**
 * Doc Editor API Types
 * 文档编辑器相关的类型定义
 */

/**
 * 文档详情
 */
export interface DocumentDetail {
  /** 文档 ID */
  id: string
  /** 文档标题 */
  title: string
  /** 文档内容 */
  content?: string
  /** 创建时间 */
  created_at?: string
  /** 更新时间 */
  updated_at?: string
  /** 创建者 */
  created_by?: string
}

/**
 * 创建文档请求参数
 */
export interface CreateDocumentPayload {
  /** 文档 ID */
  id: string
  /** 文档标题 */
  name: string
  /** 文档内容 (可选) */
  content?: string
}

/**
 * 创建文档响应
 */
export interface CreateDocumentResponse {
  /** 文档 ID */
  id: string
  /** 文档标题 */
  title: string
  /** 创建时间 */
  created_at: string
}
