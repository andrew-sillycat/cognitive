/**
 * URL 工具类
 * 统一管理 iframe 和文件相关的 URL 处理逻辑
 */

import { createLogger } from '@dintal/common'
import { generateIdFromUrl, isValidDocumentId } from './url-to-id'

const logger = createLogger('UrlHelper')

// 重新导出 url-to-id 的函数
export { generateIdFromUrl, isValidDocumentId }

/**
 * 将相对路径转换为完整 URL
 * 如果已经是完整 URL (以 http/https 开头),直接返回
 * 如果是相对路径,补充 API Base URL 前缀
 *
 * @param url - 文件路径或完整 URL
 * @returns 完整的 URL
 * @example
 * ```typescript
 * // 假设 VITE_API_BASE_URL = 'https://api.example.com'
 *
 * // 相对路径 → 补充前缀
 * convertToFullUrl('/files/doc.pdf')
 * // 返回: 'https://api.example.com/files/doc.pdf'
 *
 * // 完整 URL → 直接返回
 * convertToFullUrl('https://other.com/file.pdf')
 * // 返回: 'https://other.com/file.pdf'
 * ```
 */
export function convertToFullUrl(url: string): string {
  if (!url) {
    return ''
  }

  // 如果已经是完整 URL,直接返回
  if (url.startsWith('http://') || url.startsWith('https://')) {
    return url
  }

  // 相对路径,补充 API Base URL
  const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || ''
  return apiBaseUrl + url
}

/**
 * 将绝对 URL 转换为相对路径
 * 如果 URL 以 VITE_API_BASE_URL 开头,则移除该前缀,返回相对路径
 * 仅在本地开发模式下生效,生产构建直接返回原始 URL
 *
 * @param url - 完整的 URL
 * @returns 相对路径或原始 URL
 * @example
 * ```typescript
 * // 假设 VITE_API_BASE_URL = 'https://api.example.com'
 * // 本地开发模式 (vite dev):
 * convertToRelativePath('https://api.example.com/files/doc.pdf')
 * // 返回: '/files/doc.pdf'
 *
 * // 生产构建 (build):
 * convertToRelativePath('https://api.example.com/files/doc.pdf')
 * // 返回: 'https://api.example.com/files/doc.pdf'
 * ```
 */
export function convertToRelativePath(url: string): string {
  // 生产构建直接返回原始 URL
  if (!import.meta.env.DEV) {
    return url
  }

  const apiBaseUrl = import.meta.env.VITE_API_BASE_URL

  // 如果没有配置 API Base URL,或 URL 为空,直接返回原始 URL
  if (!apiBaseUrl || !url) {
    return url
  }

  // 如果 URL 以 API Base URL 开头,移除该前缀
  if (url.startsWith(apiBaseUrl)) {
    const relativePath = url.slice(apiBaseUrl.length)
    // 确保返回的路径以 / 开头
    return relativePath.startsWith('/') ? relativePath : `/${relativePath}`
  }

  // 否则返回原始 URL
  return url
}

/**
 * 添加查询参数到 URL
 * 自动处理已有参数的情况
 *
 * @param url - 原始 URL
 * @param params - 查询参数对象
 * @returns 添加参数后的 URL
 * @example
 * ```typescript
 * addQueryParams('/api/doc?id=123', { userId: 'abc', mode: 'edit' })
 * // 返回: '/api/doc?id=123&userId=abc&mode=edit'
 *
 * addQueryParams('/api/doc', { userId: 'abc' })
 * // 返回: '/api/doc?userId=abc'
 * ```
 */
export function addQueryParams(url: string, params: Record<string, string>): string {
  if (!url || Object.keys(params).length === 0) {
    return url
  }

  try {
    // 尝试使用 URL API (支持完整 URL)
    const urlObj = new URL(url)
    Object.entries(params).forEach(([key, value]) => {
      urlObj.searchParams.set(key, value)
    })
    return urlObj.toString()
  } catch {
    // URL API 失败,使用简单拼接 (支持相对路径)
    const separator = url.includes('?') ? '&' : '?'
    const query = Object.entries(params)
      .map(([key, value]) => `${key}=${encodeURIComponent(value)}`)
      .join('&')
    return `${url}${separator}${query}`
  }
}

/**
 * 从 URL 提取 origin
 *
 * @param url - 完整 URL
 * @returns origin 或 null
 * @example
 * ```typescript
 * extractOrigin('https://example.com:8080/path?query=1')
 * // 返回: 'https://example.com:8080'
 * ```
 */
export function extractOrigin(url: string): string | null {
  try {
    const urlObj = new URL(url)
    return urlObj.origin
  } catch (error) {
    logger.error('Failed to extract origin from URL', { url, error })
    return null
  }
}

/**
 * URL 工具类 (静态方法集合)
 * 提供命名空间,方便统一导入
 *
 * @example
 * ```typescript
 * import { UrlHelper } from '@dintal/shared'
 *
 * const fullUrl = UrlHelper.toFullUrl('/api/file')
 * const docId = UrlHelper.generateDocId(url)
 * const newUrl = UrlHelper.addParams(url, { userId: '123' })
 * ```
 */
export const UrlHelper = {
  /** 转换为完整 URL */
  toFullUrl: convertToFullUrl,
  /** 转换为相对路径 */
  toRelativePath: convertToRelativePath,
  /** 添加查询参数 */
  addParams: addQueryParams,
  /** 生成文档 ID */
  generateDocId: generateIdFromUrl,
  /** 验证文档 ID */
  isValidDocId: isValidDocumentId,
  /** 提取 origin */
  extractOrigin
} as const
